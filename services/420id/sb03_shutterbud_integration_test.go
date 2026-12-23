//go:build account420_integration

package account

import (
 "bytes"
 "context"
 "database/sql"
 "encoding/json"
 "errors"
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
type sb03Transport func(*http.Request)(*http.Response,error)
func(f sb03Transport)RoundTrip(r *http.Request)(*http.Response,error){return f(r)}
func TestSB03ActualCanonicalAccountLifecycle(t *testing.T){
 ctx:=context.Background();centralDB:=sessionDB(t)
 admin,e:=sql.Open("postgres",os.Getenv("SB03_OPERATOR_DSN"));if e!=nil{t.Fatal(e)};defer admin.Close()
 runtime,e:=sql.Open("postgres",os.Getenv("SB03_RUNTIME_DSN"));if e!=nil{t.Fatal(e)};defer runtime.Close()
 if sb.Migrate(ctx,centralDB)==nil{t.Fatal("central database accepted as app DB")}
 if e=sb.Migrate(ctx,admin);e!=nil{t.Fatal(e)}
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
 client:=&http.Client{Transport:sb03Transport(func(r *http.Request)(*http.Response,error){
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
 status:=func(c *http.Cookie)map[string]any{t.Helper();r:=call("GET",gateway.APIPath+"auth/session",c,"");want(r,200);var v map[string]any;if json.Unmarshal(r.Body.Bytes(),&v)!=nil{t.Fatal("invalid status")};return v}
 a:=signIn(source,true);b:=signIn(source2,false)
 va,vb:=status(a),status(b)
 if va["authenticated"]!=true||va["app"]!=sb.AppID||va["financialAuthority"]!=false||va["walletLinked"]!=false||va["subject"]==source.Session.Subject.ID||va["subject"]==vb["subject"]{t.Fatal("scope/wallet-free projection",va,vb)}
 if _,ok:=vb["walletLinked"];ok{t.Fatal("wallet consent leak")}
 subject:=va["subject"].(string)
 // Central constraints are rerunnable with consented ShutterBud sessions already present.
 if e=Migrate(ctx,centralDB);e!=nil{t.Fatal("migration not replay-safe",e)}
 otherClient,_:=central.sso.CheckClient("doobtube",encodeBytes(otherSecret))
 otherReq,_:=ssoUnitRequest(t,otherClient)
 if _,e=central.sso.AuthorizeWithWalletStatus(ctx,source.Token,otherReq,true,true,mustRandom(t));e==nil{t.Fatal("unapproved wallet disclosure")}
 key:=walletTestKey(t);binding:=mustRandom(t);ch,e:=central.wallet.Begin(ctx,source.Token,key.Address(),"eoa",true,binding);if e!=nil{t.Fatal(e)}
 if _,e=central.wallet.Complete(ctx,source.Token,ch.ChallengeID,walletTestSign(t,key,ch.Message+"modified"),binding);e==nil{t.Fatal("forged wallet signature")}
 if status(a)["walletLinked"]!=false{t.Fatal("unverified association")}
 if _,e=central.wallet.Complete(ctx,source.Token,ch.ChallengeID,walletTestSign(t,key,ch.Message),binding);e!=nil{t.Fatal(e)}
 if v:=status(a);v["walletLinked"]!=true||v["financialAuthority"]!=false{t.Fatal("wallet status incorrect",v)}
 if _,ok:=status(b)["walletLinked"];ok{t.Fatal("wallet status crossed accounts")}
 if e=central.wallet.Unlink(ctx,source.Token);e!=nil{t.Fatal(e)};if status(a)["walletLinked"]!=false{t.Fatal("unlink stale")}
 profileHandle:="sb_"+strings.ReplaceAll(id,"-","")[:20]
 makeProfile:=func(h,kind string,public,discover bool)string{v,_:=json.Marshal(sb.Input{Handle:h,DisplayName:"ShutterBud Test",Bio:"Private example",Classification:kind,Public:public,Discoverable:discover});return string(v)}
 want(call("GET","/api/v1/me",nil,""),401)
 if r:=call("GET","/api/v1/me",a,"");r.Code!=200||!strings.Contains(r.Body.String(),"\"profile\":null"){t.Fatal("first account",r.Body.String())}
 want(call("PUT","/api/v1/me",nil,makeProfile(profileHandle,"personal",false,false)),401)
 want(call("PUT","/api/v1/me",a,makeProfile(profileHandle,"personal",false,true)),400)
 want(call("PUT","/api/v1/me",a,makeProfile(profileHandle,"admin",false,false)),400)
 want(call("PUT","/api/v1/me",a,makeProfile(profileHandle,"personal",false,false)),200)
 want(call("GET","/api/v1/profiles/"+profileHandle,b,""),404)
 want(call("PUT","/api/v1/me",b,makeProfile(profileHandle,"business",true,true)),409)
 want(call("PUT","/api/v1/me",b,`{"subject":"`+subject+`","handle":"foreign","displayName":"Forged","classification":"personal"}`),400)
 req:=httptest.NewRequest("PUT",sb.Origin+"/api/v1/me",strings.NewReader(makeProfile(profileHandle,"creator",true,true)));req.AddCookie(a);req.Header.Set("Origin","https://doobtube.420integrated.org");req.Header.Set("Content-Type","application/json");w:=httptest.NewRecorder();h.ServeHTTP(w,req);want(w,401)
 forged:=&http.Cookie{Name:gateway.CookieSession,Value:encodeBytes(mustRandom(t))};want(call("GET","/api/v1/me",forged,""),401)
 req=httptest.NewRequest("GET",sb.Origin+"/api/v1/me",nil);req.AddCookie(a);req.AddCookie(a);w=httptest.NewRecorder();h.ServeHTTP(w,req);want(w,401)
 offline.Store(true);want(call("GET","/api/v1/me",a,""),503);offline.Store(false)
 for _,kind:=range []string{"creator","business","personal"}{r:=call("PUT","/api/v1/me",a,makeProfile(profileHandle,kind,true,true));want(r,200);if !strings.Contains(r.Body.String(),"\"classification\":\""+kind+"\""){t.Fatal("classification missing")}}
 r:=call("GET","/api/v1/profiles/"+profileHandle,b,"");want(r,200);if strings.Contains(r.Body.String(),subject)||strings.Contains(r.Body.String(),"discoverable"){t.Fatal("private projection")}
 want(call("GET","/api/v1/profiles/"+profileHandle,nil,""),401)
 want(call("POST","/api/v1/me/lifecycle",a,`{"action":"deactivate"}`),200)
 want(call("GET","/api/v1/profiles/"+profileHandle,b,""),404)
 want(call("PUT","/api/v1/me",a,makeProfile(profileHandle,"personal",true,true)),403)
 want(call("POST","/api/v1/me/lifecycle",a,`{"action":"reactivate"}`),200)
 want(call("GET","/api/v1/profiles/"+profileHandle,b,""),404)
 // Local expiry and canonical child revocation are independent.
 expired:=signIn(source,false)
 // Use the canonical cookie digest, without needing an extension.
 d,e:=tokenDigest(expired.Value);if e!=nil{t.Fatal(e)}
 if _,e=admin.Exec("UPDATE app420_sso.sessions SET expires_at=clock_timestamp()-interval '1 second' WHERE cookie_digest=$1",d);e!=nil{t.Fatal(e)}
 want(call("GET","/api/v1/me",expired,""),401)
 revoked:=signIn(source,false)
 // Sign-out revokes this application session only.
 want(call("POST",gateway.APIPath+"auth/logout",revoked,""),200)
 want(call("GET","/api/v1/me",revoked,""),401)
 want(call("GET","/api/v1/me",a,""),200)
 // Actual central recovery with a replacement passkey invalidates all previous child sessions.
 recoveryProof:=freshEmail(t,auth,mail,email).Proof;bind:=mustRandom(t)
 opts,e:=central.sessions.BeginRecovery(ctx,recoveryProof,bind);if e!=nil{t.Fatal(e)}
 replacementKey,replacementCred:=testKey(t),mustRandom(t)
 if e=central.sessions.FinishRecovery(ctx,opts.ChallengeID,bind,registration(t,replacementKey,decode(opts.Challenge),replacementCred,0x4d));e!=nil{t.Fatal(e)}
 want(call("GET","/api/v1/me",a,""),401)
 want(call("GET","/api/v1/me",b,""),200)
 login,e=auth.BeginPasskeyLogin(ctx);if e!=nil{t.Fatal(e)}
 proof,e=auth.FinishPasskeyLogin(ctx,login.ChallengeID,assertion(t,replacementKey,decode(login.Challenge),replacementCred,handle,0x0d,1,testOrigin,testRP));if e!=nil{t.Fatal(e)}
 recoveredSource:=mustIssueSession(t,central.sessions,proof)
 recovered:=signIn(recoveredSource,false)
 if status(recovered)["subject"]!=subject{t.Fatal("recovery changed scoped subject")}
 want(call("GET","/api/v1/me",recovered,""),200)
 want(call("POST","/api/v1/me/lifecycle",recovered,`{"action":"delete"}`),200)
 want(call("PUT","/api/v1/me",recovered,makeProfile(profileHandle,"personal",true,true)),403)
 want(call("GET","/api/v1/me",recovered,""),403)
 want(call("POST",gateway.APIPath+"auth/logout",recovered,""),200)
 if e=central.sessions.Logout(ctx,recoveredSource.Token);e!=nil{t.Fatal(e)}
 want(call("GET","/api/v1/me",recovered,""),401)
 if _,e=centralDB.Exec("UPDATE account420.sessions SET issued_at=clock_timestamp()-interval '2 hours', idle_until=clock_timestamp()-interval '1 second' WHERE id=$1",source2.Session.ID);e!=nil{t.Fatal(e)}
 want(call("GET","/api/v1/me",b,""),401)
}
