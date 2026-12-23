package spadesdeck

import (
 "encoding/json"
 "strings"
 "testing"
)
type bidSnapshot struct {
 Phase string
 Turn int
 BidCount int
 Bids []*int
 Contracts []int
 NilSeats []int
}
type bidCommand struct {Seat int;Bid int}
type bidFixture struct {ID string; Dealer int; Commands []bidCommand; Steps []bidSnapshot}
func snapshotBid(s BiddingState)bidSnapshot{return bidSnapshot{s.Phase,s.Turn,s.BidCount,s.Bids,s.Contracts,s.NilSeats}}
func startBid(t *testing.T,dealer int)BiddingState{t.Helper();d,e:=DealFromFixtureDeck(CanonicalDeck(),dealer);if e!=nil{t.Fatal(e)};s,e:=NewBidding(d);if e!=nil{t.Fatal(e)};return s}
func applyBid(t *testing.T,s BiddingState,seat,bid int)BiddingState{t.Helper();n,e:=ConfirmBid(s,seat,bid);if e!=nil{t.Fatal(e)};return n}
func jsonCopyBid(t *testing.T,s BiddingState)BiddingState{t.Helper();b,e:=json.Marshal(s);if e!=nil{t.Fatal(e)};var d BiddingState;if e=json.Unmarshal(b,&d);e!=nil{t.Fatal(e)};return d}
func TestBiddingReferenceParity(t *testing.T){
 var f struct{Ruleset string;Revision string;Cases []bidFixture}
 var r struct{RulesetID string;Version string;Bidding struct{Min,Max int;Pass,Edit bool;Zero string}}
 readFixture(t,"spades-v1-bidding-vectors.json",&f);readFixture(t,"partnership-spades-bonggoggles-v1.json",&r)
 equal(t,f.Ruleset,Ruleset);equal(t,f.Revision,Revision);equal(t,r.RulesetID,Ruleset);equal(t,r.Version,Revision);equal(t,r.Bidding.Min,0);equal(t,r.Bidding.Max,13);equal(t,r.Bidding.Pass,false);equal(t,r.Bidding.Edit,false);equal(t,r.Bidding.Zero,"nil");equal(t,len(f.Cases),24)
 choices:=[]int{};for i:=0;i<14;i++{choices=append(choices,i)}
 for _,v:=range f.Cases{t.Run(v.ID,func(t *testing.T){s:=startBid(t,v.Dealer);for i,want:=range v.Steps{equal(t,snapshotBid(s),want);if e:=ValidateBidding(s);e!=nil{t.Fatal(e)};for seat:=0;seat<4;seat++{got,e:=LegalBids(s,seat);if e!=nil{t.Fatal(e)};if i<4&&seat==s.Turn{equal(t,got,choices)}else{equal(t,got,[]int{})}};if i<4{c:=v.Commands[i];s=applyBid(t,s,c.Seat,c.Bid)}}})}
}
func TestBiddingRejectInvalidCommands(t *testing.T){
 s:=startBid(t,0);before:=jsonCopyBid(t,s)
 for _,seat:=range []int{-1,4,0,2,3}{if _,e:=ConfirmBid(s,seat,3);e==nil{t.Fatal("invalid seat")}}
 for _,bid:=range []int{-1,14,100}{if _,e:=ConfirmBid(s,1,bid);e==nil{t.Fatal("invalid bid")}}
 equal(t,s,before)
}
func TestBiddingNilAndCompletion(t *testing.T){
 s:=applyBid(t,startBid(t,0),1,0);equal(t,s.NilSeats,[]int{1});equal(t,*s.Bids[1],0)
 for _,b:=range []int{0,1,13}{if _,e:=ConfirmBid(s,1,b);e==nil{t.Fatal("repeated bid")}}
 s=applyBid(t,s,2,13);s=applyBid(t,s,3,13);s=applyBid(t,s,0,13)
 equal(t,s.Phase,"playing");equal(t,s.Turn,1);equal(t,s.Contracts,[]int{26,13});equal(t,s.BidCount,4)
 for seat:=0;seat<4;seat++{b,e:=LegalBids(s,seat);if e!=nil{t.Fatal(e)};equal(t,b,[]int{});if _,e:=ConfirmBid(s,seat,0);e==nil{t.Fatal("post-completion bid")}}
}
func TestBiddingRejectMalformedState(t *testing.T){
 s:=applyBid(t,startBid(t,0),1,0)
 mutations:=[]func(*BiddingState){func(d *BiddingState){v:=2;d.Bids[3]=&v},func(d *BiddingState){d.Bids[1]=nil},func(d *BiddingState){v:=14;d.Bids[1]=&v},func(d *BiddingState){d.Bids=d.Bids[:3]},func(d *BiddingState){d.Contracts[0]=99},func(d *BiddingState){d.NilSeats=[]int{}},func(d *BiddingState){d.Turn=3},func(d *BiddingState){d.BidCount=4},func(d *BiddingState){d.Phase="playing"},func(d *BiddingState){d.Ruleset="wrong"},func(d *BiddingState){d.Revision="2"},func(d *BiddingState){d.Deal.Hands[1][0]=d.Deal.Hands[0][0]},func(d *BiddingState){d.Deal.Dealer=4}}
 for _,mutate:=range mutations{d:=jsonCopyBid(t,s);mutate(&d);if ValidateBidding(d)==nil{t.Fatal("invalid state")};if _,e:=ConfirmBid(d,2,3);e==nil{t.Fatal("invalid transition")}}
 d:=cloneDeal(s.Deal);d.Hands[1]=d.Hands[1][:12];if _,e:=NewBidding(d);e==nil{t.Fatal("invalid deal")}
}
func TestBiddingProjectionAndIsolation(t *testing.T){
 d,e:=DealFromFixtureDeck(CanonicalDeck(),3);if e!=nil{t.Fatal(e)};s,e:=NewBidding(d);if e!=nil{t.Fatal(e)};n:=applyBid(t,s,0,4);if s.Bids[0]!=nil{t.Fatal("prior state mutated")};equal(t,*n.Bids[0],4)
 d.Hands[0][0]="joker";if e:=ValidateBidding(s);e!=nil{t.Fatal(e)}
 for seat:=0;seat<4;seat++{v,e:=ProjectBidding(n,seat);if e!=nil{t.Fatal(e)};equal(t,v.Hand,n.Deal.Hands[seat]);equal(t,v.HandCounts,[]int{13,13,13,13});b,e:=json.Marshal(v);if e!=nil{t.Fatal(e)};for other:=0;other<4;other++{if other!=seat{for _,card:=range n.Deal.Hands[other]{if strings.Contains(string(b),"\""+card+"\""){t.Fatal("opponent card disclosed")}}}};v.Hand[0]="joker";*v.Bids[0]=9;v.Contracts[0]=99;if e:=ValidateBidding(n);e!=nil{t.Fatal(e)}}
 // Returned state does not alias previous deal or confirmed bid pointers.
 n2:=applyBid(t,n,1,2);*n2.Bids[0]=7;n2.Deal.Hands[0][0]="joker";equal(t,*n.Bids[0],4);if e:=ValidateBidding(n);e!=nil{t.Fatal(e)}
}
func TestBiddingSecureDealRotation(t *testing.T){
 d,e:=NewSecureDeal();if e!=nil{t.Fatal(e)}
 for i:=0;i<8;i++{s,e:=NewBidding(d);if e!=nil{t.Fatal(e)};for n:=0;n<4;n++{s=applyBid(t,s,s.Turn,n)};equal(t,s.Deal,d);equal(t,s.Phase,"playing");equal(t,s.Turn,d.FirstSeat);prev:=d.Dealer;d,e=NextSecureDeal(prev);if e!=nil{t.Fatal(e)};equal(t,d.Dealer,(prev+1)%4)}
}
