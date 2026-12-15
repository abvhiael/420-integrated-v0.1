package social

import (
 "math/rand"
 "reflect"
 "testing"
)

// Compare optimized projection with the independent full-turn enumerator,
// including ordering, every sampled legal prefix, and invalid prefixes.
func TestBG90ProjectionEquivalence(t *testing.T){
 rng:=rand.New(rand.NewSource(9010))
 p:=InitialBackgammonPosition()
 for i:=0;i<160;i++{
  seat:=i%2
  if p.Winner()!=-1{p=InitialBackgammonPosition()}
  dice:=[2]int{rng.Intn(6)+1,rng.Intn(6)+1}
  legal,e:=LegalBackgammonTurns(p,seat,dice);if e!=nil{t.Fatal(e)}
  chosen:=legal[rng.Intn(len(legal))]
  for n:=0;n<=len(chosen);n++{
   prefix:=chosen[:n]
   expected:=BackgammonTurnProgress{Position:p,Next:make([]BackgammonMove,0)}
   seen:=map[BackgammonMove]bool{}
   for _,seq:=range legal{
    if len(seq)<n{continue}
    same:=true;for j:=0;j<n;j++{if seq[j]!=prefix[j]{same=false;break}}
    if !same{continue}
    if len(seq)==n{expected.Complete=true;continue}
    m:=seq[n];if !seen[m]{seen[m]=true;expected.Next=append(expected.Next,m)}
   }
   for _,m:=range prefix{expected.Position=expected.Position.bgApply(seat,m)}
   actual,e:=AdvanceBackgammonTurn(p,seat,dice,prefix)
   if e!=nil||!reflect.DeepEqual(actual,expected){t.Fatalf("position %d dice %v prefix %v: got %+v want %+v error %v",i,dice,prefix,actual,expected,e)}
  }
  if _,e:=AdvanceBackgammonTurn(p,seat,dice,[]BackgammonMove{{From:99,To:98,Die:1}});e==nil{t.Fatal("invalid prefix accepted")}
  p,e=ApplyBackgammonTurn(p,seat,dice,chosen);if e!=nil{t.Fatal(e)}
 }
}
