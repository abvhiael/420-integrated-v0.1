package social

import (
 "context"
 "database/sql"
 "encoding/json"
)

type BackgammonRollRecord struct {
 Game int `json:"game"`
 Number int `json:"number"`
 Seat int `json:"seat"`
 Dice [2]int `json:"dice"`
 Opening bool `json:"opening"`
 Tie bool `json:"tie"`
 Sequence int64 `json:"sequence"`
}

// History is derived from the immutable seed and committed action hashes;
// no client input or mutable roll-history table is trusted.
func backgammonRollHistory(a *RulesAdapter,initial json.RawMessage,trace []RuleTrace)([]BackgammonRollRecord,error){
 return bgRollHistoryWalk(a,initial,trace,nil)
}

// Optional observer shares the verified deterministic traversal with move history.
func bgRollHistoryWalk(a *RulesAdapter,initial json.RawMessage,trace []RuleTrace,visit func(int,RuleTrace,json.RawMessage,json.RawMessage)error)([]BackgammonRollRecord,error){
 f,e:=a.decode(initial);if e!=nil{return nil,e}
 d,e:=bgDiceDecode(f);if e!=nil{return nil,e}
 seed,e:=CanonicalRuleSeed(initial);if e!=nil{return nil,e}
 r:=RuleRandom{Seed:seed,Domain:backgammonDiceDomain}
 out:=[]BackgammonRollRecord{}
 for i:=0;i<d.OpeningAttempts;i++{
  dice,e:=bgRollPair(&r);if e!=nil{return nil,e}
  seat:=-1;if dice[0]>dice[1]{seat=0};if dice[1]>dice[0]{seat=1}
  if i==d.OpeningAttempts-1{if seat!=f.Turn||dice!=d.Dice||r.Counter!=d.Counter{return nil,ErrInvalid}}else if seat!=-1{return nil,ErrInvalid}
  out=append(out,BackgammonRollRecord{Game:1,Number:1,Seat:seat,Dice:dice,Opening:true,Tie:seat==-1,Sequence:1})
 }
 state:=initial
 for i,t:=range trace{
  next,e:=a.replayFromVerified(state,int64(i)+1,[]RuleTrace{t});if e!=nil{return nil,e}
  var action backgammonDiceAction
  if !strictRuleJSON(t.Action,&action){return nil,ErrInvalid}
  if action.Type=="next-game"{
   prior,e:=a.decode(state);if e!=nil{return nil,e};pd,e:=bgDiceDecode(prior);if e!=nil{return nil,e}
   nf,e:=a.decode(next);if e!=nil{return nil,e};nd,e:=bgDiceDecode(nf);if e!=nil{return nil,e}
   r.Counter=pd.Counter
   for j:=0;j<nd.OpeningAttempts;j++{dice,e:=bgRollPair(&r);if e!=nil{return nil,e};seat:=-1;if dice[0]>dice[1]{seat=0};if dice[1]>dice[0]{seat=1};if j==nd.OpeningAttempts-1{if seat!=nf.Turn||dice!=nd.Dice||r.Counter!=nd.Counter{return nil,ErrInvalid}}else if seat!=-1{return nil,ErrInvalid};out=append(out,BackgammonRollRecord{Game:nd.Game,Number:nd.RollNumber,Seat:seat,Dice:dice,Opening:true,Tie:seat==-1,Sequence:t.Sequence})}
  }
  if action.Type=="roll"{
   f,e:=a.decode(next);if e!=nil{return nil,e}
   d,e:=bgDiceDecode(f);if e!=nil{return nil,e}
   out=append(out,BackgammonRollRecord{Game:d.Game,Number:d.RollNumber,Seat:t.Seat,Dice:d.Dice,Sequence:t.Sequence})
  }
  if visit!=nil{if e=visit(i,t,state,next);e!=nil{return nil,e}}
  state=next
 }
 return out,nil
}

// BackgammonRollHistory is a participant-authorized read-only recovery
// path. A cold process verifies genesis, journal and persisted snapshot
// before exposing any past roll; it never generates a fresh roll.
func (s *ClassicSessions) BackgammonRollHistory(ctx context.Context,viewer,id string)([]BackgammonRollRecord,error){
 if !uuid.MatchString(viewer)||!uuid.MatchString(id){return nil,ErrInvalid}
 tx,e:=s.Store.DB.BeginTx(ctx,&sql.TxOptions{ReadOnly:true,Isolation:sql.LevelRepeatableRead});if e!=nil{return nil,e};defer tx.Rollback()
 rec,e:=scanClassicSession(tx.QueryRowContext(ctx,"SELECT "+classicSessionFields+" FROM bg_account_social.classic_sessions WHERE id=$1",id));if e!=nil{return nil,e}
 if rec.GameID!=BackgammonGameID{return nil,ErrInvalid}
 if _,e=s.participant(ctx,tx,rec.RoomID,viewer);e!=nil{return nil,e}
 rule,e:=s.rule(rec.GameID,rec.RulesVersion,rec.RulesHash);if e!=nil{return nil,e}
 a,ok:=rule.(*RulesAdapter);if !ok{return nil,ErrUnavailable}
 if _,ok=a.module.(backgammonDiceRules);!ok{return nil,ErrUnavailable}
 var out []BackgammonRollRecord
 e=s.verifyRulesTraceTx(ctx,tx,rec,a,func(initial json.RawMessage,trace []RuleTrace)error{var err error;out,err=backgammonRollHistory(a,initial,trace);return err})
 if e!=nil{return nil,e};if e=tx.Commit();e!=nil{return nil,e};return out,nil
}
