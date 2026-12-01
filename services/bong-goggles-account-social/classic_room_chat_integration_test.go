//go:build account420_integration

package social

import (
 "context"
 "encoding/json"
 "net/http"
 "strings"
 "testing"
)

func TestBC10RoomChatAuthorizationIsolationReplayAndRecovery(t *testing.T) {
 store,h,a,b:=bc06Fixture(t,"198.51.100.132")
 room:=bc06Room(t,h,a,b)
 t.Cleanup(func(){if _,e:=store.DB.Exec("DELETE FROM bg_account_social.classic_room_chat WHERE room_id=$1",room.ID);e!=nil{t.Errorf("chat cleanup: %v",e)}})
 endpoint:="/v1/classic-rooms/"+room.ID+"/chat"
 if w:=request(h,"GET",endpoint,"",a);w.Code!=404{t.Fatal("implicit activation",w.Code)}
 if e:=h.EnableClassicCommunications();e!=nil{t.Fatal(e)}
 if w:=request(h,"GET",endpoint,"");w.Code!=401{t.Fatal("anonymous access",w.Code)}
 if w:=request(h,"GET",endpoint,"",&http.Cookie{Name:sessionCookieName,Value:"forged"});w.Code!=401{t.Fatal("forged session",w.Code)}
 other:=bc05Create(t,h,a,"chess","public",2)
 isolated:="/v1/classic-rooms/"+other.ID+"/chat"
 id:=bc06ActionID(t)
 payload:=body(map[string]any{"text":"<script>literal</script>","requestId":id})
 for _,method:=range []string{"GET","POST"}{
  data:="";if method=="POST"{data=payload}
  if w:=request(h,method,isolated,data,b);w.Code!=404{t.Fatal("cross-room access",method,w.Code)}
 }
 for _,bad:=range []string{
  body(map[string]any{"text":" ","requestId":id}),
  body(map[string]any{"text":strings.Repeat("é",281),"requestId":id}),
  body(map[string]any{"text":"bad\x00text","requestId":id}),
  body(map[string]any{"text":"hello","requestId":"invalid"}),
  body(map[string]any{"text":"hello","requestId":id,"subject":memberB}),
 }{if w:=request(h,"POST",endpoint,bad,a);w.Code!=400{t.Fatal("invalid message accepted",w.Code)}}
 for i:=0;i<2;i++{if w:=request(h,"POST",endpoint,payload,a);w.Code!=200{t.Fatal("send/retry",w.Code,w.Body.String())}}
 if w:=request(h,"POST",endpoint,body(map[string]any{"text":"changed","requestId":id}),a);w.Code!=409{t.Fatal("changed replay",w.Code)}
 check:=func(handler *Handler){
  t.Helper()
  w:=request(handler,"GET",endpoint,"",b)
  var v struct{RoomID string;Messages []ClassicChatMessage;OnChain,Wager,Rewards bool}
  if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&v)!=nil||v.RoomID!=room.ID||len(v.Messages)!=1||v.Messages[0].ID!=id||v.Messages[0].Seat!=0||v.Messages[0].Text!="<script>literal</script>"||v.OnChain||v.Wager||v.Rewards{t.Fatal("participant projection/replay",w.Code,w.Body.String())}
  if strings.Contains(w.Body.String(),memberA)||strings.Contains(w.Body.String(),memberB){t.Fatal("identity leak")}
 }
 check(h)
 resumed:=*h
 fresh,e:=NewClassicRooms(store);if e!=nil{t.Fatal(e)}
 resumed.Rooms=fresh
 check(&resumed)
 if w:=request(h,"GET",isolated,"",a);w.Code!=200||!strings.Contains(w.Body.String(),"\"messages\":[]"){t.Fatal("room history leakage",w.Code,w.Body.String())}
 if e=store.Relationship(context.Background(),memberB,memberA,"block",true);e!=nil{t.Fatal(e)}
 defer store.Relationship(context.Background(),memberB,memberA,"block",false)
 if w:=request(h,"GET",endpoint,"",a);w.Code!=404{t.Fatal("blocked read",w.Code)}
 if w:=request(h,"POST",endpoint,payload,b);w.Code!=404{t.Fatal("blocked write",w.Code)}
 if e=store.Relationship(context.Background(),memberB,memberA,"block",false);e!=nil{t.Fatal(e)}
 check(&resumed)
}
