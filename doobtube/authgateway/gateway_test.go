package authgateway

import (
 "bytes"
 "context"
 "crypto"
 "crypto/rand"
 "crypto/rsa"
 "crypto/sha256"
 "crypto/x509"
 "database/sql"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "encoding/pem"
 "fmt"
 "io"
 "net"
 "net/http"
 "net/http/httptest"
 "net/url"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "sync"
 "sync/atomic"
 "testing"
 "time"

 worker "github.com/420integrated/420-integrated/compute/worker"
 mediaapi "github.com/420integrated/420-integrated/media/api"
 mediasecurity "github.com/420integrated/420-integrated/media/security"
 account "github.com/420integrated/420-integrated/services/420id"
 appgateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
 _ "github.com/lib/pq"
)

const subjectA="23456789-1234-4234-8234-123456789abc"
const subjectB="33456789-1234-4234-8234-123456789abc"
type accountFixture struct{mu sync.Mutex; subjects map[string]string}
func(a *accountFixture) Current(_ context.Context,r *http.Request)(string,error){a.mu.Lock();defer a.mu.Unlock();v:=a.subjects[cookie(r,appgateway.CookieSession)];if v==""{return "",appgateway.ErrNotAuthenticated};return v,nil}
func(a *accountFixture) ServeHTTP(w http.ResponseWriter,r *http.Request){reply(w,200,map[string]bool{"signedOut":true})}
func fixture(t *testing.T,backend string)(*Gateway,*accountFixture){
 t.Helper()
 f:=&accountFixture{subjects:map[string]string{strings.Repeat("A",43):subjectA,strings.Repeat("B",43):subjectB}}
 g,e:=newGateway(Config{ChainID:420,Network:"testnet",BackendURL:backend,AssertionKey:bytes.Repeat([]byte{9},32),TrustedTLSProxy:true},f);if e!=nil{t.Fatal(e)}
 g.verifyProof=func(_ context.Context,kind,wallet,message,sig string)(bool,error){return kind=="eoa"&&account.VerifyApplicationWalletProof(message,wallet,sig),nil}
 return g,f
}
type browser struct{handler http.Handler;cookies map[string]*http.Cookie}
func newBrowser(h http.Handler)*browser{return &browser{h,map[string]*http.Cookie{}}}
func (b *browser) call(method,path string,body any,origin string,headers map[string]string)*httptest.ResponseRecorder{
 var raw []byte;if body!=nil{raw,_=json.Marshal(body)}
 r:=httptest.NewRequest(method,Origin+path,bytes.NewReader(raw))
 if origin!=""{r.Header.Set("Origin",origin)}
 if body!=nil{r.Header.Set("Content-Type","application/json")}
 for k,v:=range headers{r.Header.Set(k,v)}
 for _,c:=range b.cookies{r.AddCookie(c)}
 w:=httptest.NewRecorder();b.handler.ServeHTTP(w,r)
 for _,c:=range w.Result().Cookies(){if c.MaxAge<0{delete(b.cookies,c.Name)}else{b.cookies[c.Name]=c}}
 return w
}
func want(t *testing.T,w *httptest.ResponseRecorder,status int){t.Helper();if w.Code!=status{t.Fatalf("status=%d want=%d: %s",w.Code,status,w.Body.String())}}
func key(t *testing.T,b byte)*worker.Secp256k1ExecutionKey{t.Helper();k,e:=worker.NewSecp256k1ExecutionKey(bytes.Repeat([]byte{b},32));if e!=nil{t.Fatal(e)};return k}
func sign(t *testing.T,k *worker.Secp256k1ExecutionKey,message string)string{t.Helper();sig,e:=k.SignDigest(account.ApplicationWalletProofDigest(message));if e!=nil{t.Fatal(e)};return "0x"+hex.EncodeToString(sig)}
func challenge(t *testing.T,b *browser,k *worker.Secp256k1ExecutionKey)string{
 t.Helper();w:=b.call("POST","/doobtube-auth/challenge",map[string]any{"Wallet":k.Address(),"Kind":"eoa","ChainID":420},Origin,nil);want(t,w,200)
 var v struct{Message string};if json.Unmarshal(w.Body.Bytes(),&v)!=nil||!strings.Contains(v.Message,k.Address()){t.Fatal("wrong challenge")}
 return v.Message
}
func login(t *testing.T,b *browser,k *worker.Secp256k1ExecutionKey){t.Helper();m:=challenge(t,b,k);w:=b.call("POST","/doobtube-auth/verify",map[string]string{"Signature":sign(t,k,m)},Origin,nil);want(t,w,200);if b.cookies[SessionCookie]==nil||!b.cookies[SessionCookie].Secure||!b.cookies[SessionCookie].HttpOnly||b.cookies[SessionCookie].SameSite!=http.SameSiteStrictMode{t.Fatal("unsafe cookie")};if !strings.Contains(w.Body.String(),k.Address())||strings.Contains(w.Body.String(),"mediaToken"){t.Fatal("invalid browser session")}}
func sessionToken(t *testing.T,g *Gateway,b *browser)string{t.Helper();g.mu.Lock();defer g.mu.Unlock();s,ok:=g.sessions[digest(b.cookies[SessionCookie].Value)];if !ok{t.Fatal("session absent")};return s.mediaToken}
func TestDoobTubeWalletProofAndIsolation(t *testing.T){
 backend:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){reply(w,200,map[string]bool{"ok":true})}));defer backend.Close()
 g,f:=fixture(t,backend.URL);b:=newBrowser(g);k:=key(t,0x42);other:=key(t,0x43)
 want(t,b.call("GET","/v1/feed",nil,"",nil),200)
 want(t,b.call("POST","/native/media/v1/notifications/subscriptions",map[string]any{},Origin,nil),401)
 want(t,b.call("POST","/doobtube-auth/challenge",map[string]any{"Wallet":k.Address(),"Kind":"eoa","ChainID":420},"https://other.example",nil),403)
 want(t,b.call("POST","/doobtube-auth/challenge",map[string]any{"Wallet":k.Address(),"Kind":"eoa","ChainID":421},Origin,nil),400)
 m:=challenge(t,b,k);flowCookie:=b.cookies[FlowCookie]
 want(t,b.call("POST","/doobtube-auth/verify",map[string]string{"Signature":sign(t,other,m)},Origin,nil),403)
 b.cookies[FlowCookie]=flowCookie
 want(t,b.call("POST","/doobtube-auth/verify",map[string]string{"Signature":sign(t,k,m)},Origin,nil),401)
 b.cookies[appgateway.CookieSession]=&http.Cookie{Name:appgateway.CookieSession,Value:strings.Repeat("A",43)}
 login(t,b,k);token:=sessionToken(t,g,b)
 claims,e:=g.Verify(context.Background(),token);if e!=nil||claims.Actor!=k.Address()||claims.Capabilities["media.moderate"]||claims.Capabilities["pay.spend"]{t.Fatal("wrong capability scope",claims,e)}
 b.cookies[appgateway.CookieSession]=&http.Cookie{Name:appgateway.CookieSession,Value:strings.Repeat("B",43)}
 w:=b.call("GET","/doobtube-auth/session",nil,"",nil);want(t,w,200);if !strings.Contains(w.Body.String(),subjectB)||!strings.Contains(w.Body.String(),"\"walletVerified\":false"){t.Fatal("account switch retained wallet")}
 if _,e=g.Verify(context.Background(),token);e==nil{t.Fatal("cross-account token survived")}
 login(t,b,k);token=sessionToken(t,g,b)
 f.mu.Lock();delete(f.subjects,strings.Repeat("B",43));f.mu.Unlock()
 if _,e=g.Verify(context.Background(),token);e==nil{t.Fatal("central revocation ignored")}
 delete(b.cookies,appgateway.CookieSession);login(t,b,k);token=sessionToken(t,g,b)
 g.now=func()time.Time{return time.Now().Add(16*time.Minute)}
 if _,e=g.Verify(context.Background(),token);e==nil{t.Fatal("expiry ignored")}
 g.now=time.Now;login(t,b,k);token=sessionToken(t,g,b)
 want(t,b.call("POST","/doobtube-auth/logout",map[string]any{},Origin,nil),200)
 if _,e=g.Verify(context.Background(),token);e==nil{t.Fatal("logout did not revoke token")}
}
func TestDoobTubeContractProofRechecked(t *testing.T){
 backend:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){reply(w,200,map[string]bool{"ok":true})}));defer backend.Close()
 g,_:=fixture(t,backend.URL)
 var magic atomic.Bool;magic.Store(true);rpc:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  var req struct{Method string;Params []json.RawMessage}
  _=json.NewDecoder(r.Body).Decode(&req);var out string
  switch req.Method{case "eth_chainId":out="0x1a4";case "eth_getCode":out="0x6001600155";case "eth_call":if string(req.Params[1])!="\"finalized\""{t.Error("not finalized")};if magic.Load(){out="0x1626ba7e"+strings.Repeat("0",56)}else{out="0x"+strings.Repeat("0",64)};default:t.Error("unexpected RPC")}
  reply(w,200,map[string]any{"jsonrpc":"2.0","id":1,"result":out})
 }));defer rpc.Close()
 v,e:=account.NewWallet1271RPC(rpc.URL,420,rpc.Client());if e!=nil{t.Fatal(e)}
 g.verifyProof=func(ctx context.Context,kind,wallet,message,signature string)(bool,error){if kind!="contract"{return false,nil};return v.VerifyContractSignature(ctx,420,wallet,message,signature)}
 b:=newBrowser(g);address:="0x"+strings.Repeat("a",40)
 want(t,b.call("POST","/doobtube-auth/challenge",map[string]any{"Wallet":address,"Kind":"contract","ChainID":420},Origin,nil),200)
 want(t,b.call("POST","/doobtube-auth/verify",map[string]string{"Signature":"0x"+strings.Repeat("1",130)},Origin,nil),200)
 token:=sessionToken(t,g,b);if _,e=g.Verify(context.Background(),token);e!=nil{t.Fatal(e)}
 magic.Store(false)
 if _,e=g.Verify(context.Background(),token);e==nil{t.Fatal("invalidated smart-account proof accepted")}
}
type ownerBackend struct{mediaapi.Backend}
func(ownerBackend) Compatibility(context.Context)(mediaapi.Compatibility,error){return mediaapi.Compatibility{ServiceID:mediaapi.ServiceID,APIVersion:mediaapi.Version,CompatibilityMajor:1,MinimumClientMajor:1,ChainID:420,Network:"testnet"},nil}
func(ownerBackend) Capabilities(context.Context)(mediaapi.Capabilities,error){return mediaapi.Capabilities{ServiceID:mediaapi.ServiceID,APIVersion:mediaapi.Version,Compatibility:1,Features:map[string]bool{},Resources:[]string{"assets","search","notifications"}},nil}
func(ownerBackend) ListAssets(context.Context,string,int)(mediaapi.Page[mediaapi.Asset],error){return mediaapi.Page[mediaapi.Asset]{Items:[]mediaapi.Asset{{ID:"public",Visibility:"PUBLIC",State:"READY"},{ID:"private",Visibility:"PRIVATE",State:"READY"}}},nil}
func(ownerBackend) GetAsset(_ context.Context,id string)(mediaapi.Asset,error){visibility:="PRIVATE";if id=="public"{visibility="PUBLIC"};return mediaapi.Asset{ID:id,Visibility:visibility,State:"READY"},nil}
func(ownerBackend) CreateSubscription(_ context.Context,q mediaapi.CreateSubscriptionRequest,_ string)(mediaapi.Subscription,error){return mediaapi.Subscription{ID:q.ID,UserRef:q.UserRef,Topic:q.Topic,Channel:q.Channel,PromotionalOptIn:q.PromotionalOptIn},nil}
func(ownerBackend) GetLivestream(_ context.Context,id,controller string)(mediaapi.Livestream,error){return mediaapi.Livestream{ID:id,Controller:controller,Status:"active"},nil}

// A boundary fixture deliberately returns no storage authority. It verifies
// exact wallet scoping and response binding across the actual Go/Python relay.
type scopedRelayFixture struct{}
func relayView(ctx context.Context,id string)(mediaapi.UploadView,error){
 c,ok:=mediaapi.AuthenticatedActor(ctx);if !ok{return mediaapi.UploadView{},fmt.Errorf("no verified actor")}
 return mediaapi.UploadView{ID:id,AssetID:c.Wallet,Size:1,Offset:0,State:"RECEIVING",ChunkBytes:mediaapi.UploadChunkBytes,ExpiresAt:time.Now().Add(time.Minute)},nil
}
func(scopedRelayFixture)Admit(ctx context.Context,_ mediaapi.UploadAdmission)(mediaapi.UploadView,error){return relayView(ctx,strings.Repeat("a",64))}
func(scopedRelayFixture)Status(ctx context.Context,id string)(mediaapi.UploadView,error){return relayView(ctx,id)}
func(scopedRelayFixture)Append(ctx context.Context,id string,_ mediaapi.UploadChunk)(mediaapi.UploadView,error){return relayView(ctx,id)}
func(scopedRelayFixture)Finish(ctx context.Context,id string)(mediaapi.UploadView,error){return relayView(ctx,id)}
func(scopedRelayFixture)Abandon(ctx context.Context,id string)(mediaapi.UploadView,error){return relayView(ctx,id)}
func(scopedRelayFixture)Retire(ctx context.Context,id string)(mediaapi.UploadView,error){return relayView(ctx,id)}
func(scopedRelayFixture)ReadPrivate(context.Context,string)([]byte,error){return nil,fmt.Errorf("private owner transport only")}

type denyModerator struct{}
func(denyModerator)CanModerate(context.Context,string)(bool,error){return false,nil}
func writeJSON(t *testing.T,path string,v any){t.Helper();b,e:=json.Marshal(v);if e!=nil{t.Fatal(e)};if e=os.WriteFile(path,b,0600);e!=nil{t.Fatal(e)}}
func TestDoobTubeActualPythonAndMedia(t *testing.T){
 root,e:=filepath.Abs("../..");if e!=nil{t.Fatal(e)}
 td:=t.TempDir();listener,e:=net.Listen("tcp","127.0.0.1:0");if e!=nil{t.Fatal(e)};port:=listener.Addr().(*net.TCPAddr).Port;listener.Close()
 backend:=fmt.Sprintf("http://127.0.0.1:%d",port)
 g,_:=fixture(t,backend);secret:=bytes.Repeat([]byte{8},32)
 internal,e:=g.IntrospectionHandler(secret);if e!=nil{t.Fatal(e)};tls:=httptest.NewTLSServer(internal);defer tls.Close()
 remote,e:=NewRemoteVerifier(tls.URL+"/v1/session/introspect",secret,tls.Client());if e!=nil{t.Fatal(e)}
 limiter,e:=mediasecurity.NewRateLimiter(50,time.Minute);if e!=nil{t.Fatal(e)}
 mod,e:=mediasecurity.NewModerationService(denyModerator{},limiter);if e!=nil{t.Fatal(e)}
 owner,e:=mediaapi.NewSecureServer(ownerBackend{},mediaapi.SecurityConfig{Sessions:remote,Moderation:mod,ExpectedChainID:420,ExpectedNetwork:"testnet"});if e!=nil{t.Fatal(e)}
 if e=owner.ConfigureScopedUploads(scopedRelayFixture{});e!=nil{t.Fatal(e)}
 media:=httptest.NewServer(owner.Handler());defer media.Close()
 // Externally signed test Registry observation using the real verifier.
 rsaKey,e:=rsa.GenerateKey(rand.Reader,2048);if e!=nil{t.Fatal(e)}
 der,e:=x509.MarshalPKIXPublicKey(&rsaKey.PublicKey);if e!=nil{t.Fatal(e)}
 pub:=pem.EncodeToMemory(&pem.Block{Type:"PUBLIC KEY",Bytes:der})
 pubfile:=filepath.Join(td,"public.pem");if e=os.WriteFile(pubfile,pub,0600);e!=nil{t.Fatal(e)}
 now:=time.Now().Unix()
 row:=func(name,id string,endpoint any)map[string]any{return map[string]any{"name":name,"service_id":id,"revision":1,"active":true,"deprecated":false,"api_version":"v1","endpoint":endpoint}}
 payload,_:=json.Marshal(map[string]any{"schema":"doobtube-registry-discovery-v1","chain_id":420,"network":"testnet","issued_at":now,"expires_at":now+240,"services":[]any{row("420Registry","420/service/protocol-registry/v1",nil),row("420Media","420/service/media/v1",media.URL)}})
 digest:=sha256.Sum256(append([]byte("420/DOOBTUBE/REGISTRY-DISCOVERY/V1\x00"),payload...));sig,e:=rsa.SignPKCS1v15(rand.Reader,rsaKey,crypto.SHA256,digest[:]);if e!=nil{t.Fatal(e)}
 manifest:=filepath.Join(td,"manifest.json");writeJSON(t,manifest,map[string]string{"payload":base64.StdEncoding.EncodeToString(payload),"signature":base64.StdEncoding.EncodeToString(sig)})
 ph:=sha256.Sum256(pub)
 if e=os.WriteFile(filepath.Join(td,"index.html"),[]byte("DoobTube"),0600);e!=nil{t.Fatal(e)}
 config:=filepath.Join(td,"config.json")
 writeJSON(t,config,map[string]any{"schema":"doobtube-nonproduction-v1","production":false,"authEdge":true,"bind":map[string]any{"host":"127.0.0.1","port":port},"runtime":map[string]any{"chainId":420,"network":"testnet","databasePath":filepath.Join(td,"app.sqlite"),"webRoot":td},"nativeDiscovery":map[string]any{"manifest":manifest,"publicKey":pubfile,"publicKeySha256":hex.EncodeToString(ph[:]),"allowLoopback":true,"pins":map[string]any{"420Media":map[string]string{"origin":media.URL,"address":"127.0.0.1"}}}})
 var log bytes.Buffer;cmd:=exec.Command("python3","-m","doobtube.ops.server","--config",config);cmd.Dir=root;cmd.Env=append(os.Environ(),"DOOBTUBE_EDGE_KEY="+base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{9},32)));cmd.Stdout=&log;cmd.Stderr=&log
 if e=cmd.Start();e!=nil{t.Fatal(e)}
 defer func(){_ =cmd.Process.Kill();_ =cmd.Wait();if t.Failed(){t.Log(log.String())}}()
 ready:=false;for i:=0;i<100;i++{res,e:=http.Get(backend+"/v1/health");if e==nil{res.Body.Close();ready=res.StatusCode==200;if ready{break}};time.Sleep(50*time.Millisecond)};if !ready{t.Fatal("Python listener not ready")}
 b:=newBrowser(g);other:=newBrowser(g);k:=key(t,0x42);k2:=key(t,0x43)
 public:=b.call("GET","/v1/feed",nil,"",nil);want(t,public,200);if !strings.Contains(public.Body.String(),"public")||strings.Contains(public.Body.String(),"private"){t.Fatal("anonymous feed isolation")}
 want(t,b.call("GET","/v1/preferences",nil,"",nil),401)
 want(t,b.call("GET","/v1/preferences",nil,"",map[string]string{"X-DoobTube-Assertion":"forged"}),401)
 b.cookies[appgateway.CookieSession]=&http.Cookie{Name:appgateway.CookieSession,Value:strings.Repeat("A",43)}
 other.cookies[appgateway.CookieSession]=&http.Cookie{Name:appgateway.CookieSession,Value:strings.Repeat("B",43)}
 want(t,b.call("PUT","/v1/preferences",map[string]bool{"autoplay":true},Origin,map[string]string{"Idempotency-Key":"same"}),200)
 want(t,other.call("PUT","/v1/preferences",map[string]bool{"autoplay":false},Origin,map[string]string{"Idempotency-Key":"same"}),200)
 w:=b.call("GET","/v1/preferences",nil,"",nil);want(t,w,200);if !strings.Contains(w.Body.String(),"\"autoplay\":true"){t.Fatal("cross-account preference leak")}
 w=other.call("GET","/v1/preferences",nil,"",nil);want(t,w,200);if !strings.Contains(w.Body.String(),"\"autoplay\":false"){t.Fatal("cross-account preference leak")}
 payloadSub:=map[string]any{"id":"sub-1","user_ref":k.Address(),"topic":"creator:public","channel":"in_app","minimum_severity":0,"minimum_finality":"FINALIZED","promotional_opt_in":false}
 path:="/native/media/v1/notifications/subscriptions"
 want(t,b.call("POST",path,payloadSub,Origin,map[string]string{"Idempotency-Key":"sub"}),401)
 login(t,b,k);login(t,other,k2);token:=sessionToken(t,g,b)
 admit:="/native/media/v1/uploads/admit";uploadPath:="/native/media/v1/uploads/"+strings.Repeat("a",64)
 w=b.call("POST",admit,map[string]any{},Origin,map[string]string{"Idempotency-Key":"admit"});want(t,w,200);if !strings.Contains(strings.ToLower(w.Body.String()),strings.ToLower(k.Address())){t.Fatal("wallet was not bound to scoped relay")}
 want(t,b.call("GET",uploadPath,nil,"",nil),200)
 want(t,b.call("POST",uploadPath+"/chunk",map[string]any{"offset":0,"data":"eA==","sha256":strings.Repeat("a",64)},Origin,map[string]string{"Idempotency-Key":"chunk"}),200)
 want(t,b.call("POST","/native/media/v1/uploads/prepare",map[string]any{},Origin,nil),404)
 want(t,b.call("GET",uploadPath+"/content",nil,"",nil),404)
 want(t,b.call("POST",uploadPath+"/retire",map[string]any{},Origin,nil),404)
 want(t,b.call("POST",path,payloadSub,Origin,map[string]string{"Idempotency-Key":"sub"}),200)
 want(t,other.call("POST",path,payloadSub,Origin,map[string]string{"Idempotency-Key":"sub"}),403)
 want(t,b.call("POST",path,payloadSub,"https://other.example",map[string]string{"Idempotency-Key":"sub"}),403)
 live:="/native/media/v1/livestreams/live-1?controller="+k.Address()
 want(t,b.call("GET",live,nil,"",nil),200)
 want(t,other.call("GET",live,nil,"",nil),404)
 direct:=func(path,token string)int{r,_:=http.NewRequest("GET",media.URL+path,nil);if token!=""{r.Header.Set("Authorization","Bearer "+token)};res,e:=http.DefaultClient.Do(r);if e!=nil{t.Fatal(e)};defer res.Body.Close();return res.StatusCode}
 if direct("/v1/livestreams/live-1?controller="+k.Address(),"")!=401||direct("/v1/livestreams/live-1?controller="+k2.Address(),token)!=403{t.Fatal("owner boundary bypass")}
 want(t,b.call("POST","/doobtube-auth/logout",map[string]any{},Origin,nil),200)
 if direct("/v1/livestreams/live-1?controller="+k.Address(),token)!=401{t.Fatal("owner token survived logout")}
}
type transport func(*http.Request)(*http.Response,error)
func(f transport)RoundTrip(r *http.Request)(*http.Response,error){return f(r)}
func TestDoobTubeConfidentialSSO(t *testing.T){
 dsn:=os.Getenv("ACCOUNT420_TEST_DSN");if !strings.Contains(dsn,"account420_test"){t.Fatal("disposable PostgreSQL required")}
 db,e:=sql.Open("postgres",dsn);if e!=nil{t.Fatal(e)};defer db.Close()
 if e=appgateway.Migrate(context.Background(),db);e!=nil{t.Fatal(e)}
 active:=true;centralToken:=base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{55},32));exchangeCount:=0
 client:=&http.Client{Transport:transport(func(r *http.Request)(*http.Response,error){
  user,_,ok:=r.BasicAuth();if !ok||user!="doobtube"||r.URL.Host!="auth.420integrated.org"{t.Fatal("wrong confidential provider")}
  var q map[string]string;_ =json.NewDecoder(r.Body).Decode(&q);var result any
  now:=time.Now()
  switch r.URL.Path{
  case "/v1/sso/token":
   exchangeCount++;if q["redirectUri"]!=Origin+"/420id-api/auth/callback"||len(q["codeVerifier"])!=43{t.Fatal("wrong PKCE exchange")}
   result=map[string]any{"accessToken":centralToken,"tokenType":"Bearer","session":map[string]any{"subject":map[string]string{"app":"doobtube","sub":subjectA},"method":"sso","expiresAt":now.Add(time.Hour),"idleUntil":now.Add(time.Minute)}}
  case "/v1/sso/introspect":if q["token"]!=centralToken{t.Fatal("wrong central token")};result=map[string]any{"active":active,"subject":map[string]string{"app":"doobtube","sub":subjectA},"method":"sso","expiresAt":now.Add(time.Hour),"idleUntil":now.Add(time.Minute)}
  case "/v1/sso/revoke":active=false;result=map[string]bool{"revoked":true}
  default:t.Fatal("unexpected provider route",r.URL.Path)
  }
  raw,_:=json.Marshal(result);return &http.Response{StatusCode:200,Header:http.Header{"Content-Type":[]string{"application/json"}},Body:io.NopCloser(bytes.NewReader(raw))},nil
 })}
 a,e:=appgateway.New(appgateway.Config{AppID:"doobtube",DB:db,ClientSecret:bytes.Repeat([]byte{1},32),SessionKey:bytes.Repeat([]byte{2},32),Client:client,TrustedTLSProxy:true});if e!=nil{t.Fatal(e)}
 backend:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){reply(w,200,map[string]bool{"ok":true})}));defer backend.Close()
 g,e:=New(Config{Account:a,ChainID:420,Network:"testnet",BackendURL:backend.URL,AssertionKey:bytes.Repeat([]byte{9},32),TrustedTLSProxy:true});if e!=nil{t.Fatal(e)}
 b:=newBrowser(g)
 w:=b.call("GET","/420id-api/auth/start",nil,"",nil);want(t,w,303);u,e:=url.Parse(w.Header().Get("Location"));if e!=nil||u.Query().Get("app")!="doobtube"||u.Query().Get("code_challenge_method")!="S256"{t.Fatal("wrong SSO redirect")}
 flow:=b.cookies[appgateway.CookieFlow];callback:="/420id-api/auth/callback?code="+base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{3},32))+"&state="+u.Query().Get("state")
 w=b.call("GET",callback,nil,"",nil);want(t,w,303)
 w=b.call("GET","/doobtube-auth/session",nil,"",nil);want(t,w,200);if !strings.Contains(w.Body.String(),subjectA)||strings.Contains(w.Body.String(),centralToken){t.Fatal("account boundary")}
 b.cookies[appgateway.CookieFlow]=flow;want(t,b.call("GET",callback,nil,"",nil),401)
 login(t,b,key(t,0x42));token:=sessionToken(t,g,b)
 want(t,b.call("POST","/420id-api/auth/logout",nil,Origin,nil),200)
 if _,e=g.Verify(context.Background(),token);e==nil||active||exchangeCount!=1{t.Fatal("logout or PKCE replay boundary")}
}

type identityFixture struct{foreign bool}
func(f identityFixture) Verify(_ context.Context,chain int64,wallet,profile,label string)(account.OnChainIdentityDisplay,error){
 if f.foreign{wallet="0x"+strings.Repeat("b",40)}
 return account.OnChainIdentityDisplay{IdentityProfileID:profile,WalletAddress:wallet,ChainID:chain,IdentityActive:true,FinalizedBlockHash:"0x"+strings.Repeat("a",64),VerifiedAt:time.Now()},nil
}
func TestDoobTubeOptionalIdentityPresentation(t *testing.T){
 backend:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){reply(w,200,map[string]bool{"ok":true})}));defer backend.Close()
 g,_:=fixture(t,backend.URL);b:=newBrowser(g);k:=key(t,0x42);id:="0x"+strings.Repeat("a",64);path:="/doobtube-auth/profile?profile_id="+id
 want(t,b.call("GET",path,nil,"",nil),503)
 g.identityReader=identityFixture{};want(t,b.call("GET",path,nil,"",nil),401)
 login(t,b,k);token:=sessionToken(t,g,b)
 w:=b.call("GET",path,nil,"",nil);want(t,w,200);if !strings.Contains(w.Body.String(),"\"displayOnly\":true"){t.Fatal("profile authority drift")}
 g.identityReader=identityFixture{foreign:true};want(t,b.call("GET",path,nil,"",nil),503)
 if _,e:=g.Verify(context.Background(),token);e!=nil{t.Fatal("optional Identity blocked wallet session",e)}
}

func TestDT10PublicationGatewayRoute(t *testing.T){
 id:="dt-"+strings.Repeat("a",64);base:="/native/media/v1/publications/"+id
 play:="/native/media/v1/playback/"+id+"/"+strings.Repeat("b",80)+"."+strings.Repeat("c",43)
 for _,p:=range []string{base,base+"/locator",play}{
  if !optionalMediaRoute("GET",p)||!mediaRoute("GET",p){t.Fatal("read not routed",p)}
 }
 if !mediaRoute("HEAD",play)||!mediaRoute("POST",base)||mediaRoute("POST",base+"/locator")||mediaRoute("POST",play)||mediaRoute("GET",play+"x"){t.Fatal("route scope drift")}
 var assertionCount int
 backend:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Header.Get("Authorization")!=""||r.Header.Get("Cookie")!=""{t.Error("browser credentials forwarded")}
  if r.Header.Get("X-DoobTube-Assertion")!=""{assertionCount++}
  w.Header().Set("Content-Type","video/mp4");w.Header().Set("Content-Range","bytes 0-2/10");w.WriteHeader(206);_,_=w.Write([]byte{1,2,3})
 }));defer backend.Close()
 g,_:=fixture(t,backend.URL)
 b:=newBrowser(g)
 want(t,b.call("GET",play,nil,"",map[string]string{"Range":"bytes=0-2"}),206)
 if assertionCount!=0{t.Fatal("anonymous read received actor assertion")}
 want(t,b.call("POST",base,map[string]string{"action":"publish"},Origin,nil),401)
 want(t,b.call("GET",play,nil,"",map[string]string{"Sec-Fetch-Site":"cross-site"}),403)
 b.cookies[appgateway.CookieSession]=&http.Cookie{Name:appgateway.CookieSession,Value:strings.Repeat("A",43)}
 login(t,b,key(t,7))
 w:=b.call("GET",play,nil,"",map[string]string{"Range":"bytes=0-2"})
 want(t,w,206);if assertionCount!=1||w.Header().Get("Cache-Control")!="no-store"{t.Fatal("verified playback relay failed")}
}

func TestDT11BroadcastGatewayScope(t *testing.T){
 id:="10000000-0000-4000-8000-000000000001";base:="/native/media/v1/broadcasts"
 public:="/native/media/v1/broadcast-viewers/"+id+"/1"
 if !mediaRoute("GET",base)||!mediaRoute("GET",base+"/"+id)||!mediaRoute("POST",base+"/"+id+"/grant")||!mediaRoute("POST",base+"/"+id+"/clip")||!mediaRoute("POST",base+"/"+id+"/stop")||mediaRoute("GET",public)||mediaRoute("POST",public)||mediaRoute("POST",base+"/"+id+"/arbitrary"){t.Fatal("broadcast route drift")}
 var asserted int
 upstream:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Header.Get("Cookie")!=""||r.Header.Get("Authorization")!=""{t.Error("browser credentials forwarded")}
  if r.Header.Get("X-DoobTube-Assertion")!=""{asserted++}
  w.Header().Set("Content-Type","application/json");w.WriteHeader(200);_,_=w.Write([]byte("{}"))
 }));defer upstream.Close()
 g,_:=fixture(t,upstream.URL);b:=newBrowser(g)
 want(t,b.call("GET",public,nil,"",nil),200);if asserted!=0{t.Fatal("public request received private assertion")}
 want(t,b.call("GET",base,nil,"",nil),401);want(t,b.call("POST",base+"/"+id+"/grant",map[string]any{},Origin,nil),401)
 b.cookies[appgateway.CookieSession]=&http.Cookie{Name:appgateway.CookieSession,Value:strings.Repeat("A",43)}
 login(t,b,key(t,0x61));want(t,b.call("GET",base,nil,"",nil),200);want(t,b.call("POST",base+"/"+id+"/grant",map[string]any{},Origin,nil),200)
 want(t,b.call("POST",base+"/"+id+"/clip",map[string]any{},"https://other.example",nil),403)
 if asserted!=2{t.Fatal("verified broadcast requests missing scoped assertion")}
}

func TestDT12CreatorGatewayScope(t *testing.T){
 base:="/native/media/v1/creator-subscriptions";id:="dt-sub-"+strings.Repeat("a",64);library:="/native/media/v1/library"
 if !mediaRoute("GET",library)||!mediaRoute("GET",base)||!mediaRoute("POST",base)||!mediaRoute("DELETE",base+"/"+id)||!mediaRoute("GET",base+"/"+id+"/notices")||mediaRoute("POST",base+"/"+id+"/notices"){t.Fatal("creator route drift")}
 var asserted int
 upstream:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Header.Get("Cookie")!=""||r.Header.Get("Authorization")!=""{t.Error("browser credentials forwarded")}
  if r.Header.Get("X-DoobTube-Assertion")!=""{asserted++};w.Header().Set("Content-Type","application/json");w.WriteHeader(200);_,_=w.Write([]byte("{}"))
 }));defer upstream.Close()
 g,_:=fixture(t,upstream.URL);b:=newBrowser(g)
 want(t,b.call("GET",library,nil,"",nil),401);want(t,b.call("GET",base,nil,"",nil),401);want(t,b.call("POST",base,map[string]any{},Origin,nil),401)
 b.cookies[appgateway.CookieSession]=&http.Cookie{Name:appgateway.CookieSession,Value:strings.Repeat("A",43)}
 login(t,b,key(t,0x61))
 want(t,b.call("GET",library,nil,"",nil),200);want(t,b.call("GET",base,nil,"",nil),200);want(t,b.call("POST",base,map[string]any{},Origin,nil),200);want(t,b.call("DELETE",base+"/"+id+"?revision=1",nil,Origin,nil),200);want(t,b.call("GET",base+"/"+id+"/notices",nil,"",nil),200)
 want(t,b.call("POST",base,map[string]any{},"https://other.example",nil),403)
 if asserted!=5{t.Fatal("verified scoped requests missing assertion",asserted)}
}

func TestDT13ModeratorGateway(t *testing.T){
 upstream:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){if r.Header.Get("X-DoobTube-Assertion")==""{t.Error("missing gateway assertion")};reply(w,200,map[string]bool{"ok":true})}));defer upstream.Close()
 g,_:=fixture(t,upstream.URL);b:=newBrowser(g);moderator:=key(t,0x51);ordinary:=key(t,0x52)
 mods,e:=mediasecurity.NewModeratorAllowlist([]string{moderator.Address()});if e!=nil{t.Fatal(e)};g.moderators=mods
 base:="/native/media/v1/moderation/cases/dt-"+strings.Repeat("a",64);queue:="/native/media/v1/moderation/queue"
 want(t,b.call("GET",base,nil,"",nil),401);want(t,b.call("GET",queue,nil,"",nil),401)
 login(t,b,ordinary);c,e:=g.Verify(context.Background(),sessionToken(t,g,b));if e!=nil||c.Capabilities["media.moderate"]{t.Fatal("ordinary role",e)}
 want(t,b.call("GET",base,nil,"",nil),200);want(t,b.call("GET",queue,nil,"",nil),403);want(t,b.call("POST",base+"/review",map[string]any{},Origin,nil),403)
 login(t,b,moderator);c,e=g.Verify(context.Background(),sessionToken(t,g,b));if e!=nil||!c.Capabilities["media.moderate"]||c.Capabilities["pay.spend"]{t.Fatal("moderator scope",e)}
 want(t,b.call("GET",queue,nil,"",nil),200);want(t,b.call("GET",base+"/review",nil,"",nil),200);want(t,b.call("POST",base+"/review",map[string]any{},Origin,nil),200);want(t,b.call("POST",base+"/review",map[string]any{},"https://other.example",nil),403)
}

func TestDT14DeletionGateway(t *testing.T){
 upstream:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){if r.Header.Get("X-DoobTube-Assertion")==""{t.Error("missing gateway assertion")};reply(w,200,map[string]bool{"ok":true})}));defer upstream.Close()
 g,_:=fixture(t,upstream.URL);b:=newBrowser(g);base:="/native/media/v1/publications/dt-"+strings.Repeat("a",64)
 want(t,b.call("GET",base+"/export",nil,"",nil),401);want(t,b.call("POST",base+"/deletion",map[string]any{"version":1},Origin,nil),401)
 login(t,b,key(t,0x71));c,e:=g.Verify(context.Background(),sessionToken(t,g,b));if e!=nil||!c.Capabilities["media.retire"]||c.Capabilities["media.moderate"]{t.Fatal("deletion scope",e)}
 want(t,b.call("GET",base+"/export",nil,"",nil),200);want(t,b.call("GET",base+"/deletion",nil,"",nil),200);want(t,b.call("POST",base+"/deletion",map[string]any{"version":1},Origin,nil),200);want(t,b.call("POST",base+"/deletion",map[string]any{"version":1},"https://other.example",nil),403);want(t,b.call("GET",base+"/hold",nil,"",nil),403)
}
