//go:build account420_integration
package account

import (
 "bytes"
 "context"
 "net/http"
 "net/http/httptest"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
 "time"

 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
 ss "github.com/420integrated/420-integrated/services/smoke-signals"
)

// The only substituted dependency is delivery of the verification code into a
// private temporary mailbox file. Real WebAuthn, SSO HTTP endpoints, gateway,
// profile persistence and allowlisted browser assets are exercised.
type ss07BrowserMailer struct{ file string }
func (m ss07BrowserMailer) SendVerification(_ context.Context,_,secret string)error{
 return os.WriteFile(m.file,[]byte(secret),0600)
}
func TestSS07ChromiumRich(t *testing.T){
 ctx:=context.Background();db:=sessionDB(t)
 if e:=gateway.Migrate(ctx,db);e!=nil{t.Fatal(e)}
 if e:=ss.Migrate(ctx,db);e!=nil{t.Fatal(e)}
 root,e:=filepath.Abs("../../");if e!=nil{t.Fatal(e)}
 dist:=os.Getenv("SS07_BROWSER_DIST");evidence:=os.Getenv("SS07_BROWSER_EVIDENCE")
 if dist==""||evidence==""{t.Fatal("qualified publication and evidence paths required")}
 mailbox:=filepath.Join(t.TempDir(),"verification-code")
 uid,e:=newID();if e!=nil{t.Fatal(e)};email:=uid+"@example.org";uid2,e:=newID();if e!=nil{t.Fatal(e)};email2:=uid2+"@example.org"
 store,e:=NewStore(db,[]string{"420id",ss.AppID});if e!=nil{t.Fatal(e)}
 auth,e:=NewAuth(store,ss07BrowserMailer{mailbox},"https://auth.420integrated.org","auth.420integrated.org");if e!=nil{t.Fatal(e)}
 secret:=bytes.Repeat([]byte{42},32)
 central,e:=NewAcceptanceHandler(auth,AcceptanceConfig{Emails:[]string{email,email2},RateKey:mustRandom(t),SessionApp:"420id",ProfileMode:true,WalletMode:true,WalletChainID:420,SSOClients:[]SSOClient{{App:ss.AppID,Name:"SmokeSignals",RedirectURI:ss.Origin+gateway.APIPath+"auth/callback",Secret:encodeBytes(secret)}}});if e!=nil{t.Fatal(e)}
 client:=&http.Client{Transport:ssTransport(func(r *http.Request)(*http.Response,error){
  q:=httptest.NewRequest(r.Method,r.URL.String(),r.Body);q.Header=r.Header.Clone();q.RemoteAddr="127.0.0.23:12345";w:=httptest.NewRecorder();central.ServeHTTP(w,q);return w.Result(),nil
 })}
 g,e:=gateway.New(gateway.Config{AppID:ss.AppID,DB:db,ClientSecret:secret,SessionKey:bytes.Repeat([]byte{31},32),TrustedTLSProxy:true,Client:client});if e!=nil{t.Fatal(e)}
 h,e:=ss.New(db,g);if e!=nil{t.Fatal(e)}
 fs:=http.FileServer(http.Dir(dist))
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Host=="auth.420integrated.org"{central.ServeHTTP(w,r);return}
  if r.Host!="smokesignals.420integrated.org"{http.Error(w,"bad host",403);return}
  if strings.HasPrefix(r.URL.Path,"/api/")||strings.HasPrefix(r.URL.Path,gateway.APIPath){h.ServeHTTP(w,r);return}
  w.Header().Set("Content-Security-Policy","default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; media-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
  w.Header().Set("Referrer-Policy","no-referrer");w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff")
  fs.ServeHTTP(w,r)
 }));defer server.Close()
 childCtx,cancel:=context.WithTimeout(ctx,3*time.Minute);defer cancel()
 cmd:=exec.CommandContext(childCtx,"python","-u",filepath.Join(root,"smoke-signals/qualification/qualify_ss07.py"))
 cmd.Env=append(os.Environ(),"SS07_BROWSER_ENDPOINT="+strings.TrimPrefix(server.URL,"https://"),"SS07_BROWSER_EMAIL="+email,"SS07_BROWSER_EMAIL2="+email2,"SS07_BROWSER_HANDLE2=ss_"+strings.ReplaceAll(uid2,"-","")[:20],"SS07_BROWSER_MAILBOX="+mailbox,"SS07_BROWSER_HANDLE=ss_"+strings.ReplaceAll(uid,"-","")[:20])
 cmd.Stdout=os.Stdout;cmd.Stderr=os.Stderr
 if e=cmd.Run();e!=nil{t.Fatal("Chromium rich qualification failed",e)}
}
