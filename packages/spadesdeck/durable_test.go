package spadesdeck

import("reflect";"testing")
func TestSP6DurableRestore(t *testing.T){
 m,e:=NewFixtureMatch("sp6-restore",42);if e!=nil{t.Fatal(e)}
 for step:=0;step<57*80;step++{
  snap,e:=m.DurableSnapshot();if e!=nil{t.Fatal(e)}
  n,e:=RestoreDurableMatch(snap);if e!=nil{t.Fatalf("restore version %d: %v",snap.Version,e)}
  for i:=0;i<4;i++{a,e:=m.Project(i);if e!=nil{t.Fatal(e)};b,e:=n.Project(i);if e!=nil||!reflect.DeepEqual(a,b){t.Fatal("projection mismatch",i,e)}}
  bad:=snap;bad.Version++;if _,e=RestoreDurableMatch(bad);e==nil{t.Fatal("forged version accepted")}
  v,e:=m.Project(0);if e!=nil{t.Fatal(e)}
  if v.Phase=="match-complete"{if v.CompletedHands<2{t.Fatal("insufficient hands")};t.Logf("SP6 durable match version=%d hands=%d scores=%v",v.Version,v.CompletedHands,v.Scores);return}
  if v.CanAdvance{if e=m.Advance(v.MatchID,v.Version);e!=nil{t.Fatal(e)};continue}
  seat:=0;switch a:=v.Active.(type){case BiddingView:seat=a.Turn;case TrickView:seat=*a.Turn;default:t.Fatal("unexpected active")}
  p,e:=m.Project(seat);if e!=nil{t.Fatal(e)};level:=[]string{"easy","medium","hard","medium"}[seat];c,e:=ChooseComputer(p,seat,level);if e!=nil{t.Fatal(e)}
  if c.Bid!=nil{e=m.Bid(v.MatchID,v.Version,seat,*c.Bid)}else{e=m.Play(v.MatchID,v.Version,seat,c.Card)};if e!=nil{t.Fatal(e)}
 }
 t.Fatal("match not completed within bound")
}
func TestSP6DurableRejectsPrivateStateTampering(t *testing.T){
 m,e:=NewFixtureMatch("tamper",77);if e!=nil{t.Fatal(e)}
 s,e:=m.DurableSnapshot();if e!=nil{t.Fatal(e)}
 s.Bidding.Deal.Hands[0][0]=s.Bidding.Deal.Hands[1][0]
 if _,e=RestoreDurableMatch(s);e==nil{t.Fatal("duplicate hidden card accepted")}
 s,_=m.DurableSnapshot();s.Ledger.Scores[0]=500
 if _,e=RestoreDurableMatch(s);e==nil{t.Fatal("fabricated score accepted")}
}
