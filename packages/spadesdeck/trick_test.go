package spadesdeck

import (
 "encoding/json"
 "strings"
 "testing"
)
type trickSnapshot struct{Turn *int;Leader int;Broken bool;Legal []string;HandCounts []int;Taken []int;Tricks int;Current int;Phase string}
type trickFixture struct{ID string;Deal Deal;Bids []int;Commands []CardPlay;Steps []trickSnapshot;Winners []int}
func trickFixtures(t *testing.T)[]trickFixture{t.Helper();var f struct{Cases []trickFixture};readFixture(t,"spades-v1-trick-vectors.json",&f);return f.Cases}
func readyTrick(t *testing.T,d Deal,bids []int)BiddingState{t.Helper();s,e:=NewBidding(d);if e!=nil{t.Fatal(e)};for s.Phase=="bidding"{s,e=ConfirmBid(s,s.Turn,bids[s.Turn]);if e!=nil{t.Fatal(e)}};return s}
func startTrick(t *testing.T,b BiddingState)TrickState{t.Helper();s,e:=NewTrickPlay(b);if e!=nil{t.Fatal(e)};return s}
func applyTrick(t *testing.T,s TrickState,p CardPlay)TrickState{t.Helper();n,e:=PlayCard(s,p.Seat,p.Card);if e!=nil{t.Fatal(e)};return n}
func legalTrick(t *testing.T,s TrickState,seat int)[]string{t.Helper();a,e:=LegalPlays(s,seat);if e!=nil{t.Fatal(e)};return a}
func snapTrick(t *testing.T,s TrickState)trickSnapshot{t.Helper();counts:=[]int{};for _,h:=range s.Hands{counts=append(counts,len(h))};legal:=[]string{};if s.Turn!=nil{legal=legalTrick(t,s,*s.Turn)};return trickSnapshot{s.Turn,s.Leader,s.Broken,legal,counts,s.Taken,len(s.Tricks),len(s.Current),s.Phase}}
func copyTrick(t *testing.T,s TrickState)TrickState{t.Helper();b,e:=json.Marshal(s);if e!=nil{t.Fatal(e)};var d TrickState;if e=json.Unmarshal(b,&d);e!=nil{t.Fatal(e)};return d}
func TestTrickFrozenVectors(t *testing.T){
 var f struct{LegalPlay []struct{Hand []string;LedSuit *string;Broken bool;Expected []string};Trick []struct{Cards []string;ExpectedWinnerOffset int}}
 readFixture(t,"spades-v1-vectors.json",&f)
 for _,v:=range f.LegalPlay{a,e:=LegalCards(v.Hand,v.LedSuit,v.Broken);if e!=nil{t.Fatal(e)};equal(t,a,v.Expected)}
 for _,v:=range f.Trick{w,e:=TrickWinner(v.Cards);if e!=nil{t.Fatal(e)};equal(t,w,v.ExpectedWinnerOffset)}
 a,e:=LegalCards([]string{},nil,false);if e!=nil{t.Fatal(e)};equal(t,a,[]string{})
}
func TestTrickFullHandParity(t *testing.T){
 f:=trickFixtures(t);equal(t,len(f),10)
 for _,v:=range f{t.Run(v.ID,func(t *testing.T){s:=startTrick(t,readyTrick(t,v.Deal,v.Bids));for i,want:=range v.Steps{equal(t,snapTrick(t,s),want);if e:=ValidateTrickPlay(s);e!=nil{t.Fatal(e)};if i<52{s=applyTrick(t,s,v.Commands[i]);equal(t,len(s.Plays),i+1)}};w:=[]int{};for _,tr:=range s.Tricks{w=append(w,tr.Winner);equal(t,len(tr.Plays),4)};equal(t,w,v.Winners);equal(t,len(s.Tricks),13);equal(t,s.Taken[0]+s.Taken[1]+s.Taken[2]+s.Taken[3],13);for _,h:=range s.Hands{equal(t,len(h),0)};if s.Turn!=nil||s.Phase!="hand-complete"{t.Fatal("not complete")};if _,e:=PlayCard(s,0,"clubs-2");e==nil{t.Fatal("post-complete play")}})}
}
func TestTrickMalformedInputs(t *testing.T){
 for _,h:=range [][]string{nil,{"clubs-2","clubs-2"},{"joker"},{"clubs-A"},CanonicalDeck()}{if _,e:=LegalCards(h,nil,false);e==nil{t.Fatal("invalid hand")}}
 for _,l:=range []string{"","joker"}{if _,e:=LegalCards([]string{"clubs-2"},&l,false);e==nil{t.Fatal("invalid led suit")}}
 for _,c:=range [][]string{nil,{},{"clubs-2"},{"clubs-2","clubs-2","hearts-a","spades-a"},{"clubs-2","clubs-3","clubs-4","joker"},CanonicalDeck()}{if _,e:=TrickWinner(c);e==nil{t.Fatal("invalid trick")}}
}
func TestTrickIllegalCommands(t *testing.T){
 d,e:=DealFromFixtureDeck(CanonicalDeck(),3);if e!=nil{t.Fatal(e)};b,e:=NewBidding(d);if e!=nil{t.Fatal(e)};if _,e=NewTrickPlay(b);e==nil{t.Fatal("incomplete bidding")}
 s:=startTrick(t,readyTrick(t,d,[]int{0,4,3,6}));old:=copyTrick(t,s)
 for _,seat:=range []int{-1,1,2,3,4}{if _,e:=PlayCard(s,seat,"clubs-2");e==nil{t.Fatal("out of turn")}}
 for _,c:=range s.Hands[0]{if cardSuit(c)=="spades"{if _,e:=PlayCard(s,0,c);e==nil{t.Fatal("unbroken trump lead")}}}
 lead:=legalTrick(t,s,0)[0];n:=applyTrick(t,s,CardPlay{0,lead});equal(t,s,old)
 if _,e:=PlayCard(n,0,lead);e==nil{t.Fatal("replay")};if _,e:=PlayCard(n,1,lead);e==nil{t.Fatal("not owned")}
 for _,c:=range n.Hands[1]{if cardSuit(c)!=cardSuit(lead){if _,e:=PlayCard(n,1,c);e==nil{t.Fatal("revoke")}}}
}
func TestTrickOnlySpadesLead(t *testing.T){
 sp,rest:=[]string{},[]string{};for _,c:=range CanonicalDeck(){if cardSuit(c)=="spades"{sp=append(sp,c)}else{rest=append(rest,c)}}
 deck:=[]string{};for i:=0;i<13;i++{deck=append(deck,sp[i],rest[i],rest[13+i],rest[26+i])}
 d,e:=DealFromFixtureDeck(deck,3);if e!=nil{t.Fatal(e)};s:=startTrick(t,readyTrick(t,d,[]int{0,4,3,6}));equal(t,legalTrick(t,s,0),sp)
 s=applyTrick(t,s,CardPlay{0,sp[0]});if !s.Broken{t.Fatal("not broken")};for i:=1;i<4;i++{s=applyTrick(t,s,CardPlay{i,legalTrick(t,s,i)[0]})};equal(t,s.Tricks[0].Winner,0);equal(t,*s.Turn,0)
}
func TestTrickForgedState(t *testing.T){
 v:=trickFixtures(t)[0];s:=startTrick(t,readyTrick(t,v.Deal,v.Bids));for _,p:=range v.Commands[:5]{s=applyTrick(t,s,p)}
 mutations:=[]func(*TrickState){func(d *TrickState){d.Hands[0]=d.Hands[0][:len(d.Hands[0])-1]},func(d *TrickState){d.Taken[0]++},func(d *TrickState){d.Tricks[0].Winner=(d.Tricks[0].Winner+1)%4},func(d *TrickState){d.Phase="hand-complete"},func(d *TrickState){d.Leader=(d.Leader+1)%4},func(d *TrickState){d.Turn=intPtr((*d.Turn+1)%4)},func(d *TrickState){d.Broken=!d.Broken},func(d *TrickState){d.Plays[0].Seat=(d.Plays[0].Seat+1)%4},func(d *TrickState){d.Plays[1].Card=d.Plays[0].Card},func(d *TrickState){d.Current=[]CardPlay{}},func(d *TrickState){d.Bidding.Contracts[0]++},func(d *TrickState){d.Ruleset="wrong"}}
 for _,mutate:=range mutations{d:=copyTrick(t,s);mutate(&d);if ValidateTrickPlay(d)==nil{t.Fatal("forged state")};if _,e:=PlayCard(d,*s.Turn,"clubs-2");e==nil{t.Fatal("forged transition")}}
}
func TestTrickProjectionIsolation(t *testing.T){
 d,e:=NewSecureDeal();if e!=nil{t.Fatal(e)};s:=startTrick(t,readyTrick(t,d,[]int{0,4,3,6}));for i:=0;i<9;i++{seat:=*s.Turn;s=applyTrick(t,s,CardPlay{seat,legalTrick(t,s,seat)[0]})}
 for seat:=0;seat<4;seat++{v,e:=ProjectTrickPlay(s,seat);if e!=nil{t.Fatal(e)};equal(t,v.Hand,s.Hands[seat]);b,e:=json.Marshal(v);if e!=nil{t.Fatal(e)};for other:=0;other<4;other++{if other!=seat{for _,c:=range s.Hands[other]{if strings.Contains(string(b),"\""+c+"\""){t.Fatal("opponent hand disclosed")}}}};v.Hand[0]="joker";v.Taken[0]++;v.Tricks[0].Plays[0].Card="joker";if e:=ValidateTrickPlay(s);e!=nil{t.Fatal(e)}}
}
