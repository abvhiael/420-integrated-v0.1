//go:build account420_integration

package social
import("context";"encoding/json";"sync";"testing";"time")
func TestGO4PostgresHumanBotConcurrency(t *testing.T){
 for i,level:=range []string{"easy","medium","hard"}{t.Run(level,func(t *testing.T){
 store,h,host,_:=bc06Fixture(t,[]string{"198.51.100.202","198.51.100.203","198.51.100.204"}[i])
 adapter,e:=NewGoRulesAdapter();if e!=nil{t.Fatal(e)}
 resolve:=func(game string)ClassicRule{if game=="go"{return adapter};return nil}
 policies:=map[string]ClassicBotPolicies{"go":NewGoBotPolicies()}
 h.Sessions.Rules=resolve
 if e=h.Sessions.EnableBots(policies);e!=nil{t.Fatal(e)}
 room:=bc05Create(t,h,host,"go","public",2)
 status,ready:=bc05Change(t,h,host,room.ID,room.Revision,1,"bot",map[string]any{"difficulty":level});if status!=200||ready.Status!="ready"{t.Fatal(status,ready)}
 ctx:=context.Background();match,e:=h.Sessions.startWithClock(ctx,memberA,room.ID,[]string{"untimed","timed","untimed"}[i]);if e!=nil{t.Fatal(e)}
 if moved,e:=h.Sessions.RunBotTurn(ctx,match.ID);e!=nil||moved{t.Fatal("human turn consumed",moved,e)}
 w:=bc06Act(t,h,host,match.ID,"move",2,json.RawMessage(`{"type":"place","point":180}`),bc06ActionID(t));if w.Code!=200{t.Fatal(w.Code,w.Body.String())}
 if moved,e:=h.Sessions.RunBotTurn(ctx,match.ID);e!=nil||moved{t.Fatal("pacing",moved,e)}
 if _,e=store.DB.Exec("UPDATE bg_account_social.classic_sessions SET updated_at=clock_timestamp()-interval '2 seconds' WHERE id=$1",match.ID);e!=nil{t.Fatal(e)}
 restarted,e:=NewClassicSessions(store,h.Rooms,resolve);if e!=nil{t.Fatal(e)}
 if e=restarted.EnableBots(policies);e!=nil{t.Fatal(e)}
 var wg sync.WaitGroup;results:=make(chan bool,2);errs:=make(chan error,2)
 for _,worker:=range []*ClassicSessions{h.Sessions,restarted}{wg.Add(1);go func(s *ClassicSessions){defer wg.Done();m,e:=s.RunBotTurn(ctx,match.ID);results<-m;errs<-e}(worker)}
 wg.Wait();close(results);close(errs);for e:=range errs{if e!=nil{t.Fatal(e)}};count:=0;for m:=range results{if m{count++}};if count!=1{t.Fatal("duplicate or missing bot move",count)}
 current,e:=restarted.Get(ctx,memberA,match.ID);if e!=nil||current.Sequence!=3||current.TurnSeat==nil||*current.TurnSeat!=0{t.Fatal(current,e)}
 if (current.Deadline!=nil)!=(i==1){t.Fatal("clock profile lost")}
 if e=restarted.VerifyRules(ctx,match.ID);e!=nil{t.Fatal(e)}
 // The dedicated sweep, not just a direct invocation, must progress a
 // subsequent bot turn without consuming a human turn or resetting clocks.
 w=bc06Act(t,h,host,match.ID,"move",4,json.RawMessage(`{"type":"pass"}`),bc06ActionID(t));if w.Code!=200{t.Fatal(w.Code,w.Body.String())}
 if _,e=store.DB.Exec("UPDATE bg_account_social.classic_sessions SET updated_at=clock_timestamp()-interval '2 seconds' WHERE id=$1",match.ID);e!=nil{t.Fatal(e)}
 start:=time.Now();if _,e=restarted.SweepGoBots(ctx);e!=nil{t.Fatal(e)}
 later,e:=restarted.Get(ctx,memberA,match.ID);if e!=nil||later.Sequence!=5||later.TurnSeat==nil||*later.TurnSeat!=0{t.Fatal("dedicated sweep",later,e)}
 if (later.Deadline!=nil)!=(i==1){t.Fatal("clock profile lost on sweep")}
 t.Logf("dedicated sweep completed level=%s duration=%s",level,time.Since(start))
 if e=restarted.VerifyRules(ctx,match.ID);e!=nil{t.Fatal(e)}
 })}
}
