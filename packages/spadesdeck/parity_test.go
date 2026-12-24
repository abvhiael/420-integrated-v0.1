package spadesdeck

// SP-3.9 emits actual Go engine outputs for the same versioned corpus as JavaScript.
// The focused suite is intentionally opt-in; routine package tests retain prior coverage.
import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "os"
 "testing"
)
func TestCanonicalCrossEngineParity(t *testing.T){
 path:=os.Getenv("SP39_OUT");if path==""{t.Skip("SP39_OUT required for cross-engine evidence")}
 var r struct{
  Scoring []scoreVector
  Match []struct{Scores []int64;Winner *int}
  LegalPlay []struct{Hand []string;LedSuit *string;Broken bool;Expected []string}
  Trick []struct{Cards []string;ExpectedWinnerOffset int}
 }
 var b struct{Cases []bidFixture}
 var f struct{Invalid []struct{ID,Domain,Expected string};AdditionalMatch struct{Seed uint32;Rows []matchVector}}
 readFixture(t,"spades-v1-vectors.json",&r);readFixture(t,"spades-v1-bidding-vectors.json",&b);readFixture(t,"spades-v1-parity-vectors.json",&f)
 d:=fixtures(t);tricks:=trickFixtures(t);s:=loadScore(t);n:=loadNil(t)
 out:=map[string]json.RawMessage{}
 put:=func(id string,v any){t.Helper();if _,exists:=out[id];exists{t.Fatal("duplicate record",id)};raw,e:=json.Marshal(v);mustMatch(t,e);out[id]=raw}
 key:=func(prefix string,indices ...int)string{for _,i:=range indices{prefix+=fmt.Sprintf("/%d",i)};return prefix}
 equal(t,CanonicalDeck(),d.Inventory);put("deck/inventory",CanonicalDeck())
 for i,v:=range d.Ordered{a,e:=DealFromFixtureDeck(CanonicalDeck(),v.Dealer);mustMatch(t,e);equal(t,a,v);put(key("deck/ordered",i),a)}
 for i,v:=range d.Seeded{
  deck,e:=SeededFixtureDeck(v.Seed);mustMatch(t,e);deal,e:=NewSeededFixture(v.Seed);mustMatch(t,e);equal(t,deck,v.Deck);equal(t,deal,v.Deal);put(key("deck/seed",i),map[string]any{"deck":deck,"deal":deal})
  for j,w:=range v.Rotations{a,e:=NextSeededFixture(v.Seed,w.PreviousDealer);mustMatch(t,e);equal(t,a,w.Deal);put(key("deck/rotation",i,j),a)}
 }
 for i,v:=range d.Rejection{consumed:=0;value,e:=uniformIndex(func()(uint32,error){if consumed>=len(v.Words){return 0,fmt.Errorf("entropy exhausted")};w:=v.Words[consumed];consumed++;return w,nil},v.Bound);mustMatch(t,e);equal(t,value,v.Expected);equal(t,consumed,v.Consumed);put(key("deck/entropy",i),map[string]int{"value":value,"consumed":consumed})}
 for i,v:=range b.Cases{a:=startBid(t,v.Dealer);for j,w:=range v.Steps{equal(t,snapshotBid(a),w);mustMatch(t,ValidateBidding(a));views:=[]BiddingView{};for seat:=0;seat<4;seat++{p,e:=ProjectBidding(a,seat);mustMatch(t,e);views=append(views,p)};put(key("bid",i,j),map[string]any{"state":a,"views":views});if j<len(v.Commands){c:=v.Commands[j];a=applyBid(t,a,c.Seat,c.Bid)}}}
 for i,v:=range r.LegalPlay{a,e:=LegalCards(v.Hand,v.LedSuit,v.Broken);mustMatch(t,e);equal(t,a,v.Expected);put(key("legal",i),a)}
 for i,v:=range r.Trick{a,e:=TrickWinner(v.Cards);mustMatch(t,e);equal(t,a,v.ExpectedWinnerOffset);put(key("winner",i),a)}
 for i,v:=range tricks{a:=startTrick(t,readyTrick(t,v.Deal,v.Bids));for j,w:=range v.Steps{equal(t,snapTrick(t,a),w);mustMatch(t,ValidateTrickPlay(a));views:=[]TrickView{};for seat:=0;seat<4;seat++{p,e:=ProjectTrickPlay(a,seat);mustMatch(t,e);views=append(views,p)};put(key("trick",i,j),map[string]any{"state":a,"views":views});if j<len(v.Commands){a=applyTrick(t,a,v.Commands[j])}};winners:=[]int{};for _,tr:=range a.Tricks{winners=append(winners,tr.Winner)};equal(t,winners,v.Winners)}
 idx:=0
 for _,v:=range append(r.Scoring,s.Examples...){a,e:=ScorePartnership(v.Bids,v.Tricks,v.PriorBags);mustMatch(t,e);equal(t,pickScore(a),v.Expected);put(key("score",idx),a);idx++}
 for _,v:=range n.Examples{a,e:=ScorePartnership(v.Bids,v.Tricks,v.PriorBags);mustMatch(t,e);equal(t,a,v.Expected);put(key("score",idx),a);idx++}
 // All attainable scoring combinations; compare ordered complete tuples via SHA-256,
 // keeping the exhaustive stream compact. The prior independent oracle remains frozen.
 for _,nilCase:=range []bool{false,true}{hash:=sha256.New();count:=0;for a:=0;a<=13;a++{for b:=0;b<=13;b++{if (a==0||b==0)!=nilCase{continue};for x:=0;x<=13;x++{for y:=0;y<=13-x;y++{for p:=0;p<10;p++{
  v,e:=ScorePartnership([]int{a,b},[]int{x,y},p);mustMatch(t,e);ns:=[][]int{};for _,o:=range v.NilOutcomes{ns=append(ns,[]int{o.Partner,o.Tricks,o.Points})}
  tuple:=[]any{v.Bid,v.PositiveTricks,v.Made,v.Contract,v.Nil,ns,v.Overtricks,v.NilTricks,v.BagPoints,v.PriorBags,v.NewBags,v.Penalty,v.Delta};raw,e:=json.Marshal(tuple);mustMatch(t,e);hash.Write(raw);hash.Write([]byte{10});count++
 }}}}};name:="ordinary";expected:=s.OrdinaryExhaustiveCount;if nilCase{name="nil";expected=n.ExhaustiveCount};equal(t,count,expected);put("exhaustive/"+name,map[string]any{"count":count,"sha256":hex.EncodeToString(hash.Sum(nil))})}
 ledger:=NewScoreLedger();for j,row:=range s.Sequence{h:=buildScoreHand(t,row,52);a,e:=CompleteHand(ledger,row.HandNumber,h);mustMatch(t,e);equal(t,h.Taken,row.Taken);equal(t,a.Ledger.Scores,row.Expected.Scores);equal(t,a.Ledger.Bags,row.Expected.Bags);for k,v:=range a.Ledger.Entries[len(a.Ledger.Entries)-1].Breakdown{equal(t,pickScore(v),row.Expected.Breakdown[k])};mustMatch(t,ValidateScoreLedger(a.Ledger));put(key("settle",0,j),a);ledger=a.Ledger}
 for i,seq:=range n.Sequences{ledger:=NewScoreLedger();for j,row:=range seq.Rows{h:=buildNil(t,row,52);a,e:=CompleteHand(ledger,row.HandNumber,h);mustMatch(t,e);equal(t,h.Taken,row.Taken);equal(t,a.Ledger.Scores,row.Expected.Scores);equal(t,a.Ledger.Bags,row.Expected.Bags);equal(t,a.Ledger.Entries[len(a.Ledger.Entries)-1].Breakdown,row.Expected.Breakdown);mustMatch(t,ValidateScoreLedger(a.Ledger));put(key("settle",i+1,j),a);ledger=a.Ledger}}
 for i,v:=range r.Match{a,e:=MatchWinner(v.Scores);mustMatch(t,e);equal(t,a,v.Winner);put(key("match-winner",i),a)}
 seed,rows:=matchVectors(t)
 for i,fixture:=range []struct{Seed uint32;Rows []matchVector}{{seed,rows},{f.AdditionalMatch.Seed,f.AdditionalMatch.Rows}}{
  id:=fmt.Sprintf("parity-%d",i);a,e:=NewFixtureMatch(id,fixture.Seed);mustMatch(t,e);step:=0
  emit:=func(){views:=[]MatchView{};for seat:=0;seat<4;seat++{views=append(views,mv(t,a,seat))};put(key("match",i,step),map[string]any{"views":views});step++}
  emit();for _,row:=range fixture.Rows{for j:=0;j<4;j++{v:=mv(t,a,0);seat:=v.Active.(BiddingView).Turn;mustMatch(t,a.Bid(id,v.Version,seat,row.Bids[seat]));emit()};for j:=0;j<52;j++{v:=mv(t,a,0);seat:=*v.Active.(TrickView).Turn;p:=mv(t,a,seat).Active.(TrickView);mustMatch(t,a.Play(id,v.Version,seat,p.LegalPlays[0]));emit()};v:=mv(t,a,0);equal(t,v.HandNumber,row.HandNumber);equal(t,v.Dealer,row.Dealer);equal(t,v.Scores,row.Scores);equal(t,v.Bags,row.Bags);equal(t,v.Phase,row.Phase);equal(t,v.TiedAtTarget,row.TiedAtTarget);equal(t,v.WinnerTeam,row.WinnerTeam);equal(t,v.LastReview.Taken,row.Taken);if v.CanAdvance{mustMatch(t,a.Advance(id,v.Version));emit()}}
  equal(t,mv(t,a,0).Phase,"match-complete")
 }
 deal,e:=DealFromFixtureDeck(CanonicalDeck(),3);mustMatch(t,e);bid,e:=NewBidding(deal);mustMatch(t,e);bid1:=applyBid(t,bid,0,0);hand:=startTrick(t,readyTrick(t,deal,[]int{0,4,3,6}));tr:=tricks[0];played:=startTrick(t,readyTrick(t,tr.Deal,tr.Bids));for _,p:=range tr.Commands[:5]{played=applyTrick(t,played,p)}
 row:=s.Sequence[0];finished:=buildScoreHand(t,row,52);ledger,e=SettleHand(NewScoreLedger(),1,finished);mustMatch(t,e);active,e:=NewFixtureMatch("invalid",42);mustMatch(t,e);ended,e:=NewFixtureMatch("ended",42);mustMatch(t,e);mustMatch(t,ended.Abandon("ended",0));mustMatch(t,active.Bid("invalid",0,mv(t,active,0).Active.(BiddingView).Turn,1))
 cloneLedger:=func()ScoreLedger{raw,e:=json.Marshal(ledger);mustMatch(t,e);var a ScoreLedger;mustMatch(t,json.Unmarshal(raw,&a));return a}
 reject:=map[string]func()error{
  "deck-short":func()error{return ValidateDeck(CanonicalDeck()[1:])},
  "deck-duplicate":func()error{d:=CanonicalDeck();d[0]=d[1];return ValidateDeck(d)},
  "deck-joker":func()error{d:=CanonicalDeck();d[0]="joker";return ValidateDeck(d)},
  "deal-duplicate":func()error{d:=cloneDeal(deal);d.Hands[1][0]=d.Hands[0][0];return ValidateDeal(d)},
  "deal-first-seat":func()error{d:=cloneDeal(deal);d.FirstSeat=d.Dealer;return ValidateDeal(d)},
  "deal-ruleset":func()error{d:=cloneDeal(deal);d.Ruleset="wrong";return ValidateDeal(d)},
  "bid-out-of-turn":func()error{_,e:=ConfirmBid(bid,1,1);return e},
  "bid-range":func()error{_,e:=ConfirmBid(bid,0,14);return e},
  "bid-forged-contract":func()error{d:=jsonCopyBid(t,bid1);d.Contracts[0]++;return ValidateBidding(d)},
  "bid-gap":func()error{d:=jsonCopyBid(t,bid1);d.Bids[2]=intPtr(1);return ValidateBidding(d)},
  "bid-forged-nil":func()error{d:=jsonCopyBid(t,bid1);d.NilSeats=[]int{};return ValidateBidding(d)},
  "legal-duplicate":func()error{_,e:=LegalCards([]string{"clubs-2","clubs-2"},nil,false);return e},
  "legal-invalid-suit":func()error{v:="joker";_,e:=LegalCards([]string{"clubs-2"},&v,false);return e},
  "trick-duplicate":func()error{_,e:=TrickWinner([]string{"clubs-2","clubs-2","hearts-a","spades-a"});return e},
  "trick-short":func()error{_,e:=TrickWinner([]string{"clubs-2"});return e},
  "play-out-of-turn":func()error{_,e:=PlayCard(hand,1,"clubs-2");return e},
  "play-unbroken-trump":func()error{for _,c:=range hand.Hands[0]{if cardSuit(c)=="spades"{_,e:=PlayCard(hand,0,c);return e}};t.Fatal("fixture missing trump");return nil},
  "play-forged-count":func()error{d:=copyTrick(t,played);d.Taken[0]++;return ValidateTrickPlay(d)},
  "play-forged-winner":func()error{d:=copyTrick(t,played);d.Tricks[0].Winner=(d.Tricks[0].Winner+1)%4;return ValidateTrickPlay(d)},
  "play-forged-broken":func()error{d:=copyTrick(t,played);d.Broken=!d.Broken;return ValidateTrickPlay(d)},
  "score-invalid-bid":func()error{_,e:=ScorePartnership([]int{14,1},[]int{1,0},0);return e},
  "score-impossible-tricks":func()error{_,e:=ScorePartnership([]int{1,1},[]int{8,6},0);return e},
  "score-invalid-bags":func()error{_,e:=ScorePartnership([]int{1,1},[]int{0,0},10);return e},
  "settle-partial":func()error{_,e:=SettleHand(NewScoreLedger(),1,buildScoreHand(t,row,51));return e},
  "settle-stale":func()error{_,e:=SettleHand(ledger,1,finished);return e},
  "settle-forged":func()error{d:=copyTrick(t,finished);d.Taken[0]++;_,e:=SettleHand(NewScoreLedger(),1,d);return e},
  "ledger-forged-score":func()error{d:=cloneLedger();d.Scores[0]++;return ValidateScoreLedger(d)},
  "ledger-forged-bag":func()error{d:=cloneLedger();d.Bags[0]=(d.Bags[0]+1)%10;return ValidateScoreLedger(d)},
  "ledger-forged-ordinal":func()error{d:=cloneLedger();d.NextHand++;return ValidateScoreLedger(d)},
  "match-wrong-id":func()error{return active.Bid("wrong",1,mv(t,active,0).Active.(BiddingView).Turn,1)},
  "match-stale-version":func()error{return active.Bid("invalid",0,mv(t,active,0).Active.(BiddingView).Turn,1)},
  "match-early-advance":func()error{return active.Advance("invalid",1)},
  "match-terminal-bid":func()error{return ended.Bid("ended",1,0,1)},
  "match-terminal-play":func()error{return ended.Play("ended",1,0,"clubs-2")},
  "match-terminal-advance":func()error{return ended.Advance("ended",1)},
  "match-terminal-abandon":func()error{return ended.Abandon("ended",1)},
  "match-reuse-id":func()error{_,e:=ended.Rematch("ended",1,"ended");return e},
 }
 equal(t,len(reject),len(f.Invalid));for _,v:=range f.Invalid{equal(t,v.Expected,"rejected");fn,ok:=reject[v.ID];if !ok{t.Fatal("missing rejection",v.ID)};a,b:=mv(t,active,0),mv(t,ended,0);if fn()==nil{t.Fatal("invalid accepted",v.ID)};equal(t,a,mv(t,active,0));equal(t,b,mv(t,ended,0));put("invalid/"+v.ID,"rejected")}
 raw,e:=json.Marshal(out);mustMatch(t,e);mustMatch(t,os.WriteFile(path,append(raw,10),0600));t.Logf("SP-3.9 Go records: %d",len(out))
}
