//go:build account420_integration && tb07_multiplayer

package social

import (
 "context"
 "encoding/json"
 "net/http"
 "os"
 "strings"
 "testing"
)

func TestTB08SocialHistoryModeration(t *testing.T){
 if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("disposable PostgreSQL required")}
 store,h,host,peer,broker:=bg81IsolatedFixture(t,"198.51.100.181")
 outsider:=bc05Login(t,h,broker,tb07Outsider,"198.51.100.182")
 a:=tb07Service(t,store,h);ctx:=context.Background()
 room:=tb07Public(t,store,h,[]*http.Cookie{host,peer,nil,nil},3,true,[]string{memberA,memberB,"",""},outsider)
 path:="/v1/classic-rooms/"+room.ID
 history:="/v1/classic-sessions/history-tarabish"
 for _,p:=range []string{path+"/chat",path+"/chat-control"}{
  if w:=request(h,"GET",p,"",outsider);w.Code!=404{t.Fatal("outsider",p,w.Code)}
  if w:=request(h,"GET",p,"");w.Code!=401{t.Fatal("guest",p,w.Code)}
 }
 if w:=request(h,"GET",history,"");w.Code!=401{t.Fatal("guest history",w.Code)}
 message:=body(map[string]any{"requestId":bc06ActionID(t),"body":"<script>literal</script> social conversation"})
 for i:=0;i<2;i++{if w:=request(h,"POST",path+"/chat",message,host);w.Code!=200{t.Fatal("chat send",w.Code,w.Body.String())}}
 if w:=request(h,"GET",path+"/chat","",peer);w.Code!=200||strings.Count(w.Body.String(),"social conversation")!=1{t.Fatal("chat dedup",w.Code,w.Body.String())}
 report:=body(map[string]any{"action":"report","sequence":1,"reason":"table-talk"})
 if w:=request(h,"POST",path+"/chat-control",report,host);w.Code!=400{t.Fatal("self report",w.Code)}
 for i:=0;i<2;i++{if w:=request(h,"POST",path+"/chat-control",report,peer);w.Code!=200{t.Fatal("report",w.Code,w.Body.String())}}
 var count int
 if e:=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.tarabish_chat_reports WHERE room_id=$1",room.ID).Scan(&count);e!=nil||count!=1{t.Fatal("durable report",count,e)}
 rid:=bc06ActionID(t)
 mute:=body(map[string]any{"action":"mute","target":memberA,"requestId":rid})
 for i:=0;i<2;i++{if w:=request(h,"POST",path+"/chat-control",mute,peer);w.Code!=200{t.Fatal("mute",w.Code,w.Body.String())}}
 if w:=request(h,"GET",path+"/chat","",peer);w.Code!=200||strings.Contains(w.Body.String(),"social conversation"){t.Fatal("muted read",w.Code,w.Body.String())}
 if w:=request(h,"GET",path+"/chat","",host);w.Code!=200||!strings.Contains(w.Body.String(),"social conversation"){t.Fatal("sender privacy",w.Code)}
 if w:=request(h,"POST",path+"/chat-control",body(map[string]any{"action":"unmute","target":memberA,"requestId":rid}),peer);w.Code!=409{t.Fatal("changed mute retry",w.Code)}
 if w:=request(h,"POST",path+"/chat-control",body(map[string]any{"action":"unmute","target":memberA,"requestId":bc06ActionID(t)}),peer);w.Code!=200{t.Fatal("unmute",w.Code,w.Body.String())}
 if w:=request(h,"GET",path+"/chat","",peer);w.Code!=200||!strings.Contains(w.Body.String(),"social conversation"){t.Fatal("unmuted read",w.Code)}
 var seed [32]byte;seed[0]=39
 m,e:=h.Sessions.startWithSeedSource(ctx,memberA,room.ID,"",func()([32]byte,error){return seed,nil});if e!=nil{t.Fatal(e)}
 expected:=[4]TBHistoryStats{}
 last:=0;commands:=0
 for ;commands<2000&&m.Status=="active";commands++{
  if commands%20==0{bc15AdvanceRateWindow(t,store)}
  if _,e=store.DB.Exec("UPDATE bg_account_social.classic_sessions SET updated_at=clock_timestamp()-interval '2 seconds' WHERE id=$1",m.ID);e!=nil{t.Fatal(e)}
  seat:=*m.TurnSeat
  var raw json.RawMessage
  if e=store.DB.QueryRow("SELECT engine_state FROM bg_account_social.classic_sessions WHERE id=$1",m.ID).Scan(&raw);e!=nil{t.Fatal(e)}
  if seat<2{move,e:=a.ChooseMove(raw,seat,"hard",tarabishBot{"hard"});if e!=nil{t.Fatal(e)};who:=host;if seat==1{who=peer};w:=bc06Act(t,h,who,m.ID,"move",m.Sequence+1,move,bc06ActionID(t));if w.Code!=200{t.Fatal("move",commands,w.Code,w.Body.String())}}else{ok,e:=h.Sessions.RunBotTurn(ctx,m.ID);if e!=nil||!ok{t.Fatal("bot",commands,e)}}
  m=tb07Get(t,h,host,m.ID)
  if e=store.DB.QueryRow("SELECT engine_state FROM bg_account_social.classic_sessions WHERE id=$1",m.ID).Scan(&raw);e!=nil{t.Fatal(e)}
  f,e:=a.decode(raw);if e!=nil{t.Fatal(e)};state,e:=tbRestore(f);if e!=nil{t.Fatal(e)}
  if state.LastHandResult!=nil&&state.LastHandResult.HandNumber>last{
   for i:=0;i<4;i++{if _,e=expected[i].settled(state,i);e!=nil{t.Fatal(e)}}
   last=state.LastHandResult.HandNumber
  }
 }
 if m.Status!="finished"||last==0{t.Fatal("full match required",m.Status,last)}
 bc15AdvanceRateWindow(t,store)
 read:=func(who *http.Cookie) TBHistory{t.Helper();w:=request(h,"GET",history,"",who);var x struct{History TBHistory};if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&x)!=nil{t.Fatal("history",w.Code,w.Body.String())};for _,key:=range []string{`"seed":`,`"packets":`,`"privateView":`,`"claims":`,`"ownCards":`}{if strings.Contains(w.Body.String(),key){t.Fatal("private history",key)}};return x.History}
 for seat,who:=range []*http.Cookie{host,peer}{
  x:=read(who);if len(x.Matches)!=1||x.Stats.MatchesPlayed!=1||x.Stats.HandsPlayed!=expected[seat].HandsPlayed||x.Stats.CallsMade!=expected[seat].CallsMade||x.Stats.Bates!=expected[seat].Bates||x.Stats.HalfBates!=expected[seat].HalfBates||x.Stats.Twenties!=expected[seat].Twenties||x.Stats.Fifties!=expected[seat].Fifties||x.Stats.Bella!=expected[seat].Bella||x.Stats.Sweeps!=expected[seat].Sweeps||x.Stats.HighestHand!=expected[seat].HighestHand||x.Stats.SuccessfulCalls!=expected[seat].SuccessfulCalls{t.Fatal("statistics",x,expected[seat])}
  if x.Stats.MatchesWon==1&&x.Stats.WinPercentage!=100||x.Stats.MatchesWon==0&&x.Stats.WinPercentage!=0{t.Fatal("win rate",x.Stats)}
 }
 if x:=read(outsider);len(x.Matches)!=0||x.Stats.MatchesPlayed!=0{t.Fatal("outsider history",x)}
 w:=request(h,"POST","/v1/classic-sessions/"+m.ID+"/rematch",body(map[string]any{"requestId":bc06ActionID(t)}),host);if w.Code!=201{t.Fatal("rematch",w.Code,w.Body.String())}
 next:=bc05Read(t,w.Body.Bytes());if x:=read(peer);len(x.Invitations)!=1||x.Invitations[0].RoomID!=next.ID{t.Fatal("rematch invite",x)}
 if e=store.Relationship(ctx,memberA,memberB,"block",true);e!=nil{t.Fatal(e)}
 if x:=read(peer);len(x.Matches)!=0||len(x.Invitations)!=0{t.Fatal("block history",x)}
 if w:=request(h,"GET",path+"/chat-control","",peer);w.Code!=404{t.Fatal("blocked moderation",w.Code)}
 t.Logf("TB08 SOCIAL PASS commands=%d settledHands=%d report/mute/unmute/history/invitation/block isolation",commands,expected[0].HandsPlayed)
}

func TestTB08ModerationGrants(t *testing.T){
 store,_,_,_,_:=bg81IsolatedFixture(t,"198.51.100.183")
 ctx:=context.Background()
 if e:=store.ReadyTarabishSocial(ctx);e==nil{t.Fatal("owner privileges accepted")}
 tx,e:=store.DB.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)};defer tx.Rollback()
 for _,q:=range []string{"CREATE ROLE tb08_test NOLOGIN","GRANT USAGE ON SCHEMA bg_account_social TO tb08_test","GRANT SELECT,INSERT ON bg_account_social.tarabish_chat_reports,bg_account_social.tarabish_chat_mutes TO tb08_test","SET LOCAL ROLE tb08_test"}{if _,e=tx.ExecContext(ctx,q);e!=nil{t.Fatal(e)}}
 for _,table:=range []string{"tarabish_chat_reports","tarabish_chat_mutes"}{var ok bool;if e=tx.QueryRowContext(ctx,"SELECT has_table_privilege(current_user,$1,'SELECT,INSERT') AND NOT has_any_column_privilege(current_user,$1,'UPDATE') AND NOT has_table_privilege(current_user,$1,'DELETE,TRUNCATE')","bg_account_social."+table).Scan(&ok);e!=nil||!ok{t.Fatal("least privilege",table,e)}}
}
