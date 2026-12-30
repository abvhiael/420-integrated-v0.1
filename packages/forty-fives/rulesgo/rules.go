// Package rules implements the FF-01 Forty-Fives rule kernel independently of JavaScript.
// These pure functions operate on validated canonical card IDs and table inputs.
// The future authoritative Go game-state controller is responsible for command validation.
package rules

import (
 "fmt"
 "slices"
 "strings"
)

var suits = []string{"C","D","H","S"}
var ranks = strings.Fields("A 2 3 4 5 6 7 8 9 10 J Q K")

func Deck() []string {
 out := make([]string,0,52)
 for _, s := range suits { for _, r := range ranks { out=append(out,r+s) } }
 return out
}
func PhysicalSuit(card string) string { return card[len(card)-1:] }
func EffectiveSuit(card,trump string) string {
 if card=="AH" { return trump }; return PhysicalSuit(card)
}
func RankOrder(suit,trump string, aceHigh bool) []string {
 var out []string
 appendRanks:=func(r string){ for _,v:=range strings.Fields(r){out=append(out,v+suit)} }
 if suit==trump {
  out=[]string{"5"+suit,"J"+suit,"AH"}
  if suit!="H" { out=append(out,"A"+suit) }
  appendRanks("K Q")
  if suit=="C"||suit=="S" {appendRanks("2 3 4 6 7 8 9 10")} else {appendRanks("10 9 8 7 6 4 3 2")}
 } else {
  switch suit {
  case "C","S": appendRanks("K Q J A 2 3 4 5 6 7 8 9 10")
  case "D": appendRanks("K Q J 10 9 8 7 6 5 4 3 2 A")
  case "H": appendRanks("K Q J 10 9 8 7 6 5 4 3 2")
  }
  if aceHigh&&suit!="H" {a:="A"+suit; i:=slices.Index(out,a);out=append([]string{a},append(out[:i:i],out[i+1:]...)...)}
 }
 return out
}
func Strength(card,trump string,aceHigh bool) int {
 return slices.Index(RankOrder(EffectiveSuit(card,trump),trump,aceHigh),card)
}
func LegalCards(hand []string,lead,trump string,renege,voluntaryTrump bool) []string {
 if lead=="" { return slices.Clone(hand) }
 leadSuit:=EffectiveSuit(lead,trump)
 follow:=make([]string,0,len(hand))
 for _,c:=range hand {if EffectiveSuit(c,trump)==leadSuit {follow=append(follow,c)}}
 if len(follow)==0 {return slices.Clone(hand)}
 if leadSuit!=trump {
  if !voluntaryTrump{return follow}
  out:=make([]string,0,len(hand))
  for _,c:=range hand {s:=EffectiveSuit(c,trump);if s==leadSuit||s==trump {out=append(out,c)}}
  return out
 }
 if renege {
  protected:=true
  for _,c:=range follow { if !(c=="5"+trump||c=="J"+trump||c=="AH")||Strength(c,trump,false)>=Strength(lead,trump,false){protected=false;break} }
  if protected{return slices.Clone(hand)}
 }
 return follow
}
func TrickWinner(plays []string,trump string,aceHigh bool) int {
 lead:=EffectiveSuit(plays[0],trump);w:=0
 category:=func(c string) int {s:=EffectiveSuit(c,trump);if s==trump{return 2};if s==lead{return 1};return 0}
 for i:=1;i<len(plays);i++ {a,b:=plays[i],plays[w];ca,cb:=category(a),category(b);if ca>cb||(ca==cb&&ca>0&&Strength(a,trump,aceHigh)<Strength(b,trump,aceHigh)){w=i}}
 return w
}
// Robber returns -1 if there is no eligible seat.
func Robber(hands [][]string,turned string,dealer int,enabled bool) int {
 if !enabled{return -1};natural:="A"+PhysicalSuit(turned)
 if turned==natural{return dealer}
 for i,h:=range hands{if slices.Contains(h,natural){return i}}
 return -1
}
// Exchange swaps the revealed stock card with a held physical card. Inputs are not mutated.
// Eligibility and command phase are checked separately by the authoritative controller.
func Exchange(hand,stock []string,turned,discard string)([]string,[]string,[]string,error){
 i:=slices.Index(hand,discard)
 if len(hand)!=5||len(stock)==0||stock[0]!=turned||i<0||slices.Contains(hand,turned){return nil,nil,nil,fmt.Errorf("invalid exchange")}
 h:=slices.Clone(hand);h[i]=turned
 return h,slices.Clone(stock[1:]),[]string{discard},nil
}
func HandAwards(mode string,counts []int,bonusSide int,doubleSweep bool) []int {
 out:=make([]int,len(counts))
 for i,n:=range counts {
  var a int
  switch mode {
  case "trick-bonus":a=5*n;if i==bonusSide{a+=5}
  case "tricks":a=5*n
  case "majority":if n==5{a=10}else if n>=3{a=5}
  case "difference":a=5*max(0,n-counts[1-i])
  }
  if doubleSweep&&n==5{a*=2};out[i]=a
 }
 return out
}
func SettleScores(finish string,before,award []int)([]int,[]int){
 scores:=make([]int,len(before));winners:=[]int{};highest:=0
 for i,b:=range before {s:=b+award[i];if finish=="exact"&&s>45{s=b};scores[i]=s;highest=max(highest,s)}
 if highest>=45{for i,s:=range scores{if s==highest{winners=append(winners,i)}}}
 return scores,winners
}
type Play struct {Seat int `json:"seat"`;Card string `json:"card"`}
type Trick struct {Plays []Play `json:"plays"`;Winner int `json:"winner"`}
type Bonus struct {Card string `json:"card"`;Side int `json:"side"`}
func HighestTrump(tricks []Trick,trump string,teams []int)*Bonus{
 var best *Bonus
 for _,tr:=range tricks{for _,p:=range tr.Plays{if EffectiveSuit(p.Card,trump)==trump&&(best==nil||Strength(p.Card,trump,false)<Strength(best.Card,trump,false)){best=&Bonus{Card:p.Card,Side:teams[tr.Winner]}}}}
 return best
}
