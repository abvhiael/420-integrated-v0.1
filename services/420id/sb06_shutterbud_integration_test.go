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
 "os/exec"
 "path/filepath"
 "sync"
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
)
type sb06Transport func(*http.Request)(*http.Response,error)
func(f sb06Transport)RoundTrip(r *http.Request)(*http.Response,error){return f(r)}
func TestSB06ActualVisualLifecycle(t *testing.T){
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
 seed,_:=newID();if _,e=admin.Exec("INSERT INTO shutterbud.profiles(subject,handle,display_name) VALUES($1,'legacy_sb06','Legacy')",seed);e!=nil{t.Fatal(e)}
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
 client:=&http.Client{Transport:sb06Transport(func(r *http.Request)(*http.Response,error){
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
 const prefix="/api/v1/visual/"
 want(call("PUT","/api/v1/me",a,profile(ha,true,true)),200)
 want(call("PUT","/api/v1/me",b,profile(hb,true,true)),200)
 type obj map[string]any
 uid:=func()string{t.Helper();v,e:=newID();if e!=nil{t.Fatal(e)};return v}
 command:=func(c *http.Cookie,action string,fields obj,n int){t.Helper();v:=obj{"action":action};for k,x:=range fields{v[k]=x};raw,e:=json.Marshal(v);if e!=nil{t.Fatal(e)};want(call("POST",prefix+"commands",c,string(raw)),n)}
 get:=func(c *http.Cookie,path string) obj {t.Helper();w:=call("GET",prefix+path,c,"");want(w,200);var v obj;if e:=json.Unmarshal(w.Body.Bytes(),&v);e!=nil{t.Fatal(e)};return v}
 list:=func(c *http.Cookie,path string)[]obj{t.Helper();w:=call("GET",prefix+path,c,"");want(w,200);var v []obj;if e:=json.Unmarshal(w.Body.Bytes(),&v);e!=nil{t.Fatal(e)};return v}
 contains:=func(v []obj,id string)bool{for _,p:=range v{if p["id"]==id{return true}};return false}
 social:=func(c *http.Cookie,action,handle string,n int){raw,_:=json.Marshal(obj{"action":action,"handle":handle});want(call("POST","/api/v1/social/commands",c,string(raw)),n)}
 var imageBuf bytes.Buffer;if e=png.Encode(&imageBuf,image.NewRGBA(image.Rect(0,0,40,50)));e!=nil{t.Fatal(e)};photo:=imageBuf.Bytes()
 path:=filepath.Join(t.TempDir(),"vertical.webm")
 gen:=exec.Command("ffmpeg","-nostdin","-v","error","-f","lavfi","-i","color=c=blue:s=80x144:r=15","-t","2","-c:v","libvpx","-threads","1","-an","-f","webm",path);if out,e:=gen.CombinedOutput();e!=nil{t.Fatal("fixture generation",e,string(out))}
 clip,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};captions:="WEBVTT\n\n00:00.000 --> 00:01.000\n[Blue frame, silent]\n"
 create:=func(kind,aud string)string{id:=uid();command(a,"create",obj{"id":id,"kind":kind,"audience":aud,"caption":"Visual fixture"},200);return id}
 upload:=func(vid string,slot int,mime string,data []byte,caption string)string{id:=uid();command(a,"upload",obj{"id":id,"visual":vid,"slot":slot,"mime":mime,"total":len(data),"sha256":fmt.Sprintf("%x",sha256.Sum256(data)),"alt":"Visual description","captions":caption},200);return id}
 chunk:=func(c *http.Cookie,id string,off int,data []byte)*httptest.ResponseRecorder{r:=httptest.NewRequest("PUT",sb.Origin+prefix+"uploads/"+id,bytes.NewReader(data));r.Header.Set("Origin",sb.Origin);r.Header.Set("Content-Type","application/octet-stream");r.Header.Set("Upload-Offset",strconv.Itoa(off));if c!=nil{r.AddCookie(c)};r.RemoteAddr="198.51.100.92:12345";w:=httptest.NewRecorder();h.ServeHTTP(w,r);return w}
 finish:=func(c *http.Cookie,id string,n int){t.Helper();want(call("POST",prefix+"uploads/"+id+"/finish",c,""),n)}
 addPhoto:=func(vid string,slot int){u:=upload(vid,slot,"image/png",photo,"");want(chunk(a,u,0,photo),200);finish(a,u,200)}
 want(call("GET",prefix+"exposures",nil,""),401)
 story:=create("exposure","followers")
 command(b,"publish",obj{"visual":story},404)
 command(a,"publish",obj{"visual":story},400)
 u:=upload(story,1,"image/png",photo,"")
 want(call("GET",prefix+"uploads/"+u,b,""),404)
 mid:=len(photo)/2
 want(chunk(a,u,mid,photo[mid:]),409)
 want(chunk(b,u,0,photo[:mid]),404)
 want(chunk(a,u,0,photo[:mid]),200);want(chunk(a,u,0,photo[:mid]),200)
 changed:=append([]byte(nil),photo[:mid]...);changed[0]^=255;want(chunk(a,u,0,changed),409);finish(a,u,409)
 if get(a,"uploads/"+u)["received"]!=float64(mid){t.Fatal("durable offset")}
 if e=runtime.Close();e!=nil{t.Fatal(e)};runtime2,e:=sql.Open("postgres",os.Getenv("SB03_RUNTIME_DSN"));if e!=nil{t.Fatal(e)};defer runtime2.Close()
 config.DB=runtime2;g,e=gateway.New(config);if e!=nil{t.Fatal(e)};h,e=sb.New(ctx,runtime2,g);if e!=nil{t.Fatal(e)}
 if get(a,"uploads/"+u)["received"]!=float64(mid){t.Fatal("restart lost offset")}
 var wg sync.WaitGroup;wg.Add(2);for i:=0;i<2;i++{go func(){defer wg.Done();if w:=chunk(a,u,mid,photo[mid:]);w.Code!=200{t.Errorf("concurrent identical chunk: %d",w.Code)}}()};wg.Wait()
 finish(a,u,200);finish(a,u,200)
 if get(a,"uploads/"+u)["state"]!="complete"{t.Fatal("completion receipt")}
 addPhoto(story,2)
 want(call("GET",prefix+"items/"+story+"/media/1",b,""),404)
 command(a,"publish",obj{"visual":story},200)
 v:=get(a,"items/"+story);start,e:=time.Parse(time.RFC3339Nano,v["publishedAt"].(string));if e!=nil{t.Fatal(e)};end,e:=time.Parse(time.RFC3339Nano,v["expiresAt"].(string));if e!=nil||end.Sub(start)!=24*time.Hour{t.Fatal("24-hour boundary",v,e)}
 if len(v["frames"].([]any))!=2{t.Fatal("carousel order")}
 if contains(list(b,"exposures"),story){t.Fatal("follower-only leak")}
 want(call("GET",prefix+"items/"+story+"/media/1",b,""),404)
 social(b,"follow",ha,200);if !contains(list(b,"exposures"),story){t.Fatal("approved follower missing")}
 command(b,"view",obj{"visual":story},200);command(b,"view",obj{"visual":story},200)
 if x:=list(a,"items/"+story+"/viewers");len(x)!=1||x[0]["handle"]!=hb{t.Fatal("viewer projection",x)}
 want(call("GET",prefix+"items/"+story+"/viewers",b,""),404)
 highlight:=uid();command(a,"create-highlight",obj{"id":highlight,"title":"Developed memories","audience":"public"},200)
 command(b,"add-highlight",obj{"highlight":highlight,"visual":story,"position":1},404)
 command(a,"add-highlight",obj{"highlight":highlight,"visual":story,"position":1},200)
 unretained:=create("exposure","public");addPhoto(unretained,1);command(a,"publish",obj{"visual":unretained},200)
 for _,id:=range []string{story,unretained}{if _,e=admin.Exec("WITH stamp AS (SELECT clock_timestamp() AS now) UPDATE shutterbud.visuals SET published_at=stamp.now-interval '24 hours',expires_at=stamp.now FROM stamp WHERE id=$1",id);e!=nil{t.Fatal(e)}}
 want(call("GET",prefix+"items/"+story,b,""),404);want(call("GET",prefix+"items/"+story+"/media/1",a,""),404)
 command(b,"view",obj{"visual":story},404)
 if contains(list(b,"exposures"),story){t.Fatal("expired feed leak")}
 want(call("GET",prefix+"highlights/"+highlight+"/items/"+story+"/media/1",b,""),200)
 if e=sb.RunVisualRetention(ctx,runtime2);e!=nil{t.Fatal(e)}
 if e=sb.RunVisualRetention(ctx,runtime2);e!=nil{t.Fatal(e)}
 var clean bool;if e=admin.QueryRow("SELECT state='deleted' AND caption='' AND NOT EXISTS(SELECT 1 FROM shutterbud.visual_frames WHERE visual_id=v.id) FROM shutterbud.visuals v WHERE id=$1",unretained).Scan(&clean);e!=nil||!clean{t.Fatal("expiry purge",e)}
 if e=admin.QueryRow("SELECT count(*)=0 FROM shutterbud.visual_views WHERE visual_id=$1",story).Scan(&clean);e!=nil||!clean{t.Fatal("viewer retention",e)}
 if x:=get(b,"highlights/"+highlight);len(x["items"].([]any))!=1{t.Fatal("retained highlight missing",x)}
 social(b,"unfollow",ha,200);if len(get(b,"highlights/"+highlight)["items"].([]any))!=0{t.Fatal("highlight widened audience")}
 want(call("GET",prefix+"highlights/"+highlight+"/items/"+story+"/media/1",b,""),404)
 social(b,"follow",ha,200);social(a,"block",hb,200)
 want(call("GET",prefix+"highlights/"+highlight,b,""),404);want(call("GET",prefix+"highlights/"+highlight+"/items/"+story+"/media/1",b,""),404)
 social(a,"unblock",hb,200)
 command(a,"remove-highlight",obj{"highlight":highlight,"visual":story},200)
 if e=sb.RunVisualRetention(ctx,runtime2);e!=nil{t.Fatal(e)}
 if e=admin.QueryRow("SELECT count(*)=0 FROM shutterbud.visual_frames WHERE visual_id=$1",story).Scan(&clean);e!=nil||!clean{t.Fatal("unretained story not purged",e)}
 reel:=create("reel","public")
 command(a,"upload",obj{"id":uid(),"visual":reel,"slot":1,"mime":"image/png","total":len(photo),"sha256":fmt.Sprintf("%x",sha256.Sum256(photo)),"alt":"Photo"},400)
 bad:=upload(reel,1,"video/webm",clip,"WEBVTT\n\n00:00.000 --> 00:03.000\nBad duration\n")
 want(chunk(a,bad,0,clip),200);finish(a,bad,400);command(a,"cancel-upload",obj{"id":bad},200)
 video:=upload(reel,1,"video/webm",clip,captions)
 want(chunk(a,video,0,clip),200);finish(a,video,200)
 command(a,"publish",obj{"visual":reel},200)
 rv:=get(b,"items/"+reel);if rv["expiresAt"]!=nil||rv["kind"]!="reel"||len(rv["frames"].([]any))!=1{t.Fatal("reel metadata",rv)}
 frame:=rv["frames"].([]any)[0].(map[string]any);if frame["mime"]!="video/webm"||frame["durationMs"].(float64)<=0{t.Fatal("video validation",frame)}
 w:=call("GET",prefix+"items/"+reel+"/preview/1",b,"");want(w,200);if _,e=png.Decode(w.Body);e!=nil{t.Fatal("generated poster",e)}
 w=call("GET",prefix+"items/"+reel+"/captions/1",b,"");want(w,200);if w.Header().Get("Content-Type")!="text/vtt"||w.Body.String()!=captions{t.Fatal("caption delivery",w.Body.String())}
 req:=httptest.NewRequest("GET",sb.Origin+prefix+"items/"+reel+"/media/1",nil);req.AddCookie(b);req.Header.Set("Range","bytes=0-15");w=httptest.NewRecorder();h.ServeHTTP(w,req);want(w,206);if w.Body.Len()!=16||w.Header().Get("Content-Type")!="video/webm"||w.Header().Get("Cache-Control")!="no-store"{t.Fatal("range media delivery")}
 if !contains(list(b,"reels"),reel){t.Fatal("reel missing")}
 draft:=create("exposure","private");badDigest:=uid();command(a,"upload",obj{"id":badDigest,"visual":draft,"slot":1,"mime":"image/png","total":len(photo),"sha256":strings.Repeat("0",64),"alt":"Photo"},200);want(chunk(a,badDigest,0,photo),200);finish(a,badDigest,400)
 if _,e=admin.Exec("UPDATE shutterbud.visual_uploads SET updated_at=clock_timestamp()-interval '25 hours' WHERE id=$1",badDigest);e!=nil{t.Fatal(e)}
 if e=sb.RunVisualRetention(ctx,runtime2);e!=nil{t.Fatal(e)};want(call("GET",prefix+"uploads/"+badDigest,a,""),404)
 want(call("POST","/api/v1/me/lifecycle",a,`{"action":"delete"}`),200)
 want(call("GET",prefix+"items/"+reel+"/media/1",b,""),404);want(call("GET",prefix+"highlights/"+highlight,b,""),404)
 if e=admin.QueryRow("SELECT count(*)=0 FROM shutterbud.visual_frames f JOIN shutterbud.visuals v ON v.id=f.visual_id JOIN shutterbud.profiles a ON a.subject=v.owner WHERE a.handle=$1",ha).Scan(&clean);e!=nil||!clean{t.Fatal("visual account cleanup",e)}
}
