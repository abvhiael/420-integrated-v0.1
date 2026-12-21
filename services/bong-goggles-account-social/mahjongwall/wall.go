// Package mahjongwall implements the frozen MJ-3.2 inventory and shared wall.
package mahjongwall

import (
 "crypto/rand"
 "encoding/binary"
 "errors"
 "fmt"
)
const Ruleset = "hong-kong-mahjong-bonggoggles-v1"
const Revision = "1.0.0"
const RulesetBlob = "d93a159a74e08ced2f2595b3838f1f449df022a3"
type Tile struct { ID string; Face string; Bonus bool }
var flowers=[]string{"flower-plum","flower-orchid","flower-chrysanthemum","flower-bamboo"}
var seasons=[]string{"season-spring","season-summer","season-autumn","season-winter"}
var cannabis=[]string{"special-leaf","special-bong","special-jar","special-bud"}
var inventory,byID,traditional=makeInventory()
func makeInventory()([]Tile,map[string]Tile,map[string]bool){
 faces:=[]string{}
 for _,s:=range []string{"wan","bamboo","circle"}{for i:=1;i<=9;i++{faces=append(faces,fmt.Sprintf("%s-%d",s,i))}}
 for _,w:=range []string{"east","south","west","north"}{faces=append(faces,"wind-"+w)}
 for _,d:=range []string{"red","green","white"}{faces=append(faces,"dragon-"+d)}
 faces=append(faces,flowers...);faces=append(faces,seasons...);faces=append(faces,cannabis...)
 list:=[]Tile{};idx:=map[string]Tile{};trad:=map[string]bool{}
 for i,f:=range faces{n:=4;if i>=34{n=1};if i>=34&&i<42{trad[f]=true};for j:=1;j<=n;j++{t:=Tile{fmt.Sprintf("%s#%d",f,j),f,i>=34};list=append(list,t);idx[t.ID]=t}}
 return list,idx,trad
}
func Inventory()[]Tile{return append([]Tile(nil),inventory...)}
type Player struct{Hand []string `json:"hand"`;Bonuses []string `json:"bonuses"`;Pending []string `json:"pending"`}
type Discard struct{Seat int `json:"seat"`;ID string `json:"id"`}
type Draw struct{Seat int `json:"seat"`;ID string `json:"id"`;Source string `json:"source"`;Exhausted bool `json:"exhausted"`}
type State struct{
 Ruleset string `json:"ruleset"`;Revision string `json:"revision"`;Wall []string `json:"wall"`
 Head int `json:"head"`;Tail int `json:"tail"`;Dealer int `json:"dealer"`;Turn int `json:"turn"`
 Phase string `json:"phase"`;Reason *string `json:"reason"`;Winner *int `json:"winner"`
 Players []Player `json:"players"`;Discards []Discard `json:"discards"`;LastDraw *Draw `json:"lastDraw"`
}
type Stack struct{Stack int `json:"stack"`;Capacity int `json:"capacity"`;Remaining int `json:"remaining"`}
type Side struct{Seat int `json:"seat"`;Stacks []Stack `json:"stacks"`}
var errState=errors.New("invalid mahjong wall state or transition")
func validSeat(s int)bool{return s>=0&&s<4}
func permutation(w []string)bool{if len(w)!=148{return false};seen:=map[string]bool{};for _,id:=range w{if _,ok:=byID[id];!ok||seen[id]{return false};seen[id]=true};return true}
type word func()(uint32,error)
func cryptoWord()(uint32,error){var b [4]byte;if _,e:=rand.Read(b[:]);e!=nil{return 0,e};return binary.LittleEndian.Uint32(b[:]),nil}
func fixtureWord(seed uint32)word{x:=seed;if x==0{x=0x6d2b79f5};return func()(uint32,error){x^=x<<13;x^=x>>17;x^=x<<5;return x,nil}}
func uniform(next word,n int)(int,error){limit:=uint64(1)<<32;limit-=limit%uint64(n);for{x,e:=next();if e!=nil{return 0,e};if uint64(x)<limit{return int(uint64(x)%uint64(n)),nil}}}
func shuffled(next word)([]string,error){w:=make([]string,len(inventory));for i,t:=range inventory{w[i]=t.ID};for i:=len(w)-1;i>0;i--{j,e:=uniform(next,i+1);if e!=nil{return nil,e};w[i],w[j]=w[j],w[i]};return w,nil}
func SecureWall()([]string,error){return shuffled(cryptoWord)}
func SeededWall(seed uint32)[]string{w,_:=shuffled(fixtureWord(seed));return w}
func NewSecureGame()(State,error){w,e:=SecureWall();if e!=nil{return State{},e};d,e:=uniform(cryptoWord,4);if e!=nil{return State{},e};return deal(w,d)}
func NewSeededFixture(seed uint32)(State,error){next:=fixtureWord(seed);w,e:=shuffled(next);if e!=nil{return State{},e};d,e:=uniform(next,4);if e!=nil{return State{},e};return deal(w,d)}
func GameFromFixtureWall(w []string,dealer int)(State,error){return deal(w,dealer)}
func great(p Player)bool{n:=0;for _,id:=range p.Bonuses{if traditional[byID[id].Face]{n++}};return n==8}
func terminal(s *State,reason string,winner *int){s.Phase="terminal";s.Reason=&reason;s.Winner=winner}
func take(s *State,source string)string{if s.Head==s.Tail{return ""};if source=="live"{id:=s.Wall[s.Head];s.Head++;return id};s.Tail--;return s.Wall[s.Tail]}
func acquire(s *State,seat int,id,source string){p:=&s.Players[seat];for id!=""{if !byID[id].Bonus{p.Hand=append(p.Hand,id);s.LastDraw=&Draw{seat,id,source,s.Head==s.Tail};return};p.Bonuses=append(p.Bonuses,id);if great(*p){terminal(s,"great-flowers",&seat);return};source="replacement";id=take(s,source)};terminal(s,"wall-exhausted",nil)}
func deal(w []string,dealer int)(State,error){
 if !permutation(w)||!validSeat(dealer){return State{},errState}
 s:=State{Ruleset:Ruleset,Revision:Revision,Wall:append([]string{},w...),Tail:148,Dealer:dealer,Turn:dealer,Phase:"discard",Players:make([]Player,4),Discards:[]Discard{}}
 for i:=range s.Players{s.Players[i]=Player{[]string{},[]string{},[]string{}}}
 for b:=0;b<3;b++{for j:=0;j<4;j++{seat:=(dealer+j)%4;for k:=0;k<4;k++{s.Players[seat].Pending=append(s.Players[seat].Pending,take(&s,"live"))}}}
 for j:=0;j<4;j++{seat:=(dealer+j)%4;s.Players[seat].Pending=append(s.Players[seat].Pending,take(&s,"live"))}
 s.Players[dealer].Pending=append(s.Players[dealer].Pending,take(&s,"live"))
 for j:=0;j<4&&s.Phase!="terminal";j++{seat:=(dealer+j)%4;p:=&s.Players[seat];for len(p.Pending)>0&&s.Phase!="terminal"{id:=p.Pending[0];p.Pending=p.Pending[1:];acquire(&s,seat,id,"deal")}}
 s.LastDraw=nil
 return s,Validate(s)
}
func Remaining(s State)int{return s.Tail-s.Head}
func WallLayout(s State)([]Side,error){if e:=Validate(s);e!=nil{return nil,e};out:=make([]Side,4);for side:=0;side<4;side++{out[side]=Side{Seat:(s.Dealer+side)%4,Stacks:make([]Stack,19)};for stack:=0;stack<19;stack++{start:=side*37+stack*2;end:=start+2;if end>(side+1)*37{end=(side+1)*37};n:=0;for i:=start;i<end;i++{if i>=s.Head&&i<s.Tail{n++}};out[side].Stacks[stack]=Stack{stack,end-start,n}}};return out,nil}
func has(a []string,id string)bool{for _,v:=range a{if v==id{return true}};return false}
func Validate(s State)error{
 if s.Ruleset!=Ruleset||s.Revision!=Revision||!permutation(s.Wall)||s.Head<53||s.Head>s.Tail||s.Tail>148||!validSeat(s.Dealer)||!validSeat(s.Turn)||len(s.Players)!=4||s.Discards==nil{return errState}
 if s.Phase!="discard"&&s.Phase!="claims"&&s.Phase!="draw"&&s.Phase!="terminal"{return errState}
 if s.Phase=="terminal"{if s.Reason==nil{return errState};switch *s.Reason{case "great-flowers":if s.Winner==nil||!validSeat(*s.Winner){return errState};case "wall-exhausted":if s.Winner!=nil||Remaining(s)!=0{return errState};default:return errState}}else if s.Reason!=nil||s.Winner!=nil{return errState}
 seen:=map[string]bool{};idx:=map[string]int{};for i,id:=range s.Wall{idx[id]=i}
 own:=func(id string,zone int)bool{t,ok:=byID[id];i:=idx[id];if !ok||seen[id]||(i>=s.Head&&i<s.Tail)||(zone==0&&t.Bonus)||(zone==1&&!t.Bonus){return false};seen[id]=true;return true}
 for seat,p:=range s.Players{if p.Hand==nil||p.Bonuses==nil||p.Pending==nil{return errState};for _,id:=range p.Hand{if !own(id,0){return errState}};for _,id:=range p.Bonuses{if !own(id,1){return errState}};for _,id:=range p.Pending{if !own(id,2){return errState}};if s.Phase!="terminal"{n:=13;if s.Phase=="discard"&&seat==s.Turn{n++};if len(p.Pending)!=0||great(p)||len(p.Hand)!=n{return errState}}}
 for i,d:=range s.Discards{if !validSeat(d.Seat)||d.Seat!=(s.Dealer+i)%4||!own(d.ID,0){return errState}}
 if len(seen)!=148-Remaining(s){return errState}
 if s.Phase=="terminal"&&*s.Reason=="great-flowers"&&!great(s.Players[*s.Winner]){return errState}
 expected:=s.Dealer+len(s.Discards);if s.Phase=="claims"{if len(s.Discards)==0{return errState};expected--}
 if s.Phase!="terminal"&&s.Turn!=expected%4{return errState};if s.Phase=="draw"&&Remaining(s)==0{return errState}
 if d:=s.LastDraw;d!=nil{if !validSeat(d.Seat)||(d.Source!="live"&&d.Source!="replacement")||!has(s.Players[d.Seat].Hand,d.ID)||d.Seat!=s.Turn||s.Phase!="discard"||d.Exhausted!=(Remaining(s)==0){return errState}}
 return nil
}
func clone(s State)State{n:=s;n.Wall=append([]string{},s.Wall...);n.Discards=append([]Discard{},s.Discards...);n.Players=make([]Player,4);for i,p:=range s.Players{n.Players[i]=Player{append([]string{},p.Hand...),append([]string{},p.Bonuses...),append([]string{},p.Pending...)}};if s.LastDraw!=nil{d:=*s.LastDraw;n.LastDraw=&d};if s.Reason!=nil{v:=*s.Reason;n.Reason=&v};if s.Winner!=nil{v:=*s.Winner;n.Winner=&v};return n}
// Trusted transitions only: later claim adjudication must authorize ResolveUnclaimed.
func DiscardTile(s State,seat int,id string)(State,error){if Validate(s)!=nil||s.Phase!="discard"||seat!=s.Turn||!has(s.Players[seat].Hand,id){return State{},errState};n:=clone(s);p:=&n.Players[seat];for i,x:=range p.Hand{if x==id{p.Hand=append(p.Hand[:i],p.Hand[i+1:]...);break}};n.Discards=append(n.Discards,Discard{seat,id});n.LastDraw=nil;n.Phase="claims";return n,Validate(n)}
func ResolveUnclaimed(s State)(State,error){if Validate(s)!=nil||s.Phase!="claims"{return State{},errState};n:=clone(s);if Remaining(n)==0{terminal(&n,"wall-exhausted",nil)}else{n.Turn=(n.Turn+1)%4;n.Phase="draw"};return n,Validate(n)}
func DrawLive(s State,seat int)(State,error){if Validate(s)!=nil||s.Phase!="draw"||seat!=s.Turn{return State{},errState};n:=clone(s);n.Phase="discard";acquire(&n,seat,take(&n,"live"),"live");return n,Validate(n)}
