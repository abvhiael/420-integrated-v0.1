//go:build account420_integration
package social
import("context";"net/http";"net/http/httptest";"os";"os/exec";"path/filepath";"strings";"testing";"time")
func TestMJ7SocialBrowser(t *testing.T){
 _,h,_,cookies:=mj7Fixture(t)
 root,e:=filepath.Abs("../../bong-goggles/web");if e!=nil{t.Fatal(e)};dist:=filepath.Join(root,"dist");files:=http.FileServer(http.Dir(dist))
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if strings.HasPrefix(r.URL.Path,"/social-api/"){r.URL.Path=strings.TrimPrefix(r.URL.Path,"/social-api");r.Host="bonggoggles.420integrated.org";r.Header.Set("X-Forwarded-Proto","https");if r.Method!="GET"{r.Header.Set("Origin","https://bonggoggles.420integrated.org")};h.ServeHTTP(w,r);return}
  if r.URL.Path=="/games/mahjong/play"||r.URL.Path=="/games/mahjong"{http.ServeFile(w,r,filepath.Join(dist,"index.html"));return};files.ServeHTTP(w,r)
 }));defer server.Close()
 ctx,cancel:=context.WithTimeout(context.Background(),4*time.Minute);defer cancel()
 cmd:=exec.CommandContext(ctx,"node","scripts/qualify-mj7-browser.mjs");cmd.Dir=root;cmd.Env=append(os.Environ(),"MJ7_URL="+server.URL,"MJ7_COOKIE_NAME="+cookies[0].Name,"MJ7_HOST="+cookies[0].Value,"MJ7_PEER="+cookies[1].Value,"MJ7_OUTSIDER="+cookies[4].Value)
 out,e:=cmd.CombinedOutput();if e!=nil{t.Fatalf("browser %v\n%s",e,out)};t.Logf("%s",out)
}
