package spadesdeck

import (
 "fmt"
 "math/rand"
 "reflect"
 "testing"
)

// Reconstruct only the independent original fixture schedule. This is not a
// replay of the canonical Match engine; historical gameplay is retained.
func TestSP9OriginalCoverageDiagnostic(t *testing.T){
 expected:=[][6]int{{22778,1184456,2965,958,6795,0},{22638,1177176,2783,927,6528,0},{22763,1183676,2810,898,6718,0},{22754,1183208,2903,949,6743,0}}
 for shard,want:=range expected{
  start:=shard*2500;var got [6]int
  for i:=start;i<start+2500;i++{
   seed:=uint32(i*257+1);d,e:=NewSeededFixture(seed);if e!=nil{t.Fatal(e)}
   r:=rand.New(rand.NewSource(int64(seed)));scores:=[2]int{};bags:=[2]int{};terminal:=false
   for ordinal:=1;ordinal<=200;ordinal++{
    plan,taken:=sp9Oracle(d,r);bids:=taken
    for seat,n:=range taken{switch r.Intn(12){case 0:if n<13{bids[seat]=n+1};case 1:if n>1{bids[seat]=n-1};case 2:if n==1{bids[seat]=0}};if bids[seat]==0{if n==0{got[2]++}else{got[3]++}}}
    got[0]++;got[1]+=len(plan)
    for team:=0;team<2;team++{
     bid,tricks,nilBags:=0,0,0
     for _,s:=range []int{team,team+2}{if bids[s]==0{nilBags+=taken[s]}else{bid+=bids[s];tricks+=taken[s]}}
     total:=bags[team]+nilBags
     if tricks<bid{got[4]++}else{total+=tricks-bid}
     if total>=10{got[5]++}
     delta,next:=sp9OracleScore(bids,taken,team,bags[team]);scores[team]+=delta;bags[team]=next
    }
    if scores[0]!=scores[1]&&(scores[0]>=500||scores[1]>=500){terminal=true;break}
    d,e=NextSeededFixture(seed+uint32(ordinal),d.Dealer);if e!=nil{t.Fatal(e)}
   };if !terminal{t.Fatal("diagnostic bound",i)}
  }
  if got!=want{t.Fatalf("original deterministic coverage divergence shard=%d got=%v want=%v",start,got,want)}
  t.Logf("SP9 DIAGNOSTIC PASS start=%d count=2500 hands=%d plays=%d successfulNil=%d failedNil=%d sets=%d penalties=%d",start,got[0],got[1],got[2],got[3],got[4],got[5])
 }
}

// Deliberately allocate one full suit to each seat; seat zero holds all
// spades. Every hand is a legal full 52-card play through Match, not a
// fabricated ledger. Underbidding creates 9 bags, crosses 10, carries excess,
// reaches 9 again, crosses 20 with failed Nil, then finishes the match.
func sp9PenaltyFixture(t *testing.T)int{
 t.Helper()
 deal:=func(dealer int)Deal{
  d:=Deal{Ruleset:Ruleset,Revision:Revision,Dealer:dealer,FirstSeat:(dealer+1)%4,Hands:make([][]string,4)}
  for i,s:=range []string{"spades","clubs","diamonds","hearts"}{for _,rank:=range []string{"2","3","4","5","6","7","8","9","10","j","q","k","a"}{d.Hands[i]=append(d.Hands[i],s+"-"+rank)}}
  return d
 }
 m,e:=newMatch("sp9-penalty-coverage",nil,nil,deal(3),func(dealer,ordinal int)(Deal,error){return deal((dealer+1)%4),nil});if e!=nil{t.Fatal(e)}
 type wantHand struct{bid int;delta,prior,bags,penalty,points int;score int64}
 cases:=[]wantHand{{4,149,0,9,0,9,149},{12,121,9,0,-100,1,270},{0,-87,0,3,-100,13,183},{7,176,3,9,0,6,359},{0,-187,9,2,-200,13,172},{13,230,2,2,0,0,402},{13,230,2,2,0,0,632}}
 r:=rand.New(rand.NewSource(99123));penalties,units,plays:=0,0,0
 for i,w:=range cases{
  if m.phase!="bidding"{t.Fatal("fixture phase",i,m.phase)}
  plan,taken:=sp9Oracle(m.bidding.Deal,r);if taken!=[4]int{13,0,0,0}{t.Fatal("fixture trick allocation",taken)}
  bids:=[4]int{w.bid,1,0,1}
  for j:=0;j<4;j++{seat:=(m.bidding.Deal.FirstSeat+j)%4;if e=m.Bid(m.id,m.version,seat,bids[seat]);e!=nil{t.Fatal(e)}}
  for _,p:=range plan{if m.hand.Turn==nil||*m.hand.Turn!=p.Seat{t.Fatal("fixture turn divergence")};if e=m.Play(m.id,m.version,p.Seat,p.Card);e!=nil{t.Fatal(e)};plays++}
  entry:=m.ledger.Entries[i];a,b:=entry.Breakdown[0],entry.Breakdown[1]
  delta,next:=sp9OracleScore(bids,taken,0,w.prior)
  if delta!=w.delta||next!=w.bags||a.Delta!=w.delta||a.PriorBags!=w.prior||a.NewBags!=w.bags||a.Penalty!=w.penalty||a.BagPoints!=w.points||m.ledger.Scores[0]!=w.score||m.ledger.Scores[1]!=int64(-20*(i+1))||b.Made||b.Penalty!=0||!reflect.DeepEqual(entry.Taken,taken[:])||len(m.review.Tricks)!=13{t.Fatalf("settlement %d mismatch: %+v %+v",i+1,a,b)}
  if w.bid==0{if a.Nil!=0||a.NilTricks!=13||len(a.NilOutcomes)!=2||a.NilOutcomes[0].Points!=-100||a.NilOutcomes[1].Points!=100{t.Fatal("failed Nil bag accounting",a)}}else{if a.Nil!=100||a.Overtricks!=w.points{t.Fatal("positive contract bag accounting",a)}}
  if a.Penalty<0{penalties++;units+=-a.Penalty/100}
  t.Logf("SP9 PENALTY HAND ordinal=%d bid=%d prior=%d bagPoints=%d penalty=%d next=%d score=%d",i+1,w.bid,w.prior,w.points,w.penalty,w.bags,w.score)
  s,e:=m.DurableSnapshot();if e!=nil{t.Fatal(e)};fresh,e:=RestoreDurableMatch(s);if e!=nil{t.Fatal("settlement restore",i,e)};copy,e:=fresh.DurableSnapshot();if e!=nil||!reflect.DeepEqual(copy,s){t.Fatal("restored settlement changed",i,e)}
  if i<len(cases)-1{if m.phase!="hand-complete"{t.Fatal("premature terminal",i)};if e=m.Advance(m.id,m.version);e!=nil{t.Fatal(e)}}
 }
 if m.phase!="match-complete"||m.winner==nil||*m.winner!=0||m.version!=398||plays!=364||penalties!=3||units!=4{t.Fatal(fmt.Sprint("terminal coverage mismatch ",m.phase," version=",m.version," plays=",plays," penalties=",penalties," units=",units))}
 if m.Advance(m.id,m.version)==nil||m.Bid(m.id,m.version,0,1)==nil||m.Play(m.id,m.version,0,"clubs-a")==nil{t.Fatal("post-terminal mutation")}
 t.Logf("SP9 SUPPLEMENTAL SCORING PASS matches=1 hands=7 plays=%d penaltyEvents=%d penaltyUnits=%d finalScores=%v finalBags=%v restores=7",plays,penalties,units,m.ledger.Scores,m.ledger.Bags)
 return penalties
}
func TestSP9SupplementalScoring(t *testing.T){sp9PenaltyFixture(t)}
