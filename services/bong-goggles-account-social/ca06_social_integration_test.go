//go:build account420_integration

package social

import (
 "context"
 "encoding/json"
 "testing"
)

func TestCA06RoomChatAndHistory(t *testing.T){
 store,h,_,ids,cookies:=ca05Fixture(t)
 if e:=h.EnableClassicCommunications();e!=nil{t.Fatal(e)}
 r:=ca05Room(t,h,cookies,2,2)
 endpoint:="/v1/classic-rooms/"+r.ID+"/chat"
 payload:=body(map[string]any{"requestId":bc06ActionID(t),"body":"<b>room message</b>"})
 if w:=request(h,"POST",endpoint,payload,cookies[0]);w.Code!=200{t.Fatal("send",w.Code,w.Body.String())}
 if w:=request(h,"POST",endpoint,payload,cookies[0]);w.Code!=200{t.Fatal("retry",w.Code)}
 w:=request(h,"GET",endpoint,"",cookies[1]);var result struct{Chat ClassicRoomChat}
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&result)!=nil||len(result.Chat.Messages)!=1||result.Chat.Messages[0].Body!="<b>room message</b>"{t.Fatal("chat",w.Code,w.Body.String())}
 if w:=request(h,"GET",endpoint,"",cookies[4]);w.Code!=404{t.Fatal("outsider chat",w.Code)}
 if e:=store.Relationship(context.Background(),ids[1],ids[0],"block",true);e!=nil{t.Fatal(e)}
 if w:=request(h,"GET",endpoint,"",cookies[0]);w.Code!=404{t.Fatal("blocked chat",w.Code)}
 if w:=request(h,"GET",ca05Base+"/history","");w.Code!=401{t.Fatal("anonymous history",w.Code)}
 w=request(h,"GET",ca05Base+"/history","",cookies[4]);var history struct{History []CanastaHistoryEntry}
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&history)!=nil||len(history.History)!=0{t.Fatal("empty history",w.Code,w.Body.String())}
}
