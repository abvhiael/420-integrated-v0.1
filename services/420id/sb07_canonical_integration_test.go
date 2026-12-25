//go:build account420_integration && ss07_canonical_fixture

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
 "os/exec"
 "path/filepath"
 "encoding/hex"
 "encoding/binary"
 "time"
 "net/http"
 "net/http/httptest"
 "net/url"
 "os"
 "strings"
 "sync/atomic"
 "testing"
 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
 sb "github.com/420integrated/420-integrated/services/shutterbud"
 storage "github.com/420integrated/420-integrated/execution/storage"
 media "github.com/420integrated/420-integrated/media/storage"
 authority "github.com/420integrated/420-integrated/media/authority"
 security "github.com/420integrated/420-integrated/media/security"
)
type sb07Transport func(*http.Request)(*http.Response,error)
func(f sb07Transport)RoundTrip(r *http.Request)(*http.Response,error){return f(r)}
func TestSB07ActualCanonicalMedia(t *testing.T){sb07CanonicalMedia(t,false)}
func TestSB10ActualCreatorRewards(t *testing.T){sb07CanonicalMedia(t,true)}
func sb07CanonicalMedia(t *testing.T,withRewards bool){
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
 v4,e:=os.ReadFile("../shutterbud/migrations/004_visual.sql");if e!=nil{t.Fatal(e)}
 if _,e=admin.ExecContext(ctx,string(v4));e!=nil{t.Fatal(e)}
 if _,e=admin.Exec("INSERT INTO shutterbud.schema_versions(version,sha256) VALUES(4,$1)",fmt.Sprintf("%x",sha256.Sum256(v4)));e!=nil{t.Fatal(e)}
 if withRewards{for j,path:=range []string{"../shutterbud/migrations/005_canonical_media.sql","../shutterbud/migrations/006_social_experience.sql"}{raw,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};if _,e=admin.ExecContext(ctx,string(raw));e!=nil{t.Fatal(e)};if _,e=admin.Exec("INSERT INTO shutterbud.schema_versions(version,sha256) VALUES($1,$2)",j+5,fmt.Sprintf("%x",sha256.Sum256(raw)));e!=nil{t.Fatal(e)}}}
 seed,_:=newID();if _,e=admin.Exec("INSERT INTO shutterbud.profiles(subject,handle,display_name) VALUES($1,'legacy_sb07','Legacy')",seed);e!=nil{t.Fatal(e)}
 if withRewards{legacyRoot,_:=newID();if _,e=admin.Exec("INSERT INTO shutterbud.posts(id,owner) VALUES($1,$2)",legacyRoot,seed);e!=nil{t.Fatal(e)};if _,e=admin.Exec("INSERT INTO shutterbud.post_images(post_id,slot,content) VALUES($1,1,decode('01','hex'))",legacyRoot);e!=nil{t.Fatal(e)}}
 if e=sb.Migrate(ctx,admin);e!=nil{t.Fatal(e)}
 if withRewards{var old bool;if e=admin.QueryRow("SELECT EXISTS(SELECT 1 FROM shutterbud.post_images WHERE original_sha256 IS NULL AND normalized_sha256 IS NULL)").Scan(&old);e!=nil||!old{t.Fatal("legacy provenance incorrectly backfilled",e)}}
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
 client:=&http.Client{Transport:sb07Transport(func(r *http.Request)(*http.Response,error){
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
 want(call("PUT","/api/v1/me",a,profile(ha,true,true)),200)
 want(call("PUT","/api/v1/me",b,profile(hb,true,true)),200)
 subjectOf:=func(c *http.Cookie)string{t.Helper();r:=httptest.NewRequest("GET",sb.Origin+"/account",nil);r.AddCookie(c);sub,e:=g.Current(ctx,r);if e!=nil{t.Fatal(e)};return sub}
 actor:=subjectOf(a);other:=subjectOf(b)
 if actor==other{t.Fatal("scoped accounts collided")}
 if _,e=runtime.Exec("UPDATE shutterbud.canonical_media_policy SET required=true");e==nil{t.Fatal("runtime policy modification allowed")}
 if e=sb.EnableCanonicalMedia(ctx,admin);e!=nil{t.Fatal(e)}
 if _,e=admin.Exec("UPDATE shutterbud.canonical_media_policy SET required=false WHERE singleton");e==nil{t.Fatal("canonical policy downgrade allowed")}
 if _,e=sb.New(ctx,runtime,g);e==nil{t.Fatal("canonical gate allowed restricted fallback")}
 wallet:="0x1111111111111111111111111111111111111111";chainID:=uint64(420);if withRewards{wallet=walletTestKey(t).Address();chainID=31337}
 var revoked,wrongApp,wrongWallet atomic.Bool
 serviceToken:=strings.Repeat("s",40)
 issuer:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Method!="POST"||r.URL.Path!="/introspect"||r.Header.Get("Authorization")!="Bearer "+serviceToken{http.Error(w,"forbidden",403);return}
  var req map[string]string;if json.NewDecoder(r.Body).Decode(&req)!=nil||req["token"]!="media-fixture"||req["audience"]!="420/service/media/v1"||req["application"]!="shutterbud"{http.Error(w,"forbidden",403);return}
  app:="shutterbud";if wrongApp.Load(){app="smoke-signals"};wa:=wallet;if wrongWallet.Load(){wa="0x2222222222222222222222222222222222222222"}
  _=json.NewEncoder(w).Encode(map[string]any{"active":!revoked.Load(),"revoked":revoked.Load(),"walletVerified":true,"audience":"420/service/media/v1","application":app,"sessionId":"fixture-session","actor":actor,"wallet":wa,"chainId":chainID,"network":"fixture","expiresAt":time.Now().Add(time.Minute),"capabilities":[]string{"media.shutterbud","media.upload","media.read","media.retire"}})
 }));defer issuer.Close()
 verifier,e:=security.NewShutterBudMediaSessionVerifier(issuer.URL+"/introspect",serviceToken,issuer.Client());if e!=nil{t.Fatal(e)}
 type providerState struct{v media.CanonicalShutterBud;rt *storage.Runtime;retired,failed,rights *atomic.Bool;bytes []byte}
 targets:=map[string]providerState{}
 var substitute atomic.Bool
 resolve:=func(_ context.Context,sub,id,mime,sha string,size uint64)(media.CanonicalShutterBud,error){
  p,ok:=targets[id];if !ok||sub!=actor||p.v.Transport.Placement.Object.ShardRoot!=sha||p.v.Transport.Placement.Object.SizeBytes!=size{return media.CanonicalShutterBud{},sb.ErrPlacementUnavailable}
  if substitute.Load(){v:=p.v;v.Transport.Placement.Object.ManifestID="0x"+strings.Repeat("7",64);return v,nil}
  return p.v,nil
 }
 cfg:=sb.CanonicalMediaConfig{Verifier:verifier,ChainID:chainID,Network:"fixture",ScanDB:os.Getenv("SB07_SCAN_DB"),Resolve:resolve}
 h,e=sb.NewWithCanonicalMedia(ctx,runtime,g,cfg);if e!=nil{t.Fatal(e)}
 type obj map[string]any
 uid:=func()string{t.Helper();id,e:=newID();if e!=nil{t.Fatal(e)};return id}
 command:=func(c *http.Cookie,base,action string,fields obj,n int){t.Helper();v:=obj{"action":action};if base=="publishing"{v["commandId"]=uid()};for k,x:=range fields{v[k]=x};raw,e:=json.Marshal(v);if e!=nil{t.Fatal(e)};want(call("POST","/api/v1/"+base+"/commands",c,string(raw)),n)}
 const can="/api/v1/canonical-media/"
 const pub="/api/v1/publishing/"
 const vis="/api/v1/visual/"
 get:=func(c *http.Cookie,path string)obj{t.Helper();w:=call("GET",path,c,"");want(w,200);var v obj;if e:=json.Unmarshal(w.Body.Bytes(),&v);e!=nil{t.Fatal(e)};return v}
 op:=func(method,route string,c *http.Cookie,token string,n int)*httptest.ResponseRecorder{
  t.Helper();r:=httptest.NewRequest(method,sb.Origin+can+route,nil);r.RemoteAddr="198.51.100.92:12345";if c!=nil{r.AddCookie(c)};if method!="GET"&&method!="HEAD"{r.Header.Set("Origin",sb.Origin)}
  if token!=""{r.Header.Set("Authorization","Bearer "+token)}
  w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=n{t.Fatalf("%s %s: got %d want %d %s",method,route,w.Code,n,w.Body.String())};return w
 }
 const token="media-fixture"
 photo:=func()[]byte{var out bytes.Buffer;if e:=png.Encode(&out,image.NewRGBA(image.Rect(0,0,640,400)));e!=nil{t.Fatal(e)};return out.Bytes()}()
 post:=uid();command(a,"publishing","create",obj{"commandId":post,"audience":"private","caption":"Canonical photo"},200)
 rev:=func()int64{return int64(get(a,pub+"posts/"+post)["revision"].(float64))}
 imagePut:=func(data []byte,n int){t.Helper();r:=httptest.NewRequest("PUT",sb.Origin+pub+"posts/"+post+"/image/1",bytes.NewReader(data));r.Header.Set("Origin",sb.Origin);r.Header.Set("Content-Type","image/png");r.Header.Set("If-Match",strconv.FormatInt(rev(),10));r.AddCookie(a);w:=httptest.NewRecorder();h.ServeHTTP(w,r);want(w,n)}
 // The signature fixture is deliberately appended to an otherwise valid image:
 // decode/re-encode alone would strip it. Real scanner must reject before decode.
 infected:=append(append([]byte(nil),photo...),[]byte("SB07-QUALIFICATION-REJECT-MARKER-DO-NOT-ACCEPT")...)
 imagePut(infected,400);imagePut(photo,200)
 command(a,"publishing","alt",obj{"post":post,"revision":rev(),"slot":1,"alt":"Canonical photograph"},200)
 publish:=func(n int){command(a,"publishing","publish",obj{"post":post,"revision":rev()},n)}
 publish(409);want(call("GET",pub+"posts/"+post+"/image/1",a,""),404)
 op("POST","post/"+post+"/1/stage",b,"",404)
 op("POST","post/"+post+"/1/stage",a,"",200);op("POST","post/"+post+"/1/stage",a,"",200)
 status:=get(a,can+"status");if status["required"]!=true||len(status["items"].([]any))!=2{t.Fatal("staging journal",status)}
 if len(get(b,can+"status")["items"].([]any))!=0{t.Fatal("foreign journal exposed")}
 // The fixture supplies exact approved placements after staging. ABI responses
 // exercise actual canonical reader, not a fabricated successful app driver.
 register:=func(source string)map[string]string{
  t.Helper();rows,e:=admin.Query("SELECT id::text,rendition,staged FROM shutterbud.canonical_media WHERE source_id=$1 AND NOT withdrawn ORDER BY rendition",source);if e!=nil{t.Fatal(e)}
  defer rows.Close();ids:=map[string]string{}
  for rows.Next(){var id,kind string;var data []byte;if e=rows.Scan(&id,&kind,&data);e!=nil{t.Fatal(e)}
   v,rt,retired,failed,rights:=sb07Provider(t,id,wallet,data)
   targets[id]=providerState{media.CanonicalShutterBud{Transport:v},rt,retired,failed,rights,append([]byte(nil),data...)};ids[kind]=id
  };if e=rows.Err();e!=nil{t.Fatal(e)};return ids
 }
 ids:=register(post);main,thumb:=ids["main"],ids["preview"]
 if len(ids)!=2{t.Fatal("missing thumbnail")}
 if cfg,e:=png.DecodeConfig(bytes.NewReader(targets[thumb].bytes));e!=nil||cfg.Width!=320||cfg.Height!=200{t.Fatal("thumbnail dimensions",cfg,e)}
 op("POST",main+"/prepare",a,"",403);op("POST",main+"/prepare",b,token,403)
 wrongApp.Store(true);op("POST",main+"/prepare",a,token,403);wrongApp.Store(false)
 wrongWallet.Store(true);op("POST",main+"/prepare",a,token,403);wrongWallet.Store(false)
 op("POST",thumb+"/prepare",a,token,409)
 op("POST",main+"/prepare",a,token,200);op("POST",main+"/prepare",a,token,200)
 var stage,planBefore string;if e=admin.QueryRow("SELECT stage,plan::text FROM shutterbud.canonical_media WHERE id=$1",main).Scan(&stage,&planBefore);e!=nil||stage!="PREPARED"{t.Fatal("prepared journal",e,stage)}
 substitute.Store(true);op("POST",main+"/ingest",a,token,409);substitute.Store(false)
 targets[main].failed.Store(true);op("POST",main+"/ingest",a,token,503)
 if targets[main].rt.Capacity().UsedBytes!=uint64(len(targets[main].bytes)){t.Fatal("actual provider write missing")}
 if e=runtime.Close();e!=nil{t.Fatal(e)};runtime2,e:=sql.Open("postgres",os.Getenv("SB03_RUNTIME_DSN"));if e!=nil{t.Fatal(e)};defer runtime2.Close()
 config.DB=runtime2;g,e=gateway.New(config);if e!=nil{t.Fatal(e)};h,e=sb.NewWithCanonicalMedia(ctx,runtime2,g,cfg);if e!=nil{t.Fatal(e)}
 var planAfter string;if e=admin.QueryRow("SELECT stage,plan::text FROM shutterbud.canonical_media WHERE id=$1",main).Scan(&stage,&planAfter);e!=nil||stage!="PREPARED"||planAfter!=planBefore{t.Fatal("restart changed plan",e,stage)}
 targets[main].failed.Store(false);op("POST",main+"/ingest",a,token,200);op("POST",main+"/ingest",a,token,200);publish(409)
 op("POST",main+"/confirm",a,token,200);publish(409)
 complete:=func(id string){op("POST",id+"/prepare",a,token,200);op("POST",id+"/ingest",a,token,200);op("POST",id+"/confirm",a,token,200)}
 complete(thumb)
 if w:=op("GET",main+"/read",a,token,200);!bytes.Equal(w.Body.Bytes(),targets[main].bytes){t.Fatal("verified readback")}
 revoked.Store(true);op("GET",main+"/read",a,token,403);revoked.Store(false)
 targets[main].rights.Store(false);publish(503);targets[main].rights.Store(true)
 publish(200)
 want(call("GET",pub+"posts/"+post+"/image/1",b,""),404)
 if w:=call("GET",pub+"posts/"+post+"/image/1",a,"");w.Code!=200||!bytes.Equal(w.Body.Bytes(),targets[main].bytes){t.Fatal("private owner delivery",w.Code)}
 // SB-14 actual canonical-media restricted community read and revocation.
 if withRewards{
  group,collection:=uid(),uid()
  community:=func(c *http.Cookie,action string,fields obj,n int){t.Helper();v:=obj{"community":group,"action":action};for k,x:=range fields{v[k]=x};raw,_:=json.Marshal(v);want(call("POST","/api/v1/communities/commands",c,string(raw)),n)}
  community(a,"create",obj{"title":"Canonical private gallery","access":"restricted"},200)
  community(a,"create-collection",obj{"collection":collection,"kind":"grow-roll","title":"Original crop"},200)
  community(a,"contribute",obj{"collection":collection,"post":post,"consent":true},200)
  community(b,"join",nil,200);want(call("GET",pub+"posts/"+post+"/image/1",b,""),404)
  community(a,"approve",obj{"handle":hb},200)
  if w:=call("GET",pub+"posts/"+post+"/image/1",b,"");w.Code!=200||!bytes.Equal(w.Body.Bytes(),targets[main].bytes){t.Fatal("restricted canonical member read",w.Code)}
  community(a,"ban",obj{"handle":hb},200);want(call("GET",pub+"posts/"+post+"/image/1",b,""),404)
  community(a,"withdraw-entry",obj{"collection":collection,"post":post},200)
  t.Log("SB14 canonical restricted delivery and revocation PASS")
  // SB-16 central safety gates must deny the exact canonical bytes as well
  // as the local metadata; independent restrictions are not storage ACLs.
  if _,e=admin.Exec("INSERT INTO shutterbud.safety_restrictions(kind,target,hidden) VALUES('post',$1,true)",post);e!=nil{t.Fatal(e)}
  want(call("GET",pub+"posts/"+post+"/image/1",a,""),404)
  if _,e=admin.Exec("UPDATE shutterbud.safety_restrictions SET hidden=false,sensitive=true WHERE kind='post' AND target=$1",post);e!=nil{t.Fatal(e)}
  want(call("GET",pub+"posts/"+post+"/image/1",a,""),404)
  if _,e=admin.Exec("INSERT INTO shutterbud.safety_adults(subject,approved_until) VALUES($1,now()+interval '1 day')",actor);e!=nil{t.Fatal(e)}
  want(call("GET",pub+"posts/"+post+"/image/1",a,""),200)
  if _,e=admin.Exec("UPDATE shutterbud.safety_adults SET revoked=true WHERE subject=$1",actor);e!=nil{t.Fatal(e)}
  want(call("GET",pub+"posts/"+post+"/image/1",a,""),404)
  if _,e=admin.Exec("DELETE FROM shutterbud.safety_restrictions WHERE kind='post' AND target=$1",post);e!=nil{t.Fatal(e)}
  t.Log("SB16 canonical media hide, age admission and revocation PASS")
 }
 // Audience can change without ever widening the underlying private custody.
 command(a,"publishing","edit",obj{"post":post,"revision":rev(),"audience":"public","caption":"Shared canonical photo"},200)
 if w:=call("GET",pub+"posts/"+post+"/image/1",b,"");w.Code!=200||!bytes.Equal(w.Body.Bytes(),targets[main].bytes){t.Fatal("app-authorized viewer delivery",w.Code)}
 targets[main].rights.Store(false);want(call("GET",pub+"posts/"+post+"/image/1",b,""),503);targets[main].rights.Store(true)
 if _,e=runtime2.Exec("UPDATE shutterbud.canonical_media SET sha256=$1 WHERE id=$2",strings.Repeat("0",64),main);e==nil{t.Fatal("immutable journal digest writable")}
 if withRewards{
  // Link an actual 420ID EOA on the disposable reward network using a
  // signed one-use challenge; the fixture private key never reaches app code.
  manager,e:=NewWalletLinkManager(central.sessions,31337,nil);if e!=nil{t.Fatal(e)}
  bind:=mustRandom(t);key:=walletTestKey(t);challenge,e:=manager.Begin(ctx,source.Token,key.Address(),"eoa",true,bind);if e!=nil{t.Fatal(e)}
  if _,e=manager.Complete(ctx,source.Token,challenge.ChallengeID,walletTestSign(t,key,challenge.Message),bind);e!=nil{t.Fatal(e)}
  var accountID,linked string;var created int64
  if e=centralDB.QueryRow("SELECT a.id::text,w.wallet_address FROM account420.app_subjects s JOIN account420.accounts a ON a.id=s.account_id JOIN account420.wallet_links w ON w.account_id=a.id WHERE s.app_id='shutterbud' AND s.subject_id=$1 AND w.chain_id=31337 AND w.unlinked_at IS NULL",actor).Scan(&accountID,&linked);e!=nil||linked!=wallet{t.Fatal("actual linked beneficiary",e)}
  if _,e=centralDB.Exec("UPDATE account420.accounts SET created_at=clock_timestamp()-interval '8 days' WHERE id=$1",accountID);e!=nil{t.Fatal(e)}
  if e=centralDB.QueryRow("SELECT extract(epoch FROM created_at)::bigint FROM account420.accounts WHERE id=$1",accountID).Scan(&created);e!=nil{t.Fatal(e)}
  reopen:=func()*sb.Handler{
   t.Helper();rt,err:=sql.Open("postgres",os.Getenv("SB03_RUNTIME_DSN"));if err!=nil{t.Fatal(err)};t.Cleanup(func(){rt.Close()})
   config.DB=rt;g,err=gateway.New(config);if err!=nil{t.Fatal(err)};h,err=sb.NewWithCanonicalMedia(ctx,rt,g,cfg);if err!=nil{t.Fatal(err)};return h
  }
  sb10RewardJourney(t,h,admin,call,a,b,post,actor,accountID,linked,created,photo,targets[main].rights,reopen)
 }
 // Real Reel, normalized upload, three canonical renditions, range delivery.
 reel:=uid();command(a,"visual","create",obj{"id":reel,"kind":"reel","audience":"public","caption":"Canonical Reel"},200)
 path:=filepath.Join(t.TempDir(),"vertical.webm");if out,e:=exec.Command("ffmpeg","-nostdin","-v","error","-f","lavfi","-i","color=c=blue:s=400x720:r=15","-t","2","-c:v","libvpx","-threads","1","-an","-f","webm",path).CombinedOutput();e!=nil{t.Fatal(e,string(out))}
 clip,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)}
 up:=uid();command(a,"visual","upload",obj{"id":up,"visual":reel,"slot":1,"mime":"video/webm","total":len(clip),"sha256":fmt.Sprintf("%x",sha256.Sum256(clip)),"alt":"Blue video","captions":"WEBVTT\n\n00:00.000 --> 00:01.000\n[Silent blue frame]\n"},200)
 for offset:=0;offset<len(clip);{end:=offset+512*1024;if end>len(clip){end=len(clip)};q:=httptest.NewRequest("PUT",sb.Origin+vis+"uploads/"+up,bytes.NewReader(clip[offset:end]));q.Header.Set("Origin",sb.Origin);q.Header.Set("Content-Type","application/octet-stream");q.Header.Set("Upload-Offset",strconv.Itoa(offset));q.AddCookie(a);w:=httptest.NewRecorder();h.ServeHTTP(w,q);want(w,200);offset=end}
 want(call("POST",vis+"uploads/"+up+"/finish",a,""),200)
 if withRewards{var raw,norm string;if e=admin.QueryRow("SELECT original_sha256,normalized_sha256 FROM shutterbud.visual_frames WHERE visual_id=$1",reel).Scan(&raw,&norm);e!=nil||raw!=fmt.Sprintf("%x",sha256.Sum256(clip))||len(norm)!=64{t.Fatal("Reel original provenance",e)}}
 command(a,"visual","publish",obj{"visual":reel},409)
 op("POST","visual/"+reel+"/1/stage",a,"",200)
 videos:=register(reel);if len(videos)!=3{t.Fatal("missing adaptive rendition",videos)}
 complete(videos["main"]);complete(videos["preview"]);command(a,"visual","publish",obj{"visual":reel},409);complete(videos["low"])
 command(a,"visual","publish",obj{"visual":reel},200)
 for _,rend:=range []string{"media","low","preview"}{q:=httptest.NewRequest("GET",sb.Origin+vis+"items/"+reel+"/"+rend+"/1",nil);q.Header.Set("Range","bytes=0-15");q.AddCookie(b);w:=httptest.NewRecorder();h.ServeHTTP(w,q);want(w,206);if w.Body.Len()!=16{t.Fatal("range size",rend)}}
 mobile:=call("GET",vis+"items/"+reel+"/mobile/1",b,"");want(mobile,200);if mobile.Header().Get("Content-Type")!="video/mp4"||mobile.Body.Len()<12||string(mobile.Body.Bytes()[4:8])!="ftyp"{t.Fatal("canonical native MP4 compatibility")}
 targets[videos["main"]].rights.Store(false);want(call("GET",vis+"items/"+reel+"/mobile/1",b,""),503);targets[videos["main"]].rights.Store(true)
 command(a,"visual","delete",obj{"visual":reel},200);want(call("GET",vis+"items/"+reel+"/media/1",b,""),404);want(call("GET",vis+"items/"+reel+"/mobile/1",b,""),404)
 t.Log("SB20 canonical-mode native playback and withdrawal PASS")
 command(a,"publishing","delete",obj{"post":post,"revision":rev()},200);want(call("GET",pub+"posts/"+post+"/image/1",b,""),404)
 for id,p:=range targets{
  var withdrawn bool;if e=admin.QueryRow("SELECT withdrawn,stage FROM shutterbud.canonical_media WHERE id=$1",id).Scan(&withdrawn,&stage);e!=nil||!withdrawn||stage!="READY"{t.Fatal("withdrawal",id,e,stage)}
  op("POST",id+"/retire",a,token,503);if p.rt.Capacity().UsedBytes!=uint64(len(p.bytes)){t.Fatal("premature reclamation")}
  p.retired.Store(true);op("POST",id+"/retire",a,token,200);op("POST",id+"/retire",a,token,200)
  if p.rt.Capacity().UsedBytes!=0{t.Fatal("capacity not reclaimed")}
  if _,_,e=p.rt.Retrieve(ctx,p.v.Transport.Placement.Object.CommitmentID,0,0);e==nil{t.Fatal("retired bytes accessible")}
 }
 var n int;if e=admin.QueryRow("SELECT count(*) FROM shutterbud.canonical_media WHERE subject=$1 AND stage='DELETED' AND withdrawn AND staged IS NULL",actor).Scan(&n);e!=nil||n!=5{t.Fatal("retired journal",n,e)}
}
type sb07Discovery struct{ep storage.ResourceEndpoint}
func(d sb07Discovery) DiscoverResources(context.Context,storage.ResourceDiscoveryRequest)([]storage.ResourceEndpoint,error){return []storage.ResourceEndpoint{d.ep},nil}
type sb07Rights struct{subject,right,root [32]byte; wallet string; effective *atomic.Bool}
func(r sb07Rights) Subject(_ context.Context,id [32]byte)(authority.RightsSubject,error){if id!=r.subject{return authority.RightsSubject{},authority.ErrInvalidRights};return authority.RightsSubject{Controller:r.wallet,ProvenanceHash:r.root},nil}
func(r sb07Rights) Right(_ context.Context,id [32]byte)(authority.Right,error){if id!=r.right{return authority.Right{},authority.ErrInvalidRights};return authority.Right{SubjectID:r.subject,Holder:r.wallet,Effective:r.effective.Load()},nil}
func(r sb07Rights) CanUse(context.Context,[32]byte,string,[32]byte)(bool,error){return false,nil}

func sb07Provider(t *testing.T,id,wallet string,payload []byte)(media.CanonicalVideo,*storage.Runtime,*atomic.Bool,*atomic.Bool,*atomic.Bool){
 t.Helper()
 word:=func(v byte)(w [32]byte){w[31]=v;return}
 uintWord:=func(v uint64)(w [32]byte){binary.BigEndian.PutUint64(w[24:],v);return}
 ident:=func(v byte)(w [32]byte){sum:=sha256.Sum256([]byte(id));copy(w[:16],sum[:16]);w[31]=v;return}
 hx:=func(w [32]byte)string{return "0x"+hex.EncodeToString(w[:])}
 encode:=func(w [][32]byte)string{var b bytes.Buffer;for _,x:=range w{b.Write(x[:])};return "0x"+hex.EncodeToString(b.Bytes())}
 root:=sha256.Sum256(payload);size:=uint64(len(payload))
 aid,rid,cid,oid,mid,nid,pid,scheme,mhash:=ident(1),ident(2),ident(3),ident(4),ident(5),ident(6),ident(7),ident(8),ident(9)
 var owner [32]byte;addr,_:=hex.DecodeString(wallet[2:]);copy(owner[12:],addr)
 now:=time.Now().UTC();start,end:=uint64(now.Add(-time.Hour).Unix()),uint64(now.Add(time.Hour).Unix())
 in:=storage.MediaPlacement{Consumer:wallet,NodeID:hx(nid),Object:storage.DeveloperObjectRef{ObjectID:hx(oid),ManifestID:hx(mid),ShardRoot:hex.EncodeToString(root[:]),SizeBytes:size,CommitmentID:hx(cid)},Preconditions:storage.DeveloperUploadPreconditions{AgreementID:hx(aid),CapacityReservationID:hx(rid),CommitmentID:hx(cid)}}
 retired:=&atomic.Bool{};failed:=&atomic.Bool{};rights:=&atomic.Bool{};rights.Store(true)
 rpc:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  var call struct{Method string;Params []json.RawMessage};if json.NewDecoder(r.Body).Decode(&call)!=nil{http.Error(w,"bad",400);return}
  var result any
  switch call.Method{
  case "eth_blockNumber":result="0x10"
  case "eth_getBlockByNumber":result=map[string]string{"number":"0x10","hash":hx(word(99))}
  case "eth_call":
   var x map[string]string;var tag string
   if len(call.Params)!=2||json.Unmarshal(call.Params[0],&x)!=nil||json.Unmarshal(call.Params[1],&tag)!=nil||tag!="0x10"||len(x["data"])<10{http.Error(w,"bad",400);return}
   match:=func(sig string)bool{return x["data"][:10]==storage.EventTopic(sig)[:10]}
   flag:=word(1);state:=word(2);if retired.Load(){flag=word(0);state=word(3)}
   switch{
   case match("getAgreement(bytes32)"):
    a:=make([][32]byte,18);a[0]=owner;a[2]=oid;a[3]=root;a[4]=mhash;a[7]=scheme;a[8]=cid;a[9]=rid;a[10]=uintWord(size);a[11]=uintWord(start);a[12]=uintWord(end);a[13]=word(60);a[14]=word(1);a[15]=word(1);a[16]=state;a[17]=word(1);result=encode(a)
   case match("canonicalManifestId(address,bytes32,bytes32)"):result=encode([][32]byte{mid})
   case match("getManifest(bytes32)"):
    m:=make([][32]byte,13);m[0]=owner;m[1]=oid;m[2]=root;m[3]=mhash;m[6]=uintWord(size);m[8]=word(1);m[9]=word(1);m[10]=word(1);m[11]=word(1);m[12]=word(1);result=encode(m)
   case match("placementAt(bytes32,uint32)"):result=encode([][32]byte{mid,aid,cid,nid,root,uintWord(size),word(0),word(1)})
   case match("getCommitment(bytes32)"):
    c:=make([][32]byte,10);c[0]=pid;c[1]=nid;c[2]=scheme;c[3]=root;c[6]=uintWord(size);c[7]=uintWord(start);c[8]=uintWord(end);c[9]=word(1);result=encode(c)
   case match("getReservation(bytes32)"):result=encode([][32]byte{nid,aid,uintWord(size),uintWord(end),flag,word(1)})
   case match("isEffective(bytes32)"),match("isLive(bytes32)"),match("isReservationActive(bytes32)"):result=encode([][32]byte{flag})
   case match("collateralReleased(bytes32)"):result=encode([][32]byte{word(1)})
   default:t.Errorf("unknown selector %s",x["data"][:10]);http.Error(w,"bad",400);return
   }
  default:http.Error(w,"bad",400);return
  }
  _=json.NewEncoder(w).Encode(map[string]any{"jsonrpc":"2.0","id":1,"result":result})
 }));t.Cleanup(rpc.Close)
 addrOf:=func(n string)string{return "0x"+strings.Repeat(n,40)}
 reader:=storage.RPCStorageReader{Backend:storage.RPCBackend{URL:rpc.URL,Client:rpc.Client()},Contracts:storage.RPCStorageContracts{Agreement:addrOf("1"),Commitment:addrOf("2"),Capacity:addrOf("3"),Settlement:addrOf("4"),Scheme:addrOf("5"),Manifest:addrOf("6")}}
 evidence,e:=reader.VerifyMediaPlacement(context.Background(),in,false);if e!=nil{t.Fatal(e)}
 handler,rt,e:=storage.SS07FixtureTransport(evidence.Assignment,t.TempDir(),"read-fixture","write-fixture");if e!=nil{t.Fatal(e)}
 provider:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Method=="PUT"&&failed.Load(){
   // Exercise actual durable write but deliberately lose the receipt.
   rec:=httptest.NewRecorder();handler.ServeHTTP(rec,r);if rec.Code!=201&&rec.Code!=200{t.Errorf("fixture write %d",rec.Code)}
   http.Error(w,"lost receipt",503);return
  }
  handler.ServeHTTP(w,r)
 }));t.Cleanup(provider.Close)
 adapter:=storage.MediaProvider{Reader:reader,Discovery:sb07Discovery{storage.ResourceEndpoint{ProviderID:hx(pid),NodeID:in.NodeID,ServiceID:"store-fixture",Capability:storage.ResourceCapabilityStore,State:storage.ResourceServiceRunning,Endpoint:provider.URL}},Origin:provider.URL,ServiceID:"store-fixture",ReadToken:"read-fixture",WriteToken:"write-fixture",Client:provider.Client()}
 binding:=authority.Binding{SubjectID:ident(20),RightID:ident(21),ProvenanceHash:root}
 return media.CanonicalVideo{Provider:adapter,Placement:in,Guard:authority.Guard{Rights:sb07Rights{subject:binding.SubjectID,right:binding.RightID,root:root,wallet:wallet,effective:rights}},Binding:binding,AssetID:id,RetirementRuntime:rt},rt,retired,failed,rights
}
