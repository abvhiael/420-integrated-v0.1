//go:build account420_integration && hr8_acceptance

package social

import (
 "bytes"
 "context"
 "encoding/json"
 "net/http"
 "strings"
 "testing"
)

func TestHR8ServerSessionInvalidation(t *testing.T) {
 ctx:=context.Background()
 store,h,host,peer,broker:=bc06FixtureWithBroker(t,"198.51.100.233")
 if e:=h.EnableClassicCommunications();e!=nil{t.Fatal("enable actual room chat",e)}
 adapter,e:=NewHeartsRulesAdapter();if e!=nil{t.Fatal(e)}
 h.Sessions.Rules=func(game string)ClassicRule{if game==HeartsGameID{return adapter};return nil}
 c:=bc05Login(t,h,broker,extraThird,"198.51.100.237")
 d:=bc05Login(t,h,broker,"40000000-4444-4444-8444-444444444444","198.51.100.238")
 room:=bc05Create(t,h,host,HeartsGameID,"public",4)
 status,room:=bc05Change(t,h,peer,room.ID,room.Revision,1,"join",nil)
 if status!=200{t.Fatal("join",status)}
 status,room=bc05Change(t,h,c,room.ID,room.Revision,2,"join",nil);if status!=200{t.Fatal("join",status)}
 status,room=bc05Change(t,h,d,room.ID,room.Revision,3,"join",nil);if status!=200||room.Status!="ready"{t.Fatal("join",status)}
 match:=bc06Start(t,h,host,room.ID)
 endpoint:="/v1/classic-sessions/"+match.ID
 roomPath:="/v1/classic-rooms/"+room.ID
 read:=func(c *http.Cookie)ClassicSessionView{
  t.Helper();w:=request(h,"GET",endpoint,"",c);if w.Code!=200{t.Fatal("read",w.Code)}
  var result struct{Session ClassicSessionView};if e:=json.Unmarshal(w.Body.Bytes(),&result);e!=nil{t.Fatal(e)};return result.Session
 }
 initial:=read(host)
 baselineChat:=request(h,"GET",roomPath+"/chat","",host)
 var baseline struct{Chat ClassicRoomChat}
 if baselineChat.Code!=200||json.Unmarshal(baselineChat.Body.Bytes(),&baseline)!=nil||baseline.Chat.RoomID!=room.ID||len(baseline.Chat.Messages)!=0{t.Fatal("chat fixture not enabled or not empty",baselineChat.Code,baselineChat.Body.String())}
 var baselineCount int
 if e=store.DB.QueryRowContext(ctx,"SELECT count(*) FROM bg_account_social.classic_room_messages WHERE room_id=$1",room.ID).Scan(&baselineCount);e!=nil||baselineCount!=0{t.Fatal("chat database baseline",baselineCount,e)}
 var raw json.RawMessage
 if e=store.DB.QueryRowContext(ctx,"SELECT engine_state FROM bg_account_social.classic_sessions WHERE id=$1",match.ID).Scan(&raw);e!=nil{t.Fatal(e)}
 frame,e:=adapter.decode(raw);if e!=nil{t.Fatal(e)}
 legal,e:=adapter.LegalActions(raw,frame.Turn);if e!=nil||len(legal)==0{t.Fatal("legal",e)}
 actor:=[]*http.Cookie{host,peer,c,d}[frame.Turn]
 subject,e:=h.SignOn.Verify(ctx,actor.Value);if e!=nil{t.Fatal(e)}
 command:=body(map[string]any{"requestId":bc06ActionID(t),"expectedSequence":initial.Sequence+1,"action":"move","move":legal[0]})
 chat:=body(map[string]any{"requestId":bc06ActionID(t),"body":"HR8 unauthorized chat probe"})
 probes:=[]struct{method,path,payload string}{
  {"GET","/v1/me",""},{"GET",endpoint,""},{"GET",endpoint+"/events?after=0",""},
  {"GET",endpoint+"/stream",""},{"POST",endpoint+"/action",command},
  {"GET","/v1/classic-sessions/history-hearts",""},{"GET",roomPath+"/chat",""},{"POST",roomPath+"/chat",chat},
 }
 deny:=func(label string,c *http.Cookie){
  t.Helper()
  for _,p:=range probes{
   w:=request(h,p.method,p.path,p.payload,c)
   if w.Code!=401{t.Fatalf("%s %s %s: got %d want 401",label,p.method,p.path,w.Code)}
   for _,key:=range []string{"privateView","hand","passes","messages","events","history","session"}{
    if strings.Contains(w.Body.String(),"\""+key+"\""){t.Fatal("protected data on denial",label,key)}
   }
  }
 }
 digest:=func(c *http.Cookie)[]byte{t.Helper();b,e:=decodeToken(c.Value);if e!=nil{t.Fatal(e)};d:=digestValue(b);return d[:]}
 expired:=bc05Login(t,h,broker,subject,"198.51.100.234")
 if read(expired).ViewerSeat!=frame.Turn{t.Fatal("wrong expiry fixture seat")}
 res,e:=store.DB.ExecContext(ctx,"UPDATE bg_account_social.sessions SET expires_at=clock_timestamp()-interval '1 second' WHERE cookie_digest=$1",digest(expired))
 if e!=nil{t.Fatal(e)};if n,e:=res.RowsAffected();e!=nil||n!=1{t.Fatal("expiry fixture",n,e)}
 deny("database expiry",expired)
 revoked:=bc05Login(t,h,broker,subject,"198.51.100.235")
 if read(revoked).ViewerSeat!=frame.Turn{t.Fatal("wrong revocation fixture seat")}
 var sealed []byte
 if e=store.DB.QueryRowContext(ctx,"SELECT token_cipher FROM bg_account_social.sessions WHERE cookie_digest=$1",digest(revoked)).Scan(&sealed);e!=nil{t.Fatal(e)}
 token,e:=h.SignOn.open(sealed);if e!=nil{t.Fatal(e)}
 if e=broker.Revoke(ctx,string(token));e!=nil{t.Fatal(e)}
 deny("upstream revocation",revoked)
 var count int
 if e=store.DB.QueryRowContext(ctx,"SELECT count(*) FROM bg_account_social.sessions WHERE cookie_digest=$1",digest(revoked)).Scan(&count);e!=nil||count!=0{t.Fatal("revoked local credential survived",count,e)}
 loggedOut:=bc05Login(t,h,broker,subject,"198.51.100.236")
 if read(loggedOut).ViewerSeat!=frame.Turn{t.Fatal("wrong logout fixture seat")}
 if e=h.SignOn.Logout(ctx,loggedOut.Value);e!=nil{t.Fatal(e)}
 deny("server logout",loggedOut)
 current:=read(host)
 if current.Sequence!=initial.Sequence||current.Status!=initial.Status||!bytes.Equal(current.PrivateView,initial.PrivateView){t.Fatal("denied operations altered match")}
 w:=request(h,"GET",roomPath+"/chat","",host)
 var chatState struct{Chat ClassicRoomChat}
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&chatState)!=nil||chatState.Chat.RoomID!=room.ID||len(chatState.Chat.Messages)!=0{t.Fatal("chat integrity",w.Code,w.Body.String())}
 var finalCount int
 if e=store.DB.QueryRowContext(ctx,"SELECT count(*) FROM bg_account_social.classic_room_messages WHERE room_id=$1",room.ID).Scan(&finalCount);e!=nil||finalCount!=baselineCount{t.Fatal("denied chat persisted in database",finalCount,e)}
 w=request(h,"POST",roomPath+"/chat",body(map[string]any{"requestId":bc06ActionID(t),"body":"HR8 authorized positive control"}),host)
 if w.Code!=200{t.Fatal("valid chat control",w.Code,w.Body.String())}
 if e=h.Sessions.VerifyRules(ctx,match.ID);e!=nil{t.Fatal(e)}
 w=request(h,"POST",endpoint+"/action",command,actor)
 if w.Code!=200||read(host).Sequence!=initial.Sequence+1{t.Fatal("valid independent credential no longer works",w.Code)}
 t.Log("HR8 SERVER SESSION PASS expiry, upstream revocation, logout, eight protected routes, unchanged state and valid credential control")
}
