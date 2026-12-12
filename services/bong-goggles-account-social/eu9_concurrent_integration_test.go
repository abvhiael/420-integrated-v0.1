//go:build account420_integration

package social

import (
 "context"
 "encoding/json"
 "os"
 "runtime"
 "sort"
 "sync"
 "syscall"
 "testing"
 "time"
)

func TestEU9ConcurrentPersistentMatches(t *testing.T) {
 if os.Getenv("ACCOUNT420_TEST_DSN")=="" {t.Fatal("isolated PostgreSQL required")}
 store,h,a,_,_:=bg81IsolatedFixture(t,"198.51.100.247")
 adapter,e:=NewEuchreRulesAdapter();if e!=nil{t.Fatal(e)}
 h.Sessions.Rules=func(game string)ClassicRule{if game==EuchreGameID{return adapter};return nil}
 if e=h.Sessions.EnableBots(map[string]ClassicBotPolicies{EuchreGameID:NewEuchreBotPolicies()});e!=nil{t.Fatal(e)}
 store.DB.SetMaxOpenConns(12);store.DB.SetMaxIdleConns(4)
 ctx,cancel:=context.WithTimeout(context.Background(),8*time.Minute);defer cancel()
 type match struct{id,level string;actions,bots int}
 matches:=make([]match,4)
 for i,level:=range []string{"easy","medium","hard","hard"} {
  room:=bc05Create(t,h,a,EuchreGameID,"private",4)
  for seat:=1;seat<4;seat++{code,next:=bc05Change(t,h,a,room.ID,room.Revision,seat,"bot",map[string]any{"difficulty":level});if code!=200{t.Fatal("bot setup",code)};room=next}
  session:=bc06Start(t,h,a,room.ID);matches[i]=match{id:session.ID,level:level}
 }
 runtime.GC();var baseline runtime.MemStats;runtime.ReadMemStats(&baseline)
 var usageBefore,usageAfter syscall.Rusage
 if e=syscall.Getrusage(syscall.RUSAGE_SELF,&usageBefore);e!=nil{t.Fatal(e)}
 started:=time.Now();peak:=baseline.HeapAlloc;peakDB:=0;baseTasks:=runtime.NumGoroutine()
 var mu sync.Mutex;var samples []time.Duration
 var wg sync.WaitGroup
 for i:=range matches {i:=i;wg.Add(1);go func(){defer wg.Done()
  m:=&matches[i]
  for m.actions<48 {
   if ctx.Err()!=nil{t.Error(ctx.Err());return}
   before,err:=h.Sessions.Get(ctx,memberA,m.id);if err!=nil{t.Error(err);return}
   if before.Status!="active"||before.TurnSeat==nil{t.Error("early terminal",m.id,before.Status);return}
   if *before.TurnSeat!=0 {
    moved,err:=h.Sessions.RunBotTurn(ctx,m.id);if err!=nil{t.Error("bot",err);return}
    if !moved{select{case <-ctx.Done():t.Error(ctx.Err());return;case <-time.After(250*time.Millisecond):};continue}
    m.bots++
   }else{
    var view struct{Legal []euMove `json:"legal"`}
    if err=json.Unmarshal(before.PrivateView,&view);err!=nil||len(view.Legal)==0{t.Error("legal moves",err);return}
    move:=view.Legal[0];for _,candidate:=range view.Legal{if candidate.Type=="call"&&!candidate.Alone{move=candidate;break}}
    raw,_:=json.Marshal(move);command:=ClassicSessionAction{RequestID:bc06ActionID(t),Action:"move",ExpectedSequence:before.Sequence+1,Move:raw}
    now:=time.Now();after,err:=h.Sessions.Act(ctx,memberA,m.id,command);elapsed:=time.Since(now)
    if err!=nil||after.Sequence!=before.Sequence+1{t.Error("human action",err);return}
    mu.Lock();samples=append(samples,elapsed);mu.Unlock()
   }
   after,err:=h.Sessions.Get(ctx,memberA,m.id);if err!=nil||after.Sequence!=before.Sequence+1{t.Error("sequence continuity",err);return}
   m.actions++
  }
 }()}
 done:=make(chan struct{});go func(){wg.Wait();close(done)}()
 ticker:=time.NewTicker(20*time.Millisecond)
 sample:for{select{case <-done:break sample;case <-ticker.C:var mem runtime.MemStats;runtime.ReadMemStats(&mem);if mem.HeapAlloc>peak{peak=mem.HeapAlloc};if n:=store.DB.Stats().InUse;n>peakDB{peakDB=n}}};ticker.Stop()
 elapsed:=time.Since(started);if e=syscall.Getrusage(syscall.RUSAGE_SELF,&usageAfter);e!=nil{t.Fatal(e)}
 cpu:=float64(usageAfter.Utime.Sec-usageBefore.Utime.Sec+usageAfter.Stime.Sec-usageBefore.Stime.Sec)+float64(usageAfter.Utime.Usec-usageBefore.Utime.Usec+usageAfter.Stime.Usec-usageBefore.Stime.Usec)/1e6
 for _,m:=range matches{
  if m.actions!=48||m.bots<2{t.Fatal("insufficient workload",m)}
  if e=h.Sessions.VerifyRules(ctx,m.id);e!=nil{t.Fatal("journal verification",e)}
  var moves,events,commands int
  if e=store.DB.QueryRowContext(ctx,"SELECT (SELECT count(*) FROM bg_account_social.classic_rule_moves WHERE session_id=$1),(SELECT count(*) FROM bg_account_social.classic_session_events WHERE session_id=$1),(SELECT count(*) FROM bg_account_social.classic_session_commands WHERE session_id=$1)",m.id).Scan(&moves,&events,&commands);e!=nil{t.Fatal(e)}
  if moves!=48||events!=49||commands!=m.actions-m.bots{t.Fatal("journal cardinality",m,moves,events,commands)}
  t.Logf("EU9 concurrent match level=%s actions=%d bots=%d",m.level,m.actions,m.bots)
 }
 if len(samples)<20{t.Fatal("insufficient human action samples",len(samples))}
 sort.Slice(samples,func(i,j int)bool{return samples[i]<samples[j]});p95:=samples[(95*len(samples)+99)/100-1]
 runtime.GC();var retained runtime.MemStats;runtime.ReadMemStats(&retained)
 t.Logf("EU9 concurrentMatches=4 actions=192 elapsed=%s CPUSeconds=%.3f peakHeap=%d peakDB=%d retainedHeap=%d humanP95=%s",elapsed,cpu,peak,peakDB,retained.HeapAlloc,p95)
 if peak>128<<20||peakDB>9||retained.HeapAlloc>baseline.HeapAlloc+32<<20||runtime.NumGoroutine()>baseTasks+32||p95>250*time.Millisecond{t.Fatal("operating headroom exceeded")}
}
