//go:build account420_integration

package social

import (
 "context"
 "fmt"
 "os"
 "sync/atomic"
 "testing"
 "time"
)

// Run only against the disposable FF integration fixture, on a runner that
// supports a single uninterrupted job exceeding eight hours. No live service.
func TestFF10ContinuousMultiplayerSoak(t *testing.T) {
 if os.Getenv("FF10_SOAK")!="1"{t.Skip("explicit isolated eight-hour soak runner required")}
 const duration=8*time.Hour
 const lanes=25
 store,h,ids,_:=ffFixture(t)
 svc:=h.FortyFives
 config:=ffDefaultConfig()
 config.Preset="plain-tricks"
 config.Options.Scoring="tricks"
 config.Options.Finish="immediate"
 config.TurnSeconds=0
 start:=time.Now()
 ctx,cancel:=context.WithTimeout(context.Background(),duration)
 defer cancel()
 var completed,actions,sweeps atomic.Int64
 progress:=make([]atomic.Int64,lanes)
 workerDone:=make(chan error,1)
 go func(){
  tick:=time.NewTicker(500*time.Millisecond);defer tick.Stop()
  for{select{
   case <-ctx.Done():workerDone<-nil;return
   case <-tick.C:
    if e:=svc.Sweep(ctx);e!=nil{if ctx.Err()!=nil{workerDone<-nil}else{workerDone<-e;cancel()};return};sweeps.Add(1)
  }}
 }()
 monitorDone:=make(chan struct{})
 go func(){
  defer close(monitorDone)
  tick:=time.NewTicker(time.Minute);defer tick.Stop()
  for{select{
   case <-ctx.Done():return
   case <-tick.C:
    t.Logf("FF10_SOAK_PROGRESS elapsed=%s complete=%d actions=%d sweeps=%d",time.Since(start),completed.Load(),actions.Load(),sweeps.Load())
    for i:=range progress{last:=progress[i].Load();if last>0&&time.Since(time.Unix(0,last))>5*time.Minute{t.Errorf("lane %d stalled for five minutes",i);cancel();return}}
  }}
 }()
 t.Run("continuous",func(t *testing.T){
  for i:=0;i<lanes;i++{i:=i;t.Run(fmt.Sprint(i),func(t *testing.T){
   t.Parallel()
   progress[i].Store(time.Now().UnixNano())
   players:=[]string{ids[i%len(ids)],ids[(i+1)%len(ids)]}
   for ctx.Err()==nil{
    r:=ffOpenRoom(t,h,players,2,2,"public",config)
    v:=ffStartTest(t,h,players,r)
    for ctx.Err()==nil{
     m:=ffReadTest(t,svc,v.ID)
     if m.Private.Status=="complete"{
      rev,ev,_,results:=ffDurableCounts(t,store,v.ID)
      if ev!=int(rev)||results!=1{t.Fatal("soak journal integrity")}
      completed.Add(1);progress[i].Store(time.Now().UnixNano());break
     }
     if m.Private.Status!="active"{t.Fatal("unexpected terminal status",m.Private.Status)}
     if m.Engine.Phase=="deal"||m.Engine.Phase=="hand-settlement"||m.Engine.Phase=="setup"{
      select{case <-ctx.Done():return;case <-time.After(250*time.Millisecond):continue}
     }
     if m.Engine.Active==nil{t.Fatal("missing active seat")}
     seat:=*m.Engine.Active
     _,e:=svc.Act(ctx,players[seat],v.ID,ffAction(t,m))
     if ctx.Err()!=nil{return};if e!=nil{t.Fatal("soak action",e)}
     actions.Add(1);progress[i].Store(time.Now().UnixNano())
     select{case <-ctx.Done():return;case <-time.After(250*time.Millisecond):}
    }
   }
  })}
 })
 cancel()
 <-monitorDone
 if e:=<-workerDone;e!=nil{t.Fatal("continuous worker",e)}
 if time.Since(start)<duration||completed.Load()<lanes||actions.Load()==0||sweeps.Load()==0{t.Fatal("incomplete continuous soak",time.Since(start),completed.Load(),actions.Load(),sweeps.Load())}
 for i:=range progress{if progress[i].Load()==0{t.Fatal("lane not executed",i)}}
 t.Logf("FF10_SOAK_PASS elapsed=%s concurrent_lanes=%d completed=%d actions=%d sweeps=%d",time.Since(start),lanes,completed.Load(),actions.Load(),sweeps.Load())
}
