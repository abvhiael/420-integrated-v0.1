package spadesdeck

import (
 "encoding/json"
 "os"
 "reflect"
 "sync"
 "testing"
)
type matchVector struct {
 HandNumber int `json:"handNumber"`
 Dealer int `json:"dealer"`
 Bids []int `json:"bids"`
 Taken []int `json:"taken"`
 Scores []int64 `json:"scores"`
 Bags []int `json:"bags"`
 Phase string `json:"phase"`
 TiedAtTarget bool `json:"tiedAtTarget"`
 WinnerTeam *int `json:"winnerTeam"`
}
func matchVectors(t *testing.T)(uint32,[]matchVector){
 t.Helper();data,e:=os.ReadFile("../../docs/games/classics/spades/spades-v1-match-vectors.json");if e!=nil{t.Fatal(e)}
 var f struct{Seed uint32; Rows []matchVector};if e=json.Unmarshal(data,&f);e!=nil{t.Fatal(e)};return f.Seed,f.Rows
}
func mv(t *testing.T,m *Match,seat int)MatchView{t.Helper();v,e:=m.Project(seat);if e!=nil{t.Fatal(e)};return v}
func mustMatch(t *testing.T,e error){t.Helper();if e!=nil{t.Fatal(e)}}
func rejectMatch(t *testing.T,m *Match,fn func()error){t.Helper();before:=mv(t,m,0);if fn()==nil{t.Fatal("accepted invalid command")};if !reflect.DeepEqual(before,mv(t,m,0)){t.Fatal("rejected command mutated match")}}
func runMatchHand(t *testing.T,m *Match,row matchVector)MatchView{
 t.Helper()
 for i:=0;i<4;i++{v:=mv(t,m,0);s:=v.Active.(BiddingView).Turn;mustMatch(t,m.Bid(v.MatchID,v.Version,s,row.Bids[s]))}
 for i:=0;i<52;i++{v:=mv(t,m,0);s:=*v.Active.(TrickView).Turn;p:=mv(t,m,s).Active.(TrickView);if len(p.LegalPlays)==0{t.Fatal("no legal card")};mustMatch(t,m.Play(v.MatchID,v.Version,s,p.LegalPlays[0]));if i<51{v=mv(t,m,0);if v.CompletedHands!=row.HandNumber-1||v.Phase!="playing"{t.Fatal("premature settlement")}}}
 v:=mv(t,m,0);if v.HandNumber!=row.HandNumber||v.Dealer!=row.Dealer||!reflect.DeepEqual(v.Scores,row.Scores)||!reflect.DeepEqual(v.Bags,row.Bags)||v.Phase!=row.Phase||v.TiedAtTarget!=row.TiedAtTarget||!reflect.DeepEqual(v.WinnerTeam,row.WinnerTeam)||v.Active!=nil{t.Fatalf("hand %d mismatch: %+v",row.HandNumber,v)}
 if v.LastReview==nil||!reflect.DeepEqual(v.LastReview.Taken,row.Taken)||len(v.LastReview.OriginalHands)!=4||len(v.LastReview.Tricks)!=13{t.Fatal("review mismatch")};return v
}
func TestMatchWinner(t *testing.T){
 cases:=[]struct{scores []int64;winner *int}{{[]int64{499,498},nil},{[]int64{500,500},nil},{[]int64{501,501},nil},{[]int64{500,499},intPtr(0)},{[]int64{500,501},intPtr(1)},{[]int64{501,500},intPtr(0)},{[]int64{-1,500},intPtr(1)}}
 for _,c:=range cases{w,e:=MatchWinner(c.scores);if e!=nil||!reflect.DeepEqual(w,c.winner){t.Fatalf("winner %v: %v %v",c.scores,w,e)}}
 if _,e:=MatchWinner([]int64{maxSafeScore+1,0});e==nil{t.Fatal("overflow accepted")}
}
func TestMatchLifecycle(t *testing.T){
 seed,rows:=matchVectors(t);m,e:=NewFixtureMatch("match-1",seed);mustMatch(t,e)
 for _,row:=range rows{v:=runMatchHand(t,m,row);rejectMatch(t,m,func()error{return m.Play(v.MatchID,v.Version,0,"clubs-a")});if v.CanAdvance{mustMatch(t,m.Advance(v.MatchID,v.Version));n:=mv(t,m,0);if n.HandNumber!=row.HandNumber+1||n.Dealer!=(row.Dealer+1)%4||!reflect.DeepEqual(n.Scores,row.Scores)||n.LastReview.HandNumber!=row.HandNumber{t.Fatal("progression mismatch")};rejectMatch(t,m,func()error{return m.Advance(n.MatchID,n.Version)})}}
 v:=mv(t,m,0);if v.Summary==nil||v.Summary.CompletedHands!=10||len(v.Summary.Entries)!=10||!reflect.DeepEqual(v.Summary.Scores,[]int64{561,571})||*v.Summary.WinnerTeam!=1{t.Fatal("summary mismatch")}
 for _,fn:=range []func()error{func()error{return m.Advance(v.MatchID,v.Version)},func()error{return m.Abandon(v.MatchID,v.Version)},func()error{return m.Bid(v.MatchID,v.Version,0,1)},func()error{return m.Play(v.MatchID,v.Version,0,"clubs-a")},func()error{_,e:=m.Rematch(v.MatchID,v.Version,"match-1");return e}}{rejectMatch(t,m,fn)}
 n,e:=m.Rematch(v.MatchID,v.Version,"match-2");mustMatch(t,e);a,b:=mv(t,m,0),mv(t,n,0);if !reflect.DeepEqual(a.Summary,v.Summary)||*a.RematchID!="match-2"||*b.RematchOf!="match-1"||b.HandNumber!=1||!reflect.DeepEqual(b.Scores,[]int64{0,0})||!reflect.DeepEqual(b.Bags,[]int{0,0})||b.LastReview!=nil{t.Fatal("rematch mismatch")}
 rejectMatch(t,m,func()error{_,e:=m.Rematch(v.MatchID,a.Version,"match-3");return e});rejectMatch(t,n,func()error{return n.Bid("match-1",0,0,1)});mustMatch(t,n.Abandon("match-2",0));rejectMatch(t,n,func()error{_,e:=n.Rematch("match-2",1,"match-1");return e})
 v.Summary.Scores[0]=999;v.LastReview.OriginalHands[0][0]="forged";if mv(t,m,0).Summary.Scores[0]!=561||mv(t,m,0).LastReview.OriginalHands[0][0]=="forged"{t.Fatal("projection alias")}
}
func TestMatchAbandonAndPrivacy(t *testing.T){
 m,e:=NewFixtureMatch("abandon",42);mustMatch(t,e);v:=mv(t,m,0);p:=v.Active.(BiddingView);if v.Target!=500||len(p.Hand)!=13||v.LastReview!=nil||v.Summary!=nil{t.Fatal("initial projection")}
 cards:=[]string{};for s:=0;s<4;s++{cards=append(cards,mv(t,m,s).Active.(BiddingView).Hand...)};mustMatch(t,ValidateDeck(cards))
 rejectMatch(t,m,func()error{return m.Advance(v.MatchID,0)});rejectMatch(t,m,func()error{_,e:=m.Rematch(v.MatchID,0,"no");return e});rejectMatch(t,m,func()error{return m.Bid("wrong",0,p.Turn,1)});rejectMatch(t,m,func()error{return m.Bid(v.MatchID,0,(p.Turn+1)%4,1)});rejectMatch(t,m,func()error{return m.Bid(v.MatchID,0,p.Turn,14)})
 mustMatch(t,m.Bid(v.MatchID,0,p.Turn,1));rejectMatch(t,m,func()error{return m.Bid(v.MatchID,0,p.Turn,1)})
 for i:=0;i<3;i++{v=mv(t,m,0);mustMatch(t,m.Bid(v.MatchID,v.Version,v.Active.(BiddingView).Turn,1))}
 v=mv(t,m,0);s:=*v.Active.(TrickView).Turn;mustMatch(t,m.Play(v.MatchID,v.Version,s,mv(t,m,s).Active.(TrickView).LegalPlays[0]));v=mv(t,m,0);mustMatch(t,m.Abandon(v.MatchID,v.Version));a:=mv(t,m,0)
 if a.Phase!="abandoned"||a.Summary.WinnerTeam!=nil||a.Summary.CompletedHands!=0||a.Active!=nil||a.LastReview!=nil{t.Fatal("abandonment exposed unfinished hand")};a.Summary.Scores[0]=999;if mv(t,m,0).Summary.Scores[0]!=0{t.Fatal("alias")}
 rejectMatch(t,m,func()error{return m.Play(a.MatchID,a.Version,0,"clubs-a")})
 n,e:=NewMatch("secure");mustMatch(t,e);cards=nil;for s:=0;s<4;s++{cards=append(cards,mv(t,n,s).Active.(BiddingView).Hand...)};mustMatch(t,ValidateDeck(cards));if _,e=NewMatch("bad id");e==nil{t.Fatal("invalid ID")};if _,e=n.Project(4);e==nil{t.Fatal("invalid seat")}
}
func TestMatchAbandonAfterSettlement(t *testing.T){
 seed,rows:=matchVectors(t);m,e:=NewFixtureMatch("partial",seed);mustMatch(t,e);v:=runMatchHand(t,m,rows[0]);mustMatch(t,m.Advance(v.MatchID,v.Version));n:=mv(t,m,0);mustMatch(t,m.Abandon(n.MatchID,n.Version));a:=mv(t,m,0);if a.HandNumber!=2||a.Summary.CompletedHands!=1||!reflect.DeepEqual(a.Summary.Scores,[]int64{120,110})||a.LastReview.HandNumber!=1||a.Active!=nil{t.Fatal("abandonment history")}
}
func TestMatchConcurrentRevision(t *testing.T){
 m,e:=NewFixtureMatch("race",42);mustMatch(t,e);v:=mv(t,m,0);seat:=v.Active.(BiddingView).Turn
 var wg sync.WaitGroup;results:=make(chan error,2);for i:=0;i<2;i++{wg.Add(1);go func(){defer wg.Done();results<-m.Bid(v.MatchID,v.Version,seat,1)}()};wg.Wait();close(results);ok:=0;for e:=range results{if e==nil{ok++}};if ok!=1||mv(t,m,0).Version!=1{t.Fatal("duplicate command committed")}
}
