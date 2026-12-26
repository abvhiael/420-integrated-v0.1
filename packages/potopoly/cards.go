package potopoly

import (
 _ "embed"
 "encoding/json"
 "errors"
)

//go:embed cards.json
var rawCards []byte
type Card struct {
 ID int `json:"id"`
 Number int `json:"number"`
 Deck string `json:"deck"`
 Title string `json:"title"`
 Effect string `json:"effect"`
 Amount int `json:"amount"`
 Complex int `json:"complex"`
 Asset string `json:"asset"`
 Blob string `json:"blob"`
}
type Payment struct {
 From int `json:"from"`
 To int `json:"to"`
 Amount int `json:"amount"`
}
var cards []Card
func init(){if err:=json.Unmarshal(rawCards,&cards);err!=nil||len(cards)!=64{panic("invalid card authority")}}
func Cards()[]Card{return append([]Card{},cards...)}
func releaseSlot(id int)int{if id==5{return 0};if id==22{return 1};return -1}
func shuffleDecks(seed uint32)[2][]int{
 x:=seed;decks:=[2][]int{make([]int,32),make([]int,32)}
 for d:=range decks{for i:=range decks[d]{decks[d][i]=d*32+i+1};for i:=31;i>0;i--{x^=x<<13;x^=x>>17;x^=x<<5;j:=int(x%uint32(i+1));decks[d][i],decks[d][j]=decks[d][j],decks[d][i]}}
 return decks
}
func resolvePayments(s *State){
 s.Phase="end";for len(s.Payments)>0{p:=s.Payments[0];s.Payments=s.Payments[1:];if !seat(s,p.From)||p.To>=0&&!seat(s,p.To){continue}
 if s.Players[p.From].Cash>=p.Amount{cash(s,p.From,p.Amount);credit(s,p.To,p.Amount)}else{s.Debt=Debt{Amount:p.Amount,From:p.From,To:p.To,Resume:"cards",Move:0};s.Phase="debt";return}}
}
func drawCard(s *State){
 d:=1;if s.Deck=="good-karma"{d=0};must((s.Deck=="good-karma"||s.Deck=="high-risk")&&len(s.Decks[d])>0,"DECK")
 id:=s.Decks[d][0];s.Decks[d]=s.Decks[d][1:];card:=cards[id-1];i:=s.Turn;p:=&s.Players[i];must(card.Deck==s.Deck,"DECK")
 s.Draws[d]++;s.LastCard=id;s.Deck="";s.Phase="end"
 if card.Effect=="release"{slot:=releaseSlot(id);must(s.ReleaseOwners[slot]==-1,"DECK");s.ReleaseOwners[slot]=i;return};s.Decks[d]=append(s.Decks[d],id)
 n,grow,complex:=0,0,0;for _,b:=range rules.Board{if owns(s,i,b.Index){if b.Kind=="property"{n++};level:=s.Assets[b.Index].Level;if level==4{complex++}else{grow+=level}}}
 amount:=card.Amount;development:=grow*amount+complex*card.Complex
 payment:=func(from,to,n int){if n>0{s.Payments=append(s.Payments,Payment{From:from,To:to,Amount:n})}}
 moveTo:=func(k int){steps:=(k-p.Position+len(rules.Board))%len(rules.Board);if steps==0{steps=len(rules.Board)};advance(s,steps)}
 switch card.Effect{
 case "collect":p.Cash+=amount
 case "collect-property":p.Cash+=n*amount
 case "collect-development":p.Cash+=development
 case "pay":payment(i,Pot,amount);resolvePayments(s)
 case "pay-property":payment(i,Pot,n*amount);resolvePayments(s)
 case "pay-development":payment(i,Pot,development);resolvePayments(s)
 case "collect-each","pay-each":
  for step:=1;step<len(s.Players);step++{j:=(i+step)%len(s.Players);if seat(s,j){if card.Effect=="collect-each"{payment(j,i,amount)}else{payment(i,j,amount)}}};resolvePayments(s)
 case "forward":advance(s,amount)
 case "backward":p.Position=(p.Position-amount+len(rules.Board))%len(rules.Board);land(s)
 case "advance-to":moveTo(amount)
 case "next-network":for k:=1;k<=len(rules.Board);k++{if rules.Board[(p.Position+k)%len(rules.Board)].Kind=="network"{advance(s,k);break}}
 case "harvest":p.Position=rules.Harvest;p.Cash+=rules.HarvestBonus;land(s)
 case "lock":lock(s)
 case "skip":p.Skip++
 case "extra-turn":s.CardExtra++
 default:panic(rejected("CARD_EFFECT"))
 }
}
// Card invariants are checked on every accepted command and during authenticated
// authoritative recovery. No caller-selected card or shuffle is a game action.
func validateCardState(s State)error{
 invalid:=errors.New("CARD_STATE");if s.Version!=rules.Version||s.Payments==nil||len(s.Payments)>5||!seat(&s,s.Turn){return invalid}
 seen:=[65]bool{};count:=0
 for d,deck:=range s.Decks{if deck==nil{return invalid};for _,id:=range deck{if !between(id,d*32+1,d*32+32)||seen[id]{return invalid};seen[id]=true;count++}}
 for _,id:=range []int{5,22}{owner:=s.ReleaseOwners[releaseSlot(id)];if owner!=-1&&!seat(&s,owner){return invalid};if owner>=0{if seen[id]{return invalid};seen[id]=true;count++}}
 if count!=64||!between(s.LastCard,0,64)||!between(s.CardExtra,0,1000000)||s.Draws[0]<0||s.Draws[1]<0{return invalid}
 for _,p:=range s.Players{if !between(p.Skip,0,1000000)||p.Bankrupt&&p.Skip!=0{return invalid}}
 if s.Phase=="card"{pos:=s.Players[s.Turn].Position;if !between(pos,0,len(rules.Board)-1)||(s.Deck!="good-karma"&&s.Deck!="high-risk")||rules.Board[pos].Kind!=s.Deck{return invalid}}else if s.Deck!=""{return invalid}
 obligation:=func(p Payment)bool{return seat(&s,p.From)&&(p.To==Bank||p.To==Pot||seat(&s,p.To))&&p.From!=p.To&&between(p.Amount,1,1000000)}
 if s.Phase=="debt"{d:=s.Debt;if !obligation(Payment{From:d.From,To:d.To,Amount:d.Amount})||(d.Resume!="end"&&d.Resume!="cards")||!between(d.Move,0,12)||d.Resume=="cards"&&d.Move!=0||d.Resume=="end"&&d.From!=s.Turn{return invalid}}else if s.Debt.Amount!=0||s.Debt.From!=-1{return invalid}
 if len(s.Payments)>0&&(s.Phase!="debt"||s.Debt.Resume!="cards"){return invalid};for _,p:=range s.Payments{if !obligation(p){return invalid}}
 if s.Phase=="debt"&&s.Debt.Resume=="cards"{
  if !between(s.LastCard,1,64){return invalid};c:=cards[s.LastCard-1];q:=append([]Payment{{From:s.Debt.From,To:s.Debt.To,Amount:s.Debt.Amount}},s.Payments...)
  if c.Effect=="collect-each"||c.Effect=="pay-each"{collect:=c.Effect=="collect-each";prev:=0;for _,p:=range q{other:=p.To;if collect{other=p.From};distance:=(other-s.Turn+len(s.Players))%len(s.Players);if collect&&p.To!=s.Turn||!collect&&p.From!=s.Turn||!seat(&s,other)||distance<=prev||p.Amount!=c.Amount{return invalid};prev=distance}} else if (c.Effect!="pay"&&c.Effect!="pay-development"&&c.Effect!="pay-property")||len(q)!=1||s.Debt.From!=s.Turn||s.Debt.To!=Pot||c.Effect=="pay"&&s.Debt.Amount!=c.Amount{return invalid}
 }
 return nil
}
// Restore validates a serialized authoritative state. Authentication and storage
// integrity remain the caller's responsibility; old PT-03 snapshots are rejected.
func Restore(raw []byte)(State,error){var s State;if e:=json.Unmarshal(raw,&s);e!=nil{return State{},e};if e:=Validate(s);e!=nil{return State{},e};return s,nil}
