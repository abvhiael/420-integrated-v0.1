//go:build account420_integration

package social
import("context";"fmt";"net/http";"net/http/httptest";"net/url";"os";"os/exec";"strings";"testing";"time")
func TestBAC10BrowserParticipants(t *testing.T){
 root,script:=os.Getenv("BAC10_WEB_ROOT"),os.Getenv("BAC10_BROWSER_SCRIPT");if root==""||script==""{t.Fatal("restricted browser package required")}
 store,broker,_,h:=fixture(t);h.Baccarat=&BaccaratTables{Store:store}
 ids:=[]string{};tokens:=[]string{};for i:=0;i<4;i++{id,e:=newID();if e!=nil{t.Fatal(e)};ids=append(ids,id);tokens=append(tokens,bc05Login(t,h,broker,id,fmt.Sprintf("198.51.100.%d",200+i)).Value)}
 for _,i:=range []int{1,2}{for _,p:=range [][2]string{{ids[0],ids[i]},{ids[i],ids[0]}}{if e:=store.Relationship(context.Background(),p[0],p[1],"follow",true);e!=nil{t.Fatal(e)}}}
 mux:=http.NewServeMux();mux.Handle("/social-api/",http.StripPrefix("/social-api",h));mux.Handle("/",http.FileServer(http.Dir(root)));server:=httptest.NewTLSServer(mux);defer server.Close()
 u,e:=url.Parse(server.URL);if e!=nil{t.Fatal(e)};h.Origin=server.URL;h.host=u.Host
 ctx,cancel:=context.WithTimeout(context.Background(),8*time.Minute);defer cancel();done:=make(chan struct{});workerErr:=make(chan error,1)
 go func(){defer close(done);ticker:=time.NewTicker(250*time.Millisecond);defer ticker.Stop();for{select{case <-ctx.Done():return;case <-ticker.C:if e:=h.Baccarat.Sweep(ctx);e!=nil&&ctx.Err()==nil{workerErr<-e;return}}}}()
 defer func(){cancel();<-done}()
 cmd:=exec.CommandContext(ctx,"node",script);cmd.Env=append(os.Environ(),"BAC10_BASE="+server.URL,"BAC10_COOKIE_NAME="+sessionCookieName,"BAC10_COOKIES="+strings.Join(tokens,","),"BAC10_SUBJECTS="+strings.Join(ids,","))
 log,e:=cmd.CombinedOutput();if e!=nil{t.Fatal("browser qualification",e,string(log))};if !strings.Contains(string(log),"BAC10_BROWSER_PASS"){t.Fatal("missing browser completion",string(log))};select{case e:=<-workerErr:t.Fatal("worker",e);default:}
 t.Log(strings.TrimSpace(string(log)))
}
