//go:build account420_integration && tb07_multiplayer

package social

import (
 "context"
 "net/http"
 "net/http/httptest"
 "os"
 "os/exec"
 "strings"
 "testing"
)

func TestTB08BrowserRestrictedSocial(t *testing.T){
 dist:=os.Getenv("TB08_DIST");if dist==""{t.Fatal("restricted publication required")}
 store,h,host,peer,broker:=bg81IsolatedFixture(t,"198.51.100.184")
 outsider:=bc05Login(t,h,broker,tb07Outsider,"198.51.100.185")
 tb07Service(t,store,h)
 r:=tb07Public(t,store,h,[]*http.Cookie{host,peer,nil,nil},3,true,[]string{memberA,memberB,"",""},outsider)
 var seed [32]byte
 for i:=0;i<256;i++{seed[0]=byte(i);rng:=RuleRandom{Seed:seed,Domain:"tarabish-cb-v1-dealer"};dealer,e:=rng.Intn(4);if e!=nil{t.Fatal(e)};if dealer==3{break}}
 m,e:=h.Sessions.startWithSeedSource(context.Background(),memberA,r.ID,"",func()([32]byte,error){return seed,nil});if e!=nil{t.Fatal(e)}
 if m.TurnSeat==nil||*m.TurnSeat!=0{t.Fatal("fixture turn")}
 files:=http.FileServer(http.Dir(dist))
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if strings.HasPrefix(r.URL.Path,"/social-api/"){r.URL.Path=strings.TrimPrefix(r.URL.Path,"/social-api");r.Host="bonggoggles.420integrated.org";r.Header.Set("X-Forwarded-Proto","https");if r.Method!="GET"{r.Header.Set("Origin","https://bonggoggles.420integrated.org")};h.ServeHTTP(w,r);return}
  files.ServeHTTP(w,r)
 }))
 defer server.Close()
 cmd:=exec.Command("node","../../bong-goggles/web/scripts/qualify-tb08-browser.mjs")
 cmd.Env=append(os.Environ(),"TB08_BASE="+server.URL,"TB08_COOKIE_NAME="+host.Name,"TB08_COOKIE_A="+host.Value,"TB08_COOKIE_B="+peer.Value,"TB08_COOKIE_OUTSIDER="+outsider.Value,"TB08_MATCH="+m.ID,"TB08_ROOM="+r.ID)
 raw,e:=cmd.CombinedOutput();t.Log(string(raw));if e!=nil{t.Fatal(e)}
 var count int
 if e=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.tarabish_chat_reports WHERE room_id=$1",r.ID).Scan(&count);e!=nil||count!=1{t.Fatal("browser report",count,e)}
 if next:=tb07Get(t,h,host,m.ID);next.Sequence<=m.Sequence{t.Fatal("browser move did not advance journal")}
}
