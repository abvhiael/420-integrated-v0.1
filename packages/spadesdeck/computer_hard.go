// Bounded information-set simulations for online Hard difficulty.
// All hypothetical hands are constructed solely from the acting seat projection.
package spadesdeck
import("encoding/json";"hash/fnv";"math/rand";"sort")
type aiInfo struct{seat,first int;hand []string;counts []int;bids []*int;tricks []Trick;current []CardPlay;taken []int;broken bool;scores []int64;bags []int}
func aiWorlds(x aiInfo)[][][]string{
 seen:=map[string]bool{};for _,c:=range x.hand{seen[c]=true};void:=make([]map[string]bool,4);for i:=range void{void[i]=map[string]bool{}}
 lists:=[][]CardPlay{};for _,t:=range x.tricks{lists=append(lists,t.Plays)};lists=append(lists,x.current)
 for _,ps:=range lists{if len(ps)==0{continue};led:=cardSuit(ps[0].Card);for _,p:=range ps{seen[p.Card]=true;if cardSuit(p.Card)!=led{void[p.Seat][led]=true}}}
 unknown:=[]string{};for _,c:=range inventory{if !seen[c]{unknown=append(unknown,c)}}
 slots:=[]int{};for i,n:=range x.counts{if i!=x.seat{for j:=0;j<n;j++{slots=append(slots,i)}}};if len(slots)!=len(unknown){return nil}
 // Hash only explicit public/own-card inputs; no match seed or private state.
 raw,_:=json.Marshal(struct{Seat,First int;Hand []string;Counts []int;Bids []*int;Tricks []Trick;Current []CardPlay;Taken []int;Broken bool;Scores []int64;Bags []int}{x.seat,x.first,x.hand,x.counts,x.bids,x.tricks,x.current,x.taken,x.broken,x.scores,x.bags});h:=fnv.New64a();_,_=h.Write(raw);r:=rand.New(rand.NewSource(int64(h.Sum64())))
 worlds:=[][][]string{}
 for k:=0;k<6;k++{
  cards:=append([]string{},unknown...);r.Shuffle(len(cards),func(i,j int){cards[i],cards[j]=cards[j],cards[i]})
  options:=map[string][]int{}
  for _,c:=range cards{
   type ranked struct{slot int;priority float64};opts:=[]ranked{}
   for j,seat:=range slots{if void[seat][cardSuit(c)]{continue};bias:=0.0;if x.bids[seat]!=nil{bias=float64(*x.bids[seat]-3)*float64(cardRank(c)-6)/12*.14};opts=append(opts,ranked{j,r.Float64()+bias})}
   sort.SliceStable(opts,func(i,j int)bool{return opts[i].priority>opts[j].priority});for _,o:=range opts{options[c]=append(options[c],o.slot)}
  }
  sort.SliceStable(cards,func(i,j int)bool{return len(options[cards[i]])<len(options[cards[j]])})
  assigned:=make([]string,len(slots));var place func(string,map[int]bool)bool
  place=func(c string,visited map[int]bool)bool{for _,i:=range options[c]{if visited[i]{continue};visited[i]=true;if assigned[i]==""||place(assigned[i],visited){assigned[i]=c;return true}};return false}
  ok:=true;for _,c:=range cards{if !place(c,map[int]bool{}){ok=false;break}};if !ok{continue}
  hands:=make([][]string,4);for i:=range hands{hands[i]=[]string{}};hands[x.seat]=append([]string{},x.hand...);for i,c:=range assigned{hands[slots[i]]=append(hands[slots[i]],c)};worlds=append(worlds,hands)
 };return worlds
}
func aiBidEstimate(hand []string)int{n:=int(strength(hand)*.87+.15);if n<1{return 1};if n>13{return 13};return n}
func aiRollout(x aiInfo,world [][]string,bids []int,first string,bidding bool)([]int,bool){
 hands:=make([][]string,4);for i:=range hands{hands[i]=append([]string{},world[i]...)}
 t:=append([]int{},x.taken...);cur:=append([]CardPlay{},x.current...);turn:=x.seat;if bidding{turn=x.first};broken:=x.broken
 for step:=0;step<52;step++{
  count:=0;for _,h:=range hands{count+=len(h)};if count==0{return t,len(cur)==0}
  var led *string;best:=CardPlay{Seat:-1};if len(cur)>0{s:=cardSuit(cur[0].Card);led=&s;best=cur[0];for _,p:=range cur{if computerWeight(p.Card,s)>computerWeight(best.Card,s){best=p}}}
  legal,e:=LegalCards(hands[turn],led,broken);if e!=nil||len(legal)==0{return nil,false}
  sort.SliceStable(legal,func(i,j int)bool{return cardRank(legal[i])<cardRank(legal[j])})
  mine:=turn%2;partner:=(turn+2)%4;need,oppNeed,remaining:=0,0,13
  for i,b:=range bids{remaining-=t[i];if b>0{if i%2==mine{need+=b-t[i]}else{oppNeed+=b-t[i]}}};set:=oppNeed>0&&oppNeed>=remaining-2
  wins:=func(c string)bool{return best.Seat<0||computerWeight(c,*led)>computerWeight(best.Card,*led)}
  c:=legal[0]
  if step==0&&!bidding{found:=false;for _,a:=range legal{if a==first{found=true;c=a;break}};if !found{return nil,false}
  }else if bids[turn]==0&&t[turn]==0{if best.Seat>=0{for _,a:=range legal{if !wins(a){c=a}}}
  }else if best.Seat==partner&&bids[partner]==0&&t[partner]==0||best.Seat>=0&&best.Seat%2!=mine&&(need>0||set){for _,a:=range legal{if wins(a){c=a;break}}
  }else if best.Seat<0{if need>0||set{c=legal[len(legal)-1]}}else if need<=0{for _,a:=range legal{if !wins(a){c=a}}}
  for i,a:=range hands[turn]{if a==c{hands[turn]=append(hands[turn][:i],hands[turn][i+1:]...);break}}
  cur=append(cur,CardPlay{turn,c});if cardSuit(c)=="spades"{broken=true};if len(cur)==4{cards:=[]string{};for _,p:=range cur{cards=append(cards,p.Card)};winner,e:=TrickWinner(cards);if e!=nil{return nil,false};turn=cur[winner].Seat;t[turn]++;cur=[]CardPlay{}}else{turn=(turn+1)%4}
 }
 count:=0;for _,h:=range hands{count+=len(h)};return t,count==0&&len(cur)==0
}
func aiUtility(x aiInfo,bids,taken []int)float64{
 m:=x.seat%2;o:=1-m;d:=make([]PartnershipScore,2);scores:=make([]int64,2)
 for i:=0;i<2;i++{s,e:=ScorePartnership([]int{bids[i],bids[i+2]},[]int{taken[i],taken[i+2]},x.bags[i]);if e!=nil{return -1e6};d[i]=s;scores[i]=x.scores[i]+int64(s.Delta)}
 u:=float64(d[m].Delta)-.85*float64(d[o].Delta)-2.5*float64(d[m].NewBags-d[o].NewBags)
 w,_:=MatchWinner(scores);if w!=nil{if *w==m{u+=350}else{u-=350}};return u
}
func aiBids(x aiInfo,world [][]string)[]int{b:=make([]int,4);for i,p:=range x.bids{if p!=nil{b[i]=*p}else{b[i]=aiBidEstimate(world[i])}};return b}
func hardBid(v MatchView,p BiddingView,seat,fallback int)int{
 x:=aiInfo{seat,p.FirstSeat,p.Hand,p.HandCounts,p.Bids,nil,nil,[]int{0,0,0,0},false,v.Scores,v.Bags};worlds:=aiWorlds(x);if len(worlds)==0{return fallback}
 candidates:=[]int{0,1,fallback-1,fallback,fallback+1,fallback+2};seen:=map[int]bool{};best:=fallback;bestValue:=-1e9
 for _,c:=range candidates{if c<0||c>13||seen[c]{continue};seen[c]=true;total,worst:=0.0,1e9;valid:=true;for _,w:=range worlds{b:=aiBids(x,w);b[seat]=c;t,ok:=aiRollout(x,w,b,"",true);if !ok{valid=false;break};u:=aiUtility(x,b,t);total+=u;if u<worst{worst=u}};value:=total+.2*float64(len(worlds))*worst;if c==fallback{value+=.001};if valid&&value>bestValue{best,bestValue=c,value}}
 return best
}
func hardPlay(v MatchView,p TrickView,seat int,fallback string)string{
 if len(p.LegalPlays)<=1{return fallback};x:=aiInfo{seat,p.FirstSeat,p.Hand,p.HandCounts,p.Bids,p.Tricks,p.Current,p.Taken,p.Broken,v.Scores,v.Bags};worlds:=aiWorlds(x);if len(worlds)==0{return fallback};best:=fallback;bestValue:=-1e9
 for _,c:=range p.LegalPlays{total,worst:=0.0,1e9;valid:=true;for _,w:=range worlds{b:=aiBids(x,w);t,ok:=aiRollout(x,w,b,c,false);if !ok{valid=false;break};u:=aiUtility(x,b,t);total+=u;if u<worst{worst=u}};value:=total+.2*float64(len(worlds))*worst;if c==fallback{value+=.001};if valid&&value>bestValue{best,bestValue=c,value}}
 return best
}
