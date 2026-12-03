package social

import (
 "context"
 "database/sql"
)

type BackgammonPlayer struct {
 Seat int `json:"seat"`
 Kind string `json:"kind"`
 Name string `json:"name"`
 Difficulty string `json:"difficulty,omitempty"`
}

// BackgammonPlayers is scoped to an authenticated match participant, not a
// public room or a caller-supplied account identifier.
func (s *ClassicSessions) BackgammonPlayers(ctx context.Context,viewer,id string,sequence int64)([]BackgammonPlayer,error){
 tx,e:=s.Store.DB.BeginTx(ctx,&sql.TxOptions{ReadOnly:true,Isolation:sql.LevelRepeatableRead})
 if e!=nil{return nil,e};defer tx.Rollback()
 rec,e:=scanClassicSession(tx.QueryRowContext(ctx,"SELECT "+classicSessionFields+" FROM bg_account_social.classic_sessions WHERE id=$1",id))
 if e!=nil{return nil,e}
 if _,e=s.participant(ctx,tx,rec.RoomID,viewer);e!=nil{return nil,e}
 if rec.GameID!=BackgammonGameID{return nil,ErrNotFound}
 if rec.Sequence!=sequence{return nil,ErrConflict}
 rule,e:=s.rule(rec.GameID,rec.RulesVersion,rec.RulesHash);if e!=nil{return nil,e}
 a,ok:=rule.(*RulesAdapter);if !ok{return nil,ErrUnavailable}
 if _,ok:=a.module.(backgammonDiceRules);!ok{return nil,ErrUnavailable}
 if e=s.verifyRulesTx(ctx,tx,rec,a);e!=nil{return nil,ErrUnavailable}
 rows,e:=tx.QueryContext(ctx,"SELECT rs.seat_index,rs.controller,COALESCE(m.display_name,''),COALESCE(rs.difficulty,'') FROM bg_account_social.classic_room_seats rs LEFT JOIN bg_account_social.members m ON m.subject=rs.subject WHERE rs.room_id=$1 ORDER BY rs.seat_index",rec.RoomID)
 if e!=nil{return nil,e};defer rows.Close()
 out:=[]BackgammonPlayer{}
 for rows.Next(){
  var p BackgammonPlayer
  if e=rows.Scan(&p.Seat,&p.Kind,&p.Name,&p.Difficulty);e!=nil{return nil,e}
  if p.Seat!=len(out)||p.Seat>1{return nil,ErrUnavailable}
  switch p.Kind{
  case "human":if p.Name==""||p.Difficulty!=""{return nil,ErrUnavailable}
  case "bot":
   if p.Difficulty!="easy"&&p.Difficulty!="medium"&&p.Difficulty!="hard"{return nil,ErrUnavailable}
   p.Name="Computer"
  default:return nil,ErrUnavailable
  }
  out=append(out,p)
 }
 if e=rows.Err();e!=nil{return nil,e};rows.Close()
 if len(out)!=2{return nil,ErrUnavailable}
 if e=tx.Commit();e!=nil{return nil,e};return out,nil
}
