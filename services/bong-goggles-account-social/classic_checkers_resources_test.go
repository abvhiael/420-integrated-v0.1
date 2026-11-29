package social

import (
 "bytes"
 "context"
 "runtime"
 "sync"
 "testing"
 "time"
)

func TestCheckersResourceAdmissionAndCancellation(t *testing.T){
 a,e:=NewCheckersRulesAdapter();if e!=nil{t.Fatal(e)}
 raw,e:=a.initial([32]byte{},2);if e!=nil{t.Fatal(e)}
 legal,e:=a.LegalActions(raw,0);if e!=nil{t.Fatal(e)}
 want:=ckBotFallback(legal)
 ckBotSearchSlots<-struct{}{}
 func(){
  defer func(){<-ckBotSearchSlots}()
  for _,level:=range []string{"easy","medium","hard"}{
   move,e:=a.ChooseMoveBounded(raw,0,level,checkersBotPolicy{level},100000,time.Time{})
   if e!=nil||!bytes.Equal(move,want){t.Fatal("busy search did not return canonical fallback",level,e)}
  }
  ctx,cancel:=context.WithCancel(context.Background());cancel()
  if _,e=a.chooseMoveBoundedContext(ctx,raw,0,"hard",checkersBotPolicy{"hard"},100000,time.Time{});e!=context.Canceled{t.Fatal("cancelled request was not rejected",e)}
 }()
 if len(ckBotSearchSlots)!=0{t.Fatal("slot leaked")}
 for _,level:=range []string{"easy","medium","hard"}{
  move,e:=a.ChooseMoveBounded(raw,0,level,checkersBotPolicy{level},100000,time.Now().Add(-time.Second))
  if e!=nil||!bytes.Equal(move,want){t.Fatal("expired search fallback",e)}
 }
 if len(ckBotSearchSlots)!=0{t.Fatal("deadline leaked slot")}
 s:=ckBotSearch{ctx:context.Background(),budget:NewRuleBudget(100),nodes:100,stack:ckBotMaxStack}
 if _,ok:=s.search(checkersData{},0,0,5,-1000000,1000000);ok||s.nodes!=100{t.Fatal("stack guard")}
}

func TestCheckersResourceMemoryQualification(t *testing.T){
 a,e:=NewCheckersRulesAdapter();if e!=nil{t.Fatal(e)}
 raw,e:=a.initial([32]byte{},2);if e!=nil{t.Fatal(e)}
 // Contend with the actual production dictionaries retained in memory.
 salad,e:=NewProductionWordSaladRulesAdapter();if e!=nil{t.Fatal(e)}
 policies,e:=NewWordSaladBotPolicies(salad);if e!=nil{t.Fatal(e)}
 runtime.GC();var baseline runtime.MemStats;runtime.ReadMemStats(&baseline)
 for round:=0;round<4;round++{
  var wg sync.WaitGroup
  for worker:=0;worker<8;worker++{
   wg.Add(1);go func(){defer wg.Done()
    for i:=0;i<12;i++{
     move,e:=a.ChooseMoveBounded(raw,0,"hard",checkersBotPolicy{"hard"},100000,time.Now().Add(300*time.Millisecond))
     if e!=nil{t.Error("concurrent decision",e);return}
     if _,_,_,_,e=a.Apply(raw,0,move);e!=nil{t.Error("illegal concurrent decision",e);return}
    }
   }()
  }
  wg.Wait();if len(ckBotSearchSlots)!=0{t.Fatal("search slot leaked")}
  runtime.GC();var m runtime.MemStats;runtime.ReadMemStats(&m)
  t.Logf("round %d retained heap %d baseline %d runtime Sys %d",round,m.HeapAlloc,baseline.HeapAlloc,m.Sys)
  if m.HeapAlloc>128<<20||m.HeapAlloc>baseline.HeapAlloc+16<<20{t.Fatal("retained heap exceeded")}
 }
 runtime.KeepAlive(policies)
}
