//go:build account420_integration && eu9_browser

package social

import (
 "context"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "sync"
 "sort"
 "runtime"
 "syscall"
 "testing"
 "time"
)

func TestEU9AuthenticatedBrowser(t *testing.T){
 if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("disposable PostgreSQL required")}
 store,h,a,b,broker:=bg81IsolatedFixture(t,"198.51.100.229")
 c:=bc05Login(t,h,broker,extraThird,"198.51.100.230")
 d:=bc05Login(t,h,broker,"40000000-4444-4444-8444-444444444444","198.51.100.231")
 outsider:=bc05Login(t,h,broker,"50000000-5555-4555-8555-555555555555","198.51.100.232")
 adapter,e:=NewEuchreRulesAdapter();if e!=nil{t.Fatal(e)}
 h.Sessions.Rules=func(game string)ClassicRule{if game==EuchreGameID{return adapter};return nil}
 if e=h.Sessions.EnableBots(map[string]ClassicBotPolicies{EuchreGameID:NewEuchreBotPolicies()});e!=nil{t.Fatal(e)}
 root,e:=filepath.Abs("../../bong-goggles/web");if e!=nil{t.Fatal(e)}
 published:=filepath.Join(root,"dist");files:=http.FileServer(http.Dir(published))
 var mu sync.Mutex;var actionTimes []time.Duration
 var initialCPU syscall.Rusage;_ = syscall.Getrusage(syscall.RUSAGE_SELF,&initialCPU);started:=time.Now();var peakHeap uint64
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if strings.HasPrefix(r.URL.Path,"/social-api/"){
   r.URL.Path=strings.TrimPrefix(r.URL.Path,"/social-api")
   r.Host="bonggoggles.420integrated.org";r.Header.Set("X-Forwarded-Proto","https")
   if r.Method!="GET"{r.Header.Set("Origin","https://bonggoggles.420integrated.org")}
   start:=time.Now();h.ServeHTTP(w,r);if r.Method=="POST"&&strings.HasSuffix(r.URL.Path,"/action"){mu.Lock();actionTimes=append(actionTimes,time.Since(start));mu.Unlock()};return
  }
  if r.URL.Path=="/runtime-config.json"{
   raw,err:=os.ReadFile(filepath.Join(published,"runtime-config.json"));if err!=nil{t.Error(err);http.Error(w,"fixture config",500);return}
   var cfg map[string]any;if err=json.Unmarshal(raw,&cfg);err!=nil{t.Error(err);http.Error(w,"fixture config",500);return}
   cfg["socialApiUrl"]="https://social.fixture.example"
   flags:=cfg["features"].(map[string]any)
   for _,key:=range []string{"accountSocial","accountGames","classicRooms","classicCommunications","euchreRestricted"}{flags[key]=true}
   w.Header().Set("Content-Type","application/json");_ = json.NewEncoder(w).Encode(cfg);return
  }
  if r.URL.Path=="/account/games"||strings.HasPrefix(r.URL.Path,"/games/rooms")||r.URL.Path=="/games/euchre/play"{
   http.ServeFile(w,r,filepath.Join(published,"index.html"));return
  }
  files.ServeHTTP(w,r)
 }))
 defer server.Close()
 ctx,cancel:=context.WithTimeout(context.Background(),50*time.Minute);defer cancel()
 done:=make(chan struct{})
 go func(){defer close(done);ticker:=time.NewTicker(500*time.Millisecond);defer ticker.Stop();for{select{case <-ctx.Done():return;case <-ticker.C:var mem runtime.MemStats;runtime.ReadMemStats(&mem);mu.Lock();if mem.HeapAlloc>peakHeap{peakHeap=mem.HeapAlloc};mu.Unlock();if _,err:=h.Sessions.SweepBots(ctx);err!=nil&&ctx.Err()==nil{t.Error("bot worker",err);return}}}}()
 defer func(){cancel();<-done}()
 cmd:=exec.CommandContext(ctx,"node","test/euchre-performance-browser.mjs")
 cmd.Dir=root
 cmd.Env=append(os.Environ(),"EU9_BASE="+server.URL,"EU9_COOKIE_NAME="+a.Name,"EU9_COOKIES="+strings.Join([]string{a.Value,b.Value,c.Value,d.Value,outsider.Value},","))
 output,e:=cmd.CombinedOutput()
 if e!=nil{t.Fatalf("Chromium: %v\n%s",e,output)}
 t.Logf("%s",output)
 mu.Lock();sort.Slice(actionTimes,func(i,j int)bool{return actionTimes[i]<actionTimes[j]});if len(actionTimes)<20{mu.Unlock();t.Fatal("insufficient backend action measurements")};p95:=actionTimes[(95*len(actionTimes)+99)/100-1];t.Logf("EU9 backend processing samples=%d p95=%s",len(actionTimes),p95);mu.Unlock();if p95>250*time.Millisecond{t.Fatal("backend processing p95 exceeds 250ms",p95)}
 mu.Lock();peak:=peakHeap;mu.Unlock();var finalCPU syscall.Rusage;if e=syscall.Getrusage(syscall.RUSAGE_SELF,&finalCPU);e!=nil{t.Fatal(e)};cpu:=float64(finalCPU.Utime.Sec-initialCPU.Utime.Sec+finalCPU.Stime.Sec-initialCPU.Stime.Sec)+float64(finalCPU.Utime.Usec-initialCPU.Utime.Usec+finalCPU.Stime.Usec-initialCPU.Stime.Usec)/1e6;t.Logf("EU9 browser service CPU seconds=%.3f elapsed=%s peak Go heap=%d",cpu,time.Since(started),peak);if peak>128<<20{t.Fatal("heap headroom exceeded",peak)}
 var count int
 if e=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.classic_sessions WHERE game_id='euchre'").Scan(&count);e!=nil||count!=4{t.Fatal("expected four persisted matches",count,e)}
 rows,e:=store.DB.Query("SELECT id FROM bg_account_social.classic_sessions WHERE game_id='euchre'");if e!=nil{t.Fatal(e)}
 var ids []string
 for rows.Next(){var id string;if e=rows.Scan(&id);e!=nil{rows.Close();t.Fatal(e)};ids=append(ids,id)}
 if e=rows.Err();e!=nil{rows.Close();t.Fatal(e)};rows.Close()
 for _,id:=range ids{if e=h.Sessions.VerifyRules(context.Background(),id);e!=nil{t.Fatal("journal verification",e)}}
 var botCount int;var minimum float64
 if e=store.DB.QueryRow(`WITH gaps AS (SELECT e.session_id,e.actor_seat,e.kind,extract(epoch FROM e.created_at-lag(e.created_at) OVER(PARTITION BY e.session_id ORDER BY e.sequence)) AS gap FROM bg_account_social.classic_session_events e JOIN bg_account_social.classic_sessions s ON s.id=e.session_id WHERE s.game_id='euchre') SELECT count(*),coalesce(min(g.gap),0) FROM gaps g JOIN bg_account_social.classic_sessions s ON s.id=g.session_id JOIN bg_account_social.classic_room_seats seat ON seat.room_id=s.room_id AND seat.seat_index=g.actor_seat WHERE seat.controller='bot' AND g.kind IN ('move','finished')`).Scan(&botCount,&minimum);e!=nil{t.Fatal(e)}
 if botCount<20||minimum<1.5{t.Fatal("bot spacing",botCount,minimum)}
 t.Logf("EU9 authoritative bot spacing minimum=%.6fs samples=%d",minimum,botCount)

}
