package spadesdeck

import (
 "fmt"
 "math/rand"
 "os"
 "reflect"
 "runtime"
 "strconv"
 "strings"
 "testing"
 "time"
)

// Independent test oracle: no calls to canonical legal-card, trick-winner,
// score or settlement functions. Planned bids are deliberately varied around
// the known fixture outcomes; this is a transition/endurance test, not a claim
// about the strength of an omniscient computer opponent.
func sp9Oracle(d Deal, r *rand.Rand)([]CardPlay,[4]int){
 var taken [4]int;hands:=make([][]string,4);for i,h:=range d.Hands{hands[i]=append([]string{},h...)}
 suit:=func(c string)string{return strings.Split(c,"-")[0]}
 rank:=func(c string)int{for i,v:=range []string{"2","3","4","5","6","7","8","9","10","j","q","k","a"}{if strings.HasSuffix(c,"-"+v){return i}};panic("invalid oracle card")}
 leader,broken:=d.FirstSeat,false;plays:=make([]CardPlay,0,52)
 for k:=0;k<13;k++{var trick []CardPlay;led:=""
  for j:=0;j<4;j++{seat:=(leader+j)%4;h:=hands[seat];var options []int
   for i,c:=range h{if led!=""&&suit(c)==led||led==""&&(broken||suit(c)!="spades"){options=append(options,i)}}
   if len(options)==0{for i:=range h{options=append(options,i)}}
   i:=options[r.Intn(len(options))];c:=h[i];hands[seat]=append(h[:i],h[i+1:]...);if led==""{led=suit(c)};if suit(c)=="spades"{broken=true};trick=append(trick,CardPlay{seat,c})
  }
  best:=trick[0];for _,p:=range trick[1:]{s,b:=suit(p.Card),suit(best.Card);if s==b&&rank(p.Card)>rank(best.Card)||s=="spades"&&b!="spades"{best=p}}
  leader=best.Seat;taken[leader]++;plays=append(plays,trick...)
 };return plays,taken
}
func sp9OracleScore(bids,taken [4]int,team,prior int)(int,int){
 bid,tricks,nilPoints,nilBags:=0,0,0,0
 for _,seat:=range []int{team,team+2}{if bids[seat]==0{if taken[seat]==0{nilPoints+=100}else{nilPoints-=100;nilBags+=taken[seat]}}else{bid+=bids[seat];tricks+=taken[seat]}}
 contract,bags:=-10*bid,nilBags;if tricks>=bid{contract=10*bid;bags+=tricks-bid}
 return contract+nilPoints+bags-100*((prior+bags)/10),(prior+bags)%10
}
func sp9EnduranceMatch(t *testing.T,index int)(hands,plays,nilGood,nilBad,sets,penalties int){
 t.Helper();seed:=uint32(index*257+1);m,e:=NewFixtureMatch(fmt.Sprintf("sp9-%d",index),seed);if e!=nil{t.Fatal(e)}
 r:=rand.New(rand.NewSource(int64(seed)));scores:=[2]int64{};bags:=[2]int{}
 for ordinal:=1;ordinal<=200;ordinal++{
  plan,taken:=sp9Oracle(m.bidding.Deal,r);bids:=taken
  // Vary underbids, overbids and unsuccessful Nil without changing play order.
  for seat,n:=range taken{switch r.Intn(12){case 0:if n<13{bids[seat]=n+1};case 1:if n>1{bids[seat]=n-1};case 2:if n==1{bids[seat]=0}};if bids[seat]==0{if n==0{nilGood++}else{nilBad++}}}
  for i:=0;i<4;i++{seat:=(m.bidding.Deal.FirstSeat+i)%4;if e=m.Bid(m.id,m.version,seat,bids[seat]);e!=nil{t.Fatalf("seed %d bid: %v",seed,e)}}
  seen:=map[string]bool{}
  for _,p:=range plan{if seen[p.Card]{t.Fatal("oracle duplicate")};seen[p.Card]=true;if m.hand.Turn==nil||*m.hand.Turn!=p.Seat{t.Fatalf("seed %d turn divergence",seed)};if e=m.Play(m.id,m.version,p.Seat,p.Card);e!=nil{t.Fatalf("seed %d play: %v",seed,e)};plays++}
  hands++;entry:=m.ledger.Entries[len(m.ledger.Entries)-1];if len(m.review.Tricks)!=13||len(seen)!=52||!reflect.DeepEqual(entry.Taken,taken[:]){t.Fatalf("seed %d trick divergence",seed)}
  for team:=0;team<2;team++{delta,next:=sp9OracleScore(bids,taken,team,bags[team]);scores[team]+=int64(delta);bags[team]=next;if entry.Breakdown[team].Penalty<0{penalties++};if !entry.Breakdown[team].Made{sets++};if m.ledger.Scores[team]!=scores[team]||m.ledger.Bags[team]!=bags[team]{t.Fatalf("seed %d independent score mismatch",seed)}}
  terminal:=scores[0]!=scores[1]&&(scores[0]>=500||scores[1]>=500)
  if terminal!=(m.phase=="match-complete"){t.Fatalf("seed %d terminal mismatch",seed)}
  if terminal{if m.version!=int64(hands*57-1)||m.winner==nil||(*m.winner==0)!=(scores[0]>scores[1]){t.Fatal("terminal ledger")};if m.Advance(m.id,m.version)==nil||m.Bid(m.id,m.version,0,1)==nil||m.Play(m.id,m.version,0,"clubs-a")==nil{t.Fatal("post-completion accepted")};if index%100==0{s,e:=m.DurableSnapshot();if e!=nil{t.Fatal(e)};fresh,e:=RestoreDurableMatch(s);if e!=nil{t.Fatal(e)};v,e:=fresh.Project(0);if e!=nil||v.Summary==nil||v.CompletedHands!=hands{t.Fatal("terminal restore",e)}};return}
  if e=m.Advance(m.id,m.version);e!=nil{t.Fatal(e)}
 };t.Fatalf("seed %d exceeded 200-hand qualification bound",seed);return
}
func TestSP9SeededEndurance(t *testing.T){
 start,count:=0,10000
 if v:=os.Getenv("SP9_SEED_START");v!=""{n,e:=strconv.Atoi(v);if e!=nil{t.Fatal(e)};start=n}
 if v:=os.Getenv("SP9_SEED_COUNT");v!=""{n,e:=strconv.Atoi(v);if e!=nil{t.Fatal(e)};count=n}
 if start<0||count<1||start+count>10000{t.Fatal("invalid seed range")}
 runtime.GC();var baseline,after runtime.MemStats;runtime.ReadMemStats(&baseline)
 started:=time.Now();hands,plays,good,bad,sets,penalties:=0,0,0,0,0,0;maxHeap:=baseline.HeapAlloc;g0:=runtime.NumGoroutine()
 for i:=start;i<start+count;i++{h,p,g,b,s,n:=sp9EnduranceMatch(t,i);hands+=h;plays+=p;good+=g;bad+=b;sets+=s;penalties+=n
  if (i-start+1)%100==0||i==start+count-1{runtime.GC();runtime.ReadMemStats(&after);if after.HeapAlloc>maxHeap{maxHeap=after.HeapAlloc};if after.HeapAlloc>baseline.HeapAlloc+32*1024*1024||runtime.NumGoroutine()>g0+4{t.Fatal("retained resource growth",after.HeapAlloc,baseline.HeapAlloc)};t.Logf("SP9 progress seeds=%d..%d hands=%d plays=%d heap=%d",start,i,hands,plays,after.HeapAlloc)}
 }
 t.Logf("SP9 SEEDED COVERAGE good=%d bad=%d sets=%d penalties=%d",good,bad,sets,penalties)
 if plays!=hands*52||good==0||bad==0||sets==0{t.Fatal("insufficient seeded scoring coverage")}
 // The deliberately near-exact fixture bids need not accumulate ten bags.
 // Cover the missing scoring branch with a separate actual complete match,
 // without weakening any transition, settlement, restore or memory assertion.
 supplemental:=sp9PenaltyFixture(t)
 if supplemental<3||penalties+supplemental==0{t.Fatal("insufficient bag penalty coverage")}
 t.Logf("SP9 ENDURANCE PASS start=%d count=%d hands=%d plays=%d successfulNil=%d failedNil=%d sets=%d penalties=%d baselineHeap=%d maxRetainedHeap=%d finalHeap=%d elapsedMs=%d",start,count,hands,plays,good,bad,sets,penalties,baseline.HeapAlloc,maxHeap,after.HeapAlloc,time.Since(started).Milliseconds())
}
func TestSP9ComputerBoundaries(t *testing.T){
 m,e:=NewFixtureMatch("sp9-hard",90123);if e!=nil{t.Fatal(e)}
 v,e:=m.Project(m.bidding.Turn);if e!=nil{t.Fatal(e)}
 p:=v.Active.(BiddingView);bad:=p;bad.Hand=append(append([]string{},p.Hand...),"not-a-card");v.Active=bad;if _,e=ChooseComputer(v,p.Turn,"hard");e==nil{t.Fatal("oversized hand accepted")}
 bad=p;bad.HandCounts=[]int{13};v.Active=bad;if _,e=ChooseComputer(v,p.Turn,"hard");e==nil{t.Fatal("malformed counts accepted")}
 decisions:=0;var peak time.Duration
 for step:=0;step<56;step++{var seat int;if m.phase=="bidding"{seat=m.bidding.Turn}else{seat=*m.hand.Turn};v,e=m.Project(seat);if e!=nil{t.Fatal(e)};started:=time.Now();c,e:=ChooseComputer(v,seat,"hard");elapsed:=time.Since(started);if elapsed>peak{peak=elapsed};if e!=nil||elapsed>2*time.Second{t.Fatal("bounded Hard decision",e,elapsed)};decisions++
  if p,ok:=v.Active.(TrickView);ok{b:=p;b.Tricks=make([]Trick,13);v.Active=b;if _,e=ChooseComputer(v,seat,"hard");e==nil{t.Fatal("oversized history accepted")};b=p;b.LegalPlays=[]string{"fabricated"};v.Active=b;if _,e=ChooseComputer(v,seat,"hard");e==nil{t.Fatal("fabricated legal cards accepted")}}
  if c.Bid!=nil{e=m.Bid(m.id,m.version,seat,*c.Bid)}else{e=m.Play(m.id,m.version,seat,c.Card)};if e!=nil{t.Fatal(e)}
 };if m.review==nil||len(m.review.Tricks)!=13||decisions!=56{t.Fatal("incomplete Hard hand")}
 t.Logf("SP9 HARD PASS decisions=%d maxDecisionMs=%.3f worlds<=6 rollouts<=78 cardsPerRollout<=52",decisions,float64(peak)/float64(time.Millisecond))
}
