// Package potopoly implements PT-03's deterministic rules independently of the browser.
// Apply takes authoritative state and caller-supplied trusted dice, not a client snapshot.
package potopoly

import (
 "encoding/json"
 "errors"
 _ "embed"
 "fmt"
)

//go:embed rules.json
var rawRules []byte

type Space struct {
 Index int `json:"index"`
 X int `json:"x"`
 Y int `json:"y"`
 ID int `json:"id"`
 Name string `json:"name"`
 Kind string `json:"kind"`
 Group string `json:"group"`
 Price int `json:"price"`
 Rent []int `json:"rent"`
 Development int `json:"development"`
 Fee int `json:"fee"`
 Asset string `json:"asset"`
}
type Definitions struct {
 Version int `json:"version"`
 BoardImage string `json:"boardImage"`
 BoardBlob string `json:"boardBlob"`
 BoardSize int `json:"boardSize"`
 MinPlayers int `json:"minPlayers"`
 MaxPlayers int `json:"maxPlayers"`
 Start int `json:"start"`
 Chill int `json:"chill"`
 Harvest int `json:"harvest"`
 Lockup int `json:"lockup"`
 StartingCash int `json:"startingCash"`
 HarvestBonus int `json:"harvestBonus"`
 Bail int `json:"bail"`
 MaxLockupAttempts int `json:"maxLockupAttempts"`
 MaxDoubles int `json:"maxDoubles"`
 MaxDevelopment int `json:"maxDevelopment"`
 NetworkRent []int `json:"networkRent"`
 UtilityMultiplier []int `json:"utilityMultiplier"`
 MortgageInterestPercent int `json:"mortgageInterestPercent"`
 CompleteGroupMultiplier int `json:"completeGroupMultiplier"`
 AuctionIncrement int `json:"auctionIncrement"`
 Board []Space `json:"board"`
}
var rules Definitions
func init(){if err:=json.Unmarshal(rawRules,&rules);err!=nil{panic(err)}}
func Rules() Definitions {var out Definitions; if err:=json.Unmarshal(rawRules,&out);err!=nil{panic(err)};return out}
const Bank=-1
const Pot=-2

type Player struct {
 Cash int `json:"cash"`
 Position int `json:"position"`
 Locked bool `json:"locked"`
 Attempts int `json:"attempts"`
 Bankrupt bool `json:"bankrupt"`
 Skip int `json:"skip"`
}
type Asset struct {
 Owner int `json:"owner"`
 Mortgaged bool `json:"mortgaged"`
 Level int `json:"level"`
}
type Auction struct {
 Space int `json:"space"`
 Actor int `json:"actor"`
 High int `json:"high"`
 Bid int `json:"bid"`
 Passed []bool `json:"passed"`
}
type Debt struct {
 Amount int `json:"amount"`
 From int `json:"from"`
 To int `json:"to"`
 Resume string `json:"resume"`
 Move int `json:"move"`
 Origin int `json:"origin"`
 Reason string `json:"reason"`
 Source int `json:"source"`
}
type Trade struct {
 From int `json:"from"`
 To int `json:"to"`
 GiveCash int `json:"giveCash"`
 TakeCash int `json:"takeCash"`
 Give []int `json:"give"`
 Take []int `json:"take"`
 GiveCards []int `json:"giveCards"`
 TakeCards []int `json:"takeCards"`
}
type State struct {
 MatchID string `json:"matchId"`
 Ledger []JackpotEntry `json:"ledger"`
 PotBills [6]int `json:"potBills"`
 Version int `json:"version"`
 Seq int `json:"seq"`
 Turn int `json:"turn"`
 Round int `json:"round"`
 Phase string `json:"phase"`
 Winner int `json:"winner"`
 Pot int `json:"pot"`
 Players []Player `json:"players"`
 Assets []Asset `json:"assets"`
 Dice [2]int `json:"dice"`
 Streak int `json:"streak"`
 Extra bool `json:"extra"`
 Auction Auction `json:"auction"`
 Debt Debt `json:"debt"`
 Trade Trade `json:"trade"`
 Deck string `json:"deck"`
 Draws [2]int `json:"draws"`
 Decks [2][]int `json:"decks"`
 ReleaseOwners [2]int `json:"releaseOwners"`
 LastCard int `json:"lastCard"`
 CardExtra int `json:"cardExtra"`
 Payments []Payment `json:"payments"`
}
type Command struct {
 MatchID string `json:"matchId"`
 Seq int `json:"seq"`
 Actor int `json:"actor"`
 Kind string `json:"kind"`
 Space int `json:"space"`
 D1 int `json:"d1"`
 D2 int `json:"d2"`
 Amount int `json:"amount"`
 Other int `json:"other"`
 GiveCash int `json:"giveCash"`
 TakeCash int `json:"takeCash"`
 Give []int `json:"give"`
 Take []int `json:"take"`
 GiveCards []int `json:"giveCards"`
 TakeCards []int `json:"takeCards"`
 Card int `json:"card"`
}
type rejected string
func must(ok bool,code string){if !ok{panic(rejected(code))}}
func between(n,a,b int)bool{return n>=a&&n<=b}
func emptyAuction(n int)Auction{return Auction{Space:-1,Actor:-1,High:-1,Passed:make([]bool,n)}}
func emptyDebt()Debt{return Debt{From:-1,To:Bank}}
func emptyTrade()Trade{return Trade{From:-1,To:-1,Give:[]int{},Take:[]int{},GiveCards:[]int{},TakeCards:[]int{}}}
func New(count int)(State,error){return NewSeeded(count,0x4202026)}
func NewSeeded(count int,seed uint32)(State,error){return NewMatch(count,seed,fmt.Sprintf("local-%d-%d",seed,count))}
func NewMatch(count int,seed uint32,matchID string)(State,error){
 if !between(count,rules.MinPlayers,rules.MaxPlayers){return State{},errors.New("PLAYER_COUNT")}
 if seed==0{return State{},errors.New("SEED")};if !validMatchID(matchID){return State{},errors.New("MATCH")}
 s:=State{MatchID:matchID,Ledger:[]JackpotEntry{},Decks:shuffleDecks(seed),ReleaseOwners:[2]int{-1,-1},Payments:[]Payment{},Version:rules.Version,Round:1,Phase:"roll",Winner:-1,Players:make([]Player,count),Assets:make([]Asset,len(rules.Board)),Auction:emptyAuction(count),Debt:emptyDebt(),Trade:emptyTrade()}
 for i:=range s.Players{s.Players[i]=Player{Cash:rules.StartingCash,Position:rules.Start}}
 for i:=range s.Assets{s.Assets[i].Owner=Bank}
 return s,nil
}
func clone(s State)State{
 s.Players=append([]Player{},s.Players...);s.Assets=append([]Asset{},s.Assets...);s.Ledger=append([]JackpotEntry{},s.Ledger...)
 s.Auction.Passed=append([]bool{},s.Auction.Passed...)
 s.Trade.Give=append([]int{},s.Trade.Give...);s.Trade.Take=append([]int{},s.Trade.Take...)
 s.Trade.GiveCards=append([]int{},s.Trade.GiveCards...);s.Trade.TakeCards=append([]int{},s.Trade.TakeCards...)
 for i:=range s.Decks{s.Decks[i]=append([]int{},s.Decks[i]...)};s.Payments=append([]Payment{},s.Payments...)
 return s
}
func seat(s *State,i int)bool{return between(i,0,len(s.Players)-1)&&!s.Players[i].Bankrupt}
func active(s *State)[]int{a:=[]int{};for i:=range s.Players{if seat(s,i){a=append(a,i)}};return a}
func group(b Space)[]int{a:=[]int{};for _,x:=range rules.Board{if x.Group==b.Group&&x.Kind=="property"{a=append(a,x.Index)}};return a}
func owns(s *State,i,k int)bool{return between(k,0,len(rules.Board)-1)&&rules.Board[k].ID>0&&s.Assets[k].Owner==i}
func ownGroup(s *State,i,k int)bool{if rules.Board[k].Kind!="property"{return false};for _,j:=range group(rules.Board[k]){if !owns(s,i,j)||s.Assets[j].Mortgaged{return false}};return true}
func cleanGroup(s *State,k int)bool{if rules.Board[k].Kind!="property"{return true};for _,j:=range group(rules.Board[k]){if s.Assets[j].Level!=0{return false}};return true}
func next(s *State,i int,allow func(int)bool)int{for d:=1;d<=len(s.Players);d++{j:=(i+d)%len(s.Players);if seat(s,j)&&(allow==nil||allow(j)){return j}};return -1}
func credit(s *State,to,amount int){must(to!=Pot,"LEDGER");if to>=0{s.Players[to].Cash+=amount}}
func cash(s *State,i,n int){must(s.Players[i].Cash>=n,"FUNDS");s.Players[i].Cash-=n}
func charge(s *State,to,amount int,resume string,move int){
 must(between(amount,1,1000000)&&to!=s.Turn,"AMOUNT")
 d:=makeDebt(s,s.Turn,to,amount,resume,move,"");if s.Players[s.Turn].Cash>=amount{settleTransfer(s,d,amount,false);if move>0{advance(s,move)}else{s.Phase=resume}}else{s.Debt=d;s.Phase="debt"}
}
func lock(s *State){p:=&s.Players[s.Turn];p.Position=rules.Lockup;p.Locked=true;p.Attempts=0;s.Streak=0;s.Extra=false;s.CardExtra=0;s.Phase="end"}
func rentDue(s *State,k,dice int)int{
 b,a:=rules.Board[k],s.Assets[k]
 if b.ID==0||a.Owner<0||a.Mortgaged{return 0}
 if b.Kind=="property"{rent:=b.Rent[a.Level];if a.Level==0&&ownGroup(s,a.Owner,k){rent*=rules.CompleteGroupMultiplier};return rent}
 n:=0;for _,x:=range rules.Board{if x.Kind==b.Kind&&s.Assets[x.Index].Owner==a.Owner{n++}}
 if b.Kind=="network"{return rules.NetworkRent[n-1]};return rules.UtilityMultiplier[n-1]*dice
}
func RentDue(s State,k,dice int)(int,error){if !between(k,0,len(rules.Board)-1)||!between(dice,2,12){return 0,errors.New("RENT_INPUT")};return rentDue(&s,k,dice),nil}
func land(s *State){
 p:=&s.Players[s.Turn];b,a:=rules.Board[p.Position],s.Assets[p.Position];s.Phase="end"
 switch b.Kind{
 case "busted":lock(s)
 case "chill":collectJackpot(s)
 case "tax":charge(s,Pot,b.Fee,"end",0)
 case "good-karma","high-risk":s.Deck=b.Kind;s.Phase="card"
 default:
  if b.ID>0{if a.Owner==Bank{s.Phase="buy";return};if a.Owner!=s.Turn{n:=rentDue(s,b.Index,s.Dice[0]+s.Dice[1]);if n>0{charge(s,a.Owner,n,"end",0)}}}
 }
}
func advance(s *State,steps int){p:=&s.Players[s.Turn];old:=p.Position;n:=len(rules.Board);for i:=1;i<=steps;i++{if (old+i)%n==rules.Harvest{p.Cash+=rules.HarvestBonus}};p.Position=(old+steps)%n;land(s)}
func complete(s *State)bool{
 alive:=active(s);if len(alive)!=1{return false};s.Winner=alive[0];s.Turn=alive[0];s.Phase="complete";s.Extra=false;s.CardExtra=0;s.Streak=0;s.Debt=emptyDebt();s.Payments=[]Payment{};s.Deck="";return true
}
func end(s *State){
 if complete(s){return};p:=&s.Players[s.Turn]
 if !p.Bankrupt&&!p.Locked&&s.Extra{s.Extra=false;s.Phase="roll";return}
 for !p.Bankrupt&&!p.Locked&&s.CardExtra>0{s.CardExtra--;s.Extra=false;s.Streak=0;s.Dice=[2]int{};s.Round++;if p.Skip>0{p.Skip--;continue};s.Phase="roll";return}
 s.CardExtra=0;for{s.Turn=next(s,s.Turn,nil);s.Round++;n:=&s.Players[s.Turn];if n.Skip==0{break};n.Skip--}
 s.Phase="roll";s.Extra=false;s.Streak=0;s.Dice=[2]int{}
}
func auctionStep(s *State){a:=&s.Auction;allow:=func(i int)bool{return !a.Passed[i]&&i!=a.High};any:=false;for _,i:=range active(s){if allow(i){any=true;break}}
 if !any{if a.High>=0{cash(s,a.High,a.Bid);s.Assets[a.Space].Owner=a.High};s.Auction=emptyAuction(len(s.Players));s.Phase="end";return};a.Actor=next(s,a.Actor,allow)
}
func startAuction(s *State){a:=emptyAuction(len(s.Players));a.Space=s.Players[s.Turn].Position;a.Actor=s.Turn;s.Auction=a;s.Phase="auction"}
func management(s *State)bool{return s.Phase=="roll"||s.Phase=="end"||s.Phase=="debt"}
func liquidatable(s *State,i int)bool{for _,b:=range rules.Board{if owns(s,i,b.Index)&&((!s.Assets[b.Index].Mortgaged&&cleanGroup(s,b.Index))||s.Assets[b.Index].Level>0){return true}};return false}
func finishDebt(s *State){d:=s.Debt;settleTransfer(s,d,d.Amount,false);s.Debt=emptyDebt();if d.Resume=="cards"{resolvePayments(s);return};if d.Move>0{p:=&s.Players[s.Turn];p.Locked=false;p.Attempts=0;advance(s,d.Move)}else{s.Phase=d.Resume}}
func validTrade(s *State,i,other,giveCash,takeCash int,give,take,giveCards,takeCards []int){
 must(seat(s,other)&&other!=i&&between(giveCash,0,1000000)&&between(takeCash,0,1000000)&&len(give)<=29&&len(take)<=29,"TRADE")
 must(len(giveCards)<=2&&len(takeCards)<=2,"TRADE_CARD");seenCards:=map[int]bool{};for _,id:=range giveCards{slot:=releaseSlot(id);must(slot>=0&&!seenCards[id]&&s.ReleaseOwners[slot]==i,"TRADE_CARD");seenCards[id]=true};for _,id:=range takeCards{slot:=releaseSlot(id);must(slot>=0&&!seenCards[id]&&s.ReleaseOwners[slot]==other,"TRADE_CARD");seenCards[id]=true}
 must(len(give)+len(take)+len(giveCards)+len(takeCards)+giveCash+takeCash>0,"TRADE");seen:=map[int]bool{};for _,xs:=range [][]int{give,take}{for _,k:=range xs{must(!seen[k],"TRADE");seen[k]=true}}
 must(s.Players[i].Cash>=giveCash&&s.Players[other].Cash>=takeCash,"FUNDS")
 for _,k:=range give{must(owns(s,i,k)&&cleanGroup(s,k),"TRADE_ASSET")};for _,k:=range take{must(owns(s,other,k)&&cleanGroup(s,k),"TRADE_ASSET")}
}
func bankrupt(s *State){d:=s.Debt;i:=d.From;p:=&s.Players[i];must(p.Cash<d.Amount&&!liquidatable(s,i),"LIQUIDATE_FIRST");settleTransfer(s,d,p.Cash,true);p.Bankrupt=true;p.Locked=false;p.Attempts=0;p.Skip=0
 for k:=range s.Assets{if owns(s,i,k){a:=&s.Assets[k];a.Owner=Bank;if d.To>=0{a.Owner=d.To};a.Level=0;if a.Owner==Bank{a.Mortgaged=false}}}
 for _,id:=range []int{5,22}{slot:=releaseSlot(id);if s.ReleaseOwners[slot]==i{s.ReleaseOwners[slot]=-1;if d.To>=0{s.ReleaseOwners[slot]=d.To}else{s.Decks[0]=append(s.Decks[0],id)}}}
 s.Debt=emptyDebt();q:=[]Payment{};for _,p:=range s.Payments{if p.From!=i&&p.To!=i{q=append(q,p)}};s.Payments=q;if complete(s){return}
 if i==s.Turn{s.Extra=false;s.CardExtra=0;s.Streak=0;s.Payments=[]Payment{};end(s)}else{resolvePayments(s)}
}
// Apply returns the untouched input on rejection. Commands are sequence-checked
// and all economic operations are deterministic integer arithmetic.
func Apply(previous State,c Command)(result State,err error){
 result=previous
 defer func(){if x:=recover();x!=nil{if code,ok:=x.(rejected);ok{result=previous;err=errors.New(string(code))}else{panic(x)}}}()
 must(previous.Version==rules.Version,"COMMAND");must(validateCardState(previous)==nil,"CARD_STATE");must(ValidateLedger(previous)==nil,"LEDGER");must(c.MatchID==previous.MatchID,"MATCH");must(c.Seq==previous.Seq,"STALE");must(previous.Phase!="complete","COMPLETE");must(seat(&previous,c.Actor),"ACTOR")
 s:=clone(previous);i,k:=c.Actor,c.Space;p:=&s.Players[i]
 if s.Trade.From>=0{
  t:=s.Trade;if c.Kind=="accept-trade"{must(i==t.To,"ACTOR");validTrade(&s,t.From,t.To,t.GiveCash,t.TakeCash,t.Give,t.Take,t.GiveCards,t.TakeCards)
   s.Players[t.From].Cash+=t.TakeCash-t.GiveCash;s.Players[t.To].Cash+=t.GiveCash-t.TakeCash
   for _,k:=range t.Give{s.Assets[k].Owner=t.To};for _,k:=range t.Take{s.Assets[k].Owner=t.From};for _,id:=range t.GiveCards{s.ReleaseOwners[releaseSlot(id)]=t.To};for _,id:=range t.TakeCards{s.ReleaseOwners[releaseSlot(id)]=t.From}
  }else{must(c.Kind=="cancel-trade"&&(i==t.From||i==t.To),"TRADE_PENDING")}
  s.Trade=emptyTrade();return finalize(s),nil
 }
 if s.Phase=="auction"{a:=&s.Auction;must(i==a.Actor,"ACTOR")
  if c.Kind=="bid"{must(between(c.Amount,a.Bid+rules.AuctionIncrement,p.Cash),"BID");a.High=i;a.Bid=c.Amount}else{must(c.Kind=="pass","AUCTION");a.Passed[i]=true}
  auctionStep(&s);return finalize(s),nil
 }
 actor:=s.Turn;if s.Phase=="debt"{actor=s.Debt.From};must(i==actor,"ACTOR")
 switch c.Kind{
 case "roll":
  must(s.Phase=="roll","PHASE");must(between(c.D1,1,6)&&between(c.D2,1,6),"DICE");s.Dice=[2]int{c.D1,c.D2};steps:=c.D1+c.D2;doubles:=c.D1==c.D2
  if p.Locked{s.Extra=false;s.Streak=0;if doubles{p.Locked=false;p.Attempts=0;advance(&s,steps)}else{p.Attempts++;if p.Attempts>=rules.MaxLockupAttempts{if p.Cash>=rules.Bail{p.Locked=false;p.Attempts=0};charge(&s,Pot,rules.Bail,"end",steps)}else{s.Phase="end"}}}else{
   if doubles{s.Streak++}else{s.Streak=0};s.Extra=doubles;if s.Streak>=rules.MaxDoubles{lock(&s)}else{advance(&s,steps)}
  }
 case "bail":must(s.Phase=="roll"&&p.Locked,"PHASE");settleTransfer(&s,makeDebt(&s,i,Pot,rules.Bail,"end",0,"bail"),rules.Bail,false);p.Locked=false;p.Attempts=0
 case "buy":must(s.Phase=="buy","PHASE");b:=rules.Board[p.Position];must(b.ID>0&&s.Assets[b.Index].Owner==Bank,"ASSET");cash(&s,i,b.Price);s.Assets[b.Index].Owner=i;s.Phase="end"
 case "auction":must(s.Phase=="buy","PHASE");startAuction(&s)
 case "draw-card":must(s.Phase=="card","PHASE");must(c.Card==0,"CARD_SELECTION");drawCard(&s)
 case "use-release":must(s.Phase=="roll"&&p.Locked,"PHASE");slot:=releaseSlot(c.Card);must(slot>=0&&s.ReleaseOwners[slot]==i,"CARD_OWNER");s.ReleaseOwners[slot]=-1;s.Decks[0]=append(s.Decks[0],c.Card);p.Locked=false;p.Attempts=0
 case "end":must(s.Phase=="end","PHASE");end(&s)
 case "settle":must(s.Phase=="debt","PHASE");finishDebt(&s)
 case "bankrupt":must(s.Phase=="debt","PHASE");bankrupt(&s)
 case "mortgage":must(management(&s)&&owns(&s,i,k),"ASSET");b,a:=rules.Board[k],&s.Assets[k];must(!a.Mortgaged&&cleanGroup(&s,k),"MORTGAGE");a.Mortgaged=true;p.Cash+=b.Price/2
 case "unmortgage":must(management(&s)&&owns(&s,i,k),"ASSET");b,a:=rules.Board[k],&s.Assets[k];must(a.Mortgaged,"MORTGAGE");cash(&s,i,((b.Price/2)*(100+rules.MortgageInterestPercent)+99)/100);a.Mortgaged=false
 case "develop","sell-development":
  must(management(&s)&&owns(&s,i,k)&&ownGroup(&s,i,k),"GROUP");b,a:=rules.Board[k],&s.Assets[k];lo,hi:=rules.MaxDevelopment,0
  for _,j:=range group(b){v:=s.Assets[j].Level;if v<lo{lo=v};if v>hi{hi=v}}
  if c.Kind=="develop"{must(a.Level<rules.MaxDevelopment&&a.Level==lo,"EVEN_BUILD");cash(&s,i,b.Development);a.Level++}else{must(a.Level>0&&a.Level==hi,"EVEN_BUILD");a.Level--;p.Cash+=b.Development/2}
 case "offer-trade":must(management(&s),"PHASE");validTrade(&s,i,c.Other,c.GiveCash,c.TakeCash,c.Give,c.Take,c.GiveCards,c.TakeCards);s.Trade=Trade{From:i,To:c.Other,GiveCash:c.GiveCash,TakeCash:c.TakeCash,Give:append([]int{},c.Give...),Take:append([]int{},c.Take...),GiveCards:append([]int{},c.GiveCards...),TakeCards:append([]int{},c.TakeCards...)}
 default:panic(rejected("COMMAND"))
 }
 return finalize(s),nil
}
// Validate checks externally persisted authoritative state invariants; a caller
// must authenticate the snapshot independently. This does not authorize restore.
func Validate(s State)error{
 if s.Version!=rules.Version||!between(len(s.Players),rules.MinPlayers,rules.MaxPlayers)||len(s.Assets)!=len(rules.Board)||len(s.Auction.Passed)!=len(s.Players)||s.Seq<0||s.Round<1||s.Pot<0{return fmt.Errorf("invalid state shape")}
 if !seat(&s,s.Turn){return fmt.Errorf("invalid turn")}
 switch s.Phase{case "roll","end","buy","auction","card","debt","complete":default:return fmt.Errorf("invalid phase")}
 for i,p:=range s.Players{if !between(p.Cash,0,maxMoney)||!between(p.Position,0,len(rules.Board)-1)||p.Attempts<0||p.Attempts>rules.MaxLockupAttempts||p.Locked&&p.Position!=rules.Lockup||p.Bankrupt&&(p.Cash!=0||p.Locked){return fmt.Errorf("invalid player %d",i)}}
 for k,a:=range s.Assets{b:=rules.Board[k];if a.Owner<Bank||a.Owner>=len(s.Players)||a.Owner>=0&&(!seat(&s,a.Owner)||b.ID==0)||a.Owner==Bank&&(a.Mortgaged||a.Level!=0)||!between(a.Level,0,rules.MaxDevelopment)||a.Level>0&&(!ownGroup(&s,a.Owner,k)||a.Mortgaged){return fmt.Errorf("invalid asset %d",k)}}
 if s.Phase=="complete"{if len(active(&s))!=1||s.Winner!=s.Turn{return fmt.Errorf("invalid winner")}}else if s.Winner!=-1||len(active(&s))<2{return fmt.Errorf("invalid active match")}
 if err:=validateCardState(s);err!=nil{return err};return ValidateLedger(s)
}
