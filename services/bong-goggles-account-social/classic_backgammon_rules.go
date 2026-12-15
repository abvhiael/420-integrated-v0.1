package social

// BackgammonPosition is the canonical BG-1.1 board representation.
// Positive counts belong to seat 0, negative counts to seat 1.
// Points are indexed 0..23; seat 0 moves toward point 0.
const BackgammonGameID = "backgammon"

type BackgammonPosition struct {
 Points [24]int `json:"points"`
 Bar [2]int `json:"bar"`
 Off [2]int `json:"off"`
}

func InitialBackgammonPosition() BackgammonPosition {
 var p BackgammonPosition
 p.Points[23],p.Points[12],p.Points[7],p.Points[5]=2,5,3,5
 p.Points[0],p.Points[11],p.Points[16],p.Points[18]=-2,-5,-3,-5
 return p
}

func (p BackgammonPosition) Validate() error {
 if p.Off[0]==15&&p.Off[1]==15{return ErrInvalid}
 totals:=[2]int{}
 for _,n:=range p.Points {
  if n < -15 || n > 15 {return ErrInvalid}
  if n>0 {totals[0]+=n} else {totals[1]-=n}
 }
 for i:=0;i<2;i++ {
  if p.Bar[i]<0||p.Bar[i]>15||p.Off[i]<0||p.Off[i]>15||totals[i]+p.Bar[i]+p.Off[i]!=15 {return ErrInvalid}
 }
 return nil
}



// BackgammonBar and BackgammonOff are non-point sentinels.
const BackgammonBar = -1
const BackgammonOff = -2

type BackgammonMove struct {
 From int `json:"from"`
 To int `json:"to"`
 Die int `json:"die"`
}

func (p BackgammonPosition) Winner() int {
 if p.Off[0]==15{return 0}
 if p.Off[1]==15{return 1}
 return -1
}

func bgSign(seat int) int {if seat==0{return 1};return -1}
func bgRelative(seat,point int) int {if seat==0{return point};return 23-point}
func bgPoint(seat,relative int) int {return bgRelative(seat,relative)}

func (p BackgammonPosition) bgHome(seat int) bool {
 if p.Bar[seat]!=0{return false}
 for i,n:=range p.Points {if n*bgSign(seat)>0&&bgRelative(seat,i)>5{return false}}
 return true
}

// bgMoves returns legal single-die moves; turn-wide dice obligations are
// enforced by LegalBackgammonTurns, not by this internal helper.
func (p BackgammonPosition) bgMoves(seat,die int) []BackgammonMove {
 if p.Winner()!=-1{return nil}
 sign:=bgSign(seat)
 var moves []BackgammonMove
 if p.Bar[seat]>0{
  to:=bgPoint(seat,24-die)
  if p.Points[to]*sign>=-1 {moves=append(moves,BackgammonMove{BackgammonBar,to,die})}
  return moves
 }
 home:=p.bgHome(seat)
 for from,n:=range p.Points {
  if n*sign<=0{continue}
  rel:=bgRelative(seat,from); target:=rel-die
  if target>=0 {
   to:=bgPoint(seat,target)
   if p.Points[to]*sign>=-1{moves=append(moves,BackgammonMove{from,to,die})}
   continue
  }
  if !home{continue}
  if target < -1 {
   higher:=false
   for r:=rel+1;r<=5;r++{if p.Points[bgPoint(seat,r)]*sign>0{higher=true;break}}
   if higher{continue}
  }
  moves=append(moves,BackgammonMove{from,BackgammonOff,die})
 }
 return moves
}

func (p BackgammonPosition) bgApply(seat int,m BackgammonMove) BackgammonPosition {
 sign:=bgSign(seat)
 if m.From==BackgammonBar{p.Bar[seat]--}else{p.Points[m.From]-=sign}
 if m.To==BackgammonOff{p.Off[seat]++;return p}
 if p.Points[m.To]==-sign{p.Points[m.To]=0;p.Bar[1-seat]++}
 p.Points[m.To]+=sign
 return p
}

// LegalBackgammonTurns enumerates complete legal move sequences for a roll.
// It enforces maximum playable dice and the higher die when only one can
// be played. A blocked turn is represented by one empty sequence.
func LegalBackgammonTurns(p BackgammonPosition,seat int,dice [2]int)([][]BackgammonMove,error){
 if p.Validate()!=nil||seat<0||seat>1||dice[0]<1||dice[0]>6||dice[1]<1||dice[1]>6||p.Winner()!=-1{return nil,ErrInvalid}
 // Fixed-size recursion scratch avoids allocating a dice slice and a path
 // slice at every explored edge. Only surviving complete turns are copied.
 remaining:=[4]int{dice[0],dice[1]}
 count:=2
 if dice[0]==dice[1]{remaining[2],remaining[3]=dice[0],dice[0];count=4}
 var best [][]BackgammonMove
 max:=-1
 var path [4]BackgammonMove
 var walk func(BackgammonPosition,[4]int,int,int)
 walk=func(pos BackgammonPosition,left [4]int,n,depth int){
  extended:=false
  seen:=[7]bool{}
  for i:=0;i<n;i++{
   die:=left[i]
   if seen[die]{continue};seen[die]=true
   next:=left
   copy(next[i:n-1],left[i+1:n])
   for _,m:=range pos.bgMoves(seat,die){
    extended=true
    path[depth]=m
    walk(pos.bgApply(seat,m),next,n-1,depth+1)
   }
  }
  if extended{return}
  if depth>max{max=depth;best=nil}
  if depth==max{best=append(best,append([]BackgammonMove{},path[:depth]...))}
 }
 walk(p,remaining,count,0)
 if max==1&&dice[0]!=dice[1]{
  high:=dice[0];if dice[1]>high{high=dice[1]}
  var filtered [][]BackgammonMove
  for _,s:=range best{if s[0].Die==high{filtered=append(filtered,s)}}
  if len(filtered)>0{best=filtered}
 }
 return best,nil
}

// ApplyBackgammonTurn validates an entire submitted sequence before mutating
// a value-copy. Invalid, partial or illegal turns leave the original intact.
func ApplyBackgammonTurn(p BackgammonPosition,seat int,dice [2]int,moves []BackgammonMove)(BackgammonPosition,error){
 legal,err:=LegalBackgammonTurns(p,seat,dice);if err!=nil{return p,err}
 for _,seq:=range legal{
  if len(seq)!=len(moves){continue}
  equal:=true;for i,m:=range seq{if m!=moves[i]{equal=false;break}}
  if !equal{continue}
  next:=p;for _,m:=range seq{next=next.bgApply(seat,m)}
  if next.Validate()!=nil{return p,ErrInvalid}
  return next,nil
 }
 return p,ErrInvalid
}

// Gameplay registration remains gated until the session adapter and release
// authorization are independently qualified.

// BackgammonTurnProgress exposes only moves that extend an admissible complete
// roll. Callers must retain the original position, original roll and prefix;
// recomputing from the intermediate board alone loses mandatory-roll obligations.
type BackgammonTurnProgress struct {
 Position BackgammonPosition `json:"position"`
 Next []BackgammonMove `json:"next"`
 Complete bool `json:"complete"`
}

// AdvanceBackgammonTurn validates the entire prefix against the original roll
// and derives the intermediate position without mutating authoritative state.
// The final turn must still be committed through ApplyBackgammonTurn.
func AdvanceBackgammonTurn(p BackgammonPosition,seat int,dice [2]int,prefix []BackgammonMove)(BackgammonTurnProgress,error){
 rejected:=BackgammonTurnProgress{Position:p}
 if len(prefix)>4||p.Validate()!=nil||seat<0||seat>1||dice[0]<1||dice[0]>6||dice[1]<1||dice[1]>6||p.Winner()!=-1{return rejected,ErrInvalid}
 // Compute maximum playable dice over the original roll, then project only
 // the matching prefix. Memoization is local to this call and cannot cross
 // sessions or revisions. Preserve enumeration order and higher-die rule.
 type key struct{position BackgammonPosition; left [7]uint8}
 left:=[7]uint8{}
 left[dice[0]]++;left[dice[1]]++
 if dice[0]==dice[1]{left[dice[0]]=4}
 memo:=make(map[key]int)
 var depth func(BackgammonPosition,[7]uint8)int
 depth=func(pos BackgammonPosition,remaining [7]uint8)int{
  k:=key{pos,remaining}
  if n,ok:=memo[k];ok{return n}
  total:=0;for _,n:=range remaining{total+=int(n)}
  best:=0
  for die:=1;die<=6;die++{
   if remaining[die]==0{continue}
   next:=remaining;next[die]--
   for _,move:=range pos.bgMoves(seat,die){
    n:=1+depth(pos.bgApply(seat,move),next)
    if n>best{best=n}
    if best==total{memo[k]=best;return best}
   }
  }
  memo[k]=best;return best
 }
 max:=depth(p,left)
 high:=dice[0];if dice[1]>high{high=dice[1]}
 requireHigh:=max==1&&dice[0]!=dice[1]&&len(p.bgMoves(seat,high))>0
 pos:=p
 for i,move:=range prefix{
  if move.Die<1||move.Die>6||left[move.Die]==0||i==0&&requireHigh&&move.Die!=high{return rejected,ErrInvalid}
  found:=false
  for _,candidate:=range pos.bgMoves(seat,move.Die){if candidate==move{found=true;break}}
  if !found{return rejected,ErrInvalid}
  left[move.Die]--;pos=pos.bgApply(seat,move)
  if i+1+depth(pos,left)!=max{return rejected,ErrInvalid}
 }
 progress:=BackgammonTurnProgress{Position:pos,Next:make([]BackgammonMove,0),Complete:len(prefix)==max}
 if progress.Complete{return progress,nil}
 // Original enumeration visits remaining dice in original roll order.
 order:=[2]int{dice[0],dice[1]}
 for i,die:=range order{
  if i==1&&die==order[0]||left[die]==0||len(prefix)==0&&requireHigh&&die!=high{continue}
  next:=left;next[die]--
  for _,move:=range pos.bgMoves(seat,die){
   if len(prefix)+1+depth(pos.bgApply(seat,move),next)==max{progress.Next=append(progress.Next,move)}
  }
 }
 if len(progress.Next)==0||pos.Validate()!=nil{return rejected,ErrInvalid}
 return progress,nil
}
