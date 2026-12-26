package canasta

import (
 "crypto/rand"
 "fmt"
 "math/big"
 "strings"
)

var suits=[]string{"clubs","diamonds","hearts","spades"}
var ranks=[]string{"4","5","6","7","8","9","10","j","q","k","a"}
var deckRanks=[]string{"a","2","3","4","5","6","7","8","9","10","j","q","k"}
type Card struct { ID string; Suit string; Rank string; Art string }
var cards=func()map[string]Card{m:=map[string]Card{};for _,c:=range Deck(){m[c.ID]=c};return m}()
func Deck() []Card {d:=[]Card{};for p:=0;p<2;p++{for _,s:=range suits{for _,r:=range deckRanks{d=append(d,Card{fmt.Sprintf("%d:%s:%s",p,s,r),s,r,s+"-"+r+".png"})}};for j,a:=range []string{"joker-jester.png","joker-botanical.png"}{d=append(d,Card{fmt.Sprintf("%d:joker:%d",p,j),"","joker",a})}};return d}
func IDs()[]string{a:=[]string{};for _,c:=range Deck(){a=append(a,c.ID)};return a}
func uniform(n int)(int,error){v,e:=rand.Int(rand.Reader,big.NewInt(int64(n)));if e!=nil{return 0,e};return int(v.Int64()),nil}
func Shuffle()([]string,error){a:=IDs();for i:=len(a)-1;i>0;i--{j,e:=uniform(i+1);if e!=nil{return nil,e};a[i],a[j]=a[j],a[i]};return a,nil}
func rank(c string)string{return cards[c].Rank}
func wild(c string)bool{return rank(c)=="2"||rank(c)=="joker"}
func red(c string)bool{return rank(c)=="3"&&(cards[c].Suit=="diamonds"||cards[c].Suit=="hearts")}
func black(c string)bool{return rank(c)=="3"&&!red(c)}
func value(c string)int{switch rank(c){case "joker":return 50;case "a","2":return 20;case "8","9","10","j","q","k":return 10;default:return 5}}
func sum(a []string)int{n:=0;for _,c:=range a{n+=value(c)};return n}
func validDeck(d []string)bool{if len(d)!=108{return false};seen:=map[string]bool{};for _,c:=range d{if _,ok:=cards[c];!ok||seen[c]{return false};seen[c]=true};return true}
func has(a []string,s string)bool{for _,x:=range a{if x==s{return true}};return false}
func natural(r string)bool{return has(ranks,r)}
func last(a []string)string{if len(a)==0{return ""};return a[len(a)-1]}
func count(a []string,f func(string)bool)int{n:=0;for _,c:=range a{if f(c){n++}};return n}
func filter(a []string,f func(string)bool)[]string{b:=[]string{};for _,c:=range a{if f(c){b=append(b,c)}};return b}
func concat(a,b []string)[]string{return append(append([]string{},a...),b...)}
func less(a,b string)bool{return strings.Compare(a,b)<0}
