//go:build account420_integration

package social

import (
 "context"
 "fmt"
 "slices"
 "sync/atomic"
 "testing"
 ff "github.com/420integrated/420-integrated/packages/forty-fives/rulesgo"
)

func TestFF10ConcurrentMultiplayerEndurance(t *testing.T) {
 store,h,ids,_:=ffFixture(t)
 svc:=h.FortyFives
 ctx:=context.Background()
 var completed,reconnected,actions,projections atomic.Int64
 config:=ffDefaultConfig()
 config.Preset="plain-tricks"
 config.Options.Scoring="tricks"
 config.Options.Finish="immediate"
 config.TurnSeconds=0
 for batch:=0;batch<4;batch++{
  type room struct{id string; players []string; spectator string}
  rooms:=make([]room,0,25)
  for i:=0;i<25;i++{
   players:=[]string{ids[i%len(ids)],ids[(i+1)%len(ids)]}
   r:=ffOpenRoom(t,h,players,2,2,"public",config)
   v:=ffStartTest(t,h,players,r)
   rooms=append(rooms,room{v.ID,players,ids[(i+2)%len(ids)]})
  }
  var active int
  // Limit the invariant to all rooms owned by this fixture's five unique
  // participants, not unrelated fixtures. Prior failed lanes remain visible.
  if e:=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.ff_matches m JOIN bg_account_social.classic_rooms r ON r.id=m.room_id WHERE m.status='active' AND r.host IN ($1,$2,$3,$4,$5)",ids[0],ids[1],ids[2],ids[3],ids[4]).Scan(&active);e!=nil||active!=25{t.Fatal("concurrent active matches for fixture",active,e)}
  t.Run(fmt.Sprintf("batch-%d",batch),func(t *testing.T){
   for _,r:=range rooms{r:=r;t.Run(r.id,func(t *testing.T){
    t.Parallel()
    recovered:=false
    for step:=0;step<1000;step++{
     m:=ffReadTest(t,svc,r.id)
     if m.Private.Status=="complete"{
      rev,events,_,results:=ffDurableCounts(t,store,r.id)
      if !recovered||events!=int(rev)||results!=1{t.Fatal("terminal integrity",rev,events,results,recovered)}
      completed.Add(1);return
     }
     if m.Private.Status!="active"||m.Engine.Active==nil{t.Fatal("invalid active authority")}
     if m.Engine.Phase=="deal"||m.Engine.Phase=="hand-settlement"||m.Engine.Phase=="setup"{ffAdvanceWork(t,svc,m);continue}
     seat:=*m.Engine.Active
     spectator,e:=svc.Get(ctx,r.spectator,r.id)
     if e!=nil||spectator.Seat!=-1||len(spectator.State["hand"].([]string))!=0||len(spectator.State["legalActions"].([]ff.Action))!=0{t.Fatal("spectator isolation",e)}
     for j,actor:=range r.players{
      view,e:=svc.Get(ctx,actor,r.id)
      if e!=nil||view.Seat!=j||!slices.Equal(view.State["hand"].([]string),m.Engine.Hands[j]){t.Fatal("private hand projection",j,e)}
      for _,c:=range view.State["hand"].([]string){if slices.Contains(m.Engine.Hands[1-j],c){t.Fatal("card conservation")}}
      projections.Add(1)
     }
     if !recovered{
      v,e:=svc.Act(ctx,r.players[seat],r.id,ffReq(t,m.Private.Revision,"disconnect",""))
      if e!=nil{t.Fatal("disconnect",e)}
      other:=&FortyFivesMatches{Store:store}
      v,e=other.Act(ctx,r.players[seat],r.id,ffReq(t,v.Revision,"reconnect",""))
      if e!=nil||v.Seat!=seat{t.Fatal("reconnect",e)}
      recovered=true;reconnected.Add(1);continue
     }
     a:=ffAction(t,m)
     v,e:=svc.Act(ctx,r.players[seat],r.id,a)
     if e!=nil{t.Fatal("authoritative move",e)}
     if step%10==0{
      before,ev,rq,rs:=ffDurableCounts(t,store,r.id)
      again,e:=svc.Act(ctx,r.players[seat],r.id,a)
      after,ev2,rq2,rs2:=ffDurableCounts(t,store,r.id)
      if e!=nil||again.AcceptedRevision!=v.AcceptedRevision||before!=after||ev!=ev2||rq!=rq2||rs!=rs2{t.Fatal("duplicate scoring or action",e)}
     }
     actions.Add(1)
    }
    t.Fatal("match deadlock")
   })}
  })
 }
 if completed.Load()!=100||reconnected.Load()!=100{t.Fatal("incomplete endurance",completed.Load(),reconnected.Load())}
 t.Logf("FF10_MULTIPLAYER_PASS matches=%d reconnects=%d concurrent_rooms=25 actions=%d projections=%d",completed.Load(),reconnected.Load(),actions.Load(),projections.Load())
}
