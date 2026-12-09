package social

import (
 "testing"
 "reflect"
)

func bgHasMove(moves []BackgammonMove,want BackgammonMove) bool {
 for _,m:=range moves{if m==want{return true}}
 return false
}

// Mandatory entry must precede a legal move elsewhere.
func TestBackgammonAdvancedAlternativeOrdering(t *testing.T){
 for seat:=0;seat<2;seat++{
  p:=bgFixture(seat,map[int]int{5:1},map[int]int{22:2,23:1,4:2,21:2,0:8},1)
  // die 1 enters on 24 and hits; die 2 can move the home checker 6→4.
  // This fixture explicitly exercises bar-first continuation.
  d:=[2]int{1,2}
  g,e:=AdvanceBackgammonTurn(p,seat,d,nil)
  if e!=nil||g.Complete||len(g.Next)!=1||g.Next[0]!=(BackgammonMove{BackgammonBar,bgPoint(seat,23),1}){t.Fatal(g,e)}
  first:=g.Next[0]
  g,e=AdvanceBackgammonTurn(p,seat,d,[]BackgammonMove{first})
  want:=BackgammonMove{bgPoint(seat,5),bgPoint(seat,3),2}
  if e!=nil||g.Complete||!bgHasMove(g.Next,want)||g.Position.Bar[1-seat]!=1{t.Fatal(g,e)}
  g,e=AdvanceBackgammonTurn(p,seat,d,[]BackgammonMove{first,want})
  if e!=nil||!g.Complete||len(g.Next)!=0{t.Fatal(g,e)}
  n,e:=ApplyBackgammonTurn(p,seat,d,[]BackgammonMove{first,want})
  if e!=nil||n!=g.Position{t.Fatal(n,e)}
 }
}

// An individually legal move can consume the only checker that can use
// the other die. The full-roll prefix filter must reject that choice.
func TestBackgammonAdvancedLocallyLegalDeadEnd(t *testing.T){
 for seat:=0;seat<2;seat++{
  p:=bgFixture(seat,map[int]int{7:1,2:1},map[int]int{3:2,23:13},0)
  d:=[2]int{1,3}
  bad:=BackgammonMove{bgPoint(seat,7),bgPoint(seat,6),1}
  if !bgHasMove(p.bgMoves(seat,1),bad){t.Fatal("fixture: bad move must be locally legal")}
  g,e:=AdvanceBackgammonTurn(p,seat,d,nil)
  if e!=nil||g.Complete||bgHasMove(g.Next,bad){t.Fatal(g,e)}
  if n,e:=AdvanceBackgammonTurn(p,seat,d,[]BackgammonMove{bad});e==nil||n.Position!=p{t.Fatal("accepted dead end",n,e)}
  seq,e:=LegalBackgammonTurns(p,seat,d);if e!=nil||len(seq)==0{t.Fatal(e)}
  for _,s:=range seq{if len(s)!=2{t.Fatal(s)}}
 }
}

func TestBackgammonAdvancedHigherDieBlockedDoublesAndOff(t *testing.T){
 for seat:=0;seat<2;seat++{
  p:=bgFixture(seat,map[int]int{0:1},map[int]int{23:15},0)
  g,e:=AdvanceBackgammonTurn(p,seat,[2]int{1,6},nil)
  if e!=nil||len(g.Next)!=1||g.Next[0].Die!=6{t.Fatal(g,e)}
  if _,e:=AdvanceBackgammonTurn(p,seat,[2]int{1,6},[]BackgammonMove{{bgPoint(seat,0),BackgammonOff,1}});e==nil{t.Fatal("low die accepted")}
  q:=bgFixture(seat,map[int]int{5:14},map[int]int{22:2,23:2},1)
  g,e=AdvanceBackgammonTurn(q,seat,[2]int{1,2},nil);if e!=nil||!g.Complete||len(g.Next)!=0{t.Fatal(g,e)}
  q=bgFixture(seat,map[int]int{5:2,0:1},map[int]int{23:15},0)
  if bgHasMove(q.bgMoves(seat,6),BackgammonMove{bgPoint(seat,0),BackgammonOff,6}){t.Fatal("illegal overshoot")}
  if !bgHasMove(q.bgMoves(seat,6),BackgammonMove{bgPoint(seat,5),BackgammonOff,6}){t.Fatal("exact off absent")}
  s,e:=LegalBackgammonTurns(q,seat,[2]int{6,6});if e!=nil||len(s)!=1||len(s[0])!=3{t.Fatal(s,e)}
  g,e=AdvanceBackgammonTurn(q,seat,[2]int{6,6},s[0]);if e!=nil||!g.Complete||g.Position.Winner()!=seat{t.Fatal(g,e)}
  s,e=LegalBackgammonTurns(InitialBackgammonPosition(),seat,[2]int{3,3});if e!=nil{t.Fatal(e)}
  for _,moves:=range s{if len(moves)!=4{t.Fatal(moves)}}
 }
}

func TestBackgammonAdvancedPrefixConsistency(t *testing.T){
 p:=InitialBackgammonPosition()
 for seat:=0;seat<2;seat++{for a:=1;a<=6;a++{for b:=a;b<=6;b++{
  d:=[2]int{a,b};seq,e:=LegalBackgammonTurns(p,seat,d);if e!=nil{t.Fatal(e)}
  reverse,e:=LegalBackgammonTurns(p,seat,[2]int{b,a});if e!=nil||len(reverse)!=len(seq){t.Fatal("roll order",d,e)}
  // Walk a complete sequence through the public incremental interface.
  chosen:=seq[0]
  for i:=0;i<=len(chosen);i++{g,e:=AdvanceBackgammonTurn(p,seat,d,chosen[:i]);if e!=nil||g.Complete!=(i==len(chosen)){t.Fatal(d,i,g,e)};if i<len(chosen)&&!bgHasMove(g.Next,chosen[i]){t.Fatal("lost legal continuation")};if i==len(chosen){n,e:=ApplyBackgammonTurn(p,seat,d,chosen);if e!=nil||!reflect.DeepEqual(n,g.Position){t.Fatal(n,e)}}}
 }}}
}

func TestBackgammonAdvancedReverseDiceOrder(t *testing.T){
 for seat:=0;seat<2;seat++{
  p:=bgFixture(seat,map[int]int{5:14},map[int]int{23:2},1)
  seq,e:=LegalBackgammonTurns(p,seat,[2]int{1,2})
  if e!=nil||len(seq)==0{t.Fatal(e)}
  for _,s:=range seq{if len(s)!=2||s[0].Die!=2||s[0].From!=BackgammonBar||s[1].Die!=1{t.Fatal(s)}}
 }
}
