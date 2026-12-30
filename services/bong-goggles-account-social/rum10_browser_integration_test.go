//go:build account420_integration

package social

import (
 "context"
 "net/http"
 "net/http/httptest"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
 "time"
)

func TestRUM10BrowserXSS(t *testing.T){
 store,h,_,ids,cookies:=rum07Fixture(t);ca06EnableChat(t,store,h)
 room:=rumRoom(t,h,cookies,2,2,"joker")
 out:=os.Getenv("RUMMY_TABLETOP_OUTPUT");if out==""{t.Fatal("internal bundle required")}
 files:=http.FileServer(http.Dir(out))
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if strings.HasPrefix(r.URL.Path,"/social-api/"){r.URL.Path=strings.TrimPrefix(r.URL.Path,"/social-api");r.Host="bonggoggles.420integrated.org";r.Header.Set("X-Forwarded-Proto","https");if r.Method!="GET"{r.Header.Set("Origin","https://bonggoggles.420integrated.org")};h.ServeHTTP(w,r);return}
  if strings.HasSuffix(r.URL.Path,".mjs"){w.Header().Set("Content-Type","text/javascript")};files.ServeHTTP(w,r)
 }));defer server.Close()
 root,e:=filepath.Abs("../../packages/rummy/tabletop");if e!=nil{t.Fatal(e)}
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Minute);defer cancel()
 cmd:=exec.CommandContext(ctx,"node","rum10-browser-security.test.mjs");cmd.Dir=root;cmd.Env=append(os.Environ(),"RUM10_URL="+server.URL,"RUM10_COOKIE="+cookies[0].Name,"RUM10_HOST="+cookies[0].Value,"RUM10_PEER="+cookies[1].Value,"RUM10_OUTSIDER="+cookies[4].Value,"RUM10_ROOM="+room.ID,"RUM10_PEER_ID="+ids[1])
 output,e:=cmd.CombinedOutput();if e!=nil{t.Fatalf("browser XSS: %v\n%s",e,output)};t.Logf("%s",output)
}
