//go:build ss04_integration

package smokesignals

import (
 "fmt"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
)

func TestSS12CollaborationLifecycle(t *testing.T) {
 db:=ss04DB(t)
 h:=&Handler{db:db}
 sponsor,creator,outsider:=ss04Profile(t,db,true),ss04Profile(t,db,true),ss04Profile(t,db,true)
 invite:=func(n int) string {
  t.Helper()
  id:=ss04ID(t)
  if _,e:=db.Exec("INSERT INTO smoke_signals.studio_collaborations(id,sponsor,creator,campaign,kind,state) VALUES($1,$2,$3,$4,'creator','invited')",id,sponsor,creator,fmt.Sprintf("0x%064x",n));e!=nil{t.Fatal(e)}
  return id
 }
 respond:=func(id,subject,action string,want int){
  t.Helper()
  req:=httptest.NewRequest(http.MethodPost,"/studio/collaboration/respond",strings.NewReader(fmt.Sprintf("{\"ID\":%q,\"Action\":%q}",id,action)))
  req.Header.Set("Content-Type","application/json")
  w:=httptest.NewRecorder()
  h.serveCommerce(w,req,"studio/collaboration/respond",subject)
  if w.Code!=want{t.Fatalf("%s: got %d want %d: %s",action,w.Code,want,w.Body.String())}
 }
 state:=func(id,want string){
  t.Helper();var got string
  if e:=db.QueryRow("SELECT state FROM smoke_signals.studio_collaborations WHERE id=$1",id).Scan(&got);e!=nil||got!=want{t.Fatalf("state=%s want=%s err=%v",got,want,e)}
 }
 a,b,c:=invite(1),invite(2),invite(3)
 respond(a,outsider,"accepted",403)
 respond(a,sponsor,"accepted",403)
 respond(a,creator,"accepted",200)
 respond(a,creator,"accepted",403)
 state(a,"accepted")
 if _,e:=db.Exec("INSERT INTO smoke_signals.blocks(actor,target) VALUES($1,$2)",creator,sponsor);e!=nil{t.Fatal(e)}
 respond(b,creator,"accepted",403)
 respond(a,creator,"withdrawn",200)
 respond(b,creator,"declined",200)
 state(a,"withdrawn");state(b,"declined")
 if _,e:=db.Exec("DELETE FROM smoke_signals.blocks WHERE actor=$1 AND target=$2",creator,sponsor);e!=nil{t.Fatal(e)}
 if _,e:=db.Exec("UPDATE smoke_signals.profiles SET status='deactivated',public=false WHERE subject=$1",sponsor);e!=nil{t.Fatal(e)}
 respond(c,creator,"accepted",403)
 respond(c,creator,"withdrawn",200)
 state(c,"withdrawn")
}
