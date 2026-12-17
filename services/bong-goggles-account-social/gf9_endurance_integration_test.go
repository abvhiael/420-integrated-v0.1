//go:build account420_integration && gf9_acceptance

package social

import (
 "context"
 "encoding/json"
 "fmt"
 "os"
 "runtime"
 "sort"
 "sync"
 "testing"
 "time"
)

func TestGF9EnduranceCapacity(t *testing.T){
 if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("isolated PostgreSQL required")}
 store,h,_,_,_:=bg81IsolatedFixture(t,"198.51.100.245")
 a,e:=NewGoFishRulesAdapter();if e!=nil{t.Fatal(e)}
 s:=h.Sessions;s.Rules=func(game string)ClassicRule{if game==GoFishGameID{return a};return nil}
 if e=s.EnableBots(map[string]ClassicBotPolicies{GoFishGameID:NewGoFishBotPolicies()});e!=nil{t.Fatal(e)}
 store.DB.SetMaxOpenConns(12);store.DB.SetMaxIdleConns(4)
 ctx,cancel:=context.WithTimeout(context.Background(),15*time.Minute);defer cancel()
 type match struct{id,variant string;players []string;actions,bots,segmentActions,segmentBots,completed int}
 matches:=make([]match,4)
 for i,variant:=range []string{"best-of-3","best-of-3","best-of-5","best-of-5"}{
  n:=[]int{2,3,4,4}[i];players:=make([]string,n)
  for j:=range players{players[j],e=newID();if e!=nil{t.Fatal(e)};if e=store.EnsureMember(ctx,players[j]);e!=nil{t.Fatal(e)}}
  matches[i]=match{variant:variant,players:players}
 }
 startMatch:=func(m *match,i int)error{
  n:=len(m.players)
  room,err:=s.Rooms.CreateWithFormat(ctx,m.players[0],GoFishGameID,"public",n,m.variant);if err!=nil{return err}
  for j:=1;j<n;j++{change:=RoomChange{Action:"join",Seat:j,ExpectedRevision:room.Revision};actor:=m.players[j];if j==n-1{change.Action="bot";change.Difficulty=[]string{"easy","medium","hard","hard"}[i];actor=m.players[0]};room,err=s.Rooms.Change(ctx,actor,room.ID,change);if err!=nil{return err}}
  first,err:=s.Start(ctx,m.players[0],room.ID);if err!=nil{return err};m.id=first.ID;m.segmentActions=0;m.segmentBots=0;return nil
 }
 for i:=range matches{if e=startMatch(&matches[i],i);e!=nil{t.Fatal(e)}}
 finishMatch:=func(m *match)error{
  if err:=s.VerifyRules(ctx,m.id);err!=nil{return err}
  var moves,events,commands int
  if err:=store.DB.QueryRowContext(ctx,"SELECT (SELECT count(*) FROM bg_account_social.classic_rule_moves WHERE session_id=$1),(SELECT count(*) FROM bg_account_social.classic_session_events WHERE session_id=$1),(SELECT count(*) FROM bg_account_social.classic_session_commands WHERE session_id=$1)",m.id).Scan(&moves,&events,&commands);err!=nil{return err}
  if moves!=m.segmentActions||events!=m.segmentActions+1||commands!=m.segmentActions-m.segmentBots{return fmt.Errorf("journal cardinality %s moves=%d events=%d commands=%d",m.id,moves,events,commands)}
  last,err:=s.Get(ctx,m.players[0],m.id);if err!=nil{return err};if last.Status=="active"{request,err:=newID();if err!=nil{return err};if _,err=s.Act(ctx,m.players[0],m.id,ClassicSessionAction{RequestID:request,Action:"resign",ExpectedSequence:last.Sequence+1});err!=nil{return err}}
  m.completed++;return nil
 }
 runtime.GC();var baseline runtime.MemStats;runtime.ReadMemStats(&baseline);baseTasks:=runtime.NumGoroutine()
 started:=time.Now();var wg sync.WaitGroup;var mu sync.Mutex;var samples []float64
 for i:=range matches{wg.Add(1);go func(i int){defer wg.Done();m:=&matches[i]
  for m.actions<240{
   if ctx.Err()!=nil{t.Error(ctx.Err());return}
   before,err:=s.Get(ctx,m.players[0],m.id);if err!=nil{t.Error("get match",err);return};if before.Status!="active"{if before.Status!="finished"{t.Error("unexpected terminal",before.Status);return};if err=finishMatch(m);err!=nil{t.Error(err);return};if err=startMatch(m,i);err!=nil{t.Error(err);return};continue};if before.TurnSeat==nil{t.Error("missing turn");return}
   seat:=*before.TurnSeat
   if seat==len(m.players)-1{
    var last time.Time;if err=store.DB.QueryRowContext(ctx,"SELECT updated_at FROM bg_account_social.classic_sessions WHERE id=$1",m.id).Scan(&last);err!=nil{t.Error(err);return};moved,err:=s.RunBotTurn(ctx,m.id);if err!=nil{t.Error("bot deadline",err);return};if !moved{select{case <-ctx.Done():return;case <-time.After(250*time.Millisecond):};continue};var committed time.Time;if err=store.DB.QueryRowContext(ctx,"SELECT updated_at FROM bg_account_social.classic_sessions WHERE id=$1",m.id).Scan(&committed);err!=nil{t.Error(err);return};if committed.Sub(last)<1500*time.Millisecond{t.Error("bot advanced before pacing deadline",committed.Sub(last));return};m.bots++;m.segmentBots++
   }else{
    var raw json.RawMessage;if err=store.DB.QueryRowContext(ctx,"SELECT engine_state FROM bg_account_social.classic_sessions WHERE id=$1",m.id).Scan(&raw);err!=nil{t.Error(err);return}
    legal,err:=a.LegalActions(raw,seat);if err!=nil||len(legal)==0{t.Error("legal",err);return}
    chosen:=legal[m.actions%len(legal)]
    request,err:=newID();if err!=nil{t.Error(err);return}
    now:=time.Now();next,err:=s.Act(ctx,m.players[seat],m.id,ClassicSessionAction{RequestID:request,Action:"move",ExpectedSequence:before.Sequence+1,Move:chosen});duration:=float64(time.Since(now))/float64(time.Millisecond)
    if err!=nil||next.Sequence!=before.Sequence+1{t.Error("human action",err);return};mu.Lock();samples=append(samples,duration);mu.Unlock()
   }
   after,err:=s.Get(ctx,m.players[0],m.id);if err!=nil||after.Sequence!=before.Sequence+1{t.Error("sequence continuity",err);return};m.actions++;m.segmentActions++
  }
 }(i)}
 done:=make(chan struct{});go func(){wg.Wait();close(done)}();ticker:=time.NewTicker(20*time.Millisecond);peak:=baseline.HeapAlloc;peakDB:=0
 sample:for{select{case <-done:break sample;case <-ticker.C:var mem runtime.MemStats;runtime.ReadMemStats(&mem);if mem.HeapAlloc>peak{peak=mem.HeapAlloc};if n:=store.DB.Stats().InUse;n>peakDB{peakDB=n}}};ticker.Stop()
 for i:=range matches{m:=&matches[i];if m.actions!=240||m.bots<2{t.Fatal("insufficient workload",m.variant,m.actions,m.bots)};if e=finishMatch(m);e!=nil{t.Fatal(e)}
  t.Logf("GF9 ENDURANCE PASS variant=%s actions=%d botActions=%d completedSessions=%d",m.variant,m.actions,m.bots,m.completed)
 }
 var active int;if e=store.DB.QueryRowContext(ctx,"SELECT count(*) FROM bg_account_social.classic_rooms WHERE game_id=$1 AND status IN ('open','ready','in_game')",GoFishGameID).Scan(&active);e!=nil||active!=0{t.Fatal("room cleanup",active,e)}
 if len(samples)<20{t.Fatal("insufficient samples")};sort.Float64s(samples);p95:=samples[(95*len(samples)+99)/100-1];runtime.GC();var retained runtime.MemStats;runtime.ReadMemStats(&retained)
 report:=map[string]any{"matches":4,"actions":960,"elapsedMs":time.Since(started).Milliseconds(),"peakHeap":peak,"peakDB":peakDB,"retainedHeap":retained.HeapAlloc,"humanP95Ms":p95,"humanSamples":len(samples),"goroutines":runtime.NumGoroutine()}
 raw,_:=json.Marshal(report);t.Logf("GF9 ENDURANCE JSON %s",raw)
 if time.Since(started)<90*time.Second{t.Fatal("endurance too short")};if peak>128<<20||peakDB>9||retained.HeapAlloc>baseline.HeapAlloc+32<<20||runtime.NumGoroutine()>baseTasks+32||p95>=500{t.Fatal("resource headroom exceeded")}
}
