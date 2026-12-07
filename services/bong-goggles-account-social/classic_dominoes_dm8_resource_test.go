package social

import (
 "context"
 "database/sql"
 "encoding/json"
 "os"
 "runtime"
 "sync"
 "testing"
 "time"
 _ "github.com/lib/pq"
)

func TestDM8ConcurrentResource(t *testing.T){
 dsn:=os.Getenv("DM6_DATABASE_URL");if dsn==""{t.Skip("DM6_DATABASE_URL required")}
 ctx,cancel:=context.WithTimeout(context.Background(),8*time.Minute);defer cancel()
 db,e:=sql.Open("postgres",dsn);if e!=nil{t.Fatal(e)};defer db.Close()
 db.SetMaxOpenConns(12);db.SetMaxIdleConns(4)
 if e=Migrate(ctx,db);e!=nil{t.Fatal(e)}
 store,e:=NewStore(db);if e!=nil{t.Fatal(e)}
 rooms,e:=NewClassicRooms(store);if e!=nil{t.Fatal(e)}
 adapter,e:=NewDominoesRulesAdapter();if e!=nil{t.Fatal(e)}
 sessions,e:=NewClassicSessions(store,rooms,func(game string)ClassicRule{if game==DominoesGameID{return adapter};return nil});if e!=nil{t.Fatal(e)}
 type match struct{id string; actors []string}
 matches:=make([]match,4)
 for i:=range matches{
  n:=2+i%3;ids:=make([]string,n)
  for j:=range ids{ids[j],e=newID();if e!=nil{t.Fatal(e)};if e=store.EnsureMember(ctx,ids[j]);e!=nil{t.Fatal(e)}}
  format:="draw:individual:250";if n==4{format="all-fives:partnerships:250"}
  room,e:=rooms.CreateWithFormat(ctx,ids[0],DominoesGameID,"public",n,format);if e!=nil{t.Fatal(e)}
  for j:=1;j<n;j++{room,e=rooms.Change(ctx,ids[j],room.ID,RoomChange{Action:"join",Seat:j,ExpectedRevision:room.Revision});if e!=nil{t.Fatal(e)}}
  s,e:=sessions.Start(ctx,ids[0],room.ID);if e!=nil{t.Fatal(e)}
  matches[i]=match{s.ID,ids}
 }
 runtime.GC();var base runtime.MemStats;runtime.ReadMemStats(&base);baseG:=runtime.NumGoroutine()
 started:=time.Now()
 for batch:=0;batch<12;batch++{
  var wg sync.WaitGroup
  for _,m:=range matches{m:=m;wg.Add(1);go func(){defer wg.Done()
   for step:=0;step<4;step++{
    s,e:=sessions.Get(ctx,m.actors[0],m.id);if e!=nil||s.TurnSeat==nil{t.Error("read/turn",e);return}
    seat:=*s.TurnSeat
    var raw json.RawMessage;if e=db.QueryRowContext(ctx,"SELECT engine_state FROM bg_account_social.classic_sessions WHERE id=$1",m.id).Scan(&raw);e!=nil{t.Error(e);return}
    legal,e:=adapter.LegalActions(raw,seat);if e!=nil||len(legal)==0{t.Error("legal",e);return}
    id,e:=newID();if e!=nil{t.Error(e);return};other,e:=newID();if e!=nil{t.Error(e);return}
    cmd:=ClassicSessionAction{RequestID:id,ExpectedSequence:s.Sequence+1,Action:"move",Move:legal[0]}
    rival:=cmd;rival.RequestID=other
    // Distinct requests race at one sequence; identical requests may succeed
    // only as idempotent receipts, never as additional mutations.
    start:=make(chan struct{});results:=make(chan bool,2)
    for _,c:=range []ClassicSessionAction{cmd,rival}{c:=c;go func(){<-start;_,err:=sessions.Act(ctx,m.actors[seat],m.id,c);results<-err==nil}()}
    close(start);first,second:=<-results,<-results
    if first==second{t.Error("expected exactly one competing request to commit");return}
    winner:=cmd;if second&&!first{ /* result order is not command order; determine from durable command rows */ }
    var committed string;if e=db.QueryRowContext(ctx,"SELECT request_id FROM bg_account_social.classic_session_commands WHERE session_id=$1 AND sequence=$2",m.id,s.Sequence+1).Scan(&committed);e!=nil{t.Error(e);return}
    if committed==other{winner=rival}else if committed!=id{t.Error("unexpected command");return}
    again,e:=sessions.Act(ctx,m.actors[seat],m.id,winner);if e!=nil||again.Sequence!=s.Sequence+1{t.Error("idempotent recovery",e);return}
    altered:=winner;altered.Action="resign";altered.Move=nil
    if _,e=sessions.Act(ctx,m.actors[seat],m.id,altered);e==nil{t.Error("changed replay accepted");return}
    if _,e=sessions.Act(ctx,m.actors[(seat+1)%len(m.actors)],m.id,winner);e==nil{t.Error("cross-principal replay accepted");return}
   }
  }()}
  wg.Wait();if t.Failed(){t.FailNow()}
  runtime.GC();var now runtime.MemStats;runtime.ReadMemStats(&now)
  if now.HeapAlloc>base.HeapAlloc+(32<<20)||runtime.NumGoroutine()>baseG+32{t.Fatal("retained resource bound")}
  t.Logf("DM8 batch=%d heap=%d goroutines=%d pool=%+v",batch,now.HeapAlloc,runtime.NumGoroutine(),db.Stats())
 }
 for _,m:=range matches{
  if e=sessions.VerifyRules(ctx,m.id);e!=nil{t.Fatal("journal",e)}
  var moves,commands,events int
  if e=db.QueryRowContext(ctx,"SELECT (SELECT count(*) FROM bg_account_social.classic_rule_moves WHERE session_id=$1),(SELECT count(*) FROM bg_account_social.classic_session_commands WHERE session_id=$1),(SELECT count(*) FROM bg_account_social.classic_session_events WHERE session_id=$1)",m.id).Scan(&moves,&commands,&events);e!=nil{t.Fatal(e)}
  if moves!=48||commands!=48||events!=49{t.Fatal("atomic journal cardinality",moves,commands,events)}
 }
 t.Logf("DM8 PASS concurrentMatches=4 actions=192 elapsed=%s",time.Since(started))
}
