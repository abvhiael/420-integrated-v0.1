package social

import (
 "context"
 "database/sql"
 "encoding/json"
 "time"
)

// Go uses a fixed, absolute per-player main-time profile. Only the service
// can stamp elapsed time; no timing field is accepted in a submitted move.
type goTimedState struct {
 Profile string `json:"profile"`
 Remaining [2]int64 `json:"remaining"`
 At int64 `json:"at"`
 // Nil preserves the exact legacy absolute-time journal encoding.
 Periods *[2]int `json:"periods,omitempty"`
}
func goClockForProfile(profile string)(int64,error){
 switch profile {
 case "timed","10+0":return 600000,nil
 case "5+0":return 300000,nil
 case "30+0":return 1800000,nil
 case "60+0":return 3600000,nil
 case "10+5x30":return 600000,nil
 case "30+5x30":return 1800000,nil
 case "5+3x60":return 300000,nil
 default:return 0,ErrInvalid
 }
}
// Japanese byo-yomi: lost whole periods never return; a completed move
// restores the surviving current period. Exact final exhaustion is timeout.
func goOvertimeProfile(profile string)(int,int64){
 switch profile{case "10+5x30","30+5x30":return 5,30000;case "5+3x60":return 3,60000};return 0,0
}
func goInitialTiming(profile string,at int64)(*goTimedState,error){
 main,e:=goClockForProfile(profile);if e!=nil{return nil,e}
 t:=&goTimedState{Profile:profile,Remaining:[2]int64{main,main},At:at}
 if n,_:=goOvertimeProfile(profile);n>0{t.Periods=&[2]int{n,n}}
 return t,nil
}
func(t *goTimedState)available(seat int)int64{
 balance:=t.Remaining[seat];if t.Periods!=nil{_,period:=goOvertimeProfile(t.Profile);balance+=int64(t.Periods[seat])*period};return balance
}
func(t *goTimedState)consume(seat int,elapsed int64)bool{
 if elapsed<0||elapsed>=t.available(seat){return false}
 if elapsed<t.Remaining[seat]{t.Remaining[seat]-=elapsed;return true}
 elapsed-=t.Remaining[seat];t.Remaining[seat]=0
 if t.Periods==nil{return false}
 _,period:=goOvertimeProfile(t.Profile);p:=*t.Periods;p[seat]-=int(elapsed/period);t.Periods=&p;return p[seat]>0
}
func(t *goTimedState)deadline(phase string,seat int)*time.Time{
 if t==nil||phase!="active"||seat<0||seat>1{return nil}
 d:=time.UnixMilli(t.At+t.available(seat)).UTC();return &d
}
func goTimingFromFrame(f RuleFrame)(*goTimedState,error){
 var p goPacked
 if !strictRuleJSON(f.Data,&p){return nil,ErrInvalid}
 return p.Timing,nil
}
func goValidateTiming(t *goTimedState,s GoState,timeout bool)error{
 if t==nil{if timeout{return ErrInvalid};return nil}
 cap,e:=goClockForProfile(t.Profile)
 n,period:=goOvertimeProfile(t.Profile)
 if e!=nil||t.At<=0||t.At>253402300799999-cap-int64(n)*period||(t.Periods==nil)!=(n==0){return ErrInvalid}
 for i,b:=range t.Remaining{
  if b<0||b>cap{return ErrInvalid}
  if t.Periods!=nil{p:=t.Periods[i];if p<0||p>n||b>0&&p!=n{return ErrInvalid}}
 }
 if timeout{
  if s.Phase!="active"||s.Turn<1||s.Turn>2||t.available(s.Turn-1)!=0||t.available(2-s.Turn)<=0{return ErrInvalid}
 }else if t.available(0)<=0||t.available(1)<=0{return ErrInvalid}
 return nil
}
func goFrameWithTiming(a *RulesAdapter,raw json.RawMessage,t *goTimedState)(json.RawMessage,error){
 f,e:=a.decode(raw);if e!=nil{return nil,e}
 var p goPacked;if !strictRuleJSON(f.Data,&p){return nil,ErrInvalid}
 p.Timing=t;f.Data,e=json.Marshal(p);if e!=nil{return nil,e};return a.encode(f)
}
type goTimedEvent struct {
 At int64 `json:"at"`
 Move json.RawMessage `json:"move,omitempty"`
}
func(a *RulesAdapter)applyGoTime(raw json.RawMessage,seat int,event goTimedEvent)(json.RawMessage,int,bool,*int,error){
 f,e:=a.decode(raw)
 if e!=nil||!isClassicGo(a)||f.Terminal||seat<0||seat>1{return nil,0,false,nil,ErrInvalid}
 old,e:=goTimingFromFrame(f)
 if e!=nil||old==nil||event.At<old.At||event.At>253402300799999-86400000{return nil,0,false,nil,ErrInvalid}
 t:=*old;elapsed:=event.At-t.At
 if len(event.Move)==0{
  if f.Phase!="active"||seat!=f.Turn||elapsed<t.available(seat){return nil,0,false,nil,ErrInvalid}
  s,e:=goAdapterDecode(f);if e!=nil{return nil,0,false,nil,e}
  t.Remaining[seat]=0;if t.Periods!=nil{p:=*t.Periods;p[seat]=0;t.Periods=&p};t.At=event.At
  s.History=append(s.History,GoAction{Type:"timeout",Actor:seat+1});goEnd(&s,2-seat,"timeout")
  var p goPacked;if !strictRuleJSON(f.Data,&p){return nil,0,false,nil,ErrInvalid}
  p.Timing=&t;f.Data,e=json.Marshal(p);if e!=nil{return nil,0,false,nil,e}
  f,e=goAdapterFrame(f,s);if e!=nil{return nil,0,false,nil,e}
  next,e:=a.encode(f);return next,-1,true,f.Winner,e
 }
 if f.Phase=="active"{
  if !t.consume(f.Turn,elapsed){return nil,0,false,nil,ErrConflict}
 }
 // The ordinary adapter rejects timed frames; only this private, trusted
 // service path can advance the clock.
 untimed,e:=goFrameWithTiming(a,raw,nil);if e!=nil{return nil,0,false,nil,e}
 next,turn,terminal,winner,e:=a.Apply(untimed,seat,event.Move)
 if e!=nil{return nil,0,false,nil,e}
 // Every committed action establishes a new anchor. Non-active phases
 // consume no main time, including confirmation and repetition disputes.
 t.At=event.At
 next,e=goFrameWithTiming(a,next,&t)
 return next,turn,terminal,winner,e
}
func(s *ClassicSessions)expireGoLocked(ctx context.Context,tx *sql.Tx,rec *classicSessionRecord,a *RulesAdapter,now time.Time)error{
 if rec.TurnSeat==nil{return ErrUnavailable}
 seat:=*rec.TurnSeat;event:=goTimedEvent{At:now.UnixMilli()}
 next,_,_,winner,e:=a.applyGoTime(rec.State,seat,event);if e!=nil{return e}
 action,e:=json.Marshal(event);if e!=nil{return e};before:=rec.State
 rec.Sequence++;rec.State=next;rec.Status="finished";rec.FinishedReason="completed"
 rec.TurnSeat=nil;rec.Deadline=nil;rec.WinnerSeat=winner
 _,e=tx.ExecContext(ctx,`UPDATE bg_account_social.classic_sessions SET engine_state=$2,sequence=$3,status='finished',turn_seat=NULL,turn_deadline=NULL,winner_seat=$4,finished_reason='completed',updated_at=clock_timestamp() WHERE id=$1`,rec.ID,string(next),rec.Sequence,winner)
 if e!=nil{return e}
 _,e=tx.ExecContext(ctx,`UPDATE bg_account_social.classic_rooms SET status='completed',revision=revision+1,updated_at=clock_timestamp() WHERE id=$1`,rec.RoomID)
 if e!=nil{return e}
 if e=s.publish(ctx,tx,*rec,"finished",seat);e!=nil{return e}
 return s.saveRuleMove(ctx,tx,rec.ID,rec.Sequence,seat,action,before,next,a)
}
