package social

import (
 "context"
 "database/sql"
 "encoding/json"
)

type BackgammonStatisticsTotals struct {
 Completed int `json:"completed"`
 Wins int `json:"wins"`
 Losses int `json:"losses"`
 Gammons int `json:"gammons"`
 Backgammons int `json:"backgammons"`
 MatchPoints int64 `json:"matchPoints"`
 PointsAgainst int64 `json:"pointsAgainst"`
 PipSamples int `json:"pipSamples"`
 PipTotal int64 `json:"pipTotal"`
 AveragePips *float64 `json:"averagePips"`
}
type BackgammonRecordedMatch struct {
 ID string `json:"id"`
 Status string `json:"status"`
 ViewerSeat int `json:"viewerSeat"`
 Opponent string `json:"opponent"`
 Target int `json:"target"`
 Scores []int64 `json:"scores"`
 Result string `json:"result"`
 UpdatedAt string `json:"updatedAt"`
}
type BackgammonStatistics struct {
 Matches []BackgammonRecordedMatch `json:"matches"`
 Totals BackgammonStatisticsTotals `json:"totals"`
 ByOpponent map[string]BackgammonStatisticsTotals `json:"byOpponent"`
 More bool `json:"more"`
}
func bgPips(p BackgammonPosition,seat int)int64{
 n:=p.Bar[seat]*25
 for point,count:=range p.Points{if count*bgSign(seat)>0{n+=count*bgSign(seat)*(bgRelative(seat,point)+1)}}
 return int64(n)
}
// Sample each actual completed game's final board, before the next opening
// resets it. A cube drop is a legitimate completed game; a resignation is
// not a fabricated scored game. No local practice or anonymous results enter.
func bgStatsForTrace(ctx context.Context,a *RulesAdapter,initial json.RawMessage,trace []RuleTrace,seat int)(BackgammonStatisticsTotals,error){
 var out BackgammonStatisticsTotals
 state:=initial
 for i,t:=range trace{
  if e:=ctx.Err();e!=nil{return out,e}
  f,e:=a.decode(state);if e!=nil{return out,e};prior,e:=bgDiceDecode(f);if e!=nil{return out,e}
  next,e:=a.replayFromVerified(state,int64(i)+1,[]RuleTrace{t});if e!=nil{return out,e}
  nf,e:=a.decode(next);if e!=nil{return out,e};d,e:=bgDiceDecode(nf);if e!=nil{return out,e}
  if len(d.Results)>len(prior.Results){
   if len(d.Results)!=len(prior.Results)+1{return out,ErrUnavailable}
   result:=d.Results[len(prior.Results)]
   if result.Winner==seat{
    out.MatchPoints+=int64(result.Points)
    if result.Kind=="gammon"{out.Gammons++};if result.Kind=="backgammon"{out.Backgammons++}
   }else{out.PointsAgainst+=int64(result.Points)}
   out.PipSamples++;out.PipTotal+=bgPips(d.Position,seat)
  }
  state=next
 }
 return out,nil
}
func bgAddStats(a,b BackgammonStatisticsTotals)BackgammonStatisticsTotals{
 a.Completed+=b.Completed;a.Wins+=b.Wins;a.Losses+=b.Losses;a.Gammons+=b.Gammons;a.Backgammons+=b.Backgammons
 a.MatchPoints+=b.MatchPoints;a.PointsAgainst+=b.PointsAgainst;a.PipSamples+=b.PipSamples;a.PipTotal+=b.PipTotal
 if a.PipSamples>0{v:=float64(a.PipTotal)/float64(a.PipSamples);a.AveragePips=&v}
 return a
}
// Bounded recent sample, explicitly labelled in the response. All reads use
// one repeatable-read snapshot and the ordinary participant/block policy.
func(s *ClassicSessions) BackgammonPersonalStatistics(ctx context.Context,viewer string)(BackgammonStatistics,error){
 out:=BackgammonStatistics{Matches:[]BackgammonRecordedMatch{},ByOpponent:map[string]BackgammonStatisticsTotals{"human":{},"easy":{},"medium":{},"hard":{}}}
 if !uuid.MatchString(viewer){return out,ErrInvalid}
 if _,e:=s.rule(BackgammonGameID,"","");e!=nil{return out,e}
 tx,e:=s.Store.DB.BeginTx(ctx,&sql.TxOptions{ReadOnly:true,Isolation:sql.LevelRepeatableRead});if e!=nil{return out,e};defer tx.Rollback()
 rows,e:=tx.QueryContext(ctx,"SELECT "+classicSessionFields+` FROM bg_account_social.classic_sessions sess
 WHERE sess.game_id='backgammon' AND sess.status IN ('finished','resigned')
 AND EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats p WHERE p.room_id=sess.room_id AND p.controller='human' AND p.subject=$1)
 AND NOT EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats p JOIN bg_account_social.blocks b ON (b.blocker=$1 AND b.blocked=p.subject) OR (b.blocked=$1 AND b.blocker=p.subject) WHERE p.room_id=sess.room_id)
 ORDER BY sess.updated_at DESC,sess.id DESC LIMIT 31`,viewer)
 if e!=nil{return out,e}
 records:=[]classicSessionRecord{}
 for rows.Next(){r,e:=scanClassicSession(rows);if e!=nil{rows.Close();return out,e};records=append(records,r)}
 e=rows.Err();rows.Close();if e!=nil{return out,e}
 if len(records)>30{out.More=true;records=records[:30]}
 for _,rec:=range records{
  seat,e:=s.participant(ctx,tx,rec.RoomID,viewer);if e!=nil{return out,e}
  if seat<0||seat>1||rec.WinnerSeat==nil||*rec.WinnerSeat<0||*rec.WinnerSeat>1{return out,ErrUnavailable}
  var controller,difficulty string
  e=tx.QueryRowContext(ctx,"SELECT controller,COALESCE(difficulty,'') FROM bg_account_social.classic_room_seats WHERE room_id=$1 AND seat_index=$2",rec.RoomID,1-seat).Scan(&controller,&difficulty);if e!=nil{return out,e}
  opponent:="human"
  if controller=="bot"{if difficulty!="easy"&&difficulty!="medium"&&difficulty!="hard"{return out,ErrUnavailable};opponent=difficulty}else if controller!="human"||difficulty!=""{return out,ErrUnavailable}
  rule,e:=s.rule(rec.GameID,rec.RulesVersion,rec.RulesHash);if e!=nil{return out,e}
  a,ok:=rule.(*RulesAdapter);if !ok{return out,ErrUnavailable}
  if _,ok=a.module.(backgammonDiceRules);!ok{return out,ErrUnavailable}
  var stats BackgammonStatisticsTotals
  e=s.verifyRulesTraceTx(ctx,tx,rec,a,func(initial json.RawMessage,trace []RuleTrace)error{var err error;stats,err=bgStatsForTrace(ctx,a,initial,trace,seat);return err});if e!=nil{return out,e}
  f,e:=a.decode(rec.State);if e!=nil{return out,e};d,e:=bgDiceDecode(f);if e!=nil{return out,e}
  if stats.MatchPoints!=f.Scores[seat]||stats.PointsAgainst!=f.Scores[1-seat]{return out,ErrUnavailable}
  stats.Completed=1;result:="loss";stats.Losses=1
  if *rec.WinnerSeat==seat{result="win";stats.Wins=1;stats.Losses=0}
  out.Totals=bgAddStats(out.Totals,stats);out.ByOpponent[opponent]=bgAddStats(out.ByOpponent[opponent],stats)
  out.Matches=append(out.Matches,BackgammonRecordedMatch{ID:rec.ID,Status:rec.Status,ViewerSeat:seat,Opponent:opponent,Target:d.Target,Scores:f.Scores,Result:result,UpdatedAt:rec.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z07:00")})
 }
 if e=tx.Commit();e!=nil{return out,e};return out,nil
}
