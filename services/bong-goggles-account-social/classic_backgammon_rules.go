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

// No playable ClassicRule is registered in BG-1.1. Gameplay activation
// requires the complete, independently qualified BG-3 rules adapter.
