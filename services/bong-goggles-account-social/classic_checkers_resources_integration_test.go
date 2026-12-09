//go:build account420_integration

package social

import (
 "context"
 "encoding/json"
 "sync"
 "testing"
 "time"
)

func TestCheckersResourcePostgresRecovery(t *testing.T){
 store,h,host,_:=bc06Fixture(t,"198.51.100.203")
 a,e:=NewCheckersRulesAdapter();if e!=nil{t.Fatal(e)}
 resolve:=func(game string)ClassicRule{if game=="checkers"{return a};return nil}
 policies:=map[string]ClassicBotPolicies{"checkers":NewCheckersBotPolicies()}
 h.Sessions.Rules=resolve
 if e=h.Sessions.EnableBots(policies);e!=nil{t.Fatal(e)}
 room:=bc05Create(t,h,host,"checkers","private",2)
 status,room:=bc05Change(t,h,host,room.ID,room.Revision,1,"bot",map[string]any{"difficulty":"hard"})
 if status!=200||room.Status!="ready"{t.Fatal("bot room",status,room)}
 match,e:=h.Sessions.startWithClock(context.Background(),memberA,room.ID,"timed");if e!=nil{t.Fatal(e)}
 ctx:=context.Background()
 if w:=bc06Act(t,h,host,match.ID,"move",2,map[string]any{"type":"move","from":17,"to":24},bc06ActionID(t));w.Code!=200{t.Fatal(w.Code,w.Body.String())}
 restarted,e:=NewClassicSessions(store,h.Rooms,resolve);if e!=nil{t.Fatal(e)}
 if e=restarted.EnableBots(policies);e!=nil{t.Fatal(e)}
 // A separate transaction represents an interrupted worker holding the
 // replica-wide admission lock. No competing worker may advance the journal.
 tx,e:=store.DB.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)}
 defer tx.Rollback()
 var acquired bool
 if e=tx.QueryRowContext(ctx,"SELECT pg_try_advisory_xact_lock(420032,1)").Scan(&acquired);e!=nil||!acquired{t.Fatal("lock",e)}
 if moved,e:=restarted.runBotTurn(ctx,match.ID,2);e!=nil||moved{t.Fatal("contending worker executed",moved,e)}
 if e=tx.Rollback();e!=nil{t.Fatal(e)}
 cancelled,cancel:=context.WithCancel(ctx);cancel()
 if moved,e:=restarted.runBotTurn(cancelled,match.ID,2);e==nil||moved{t.Fatal("cancelled worker executed",moved,e)}
 var wg sync.WaitGroup
 results:=make(chan bool,2);errs:=make(chan error,2)
 for _,worker:=range []*ClassicSessions{h.Sessions,restarted}{
  wg.Add(1);go func(s *ClassicSessions){defer wg.Done();m,e:=s.runBotTurn(ctx,match.ID,2);results<-m;errs<-e}(worker)
 }
 wg.Wait();close(results);close(errs)
 count:=0;for m:=range results{if m{count++}}
 for e:=range errs{if e!=nil{t.Fatal(e)}}
 if count!=1{t.Fatal("duplicate or missing recovered turn",count)}
 if moved,e:=restarted.runBotTurn(ctx,match.ID,2);e!=nil||moved{t.Fatal("stale sequence executed",moved,e)}
 if e=restarted.VerifyRules(ctx,match.ID);e!=nil{t.Fatal("journal",e)}
 var seq int64
 if e=store.DB.QueryRow("SELECT sequence FROM bg_account_social.classic_sessions WHERE id=$1",match.ID).Scan(&seq);e!=nil||seq!=3{t.Fatal("sequence",seq,e)}
 // Abandoned human turn: preserve the journal metadata when aging the
 // synthetic deadline, then use the actual lifecycle sweeper.
 tx,e=store.DB.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)}
 defer tx.Rollback()
 var due time.Time
 if e=tx.QueryRow("UPDATE bg_account_social.classic_sessions SET turn_deadline=clock_timestamp()-interval '5 seconds' WHERE id=$1 RETURNING turn_deadline",match.ID).Scan(&due);e!=nil{t.Fatal(e)}
 encoded,e:=json.Marshal(due);if e!=nil{t.Fatal(e)}
 if _,e=tx.Exec("UPDATE bg_account_social.classic_session_events SET public_state=jsonb_set(public_state,'{deadline}',$2::jsonb) WHERE session_id=$1 AND sequence=3",match.ID,string(encoded));e!=nil{t.Fatal(e)}
 if e=tx.Commit();e!=nil{t.Fatal(e)}
 if n,e:=restarted.SweepBots(ctx);e!=nil||n!=0{t.Fatal("abandoned human turn searched",n,e)}
 if _,e=restarted.Sweep(ctx);e!=nil{t.Fatal(e)}
 final,e:=restarted.Get(ctx,memberA,match.ID)
 if e!=nil||final.Status!="timed_out"||final.Sequence!=4{t.Fatal("abandoned lifecycle",final,e)}
 if n,e:=restarted.SweepBots(ctx);e!=nil||n!=0{t.Fatal("terminal session scheduled",n,e)}
 if e=restarted.VerifyRules(ctx,match.ID);e!=nil{t.Fatal("expired journal",e)}
 var moves int
 if e=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.classic_rule_moves WHERE session_id=$1",match.ID).Scan(&moves);e!=nil||moves!=2{t.Fatal("unexpected journal moves",moves,e)}
}
