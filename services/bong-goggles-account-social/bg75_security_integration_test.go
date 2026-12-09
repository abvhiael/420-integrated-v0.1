//go:build account420_integration

package social

import (
 "context"
 "encoding/json"
 "net/http"
 "strings"
 "testing"
)

// Exercise the real Backgammon adapter, HTTP authorization and PostgreSQL
// state, using the established wallet-free AUTH-7 broker fixture.
func TestBG75AuthenticationAuthorization(t *testing.T) {
 store,h,a,b,broker:=bg73Fixture(t,"198.51.100.235")
 outsider:=bc05Login(t,h,broker,extraThird,"198.51.100.236")
 ctx:=context.Background()
 expect:=func(label,method,path,payload string,status int,cookies ...*http.Cookie){
  t.Helper()
  w:=request(h,method,path,payload,cookies...)
  if w.Code!=status{t.Fatalf("%s: %s %s: expected %d got %d: %s",label,method,path,status,w.Code,w.Body.String())}
  if status>=400&&(strings.Contains(w.Body.String(),"\"privateView\"")||strings.Contains(w.Body.String(),"\"actions\"")||strings.Contains(w.Body.String(),"\"players\"")||strings.Contains(w.Body.String(),"\"messages\"")){t.Fatal("denial leaked protected projection",label)}
 }
 r:=bg73Room(t,h,a,"single","public")
 if e:=store.Relationship(ctx,memberB,memberA,"block",true);e!=nil{t.Fatal(e)}
 if code,_:=bc05Change(t,h,b,r.ID,r.Revision,1,"join",nil);code!=403{t.Fatal("blocked join",code)}
 expect("blocked room","GET","/v1/classic-rooms/"+r.ID,"",404,b)
 if e:=store.Relationship(ctx,memberB,memberA,"block",false);e!=nil{t.Fatal(e)}
 code,joined:=bc05Change(t,h,b,r.ID,r.Revision,1,"join",nil)
 if code!=200||joined.Status!="ready"{t.Fatal("join",code,joined)}
 r=joined
 start:=body(map[string]any{"roomId":r.ID})
 expect("peer start","POST","/v1/classic-sessions",start,404,b)
 expect("spectator start","POST","/v1/classic-sessions",start,404,outsider)
 expect("guest start","POST","/v1/classic-sessions",start,401)
 var n int
 if e:=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.classic_sessions WHERE room_id=$1",r.ID).Scan(&n);e!=nil||n!=0{t.Fatal("unauthorized start committed",n,e)}
 for _,c:=range []*http.Cookie{a,b}{
  w:=request(h,"GET","/v1/me","",c)
  if w.Code!=200||!strings.Contains(w.Body.String(),"\"walletRequired\":false")||strings.Contains(w.Body.String(),"walletAddress"){t.Fatal("wallet independence",w.Code,w.Body.String())}
 }
 s:=bc06Start(t,h,a,r.ID)
 if s.GameID!=BackgammonGameID||s.Sequence!=1||s.Status!="active"||s.TurnSeat==nil{t.Fatal("invalid authoritative start",s)}
 peer:=bg73Read(t,h,b,s.ID)
 if peer.ViewerSeat!=1||s.ViewerSeat!=0{t.Fatal("seat identity")}
 roomPath:="/v1/classic-rooms/"+r.ID
 sessionPath:="/v1/classic-sessions/"+s.ID
 // A real authenticated member of another private Backgammon session
 // must still be denied all protected projections and commands here.
 other:=bg73Room(t,h,a,"single","private")
 code,other=bc05Change(t,h,a,other.ID,other.Revision,1,"bot",map[string]any{"difficulty":"easy"})
 if code!=200{t.Fatal("second room",code)}
 s2:=bc06Start(t,h,a,other.ID)
 command:=body(map[string]any{"requestId":bc06ActionID(t),"expectedSequence":s.Sequence+1,"action":"resign"})
 chat:=body(map[string]any{"requestId":bc06ActionID(t),"body":"BG75 security probe"})
 type probe struct{method,path,payload string}
 probes:=[]probe{
  {"GET",sessionPath,""},{"GET",sessionPath+"/backgammon-actions",""},
  {"GET",sessionPath+"/backgammon-players",""},{"GET",sessionPath+"/events?after=0",""},
  {"GET",sessionPath+"/stream",""},{"POST",sessionPath+"/action",command},
  {"GET",roomPath+"/chat",""},{"POST",roomPath+"/chat",chat},
  {"GET",roomPath+"/presence",""},{"POST",roomPath+"/presence","{}"},
 }
 denyAll:=func(label string,status int,cookies ...*http.Cookie){
  t.Helper()
  for _,p:=range probes{expect(label,p.method,p.path,p.payload,status,cookies...)}
 }
 denyAll("guest",401)
 raw,e:=random32();if e!=nil{t.Fatal(e)}
 denyAll("forged",401,&http.Cookie{Name:sessionCookieName,Value:encodeToken(raw)})
 denyAll("spectator",404,outsider)
 for _,suffix:=range []string{"","/backgammon-actions","/backgammon-players","/events?after=0","/stream"}{
  expect("cross-session","GET","/v1/classic-sessions/"+s2.ID+suffix,"",404,b)
 }
 expect("cross-session action","POST","/v1/classic-sessions/"+s2.ID+"/action",command,404,b)
 for _,suffix:=range []string{"","/chat","/presence"}{expect("cross-room","GET","/v1/classic-rooms/"+other.ID+suffix,"",404,b)}
 expect("cross-room chat","POST","/v1/classic-rooms/"+other.ID+"/chat",chat,404,b)
 expect("cross-room presence","POST","/v1/classic-rooms/"+other.ID+"/presence","{}",404,b)
 w:=request(h,"GET","/v1/classic-sessions","",b)
 if w.Code!=200||!strings.Contains(w.Body.String(),s.ID)||strings.Contains(w.Body.String(),s2.ID){t.Fatal("cross-session list",w.Code,w.Body.String())}
 for _,q:=range []struct{who *http.Cookie;action string;extras map[string]any}{
  {b,"leave",nil},{a,"bot",map[string]any{"difficulty":"hard"}},{outsider,"join",nil},
 }{
  if status,_:=bc05Change(t,h,q.who,r.ID,r.Revision+1,1,q.action,q.extras);status!=409{t.Fatal("active seat replacement",q.action,status)}
 }
 // Expire the actual local session row, retaining its still-valid parent.
 expired:=bc05Login(t,h,broker,memberB,"198.51.100.237")
 decoded,e:=decodeToken(expired.Value);if e!=nil{t.Fatal(e)}
 digest:=digestValue(decoded)
 res,e:=store.DB.Exec("UPDATE bg_account_social.sessions SET expires_at=clock_timestamp()-interval '1 second' WHERE cookie_digest=$1",digest[:])
 if e!=nil{t.Fatal(e)};if count,e:=res.RowsAffected();e!=nil||count!=1{t.Fatal("expiry fixture",count,e)}
 denyAll("expired",401,expired)
 // Revoke the specific parent token through the broker, not the browser cookie.
 revoked:=bc05Login(t,h,broker,memberB,"198.51.100.238")
 decoded,e=decodeToken(revoked.Value);if e!=nil{t.Fatal(e)}
 digest=digestValue(decoded)
 var sealed []byte
 if e=store.DB.QueryRow("SELECT token_cipher FROM bg_account_social.sessions WHERE cookie_digest=$1",digest[:]).Scan(&sealed);e!=nil{t.Fatal(e)}
 token,e:=h.SignOn.open(sealed);if e!=nil{t.Fatal(e)}
 if e=broker.Revoke(ctx,string(token));e!=nil{t.Fatal(e)}
 denyAll("revoked",401,revoked)
 if e=store.Relationship(ctx,memberB,memberA,"block",true);e!=nil{t.Fatal(e)}
 denyAll("blocked participant",404,b)
 denyAll("blocked peer",404,a)
 if e=store.Relationship(ctx,memberB,memberA,"block",false);e!=nil{t.Fatal(e)}
 // Rejected operations must leave both authoritative sessions untouched.
 for _,original:=range []ClassicSessionView{s,s2}{
  current:=bg73Read(t,h,a,original.ID)
  if current.Sequence!=original.Sequence||current.Status!=original.Status||string(current.PrivateView)!=string(original.PrivateView){t.Fatal("rejected command mutated match",original.ID)}
  if e=h.Sessions.VerifyRules(ctx,original.ID);e!=nil{t.Fatal(e)}
 }
 w=request(h,"GET",roomPath,"",a)
 if w.Code!=200{t.Fatal("room read",w.Code)}
 currentRoom:=bc05Read(t,w.Body.Bytes())
 if currentRoom.Status!="in_game"||currentRoom.Revision!=r.Revision+1||len(currentRoom.Seats)!=2||currentRoom.Seats[0].Subject!=memberA||currentRoom.Seats[1].Subject!=memberB{t.Fatal("seat mutation",currentRoom)}
 w=request(h,"GET",roomPath+"/chat","",a)
 var messages struct{Chat ClassicRoomChat}
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&messages)!=nil||len(messages.Chat.Messages)!=0{t.Fatal("denied chat mutated room",w.Code,w.Body.String())}
 // Positive control: authenticated wallet-free participant can still play.
 cookies:=[]*http.Cookie{a,b}
 actor:=cookies[*s.TurnSeat]
 legal:=bg73Actions(t,h,actor,s)
 if len(legal)==0{t.Fatal("no legal action")}
 next:=bg73Move(t,h,actor,s,legal[0])
 if next.Sequence!=s.Sequence+1{t.Fatal("positive control")}
 t.Log("BG75 all nine authentication and authorization boundaries passed; negative paths left both matches, seats and chat unchanged")
}
