//go:build account420_integration

package social

import (
 "context"
 "encoding/json"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
 "time"

 mj "github.com/420integrated/420-integrated/services/bong-goggles-account-social/mahjongwall"
)

// MJ-8 serves the actual packaged frontend with the unchanged published CSP.
// Browser assertions use locators, response checks and geometry; no page evaluation.
func TestMJ8ResponsiveBrowser(t *testing.T){
 store,h,ids,cookies:=mj7Fixture(t)
 ctx:=context.Background()
 root,e:=filepath.Abs("../../bong-goggles/web");if e!=nil{t.Fatal(e)}
 dist:=filepath.Join(root,"dist")
 rawHeaders,e:=os.ReadFile(filepath.Join(root,"_headers"));if e!=nil{t.Fatal(e)}
 csp:="";for _,line:=range strings.Split(string(rawHeaders),"\n"){line=strings.TrimSpace(line);if strings.HasPrefix(line,"Content-Security-Policy:"){csp=strings.TrimSpace(strings.TrimPrefix(line,"Content-Security-Policy:"));break}}
 if csp==""{t.Fatal("published CSP missing")}
 files:=http.FileServer(http.Dir(dist))
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Content-Security-Policy",csp)
  w.Header().Set("X-Content-Type-Options","nosniff")
  if strings.HasPrefix(r.URL.Path,"/social-api/"){
   if os.Getenv("MJ8_CONSOLE_ONLY")=="1"&&r.Method=="GET"&&strings.HasPrefix(r.URL.Path,"/social-api/v1/mahjong-matches/")&&strings.HasSuffix(r.URL.Path,"/history"){
    select{case <-r.Context().Done():return;case <-time.After(1500*time.Millisecond):}
   }
   r.URL.Path=strings.TrimPrefix(r.URL.Path,"/social-api");r.Host="bonggoggles.420integrated.org";r.Header.Set("X-Forwarded-Proto","https")
   if r.Method!="GET"{r.Header.Set("Origin","https://bonggoggles.420integrated.org")}
   h.ServeHTTP(w,r);return
  }
  if r.URL.Path=="/games/mahjong/play"||r.URL.Path=="/games/mahjong"||r.URL.Path=="/games/mahjong/rules"{http.ServeFile(w,r,filepath.Join(dist,"index.html"));return}
  files.ServeHTTP(w,r)
 }));defer server.Close()
 run:=func(t *testing.T,name string,data any,limit time.Duration){t.Helper();payload,e:=json.Marshal(data);if e!=nil{t.Fatal(e)}
  timeout,cancel:=context.WithTimeout(ctx,limit);defer cancel()
  cmd:=exec.CommandContext(timeout,"node","scripts/qualify-mj8-browser.mjs")
  cmd.Dir=root;cmd.Env=append(os.Environ(),"MJ8_URL="+server.URL,"MJ8_COOKIE_NAME="+cookies[0].Name,name+"="+string(payload))
  out,e:=cmd.CombinedOutput();if e!=nil{t.Fatalf("%s browser %v\n%s",name,e,out)};t.Logf("%s",out)
 }
 if os.Getenv("MJ8_CONSOLE_ONLY")=="1"{
  t.Run("Console",func(t *testing.T){
   v:=mjStart(t,h,cookies,4)
   raw:=mjReadRaw(t,store.DB,v.ID);if raw.Phase!="playing"{t.Fatal("unexpected immediate settlement")}
   run(t,"MJ8_MATCHES",[]map[string]string{{"id":v.ID,"room":v.RoomID,"cookie":cookies[raw.Hand.Turn].Value}},5*time.Minute)
  })
  return
 }
 if os.Getenv("MJ8_FINAL_ONLY")=="1"{
  t.Run("FinalGates",func(t *testing.T){
   v:=mjStart(t,h,cookies,4)
   raw:=mjReadRaw(t,store.DB,v.ID);if raw.Phase!="playing"{t.Fatal("unexpected immediate settlement")}
   run(t,"MJ8_MATCHES",[]map[string]string{{"id":v.ID,"cookie":cookies[raw.Hand.Turn].Value}},5*time.Minute)
  })
  return
 }
 fixtures:=[]map[string]string{}
 for i:=0;i<7;i++{
  v:=mjStart(t,h,cookies,4)
  raw:=mjReadRaw(t,store.DB,v.ID);if raw.Phase!="playing"{t.Fatal("unexpected immediate settlement",i)}
  fixtures=append(fixtures,map[string]string{"id":v.ID,"cookie":cookies[raw.Hand.Turn].Value})
 }
 t.Run("Matrix",func(t *testing.T){run(t,"MJ8_MATCHES",fixtures,18*time.Minute)})
 t.Run("Completion",func(t *testing.T){
 // Full match completion uses the real authenticated service and durable scheduler,
 // not a fabricated scorecard. The final browser checks the canonical settlement.
 v:=mjStart(t,h,cookies,1);done:=false
 for step:=0;step<20000;step++{
  raw:=mjReadRaw(t,store.DB,v.ID)
  if raw.Phase=="complete"{
   hist:=mj7History(t,h,v.ID,cookies[0]);if hist.Status!="complete"||len(hist.Hands)!=len(raw.History)||len(hist.Placements)!=4{t.Fatal("canonical completion")}
   run(t,"MJ8_COMPLETED",map[string]any{"id":v.ID,"cookie":cookies[0].Value,"points":raw.Points},2*time.Minute)
   t.Logf("MJ8 ONLINE SETTLEMENT PASS hands=%d rotations=%d",len(raw.History),raw.Rotations);done=true;break
  }
  view,e:=h.Mahjong.Get(ctx,ids[0],v.ID);if e!=nil{t.Fatal(e)}
  if raw.Phase=="between-hands"{_,e=h.Mahjong.Act(ctx,ids[0],v.ID,MahjongAction{RequestID:bc06ActionID(t),ExpectedRevision:view.Revision,HandNumber:raw.HandNumber,Action:"next"});if e!=nil{t.Fatal(e)};continue}
  if len(view.State.Actions)>0{cmd,e:=mj.ChooseComputer(view.State,"medium");if e!=nil{t.Fatal(e)};if _,e=h.Mahjong.Act(ctx,ids[0],v.ID,mjAction(t,view,cmd));e!=nil{t.Fatal(e)}}else{mjDue(t,store.DB,v.ID,false);if e=h.Mahjong.sweepOne(ctx,v.ID);e!=nil{t.Fatal(e)}}
 }
 if !done{t.Fatal(fmt.Errorf("online match did not finish"))}
 })
}
