package social

import (
 "encoding/json"
 "hash/fnv"
 "math/rand"
 "time"
)

type euBot struct{level string}
func NewEuchreBotPolicies()ClassicBotPolicies{return ClassicBotPolicies{Easy:euBot{"easy"},Medium:euBot{"medium"},Hard:euBot{"hard"}}}
type euBotView struct{
 Seat,Turn,Dealer,Maker,Round,Revision int
 Phase,Trump,Upcard string
 Alone bool
 Hand []string
 HandCounts [4]int
 Trick []euPlay
 Completed [][]euPlay
 Tricks,Scores [2]int
}
func euBotValue(c,trump string)float64{
 n:=euStrength(c,trump,euEffective(c,trump))
 if n>=100{return 2+float64(n-100)*0.65}
 if euRank(c)=="A"{return 2.1}
 if euRank(c)=="K"{return 0.8}
 return float64(n)*0.1
}
func euBotQuality(hand []string,trump string)float64{
 score:=0.0;counts:=map[string]int{}
 for _,c:=range hand{score+=euBotValue(c,trump);counts[euEffective(c,trump)]++}
 if counts[trump]>=2{score+=0.6*float64(counts[trump]-1)}
 for _,s:=range euSuits{if s!=trump&&counts[s]==0{score+=0.4}}
 return score
}
func euBotCallHand(v euBotView,trump string)[]string{
 hand:=append([]string(nil),v.Hand...)
 if v.Phase=="bid-first"&&v.Seat==v.Dealer&&v.Upcard!=""{hand=append(hand,v.Upcard);best:=-1.0;var keep []string;for _,c:=range hand{h:=euRemove(hand,c);q:=euBotQuality(h,trump);if q>best{best=q;keep=h}};return keep}
 return hand
}
func euBotHash(raw []byte)int64{h:=fnv.New64a();h.Write(raw);return int64(h.Sum64())}
func euBotActive(v euBotView,seat int)bool{return !v.Alone||seat!=(v.Maker+2)%4}
func euBotNext(v euBotView,seat int)int{for {seat=(seat+1)%4;if euBotActive(v,seat){return seat}}}
func euBotLegal(hand []string,trick []euPlay,trump string)[]string{
 if len(trick)==0{return hand};led:=euEffective(trick[0].Card,trump);out:=[]string{};for _,c:=range hand{if euEffective(c,trump)==led{out=append(out,c)}};if len(out)>0{return out};return hand
}
func euBotTactical(v euBotView,card string,advanced bool)float64{
 cost:=euBotValue(card,v.Trump);if len(v.Trick)==0{
  if advanced&&v.Maker>=0&&v.Maker%2==v.Seat%2&&euEffective(card,v.Trump)==v.Trump{return cost+2}
  if euRank(card)=="A"||cost>=5{return cost+1};return -cost
 }
 leader:=euWinner(v.Trick,v.Trump);tr:=append(append([]euPlay(nil),v.Trick...),euPlay{v.Seat,card});wins:=euWinner(tr,v.Trump)==v.Seat
 if leader%2==v.Seat%2{
  // Do not overtake a partner in last position, but protect a vulnerable
  // trick when opponents have yet to act. Trump and high cards remain costly.
  remaining:=4-len(v.Trick)-1;if v.Alone{remaining--}
  if advanced&&wins&&remaining>0&&euEffective(card,v.Trump)==v.Trump{return 2-cost}
  return -cost
 }
 if wins{return 10-cost};return -cost
}
// Build hypothetical deals exclusively from seat-visible cards, played cards,
// remaining counts and effective-suit voids inferred from public trick history.
func euBotSample(v euBotView,r *rand.Rand,advanced bool)([4][]string,bool){
 var hands [4][]string;hands[v.Seat]=append([]string(nil),v.Hand...);seen:=map[string]bool{};for _,c:=range v.Hand{seen[c]=true}
 var void [4]map[string]bool;for i:=range void{void[i]=map[string]bool{}}
 history:=append(append([][]euPlay(nil),v.Completed...),v.Trick)
 for _,tr:=range history{if len(tr)==0{continue};led:=euEffective(tr[0].Card,v.Trump);for _,p:=range tr{seen[p.Card]=true;if advanced&&euEffective(p.Card,v.Trump)!=led{void[p.Seat][led]=true}}}
 unknown:=[]string{};for _,c:=range EuchreDeck(){if !seen[c]{unknown=append(unknown,c)}}
 for attempt:=0;attempt<8;attempt++{
  r.Shuffle(len(unknown),func(i,j int){unknown[i],unknown[j]=unknown[j],unknown[i]});pool:=append([]string(nil),unknown...);ok:=true
  for i:=0;i<4;i++{if i==v.Seat{continue};hands[i]=nil;if v.HandCounts[i]<0||v.HandCounts[i]>6{return hands,false}
   for j:=0;j<v.HandCounts[i];j++{pick:=-1;for k,c:=range pool{if !void[i][euEffective(c,v.Trump)]{pick=k;break}};if pick<0{ok=false;break};hands[i]=append(hands[i],pool[pick]);pool=append(pool[:pick],pool[pick+1:]...)}
   if !ok{break}
  };if ok{return hands,true}
 };return hands,false
}
func euBotRollout(v euBotView,hands [4][]string,card string,advanced bool)float64{
 tr:=append(append([]euPlay(nil),v.Trick...),euPlay{v.Seat,card});hands[v.Seat]=euRemove(hands[v.Seat],card);seat:=euBotNext(v,v.Seat);count:=4;if v.Alone{count=3};won:=0.0
 for step:=0;step<20;step++{
  if len(tr)==count{w:=euWinner(tr,v.Trump);if w%2==v.Seat%2{won++};tr=nil;seat=w}
  if len(hands[seat])==0{break}
  legal:=euBotLegal(hands[seat],tr,v.Trump);if len(legal)==0{break}
  x:=v;x.Seat=seat;x.Trick=tr;best:=legal[0];for _,c:=range legal[1:]{if euBotTactical(x,c,true)>euBotTactical(x,best,true){best=c}}
  hands[seat]=euRemove(hands[seat],best);tr=append(tr,euPlay{seat,best});seat=euBotNext(v,seat)
 };if !advanced{return won}
 // Keep the expected trick value on the same scale as the Medium policy.
 // Match points supplement rather than replace it: otherwise a threshold
 // discontinuity can reward sacrificing likely tricks on sampled deals.
 team:=v.Seat%2;total:=v.Tricks[team]+int(won);maker:=v.Maker%2;makerTricks:=total;if maker!=team{makerTricks=5-total};winner,points:=euPoints(maker,makerTricks,v.Alone)
 bonus:=float64(points)*0.25;if winner!=team{bonus=-bonus};return won+bonus
}
func(p euBot)ChooseMove(raw json.RawMessage,level string,legal []json.RawMessage,b *RuleBudget)(json.RawMessage,error){
 if p.level!=level||len(legal)==0||len(legal)>13{return nil,ErrInvalid}
 var v euBotView;if json.Unmarshal(raw,&v)!=nil||v.Seat<0||v.Seat>3||v.Turn!=v.Seat||len(v.Hand)>6{return nil,ErrInvalid}
 if e:=b.Charge(32*len(legal));e!=nil{return nil,e};rng:=rand.New(rand.NewSource(euBotHash(raw)));moves:=make([]euMove,len(legal))
 for i,x:=range legal{if !strictRuleJSON(x,&moves[i]){return nil,ErrInvalid}}
 best:=0;bestScore:=-1e9
 for i,m:=range moves{
  score:=0.0
  switch m.Type{
  case "pass":score=0
  case "next-hand":score=1
  case "call":
   hand:=euBotCallHand(v,m.Suit);q:=euBotQuality(hand,m.Suit)
   threshold:=8.0;if level=="easy"{threshold=9.0};if level=="hard"{threshold=8.0}
   if v.Phase=="bid-first"&&v.Dealer!=v.Seat{bonus:=euBotValue(v.Upcard,m.Suit)*0.25;if v.Dealer%2==v.Seat%2{q+=bonus}else{q-=bonus}}
   score=q-threshold
   if m.Alone{aloneThreshold:=15.0;if level=="hard"{aloneThreshold=15.0};score+=q-aloneThreshold}
   if level=="easy"{score+=rng.Float64()*4-2}
  case "discard":
   if level=="easy"{score=-euBotValue(m.Card,v.Trump)+rng.Float64()}else{score=euBotQuality(euRemove(v.Hand,m.Card),v.Trump)}
  case "play":
   score=euBotTactical(v,m.Card,level!="easy")
   if level=="easy"{score=0.25*score+rng.Float64()*5}
   if level!="easy"{
    // Medium counts public cards; hard additionally models voids and
    // performs bounded rollouts of complete hypothetical remaining hands.
    remainingHigher:=0;seen:=map[string]bool{};for _,c:=range v.Hand{seen[c]=true};for _,tr:=range append(append([][]euPlay(nil),v.Completed...),v.Trick){for _,p:=range tr{seen[p.Card]=true}}
    for _,c:=range EuchreDeck(){if !seen[c]&&euEffective(c,v.Trump)==euEffective(m.Card,v.Trump)&&euStrength(c,v.Trump,euEffective(m.Card,v.Trump))>euStrength(m.Card,v.Trump,euEffective(m.Card,v.Trump)){remainingHigher++}}
    if len(v.Trick)==0&&remainingHigher==0{score+=4}
    samples:=2;if level=="hard"{samples=12};sum:=0.0;n:=0
    // Common random numbers make action comparisons reproducible.
    sampleRNG:=rand.New(rand.NewSource(euBotHash(raw)))
    for k:=0;k<samples;k++{charge:=800;if level=="hard"{charge=1000};if e:=b.Charge(charge);e!=nil{return nil,e};h,ok:=euBotSample(v,sampleRNG,level=="hard");if ok{sum+=euBotRollout(v,h,m.Card,level=="hard");n++}}
    if n>0{
     if level=="hard"{
      // Immediate tactical value is a prior, not the dominant objective.
      // The common-deal estimate evaluates all remaining tricks.
      score=0.35*score+8*sum/float64(n)
     }else{score+=3*sum/float64(n)}
    }
   }
  default:return nil,ErrInvalid
  }
  if score>bestScore{bestScore=score;best=i}
 };return legal[best],nil
}
// Delay is based on the last authoritative transition, not a client clock.
// Only readiness is checked; no worker sleeps while holding a transaction.
func EuchreBotDelay(raw json.RawMessage)(time.Duration,error){
 var f RuleFrame;if !strictRuleJSON(raw,&f){return 0,ErrInvalid};s,e:=euDecode(f);if e!=nil{return 0,e}
 if s.Phase=="hand-over"||s.Phase=="finished"{return 3*time.Second,nil}
 if len(s.Journal)>0{last:=s.Journal[len(s.Journal)-1];if last.Type=="call"||last.Type=="play"&&len(s.Trick)==0{return 2*time.Second,nil}}
 return 1500*time.Millisecond,nil
}
// Local controller uses the identical authoritative adapter and seat-only
// policies. Callers schedule readiness via their event loop, never a sleep.
type EuchreLocal struct{adapter *RulesAdapter;state json.RawMessage;levels [4]string;updated time.Time}
func NewEuchreLocal(seed [32]byte,levels [4]string,now time.Time)(*EuchreLocal,error){
 a,e:=NewEuchreRulesAdapter();if e!=nil{return nil,e};for _,l:=range levels{if l!="human"&&l!="easy"&&l!="medium"&&l!="hard"{return nil,ErrInvalid}}
 state,e:=a.initial(seed,4);if e!=nil{return nil,e};return &EuchreLocal{a,state,levels,now},nil
}
func(l *EuchreLocal)View(seat int)(json.RawMessage,error){return l.adapter.View(l.state,seat)}
func(l *EuchreLocal)Human(seat int,move json.RawMessage,now time.Time)error{
 if seat<0||seat>3||l.levels[seat]!="human"{return ErrForbidden};next,_,_,_,e:=l.adapter.Apply(l.state,seat,move);if e==nil{l.state=next;l.updated=now};return e
}
func(l *EuchreLocal)BotReadyAt()(time.Time,bool,error){
 f,e:=l.adapter.decode(l.state);if e!=nil{return time.Time{},false,e};if f.Terminal||l.levels[f.Turn]=="human"{return time.Time{},false,nil};d,e:=EuchreBotDelay(l.state);return l.updated.Add(d),true,e
}
func(l *EuchreLocal)Bot(now time.Time)(bool,error){
 due,ok,e:=l.BotReadyAt();if e!=nil||!ok||now.Before(due){return false,e}
 f,e:=l.adapter.decode(l.state);if e!=nil{return false,e};level:=l.levels[f.Turn];policy,e:=NewEuchreBotPolicies().policy(level);if e!=nil{return false,e};limit,duration,e:=botLimits(level);if e!=nil{return false,e}
 move,e:=l.adapter.ChooseMoveBounded(l.state,f.Turn,level,policy,limit,time.Now().Add(duration));if e!=nil{return false,e}
 next,_,_,_,e:=l.adapter.Apply(l.state,f.Turn,move);if e!=nil{return false,e};l.state=next;l.updated=now;return true,nil
}
