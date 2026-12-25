// Package fivehundred implements the frozen Canadian 500 ruleset. Match is trusted in-memory authority;
// authenticate callers and serialize commands at the service boundary (FH-05).
package fivehundred

import (
 "crypto/rand"
 "encoding/binary"
 "encoding/json"
 "errors"
 "fmt"
 "sort"
 "strconv"
 "strings"
)
const Ruleset="canadian-500"
const Revision="1.0.0"
var suits=[]string{"spades","clubs","diamonds","hearts"}
var ranks=[]string{"ace","king","queen","jack","10","9","8","7","6","5","4"}
func index(xs []string,x string)int{for i,v:=range xs{if v==x{return i}};return -1}
func CanonicalDeck()[]string{d:=[]string{};for _,s:=range suits{for _,r:=range ranks{d=append(d,s+"-"+r)}};return append(d,"joker-black","joker-red")}
var cards=func()map[string]bool{m:=map[string]bool{};for _,c:=range CanonicalDeck(){m[c]=true};return m}()
func ValidateDeck(d []string)error{if len(d)!=46{return errors.New("invalid deck")};seen:=map[string]bool{};for _,c:=range d{if !cards[c]||seen[c]{return errors.New("invalid deck")};seen[c]=true};return nil}
func seatOK(s int)bool{return s>=0&&s<4}
func next(s int)int{return (s+1)%4}
func ContractPoints(c string)(int,error){if c=="nullo"{return 500,nil};a,b,ok:=strings.Cut(c,"-");n,e:=strconv.Atoi(a);si:=index(append(append([]string{},suits...),"no-trump"),b);if !ok||e!=nil||n<6||n>10||strconv.Itoa(n)!=a||si<0{return 0,errors.New("invalid contract")};return 40+100*(n-6)+20*si,nil}
func Contracts()[]string{cs:=[]string{};for n:=6;n<=10;n++{for _,s:=range append(append([]string{},suits...),"no-trump"){cs=append(cs,fmt.Sprintf("%d-%s",n,s))}};cs=append(cs,"nullo");sort.SliceStable(cs,func(i,j int)bool{a,_:=ContractPoints(cs[i]);b,_:=ContractPoints(cs[j]);return a<b});return cs}
type word func()(uint32,error)
func uniform(w word,n uint32)(uint32,error){if n<1||n>46{return 0,errors.New("invalid entropy bound")};limit:=uint64(1)<<32;limit-=limit%uint64(n);for i:=0;i<1024;i++{x,e:=w();if e!=nil{return 0,e};if uint64(x)<limit{return x%n,nil}};return 0,errors.New("entropy rejection limit")}
func fixtureWord(seed uint32)word{if seed==0{seed=0x6d2b79f5};return func()(uint32,error){seed^=seed<<13;seed^=seed>>17;seed^=seed<<5;return seed,nil}}
func secureWord()(uint32,error){var b [4]byte;_,e:=rand.Read(b[:]);return binary.LittleEndian.Uint32(b[:]),e}
func shuffle(w word)([]string,error){d:=CanonicalDeck();for i:=len(d)-1;i>0;i--{j,e:=uniform(w,uint32(i+1));if e!=nil{return nil,e};d[i],d[j]=d[j],d[i]};return d,nil}
func FixtureDeck(seed uint32)[]string{d,e:=shuffle(fixtureWord(seed));if e!=nil{panic(e)};return d}
func SecureDeck()([]string,error){return shuffle(secureWord)}
func DealDeck(d []string,dealer int)([4][]string,[]string,error){h:=[4][]string{{},{},{},{}};k:=[]string{};if e:=ValidateDeck(d);e!=nil||!seatOK(dealer){return h,k,errors.New("invalid deal")};i:=0;for _,r:=range [][2]int{{3,3},{4,0},{3,3}}{for j:=1;j<=4;j++{s:=(dealer+j)%4;h[s]=append(h[s],d[i:i+r[0]]...);i+=r[0]};k=append(k,d[i:i+r[1]]...);i+=r[1]};return h,k,nil}
func joker(c string)bool{return strings.HasPrefix(c,"joker-")}
func sameColor(a,b string)bool{return (a=="spades"||a=="clubs")== (b=="spades"||b=="clubs")}
func EffectiveSuit(c,trump string)string{if joker(c){if trump=="no-trump"{return ""};return trump};s,r,_:=strings.Cut(c,"-");if trump!="no-trump"&&r=="jack"&&sameColor(s,trump){return trump};return s}
func strength(c,trump string)int{if c=="joker-black"{return 100};if c=="joker-red"{return 99};s,r,_:=strings.Cut(c,"-");if trump!="no-trump"&&r=="jack"&&sameColor(s,trump){if s==trump{return 98};return 97};return 20-index(ranks,r)}
func trumpOf(c string)string{if c=="nullo"{return "no-trump"};_,t,_:=strings.Cut(c,"-");return t}
type Play struct{Seat int `json:"seat"`;Card string `json:"card"`;Nominate string `json:"nominate"`}
type Choice struct{Card string `json:"card"`;Nominate string `json:"nominate"`}
type Trick struct{Lead string `json:"lead"`;Plays []Play `json:"plays"`;Winner int `json:"winner"`}
type Bid struct{Seat int `json:"seat"`;Contract string `json:"contract"`}
type Settlement struct{Contract string `json:"contract"`;Bidder int `json:"bidder"`;Success bool `json:"success"`;Awarded int `json:"awarded"`;Points int `json:"points"`;Wins [4]int `json:"wins"`}
func TrickWinner(ps []Play,trump,lead string)int{val:=func(c string)int{s:=EffectiveSuit(c,trump);if trump=="no-trump"&&joker(c)||trump!="no-trump"&&s==trump{return 1000+strength(c,trump)};if s==lead{return strength(c,trump)};return 0};best:=ps[0];for _,p:=range ps[1:]{if val(p.Card)>val(best.Card){best=p}};return best.Seat}
type State struct{
 Ruleset string `json:"ruleset"`
 Revision string `json:"revision"`
 Version int `json:"version"`
 Phase string `json:"phase"`
 DealNumber int `json:"dealNumber"`
 CompletedHands int `json:"completedHands"`
 Dealer int `json:"dealer"`
 Turn int `json:"turn"`
 Scores [2]int `json:"scores"`
 Hands [4][]string `json:"hands"`
 Kitty []string `json:"kitty"`
 Discards []string `json:"discards"`
 Auction []Bid `json:"auction"`
 Contract string `json:"contract"`
 Bidder int `json:"bidder"`
 Trump string `json:"trump"`
 Inactive int `json:"inactive"`
 Lead string `json:"lead"`
 LeadSuits []string `json:"leadSuits"`
 Trick []Play `json:"trick"`
 History []Trick `json:"history"`
 Wins [4]int `json:"wins"`
 LastSettlement *Settlement `json:"lastSettlement"`
 Winner int `json:"winner"`
}
type Command struct{
 Kind string `json:"kind"`
 Version int `json:"version"`
 Seat int `json:"seat"`
 Contract string `json:"contract,omitempty"`
 Card string `json:"card,omitempty"`
 Cards []string `json:"cards,omitempty"`
 Nominate string `json:"nominate,omitempty"`
}
func fresh(dealer int,d []string,n int,scores [2]int,completed,version int,last *Settlement)(State,error){h,k,e:=DealDeck(d,dealer);return State{Ruleset:Ruleset,Revision:Revision,Version:version,Phase:"bidding",DealNumber:n,CompletedHands:completed,Dealer:dealer,Turn:next(dealer),Scores:scores,Hands:h,Kitty:k,Discards:[]string{},Auction:[]Bid{},Bidder:-1,Inactive:-1,LeadSuits:[]string{},Trick:[]Play{},History:[]Trick{},LastSettlement:last,Winner:-1},e}
func LegalBids(s State)[]string{out:=[]string{};if s.Phase!="bidding"{return out};out=append(out,"pass");p,_:=ContractPoints(s.Contract);for _,c:=range Contracts(){v,_:=ContractPoints(c);if s.Contract==""||v>p{out=append(out,c)}};return out}
func LegalCards(s State)[]Choice{out:=[]Choice{};if s.Phase!="playing"{return out};h:=s.Hands[s.Turn];follow:=false;for _,c:=range h{if s.Lead!=""&&EffectiveSuit(c,s.Trump)==s.Lead{follow=true}};for _,c:=range h{if follow&&EffectiveSuit(c,s.Trump)!=s.Lead{continue};if s.Lead==""&&s.Trump=="no-trump"&&joker(c){for _,n:=range s.LeadSuits{out=append(out,Choice{c,n})}}else{out=append(out,Choice{c,""})}};return out}
func remove(h *[]string,c string)error{i:=index(*h,c);if i<0{return errors.New("card not held")};*h=append((*h)[:i],(*h)[i+1:]...);return nil}
func settle(s *State){p,_:=ContractPoints(s.Contract);team:=s.Bidder%2;success:=s.Wins[s.Bidder]==0;if s.Contract!="nullo"{a,_,_:=strings.Cut(s.Contract,"-");n,_:=strconv.Atoi(a);success=s.Wins[team]+s.Wins[team+2]>=n};awarded:=team;if !success{awarded=1-team};s.Scores[awarded]+=p;s.CompletedHands++;s.LastSettlement=&Settlement{s.Contract,s.Bidder,success,awarded,p,s.Wins};s.Winner=-1;s.Phase="hand-complete";s.Turn=s.Dealer;if s.Scores[awarded]>=1000{s.Winner=awarded;s.Phase="match-complete";s.Turn=-1}}
func verify(s State)error{d:=[]string{};for _,h:=range s.Hands{d=append(d,h...)};d=append(d,s.Kitty...);d=append(d,s.Discards...);for _,p:=range s.Trick{d=append(d,p.Card)};for _,t:=range s.History{for _,p:=range t.Plays{d=append(d,p.Card)}};n:=0;for _,w:=range s.Wins{n+=w};if n!=len(s.History)||s.Scores[0]<0||s.Scores[1]<0{return errors.New("invalid derived state")};return ValidateDeck(d)}
func clone(s State)State{b,e:=json.Marshal(s);if e!=nil{panic(e)};var out State;if e=json.Unmarshal(b,&out);e!=nil{panic(e)};return out}
type Provider func(int)([]string,error)
type Match struct{s State;provider Provider}
func NewMatchFromDeck(dealer int,d []string,p Provider)(*Match,error){if p==nil{return nil,errors.New("missing trusted provider")};s,e:=fresh(dealer,d,1,[2]int{},0,0,nil);if e!=nil{return nil,e};return &Match{s,p},nil}
func NewFixtureMatch(seed uint32,dealer int,d []string)(*Match,error){if d==nil{d=FixtureDeck(seed)};return NewMatchFromDeck(dealer,d,func(n int)([]string,error){return FixtureDeck(seed+uint32(n-1)),nil})}
func NewMatch()(*Match,error){seat,e:=uniform(secureWord,4);if e!=nil{return nil,e};d,e:=SecureDeck();if e!=nil{return nil,e};return NewMatchFromDeck(int(seat),d,func(int)([]string,error){return SecureDeck()})}
func (m *Match)Snapshot()State{return clone(m.s)}
// Projection is safe only after the calling service authenticates the seat.
func (m *Match)Project(seat int)(map[string]any,error){if !seatOK(seat){return nil,errors.New("invalid seat")};s:=m.Snapshot();b,_:=json.Marshal(s);var out map[string]any;_ =json.Unmarshal(b,&out);counts:=[4]int{};for i,h:=range s.Hands{counts[i]=len(h)};delete(out,"hands");delete(out,"kitty");delete(out,"discards");out["hand"]=s.Hands[seat];out["handCounts"]=counts;out["legalBids"]=[]string{};out["legalCards"]=[]Choice{};if seat==s.Turn{out["legalBids"]=LegalBids(s);out["legalCards"]=LegalCards(s)};return out,nil}
func (m *Match)Apply(c Command)(State,error){bad:=func()(State,error){return m.Snapshot(),errors.New("illegal command")};if c.Version!=m.s.Version||c.Version>=9007199254740991||!seatOK(c.Seat)||c.Seat!=m.s.Turn||m.s.Phase=="match-complete"{return bad()};if (c.Kind!="bid"&&c.Contract!="")||(c.Kind!="exchange"&&c.Kind!="play"&&c.Card!="")||(c.Kind!="discard"&&c.Cards!=nil)||(c.Kind!="play"&&c.Nominate!=""){return bad()};s:=clone(m.s)
 redeal:=func()error{d,e:=m.provider(s.DealNumber+1);if e!=nil{return e};s,e=fresh(next(s.Dealer),d,s.DealNumber+1,s.Scores,s.CompletedHands,s.Version,s.LastSettlement);return e}
 switch c.Kind{
 case "bid":if s.Phase!="bidding"||index(LegalBids(s),c.Contract)<0{return bad()};s.Auction=append(s.Auction,Bid{c.Seat,c.Contract});if c.Contract!="pass"{s.Contract=c.Contract;s.Bidder=c.Seat};if len(s.Auction)<4{s.Turn=next(s.Turn)}else if s.Contract==""{if e:=redeal();e!=nil{return m.Snapshot(),e}}else{s.Trump=trumpOf(s.Contract);if s.Contract=="nullo"{s.Inactive=(s.Bidder+2)%4;s.Phase="nullo-exchange";s.Turn=s.Inactive}else{s.Hands[s.Bidder]=append(s.Hands[s.Bidder],s.Kitty...);s.Kitty=[]string{};s.Phase="kitty-discard";s.Turn=s.Bidder}}
 case "exchange":if s.Phase!="nullo-exchange"||remove(&s.Hands[c.Seat],c.Card)!=nil{return bad()};s.Hands[s.Bidder]=append(s.Hands[s.Bidder],c.Card);s.Phase="nullo-discard";s.Turn=s.Bidder
 case "discard":n:=0;if s.Phase=="kitty-discard"{n=6}else if s.Phase=="nullo-discard"{n=1};if n==0||len(c.Cards)!=n{return bad()};for _,card:=range c.Cards{if remove(&s.Hands[c.Seat],card)!=nil{return bad()};s.Discards=append(s.Discards,card)};s.Phase="playing";s.Turn=s.Bidder
 case "play":if s.Phase!="playing"{return bad()};ok:=false;for _,x:=range LegalCards(s){if x==(Choice{c.Card,c.Nominate}){ok=true}};if !ok{return bad()};if s.Lead==""{s.Lead=c.Nominate;if s.Lead==""{s.Lead=EffectiveSuit(c.Card,s.Trump)};if s.Trump=="no-trump"&&c.Seat==s.Bidder&&!joker(c.Card)&&index(s.LeadSuits,s.Lead)<0{s.LeadSuits=append(s.LeadSuits,s.Lead)}};if remove(&s.Hands[c.Seat],c.Card)!=nil{return bad()};s.Trick=append(s.Trick,Play{c.Seat,c.Card,c.Nominate});limit:=4;if s.Inactive>=0{limit=3};if len(s.Trick)==limit{w:=TrickWinner(s.Trick,s.Trump,s.Lead);s.Wins[w]++;s.History=append(s.History,Trick{s.Lead,s.Trick,w});s.Trick=[]Play{};s.Lead="";s.Turn=w;if len(s.History)==10||s.Contract=="nullo"&&w==s.Bidder{settle(&s)}}else{s.Turn=next(s.Turn);if s.Turn==s.Inactive{s.Turn=next(s.Turn)}}
 case "advance":if s.Phase!="hand-complete"{return bad()};if e:=redeal();e!=nil{return m.Snapshot(),e}
 default:return bad()
 };s.Version++;if e:=verify(s);e!=nil{return m.Snapshot(),e};m.s=s;return m.Snapshot(),nil
}
