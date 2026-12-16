//go:build account420_integration && gf9_acceptance

package social

import (
 "context"
 "encoding/json"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
 "time"
)

func TestGF9PerformanceBrowser(t *testing.T){
 if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("disposable PostgreSQL required")}
 store,h,a,b,broker:=bg81IsolatedFixture(t,"198.51.100.229")
 c:=bc05Login(t,h,broker,extraThird,"198.51.100.230")
 d:=bc05Login(t,h,broker,"40000000-4444-4444-8444-444444444444","198.51.100.231")
 outsider:=bc05Login(t,h,broker,"50000000-5555-4555-8555-555555555555","198.51.100.232")
 // Give each matrix case independent authenticated principals. The shared
 // production write budget must remain active; one user must not generate
 // twelve matches worth of synthetic actions in a single rate window.
 cookies:=[]string{a.Value,b.Value,c.Value,d.Value,outsider.Value}
 for i:=5;i<60;i++{
  subject,err:=newID();if err!=nil{t.Fatal(err)}
  cookie:=bc05Login(t,h,broker,subject,fmt.Sprintf("198.51.100.%d",i+20))
  cookies=append(cookies,cookie.Value)
 }
 adapter,e:=NewGoFishRulesAdapter();if e!=nil{t.Fatal(e)}
 h.Sessions.Rules=func(game string)ClassicRule{if game==GoFishGameID{return adapter};return nil}
 if e=h.Sessions.EnableBots(map[string]ClassicBotPolicies{GoFishGameID:NewGoFishBotPolicies()});e!=nil{t.Fatal(e)}
 root,e:=filepath.Abs("../../bong-goggles/web");if e!=nil{t.Fatal(e)}
 headers,e:=os.ReadFile(filepath.Join(root,"_headers"));if e!=nil{t.Fatal(e)}
 csp:="";for _,line:=range strings.Split(string(headers),"\n"){if strings.HasPrefix(strings.TrimSpace(line),"Content-Security-Policy:"){csp=strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line),"Content-Security-Policy:"));break}};if csp==""{t.Fatal("missing deployed CSP")}
 files:=http.FileServer(http.Dir(root))
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Content-Security-Policy",csp)
  if strings.HasPrefix(r.URL.Path,"/social-api/"){
   r.URL.Path=strings.TrimPrefix(r.URL.Path,"/social-api")
   r.Host="bonggoggles.420integrated.org";r.Header.Set("X-Forwarded-Proto","https")
   if r.Method!="GET"{r.Header.Set("Origin","https://bonggoggles.420integrated.org")}
   h.ServeHTTP(w,r);return
  }
  if r.URL.Path=="/runtime-config.json"{
   raw,err:=os.ReadFile(filepath.Join(root,"runtime-config.example.json"));if err!=nil{t.Error(err);http.Error(w,"fixture config",500);return}
   var cfg map[string]any;if err=json.Unmarshal(raw,&cfg);err!=nil{t.Error(err);http.Error(w,"fixture config",500);return}
   cfg["socialApiUrl"]="https://social.fixture.example"
   flags:=cfg["features"].(map[string]any)
   for _,key:=range []string{"accountSocial","accountGames","classicRooms","classicCommunications","goFishRestricted"}{flags[key]=true}
   w.Header().Set("Content-Type","application/json");_ = json.NewEncoder(w).Encode(cfg);return
  }
  if r.URL.Path=="/account/games"||strings.HasPrefix(r.URL.Path,"/games/rooms")||r.URL.Path=="/games/go-fish/play"{
   http.ServeFile(w,r,filepath.Join(root,"index.html"));return
  }
  files.ServeHTTP(w,r)
 }))
 defer server.Close()
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Minute);defer cancel()
 done:=make(chan struct{})
 go func(){defer close(done);ticker:=time.NewTicker(500*time.Millisecond);defer ticker.Stop();for{select{case <-ctx.Done():return;case <-ticker.C:if _,err:=h.Sessions.SweepBots(ctx);err!=nil&&ctx.Err()==nil{t.Error("bot worker",err);return}}}}()
 defer func(){cancel();<-done}()
 cmd:=exec.CommandContext(ctx,"node","test/go-fish-performance-browser.mjs")
 cmd.Dir=root
 cmd.Env=append(os.Environ(),"GF9_BASE="+server.URL,"GF9_COOKIE_NAME="+a.Name,"GF9_COOKIES="+strings.Join(cookies,","))
 output,e:=cmd.CombinedOutput()
 if e!=nil{t.Fatalf("Chromium: %v\n%s",e,output)}
 t.Logf("%s",output)
 expected:=3
 
 var count int
 if e=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.classic_sessions WHERE game_id='go-fish'").Scan(&count);e!=nil||count!=expected{t.Fatal("unexpected persisted match count",count,expected,e)}
 rows,e:=store.DB.Query("SELECT id FROM bg_account_social.classic_sessions WHERE game_id='go-fish'");if e!=nil{t.Fatal(e)}
 var ids []string
 for rows.Next(){var id string;if e=rows.Scan(&id);e!=nil{rows.Close();t.Fatal(e)};ids=append(ids,id)}
 if e=rows.Err();e!=nil{rows.Close();t.Fatal(e)};rows.Close()
 for _,id:=range ids{if e=h.Sessions.VerifyRules(context.Background(),id);e!=nil{t.Fatal("journal verification",e)}}
}
