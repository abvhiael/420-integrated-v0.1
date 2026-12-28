package social

import (
 "context"
 "encoding/json"
 "fmt"
 "net/http"
 "strconv"
 "strings"
 "time"
)

// Account-bound session API, no wallet and no unqualified user game state.
func (h *Handler) classicSessionsHTTP(ctx context.Context,w http.ResponseWriter,r *http.Request,viewer string){
 if h.Sessions==nil{deny(w,404);return}
 path:=r.URL.Path
 if path=="/v1/classic-sessions"{
  switch r.Method{
  case "GET":
   items,e:=h.Sessions.List(ctx,viewer);if e!=nil{classicRoomError(w,e);return}
   writeJSON(w,200,map[string]any{"sessions":items,"onChain":false,"wager":false,"rewards":false})
  case "POST":
   var req struct{RoomID string `json:"roomId"`;ClockProfile string `json:"clockProfile,omitempty"`}
   if strictJSON(r,&req)!=nil{deny(w,400);return}
   session,e:=h.Sessions.startWithClock(ctx,viewer,req.RoomID,req.ClockProfile)
   if e!=nil{classicRoomError(w,e);return}
   writeJSON(w,201,map[string]any{"session":session,"onChain":false,"wager":false,"rewards":false})
  default:deny(w,405)
  }
  return
 }
 if path=="/v1/classic-sessions/history"&&r.Method=="GET"{
  if !h.classicMatchSocialEnabled{deny(w,404);return}
  history,e:=h.Sessions.History(ctx,viewer);if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,200,map[string]any{"history":history,"onChain":false,"wager":false,"rewards":false});return
 }
 if path=="/v1/classic-sessions/history-dominoes"&&r.Method=="GET"{
  if _,e:=h.Sessions.rule(DominoesGameID,"","");e!=nil{deny(w,404);return}
  history,e:=h.Sessions.HistoryForGame(ctx,viewer,DominoesGameID);if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,200,map[string]any{"history":history,"onChain":false,"wager":false,"rewards":false});return
 }
 if path=="/v1/classic-sessions/history-crazy-eights"&&r.Method=="GET"{
  if _,e:=h.Sessions.rule(CrazyEightsGameID,"","");e!=nil{deny(w,404);return}
  history,e:=h.Sessions.HistoryForGame(ctx,viewer,CrazyEightsGameID);if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,200,map[string]any{"history":history,"onChain":false,"wager":false,"rewards":false});return
 }
 if path=="/v1/classic-sessions/history-euchre"&&r.Method=="GET"{
  if _,e:=h.Sessions.rule(EuchreGameID,"","");e!=nil{deny(w,404);return}
  history,e:=h.Sessions.HistoryForGame(ctx,viewer,EuchreGameID);if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,200,map[string]any{"history":history,"onChain":false,"wager":false,"rewards":false});return
 }
 if path=="/v1/classic-sessions/history-go-fish"&&r.Method=="GET"{
  if _,e:=h.Sessions.rule(GoFishGameID,"","");e!=nil{deny(w,404);return}
  history,e:=h.Sessions.HistoryForGame(ctx,viewer,GoFishGameID);if e!=nil{classicRoomError(w,e);return}
    writeJSON(w,200,map[string]any{"history":history,"onChain":false,"wager":false,"rewards":false});return
 }
 if path=="/v1/classic-sessions/history-go"&&r.Method=="GET"{
  rule,e:=h.Sessions.rule("go","","");if e!=nil||!isClassicGo(rule){deny(w,404);return}
  history,e:=h.Sessions.HistoryForGame(ctx,viewer,"go");if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,200,map[string]any{"history":history,"onChain":false,"wager":false,"rewards":false});return
 }
 if path=="/v1/classic-sessions/challenge-go"&&r.Method=="POST"{
  rule,e:=h.Sessions.rule("go","","");if e!=nil||!isClassicGo(rule){deny(w,404);return}
  var req struct{Target string `json:"target"`;RequestID string `json:"requestId"`};if strictJSON(r,&req)!=nil{deny(w,400);return}
  room,e:=h.Sessions.ChallengeForGame(ctx,viewer,req.Target,req.RequestID,"go");if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,201,map[string]any{"room":room,"onChain":false,"wager":false,"rewards":false,"playable":false});return
 }
 if path=="/v1/classic-sessions/history-tarabish"&&r.Method=="GET"{
  if _,e:=h.Sessions.rule(TarabishGameID,"","");e!=nil{deny(w,404);return}
  if !h.rate(ctx,"tb08-history",viewer,12){deny(w,429);return}
  history,e:=h.Sessions.TarabishHistory(ctx,viewer);if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,200,map[string]any{"history":history,"onChain":false,"wager":false,"rewards":false});return
 }
 if path=="/v1/classic-sessions/history-500"&&r.Method=="GET"{
  if _,e:=h.Sessions.rule(FiveHundredGameID,"","");e!=nil{deny(w,404);return}
  if !h.rate(ctx,"fh06-history",viewer,12){deny(w,429);return}
  history,e:=h.Sessions.FiveHundredHistory(ctx,viewer);if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,200,map[string]any{"history":history,"onChain":false,"wager":false,"rewards":false});return
 }
 if path=="/v1/classic-sessions/history-hearts"&&r.Method=="GET"{
  if _,e:=h.Sessions.rule(HeartsGameID,"","");e!=nil{deny(w,404);return}
  history,e:=h.Sessions.HistoryForGame(ctx,viewer,HeartsGameID);if e!=nil{classicRoomError(w,e);return}
    writeJSON(w,200,map[string]any{"history":history,"onChain":false,"wager":false,"rewards":false});return
 }
 if path=="/v1/classic-sessions/history-rollin-stoned"&&r.Method=="GET"{
  if _,e:=h.Sessions.rule(RollinStonedGameID,"","");e!=nil{deny(w,404);return}
  history,e:=h.Sessions.RollinStonedHistory(ctx,viewer);if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,200,map[string]any{"history":history,"onChain":false,"wager":false,"rewards":false});return
 }
 if path=="/v1/classic-sessions/history-backgammon"&&r.Method=="GET"{
  stats,e:=h.Sessions.BackgammonPersonalStatistics(ctx,viewer);if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,200,map[string]any{"statistics":stats,"onChain":false,"wager":false,"rewards":false});return
 }
 if path=="/v1/classic-sessions/history-checkers"&&r.Method=="GET"{
  if _,e:=h.Sessions.rule("checkers","","");e!=nil{deny(w,404);return}
  history,e:=h.Sessions.CheckersPersonalHistory(ctx,viewer);if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,200,map[string]any{"history":history,"onChain":false,"wager":false,"rewards":false});return
 }
 if path=="/v1/classic-sessions/history-chess"&&r.Method=="GET"{
  rule,e:=h.Sessions.rule("chess","","");if e!=nil||!isClassicChess(rule){deny(w,404);return}
  history,e:=h.Sessions.HistoryForGame(ctx,viewer,"chess");if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,200,map[string]any{"history":history,"onChain":false,"wager":false,"rewards":false});return
 }
 if path=="/v1/classic-sessions/challenge-chess"&&r.Method=="POST"{
  rule,e:=h.Sessions.rule("chess","","");if e!=nil||!isClassicChess(rule){deny(w,404);return}
  var req struct{Target string `json:"target"`;RequestID string `json:"requestId"`}
  if strictJSON(r,&req)!=nil{deny(w,400);return}
  room,e:=h.Sessions.ChallengeForGame(ctx,viewer,req.Target,req.RequestID,"chess")
  if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,201,map[string]any{"room":room,"onChain":false,"wager":false,"rewards":false,"playable":false});return
 }
 if path=="/v1/classic-sessions/history-labyrinth"&&r.Method=="GET"{
  if !h.classicLabyrinthMatchEnabled{deny(w,404);return}
  history,e:=h.Sessions.HistoryForGame(ctx,viewer,"labyrinth-cribbage")
  if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,200,map[string]any{"history":history,"onChain":false,"wager":false,"rewards":false});return
 }
 if path=="/v1/classic-sessions/challenge-labyrinth"&&r.Method=="POST"{
  if !h.classicLabyrinthMatchEnabled{deny(w,404);return}
  var req struct{Target string `json:"target"`;RequestID string `json:"requestId"`}
  if strictJSON(r,&req)!=nil{deny(w,400);return}
  room,e:=h.Sessions.ChallengeForGame(ctx,viewer,req.Target,req.RequestID,"labyrinth-cribbage")
  if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,201,map[string]any{"room":room,"onChain":false,"wager":false,"rewards":false,"playable":false});return
 }
 if path=="/v1/classic-sessions/challenge"&&r.Method=="POST"{
  if !h.classicMatchSocialEnabled{deny(w,404);return}
  var req struct{Target string `json:"target"`;RequestID string `json:"requestId"`}
  if strictJSON(r,&req)!=nil{deny(w,400);return}
  room,e:=h.Sessions.Challenge(ctx,viewer,req.Target,req.RequestID)
  if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,201,map[string]any{"room":room,"onChain":false,"wager":false,"rewards":false,"playable":false});return
 }
 if !strings.HasPrefix(path,"/v1/classic-sessions/"){deny(w,404);return}
 parts:=strings.Split(strings.TrimPrefix(path,"/v1/classic-sessions/"),"/")
 if len(parts)<1||len(parts)>2||!uuid.MatchString(parts[0]){deny(w,404);return}
 id:=parts[0]
 if len(parts)==1&&r.Method=="GET"{
  state,e:=h.Sessions.Get(ctx,viewer,id);if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,200,map[string]any{"session":state,"onChain":false,"wager":false,"rewards":false});return
 }
 if len(parts)==2&&parts[1]=="rematch"&&r.Method=="POST"{
  // Enforce consent-mode ownership against the *authenticated and verified*
  // source session, not a browser-supplied game ID. A Labyrinth-only opt-in
  // never activates standard Cribbage challenges or rematches.
  source,e:=h.Sessions.Get(ctx,viewer,id)
  if e!=nil{classicRoomError(w,e);return}
  if source.GameID=="cribbage"&&!h.classicMatchSocialEnabled||
     source.GameID=="labyrinth-cribbage"&&!h.classicLabyrinthMatchEnabled||
     source.GameID!="cribbage"&&source.GameID!="labyrinth-cribbage"&&source.GameID!="chess"&&source.GameID!="checkers"&&source.GameID!=BackgammonGameID&&source.GameID!=DominoesGameID&&source.GameID!=CrazyEightsGameID&&source.GameID!=EuchreGameID&&source.GameID!=RollinStonedGameID&&source.GameID!=GoFishGameID&&source.GameID!=HeartsGameID&&source.GameID!=FiveHundredGameID&&source.GameID!=TarabishGameID&&source.GameID!="go"{deny(w,404);return}
  if source.GameID=="go"||source.GameID==BackgammonGameID||source.GameID==DominoesGameID||source.GameID==CrazyEightsGameID||source.GameID==EuchreGameID||source.GameID==RollinStonedGameID||source.GameID==GoFishGameID||source.GameID==HeartsGameID||(source.GameID==FiveHundredGameID||source.GameID==TarabishGameID){if _,e=h.Sessions.rule(source.GameID,"","");e!=nil{deny(w,404);return}}
  var req struct{RequestID string `json:"requestId"`}
  if strictJSON(r,&req)!=nil{deny(w,400);return}
  room,e:=h.Sessions.Rematch(ctx,viewer,id,req.RequestID)
  if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,201,map[string]any{"room":room,"onChain":false,"wager":false,"rewards":false,"playable":false});return
 }
 if len(parts)==2&&parts[1]=="go-review"&&r.Method=="GET"{
  // A verified journal replay is costlier than ordinary polling. Use one
  // account bucket across all review IDs; never rate-limit by attacker input.
  if !h.rate(ctx,"go-review",viewer,20){deny(w,429);return}
  review,e:=h.Sessions.GoReview(ctx,viewer,id);if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,200,map[string]any{"review":review,"onChain":false,"wager":false,"rewards":false});return
 }
 if len(parts)==2&&parts[1]=="chess-actions"&&r.Method=="GET"{
  state,e:=h.Sessions.Get(ctx,viewer,id);if e!=nil{classicRoomError(w,e);return}
  if state.GameID!="chess"{deny(w,404);return}
  // Get has already authenticated the seat and verified the durable journal.
  // Reconstruct the legal list from the same revision, not browser input.
  actions,e:=h.Sessions.ChessActions(ctx,viewer,id,state.Sequence)
  if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,200,map[string]any{"sequence":state.Sequence,"actions":actions,"onChain":false,"wager":false,"rewards":false});return
 }
 if len(parts)==2&&parts[1]=="checkers-replay"&&r.Method=="GET"{
  after,e:=sessionAfter(r);if e!=nil{deny(w,400);return}
  frames,sequence,e:=h.Sessions.CheckersReplay(ctx,viewer,id,after);if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,200,map[string]any{"frames":frames,"sequence":sequence,"onChain":false,"wager":false,"rewards":false});return
 }
 if len(parts)==2&&parts[1]=="checkers-history"&&r.Method=="GET"{
  state,e:=h.Sessions.Get(ctx,viewer,id);if e!=nil{classicRoomError(w,e);return}
  if state.GameID!="checkers"{deny(w,404);return}
  moves,reason,e:=h.Sessions.CheckersHistory(ctx,viewer,id,state.Sequence)
  if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,200,map[string]any{"sequence":state.Sequence,"moves":moves,"reason":reason,"onChain":false,"wager":false,"rewards":false});return
 }
 if len(parts)==2&&parts[1]=="checkers-players"&&r.Method=="GET"{
  state,e:=h.Sessions.Get(ctx,viewer,id);if e!=nil{classicRoomError(w,e);return}
  if state.GameID!="checkers"{deny(w,404);return}
  players,e:=h.Sessions.CheckersPlayers(ctx,viewer,id,state.Sequence)
  if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,200,map[string]any{"sequence":state.Sequence,"players":players,"onChain":false,"wager":false,"rewards":false});return
 }
 if len(parts)==2&&parts[1]=="checkers-actions"&&r.Method=="GET"{
  state,e:=h.Sessions.Get(ctx,viewer,id);if e!=nil{classicRoomError(w,e);return}
  if state.GameID!="checkers"{deny(w,404);return}
  // Get has already authenticated the seat and verified the durable journal.
  // Reconstruct the legal list from the same revision, not browser input.
  actions,e:=h.Sessions.CheckersActions(ctx,viewer,id,state.Sequence)
  if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,200,map[string]any{"sequence":state.Sequence,"actions":actions,"onChain":false,"wager":false,"rewards":false});return
 }
 if len(parts)==2&&parts[1]=="backgammon-history"&&r.Method=="GET"{
  after,e:=sessionAfter(r);if e!=nil{deny(w,400);return}
  entries,next,high,e:=h.Sessions.BackgammonMoveHistory(ctx,viewer,id,after);if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,200,map[string]any{"sessionId":id,"entries":entries,"next":next,"sequence":high,"onChain":false,"wager":false,"rewards":false});return
 }
 if len(parts)==2&&parts[1]=="backgammon-players"&&r.Method=="GET"{
  state,e:=h.Sessions.Get(ctx,viewer,id);if e!=nil{classicRoomError(w,e);return}
  if state.GameID!="backgammon"{deny(w,404);return}
  players,e:=h.Sessions.BackgammonPlayers(ctx,viewer,id,state.Sequence)
  if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,200,map[string]any{"sequence":state.Sequence,"players":players,"onChain":false,"wager":false,"rewards":false});return
 }
 if len(parts)==2&&parts[1]=="backgammon-actions"&&r.Method=="GET"{
  state,e:=h.Sessions.Get(ctx,viewer,id);if e!=nil{classicRoomError(w,e);return}
  if state.GameID!="backgammon"{deny(w,404);return}
  // Get has already authenticated the seat and verified the durable journal.
  // Reconstruct the legal list from the same revision, not browser input.
  actions,e:=h.Sessions.BackgammonActions(ctx,viewer,id,state.Sequence)
  if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,200,map[string]any{"sequence":state.Sequence,"actions":actions,"onChain":false,"wager":false,"rewards":false});return
 }
 if len(parts)==2&&parts[1]=="recover-bot"&&r.Method=="POST"{
  var req struct{}
  if strictJSON(r,&req)!=nil{deny(w,400);return}
  state,e:=h.Sessions.RecoverWordSaladBot(ctx,viewer,id)
  if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,200,map[string]any{"session":state,"onChain":false,"wager":false,"rewards":false});return
 }
 if len(parts)==2&&parts[1]=="action"&&r.Method=="POST"{
  var req ClassicSessionAction
  if strictJSON(r,&req)!=nil{deny(w,400);return}
  state,e:=h.Sessions.Act(ctx,viewer,id,req)
  if e!=nil{classicRoomError(w,e);return}
  // Act only succeeds after an atomic command commit or a verified exact retry.
  // The acknowledged sequence is the command sequence, not the potentially newer snapshot.
  response:=map[string]any{"session":state,"onChain":false,"wager":false,"rewards":false}
  if state.GameID=="go"||state.GameID=="checkers"||state.GameID==BackgammonGameID||state.GameID==DominoesGameID||state.GameID==CrazyEightsGameID||state.GameID==EuchreGameID||state.GameID==RollinStonedGameID||state.GameID==GoFishGameID||state.GameID==HeartsGameID||state.GameID==FiveHundredGameID{response["acknowledgement"]=map[string]any{"requestId":req.RequestID,"sequence":req.ExpectedSequence}}
  writeJSON(w,200,response);return
 }
 if len(parts)==2&&parts[1]=="events"&&r.Method=="GET"{
  after,e:=sessionAfter(r)
  if e!=nil{deny(w,400);return}
  events,high,e:=h.Sessions.Events(ctx,viewer,id,after)
  if e!=nil{classicRoomError(w,e);return}
  writeJSON(w,200,map[string]any{"events":events,"sequence":high,"onChain":false,"wager":false,"rewards":false});return
 }
 if len(parts)==2&&parts[1]=="stream"&&r.Method=="GET"{
  if r.URL.RawQuery!=""{deny(w,400);return}
  h.classicSessionStream(ctx,w,r,viewer,id);return
 }
 deny(w,404)
}
func sessionAfter(r *http.Request)(int64,error){
 q:=r.URL.Query()
 if len(q)>1||len(q["after"])>1{return 0,ErrInvalid}
 if len(q)==0{return 0,nil}
 raw:=q.Get("after")
 if raw==""||len(raw)>18||strings.HasPrefix(raw,"+"){return 0,ErrInvalid}
 value,e:=strconv.ParseInt(raw,10,64)
 if e!=nil||value<0{return 0,ErrInvalid}
 return value,nil
}
// Bounded, re-authenticated SSE provides push-style reconnectable events.
// The equivalent GET /events?after=N endpoint provides proxy-safe polling.
// Neither transports concealed game state or a browser-supplied score.
func (h *Handler) classicSessionStream(ctx context.Context,w http.ResponseWriter,r *http.Request,viewer,id string){
 after:=int64(0)
 if head:=r.Header.Get("Last-Event-ID");head!=""{
  if len(head)>18{deny(w,400);return}
  var e error;after,e=strconv.ParseInt(head,10,64)
  if e!=nil||after<0{deny(w,400);return}
 }
 if _,_,e:=h.Sessions.Events(ctx,viewer,id,after);e!=nil{
  classicRoomError(w,e);return
 }
 flusher,ok:=w.(http.Flusher);if !ok{deny(w,503);return}
 w.Header().Set("Content-Type","text/event-stream")
 w.Header().Set("Cache-Control","no-store")
 w.Header().Set("X-Accel-Buffering","no")
 w.WriteHeader(200)
 _,_=fmt.Fprint(w,": 420ID session events\n\n");flusher.Flush()
 clock:=time.NewTicker(time.Second)
 defer clock.Stop()
 end:=time.NewTimer(6*time.Second)
 defer end.Stop()
 for{
  // Check both the cookie principal and seat/block permission before
  // every event batch, including during account revocations.
  principal,e:=h.SignOn.Verify(ctx,getCookie(r,sessionCookieName))
  if e!=nil||principal!=viewer{return}
  items,_,e:=h.Sessions.Events(ctx,viewer,id,after)
  if e!=nil{return}
  for _,event:=range items{
   data,e:=json.Marshal(event);if e!=nil{return}
   if _,e=fmt.Fprintf(w,"id: %d\nevent: state\ndata: %s\n\n",event.Sequence,data);e!=nil{return}
   after=event.Sequence
  }
  if len(items)>0{flusher.Flush()}
  select{
  case <-ctx.Done():return
  case <-end.C:return
  case <-clock.C:
  }
 }
}
