//go:build account420_integration && ce6_browser

package social

import (
 "context"
 "net/http"
 "net/http/httptest"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
 "time"
)

func TestCE6PackagedBrowser(t *testing.T){
 if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("disposable PostgreSQL required")}
 store,h,a,b,broker:=bg81IsolatedFixture(t,"198.51.100.229")
 c:=bc05Login(t,h,broker,extraThird,"198.51.100.230")
 d:=bc05Login(t,h,broker,"40000000-4444-4444-8444-444444444444","198.51.100.231")
 outsider:=bc05Login(t,h,broker,"50000000-5555-4555-8555-555555555555","198.51.100.232")
 adapter,e:=NewCrazyEightsRulesAdapter();if e!=nil{t.Fatal(e)}
 h.Sessions.Rules=func(game string)ClassicRule{if game==CrazyEightsGameID{return adapter};return nil}
 if e=h.Sessions.EnableBots(map[string]ClassicBotPolicies{CrazyEightsGameID:NewCrazyEightsBotPolicies()});e!=nil{t.Fatal(e)}
 root,e:=filepath.Abs("../../bong-goggles/web");if e!=nil{t.Fatal(e)}
 dist:=filepath.Join(root,"dist")
 policy,e:=os.ReadFile(filepath.Join(dist,"_headers"));if e!=nil{t.Fatal(e)}
 headers:=map[string]string{}
 for _,line:=range strings.Split(string(policy),"\n"){
  if strings.TrimSpace(line)==""{continue}
  if !strings.HasPrefix(line," "){if strings.TrimSpace(line)!="/*"{break};continue}
  parts:=strings.SplitN(strings.TrimSpace(line),":",2);if len(parts)!=2{t.Fatal("malformed policy")};headers[parts[0]]=strings.TrimSpace(parts[1])
 }
 if !strings.Contains(headers["Content-Security-Policy"],"script-src 'self'"){t.Fatal("missing actual CSP")}
 files:=http.FileServer(http.Dir(dist))
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if strings.HasPrefix(r.URL.Path,"/social-api/"){
   r.URL.Path=strings.TrimPrefix(r.URL.Path,"/social-api")
   r.Host="bonggoggles.420integrated.org";r.Header.Set("X-Forwarded-Proto","https")
   if r.Method!="GET"{r.Header.Set("Origin","https://bonggoggles.420integrated.org")}
   h.ServeHTTP(w,r);return
  }
  for k,v:=range headers{w.Header().Set(k,v)}
  if r.URL.Path=="/runtime-config.json"||r.URL.Path=="/index.html"{w.Header().Set("Cache-Control","no-store, max-age=0")}
  if r.URL.Path=="/account/games"||r.URL.Path=="/games"||strings.HasPrefix(r.URL.Path,"/games/rooms")||strings.HasPrefix(r.URL.Path,"/games/crazy-eights"){
   http.ServeFile(w,r,filepath.Join(dist,"index.html"));return
  }
  files.ServeHTTP(w,r)
 }))
 defer server.Close()
 ctx,cancel:=context.WithTimeout(context.Background(),12*time.Minute);defer cancel()
 done:=make(chan struct{})
 go func(){defer close(done);ticker:=time.NewTicker(500*time.Millisecond);defer ticker.Stop();for{select{case <-ctx.Done():return;case <-ticker.C:if _,err:=h.Sessions.SweepBots(ctx);err!=nil&&ctx.Err()==nil{t.Error("bot worker",err);return}}}}()
 defer func(){cancel();<-done}()
 cmd:=exec.CommandContext(ctx,"node","test/ce6-packaged-browser.mjs")
 cmd.Dir=root
 cmd.Env=append(os.Environ(),"CE6_BASE="+server.URL,"CE6_COOKIE_NAME="+a.Name,"CE6_COOKIES="+strings.Join([]string{a.Value,b.Value,c.Value,d.Value,outsider.Value},","))
 output,e:=cmd.CombinedOutput()
 if e!=nil{t.Fatalf("Chromium: %v\n%s",e,output)}
 t.Logf("%s",output)
 var count int
 if e=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.classic_sessions WHERE game_id='crazy-eights'").Scan(&count);e!=nil||count!=3{t.Fatal("expected three persisted matches",count,e)}
 rows,e:=store.DB.Query("SELECT id FROM bg_account_social.classic_sessions WHERE game_id='crazy-eights'");if e!=nil{t.Fatal(e)}
 var ids []string
 for rows.Next(){var id string;if e=rows.Scan(&id);e!=nil{rows.Close();t.Fatal(e)};ids=append(ids,id)}
 if e=rows.Err();e!=nil{rows.Close();t.Fatal(e)};rows.Close()
 for _,id:=range ids{if e=h.Sessions.VerifyRules(context.Background(),id);e!=nil{t.Fatal("journal verification",e)}}
}
