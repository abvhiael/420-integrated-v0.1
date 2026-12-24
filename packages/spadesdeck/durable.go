// SP-6: trusted database snapshot. Never serialize this type to a participant.
package spadesdeck

import (
 "encoding/json"
 "errors"
 "reflect"
)

// DurableSnapshot contains private state and is exclusively a server persistence type.
type DurableSnapshot struct {
 ID string `json:"id"`
 Version int64 `json:"version"`
 Ordinal int `json:"ordinal"`
 Phase string `json:"phase"`
 Bidding BiddingState `json:"bidding"`
 Hand TrickState `json:"hand"`
 Ledger ScoreLedger `json:"ledger"`
 Review *HandReview `json:"review"`
}
func (m *Match) DurableSnapshot()(DurableSnapshot,error){
 m.mu.Lock();defer m.mu.Unlock()
 s:=DurableSnapshot{m.id,m.version,m.ordinal,m.phase,m.bidding,m.hand,m.ledger,m.review}
 b,e:=json.Marshal(s);if e!=nil{return DurableSnapshot{},e};var d DurableSnapshot;e=json.Unmarshal(b,&d);return d,e
}
// RestoreDurableMatch reconstructs and validates canonical state, rather than
// accepting network-provided scores, cards, or a client-authored snapshot.
func RestoreDurableMatch(s DurableSnapshot)(*Match,error){
 fail:=func()(*Match,error){return nil,errors.New("invalid durable Spades state")}
 if !matchIDPattern.MatchString(s.ID)||s.Ordinal<1||s.Version<0||s.Version>maxSafeScore||ValidateBidding(s.Bidding)!=nil||ValidateScoreLedger(s.Ledger)!=nil{return fail()}
 n:=len(s.Ledger.Entries);if n>200{return fail()}
 winner,e:=MatchWinner(s.Ledger.Scores);if e!=nil{return fail()}
 for _,entry:=range s.Ledger.Entries[:max(0,n-1)]{w,e:=MatchWinner(entry.Scores);if e!=nil||w!=nil{return fail()}}
 if n==0 {if s.Review!=nil{return fail()}}else{
  r:=s.Review;if r==nil||r.HandNumber!=n||r.Dealer!=s.Ledger.Entries[n-1].Dealer||len(r.Bids)!=4||len(r.Tricks)!=13{return fail()}
  d:=Deal{Ruleset:Ruleset,Revision:Revision,Dealer:r.Dealer,FirstSeat:(r.Dealer+1)%4,Hands:r.OriginalHands}
  bs,e:=NewBidding(d);if e!=nil{return fail()}
  for i:=0;i<4;i++{seat:=(d.FirstSeat+i)%4;bs,e=ConfirmBid(bs,seat,r.Bids[seat]);if e!=nil{return fail()}}
  plays:=[]CardPlay{};for _,t:=range r.Tricks{plays=append(plays,t.Plays...)}
  h,e:=deriveTricks(bs,plays);if e!=nil{return fail()}
  prior,e:=deriveScores(append([]ScoreEntry{},s.Ledger.Entries[:n-1]...));if e!=nil{return fail()}
  done,e:=CompleteHand(prior,n,h);if e!=nil||!reflect.DeepEqual(done.Review,*r)||!reflect.DeepEqual(done.Ledger,s.Ledger){return fail()}
 }
 base:=int64(n*57);if n==0{base=0}
 switch s.Phase {
 case "bidding","playing":
  if n>=200||s.Ordinal!=n+1||winner!=nil||s.Bidding.Phase!=s.Phase{return fail()}
  if n>0&&s.Bidding.Deal.Dealer!=(*s.Ledger.LastDealer+1)%4{return fail()}
  if s.Phase=="bidding"{if !reflect.DeepEqual(s.Hand,TrickState{})||s.Version!=base+int64(s.Bidding.BidCount){return fail()}}else{
   if ValidateTrickPlay(s.Hand)!=nil||s.Hand.Phase!="playing"||!reflect.DeepEqual(s.Hand.Bidding,s.Bidding)||s.Version!=base+4+int64(len(s.Hand.Plays)){return fail()}
  }
 case "hand-complete","match-complete":
  if n<1||s.Ordinal!=n||s.Bidding.Phase!="playing"||!reflect.DeepEqual(s.Hand,TrickState{})||s.Version!=base-1||(s.Phase=="match-complete")!=(winner!=nil)||s.Review==nil||s.Bidding.Deal.Dealer!=s.Review.Dealer||!reflect.DeepEqual(s.Bidding.Deal.Hands,s.Review.OriginalHands){return fail()}
  for i,b:=range s.Bidding.Bids{if b==nil||*b!=s.Review.Bids[i]{return fail()}}
 default:return fail()
 }
 // Copy all input slices and pointers before constructing a mutable authority.
 b,e:=json.Marshal(s);if e!=nil{return fail()};var d DurableSnapshot;if json.Unmarshal(b,&d)!=nil{return fail()}
 return &Match{id:d.ID,lineage:map[string]bool{d.ID:true},version:d.Version,ordinal:d.Ordinal,phase:d.Phase,bidding:d.Bidding,hand:d.Hand,ledger:d.Ledger,review:d.Review,winner:winner,next:func(dealer,ordinal int)(Deal,error){if ordinal>200{return Deal{},errors.New("match hand limit")};return NextSecureDeal(dealer)}},nil
}
