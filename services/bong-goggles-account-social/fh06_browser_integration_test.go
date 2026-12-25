//go:build account420_integration && fh05_multiplayer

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

func TestFH06AuthenticatedBrowserSocial(t *testing.T){
 if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("PostgreSQL required")}
 store,h,a,b,broker:=bg81IsolatedFixture(t,"198.51.100.231")
 third:=bc05Login(t,h,broker,extraThird,"198.51.100.232")
 fourth:=bc05Login(t,h,broker,fhFourth,"198.51.100.233")
 fh05Service(t,store,h)
 if !h.ClassicCommunicationsEnabled{t.Fatal("fixture communications unavailable")}
 root,e:=filepath.Abs("../../bong-goggles/web");if e!=nil{t.Fatal(e)}
 if dist:=os.Getenv("FH06_DIST");dist!=""{root,e=filepath.Abs(dist);if e!=nil{t.Fatal(e)}}
 files:=http.FileServer(http.Dir(root))
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if strings.HasPrefix(r.URL.Path,"/social-api/"){
   r.URL.Path=strings.TrimPrefix(r.URL.Path,"/social-api");r.Host="bonggoggles.420integrated.org";r.Header.Set("X-Forwarded-Proto","https")
   if r.Method!="GET"{r.Header.Set("Origin","https://bonggoggles.420integrated.org")};h.ServeHTTP(w,r);return
  };files.ServeHTTP(w,r)
 }));defer server.Close()
 ctx,cancel:=context.WithTimeout(context.Background(),12*time.Minute);defer cancel()
 done:=make(chan struct{});go func(){defer close(done);ticker:=time.NewTicker(500*time.Millisecond);defer ticker.Stop();for{select{case <-ctx.Done():return;case <-ticker.C:if _,err:=h.Sessions.SweepBots(ctx);err!=nil&&ctx.Err()==nil{t.Error("bot sweep",err);return}}}}()
 defer func(){cancel();<-done}()
 script,e:=filepath.Abs("../../bong-goggles/web/scripts/qualify-fh06-browser.mjs");if e!=nil{t.Fatal(e)}
 cmd:=exec.CommandContext(ctx,"node",script);cmd.Dir=filepath.Dir(script);cmd.Env=append(os.Environ(),"FH06_BASE="+server.URL,"FH06_COOKIE_NAME="+a.Name,"FH06_COOKIES="+strings.Join([]string{a.Value,b.Value,third.Value,fourth.Value},","))
 output,e:=cmd.CombinedOutput();if e!=nil{t.Fatalf("Chromium: %v\n%s",e,output)};t.Logf("%s",output)
}
