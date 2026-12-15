//go:build account420_integration && rs9_acceptance

package social

import (
 "context"
 "encoding/json"
 "os"
 "runtime"
 "sort"
 "sync"
 "testing"
 "time"
)

func TestRS9ConcurrentCapacity(t *testing.T){
 if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("isolated PostgreSQL required")}
 store,h,_,_,_:=bg81IsolatedFixture(t,"198.51.100.245")
 a,e:=NewRollinStonedRulesAdapter();if e!=nil{t.Fatal(e)}
 s:=h.Sessions;s.Rules=func(game string)ClassicRule{if game==RollinStonedGameID{return a};return nil}
 if e=s.EnableBots(map[string]ClassicBotPolicies{RollinStonedGameID:NewRollinStonedBotPolicies()});e!=nil{t.Fatal(e)}
 store.DB.SetMaxOpenConns(12);store.DB.SetMaxIdleConns(4)
 ctx,cancel:=context.WithTimeout(context.Background(),12*time.Minute);defer cancel()
 type match struct{id,variant string;players []string;actions,bots int}
 matches:=make([]match,4)
 for i,variant:=range []string{"classic","double","triple","deluxe"}{
  n:=[]int{2,3,4,4}[i];players:=make([]string,n)
  for j:=range players{players[j],e=newID();if e!=nil{t.Fatal(e)};if e=store.EnsureMember(ctx,players[j]);e!=nil{t.Fatal(e)}}
  room,err:=s.Rooms.CreateWithFormat(ctx,players[0],RollinStonedGameID,"public",n,variant);if err!=nil{t.Fatal(err)}
  for j:=1;j<n;j++{change:=RoomChange{Action:"join",Seat:j,ExpectedRevision:room.Revision};actor:=players[j];if j==n-1{change.Action="bot";change.Difficulty=[]string{"easy","medium","hard","hard"}[i];actor=players[0]};room,err=s.Rooms.Change(ctx,actor,room.ID,change);if err!=nil{t.Fatal(err)}}
  first,err:=s.Start(ctx,players[0],room.ID);if err!=nil{t.Fatal(err)};matches[i]=match{id:first.ID,variant:variant,players:players}
 }
 runtime.GC();var baseline runtime.MemStats;runtime.ReadMemStats(&baseline);baseTasks:=runtime.NumGoroutine()
 started:=time.Now();var wg sync.WaitGroup;var mu sync.Mutex;var samples []float64
 for i:=range matches{wg.Add(1);go func(i int){defer wg.Done();m:=&matches[i]
  for m.actions<48{
   if ctx.Err()!=nil{t.Error(ctx.Err());return}
   before,err:=s.Get(ctx,m.players[0],m.id);if err!=nil||before.TurnSeat==nil||before.Status!="active"{t.Error("active match",err);return}
   seat:=*before.TurnSeat
   if seat==len(m.players)-1{
    moved,err:=s.RunBotTurn(ctx,m.id);if err!=nil{t.Error("bot deadline",err);return};if !moved{select{case <-ctx.Done():return;case <-time.After(250*time.Millisecond):};continue};m.bots++
   }else{
    var raw json.RawMessage;if err=store.DB.QueryRowContext(ctx,"SELECT engine_state FROM bg_account_social.classic_sessions WHERE id=$1",m.id).Scan(&raw);err!=nil{t.Error(err);return}
    legal,err:=a.LegalActions(raw,seat);if err!=nil||len(legal)==0{t.Error("legal",err);return}
    chosen:=legal[0];for _,option:=range legal{var v rsMove;if json.Unmarshal(option,&v)==nil&&v.Type=="score"{chosen=option;break}}
    request,err:=newID();if err!=nil{t.Error(err);return}
    now:=time.Now();next,err:=s.Act(ctx,m.players[seat],m.id,ClassicSessionAction{RequestID:request,Action:"move",ExpectedSequence:before.Sequence+1,Move:chosen});duration:=float64(time.Since(now))/float64(time.Millisecond)
    if err!=nil||next.Sequence!=before.Sequence+1{t.Error("human action",err);return};mu.Lock();samples=append(samples,duration);mu.Unlock()
   }
   after,err:=s.Get(ctx,m.players[0],m.id);if err!=nil||after.Sequence!=before.Sequence+1{t.Error("sequence continuity",err);return};m.actions++
  }
 }(i)}
 done:=make(chan struct{});go func(){wg.Wait();close(done)}();ticker:=time.NewTicker(20*time.Millisecond);peak:=baseline.HeapAlloc;peakDB:=0
 sample:for{select{case <-done:break sample;case <-ticker.C:var mem runtime.MemStats;runtime.ReadMemStats(&mem);if mem.HeapAlloc>peak{peak=mem.HeapAlloc};if n:=store.DB.Stats().InUse;n>peakDB{peakDB=n}}};ticker.Stop()
 for _,m:=range matches{if m.actions!=48||m.bots<2{t.Fatal("insufficient workload",m.variant,m.actions,m.bots)};if e=s.VerifyRules(ctx,m.id);e!=nil{t.Fatal(e)}
  var moves,events,commands int;if e=store.DB.QueryRowContext(ctx,"SELECT (SELECT count(*) FROM bg_account_social.classic_rule_moves WHERE session_id=$1),(SELECT count(*) FROM bg_account_social.classic_session_events WHERE session_id=$1),(SELECT count(*) FROM bg_account_social.classic_session_commands WHERE session_id=$1)",m.id).Scan(&moves,&events,&commands);e!=nil||moves!=48||events!=49||commands!=48-m.bots{t.Fatal("journal cardinality",m.variant,moves,events,commands,e)}
  last,err:=s.Get(ctx,m.players[0],m.id);if err!=nil{t.Fatal(err)};request,err:=newID();if err!=nil{t.Fatal(err)};if _,err=s.Act(ctx,m.players[0],m.id,ClassicSessionAction{RequestID:request,Action:"resign",ExpectedSequence:last.Sequence+1});err!=nil{t.Fatal(err)}
  t.Logf("RS9 CAPACITY PASS variant=%s actions=%d botActions=%d",m.variant,m.actions,m.bots)
 }
 var active int;if e=store.DB.QueryRowContext(ctx,"SELECT count(*) FROM bg_account_social.classic_rooms WHERE game_id=$1 AND status IN ('open','ready','in_game')",RollinStonedGameID).Scan(&active);e!=nil||active!=0{t.Fatal("room cleanup",active,e)}
 if len(samples)<20{t.Fatal("insufficient samples")};sort.Float64s(samples);p95:=samples[(95*len(samples)+99)/100-1];runtime.GC();var retained runtime.MemStats;runtime.ReadMemStats(&retained)
 report:=map[string]any{"matches":4,"actions":192,"elapsedMs":time.Since(started).Milliseconds(),"peakHeap":peak,"peakDB":peakDB,"retainedHeap":retained.HeapAlloc,"humanP95Ms":p95,"humanSamples":len(samples),"goroutines":runtime.NumGoroutine()}
 raw,_:=json.Marshal(report);t.Logf("RS9 CAPACITY JSON %s",raw)
 if peak>128<<20||peakDB>9||retained.HeapAlloc>baseline.HeapAlloc+32<<20||runtime.NumGoroutine()>baseTasks+32||p95>250{t.Fatal("resource headroom exceeded")}
}
