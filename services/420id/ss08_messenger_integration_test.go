//go:build account420_integration

package account

import(
 "bytes"
 "context"
 "crypto/ed25519"
 "crypto/hmac"
 "crypto/sha256"
 "encoding/base64"
 "encoding/hex"
 "io"
 "time"
 "sync/atomic"
 "crypto/ecdsa"
 "crypto/elliptic"
 "crypto/rand"
 "crypto/x509"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "net/url"
 "strings"
 "testing"

 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
 ss "github.com/420integrated/420-integrated/services/smoke-signals"
)

func TestSS08ActualMessengerHTTP(t *testing.T){
 ctx:=context.Background();db:=sessionDB(t);if e:=gateway.Migrate(ctx,db);e!=nil{t.Fatal(e)};if e:=ss.Migrate(ctx,db);e!=nil{t.Fatal(e)}
 store,e:=NewStore(db,[]string{"bong-goggles",ss.AppID});if e!=nil{t.Fatal(e)}
 mail:=&testMailer{};auth,e:=NewAuth(store,mail,testOrigin,testRP);if e!=nil{t.Fatal(e)}
 uid1,_:=newID();uid2,_:=newID();emails:=[]string{uid1+"@example.org",uid2+"@example.org"};secret:=bytes.Repeat([]byte{42},32)
 central,e:=NewAcceptanceHandler(auth,AcceptanceConfig{Emails:emails,RateKey:mustRandom(t),SessionApp:"bong-goggles",SSOClients:[]SSOClient{{App:ss.AppID,Name:"SmokeSignals",RedirectURI:ss.Origin+gateway.APIPath+"auth/callback",Secret:encodeBytes(secret)}}});if e!=nil{t.Fatal(e)}
 client:=&http.Client{Transport:ssTransport(func(r *http.Request)(*http.Response,error){
  q:=httptest.NewRequest(r.Method,testOrigin+r.URL.Path,r.Body);q.Header=r.Header.Clone();q.RemoteAddr="127.0.0.23:12345";w:=httptest.NewRecorder();central.ServeHTTP(w,q);return w.Result(),nil
 })}
 g,e:=gateway.New(gateway.Config{AppID:ss.AppID,DB:db,ClientSecret:secret,SessionKey:bytes.Repeat([]byte{31},32),TrustedTLSProxy:true,Client:client});if e!=nil{t.Fatal(e)}
 h,e:=ss.New(db,g);if e!=nil{t.Fatal(e)}
 call:=func(method,path string,cookie *http.Cookie,body,origin string)*httptest.ResponseRecorder{
  r:=httptest.NewRequest(method,ss.Origin+path,strings.NewReader(body));r.RemoteAddr="198.51.100.91:12345";if cookie!=nil{r.AddCookie(cookie)}
  if method!="GET"{r.Header.Set("Origin",origin);if body!=""{r.Header.Set("Content-Type","application/json")}}
  w:=httptest.NewRecorder();h.ServeHTTP(w,r);return w
 }
 get:=func(path string,c *http.Cookie,want int)*httptest.ResponseRecorder{t.Helper();r:=call("GET",path,c,"","");if r.Code!=want{t.Fatalf("GET %s: %d want %d %s",path,r.Code,want,r.Body.String())};return r}
 send:=func(method,path string,c *http.Cookie,body string,want int)*httptest.ResponseRecorder{t.Helper();r:=call(method,path,c,body,ss.Origin);if r.Code!=want{t.Fatalf("%s %s: %d want %d %s",method,path,r.Code,want,r.Body.String())};return r}
 signIn:=func(email,uid string)(*http.Cookie,string){
  t.Helper();source:=mustIssueSession(t,central.sessions,freshEmail(t,auth,mail,email).Proof)
  start:=get(gateway.APIPath+"auth/start",nil,303)
  u,e:=url.Parse(start.Header().Get("Location"));if e!=nil{t.Fatal(e)};q:=u.Query()
  req:=SSORequest{App:q.Get("app"),RedirectURI:q.Get("redirect_uri"),State:q.Get("state"),CodeChallenge:q.Get("code_challenge")}
  transfer,e:=central.sso.Authorize(ctx,source.Token,req,true,mustRandom(t));if e!=nil{t.Fatal(e)}
  callback,e:=url.Parse(transfer.RedirectURI);if e!=nil{t.Fatal(e)}
  finish:=get(callback.RequestURI(),start.Result().Cookies()[0],303);var cookie *http.Cookie;for _,c:=range finish.Result().Cookies(){if c.Name==gateway.CookieSession{cookie=c}};if cookie==nil||!cookie.HttpOnly||!cookie.Secure{t.Fatal("missing secure app session")}
  status:=get(gateway.APIPath+"auth/session",cookie,200)
  var sess struct{Subject string;Authenticated bool};if e=json.Unmarshal(status.Body.Bytes(),&sess);e!=nil||!sess.Authenticated||sess.Subject==""{t.Fatal("session",e,status.Body.String())}
  handle:="ss_"+strings.ReplaceAll(uid,"-","")[:20]
  b,_:=json.Marshal(ss.Input{Handle:handle,DisplayName:handle,Public:true});send("PUT","/api/v1/me",cookie,string(b),200)
  return cookie,sess.Subject
 }

 a,subjectA:=signIn(emails[0],uid1);b,subjectB:=signIn(emails[1],uid2)
 ha,hb:="ss_"+strings.ReplaceAll(uid1,"-","")[:20],"ss_"+strings.ReplaceAll(uid2,"-","")[:20]

 const path="/api/v1/messages"
 get(path,nil,401);get(path,b,200)
 send("PUT",path+"/preferences",b,`{"mode":"public"}`,200)
 if r:=call("PUT",path+"/preferences",b,`{"mode":"off"}`,"https://evil.example.org");r.Code!=401{t.Fatal("cross origin",r.Code)}
 send("POST",path+"/prepare",a,`{"handle":"`+hb+`"}`,503)
 pub,priv,_:=ed25519.GenerateKey(nil);ingress:=bytes.Repeat([]byte{9},32);credential:=strings.Repeat("s",40)
 var calls atomic.Int32;var forge atomic.Bool
 upstream:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  raw,_:=io.ReadAll(r.Body);m:=hmac.New(sha256.New,ingress);m.Write(raw);m.Write([]byte(strings.TrimPrefix(r.Header.Get("Authorization"),"Bearer ")))
  if r.URL.Path!="/v1/smoke-signals/communication"||!hmac.Equal([]byte(r.Header.Get("X-SmokeSignals-Ingress")),[]byte(hex.EncodeToString(m.Sum(nil)))){t.Error("bad ingress binding");w.WriteHeader(403);return}
  var req struct{Nonce,Operation string;Scope map[string]string;Payload json.RawMessage}
  if json.Unmarshal(raw,&req)!=nil||req.Scope["actor"]!=subjectA&&req.Scope["actor"]!=subjectB{t.Error("scope");w.WriteHeader(403);return}
  approval,_:=json.Marshal(map[string]any{"scope":req.Scope,"operation":req.Operation})
  check:=httptest.NewRequest("POST",ss.Origin+"/api/v1/internal/messenger-source",bytes.NewReader(approval));check.Header.Set("Content-Type","application/json");check.Header.Set("Authorization","Bearer "+credential)
  out:=httptest.NewRecorder();h.ServeHTTP(out,check);if out.Code!=200||!strings.Contains(out.Body.String(),"true"){w.WriteHeader(403);return}
  calls.Add(1);state:=map[string]string{"request":"requested","accept":"active","close":"closed"}[req.Operation]
  d:=sha256.Sum256(raw);now:=time.Now().Unix()
  claims,_:=json.Marshal(map[string]any{"schema":"smoke-signals-messenger-receipt/v1","service":"420Messenger","key_id":"local","request_sha256":hex.EncodeToString(d[:]),"nonce":req.Nonce,"issued_at":now,"expires_at":now+30,"result":map[string]string{"status":"accepted","conversation_state":state}})
  signature:=ed25519.Sign(priv,claims);if forge.Load(){signature[0]^=1}
  _=json.NewEncoder(w).Encode(map[string]any{"claims":claims,"signature":signature})
 }));defer upstream.Close()
 key,_:=ecdsa.GenerateKey(elliptic.P256(),rand.Reader)
 // The integration test trusts only this ephemeral TLS certificate. The
 // exported configuration accepts no insecure skip-verification setting.
 pool:=x509.NewCertPool();pool.AddCert(upstream.Certificate())
 cfg:=ss.MessengerConfig{Origin:upstream.URL,ManifestSHA256:strings.Repeat("a",64),KeyID:"local",DeviceProofKey:base64.StdEncoding.EncodeToString(elliptic.Marshal(elliptic.P256(),key.X,key.Y)),SourceCredential:credential,ChainID:1,ReceiptKey:pub,IngressKey:ingress}
 if e=h.ConfigureMessengerWithRoots(cfg,pool);e!=nil{t.Fatal(e)}
 var prepared struct{ID string};if e=json.Unmarshal(send("POST",path+"/prepare",a,`{"handle":"`+hb+`"}`,200).Body.Bytes(),&prepared);e!=nil||prepared.ID==""{t.Fatal(e)}
 get(path+"/"+prepared.ID+"/authorization",b,404)
 get(path+"/"+prepared.ID+"/authorization",a,200)
 op:=func(cookie *http.Cookie,name string,want int){send("POST",path+"/"+prepared.ID+"/operation",cookie,`{"operation":"`+name+`","payload":{"device":"test-device"},"wallet_proof":"`+strings.Repeat("A",64)+`"}`,want)}
 forge.Store(true);op(a,"request",503);if strings.Contains(get(path,b,200).Body.String(),prepared.ID){t.Fatal("forged receipt projected")}
 forge.Store(false);op(a,"request",200);if !strings.Contains(get(path,b,200).Body.String(),"requested"){t.Fatal("missing request")}
 op(a,"accept",403);op(b,"accept",200)
 if !strings.Contains(get(path,a,200).Body.String(),"active"){t.Fatal("missing acceptance")}
 cid,_:=newID();raw,_:=json.Marshal(ss.SocialCommand{CommandID:cid,Action:"block",Handle:ha});send("POST","/api/v1/social/commands",b,string(raw),200)
 count:=calls.Load();op(a,"keys",403);if calls.Load()!=count{t.Fatal("blocked operation forwarded")}
 if strings.Contains(get(path,a,200).Body.String(),prepared.ID){t.Fatal("blocked context exposed")}
 send("POST",gateway.APIPath+"auth/logout",a,"",200);get(path,a,401)
}
