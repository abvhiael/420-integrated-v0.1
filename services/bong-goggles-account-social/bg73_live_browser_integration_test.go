//go:build account420_integration && bg73_browser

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

// The browser runs production modules against a real HTTP handler and
// PostgreSQL. The loopback gateway only adapts the fixture origin/host and
// serves static assets; it does not fabricate API responses or identity.
func TestBG73LiveBrowserMultiplayer(t *testing.T){
 store,h,a,b,broker:=bg73Fixture(t,"198.51.100.229")
 outsider:=bc05Login(t,h,broker,extraThird,"198.51.100.230")
 root,e:=filepath.Abs("../../bong-goggles/web");if e!=nil{t.Fatal(e)}
 files:=http.FileServer(http.Dir(root))
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if strings.HasPrefix(r.URL.Path,"/social-api/"){
   r.URL.Path=strings.TrimPrefix(r.URL.Path,"/social-api")
   r.Host="bonggoggles.420integrated.org";r.Header.Set("X-Forwarded-Proto","https")
   if r.Method!="GET"{r.Header.Set("Origin","https://bonggoggles.420integrated.org")}
   h.ServeHTTP(w,r);return
  }
  if r.URL.Path=="/account/games"{
   w.Header().Set("Content-Type","text/html; charset=utf-8");_,_=w.Write([]byte(`<section data-bg-my-games></section><script type="module">import{createBackgammonRuntime}from'/core/backgammon-runtime.js';createBackgammonRuntime({enabled:true}).bind(document);</script>`));return
  }
  if r.URL.Path=="/games/backgammon/play"{
   w.Header().Set("Content-Type","text/html; charset=utf-8")
   _,_=w.Write([]byte(`<!doctype html><meta name="viewport" content="width=device-width, initial-scale=1"><style>body{margin:0}.bg-live-layout{display:grid;grid-template-columns:minmax(0,1fr) minmax(220px,300px);gap:12px}@media(max-width:850px){.bg-live-layout{grid-template-columns:minmax(0,1fr)}}textarea{max-width:100%;box-sizing:border-box}</style><section data-bg-live><p role="status" data-bg-status></p><div class="bg-live-layout"><div data-bg-table></div><aside data-bg-chat></aside></div></section><script type="module">import{createBackgammonRuntime}from'/core/backgammon-runtime.js';window.runtime=createBackgammonRuntime({enabled:true});runtime.bind(document);</script>`));return
  }
  if strings.HasPrefix(r.URL.Path,"/core/")||strings.HasPrefix(r.URL.Path,"/assets/"){files.ServeHTTP(w,r);return}
  http.NotFound(w,r)
 }))
 defer server.Close()
 for _,width:=range []string{"1366","768","390"}{
  r:=bg73Room(t,h,a,"single","public")
  code,r:=bc05Change(t,h,b,r.ID,r.Revision,1,"join",nil);if code!=200{t.Fatal("join",code)}
  s:=bc06Start(t,h,a,r.ID)
  ctx,cancel:=context.WithTimeout(context.Background(),2*time.Minute)
  cmd:=exec.CommandContext(ctx,"node","test/backgammon-live-browser.mjs")
  cmd.Dir=root
  cmd.Env=append(os.Environ(),"BG73_BASE="+server.URL,"BG73_SESSION="+s.ID,"BG73_ROOM="+r.ID,"BG73_WIDTH="+width,"BG73_COOKIE_NAME="+a.Name,"BG73_COOKIE_A="+a.Value,"BG73_COOKIE_B="+b.Value,"BG73_COOKIE_OUTSIDER="+outsider.Value)
  output,e:=cmd.CombinedOutput();cancel()
  if e!=nil{t.Fatalf("browser %s: %v\n%s",width,e,output)}
  t.Logf("browser %s: %s",width,output)
  got:=bg73Read(t,h,a,s.ID)
  if got.Sequence!=s.Sequence+1{t.Fatal("browser duplicate or missing action",got.Sequence)}
  var n int
  if e=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.classic_room_messages WHERE room_id=$1",r.ID).Scan(&n);e!=nil||n!=1{t.Fatal("browser chat persistence",n,e)}
  if e=h.Sessions.VerifyRules(context.Background(),s.ID);e!=nil{t.Fatal(e)}
  if w:=bc06Act(t,h,a,s.ID,"resign",got.Sequence+1,nil,bc06ActionID(t));w.Code!=200{t.Fatal("fixture finish",w.Code)}
  bg73AdvanceWindow(t,h)
 }
}
