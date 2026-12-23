// SP-3.3 — validated clockwise bidding with one confirmed bid per seat.
package spadesdeck

import "errors"

type BiddingState struct {
 Ruleset string `json:"ruleset"`
 Revision string `json:"revision"`
 Deal Deal `json:"deal"`
 Bids []*int `json:"bids"`
 Phase string `json:"phase"`
 Turn int `json:"turn"`
 BidCount int `json:"bidCount"`
 Contracts []int `json:"contracts"`
 NilSeats []int `json:"nilSeats"`
}
type BiddingView struct {
 Ruleset string `json:"ruleset"`
 Revision string `json:"revision"`
 Dealer int `json:"dealer"`
 FirstSeat int `json:"firstSeat"`
 Phase string `json:"phase"`
 Turn int `json:"turn"`
 BidCount int `json:"bidCount"`
 Bids []*int `json:"bids"`
 Contracts []int `json:"contracts"`
 NilSeats []int `json:"nilSeats"`
 Hand []string `json:"hand"`
 HandCounts []int `json:"handCounts"`
 LegalBids []int `json:"legalBids"`
}
func validBid(b int)bool{return b>=0&&b<=13}
func cloneBids(bids []*int)[]*int{
 out:=make([]*int,len(bids));for i,b:=range bids{if b!=nil{v:=*b;out[i]=&v}}
 return out
}
func cloneDeal(d Deal)Deal{out:=d;out.Hands=make([][]string,len(d.Hands));for i,h:=range d.Hands{out.Hands[i]=append([]string(nil),h...)};return out}
func deriveBidding(deal Deal,bids []*int)(BiddingState,error){
 if e:=ValidateDeal(deal);e!=nil{return BiddingState{},e}
 if len(bids)!=4{return BiddingState{},errors.New("invalid bid inventory")}
 out:=BiddingState{Ruleset:Ruleset,Revision:Revision,Deal:cloneDeal(deal),Bids:cloneBids(bids),Phase:"bidding",Contracts:[]int{0,0},NilSeats:[]int{}}
 missing:=false
 for i:=0;i<4;i++{s:=(deal.FirstSeat+i)%4;b:=bids[s];if b==nil{missing=true;continue};if missing||!validBid(*b){return BiddingState{},errors.New("invalid or noncontiguous confirmed bids")};out.BidCount++;out.Contracts[s%2]+=*b}
 for s,b:=range bids{if b!=nil&&*b==0{out.NilSeats=append(out.NilSeats,s)}}
 out.Turn=(deal.FirstSeat+out.BidCount)%4
 if out.BidCount==4{out.Phase="playing"}
 return out,nil
}
func NewBidding(deal Deal)(BiddingState,error){return deriveBidding(deal,make([]*int,4))}
func sameInts(a,b []int)bool{if a==nil||len(a)!=len(b){return false};for i,v:=range b{if a[i]!=v{return false}};return true}
// ValidateBidding is for trusted restore, not acceptance of client-provided state.
func ValidateBidding(s BiddingState)error{
 if s.Ruleset!=Ruleset||s.Revision!=Revision{return errors.New("invalid bidding metadata")}
 d,e:=deriveBidding(s.Deal,s.Bids);if e!=nil{return e}
 if s.Phase!=d.Phase||s.Turn!=d.Turn||s.BidCount!=d.BidCount||!sameInts(s.Contracts,d.Contracts)||!sameInts(s.NilSeats,d.NilSeats){return errors.New("inconsistent bidding state")}
 return nil
}
func LegalBids(s BiddingState,seat int)([]int,error){
 if e:=ValidateBidding(s);e!=nil{return nil,e};if !validSeat(seat){return nil,errors.New("invalid seat")}
 out:=[]int{};if s.Phase=="bidding"&&s.Turn==seat&&s.Bids[seat]==nil{for b:=0;b<=13;b++{out=append(out,b)}}
 return out,nil
}
func ConfirmBid(s BiddingState,seat,bid int)(BiddingState,error){
 if e:=ValidateBidding(s);e!=nil{return BiddingState{},e}
 if !validSeat(seat)||!validBid(bid)||s.Phase!="bidding"||s.Turn!=seat||s.Bids[seat]!=nil{return BiddingState{},errors.New("invalid bid command")}
 bids:=cloneBids(s.Bids);v:=bid;bids[seat]=&v;return deriveBidding(s.Deal,bids)
}
func ProjectBidding(s BiddingState,seat int)(BiddingView,error){
 legal,e:=LegalBids(s,seat);if e!=nil{return BiddingView{},e}
 counts:=make([]int,4);for i,h:=range s.Deal.Hands{counts[i]=len(h)}
 return BiddingView{Ruleset:s.Ruleset,Revision:s.Revision,Dealer:s.Deal.Dealer,FirstSeat:s.Deal.FirstSeat,Phase:s.Phase,Turn:s.Turn,BidCount:s.BidCount,Bids:cloneBids(s.Bids),Contracts:append([]int{},s.Contracts...),NilSeats:append([]int{},s.NilSeats...),Hand:append([]string(nil),s.Deal.Hands[seat]...),HandCounts:counts,LegalBids:legal},nil
}
