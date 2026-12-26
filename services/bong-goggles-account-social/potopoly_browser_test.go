//go:build account420_integration

package social

import (
 "context"
 "crypto/sha256"
 "encoding/base64"
 "encoding/pem"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "net/url"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
 "time"
)

// The browser uses genuine fixture-broker session cookies and the real
// authenticated handler, not a mocked API. Only the test listener origin
// changes; no production host/authentication checks are weakened.
func TestPT11ChromiumMultiClient(t *testing.T){ptBrowser(t,"qualify-pt11-browser.mjs")}
func TestPT12ChromiumSocial(t *testing.T){ptBrowser(t,"qualify-pt12-browser.mjs")}
func TestPT13ChromiumRecovery(t *testing.T){ptBrowser(t,"qualify-pt13-browser.mjs")}
func ptBrowser(t *testing.T,script string){
 store,h,ids,cookies:=pt11Fixture(t)
 if e:=store.Relationship(context.Background(),ids[0],ids[1],"follow",true);e!=nil{t.Fatal(e)}
 if e:=store.Relationship(context.Background(),ids[1],ids[0],"follow",true);e!=nil{t.Fatal(e)}
 root,e:=filepath.Abs("../../bong-goggles/web");if e!=nil{t.Fatal(e)}
 raw,e:=os.ReadFile(filepath.Join(root,"_headers"));if e!=nil{t.Fatal(e)}
 headers:=map[string]string{}
 for _,l:=range strings.Split(strings.SplitN(string(raw),"\n\n",2)[0],"\n")[1:]{k,v,ok:=strings.Cut(strings.TrimSpace(l),":");if ok{headers[k]=strings.TrimSpace(v)}}
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if strings.HasPrefix(r.URL.Path,"/social-api/"){r.URL.Path=strings.TrimPrefix(r.URL.Path,"/social-api");h.ServeHTTP(w,r);return}
  for k,v:=range headers{w.Header().Set(k,v)}
  switch r.URL.Path{
   case "/games/potopoly/online/":http.ServeFile(w,r,filepath.Join(root,"core/potopoly-online.html"));return
   case "/favicon.ico":w.WriteHeader(204);return
  }
  if strings.HasPrefix(r.URL.Path,"/core/potopoly-")||strings.HasPrefix(r.URL.Path,"/assets/games/potopoly/"){
   p:=filepath.Join(root,filepath.FromSlash(strings.TrimPrefix(r.URL.Path,"/")))
   if !strings.HasPrefix(p,root+string(os.PathSeparator)){http.NotFound(w,r);return}
   if strings.HasSuffix(p,".js"){w.Header().Set("Content-Type","text/javascript")}
   http.ServeFile(w,r,p);return
  }
  http.NotFound(w,r)
 }));defer server.Close()
 origin,e:=url.Parse(server.URL);if e!=nil{t.Fatal(e)}
 h.host=origin.Host;h.Origin=server.URL
 // Work proceeds only through durable worker claims. The actual timeout worker
 // is already qualified; exercise browser synchronization with human commands.
 type browserUser struct{ID string `json:"id"`; Name string `json:"name"`; Value string `json:"value"`}
 users:=[]browserUser{};for i,id:=range ids{users=append(users,browserUser{id,cookies[i].Name,cookies[i].Value})}
 // Trust only the ephemeral test listener's certificate. The browser's
 // Chromium SPKI exception covers speculative connections; Node API requests
 // use the PEM trust anchor. No global certificate bypass or production change.
 cert:=server.Certificate()
 pin:=sha256.Sum256(cert.RawSubjectPublicKeyInfo)
 ca:=filepath.Join(t.TempDir(),"pt11-test-ca.pem")
 if e=os.WriteFile(ca,pem.EncodeToMemory(&pem.Block{Type:"CERTIFICATE",Bytes:cert.Raw}),0600);e!=nil{t.Fatal(e)}
 config,e:=json.Marshal(map[string]any{"origin":server.URL,"users":users,"csp":headers["Content-Security-Policy"],"spki":base64.StdEncoding.EncodeToString(pin[:])});if e!=nil{t.Fatal(e)}
 ctx,cancel:=context.WithTimeout(context.Background(),6*time.Minute);defer cancel()
 command:=exec.CommandContext(ctx,h.Potopoly.Node,filepath.Join(root,"scripts",script))
 command.Env=append(os.Environ(),"NODE_EXTRA_CA_CERTS="+ca)
 command.Stdin=strings.NewReader(string(config));command.Stdout=os.Stdout;command.Stderr=os.Stderr
 if e=command.Run();e!=nil{t.Fatal("Chromium qualification failed",e)}
}
