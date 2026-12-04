//go:build account420_integration

package social

import (
 "bytes"
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "net/http"
 "os"
 "runtime"
 "sync"
 "testing"
 "time"
)

func TestBG90AbandonedRoomCapacity(t *testing.T){
 if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("isolated PostgreSQL required")}
 store,h,a,b,_:=bg81IsolatedFixture(t,"198.51.100.246")
 ctx:=context.Background()
 abandoned:=bg73Room(t,h,a,"single","private")
 live:=bg73Room(t,h,a,"single","public")
 code,live:=bc05Change(t,h,b,live.ID,live.Revision,1,"join",nil);if code!=200{t.Fatal("join",code)}
 active:=bc06Start(t,h,a,live.ID)
 expired:=bg73Room(t,h,a,"single","public")
 code,expired=bc05Change(t,h,b,expired.ID,expired.Revision,1,"join",nil);if code!=200{t.Fatal("join",code)}
 ended:=bc06Start(t,h,a,expired.ID)
 // Advance the fixture deadline and its matching public metadata atomically.
 // This is an isolated disposable DB; production journal grants stay immutable.
 if _,e:=store.DB.Exec(`WITH expired AS (UPDATE bg_account_social.classic_sessions SET turn_deadline=clock_timestamp()-interval '5 seconds' WHERE id=$1 RETURNING id,sequence,turn_deadline) UPDATE bg_account_social.classic_session_events ev SET public_state=jsonb_set(ev.public_state,'{deadline}',to_jsonb(expired.turn_deadline)) FROM expired WHERE ev.session_id=expired.id AND ev.sequence=expired.sequence`,ended.ID);e!=nil{t.Fatal(e)}
 if e:=h.Sessions.Expire(ctx,ended.ID);e!=nil{t.Fatal(e)}
 if _,e:=store.DB.Exec("UPDATE bg_account_social.classic_rooms SET status='in_game' WHERE id=$1",expired.ID);e!=nil{t.Fatal(e)}
 if _,e:=store.DB.Exec("UPDATE bg_account_social.classic_rooms SET updated_at=clock_timestamp()-interval '31 minutes' WHERE id=$1",abandoned.ID);e!=nil{t.Fatal(e)}
 for i:=0;i<9;i++{if _,e:=h.Rooms.CreateWithFormat(ctx,memberA,"backgammon","private",2,"single");e!=nil{t.Fatal("recovered capacity",i,e)}}
 if _,e:=h.Rooms.CreateWithFormat(ctx,memberA,"backgammon","private",2,"single");!errors.Is(e,ErrConflict){t.Fatal("quota",e)}
 for id,want:=range map[string]string{abandoned.ID:"cancelled",live.ID:"in_game",expired.ID:"completed"}{var got string;if e:=store.DB.QueryRow("SELECT status FROM bg_account_social.classic_rooms WHERE id=$1",id).Scan(&got);e!=nil||got!=want{t.Fatal("room status",id,got,want,e)}}
 for id,want:=range map[string]string{active.ID:"active",ended.ID:"timed_out"}{var got string;if e:=store.DB.QueryRow("SELECT status FROM bg_account_social.classic_sessions WHERE id=$1",id).Scan(&got);e!=nil||got!=want{t.Fatal("session status",got,want,e)};if e:=h.Sessions.VerifyRules(ctx,id);e!=nil{t.Fatal("retained journal",e)}}
 t.Log("BG90 abandoned room cancelled, capacity reclaimed, active and expired journals preserved")
}

func TestBG90ResourceAndPersistence(t *testing.T){
 if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("isolated PostgreSQL required")}
 store,h,a,b,broker:=bg81IsolatedFixture(t,"198.51.100.245")
 db:=store.DB
 db.SetMaxOpenConns(12);db.SetMaxIdleConns(4);db.SetConnMaxLifetime(10*time.Minute)
 ctx,cancel:=context.WithTimeout(context.Background(),12*time.Minute);defer cancel()
 type match struct{id,level string;actions,bots int;botTime time.Duration}
 matches:=make([]match,4)
 for i,level:=range []string{"human","easy","medium","hard"}{
  visibility:="private";if level=="human"{visibility="public"}
  room:=bg73Room(t,h,a,"match-3",visibility)
  if level=="human"{code,r:=bc05Change(t,h,b,room.ID,room.Revision,1,"join",nil);if code!=200{t.Fatal("join",code)};room=r
  }else{code,r:=bc05Change(t,h,a,room.ID,room.Revision,1,"bot",map[string]any{"difficulty":level});if code!=200{t.Fatal("bot",code)};room=r}
  s:=bc06Start(t,h,a,room.ID);matches[i]=match{id:s.ID,level:level}
 }
 // Exhaust the actual configured pool, verify cancellation rather than
 // unbounded growth, then release and verify a fresh operation succeeds.
 held:=[]*sql.Conn{}
 for i:=0;i<12;i++{c,e:=db.Conn(ctx);if e!=nil{t.Fatal(e)};held=append(held,c)}
 short,stop:=context.WithTimeout(ctx,100*time.Millisecond)
 c,e:=db.Conn(short);stop();if e==nil{c.Close();t.Fatal("pool limit exceeded")}
 for _,c:=range held{c.Close()}
 if e=db.PingContext(ctx);e!=nil{t.Fatal("pool did not recover",e)}
 runtime.GC();var baseline runtime.MemStats;runtime.ReadMemStats(&baseline)
 baseTasks:=runtime.NumGoroutine()
 peak:=baseline.HeapAlloc;peakDB:=0
 started:=time.Now()
 for round:=0;round<12;round++{
  bg73AdvanceWindow(t,h)
  var wg sync.WaitGroup
  for i:=range matches{
   i:=i;wg.Add(1);go func(){defer wg.Done()
    t.Run(matches[i].level+"-batch",func(t *testing.T){
     m:=&matches[i]
     for step:=0;step<4;step++{
      if ctx.Err()!=nil{t.Fatal(ctx.Err())}
      before:=bg73Read(t,h,a,m.id)
      if before.Status!="active"{t.Fatal("unexpected early termination",before.Status)}
      if before.TurnSeat==nil{t.Fatal("missing turn")}
      actor:=a;if *before.TurnSeat==1{actor=b}
      if *before.TurnSeat==1&&m.level!="human"{
       now:=time.Now();ok,e:=h.Sessions.RunBotTurn(ctx,m.id);m.botTime+=time.Since(now)
       if e!=nil||!ok{t.Fatal("bot",e)};m.bots++
      }else{
       legal:=bg73Actions(t,h,actor,before);if len(legal)==0{t.Fatal("legal")}
       action:=legal[0]
       for _,raw:=range legal{var x backgammonDiceAction;if json.Unmarshal(raw,&x)!=nil{t.Fatal("action")};if x.Type!="double"&&x.Type!="drop"{action=raw;break}}
       id:=bc06ActionID(t)
       for retry:=0;retry<2;retry++{w:=bc06Act(t,h,actor,m.id,"move",before.Sequence+1,action,id);if w.Code!=200{t.Fatal("command",w.Code,w.Body.String())}}
      }
      after:=bg73Read(t,h,a,m.id);if after.Sequence!=before.Sequence+1{t.Fatal("sequence continuity")}
      m.actions++
     }
     // Reconnect with a cold verification cache and compare full projection.
     prior:=bg73Read(t,h,a,m.id)
     cold,e:=NewClassicSessions(store,h.Rooms,h.Sessions.Rules);if e!=nil{t.Fatal(e)}
     got,e:=cold.Get(ctx,memberA,m.id);if e!=nil||got.Sequence!=prior.Sequence||!bytes.Equal(got.PrivateView,prior.PrivateView){t.Fatal("cold recovery",e)}
     now:=time.Now();entries,next,high,e:=cold.BackgammonMoveHistory(ctx,memberA,m.id,0)
     if e!=nil||high!=got.Sequence||next>high||len(entries)==0{t.Fatal("history",e)}
     t.Logf("BG90 history level=%s sequence=%d entries=%d elapsed=%s",m.level,high,len(entries),time.Since(now))
    })
   }()
  }
  done:=make(chan struct{});go func(){wg.Wait();close(done)}()
  tick:=time.NewTicker(20*time.Millisecond)
  sample:for{select{case <-done:break sample;case <-tick.C:var m runtime.MemStats;runtime.ReadMemStats(&m);if m.HeapAlloc>peak{peak=m.HeapAlloc};if n:=db.Stats().InUse;n>peakDB{peakDB=n}}}
  tick.Stop()
  runtime.GC();var m runtime.MemStats;runtime.ReadMemStats(&m)
  t.Logf("BG90 batch=%d retainedHeap=%d goroutines=%d pool=%+v",round,m.HeapAlloc,runtime.NumGoroutine(),db.Stats())
  if m.HeapAlloc>baseline.HeapAlloc+32<<20||runtime.NumGoroutine()>baseTasks+32{t.Fatal("retained resources exceeded")}
 }
 broker.mu.Lock();broker.offline=true;broker.mu.Unlock()
 w:=request(h,"GET","/v1/me","",a);if w.Code!=503{t.Fatal("outage",w.Code)}
 broker.mu.Lock();broker.offline=false;broker.mu.Unlock()
 if w=request(h,"GET","/v1/me","",a);w.Code!=200{t.Fatal("unintended logout",w.Code)}
 for _,m:=range matches{
  if m.actions!=48||(m.level!="human"&&m.bots<2){t.Fatal("insufficient workload",m)}
  rec:=r6Record(t,store,m.id)
  if e:=h.Sessions.VerifyRules(ctx,m.id);e!=nil{t.Fatal(e)}
  var moves,events,commands,journalBytes int64
  e:=db.QueryRowContext(ctx,"SELECT count(*),COALESCE(sum(pg_column_size(x)),0) FROM bg_account_social.classic_rule_moves x WHERE session_id=$1",m.id).Scan(&moves,&journalBytes);if e!=nil{t.Fatal(e)}
  if e=db.QueryRowContext(ctx,"SELECT count(*) FROM bg_account_social.classic_session_events WHERE session_id=$1",m.id).Scan(&events);e!=nil{t.Fatal(e)}
  if e=db.QueryRowContext(ctx,"SELECT count(*) FROM bg_account_social.classic_session_commands WHERE session_id=$1",m.id).Scan(&commands);e!=nil{t.Fatal(e)}
  if moves!=rec.Sequence-1||events!=rec.Sequence||commands!=int64(m.actions-m.bots){t.Fatal("atomic journal cardinality",m,moves,events,commands,rec.Sequence)}
  t.Logf("BG90 level=%s actions=%d bots=%d botWall=%s journalBytes=%d",m.level,m.actions,m.bots,m.botTime,journalBytes)
  bg73AdvanceWindow(t,h)
  if w:=bc06Act(t,h,a,m.id,"resign",rec.Sequence+1,nil,bc06ActionID(t));w.Code!=http.StatusOK{t.Fatal("resign",w.Code)}
 }
 now:=time.Now();stats,e:=h.Sessions.BackgammonPersonalStatistics(ctx,memberA);if e!=nil||stats.Totals.Completed!=4{t.Fatal("statistics",e,stats)}
 t.Logf("BG90 statistics latency=%s matches=%d",time.Since(now),len(stats.Matches))
 t.Logf("BG90 concurrentMatches=4 actions=192 elapsed=%s peakHeap=%d peakDB=%d",time.Since(started),peak,peakDB)
 if peak>128<<20||peakDB>9{t.Fatal("operating headroom exceeded")}
}
