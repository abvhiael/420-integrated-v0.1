//go:build account420_integration
package account
import(
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "sync/atomic"
 "io"
 "net/http"
 "net/http/httptest"
 "net/url"
 "strings"
 "testing"
 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
 ss "github.com/420integrated/420-integrated/services/smoke-signals"
)
type ssTransport func(*http.Request)(*http.Response,error)
func(f ssTransport)RoundTrip(r *http.Request)(*http.Response,error){return f(r)}
func TestSS03Actual420IDProfileLifecycle(t *testing.T){
 ctx:=context.Background();db:=sessionDB(t);if e:=gateway.Migrate(ctx,db);e!=nil{t.Fatal(e)};if e:=ss.Migrate(ctx,db);e!=nil{t.Fatal(e)}
 store,e:=NewStore(db,[]string{"bong-goggles",ss.AppID});if e!=nil{t.Fatal(e)};mail:=&testMailer{};auth,e:=NewAuth(store,mail,testOrigin,testRP);if e!=nil{t.Fatal(e)}
 id,_:=newID();email:=id+"@example.org";secret:=bytes.Repeat([]byte{42},32)
 central,e:=NewAcceptanceHandler(auth,AcceptanceConfig{Emails:[]string{email},RateKey:mustRandom(t),SessionApp:"bong-goggles",ProfileMode:true,WalletMode:true,WalletChainID:420,SSOClients:[]SSOClient{{App:ss.AppID,Name:"SmokeSignals",RedirectURI:ss.Origin+gateway.APIPath+"auth/callback",Secret:encodeBytes(secret)}}});if e!=nil{t.Fatal(e)}
 source:=mustIssueSession(t,central.sessions,freshEmail(t,auth,mail,email).Proof)
 // Exercise real central confidential HTTP handlers via an in-process transport,
 // not a fabricated SSO response. Deployment TLS is a separate gate.
 var authorityOffline atomic.Bool
 client:=&http.Client{Transport:ssTransport(func(r *http.Request)(*http.Response,error){if authorityOffline.Load(){return nil,errors.New("qualification authority unavailable")};r.URL.Scheme="https";r.URL.Host=strings.TrimPrefix(testOrigin,"https://");r.Host=r.URL.Host;r.RemoteAddr="127.0.0.23:12345";q:=httptest.NewRequest(r.Method,testOrigin+r.URL.Path,r.Body);q.Header=r.Header.Clone();q.RemoteAddr=r.RemoteAddr;w:=httptest.NewRecorder();central.ServeHTTP(w,q);return w.Result(),nil})}
 g,e:=gateway.New(gateway.Config{AppID:ss.AppID,DB:db,ClientSecret:secret,SessionKey:bytes.Repeat([]byte{31},32),TrustedTLSProxy:true,Client:client});if e!=nil{t.Fatal(e)}
 h,e:=ss.New(db,g);if e!=nil{t.Fatal(e)}
 call:=func(method,path string,cookie *http.Cookie,body string)*httptest.ResponseRecorder{r:=httptest.NewRequest(method,ss.Origin+path,strings.NewReader(body));r.RemoteAddr="198.51.100.91:12345";if cookie!=nil{r.AddCookie(cookie)};if method!="GET"{r.Header.Set("Origin",ss.Origin);if body!=""{r.Header.Set("Content-Type","application/json")}};w:=httptest.NewRecorder();h.ServeHTTP(w,r);return w}
 start:=call("GET",gateway.APIPath+"auth/start",nil,"");if start.Code!=303{t.Fatal("start",start.Code,start.Body.String())}
 u,e:=url.Parse(start.Header().Get("Location"));if e!=nil{t.Fatal(e)};q:=u.Query();request:=SSORequest{App:q.Get("app"),RedirectURI:q.Get("redirect_uri"),State:q.Get("state"),CodeChallenge:q.Get("code_challenge")}
 transfer,e:=central.sso.AuthorizeWithWalletStatus(ctx,source.Token,request,true,true,mustRandom(t));if e!=nil{t.Fatal(e)};callback,e:=url.Parse(transfer.RedirectURI);if e!=nil{t.Fatal(e)}
 finish:=call("GET",callback.RequestURI(),start.Result().Cookies()[0],"");if finish.Code!=303{t.Fatal("callback",finish.Code,finish.Body.String())};var cookie *http.Cookie;for _,c:=range finish.Result().Cookies(){if c.Name==gateway.CookieSession{cookie=c}};if cookie==nil||!cookie.HttpOnly||!cookie.Secure{t.Fatal("unsafe cookie")}
 if r:=call("GET",callback.RequestURI(),start.Result().Cookies()[0],"");r.Code!=401{t.Fatal("replayed callback",r.Code)}
 if r:=call("GET","/api/v1/me",cookie,"");r.Code!=200||!strings.Contains(r.Body.String(),`"profile":null`){t.Fatal("new account",r.Code,r.Body.String())}
 status:=func(want string){r:=call("GET",gateway.APIPath+"auth/session",cookie,"");if r.Code!=200||!strings.Contains(r.Body.String(),want)||strings.Contains(r.Body.String(),"0x")||strings.Contains(r.Body.String(),`"financialAuthority":true`){t.Fatal("wallet status",r.Code,r.Body.String())}}
 status(`"walletLinked":false`)
 key:=walletTestKey(t);binding:=mustRandom(t);ch,e:=central.wallet.Begin(ctx,source.Token,key.Address(),"eoa",true,binding);if e!=nil{t.Fatal(e)}
 if _,e=central.wallet.Complete(ctx,source.Token,ch.ChallengeID,walletTestSign(t,key,ch.Message+"modified"),binding);e==nil{t.Fatal("forged wallet authorization accepted")};status(`"walletLinked":false`)
 if _,e=central.wallet.Complete(ctx,source.Token,ch.ChallengeID,walletTestSign(t,key,ch.Message),binding);e!=nil{t.Fatal(e)};status(`"walletLinked":true`)
 if e=central.wallet.Unlink(ctx,source.Token);e!=nil{t.Fatal(e)};status(`"walletLinked":false`)
 handle:="ss_"+strings.ReplaceAll(id,"-","")[:20]
 profile:=func(public bool)string{b,_:=json.Marshal(ss.Input{Handle:handle,DisplayName:"Test account",Bio:"Private bio",Public:public});return string(b)}
 if r:=call("PUT","/api/v1/me",nil,profile(true));r.Code!=401{t.Fatal("guest mutation",r.Code)}
 if r:=call("PUT","/api/v1/me",cookie,profile(false));r.Code!=200{t.Fatal("save",r.Code,r.Body.String())}
 if r:=call("GET","/api/v1/profiles/"+handle,nil,"");r.Code!=404{t.Fatal("private profile leaked",r.Code)}
 forged:=&http.Cookie{Name:gateway.CookieSession,Value:encodeBytes(mustRandom(t))};if r:=call("GET","/api/v1/me",forged,"");r.Code!=401{t.Fatal("forged session accepted",r.Code)}
 req:=httptest.NewRequest("GET",ss.Origin+"/api/v1/me",nil);req.AddCookie(cookie);req.AddCookie(cookie);w:=httptest.NewRecorder();h.ServeHTTP(w,req);if w.Code!=401{t.Fatal("ambiguous session accepted",w.Code)}
 req=httptest.NewRequest("PUT",ss.Origin+"/api/v1/me",strings.NewReader(profile(true)));req.AddCookie(cookie);req.Header.Set("Origin","https://doobtube.420integrated.org");req.Header.Set("Content-Type","application/json");w=httptest.NewRecorder();h.ServeHTTP(w,req);if w.Code<400{t.Fatal("cross-application mutation accepted",w.Code)}
 authorityOffline.Store(true);r:=call("GET","/api/v1/me",cookie,"");authorityOffline.Store(false);if r.Code!=503||strings.Contains(r.Body.String(),"Private bio"){t.Fatal("authority outage leaked profile",r.Code)}

 if r:=call("PUT","/api/v1/me",cookie,profile(true));r.Code!=200{t.Fatal("publish",r.Code,r.Body.String())}
 if r:=call("GET","/api/v1/profiles/"+handle,nil,"");r.Code!=200||strings.Contains(r.Body.String(),"subject"){t.Fatal("public profile",r.Code,r.Body.String())}
 if r:=call("POST","/api/v1/me/lifecycle",cookie,`{"action":"deactivate"}`);r.Code!=200{t.Fatal("deactivate",r.Code)}
 if r:=call("GET","/api/v1/profiles/"+handle,nil,"");r.Code!=404{t.Fatal("deactivated profile leaked")}
 if r:=call("POST","/api/v1/me/lifecycle",cookie,`{"action":"reactivate"}`);r.Code!=200{t.Fatal("reactivate",r.Code)}
 if r:=call("POST","/api/v1/me/lifecycle",cookie,`{"action":"delete"}`);r.Code!=200{t.Fatal("delete",r.Code)}
 if r:=call("PUT","/api/v1/me",cookie,profile(true));r.Code!=403{t.Fatal("deleted profile restored",r.Code)}
 if r:=call("POST",gateway.APIPath+"auth/logout",cookie,"");r.Code!=200{t.Fatal("logout",r.Code,r.Body.String())}
 if r:=call("GET","/api/v1/me",cookie,"");r.Code!=401{t.Fatal("revoked cookie accepted",r.Code)}
 // A subsequent sign-on without optional consent must not disclose even false.
 start=call("GET",gateway.APIPath+"auth/start",nil,"");u,e=url.Parse(start.Header().Get("Location"));if e!=nil{t.Fatal(e)};q=u.Query();request=SSORequest{App:q.Get("app"),RedirectURI:q.Get("redirect_uri"),State:q.Get("state"),CodeChallenge:q.Get("code_challenge")};transfer,e=central.sso.Authorize(ctx,source.Token,request,true,mustRandom(t));if e!=nil{t.Fatal(e)};callback,e=url.Parse(transfer.RedirectURI);if e!=nil{t.Fatal(e)};finish=call("GET",callback.RequestURI(),start.Result().Cookies()[0],"");if finish.Code!=303{t.Fatal("renew",finish.Code)};for _,c:=range finish.Result().Cookies(){if c.Name==gateway.CookieSession{cookie=c}}
 if r:=call("GET",gateway.APIPath+"auth/session",cookie,"");r.Code!=200||strings.Contains(r.Body.String(),"walletLinked"){t.Fatal("wallet consent bypass",r.Code,r.Body.String())}
 if e=central.sessions.Logout(ctx,source.Token);e!=nil{t.Fatal(e)};if r:=call("GET",gateway.APIPath+"auth/session",cookie,"");r.Code!=200||!strings.Contains(r.Body.String(),`"authenticated":false`){t.Fatal("parent revocation",r.Code,r.Body.String())}
 _=io.EOF
}
