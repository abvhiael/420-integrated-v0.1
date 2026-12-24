// SP-3.8 — trusted in-memory match authority. Authentication and durable storage are separate.
package spadesdeck

import (
 "encoding/json"
 "errors"
 "regexp"
 "sync"
)

const MatchTarget int64 = 500
var matchIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)
func terminalMatch(phase string) bool { return phase=="match-complete" || phase=="abandoned" }
func MatchWinner(scores []int64) (*int,error) {
 if len(scores)!=2 || scores[0]< -maxSafeScore || scores[0]>maxSafeScore || scores[1]< -maxSafeScore || scores[1]>maxSafeScore { return nil,errors.New("invalid match scores") }
 if scores[0]==scores[1] || (scores[0]<MatchTarget && scores[1]<MatchTarget) { return nil,nil }
 if scores[0]>scores[1] { return intPtr(0),nil }; return intPtr(1),nil
}
type MatchSummary struct {
 MatchID string `json:"matchId"`
 RematchOf *string `json:"rematchOf"`
 Status string `json:"status"`
 WinnerTeam *int `json:"winnerTeam"`
 CompletedHands int `json:"completedHands"`
 Scores []int64 `json:"scores"`
 Bags []int `json:"bags"`
 Entries []ScoreEntry `json:"entries"`
}
type MatchView struct {
 Ruleset string `json:"ruleset"`
 Revision string `json:"revision"`
 MatchID string `json:"matchId"`
 RematchOf *string `json:"rematchOf"`
 Version int64 `json:"version"`
 Phase string `json:"phase"`
 Target int64 `json:"target"`
 HandNumber int `json:"handNumber"`
 Dealer int `json:"dealer"`
 Scores []int64 `json:"scores"`
 Bags []int `json:"bags"`
 CompletedHands int `json:"completedHands"`
 WinnerTeam *int `json:"winnerTeam"`
 TiedAtTarget bool `json:"tiedAtTarget"`
 Active any `json:"active"`
 LastReview *HandReview `json:"lastReview"`
 Summary *MatchSummary `json:"summary"`
 CanAdvance bool `json:"canAdvance"`
 CanRematch bool `json:"canRematch"`
 RematchID *string `json:"rematchId"`
}
// Only trusted callers may allocate IDs and map authenticated participants to seats.
// Never serialize Match itself; Project exposes only seat-local cards and completed reviews.
type Match struct {
 mu sync.Mutex
 id string
 parent *string
 lineage map[string]bool
 version int64
 ordinal int
 phase string
 bidding BiddingState
 hand TrickState
 ledger ScoreLedger
 review *HandReview
 winner *int
 successor *string
 next func(int,int)(Deal,error)
}
func newMatch(id string,parent *string,lineage map[string]bool,deal Deal,next func(int,int)(Deal,error)) (*Match,error) {
 if !matchIDPattern.MatchString(id)||lineage[id] { return nil,errors.New("invalid or reused match ID") }
 b,e:=NewBidding(deal);if e!=nil{return nil,e}
 ids:=map[string]bool{id:true};for k:=range lineage{ids[k]=true}
 return &Match{id:id,parent:parent,lineage:ids,ordinal:1,phase:"bidding",bidding:b,ledger:NewScoreLedger(),next:next},nil
}
func NewMatch(id string)(*Match,error){
 if !matchIDPattern.MatchString(id){return nil,errors.New("invalid match ID")}
 d,e:=NewSecureDeal();if e!=nil{return nil,e};return newMatch(id,nil,nil,d,func(dealer,ordinal int)(Deal,error){return NextSecureDeal(dealer)})
}
// NewFixtureMatch is a deterministic qualification entry point, not an online command.
func NewFixtureMatch(id string,seed uint32)(*Match,error){
 d,e:=NewSeededFixture(seed);if e!=nil{return nil,e}
 return newMatch(id,nil,nil,d,func(dealer,ordinal int)(Deal,error){return NextSeededFixture(seed+uint32(ordinal-1),dealer)})
}
func (m *Match) guard(id string,v int64,allowed ...string)error{
 if m.id==""||id!=m.id||v!=m.version||v==maxSafeScore{return errors.New("invalid or stale match command")}
 for _,p:=range allowed{if p==m.phase{return nil}}
 return errors.New("invalid or terminal match phase")
}
func (m *Match) Bid(id string,v int64,seat,bid int)error{
 m.mu.Lock();defer m.mu.Unlock()
 if e:=m.guard(id,v,"bidding");e!=nil{return e}
 b,e:=ConfirmBid(m.bidding,seat,bid);if e!=nil{return e}
 var h TrickState;if b.Phase=="playing"{h,e=NewTrickPlay(b);if e!=nil{return e}}
 m.bidding=b;m.hand=h;m.phase=b.Phase;m.version++;return nil
}
func (m *Match) Play(id string,v int64,seat int,card string)error{
 m.mu.Lock();defer m.mu.Unlock()
 if e:=m.guard(id,v,"playing");e!=nil{return e}
 h,e:=PlayCard(m.hand,seat,card);if e!=nil{return e}
 if h.Phase=="hand-complete"{
  done,e:=CompleteHand(m.ledger,m.ledger.NextHand,h);if e!=nil{return e}
  winner,e:=MatchWinner(done.Ledger.Scores);if e!=nil{return e}
  m.ledger=done.Ledger;m.review=&done.Review;m.winner=winner;m.hand=TrickState{};m.phase="hand-complete";if winner!=nil{m.phase="match-complete"}
 }else{m.hand=h}
 m.version++;return nil
}
func (m *Match) Advance(id string,v int64)error{
 m.mu.Lock();defer m.mu.Unlock()
 if e:=m.guard(id,v,"hand-complete");e!=nil{return e}
 d,e:=m.next(m.bidding.Deal.Dealer,m.ledger.NextHand);if e!=nil{return e}
 b,e:=NewBidding(d);if e!=nil{return e}
 m.bidding=b;m.hand=TrickState{};m.ordinal=m.ledger.NextHand;m.phase="bidding";m.version++;return nil
}
func (m *Match) Abandon(id string,v int64)error{
 m.mu.Lock();defer m.mu.Unlock()
 if e:=m.guard(id,v,"bidding","playing","hand-complete");e!=nil{return e}
 m.hand=TrickState{};m.phase="abandoned";m.winner=nil;m.version++;return nil
}
func (m *Match) Rematch(id string,v int64,newID string)(*Match,error){
 m.mu.Lock();defer m.mu.Unlock()
 if e:=m.guard(id,v,"match-complete","abandoned");e!=nil{return nil,e}
 if m.successor!=nil||!matchIDPattern.MatchString(newID)||m.lineage[newID]{return nil,errors.New("invalid or duplicate rematch")}
 d,e:=NewSecureDeal();if e!=nil{return nil,e}
 parent:=m.id;n,e:=newMatch(newID,&parent,m.lineage,d,func(dealer,ordinal int)(Deal,error){return NextSecureDeal(dealer)});if e!=nil{return nil,e}
 m.successor=&newID;m.version++;return n,nil
}
func (m *Match) Project(seat int)(MatchView,error){
 m.mu.Lock();defer m.mu.Unlock()
 if m.id==""||!validSeat(seat){return MatchView{},errors.New("invalid match or seat")}
 view:=MatchView{Ruleset:Ruleset,Revision:Revision,MatchID:m.id,RematchOf:m.parent,Version:m.version,Phase:m.phase,Target:MatchTarget,HandNumber:m.ordinal,Dealer:m.bidding.Deal.Dealer,Scores:m.ledger.Scores,Bags:m.ledger.Bags,CompletedHands:len(m.ledger.Entries),WinnerTeam:m.winner,TiedAtTarget:m.phase=="hand-complete"&&m.ledger.Scores[0]==m.ledger.Scores[1]&&m.ledger.Scores[0]>=MatchTarget,LastReview:m.review,CanAdvance:m.phase=="hand-complete",CanRematch:terminalMatch(m.phase)&&m.successor==nil,RematchID:m.successor}
 switch m.phase{case "bidding":p,e:=ProjectBidding(m.bidding,seat);if e!=nil{return MatchView{},e};view.Active=p
 case "playing":p,e:=ProjectTrickPlay(m.hand,seat);if e!=nil{return MatchView{},e};view.Active=p}
 if terminalMatch(m.phase){view.Summary=&MatchSummary{MatchID:m.id,RematchOf:m.parent,Status:m.phase,WinnerTeam:m.winner,CompletedHands:len(m.ledger.Entries),Scores:m.ledger.Scores,Bags:m.ledger.Bags,Entries:m.ledger.Entries}}
 // Deep-copy outward projection; no mutable slice or pointer aliases controller state.
 // Preserve concrete active projection type when copying.
 data,e:=json.Marshal(view);if e!=nil{return MatchView{},e};var out MatchView
 if e=json.Unmarshal(data,&out);e!=nil{return MatchView{},e}
 if m.phase=="bidding" {out.Active=view.Active} else if m.phase=="playing"{out.Active=view.Active}
 return out,nil
}
