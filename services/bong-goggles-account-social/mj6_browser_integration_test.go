//go:build account420_integration

package social

import (
 "context"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
 "time"
)
func TestMJ6AuthenticatedBrowser(t *testing.T){
 store,h,_,_,cookies:=mjFixture(t);v:=mjStart(t,h,cookies,4)
 raw:=mjReadRaw(t,store.DB,v.ID);if raw.Phase!="playing"{t.Fatal("unexpected immediate settlement")}
 root,e:=filepath.Abs("../../bong-goggles/web");if e!=nil{t.Fatal(e)}
 dist:=filepath.Join(root,"dist");files:=http.FileServer(http.Dir(dist))
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if strings.HasPrefix(r.URL.Path,"/social-api/"){r.URL.Path=strings.TrimPrefix(r.URL.Path,"/social-api");r.Host="bonggoggles.420integrated.org";r.Header.Set("X-Forwarded-Proto","https");if r.Method!="GET"{r.Header.Set("Origin","https://bonggoggles.420integrated.org")};h.ServeHTTP(w,r);return}
  if r.URL.Path=="/games/mahjong/play"||r.URL.Path=="/games/mahjong"{http.ServeFile(w,r,filepath.Join(dist,"index.html"));return}
  files.ServeHTTP(w,r)
 }));defer server.Close()
 hand,e:=json.Marshal(raw.Hand.Players[raw.Hand.Turn].Hand);if e!=nil{t.Fatal(e)}
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Minute);defer cancel()
 cmd:=exec.CommandContext(ctx,"node","scripts/qualify-mj6-browser.mjs");cmd.Dir=root
 cmd.Env=append(os.Environ(),"MJ6_URL="+server.URL,"MJ6_MATCH="+v.ID,"MJ6_COOKIE_NAME="+cookies[0].Name,"MJ6_COOKIE="+cookies[raw.Hand.Turn].Value,"MJ6_OUTSIDER="+cookies[4].Value,"MJ6_HAND="+string(hand))
 out,e:=cmd.CombinedOutput();if e!=nil{t.Fatalf("browser %v\n%s",e,out)};t.Logf("%s",out)
 var rev int64;if e=store.DB.QueryRow("SELECT revision FROM bg_account_social.mahjong_matches WHERE id=$1",v.ID).Scan(&rev);e!=nil||rev!=2{t.Fatal("browser duplicate mutation",rev,e)}
}
