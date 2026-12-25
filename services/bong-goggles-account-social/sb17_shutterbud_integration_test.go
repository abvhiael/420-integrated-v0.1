//go:build account420_integration
package social

import (
 "bytes"
 "context"
 "crypto/x509"
 "database/sql"
 "encoding/base64"
 "encoding/json"
 "io"
 "net/http"
 "net/http/httptest"
 "net/url"
 "os"
 "strings"
 "testing"
 "time"

 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
 sb "github.com/420integrated/420-integrated/services/shutterbud"
)

// Exercise the actual earned and owner-consented Checkers projection against
// the actual ShutterBud import handler, not a synthetic source response.
func sb17AchievementConsumer(t *testing.T,ctx context.Context,source *Handler,grant,path string,revoke func()){
 t.Helper()
 admin,e:=sql.Open("postgres",os.Getenv("SB03_OPERATOR_DSN"));if e!=nil{t.Fatal(e)};defer admin.Close()
 runtime,e:=sql.Open("postgres",os.Getenv("SB03_RUNTIME_DSN"));if e!=nil{t.Fatal(e)};defer runtime.Close()
 if e=sb.Migrate(ctx,admin);e!=nil{t.Fatal(e)}
 grants,e:=os.ReadFile("../shutterbud/grants.sql");if e!=nil{t.Fatal(e)};if _,e=admin.Exec(string(grants));e!=nil{t.Fatal(e)}
 subject:=bc06ActionID(t)
 g,e:=gateway.New(gateway.Config{AppID:sb.AppID,DB:runtime,ClientSecret:bytes.Repeat([]byte{31},32),SessionKey:bytes.Repeat([]byte{32},32),TrustedTLSProxy:true,Client:&http.Client{Transport:shareTransport(func(r *http.Request)(*http.Response,error){
  if r.URL.Host!="auth.420integrated.org"{t.Fatal("wrong identity authority")}
  now:=time.Now();session:=map[string]any{"subject":map[string]string{"app":sb.AppID,"sub":subject},"method":"sso","expiresAt":now.Add(time.Hour),"idleUntil":now.Add(time.Hour)}
  var out any
  switch r.URL.Path{case "/v1/sso/token":out=map[string]any{"accessToken":base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{22},32)),"tokenType":"Bearer","session":session};case "/v1/sso/introspect":session["active"]=true;out=session;default:t.Fatal("unexpected identity operation",r.URL.Path)}
  raw,_:=json.Marshal(out);return &http.Response{StatusCode:200,Header:http.Header{"Content-Type":[]string{"application/json"}},Body:io.NopCloser(bytes.NewReader(raw))},nil
 })}});if e!=nil{t.Fatal(e)}
 h,e:=sb.New(ctx,runtime,g);if e!=nil{t.Fatal(e)}
 tls:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){r.Host="bonggoggles.420integrated.org";source.ServeHTTP(w,r)}));defer tls.Close()
 roots:=x509.NewCertPool();roots.AddCert(tls.Certificate())
 if e=h.ConfigureEcosystemSharesWithRoots(sb.EcosystemShareConfig{Sources:map[string]sb.EcosystemSource{"bong-goggles":{Origin:"https://bonggoggles.420integrated.org",Endpoint:tls.URL+path}}},roots);e!=nil{t.Fatal(e)}
 call:=func(method,p string,payload any,cookie *http.Cookie,want int)*httptest.ResponseRecorder{
  t.Helper();var raw []byte;if payload!=nil{raw,_=json.Marshal(payload)}
  r:=httptest.NewRequest(method,sb.Origin+p,bytes.NewReader(raw));if method!="GET"{r.Header.Set("Origin",sb.Origin);r.Header.Set("Content-Type","application/json")};if cookie!=nil{r.AddCookie(cookie)}
  w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=want{t.Fatalf("%s %s: %d want %d %s",method,p,w.Code,want,w.Body.String())};return w
 }
 start:=call("GET",gateway.APIPath+"auth/start",nil,nil,303)
 dest,e:=url.Parse(start.Header().Get("Location"));if e!=nil{t.Fatal(e)}
 callback:=call("GET",gateway.APIPath+"auth/callback?state="+dest.Query().Get("state")+"&code="+base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{23},32)),nil,start.Result().Cookies()[0],303)
 var cookie *http.Cookie;for _,c:=range callback.Result().Cookies(){if c.Name==gateway.CookieSession{cookie=c}};if cookie==nil{t.Fatal("ShutterBud cookie absent")}
 call("PUT","/api/v1/me",sb.Input{Handle:"sb_achievement",DisplayName:"Achievement",Classification:"personal",Public:true,Discoverable:true},cookie,200)
 sharePath:="/api/v1/ecosystem/shares"
 ref:=bc06ActionID(t)
 payload:=map[string]any{"Action":"import","ID":ref,"App":"bong-goggles","Source":grant,"Consent":true}
 call("POST",sharePath,payload,cookie,200)
 readPath:="/api/v1/ecosystem/reference/"+ref
 if w:=call("GET",readPath,nil,cookie,200);!strings.Contains(w.Body.String(),"First Crown")||strings.Contains(w.Body.String(),memberA)||strings.Contains(w.Body.String(),memberB){t.Fatal("unsafe achievement projection",w.Body.String())}
 revoke()
 call("GET",readPath,nil,cookie,503)
 t.Log("actual earned BongGoggles Checkers achievement -> ShutterBud TLS reference and source revocation PASS")
}
