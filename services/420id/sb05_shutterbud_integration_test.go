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
type sb05Transport func(*http.Request)(*http.Response,error)
func(f sb05Transport)RoundTrip(r *http.Request)(*http.Response,error){return f(r)}
func TestSB05ActualPublishing(t *testing.T){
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
 seed,_:=newID();if _,e=admin.Exec("INSERT INTO shutterbud.profiles(subject,handle,display_name) VALUES($1,'legacy_sb05','Legacy')",seed);e!=nil{t.Fatal(e)}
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
 client:=&http.Client{Transport:sb05Transport(func(r *http.Request)(*http.Response,error){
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
 const prefix="/api/v1/publishing/"
 want(call("PUT","/api/v1/me",a,profile(ha,true,true)),200)
 want(call("PUT","/api/v1/me",b,profile(hb,true,true)),200)
 type obj map[string]any
 command:=func(c *http.Cookie,action string,fields obj,n int)string{t.Helper();cid,_:=newID();v:=obj{"commandId":cid,"action":action};for k,x:=range fields{v[k]=x};if x,ok:=v["commandId"].(string);ok{cid=x};raw,e:=json.Marshal(v);if e!=nil{t.Fatal(e)};want(call("POST",prefix+"commands",c,string(raw)),n);return cid}
 get:=func(c *http.Cookie,path string) obj {t.Helper();w:=call("GET",prefix+path,c,"");want(w,200);var p obj;if e:=json.Unmarshal(w.Body.Bytes(),&p);e!=nil{t.Fatal(e)};return p}
 post:=func(c *http.Cookie,p string)obj{return get(c,"posts/"+p)}
 rev:=func(p string)int64{return int64(post(a,p)["revision"].(float64))}
 list:=func(c *http.Cookie,path string)[]obj{t.Helper();w:=call("GET",prefix+path,c,"");want(w,200);var v []obj;if e:=json.Unmarshal(w.Body.Bytes(),&v);e!=nil{t.Fatal(e)};return v}
 contains:=func(v []obj,p string)bool{for _,x:=range v{if x["id"]==p{return true}};return false}
 social:=func(c *http.Cookie,action,handle string,n int){raw,_:=json.Marshal(obj{"action":action,"handle":handle});want(call("POST","/api/v1/social/commands",c,string(raw)),n)}
 var img bytes.Buffer;if e=png.Encode(&img,image.NewRGBA(image.Rect(0,0,40,40)));e!=nil{t.Fatal(e)}
 var other bytes.Buffer;if e=png.Encode(&other,image.NewRGBA(image.Rect(0,0,41,40)));e!=nil{t.Fatal(e)}
 upload:=func(c *http.Cookie,p string,slot int,r int64,data []byte,n int){t.Helper();q:=httptest.NewRequest("PUT",sb.Origin+prefix+"posts/"+p+"/image/"+strconv.Itoa(slot),bytes.NewReader(data));q.Header.Set("Origin",sb.Origin);q.Header.Set("Content-Type","image/png");q.Header.Set("If-Match",strconv.FormatInt(r,10));if c!=nil{q.AddCookie(c)};q.RemoteAddr="198.51.100.92:12345";w:=httptest.NewRecorder();h.ServeHTTP(w,q);want(w,n)}
 addImage:=func(p string,slot int,data []byte){t.Helper();upload(a,p,slot,rev(p),data,200);command(a,"alt",obj{"post":p,"revision":rev(p),"slot":slot,"alt":"Photograph of prairie light"},200)}
 create:=func(audience string)string{return command(a,"create",obj{"audience":audience,"caption":"A photograph"},200)}
 want(call("GET",prefix+"posts",nil,""),401)
 command(a,"create",obj{"audience":"public","country":"CA","region":"Saskatchewan"},400)
 command(a,"create",obj{"audience":"public","country":"CA","region":"123 Main Street","locationConsent":true},400)
 command(a,"create",obj{"audience":"public","owner":"forged"},400)
 command(nil,"create",obj{"audience":"public"},401)
 p:=command(a,"create",obj{"audience":"public","caption":"Prairie sunset","hashtags":[]string{"sunset","film"},"mentions":[]string{hb},"country":"CA","region":"Saskatchewan","locationConsent":true},200)
 if x:=post(a,p);x["state"]!="draft"||x["region"]!="Saskatchewan"||len(x["hashtags"].([]any))!=2||len(x["mentions"].([]any))!=1{t.Fatal("metadata",x)}
 want(call("GET",prefix+"posts/"+p,b,""),404)
 if contains(list(b,"posts"),p){t.Fatal("draft leaked")}
 command(b,"edit",obj{"post":p,"revision":rev(p),"audience":"public","caption":"forged"},404)
 initial:=rev(p);upload(a,p,1,initial,img.Bytes(),200)
 upload(a,p,1,initial,img.Bytes(),200);if rev(p)!=initial+1{t.Fatal("image retry changed revision")}
 upload(a,p,1,initial,other.Bytes(),409)
 upload(a,p,2,initial,other.Bytes(),409)
 upload(b,p,2,rev(p),other.Bytes(),404)
 upload(a,p,2,rev(p),[]byte("invalid png"),400)
 command(a,"publish",obj{"post":p,"revision":rev(p)},400)
 command(a,"alt",obj{"post":p,"revision":rev(p),"slot":1,"alt":"Sunset"},200)
 addImage(p,2,other.Bytes())
 want(call("GET",prefix+"posts/"+p+"/image/1",b,""),404)
 command(a,"invite",obj{"post":p,"revision":rev(p),"handle":hb},200)
 if !contains(list(b,"invitations"),p)||post(b,p)["collaboration"]!="pending"{t.Fatal("missing invitation preview")}
 command(b,"collaborate-caption",obj{"post":p,"revision":rev(p),"caption":"unaccepted"},404)
 command(a,"publish",obj{"post":p,"revision":rev(p)},409)
 command(b,"accept-invite",obj{"post":p},200)
 old:=rev(p);command(b,"collaborate-caption",obj{"post":p,"revision":old,"caption":"Collaborative caption"},200)
 command(a,"edit",obj{"post":p,"revision":old,"audience":"private","caption":"stale"},409)
 command(b,"publish",obj{"post":p,"revision":rev(p)},404)
 command(b,"delete",obj{"post":p,"revision":rev(p)},404)
 command(a,"publish",obj{"post":p,"revision":rev(p)},200)
 v:=post(b,p);if v["caption"]!="Collaborative caption"||v["state"]!="published"||len(v["images"].([]any))!=2||len(v["collaborators"].([]any))!=1{t.Fatal("published carousel",v)}
 for _,slot:=range []int{1,2}{w:=call("GET",prefix+"posts/"+p+"/image/"+strconv.Itoa(slot),b,"");want(w,200);if w.Header().Get("Content-Type")!="image/png"||w.Header().Get("Cache-Control")!="no-store"{t.Fatal("media headers")};if _,e=png.Decode(w.Body);e!=nil{t.Fatal(e)}}
 command(a,"alt",obj{"post":p,"revision":rev(p),"slot":1,"alt":"Updated alternative text"},200)
 command(a,"remove-image",obj{"post":p,"revision":rev(p),"slot":2},409)
 upload(a,p,3,rev(p),img.Bytes(),409)
 command(b,"like",obj{"post":p},200);command(b,"like",obj{"post":p},200)
 if post(a,p)["likes"]!=float64(1){t.Fatal("duplicate like")}
 command(b,"save",obj{"post":p},200);if !contains(list(b,"saves"),p)||contains(list(a,"saves"),p){t.Fatal("private save")}
 collection:=command(b,"create-collection",obj{"title":"Private favorites"},200)
 command(b,"collect",obj{"post":p,"object":collection},200)
 want(call("GET",prefix+"collections/"+collection,a,""),404)
 if len(get(b,"collections/"+collection)["posts"].([]any))!=1{t.Fatal("collection contents")}
 command(a,"collect",obj{"post":p,"object":collection},404)
 cid,_:=newID();comment:=obj{"commandId":cid,"post":p,"body":"Lovely photograph"}
 command(b,"comment",comment,200);command(b,"comment",comment,200);command(b,"comment",obj{"commandId":cid,"post":p,"body":"mutated replay"},409)
 replyID:=command(a,"comment",obj{"post":p,"parent":cid,"body":"Thank you"},200)
 command(b,"comment",obj{"post":p,"parent":replyID,"body":"too deep"},404)
 if len(post(a,p)["comments"].([]any))!=2{t.Fatal("thread replay")}
 // Both gallery styles, visibility intersection, immutable ownership.
 private:=create("private");addImage(private,1,img.Bytes());command(a,"publish",obj{"post":private,"revision":rev(private)},200)
 want(call("GET",prefix+"posts/"+private,b,""),404)
 roll:=command(a,"create-gallery",obj{"title":"Prairie film roll","kind":"film-roll","audience":"public"},200)
 sheet:=command(a,"create-gallery",obj{"title":"Contact sheet","kind":"contact-sheet","audience":"private"},200)
 command(a,"gallery-add",obj{"post":p,"object":roll,"position":1},200)
 command(a,"gallery-add",obj{"post":private,"object":roll,"position":2},200)
 command(a,"gallery-add",obj{"post":p,"object":sheet,"position":1},200)
 command(b,"gallery-add",obj{"post":p,"object":roll,"position":3},404)
 if x:=get(b,"galleries/"+roll);len(x["posts"].([]any))!=1||x["kind"]!="film-roll"{t.Fatal("gallery privacy",x)}
 want(call("GET",prefix+"galleries/"+sheet,b,""),404)
 if get(a,"galleries/"+sheet)["kind"]!="contact-sheet"{t.Fatal("contact sheet")}
 // Withdraw collaborator and restrict/block; enforce privacy immediately on all projections and mutations.
 command(b,"decline-invite",obj{"post":p},200)
 social(a,"restrict",hb,200)
 var forward,reverse bool
 checkDirection:=func(wantForward,wantReverse bool){t.Helper();if e:=admin.QueryRow("SELECT shutterbud.can_interact(b.subject,a.subject),shutterbud.can_interact(a.subject,b.subject) FROM shutterbud.profiles a,shutterbud.profiles b WHERE a.handle=$1 AND b.handle=$2",ha,hb).Scan(&forward,&reverse);e!=nil||forward!=wantForward||reverse!=wantReverse{t.Fatalf("directional restriction: restricted-to-owner=%v owner-to-restricted=%v error=%v",forward,reverse,e)}}
 checkDirection(false,true)
 command(b,"comment",obj{"post":p,"body":"restricted"},404)
 command(b,"like",obj{"post":p},404)
 command(b,"save",obj{"post":p},404)
 command(b,"collect",obj{"post":p,"object":collection},404)
 if len(post(a,p)["comments"].([]any))!=2||post(a,p)["likes"]!=float64(1){t.Fatal("denied interaction changed engagement")}
 social(a,"unrestrict",hb,200)
 checkDirection(true,true)
 social(a,"block",hb,200);want(call("GET",prefix+"posts/"+p,b,""),404);want(call("GET",prefix+"posts/"+p+"/image/1",b,""),404);want(call("GET",prefix+"galleries/"+roll,b,""),404)
 if contains(list(b,"saves"),p)||len(get(b,"collections/"+collection)["posts"].([]any))!=0{t.Fatal("blocked saved content")}
 social(a,"unblock",hb,200)
 command(a,"edit",obj{"post":p,"revision":rev(p),"audience":"followers","caption":"Followers only"},200)
 want(call("GET",prefix+"posts/"+p,b,""),404);social(b,"follow",ha,200);want(call("GET",prefix+"posts/"+p,b,""),200)
 command(a,"edit",obj{"post":p,"revision":rev(p),"audience":"private","caption":"Private now"},200)
 want(call("GET",prefix+"posts/"+p,b,""),404)
 command(a,"edit",obj{"post":p,"revision":rev(p),"audience":"public","caption":"Public again"},200)
 if post(b,p)["region"]!=""{t.Fatal("location was not cleared")}
 // Scheduled publishing persists through service reconstruction and only executes once.
 scheduled:=create("public");addImage(scheduled,1,img.Bytes())
 due:=time.Now().UTC().Add(time.Hour).Format(time.RFC3339)
 command(a,"schedule",obj{"post":scheduled,"revision":rev(scheduled),"scheduledAt":due},200)
 if post(a,scheduled)["state"]!="scheduled"{t.Fatal("schedule state")}
 if e=sb.RunDue(ctx,runtime);e!=nil{t.Fatal(e)};want(call("GET",prefix+"posts/"+scheduled,b,""),404)
 if e=runtime.Close();e!=nil{t.Fatal(e)};runtime2,e:=sql.Open("postgres",os.Getenv("SB03_RUNTIME_DSN"));if e!=nil{t.Fatal(e)};defer runtime2.Close()
 config.DB=runtime2;g,e=gateway.New(config);if e!=nil{t.Fatal(e)};h,e=sb.New(ctx,runtime2,g);if e!=nil{t.Fatal(e)}
 if post(a,scheduled)["state"]!="scheduled"||len(post(b,p)["comments"].([]any))!=2||len(get(b,"collections/"+collection)["posts"].([]any))!=1{t.Fatal("restart recovery")}
 command(b,"comment",comment,200);if len(post(b,p)["comments"].([]any))!=2{t.Fatal("restart replay")}
 // Operator fixture advances only the persisted due timestamp; real scheduler consumes it.
 if _,e=admin.Exec("UPDATE shutterbud.posts SET scheduled_at=clock_timestamp()-interval '1 second' WHERE id=$1",scheduled);e!=nil{t.Fatal(e)}
 if e=sb.RunDue(ctx,runtime2);e!=nil{t.Fatal(e)};if post(b,scheduled)["state"]!="published"{t.Fatal("due transition")}
 publishedRevision:=rev(scheduled);if e=sb.RunDue(ctx,runtime2);e!=nil||rev(scheduled)!=publishedRevision{t.Fatal("duplicate scheduling",e)}
 if _,e=runtime2.Exec("UPDATE shutterbud.posts SET owner='forged' WHERE id=$1",p);e==nil{t.Fatal("runtime ownership rewrite allowed")}
 if _,e=runtime2.Exec("DELETE FROM shutterbud.publication_commands");e==nil{t.Fatal("runtime command ledger deletion allowed")}
 // Deletion scrubs assets/metadata and all graph edges, including saved collections.
 deleteID:=command(a,"delete",obj{"post":p,"revision":rev(p)},200)
 want(call("GET",prefix+"posts/"+p,a,""),404);want(call("GET",prefix+"posts/"+p+"/image/1",b,""),404)
 if contains(list(b,"saves"),p)||len(get(b,"collections/"+collection)["posts"].([]any))!=0||len(get(b,"galleries/"+roll)["posts"].([]any))!=0{t.Fatal("deleted projections")}
 var clean bool;if e=admin.QueryRow("SELECT state='deleted' AND caption='' AND location_region='' AND NOT EXISTS(SELECT 1 FROM shutterbud.post_images WHERE post_id=p.id) AND NOT EXISTS(SELECT 1 FROM shutterbud.post_comments WHERE post_id=p.id) AND NOT EXISTS(SELECT 1 FROM shutterbud.post_likes WHERE post_id=p.id) FROM shutterbud.posts p WHERE id=$1",p).Scan(&clean);e!=nil||!clean{t.Fatal("delete scrub",e)}
 command(a,"delete",obj{"commandId":deleteID,"post":p,"revision":1},409)
 // Owner account deletion destroys all remaining owned media and galleries transactionally.
 want(call("POST","/api/v1/me/lifecycle",a,`{"action":"delete"}`),200)
 want(call("GET",prefix+"posts/"+scheduled,b,""),404);want(call("GET",prefix+"galleries/"+roll,b,""),404)
 if e=admin.QueryRow("SELECT count(*)=0 FROM shutterbud.post_images i JOIN shutterbud.posts p ON p.id=i.post_id JOIN shutterbud.profiles a ON a.subject=p.owner WHERE a.handle=$1",ha).Scan(&clean);e!=nil||!clean{t.Fatal("account media deletion",e)}
}
