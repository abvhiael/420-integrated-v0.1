//go:build account420_integration

package social

import (
 "context"
 "database/sql"
 "encoding/json"
 "net/http"
 "os"
 "os/exec"
 "runtime"
 "sync"
 "testing"
 "time"
)

// The child is deliberately killed after a committed command. It uses the
// actual persistent session service, not a synthetic database record.
func TestCK74CrashWorker(t *testing.T){
 if os.Getenv("CK74_CRASH_WORKER")!="1"{return}
 db,e:=sql.Open("postgres",os.Getenv("ACCOUNT420_TEST_DSN"));if e!=nil{t.Fatal(e)}
 defer db.Close()
 if e=db.PingContext(context.Background());e!=nil{t.Fatal(e)}
 store,e:=NewStore(db);if e!=nil{t.Fatal(e)}
 if e=store.Ready(context.Background());e!=nil{t.Fatal(e)}
 a,e:=NewCheckersRulesAdapter();if e!=nil{t.Fatal(e)}
 rooms,e:=NewClassicRooms(store);if e!=nil{t.Fatal(e)}
 svc,e:=NewClassicSessions(store,rooms,func(game string)ClassicRule{if game=="checkers"{return a};return nil});if e!=nil{t.Fatal(e)}
 if e=svc.EnableBots(map[string]ClassicBotPolicies{"checkers":NewCheckersBotPolicies()});e!=nil{t.Fatalf("restore Checkers bot registration: %v",e)}
 var cmd ClassicSessionAction
 if e=json.Unmarshal([]byte(os.Getenv("CK74_COMMAND")),&cmd);e!=nil{t.Fatal(e)}
 if _,e=svc.Act(context.Background(),memberA,os.Getenv("CK74_MATCH"),cmd);e!=nil{t.Fatalf("commit recovered human command: %v",e)}
 if e=os.WriteFile(os.Getenv("CK74_READY"),[]byte("committed"),0600);e!=nil{t.Fatal(e)}
 time.Sleep(5*time.Minute)
}

func TestCK74MixedPersistentMemory(t *testing.T){
 if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("PostgreSQL required")}
 store,h,host,_ ,broker:=bc06FixtureWithBroker(t,"198.51.100.249")
 ctx,cancel:=context.WithTimeout(context.Background(),10*time.Minute);defer cancel()
 chess,e:=NewChessRulesAdapter();if e!=nil{t.Fatal(e)}
 crib,e:=NewCribbageRulesAdapter();if e!=nil{t.Fatal(e)}
 salad,e:=NewProductionWordSaladRulesAdapter();if e!=nil{t.Fatal(e)}
 ck,e:=NewCheckersRulesAdapter();if e!=nil{t.Fatal(e)}
 sp,e:=NewWordSaladBotPolicies(salad);if e!=nil{t.Fatal(e)}
 adapters:=map[string]*RulesAdapter{"chess":chess,"cribbage":crib,"scrabble":salad,"checkers":ck}
 policies:=map[string]ClassicBotPolicies{"chess":NewChessBotPolicies(),"cribbage":NewCribbageBotPolicies(),"scrabble":sp,"checkers":NewCheckersBotPolicies()}
 resolve:=func(game string)ClassicRule{if a:=adapters[game];a!=nil{return a};return nil}
 h.Sessions.Rules=resolve;if e=h.Sessions.EnableBots(policies);e!=nil{t.Fatal(e)}
 games:=[]string{"chess","cribbage","scrabble","checkers"}
 matches:=make(map[string]string)
 history:=make(map[string][]string)
 startMatch:=func(t *testing.T,game string)string{
  t.Helper()
  var e error
  var room ClassicRoomView
  if game=="scrabble"{room,e=h.Rooms.CreateWithFormat(ctx,memberA,game,"private",2,"17:classic-salad:untimed");if e!=nil{t.Fatal(e)}}else{room=bc05Create(t,h,host,game,"private",2)}
  code,room:=bc05Change(t,h,host,room.ID,room.Revision,1,"bot",map[string]any{"difficulty":"medium"})
  if code!=200||room.Status!="ready"{t.Fatal(game,code,room)}
  return bc06Start(t,h,host,room.ID).ID
 }
 for _,game:=range games{
  matches[game]=startMatch(t,game)
  history[game]=[]string{matches[game]}
 }
 get:=func(t *testing.T,id string)ClassicSessionView{
  t.Helper();w:=request(h,"GET","/v1/classic-sessions/"+id,"",host)
  if w.Code!=http.StatusOK{t.Fatal("poll",w.Code,w.Body.String())}
  var p struct{Session ClassicSessionView};if e:=json.Unmarshal(w.Body.Bytes(),&p);e!=nil||p.Session.ID!=id{t.Fatal("session",e)}
  return p.Session
 }
 // Commit inside a separate process and kill it before the parent receives
 // an acknowledgement. Reuse the same authenticated cookie and command.
 id:=matches["checkers"];before:=r6Record(t,store,id)
 legal,e:=ck.LegalActions(before.State,0);if e!=nil{t.Fatal(e)}
 move:=ckBotFallback(legal);if move==nil{t.Fatal("no initial move")}
 cmd:=ClassicSessionAction{RequestID:bc06ActionID(t),Action:"move",ExpectedSequence:before.Sequence+1,Move:move}
 raw,e:=json.Marshal(cmd);if e!=nil{t.Fatal(e)}
 ready:=t.TempDir()+"/committed"
 child:=exec.CommandContext(ctx,os.Args[0],"-test.run=^TestCK74CrashWorker$","-test.v")
 child.Env=append(os.Environ(),"CK74_CRASH_WORKER=1","CK74_COMMAND="+string(raw),"CK74_MATCH="+id,"CK74_READY="+ready)
 child.Stdout=os.Stdout;child.Stderr=os.Stderr
 if e=child.Start();e!=nil{t.Fatal(e)}
 exited:=make(chan error,1)
 go func(){exited<-child.Wait();close(exited)}()
 defer func(){_ = child.Process.Kill();<-exited}()
 deadline:=time.NewTimer(90*time.Second);defer deadline.Stop()
 poll:=time.NewTicker(20*time.Millisecond);defer poll.Stop()
 waitReady:for{
  select{
  case err:=<-exited:t.Fatalf("crash worker exited before termination: %v",err)
  case <-deadline.C:t.Fatal("child did not commit before deadline")
  case <-ctx.Done():t.Fatal(ctx.Err())
  case <-poll.C:if _,err:=os.Stat(ready);err==nil{break waitReady}else if !os.IsNotExist(err){t.Fatal(err)}
  }
 }
 if e=child.Process.Kill();e!=nil{t.Fatal(e)}
 if e=<-exited;e==nil{t.Fatal("child was not terminated")} 
 cold,e:=NewClassicSessions(store,h.Rooms,resolve);if e!=nil{t.Fatal(e)}
 if e=cold.EnableBots(policies);e!=nil{t.Fatal(e)};h.Sessions=cold
 w:=bc06Act(t,h,host,id,"move",cmd.ExpectedSequence,cmd.Move,cmd.RequestID)
 if w.Code!=200||get(t,id).Sequence!=cmd.ExpectedSequence{t.Fatal("lost or duplicated crash command",w.Code,w.Body.String())}
 broker.mu.Lock();broker.offline=true;broker.mu.Unlock()
 if w=request(h,"GET","/v1/me","",host);w.Code!=503{t.Fatal("temporary auth outage",w.Code)}
 broker.mu.Lock();broker.offline=false;broker.mu.Unlock()
 if w=request(h,"GET","/v1/me","",host);w.Code!=200{t.Fatal("unnecessary sign-in",w.Code)}
 runtime.GC();var base runtime.MemStats;runtime.ReadMemStats(&base);goroutines:=runtime.NumGoroutine()
 t.Logf("CK74 baseline heap=%d sys=%d goroutines=%d",base.HeapAlloc,base.Sys,goroutines)
 peak:=base.HeapAlloc;peakTasks:=goroutines
 totals:=map[string]int{};bots:=map[string]int{}
 for round:=0;round<6;round++{
  bc15AdvanceRateWindow(t,store)
  var wg sync.WaitGroup
  start:=make(chan struct{})
  for _,game:=range games{game:=game;wg.Add(1);go func(){defer wg.Done();<-start
   t.Run(game+"-batch-"+string(rune('0'+round)),func(t *testing.T){
    muCK74.Lock();id:=matches[game];muCK74.Unlock();a:=adapters[game]
    for step:=0;step<6;step++{
     if ctx.Err()!=nil{t.Fatal(ctx.Err())}
     if w:=request(h,"GET","/v1/me","",host);w.Code!=200{t.Fatal("auth poll",w.Code)}
     view:=get(t,id)
     if view.Status!="active"{
      if view.Status!="finished"{t.Fatal("unexpected terminal status",game,view.Status)}
      if e:=cold.VerifyRules(ctx,id);e!=nil{t.Fatal("completed match replay",game,e)}
      // A valid early finish must not reduce the concurrent workload.
      // Start a new server-owned match instead of skipping later actions.
      id=startMatch(t,game)
      muCK74.Lock();matches[game]=id;history[game]=append(history[game],id);muCK74.Unlock()
      view=get(t,id)
      if view.Status!="active"{t.Fatal("replacement match inactive",game,view.Status)}
     }
     rec:=r6Record(t,store,id);if rec.Sequence!=view.Sequence||rec.TurnSeat==nil{t.Fatal("snapshot mismatch")}
     if *rec.TurnSeat==1{
      moved,e:=cold.RunBotTurn(ctx,id);if e!=nil||!moved{t.Fatal("bot turn",e)}
      // Each game has a single worker; all four workers execute concurrently.
      // Store counters only after joining through synchronized updates.
      muCK74.Lock();bots[game]++;muCK74.Unlock()
     }else{
      // The human driver selects a real legal action, not a timed AI
      // search. Production computer turns still use RunBotTurn and its
      // unchanged difficulty-specific cost and wall-clock limits.
      options,e:=a.LegalActions(rec.State,0);if e!=nil{t.Fatal("legal human actions",e)}
      var move json.RawMessage
      for _,option:=range options{
       var action struct{Type string}
       if e=json.Unmarshal(option,&action);e!=nil{t.Fatal("invalid legal action",e)}
       switch game{
       case "chess","checkers":
        if action.Type=="move"{move=option}
       case "cribbage":
        if action.Type=="discard"||action.Type=="cut"||action.Type=="play"||action.Type=="go"{move=option}
       case "scrabble":
        if action.Type=="place"{move=option}else if move==nil&&(action.Type=="exchange"||action.Type=="pass"){move=option}
       }
       if move!=nil&&(game!="scrabble"||action.Type=="place"){break}
      }
      if move==nil{t.Fatal("no legal gameplay action",game)}
      rid:=bc06ActionID(t)
      reply:=bc06Act(t,h,host,id,"move",rec.Sequence+1,move,rid)
      if reply.Code!=200{t.Fatal("human command",reply.Code,reply.Body.String())}
      retry:=bc06Act(t,h,host,id,"move",rec.Sequence+1,move,rid)
      if retry.Code!=200{t.Fatal("idempotent retry",retry.Code,retry.Body.String())}
     }
     if after:=get(t,id);after.Sequence!=rec.Sequence+1{t.Fatal("lost or duplicate move",after.Sequence,rec.Sequence)}
     muCK74.Lock();totals[game]++;muCK74.Unlock()
    }
   })
  }()}
  close(start)
  done:=make(chan struct{});go func(){wg.Wait();close(done)}()
  ticker:=time.NewTicker(25*time.Millisecond)
  sample:for{select{case <-done:break sample;case <-ticker.C:var m runtime.MemStats;runtime.ReadMemStats(&m);if m.HeapAlloc>peak{peak=m.HeapAlloc};if n:=runtime.NumGoroutine();n>peakTasks{peakTasks=n}}}
  ticker.Stop();runtime.GC();var m runtime.MemStats;runtime.ReadMemStats(&m)
  t.Logf("CK74 batch=%d heap=%d sys=%d goroutines=%d",round,m.HeapAlloc,m.Sys,runtime.NumGoroutine())
  if m.HeapAlloc>128<<20||m.HeapAlloc>base.HeapAlloc+32<<20||runtime.NumGoroutine()>goroutines+32||len(ckBotSearchSlots)!=0{t.Fatal("retained resources exceeded")}
 }
 for _,game:=range games{
  if totals[game]!=36||bots[game]<2{t.Fatal("insufficient sustained gameplay",game,totals[game],bots[game])}
  var allMoves int64
  for _,id:=range history[game]{
   if e=cold.VerifyRules(ctx,id);e!=nil{t.Fatal("journal recovery",game,e)}
   view:=get(t,id);var moves int64
   if e=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.classic_rule_moves WHERE session_id=$1",id).Scan(&moves);e!=nil||moves!=view.Sequence-1{t.Fatal("journal cardinality",game,moves,view.Sequence,e)}
   allMoves+=moves
  }
  expected:=int64(totals[game]);if game=="checkers"{expected++}
  if allMoves!=expected{t.Fatal("aggregate journal cardinality",game,allMoves,expected)}
  t.Logf("CK74 game=%s actions=%d computer=%d matches=%d journalMoves=%d",game,totals[game],bots[game],len(history[game]),allMoves)
 }
 t.Logf("CK74 peak sampled heap=%d peak goroutines=%d",peak,peakTasks)
}
var muCK74 sync.Mutex
