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

func TestSS04ActualPublishingHTTP(t *testing.T){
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
 cmdID,_:=newID()
 cmd:=ss.SignalCommand{CommandID:cmdID,Action:"create",Audience:"public",Parts:[]string{"Smoke #日本語 @friend_1 🌿 https://example.org","thread part"}}
 body,_:=json.Marshal(cmd)
 send("POST","/api/v1/signals/commands",nil,string(body),401)
 if r:=call("POST","/api/v1/signals/commands",a,string(body),"https://evil.example.org");r.Code!=401{t.Fatal("cross-origin mutation accepted",r.Code)}
 for _,extra:=range []string{`,"subject":"`+subjectB+`"`,`,"likes":100`,`,"reward":420`,`,"createdAt":"2000-01-01T00:00:00Z"`,`,"Audience":"private"`}{send("POST","/api/v1/signals/commands",a,strings.TrimSuffix(string(body),"}")+extra+"}",400)}
 first:=send("POST","/api/v1/signals/commands",a,string(body),200);var draft ss.Signal
 if e=json.Unmarshal(first.Body.Bytes(),&draft);e!=nil||draft.State!="draft"||!draft.Mine||len(draft.Parts)!=2{t.Fatal("draft",e,first.Body.String())}
 id:=draft.ID;urlPath:="/api/v1/signals/"+id
 send("POST","/api/v1/signals/commands",a,string(body),409)
 get(urlPath,nil,404);get(urlPath,b,404);get(urlPath,a,200)
 get("/api/v1/me/signals",a,200);get("/api/v1/me/signals",nil,401)
 command:=func(c *http.Cookie,action string,revision int64,parts []string,audience string,want int)ss.Signal{
  t.Helper();uuid,_:=newID();j,_:=json.Marshal(ss.SignalCommand{CommandID:uuid,Action:action,ID:id,Revision:revision,Parts:parts,Audience:audience})
  r:=send("POST","/api/v1/signals/commands",c,string(j),want);var out ss.Signal;if want==200{if e=json.Unmarshal(r.Body.Bytes(),&out);e!=nil{t.Fatal(e)}};return out
 }
 command(b,"publish",draft.Revision,nil,"",403)
 pub:=command(a,"publish",draft.Revision,nil,"",200)
 if pub.PublishedAt==nil||pub.ID!=draft.ID||pub.Parts[1].ID!=draft.Parts[1].ID{t.Fatal("publication invariants")}
 raw:=get(urlPath,nil,200).Body.String()
 if strings.Contains(raw,subjectA)||strings.Contains(raw,subjectB)||strings.Contains(raw,"reward")||strings.Contains(raw,"likes"){t.Fatal("public projection includes private authority")}
 command(a,"edit",draft.Revision,cmd.Parts,"public",409)
 restricted:=command(a,"edit",pub.Revision,cmd.Parts,"followers",200)
 get(urlPath,nil,404);get(urlPath,b,404)
 // Only the trusted operator fixture seeds an accepted relationship; no
 // client follower authority is introduced by the publishing API.
 if _,e=db.Exec("INSERT INTO smoke_signals.accepted_followers(author,follower) VALUES($1,$2)",subjectA,subjectB);e!=nil{t.Fatal(e)}
 get(urlPath,b,200)
 rid,_:=newID();replyBody,_:=json.Marshal(ss.SignalCommand{CommandID:rid,Action:"create",Audience:"public",ParentID:id,ParentPart:2,Parts:[]string{"reply"}})
 replyResult:=send("POST","/api/v1/signals/commands",b,string(replyBody),200);var replyDraft ss.Signal
 if e=json.Unmarshal(replyResult.Body.Bytes(),&replyDraft);e!=nil{t.Fatal(e)}
 rid,_=newID();j,_:=json.Marshal(ss.SignalCommand{CommandID:rid,Action:"publish",ID:replyDraft.ID,Revision:replyDraft.Revision});send("POST","/api/v1/signals/commands",b,string(j),200)
 get("/api/v1/signals/"+replyDraft.ID,nil,404);get(urlPath+"/replies",b,200);get(urlPath+"/replies",nil,404)
 get(urlPath+"/history",a,200);get(urlPath+"/history",b,404);get(urlPath+"/history",nil,401)
 get(urlPath+"?limit=5",a,400);get("/api/v1/signals?limit=2&limit=3",nil,400)
 if _,e=db.Exec("DELETE FROM smoke_signals.accepted_followers WHERE author=$1 AND follower=$2",subjectA,subjectB);e!=nil{t.Fatal(e)}
 get(urlPath,b,404);get(urlPath+"/replies",b,404)
 // Account deletion invokes the real SS-03 profile route and atomically
 // scrubs both publication bodies and prior edit versions.
 send("POST","/api/v1/me/lifecycle",a,`{"action":"delete"}`,200)
 get(urlPath,a,404);get(urlPath,nil,404);get(urlPath+"/history",a,404)
 command(a,"edit",restricted.Revision,cmd.Parts,"public",403)
 var remaining int;if e=db.QueryRow("SELECT count(*) FROM smoke_signals.publication_versions WHERE publication_id=$1 AND parts IS NOT NULL",id).Scan(&remaining);e!=nil||remaining!=0{t.Fatal("profile deletion failed to scrub versions",e,remaining)}
 send("POST",gateway.APIPath+"auth/logout",b,"",200)
 get("/api/v1/me/signals",b,401)
}
