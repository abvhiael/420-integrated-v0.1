package mahjongwall

import (
 "strings"
 "sort"
)

type PublicMeld struct{Kind string `json:"kind"`; Faces []string `json:"faces"`; Count int `json:"count"`}
type PublicSeat struct{Seat int `json:"seat"`; Wind string `json:"wind"`; ConcealedCount int `json:"concealedCount"`; Melds []PublicMeld `json:"melds"`; Bonuses []string `json:"bonuses"`; Points int `json:"points"`}
type PublicDiscard struct{Seat int `json:"seat"`;Face string `json:"face"`;Claimed bool `json:"claimed"`}
type SeatAction struct{Kind string `json:"kind"`;Command HandCommand `json:"command"`;Faces []string `json:"faces"`}
type PublicClaim struct{Kind string `json:"kind"`;From int `json:"from"`;Face string `json:"face"`;Token int `json:"token"`}
type PublicSettlement struct{HandNumber int `json:"handNumber"`;Dealer int `json:"dealer"`;RoundWind string `json:"roundWind"`;Winner *int `json:"winner"`;Payer *int `json:"payer"`;Mode string `json:"mode"`;Points []int `json:"points"`;Explanation ScoreExplanation `json:"explanation"`}
type WinningFace struct{Face string `json:"face"`;Winning bool `json:"winning"`}
type WinningReveal struct{Tiles []WinningFace `json:"tiles"`;Melds []PublicMeld `json:"melds"`;Bonuses []string `json:"bonuses"`}
type SeatProjection struct{
 Reveal *WinningReveal `json:"winningReveal,omitempty"`
 Ruleset string `json:"ruleset"`; RulesVersion string `json:"rulesVersion"`;HandNumber int `json:"handNumber"`; Phase string `json:"phase"`;HandPhase string `json:"handPhase"`;Dealer int `json:"dealer"`;NextDealer int `json:"nextDealer"`;RoundWind string `json:"roundWind"`;Rotations int `json:"rotations"`;Turn int `json:"turn"`;Seat int `json:"seat"`;Remaining int `json:"remaining"`;WallCounts []int `json:"wallCounts"`;Hand []string `json:"hand"`;DrawnID string `json:"drawnId,omitempty"`;Players []PublicSeat `json:"players"`;Discards []PublicDiscard `json:"discards"`;Claim *PublicClaim `json:"claim"`;Actions []SeatAction `json:"actions"`;History []PublicSettlement `json:"history"`;Placements []Placement `json:"placements"`
}
func faceOf(id string)string{return byID[id].Face}
func facesOf(ids []string)[]string{a:=[]string{};for _,id:=range ids{a=append(a,faceOf(id))};return a}

// Explicit allowlisted projection. Never serialize HandState, MatchSnapshot,
// wall, other players' physical identities, claim choices or private journal.
func ProjectSeat(s MatchSnapshot,seat int)(SeatProjection,error){
 if !validSeat(seat)||ValidateHand(s.Hand)!=nil{return SeatProjection{},errState}
 h:=s.Hand
 v:=SeatProjection{Ruleset:Ruleset,RulesVersion:Revision,HandNumber:s.HandNumber,Phase:s.Phase,HandPhase:h.Phase,Dealer:h.Dealer,NextDealer:s.Dealer,RoundWind:h.RoundWind,Rotations:s.Rotations,Turn:h.Turn,Seat:seat,Remaining:h.Tail-h.Head,WallCounts:make([]int,4),Hand:append([]string{},h.Players[seat].Hand...),Players:[]PublicSeat{},Discards:[]PublicDiscard{},Actions:[]SeatAction{},History:[]PublicSettlement{},Placements:append([]Placement{},s.Placements...)}
 if h.LastDraw!=nil&&h.LastDraw.Seat==seat{v.DrawnID=h.LastDraw.ID}
 // Settled winning faces only; never reveal physical IDs or opponents' racks.
 if (s.Phase=="between-hands"||s.Phase=="complete")&&h.Phase=="terminal"&&h.Result!=nil&&h.Result.Winner!=nil{
  winner:=*h.Result.Winner
  if !validSeat(winner){return SeatProjection{},errState}
  p:=h.Players[winner];r:=&WinningReveal{Tiles:[]WinningFace{},Melds:[]PublicMeld{},Bonuses:facesOf(p.Bonuses)}
  for _,id:=range p.Hand{r.Tiles=append(r.Tiles,WinningFace{Face:faceOf(id),Winning:h.Result.WinningID!=nil&&id==*h.Result.WinningID})}
  for _,m:=range p.Melds{r.Melds=append(r.Melds,PublicMeld{m.Kind,facesOf(m.IDs),len(m.IDs)})}
  v.Reveal=r
 }
 for side:=0;side<4;side++{lo,hi:=side*37,(side+1)*37;if lo<h.Head{lo=h.Head};if hi>h.Tail{hi=h.Tail};if hi>lo{v.WallCounts[(h.Dealer+side)%4]=hi-lo}}
 for i,p:=range h.Players{
  x:=PublicSeat{Seat:i,Wind:winds[(i-h.Dealer+4)%4],ConcealedCount:len(p.Hand)+len(p.Pending),Melds:[]PublicMeld{},Bonuses:facesOf(p.Bonuses),Points:s.Points[i]}
  for _,m:=range p.Melds{f:=[]string{};if m.Kind!="concealed-kong"||i==seat{f=facesOf(m.IDs)};x.Melds=append(x.Melds,PublicMeld{m.Kind,f,len(m.IDs)})}
  v.Players=append(v.Players,x)
 }
 for _,d:=range h.Discards{v.Discards=append(v.Discards,PublicDiscard{d.Seat,faceOf(d.ID),d.ClaimedBy!=nil})}
 if w:=h.Window;w!=nil{v.Claim=&PublicClaim{w.Kind,w.From,faceOf(w.ID),w.Token}}
 a,e:=LegalMatchActions(s,seat);if e!=nil{return SeatProjection{},e}
 for _,c:=range a{kind:=c.Type;f:=[]string{};if kind=="claim"{o:=h.Window.Choices[seat][*c.Choice];kind=o.Kind;f=append(facesOf(o.IDs),faceOf(h.Window.ID))}else if c.ID!=""{f=[]string{faceOf(c.ID)}}else if len(c.IDs)>0{f=facesOf(c.IDs)};v.Actions=append(v.Actions,SeatAction{kind,c,f})}
 for _,r:=range s.History{if r.Result==nil{return SeatProjection{},errState};v.History=append(v.History,PublicSettlement{r.HandNumber,r.Dealer,r.RoundWind,r.Result.Winner,r.Result.Payer,r.Result.Mode,append([]int{},r.Points...),r.Explanation})}
 return v,nil
}

// Server policy consumes the same restricted seat projection as a human.
// Immediate engine-qualified wins are mandatory for every level. No wall
// order, opponent concealed holdings or future replacement tiles are inputs.
func ChooseComputer(v SeatProjection,difficulty string)(HandCommand,error){
 if difficulty!="easy"&&difficulty!="medium"&&difficulty!="hard"{return HandCommand{},errState}
 if len(v.Actions)==0{return HandCommand{},errState}
 for _,a:=range v.Actions{if a.Kind=="mahjong"||a.Kind=="draw"{return a.Command,nil}}
 count:=make([]int,34);visible:=make([]int,34)
 for _,id:=range v.Hand{count[faceIndex[faceOf(id)]]++}
 for i,x:=range count{visible[i]=x}
 for _,p:=range v.Players{for _,m:=range p.Melds{for _,f:=range m.Faces{visible[faceIndex[f]]++}}}
 for _,d:=range v.Discards{if !d.Claimed{visible[faceIndex[d.Face]]++}}
 if v.Claim!=nil&&v.Claim.Kind=="rob"{visible[faceIndex[v.Claim.Face]]++}
 own:=v.Players[v.Seat]
 // Exact standard shape distance via bounded per-suit decomposition, with
 // distinct seven-pair and thirteen-orphan alternatives when undeclared.
 cache:=map[string]int{}
 distance:=func(c []int,open int)int{return botDistance(c,open,cache)}
 rank:=func(c []int,open int,discard int)int{
  d:=distance(c,open);score:=-1500*d
  suits:=[3]int{};hon:=0;pairs:=0;for i,n:=range c{if i<27{suits[i/9]+=n}else{hon+=n};if n>=2{pairs++}}
  maxSuit:=suits[0];for _,n:=range suits{if n>maxSuit{maxSuit=n}}
  score+=maxSuit*8+hon*4+pairs*7
  if difficulty=="hard"{
   for i:=0;i<34;i++{if c[i]>=4||visible[i]>=4{continue};c[i]++;if distance(c,open)<d{score+=(4-visible[i])*15};c[i]--}
   if discard>=0{f:="";for k,i:=range faceIndex{if i==discard{f=k;break}};risk:=0;for _,p:=range v.Players{if p.Seat==v.Seat{continue};safe:=false;for _,d:=range v.Discards{if d.Seat==p.Seat&&d.Face==f{safe=true}};if !safe{risk+=10+len(p.Melds)*8}};score-=risk*(4-visible[discard]);}
  }
  return score
 }
 best:=v.Actions[0].Command;bestScore:=-1<<30
 for _,a:=range v.Actions{
  c:=append([]int{},count...);open:=len(own.Melds);score:=-1<<29
  switch a.Kind{
  case "pass":score=rank(c,open,-1)+12;if difficulty=="easy"{score=0}
  case "discard":
   i:=faceIndex[faceOf(a.Command.ID)];c[i]--
   if difficulty=="easy"{score=-count[i]*10;if i<27{for j:=i-2;j<=i+2;j++{if j>=0&&j<27&&j/9==i/9&&j!=i{score-=count[j]*3}}}}else{score=rank(c,open,i)}
  case "chow","pung","exposed-kong","concealed-kong","added-kong":
   if difficulty=="easy"{score=map[string]int{"chow":10,"pung":20,"exposed-kong":30,"concealed-kong":30,"added-kong":30}[a.Kind]}else{
    // Claim Faces includes the exposed tile as its final element; only
    // remove the actual owned command tiles, never the public discard.
    fs:=a.Faces;if a.Command.Type=="claim"{fs=fs[:len(fs)-1]};for _,f:=range fs{c[faceIndex[f]]--}
    if a.Kind!="added-kong"{open++}
    if strings.HasSuffix(a.Kind,"kong"){score=rank(c,open,-1)+20;if v.Remaining<8{score-=100}}else{for i,n:=range c{if n==0{continue};c[i]--;q:=rank(c,open,i);c[i]++;if q>score{score=q}};score-=45}
   }
  }
  if score>bestScore{bestScore=score;best=a.Command}
 }
 return best,nil
}
func botDistance(c []int,open int,cache map[string]int)int{
 key:=string(rune('0'+open));for _,n:=range c{key+=string(rune('0'+n))};if v,ok:=cache[key];ok{return v}
 // Enumerate disjoint sets, partial sets and a pair. Each recursion consumes
 // a tile; max concealed inventory is 14 and no random trials are required.
 best:=8
 var visit func(int,int,int)
 visit=func(m,t,p int){
  i:=0;for i<34&&c[i]==0{i++}
  if i==34{if t>4-m{t=4-m};v:=8-2*m-t-p;if v<best{best=v};return}
  c[i]--;visit(m,t,p);c[i]++
  if m<4&&c[i]>=3{c[i]-=3;visit(m+1,t,p);c[i]+=3}
  if c[i]>=2{c[i]-=2;if p==0{visit(m,t,1)};if t<4{visit(m,t+1,p)};c[i]+=2}
  if i<27{for _,d:=range []int{1,2}{if t<4&&i+d<27&&(i+d)/9==i/9&&c[i+d]>0{c[i]--;c[i+d]--;visit(m,t+1,p);c[i]++;c[i+d]++}};if m<4&&i%9<=6&&c[i+1]>0&&c[i+2]>0{c[i]--;c[i+1]--;c[i+2]--;visit(m+1,t,p);c[i]++;c[i+1]++;c[i+2]++}}
 }
 visit(open,0,0)
 if open==0{pairs,distinct,orphans:=0,0,0;pair:=false;for i,n:=range c{if n>0{distinct++;if n>=2{pairs++};if i>=27||i%9==0||i%9==8{orphans++;if n>=2{pair=true}}}};x:=6-pairs;if distinct<7{x+=7-distinct};if x<best{best=x};x=13-orphans;if pair{x--};if x<best{best=x}}
 if len(cache)<4096{cache[key]=best};return best
}

// Deterministic public seat ordering is used for qualification.
func SortedActions(v SeatProjection)[]SeatAction{a:=append([]SeatAction{},v.Actions...);sort.Slice(a,func(i,j int)bool{x,_:=CanonicalEngineJSON(a[i].Command);y,_:=CanonicalEngineJSON(a[j].Command);return string(x)<string(y)});return a}
