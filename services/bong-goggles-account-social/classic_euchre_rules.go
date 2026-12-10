package social

import (
 "encoding/hex"
 "encoding/json"
 "fmt"
 "reflect"
 "strings"
)

const EuchreGameID = "euchre"
const EuchreTarget = 10
var euSuits = [...]string{"clubs","diamonds","hearts","spades"}
var euRanks = [...]string{"9","10","J","Q","K","A"}
type euchreRules struct{}
type euMove struct {
 Type string `json:"type"`
 Revision int `json:"revision"`
 Suit string `json:"suit,omitempty"`
 Card string `json:"card,omitempty"`
 Alone bool `json:"alone,omitempty"`
}
type euPlay struct { Seat int `json:"seat"`; Card string `json:"card"` }
type euState struct {
 Round int `json:"round"`
 Dealer int `json:"dealer"`
 Turn int `json:"turn"`
 Phase string `json:"phase"`
 Revision int `json:"revision"`
 Hands [4][]string `json:"hands"`
 Kitty []string `json:"kitty"`
 Upcard string `json:"upcard"`
 Trump string `json:"trump"`
 Maker int `json:"maker"`
 Alone bool `json:"alone"`
 Passes int `json:"passes"`
 Trick []euPlay `json:"trick"`
 Completed [][]euPlay `json:"completed"`
 Tricks [2]int `json:"tricks"`
 PriorScores [2]int `json:"priorScores"`
 Scores [2]int `json:"scores"`
 StartRevision int `json:"startRevision"`
 Journal []euMove `json:"journal"`
}
func NewEuchreRulesAdapter()(*RulesAdapter,error){return NewRulesAdapter(euchreRules{})}
func(euchreRules)Definition()RuleDefinition{return RuleDefinition{GameID:EuchreGameID,Version:"v1",Specification:"EU-3 four seats clockwise, fixed opposite partnerships, 24 cards, two bidding rounds and redeal on eight passes, dealer pickup/private discard, maker alone, effective-suit bowers, five tricks, standard 1/2/4 scoring and first team to ten, revision-bound legal moves, deterministic private shuffle and seat-local views"}}
func(euchreRules)MaxReplayActions()int{return 8192}
func(euchreRules)ValidateSeats(room ClassicRoom,seats []ClassicSeat)error{if room.SeatCount!=4||len(seats)!=4{return ErrInvalid};for i,s:=range seats{if s.Index!=i||s.Team!=i%2{return ErrInvalid}};return nil}
func EuchreDeck()[]string{d:=make([]string,0,24);for _,s:=range euSuits{for _,r:=range euRanks{d=append(d,r+":"+s)}};return d}
func euSuit(c string)string{p:=strings.SplitN(c,":",2);if len(p)!=2{return ""};return p[1]}
func euRank(c string)string{return strings.SplitN(c,":",2)[0]}
func euValidSuit(s string)bool{for _,v:=range euSuits{if v==s{return true}};return false}
func euSameColor(a,b string)bool{return (a=="hearts"||a=="diamonds")== (b=="hearts"||b=="diamonds")}
func euEffective(c,trump string)string{if euRank(c)=="J"&&euSameColor(euSuit(c),trump){return trump};return euSuit(c)}
func euStrength(c,trump,led string)int{
 s:=euEffective(c,trump);if s!=trump&&s!=led{return -1}
 n:=0;for i,r:=range euRanks{if r==euRank(c){n=i;break}}
 if s==trump{if euRank(c)=="J"{if euSuit(c)==trump{return 107};return 106};return 100+n};return n
}
func euWinner(trick []euPlay,trump string)int{led:=euEffective(trick[0].Card,trump);best:=trick[0];for _,p:=range trick[1:]{if euStrength(p.Card,trump,led)>euStrength(best.Card,trump,led){best=p}};return best.Seat}
func euInactive(s euState,seat int)bool{return s.Alone&&seat==(s.Maker+2)%4}
func euNext(s euState,seat int)int{n:=(seat+1)%4;if euInactive(s,n){n=(n+1)%4};return n}
func euDeal(seed [32]byte,round,revision int,scores [2]int)(euState,error){
 if round<1||round>1000000||revision<0||scores[0]<0||scores[1]<0||scores[0]>=EuchreTarget||scores[1]>=EuchreTarget{return euState{},ErrInvalid}
 d:=EuchreDeck();rng:=RuleRandom{Seed:seed,Domain:fmt.Sprintf("euchre-deal-v1-%d",round)}
 for i:=len(d)-1;i>0;i--{n,e:=rng.Intn(uint64(i+1));if e!=nil{return euState{},e};d[i],d[n]=d[n],d[i]}
 dealer:=(round-1)%4;s:=euState{Round:round,Dealer:dealer,Turn:(dealer+1)%4,Phase:"bid-first",Maker:-1,Revision:revision,StartRevision:revision,PriorScores:scores,Scores:scores}
 for i:=0;i<20;i++{seat:=(dealer+1+i%4)%4;s.Hands[seat]=append(s.Hands[seat],d[i])};s.Kitty=append([]string(nil),d[20:]...);s.Upcard=s.Kitty[0];return s,nil
}
func euMoves(s euState,seat int)[]euMove{
 if seat!=s.Turn||seat<0||seat>3{return nil};out:=[]euMove{}
 add:=func(kind,suit,card string,alone bool){out=append(out,euMove{kind,s.Revision,suit,card,alone})}
 switch s.Phase{
 case "bid-first","bid-second":
  add("pass","","",false)
  for _,suit:=range euSuits{if (s.Phase=="bid-first")!=(suit==euSuit(s.Upcard)){continue};add("call",suit,"",false);add("call",suit,"",true)}
 case "discard":for _,c:=range s.Hands[seat]{add("discard","",c,false)}
 case "play":
  led:="";if len(s.Trick)>0{led=euEffective(s.Trick[0].Card,s.Trump)}
  follow:=false;for _,c:=range s.Hands[seat]{if euEffective(c,s.Trump)==led{follow=true}}
  for _,c:=range s.Hands[seat]{if !follow||euEffective(c,s.Trump)==led{add("play","",c,false)}}
 case "hand-over","redeal":add("next-hand","","",false)
 }
 return out
}
func euRemove(hand []string,c string)[]string{for i,x:=range hand{if x==c{return append(hand[:i:i],hand[i+1:]...)}};return hand}
func euStartPlay(s *euState){s.Phase="play";s.Turn=euNext(*s,s.Dealer)}
func euPoints(maker,tricks int,alone bool)(int,int){if tricks<3{return 1-maker,2};if tricks==5{if alone{return maker,4};return maker,2};return maker,1}
func euAdvance(s *euState,m euMove)error{
 allowed:=false;for _,v:=range euMoves(*s,s.Turn){if v==m{allowed=true;break}};if !allowed||m.Type=="next-hand"{return ErrInvalid}
 seat:=s.Turn;s.Journal=append(s.Journal,m);s.Revision++
 switch m.Type{
 case "pass":
  s.Passes++;s.Turn=(seat+1)%4
  if s.Passes==4{s.Phase="bid-second"}
  if s.Passes==8{s.Phase="redeal";s.Turn=(s.Dealer+1)%4}
 case "call":
  s.Trump=m.Suit;s.Maker=seat;s.Alone=m.Alone
  if s.Phase=="bid-first"{s.Hands[s.Dealer]=append(s.Hands[s.Dealer],s.Kitty[0]);s.Kitty=s.Kitty[1:];s.Turn=s.Dealer;s.Phase="discard"}else{euStartPlay(s)}
 case "discard":s.Hands[seat]=euRemove(s.Hands[seat],m.Card);s.Kitty=append(s.Kitty,m.Card);euStartPlay(s)
 case "play":
  s.Hands[seat]=euRemove(s.Hands[seat],m.Card);s.Trick=append(s.Trick,euPlay{seat,m.Card})
  count:=4;if s.Alone{count=3}
  if len(s.Trick)<count{s.Turn=euNext(*s,seat);break}
  winner:=euWinner(s.Trick,s.Trump);s.Tricks[winner%2]++;s.Completed=append(s.Completed,s.Trick);s.Trick=nil;s.Turn=winner
  if len(s.Completed)==5{team,points:=euPoints(s.Maker%2,s.Tricks[s.Maker%2],s.Alone);s.Scores[team]+=points;s.Phase="hand-over";s.Turn=(s.Dealer+1)%4;if s.Scores[team]>=EuchreTarget{s.Phase="finished";s.Turn=-1}}
 }
 return nil
}
func euFrame(f RuleFrame,s euState)(RuleFrame,error){
 f.SeatCount=4;f.Round=s.Round;f.Phase=s.Phase;f.Turn=s.Turn;f.Terminal=s.Phase=="finished";f.Winner=nil
 f.Scores=[]int64{int64(s.Scores[0]),int64(s.Scores[1]),int64(s.Scores[0]),int64(s.Scores[1])}
 if f.Terminal{w:=0;if s.Scores[1]>=EuchreTarget{w=1};f.Winner=&w};var e error;f.Data,e=json.Marshal(s);return f,e
}
func euSeed(f RuleFrame)([32]byte,error){var seed [32]byte;b,e:=hex.DecodeString(f.Seed);if e!=nil||len(b)!=32{return seed,ErrInvalid};copy(seed[:],b);return seed,nil}
func euDecode(f RuleFrame)(euState,error){
 var s euState;if !strictRuleJSON(f.Data,&s)||f.SeatCount!=4||s.Round!=f.Round||len(s.Journal)>30||s.Revision<0||s.StartRevision<0||s.StartRevision>8192||s.Revision!=s.StartRevision+len(s.Journal){return s,ErrInvalid}
 if s.Round==1&&(s.PriorScores!=[2]int{}||s.StartRevision!=0){return s,ErrInvalid}
 seed,e:=euSeed(f);if e!=nil{return s,e};check,e:=euDeal(seed,s.Round,s.StartRevision,s.PriorScores);if e!=nil{return s,e}
 for _,m:=range s.Journal{if e:=euAdvance(&check,m);e!=nil{return s,e}}
 if !reflect.DeepEqual(check,s){return s,ErrInvalid}
 derived,e:=euFrame(f,check);if e!=nil||derived.Round!=f.Round||derived.Phase!=f.Phase||derived.Turn!=f.Turn||derived.Terminal!=f.Terminal||!reflect.DeepEqual(derived.Winner,f.Winner)||!reflect.DeepEqual(derived.Scores,f.Scores){return s,ErrInvalid}
 return s,nil
}
func(euchreRules)Initial(seed [32]byte,n int,b *RuleBudget)(RuleFrame,error){if n!=4{return RuleFrame{},ErrInvalid};if e:=b.Charge(24);e!=nil{return RuleFrame{},e};s,e:=euDeal(seed,1,0,[2]int{});if e!=nil{return RuleFrame{},e};return euFrame(RuleFrame{Seed:hex.EncodeToString(seed[:])},s)}
func(euchreRules)Validate(f RuleFrame)error{_,e:=euDecode(f);return e}
func(euchreRules)Legal(f RuleFrame,seat int,b *RuleBudget)([]json.RawMessage,error){
 if e:=b.Charge(512);e!=nil{return nil,e};s,e:=euDecode(f);if e!=nil{return nil,e};out:=[]json.RawMessage{};for _,m:=range euMoves(s,seat){raw,e:=json.Marshal(m);if e!=nil{return nil,e};out=append(out,raw)};return out,nil
}
func(euchreRules)Step(f RuleFrame,seat int,raw json.RawMessage,b *RuleBudget)(RuleFrame,error){
 if e:=b.Charge(512);e!=nil{return f,e};s,e:=euDecode(f);if e!=nil{return f,e};var m euMove
 if seat!=s.Turn||!strictRuleJSON(raw,&m){return f,ErrInvalid};allowed:=false;for _,v:=range euMoves(s,seat){if v==m{allowed=true;break}};if !allowed{return f,ErrInvalid}
 if m.Type=="next-hand"{seed,e:=euSeed(f);if e!=nil{return f,e};s,e=euDeal(seed,s.Round+1,s.Revision+1,s.Scores);if e!=nil{return f,e}}else if e:=euAdvance(&s,m);e!=nil{return f,e}
 return euFrame(f,s)
}
func(euchreRules)View(f RuleFrame,seat int)(json.RawMessage,error){
 s,e:=euDecode(f);if e!=nil||seat<0||seat>3{return nil,ErrInvalid};counts:=[4]int{};for i,h:=range s.Hands{counts[i]=len(h)}
 upcard:="";if s.Phase=="bid-first"||s.Phase=="bid-second"||s.Phase=="discard"||s.Phase=="redeal"{upcard=s.Upcard}
 return json.Marshal(map[string]any{"seat":seat,"team":seat%2,"teams":[]int{0,1,0,1},"round":s.Round,"revision":s.Revision,"dealer":s.Dealer,"turn":s.Turn,"phase":s.Phase,"hand":append([]string{},s.Hands[seat]...),"handCounts":counts,"upcard":upcard,"trump":s.Trump,"maker":s.Maker,"alone":s.Alone,"trick":s.Trick,"completed":s.Completed,"tricks":s.Tricks,"scores":s.Scores,"legal":euMoves(s,seat),"target":EuchreTarget,"winner":f.Winner})
}
