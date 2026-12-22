//go:build account420_integration

package account

import(
 "bytes"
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

func TestSS05ActualSocialHTTP(t *testing.T){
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
 social:=func(cookie *http.Cookie,action,handle,id string,want int)string{t.Helper();cid,_:=newID();body,_:=json.Marshal(ss.SocialCommand{CommandID:cid,Action:action,Handle:handle,SignalID:id});send("POST","/api/v1/social/commands",cookie,string(body),want);return string(body)}
 body,_:=json.Marshal(ss.Input{Handle:ha,DisplayName:ha,Public:false});send("PUT","/api/v1/me",a,string(body),200)
 get("/api/v1/profiles/"+ha,b,404);get("/api/v1/social/member/"+ha,nil,404);get("/api/v1/social/member/"+ha,b,200)
 social(nil,"follow",ha,"",401);request:=social(b,"follow",ha,"",200)
 get("/api/v1/profiles/"+ha,b,404)
 if !strings.Contains(get("/api/v1/social/me/requests",a,200).Body.String(),hb){t.Fatal("request list")}
 get("/api/v1/social/me/requests",nil,401)
 social(a,"accept",hb,"",200);get("/api/v1/profiles/"+ha,b,200)
 if !strings.Contains(get("/api/v1/social/me/following",b,200).Body.String(),ha){t.Fatal("accepted following")}
 cid,_:=newID();draft,_:=json.Marshal(ss.SignalCommand{CommandID:cid,Action:"create",Audience:"public",Parts:[]string{"private profile publishing"}})
 var s ss.Signal;if e=json.Unmarshal(send("POST","/api/v1/signals/commands",a,string(draft),200).Body.Bytes(),&s);e!=nil{t.Fatal(e)}
 cid,_=newID();publish,_:=json.Marshal(ss.SignalCommand{CommandID:cid,Action:"publish",ID:s.ID,Revision:s.Revision});send("POST","/api/v1/signals/commands",a,string(publish),200)
 get("/api/v1/signals/"+s.ID,b,200);get("/api/v1/signals/"+s.ID,nil,404)
 social(b,"like","",s.ID,200);social(b,"like","",s.ID,200);social(b,"bookmark","",s.ID,200);social(b,"repost","",s.ID,200)
 counts:=get("/api/v1/social/engagement/"+s.ID,b,200).Body.String();if !strings.Contains(counts,`"likes":1`)||!strings.Contains(counts,`"reposts":1`){t.Fatal("counts",counts)}
 if strings.Contains(counts,subjectA)||strings.Contains(counts,subjectB){t.Fatal("subject disclosure")}
 get("/api/v1/social/me/bookmarks",nil,401)
 if strings.Contains(get("/api/v1/social/me/bookmarks",a,200).Body.String(),s.ID){t.Fatal("bookmark leaked")}
 if !strings.Contains(get("/api/v1/social/me/bookmarks",b,200).Body.String(),s.ID){t.Fatal("bookmark missing")}
 social(b,"pin","",s.ID,403);social(a,"pin","",s.ID,200)
 cid,_=newID();for _,field:=range []string{`,"likes":100`,`,"actor":"`+subjectA+`"`,`,"Action":"unlike"`}{send("POST","/api/v1/social/commands",b,`{"commandId":"`+cid+`","action":"like","signalId":"`+s.ID+`"`+field+"}",400)}
 if r:=call("POST","/api/v1/social/commands",b,request,"https://evil.example.org");r.Code!=401{t.Fatal("cross-origin social command",r.Code)}
 social(a,"block",hb,"",200);get("/api/v1/profiles/"+ha,b,404);get("/api/v1/social/member/"+ha,b,404);get("/api/v1/social/engagement/"+s.ID,b,404);get("/api/v1/signals/"+s.ID,b,404)
 social(b,"follow",ha,"",403);social(a,"unblock",hb,"",200);get("/api/v1/signals/"+s.ID,b,404)
 send("POST","/api/v1/social/commands",b,request,409)
 send("POST",gateway.APIPath+"auth/logout",b,"",200);get("/api/v1/social/me/bookmarks",b,401)
}
