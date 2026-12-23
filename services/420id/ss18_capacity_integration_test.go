//go:build account420_integration

package account

import(
 "bytes"
 "context"
 "fmt"
 "sync"
 "time"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "net/url"
 "strings"
 "testing"

 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
 ss "github.com/420integrated/420-integrated/services/smoke-signals"
)

func TestSS18ConcurrentAuthenticatedHTTP(t *testing.T){
 ctx:=context.Background();db:=sessionDB(t);if e:=gateway.Migrate(ctx,db);e!=nil{t.Fatal(e)};if e:=ss.Migrate(ctx,db);e!=nil{t.Fatal(e)}
 store,e:=NewStore(db,[]string{"bong-goggles",ss.AppID});if e!=nil{t.Fatal(e)}
 mail:=&testMailer{};auth,e:=NewAuth(store,mail,testOrigin,testRP);if e!=nil{t.Fatal(e)}
 db.SetMaxOpenConns(24) // shared disposable app + central pools
 uids:=make([]string,8);emails:=make([]string,8);for i:=range uids{uids[i],_=newID();emails[i]=uids[i]+"@example.org"};secret:=bytes.Repeat([]byte{42},32)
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
 cookies:=make([]*http.Cookie,8);for i:=range cookies{cookies[i],_=signIn(emails[i],uids[i])}
 var wg sync.WaitGroup;errs:=make(chan error,8);start:=make(chan struct{});begin:=time.Now()
 for i,cookie:=range cookies{wg.Add(1);go func(i int,cookie *http.Cookie){defer wg.Done();<-start
  for j:=0;j<4;j++{id,e:=newID();if e!=nil{errs<-e;return};body,_:=json.Marshal(ss.SignalCommand{CommandID:id,Action:"create",Audience:"public",Parts:[]string{fmt.Sprintf("SS18 authenticated concurrent %d %d",i,j)}})
   r:=call("POST","/api/v1/signals/commands",cookie,string(body),ss.Origin);var d ss.Signal;if r.Code!=200||json.Unmarshal(r.Body.Bytes(),&d)!=nil{errs<-fmt.Errorf("create status %d",r.Code);return}
   id,e=newID();if e!=nil{errs<-e;return};body,_=json.Marshal(ss.SignalCommand{CommandID:id,Action:"publish",ID:d.ID,Revision:d.Revision})
   r=call("POST","/api/v1/signals/commands",cookie,string(body),ss.Origin);if r.Code!=200{errs<-fmt.Errorf("publish status %d",r.Code);return}
   r=call("GET","/api/v1/signals/commands/"+id,cookie,"","");if r.Code!=200||!strings.Contains(r.Body.String(),d.ID){errs<-fmt.Errorf("receipt status %d",r.Code);return}
   r=call("GET","/api/v1/feed/search?q=SS18%20authenticated&limit=20",cookie,"","");if r.Code!=200{errs<-fmt.Errorf("feed status %d",r.Code);return}
  }
 }(i,cookie)}
 close(start);wg.Wait();close(errs);for e:=range errs{t.Error(e)};if t.Failed(){return}
 if time.Since(begin)>60*time.Second{t.Fatal("authenticated workload deadline",time.Since(begin))}
 var n int;if e=db.QueryRow("SELECT count(*) FROM smoke_signals.publications WHERE state='published' AND parts[1] LIKE 'SS18 authenticated concurrent %'").Scan(&n);e!=nil||n!=32{t.Fatal("committed publication count",n,e)}
 t.Logf("SS18_AUTH users=8 published=32 receipt_reads=32 search_reads=32 duration_ms=%d",time.Since(begin).Milliseconds())
}
