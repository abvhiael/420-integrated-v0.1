//go:build account420_integration

package social
import("context";"net/http";"net/http/httptest";"net/url";"os";"os/exec";"strings";"testing";"time")
func TestFF09BrowserToBrowser(t *testing.T){
 root,script:=os.Getenv("FF09_WEB_ROOT"),os.Getenv("FF09_BROWSER_SCRIPT");if root==""||script==""{t.Fatal("restricted browser package required")}
 store,h,ids,cookies:=ffFixture(t)
 sessions,e:=NewClassicSessions(store,h.Rooms,nil);if e!=nil{t.Fatal(e)};if e=h.EnableClassicSessions(sessions);e!=nil{t.Fatal(e)};if e=h.EnableClassicCommunications();e!=nil{t.Fatal(e)}
 for _,pair:=range [][2]string{{ids[0],ids[1]},{ids[1],ids[0]}}{if e=store.Relationship(context.Background(),pair[0],pair[1],"follow",true);e!=nil{t.Fatal(e)}}
 mux:=http.NewServeMux();mux.Handle("/social-api/",http.StripPrefix("/social-api",h));mux.Handle("/",http.FileServer(http.Dir(root)));server:=httptest.NewTLSServer(mux);defer server.Close()
 u,e:=url.Parse(server.URL);if e!=nil{t.Fatal(e)};h.Origin=server.URL;h.host=u.Host
 ctx,cancel:=context.WithTimeout(context.Background(),8*time.Minute);defer cancel()
 done:=make(chan struct{});workerErr:=make(chan error,1)
 go func(){defer close(done);ticker:=time.NewTicker(500*time.Millisecond);defer ticker.Stop();for{select{case <-ctx.Done():return;case <-ticker.C:if e:=h.FortyFives.Sweep(ctx);e!=nil&&ctx.Err()==nil{workerErr<-e;return}}}}()
 defer func(){cancel();<-done}()
 tokens:=[]string{cookies[0].Value,cookies[1].Value,cookies[2].Value}
 cmd:=exec.CommandContext(ctx,"node",script);cmd.Env=append(os.Environ(),"FF09_BASE="+server.URL,"FF09_COOKIE_NAME="+sessionCookieName,"FF09_COOKIES="+strings.Join(tokens,","))
 log,e:=cmd.CombinedOutput();if e!=nil{t.Fatal("browser qualification",e,string(log))};if !strings.Contains(string(log),"FF09_BROWSER_PASS"){t.Fatal("missing browser completion",string(log))};select{case e:=<-workerErr:t.Fatal("worker",e);default:}
 t.Log(strings.TrimSpace(string(log)))
}
