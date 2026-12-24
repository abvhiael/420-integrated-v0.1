// SP-3.7 — atomic settlement and public completed-hand review.
package spadesdeck

type HandReview struct {
 Ruleset string `json:"ruleset"`
 Revision string `json:"revision"`
 HandNumber int `json:"handNumber"`
 Dealer int `json:"dealer"`
 Bids []int `json:"bids"`
 Taken []int `json:"taken"`
 PreviousScores []int64 `json:"previousScores"`
 Scores []int64 `json:"scores"`
 Bags []int `json:"bags"`
 Breakdown []PartnershipScore `json:"breakdown"`
 OriginalHands [][]string `json:"originalHands"`
 Tricks []Trick `json:"tricks"`
}
type CompletedHand struct {
 Ledger ScoreLedger `json:"ledger"`
 Review HandReview `json:"review"`
}
// CompleteHand returns a review only on successful canonical settlement of a trusted complete hand.
// The caller commits the new ledger and review together and publishes only Review to room participants.
func CompleteHand(ledger ScoreLedger,handNumber int,hand TrickState)(CompletedHand,error){
 next,e:=SettleHand(ledger,handNumber,hand);if e!=nil{return CompletedHand{},e}
 entry:=next.Entries[len(next.Entries)-1]
 review:=HandReview{Ruleset:Ruleset,Revision:Revision,HandNumber:entry.HandNumber,Dealer:entry.Dealer,Bids:append([]int{},entry.Bids...),Taken:append([]int{},entry.Taken...),PreviousScores:append([]int64{},ledger.Scores...),Scores:append([]int64{},entry.Scores...),Bags:append([]int{},entry.Bags...),Breakdown:[]PartnershipScore{},OriginalHands:cloneDeal(hand.Bidding.Deal).Hands,Tricks:[]Trick{}}
 for _,b:=range entry.Breakdown{b.NilOutcomes=append([]NilOutcome{},b.NilOutcomes...);review.Breakdown=append(review.Breakdown,b)}
 for _,t:=range hand.Tricks{review.Tricks=append(review.Tricks,Trick{Leader:t.Leader,Plays:append([]CardPlay{},t.Plays...),Winner:t.Winner})}
 return CompletedHand{Ledger:next,Review:review},nil
}
