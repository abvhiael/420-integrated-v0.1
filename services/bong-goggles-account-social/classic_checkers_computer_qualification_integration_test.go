//go:build account420_integration

package social

import (
 "context"
 "encoding/json"
 "testing"
 "time"
)

// Scripted human input travels through the authenticated HTTP action
// handler; the opposing seat uses the real scheduler and compiled policy.
func TestCheckersComputerCompleteHumanMatches(t *testing.T){
 for i,level:=range []string{"easy","medium","hard"}{t.Run(level,func(t *testing.T){
  store,h,host,_:=bc06Fixture(t,[]string{"198.51.100.204","198.51.100.205","198.51.100.206"}[i])
  a,e:=NewCheckersRulesAdapter();if e!=nil{t.Fatal(e)}
  resolve:=func(game string)ClassicRule{if game=="checkers"{return a};return nil}
  policies:=map[string]ClassicBotPolicies{"checkers":NewCheckersBotPolicies()}
  h.Sessions.Rules=resolve
  if e=h.Sessions.EnableBots(policies);e!=nil{t.Fatal(e)}
  room:=bc05Create(t,h,host,"checkers","private",2)
  status,room:=bc05Change(t,h,host,room.ID,room.Revision,1,"bot",map[string]any{"difficulty":level})
  if status!=200||room.Status!="ready"{t.Fatal("bot room",status,room)}
  match:=bc06Start(t,h,host,room.ID)
  ctx,cancel:=context.WithTimeout(context.Background(),3*time.Minute);defer cancel()
  human,computer,continuations:=0,0,0
  for i:=0;i<a.replayLimit();i++{
   if e=ctx.Err();e!=nil{t.Fatal("game stalled",e)}
   var raw json.RawMessage
   if e=store.DB.QueryRowContext(ctx,"SELECT engine_state FROM bg_account_social.classic_sessions WHERE id=$1",match.ID).Scan(&raw);e!=nil{t.Fatal(e)}
   f,e:=a.decode(raw);if e!=nil{t.Fatal(e)}
   if f.Terminal{break}
   if match.TurnSeat==nil||*match.TurnSeat!=f.Turn{t.Fatal("authoritative turn mismatch")}
   seat:=f.Turn;seq:=match.Sequence
   if seat==0{
    legal,e:=a.LegalActions(raw,0);if e!=nil{t.Fatal(e)}
    // Deliberately independent of computer evaluation: select the first
    // legal board move, never resign or offer a draw to shorten the test.
    move:=ckBotFallback(legal);if move==nil{t.Fatal("no legal human move")}
    response:=bc06Act(t,h,host,match.ID,"move",seq+1,move,bc06ActionID(t))
    if response.Code!=200{t.Fatal("human move",response.Code,response.Body.String())}
    human++
   }else{
    n,e:=h.Sessions.SweepBots(ctx);if e!=nil||n!=1{t.Fatal("computer turn did not advance",n,e)}
    computer++
   }
   response:=request(h,"GET","/v1/classic-sessions/"+match.ID,"",host)
   if response.Code!=200{t.Fatal("refresh",response.Code,response.Body.String())}
   var payload struct{Session ClassicSessionView}
   if e=json.Unmarshal(response.Body.Bytes(),&payload);e!=nil{t.Fatal(e)}
   match=payload.Session
   if match.Sequence!=seq+1{t.Fatal("duplicate or skipped action",seq,match.Sequence)}
   if match.Status=="active"{
    projection,e:=DecodeCheckersProjection(match.PrivateView);if e!=nil{t.Fatal(e)}
    if match.TurnSeat==nil{t.Fatal("missing active turn")}
    if projection.Continuation!=nil{if *match.TurnSeat!=seat{t.Fatal("jump changed turn")};continuations++}else if *match.TurnSeat!=1-seat{t.Fatal("turn failed to alternate")}
   }else if match.Status=="finished"{break}else{t.Fatal("unexpected terminal status",match.Status)}
  }
  if match.Status!="finished"||human<2||computer<2{t.Fatal("incomplete human computer game",match.Status,human,computer)}
  if e=h.Sessions.VerifyRules(ctx,match.ID);e!=nil{t.Fatal("final replay",e)}
  var moves int
  if e=store.DB.QueryRowContext(ctx,"SELECT count(*) FROM bg_account_social.classic_rule_moves WHERE session_id=$1",match.ID).Scan(&moves);e!=nil||moves!=human+computer{t.Fatal("move journal",moves,e)}
  if n,e:=h.Sessions.SweepBots(ctx);e!=nil||n!=0{t.Fatal("terminal session scheduled",n,e)}
  t.Logf("%s complete: human=%d bot=%d continuations=%d sequence=%d",level,human,computer,continuations,match.Sequence)
 })}
}
