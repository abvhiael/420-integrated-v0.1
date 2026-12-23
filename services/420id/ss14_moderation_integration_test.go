//go:build account420_integration

package account

import(
 "bytes"
 "context"
 "encoding/json"
 "log"
 "net/http"
 "net/http/httptest"
 "net/url"
 "strings"
 "testing"

 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
 ss "github.com/420integrated/420-integrated/services/smoke-signals"
)

func TestSS14ActualSSOModerationHTTP(t *testing.T){
 var logs bytes.Buffer;oldLog:=log.Writer();log.SetOutput(&logs);defer log.SetOutput(oldLog)
 ctx:=context.Background();db:=sessionDB(t);if e:=gateway.Migrate(ctx,db);e!=nil{t.Fatal(e)};if e:=ss.Migrate(ctx,db);e!=nil{t.Fatal(e)}
 store,e:=NewStore(db,[]string{"bong-goggles",ss.AppID});if e!=nil{t.Fatal(e)}
 mail:=&testMailer{};auth,e:=NewAuth(store,mail,testOrigin,testRP);if e!=nil{t.Fatal(e)}
 uid1,_:=newID();uid2,_:=newID();uid3,_:=newID();uid4,_:=newID();emails:=[]string{uid1+"@example.org",uid2+"@example.org",uid3+"@example.org",uid4+"@example.org"};secret:=bytes.Repeat([]byte{42},32)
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


 owner,_:=signIn(emails[0],uid1);reporter,_:=signIn(emails[1],uid2);moderator,ms:=signIn(emails[2],uid3);appealer,as:=signIn(emails[3],uid4)
 if _,e=db.Exec("INSERT INTO smoke_signals.safety_staff(subject,role,expires_at) VALUES($1,'moderator',clock_timestamp()+interval '1 hour'),($2,'appeal',clock_timestamp()+interval '1 hour')",ms,as);e!=nil{t.Fatal(e)}
 idFrom:=func(w *httptest.ResponseRecorder)string{t.Helper();var v map[string]string;if e:=json.Unmarshal(w.Body.Bytes(),&v);e!=nil||v["id"]==""{t.Fatal("missing id",w.Body.String(),e)};return v["id"]}
 id:=idFrom(send("POST","/api/v1/communities",owner,`{"Action":"create","Name":"SS14 safety fixture","Visibility":"public"}`,200))
 get("/api/v1/communities/"+id,nil,200)
 get("/api/v1/safety",nil,401)
 path:="/api/v1/safety"
 command:=func(c *http.Cookie,in ss.SafetyCommand,want int)*httptest.ResponseRecorder{t.Helper();b,_:=json.Marshal(in);return send("POST",path,c,string(b),want)}
 cid:=idFrom(command(reporter,ss.SafetyCommand{Action:"report",Kind:"community",Target:id,Reason:"harassment",Statement:"SS14 private evidence marker"},200))
 get(path+"/evidence/"+cid,reporter,403)
 command(reporter,ss.SafetyCommand{Action:"assign",Case:cid},403)
 command(moderator,ss.SafetyCommand{Action:"assign",Case:cid},200)
 if w:=get(path+"/evidence/"+cid,moderator,200);!strings.Contains(w.Body.String(),"SS14 private evidence marker"){t.Fatal("assigned evidence missing")}
 command(moderator,ss.SafetyCommand{Action:"decide",Case:cid,Decision:"hide",Statement:"fixture ruling"},200)
 w:=call("GET","/api/v1/communities/"+id,nil,"","");if w.Code!=403&&w.Code!=404{t.Fatal("hidden community visible",w.Code,w.Body.String())}
 command(owner,ss.SafetyCommand{Action:"appeal",Case:cid,Statement:"fixture appeal"},200)
 command(moderator,ss.SafetyCommand{Action:"resolve",Case:cid,Decision:"reverse",Statement:"self appeal"},403)
 command(appealer,ss.SafetyCommand{Action:"resolve",Case:cid,Decision:"reverse",Statement:"independent ruling"},200)
 get("/api/v1/communities/"+id,nil,200)
 if w:=get(path,reporter,200);strings.Contains(w.Body.String(),"SS14 private evidence marker")||strings.Contains(w.Body.String(),ms){t.Fatal("private case evidence leaked")}
 if _,e=db.Exec("DELETE FROM smoke_signals.safety_staff WHERE subject=$1",ms);e!=nil{t.Fatal(e)}
 get(path+"/evidence/"+cid,moderator,403)
 get(path+"/metrics",reporter,403)
 if strings.Contains(logs.String(),"SS14 private evidence marker")||strings.Contains(logs.String(),ms)||strings.Contains(logs.String(),cid){t.Fatal("private safety data emitted to operational log")}
}
