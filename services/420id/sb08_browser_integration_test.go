//go:build account420_integration

package account

import (
 "bytes"
 "context"
 "database/sql"
 "errors"
 "os/exec"
 "path/filepath"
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
type sb08BrowserTransport func(*http.Request)(*http.Response,error)
func(f sb08BrowserTransport)RoundTrip(r *http.Request)(*http.Response,error){return f(r)}
func TestSB08ChromiumExperience(t *testing.T){
 ctx:=context.Background();centralDB:=sessionDB(t)
 admin,e:=sql.Open("postgres",os.Getenv("SB03_OPERATOR_DSN"));if e!=nil{t.Fatal(e)};defer admin.Close()
 runtime,e:=sql.Open("postgres",os.Getenv("SB03_RUNTIME_DSN"));if e!=nil{t.Fatal(e)};defer runtime.Close()
 if sb.Migrate(ctx,centralDB)==nil{t.Fatal("central database accepted as app DB")}
 if e=sb.Migrate(ctx,admin);e!=nil{t.Fatal(e)}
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
 client:=&http.Client{Transport:sb08BrowserTransport(func(r *http.Request)(*http.Response,error){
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
 server:=httptest.NewTLSServer(h);defer server.Close()
 root,e:=filepath.Abs("../../");if e!=nil{t.Fatal(e)}
 evidence:=os.Getenv("SB08_BROWSER_EVIDENCE");if evidence==""{t.Fatal("browser evidence directory required")}
 cmd:=exec.Command("python",filepath.Join(root,"shutterbud/qualification/sb08-browser.py"))
 cmd.Env=append(os.Environ(),"SB08_BROWSER_ENDPOINT="+strings.TrimPrefix(server.URL,"https://"),"SB08_BROWSER_COOKIE_NAME="+gateway.CookieSession,"SB08_BROWSER_COOKIE_A="+a.Value,"SB08_BROWSER_COOKIE_B="+b.Value,"SB08_BROWSER_HANDLE_A="+ha,"SB08_BROWSER_HANDLE_B="+hb)
 cmd.Stdout=os.Stdout;cmd.Stderr=os.Stderr
 if e=cmd.Run();e!=nil{t.Fatal("Chromium experience qualification failed",e)}
}
