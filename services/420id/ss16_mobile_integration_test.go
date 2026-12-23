//go:build account420_integration
package account
import(
 "bytes"
 "context"
 "encoding/json"
 "crypto/sha256"
 "crypto/ed25519"
 "os"
 "path/filepath"
 notify "github.com/420integrated/420-integrated/notifications/runtime"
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
func TestSS16ActualNativeSessionAndRecovery(t *testing.T){
 ctx:=context.Background();db:=sessionDB(t);if e:=gateway.Migrate(ctx,db);e!=nil{t.Fatal(e)};if e:=ss.Migrate(ctx,db);e!=nil{t.Fatal(e)}
 store,e:=NewStore(db,[]string{"bong-goggles",ss.AppID});if e!=nil{t.Fatal(e)};mail:=&testMailer{};auth,e:=NewAuth(store,mail,testOrigin,testRP);if e!=nil{t.Fatal(e)}
 id,_:=newID();email:=id+"@example.org";secret:=bytes.Repeat([]byte{42},32)
 central,e:=NewAcceptanceHandler(auth,AcceptanceConfig{Emails:[]string{email},RateKey:mustRandom(t),SessionApp:"bong-goggles",ProfileMode:true,WalletMode:true,WalletChainID:420,SSOClients:[]SSOClient{{App:ss.AppID,Name:"SmokeSignals",RedirectURI:ss.Origin+gateway.APIPath+"auth/callback",Secret:encodeBytes(secret)}}});if e!=nil{t.Fatal(e)}
 source:=mustIssueSession(t,central.sessions,freshEmail(t,auth,mail,email).Proof)
 // Exercise real central confidential HTTP handlers via an in-process transport,
 // not a fabricated SSO response. Deployment TLS is a separate gate.
 client:=&http.Client{Transport:ssTransport(func(r *http.Request)(*http.Response,error){r.URL.Scheme="https";r.URL.Host=strings.TrimPrefix(testOrigin,"https://");r.Host=r.URL.Host;r.RemoteAddr="127.0.0.23:12345";q:=httptest.NewRequest(r.Method,testOrigin+r.URL.Path,r.Body);q.Header=r.Header.Clone();q.RemoteAddr=r.RemoteAddr;w:=httptest.NewRecorder();central.ServeHTTP(w,q);return w.Result(),nil})}
 g,e:=gateway.New(gateway.Config{AppID:ss.AppID,DB:db,ClientSecret:secret,SessionKey:bytes.Repeat([]byte{31},32),TrustedTLSProxy:true,Client:client});if e!=nil{t.Fatal(e)}
 h,e:=ss.New(db,g);if e!=nil{t.Fatal(e)}
 call:=func(method,path string,cookie *http.Cookie,body string)*httptest.ResponseRecorder{r:=httptest.NewRequest(method,ss.Origin+path,strings.NewReader(body));r.RemoteAddr="198.51.100.91:12345";if cookie!=nil{r.AddCookie(cookie)};if method!="GET"{if path!=gateway.APIPath+"native/redeem"{r.Header.Set("Origin",ss.Origin)};if body!=""{r.Header.Set("Content-Type","application/json")}};w:=httptest.NewRecorder();h.ServeHTTP(w,r);return w}

 verifier:=encodeBytes(mustRandom(t));proof:=sha256.Sum256([]byte(verifier));state:=encodeBytes(mustRandom(t))
 start:=call("GET",gateway.APIPath+"native/start?challenge="+encodeBytes(proof[:])+"&state="+state,nil,"")
 if start.Code!=303{t.Fatal("native start",start.Code,start.Body.String())}
 u,e:=url.Parse(start.Header().Get("Location"));if e!=nil{t.Fatal(e)};q:=u.Query()
 transfer,e:=central.sso.Authorize(ctx,source.Token,SSORequest{App:q.Get("app"),RedirectURI:q.Get("redirect_uri"),State:q.Get("state"),CodeChallenge:q.Get("code_challenge")},true,mustRandom(t));if e!=nil{t.Fatal(e)}
 callback,e:=url.Parse(transfer.RedirectURI);if e!=nil{t.Fatal(e)}
 finish:=call("GET",callback.RequestURI(),start.Result().Cookies()[0],"");if finish.Code!=303{t.Fatal("callback",finish.Code,finish.Body.String())}
 for _,c:=range finish.Result().Cookies(){if c.Name==gateway.CookieSession{t.Fatal("browser received native session")}}
 link,e:=url.Parse(finish.Header().Get("Location"));if e!=nil||link.Scheme!="org.integrated420.smokesignals"||link.Host!="auth"||link.Path!="/callback"||link.Query().Get("state")!=state{t.Fatal("invalid native callback",link,e)}
 redeem:=func(v string)*httptest.ResponseRecorder{raw,_:=json.Marshal(map[string]string{"code":link.Query().Get("code"),"verifier":v});return call("POST",gateway.APIPath+"native/redeem",nil,string(raw))}
 if w:=redeem(encodeBytes(mustRandom(t)));w.Code!=401{t.Fatal("wrong verifier",w.Code)}
 w:=redeem(verifier);if w.Code!=200{t.Fatal("redeem",w.Code,w.Body.String())}
 var cookie *http.Cookie;for _,c:=range w.Result().Cookies(){if c.Name==gateway.CookieSession{cookie=c}}
 if cookie==nil||!cookie.Secure||!cookie.HttpOnly||cookie.Domain!=""{t.Fatal("unsafe native cookie")}
 if w=redeem(verifier);w.Code!=401{t.Fatal("native replay",w.Code)}
 if w=call("GET",gateway.APIPath+"auth/session",cookie,"");w.Code!=200||!strings.Contains(w.Body.String(),`"authenticated":true`)||!strings.Contains(w.Body.String(),`"financialAuthority":false`){t.Fatal("native account status",w.Code,w.Body.String())}
 handle:="ss_"+strings.ReplaceAll(id,"-","")[:20]
 if w=call("PUT","/api/v1/me",cookie,`{"handle":"`+handle+`","displayName":"Native account","public":false}`);w.Code!=200{t.Fatal("profile",w.Code,w.Body.String())}
 command,_:=newID();payload,_:=json.Marshal(ss.SignalCommand{CommandID:command,Action:"create",Parts:[]string{"private draft"},Audience:"private"})
 w=call("POST","/api/v1/signals/commands",cookie,string(payload));if w.Code!=200&&w.Code!=201{t.Fatal("create",w.Code,w.Body.String())}
 receipt:=call("GET","/api/v1/signals/commands/"+command,cookie,"");if receipt.Code!=200||!strings.Contains(receipt.Body.String(),`"applied":true`)||strings.Contains(receipt.Body.String(),"private draft"){t.Fatal("receipt",receipt.Code,receipt.Body.String())}
 if w=call("POST","/api/v1/signals/commands",cookie,string(payload));w.Code!=409{t.Fatal("duplicate command",w.Code)}
 if w=call("GET","/api/v1/signals/commands/"+command,nil,"");w.Code!=401&&w.Code!=404{t.Fatal("guest receipt",w.Code)}
 var devices *notify.SmokeDevices
 sourceCredential:=strings.Repeat("S",40);ownerCredential:=strings.Repeat("O",40)
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 if r.URL.Path=="/devices"{devices.ServeHTTP(w,r);return}
 r.Host="smokesignals.420integrated.org";h.ServeHTTP(w,r)
 }));defer server.Close()
 pub,priv,e:=ed25519.GenerateKey(nil);if e!=nil{t.Fatal(e)}
 dir:=t.TempDir();if e=os.Chmod(dir,0700);e!=nil{t.Fatal(e)}
 tokenFile:=filepath.Join(dir,"fcm");if e=os.WriteFile(tokenFile,[]byte(strings.Repeat("A",40)),0600);e!=nil{t.Fatal(e)}
 devices,e=notify.OpenSmokeDevices(notify.SmokeDeviceConfig{Credential:ownerCredential,SourceURL:server.URL+"/api/v1/internal/mobile/push-authority",SourceCredential:sourceCredential,StorePath:filepath.Join(dir,"devices.enc"),StoreKey:bytes.Repeat([]byte{77},32),SigningSeed:priv.Seed(),FCMProject:"smoke-test",FCMTokenFile:tokenFile},server.Client());if e!=nil{t.Fatal(e)};defer devices.Close()
 if e=h.ConfigureMobilePushWithClient(ss.MobilePushConfig{URL:server.URL+"/devices",Credential:ownerCredential,SourceCredential:sourceCredential,ReceiptKey:pub},server.Client());e!=nil{t.Fatal(e)}
 install,_:=newID();deviceToken:=strings.Repeat("X",64);device,_:=json.Marshal(map[string]string{"operation":"register","platform":"android","installation":install,"token":deviceToken})
 if w=call("POST","/api/v1/mobile/push",cookie,string(device));w.Code!=403{t.Fatal("no consent",w.Code)}
 if w=call("PUT","/api/v1/notifications/preferences",cookie,`{"kind":"like","channel":"push","enabled":true}`);w.Code!=200{t.Fatal("consent",w.Code,w.Body.String())}
 if w=call("POST","/api/v1/mobile/push",cookie,string(device));w.Code!=200||!strings.Contains(w.Body.String(),"registered"){t.Fatal("registration",w.Code,w.Body.String())}
 raw,e:=os.ReadFile(filepath.Join(dir,"devices.enc"));if e!=nil||bytes.Contains(raw,[]byte(deviceToken)){t.Fatal("device token not encrypted")}
 if w=call("PUT","/api/v1/notifications/preferences",cookie,`{"kind":"like","channel":"push","enabled":false}`);w.Code!=200{t.Fatal("withdraw consent",w.Code)}
 if w=call("POST","/api/v1/mobile/push",cookie,string(device));w.Code!=403{t.Fatal("withdrawal",w.Code)}
 if w=call("POST",gateway.APIPath+"auth/logout",cookie,"");w.Code!=200{t.Fatal("logout",w.Code)}
 if w=call("POST","/api/v1/mobile/push",cookie,string(device));w.Code!=401{t.Fatal("revoked session",w.Code)}
}
