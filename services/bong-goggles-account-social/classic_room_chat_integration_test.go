//go:build account420_integration

package social

import (
 "context"
 "encoding/json"
 "errors"
 "net/http"
 "strings"
 "sync"
 "testing"
)

func TestBG71RoomChatAcceptanceAndSecurity(t *testing.T){
 store,h,a,b:=bc06Fixture(t,"198.51.100.223")
 room:=bc06Room(t,h,a,b)
 other:=bc05Create(t,h,a,"backgammon","private",2)
 endpoint:="/v1/classic-rooms/"+room.ID+"/chat"
 id:=bc06ActionID(t)
 payload:=body(map[string]any{"requestId":id,"body":"<script>alert(1)</script> ' SQL"})
 if w:=request(h,"POST",endpoint,payload,a);w.Code!=404{t.Fatal("implicit activation",w.Code)}
 if e:=h.EnableClassicCommunications();e!=nil{t.Fatal(e)}
 if w:=request(h,"GET",endpoint,"");w.Code!=401{t.Fatal("guest read",w.Code)}
 if w:=request(h,"POST",endpoint,payload,&http.Cookie{Name:sessionCookieName,Value:"forged"});w.Code!=401{t.Fatal("forged authentication",w.Code)}
 if w:=request(h,"GET","/v1/classic-rooms/"+other.ID+"/chat","",b);w.Code!=404{t.Fatal("cross-room read",w.Code)}
 if w:=request(h,"POST","/v1/classic-rooms/"+other.ID+"/chat",payload,b);w.Code!=404{t.Fatal("cross-room write",w.Code)}
 for _,bad:=range []string{body(map[string]any{"requestId":id,"body":"hello","sender":memberB}),body(map[string]any{"requestId":id,"body":strings.Repeat("x",501)}),body(map[string]any{"requestId":id,"body":" "}),body(map[string]any{"requestId":"bad","body":"hello"}),"{invalid"}{
  if w:=request(h,"POST",endpoint,bad,a);w.Code!=400{t.Fatal("bad message accepted",w.Code)}
 }
 var wg sync.WaitGroup
 codes:=make(chan int,4)
 for i:=0;i<4;i++{wg.Add(1);go func(){defer wg.Done();codes<-request(h,"POST",endpoint,payload,a).Code}()}
 wg.Wait();close(codes);for code:=range codes{if code!=200{t.Fatal("duplicate delivery",code)}}
 if w:=request(h,"POST",endpoint,body(map[string]any{"requestId":id,"body":"changed"}),a);w.Code!=409{t.Fatal("changed replay",w.Code)}
 read:=func(handler *Handler,cookie *http.Cookie,after string)ClassicRoomChat{
  w:=request(handler,"GET",endpoint+"?after="+after,"",cookie);if w.Code!=200{t.Fatal("history",w.Code,w.Body.String())}
  var result struct{Chat ClassicRoomChat;OnChain,Wager,Rewards,Playable bool}
  if e:=json.Unmarshal(w.Body.Bytes(),&result);e!=nil{t.Fatal(e)}
  if result.OnChain||result.Wager||result.Rewards||result.Playable||result.Chat.RoomID!=room.ID{t.Fatal("invalid authority")}
  return result.Chat
 }
 page:=read(h,b,"0")
 if len(page.Messages)!=1||page.Messages[0].Sender!=memberA||page.Messages[0].RequestID!=id||page.Messages[0].Sequence!=1||page.Messages[0].Body!="<script>alert(1)</script> ' SQL"{t.Fatal("message identity or deduplication",page)}
 for i:=0;i<51;i++{if w:=request(h,"POST",endpoint,body(map[string]any{"requestId":bc06ActionID(t),"body":"page"}),b);w.Code!=200{t.Fatal("pagination fixture",i,w.Code)}}
 page=read(h,a,"0");if len(page.Messages)!=50||!page.HasMore||page.Messages[49].Sequence!=50{t.Fatal("page bounds",page)}
 resumed:=*h
 rooms,e:=NewClassicRooms(store);if e!=nil{t.Fatal(e)};resumed.Rooms=rooms
 page=read(&resumed,b,"50");if len(page.Messages)!=2||page.HasMore||page.Messages[0].Sequence!=51||page.Messages[1].Sequence!=52{t.Fatal("durable cursor recovery",page)}
 if w:=request(h,"GET",endpoint+"?after=0&sender="+memberB,"",a);w.Code!=400{t.Fatal("query impersonation",w.Code)}
 if e=store.Relationship(context.Background(),memberB,memberA,"block",true);e!=nil{t.Fatal(e)}
 if w:=request(h,"GET",endpoint,"",a);w.Code!=404{t.Fatal("blocked history",w.Code)}
 if w:=request(h,"POST",endpoint,payload,b);w.Code!=404{t.Fatal("blocked replay",w.Code)}
 if e=store.Relationship(context.Background(),memberB,memberA,"block",false);e!=nil{t.Fatal(e)}
 if w:=request(h,"GET",endpoint+"?after=-1","",a);w.Code!=400{t.Fatal("negative cursor",w.Code)}
}

func TestBG71ChatRestrictedRole(t *testing.T){
 store,_,_,_:=bc06Fixture(t,"198.51.100.224")
 ctx:=context.Background()
 if e:=store.ReadyClassicRoomChat(ctx);!errors.Is(e,ErrUnavailable){t.Fatal("operator must not qualify",e)}
 tx,e:=store.DB.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)};defer tx.Rollback()
 for _,q:=range []string{"CREATE ROLE bg71_chat_test NOLOGIN","GRANT USAGE ON SCHEMA bg_account_social TO bg71_chat_test","GRANT SELECT,INSERT ON bg_account_social.classic_room_messages TO bg71_chat_test","SET LOCAL ROLE bg71_chat_test"}{if _,e=tx.ExecContext(ctx,q);e!=nil{t.Fatal(e)}}
 var allowed,forbidden bool
 e=tx.QueryRowContext(ctx,"SELECT has_table_privilege(current_user,'bg_account_social.classic_room_messages','SELECT,INSERT'),has_any_column_privilege(current_user,'bg_account_social.classic_room_messages','UPDATE') OR has_table_privilege(current_user,'bg_account_social.classic_room_messages','DELETE') OR has_table_privilege(current_user,'bg_account_social.classic_room_messages','TRUNCATE')").Scan(&allowed,&forbidden)
 if e!=nil||!allowed||forbidden{t.Fatal("restricted role",allowed,forbidden,e)}
}
