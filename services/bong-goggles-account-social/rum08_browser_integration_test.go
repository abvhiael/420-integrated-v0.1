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
 ru "github.com/420integrated/420-integrated/packages/rummy"
)

func TestRUM08AuthenticatedBrowser(t *testing.T){
 store,h,_,ids,cookies:=rum07Fixture(t);ca06EnableChat(t,store,h)
 ctx:=context.Background()
 for _,pair:=range [][2]string{{ids[0],ids[1]},{ids[1],ids[0]}}{if e:=store.Relationship(ctx,pair[0],pair[1],"follow",true);e!=nil{t.Fatal(e)}}
 out:=os.Getenv("RUMMY_TABLETOP_OUTPUT");if out==""{t.Fatal("external internal bundle required")}
 files:=http.FileServer(http.Dir(out))
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if strings.HasPrefix(r.URL.Path,"/social-api/"){r.URL.Path=strings.TrimPrefix(r.URL.Path,"/social-api");r.Host="bonggoggles.420integrated.org";r.Header.Set("X-Forwarded-Proto","https");if r.Method!="GET"{r.Header.Set("Origin","https://bonggoggles.420integrated.org")};h.ServeHTTP(w,r);return}
  if strings.HasSuffix(r.URL.Path,".mjs"){w.Header().Set("Content-Type","text/javascript")}
  files.ServeHTTP(w,r)
 }));defer server.Close()
 root,e:=filepath.Abs("../../packages/rummy/tabletop");if e!=nil{t.Fatal(e)}
 limit:=5*time.Minute;if os.Getenv("RUM09_BROWSER")!=""{limit=12*time.Minute};c,cancel:=context.WithTimeout(ctx,limit);defer cancel()
 cmd:=exec.CommandContext(c,"node","online-browser.test.mjs");cmd.Dir=root
 cmd.Env=append(os.Environ(),"RUM08_URL="+server.URL,"RUM08_COOKIE_NAME="+cookies[0].Name,"RUM08_HOST="+cookies[0].Value,"RUM08_PEER="+cookies[1].Value,"RUM08_OUTSIDER="+cookies[4].Value)
 output,e:=cmd.CombinedOutput();if e!=nil{t.Fatalf("browser: %v\n%s",e,output)};t.Logf("%s",output)
}

func TestRUM08RematchConsent(t *testing.T){
 store,h,_,ids,cookies:=rum07Fixture(t);ctx:=context.Background()
 r:=rumRoom(t,h,cookies,2,2,"classic");v:=rumStart(t,h,cookies[0],r);id:=v.ID
 req,e:=newID();if e!=nil{t.Fatal(e)};path:=rumBase+"/"+id+"/rematch";b:=body(map[string]string{"requestId":req})
 if w:=request(h,"POST",path,b,cookies[0]);w.Code!=409{t.Fatal("active match rematch",w.Code)}
 for i:=0;i<700;i++{s:=rumState(t,store.DB,id);if s.Status!="active"{break};seat:=*s.Turn;p,e:=ru.SeatProjection(s,seat);if e!=nil{t.Fatal(e)};a,e:=rummyComputer(p,"hard");if e!=nil{t.Fatal(e)};if _,e=h.Rummy.Act(ctx,ids[seat],id,rumReq(t,s,a));e!=nil{t.Fatal(e)}}
 if s:=rumState(t,store.DB,id);s.Status!="complete"{t.Fatal("source incomplete",s.Status)}
 if w:=request(h,"POST",path,b,cookies[4]);w.Code!=404{t.Fatal("outsider rematch",w.Code)}
 rem,e:=h.Rummy.Rematch(ctx,ids[1],id,req);if e!=nil{t.Fatal(e)}
 if !rem.RummyRematch||rem.Visibility!="private"||rem.Seats[0].Subject!=ids[1]||rem.Seats[1].Subject!=ids[0]||rem.Seats[1].Controller!="invited"{t.Fatal("incorrect rematch roster")}
 same,e:=h.Rummy.Rematch(ctx,ids[1],id,req);if e!=nil||same.ID!=rem.ID{t.Fatal("rematch retry",e)}
 if w:=request(h,"POST",rumBase,body(map[string]any{"roomId":rem.ID}),cookies[1]);w.Code!=409{t.Fatal("start without fresh consent",w.Code)}
 if code,_:=bc05Change(t,h,cookies[1],rem.ID,rem.Revision,1,"clear-bot",nil);code!=403{t.Fatal("roster substitution",code)}
 code,rem:=bc05Change(t,h,cookies[0],rem.ID,rem.Revision,1,"accept",nil);if code!=200{t.Fatal("former opponent acceptance",code)}
 l,e:=h.Rummy.Lobby(ctx,ids[1],rem.ID);if e!=nil||len(l.Ready)!=0||l.Config.Target!=1||l.Config.Kind!="hands"{t.Fatal("consent/config not reset",e)}
 for i:=0;i<2;i++{if _,e=h.Rummy.SetReady(ctx,ids[i],rem.ID,rem.Revision,true,rummyAvatar(i+1));e!=nil{t.Fatal(e)}}
 next,e:=h.Rummy.Start(ctx,ids[1],rem.ID);if e!=nil||next.ID==id||next.Seats[0].Subject!=ids[1]{t.Fatal("new authoritative match",e)}
 t.Log("RUM08 REMATCH CONSENT AND IDEMPOTENCY PASS")
}
