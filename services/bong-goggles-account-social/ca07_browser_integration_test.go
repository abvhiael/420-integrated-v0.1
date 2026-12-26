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

func TestCA07AuthenticatedBrowserResponsive(t *testing.T){
 store,h,_,_,cookies:=ca05Fixture(t);ca06EnableChat(t,store,h)
 r:=ca05Room(t,h,cookies,2,2)
 match:=ca05Response(t,request(h,"POST",ca05Base,body(map[string]string{"roomId":r.ID}),cookies[0]),201)
 root,e:=filepath.Abs("../../bong-goggles/web");if e!=nil{t.Fatal(e)}
 files:=http.FileServer(http.Dir(filepath.Join(root,"dist")))
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if strings.HasPrefix(r.URL.Path,"/social-api/"){r.URL.Path=strings.TrimPrefix(r.URL.Path,"/social-api");r.Host="bonggoggles.420integrated.org";r.Header.Set("X-Forwarded-Proto","https");if r.Method!="GET"{r.Header.Set("Origin","https://bonggoggles.420integrated.org")};h.ServeHTTP(w,r);return};files.ServeHTTP(w,r)
 }));defer server.Close()
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Minute);defer cancel()
 cmd:=exec.CommandContext(ctx,"node","scripts/qualify-ca07-online.mjs");cmd.Dir=root
 cmd.Env=append(os.Environ(),"CA07_URL="+server.URL,"CA07_MATCH="+match.ID,"CA07_COOKIE_NAME="+cookies[0].Name,"CA07_HOST="+cookies[0].Value,"CA07_PEER="+cookies[1].Value,"CA07_OUTSIDER="+cookies[4].Value)
 output,e:=cmd.CombinedOutput();if e!=nil{t.Fatalf("browser: %v\n%s",e,output)};t.Logf("%s",output)
}
