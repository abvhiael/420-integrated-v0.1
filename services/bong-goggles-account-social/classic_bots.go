package social

import (
 "bytes"
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "fmt"
 "time"
)

// BC-0.8: policies are trusted, compiled Go modules registered per qualified
// game. There is deliberately no universal "good at Chess" fallback.
type ClassicBotPolicies struct {
 Easy RuleDecisionPolicy
 Medium RuleDecisionPolicy
 Hard RuleDecisionPolicy
}

func (p ClassicBotPolicies) policy(level string) (RuleDecisionPolicy, error) {
 var policy RuleDecisionPolicy
 switch level {
 case "easy": policy=p.Easy
 case "medium": policy=p.Medium
 case "hard": policy=p.Hard
 default: return nil, ErrInvalid
 }
 if policy==nil{return nil,ErrUnavailable}
 return policy,nil
}
func (p ClassicBotPolicies) complete() bool {
 return p.Easy!=nil && p.Medium!=nil && p.Hard!=nil
}
func botLimits(level string)(int,time.Duration,error){
 switch level {
 case "easy": return 1000,50*time.Millisecond,nil
 case "medium": return 10000,125*time.Millisecond,nil
 case "hard": return 100000,300*time.Millisecond,nil
 }
 return 0,0,ErrInvalid
}

// EnableBots is an operator-only, startup-time registration method. This
// configuration is never taken from an HTTP request or a user manifest.
// Every game must have its own qualified rules adapter and all three
// strategies; a missing strategy fails closed instead of downgrading play.
func (s *ClassicSessions) EnableBots(policies map[string]ClassicBotPolicies)error{
 if s==nil||s.Store==nil||s.Rules==nil||len(policies)==0{return ErrInvalid}
 next:=make(map[string]ClassicBotPolicies,len(policies))
 for game,p:=range policies{
  if !p.complete(){return ErrInvalid}
  rule,e:=s.rule(game,"","");if e!=nil{return e}
  adapter,ok:=rule.(*RulesAdapter)
  if !ok||adapter.definition.GameID!=game{return ErrUnavailable}
  next[game]=p
 }
 s.Bots=next
 return nil
}
func (s *ClassicSessions) botPolicy(game,level string)(RuleDecisionPolicy,error){
 if s==nil||s.Bots==nil{return nil,ErrUnavailable}
 p,ok:=s.Bots[game];if !ok{return nil,ErrUnavailable}
 return p.policy(level)
}

// RunBotTurn commits at most one server-authorized move. Every process takes
// room -> session row locks in the same order as player actions and timeout
// sweeps. The current seat/controller/difficulty and immutable rules identity
// are re-read from PostgreSQL; no caller supplies a seat, score or move.
// Crashes before commit leave exactly the same decision available on retry.
func (s *ClassicSessions) RunBotTurn(ctx context.Context,id string)(bool,error){
 return s.runBotTurn(ctx,id,0)
}

// Sequence is captured at scheduling time, before lock contention. A stale
// worker cannot accidentally consume the next jump or the next bot turn.
func (s *ClassicSessions) runBotTurn(ctx context.Context,id string,expected int64)(bool,error){
 if s==nil||s.Store==nil||s.Bots==nil||!uuid.MatchString(id){return false,ErrInvalid}
 parentCtx:=ctx;ctx,cancel:=context.WithTimeout(ctx,5*time.Second);defer cancel()
 var roomID,game,phase string
 var observed int64
 e:=s.Store.DB.QueryRowContext(ctx,
  "SELECT room_id,game_id,sequence,COALESCE(engine_state->>'phase','') FROM bg_account_social.classic_sessions WHERE id=$1",id).Scan(&roomID,&game,&observed,&phase)
 if errors.Is(e,sql.ErrNoRows){return false,ErrNotFound}
 if e!=nil{return false,e}
 if expected!=0&&observed!=expected{return false,nil}
 if expected==0{expected=observed}
 if game=="go"&&phase!="active"{cancel();ctx,cancel=context.WithTimeout(parentCtx,120*time.Second);defer cancel()}
 tx,e:=s.Store.DB.BeginTx(ctx,nil);if e!=nil{return false,e};defer tx.Rollback()
 // One Checkers turn across all replicas sharing this database. No
 // durable lease to expire: rollback or connection loss releases the lock.
 if game=="checkers"||game=="go"{
  var acquired bool;key:=420032;if game=="go"{key=420034}
  if e=tx.QueryRowContext(ctx,"SELECT pg_try_advisory_xact_lock($1,1)",key).Scan(&acquired);e!=nil{return false,e}
  if !acquired{return false,nil}
 }
 // Prewarm the exact scoring proof before acquiring room/session row
 // locks. The sequence is rechecked under those locks below. The Go
 // advisory xact lock already serializes Go computation across replicas.
 if game=="go"&&phase=="scoring"{
  var snapshot json.RawMessage;var sequence int64
  if e=tx.QueryRowContext(ctx,"SELECT engine_state,sequence FROM bg_account_social.classic_sessions WHERE id=$1",id).Scan(&snapshot,&sequence);e!=nil{return false,e};if sequence!=expected{return false,nil}
  rule,err:=s.rule(game,"","");if err!=nil{return false,err};a,ok:=rule.(*RulesAdapter);if !ok||!isClassicGo(a){return false,ErrUnavailable}
  frame,err:=a.decode(snapshot);if err!=nil{return false,err};st,err:=goAdapterDecode(frame);if err!=nil{return false,err}
  if st.Phase=="scoring"{goScoringStatuses(st.Board)};if e=ctx.Err();e!=nil{return false,e}
 }
 var roomStatus string
 e=tx.QueryRowContext(ctx,
  "SELECT status FROM bg_account_social.classic_rooms WHERE id=$1 FOR UPDATE",roomID).Scan(&roomStatus)
 if e!=nil{return false,e}
 rec,e:=scanClassicSession(tx.QueryRowContext(ctx,"SELECT "+classicSessionFields+
  " FROM bg_account_social.classic_sessions WHERE id=$1 FOR UPDATE",id))
 if e!=nil{return false,e}
 if rec.Status!="active"||rec.TurnSeat==nil||roomStatus!="in_game"{return false,nil}
 if (game=="checkers"||game==CrazyEightsGameID||game==EuchreGameID||game==RollinStonedGameID||game==GoFishGameID||game==HeartsGameID||(game==FiveHundredGameID||game==TarabishGameID)||game=="go")&&rec.Sequence!=expected{return false,nil}
 seat:=*rec.TurnSeat
 // Bilateral acceptance and separate confirmation turns are not active-play turns.
 if game=="go"{
  rule,err:=s.rule(rec.GameID,rec.RulesVersion,rec.RulesHash);if err!=nil{return false,err};a,ok:=rule.(*RulesAdapter);if !ok||!isClassicGo(a){return false,ErrUnavailable}
  frame,err:=a.decode(rec.State);if err!=nil{return false,err};state,err:=goAdapterDecode(frame);if err!=nil{return false,err};seat=-1
  for _,candidate:=range goBotSeats(state){if candidate<0||candidate>1{return false,ErrUnavailable};var ctl string;if err=tx.QueryRowContext(ctx,"SELECT controller FROM bg_account_social.classic_room_seats WHERE room_id=$1 AND seat_index=$2",roomID,candidate).Scan(&ctl);err!=nil{return false,err};if ctl=="bot"{seat=candidate;break}}
  if seat<0{return false,nil}
 }
 var controller string
 var difficulty,subject sql.NullString
 e=tx.QueryRowContext(ctx,"SELECT controller,difficulty,subject FROM bg_account_social.classic_room_seats "+
  "WHERE room_id=$1 AND seat_index=$2",roomID,seat).Scan(&controller,&difficulty,&subject)
 if e!=nil{return false,e}
 if controller!="bot"{return false,nil}
 if subject.Valid||!difficulty.Valid{return false,ErrUnavailable}
 rule,e:=s.rule(rec.GameID,rec.RulesVersion,rec.RulesHash);if e!=nil{return false,e}
 var policy RuleDecisionPolicy
 if old,ok:=s.historicalWordSaladBots[rec.RulesHash];rec.GameID=="scrabble"&&ok{policy,e=old.policy(difficulty.String)}else{policy,e=s.botPolicy(rec.GameID,difficulty.String)}
 if e!=nil{return false,e}
 adapter,ok:=rule.(*RulesAdapter);if !ok{return false,ErrUnavailable}
 if e=s.verifyRulesTx(ctx,tx,rec,adapter);e!=nil{return false,fmt.Errorf("%w: bot journal verification: %v",ErrUnavailable,e)}
 var now time.Time
 if e=tx.QueryRowContext(ctx,"SELECT clock_timestamp()").Scan(&now);e!=nil{return false,e}
 if (game==FiveHundredGameID||game==TarabishGameID)&&now.Sub(rec.UpdatedAt)<1500*time.Millisecond{return false,nil}
 if game==RollinStonedGameID&&now.Sub(rec.UpdatedAt)<1250*time.Millisecond{return false,nil}
 if game==EuchreGameID{
  delay,e:=EuchreBotDelay(rec.State);if e!=nil{return false,e};if now.Sub(rec.UpdatedAt)<delay{return false,nil}
 }
 if game==CrazyEightsGameID||game==GoFishGameID||game==HeartsGameID||game=="go"{
  delay:=1500*time.Millisecond
  if now.Sub(rec.UpdatedAt)<delay{return false,nil}
 }
 chess:=isClassicChess(adapter)
 salad:=rec.GameID=="scrabble"
 goGame:=isClassicGo(adapter)
 if rec.Deadline==nil&&!chess&&!salad&&game!="checkers"&&game!=TarabishGameID&&!goGame||rec.Deadline!=nil&&!now.Before(*rec.Deadline){
  if e=s.expireLocked(ctx,tx,&rec,now);e!=nil{return false,e}
  return false,tx.Commit()
 }
 limit,duration,e:=botLimits(difficulty.String);if e!=nil{return false,e};if goGame{cfg,ok:=goBotLevel(difficulty.String);if !ok{return false,ErrInvalid};duration=cfg.duration}
 move,e:=adapter.chooseMoveBoundedContext(ctx,rec.State,seat,difficulty.String,policy,limit,time.Now().Add(duration))
 if e!=nil{return false,e}
 if e=ctx.Err();e!=nil{return false,e}
 if game==RollinStonedGameID{
  f,err:=adapter.decode(rec.State);if err!=nil{return false,err};st,err:=rsDecode(f);if err!=nil{return false,err}
  var m rsMove;if !strictRuleJSON(move,&m){return false,ErrUnavailable}
  delay:=rsBotPresentationDelay(f,st,m)
  if now.Sub(rec.UpdatedAt)<delay{return false,nil}
  if st.Rolls==0&&rec.Sequence>1{
   // Replay only the last verified action's before-state to determine the
   // celebration interval from the actual committed score. No browser clock.
   var prior json.RawMessage
   err=s.verifyRulesTraceTx(ctx,tx,rec,adapter,func(initial json.RawMessage,trace []RuleTrace)error{
    if len(trace)==0{return nil}
    var e error;prior,e=adapter.replayFromVerified(initial,1,trace[:len(trace)-1]);return e
   });if err!=nil{return false,err}
   if len(prior)>0{p,err:=adapter.decode(prior);if err!=nil{return false,err};delay+=rsBotCelebrationDelay(p,f)}
  }
  if now.Sub(rec.UpdatedAt)<delay{return false,nil}
 }
 if game==RollinStonedGameID||game==HeartsGameID||(game==FiveHundredGameID||game==TarabishGameID)||goGame{
  // The policy may have been descheduled under the fractional CPU quota.
  // Recheck the database clock before committing the computed action.
  if e=tx.QueryRowContext(ctx,"SELECT clock_timestamp()").Scan(&now);e!=nil{return false,e}
  if rec.Deadline!=nil&&!now.Before(*rec.Deadline){if e=s.expireLocked(ctx,tx,&rec,now);e!=nil{return false,e};return false,tx.Commit()}
 }
 if game=="checkers"{
  if e=s.expireLocked(ctx,tx,&rec,now);e!=nil{return false,e};if rec.Status!="active"{return false,tx.Commit()}
  // Never commit a move after the authoritative turn deadline, even if
  // it expired while the search or journal verification was in progress.
  if e=tx.QueryRowContext(ctx,"SELECT clock_timestamp()").Scan(&now);e!=nil{return false,e}
  if rec.Deadline!=nil&&!now.Before(*rec.Deadline){if e=s.expireLocked(ctx,tx,&rec,now);e!=nil{return false,e};return false,tx.Commit()}
 }
 var next json.RawMessage
 var turn int
 var finished bool
 var won *int
 if goGame{
  frame,err:=adapter.decode(rec.State);if err!=nil{return false,err};timing,err:=goTimingFromFrame(frame);if err!=nil{return false,err}
  if timing!=nil{event:=goTimedEvent{At:now.UnixMilli(),Move:move};next,turn,finished,won,e=adapter.applyGoTime(rec.State,seat,event);if e==nil{move,e=json.Marshal(event)}}else{next,turn,finished,won,e=adapter.Apply(rec.State,seat,move)}
 }else if chess&&rec.Deadline!=nil{
  event:=chessTimedEvent{At:now.UnixMilli(),Move:move}
  next,turn,finished,won,e=adapter.applyChessTime(rec.State,seat,event)
  if e==nil{move,e=json.Marshal(event)}
 }else{next,turn,finished,won,e=adapter.Apply(rec.State,seat,move)}
 if e!=nil||!validRuleState(next){return false,fmt.Errorf("%w: bot authoritative apply",ErrUnavailable)}
 before:=rec.State
 rec.State=next;rec.Sequence++
 var nextSeat,deadline,winner,reason any
 kind:="move"
 if finished{
  if won!=nil&&(*won<0||*won>=rec.SeatCount){return false,ErrUnavailable}
  rec.Status="finished";rec.FinishedReason="completed";rec.WinnerSeat=won
  rec.TurnSeat=nil;rec.Deadline=nil;kind="finished";reason="completed"
  if won!=nil{winner=*won}
 }else{
  if turn<0||turn>=rec.SeatCount{return false,ErrUnavailable}
  var nextController string
  e=tx.QueryRowContext(ctx,"SELECT controller FROM bg_account_social.classic_room_seats "+
   "WHERE room_id=$1 AND seat_index=$2",roomID,turn).Scan(&nextController)
  if e!=nil{return false,e}
  if nextController!="human"&&nextController!="bot"{return false,ErrUnavailable}
  rec.TurnSeat=&turn;nextSeat=turn
  if salad{frame,err:=adapter.decode(next);if err!=nil{return false,err};rec.Deadline=wordSaladDeadline(frame.Variant,now);deadline=rec.Deadline
  }else if game==BackgammonGameID{due:=now.Add(24*time.Hour);rec.Deadline=&due;deadline=due
  }else if goGame{frame,err:=adapter.decode(next);if err!=nil{return false,err};timing,err:=goTimingFromFrame(frame);if err!=nil{return false,err};rec.Deadline=timing.deadline(frame.Phase,turn);deadline=rec.Deadline
  }else if game==TarabishGameID{f,err:=adapter.decode(next);if err!=nil{return false,err};rec.Deadline=tbDeadline(f,now);deadline=rec.Deadline
  }else if !chess&&(game!="checkers"||rec.Deadline!=nil){due:=now.Add(classicTurnSeconds*time.Second);rec.Deadline=&due;deadline=due
  }else if rec.Deadline!=nil{
   frame,err:=adapter.decode(next);if err!=nil{return false,err}
   data,err:=chessDecode(frame);if err!=nil{return false,err}
   rec.Deadline=data.Timing.deadline(turn);deadline=rec.Deadline
  }
 }
 _,e=tx.ExecContext(ctx,"UPDATE bg_account_social.classic_sessions SET engine_state=$2,"+
  "sequence=$3,status=$4,turn_seat=$5,turn_deadline=$6,winner_seat=$7,finished_reason=$8,"+
  "updated_at=clock_timestamp() WHERE id=$1",id,string(rec.State),rec.Sequence,rec.Status,
  nextSeat,deadline,winner,reason)
 if e!=nil{return false,e}
 if finished{
  _,e=tx.ExecContext(ctx,"UPDATE bg_account_social.classic_rooms SET status='completed',"+
   "revision=revision+1,updated_at=clock_timestamp() WHERE id=$1",roomID)
  if e!=nil{return false,e}
 }
 if e=s.publish(ctx,tx,rec,kind,seat);e!=nil{return false,e}
 if e=s.saveRuleMove(ctx,tx,id,rec.Sequence,seat,move,before,rec.State,adapter);e!=nil{return false,e}
 if e=tx.Commit();e!=nil{return false,e}
 return true,nil
}

// SweepBots is a single in-process worker; database locks guarantee exactly
// one committed move even with several service replicas. It processes at
// most eight turns per wake-up and never spins on consecutive bot seats.
func (s *ClassicSessions) SweepBots(ctx context.Context)(int,error){
 if s==nil||s.Store==nil{return 0,ErrInvalid}
 if len(s.Bots)==0{return 0,nil}
 if !s.botMu.TryLock(){return 0,nil};defer s.botMu.Unlock()
 rows,e:=s.Store.DB.QueryContext(ctx,"SELECT sess.id,sess.sequence FROM bg_account_social.classic_sessions sess "+
  "JOIN bg_account_social.classic_room_seats seat ON seat.room_id=sess.room_id "+
  "AND seat.seat_index=sess.turn_seat JOIN bg_account_social.classic_rooms room ON room.id=sess.room_id "+
  "WHERE sess.status='active' AND room.status='in_game' AND seat.controller='bot' "+
  "AND (sess.game_id<>'checkers' OR sess.turn_deadline IS NULL OR sess.turn_deadline>clock_timestamp()) "+
  "AND sess.game_id<>'go' "+
  "ORDER BY sess.updated_at,sess.id LIMIT 8")
 if e!=nil{return 0,e}
 type scheduled struct{id string; sequence int64}
 ids:=[]scheduled{}
 for rows.Next(){var item scheduled;if e=rows.Scan(&item.id,&item.sequence);e!=nil{rows.Close();return 0,e};ids=append(ids,item)}
 e=rows.Err();rows.Close();if e!=nil{return 0,e}
 processed:=0
 var first error
 for _,item:=range ids{
  if ctx.Err()!=nil{return processed,ctx.Err()}
  moved,err:=s.runBotTurn(ctx,item.id,item.sequence)
  if err!=nil{if first==nil{first=err};continue}
  if moved{processed++}
 }

 return processed,first
}

// Go has a separate paced worker so a bounded GO-3 scoring review cannot
// stall Chess, Hearts or other game workers. Round-robin visits at most
// four candidate sessions, including bilateral and confirmation phases.
func(s *ClassicSessions)SweepGoBots(ctx context.Context)(int,error){
 if s==nil||s.Store==nil{return 0,ErrInvalid};if _,ok:=s.Bots["go"];!ok{return 0,nil};if !s.goBotMu.TryLock(){return 0,nil};defer s.goBotMu.Unlock()
 rows,e:=s.Store.DB.QueryContext(ctx,"SELECT sess.id,sess.sequence FROM bg_account_social.classic_sessions sess JOIN bg_account_social.classic_rooms room ON room.id=sess.room_id WHERE sess.game_id='go' AND sess.status='active' AND room.status='in_game' AND sess.updated_at<=clock_timestamp()-interval '1500 milliseconds' AND EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats seat WHERE seat.room_id=sess.room_id AND seat.controller='bot' AND (sess.engine_state->>'phase'<>'active' OR seat.seat_index=sess.turn_seat)) ORDER BY CASE WHEN sess.id::text>$1 THEN 0 ELSE 1 END,sess.id LIMIT 4",s.goBotCursor)
 if e!=nil{return 0,e};type candidate struct{id string;seq int64};items:=[]candidate{};for rows.Next(){var x candidate;if e=rows.Scan(&x.id,&x.seq);e!=nil{rows.Close();return 0,e};items=append(items,x)};e=rows.Err();rows.Close();if e!=nil{return 0,e}
 count:=0;var first error;for _,x:=range items{if ctx.Err()!=nil{return count,ctx.Err()};s.goBotCursor=x.id;moved,err:=s.runBotTurn(ctx,x.id,x.seq);if err!=nil&&first==nil{first=err};if moved{count++}};return count,first
}

// BotMatchResult is an offline qualification artifact, not a user match,
// leaderboard result or an on-chain outcome.
type BotMatchResult struct {
 State json.RawMessage
 Trace []RuleTrace
 Winner *int
 Scores []int64
}

// QualifyBotMatch exercises genuine rules and seat-limited AI decisions with
// a reproducible seed and an exact replay. It requires game-specific policies;
// a test-only fixture must never be registered as a playable production game.
func QualifyBotMatch(adapter *RulesAdapter,seed [32]byte,levels []string,p ClassicBotPolicies)(BotMatchResult,error){
 var result BotMatchResult
 if adapter==nil||!p.complete()||!classicSeatsValid(adapter.definition.GameID,len(levels))||
  len(levels)>4{return result,ErrInvalid}
 seats:=make([]ClassicSeat,len(levels))
 for i,level:=range levels{
  if _,e:=p.policy(level);e!=nil{return result,e}
  seats[i]=ClassicSeat{Index:i,Controller:"bot",Difficulty:level,Team:classicTeam(adapter.definition.GameID,len(levels),i)}
 }
 state,_,e:=adapter.InitialWithSeed(seed,ClassicRoom{GameID:adapter.definition.GameID,SeatCount:len(seats)},seats)
 if e!=nil{return result,e}
 trace:=make([]RuleTrace,0,32)
 for i:=0;i<=adapter.replayLimit();i++{
  frame,e:=adapter.decode(state);if e!=nil{return result,e}
  if frame.Terminal{
   replay,e:=adapter.Replay(seed,len(levels),trace)
   if e!=nil||!bytes.Equal(state,replay){return result,ErrUnavailable}
   result.State=state;result.Trace=trace;result.Winner=frame.Winner
   result.Scores=append([]int64(nil),frame.Scores...)
   return result,nil
  }
  if i==adapter.replayLimit(){return result,ErrUnavailable}
  seat:=frame.Turn;if isClassicGo(adapter){st,err:=goAdapterDecode(frame);if err!=nil{return result,err};eligible:=goBotSeats(st);if len(eligible)==0{return result,ErrUnavailable};seat=eligible[0]}
  level:=levels[seat];policy,e:=p.policy(level);if e!=nil{return result,e}
  limit,duration,e:=botLimits(level);if e!=nil{return result,e};if isClassicGo(adapter){cfg,ok:=goBotLevel(level);if !ok{return result,ErrInvalid};duration=cfg.duration}
  move,e:=adapter.ChooseMoveBounded(state,seat,level,policy,limit,time.Now().Add(duration))
  if e!=nil{return result,e}
  next,_,_,_,e:=adapter.Apply(state,seat,move);if e!=nil{return result,e}
  trace=append(trace,RuleTrace{Sequence:int64(i+2),Seat:seat,
   Action:append(json.RawMessage(nil),move...),BeforeHash:RuleHash(state),AfterHash:RuleHash(next)})
  state=next
 }
 return result,ErrUnavailable
}
