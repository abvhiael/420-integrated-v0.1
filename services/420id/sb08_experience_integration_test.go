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
 "crypto/sha256"
 "fmt"
 "strconv"
 "crypto/ed25519"
 "crypto/hmac"
 "io"
 "crypto/x509"
 "encoding/base64"
 "encoding/hex"
 "github.com/420integrated/420-integrated/notifications/delivery"
 notify "github.com/420integrated/420-integrated/notifications/runtime"
 searchapi "github.com/420integrated/420-integrated/search/httpapi"
 searchresult "github.com/420integrated/420-integrated/search/result"
 "github.com/420integrated/420-integrated/search/architecture"
 "time"
 "net/http"
 "net/http/httptest"
 "net/url"
 "os"
 "strings"
 "sync/atomic"
 "sync"
 "testing"
 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
 sb "github.com/420integrated/420-integrated/services/shutterbud"
)
type sb08Transport func(*http.Request)(*http.Response,error)
func(f sb08Transport)RoundTrip(r *http.Request)(*http.Response,error){return f(r)}
func TestSB08ActualSocialExperience(t *testing.T){
 ctx:=context.Background();centralDB:=sessionDB(t)
 admin,e:=sql.Open("postgres",os.Getenv("SB03_OPERATOR_DSN"));if e!=nil{t.Fatal(e)};defer admin.Close()
 runtime,e:=sql.Open("postgres",os.Getenv("SB03_RUNTIME_DSN"));if e!=nil{t.Fatal(e)};defer runtime.Close()
 if sb.Migrate(ctx,centralDB)==nil{t.Fatal("central database accepted as app DB")}
 // Exercise an actual upgrade from the exact archived SB-04 migration ledger.
 legacy,e:=os.ReadFile("../shutterbud/schema.sql");if e!=nil{t.Fatal(e)}
 if _,e=admin.ExecContext(ctx,string(legacy));e!=nil{t.Fatal(e)}
 v2,e:=os.ReadFile("../shutterbud/migrations/002_social.sql");if e!=nil{t.Fatal(e)}
 if _,e=admin.ExecContext(ctx,string(v2));e!=nil{t.Fatal(e)}
 if _,e=admin.ExecContext(ctx,"CREATE TABLE shutterbud.schema_versions(version integer PRIMARY KEY CHECK(version>0),sha256 text NOT NULL CHECK(sha256 ~ '^[0-9a-f]{64}$'),applied_at timestamptz NOT NULL DEFAULT clock_timestamp())");e!=nil{t.Fatal(e)}
 if _,e=admin.Exec("INSERT INTO shutterbud.schema_versions(version,sha256) VALUES(1,$1),(2,$2)",fmt.Sprintf("%x",sha256.Sum256(legacy)),fmt.Sprintf("%x",sha256.Sum256(v2)));e!=nil{t.Fatal(e)}
 v3,e:=os.ReadFile("../shutterbud/migrations/003_publishing.sql");if e!=nil{t.Fatal(e)}
 if _,e=admin.ExecContext(ctx,string(v3));e!=nil{t.Fatal(e)}
 if _,e=admin.Exec("INSERT INTO shutterbud.schema_versions(version,sha256) VALUES(3,$1)",fmt.Sprintf("%x",sha256.Sum256(v3)));e!=nil{t.Fatal(e)}
 for j,path:=range []string{"../shutterbud/migrations/004_visual.sql","../shutterbud/migrations/005_canonical_media.sql"}{raw,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};if _,e=admin.ExecContext(ctx,string(raw));e!=nil{t.Fatal(e)};if _,e=admin.Exec("INSERT INTO shutterbud.schema_versions(version,sha256) VALUES($1,$2)",j+4,fmt.Sprintf("%x",sha256.Sum256(raw)));e!=nil{t.Fatal(e)}}
 seed,_:=newID();if _,e=admin.Exec("INSERT INTO shutterbud.profiles(subject,handle,display_name) VALUES($1,'legacy_sb08','Legacy')",seed);e!=nil{t.Fatal(e)}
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
 client:=&http.Client{Transport:sb08Transport(func(r *http.Request)(*http.Response,error){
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
 want(call("PUT","/api/v1/me",a,profile(ha,true,true)),200);want(call("PUT","/api/v1/me",b,profile(hb,true,true)),200)
 type obj map[string]any
 const ep="/api/v1/experience/"
 const pub="/api/v1/publishing/"
 uid:=func()string{v,e:=newID();if e!=nil{t.Fatal(e)};return v}
 raw:=func(v any)string{b,e:=json.Marshal(v);if e!=nil{t.Fatal(e)};return string(b)}
 get:=func(c *http.Cookie,path string)obj{t.Helper();w:=call("GET",path,c,"");want(w,200);var v obj;if e=json.Unmarshal(w.Body.Bytes(),&v);e!=nil{t.Fatal(e)};return v}
 list:=func(c *http.Cookie,path string)[]obj{t.Helper();w:=call("GET",path,c,"");want(w,200);var v []obj;if e=json.Unmarshal(w.Body.Bytes(),&v);e!=nil{t.Fatal(e)};return v}
 send:=func(c *http.Cookie,method,path string,v any,n int){t.Helper();want(call(method,path,c,raw(v)),n)}
 command:=func(c *http.Cookie,op string,v obj,n int){t.Helper();if v["commandId"]==nil{v["commandId"]=uid()};v["action"]=op;send(c,"POST",pub+"commands",v,n)}
 var buf bytes.Buffer;if e=png.Encode(&buf,image.NewRGBA(image.Rect(0,0,40,50)));e!=nil{t.Fatal(e)}
 create:=func(c *http.Cookie,aud,tag string,mentions []string)string{if mentions==nil{mentions=[]string{}};id:=uid();command(c,"create",obj{"commandId":id,"audience":aud,"caption":"Photograph "+tag,"hashtags":[]string{tag},"mentions":mentions},200)
  rev:=func()int64{return int64(get(c,pub+"posts/"+id)["revision"].(float64))}
  r:=httptest.NewRequest("PUT",sb.Origin+pub+"posts/"+id+"/image/1",bytes.NewReader(buf.Bytes()));r.AddCookie(c);r.Header.Set("Origin",sb.Origin);r.Header.Set("Content-Type","image/png");r.Header.Set("If-Match",strconv.FormatInt(rev(),10));w:=httptest.NewRecorder();h.ServeHTTP(w,r);want(w,200)
  command(c,"alt",obj{"post":id,"revision":rev(),"slot":1,"alt":"Photo"},200);command(c,"publish",obj{"post":id,"revision":rev()},200);return id}
 social:=func(c *http.Cookie,op,handle string,n int){send(c,"POST","/api/v1/social/commands",obj{"action":op,"handle":handle},n)}
 ids:=func(v obj)[]string{out:=[]string{};for _,p:=range v["items"].([]any){out=append(out,p.(map[string]any)["id"].(string))};return out}
 same:=func(v []string,expected ...string){t.Helper();if strings.Join(v,",")!=strings.Join(expected,","){t.Fatal("feed order",v,expected)}}
 want(call("GET",ep+"feed",nil,""),401)
 want(call("GET",ep+"ecosystem-search?q=420",a,""),503)
 want(call("POST","/api/v1/messages/prepare",a,raw(obj{"handle":hb})),503)
 p1:=create(a,"public","forest",nil);p2:=create(b,"public","sunset",nil);private:=create(b,"private","secret",nil)
 same(ids(get(a,ep+"feed?mode=latest")),p2,p1)
 same(ids(get(a,ep+"feed?mode=following")),p1)
 social(a,"follow",hb,200)
 same(ids(get(a,ep+"feed?mode=following")),p2,p1)
 firstPage:=get(a,ep+"feed?mode=latest&limit=1");same(ids(firstPage),p2);cursor:=firstPage["next"].(string)
 p3:=create(b,"public","forest",nil)
 same(ids(get(a,ep+"feed?mode=latest&limit=1&cursor="+url.QueryEscape(cursor))),p1)
 want(call("GET",ep+"feed?mode=latest&limit=1&cursor="+url.QueryEscape(cursor),b,""),409)
 want(call("GET",ep+"feed?mode=following&limit=1&cursor="+url.QueryEscape(cursor),a,""),409)
 same(ids(get(a,ep+"feed?mode=tag&term=forest")),p3,p1)
 prefs:=get(a,ep+"preferences");prefs["personalized"]=true;prefs["interests"]=[]string{"forest"};send(a,"PUT",ep+"preferences",prefs,200)
 same(ids(get(a,ep+"feed?mode=discover")),p3,p1,p2)
 prefs=get(a,ep+"preferences");prefs["excluded"]=[]string{"sunset"};prefs["hidden"]=[]string{p3};send(a,"PUT",ep+"preferences",prefs,200)
 same(ids(get(a,ep+"feed?mode=viewfinder")),p1);same(ids(get(a,ep+"feed?mode=tag&term=forest")),p1)
 want(call("GET",ep+"feed?mode=latest&cursor="+url.QueryEscape(cursor),a,""),409)
 if rows:=list(a,ep+"accounts?q="+hb);len(rows)!=1||rows[0]["handle"]!=hb{t.Fatal("account search",rows)}
 // Current privacy applies even to a previously created pagination snapshot.
 prefs=get(a,ep+"preferences");prefs["excluded"]=[]string{};prefs["hidden"]=[]string{};send(a,"PUT",ep+"preferences",prefs,200)
 firstPage=get(a,ep+"feed?mode=latest&limit=1");same(ids(firstPage),p3);cursor=firstPage["next"].(string)
 social(a,"mute",hb,200);same(ids(get(a,ep+"feed?mode=latest&cursor="+url.QueryEscape(cursor))),p1);social(a,"unmute",hb,200)
 want(call("GET",pub+"posts/"+private,a,""),404)
 // Notification delivery consent is independent of in-app state.
 send(a,"PUT",ep+"notice-preferences",obj{"inApp":true,"push":true,"email":true},200)
 command(b,"like",obj{"post":p1},200);command(b,"like",obj{"post":p1},200)
 noticeRows:=list(a,ep+"notices");var event string;for _,n:=range noticeRows{if n["kind"]=="like"&&n["post"]==p1{if event!=""{t.Fatal("duplicate notice")};event=n["id"].(string)}};if event==""{t.Fatal("missing notification",noticeRows)}
 send(b,"POST",ep+"read-notice",obj{"id":event},404);send(a,"POST",ep+"read-notice",obj{"id":event},200)
 var deliveries int;if e=admin.QueryRow("SELECT count(*) FROM shutterbud.notice_delivery WHERE event_id=$1",event).Scan(&deliveries);e!=nil||deliveries!=2{t.Fatal("delivery journal",deliveries,e)}
 // Real TLS owner/source and signed provider fixtures. Lost first provider
 // receipt leaves the durable outbox pending and must reuse the same key.
 actor:=func(c *http.Cookie)string{r:=httptest.NewRequest("GET",sb.Origin+"/account",nil);r.AddCookie(c);v,e:=g.Current(ctx,r);if e!=nil{t.Fatal(e)};return v}
 sa,sbsub:=actor(a),actor(b)
 sourceSecret:=strings.Repeat("s",40);noticeSecret:=strings.Repeat("n",40);pushSecret:=strings.Repeat("p",40);mailSecret:=strings.Repeat("m",40)
 seedN:=bytes.Repeat([]byte{1},32);seedP:=bytes.Repeat([]byte{2},32);seedM:=bytes.Repeat([]byte{3},32)
 pushKey:=ed25519.NewKeyFromSeed(seedP);mailKey:=ed25519.NewKeyFromSeed(seedM)
 roots:=x509.NewCertPool()
 var currentHandler atomic.Pointer[sb.Handler];currentHandler.Store(h)
 sourceServer:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){q:=httptest.NewRequest(r.Method,sb.Origin+r.URL.Path,r.Body);q.Header=r.Header.Clone();currentHandler.Load().ServeHTTP(w,q)}));defer sourceServer.Close();roots.AddCert(sourceServer.Certificate())
 type providerReq struct{EventID string `json:"eventId"`;Key string `json:"idempotencyKey"`;Recipient string `json:"recipient"`;Channel string `json:"channel"`;Template string `json:"template"`}
 var calls atomic.Int32;var firstKey string;var providerMu sync.Mutex
 provider:=func(key ed25519.PrivateKey,secret,channel string)http.HandlerFunc{return func(w http.ResponseWriter,r *http.Request){
  var q providerReq;if json.NewDecoder(r.Body).Decode(&q)!=nil||q.EventID!=event||q.Recipient!=sa||q.Channel!=channel||q.Template!="private_update"||r.Header.Get("Authorization")!="Bearer "+secret{http.Error(w,"denied",403);return}
  k,_:=delivery.DeterministicKey("shutterbud:"+channel,event,"420notifications",sa);sum:=sha256.Sum256([]byte(k));if q.Key!=hex.EncodeToString(sum[:])||r.Header.Get("Idempotency-Key")!=q.Key{http.Error(w,"invalid key",400);return}
  if channel=="email"{providerMu.Lock();defer providerMu.Unlock();n:=calls.Add(1);if n==1{firstKey=q.Key;http.Error(w,"lost receipt",503);return};if q.Key!=firstKey{t.Error("changed retry key")}}
  b,_:=json.Marshal(q);_ =json.NewEncoder(w).Encode(obj{"idempotencyKey":q.Key,"status":"delivered","signature":ed25519.Sign(key,append(b,[]byte("\n"+"delivered")...))})
 }}
 push:=httptest.NewTLSServer(provider(pushKey,pushSecret,"push"));defer push.Close();roots.AddCert(push.Certificate())
 mailServer:=httptest.NewTLSServer(provider(mailKey,mailSecret,"email"));defer mailServer.Close();roots.AddCert(mailServer.Certificate())
 search:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){if r.URL.Path!="/v1/search"||r.URL.Query().Get("q")!="420"||r.Header.Get("Cookie")!=""||r.Header.Get("Authorization")!=""{http.Error(w,"invalid",400);return}
  result,e:=searchresult.New(architecture.DomainService,"service-fixture",architecture.SearchModeDiscovery,searchresult.Provenance{Source:architecture.SourceRegistry,Authority:"420Registry",IndexedAt:time.Now()},searchresult.Presentation{Title:"Public service",CanonicalURL:"/services/service-fixture"});if e!=nil{t.Error(e);return};_ =json.NewEncoder(w).Encode(searchapi.SearchResponse{Results:[]searchresult.Result{result}})
 }));defer search.Close();roots.AddCert(search.Certificate())
 httpClient:=sourceServer.Client();transport:=httpClient.Transport.(*http.Transport).Clone();transport.TLSClientConfig.RootCAs=roots;transport.TLSClientConfig.InsecureSkipVerify=false;httpClient=&http.Client{Transport:transport}
 owner,e:=notify.NewShutterBudNoticeHandler(notify.ShutterBudNoticeConfig{Credential:noticeSecret,SourceURL:sourceServer.URL+"/api/v1/internal/notice-source",SourceCredential:sourceSecret,ProviderURL:push.URL+"/push",ProviderCredential:pushSecret,MailURL:mailServer.URL+"/mail",MailCredential:mailSecret,SigningSeed:seedN,ProviderReceiptKey:pushKey.Public().(ed25519.PublicKey),MailReceiptKey:mailKey.Public().(ed25519.PublicKey)},httpClient);if e!=nil{t.Fatal(e)}
 ns:=httptest.NewTLSServer(owner);defer ns.Close();roots.AddCert(ns.Certificate())
 cfg:=sb.CommunicationConfig{SearchOrigin:search.URL,NoticeURL:ns.URL+"/notice",NoticeCredential:noticeSecret,SourceCredential:sourceSecret,NoticeReceiptKey:ed25519.NewKeyFromSeed(seedN).Public().(ed25519.PublicKey),HTTP:httpClient}
 if e=h.ConfigureCommunication(cfg);e!=nil{t.Fatal(e)}
 if x:=get(a,ep+"ecosystem-search?q=420");len(x["results"].([]any))!=1{t.Fatal("search response",x)}
 // Isolate email first, then restart runtime and verify exact retry key.
 if _,e=admin.Exec("UPDATE shutterbud.notice_delivery SET next_attempt=clock_timestamp()+interval '1 day' WHERE channel='push'");e!=nil{t.Fatal(e)}
 if e=h.RunNoticeDelivery(ctx);e!=nil{t.Fatal(e)}
 var attempts int;var state string;if e=admin.QueryRow("SELECT attempts,status FROM shutterbud.notice_delivery WHERE event_id=$1 AND channel='email'",event).Scan(&attempts,&state);e!=nil||attempts!=1||state!="pending"{t.Fatal("failed receipt state",attempts,state,e)}
 if e=runtime.Close();e!=nil{t.Fatal(e)};rt,e:=sql.Open("postgres",os.Getenv("SB03_RUNTIME_DSN"));if e!=nil{t.Fatal(e)};defer rt.Close();config.DB=rt;g,e=gateway.New(config);if e!=nil{t.Fatal(e)};h,e=sb.New(ctx,rt,g);if e!=nil{t.Fatal(e)};if e=h.ConfigureCommunication(cfg);e!=nil{t.Fatal(e)};currentHandler.Store(h)
 if _,e=admin.Exec("UPDATE shutterbud.notice_delivery SET next_attempt=clock_timestamp()-interval '1 second' WHERE channel='email'");e!=nil{t.Fatal(e)}
 if e=h.RunNoticeDelivery(ctx);e!=nil{t.Fatal(e)};if e=admin.QueryRow("SELECT status FROM shutterbud.notice_delivery WHERE event_id=$1 AND channel='email'",event).Scan(&state);e!=nil||state!="delivered"||calls.Load()!=2{t.Fatal("delivery retry",state,calls.Load(),e)}
 send(a,"PUT",ep+"notice-preferences",obj{"inApp":false,"push":false,"email":false},200)
 if _,e=admin.Exec("UPDATE shutterbud.notice_delivery SET next_attempt=clock_timestamp()-interval '1 second' WHERE channel='push'");e!=nil{t.Fatal(e)}
 if e=h.RunNoticeDelivery(ctx);e!=nil{t.Fatal(e)};if e=admin.QueryRow("SELECT status FROM shutterbud.notice_delivery WHERE event_id=$1 AND channel='push'",event).Scan(&state);e!=nil||state!="suppressed"{t.Fatal("revoked consent",state,e)}
 if rows:=list(a,ep+"notices");len(rows)!=0{t.Fatal("in-app preference ignored")}
 // Signed canonical Messenger HTTPS fixture, separate source credential.
 receiptKey:=ed25519.NewKeyFromSeed(bytes.Repeat([]byte{4},32));ingress:=bytes.Repeat([]byte{5},32);messengerSource:=strings.Repeat("d",40)
 messenger:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  var q struct{Schema,Operation,Nonce string;Scope struct{Actor,Peer string;Context string `json:"context_id"`};Payload json.RawMessage;Manifest string `json:"manifest_sha256"`}
  body,_:=io.ReadAll(r.Body);if json.Unmarshal(body,&q)!=nil||q.Schema!="shutterbud-messenger-request/v1"||q.Manifest!=strings.Repeat("a",64){http.Error(w,"denied",403);return}
  mac:=hmac.New(sha256.New,ingress);mac.Write(body);mac.Write([]byte(strings.TrimPrefix(r.Header.Get("Authorization"),"Bearer ")));if hex.EncodeToString(mac.Sum(nil))!=r.Header.Get("X-ShutterBud-Ingress"){http.Error(w,"denied",403);return}
  callback:=httptest.NewRequest("POST",sb.Origin+"/api/v1/internal/messenger-source",strings.NewReader(raw(obj{"scope":obj{"actor":q.Scope.Actor,"peer":q.Scope.Peer,"context_id":q.Scope.Context},"operation":q.Operation})));callback.Header.Set("Content-Type","application/json");callback.Header.Set("Authorization","Bearer "+messengerSource);cw:=httptest.NewRecorder();h.ServeHTTP(cw,callback);if cw.Code!=200||!strings.Contains(cw.Body.String(),"\"approved\":true"){http.Error(w,"denied",403);return}
  state:="";if q.Operation=="request"{state="requested"}else if q.Operation=="accept"{state="active"}else if q.Operation=="close"{state="closed"}
  result:=obj{"status":"accepted"};if state!=""{result["conversation_state"]=state};now:=time.Now().Unix();sum:=sha256.Sum256(body)
  claims:=[]byte(raw(obj{"schema":"shutterbud-messenger-receipt/v1","service":"420Messenger","key_id":"fixture","request_sha256":hex.EncodeToString(sum[:]),"nonce":q.Nonce,"issued_at":now,"expires_at":now+30,"result":result}));_ =json.NewEncoder(w).Encode(obj{"Claims":claims,"Signature":ed25519.Sign(receiptKey,claims)})
 }));defer messenger.Close();roots.AddCert(messenger.Certificate())
 proofKey:=make([]byte,65);proofKey[0]=4
 if e=h.ConfigureMessengerWithRoots(sb.MessengerConfig{Origin:messenger.URL,ManifestSHA256:strings.Repeat("a",64),KeyID:"fixture",DeviceProofKey:base64.StdEncoding.EncodeToString(proofKey),SourceCredential:messengerSource,ChainID:420,ReceiptKey:receiptKey.Public().(ed25519.PublicKey),IngressKey:ingress},roots);e!=nil{t.Fatal(e)}
 send(a,"POST","/api/v1/messages/prepare",obj{"handle":hb},403);send(b,"PUT","/api/v1/messages/preferences",obj{"mode":"public"},200)
 w:=call("POST","/api/v1/messages/prepare",a,raw(obj{"handle":hb}));want(w,200);var pair obj;if e=json.Unmarshal(w.Body.Bytes(),&pair);e!=nil{t.Fatal(e)};cid:=pair["id"].(string)
 operation:=func(c *http.Cookie,op string,n int){send(c,"POST","/api/v1/messages/"+cid+"/operation",obj{"operation":op,"payload":obj{"device":"fixture-device"},"wallet_proof":strings.Repeat("a",40)},n)}
 operation(a,"send",403);operation(a,"request",200);operation(b,"accept",200)
 send(a,"POST",ep+"share-check",obj{"post":p1,"context":cid},200);send(a,"POST",ep+"share-check",obj{"post":private,"context":cid},404);operation(a,"send",200)
 social(b,"block",ha,200);send(a,"POST",ep+"share-check",obj{"post":p1,"context":cid},404);operation(a,"send",403);same(ids(get(a,ep+"feed?mode=latest")),p1)
 if rows:=list(a,ep+"accounts?q="+hb);len(rows)!=0{t.Fatal("blocked account visible")}
 if _,e=rt.Exec("UPDATE shutterbud.notice_events SET recipient=$1 WHERE id=$2",sbsub,event);e==nil{t.Fatal("immutable delivery recipient writable")}
}
