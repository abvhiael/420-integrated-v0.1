//go:build account420_integration

package account

import(
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "image"
 "image/png"
 "context"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "net/url"
 "strings"
 "testing"

 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
 ss "github.com/420integrated/420-integrated/services/smoke-signals"
)

func TestSS07ActualRichHTTP(t *testing.T){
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


 _=subjectA;_=subjectB
 cid,_:=newID();raw,_:=json.Marshal(ss.SignalCommand{CommandID:cid,Action:"create",Audience:"public",Parts:[]string{"rich #test"}})
 var s ss.Signal;if e=json.Unmarshal(send("POST","/api/v1/signals/commands",a,string(raw),200).Body.Bytes(),&s);e!=nil{t.Fatal(e)}
 richPath:="/api/v1/rich/"+s.ID
 get(richPath,nil,404);get(richPath,b,404)
 body,_:=json.Marshal(ss.RichInput{Revision:s.Revision,Title:"Fixture",Article:"Long-form content",Warning:"Sensitive",PollOptions:[]string{"Yes","No"},PollSeconds:3600})
 send("PUT",richPath,b,string(body),403);send("PUT",richPath,a,string(body),200)
 var pngBytes bytes.Buffer;if e=png.Encode(&pngBytes,image.NewNRGBA(image.Rect(0,0,20,20)));e!=nil{t.Fatal(e)}
 hash:=sha256.Sum256(pngBytes.Bytes());uid,_:=newID()
 upload:=ss.UploadInput{ID:uid,MIME:"image/png",Size:pngBytes.Len(),SHA256:hex.EncodeToString(hash[:]),Alt:"Image fixture"}
 data,_:=json.Marshal(upload);send("POST",richPath+"/uploads",a,string(data),200)
 mediaPath:="/api/v1/rich/uploads/"+uid
 r:=httptest.NewRequest("PUT",ss.Origin+mediaPath+"/chunk?offset=0",bytes.NewReader(pngBytes.Bytes()));r.Header.Set("Origin",ss.Origin);r.Header.Set("Content-Type","application/octet-stream");r.AddCookie(a)
 w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=200{t.Fatal("chunk",w.Code,w.Body.String())}
 send("POST",mediaPath+"/finish",a,"",200)
 get(mediaPath+"/content",nil,404);get(mediaPath+"/thumbnail",b,404)
 if r:=get(mediaPath+"/content",a,200);r.Header().Get("Content-Type")!="image/png"||r.Header().Get("Cache-Control")!="no-store"{t.Fatal("media response")}
 if e=json.Unmarshal(get("/api/v1/signals/"+s.ID,a,200).Body.Bytes(),&s);e!=nil{t.Fatal(e)}
 cid,_=newID();raw,_=json.Marshal(ss.SignalCommand{CommandID:cid,Action:"publish",ID:s.ID,Revision:s.Revision});send("POST","/api/v1/signals/commands",a,string(raw),200)
 get(mediaPath+"/content",nil,200);get(mediaPath+"/thumbnail",nil,200)
 send("POST",richPath+"/vote",nil,`{"choice":0}`,401);send("POST",richPath+"/vote",b,`{"choice":0}`,200);send("POST",richPath+"/vote",b,`{"choice":0}`,409)
 if e=json.Unmarshal(get("/api/v1/signals/"+s.ID,a,200).Body.Bytes(),&s);e!=nil{t.Fatal(e)}
 cid,_=newID();raw,_=json.Marshal(ss.SignalCommand{CommandID:cid,Action:"edit",ID:s.ID,Revision:s.Revision,Parts:[]string{"rich #test"},Audience:"private"});send("POST","/api/v1/signals/commands",a,string(raw),200)
 get(mediaPath+"/content",b,404);get(richPath,nil,404)
 if e=json.Unmarshal(get("/api/v1/signals/"+s.ID,a,200).Body.Bytes(),&s);e!=nil{t.Fatal(e)}
 cid,_=newID();raw,_=json.Marshal(ss.SignalCommand{CommandID:cid,Action:"delete",ID:s.ID,Revision:s.Revision});send("POST","/api/v1/signals/commands",a,string(raw),200)
 get(mediaPath+"/content",a,404);get(richPath,a,404)
}
