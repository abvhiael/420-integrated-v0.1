//go:build account420_integration

package account

import (
 "bytes"
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "image"
 "image/png"
 "sync"
 "net/http"
 "net/http/httptest"
 "net/url"
 "os"
 "strings"
 "sync/atomic"
 "testing"
 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
 sb "github.com/420integrated/420-integrated/services/shutterbud"
)
type sb04Transport func(*http.Request)(*http.Response,error)
func(f sb04Transport)RoundTrip(r *http.Request)(*http.Response,error){return f(r)}
func TestSB04ActualSocialGraph(t *testing.T){
 ctx:=context.Background();centralDB:=sessionDB(t)
 admin,e:=sql.Open("postgres",os.Getenv("SB03_OPERATOR_DSN"));if e!=nil{t.Fatal(e)};defer admin.Close()
 runtime,e:=sql.Open("postgres",os.Getenv("SB03_RUNTIME_DSN"));if e!=nil{t.Fatal(e)};defer runtime.Close()
 if sb.Migrate(ctx,centralDB)==nil{t.Fatal("central database accepted as app DB")}
 // Adopt the exact SB-03 schema and existing data on the first migration.
 legacy,e:=os.ReadFile("../shutterbud/schema.sql");if e!=nil{t.Fatal(e)}
 if _,e=admin.ExecContext(ctx,string(legacy));e!=nil{t.Fatal(e)}
 seed,_:=newID();if _,e=admin.Exec("INSERT INTO shutterbud.profiles(subject,handle,display_name) VALUES($1,'legacy_sb04','Legacy')",seed);e!=nil{t.Fatal(e)}
 if e=sb.Migrate(ctx,admin);e!=nil{t.Fatal(e)}
 if e=sb.Migrate(ctx,admin);e!=nil{t.Fatal("rerun",e)}
 var versions int;if e=admin.QueryRow("SELECT count(*) FROM shutterbud.schema_versions").Scan(&versions);e!=nil||versions != 15{t.Fatal("version ledger",versions,e)}
 var name string;if e=admin.QueryRow("SELECT display_name FROM shutterbud.profiles WHERE subject=$1",seed).Scan(&name);e!=nil||name!="Legacy"{t.Fatal("legacy profile lost",e)}
 grants,e:=os.ReadFile("../shutterbud/grants.sql");if e!=nil{t.Fatal(e)}
 if _,e=admin.ExecContext(ctx,string(grants));e!=nil{t.Fatal(e)}
 if e=sb.Ready(ctx,runtime);e!=nil{t.Fatal("runtime readiness",e)}
 if sb.Ready(ctx,admin)==nil{t.Fatal("operator accepted as runtime")}
 if _,e=runtime.Exec("DELETE FROM shutterbud.profiles");e==nil{t.Fatal("runtime deletion privilege")}
 if _,e=runtime.Exec("UPDATE shutterbud.profiles SET subject='x'");e==nil{t.Fatal("runtime subject mutation privilege")}
 store,e:=NewStore(centralDB,[]string{"bong-goggles",sb.AppID,"doobtube"});if e!=nil{t.Fatal(e)}
 mail:=&testMailer{};auth,e:=NewAuth(store,mail,testOrigin,testRP);if e!=nil{t.Fatal(e)}
 id,_:=newID();id2,_:=newID();email,email2:=id+"@example.org",id2+"@example.org"
 secret:=bytes.Repeat([]byte{43},32);otherSecret:=bytes.Repeat([]byte{44},32)
 central,e:=NewAcceptanceHandler(auth,AcceptanceConfig{Emails:[]string{email,email2},RateKey:mustRandom(t),SessionApp:"bong-goggles",ProfileMode:true,WalletMode:true,WalletChainID:420,SSOClients:[]SSOClient{
  {App:sb.AppID,Name:"ShutterBud",RedirectURI:sb.Origin+gateway.APIPath+"auth/callback",Secret:encodeBytes(secret)},
  {App:"doobtube",Name:"DoobTube",RedirectURI:"https://doobtube.420integrated.org/420id-api/auth/callback",Secret:encodeBytes(otherSecret)},
 }});if e!=nil{t.Fatal(e)}
 if _,e=NewSSOManager(central.sessions,[]SSOClient{{App:sb.AppID,Name:"ShutterBud",RedirectURI:"https://doobtube.420integrated.org/420id-api/auth/callback",Secret:encodeBytes(secret)}});e==nil{t.Fatal("wrong callback registered")}
 first:=freshEmail(t,auth,mail,email)
 if first.Registration==nil{t.Fatal("new canonical account missing registration")}
 decode:=func(s string)[]byte{t.Helper();b,e:=decodeToken(s);if e!=nil{t.Fatal(e)};return b}
 oldKey,oldCred:=testKey(t),mustRandom(t);handle:=decode(first.Registration.UserHandle)
 if e=auth.FinishPasskeyRegistration(ctx,first.Registration.ChallengeID,registration(t,oldKey,decode(first.Registration.Challenge),oldCred,0x4d));e!=nil{t.Fatal(e)}
 login,e:=auth.BeginPasskeyLogin(ctx);if e!=nil{t.Fatal(e)}
 proof,e:=auth.FinishPasskeyLogin(ctx,login.ChallengeID,assertion(t,oldKey,decode(login.Challenge),oldCred,handle,0x0d,1,testOrigin,testRP));if e!=nil{t.Fatal(e)}
 source:=mustIssueSession(t,central.sessions,proof)
 source2:=mustIssueSession(t,central.sessions,freshEmail(t,auth,mail,email2).Proof)
 var offline atomic.Bool
 client:=&http.Client{Transport:sb04Transport(func(r *http.Request)(*http.Response,error){
  if offline.Load(){return nil,errors.New("authority unavailable")}
  if r.URL.Host!="auth.420integrated.org"||r.URL.Scheme!="https"{return nil,errors.New("unexpected authority")}
  q:=httptest.NewRequest(r.Method,testOrigin+r.URL.Path,r.Body);q.Header=r.Header.Clone();q.RemoteAddr="127.0.0.24:12345";w:=httptest.NewRecorder();central.ServeHTTP(w,q);return w.Result(),nil
 })}
 config:=gateway.Config{AppID:sb.AppID,DB:runtime,ClientSecret:secret,SessionKey:bytes.Repeat([]byte{34},32),TrustedTLSProxy:true,Client:client}
 g,e:=gateway.New(config);if e!=nil{t.Fatal(e)}
 h,e:=sb.New(ctx,runtime,g);if e!=nil{t.Fatal(e)}
 otherConfig:=config;otherConfig.AppID="doobtube";otherConfig.ClientSecret=otherSecret
 otherGateway,e:=gateway.New(otherConfig);if e!=nil{t.Fatal(e)}
 if _,e=sb.New(ctx,runtime,otherGateway);e==nil{t.Fatal("foreign gateway accepted")}
 call:=func(method,path string,cookie *http.Cookie,body string)*httptest.ResponseRecorder{
  r:=httptest.NewRequest(method,sb.Origin+path,strings.NewReader(body));r.RemoteAddr="198.51.100.92:12345"
  if cookie!=nil{r.AddCookie(cookie)}
  if method!="GET"{r.Header.Set("Origin",sb.Origin);if body!=""{r.Header.Set("Content-Type","application/json")}}
  w:=httptest.NewRecorder();h.ServeHTTP(w,r);return w
 }
 want:=func(w *httptest.ResponseRecorder,n int){t.Helper();if w.Code!=n{t.Fatalf("want %d got %d: %s",n,w.Code,w.Body.String())}}
 signIn:=func(source SessionGrant,consent bool)*http.Cookie{
  t.Helper();start:=call("GET",gateway.APIPath+"auth/start",nil,"");want(start,303)
  u,e:=url.Parse(start.Header().Get("Location"));if e!=nil{t.Fatal(e)};q:=u.Query()
  req:=SSORequest{App:q.Get("app"),RedirectURI:q.Get("redirect_uri"),State:q.Get("state"),CodeChallenge:q.Get("code_challenge")}
  if req.App!=sb.AppID||req.RedirectURI!=sb.Origin+gateway.APIPath+"auth/callback"||q.Get("code_challenge_method")!="S256"{t.Fatal("incorrect scope")}
  transfer,e:=central.sso.AuthorizeWithWalletStatus(ctx,source.Token,req,true,consent,mustRandom(t));if e!=nil{t.Fatal(e)}
  callback,e:=url.Parse(transfer.RedirectURI);if e!=nil{t.Fatal(e)}
  var flow *http.Cookie;for _,c:=range start.Result().Cookies(){if c.Name==gateway.CookieFlow{flow=c}};if flow==nil{t.Fatal("flow cookie absent")}
  finish:=call("GET",callback.RequestURI(),flow,"");want(finish,303)
  if finish.Header().Get("Location")!=sb.Origin+"/"{t.Fatal("unexpected redirect")}
  want(call("GET",callback.RequestURI(),flow,""),401)
  for _,c:=range finish.Result().Cookies(){if c.Name==gateway.CookieSession{if !c.Secure||!c.HttpOnly||c.Domain!=""||c.Path!="/"||c.SameSite!=http.SameSiteLaxMode{t.Fatal("unsafe cookie")};return c}}
  t.Fatal("session cookie absent");return nil
 }
 a:=signIn(source,false);b:=signIn(source2,false)
 ha:="sb_"+strings.ReplaceAll(id,"-","")[:20];hb:="sb_"+strings.ReplaceAll(id2,"-","")[:20]
 profile:=func(handle string,public,discover bool)string{v,_:=json.Marshal(sb.Input{Handle:handle,DisplayName:"Photo "+handle,Bio:"Private biography",Classification:"personal",Public:public,Discoverable:discover});return string(v)}
 cmd:=func(c *http.Cookie,action,handle string,n int){t.Helper();raw,_:=json.Marshal(map[string]string{"action":action,"handle":handle});want(call("POST","/api/v1/social/commands",c,string(raw)),n)}
 list:=func(c *http.Cookie,route,handle string,contains bool){t.Helper();r:=call("GET",route,c,"");want(r,200);var rows []map[string]any;if json.Unmarshal(r.Body.Bytes(),&rows)!=nil{t.Fatal("bad projection")};found:=false;for _,v:=range rows{if v["handle"]==handle{found=true};if _,ok:=v["subject"];ok{t.Fatal("subject leak")}};if found!=contains{t.Fatalf("projection %s handle %s expected %v: %s",route,handle,contains,r.Body.String())}}
 want(call("PUT","/api/v1/me",a,profile(ha,true,true)),200)
 want(call("PUT","/api/v1/me",b,profile(hb,false,false)),200)
 cmd(nil,"follow",hb,401);cmd(a,"follow",ha,400);cmd(a,"unknown",hb,400)
 want(call("GET","/api/v1/profiles/"+hb,a,""),404)
 list(a,"/api/v1/discover?q="+hb,hb,false);list(b,"/api/v1/discover?q="+ha,ha,true)
 want(call("GET","/api/v1/discover?q=abc&q=def",a,""),400)
 // Profile image upload through the authenticated handler; canonical PNG output strips metadata.
 var img bytes.Buffer;if e=png.Encode(&img,image.NewRGBA(image.Rect(0,0,32,32)));e!=nil{t.Fatal(e)}
 imageCall:=func(c *http.Cookie,method,path,typ string,data []byte)*httptest.ResponseRecorder{r:=httptest.NewRequest(method,sb.Origin+path,bytes.NewReader(data));r.AddCookie(c);r.Header.Set("Origin",sb.Origin);r.Header.Set("Content-Type",typ);r.RemoteAddr="198.51.100.92:12345";w:=httptest.NewRecorder();h.ServeHTTP(w,r);return w}
 want(imageCall(b,"PUT","/api/v1/me/avatar","image/png",img.Bytes()),200)
 want(imageCall(b,"PUT","/api/v1/me/banner","image/png",img.Bytes()),200)
 want(imageCall(b,"PUT","/api/v1/me/avatar","image/jpeg",img.Bytes()),400)
 want(imageCall(b,"PUT","/api/v1/me/avatar","image/png",[]byte("fake")),400)
 want(imageCall(b,"PUT","/api/v1/me/avatar","image/png",make([]byte,2097153)),400)
 want(call("GET","/api/v1/profiles/"+hb+"/avatar",a,""),404)
 cmd(a,"follow",hb,200);cmd(a,"follow",hb,200)
 list(b,"/api/v1/social/requests",ha,true);list(a,"/api/v1/social/outgoing",hb,true);list(a,"/api/v1/social/following",hb,false)
 // A follower cannot accept their own outbound request.
 cmd(a,"accept",hb,200);list(a,"/api/v1/social/following",hb,false)
 cmd(b,"reject",ha,200);list(a,"/api/v1/social/outgoing",hb,false)
 cmd(a,"follow",hb,200);cmd(b,"accept",ha,200)
 list(a,"/api/v1/social/following",hb,true);list(b,"/api/v1/social/followers",ha,true)
 want(call("GET","/api/v1/profiles/"+hb,a,""),200)
 r:=call("GET","/api/v1/profiles/"+hb+"/avatar",a,"");want(r,200);if r.Header().Get("Content-Type")!="image/png"||r.Header().Get("Cache-Control")!="no-store"{t.Fatal("image headers")};if _,e=png.Decode(r.Body);e!=nil{t.Fatal("normalized image",e)}
 cmd(b,"follow",ha,200);list(b,"/api/v1/social/following",ha,true)
 // Restriction removes incoming edge and prevents further requests without exposing control state.
 cmd(b,"restrict",ha,200);cmd(a,"follow",hb,404);list(b,"/api/v1/social/restrictions",ha,true)
 want(call("GET","/api/v1/profiles/"+hb,a,""),404)
 var can bool;if e=runtime.QueryRow("SELECT shutterbud.can_interact(p.subject,q.subject) FROM shutterbud.profiles p,shutterbud.profiles q WHERE p.handle=$1 AND q.handle=$2",ha,hb).Scan(&can);e!=nil||can{t.Fatal("restriction",can,e)}
 cmd(b,"unrestrict",ha,200);cmd(a,"follow",hb,200);cmd(b,"accept",ha,200)
 cmd(b,"mute",ha,200);list(b,"/api/v1/discover?q="+ha,ha,false);list(b,"/api/v1/social/following",ha,false);list(b,"/api/v1/social/mutes",ha,true);want(call("GET","/api/v1/profiles/"+ha,b,""),200)
 cmd(b,"unmute",ha,200);list(b,"/api/v1/social/following",ha,true)
 // Race block against repeated follows; after either ordering block wins and both directions disappear.
 var wg sync.WaitGroup;wg.Add(2)
 go func(){defer wg.Done();raw,_:=json.Marshal(map[string]string{"action":"block","handle":ha});if w:=call("POST","/api/v1/social/commands",b,string(raw));w.Code!=200{t.Errorf("block race %d",w.Code)}}()
 go func(){defer wg.Done();raw,_:=json.Marshal(map[string]string{"action":"follow","handle":hb});if w:=call("POST","/api/v1/social/commands",a,string(raw));w.Code!=200&&w.Code!=404{t.Errorf("follow race %d",w.Code)}}()
 wg.Wait()
 list(b,"/api/v1/social/blocks",ha,true);list(b,"/api/v1/social/following",ha,false);list(a,"/api/v1/social/following",hb,false)
 want(call("GET","/api/v1/profiles/"+ha,b,""),404);want(call("GET","/api/v1/profiles/"+hb+"/banner",a,""),404)
 cmd(a,"follow",hb,404);cmd(b,"unblock",ha,200);list(a,"/api/v1/social/following",hb,false)
 cmd(a,"follow",hb,200);cmd(b,"accept",ha,200);cmd(b,"follow",ha,200)
 // Reconstruct the service and gateway with a fresh pool, retaining cookies and persisted graph.
 if e=runtime.Close();e!=nil{t.Fatal(e)};runtime2,e:=sql.Open("postgres",os.Getenv("SB03_RUNTIME_DSN"));if e!=nil{t.Fatal(e)};defer runtime2.Close()
 config.DB=runtime2;g,e=gateway.New(config);if e!=nil{t.Fatal(e)};h,e=sb.New(ctx,runtime2,g);if e!=nil{t.Fatal(e)}
 list(a,"/api/v1/social/following",hb,true);list(b,"/api/v1/social/following",ha,true);want(call("GET","/api/v1/profiles/"+hb+"/banner",a,""),200)
 if _,e=runtime2.Exec("UPDATE shutterbud.schema_versions SET sha256=repeat('0',64)");e==nil{t.Fatal("runtime could modify migration ledger")}
 if _,e=runtime2.Exec("UPDATE shutterbud.follows SET actor=target");e==nil{t.Fatal("runtime could rewrite edge principal")}
 // Lifecycle transaction removes edges; restoration never resurrects followers.
 want(call("POST","/api/v1/me/lifecycle",b,`{"action":"deactivate"}`),200);list(a,"/api/v1/social/following",hb,false);want(call("GET","/api/v1/profiles/"+hb+"/avatar",a,""),404)
 want(call("POST","/api/v1/me/lifecycle",b,`{"action":"reactivate"}`),200);want(call("GET","/api/v1/profiles/"+hb,a,""),404)
 cmd(a,"follow",hb,200);cmd(b,"accept",ha,200);cmd(b,"mute",ha,200)
 want(call("POST","/api/v1/me/lifecycle",b,`{"action":"delete"}`),200)
 list(a,"/api/v1/social/following",hb,false);want(call("GET","/api/v1/profiles/"+hb+"/avatar",a,""),404)
 var clean bool;if e=admin.QueryRow("SELECT avatar IS NULL AND banner IS NULL AND status='deleted' AND NOT EXISTS(SELECT 1 FROM shutterbud.follows f WHERE f.actor=p.subject OR f.target=p.subject) AND NOT EXISTS(SELECT 1 FROM shutterbud.controls c WHERE c.actor=p.subject OR c.target=p.subject) FROM shutterbud.profiles p WHERE handle=$1",hb).Scan(&clean);e!=nil||!clean{t.Fatal("deleted data retained",e)}
 // Fail closed on a tampered migration digest; then restore exact digest for regression.
 var digest string;if e=admin.QueryRow("SELECT sha256 FROM shutterbud.schema_versions WHERE version=2").Scan(&digest);e!=nil{t.Fatal(e)}
 if _,e=admin.Exec("UPDATE shutterbud.schema_versions SET sha256=repeat('0',64) WHERE version=2");e!=nil{t.Fatal(e)}
 if sb.Ready(ctx,runtime2)==nil||sb.Migrate(ctx,admin)==nil{t.Fatal("tampered ledger accepted")}
 if _,e=admin.Exec("UPDATE shutterbud.schema_versions SET sha256=$1 WHERE version=2",digest);e!=nil{t.Fatal(e)}
 if e=sb.Ready(ctx,runtime2);e!=nil{t.Fatal(e)}
}
