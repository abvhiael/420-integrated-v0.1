//go:build account420_integration && fh05_multiplayer

package social

import (
 "bytes"
 "context"
 "encoding/json"
 "net/http"
 "testing"
 "os"
 fh "github.com/420integrated/420-integrated/packages/fivehundred"
)

func TestFH06AuthenticatedCompetitiveLifecycle(t *testing.T){
 if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("PostgreSQL required")}
 store,h,host,peer,broker:=bg81IsolatedFixture(t,"198.51.100.221")
 third:=bc05Login(t,h,broker,extraThird,"198.51.100.222")
 outsider:=bc05Login(t,h,broker,fhOutsider,"198.51.100.224")
 a:=fh05Service(t,store,h);ctx:=context.Background()
 if !h.ClassicCommunicationsEnabled{t.Fatal("fixture communications unavailable")}
 cookies:=[]*http.Cookie{host,nil,third,nil};subjects:=[]string{memberA,memberB,extraThird,fhFourth}
 r:=fh05Public(t,store,h,cookies,5,false,subjects,outsider)
 endpoint:="/v1/classic-rooms/"+r.ID+"/chat"
 msg:=body(map[string]any{"requestId":bc06ActionID(t),"body":"<script>not markup</script> & hello"})
 for i:=0;i<2;i++{if w:=request(h,"POST",endpoint,msg,host);w.Code!=200{t.Fatal("chat",w.Code,w.Body.String())}}
 if w:=request(h,"GET",endpoint,"",outsider);w.Code!=404{t.Fatal("outsider chat",w.Code)}
 if w:=request(h,"GET",endpoint,"");w.Code!=401{t.Fatal("guest chat",w.Code)}
 w:=request(h,"GET",endpoint,"",third);var chat struct{Chat ClassicRoomChat};if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&chat)!=nil||len(chat.Chat.Messages)!=1||chat.Chat.Messages[0].Sender!=memberA{t.Fatal("chat persistence/dedup",w.Code,w.Body.String())}
 var seed [32]byte;seed[0]=35
 m,e:=h.Sessions.startWithSeedSource(ctx,memberA,r.ID,"",func()([32]byte,error){return seed,nil});if e!=nil{t.Fatal(e)}
 expected:=[]fh.Settlement{};completed:=0;commands:=0
 for ;commands<2500&&m.Status=="active";commands++{
  if commands%20==0{bc15AdvanceRateWindow(t,store)}
  seat:=*m.TurnSeat
  if _,e=store.DB.Exec("UPDATE bg_account_social.classic_sessions SET updated_at=clock_timestamp()-interval '2 seconds' WHERE id=$1",m.ID);e!=nil{t.Fatal(e)}
  if seat%2==0{
   v:=fh05Get(t,h,cookies[seat],m.ID);move:=fh05Choose(t,v);w:=bc06Act(t,h,cookies[seat],m.ID,"move",m.Sequence+1,move,bc06ActionID(t));if w.Code!=200{t.Fatal("move",commands,w.Code,w.Body.String())}
  }else{ok,e:=h.Sessions.RunBotTurn(ctx,m.ID);if e!=nil||!ok{t.Fatal("bot",commands,e)}}
  m=fh05Get(t,h,host,m.ID);var v struct{CompletedHands int;LastSettlement *fh.Settlement}
  if json.Unmarshal(m.PrivateView,&v)!=nil{t.Fatal("view")}
  if v.CompletedHands!=completed{if v.CompletedHands!=completed+1||v.LastSettlement==nil{t.Fatal("settlement")};expected=append(expected,*v.LastSettlement);completed++}
 }
 if m.Status!="finished"||completed==0{t.Fatal("full match",m.Status,commands)}
 if e=h.Sessions.VerifyRules(ctx,m.ID);e!=nil{t.Fatal(e)}
 bc15AdvanceRateWindow(t,store)
 read:=func(cookie *http.Cookie)FHHistory{t.Helper();w:=request(h,"GET","/v1/classic-sessions/history-500","",cookie);var v struct{History FHHistory};if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&v)!=nil{t.Fatal("history",w.Code,w.Body.String())};for _,key:=range []string{"\"hands\":","\"kitty\":","\"discards\":","\"seed\":","\"privateView\":"}{if bytes.Contains(w.Body.Bytes(),[]byte(key)){t.Fatal("leak",key)}};return v.History}
 x:=read(host);if len(x.Matches)!=1||x.Stats.Matches!=1||x.Stats.Abandoned!=0||x.Stats.Wins+x.Stats.Losses!=1||len(x.Matches[0].Settlements)!=completed{t.Fatal("match summary",x)}
 if x.Partnerships[extraThird]==nil||x.Partnerships[extraThird].Matches!=1||x.Difficulties["easy"].Matches!=1||x.Difficulties["hard"].Matches!=1||x.Difficulties["medium"].Matches!=0{t.Fatal("partnership/difficulty",x)}
 want:=map[string]FHContractRecord{};for _,s:=range expected{if s.Bidder%2!=0{continue};v:=want[s.Contract];v.Attempted++;if s.Success{v.Made++;v.Points+=s.Points}else{v.Failed++};want[s.Contract]=v}
 for k,v:=range x.Contracts{if *v!=want[k]{t.Fatal("contract",k,*v,want[k])}}
 if y:=read(third);y.Partnerships[memberA]==nil||y.Stats!=x.Stats{t.Fatal("partner summary",y)}
 if y:=read(outsider);len(y.Matches)!=0||y.Stats.Matches!=0{t.Fatal("outsider history",y)}
 if w:=request(h,"GET","/v1/classic-sessions/history-500","");w.Code!=401{t.Fatal("guest history",w.Code)}
 rematch:="/v1/classic-sessions/"+m.ID+"/rematch";rid:=bc06ActionID(t);req:=body(map[string]any{"requestId":rid})
 if w:=request(h,"POST",rematch,req,outsider);w.Code!=404{t.Fatal("outsider rematch",w.Code)}
 w=request(h,"POST",rematch,req,third);if w.Code!=201{t.Fatal("rematch",w.Code,w.Body.String())};next:=bc05Read(t,w.Body.Bytes())
 if next.ID==r.ID||next.Host!=extraThird||next.Seats[0].Subject!=extraThird||next.Seats[2].Subject!=memberA||next.Seats[2].Controller!="invited"||next.Seats[1].Difficulty!="hard"||next.Seats[3].Difficulty!="easy"{t.Fatal("rematch roster",next)}
 if w:=request(h,"POST",rematch,req,third);w.Code!=201||bc05Read(t,w.Body.Bytes()).ID!=next.ID{t.Fatal("rematch retry",w.Code)}
 if w:=request(h,"POST",rematch,body(map[string]any{"requestId":bc06ActionID(t)}),host);w.Code!=409{t.Fatal("second rematch",w.Code)}
 if y:=read(host);len(y.Invitations)!=1||y.Invitations[0].RoomID!=next.ID{t.Fatal("invitation inbox",y)}
 if code,_:=bc05Change(t,h,third,next.ID,next.Revision,2,"bot",map[string]any{"difficulty":"easy"});code!=403{t.Fatal("roster substitution",code)}
 code,next:=bc05Change(t,h,host,next.ID,next.Revision,2,"accept",nil);if code!=200||next.Status!="ready"{t.Fatal("nonfriend consent",code,next)}
 second:=bc06Start(t,h,third,next.ID);if second.ID==m.ID||second.Sequence!=1{t.Fatal("fresh rematch",second)}
 if w:=bc06Act(t,h,host,second.ID,"resign",2,nil,bc06ActionID(t));w.Code!=200{t.Fatal("abandonment",w.Code,w.Body.String())}
 y:=read(host);if len(y.Matches)!=2||y.Stats.Matches!=2||y.Stats.Abandoned!=1||y.Stats.Wins+y.Stats.Losses!=1{t.Fatal("abandonment record",y)}
 for k,v:=range y.Contracts{if *v!=want[k]{t.Fatal("abandoned contract contamination",k)}}
 if e=store.Relationship(ctx,memberA,extraThird,"block",true);e!=nil{t.Fatal(e)}
 if y:=read(host);len(y.Matches)!=0{t.Fatal("blocked history",y)}
 if w:=request(h,"GET",endpoint,"",third);w.Code!=404{t.Fatal("blocked chat",w.Code)}
 if w:=request(h,"POST","/v1/classic-sessions/"+second.ID+"/rematch",req,third);w.Code!=404{t.Fatal("blocked rematch",w.Code)}
 _=a;_ = peer
 t.Logf("FH06 LIFECYCLE PASS commands=%d hands=%d rematch=true abandonment=true chat=true contracts=true blocked=true",commands,completed)
}
