package canasta

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "bytes"
 "io"
 "errors"
 "sort"
)

type Profile struct{ Hand,Draw,Canastas,Target int }
var profiles=map[int]Profile{2:{15,2,2,5000},3:{13,2,1,7500},4:{11,1,1,5000}}
type Meld struct{ Rank string `json:"rank"`; Cards []string `json:"cards"` }
type Entry struct{ Seat int `json:"seat"`; Meld int `json:"meld"`; Clean int `json:"clean"`; Mixed int `json:"mixed"`; Out int `json:"out"`; Concealed int `json:"concealed"`; Red int `json:"red"`; Hand int `json:"hand"`; Delta int `json:"delta"`; Total int `json:"total"` }
type Settlement struct{ Hand int `json:"hand"`; Dealer int `json:"dealer"`; Solo int `json:"solo"`; Out int `json:"out"`; Reason string `json:"reason"`; Entries []Entry `json:"entries"` }
type State struct{
 Rules string `json:"rules"`
 Players int `json:"players"`
 Version int `json:"version"`
 Hand int `json:"hand"`
 Dealer int `json:"dealer"`
 Scores []int `json:"scores"`
 History []Settlement `json:"history"`
 Events []map[string]any `json:"events"`
 Stock []string `json:"stock"`
 Hands [][]string `json:"hands"`
 Reds [][]string `json:"reds"`
 Melds [][]Meld `json:"melds"`
 Discard []string `json:"discard"`
 Solo int `json:"solo"`
 Ever []bool `json:"ever"`
 Turn int `json:"turn"`
 Phase string `json:"phase"`
 Permission string `json:"permission"`
 Drawn string `json:"drawn"`
 Prior bool `json:"prior"`
 UsedExisting bool `json:"usedExisting"`
 Created []string `json:"created"`
 Additional bool `json:"additional"`
 Out int `json:"out"`
 Concealed bool `json:"concealed"`
 Reason string `json:"reason"`
 Winners []int `json:"winners"`
}
type Command struct{ Type string `json:"type"`; Seat int `json:"seat"`; Version int `json:"version"`; Melds []Meld `json:"melds,omitempty"`; Card string `json:"card,omitempty"`; Discard string `json:"discard,omitempty"`; Concealed bool `json:"concealed,omitempty"`; Accept *bool `json:"accept,omitempty"` }
type Result struct{ OK bool `json:"ok"`; State *State `json:"state"`; Error string `json:"error"` }
type ruleError string
func require(ok bool,code string){if !ok{panic(ruleError(code))}}
func safe(f func())(err error){defer func(){if v:=recover();v!=nil{if e,ok:=v.(ruleError);ok{err=errors.New(string(e))}else{panic(v)}}}();f();return}
func clone(s *State)*State{b,e:=json.Marshal(s);if e!=nil{panic(e)};var n State;if e=json.Unmarshal(b,&n);e!=nil{panic(e)};return &n}
func Canonical(x any)[]byte{b,e:=json.Marshal(x);if e!=nil{panic(e)};var v any;if e=json.Unmarshal(b,&v);e!=nil{panic(e)};b,e=json.Marshal(v);if e!=nil{panic(e)};return b}
func Hash(s *State)string{h:=sha256.Sum256(Canonical(s));return hex.EncodeToString(h[:])}
func seats(s *State)[]int{a:=[]int{};for i:=0;i<s.Players;i++{a=append(a,i)};return a}
func owner(s *State,i int)int{if s.Players==4{return i%2};if s.Players==3&&s.Solo>=0&&i!=s.Solo{for _,j:=range seats(s){if j!=s.Solo{return j}}};return i}
func members(s *State,i int)[]int{a:=[]int{};for _,j:=range seats(s){if owner(s,j)==owner(s,i){a=append(a,j)}};return a}
func partner(s *State,i int)int{for _,j:=range members(s,i){if j!=i{return j}};return -1}
func melds(s *State,i int)[]Meld{return s.Melds[owner(s,i)]}
func opened(s *State,i int)bool{for _,m:=range melds(s,i){if m.Rank!="3"{return true}};return false}
func canastas(s *State,i int)int{n:=0;for _,m:=range melds(s,i){if m.Rank!="3"&&len(m.Cards)>=7{n++}};return n}
func eligible(s *State,i int)bool{return canastas(s,i)>=profiles[s.Players].Canastas&&s.Permission!="no"}
func drawOne(s *State,i int)bool{for len(s.Stock)>0{c:=s.Stock[0];s.Stock=s.Stock[1:];if red(c){s.Reds[i]=append(s.Reds[i],c)}else{s.Hands[i]=append(s.Hands[i],c);return true}};return false}
func setup(s *State,d []string){require(validDeck(d),"deck");s.Stock=append([]string{},d...);s.Hands=make([][]string,s.Players);s.Reds=make([][]string,s.Players);s.Melds=make([][]Meld,s.Players);for i:=range s.Hands{s.Hands[i]=[]string{};s.Reds[i]=[]string{};s.Melds[i]=[]Meld{}};s.Discard=[]string{};s.Solo=-1;s.Ever=make([]bool,s.Players);s.Turn=(s.Dealer+1)%s.Players;s.Phase="draw";s.Permission="none";s.Drawn="none";s.Prior=false;s.UsedExisting=false;s.Created=[]string{};s.Additional=false;s.Out=-1;s.Concealed=false;s.Reason="";s.Winners=[]int{}
 for j:=0;j<profiles[s.Players].Hand;j++{for k:=0;k<s.Players;k++{i:=(s.Turn+k)%s.Players;c:=s.Stock[0];s.Stock=s.Stock[1:];if red(c){s.Reds[i]=append(s.Reds[i],c)}else{s.Hands[i]=append(s.Hands[i],c)}}}
 for k:=0;k<s.Players;k++{i:=(s.Turn+k)%s.Players;for len(s.Hands[i])<profiles[s.Players].Hand&&drawOne(s,i){}}
 for len(s.Stock)>0{c:=s.Stock[0];s.Stock=s.Stock[1:];s.Discard=append(s.Discard,c);if !wild(c)&&!red(c){break}}
 if len(s.Stock)==0&&(len(s.Discard)==0||wild(last(s.Discard))||red(last(s.Discard))){settle(s,-1,false,"stock")}
}
func New(players int)(*State,error){if _,ok:=profiles[players];!ok{return nil,errors.New("profile")};d,e:=Shuffle();if e!=nil{return nil,e};dealer,e:=uniform(players);if e!=nil{return nil,e};return NewFixture(players,dealer,d)}
func NewFixture(players,dealer int,d []string)(s *State,err error){err=safe(func(){_,ok:=profiles[players];require(ok&&dealer>=0&&dealer<players,"profile");s=&State{Rules:"1.0.0",Players:players,Hand:1,Dealer:dealer,Scores:make([]int,players),History:[]Settlement{},Events:[]map[string]any{{"type":"start","dealer":dealer,"deck":append([]string{},d...)}}};setup(s,d);validate(s)});if err!=nil{return nil,err};return}
func advance(s *State,i int){s.Turn=(i+1)%s.Players;s.Phase="draw";s.Permission="none";s.Drawn="none";s.Prior=s.Ever[s.Turn];s.UsedExisting=false;s.Created=[]string{};s.Additional=false}
func goOut(s *State,i int,c Command){require(s.Permission!="no","permission-denied");require(!c.Concealed||(!s.Prior&&!s.UsedExisting),"concealed");batches(s,i,c.Melds,true,c.Concealed&&s.Drawn=="stock","");if c.Discard!=""{takeOwned(s,i,[]string{c.Discard});s.Discard=append(s.Discard,c.Discard)};require(len(s.Hands[i])==0&&eligible(s,i),"go-out");if c.Concealed{own:=false;for _,m:=range melds(s,i){if has(s.Created,m.Rank)&&m.Rank!="3"&&len(m.Cards)>=7{own=true}};require(!s.UsedExisting&&own,"concealed")};settle(s,i,c.Concealed,"out")}
func phaseActions(s *State,i int)[]string{a:=[]string{};if i<0||i>=s.Players{return a};if s.Phase=="permission"{if partner(s,s.Turn)==i{return []string{"respond"}};return a};if i!=s.Turn||s.Phase=="match"{return a};if s.Phase=="hand"{return []string{"next"}};if s.Phase=="draw"{if !mandatory(s,i){a=append(a,"draw")};if _,ok:=capturePlan(s,i);ok{a=append(a,"capture")};return a};if s.Permission=="yes"{return []string{"out"}};a=[]string{"meld","discard"};if s.Permission!="no"{a=append(a,"out")};if !s.Additional&&s.Permission=="none"&&partner(s,i)>=0&&len(s.Hands[i])>=2{a=append(a,"ask")};return a}
func Project(s *State,i int)(map[string]any,error){if i<0||i>=s.Players{return nil,errors.New("seat")};n:=clone(s);counts:=[]int{};for _,h:=range n.Hands{counts=append(counts,len(h))};return map[string]any{"rules":n.Rules,"players":n.Players,"version":n.Version,"hand":n.Hand,"dealer":n.Dealer,"turn":n.Turn,"phase":n.Phase,"solo":n.Solo,"scores":n.Scores,"handCards":n.Hands[i],"handCounts":counts,"stockCount":len(n.Stock),"discardTop":last(n.Discard),"discardCount":len(n.Discard),"frozen":frozen(n,i),"reds":n.Reds,"melds":n.Melds,"permission":n.Permission,"history":n.History,"winners":n.Winners,"actions":Actions(n,i)},nil}
func Apply(s *State,c Command,nextDeck []string)Result{if s==nil{return Result{false,s,"state"}};n:=clone(s);err:=safe(func(){validate(s);require(c.Seat>=0&&c.Seat<s.Players&&c.Version==s.Version,"command-version-seat");require(len(c.Melds)<=12,"command-shape");for _,m:=range c.Melds{require(len(m.Cards)<=108,"command-shape")};require(has(phaseActions(s,c.Seat),c.Type),"action");i:=c.Seat;switch c.Type{case "draw":got:=0;for j:=0;j<profiles[n.Players].Draw;j++{if !drawOne(n,i){break};got++};if got==0{settle(n,-1,false,"stock")}else{n.Phase="meld";n.Drawn="stock"}
 case "capture":capture(n,i,c.Melds)
 case "meld":batches(n,i,c.Melds,false,false,"");require(len(c.Melds)>0&&len(n.Hands[i])>0&&(len(n.Hands[i])>=2||eligible(n,i)),"no-legal-discard");n.Additional=true
 case "discard":takeOwned(n,i,[]string{c.Card});n.Discard=append(n.Discard,c.Card);if len(n.Hands[i])==0{require(eligible(n,i),"go-out");settle(n,i,false,"out")}else{advance(n,i)}
 case "out":goOut(n,i,c)
 case "ask":goOut(clone(n),i,c);n.Phase="permission";n.Permission="pending"
 case "respond":require(c.Accept!=nil,"response");if *c.Accept{n.Permission="yes"}else{n.Permission="no"};n.Phase="meld"
 case "next":n.Hand++;n.Dealer=(n.Dealer+1)%n.Players;if nextDeck==nil{var e error;nextDeck,e=Shuffle();require(e==nil,"entropy")};setup(n,nextDeck)
 default:require(false,"action")};n.Version++;var event map[string]any;b,_:=json.Marshal(c);_ = json.Unmarshal(b,&event);if c.Type=="next"{event["deck"]=append([]string{},nextDeck...)};n.Events=append(n.Events,event);validate(n)});if err!=nil{return Result{false,s,err.Error()}};return Result{true,n,""}}
func sorted(a []string)[]string{sort.Strings(a);return a}
func sortMelds(a []Meld){sort.SliceStable(a,func(i,j int)bool{return less(a[i].Rank,a[j].Rank)})}

 // ExpirePermission is an authority-side deadline transition. The caller must authenticate
 // the timer and persist its deadline; stale callbacks cannot mutate a subsequent turn.
func ExpirePermission(s *State,expectedVersion int)Result{if s.Phase!="permission"||s.Version!=expectedVersion{return Result{false,s,"permission-version"}};no:=false;return Apply(s,Command{Type:"respond",Seat:partner(s,s.Turn),Version:expectedVersion,Accept:&no},nil)}
func Replay(players int,events []map[string]any)(*State,error){if len(events)==0||events[0]["type"]!="start"{return nil,errors.New("journal")};type start struct{Dealer int;Deck []string};var first start;b,_:=json.Marshal(events[0]);if err:=json.Unmarshal(b,&first);err!=nil{return nil,err};s,e:=NewFixture(players,first.Dealer,first.Deck);if e!=nil{return nil,e};for _,event:=range events[1:]{var c Command;var d struct{Deck []string};b,_:=json.Marshal(event);if e=json.Unmarshal(b,&c);e!=nil{return nil,e};if e=json.Unmarshal(b,&d);e!=nil{return nil,e};if c.Type=="next"&&d.Deck==nil{return nil,errors.New("journal-deck")};r:=Apply(s,c,d.Deck);if !r.OK{return nil,errors.New("journal:"+r.Error)};s=r.State};return s,nil}

// DecodeCommand rejects missing seat/version, unknown fields and trailing JSON. The
// room authority must separately bind the authenticated caller to c.Seat.
func DecodeCommand(data []byte)(Command,error){var c Command;if len(data)>32768{return c,errors.New("command-shape")};var raw map[string]json.RawMessage;if e:=json.Unmarshal(data,&raw);e!=nil{return c,errors.New("command-shape")};for _,k:=range []string{"type","seat","version"}{v,ok:=raw[k];if !ok||bytes.Equal(v,[]byte("null")){return c,errors.New("command-shape")}};d:=json.NewDecoder(bytes.NewReader(data));d.DisallowUnknownFields();if e:=d.Decode(&c);e!=nil{return c,errors.New("command-shape")};var extra any;if e:=d.Decode(&extra);e!=io.EOF{return c,errors.New("command-shape")};return c,nil}
