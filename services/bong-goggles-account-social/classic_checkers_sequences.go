package social

import "encoding/json"

// CheckersCaptureSequence describes a complete compulsory capture path.
// Squares includes the origin and each landing; Captured lists removed
// squares in jump order. Promotion terminates the path immediately.
type CheckersCaptureSequence struct {
 Squares []int `json:"squares"`
 Captured []int `json:"captured"`
 Promotes bool `json:"promotes"`
}
type CheckersMaterial struct {
 BlackRemaining int `json:"blackRemaining"`
 RedRemaining int `json:"redRemaining"`
 BlackCaptured int `json:"blackCaptured"`
 RedCaptured int `json:"redCaptured"`
}
// Captured counts pieces lost by the named color, not pieces taken by it.
// Both colors begin with exactly twelve pieces; crowning conserves material.
func ckMaterial(board [64]string) CheckersMaterial {
 m:=CheckersMaterial{}
 for _,p:=range board{switch ckOwner(p){case 0:m.BlackRemaining++;case 1:m.RedRemaining++}}
 m.BlackCaptured=12-m.BlackRemaining;m.RedCaptured=12-m.RedRemaining
 return m
}
func ckCaptureSequences(d checkersData,seat int,b *RuleBudget)([]CheckersCaptureSequence,error){
 if seat<0||seat>1||b==nil{return nil,ErrInvalid}
 out:=[]CheckersCaptureSequence{}
 var walk func(checkersData,[]int,[]int)error
 walk=func(pos checkersData,path,captured []int)error{
  if e:=b.Charge(1);e!=nil{return e}
  jumps:=ckMoves(pos,seat,true)
  for _,m:=range jumps{
   if e:=b.Charge(1);e!=nil{return e}
   from,to:=*m.From,*m.To
   mid:=((from/8+to/8)/2)*8+(from%8+to%8)/2
   next:=pos;piece:=pos.Board[from]
   next.Board[from]="";next.Board[mid]="";next.Board[to]=piece;next.Continuation=to
   p:=append([]int(nil),path...)
   if len(p)==0{p=append(p,from)}
   p=append(p,to)
   c:=append(append([]int(nil),captured...),mid)
   crown:=ckMan(piece)&&((seat==0&&to/8==7)||(seat==1&&to/8==0))
   if crown||len(ckMoves(next,seat,true))==0{
    out=append(out,CheckersCaptureSequence{Squares:p,Captured:c,Promotes:crown})
   }else if e:=walk(next,p,c);e!=nil{return e}
  }
  return nil
 }
 if e:=walk(d,nil,nil);e!=nil{return nil,e}
 return out,nil
}
// CheckersCaptureSequences enumerates every complete legal capture path from
// the authoritative saved state. It never accepts a client-supplied board.
// During continuation, paths begin at the locked piece's current square.
func (a *RulesAdapter) CheckersCaptureSequences(raw json.RawMessage,seat int,b *RuleBudget)([]CheckersCaptureSequence,error){
 if a==nil||a.definition.GameID!="checkers"{return nil,ErrInvalid}
 if _,ok:=a.module.(checkersRules);!ok{return nil,ErrInvalid}
 f,e:=a.decode(raw);if e!=nil{return nil,e}
 if f.Terminal||f.Turn!=seat{return nil,ErrForbidden}
 d,e:=ckDecode(f);if e!=nil{return nil,e}
 return ckCaptureSequences(d,seat,b)
}
// CheckersMaterial reads derived accounting from the canonical board, avoiding
// duplicate mutable counters that could diverge during promotion or replay.
func (a *RulesAdapter) CheckersMaterial(raw json.RawMessage)(CheckersMaterial,error){
 if a==nil||a.definition.GameID!="checkers"{return CheckersMaterial{},ErrInvalid}
 if _,ok:=a.module.(checkersRules);!ok{return CheckersMaterial{},ErrInvalid}
 f,e:=a.decode(raw);if e!=nil{return CheckersMaterial{},e}
 d,e:=ckDecode(f);if e!=nil{return CheckersMaterial{},e}
 return ckMaterial(d.Board),nil
}
