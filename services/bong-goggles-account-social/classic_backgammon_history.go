package social

import (
 "context"
 "database/sql"
 "encoding/json"
 "errors"
)

type BackgammonHistoryEntry struct {
 Sequence int64 `json:"sequence"`
 Game int `json:"game"`
 Kind string `json:"kind"`
 Seat int `json:"seat"`
 Dice *[2]int `json:"dice,omitempty"`
 Move *BackgammonMove `json:"move,omitempty"`
 Hit bool `json:"hit,omitempty"`
 BarEntry bool `json:"barEntry,omitempty"`
 BearingOff bool `json:"bearingOff,omitempty"`
 Cube int `json:"cube,omitempty"`
 Result *BackgammonGameResult `json:"result,omitempty"`
 Winner *int `json:"winner,omitempty"`
}

func bgMoveHistory(a *RulesAdapter,initial json.RawMessage,trace []RuleTrace)([]BackgammonHistoryEntry,error){
 out:=make([]BackgammonHistoryEntry,0,len(trace))
 // Collect non-dice events during the same verified traversal used for rolls.
 rolls,e:=bgRollHistoryWalk(a,initial,trace,func(i int,t RuleTrace,state,next json.RawMessage)error{
  prior,e:=a.decode(state);if e!=nil{return e};pd,e:=bgDiceDecode(prior);if e!=nil{return e}
  nf,e:=a.decode(next);if e!=nil{return e};nd,e:=bgDiceDecode(nf);if e!=nil{return e}
  var action backgammonDiceAction
  if !strictRuleJSON(t.Action,&action){return ErrInvalid}
  item:=BackgammonHistoryEntry{Sequence:t.Sequence,Game:pd.Game,Kind:action.Type,Seat:t.Seat}
  switch action.Type{
  case "roll","next-game":
  case "move":
   if action.Move==nil{return ErrInvalid}
   item.Move=action.Move;item.Hit=nd.Position.Bar[1-t.Seat]>pd.Position.Bar[1-t.Seat]
   item.BarEntry=action.Move.From==BackgammonBar;item.BearingOff=action.Move.To==BackgammonOff
   out=append(out,item)
  case "double":
   item.Cube=pd.Cube.Value*2;out=append(out,item)
  case "take","drop":
   item.Cube=nd.Cube.Value;out=append(out,item)
  case "pass":
   out=append(out,item)
  default:return ErrInvalid
  }
  if len(nd.Results)>len(pd.Results){
   if len(nd.Results)!=len(pd.Results)+1{return ErrInvalid}
   result:=nd.Results[len(pd.Results)]
   out=append(out,BackgammonHistoryEntry{Sequence:t.Sequence,Game:pd.Game,Kind:"game-result",Seat:result.Winner,Result:&result})
  }
  return nil
 })
 if e!=nil{return nil,e}
 // Merge ordered streams, preserving opening ties and placing rolls before
 // other entries at the same authoritative sequence.
 merged:=make([]BackgammonHistoryEntry,0,len(out)+len(rolls))
 cursor:=0
 for _,r:=range rolls{
  for cursor<len(out)&&out[cursor].Sequence<r.Sequence{merged=append(merged,out[cursor]);cursor++}
  kind:="roll";if r.Opening{kind="opening-roll"};if r.Tie{kind="opening-tie"}
  dice:=r.Dice;merged=append(merged,BackgammonHistoryEntry{Sequence:r.Sequence,Game:r.Game,Kind:kind,Seat:r.Seat,Dice:&dice})
 }
 merged=append(merged,out[cursor:]...)
 return merged,nil
}

// BackgammonMoveHistory uses an authorized repeatable-read snapshot and
// verifies the complete journal before returning a bounded sequence page.
func(s *ClassicSessions) BackgammonMoveHistory(ctx context.Context,viewer,id string,after int64)([]BackgammonHistoryEntry,int64,int64,error){
 if !uuid.MatchString(viewer)||!uuid.MatchString(id)||after<0{return nil,0,0,ErrInvalid}
 tx,e:=s.Store.DB.BeginTx(ctx,&sql.TxOptions{ReadOnly:true,Isolation:sql.LevelRepeatableRead});if e!=nil{return nil,0,0,e};defer tx.Rollback()
 rec,e:=scanClassicSession(tx.QueryRowContext(ctx,"SELECT "+classicSessionFields+" FROM bg_account_social.classic_sessions WHERE id=$1",id))
 if errors.Is(e,sql.ErrNoRows){return nil,0,0,ErrNotFound};if e!=nil{return nil,0,0,e}
 if _,e=s.participant(ctx,tx,rec.RoomID,viewer);e!=nil{return nil,0,0,e}
 if rec.GameID!=BackgammonGameID{return nil,0,0,ErrNotFound}
 if after>rec.Sequence{return nil,0,0,ErrConflict}
 rule,e:=s.rule(rec.GameID,rec.RulesVersion,rec.RulesHash);if e!=nil{return nil,0,0,e}
 a,ok:=rule.(*RulesAdapter);if !ok{return nil,0,0,ErrUnavailable}
 if _,ok=a.module.(backgammonDiceRules);!ok{return nil,0,0,ErrUnavailable}
 var entries []BackgammonHistoryEntry
 e=s.verifyRulesTraceTx(ctx,tx,rec,a,func(initial json.RawMessage,trace []RuleTrace)error{
  var err error;entries,err=bgMoveHistory(a,initial,trace);return err
 });if e!=nil{return nil,0,0,e}
 if rec.Status=="resigned"||rec.Status=="timed_out"||rec.Status=="cancelled"{
  var actor sql.NullInt64
  var kind string
  if e=tx.QueryRowContext(ctx,"SELECT kind,actor_seat FROM bg_account_social.classic_session_events WHERE session_id=$1 AND sequence=$2",id,rec.Sequence).Scan(&kind,&actor);e!=nil{return nil,0,0,e}
  seat:=-1;if actor.Valid{seat=int(actor.Int64)}
  f,e:=a.decode(rec.State);if e!=nil{return nil,0,0,e};d,e:=bgDiceDecode(f);if e!=nil{return nil,0,0,e}
  entries=append(entries,BackgammonHistoryEntry{Sequence:rec.Sequence,Game:d.Game,Kind:rec.Status,Seat:seat,Winner:rec.WinnerSeat})
 }
 high:=rec.Sequence;next:=after+50;if next>high{next=high}
 out:=make([]BackgammonHistoryEntry,0)
 for _,entry:=range entries{if entry.Sequence>after&&entry.Sequence<=next{out=append(out,entry)}}
 if e=tx.Commit();e!=nil{return nil,0,0,e}
 return out,next,high,nil
}
