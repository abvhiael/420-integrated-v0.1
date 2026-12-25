//go:build account420_integration

package account

import (
 "bytes"
 "context"
 "crypto/ed25519"
 "crypto/sha256"
 "database/sql"
 "encoding/json"
 "fmt"
 "image"
 "image/png"
 "math/rand"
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
 notify "github.com/420integrated/420-integrated/notifications/runtime"
)

func TestSB18ActualNativeSessionUploadAndPush(t *testing.T){
 ctx:=context.Background();centralDB:=sessionDB(t)
 admin,e:=sql.Open("postgres",os.Getenv("SB03_OPERATOR_DSN"));if e!=nil{t.Fatal(e)};defer admin.Close()
 runtime,e:=sql.Open("postgres",os.Getenv("SB03_RUNTIME_DSN"));if e!=nil{t.Fatal(e)};defer runtime.Close()
 if e=sb.Migrate(ctx,admin);e!=nil{t.Fatal(e)}
 grants,e:=os.ReadFile("../shutterbud/grants.sql");if e!=nil{t.Fatal(e)}
 if _,e=admin.ExecContext(ctx,string(grants));e!=nil{t.Fatal(e)}
 store,e:=NewStore(centralDB,[]string{"bong-goggles",sb.AppID});if e!=nil{t.Fatal(e)}
 mail:=&testMailer{};auth,e:=NewAuth(store,mail,testOrigin,testRP);if e!=nil{t.Fatal(e)}
 id,_:=newID();id2,_:=newID();email,email2:=id+"@example.org",id2+"@example.org"
 secret:=bytes.Repeat([]byte{43},32)
 central,e:=NewAcceptanceHandler(auth,AcceptanceConfig{Emails:[]string{email,email2},RateKey:mustRandom(t),SessionApp:"bong-goggles",ProfileMode:true,WalletMode:true,WalletChainID:420,SSOClients:[]SSOClient{{App:sb.AppID,Name:"ShutterBud",RedirectURI:sb.Origin+gateway.APIPath+"auth/callback",Secret:encodeBytes(secret)}}});if e!=nil{t.Fatal(e)}
 aSource:=mustIssueSession(t,central.sessions,freshEmail(t,auth,mail,email).Proof)
 bSource:=mustIssueSession(t,central.sessions,freshEmail(t,auth,mail,email2).Proof)
 client:=&http.Client{Transport:sb03Transport(func(r *http.Request)(*http.Response,error){if r.URL.Scheme!="https"||r.URL.Host!="auth.420integrated.org"{return nil,fmt.Errorf("wrong authority")};q:=httptest.NewRequest(r.Method,testOrigin+r.URL.Path,r.Body);q.Header=r.Header.Clone();q.RemoteAddr="127.0.0.25:12345";w:=httptest.NewRecorder();central.ServeHTTP(w,q);return w.Result(),nil})}
 cfg:=gateway.Config{AppID:sb.AppID,DB:runtime,ClientSecret:secret,SessionKey:bytes.Repeat([]byte{35},32),TrustedTLSProxy:true,Client:client}
 g,e:=gateway.New(cfg);if e!=nil{t.Fatal(e)}
 h,e:=sb.New(ctx,runtime,g);if e!=nil{t.Fatal(e)}
 call:=func(method,path string,c *http.Cookie,body []byte,contentType,offset string)*httptest.ResponseRecorder{
  r:=httptest.NewRequest(method,sb.Origin+path,bytes.NewReader(body));r.RemoteAddr="198.51.100.94:12345"
  if c!=nil{r.AddCookie(c)};if method!="GET"&&path!=gateway.APIPath+"native/redeem"{r.Header.Set("Origin",sb.Origin)}
  if contentType!=""{r.Header.Set("Content-Type",contentType)};if offset!=""{r.Header.Set("Upload-Offset",offset)}
  w:=httptest.NewRecorder();h.ServeHTTP(w,r);return w
 }
 want:=func(w *httptest.ResponseRecorder,n int){t.Helper();if w.Code!=n{t.Fatalf("want %d got %d: %s",n,w.Code,w.Body.String())}}
 js:=func(method,path string,c *http.Cookie,v any)*httptest.ResponseRecorder{raw,e:=json.Marshal(v);if e!=nil{t.Fatal(e)};return call(method,path,c,raw,"application/json","")}
 status:=func(c *http.Cookie)map[string]any{w:=call("GET",gateway.APIPath+"auth/session",c,nil,"","");want(w,200);var v map[string]any;if json.Unmarshal(w.Body.Bytes(),&v)!=nil{t.Fatal("session response")};return v}
 signIn:=func(source SessionGrant)*http.Cookie{
  verifier,state:=encodeBytes(mustRandom(t)),encodeBytes(mustRandom(t));proof:=sha256.Sum256([]byte(verifier))
  start:=call("GET",gateway.APIPath+"native/start?challenge="+encodeBytes(proof[:])+"&state="+state,nil,nil,"","");want(start,303)
  u,e:=url.Parse(start.Header().Get("Location"));if e!=nil{t.Fatal(e)};q:=u.Query()
  transfer,e:=central.sso.Authorize(ctx,source.Token,SSORequest{App:q.Get("app"),RedirectURI:q.Get("redirect_uri"),State:q.Get("state"),CodeChallenge:q.Get("code_challenge")},true,mustRandom(t));if e!=nil{t.Fatal(e)}
  cb,e:=url.Parse(transfer.RedirectURI);if e!=nil{t.Fatal(e)}
  var flow *http.Cookie;for _,c:=range start.Result().Cookies(){if c.Name==gateway.CookieFlow{flow=c}};if flow==nil{t.Fatal("missing flow cookie")}
  finish:=call("GET",cb.RequestURI(),flow,nil,"","");want(finish,303)
  for _,c:=range finish.Result().Cookies(){if c.Name==gateway.CookieSession{t.Fatal("native bearer leaked to system browser")}}
  link,e:=url.Parse(finish.Header().Get("Location"));if e!=nil||link.Scheme!="org.integrated420.shutterbud"||link.Host!="auth"||link.Path!="/callback"||link.Query().Get("state")!=state{t.Fatal("wrong native redirect",link,e)}
  redeem:=func(v string)*httptest.ResponseRecorder{return js("POST",gateway.APIPath+"native/redeem",nil,map[string]string{"code":link.Query().Get("code"),"verifier":v})}
  want(redeem(encodeBytes(mustRandom(t))),401)
  w:=redeem(verifier);want(w,200);want(redeem(verifier),401)
  for _,c:=range w.Result().Cookies(){if c.Name==gateway.CookieSession&&c.Secure&&c.HttpOnly&&c.Domain==""&&c.Path=="/"{return c}}
  t.Fatal("missing protected native cookie");return nil
 }
 a,b:=signIn(aSource),signIn(bSource);av,bv:=status(a),status(b)
 if av["app"]!=sb.AppID||av["authenticated"]!=true||av["financialAuthority"]!=false||av["subject"]==bv["subject"]{t.Fatal("wrong native session projection",av,bv)}
 for i,c:=range []*http.Cookie{a,b}{want(js("PUT","/api/v1/me",c,sb.Input{Handle:fmt.Sprintf("sb18_%d_%s",i,strings.ReplaceAll(id,"-","")[:16]),DisplayName:"Native fixture",Classification:"personal"}),200)}
 // Verify attack attempts against the real handler, not an isolated mock.
 want(call("PUT","/api/v1/me",a,[]byte(`{"handle":"sb19_attack","Handle":"override"}`),"application/json",""),400)
 want(call("PUT","/api/v1/me",a,[]byte(`{"subject":"`+bv["subject"].(string)+`","handle":"sb19_attack"}`),"application/json",""),400)
 req:=httptest.NewRequest("PUT",sb.Origin+"/api/v1/me",strings.NewReader("{}"));req.AddCookie(a);req.Header.Set("Origin","https://evil.example");req.Header.Set("Content-Type","application/json");denied:=httptest.NewRecorder();h.ServeHTTP(denied,req);want(denied,401)
 req=httptest.NewRequest("GET",sb.Origin+"/api/v1/me",nil);req.AddCookie(a);req.AddCookie(b);denied=httptest.NewRecorder();h.ServeHTTP(denied,req);want(denied,401)
 if w:=call("GET","/api/v1/profiles/%27%20OR%201%3D1",a,nil,"","");w.Code!=403&&w.Code!=404{t.Fatal("injection accepted",w.Code)}
 transfer:=func(raw []byte,mime,kind,captions string)string{
  vid,_:=newID();upload,_:=newID();path:="/api/v1/visual/uploads/"+upload
  want(js("POST","/api/v1/visual/commands",a,map[string]any{"action":"create","id":vid,"kind":kind,"audience":"private"}),200)
  want(js("POST","/api/v1/visual/commands",a,map[string]any{"action":"upload","id":upload,"visual":vid,"slot":1,"mime":mime,"total":len(raw),"sha256":fmt.Sprintf("%x",sha256.Sum256(raw)),"alt":"Native media fixture","captions":captions}),200)
  n:=min(524288,len(raw));want(call("PUT",path,a,raw[:n],"application/octet-stream","0"),200)
  want(call("PUT",path,a,raw[:n],"application/octet-stream","0"),200)
  bad:=append([]byte(nil),raw[:n]...);bad[0]^=255
  want(call("PUT",path,a,bad,"application/octet-stream","0"),409)
  want(call("PUT",path,a,raw[:1],"application/octet-stream",fmt.Sprint(len(raw)+1)),409)
  want(call("PUT",path,b,raw[:1],"application/octet-stream","0"),404)
  want(js("POST","/api/v1/visual/commands",b,map[string]any{"action":"publish","visual":vid}),404)
  want(call("GET",path,b,nil,"",""),404)
  // Recreate the gateway and actual ShutterBud handler against the same DB.
  g,e=gateway.New(cfg);if e!=nil{t.Fatal(e)};h,e=sb.New(ctx,runtime,g);if e!=nil{t.Fatal(e)}
  recovered:=call("GET",path,a,nil,"","");want(recovered,200)
  var state struct{Received int};if json.Unmarshal(recovered.Body.Bytes(),&state)!=nil||state.Received!=n{t.Fatal("durable upload offset",recovered.Body.String())}
  for off:=n;off<len(raw);{end:=min(off+524288,len(raw));want(call("PUT",path,a,raw[off:end],"application/octet-stream",fmt.Sprint(off)),200);off=end}
  want(call("POST",path+"/finish",a,nil,"",""),200);want(call("POST",path+"/finish",a,nil,"",""),200)
  want(call("GET","/api/v1/visual/items/"+vid+"/media/1",b,nil,"",""),404)
  want(call("GET","/api/v1/visual/items/"+vid+"/media/1",a,nil,"",""),200)
  return vid
 }
 imageData:=image.NewRGBA(image.Rect(0,0,640,480));r:=rand.New(rand.NewSource(18));_,_=r.Read(imageData.Pix)
 for i:=3;i<len(imageData.Pix);i+=4{imageData.Pix[i]=255}
 var photo bytes.Buffer;if e=png.Encode(&photo,imageData);e!=nil{t.Fatal(e)};if photo.Len()<=524288{t.Fatal("fixture needs multiple chunks")}
 // Malformed bytes with a correct digest must still fail decoder validation.
 malicious:=[]byte("<svg onload=alert(1)>not a PNG</svg>")
 mid,_:=newID();mu,_:=newID();mp:="/api/v1/visual/uploads/"+mu
 want(js("POST","/api/v1/visual/commands",a,map[string]any{"action":"create","id":mid,"kind":"exposure","audience":"private"}),200)
 want(js("POST","/api/v1/visual/commands",a,map[string]any{"action":"upload","id":mu,"visual":mid,"slot":1,"mime":"image/png","total":len(malicious),"sha256":fmt.Sprintf("%x",sha256.Sum256(malicious)),"alt":"Invalid fixture","captions":""}),200)
 req=httptest.NewRequest("PUT",sb.Origin+mp,bytes.NewReader(malicious));req.AddCookie(a);req.Header.Set("Origin",sb.Origin);req.Header.Set("Content-Type","application/octet-stream");req.Header.Add("Upload-Offset","0");req.Header.Add("Upload-Offset","1");denied=httptest.NewRecorder();h.ServeHTTP(denied,req);want(denied,400)
 want(call("PUT",mp,a,malicious,"application/octet-stream","0"),200)
 want(call("POST",mp+"/finish",a,nil,"",""),400)
 want(call("GET","/api/v1/visual/items/"+mid+"/media/1",a,nil,"",""),404)
 photoID:=transfer(photo.Bytes(),"image/png","exposure","")
 want(call("GET","/api/v1/visual/items/"+photoID+"/mobile/1",a,nil,"",""),404)
 dir:=t.TempDir();if e=os.Chmod(dir,0700);e!=nil{t.Fatal(e)}
 clip:=filepath.Join(dir,"clip.webm")
 if out,e:=exec.Command("ffmpeg","-v","error","-f","lavfi","-i","testsrc2=size=240x320:rate=15","-t","2","-c:v","libvpx","-an",clip).CombinedOutput();e!=nil{t.Fatal(e,string(out))}
 video,e:=os.ReadFile(clip);if e!=nil{t.Fatal(e)}
 videoID:=transfer(video,"video/webm","reel","WEBVTT\n\n00:00.000 --> 00:01.000\nNative caption")
 mobile:=call("GET","/api/v1/visual/items/"+videoID+"/mobile/1",a,nil,"","");want(mobile,200)
 if mobile.Header().Get("Content-Type")!="video/mp4"||mobile.Body.Len()<12||string(mobile.Body.Bytes()[4:8])!="ftyp"{t.Fatal("invalid native playback rendition")}
 want(call("GET","/api/v1/visual/items/"+videoID+"/mobile/1",b,nil,"",""),404)
 var devices *notify.ShutterBudDevices
 sourceCredential,ownerCredential:=strings.Repeat("S",40),strings.Repeat("O",40)
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){if r.URL.Path=="/devices"{devices.ServeHTTP(w,r);return};r.Host="shutterbud.420integrated.org";h.ServeHTTP(w,r)}));defer server.Close()
 pub,priv,e:=ed25519.GenerateKey(nil);if e!=nil{t.Fatal(e)}
 tokenFile:=filepath.Join(dir,"fcm");if e=os.WriteFile(tokenFile,[]byte(strings.Repeat("T",40)),0600);e!=nil{t.Fatal(e)}
 devices,e=notify.OpenShutterBudDevices(notify.ShutterBudDeviceConfig{Credential:ownerCredential,SourceURL:server.URL+"/api/v1/internal/mobile/push-authority",SourceCredential:sourceCredential,StorePath:filepath.Join(dir,"devices.enc"),StoreKey:bytes.Repeat([]byte{77},32),SigningSeed:priv.Seed(),FCMProject:"shutterbud-test",FCMTokenFile:tokenFile},server.Client());if e!=nil{t.Fatal(e)};defer devices.Close()
 if e=h.ConfigureMobilePushWithClient(sb.MobilePushConfig{URL:server.URL+"/devices",Credential:ownerCredential,SourceCredential:sourceCredential,ReceiptKey:pub},server.Client());e!=nil{t.Fatal(e)}
 install,_:=newID();token:=strings.Repeat("X",64);dev:=map[string]string{"operation":"register","platform":"android","installation":install,"token":token}
 want(js("POST","/api/v1/mobile/push",a,dev),403)
 want(js("PUT","/api/v1/experience/notice-preferences",a,sb.NoticePreferences{InApp:true,Push:true}),200)
 want(js("POST","/api/v1/mobile/push",a,dev),200)
 encrypted,e:=os.ReadFile(filepath.Join(dir,"devices.enc"));if e!=nil||bytes.Contains(encrypted,[]byte(token)){t.Fatal("device token not encrypted")}
 want(js("PUT","/api/v1/experience/notice-preferences",a,sb.NoticePreferences{InApp:true,Push:false}),200)
 want(js("POST","/api/v1/mobile/push",a,dev),403)
 want(call("POST",gateway.APIPath+"auth/logout",a,nil,"",""),200)
 want(call("GET","/api/v1/visual/items/"+videoID+"/mobile/1",a,nil,"",""),401)
 want(js("POST","/api/v1/mobile/push",a,dev),401)
}
