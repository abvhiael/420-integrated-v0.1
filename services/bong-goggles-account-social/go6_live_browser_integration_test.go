//go:build account420_integration && go6_acceptance

package social

import("context";"encoding/json";"net/http";"net/http/httptest";"os";"os/exec";"path/filepath";"strings";"testing";"time")

// Real packaged frontend, real authenticated service handlers, disposable
// PostgreSQL. The upstream identity broker is the repository test fixture.
func TestGO6AuthenticatedBrowser(t *testing.T){
 if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("disposable PostgreSQL required")}
 store,h,a,b,broker:=bg81IsolatedFixture(t,"198.51.100.237")
 outsider:=bc05Login(t,h,broker,extraThird,"198.51.100.238")
 adapter,e:=NewGoRulesAdapter();if e!=nil{t.Fatal(e)}
 h.Sessions.Rules=func(game string)ClassicRule{if game=="go"{return adapter};return nil}
 if e=h.Sessions.EnableBots(map[string]ClassicBotPolicies{"go":NewGoBotPolicies()});e!=nil{t.Fatal(e)}
 for _,pair:=range [][2]string{{memberA,memberB},{memberB,memberA}}{if e=store.Relationship(context.Background(),pair[0],pair[1],"follow",true);e!=nil{t.Fatal(e)}}
 root,e:=filepath.Abs("../../bong-goggles/web");if e!=nil{t.Fatal(e)};dist:=filepath.Join(root,"dist")
 raw,e:=os.ReadFile(filepath.Join(dist,"_headers"));if e!=nil{t.Fatal("published headers",e)}
 csp:="";for _,line:=range strings.Split(string(raw),"\n"){line=strings.TrimSpace(line);if strings.HasPrefix(line,"Content-Security-Policy:"){csp=strings.TrimSpace(strings.TrimPrefix(line,"Content-Security-Policy:"));break}}
 if csp==""{t.Fatal("published CSP missing")}
 files:=http.FileServer(http.Dir(dist))
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if strings.HasPrefix(r.URL.Path,"/social-api/"){r.URL.Path=strings.TrimPrefix(r.URL.Path,"/social-api");r.Host="bonggoggles.420integrated.org";r.Header.Set("X-Forwarded-Proto","https");if r.Method!="GET"{r.Header.Set("Origin","https://bonggoggles.420integrated.org")};h.ServeHTTP(w,r);return}
  w.Header().Set("Content-Security-Policy",csp);w.Header().Set("X-Content-Type-Options","nosniff")
  if r.URL.Path=="/runtime-config.json"{raw,err:=os.ReadFile(filepath.Join(root,"runtime-config.example.json"));if err!=nil{http.Error(w,"fixture config",500);return};var cfg map[string]any;if json.Unmarshal(raw,&cfg)!=nil{http.Error(w,"fixture config",500);return};cfg["socialApiUrl"]="https://social.fixture.example";cfg["appOrigin"]="https://"+r.Host;flags:=cfg["features"].(map[string]any);for _,key:=range []string{"accountSocial","accountGames","classicRooms","classicCommunications","goRestricted"}{flags[key]=true};w.Header().Set("Content-Type","application/json");_ = json.NewEncoder(w).Encode(cfg);return}
  if r.URL.Path=="/games/go"||r.URL.Path=="/games/go/play"||strings.HasPrefix(r.URL.Path,"/games/rooms"){http.ServeFile(w,r,filepath.Join(dist,"index.html"));return};files.ServeHTTP(w,r)
 }))
 defer server.Close()
 ctx,cancel:=context.WithTimeout(context.Background(),6*time.Minute);defer cancel()
 done:=make(chan struct{});go func(){defer close(done);ticker:=time.NewTicker(500*time.Millisecond);defer ticker.Stop();for{select{case <-ctx.Done():return;case <-ticker.C:if _,err:=h.Sessions.SweepGoBots(ctx);err!=nil&&ctx.Err()==nil{t.Error("Go bot worker",err);return}}}}()
 defer func(){cancel();<-done}()
 cmd:=exec.CommandContext(ctx,"node","test/go6-online-browser.mjs");cmd.Dir=root;cmd.Env=append(os.Environ(),"GO6_BASE="+server.URL,"GO6_COOKIE_NAME="+a.Name,"GO6_COOKIES="+strings.Join([]string{a.Value,b.Value,outsider.Value},","))
 output,e:=cmd.CombinedOutput();if e!=nil{t.Fatalf("Chromium: %v\n%s",e,output)};t.Logf("%s",output)
 rows,e:=store.DB.Query("SELECT id FROM bg_account_social.classic_sessions WHERE game_id='go'");if e!=nil{t.Fatal(e)};ids:=[]string{};for rows.Next(){var id string;if e=rows.Scan(&id);e!=nil{rows.Close();t.Fatal(e)};ids=append(ids,id)};e=rows.Err();rows.Close();expected:=3;if os.Getenv("GO6_MIXED_ONLY")=="1"{expected=1}else if os.Getenv("GO6_REMAINING_ONLY")=="1"{expected=2};if e!=nil||len(ids)!=expected{t.Fatal("persistent match count",len(ids),expected,e)}
 for _,id:=range ids{if e=h.Sessions.VerifyRules(context.Background(),id);e!=nil{t.Fatal("journal verification",e)}}
}
