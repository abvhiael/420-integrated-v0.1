package social

import (
 "context"
 "database/sql"
)

type RSVariantStatistics struct {
 GamesPlayed int64 `json:"gamesPlayed"`
 Wins int64 `json:"wins"`
 Losses int64 `json:"losses"`
 Ties int64 `json:"ties"`
 HighestScore int64 `json:"highestScore"`
 AverageScore float64 `json:"averageScore"`
 WinPercentage float64 `json:"winPercentage"`
 FiveOfAKind int64 `json:"fiveOfAKind"`
 FullHouses int64 `json:"fullHouses"`
 SmallStraights int64 `json:"smallStraights"`
 LargeStraights int64 `json:"largeStraights"`
 UpperBonuses int64 `json:"upperBonuses"`
 total int64
}
type RSHistorySeat struct {
 Index int `json:"index"`
 Controller string `json:"controller"`
 Subject string `json:"subject,omitempty"`
 Difficulty string `json:"difficulty,omitempty"`
}
type RSHistoryMatch struct {
 ClassicSession
 ViewerSeat int `json:"viewerSeat"`
 VariantID string `json:"variantId"`
 Scores []int64 `json:"scores"`
 Cards [][]rsColumn `json:"cards"`
 Participants []RSHistorySeat `json:"participants"`
}
type RSHistory struct {
 Matches []RSHistoryMatch `json:"matches"`
 Variants map[string]*RSVariantStatistics `json:"variants"`
}
func (s *RSVariantStatistics) record(f RuleFrame, state rsState, seat int) {
 s.GamesPlayed++
 score:=f.Scores[seat]
 s.total+=score
 if score>s.HighestScore{s.HighestScore=score}
 ranks:=rsStandings(f.Scores)
 if score==ranks[0].Total {
  if ranks[1].Total==score{s.Ties++}else{s.Wins++}
 }else{s.Losses++}
 for _,c:=range state.Cards[seat]{
  upper:=0
  for i,v:=range c.Cells{
   if v==nil{continue}
   if i<6{upper+=*v}
   if *v==0{continue}
   switch i{case 8:s.FullHouses++;case 9:s.SmallStraights++;case 10:s.LargeStraights++;case 12:s.FiveOfAKind++}
  }
  s.FiveOfAKind+=int64(c.Repeats)
  if upper>=63{s.UpperBonuses++}
 }
 s.AverageScore=float64(s.total)/float64(s.GamesPlayed)
 s.WinPercentage=100*float64(s.Wins)/float64(s.GamesPlayed)
}

// Derive statistics from verified, naturally finished matches rather than a
// mutable counter. Abandoned matches remain visible but do not count as full scorecards.
func(s *ClassicSessions) RollinStonedHistory(ctx context.Context,viewer string)(RSHistory,error){
 out:=RSHistory{Matches:[]RSHistoryMatch{},Variants:map[string]*RSVariantStatistics{}}
 if !uuid.MatchString(viewer){return out,ErrInvalid}
 for _,v:=range []string{"classic","double","triple","deluxe"}{out.Variants[v]=&RSVariantStatistics{}}
 tx,e:=s.Store.DB.BeginTx(ctx,&sql.TxOptions{ReadOnly:true,Isolation:sql.LevelRepeatableRead});if e!=nil{return out,e};defer tx.Rollback()
 rows,e:=tx.QueryContext(ctx,"SELECT "+classicSessionFields+" FROM bg_account_social.classic_sessions sess WHERE sess.game_id=$2 AND EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats p WHERE p.room_id=sess.room_id AND p.controller='human' AND p.subject=$1) AND NOT EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats o JOIN bg_account_social.blocks b ON (b.blocker=$1 AND b.blocked=o.subject) OR (b.blocked=$1 AND b.blocker=o.subject) WHERE o.room_id=sess.room_id AND o.subject IS NOT NULL) ORDER BY (sess.status='active') DESC,sess.updated_at DESC,sess.id DESC",viewer,RollinStonedGameID)
 if e!=nil{return out,e}
 records:=[]classicSessionRecord{}
 for rows.Next(){r,err:=scanClassicSession(rows);if err!=nil{rows.Close();return out,err};records=append(records,r)}
 e=rows.Err();rows.Close();if e!=nil{return out,e}
 for _,r:=range records{
  if e=ctx.Err();e!=nil{return out,e}
  if r.Status!="finished"&&r.Status!="active"&&len(out.Matches)>=20{continue}
  seat,err:=s.participant(ctx,tx,r.RoomID,viewer);if err!=nil{return out,err}
  rule,err:=s.rule(r.GameID,r.RulesVersion,r.RulesHash);if err!=nil{return out,err}
  a,ok:=rule.(*RulesAdapter);if !ok{return out,ErrUnavailable}
  if err=s.verifyRulesTx(ctx,tx,r,a);err!=nil{if ctx.Err()!=nil{return out,ctx.Err()};return out,ErrUnavailable}
  f,err:=a.decode(r.State);if err!=nil{return out,err}
  state,err:=rsDecode(f);if err!=nil{return out,err}
  stats:=out.Variants[f.Variant];if stats==nil||seat<0||seat>=len(state.Cards){return out,ErrUnavailable}
  if r.Status=="finished"{if !f.Terminal{return out,ErrUnavailable};stats.record(f,state,seat)}
  if len(out.Matches)>=20{continue}
  seats,err:=tx.QueryContext(ctx,"SELECT seat_index,controller,subject,difficulty FROM bg_account_social.classic_room_seats WHERE room_id=$1 ORDER BY seat_index",r.RoomID);if err!=nil{return out,err}
  participants:=[]RSHistorySeat{}
  for seats.Next(){var p RSHistorySeat;var subject,difficulty sql.NullString;if err=seats.Scan(&p.Index,&p.Controller,&subject,&difficulty);err!=nil{seats.Close();return out,err};p.Subject=subject.String;p.Difficulty=difficulty.String;participants=append(participants,p)}
  err=seats.Err();seats.Close();if err!=nil{return out,err}
  if len(participants)!=r.SeatCount{return out,ErrUnavailable}
  out.Matches=append(out.Matches,RSHistoryMatch{ClassicSession:r.ClassicSession,ViewerSeat:seat,VariantID:f.Variant,Scores:f.Scores,Cards:state.Cards,Participants:participants})
 }
 if e=tx.Commit();e!=nil{return out,e};return out,nil
}
