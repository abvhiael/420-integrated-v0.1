package social

import (
 "context"
 "database/sql"
 "encoding/json"
 fh "github.com/420integrated/420-integrated/packages/fivehundred"
)
type FHRecord struct {
 Matches int `json:"matches"`
 Wins int `json:"wins"`
 Losses int `json:"losses"`
 Abandoned int `json:"abandoned"`
}
func (r *FHRecord) record(status string,won bool){if status=="active"{return};r.Matches++;if status!="finished"{r.Abandoned++;return};if won{r.Wins++}else{r.Losses++}}
type FHContractRecord struct{
 Attempted int `json:"attempted"`
 Made int `json:"made"`
 Failed int `json:"failed"`
 Points int `json:"points"`
}
type FHHistorySeat struct{Index int `json:"index"`;Controller string `json:"controller"`;Subject string `json:"subject,omitempty"`;Difficulty string `json:"difficulty,omitempty"`}
type FHHistoryMatch struct{
 ClassicSession
 ViewerSeat int `json:"viewerSeat"`
 Scores [2]int `json:"scores"`
 Participants []FHHistorySeat `json:"participants"`
 Settlements []fh.Settlement `json:"settlements"`
}
type FHHistory struct{
 Matches []FHHistoryMatch `json:"matches"`
 Invitations []ClassicPendingInvitation `json:"invitations"`
 Stats FHRecord `json:"stats"`
 Partnerships map[string]*FHRecord `json:"partnerships"`
 Difficulties map[string]*FHRecord `json:"difficulties"`
 Contracts map[string]*FHContractRecord `json:"contracts"`
 Limit int `json:"limit"`
}
func fh06Settlements(ctx context.Context,a *RulesAdapter,initial json.RawMessage,trace []RuleTrace)([]fh.Settlement,error){
 state:=initial;out:=[]fh.Settlement{};prev:=0
 for _,step:=range trace{
  if e:=ctx.Err();e!=nil{return nil,e}
  next,e:=a.replayFromVerified(state,step.Sequence-1,[]RuleTrace{step});if e!=nil{return nil,e}
  f,e:=a.decode(next);if e!=nil{return nil,e};var v fh.State;if json.Unmarshal(f.Data,&v)!=nil{return nil,ErrUnavailable}
  if v.CompletedHands!=prev{if v.CompletedHands!=prev+1||v.LastSettlement==nil{return nil,ErrUnavailable};out=append(out,*v.LastSettlement);prev=v.CompletedHands}
  state=next
 };return out,nil
}
// A bounded recent-match sample, not lifetime totals. Only verified completed
// matches count as wins/losses or contract statistics; abandonment is separate.
// No raw engine snapshots, private action payloads or shuffle seeds are returned.
func(s *ClassicSessions) FiveHundredHistory(ctx context.Context,viewer string)(FHHistory,error){
 out:=FHHistory{Matches:[]FHHistoryMatch{},Invitations:[]ClassicPendingInvitation{},Partnerships:map[string]*FHRecord{},Difficulties:map[string]*FHRecord{},Contracts:map[string]*FHContractRecord{},Limit:20}
 if !uuid.MatchString(viewer){return out,ErrInvalid}
 for _,d:=range []string{"easy","medium","hard","human-only"}{out.Difficulties[d]=&FHRecord{}}
 for _,c:=range fh.Contracts(){out.Contracts[c]=&FHContractRecord{}}
 tx,e:=s.Store.DB.BeginTx(ctx,&sql.TxOptions{ReadOnly:true,Isolation:sql.LevelRepeatableRead});if e!=nil{return out,e};defer tx.Rollback()
 rows,e:=tx.QueryContext(ctx,"SELECT "+classicSessionFields+" FROM bg_account_social.classic_sessions sess WHERE sess.game_id=$2 AND EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats p WHERE p.room_id=sess.room_id AND p.controller='human' AND p.subject=$1) AND NOT EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats o JOIN bg_account_social.blocks b ON (b.blocker=$1 AND b.blocked=o.subject) OR (b.blocked=$1 AND b.blocker=o.subject) WHERE o.room_id=sess.room_id AND o.subject IS NOT NULL) ORDER BY sess.updated_at DESC,sess.id DESC LIMIT 20",viewer,FiveHundredGameID)
 if e!=nil{return out,e};records:=[]classicSessionRecord{}
 for rows.Next(){r,err:=scanClassicSession(rows);if err!=nil{rows.Close();return out,err};records=append(records,r)};e=rows.Err();rows.Close();if e!=nil{return out,e}
 for _,r:=range records{
  seat,err:=s.participant(ctx,tx,r.RoomID,viewer);if err!=nil{return out,err}
  rule,err:=s.rule(r.GameID,r.RulesVersion,r.RulesHash);if err!=nil{return out,err};a,ok:=rule.(*RulesAdapter);if !ok||!isCanonicalFHModule(a.module){return out,ErrUnavailable}
  var settlements []fh.Settlement
  err=s.verifyRulesTraceTx(ctx,tx,r,a,func(initial json.RawMessage,trace []RuleTrace)error{var e error;settlements,e=fh06Settlements(ctx,a,initial,trace);return e});if err!=nil{return out,err}
  f,err:=a.decode(r.State);if err!=nil{return out,err};var state fh.State
  if json.Unmarshal(f.Data,&state)!=nil||seat<0||seat>3||len(settlements)!=state.CompletedHands{return out,ErrUnavailable}
  m:=FHHistoryMatch{ClassicSession:r.ClassicSession,ViewerSeat:seat,Scores:state.Scores,Participants:[]FHHistorySeat{},Settlements:settlements}
  rs,err:=tx.QueryContext(ctx,"SELECT seat_index,controller,subject,difficulty FROM bg_account_social.classic_room_seats WHERE room_id=$1 ORDER BY seat_index",r.RoomID);if err!=nil{return out,err}
  for rs.Next(){var p FHHistorySeat;var sub,diff sql.NullString;if err=rs.Scan(&p.Index,&p.Controller,&sub,&diff);err!=nil{rs.Close();return out,err};p.Subject=sub.String;p.Difficulty=diff.String;if p.Index!=len(m.Participants){rs.Close();return out,ErrUnavailable};m.Participants=append(m.Participants,p)}
  err=rs.Err();rs.Close();if err!=nil{return out,err};if len(m.Participants)!=4{return out,ErrUnavailable}
  if r.Status=="finished"&&(!f.Terminal||state.Winner<0||state.Winner>1){return out,ErrUnavailable}
  won:=state.Winner==seat%2
  if r.Status!="active"{
   out.Stats.record(r.Status,won)
   partner:=m.Participants[(seat+2)%4];key:=partner.Subject;if partner.Controller=="bot"{key="computer:"+partner.Difficulty};if key==""{return out,ErrUnavailable}
   if out.Partnerships[key]==nil{out.Partnerships[key]=&FHRecord{}};out.Partnerships[key].record(r.Status,won)
   levels:=map[string]bool{};for _,p:=range m.Participants{if p.Index%2!=seat%2&&p.Controller=="bot"{if out.Difficulties[p.Difficulty]==nil{return out,ErrUnavailable};levels[p.Difficulty]=true}}
   if len(levels)==0{levels["human-only"]=true};for d:=range levels{out.Difficulties[d].record(r.Status,won)}
   if r.Status=="finished"{for _,v:=range settlements{if v.Bidder%2!=seat%2{continue};c:=out.Contracts[v.Contract];if c==nil{return out,ErrUnavailable};c.Attempted++;if v.Success{c.Made++;c.Points+=v.Points}else{c.Failed++}}}
  }
  out.Matches=append(out.Matches,m)
 }
 invites,e:=tx.QueryContext(ctx,`SELECT i.room_id,i.seat_index,i.inviter,i.expires_at FROM bg_account_social.classic_room_invites i JOIN bg_account_social.classic_rooms r ON r.id=i.room_id WHERE i.target=$1 AND i.status='pending' AND i.expires_at>clock_timestamp() AND r.game_id=$2 AND r.status IN ('open','ready') AND NOT EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats rs JOIN bg_account_social.blocks b ON (b.blocker=$1 AND b.blocked=rs.subject) OR (b.blocked=$1 AND b.blocker=rs.subject) WHERE rs.room_id=i.room_id AND rs.subject IS NOT NULL) ORDER BY i.created_at DESC,i.id DESC LIMIT 20`,viewer,FiveHundredGameID)
 if e!=nil{return out,e};for invites.Next(){var i ClassicPendingInvitation;var at sql.NullTime;if e=invites.Scan(&i.RoomID,&i.Seat,&i.Inviter,&at);e!=nil{invites.Close();return out,e};if !at.Valid{invites.Close();return out,ErrUnavailable};i.ExpiresAt=at.Time.UTC().Format("2006-01-02T15:04:05Z07:00");out.Invitations=append(out.Invitations,i)};e=invites.Err();invites.Close();if e!=nil{return out,e}
 if e=tx.Commit();e!=nil{return out,e};return out,nil
}
