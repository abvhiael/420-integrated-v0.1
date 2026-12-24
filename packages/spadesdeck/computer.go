package spadesdeck

import (
 "errors"
 "math"
 "sort"
)

// ComputerCommand is a seat-local choice, not a privileged game transition.
type ComputerCommand struct{Bid *int;Card string}
func strength(hand []string)float64{
 score:=0.0
 for _,s:=range suits{
  n:=0;for _,c:=range hand{if cardSuit(c)==s{n++}}
  if s!="spades"&&n==0{score+=.42}
  for _,c:=range hand{if cardSuit(c)!=s{continue};r:=cardRank(c);if s=="spades"{if r>=10{score+=1}else if r>=7{score+=.72}else{score+=.42}}else{switch r{case 12:score+=1;case 11:score+=.68;case 10:if n>=3{score+=.38}else{score+=.2};case 9:score+=.13}}}
 };return score
}
func computerWeight(c,led string)int{r:=cardRank(c);if cardSuit(c)=="spades"{return 200+r};if cardSuit(c)==led{return 100+r};return r}
func ChooseComputer(v MatchView,seat int,level string)(ComputerCommand,error){
 var out ComputerCommand
 if !validSeat(seat)||(level!="easy"&&level!="medium"&&level!="hard")||!scoreInts(v.Bags,2,0,9)||len(v.Scores)!=2{return out,errors.New("invalid computer input")}
 if _,e:=MatchWinner(v.Scores);e!=nil{return out,errors.New("invalid computer scores")}
 switch p:=v.Active.(type){
 case BiddingView:
  if !sp9BiddingInput(p,seat){return out,errors.New("invalid bidding turn")}
  estimate:=strength(p.Hand);bid:=int(math.Floor(estimate*.87+.15));risk:=0.0
  for _,c:=range p.Hand{r:=cardRank(c);if cardSuit(c)=="spades"{if r>=10{risk+=2.5}else if r>=7{risk+=1.1}else{risk+=.3}}else{switch r{case 12:risk+=3;case 11:risk+=1.5;case 10:risk+=.7}}}
  if level=="easy"{estimate=0;for _,c:=range p.Hand{r:=cardRank(c);if r==12{estimate++}else if r==11{estimate+=.65}else if cardSuit(c)=="spades"{estimate+=.48}};bid=int(math.Round(estimate))}
  if level=="hard"&&v.Scores[1-seat%2]-v.Scores[seat%2]>120{bid=int(math.Floor(estimate*.9+.25))}
  if bid<1{bid=1};if bid>13{bid=13}
  if level!="easy"&&risk<1.35&&estimate<1.9{bid=0}
  if level=="hard"{bid=hardBid(v,p,seat,bid)};out.Bid=&bid;return out,nil
 case TrickView:
  if !sp9TrickInput(p,seat){return out,errors.New("invalid play turn")}
  legal:=append([]string{},p.LegalPlays...);sort.SliceStable(legal,func(i,j int)bool{return cardRank(legal[i])<cardRank(legal[j])})
  mine:=seat%2;partner:=(seat+2)%4;need,opNeed,remaining:=0,0,13
  for i,b:=range p.Bids{if b==nil{return out,errors.New("missing bid")};remaining-=p.Taken[i];if *b>0{if i%2==mine{need+=*b-p.Taken[i]}else{opNeed+=*b-p.Taken[i]}}}
  if need<0{need=0};if opNeed<0{opNeed=0}
  ownNil:=*p.Bids[seat]==0&&p.Taken[seat]==0;partnerNil:=*p.Bids[partner]==0&&p.Taken[partner]==0
  seen:=map[string]bool{};voids:=map[int]map[string]bool{};for i:=0;i<4;i++{voids[i]=map[string]bool{}}
  for _,c:=range p.Hand{seen[c]=true};hist:=[][]CardPlay{};for _,t:=range p.Tricks{hist=append(hist,t.Plays)};hist=append(hist,p.Current)
  for _,ps:=range hist{if len(ps)==0{continue};led:=cardSuit(ps[0].Card);for _,a:=range ps{seen[a.Card]=true;if cardSuit(a.Card)!=led{voids[a.Seat][led]=true}}}
  led:="";best:=CardPlay{Seat:-1};if len(p.Current)>0{led=cardSuit(p.Current[0].Card);best=p.Current[0];for _,a:=range p.Current{if computerWeight(a.Card,led)>computerWeight(best.Card,led){best=a}}}
  chosen:=legal[0];bestVal:=-1e9
  for _,c:=range legal{
   r:=cardRank(c);s:=cardSuit(c);win:=best.Seat<0||computerWeight(c,led)>computerWeight(best.Card,led);value:=-float64(r)*.25
   top:=true;higher:=0;for _,other:=range inventory{if !seen[other]&&cardSuit(other)==s&&cardRank(other)>r{top=false;higher++}}
   if level=="easy"{if ownNil{if !win{value=float64(r)}else{value=-20-float64(r)}}else if best.Seat<0{value=float64(r)}else if best.Seat%2!=mine&&win{value=20-float64(r)}}
   if level!="easy"{
    if ownNil{if best.Seat>=0&&!win{value=20+float64(r)}else{value=-30-float64(r);if top{value-=7}}}else if best.Seat<0{
     if need>0||opNeed>=remaining-need-2&&opNeed>0{value+=float64(r)*.7;if top{value+=15};if s=="spades"&&top{value+=3}}else{value-=float64(r);if top{value-=4}}
     if partnerNil{value+=float64(r)*.6}
    }else if win{
     if need>0{value+=22}else if opNeed>0&&opNeed>=remaining-need-2{value+=12}else if v.Bags[mine]>=7{value-=15}else{value-=3}
     if best.Seat==partner{if partnerNil{value+=36}else{value-=21}}
     if best.Seat%2!=mine&&*p.Bids[best.Seat]==0&&p.Taken[best.Seat]==0&&need==0{value-=18}
    }else{if best.Seat==partner&&partnerNil{value-=30};if need==0&&s!=led&&s!="spades"{value+=float64(r)*.55}}
   }
   // Hard adds outstanding-card and observed-shortage risk, using no hidden hands.
   if level=="hard"&&!ownNil{
    if win&&need>0{value-=float64(higher)*.75;for i:=1;i<=3-len(p.Current);i++{other:=(seat+i)%4;if other%2!=mine&&s!="spades"&&voids[other][s]&&!voids[other]["spades"]{value-=3}}}
    if need==0&&v.Scores[mine]>=450&&v.Bags[mine]>=8&&win{value-=5}
   }
   if value>bestVal{bestVal=value;chosen=c}
  }
  if level=="hard"{chosen=hardPlay(v,p,seat,chosen)};out.Card=chosen;return out,nil
 default:return out,errors.New("computer cannot act in this phase")
 }
}
