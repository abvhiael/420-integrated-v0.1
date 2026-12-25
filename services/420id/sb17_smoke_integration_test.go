//go:build account420_integration

package account

import (
 "bytes"
 "context"
 "crypto/x509"
 "database/sql"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "net/url"
 "os"
 "os/exec"
 "strings"
 "testing"

 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
 sb "github.com/420integrated/420-integrated/services/shutterbud"
 ss "github.com/420integrated/420-integrated/services/smoke-signals"
)

// The actual two applications use separate runtime databases, scoped clients,
// the same real 420ID authority, and independently configured TLS projections.
func sb17ReciprocalSmoke(t *testing.T,ctx context.Context,central *AcceptanceHandler,auth *Auth,mail *testMailer,client *http.Client,secret []byte,shutter *sb.Handler,owner,foreign *http.Cookie,subject,post,email,uid string){
 t.Helper()
 admin,e:=sql.Open("postgres",os.Getenv("SB17_SS_OPERATOR_DSN"));if e!=nil{t.Fatal(e)};defer admin.Close()
 runtime,e:=sql.Open("postgres",os.Getenv("SB17_SS_RUNTIME_DSN"));if e!=nil{t.Fatal(e)};defer runtime.Close()
 if e=gateway.Migrate(ctx,admin);e!=nil{t.Fatal(e)};if e=ss.Migrate(ctx,admin);e!=nil{t.Fatal(e)}
 cmd:=exec.CommandContext(ctx,"psql",os.Getenv("SB17_SS_OPERATOR_DSN"),"-v","runtime_role=smoke_signals_runtime","-f","../../smoke-signals/qualification/runtime_grants.sql")
 if out,e:=cmd.CombinedOutput();e!=nil{t.Fatalf("SmokeSignals runtime grants: %v %s",e,out)}
 if e=ss.Ready(ctx,runtime);e!=nil{t.Fatal(e)}
 g,e:=gateway.New(gateway.Config{AppID:ss.AppID,DB:runtime,ClientSecret:secret,SessionKey:bytes.Repeat([]byte{33},32),TrustedTLSProxy:true,Client:client});if e!=nil{t.Fatal(e)}
 smoke,e:=ss.New(runtime,g);if e!=nil{t.Fatal(e)}
 sbKey,ssKey:=strings.Repeat("s",43),strings.Repeat("r",43)
 if e=smoke.ConfigureShutterBudShare(ctx,ssKey);e!=nil{t.Fatal(e)}
 smokeServer:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){r.Host=strings.TrimPrefix(ss.Origin,"https://");smoke.ServeHTTP(w,r)}));defer smokeServer.Close()
 shutterServer:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){r.Host=strings.TrimPrefix(sb.Origin,"https://");shutter.ServeHTTP(w,r)}));defer shutterServer.Close()
 roots:=x509.NewCertPool();roots.AddCert(smokeServer.Certificate());roots.AddCert(shutterServer.Certificate())
 if e=shutter.ConfigureEcosystemSharesWithRoots(sb.EcosystemShareConfig{SmokeCredential:sbKey,Sources:map[string]sb.EcosystemSource{"smoke-signals":{Origin:ss.Origin,Endpoint:smokeServer.URL+"/api/v1/internal/ecosystem/share",Credential:ssKey}}},roots);e!=nil{t.Fatal(e)}
 if e=smoke.ConfigureCommunitySourcesWithRoots(map[string]ss.CommunitySource{"shutterbud":{Origin:sb.Origin,Endpoint:shutterServer.URL+"/api/v1/internal/ecosystem/share",Credential:sbKey}},roots);e!=nil{t.Fatal(e)}
 call:=func(h http.Handler,origin,method,path string,cookie *http.Cookie,body any,want int)*httptest.ResponseRecorder{
  t.Helper();var raw []byte;if body!=nil{raw,_=json.Marshal(body)}
  r:=httptest.NewRequest(method,origin+path,bytes.NewReader(raw));r.RemoteAddr="198.51.100.101:12345";if cookie!=nil{r.AddCookie(cookie)}
  if method!="GET"{r.Header.Set("Origin",origin);r.Header.Set("Content-Type","application/json")}
  w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=want{t.Fatalf("%s %s %s: %d want %d: %s",origin,method,path,w.Code,want,w.Body.String())};return w
 }
 sc:=func(method,path string,c *http.Cookie,body any,want int)*httptest.ResponseRecorder{return call(smoke,ss.Origin,method,path,c,body,want)}
 bc:=func(method,path string,c *http.Cookie,body any,want int)*httptest.ResponseRecorder{return call(shutter,sb.Origin,method,path,c,body,want)}
 id:=func()string{v,e:=newID();if e!=nil{t.Fatal(e)};return v}
 source:=mustIssueSession(t,central.sessions,freshEmail(t,auth,mail,email).Proof)
 start:=sc("GET",gateway.APIPath+"auth/start",nil,nil,303)
 u,e:=url.Parse(start.Header().Get("Location"));if e!=nil{t.Fatal(e)};q:=u.Query()
 transfer,e:=central.sso.AuthorizeWithWalletStatus(ctx,source.Token,SSORequest{App:q.Get("app"),RedirectURI:q.Get("redirect_uri"),State:q.Get("state"),CodeChallenge:q.Get("code_challenge")},true,false,mustRandom(t));if e!=nil{t.Fatal(e)}
 callback,e:=url.Parse(transfer.RedirectURI);if e!=nil{t.Fatal(e)}
 var flow *http.Cookie;for _,c:=range start.Result().Cookies(){if c.Name==gateway.CookieFlow{flow=c}};if flow==nil{t.Fatal("missing SmokeSignals flow")}
 finish:=sc("GET",callback.RequestURI(),flow,nil,303)
 var cookie *http.Cookie;for _,c:=range finish.Result().Cookies(){if c.Name==gateway.CookieSession{cookie=c}};if cookie==nil{t.Fatal("missing SmokeSignals session")}
 var sess struct{Subject string;Authenticated bool};if e=json.Unmarshal(sc("GET",gateway.APIPath+"auth/session",cookie,nil,200).Body.Bytes(),&sess);e!=nil||!sess.Authenticated||sess.Subject==""||sess.Subject==subject{t.Fatal("application identity separation",e)}
 sc("PUT","/api/v1/me",cookie,ss.Input{Handle:"ss_"+strings.ReplaceAll(uid,"-","")[:20],DisplayName:"SB17 reciprocal",Public:true},200)
 grantPath:="/api/v1/shutterbud-share-grants"
 var signal ss.Signal
 if e=json.Unmarshal(sc("POST","/api/v1/signals/commands",cookie,ss.SignalCommand{CommandID:id(),Action:"create",Audience:"public",Parts:[]string{"SB17 reciprocal signal"}},200).Body.Bytes(),&signal);e!=nil{t.Fatal(e)}
 sc("POST",grantPath,cookie,map[string]any{"Action":"export","ID":id(),"Publication":signal.ID,"Consent":true},403)
 sc("POST","/api/v1/signals/commands",cookie,ss.SignalCommand{CommandID:id(),Action:"publish",ID:signal.ID,Revision:signal.Revision},200)
 sg:=id()
 sc("POST",grantPath,cookie,map[string]any{"Action":"export","ID":sg,"Publication":signal.ID,"Consent":false},400)
 sc("POST",grantPath,cookie,map[string]any{"Action":"export","ID":sg,"Publication":signal.ID,"Consent":true},200)
 imports:="/api/v1/ecosystem/shares"
 ref:=id();bc("POST",imports,owner,map[string]any{"Action":"import","ID":ref,"App":"smoke-signals","Source":sg,"Post":post,"Consent":true},200)
 refPath:="/api/v1/ecosystem/reference/"+ref
 if w:=bc("GET",refPath,owner,nil,200);!strings.Contains(w.Body.String(),"SB17 reciprocal signal")||strings.Contains(w.Body.String(),sess.Subject){t.Fatal("unsafe SmokeSignals preview",w.Body.String())}
 bc("GET",refPath,foreign,nil,404)
 sc("POST",grantPath,cookie,map[string]any{"Action":"revoke","ID":sg},200)
 bc("GET",refPath,owner,nil,503)
 bg:=id();bc("POST",imports,owner,map[string]any{"Action":"export","ID":bg,"App":"smoke-signals","Post":post,"Consent":true},200)
 var community map[string]string
 if e=json.Unmarshal(sc("POST","/api/v1/communities",cookie,ss.CommunityCommand{Action:"create",Name:"SB17 reciprocal community",Visibility:"public"},200).Body.Bytes(),&community);e!=nil||community["id"]==""{t.Fatal("community",e)}
 sc("POST","/api/v1/communities",cookie,ss.CommunityCommand{Action:"share",Community:community["id"],App:"shutterbud",Source:bg},200)
 feed:="/api/v1/communities/"+community["id"]
 if w:=sc("GET",feed,nil,nil,200);!strings.Contains(w.Body.String(),"SB17 reciprocal photograph")||strings.Contains(w.Body.String(),subject){t.Fatal("unsafe ShutterBud preview",w.Body.String())}
 var count int;if e=runtime.QueryRowContext(ctx,"SELECT count(*) FROM smoke_signals.reward_requests WHERE subject=$1",sess.Subject).Scan(&count);e!=nil||count!=0{t.Fatal("reference created reward",count,e)}
 bc("POST",imports,owner,map[string]any{"Action":"revoke-export","ID":bg},200)
 if w:=sc("GET",feed,nil,nil,200);strings.Contains(w.Body.String(),"SB17 reciprocal photograph"){t.Fatal("revoked reference survived",w.Body.String())}
 sc("POST","/api/v1/communities",cookie,ss.CommunityCommand{Action:"share",Community:community["id"],App:"shutterbud",Source:bg},403)
 t.Log("actual ShutterBud <-> SmokeSignals owner grants, TLS, separate identity/runtime, revocation and no reward PASS")
}
