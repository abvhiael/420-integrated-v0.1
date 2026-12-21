package social

import("encoding/json")

// Strict ingress is intentionally separate from persisted v1 journal decoding.
// A duplicate command with an identical ID is reconciled before this check.
func goValidateNewCommand(raw json.RawMessage,a *RulesAdapter,seat int,move json.RawMessage)error{
 if seat<0||seat>1||!noDuplicateJSON(move){return ErrInvalid}
 var fields map[string]json.RawMessage
 if json.Unmarshal(move,&fields)!=nil||fields==nil{return ErrInvalid}
 for k,v:=range fields{if (k!="type"&&k!="point")||string(v)=="null"{return ErrInvalid}}
 action,e:=goAdapterAction(seat,move);if e!=nil{return e}
 if (action.Point!=nil)!=(fields["point"]!=nil){return ErrInvalid}
 if action.Type=="accept"||action.Type=="noresult"{
  frame,e:=a.decode(raw);if e!=nil{return e};s,e:=goAdapterDecode(frame);if e!=nil{return e}
  if s.Accepted[seat]{return ErrConflict}
 }
 return nil
}
