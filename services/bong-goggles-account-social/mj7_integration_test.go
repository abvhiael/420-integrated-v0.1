//go:build account420_integration

package social

import (
 "bytes"
 "context"
 "encoding/json"
 "net/http"
 "strings"
 "testing"
 mj "github.com/420integrated/420-integrated/services/bong-goggles-account-social/mahjongwall"
)
func mj7Fixture(t *testing.T)(*Store,*Handler,[]string,[]*http.Cookie){
 t.Helper();store,h,_,ids,cookies:=mjFixture(t)
 sessions,e:=NewClassicSessions(store,h.Rooms,nil);if e!=nil{t.Fatal(e)};if e=h.EnableClassicSessions(sessions);e!=nil{t.Fatal(e)};if e=h.EnableClassicCommunications();e!=nil{t.Fatal(e)}
 return store,h,ids,cookies
}
func mj7Code(t *testing.T,h *Handler,method,path,payload string,cookie *http.Cookie,want int)[]byte{
 t.Helper();w:=request(h,method,path,payload,cookie);if w.Code!=want{t.Fatalf("%s %s status=%d want=%d %s",method,path,w.Code,want,w.Body.String())};return w.Body.Bytes()
}
func mj7History(t *testing.T,h *Handler,id string,c *http.Cookie)MahjongSocialHistory{
 t.Helper();raw:=mj7Code(t,h,"GET",mjTestBase+"/"+id+"/history","",c,200)
 for _,key:=range []string{`"wall":`,`"hand":`,`"responses":`,`"command":`,`"winningId":`}{if bytes.Contains(raw,[]byte(key)){t.Fatal("private field",key)}}
 var r struct{History MahjongSocialHistory};if e:=json.Unmarshal(raw,&r);e!=nil{t.Fatal(e)};return r.History
}
func TestMJ7RoomChatRematch(t *testing.T){
 store,h,ids,c:=mj7Fixture(t);ctx:=context.Background()
 mj7Code(t,h,"POST","/v1/classic-rooms",body(map[string]any{"gameId":"mahjong","visibility":"public","seatCount":3}),c[0],400)
 private:=bc05Create(t,h,c[0],"mahjong","private",4)
 p:="/v1/classic-rooms/"+private.ID
 mj7Code(t,h,"GET",p,"",c[4],404)
 if e:=store.Relationship(ctx,ids[0],ids[1],"follow",true);e!=nil{t.Fatal(e)};if e:=store.Relationship(ctx,ids[1],ids[0],"follow",true);e!=nil{t.Fatal(e)}
 code,r:=bc05Change(t,h,c[0],private.ID,private.Revision,1,"invite",map[string]any{"target":ids[1]});if code!=200{t.Fatal("invite",code)}
 mj7Code(t,h,"GET",p+"/chat","",c[1],404)
 code,r=bc05Change(t,h,c[1],r.ID,r.Revision,1,"accept",nil);if code!=200{t.Fatal("accept",code)}
 code,r=bc05Change(t,h,c[1],r.ID,r.Revision,1,"leave",nil);if code!=200{t.Fatal("leave",code)}
 code,_=bc05Change(t,h,c[0],r.ID,r.Revision,0,"cancel-room",nil);if code!=200{t.Fatal("close",code)}
 room:=mjRoom(t,h,c,2);path:="/v1/classic-rooms/"+room.ID
 var list struct{Rooms []ClassicRoom};if e:=json.Unmarshal(mj7Code(t,h,"GET",mjTestBase+"/rooms","",c[4],200),&list);e!=nil{t.Fatal(e)};found:=false;for _,x:=range list.Rooms{if x.GameID!="mahjong"||x.ID==private.ID{t.Fatal("discovery leak")};if x.ID==room.ID{found=true}};if !found{t.Fatal("public discovery")}
 av:=mjTestBase+"/rooms/"+room.ID+"/people";mj7Code(t,h,"POST",av,`{"avatar":12}`,c[1],200);mj7Code(t,h,"POST",av,`{"avatar":17}`,c[1],400);mj7Code(t,h,"GET",av,"",c[4],404)
 chat:=path+"/chat";payload:=body(map[string]any{"requestId":bc06ActionID(t),"body":"<b>private room message</b>"})
 mj7Code(t,h,"POST",chat,payload,c[1],200);mj7Code(t,h,"POST",chat,payload,c[1],200);mj7Code(t,h,"GET",chat,"",c[4],404)
 mj7Code(t,h,"POST",chat,body(map[string]any{"requestId":bc06ActionID(t),"body":strings.Repeat("x",501)}),c[0],400)
 var page struct{Chat ClassicRoomChat};if e:=json.Unmarshal(mj7Code(t,h,"GET",chat+"?after=0","",c[0],200),&page);e!=nil{t.Fatal(e)};if len(page.Chat.Messages)!=1||page.Chat.Messages[0].Sender!=ids[1]||page.Chat.Messages[0].CreatedAt.IsZero(){t.Fatal("chat authority",page)}
 mj7Code(t,h,"POST",mjTestBase,body(map[string]string{"roomId":room.ID}),c[1],404)
 v:=mjResponse(t,request(h,"POST",mjTestBase,body(map[string]string{"roomId":room.ID}),c[0]),201)
 h1:=mj7History(t,h,v.ID,c[1]);if len(h1.Participants)!=4||h1.Participants[1].Avatar!=12||h1.Participants[1].Subject!=ids[1]{t.Fatal("participant metadata")}
 mj7Code(t,h,"GET",mjTestBase+"/"+v.ID+"/history","",c[4],404)
 mj7Code(t,h,"POST",mjTestBase+"/"+v.ID+"/rematch",body(map[string]string{"requestId":bc06ActionID(t)}),c[0],409)
 active:=bc05Read(t,mj7Code(t,h,"GET",path,"",c[0],200));if code,_=bc05Change(t,h,c[4],room.ID,active.Revision,1,"join",nil);code!=409{t.Fatal("active admission",code)}
 if e:=store.Relationship(ctx,ids[0],ids[1],"block",true);e!=nil{t.Fatal(e)};mj7Code(t,h,"GET",chat,"",c[1],404);if e:=store.Relationship(ctx,ids[0],ids[1],"block",false);e!=nil{t.Fatal(e)}
 old:=mjReadRaw(t,store.DB,v.ID);ab:=mjTestBase+"/"+v.ID+"/abandon"
 mj7Code(t,h,"POST",ab,"{}",c[4],404);mj7Code(t,h,"POST",ab,"{}",c[0],200);mj7Code(t,h,"POST",ab,"{}",c[0],200)
 h1=mj7History(t,h,v.ID,c[1]);if h1.Status=="abandoned"||h1.AbandonVotes!=1{t.Fatal("unilateral abandonment")}
 mj7Code(t,h,"POST",ab,"{}",c[1],200);h1=mj7History(t,h,v.ID,c[0]);if h1.Status!="abandoned"||h1.AbandonVotes!=2{t.Fatal("abandonment",h1.Status)}
 after:=mjReadRaw(t,store.DB,v.ID);x,_:=json.Marshal(old);y,_:=json.Marshal(after);if !bytes.Equal(x,y){t.Fatal("abandonment altered frozen state")}
 req:=body(map[string]string{"requestId":bc06ActionID(t)});rematch:=mjTestBase+"/"+v.ID+"/rematch"
 newRoom:=bc05Read(t,mj7Code(t,h,"POST",rematch,req,c[0],201));same:=bc05Read(t,mj7Code(t,h,"POST",rematch,req,c[0],201));if newRoom.ID!=same.ID||newRoom.ID==room.ID||!newRoom.MahjongRematch||newRoom.Seats[1].Controller!="invited"{t.Fatal("rematch identity")}
 if code,_=bc05Change(t,h,c[0],newRoom.ID,newRoom.Revision,2,"clear-bot",nil);code!=403{t.Fatal("roster substitution",code)}
 // Prior opponents need no new friendship; original roster plus consent authorizes the invitation.
 code,newRoom=bc05Change(t,h,c[1],newRoom.ID,newRoom.Revision,1,"accept",nil);if code!=200||newRoom.Status!="ready"{t.Fatal("rematch consent",code)}
 fresh:=mjResponse(t,request(h,"POST",mjTestBase,body(map[string]string{"roomId":newRoom.ID}),c[0]),201)
 if fresh.ID==v.ID||fresh.Revision!=1||fresh.State.HandNumber!=1{t.Fatal("fresh match")}
 if mj7History(t,h,v.ID,c[0]).Status!="abandoned"{t.Fatal("prior history lost")}
 var stats struct{Statistics MahjongStatistics};if e:=json.Unmarshal(mj7Code(t,h,"GET",mjTestBase+"/statistics","",c[0],200),&stats);e!=nil||stats.Statistics.Abandoned!=1||stats.Statistics.Completed!=0{t.Fatal("statistics",e,stats)}
 t.Log("MJ7 ROOM CHAT REMATCH PASS")
}
func TestMJ7CompleteStatistics(t *testing.T){
 store,h,ids,c:=mj7Fixture(t);ctx:=context.Background();v:=mjStart(t,h,c,1)
 for step:=0;step<20000;step++{
  raw:=mjReadRaw(t,store.DB,v.ID)
  if raw.Phase=="complete"{
   hist:=mj7History(t,h,v.ID,c[0]);if hist.Status!="complete"||len(hist.Hands)!=len(raw.History)||len(hist.Scores)!=4||len(hist.Placements)!=4||hist.DurationSeconds<0{t.Fatal("complete history")}
   stats,e:=h.Mahjong.Statistics(ctx,ids[0]);if e!=nil||stats.Completed!=1||stats.Wins+stats.Losses+stats.Draws!=1{t.Fatal("completed statistics",e,stats)}
   var wins,draws int;for _,record:=range raw.History{if record.Result.Winner==nil{draws++}else if *record.Result.Winner==0{wins++}};if stats.HandWins!=wins||stats.HandDraws!=draws{t.Fatal("hand statistics")}
   t.Logf("MJ7 COMPLETED HISTORY PASS hands=%d handWins=%d draws=%d",len(hist.Hands),wins,draws);return
  }
  view,e:=h.Mahjong.Get(ctx,ids[0],v.ID);if e!=nil{t.Fatal(e)}
  if raw.Phase=="between-hands"{_,e=h.Mahjong.Act(ctx,ids[0],v.ID,MahjongAction{RequestID:bc06ActionID(t),ExpectedRevision:view.Revision,HandNumber:raw.HandNumber,Action:"next"});if e!=nil{t.Fatal(e)};continue}
  if len(view.State.Actions)>0{cmd,e:=mj.ChooseComputer(view.State,"medium");if e!=nil{t.Fatal(e)};if _,e=h.Mahjong.Act(ctx,ids[0],v.ID,mjAction(t,view,cmd));e!=nil{t.Fatal(e)}}else{mjDue(t,store.DB,v.ID,false);if e=h.Mahjong.sweepOne(ctx,v.ID);e!=nil{t.Fatal(e)}}
 };t.Fatal("match did not finish")
}
