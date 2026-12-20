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
}
func goClockForProfile(profile string)(int64,error){
 switch profile {
 case "timed","10+0":return 600000,nil
 case "5+0":return 300000,nil
 case "30+0":return 1800000,nil
 case "60+0":return 3600000,nil
 default:return 0,ErrInvalid
 }
}
func(t *goTimedState)deadline(phase string,seat int)*time.Time{
 if t==nil||phase!="active"||seat<0||seat>1{return nil}
 d:=time.UnixMilli(t.At+t.Remaining[seat]).UTC();return &d
}
func goTimingFromFrame(f RuleFrame)(*goTimedState,error){
 var p goPacked
 if !strictRuleJSON(f.Data,&p){return nil,ErrInvalid}
 return p.Timing,nil
}
func goValidateTiming(t *goTimedState,s GoState,timeout bool)error{
 if t==nil{if timeout{return ErrInvalid};return nil}
 cap,e:=goClockForProfile(t.Profile)
 if e!=nil||t.At<=0||t.At>253402300799999-cap{return ErrInvalid}
 for _,b:=range t.Remaining{if b<0||b>cap{return ErrInvalid}}
 if timeout{
  if s.Phase!="active"||s.Turn<1||s.Turn>2||t.Remaining[s.Turn-1]!=0||t.Remaining[2-s.Turn]<=0{return ErrInvalid}
 }else if t.Remaining[0]<=0||t.Remaining[1]<=0{return ErrInvalid}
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
  if f.Phase!="active"||seat!=f.Turn||elapsed<t.Remaining[seat]{return nil,0,false,nil,ErrInvalid}
  s,e:=goAdapterDecode(f);if e!=nil{return nil,0,false,nil,e}
  t.Remaining[seat]=0;t.At=event.At
  s.History=append(s.History,GoAction{Type:"timeout",Actor:seat+1});goEnd(&s,2-seat,"timeout")
  var p goPacked;if !strictRuleJSON(f.Data,&p){return nil,0,false,nil,ErrInvalid}
  p.Timing=&t;f.Data,e=json.Marshal(p);if e!=nil{return nil,0,false,nil,e}
  f,e=goAdapterFrame(f,s);if e!=nil{return nil,0,false,nil,e}
  next,e:=a.encode(f);return next,-1,true,f.Winner,e
 }
 if f.Phase=="active"{
  if elapsed>=t.Remaining[f.Turn]{return nil,0,false,nil,ErrConflict}
  t.Remaining[f.Turn]-=elapsed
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
