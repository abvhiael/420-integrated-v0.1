//go:build account420_integration

package social

import (
 "context"
 "encoding/json"
 "net/http"
 "strings"
 "sync"
 "testing"
)

func TestBG75BGameplayIntegrity(t *testing.T){
 store,h,a,b,broker:=bg73Fixture(t,"198.51.100.239")
 outsider:=bc05Login(t,h,broker,extraThird,"198.51.100.240")
 ctx:=context.Background()
 r:=bg73Room(t,h,a,"match-3","public")
 code,r:=bc05Change(t,h,b,r.ID,r.Revision,1,"join",nil);if code!=200{t.Fatal("join",code)}
 s:=bc06Start(t,h,a,r.ID)
 path:="/v1/classic-sessions/"+s.ID
 cookies:=[]*http.Cookie{a,b}
 actor,peer:=cookies[*s.TurnSeat],cookies[1-*s.TurnSeat]
 legal:=bg73Actions(t,h,actor,s);if len(legal)==0{t.Fatal("missing opening actions")}
 move:=legal[0]
 expect:=func(label string,want int,got int){t.Helper();if got!=want{t.Fatalf("%s: expected %d got %d",label,want,got)}}
 act:=func(c *http.Cookie,seq int64,m any,id string)int{return bc06Act(t,h,c,s.ID,"move",seq,m,id).Code}
 reject:=func(label string,m any){t.Helper();expect(label,400,act(actor,s.Sequence+1,m,bc06ActionID(t)))}
 expect("outsider",404,act(outsider,2,move,bc06ActionID(t)))
 expect("out of turn",403,act(peer,2,move,bc06ActionID(t)))
 expect("future sequence",409,act(actor,3,move,bc06ActionID(t)))
 for _,raw:=range []string{
  `{"type":"roll","dice":[6,6]}`,`{"type":"roll","seed":"forged"}`,`{"type":"roll","counter":0}`,
  `{"type":"move","move":{"from":23,"to":17,"die":7}}`,
  `{"type":"move","move":{"from":99,"to":0,"die":1}}`,
  `{"type":"move","move":{"from":23,"to":-2,"die":6}}`,
  `{"type":"double"}`,`{"type":"take"}`,`{"type":"drop"}`,`{"type":"double","value":64}`,
  `{"type":"finish","winner":0,"scores":[999,0]}`,`{"type":"move","scores":[999,0]}`,
 }{reject(raw,json.RawMessage(raw))}
 for _,extra:=range []string{`"winnerSeat":0`,`"scores":[99,0]`,`"bot":true`,`"actorSeat":1`,`"wager":true`,`"onChain":true`,`"payment":"420"`}{
  payload:=`{"requestId":"`+bc06ActionID(t)+`","expectedSequence":2,"action":"move","move":`+string(move)+`,`+extra+`}`
  expect(extra,400,request(h,"POST",path+"/action",payload,actor).Code)
 }
 for _,bad:=range []string{"{",strings.Repeat(" ",4097),`{"requestId":"bad","action":"move","expectedSequence":2}`}{
  expect("malformed or oversized",400,request(h,"POST",path+"/action",bad,actor).Code)
 }
 var seed string
 if e:=store.DB.QueryRow("SELECT seed_hex FROM bg_account_social.classic_rule_genesis WHERE session_id=$1",s.ID).Scan(&seed);e!=nil||len(seed)!=64{t.Fatal("private genesis",e)}
 for _,endpoint:=range []string{path,path+"/backgammon-actions",path+"/backgammon-players",path+"/events?after=0","/v1/classic-sessions"}{
  for _,c:=range cookies{
   w:=request(h,"GET",endpoint,"",c)
   if w.Code!=200||strings.Contains(w.Body.String(),seed)||strings.Contains(w.Body.String(),`"seed"`)||strings.Contains(w.Body.String(),`"counter"`){t.Fatal("private random material leaked",endpoint,w.Code)}
   var flags map[string]json.RawMessage
   if json.Unmarshal(w.Body.Bytes(),&flags)!=nil{t.Fatal("invalid envelope")}
   for _,key:=range []string{"onChain","wager","rewards"}{if string(flags[key])!="false"{t.Fatal("economic authority",key,endpoint)}}
  }
 }
 unchanged:=bg73Read(t,h,a,s.ID)
 if unchanged.Sequence!=1||string(unchanged.PrivateView)!=string(s.PrivateView){t.Fatal("rejected action mutated opening")}
 id:=bc06ActionID(t)
 var wg sync.WaitGroup
 results:=make(chan int,4)
 for i:=0;i<4;i++{wg.Add(1);go func(){defer wg.Done();results<-act(actor,2,move,id)}()}
 wg.Wait();close(results);for status:=range results{expect("exact duplicate",200,status)}
 next:=bg73Read(t,h,a,s.ID);if next.Sequence!=2{t.Fatal("duplicate committed twice",next.Sequence)}
 expect("altered retry",409,bc06Act(t,h,actor,s.ID,"resign",2,nil,id).Code)
 expect("foreign retry",409,act(peer,2,move,id))
 expect("stale sequence",409,act(actor,2,move,bc06ActionID(t)))
 // Competing distinct commands at the next authoritative sequence.
 actor=cookies[*next.TurnSeat];legal=bg73Actions(t,h,actor,next);if len(legal)==0{t.Fatal("next legal")}
 results=make(chan int,2)
 for i:=0;i<2;i++{requestID:=bc06ActionID(t);wg.Add(1);go func(){defer wg.Done();results<-act(actor,3,legal[0],requestID)}()}
 wg.Wait();close(results);ok,conflict:=0,0;for status:=range results{if status==200{ok++}else if status==409{conflict++}else{t.Fatal("competing command",status)}}
 if ok!=1||conflict!=1{t.Fatal("concurrent command acceptance",ok,conflict)}
 next=bg73Read(t,h,a,s.ID)
 if next.Sequence!=3{t.Fatal("sequence",next.Sequence)}
 expect("resign",200,bc06Act(t,h,a,s.ID,"resign",4,nil,bc06ActionID(t)).Code)
 terminal:=bg73Read(t,h,a,s.ID)
 if terminal.Status!="resigned"||terminal.WinnerSeat==nil||*terminal.WinnerSeat!=1{t.Fatal("terminal authority",terminal)}
 expect("post-terminal",409,act(a,5,move,bc06ActionID(t)))
 if e:=h.Sessions.VerifyRules(ctx,s.ID);e!=nil{t.Fatal(e)}
 // Advance a real human/bot match to the computer's turn without modifying state.
 botRoom:=bg73Room(t,h,a,"single","private")
 code,botRoom=bc05Change(t,h,a,botRoom.ID,botRoom.Revision,1,"bot",map[string]any{"difficulty":"easy"});if code!=200{t.Fatal("bot seat",code)}
 bot:=bc06Start(t,h,a,botRoom.ID)
 for i:=0;i<8&&*bot.TurnSeat==0;i++{actions:=bg73Actions(t,h,a,bot);if len(actions)==0{t.Fatal("human move")};bot=bg73Move(t,h,a,bot,actions[0])}
 if bot.TurnSeat==nil||*bot.TurnSeat!=1{t.Fatal("bot turn unavailable")}
 expect("client bot action",403,bc06Act(t,h,a,bot.ID,"move",bot.Sequence+1,json.RawMessage(`{"type":"roll"}`),bc06ActionID(t)).Code)
 if got:=bg73Read(t,h,a,bot.ID);got.Sequence!=bot.Sequence{t.Fatal("client advanced bot")}
 ran,e:=h.Sessions.RunBotTurn(ctx,bot.ID);if e!=nil||!ran{t.Fatal("authoritative bot control",e)}
 if got:=bg73Read(t,h,a,bot.ID);got.Sequence!=bot.Sequence+1{t.Fatal("bot sequence")}
 t.Log("BG75B gameplay integrity passed: unauthorized commands, forged outcomes, cube and checker rules, sequence, concurrency, idempotency, terminal, seed, request bounds and economic flags")
}

func TestBG75BBackgammonChatSecurity(t *testing.T){
 store,h,a,b,broker:=bg73Fixture(t,"198.51.100.241")
 outsider:=bc05Login(t,h,broker,extraThird,"198.51.100.242")
 ctx:=context.Background()
 r:=bg73Room(t,h,a,"single","public")
 code,r:=bc05Change(t,h,b,r.ID,r.Revision,1,"join",nil);if code!=200{t.Fatal("join",code)}
 _=bc06Start(t,h,a,r.ID)
 other:=bg73Room(t,h,a,"single","private")
 path:="/v1/classic-rooms/"+r.ID+"/chat"
 otherPath:="/v1/classic-rooms/"+other.ID+"/chat"
 id:=bc06ActionID(t)
 literal:="<script>alert(1)</script> <img src=x onerror=alert(1)> ' OR 1=1 --"
 payload:=body(map[string]any{"requestId":id,"body":literal})
 expect:=func(label,method,p,data string,status int,cookies ...*http.Cookie){
  t.Helper();w:=request(h,method,p,data,cookies...);if w.Code!=status{t.Fatalf("%s expected %d got %d: %s",label,status,w.Code,w.Body.String())}
 }
 for _,method:=range []string{"GET","POST"}{
  data:="";if method=="POST"{data=payload}
  expect("guest",method,path,data,401)
  expect("nonparticipant",method,path,data,404,outsider)
  expect("cross-room",method,otherPath,data,404,b)
 }
 expect("sender injection","POST",path,body(map[string]any{"requestId":id,"body":"forged","sender":memberB}),400,a)
 for _,bad:=range []string{"{",strings.Repeat(" ",4097),body(map[string]any{"requestId":id,"body":strings.Repeat("x",501)}),body(map[string]any{"requestId":id,"body":" "}),body(map[string]any{"requestId":"invalid","body":"x"})}{
  expect("malformed or oversized","POST",path,bad,400,a)
 }
 var wg sync.WaitGroup;results:=make(chan int,4)
 for i:=0;i<4;i++{wg.Add(1);go func(){defer wg.Done();results<-request(h,"POST",path,payload,a).Code}()}
 wg.Wait();close(results);for status:=range results{if status!=200{t.Fatal("concurrent chat retry",status)}}
 expect("altered request id","POST",path,body(map[string]any{"requestId":id,"body":"changed"}),409,a)
 read:=func(c *http.Cookie,p string)ClassicRoomChat{t.Helper();w:=request(h,"GET",p,"",c);var v struct{Chat ClassicRoomChat;OnChain,Wager,Rewards bool};if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&v)!=nil||v.OnChain||v.Wager||v.Rewards{t.Fatal("chat projection",w.Code,w.Body.String())};return v.Chat}
 page:=read(b,path)
 if len(page.Messages)!=1||page.Messages[0].Body!=literal||page.Messages[0].Sender!=memberA||page.Messages[0].RequestID!=id{t.Fatal("literal storage or duplicate failure",page)}
 if len(read(a,otherPath).Messages)!=0{t.Fatal("cross-room leakage")}
 if e:=store.Relationship(ctx,memberB,memberA,"block",true);e!=nil{t.Fatal(e)}
 for _,c:=range []*http.Cookie{a,b}{expect("blocked history","GET",path,"",404,c);expect("blocked submit","POST",path,payload,404,c)}
 if e:=store.Relationship(ctx,memberB,memberA,"block",false);e!=nil{t.Fatal(e)}
 // Reset only the fixture's chat window, then exhaust the real subject quota.
 if _,e:=store.DB.Exec("DELETE FROM bg_account_social.rate_buckets WHERE principal_digest=$1 AND action='classic-chat'",bg73Digest(h,memberA));e!=nil{t.Fatal(e)}
 for i:=0;i<60;i++{expect("bounded chat quota","POST",path,payload,200,a)}
 expect("rate limited","POST",path,payload,429,a)
 expect("cross-room rate limit","POST",otherPath,payload,429,a)
 if len(read(b,path).Messages)!=1{t.Fatal("rate-limited retries mutated history")}
 // Revoke through the actual logout endpoint; old cookie must not read history.
 expect("logout","POST","/auth/logout","{}",200,b)
 expect("revoked history","GET",path,"",401,b)
 expect("revoked submission","POST",path,payload,401,b)
 t.Log("BG75B Backgammon chat security passed: membership, impersonation, isolation, block, literal injection payload, bounds, concurrency, subject quota and revocation")
}
