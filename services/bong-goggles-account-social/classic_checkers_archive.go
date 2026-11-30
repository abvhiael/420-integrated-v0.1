package social

import (
 "context"
 "database/sql"
 "encoding/json"
 "time"
)

type CheckersRecordedMatch struct {
 ClassicSession
 ViewerSeat int `json:"viewerSeat"`
 Opponent CheckersPlayer `json:"opponent"`
 DurationSeconds int64 `json:"durationSeconds"`
 Result string `json:"result"`
}
type CheckersPersonalHistory struct {
 Matches []CheckersRecordedMatch `json:"matches"`
 Stats ClassicHistoryStats `json:"stats"`
 Invitations []CheckersInvitation `json:"invitations"`
 Achievements []string `json:"achievements"`
}
type CheckersInvitation struct {
 RoomID string `json:"roomId"`
 Seat int `json:"seat"`
 Inviter string `json:"inviter"`
 ExpiresAt time.Time `json:"expiresAt"`
 Revision int64 `json:"revision"`
 SourceSessionID string `json:"sourceSessionId,omitempty"`
}
type CheckersReplayFrame struct {
 Sequence int64 `json:"sequence"`
 State json.RawMessage `json:"state"`
 Move *CheckersHistoryMove `json:"move,omitempty"`
 Capture bool `json:"capture"`
 Promotion bool `json:"promotion"`
}

// Select the game before limiting results; apply the same participant and
// block policy as the session API. Statistics cover the visible recent sample.
func(s *ClassicSessions) CheckersPersonalHistory(ctx context.Context,viewer string)(CheckersPersonalHistory,error){
 draws:=0
 out:=CheckersPersonalHistory{Matches:[]CheckersRecordedMatch{},Invitations:[]CheckersInvitation{},Achievements:[]string{},Stats:ClassicHistoryStats{Draws:&draws}}
 if !uuid.MatchString(viewer){return out,ErrInvalid}
 rows,e:=s.Store.DB.QueryContext(ctx,`SELECT sess.id FROM bg_account_social.classic_sessions sess
 WHERE sess.game_id='checkers' AND EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats p WHERE p.room_id=sess.room_id AND p.controller='human' AND p.subject=$1)
 AND NOT EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats p JOIN bg_account_social.blocks b ON (b.blocker=$1 AND b.blocked=p.subject) OR (b.blocked=$1 AND b.blocker=p.subject) WHERE p.room_id=sess.room_id)
 ORDER BY CASE WHEN sess.status='active' THEN 0 ELSE 1 END,sess.updated_at DESC,sess.id DESC LIMIT 30`,viewer)
 if e!=nil{return out,e}
 ids:=[]string{}
 for rows.Next(){var id string;if e=rows.Scan(&id);e!=nil{rows.Close();return out,e};ids=append(ids,id)}
 e=rows.Err();rows.Close();if e!=nil{return out,e}
 for _,id:=range ids{
  v,e:=s.Get(ctx,viewer,id);if e!=nil{return out,e}
  players,e:=s.CheckersPlayers(ctx,viewer,id,v.Sequence);if e!=nil{return out,e}
  var started,ended time.Time
  e=s.Store.DB.QueryRowContext(ctx,`SELECT min(created_at),max(created_at) FROM bg_account_social.classic_session_events WHERE session_id=$1`,id).Scan(&started,&ended)
  if e!=nil{return out,e}
  m:=CheckersRecordedMatch{ClassicSession:v.ClassicSession,ViewerSeat:v.ViewerSeat,Opponent:players[1-v.ViewerSeat],DurationSeconds:int64(ended.Sub(started)/time.Second),Result:"active"}
  if v.Status!="active"{
   m.Result="expired"
   if v.Status=="finished"||v.Status=="resigned"{
    out.Stats.Completed++;out.Stats.SampleSize++
    if v.WinnerSeat==nil{m.Result="draw";draws++}else if *v.WinnerSeat==v.ViewerSeat{m.Result="win";out.Stats.Wins++}else{m.Result="loss";out.Stats.Losses++}
   }
  }
  if m.Result=="win"||m.Result=="loss"||m.Result=="draw"{ids,e:=s.checkersMatchAchievements(ctx,viewer,m);if e!=nil{return out,e};for _,id:=range ids{found:=false;for _,existing:=range out.Achievements{if existing==id{found=true;break}};if !found{out.Achievements=append(out.Achievements,id)}}}
  out.Matches=append(out.Matches,m)
 }
 rows,e=s.Store.DB.QueryContext(ctx,`SELECT i.room_id,i.seat_index,i.inviter,i.expires_at,r.revision,COALESCE(m.source_session_id::text,'')
 FROM bg_account_social.classic_room_invites i JOIN bg_account_social.classic_rooms r ON r.id=i.room_id
 LEFT JOIN bg_account_social.classic_match_requests m ON m.room_id=r.id
 WHERE i.target=$1 AND i.status='pending' AND i.expires_at>clock_timestamp()
 AND r.game_id='checkers' AND r.status IN ('open','ready')
 AND NOT EXISTS(SELECT 1 FROM bg_account_social.classic_room_seats p JOIN bg_account_social.blocks b ON (b.blocker=$1 AND b.blocked=p.subject) OR (b.blocked=$1 AND b.blocker=p.subject) WHERE p.room_id=r.id)
 ORDER BY i.created_at DESC,i.id DESC LIMIT 20`,viewer)
 if e!=nil{return out,e};defer rows.Close()
 for rows.Next(){var i CheckersInvitation;if e=rows.Scan(&i.RoomID,&i.Seat,&i.Inviter,&i.ExpiresAt,&i.Revision,&i.SourceSessionID);e!=nil{return out,e};out.Invitations=append(out.Invitations,i)}
 return out,rows.Err()
}

// A bounded replay page is derived from verified immutable genesis and
// canonical actions. No seed, private frame or internal hash is exposed.
func(s *ClassicSessions) CheckersReplay(ctx context.Context,viewer,id string,after int64)([]CheckersReplayFrame,int64,error){
 if !uuid.MatchString(viewer)||!uuid.MatchString(id)||after<0{return nil,0,ErrInvalid}
 tx,e:=s.Store.DB.BeginTx(ctx,&sql.TxOptions{ReadOnly:true,Isolation:sql.LevelRepeatableRead});if e!=nil{return nil,0,e};defer tx.Rollback()
 rec,e:=scanClassicSession(tx.QueryRowContext(ctx,"SELECT "+classicSessionFields+" FROM bg_account_social.classic_sessions WHERE id=$1",id));if e==sql.ErrNoRows{return nil,0,ErrNotFound};if e!=nil{return nil,0,e}
 seat,e:=s.participant(ctx,tx,rec.RoomID,viewer);if e!=nil{return nil,0,e}
 if rec.GameID!="checkers"{return nil,0,ErrNotFound}
 if rec.Status=="active"{return nil,0,ErrConflict}
 rule,e:=s.rule(rec.GameID,rec.RulesVersion,rec.RulesHash);if e!=nil{return nil,0,e}
 a,ok:=rule.(*RulesAdapter);if !ok{return nil,0,ErrUnavailable}
 if _,ok=a.module.(checkersRules);!ok{return nil,0,ErrUnavailable}
 out:=[]CheckersReplayFrame{}
 e=s.verifyRulesTraceTx(ctx,tx,rec,a,func(initial json.RawMessage,trace []RuleTrace)error{
  state:=initial
  if after==0{v,e:=a.View(state,seat);if e!=nil{return e};out=append(out,CheckersReplayFrame{Sequence:1,State:v})}
  for _,step:=range trace{
   if e:=ctx.Err();e!=nil{return e}
   if len(out)>=64{break}
   var m checkersMove;if !strictRuleJSON(step.Action,&m){return ErrUnavailable}
   prior,e:=a.decode(state);if e!=nil{return e};d,e:=ckDecode(prior);if e!=nil{return e}
   next,_,_,_,e:=a.Apply(state,step.Seat,step.Action);if e!=nil{return e}
   if step.Sequence>after{
    v,e:=a.View(next,seat);if e!=nil{return e}
    frame:=CheckersReplayFrame{Sequence:step.Sequence,State:v,Move:&CheckersHistoryMove{Sequence:step.Sequence,Seat:step.Seat,Type:m.Type,From:m.From,To:m.To}}
    if m.From!=nil&&m.To!=nil{f,t:=*m.From,*m.To;frame.Capture=f/8-t/8==2||t/8-f/8==2;frame.Promotion=ckMan(d.Board[f])&&(step.Seat==0&&t/8==7||step.Seat==1&&t/8==0)}
    out=append(out,frame)
   }
   state=next
  }
  if rec.Status=="timed_out"&&rec.Sequence>after&&len(out)<64{v,e:=s.view(rec,seat);if e!=nil{return e};out=append(out,CheckersReplayFrame{Sequence:rec.Sequence,State:v.PrivateView})}
  return nil
 });if e!=nil{return nil,0,e}
 if after>rec.Sequence{return nil,0,ErrInvalid}
 if e=tx.Commit();e!=nil{return nil,0,e};return out,rec.Sequence,nil
}
