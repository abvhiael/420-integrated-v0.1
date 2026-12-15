//go:build account420_integration && rs9_acceptance

package social

import (
 "context"
 "encoding/json"
 "fmt"
 "os"
 "sync"
 "testing"
 "time"
)

func TestRS9PostgreSQLConcurrency(t *testing.T){
 if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("isolated PostgreSQL required")}
 store,h,_,_,_:=bg81IsolatedFixture(t,"198.51.100.246")
 a,e:=NewRollinStonedRulesAdapter();if e!=nil{t.Fatal(e)}
 s:=h.Sessions;s.Rules=func(game string)ClassicRule{if game==RollinStonedGameID{return a};return nil}
 ctx,cancel:=context.WithTimeout(context.Background(),8*time.Minute);defer cancel()
 ids:=make([]string,5);for i:=range ids{ids[i],e=newID();if e!=nil{t.Fatal(e)};if e=store.EnsureMember(ctx,ids[i]);e!=nil{t.Fatal(e)}}
 for n:=2;n<=4;n++{for _,variant:=range []string{"classic","double","triple","deluxe"}{
  // Private rooms require invitations; verify uninvited joining remains
  // forbidden, then use the public admission path for the concurrent match.
  private,err:=s.Rooms.CreateWithFormat(ctx,ids[0],RollinStonedGameID,"private",n,variant);if err!=nil{t.Fatal(err)}
  if _,err=s.Rooms.Change(ctx,ids[4],private.ID,RoomChange{Action:"join",Seat:1,ExpectedRevision:private.Revision});err==nil{t.Fatal("uninvited private room join")}
  if _,err=s.Rooms.Change(ctx,ids[0],private.ID,RoomChange{Action:"cancel-room",Seat:0,ExpectedRevision:private.Revision});err!=nil{t.Fatal("private room cleanup",err)}
  room,err:=s.Rooms.CreateWithFormat(ctx,ids[0],RollinStonedGameID,"public",n,variant);if err!=nil{t.Fatal(err)}
  for i:=1;i<n;i++{room,err=s.Rooms.Change(ctx,ids[i],room.ID,RoomChange{Action:"join",Seat:i,ExpectedRevision:room.Revision});if err!=nil{t.Fatal("public join",err)}}
  first,err:=s.Start(ctx,ids[0],room.ID);if err!=nil{t.Fatal(err)}
  if _,err=s.Get(ctx,ids[4],first.ID);err==nil{t.Fatal("outsider read")}
  action:=func(seq int64,raw string)ClassicSessionAction{return ClassicSessionAction{RequestID:bc06ActionID(t),Action:"move",ExpectedSequence:seq+1,Move:json.RawMessage(raw)}}
  roll:=action(first.Sequence,`{"type":"roll","revision":0}`)
  if _,err=s.Act(ctx,ids[4],first.ID,roll);err==nil{t.Fatal("outsider move")}
  if _,err=s.Act(ctx,ids[1],first.ID,roll);err==nil{t.Fatal("wrong seat")}
  forged:=action(first.Sequence,`{"type":"roll","revision":0,"values":[6,6,6,6,6]}`)
  if _,err=s.Act(ctx,ids[0],first.ID,forged);err==nil{t.Fatal("forged entropy")}
  race:=func(commands []ClassicSessionAction)[]error{
   results:=make([]error,len(commands));var wg sync.WaitGroup;start:=make(chan struct{})
   for i,c:=range commands{wg.Add(1);go func(i int,c ClassicSessionAction){defer wg.Done();<-start;_,results[i]=s.Act(ctx,ids[0],first.ID,c)}(i,c)}
   close(start);wg.Wait();return results
  }
  for _,err=range race([]ClassicSessionAction{roll,roll,roll,roll}){if err!=nil{t.Fatal("idempotent concurrent roll",err)}}
  rolled,err:=s.Get(ctx,ids[0],first.ID);if err!=nil||rolled.Sequence!=first.Sequence+1{t.Fatal("roll committed more than once",err)}
  var v struct{Revision int;Dice [5]int;Cards [][]rsColumn}
  if err=json.Unmarshal(rolled.PrivateView,&v);err!=nil{t.Fatal(err)}
  score:=action(rolled.Sequence,fmt.Sprintf(`{"type":"score","revision":%d,"column":0,"category":"chance"}`,v.Revision))
  alternative:=action(rolled.Sequence,fmt.Sprintf(`{"type":"score","revision":%d,"column":0,"category":"ones"}`,v.Revision))
  successes:=0;for _,err=range race([]ClassicSessionAction{score,alternative}){if err==nil{successes++}}
  if successes!=1{t.Fatal("conflicting score concurrency",successes)}
  scored,err:=s.Get(ctx,ids[0],first.ID);if err!=nil||scored.Sequence!=rolled.Sequence+1||scored.TurnSeat==nil||*scored.TurnSeat!=1{t.Fatal("double turn advance",err)}
  if err=json.Unmarshal(scored.PrivateView,&v);err!=nil||rsFilled(v.Cards[0])!=1{t.Fatal("duplicate scoring",err)}
  if err=s.VerifyRules(ctx,first.ID);err!=nil{t.Fatal("journal",err)}
  var moves,events,commands int
  if err=store.DB.QueryRowContext(ctx,"SELECT (SELECT count(*) FROM bg_account_social.classic_rule_moves WHERE session_id=$1),(SELECT count(*) FROM bg_account_social.classic_session_events WHERE session_id=$1),(SELECT count(*) FROM bg_account_social.classic_session_commands WHERE session_id=$1)",first.ID).Scan(&moves,&events,&commands);err!=nil||moves!=2||events!=3||commands!=2{t.Fatal("atomic journal cardinality",moves,events,commands,err)}
  history,err:=s.RollinStonedHistory(ctx,ids[4]);if err!=nil||len(history.Matches)!=0{t.Fatal("private history leak",err)}
  end:=ClassicSessionAction{RequestID:bc06ActionID(t),Action:"resign",ExpectedSequence:scored.Sequence+1}
  if _,err=s.Act(ctx,ids[4],first.ID,end);err==nil{t.Fatal("outsider resignation")}
  if _,err=s.Act(ctx,ids[0],first.ID,end);err!=nil{t.Fatal(err)}
  t.Logf("RS9 POSTGRES CONCURRENCY PASS seats=%d variant=%s",n,variant)
 }}
}
