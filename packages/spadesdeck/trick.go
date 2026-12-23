// SP-3.4 — authoritative trick replay and legal card selection.
package spadesdeck

import (
 "errors"
 "reflect"
 "strings"
)
type CardPlay struct {Seat int `json:"seat"`;Card string `json:"card"`}
type Trick struct {Leader int `json:"leader"`;Plays []CardPlay `json:"plays"`;Winner int `json:"winner"`}
type TrickState struct {
 Ruleset string `json:"ruleset"`
 Revision string `json:"revision"`
 Bidding BiddingState `json:"bidding"`
 Plays []CardPlay `json:"plays"`
 Hands [][]string `json:"hands"`
 Phase string `json:"phase"`
 Turn *int `json:"turn"`
 Leader int `json:"leader"`
 Broken bool `json:"broken"`
 Current []CardPlay `json:"current"`
 Tricks []Trick `json:"tricks"`
 Taken []int `json:"taken"`
}
type TrickView struct {
 Ruleset string `json:"ruleset"`
 Revision string `json:"revision"`
 Dealer int `json:"dealer"`
 FirstSeat int `json:"firstSeat"`
 Phase string `json:"phase"`
 Turn *int `json:"turn"`
 Leader int `json:"leader"`
 Broken bool `json:"broken"`
 Bids []*int `json:"bids"`
 Contracts []int `json:"contracts"`
 NilSeats []int `json:"nilSeats"`
 Hand []string `json:"hand"`
 HandCounts []int `json:"handCounts"`
 Current []CardPlay `json:"current"`
 Tricks []Trick `json:"tricks"`
 Taken []int `json:"taken"`
 LegalPlays []string `json:"legalPlays"`
}
func cardSuit(c string)string{return strings.SplitN(c,"-",2)[0]}
func cardRank(c string)int{r:=strings.SplitN(c,"-",2)[1];for i,x:=range ranks{if r==x{return i}};return -1}
func validCards(cards []string,max int)bool{if cards==nil||len(cards)>max{return false};seen:=map[string]bool{};for _,c:=range cards{if !IsCardID(c)||seen[c]{return false};seen[c]=true};return true}
func LegalCards(hand []string,ledSuit *string,broken bool)([]string,error){
 if !validCards(hand,13){return nil,errors.New("invalid hand")}
 out:=[]string{}
 if ledSuit!=nil{valid:=false;for _,s:=range suits{if s==*ledSuit{valid=true}};if !valid{return nil,errors.New("invalid led suit")};for _,c:=range hand{if cardSuit(c)==*ledSuit{out=append(out,c)}}}else if !broken{for _,c:=range hand{if cardSuit(c)!="spades"{out=append(out,c)}}}
 if len(out)>0{return out,nil};return append([]string{},hand...),nil
}
func TrickWinner(cards []string)(int,error){
 if len(cards)!=4||!validCards(cards,4){return 0,errors.New("exactly four distinct cards required")}
 target:=cardSuit(cards[0]);for _,c:=range cards{if cardSuit(c)=="spades"{target="spades"}}
 best:=-1;for i,c:=range cards{if cardSuit(c)==target&&(best<0||cardRank(c)>cardRank(cards[best])){best=i}}
 return best,nil
}
func intPtr(v int)*int{return &v}
func deriveTricks(b BiddingState,plays []CardPlay)(TrickState,error){
 if e:=ValidateBidding(b);e!=nil{return TrickState{},e}
 if b.Phase!="playing"||b.BidCount!=4||plays==nil||len(plays)>52{return TrickState{},errors.New("invalid history or incomplete bidding")}
 bc,e:=deriveBidding(b.Deal,b.Bids);if e!=nil{return TrickState{},e}
 s:=TrickState{Ruleset:Ruleset,Revision:Revision,Bidding:bc,Plays:[]CardPlay{},Hands:cloneDeal(b.Deal).Hands,Phase:"playing",Turn:intPtr(b.Deal.FirstSeat),Leader:b.Deal.FirstSeat,Current:[]CardPlay{},Tricks:[]Trick{},Taken:[]int{0,0,0,0}}
 for _,p:=range plays{
  if !validSeat(p.Seat)||s.Turn==nil||p.Seat!=*s.Turn||!IsCardID(p.Card){return TrickState{},errors.New("invalid play")}
  var led *string;if len(s.Current)>0{v:=cardSuit(s.Current[0].Card);led=&v}
  legal,e:=LegalCards(s.Hands[p.Seat],led,s.Broken);if e!=nil{return TrickState{},e}
  allowed:=false;for _,c:=range legal{if c==p.Card{allowed=true}};if !allowed{return TrickState{},errors.New("illegal card history")}
  h:=s.Hands[p.Seat];for i,c:=range h{if c==p.Card{s.Hands[p.Seat]=append(h[:i],h[i+1:]...);break}}
  s.Plays=append(s.Plays,p);s.Current=append(s.Current,p);if cardSuit(p.Card)=="spades"{s.Broken=true}
  if len(s.Current)==4{cards:=[]string{};for _,q:=range s.Current{cards=append(cards,q.Card)};offset,e:=TrickWinner(cards);if e!=nil{return TrickState{},e};winner:=s.Current[offset].Seat;s.Taken[winner]++;s.Tricks=append(s.Tricks,Trick{s.Leader,s.Current,winner});s.Leader=winner;s.Turn=intPtr(winner);s.Current=[]CardPlay{}}else{s.Turn=intPtr((p.Seat+1)%4)}
 }
 if len(s.Plays)==52{s.Phase="hand-complete";s.Turn=nil}
 return s,nil
}
func NewTrickPlay(b BiddingState)(TrickState,error){return deriveTricks(b,[]CardPlay{})}
func ValidateTrickPlay(s TrickState)error{
 if s.Ruleset!=Ruleset||s.Revision!=Revision{return errors.New("invalid trick metadata")}
 d,e:=deriveTricks(s.Bidding,s.Plays);if e!=nil{return e}
 if !reflect.DeepEqual(s,d){return errors.New("inconsistent trick state")};return nil
}
func LegalPlays(s TrickState,seat int)([]string,error){
 if e:=ValidateTrickPlay(s);e!=nil{return nil,e};if !validSeat(seat){return nil,errors.New("invalid seat")}
 if s.Phase!="playing"||s.Turn==nil||*s.Turn!=seat{return []string{},nil}
 var led *string;if len(s.Current)>0{v:=cardSuit(s.Current[0].Card);led=&v}
 return LegalCards(s.Hands[seat],led,s.Broken)
}
func PlayCard(s TrickState,seat int,card string)(TrickState,error){
 legal,e:=LegalPlays(s,seat);if e!=nil{return TrickState{},e};for _,c:=range legal{if c==card{plays:=append(append([]CardPlay{},s.Plays...),CardPlay{seat,card});return deriveTricks(s.Bidding,plays)}}
 return TrickState{},errors.New("illegal card command")
}
func ProjectTrickPlay(s TrickState,seat int)(TrickView,error){
 legal,e:=LegalPlays(s,seat);if e!=nil{return TrickView{},e};d,e:=deriveTricks(s.Bidding,s.Plays);if e!=nil{return TrickView{},e}
 counts:=[]int{};for _,h:=range d.Hands{counts=append(counts,len(h))}
 return TrickView{Ruleset:d.Ruleset,Revision:d.Revision,Dealer:d.Bidding.Deal.Dealer,FirstSeat:d.Bidding.Deal.FirstSeat,Phase:d.Phase,Turn:d.Turn,Leader:d.Leader,Broken:d.Broken,Bids:d.Bidding.Bids,Contracts:d.Bidding.Contracts,NilSeats:d.Bidding.NilSeats,Hand:d.Hands[seat],HandCounts:counts,Current:d.Current,Tricks:d.Tricks,Taken:d.Taken,LegalPlays:legal},nil
}
