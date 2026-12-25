//go:build account420_integration

package account
import(
 "bytes"
 "context"
 "database/sql"
 "fmt"
 "crypto/sha256"
 "encoding/json"
 "image"
 "image/png"
 "image/color"
 "encoding/base64"
 "net/http"
 "net/http/httptest"
 "net/url"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
 sb "github.com/420integrated/420-integrated/services/shutterbud"
)
func TestSB13ActualDarkroom(t *testing.T){
 ctx:=context.Background();db:=sessionDB(t)
 admin,e:=sql.Open("postgres",os.Getenv("SB03_OPERATOR_DSN"));if e!=nil{t.Fatal(e)};defer admin.Close()
 runtime,e:=sql.Open("postgres",os.Getenv("SB03_RUNTIME_DSN"));if e!=nil{t.Fatal(e)};defer runtime.Close()
 if _,e=admin.Exec("CREATE SCHEMA IF NOT EXISTS shutterbud");e!=nil{t.Fatal(e)}
 if _,e=admin.Exec("CREATE TABLE shutterbud.schema_versions(version integer PRIMARY KEY CHECK(version>0),sha256 text NOT NULL CHECK(sha256 ~ '^[0-9a-f]{64}$'),applied_at timestamptz NOT NULL DEFAULT clock_timestamp())");e!=nil{t.Fatal(e)}
 for i,path:=range []string{"schema.sql","migrations/002_social.sql","migrations/003_publishing.sql","migrations/004_visual.sql","migrations/005_canonical_media.sql","migrations/006_social_experience.sql","migrations/007_creator_rewards.sql","migrations/008_sponsored_attention.sql","migrations/009_creator_studio.sql"}{
  raw,e:=os.ReadFile("../shutterbud/"+path);if e!=nil{t.Fatal(e)};if _,e=admin.Exec(string(raw));e!=nil{t.Fatal(path,e)}
  if _,e=admin.Exec("INSERT INTO shutterbud.schema_versions(version,sha256) VALUES($1,$2)",i+1,fmt.Sprintf("%x",sha256.Sum256(raw)));e!=nil{t.Fatal(e)}
 }
 if e=sb.Migrate(ctx,admin);e!=nil{t.Fatal(e)};if e=sb.Migrate(ctx,admin);e!=nil{t.Fatal(e)}
 grants,e:=os.ReadFile("../shutterbud/grants.sql");if e!=nil{t.Fatal(e)};if _,e=admin.Exec(string(grants));e!=nil{t.Fatal(e)}
 if e=sb.Ready(ctx,runtime);e!=nil{t.Fatal(e)}
 if _,e=runtime.Exec("UPDATE shutterbud.sponsored_admissions SET adult_verified=true");e==nil{t.Fatal("runtime can self-admit")}
 var count int;if e=admin.QueryRow("SELECT count(*) FROM shutterbud.schema_versions").Scan(&count);e!=nil||count != 15{t.Fatal("migration ledger",count,e)}
 store,e:=NewStore(db,[]string{"bong-goggles",sb.AppID});if e!=nil{t.Fatal(e)}
 mail:=&testMailer{};auth,e:=NewAuth(store,mail,testOrigin,testRP);if e!=nil{t.Fatal(e)}
 uid1,_:=newID();uid2,_:=newID();uid3,_:=newID();uid4,_:=newID();uid5,_:=newID();uid6,_:=newID();emails:=[]string{uid1+"@example.org",uid2+"@example.org",uid3+"@example.org",uid4+"@example.org",uid5+"@example.org",uid6+"@example.org"};secret:=bytes.Repeat([]byte{42},32)
 central,e:=NewAcceptanceHandler(auth,AcceptanceConfig{Emails:emails,RateKey:mustRandom(t),SessionApp:"bong-goggles",SSOClients:[]SSOClient{{App:sb.AppID,Name:"ShutterBud",RedirectURI:sb.Origin+gateway.APIPath+"auth/callback",Secret:encodeBytes(secret)}}});if e!=nil{t.Fatal(e)}
 client:=&http.Client{Transport:sb08Transport(func(r *http.Request)(*http.Response,error){
  q:=httptest.NewRequest(r.Method,testOrigin+r.URL.Path,r.Body);q.Header=r.Header.Clone();q.RemoteAddr="127.0.0.23:12345";w:=httptest.NewRecorder();central.ServeHTTP(w,q);return w.Result(),nil
 })}
 g,e:=gateway.New(gateway.Config{AppID:sb.AppID,DB:runtime,ClientSecret:secret,SessionKey:bytes.Repeat([]byte{31},32),TrustedTLSProxy:true,Client:client});if e!=nil{t.Fatal(e)}
 h,e:=sb.New(ctx,runtime,g);if e!=nil{t.Fatal(e)}
 call:=func(method,path string,cookie *http.Cookie,body,origin string)*httptest.ResponseRecorder{
  r:=httptest.NewRequest(method,sb.Origin+path,strings.NewReader(body));r.RemoteAddr="198.51.100.91:12345";if cookie!=nil{r.AddCookie(cookie)}
  if method!="GET"{r.Header.Set("Origin",origin);if body!=""{r.Header.Set("Content-Type","application/json")}}
  w:=httptest.NewRecorder();h.ServeHTTP(w,r);return w
 }
 get:=func(path string,c *http.Cookie,want int)*httptest.ResponseRecorder{t.Helper();r:=call("GET",path,c,"","");if r.Code!=want{t.Fatalf("GET %s: %d want %d %s",path,r.Code,want,r.Body.String())};return r}
 send:=func(method,path string,c *http.Cookie,body string,want int)*httptest.ResponseRecorder{t.Helper();r:=call(method,path,c,body,sb.Origin);if r.Code!=want{t.Fatalf("%s %s: %d want %d %s",method,path,r.Code,want,r.Body.String())};return r}
 signIn:=func(email,uid string)(*http.Cookie,string){
  t.Helper();source:=mustIssueSession(t,central.sessions,freshEmail(t,auth,mail,email).Proof)
  start:=get(gateway.APIPath+"auth/start",nil,303)
  u,e:=url.Parse(start.Header().Get("Location"));if e!=nil{t.Fatal(e)};q:=u.Query()
  req:=SSORequest{App:q.Get("app"),RedirectURI:q.Get("redirect_uri"),State:q.Get("state"),CodeChallenge:q.Get("code_challenge")}
  transfer,e:=central.sso.AuthorizeWithWalletStatus(ctx,source.Token,req,true,false,mustRandom(t));if e!=nil{t.Fatal(e)}
  callback,e:=url.Parse(transfer.RedirectURI);if e!=nil{t.Fatal(e)}
  var flow *http.Cookie;for _,c:=range start.Result().Cookies(){if c.Name==gateway.CookieFlow{flow=c}};if flow==nil{t.Fatal("flow cookie absent")};finish:=get(callback.RequestURI(),flow,303);var cookie *http.Cookie;for _,c:=range finish.Result().Cookies(){if c.Name==gateway.CookieSession{cookie=c}};if cookie==nil||!cookie.HttpOnly||!cookie.Secure{t.Fatal("missing secure app session")}
  status:=get(gateway.APIPath+"auth/session",cookie,200)
  var sess struct{Subject string;Authenticated bool};if e=json.Unmarshal(status.Body.Bytes(),&sess);e!=nil||!sess.Authenticated||sess.Subject==""{t.Fatal("session",e,status.Body.String())}
  handle:="sb_"+strings.ReplaceAll(uid,"-","")[:20]
  b,_:=json.Marshal(sb.Input{Handle:handle,DisplayName:handle,Classification:"personal",Public:true,Discoverable:true});send("PUT","/api/v1/me",cookie,string(b),200)
  return cookie,sess.Subject
 }

 owner,subject:=signIn(emails[0],uid1);foreign,foreignSubject:=signIn(emails[1],uid2)
 const base="/api/v1/darkroom"
 get(base,nil,401)
 if get(base,owner,200).Body.String()!="[]\n"{t.Fatal("new private draft list")}
 for _,q:=range []string{"UPDATE shutterbud.darkroom_drafts SET source_bytes='x'","UPDATE shutterbud.darkroom_drafts SET source_sha256=repeat('0',64)","UPDATE shutterbud.darkroom_drafts SET baseline='x'","UPDATE shutterbud.darkroom_drafts SET owner='forged'","TRUNCATE shutterbud.darkroom_drafts"}{if _,e=runtime.Exec(q);e==nil{t.Fatal("runtime can alter original",q)}}
 upload:=func(c *http.Cookie,id,mime string,b []byte,vtt,origin string,want int)*httptest.ResponseRecorder{
  t.Helper();r:=httptest.NewRequest("PUT",sb.Origin+base+"/"+id+"/source",bytes.NewReader(b));r.Header.Set("Origin",origin);r.Header.Set("Content-Type",mime);if vtt!=""{r.Header.Set("X-Darkroom-Captions",base64.StdEncoding.EncodeToString([]byte(vtt)))};if c!=nil{r.AddCookie(c)};w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=want{t.Fatalf("upload %d want %d %s",w.Code,want,w.Body.String())};return w
 }
 parse:=func(w *httptest.ResponseRecorder)sb.DarkroomDraft{t.Helper();var v sb.DarkroomDraft;if e:=json.Unmarshal(w.Body.Bytes(),&v);e!=nil{t.Fatal(e,w.Body.String())};return v}
 save:=func(c *http.Cookie,id string,revision int64,r sb.DarkroomRecipe,want int)*httptest.ResponseRecorder{t.Helper();b,_:=json.Marshal(map[string]any{"revision":revision,"recipe":r});return send("PUT",base+"/"+id,c,string(b),want)}
 id,_:=newID();videoID,_:=newID();bad,_:=newID()
 photo:=image.NewNRGBA(image.Rect(0,0,160,120));for y:=0;y<120;y++{for x:=0;x<160;x++{photo.SetNRGBA(x,y,color.NRGBA{uint8(x),uint8(y*2),uint8(220-x),255})}}
 var buf bytes.Buffer;if e=png.Encode(&buf,photo);e!=nil{t.Fatal(e)};original:=buf.Bytes();hash:=fmt.Sprintf("%x",sha256.Sum256(original))
 upload(owner,bad,"image/png",[]byte("not a png"),"",sb.Origin,400)
 upload(owner,bad,"text/html",[]byte("<html>"),"",sb.Origin,400)
 upload(owner,bad,"image/png",original,"","https://foreign.example",401)
 upload(owner,bad,"image/png",make([]byte,2097153),"",sb.Origin,413)
 d:=parse(upload(owner,id,"image/png",original,"",sb.Origin,200))
 if d.Revision!=1||d.SourceSHA256!=hash||d.SourceDuration!=0{t.Fatal("source",d)}
 if again:=parse(upload(owner,id,"image/png",original,"",sb.Origin,200));again.Revision!=1{t.Fatal("retry changed source")}
 if w:=get(base+"/"+id+"/source",owner,200);!bytes.Equal(w.Body.Bytes(),original)||!strings.Contains(w.Header().Get("Content-Disposition"),"attachment")||w.Header().Get("Content-Type")!="application/octet-stream"{t.Fatal("original download")}
 for _,suffix:=range []string{"","/source","/preview","/export"}{get(base+"/"+id+suffix,foreign,404)};if get(base,foreign,200).Body.String()!="[]\n"{t.Fatal("foreign list leak")}
 initial:=get(base+"/"+id+"/preview",owner,200).Body.Bytes()
 recipe:=sb.DarkroomDefault(0);recipe.CropX=2500;recipe.CropWidth=5000;recipe.Rotation=90;recipe.Preset="amber-1970";recipe.Grain=45;recipe.Frame="film";recipe.Watermark="SB";recipe.Attribution="AP"
 save(foreign,id,1,recipe,404)
 d=parse(save(owner,id,1,recipe,200));if d.Revision!=2||d.SourceSHA256!=hash||d.RenditionSHA256==d.BaselineSHA256{t.Fatal("edit",d)}
 edited:=get(base+"/"+id+"/preview",owner,200).Body.Bytes();im,e:=png.Decode(bytes.NewReader(edited));if e!=nil||im.Bounds().Dx()!=120||im.Bounds().Dy()!=80{t.Fatal("fidelity",e,im)}
 save(owner,id,1,recipe,409);d=parse(save(owner,id,2,recipe,200));if !bytes.Equal(edited,get(base+"/"+id+"/export",owner,200).Body.Bytes()){t.Fatal("render not deterministic")}
 if recovered:=parse(get(base+"/"+id,owner,200));recovered.Recipe!=recipe||recovered.Revision!=d.Revision{t.Fatal("draft recovery",recovered)}
 invalid:=recipe;invalid.CropWidth=10000;save(owner,id,d.Revision,invalid,400)
 if !bytes.Equal(get(base+"/"+id+"/source",owner,200).Body.Bytes(),original){t.Fatal("source overwritten")}
 d=parse(save(owner,id,d.Revision,sb.DarkroomDefault(0),200));if !bytes.Equal(initial,get(base+"/"+id+"/preview",owner,200).Body.Bytes()){t.Fatal("reset failed")}
 d=parse(save(owner,id,d.Revision,recipe,200))
 command:=func(c *http.Cookie,prefix,action string,fields map[string]any,want int)string{t.Helper();cid,_:=newID();v:=map[string]any{"commandId":cid,"action":action};if prefix=="/api/v1/visual/"{delete(v,"commandId")};for k,x:=range fields{v[k]=x};raw,_:=json.Marshal(v);send("POST",prefix+"commands",c,string(raw),want);return cid}
 pub:="/api/v1/publishing/";post:=command(owner,pub,"create",map[string]any{"audience":"private","caption":"Developed photograph"},200);other:=command(foreign,pub,"create",map[string]any{"audience":"private","caption":"Foreign draft"},200)
 rev:=func(c *http.Cookie,p string)int64{t.Helper();var v struct{Revision int64};if e:=json.Unmarshal(get(pub+"posts/"+p,c,200).Body.Bytes(),&v);e!=nil||v.Revision<1{t.Fatal("post revision",e)};return v.Revision}
 place:=func(c *http.Cookie,project,target,kind string,revision,targetRevision int64,slot,want int){t.Helper();b,_:=json.Marshal(map[string]any{"revision":revision,"target":target,"kind":kind,"targetRevision":targetRevision,"slot":slot,"alt":"Developed media"});send("POST",base+"/"+project+"/place",c,string(b),want)}
 place(owner,id,other,"post",d.Revision,rev(foreign,other),1,404)
 place(owner,id,post,"post",d.Revision,rev(owner,post),1,200)
 var rawDigest,normalized string;var stored []byte;if e=admin.QueryRow("SELECT original_sha256,normalized_sha256,content FROM shutterbud.post_images WHERE post_id=$1 AND slot=1",post).Scan(&rawDigest,&normalized,&stored);e!=nil||rawDigest!=hash||normalized!=d.RenditionSHA256||!bytes.Equal(stored,edited){t.Fatal("photo placement provenance",e,rawDigest,normalized)}
 place(owner,id,post,"post",d.Revision,rev(owner,post),1,409)
 // Actual bounded WebM normalization, trim, caption retiming and timestamp-selected cover.
 fixture:=filepath.Join(t.TempDir(),"source.webm")
 cmd:=exec.Command("ffmpeg","-nostdin","-v","error","-f","lavfi","-i","testsrc2=size=96x160:rate=30:duration=4","-c:v","libvpx","-threads","1","-deadline","realtime","-cpu-used","6","-b:v","200k","-f","webm",fixture)
 if b,e:=cmd.CombinedOutput();e!=nil{t.Fatal("video fixture",e,string(b))};video,e:=os.ReadFile(fixture);if e!=nil{t.Fatal(e)}
 caption:="WEBVTT\n\n00:00.000 --> 00:01.900\nFirst scene\n\n00:02.000 --> 00:03.900\nSecond scene\n"
 vd:=parse(upload(owner,videoID,"video/webm",video,caption,sb.Origin,200));if vd.SourceDuration<3900||vd.SourceDuration>4100{t.Fatal("source duration",vd)}
 firstCover:=get(base+"/"+videoID+"/cover",owner,200).Body.Bytes()
 vr:=sb.DarkroomDefault(vd.SourceDuration);vr.StartMS=1000;vr.EndMS=3000;vr.CoverMS=2200;vd=parse(save(owner,videoID,vd.Revision,vr,200))
 if vd.Duration<1900||vd.Duration>2100||bytes.Equal(firstCover,get(base+"/"+videoID+"/cover",owner,200).Body.Bytes()){t.Fatal("video trim or cover",vd)}
 if c:=get(base+"/"+videoID+"/captions",owner,200).Body.String();!strings.Contains(c,"00:00.000 --> 00:00.900")||!strings.Contains(c,"00:01.000 --> 00:02.000"){t.Fatal("trimmed captions",c)}
 if !bytes.Equal(video,get(base+"/"+videoID+"/source",owner,200).Body.Bytes()){t.Fatal("video original changed")}
 get(base+"/"+videoID+"/cover",foreign,404)
 get(base+"/"+videoID+"/captions",foreign,404)
 reel,_:=newID();command(owner,"/api/v1/visual/","create",map[string]any{"id":reel,"kind":"reel","audience":"private","caption":"Developed clip"},200)
 place(owner,videoID,post,"post",vd.Revision,rev(owner,post),2,400)
 place(owner,videoID,reel,"visual",vd.Revision,0,1,200)
 var duration int;var poster []byte;if e=admin.QueryRow("SELECT original_sha256,normalized_sha256,duration_ms,preview FROM shutterbud.visual_frames WHERE visual_id=$1 AND slot=1",reel).Scan(&rawDigest,&normalized,&duration,&poster);e!=nil||rawDigest!=vd.SourceSHA256||normalized!=vd.RenditionSHA256||duration!=vd.Duration||!bytes.Equal(poster,get(base+"/"+videoID+"/cover",owner,200).Body.Bytes()){t.Fatal("visual placement",e)}
 // Authenticated mobile browser uses the same real handler and two scoped sessions.
 server:=httptest.NewTLSServer(h);defer server.Close()
 root,e:=filepath.Abs("../../");if e!=nil{t.Fatal(e)}
 browser:=exec.Command("python3",filepath.Join(root,"shutterbud/qualification/sb13-browser.py"))
 browser.Env=append(os.Environ(),"SB13_BROWSER_ENDPOINT="+strings.TrimPrefix(server.URL,"https://"),"SB13_BROWSER_COOKIE_NAME="+gateway.CookieSession,"SB13_BROWSER_OWNER="+owner.Value,"SB13_BROWSER_FOREIGN="+foreign.Value,"SB13_PHOTO="+id,"SB13_VIDEO="+videoID)
 browser.Stdout=os.Stdout;browser.Stderr=os.Stderr;if e=browser.Run();e!=nil{t.Fatal("darkroom browser",e)}
 // Canonical-policy enforcement is retained: no publish or new scan-bound edit
 // is permitted when the operator requires canonical processing but none is configured.
 if e=sb.EnableCanonicalMedia(ctx,admin);e!=nil{t.Fatal(e)}
 command(owner,pub,"publish",map[string]any{"post":post,"revision":rev(owner,post)},409)
 command(owner,"/api/v1/visual/","publish",map[string]any{"visual":reel},409)
 upload(owner,bad,"image/png",original,"",sb.Origin,403)
 // Deactivation hides private originals; reactivation recovers them, deletion erases them.
 send("POST","/api/v1/me/lifecycle",owner,"{\"action\":\"deactivate\"}",200)
 get(base,owner,403);get(base+"/"+id+"/source",owner,403)
 send("POST","/api/v1/me/lifecycle",owner,"{\"action\":\"reactivate\"}",200)
 get(base+"/"+id+"/source",owner,200)
 send("POST","/api/v1/me/lifecycle",owner,"{\"action\":\"delete\"}",200)
 var remaining int;if e=admin.QueryRow("SELECT count(*) FROM shutterbud.darkroom_drafts WHERE owner=$1",subject).Scan(&remaining);e!=nil||remaining!=0{t.Fatal("original deletion",remaining,e)}
 if e=admin.QueryRow("SELECT count(*) FROM shutterbud.darkroom_drafts WHERE owner=$1",foreignSubject).Scan(&remaining);e!=nil||remaining!=0{t.Fatal("foreign draft mutation",remaining,e)}
}
