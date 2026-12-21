//go:build account420_integration

package social

import("context";"encoding/json";"net/http";"os";"strings";"testing")

func go7ReadHistory(t *testing.T,h *Handler,cookie *http.Cookie)ClassicHistory{
 t.Helper();w:=request(h,"GET","/v1/classic-sessions/history-go","",cookie);if w.Code!=200{t.Fatal("history",w.Code,w.Body.String())}
 var x struct{History ClassicHistory;OnChain,Wager,Rewards bool}
 if e:=json.Unmarshal(w.Body.Bytes(),&x);e!=nil||x.OnChain||x.Wager||x.Rewards||strings.Contains(w.Body.String(),"privateView")||strings.Contains(w.Body.String(),"journal"){t.Fatal("history envelope",e,w.Body.String())}
 return x.History
}
func go7Match(t *testing.T,h ClassicHistory,id string)ClassicHistoryMatch{t.Helper();for _,m:=range h.Matches{if m.ID==id{return m}};t.Fatal("missing match",id);return ClassicHistoryMatch{}}
func TestGO7SocialPostgres(t *testing.T){
 ctx:=context.Background();store,h,a,b,broker:=bg81IsolatedFixture(t,"198.51.100.210");outsider:=bc05Login(t,h,broker,extraThird,"198.51.100.211")
 adapter,e:=NewGoRulesAdapter();if e!=nil{t.Fatal(e)};h.Sessions.Rules=func(game string)ClassicRule{if game=="go"{return adapter};return nil}
 if e=h.Sessions.EnableBots(map[string]ClassicBotPolicies{"go":NewGoBotPolicies()});e!=nil{t.Fatal(e)}
 room:=bc05Create(t,h,a,"go","public",2);code,room:=bc05Change(t,h,b,room.ID,room.Revision,1,"join",nil);if code!=200||room.Status!="ready"{t.Fatal("join",code)}
 match:=bc06Start(t,h,a,room.ID);sessionPath:="/v1/classic-sessions/"+match.ID;chatPath:="/v1/classic-rooms/"+room.ID+"/chat";presence:="/v1/classic-rooms/"+room.ID+"/presence"
 if w:=request(h,"GET","/v1/classic-rooms/"+room.ID,"",outsider);w.Code!=200{t.Fatal("public spectator",w.Code)}
 for _,p:=range []string{sessionPath,chatPath,presence}{if w:=request(h,"GET",p,"",outsider);w.Code!=404{t.Fatal("spectator accessed participant state",p,w.Code)}}
 if w:=bc06Act(t,h,outsider,match.ID,"move",2,map[string]any{"type":"pass"},bc06ActionID(t));w.Code!=404{t.Fatal("spectator mutation",w.Code)}
 msg:=body(map[string]any{"requestId":bc06ActionID(t),"body":"<script>literal</script> GO7 chat"})
 if w:=request(h,"POST",chatPath,msg,outsider);w.Code!=404{t.Fatal("spectator chat",w.Code)}
 if w:=request(h,"GET",chatPath,"");w.Code!=401{t.Fatal("guest chat",w.Code)}
 for _,cookie:=range []*http.Cookie{a,b}{if w:=request(h,"POST",presence,"{}",cookie);w.Code!=200{t.Fatal("presence",w.Code,w.Body.String())}}
 before:=go7Match(t,go7ReadHistory(t,h,a),match.ID);if before.Interrupted==nil||*before.Interrupted{t.Fatal("connected history",before)}
 if _,e=store.DB.Exec("UPDATE bg_account_social.classic_room_presence SET last_seen=clock_timestamp()-interval '21 seconds' WHERE room_id=$1 AND subject=$2",room.ID,memberB);e!=nil{t.Fatal(e)}
 if m:=go7Match(t,go7ReadHistory(t,h,a),match.ID);m.Interrupted==nil||!*m.Interrupted{t.Fatal("interrupted not detected",m)}
 if w:=request(h,"POST",presence,"{}",b);w.Code!=200{t.Fatal("resume lease",w.Code)}
 for i:=0;i<2;i++{if w:=request(h,"POST",chatPath,msg,a);w.Code!=200{t.Fatal("message",w.Code,w.Body.String())}}
 if w:=request(h,"GET",chatPath+"?after=0","",b);w.Code!=200||strings.Count(w.Body.String(),"GO7 chat")!=1{t.Fatal("delivery/deduplication",w.Code,w.Body.String())}
 for _,bad:=range []map[string]any{{"requestId":bc06ActionID(t),"body":strings.Repeat("x",501)},{"requestId":bc06ActionID(t),"body":" "},{"requestId":bc06ActionID(t),"body":"impersonation","sender":memberB}}{if w:=request(h,"POST",chatPath,body(bad),a);w.Code!=400{t.Fatal("moderation/strict input",w.Code)}}
 cmds:=[]struct{cookie *http.Cookie;kind string}{{a,"pass"},{b,"pass"},{a,"accept"},{b,"accept"}}
 var finalID string
 for i,c:=range cmds{finalID=bc06ActionID(t);if w:=bc06Act(t,h,c.cookie,match.ID,"move",int64(i+2),map[string]any{"type":c.kind},finalID);w.Code!=200{t.Fatal("score",i,w.Code,w.Body.String())}}
 if w:=bc06Act(t,h,b,match.ID,"move",5,map[string]any{"type":"accept"},finalID);w.Code!=200{t.Fatal("final command replay",w.Code)}
 ah,bh:=go7ReadHistory(t,h,a),go7ReadHistory(t,h,b);m:=go7Match(t,ah,match.ID)
 if len(ah.Matches)!=1||m.GoReason!="score"||m.Scores[0]!=0||m.Scores[1]!=13||m.WinnerSeat==nil||*m.WinnerSeat!=1||ah.Stats.Completed!=1||ah.Stats.Losses!=1||bh.Stats.Wins!=1||*ah.Stats.Draws!=0||*ah.Stats.NoResults!=0{t.Fatal("authoritative result",ah,bh)}
 path:=sessionPath+"/rematch";nonce:=bc06ActionID(t);code,rematch:=bc16Send(t,h,a,path,nonce,nil)
 if code!=201||!rematch.GoRematch||rematch.Seats[1].Subject!=memberA||rematch.Seats[0].Subject!=memberB||rematch.Seats[0].Controller!="invited"||rematch.Visibility!="private"{t.Fatal("colour alternation",code,rematch)}
 if code,again:=bc16Send(t,h,a,path,nonce,nil);code!=201||again.ID!=rematch.ID{t.Fatal("idempotent rematch",code)}
 if code,_:=bc16Send(t,h,b,path,bc06ActionID(t),nil);code!=409{t.Fatal("duplicate source",code)}
 if w:=request(h,"GET","/v1/classic-rooms/"+rematch.ID,"",outsider);w.Code!=404{t.Fatal("private rematch visible",w.Code)}
 if w:=request(h,"GET","/v1/classic-rooms/"+rematch.ID+"/chat","",b);w.Code!=404{t.Fatal("invitation alone allowed chat",w.Code)}
 h2:=go7ReadHistory(t,h,b);if len(h2.Invitations)!=1||h2.Invitations[0].Seat!=0||h2.Invitations[0].RoomID!=rematch.ID{t.Fatal("seat-zero invitation missing",h2)}
 if code,_:=bc05Change(t,h,a,rematch.ID,rematch.Revision,0,"bot",map[string]any{"difficulty":"easy"});code!=403{t.Fatal("rematch roster mutation",code)}
 code,rematch=bc05Change(t,h,b,rematch.ID,rematch.Revision,0,"accept",nil);if code!=200||rematch.Status!="ready"{t.Fatal("former public opponent consent",code,rematch)}
 next:=bc06Start(t,h,a,rematch.ID);if next.ViewerSeat!=1||next.TurnSeat==nil||*next.TurnSeat!=0{t.Fatal("new colours",next)}
 if w:=bc06Act(t,h,b,next.ID,"move",2,map[string]any{"type":"place","point":180},bc06ActionID(t));w.Code!=200{t.Fatal("black move",w.Code,w.Body.String())}
 if w:=bc06Act(t,h,a,next.ID,"move",3,map[string]any{"type":"resign"},bc06ActionID(t));w.Code!=200{t.Fatal("white resignation",w.Code,w.Body.String())}
 code,third:=bc16Send(t,h,b,"/v1/classic-sessions/"+next.ID+"/rematch",bc06ActionID(t),nil);if code!=201||third.Seats[1].Subject!=memberB||third.Seats[0].Subject!=memberA{t.Fatal("second alternation",code,third)}
 // Ordinary Go challenges keep the mutual-friend policy.
 challenge:="/v1/classic-sessions/challenge-go"
 if code,_:=bc16Send(t,h,a,challenge,bc06ActionID(t),map[string]any{"target":memberB});code!=403{t.Fatal("nonfriend challenge",code)}
 for _,pair:=range [][2]string{{memberA,memberB},{memberB,memberA}}{if e=store.Relationship(ctx,pair[0],pair[1],"follow",true);e!=nil{t.Fatal(e)}}
 nonce=bc06ActionID(t);code,invited:=bc16Send(t,h,a,challenge,nonce,map[string]any{"target":memberB});if code!=201||invited.GoRematch||invited.Seats[1].Controller!="invited"{t.Fatal("challenge",code,invited)}
 if code,again:=bc16Send(t,h,a,challenge,nonce,map[string]any{"target":memberB});code!=201||again.ID!=invited.ID{t.Fatal("challenge replay",code)}
 if e=store.Relationship(ctx,memberB,memberA,"block",true);e!=nil{t.Fatal(e)}
 if w:=request(h,"GET",chatPath,"",a);w.Code!=404{t.Fatal("blocked read",w.Code)}
 if w:=request(h,"POST",chatPath,msg,b);w.Code!=404{t.Fatal("blocked replay",w.Code)}
 if w:=request(h,"POST",presence,"{}",a);w.Code!=404{t.Fatal("blocked presence",w.Code)}
 if x:=go7ReadHistory(t,h,a);len(x.Matches)!=0||len(x.Invitations)!=0{t.Fatal("blocked history or invite",x)}
 if x:=go7ReadHistory(t,h,b);len(x.Matches)!=0||len(x.Invitations)!=0{t.Fatal("blocked counterpart history",x)}
 if code,_:=bc05Change(t,h,b,invited.ID,invited.Revision,1,"accept",nil);code!=403{t.Fatal("blocked invite acceptance",code)}
 if e=store.Relationship(ctx,memberB,memberA,"block",false);e!=nil{t.Fatal(e)}
 for _,pair:=range [][2]string{{memberA,memberB},{memberB,memberA}}{if e=store.Relationship(ctx,pair[0],pair[1],"follow",true);e!=nil{t.Fatal(e)}}
 code,invited=bc05Change(t,h,b,invited.ID,invited.Revision,1,"accept",nil);if code!=200{t.Fatal("accept challenge",code)}
 cycle:=bc06Start(t,h,a,invited.ID)
 // One already-canonical Article 12 witness supplies an actual no-result
 // journal to the new history feature; the frozen GO-3 corpus is unchanged.
 raw,e:=os.ReadFile("../../docs/games/classics/GO-3-fixtures.json");if e!=nil{t.Fatal(e)}
 var corpus struct{Cases []struct{Name string;Actions []GoAction}};if e=json.Unmarshal(raw,&corpus);e!=nil{t.Fatal(e)}
 var actions []GoAction;for _,f:=range corpus.Cases{if f.Name=="official Article 12 long life"{actions=f.Actions;break}};if len(actions)!=34{t.Fatal("missing witness")}
 for i,act:=range actions{cookie:=a;if act.Actor==2{cookie=b};if w:=bc06Act(t,h,cookie,cycle.ID,"move",int64(i+2),goSubmitted{Type:act.Type,Point:act.Point},bc06ActionID(t));w.Code!=200{t.Fatal("cycle journal",i,w.Code,w.Body.String())}}
 ah,bh=go7ReadHistory(t,h,a),go7ReadHistory(t,h,b);m=go7Match(t,ah,cycle.ID)
 if m.GoReason!="no-result"||m.WinnerSeat!=nil||*ah.Stats.NoResults!=1||*ah.Stats.Draws!=0||ah.Stats.Losses!=2||bh.Stats.Wins!=2||ah.Stats.Completed!=3||len(ah.Matches)!=3{t.Fatal("separate no-result",ah,bh)}
 for _,id:=range []string{match.ID,next.ID,cycle.ID}{if e=h.Sessions.VerifyRules(ctx,id);e!=nil{t.Fatal("journal",e)}}
 t.Log("GO7 verified public spectator isolation, private consent, chat, moderation, presence, history, colour alternation, duplicate result prevention and actual no-result")
}
func TestGO7BotColourRematch(t *testing.T){
 store,h,a,_,_:=bg81IsolatedFixture(t,"198.51.100.212");ctx:=context.Background()
 adapter,e:=NewGoRulesAdapter();if e!=nil{t.Fatal(e)};h.Sessions.Rules=func(game string)ClassicRule{if game=="go"{return adapter};return nil}
 if e=h.Sessions.EnableBots(map[string]ClassicBotPolicies{"go":NewGoBotPolicies()});e!=nil{t.Fatal(e)}
 room:=bc05Create(t,h,a,"go","private",2);code,room:=bc05Change(t,h,a,room.ID,room.Revision,1,"bot",map[string]any{"difficulty":"medium"});if code!=200{t.Fatal(code)}
 first:=bc06Start(t,h,a,room.ID);if w:=bc06Act(t,h,a,first.ID,"move",2,map[string]any{"type":"resign"},bc06ActionID(t));w.Code!=200{t.Fatal(w.Code,w.Body.String())}
 code,next:=bc16Send(t,h,a,"/v1/classic-sessions/"+first.ID+"/rematch",bc06ActionID(t),nil);if code!=201||next.Status!="ready"||next.Seats[0].Controller!="bot"||next.Seats[0].Difficulty!="medium"||next.Seats[1].Subject!=memberA{t.Fatal("bot swap",code,next)}
 match:=bc06Start(t,h,a,next.ID);if match.ViewerSeat!=1||match.TurnSeat==nil||*match.TurnSeat!=0{t.Fatal("bot black",match)}
 if _,e=store.DB.Exec("UPDATE bg_account_social.classic_sessions SET updated_at=clock_timestamp()-interval '2 seconds' WHERE id=$1",match.ID);e!=nil{t.Fatal(e)}
 if _,e=h.Sessions.SweepGoBots(ctx);e!=nil{t.Fatal(e)}
 v,e:=h.Sessions.Get(ctx,memberA,match.ID);if e!=nil||v.Sequence!=2||v.TurnSeat==nil||*v.TurnSeat!=1{t.Fatal("alternating bot schedule",v,e)}
 if e=h.Sessions.VerifyRules(ctx,match.ID);e!=nil{t.Fatal(e)}
}
