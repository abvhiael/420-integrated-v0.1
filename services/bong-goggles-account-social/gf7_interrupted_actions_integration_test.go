//go:build account420_integration

package social

import (
 "bytes"
 "context"
 "encoding/json"
 "reflect"
 "testing"
)

func TestGF7InterruptedActions(t *testing.T) {
 ctx:=context.Background()
 store,h,host,peer,_:=bc06FixtureWithBroker(t,"198.51.100.221")
 adapter,e:=NewGoFishRulesAdapter();if e!=nil{t.Fatal(e)}
 h.Sessions.Rules=func(game string)ClassicRule{if game==GoFishGameID{return adapter};return nil}
 room:=bc05Create(t,h,host,GoFishGameID,"public",2)
 status,room:=bc05Change(t,h,peer,room.ID,room.Revision,1,"join",nil);if status!=200{t.Fatal("join",status)}
 match:=bc06Start(t,h,host,room.ID)
 subjects:=[]string{room.Seats[0].Subject,room.Seats[1].Subject}
 state:=func() (json.RawMessage,RuleFrame,gfState) {
  var raw json.RawMessage
  if err:=store.DB.QueryRowContext(ctx,"SELECT engine_state FROM bg_account_social.classic_sessions WHERE id=$1",match.ID).Scan(&raw);err!=nil{t.Fatal(err)}
  frame,err:=adapter.decode(raw);if err!=nil{t.Fatal(err)}
  s,err:=gfDecode(frame);if err!=nil{t.Fatal(err)}
  return raw,frame,s
 }
 seen:=map[string]bool{}
 for step:=0;step<400;step++{
  raw,frame,before:=state();if frame.Terminal{break}
  legal,err:=adapter.LegalActions(raw,frame.Turn);if err!=nil||len(legal)==0{t.Fatal("legal",err)}
  choice:=legal[step%len(legal)]
  // Prefer an unqualified transition by evaluating actual rules on the
  // trusted test server. This never exposes another hand to the browser.
  classify:=func(m json.RawMessage)([]string,error){
   next,_,_,_,err:=adapter.Apply(raw,frame.Turn,m);if err!=nil{return nil,err}
   nf,err:=adapter.decode(next);if err!=nil{return nil,err};ns,err:=gfDecode(nf);if err!=nil{return nil,err}
   var move gfMove;if err=json.Unmarshal(m,&move);err!=nil{return nil,err}
   kinds:=[]string{}
   if move.Target!=nil&&gfHas(before.Hands[*move.Target],move.Rank){kinds=append(kinds,"transfer")}
   if len(ns.Pond)<len(before.Pond){kinds=append(kinds,"pond-draw")}
   if gfBookCount(ns)>gfBookCount(before){kinds=append(kinds,"book")}
   return kinds,nil
  }
  for _,m:=range legal{ks,err:=classify(m);if err!=nil{t.Fatal(err)};found:=false;for _,k:=range ks{if !seen[k]{found=true}};if found{choice=m;break}}
  kinds,err:=classify(choice);if err!=nil{t.Fatal(err)}
  actor:=subjects[frame.Turn];v,err:=h.Sessions.Get(ctx,actor,match.ID);if err!=nil{t.Fatal(err)}
  id:=bc06ActionID(t);command:=ClassicSessionAction{RequestID:id,Action:"move",ExpectedSequence:v.Sequence+1,Move:choice}
  accepted,err:=h.Sessions.Act(ctx,actor,match.ID,command);if err!=nil{t.Fatal(err)}
  committed,_,_:=state()
  rooms,err:=NewClassicRooms(store);if err!=nil{t.Fatal(err)}
  restarted,err:=NewClassicSessions(store,rooms,func(game string)ClassicRule{if game==GoFishGameID{return adapter};return nil});if err!=nil{t.Fatal(err)}
  retry,err:=restarted.Act(ctx,actor,match.ID,command);if err!=nil||retry.Sequence!=accepted.Sequence{t.Fatal("retry",err)}
  after,_,_:=state()
  if !bytes.Equal(committed,after)||!reflect.DeepEqual(accepted.PrivateView,retry.PrivateView){t.Fatal("interrupted action duplicated or changed")}
  stale:=command;stale.RequestID=bc06ActionID(t)
  if _,err=restarted.Act(ctx,actor,match.ID,stale);err==nil{t.Fatal("stale action accepted")}
  unchanged,_,_:=state();if !bytes.Equal(after,unchanged){t.Fatal("stale command mutated state")}
  for _,k:=range kinds{if !seen[k]{t.Logf("GF7 interrupted %s: durable sequence=%d; replay unchanged",k,accepted.Sequence);seen[k]=true}}
  if len(seen)==3{break}
 }
 for _,k:=range []string{"transfer","pond-draw","book"}{if !seen[k]{t.Fatal("missing transition",k)}}
 if e=h.Sessions.VerifyRules(ctx,match.ID);e!=nil{t.Fatal("journal",e)}
}
