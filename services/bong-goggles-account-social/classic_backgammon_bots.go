package social

import (
 "bytes"
 "encoding/json"
 "sort"
)

// The policy receives only the public seat projection and canonical legal
// actions. No session seed, private counter, or future dice is available.
type backgammonBotPolicy struct{ level string }

func NewBackgammonBotPolicies() ClassicBotPolicies {
 return ClassicBotPolicies{Easy:backgammonBotPolicy{"easy"},Medium:backgammonBotPolicy{"medium"},Hard:backgammonBotPolicy{"hard"}}
}

type bgBotView struct {
 Position BackgammonPosition `json:"position"`
 Dice [2]int `json:"dice"`
 RollNumber int `json:"rollNumber"`
 OpeningAttempts int `json:"openingAttempts"`
 Phase string `json:"phase"`
 Turn int `json:"turn"`
 Game int `json:"game"`
 Target int `json:"target"`
 Scores []int64 `json:"scores"`
 Results []BackgammonGameResult `json:"results"`
 Cube BackgammonCube `json:"cube"`
 Crawford bool `json:"crawford"`
}

func bgBotPips(p BackgammonPosition,seat int)int{
 n:=25*p.Bar[seat]
 for i,v:=range p.Points{if v*bgSign(seat)>0{n+=(bgRelative(seat,i)+1)*v*bgSign(seat)}}
 return n
}

// Count immediate single-die exposure and home-board strength. This is a
// bounded heuristic, not a prediction of the actual next roll.
func bgBotExposure(p BackgammonPosition,seat int)int{
 danger:=0
 for i,v:=range p.Points{
  if v!=bgSign(seat){continue}
  for die:=1;die<=6;die++{
   from:=bgRelative(1-seat,i)+die
   if p.Bar[1-seat]>0{if from==24{danger++};continue}
   if from<24&&p.Points[bgPoint(1-seat,from)]*bgSign(1-seat)>0{danger++}
  }
 }
 return danger
}
func bgBotPositionValue(p BackgammonPosition,seat int,hard bool)int{
 if p.Winner()==seat{return 100000}
 if p.Winner()==1-seat{return -100000}
 val:=4*(bgBotPips(p,1-seat)-bgBotPips(p,seat))+30*(p.Off[seat]-p.Off[1-seat])+12*(p.Bar[1-seat]-p.Bar[seat])
 for i,v:=range p.Points{
  own:=v*bgSign(seat);rel:=bgRelative(seat,i)
  if own>=2{val+=8;if rel<6{val+=10};if own>5{val-=2*(own-5)}}
  if own<=-2{val-=8;if rel>=18{val-=10};if own < -5{val+=2*(-own-5)}}
  if own==1{val-=6};if own == -1{val+=6}
 }
 if hard{val+=9*(bgBotExposure(p,1-seat)-bgBotExposure(p,seat))}
 return val
}

type bgBotCandidate struct{raw json.RawMessage;act backgammonDiceAction}
func bgBotFallback(legal []json.RawMessage)json.RawMessage{
 // Prefer ordinary play over discretionary doubling or conceding.
 var best json.RawMessage
 for _,raw:=range legal{var a backgammonDiceAction;if !strictRuleJSON(raw,&a){continue};switch a.Type{case "move","roll","pass","take","next-game":default:continue};if best==nil||bytes.Compare(raw,best)<0{best=raw}}
 return append(json.RawMessage(nil),best...)
}

// A deterministic, bounded search over visible continuations. The first
// move is always taken from the adapter's canonical list. Subsequent
// simulations only estimate value; the adapter revalidates every real move.
// For doubles a mid-roll projection does not expose the original prefix,
// so never assume that all four dice remain: use only immediate evaluation.
func bgBotContinuation(p BackgammonPosition,seat,die int)int{
 moves:=p.bgMoves(seat,die)
 if len(moves)==0{return bgBotPositionValue(p,seat,true)}
 best:=-1000000
 for _,m:=range moves{
  v:=bgBotPositionValue(p.bgApply(seat,m),seat,true)
  if v>best{best=v}
 }
 return best
}
func (p backgammonBotPolicy) ChooseMove(raw json.RawMessage,level string,legal []json.RawMessage,b *RuleBudget)(json.RawMessage,error){
 if p.level!=level||b==nil||len(legal)==0||len(legal)>128{return nil,ErrInvalid}
 if level!="easy"&&level!="medium"&&level!="hard"{return nil,ErrInvalid}
 var v bgBotView
 if !strictRuleJSON(raw,&v)||v.Position.Validate()!=nil||v.Turn<0||v.Turn>1||len(v.Scores)!=2||!bgCubeValue(v.Cube.Value)||v.Position.Winner()!=-1&&v.Phase!="next_game"{return nil,ErrInvalid}
 if e:=b.Charge(1);e!=nil{return nil,e}
 candidates:=make([]bgBotCandidate,0,len(legal))
 for _,item:=range legal{
  var a backgammonDiceAction
  if !strictRuleJSON(item,&a){return nil,ErrInvalid}
  switch v.Phase{
  case "move":
   if a.Type=="move"{if a.Move==nil||a.Move.Die<1||a.Move.Die>6||!bgHasBotMove(v.Position.bgMoves(v.Turn,a.Move.Die),*a.Move){return nil,ErrInvalid}}else if a.Type!="pass"||a.Move!=nil{return nil,ErrInvalid}
  case "roll":if a.Move!=nil||(a.Type!="roll"&&a.Type!="double"){return nil,ErrInvalid}
  case "cube_response":if a.Move!=nil||(a.Type!="take"&&a.Type!="drop"){return nil,ErrInvalid}
  case "next_game":if a.Move!=nil||a.Type!="next-game"{return nil,ErrInvalid}
  default:return nil,ErrInvalid
  }
  candidates=append(candidates,bgBotCandidate{item,a})
 }
 sort.Slice(candidates,func(i,j int)bool{return bytes.Compare(candidates[i].raw,candidates[j].raw)<0})
 for i:=1;i<len(candidates);i++{if bytes.Equal(candidates[i-1].raw,candidates[i].raw){return nil,ErrInvalid}}
 find:=func(kind string)json.RawMessage{for _,c:=range candidates{if c.act.Type==kind{return append(json.RawMessage(nil),c.raw...)}};return nil}
 fallback:=bgBotFallback(legal)
 if fallback==nil{return nil,ErrInvalid}
 if v.Phase=="next_game"{return fallback,nil}
 seat:=v.Turn
 advantage:=bgBotPips(v.Position,1-seat)-bgBotPips(v.Position,seat)
 if v.Phase=="roll"{
  // Easy never doubles; medium uses a conservative race threshold;
  // hard considers contact, home-board quality and match equity.
  offer:=false
  if level=="medium"{offer=advantage>=25}
  if level=="hard"{
   offer=advantage>=16&&bgBotPositionValue(v.Position,seat,true)>=80
   if v.Target>0&&v.Scores[seat]+int64(v.Cube.Value)>=int64(v.Target){offer=false}
  }
  if offer&&!v.Crawford&&v.Cube.Offer==-1&&(v.Cube.Owner==-1||v.Cube.Owner==seat)&&v.Cube.Value<64{if a:=find("double");a!=nil{return a,nil}}
  return fallback,nil
 }
 if v.Phase=="cube_response"{
  drop:=false
  if level=="medium"{drop=advantage < -65}
  if level=="hard"{
   drop=advantage < -45&&bgBotPositionValue(v.Position,seat,true)< -180
   if v.Target>0&&v.Scores[1-seat]+int64(v.Cube.Value)>=int64(v.Target){drop=false}
  }
  if drop{if a:=find("drop");a!=nil{return a,nil}}
  return fallback,nil
 }
 if level=="easy"{
  // Public roll and game progress give reproducible variety without
  // accessing the authoritative random stream.
  i:=(v.RollNumber+v.Game+v.Dice[0]*7+v.Dice[1]*13)%len(candidates)
  if i<0{return nil,ErrInvalid};return append(json.RawMessage(nil),candidates[i].raw...),nil
 }
 best:=-1000000;chosen:=fallback
 for _,c:=range candidates{
  if b.Charge(1)!=nil{return fallback,nil}
  if c.act.Type!="move"{continue}
  next:=v.Position.bgApply(seat,*c.act.Move)
  score:=bgBotPositionValue(next,seat,level=="hard")
  if level=="hard"&&next.Winner()<0{
   // Evaluate all six equally weighted hypothetical dice, never the
   // real future roll. Penalize the opponent's best immediate reply.
   sum:=0
   for die:=1;die<=6;die++{
    if b.Charge(1)!=nil{return fallback,nil}
    sum+=bgBotContinuation(next,1-seat,die)
   }
   score=bgBotPositionValue(next,seat,true)*2-sum/6
  }
  if score>best{best=score;chosen=c.raw}
 }
 return append(json.RawMessage(nil),chosen...),nil
}
func bgHasBotMove(list []BackgammonMove,want BackgammonMove)bool{for _,m:=range list{if m==want{return true}};return false}
var _ RuleDecisionPolicy=backgammonBotPolicy{}
