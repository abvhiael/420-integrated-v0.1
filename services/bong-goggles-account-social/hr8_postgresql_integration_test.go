//go:build account420_integration && hr8_acceptance

package social

import (
 "context"
 "encoding/json"
 "os"
 "sync"
 "testing"
 "time"
)

func TestHR8PostgreSQLConcurrency(t *testing.T){
 if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("isolated PostgreSQL required")}
 store,h,_,_,_:=bg81IsolatedFixture(t,"198.51.100.246")
 a,e:=NewHeartsRulesAdapter();if e!=nil{t.Fatal(e)}
 s:=h.Sessions;s.Rules=func(game string)ClassicRule{if game==HeartsGameID{return a};return nil}
 ctx,cancel:=context.WithTimeout(context.Background(),8*time.Minute);defer cancel()
 ids:=make([]string,5);for i:=range ids{ids[i],e=newID();if e!=nil{t.Fatal(e)};if e=store.EnsureMember(ctx,ids[i]);e!=nil{t.Fatal(e)}}
 for _,n:=range []int{4}{for _,variant:=range []string{""}{
  // Private rooms require invitations; verify uninvited joining remains
  // forbidden, then use the public admission path for the concurrent match.
  private,err:=s.Rooms.CreateWithFormat(ctx,ids[0],HeartsGameID,"private",n,variant);if err!=nil{t.Fatal(err)}
  if _,err=s.Rooms.Change(ctx,ids[4],private.ID,RoomChange{Action:"join",Seat:1,ExpectedRevision:private.Revision});err==nil{t.Fatal("uninvited private room join")}
  if _,err=s.Rooms.Change(ctx,ids[0],private.ID,RoomChange{Action:"cancel-room",Seat:0,ExpectedRevision:private.Revision});err!=nil{t.Fatal("private room cleanup",err)}
  room,err:=s.Rooms.CreateWithFormat(ctx,ids[0],HeartsGameID,"public",n,variant);if err!=nil{t.Fatal(err)}
  for i:=1;i<n;i++{room,err=s.Rooms.Change(ctx,ids[i],room.ID,RoomChange{Action:"join",Seat:i,ExpectedRevision:room.Revision});if err!=nil{t.Fatal("public join",err)}}
  first,err:=s.Start(ctx,ids[0],room.ID);if err!=nil{t.Fatal(err)}
  if _,err=s.Get(ctx,ids[4],first.ID);err==nil{t.Fatal("outsider read")}
  action:=func(seq int64,raw string)ClassicSessionAction{return ClassicSessionAction{RequestID:bc06ActionID(t),Action:"move",ExpectedSequence:seq+1,Move:json.RawMessage(raw)}}
  var raw json.RawMessage;if err=store.DB.QueryRowContext(ctx,"SELECT engine_state FROM bg_account_social.classic_sessions WHERE id=$1",first.ID).Scan(&raw);err!=nil{t.Fatal(err)}
  frame,err:=a.decode(raw);if err!=nil{t.Fatal(err)}
  legal,err:=a.LegalActions(raw,frame.Turn);if err!=nil||len(legal)<2{t.Fatal("legal",err)}
  actor:=ids[frame.Turn]
  ask:=action(first.Sequence,string(legal[0]))
  if _,err=s.Act(ctx,ids[4],first.ID,ask);err==nil{t.Fatal("outsider action")}
  if _,err=s.Act(ctx,ids[(frame.Turn+1)%n],first.ID,ask);err==nil{t.Fatal("wrong seat")}
  var forged map[string]any;_ = json.Unmarshal(legal[0],&forged);forged["seed"]=42;b,_:=json.Marshal(forged)
  if _,err=s.Act(ctx,actor,first.ID,action(first.Sequence,string(b)));err==nil{t.Fatal("client entropy")}
  race:=func(commands []ClassicSessionAction)[]error{
   results:=make([]error,len(commands));var wg sync.WaitGroup;start:=make(chan struct{})
   for i,c:=range commands{wg.Add(1);go func(i int,c ClassicSessionAction){defer wg.Done();<-start;_,results[i]=s.Act(ctx,actor,first.ID,c)}(i,c)}
   close(start);wg.Wait();return results
  }
  for _,err=range race([]ClassicSessionAction{ask,ask,ask,ask}){if err!=nil{t.Fatal("duplicate ask",err)}}
  scored,err:=s.Get(ctx,actor,first.ID);if err!=nil||scored.Sequence!=first.Sequence+1{t.Fatal("double advance",err)}
  var after json.RawMessage;if err=store.DB.QueryRowContext(ctx,"SELECT engine_state FROM bg_account_social.classic_sessions WHERE id=$1",first.ID).Scan(&after);err!=nil{t.Fatal(err)}
  af,err:=a.decode(after);if err!=nil{t.Fatal(err)}
  moves,err:=a.LegalActions(after,af.Turn);if err!=nil||len(moves)==0{t.Fatal("legal after",err)}
  actor=ids[af.Turn];one:=action(scored.Sequence,string(moves[0]));two:=action(scored.Sequence,string(moves[len(moves)-1]))
  successes:=0;for _,err=range race([]ClassicSessionAction{one,two}){if err==nil{successes++}}
  if successes!=1{t.Fatal("conflicting actions",successes)}
  scored,err=s.Get(ctx,actor,first.ID);if err!=nil||scored.Sequence!=first.Sequence+2{t.Fatal("serialization",err)}
  if err=s.VerifyRules(ctx,first.ID);err!=nil{t.Fatal("journal",err)}
  var moveCount,events,commands int
  if err=store.DB.QueryRowContext(ctx,"SELECT (SELECT count(*) FROM bg_account_social.classic_rule_moves WHERE session_id=$1),(SELECT count(*) FROM bg_account_social.classic_session_events WHERE session_id=$1),(SELECT count(*) FROM bg_account_social.classic_session_commands WHERE session_id=$1)",first.ID).Scan(&moveCount,&events,&commands);err!=nil||moveCount!=2||events!=3||commands!=2{t.Fatal("atomic journal cardinality",moveCount,events,commands,err)}
  history,err:=s.HistoryForGame(ctx,ids[4],HeartsGameID);if err!=nil||len(history.Matches)!=0{t.Fatal("private history leak",err)}
  if err=store.Relationship(ctx,ids[1],ids[0],"block",true);err!=nil{t.Fatal(err)}
  if _,err=s.Get(ctx,ids[0],first.ID);err==nil{t.Fatal("blocked projection")}
  blockedHistory,err:=s.HistoryForGame(ctx,ids[0],HeartsGameID);if err!=nil||len(blockedHistory.Matches)!=0{t.Fatal("blocked history",err)}
  if err=store.Relationship(ctx,ids[1],ids[0],"block",false);err!=nil{t.Fatal(err)}
  end:=ClassicSessionAction{RequestID:bc06ActionID(t),Action:"resign",ExpectedSequence:scored.Sequence+1}
  if _,err=s.Act(ctx,ids[4],first.ID,end);err==nil{t.Fatal("outsider resignation")}
  if _,err=s.Act(ctx,ids[0],first.ID,end);err!=nil{t.Fatal(err)}
  t.Logf("HR8 POSTGRES CONCURRENCY PASS seats=%d",n)
 }}
}
