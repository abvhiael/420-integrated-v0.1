package social

import (
 "context"
 "database/sql"
 "encoding/json"
)

// CheckersActions returns the exact authoritative actions at a verified revision.
// No internal position, repetition journal, bot policy or private seed leaves
// the service. A concurrent move makes the requested revision stale.
func (s *ClassicSessions) CheckersActions(ctx context.Context,viewer,id string,sequence int64)([]json.RawMessage,error){
 tx,e:=s.Store.DB.BeginTx(ctx,&sql.TxOptions{ReadOnly:true,Isolation:sql.LevelRepeatableRead})
 if e!=nil{return nil,e};defer tx.Rollback()
 rec,e:=scanClassicSession(tx.QueryRowContext(ctx,"SELECT "+classicSessionFields+" FROM bg_account_social.classic_sessions WHERE id=$1",id))
 if e!=nil{return nil,e}
 seat,e:=s.participant(ctx,tx,rec.RoomID,viewer);if e!=nil{return nil,e}
 if rec.GameID!="checkers"{return nil,ErrNotFound}
 if rec.Sequence!=sequence{return nil,ErrConflict}
 rule,e:=s.rule(rec.GameID,rec.RulesVersion,rec.RulesHash);if e!=nil{return nil,e}
 a,ok:=rule.(*RulesAdapter);if !ok{return nil,ErrUnavailable}
 if _,ok:=a.module.(checkersRules);!ok{return nil,ErrUnavailable}
 if e=s.verifyRulesTx(ctx,tx,rec,a);e!=nil{return nil,ErrUnavailable}
 out:=[]json.RawMessage{}
 if rec.Status=="active"{
  out,e=a.LegalActions(rec.State,seat);if e!=nil{return nil,e}
 }
 if e=tx.Commit();e!=nil{return nil,e}
 return out,nil
}

// CheckersHistory exposes only canonical public-board actions, not seeds,
// internal state, hashes or journal metadata from other game adapters.
type CheckersHistoryMove struct {
 Sequence int64 `json:"sequence"`
 Seat int `json:"seat"`
 Type string `json:"type"`
 From *int `json:"from,omitempty"`
 To *int `json:"to,omitempty"`
}
func (s *ClassicSessions) CheckersHistory(ctx context.Context,viewer,id string,sequence int64)([]CheckersHistoryMove,string,error){
 tx,e:=s.Store.DB.BeginTx(ctx,&sql.TxOptions{ReadOnly:true,Isolation:sql.LevelRepeatableRead})
 if e!=nil{return nil,"",e};defer tx.Rollback()
 rec,e:=scanClassicSession(tx.QueryRowContext(ctx,"SELECT "+classicSessionFields+" FROM bg_account_social.classic_sessions WHERE id=$1",id))
 if e!=nil{return nil,"",e}
 if _,e=s.participant(ctx,tx,rec.RoomID,viewer);e!=nil{return nil,"",e}
 if rec.GameID!="checkers"{return nil,"",ErrNotFound}
 if rec.Sequence!=sequence{return nil,"",ErrConflict}
 rule,e:=s.rule(rec.GameID,rec.RulesVersion,rec.RulesHash);if e!=nil{return nil,"",e}
 a,ok:=rule.(*RulesAdapter);if !ok{return nil,"",ErrUnavailable}
 if _,ok:=a.module.(checkersRules);!ok{return nil,"",ErrUnavailable}
 out:=[]CheckersHistoryMove{}
 e=s.verifyRulesTraceTx(ctx,tx,rec,a,func(_ json.RawMessage,trace []RuleTrace)error{
  for _,step:=range trace{
   var m checkersMove
   if !strictRuleJSON(step.Action,&m){return ErrUnavailable}
   switch m.Type{
   case "move","move-offer-draw":if m.From==nil||m.To==nil||!ckDark(*m.From)||!ckDark(*m.To){return ErrUnavailable}
   case "resign","accept-draw":if m.From!=nil||m.To!=nil{return ErrUnavailable}
   default:return ErrUnavailable
   }
   out=append(out,CheckersHistoryMove{step.Sequence,step.Seat,m.Type,m.From,m.To})
  }
  return nil
 })
 if e!=nil{return nil,"",e}
 frame,e:=a.decode(rec.State);if e!=nil{return nil,"",e}
 d,e:=ckDecode(frame);if e!=nil{return nil,"",e}
 if e=tx.Commit();e!=nil{return nil,"",e}
 if rec.Status=="timed_out"{return out,"timed_out",nil}
 return out,d.Reason,nil
}
