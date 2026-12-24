package spadesdeck

import (
 "encoding/json"
 "testing"
)
func TestSettlementCanonicalReviews(t *testing.T){
 count:=0
 for _,seq:=range loadNil(t).Sequences{ledger:=NewScoreLedger();for _,r:=range seq.Rows{
 h:=buildNil(t,r,52);before,_:=json.Marshal(ledger);d,e:=CompleteHand(ledger,r.HandNumber,h);if e!=nil{t.Fatal(e)};after,_:=json.Marshal(ledger);equal(t,before,after)
 v:=d.Review;equal(t,v.Ruleset,Ruleset);equal(t,v.Revision,Revision);equal(t,v.HandNumber,r.HandNumber);equal(t,v.Dealer,h.Bidding.Deal.Dealer);equal(t,v.Bids,r.Bids);equal(t,v.Taken,r.Taken);equal(t,v.PreviousScores,ledger.Scores);equal(t,v.Scores,r.Expected.Scores);equal(t,v.Bags,r.Expected.Bags);equal(t,v.Breakdown,r.Expected.Breakdown);equal(t,v.OriginalHands,h.Bidding.Deal.Hands);equal(t,v.Tricks,h.Tricks);equal(t,len(v.Tricks),13)
 seen:=map[string]bool{};for _,hand:=range v.OriginalHands{equal(t,len(hand),13);for _,c:=range hand{if seen[c]||!IsCardID(c){t.Fatal("invalid review cards")};seen[c]=true}};equal(t,len(seen),52);if e=ValidateScoreLedger(d.Ledger);e!=nil{t.Fatal(e)};ledger=d.Ledger;count++
 }}
 equal(t,count,12)
}
func TestSettlementRejectIncompleteAndStale(t *testing.T){
 r:=loadNil(t).Sequences[0].Rows[0];s:=NewScoreLedger();before,_:=json.Marshal(s)
 for _,limit:=range []int{0,4,48,51}{h:=buildNil(t,r,limit);d,e:=CompleteHand(s,1,h);if e==nil||d.Review.OriginalHands!=nil||d.Review.Tricks!=nil{t.Fatal("premature review")};for seat:=0;seat<4;seat++{v,e:=ProjectTrickPlay(h,seat);if e!=nil{t.Fatal(e)};b,_:=json.Marshal(v);var m map[string]any;if e=json.Unmarshal(b,&m);e!=nil{t.Fatal(e)};for _,k:=range []string{"originalHands","review","hands","bidding"}{if _,ok:=m[k];ok{t.Fatal("private state in active projection",k)}}}}
 h:=buildNil(t,r,52);if _,e:=CompleteHand(s,2,h);e==nil{t.Fatal("skipped settlement")};bad:=copyTrick(t,h);bad.Tricks[0].Winner=(bad.Tricks[0].Winner+1)%4;if _,e:=CompleteHand(s,1,bad);e==nil{t.Fatal("forged hand")};d,e:=CompleteHand(s,1,h);if e!=nil{t.Fatal(e)};if _,e=CompleteHand(d.Ledger,1,h);e==nil{t.Fatal("duplicate settlement")};after,_:=json.Marshal(s);equal(t,before,after)
}
func TestSettlementReviewIsolation(t *testing.T){
 r:=loadNil(t).Sequences[0].Rows[1];h:=buildNil(t,r,52);old,_:=json.Marshal(h);s:=NewScoreLedger();d,e:=CompleteHand(s,1,h);if e!=nil{t.Fatal(e)};ledger,_:=json.Marshal(d.Ledger)
 d.Review.OriginalHands[0][0]="joker";d.Review.Tricks[0].Plays[0].Card="joker";d.Review.Bids[0]=13;d.Review.Taken[0]++;d.Review.PreviousScores[0]++;d.Review.Scores[0]++;d.Review.Bags[0]++;d.Review.Breakdown[0].NilOutcomes[0].Points*=-1
 after,_:=json.Marshal(h);equal(t,old,after);next,_:=json.Marshal(d.Ledger);equal(t,ledger,next);equal(t,s.Scores,[]int64{0,0})
}
