//go:build account420_integration

package social

import (
 "bytes"
 "context"
 "encoding/json"
 "net/http"
 "testing"
)
func TestHR7InterruptedActions(t *testing.T){
 ctx:=context.Background()
 store,h,host,peer,broker:=bc06FixtureWithBroker(t,"198.51.100.221")
 c:=bc05Login(t,h,broker,extraThird,"198.51.100.225")
 d:=bc05Login(t,h,broker,"40000000-4444-4444-8444-444444444444","198.51.100.226")
 a,e:=NewHeartsRulesAdapter();if e!=nil{t.Fatal(e)}
 resolver:=func(game string)ClassicRule{if game==HeartsGameID{return a};return nil}
 h.Sessions.Rules=resolver
 room:=bc05Create(t,h,host,HeartsGameID,"public",4)
 for i,cookie:=range []*http.Cookie{peer,c,d}{status,next:=bc05Change(t,h,cookie,room.ID,room.Revision,i+1,"join",nil);if status!=200{t.Fatal("join",status)};room=next}
 match:=bc06Start(t,h,host,room.ID)
 who:=[]string{};for _,cookie:=range []*http.Cookie{host,peer,c,d}{id,err:=h.SignOn.Verify(ctx,cookie.Value);if err!=nil{t.Fatal(err)};who=append(who,id)}
 rawState:=func()json.RawMessage{var raw json.RawMessage;if e:=store.DB.QueryRowContext(ctx,"SELECT engine_state FROM bg_account_social.classic_sessions WHERE id=$1",match.ID).Scan(&raw);e!=nil{t.Fatal(e)};return raw}
 seen:=map[string]bool{}
 for step:=0;step<60;step++{
  raw:=rawState();f,err:=a.decode(raw);if err!=nil{t.Fatal(err)}
  before,err:=hrDecode(f);if err!=nil{t.Fatal(err)}
  legal,err:=a.LegalActions(raw,f.Turn);if err!=nil||len(legal)==0{t.Fatal("legal",err)}
  chosen:=legal[0];actor:=who[f.Turn]
  view,err:=h.Sessions.Get(ctx,actor,match.ID);if err!=nil{t.Fatal(err)}
  cmd:=ClassicSessionAction{RequestID:bc06ActionID(t),ExpectedSequence:view.Sequence+1,Action:"move",Move:chosen}
  accepted,err:=h.Sessions.Act(ctx,actor,match.ID,cmd);if err!=nil{t.Fatal("commit",step,err)}
  committed:=rawState();nf,err:=a.decode(committed);if err!=nil{t.Fatal(err)};after,err:=hrDecode(nf);if err!=nil{t.Fatal(err)}
  kind:="";switch{case f.Phase=="pass"&&nf.Phase=="play":kind="atomic-exchange";case f.Phase=="pass":kind="private-pass";case nf.Phase=="between-rounds"||nf.Phase=="finished":kind="round-scoring";case f.Phase=="between-rounds":kind="next-round";case len(after.Completed)>len(before.Completed):kind="trick-capture";case f.Phase=="play":kind="card-play"}
  if kind!=""&&!seen[kind]{
   rooms,err:=NewClassicRooms(store);if err!=nil{t.Fatal(err)}
   cold,err:=NewClassicSessions(store,rooms,resolver);if err!=nil{t.Fatal(err)}
   retry,err:=cold.Act(ctx,actor,match.ID,cmd);if err!=nil||retry.Sequence!=accepted.Sequence||!bytes.Equal(retry.PrivateView,accepted.PrivateView)||!bytes.Equal(rawState(),committed){t.Fatal("lost acknowledgement replay",kind,err)}
   stale:=cmd;stale.RequestID=bc06ActionID(t);if _,err=cold.Act(ctx,actor,match.ID,stale);err==nil{t.Fatal("stale accepted",kind)}
   conflict:=cmd;conflict.Move=json.RawMessage(`{"type":"play","revision":0,"card":"invalid"}`);if _,err=cold.Act(ctx,actor,match.ID,conflict);err==nil{t.Fatal("conflicting replay",kind)}
   if !bytes.Equal(rawState(),committed){t.Fatal("retry mutated",kind)}
   if err=cold.VerifyRules(ctx,match.ID);err!=nil{t.Fatal("cold replay",kind,err)}
   seen[kind]=true;t.Logf("HR7 durable %s sequence=%d",kind,accepted.Sequence)
  }
  if seen["next-round"]{break}
 }
 for _,kind:=range []string{"private-pass","atomic-exchange","card-play","trick-capture","round-scoring","next-round"}{if !seen[kind]{t.Fatal("missing",kind)}}
 if e=h.Sessions.VerifyRules(ctx,match.ID);e!=nil{t.Fatal(e)}
}
