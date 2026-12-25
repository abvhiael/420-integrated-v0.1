package social

import (
 "crypto/sha256"
 "encoding/json"
 "math"
 "sort"
 "strconv"
 "strings"
 fh "github.com/420integrated/420-integrated/packages/fivehundred"
)
type fhBot struct{level string}
func NewFiveHundredBotPolicies()ClassicBotPolicies{return ClassicBotPolicies{Easy:fhBot{"easy"},Medium:fhBot{"medium"},Hard:fhBot{"hard"}}}
type fhBotView struct{
 Turn int;Version int;Phase string;Contract string;Bidder int;Trump string;Inactive int;Lead string
 Hand []string;Scores [2]int;Trick []fh.Play;History []fh.Trick;LegalBids []string;LegalCards []fh.Choice
}
func fhPower(c,t string)int{
 if c=="joker-black"{return 32};if c=="joker-red"{return 31}
 s,r,_:=strings.Cut(c,"-");if t!="no-trump"&&r=="jack"&&fh.EffectiveSuit(c,t)==t{if s==t{return 30};return 29}
 for i,x:=range []string{"ace","king","queen","jack","10","9","8","7","6","5","4"}{if r==x{return 12-i}};return 0
}
func fhStrain(c string)string{_,s,_:=strings.Cut(c,"-");return s}
func fhEstimate(h []string,t string)float64{
 n:=2.25;trumps:=0;lengths:=map[string]int{};for _,c:=range h{p:=fhPower(c,t);s:=fh.EffectiveSuit(c,t);lengths[s]++
 switch{case p>=31:n+=.97;case t!="no-trump"&&s==t:trumps++;if p>=29{n+=.92}else if p>=11{n+=.78}else if p>=9{n+=.59}else{n+=.35}
 case p==12:n+=.78;case p==11:n+=.38;case p==10:n+=.17;default:n+=.025}}
 if t!="no-trump"{n+=math.Max(0,float64(trumps-3))*.34;for _,s:=range []string{"spades","clubs","diamonds","hearts"}{if s!=t&&lengths[s]==0&&trumps>=3{n+=.33}}}else{for _,x:=range lengths{n+=math.Max(0,float64(x-3))*.13}};return math.Min(10,n)
}
func (p fhBot)ChooseMove(raw json.RawMessage,d string,legal []json.RawMessage,b *RuleBudget)(json.RawMessage,error){
 if p.level!=d||len(legal)==0{return nil,ErrInvalid};if e:=b.Charge(64+len(legal)*2);e!=nil{return nil,e}
 var fields map[string]json.RawMessage;if json.Unmarshal(raw,&fields)!=nil{return nil,ErrInvalid}
 for _,k:=range []string{"hands","kitty","discards","seed"}{if _,ok:=fields[k];ok{return nil,ErrInvalid}}
 var v fhBotView;if json.Unmarshal(raw,&v)!=nil||v.Turn<0||v.Turn>3{return nil,ErrInvalid}
 c:=fh.Command{Version:v.Version,Seat:v.Turn}
 hash:=sha256.Sum256(raw);easy:=d=="easy";hard:=d=="hard";ally:=(v.Turn+2)%4
 switch v.Phase{
 case "bidding":
  c.Kind="bid";c.Contract="pass";best:=-1.0
  threshold:=.25;if easy{threshold=.65};if hard{threshold=.05}
  for _,bid:=range v.LegalBids{if bid=="pass"{continue};points,e:=fh.ContractPoints(bid);if e!=nil{return nil,e}
   if v.Bidder==ally&&v.Contract!=""{old,_:=fh.ContractPoints(v.Contract);if old>=1000-v.Scores[v.Turn%2]{continue}}
   utility:=-1.0
   if bid=="nullo"{risk:=0.0;for _,x:=range v.Hand{power:=fhPower(x,"no-trump");if power>=31{risk+=4}else{risk+=math.Pow(math.Max(0,float64(power-4)),1.35)*.085}};if risk<2.0&&v.Bidder!=ally{utility=float64(points)*(1-risk*.11)}}
   if bid!="nullo"{n,_:=strconv.Atoi(strings.Split(bid,"-")[0]);e:=fhEstimate(v.Hand,fhStrain(bid));if e>=float64(n)+threshold&&(v.Bidder!=ally||e>=float64(n)+1){prob:=math.Min(.96,.59+(e-float64(n))*.18);utility=float64(points)*(2*prob-1);if hard&&points>=1000-v.Scores[v.Turn%2]{utility+=65*prob}}}
   if easy&&utility>0{utility+=float64(hash[len(bid)%32]%15)}
   if utility>best&&utility>0{best=utility;c.Contract=bid}
  }
 case "kitty-discard","nullo-discard","nullo-exchange":
  h:=append([]string(nil),v.Hand...);count:=map[string]int{};for _,x:=range h{count[fh.EffectiveSuit(x,v.Trump)]++}
  rate:=func(x string)int{power:=fhPower(x,v.Trump);s:=fh.EffectiveSuit(x,v.Trump)
   if v.Contract=="nullo"{if v.Phase=="nullo-exchange"{return power};return -power}
   if power>=31{return 100+power};if v.Trump!="no-trump"&&s==v.Trump{return 45+power};if power==12{return 22};if hard&&v.Trump!="no-trump"&&count[s]==1&&power<11{return power-8};return power}
  sort.SliceStable(h,func(i,j int)bool{a,b:=rate(h[i]),rate(h[j]);if a!=b{return a<b};return h[i]<h[j]})
  if v.Phase=="nullo-exchange"{if len(h)==0{return nil,ErrInvalid};c.Kind="exchange";c.Card=h[0]}else{n:=1;if v.Phase=="kitty-discard"{n=6};if len(h)<n{return nil,ErrInvalid};c.Kind="discard";c.Cards=h[:n]}
 case "playing":
  c.Kind="play";if len(v.LegalCards)==0{return nil,ErrInvalid};best:=-100000
  seen:=map[string]bool{};voids:=map[int]map[string]bool{};for _,x:=range v.Hand{seen[x]=true};for _,tr:=range v.History{for _,x:=range tr.Plays{seen[x.Card]=true;if fh.EffectiveSuit(x.Card,v.Trump)!=tr.Lead{if voids[x.Seat]==nil{voids[x.Seat]=map[string]bool{}};voids[x.Seat][tr.Lead]=true}}};for _,x:=range v.Trick{seen[x.Card]=true}
  current:=-1;if len(v.Trick)>0{current=fh.TrickWinner(v.Trick,v.Trump,v.Lead)}
  for i,x:=range v.LegalCards{power:=fhPower(x.Card,v.Trump);s:=fh.EffectiveSuit(x.Card,v.Trump);lead:=v.Lead;if lead==""{lead=s;if x.Nominate!=""{lead=x.Nominate}}
   ps:=append(append([]fh.Play{},v.Trick...),fh.Play{Seat:v.Turn,Card:x.Card,Nominate:x.Nominate});wins:=fh.TrickWinner(ps,v.Trump,lead)==v.Turn;score:=power
   if v.Contract=="nullo"{if v.Turn==v.Bidder{score=-power;if len(v.Trick)>0{if wins{score=-100-power}else{score=100+power}}}else{score=-power;if current==v.Bidder&&wins{score-=100};if current==v.Bidder&&!wins{score+=100}}}else if len(v.Trick)>0{score=-power;if current==ally{if !wins{score+=30}}else if wins{score+=60}}else{if v.Trump!="no-trump"&&s==v.Trump{if v.Turn%2==v.Bidder%2{score+=7}else{score-=4}};if power>=31&&len(v.History)<3{score-=15}
    if hard{higher:=0;for _,y:=range fh.CanonicalDeck(){if !seen[y]&&fh.EffectiveSuit(y,v.Trump)==lead&&fhPower(y,v.Trump)>power{higher++}};if higher==0{score+=20}else{score-=higher*2};if s!=v.Trump{for seat,z:=range voids{if seat%2!=v.Turn%2&&z[lead]{score-=8}}}}
   };if easy{score+=int(hash[i%32]%20)};if score>best{best=score;c.Card=x.Card;c.Nominate=x.Nominate}
  }
 case "hand-complete":c.Kind="advance"
 default:return nil,ErrInvalid
 };return json.Marshal(c)
}
