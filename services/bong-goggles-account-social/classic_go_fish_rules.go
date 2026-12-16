package social

import (
 "encoding/json"
 "encoding/hex"
 "strconv"
 "strings"
 "reflect"
)

const GoFishGameID="go-fish"
var gfRanks=[]string{"ace","2","3","4","5","6","7","8","9","10","jack","queen","king"}
var gfSuits=[]string{"clubs","diamonds","hearts","spades"}
type gfRules struct{}
type gfState struct {
 Revision int `json:"revision"`
 Game int `json:"game"`
 Dealer int `json:"dealer"`
 Hands [][]string `json:"hands"`
 Books [][]string `json:"books"`
 Pond []string `json:"pond"`
 Wins []int `json:"wins"`
 Between bool `json:"between"`
}
type gfMove struct{Type string `json:"type"`;Revision int `json:"revision"`;Target *int `json:"target,omitempty"`;Rank string `json:"rank,omitempty"`}
func NewGoFishRulesAdapter()(*RulesAdapter,error){return NewRulesAdapter(gfRules{})}
func(gfRules)Definition()RuleDefinition{return RuleDefinition{GoFishGameID,"v1","GF-3 authoritative Go Fish, private server shuffle, complete books, clockwise turns, best of one three or five."}}
func(gfRules)MaxReplayActions()int{return 8192}
func gfFormat(v string)int{switch v{case "best-of-1":return 1;case "best-of-3":return 3;case "best-of-5":return 5};return 0}
func(gfRules)DefaultVariant(n int)(string,error){if n<2||n>4{return "",ErrInvalid};return "best-of-1",nil}
func(gfRules)VariantForSeats(r ClassicRoom,s []ClassicSeat)(string,error){v:=r.Format;if v==""{v="best-of-1"};if len(s)<2||len(s)>4||gfFormat(v)==0{return "",ErrInvalid};return v,nil}
func gfRank(c string)string{return strings.SplitN(c,":",2)[0]}
func gfHas(h []string,r string)bool{for _,c:=range h{if gfRank(c)==r{return true}};return false}
func gfCollect(s *gfState,i int){for _,r:=range gfRanks{n:=0;for _,c:=range s.Hands[i]{if gfRank(c)==r{n++}};if n==4{h:=[]string{};for _,c:=range s.Hands[i]{if gfRank(c)!=r{h=append(h,c)}};s.Hands[i]=h;s.Books[i]=append(s.Books[i],r)}}}
func gfDraw(s *gfState,i int)string{n:=len(s.Pond);if n==0{return ""};c:=s.Pond[n-1];s.Pond=s.Pond[:n-1];s.Hands[i]=append(s.Hands[i],c);gfCollect(s,i);return c}
func gfBookCount(s gfState)int{n:=0;for _,b:=range s.Books{n+=len(b)};return n}
func gfWinner(scores []int)*int{best:=-1;var w *int;for i,n:=range scores{if n>best{best=n;x:=i;w=&x}else if n==best{w=nil}};return w}
func gfAdvance(f *RuleFrame,s *gfState,start int)error{
 if gfBookCount(*s)==13{scores:=make([]int,f.SeatCount);for i,b:=range s.Books{scores[i]=len(b)};if w:=gfWinner(scores);w!=nil{s.Wins[*w]++};f.Turn=-1;s.Between=true;return nil}
 for offset:=0;offset<f.SeatCount;offset++{i:=(start+offset)%f.SeatCount;if len(s.Hands[i])==0{gfDraw(s,i)};if gfBookCount(*s)==13{return gfAdvance(f,s,start)};if len(s.Hands[i])==0{continue};other:=-1;for j,h:=range s.Hands{if j!=i&&len(h)>0{other=j;break}};if other<0{gfDraw(s,(i+1)%f.SeatCount)};f.Turn=i;return nil};return ErrInvalid
}
func gfDeal(f *RuleFrame,s *gfState)error{
 raw,e:=hex.DecodeString(f.Seed);if e!=nil||len(raw)!=32{return ErrInvalid};var seed [32]byte;copy(seed[:],raw)
 rng:=RuleRandom{Seed:seed,Domain:"go-fish-v1-game-"+strconv.Itoa(s.Game)}
 s.Pond=[]string{};for _,suit:=range gfSuits{for _,r:=range gfRanks{s.Pond=append(s.Pond,r+":"+suit)}}
 for i:=51;i>0;i--{j,e:=rng.Intn(uint64(i+1));if e!=nil{return e};s.Pond[i],s.Pond[j]=s.Pond[j],s.Pond[i]}
 s.Hands=make([][]string,f.SeatCount);s.Books=make([][]string,f.SeatCount);s.Between=false
 for i:=range s.Hands{s.Hands[i]=[]string{};s.Books[i]=[]string{}}
 count:=5;if f.SeatCount==2{count=7}
 for k:=0;k<count;k++{for j:=1;j<=f.SeatCount;j++{i:=(s.Dealer+j)%f.SeatCount;gfDraw(s,i)}}
 return gfAdvance(f,s,(s.Dealer+1)%f.SeatCount)
}
func gfFrame(f RuleFrame,s gfState)(RuleFrame,error){
 f.Round=s.Game;f.Phase="active";f.Terminal=false;f.Winner=nil;f.Scores=make([]int64,f.SeatCount)
 for i,b:=range s.Books{f.Scores[i]=int64(len(b))}
 if s.Between{end:=s.Game>=gfFormat(f.Variant);for _,n:=range s.Wins{end=end||n>gfFormat(f.Variant)/2};if end{f.Terminal=true;f.Phase="finished";f.Turn=-1;totals:=s.Wins;if gfFormat(f.Variant)==1{totals=make([]int,f.SeatCount);for i,b:=range s.Books{totals[i]=len(b)}};f.Winner=gfWinner(totals)}else{f.Turn=(s.Dealer+1)%f.SeatCount}}
 var e error;f.Data,e=json.Marshal(s);return f,e
}
func(gfRules)Initial(seed [32]byte,n int,b *RuleBudget)(RuleFrame,error){return gfRules{}.InitialVariant(seed,n,"best-of-1",b)}
func(gfRules)InitialVariant(seed [32]byte,n int,v string,b *RuleBudget)(RuleFrame,error){
 if n<2||n>4||gfFormat(v)==0{return RuleFrame{},ErrInvalid};if e:=b.Charge(64);e!=nil{return RuleFrame{},e};f:=RuleFrame{SeatCount:n,Variant:v,Seed:hex.EncodeToString(seed[:]),Turn:0,Round:1};s:=gfState{Game:1,Dealer:n-1,Wins:make([]int,n)};if e:=gfDeal(&f,&s);e!=nil{return f,e};return gfFrame(f,s)
}
func gfDecode(f RuleFrame)(gfState,error){
 var s gfState;n:=f.SeatCount;if n<2||n>4||gfFormat(f.Variant)==0||!strictRuleJSON(f.Data,&s)||len(s.Hands)!=n||len(s.Books)!=n||len(s.Wins)!=n||s.Revision<0||s.Revision>8192||s.Game<1||s.Game>gfFormat(f.Variant)||s.Dealer<0||s.Dealer>=n{return s,ErrInvalid}
 seen:=map[string]bool{};deck:=map[string]bool{};for _,r:=range gfRanks{for _,suit:=range gfSuits{deck[r+":"+suit]=true}}
 add:=func(c string)bool{if seen[c]||!deck[c]{return false};seen[c]=true;return true}
 for _,c:=range s.Pond{if !add(c){return s,ErrInvalid}}
 for i,h:=range s.Hands{counts:=map[string]int{};for _,c:=range h{if !add(c){return s,ErrInvalid};counts[gfRank(c)]++;if counts[gfRank(c)]>=4{return s,ErrInvalid}};for _,r:=range s.Books[i]{for _,suit:=range gfSuits{if !add(r+":"+suit){return s,ErrInvalid}}};if s.Wins[i]<0||s.Wins[i]>s.Game{return s,ErrInvalid}}
 if len(seen)!=52||s.Between!=(gfBookCount(s)==13){return s,ErrInvalid}
 d,e:=gfFrame(f,s);if e!=nil||d.Round!=f.Round||d.Phase!=f.Phase||d.Terminal!=f.Terminal||d.Turn!=f.Turn||!reflect.DeepEqual(d.Scores,f.Scores)||!reflect.DeepEqual(d.Winner,f.Winner){return s,ErrInvalid}
 if !f.Terminal&&(f.Turn<0||f.Turn>=n||!s.Between&&len(s.Hands[f.Turn])==0){return s,ErrInvalid};return s,nil
}
func(gfRules)Validate(f RuleFrame)error{_,e:=gfDecode(f);return e}
func gfLegal(f RuleFrame,s gfState,seat int)[]gfMove{
 out:=[]gfMove{};if f.Terminal||seat!=f.Turn{return out};if s.Between{return append(out,gfMove{Type:"next-game",Revision:s.Revision})}
 for _,r:=range gfRanks{if !gfHas(s.Hands[seat],r){continue};for i,h:=range s.Hands{if i!=seat&&len(h)>0{x:=i;out=append(out,gfMove{Type:"ask",Revision:s.Revision,Target:&x,Rank:r})}}};return out
}
func(gfRules)Legal(f RuleFrame,seat int,b *RuleBudget)([]json.RawMessage,error){if e:=b.Charge(64);e!=nil{return nil,e};s,e:=gfDecode(f);if e!=nil{return nil,e};out:=[]json.RawMessage{};for _,m:=range gfLegal(f,s,seat){r,_:=json.Marshal(m);out=append(out,r)};return out,nil}
func(gfRules)Step(f RuleFrame,seat int,raw json.RawMessage,b *RuleBudget)(RuleFrame,error){
 if e:=b.Charge(64);e!=nil{return f,e};s,e:=gfDecode(f);if e!=nil{return f,e};var m gfMove;if !strictRuleJSON(raw,&m){return f,ErrInvalid};ok:=false;for _,a:=range gfLegal(f,s,seat){if reflect.DeepEqual(a,m){ok=true;break}};if !ok{return f,ErrInvalid}
 if m.Type=="next-game"{s.Game++;s.Dealer=(s.Dealer+1)%f.SeatCount;if e=gfDeal(&f,&s);e!=nil{return f,e}}else{target:=*m.Target;keep:=[]string{};count:=0;for _,c:=range s.Hands[target]{if gfRank(c)==m.Rank{s.Hands[seat]=append(s.Hands[seat],c);count++}else{keep=append(keep,c)}};s.Hands[target]=keep;next:=seat;if count>0{gfCollect(&s,seat)}else{if gfRank(gfDraw(&s,seat))!=m.Rank{next=(seat+1)%f.SeatCount}};if e=gfAdvance(&f,&s,next);e!=nil{return f,e}}
 s.Revision++;return gfFrame(f,s)
}
func(gfRules)View(f RuleFrame,seat int)(json.RawMessage,error){s,e:=gfDecode(f);if e!=nil||seat<0||seat>=f.SeatCount{return nil,ErrInvalid};sizes:=make([]int,f.SeatCount);for i,h:=range s.Hands{sizes[i]=len(h)};return json.Marshal(map[string]any{"seat":seat,"variant":f.Variant,"players":f.SeatCount,"revision":s.Revision,"game":s.Game,"bestOf":gfFormat(f.Variant),"phase":f.Phase,"betweenGames":s.Between&&!f.Terminal,"turn":f.Turn,"hand":s.Hands[seat],"sizes":sizes,"books":s.Books,"pondCount":len(s.Pond),"scores":f.Scores,"wins":s.Wins,"winner":f.Winner})}
