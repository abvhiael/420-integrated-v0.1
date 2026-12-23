// SP-3.5 — partnership scoring and atomic, ordinal-checked score carryover.
package spadesdeck
import (
 "errors"
 "reflect"
)
const maxSafeScore int64 = 9007199254740991
type NilOutcome struct{Partner int `json:"partner"`;Tricks int `json:"tricks"`;Points int `json:"points"`}
type PartnershipScore struct {
 Bid int `json:"bid"`
 PositiveTricks int `json:"positiveTricks"`
 Made bool `json:"made"`
 Contract int `json:"contract"`
 Nil int `json:"nil"`
 NilOutcomes []NilOutcome `json:"nilOutcomes"`
 Overtricks int `json:"overtricks"`
 NilTricks int `json:"nilTricks"`
 BagPoints int `json:"bagPoints"`
 PriorBags int `json:"priorBags"`
 NewBags int `json:"newBags"`
 Penalty int `json:"penalty"`
 Delta int `json:"delta"`
}
func scoreInts(a []int,n,min,max int)bool{if len(a)!=n{return false};for _,x:=range a{if x<min||x>max{return false}};return true}
func ScorePartnership(bids,tricks []int,priorBags int)(PartnershipScore,error){
 if !scoreInts(bids,2,0,13)||!scoreInts(tricks,2,0,13)||tricks[0]+tricks[1]>13||priorBags<0||priorBags>9{return PartnershipScore{},errors.New("invalid scoring inputs")}
 s:=PartnershipScore{PriorBags:priorBags,NilOutcomes:[]NilOutcome{}}
 for i,b:=range bids{if b==0{points:=-100;if tricks[i]==0{points=100};s.Nil+=points;s.NilTricks+=tricks[i];s.NilOutcomes=append(s.NilOutcomes,NilOutcome{i,tricks[i],points})}else{s.Bid+=b;s.PositiveTricks+=tricks[i]}}
 s.Made=s.PositiveTricks>=s.Bid;s.Contract=-10*s.Bid
 if s.Made{s.Contract=10*s.Bid;s.Overtricks=s.PositiveTricks-s.Bid}
 s.BagPoints=s.Overtricks+s.NilTricks;total:=priorBags+s.BagPoints;s.Penalty=-100*(total/10);s.NewBags=total%10;s.Delta=s.Contract+s.Nil+s.BagPoints+s.Penalty
 return s,nil
}
type ScoreEntry struct {
 HandNumber int `json:"handNumber"`
 Dealer int `json:"dealer"`
 Bids []int `json:"bids"`
 Taken []int `json:"taken"`
 Breakdown []PartnershipScore `json:"breakdown"`
 Scores []int64 `json:"scores"`
 Bags []int `json:"bags"`
}
type ScoreLedger struct {
 Ruleset string `json:"ruleset"`
 Revision string `json:"revision"`
 NextHand int `json:"nextHand"`
 LastDealer *int `json:"lastDealer"`
 Scores []int64 `json:"scores"`
 Bags []int `json:"bags"`
 Entries []ScoreEntry `json:"entries"`
}
func deriveScores(records []ScoreEntry)(ScoreLedger,error){
 if records==nil{return ScoreLedger{},errors.New("invalid settlement records")}
 s:=ScoreLedger{Ruleset:Ruleset,Revision:Revision,NextHand:1,Scores:[]int64{0,0},Bags:[]int{0,0},Entries:[]ScoreEntry{}}
 for i,r:=range records{
  if r.HandNumber!=i+1||!validSeat(r.Dealer)||(s.LastDealer!=nil&&r.Dealer!=(*s.LastDealer+1)%4)||!scoreInts(r.Bids,4,0,13)||!scoreInts(r.Taken,4,0,13)||r.Taken[0]+r.Taken[1]+r.Taken[2]+r.Taken[3]!=13{return ScoreLedger{},errors.New("invalid settlement record")}
  e:=ScoreEntry{HandNumber:r.HandNumber,Dealer:r.Dealer,Bids:append([]int{},r.Bids...),Taken:append([]int{},r.Taken...),Breakdown:[]PartnershipScore{},Scores:[]int64{},Bags:[]int{}}
  for t:=0;t<2;t++{b,err:=ScorePartnership([]int{r.Bids[t],r.Bids[t+2]},[]int{r.Taken[t],r.Taken[t+2]},s.Bags[t]);if err!=nil{return ScoreLedger{},err};score:=s.Scores[t]+int64(b.Delta);if score < -maxSafeScore||score>maxSafeScore{return ScoreLedger{},errors.New("score overflow")};e.Breakdown=append(e.Breakdown,b);e.Scores=append(e.Scores,score);e.Bags=append(e.Bags,b.NewBags)}
  s.Scores=append([]int64{},e.Scores...);s.Bags=append([]int{},e.Bags...);s.Entries=append(s.Entries,e);s.LastDealer=intPtr(r.Dealer);s.NextHand=i+2
 }
 return s,nil
}
func NewScoreLedger()ScoreLedger{s,_:=deriveScores([]ScoreEntry{});return s}
func ValidateScoreLedger(s ScoreLedger)error{
 d,e:=deriveScores(s.Entries);if e!=nil{return e};if !reflect.DeepEqual(s,d){return errors.New("inconsistent score ledger")};return nil
}
// SettleHand is a pure atomic transition; the caller retains current trusted ledger and ordinal.
func SettleHand(s ScoreLedger,handNumber int,hand TrickState)(ScoreLedger,error){
 if e:=ValidateScoreLedger(s);e!=nil{return ScoreLedger{},e};if handNumber!=s.NextHand{return ScoreLedger{},errors.New("stale or skipped hand ordinal")}
 if e:=ValidateTrickPlay(hand);e!=nil{return ScoreLedger{},e};if hand.Phase!="hand-complete"||len(hand.Tricks)!=13||len(hand.Plays)!=52||hand.Turn!=nil{return ScoreLedger{},errors.New("incomplete hand")}
 bids:=[]int{};for _,b:=range hand.Bidding.Bids{if b==nil{return ScoreLedger{},errors.New("missing bid")};bids=append(bids,*b)}
 r:=ScoreEntry{HandNumber:handNumber,Dealer:hand.Bidding.Deal.Dealer,Bids:bids,Taken:hand.Taken}
 return deriveScores(append(append([]ScoreEntry{},s.Entries...),r))
}
