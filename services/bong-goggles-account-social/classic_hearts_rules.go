package social

import (
 "encoding/json"
 "encoding/hex"
 "strconv"
 "sort"
 "reflect"
 "strings"
)

const HeartsGameID="hearts"
type hrRules struct{}
type hrCard struct{Seat int `json:"seat"`; Card string `json:"card"`}
type hrTrick struct{Winner int `json:"winner"`; Cards []hrCard `json:"cards"`}
type hrRound struct{Raw []int64 `json:"raw"`; Points []int64 `json:"points"`}
type hrState struct{
 Revision int `json:"revision"`
 Dealer int `json:"dealer"`
 Hands [][]string `json:"hands"`
 Passes [][]string `json:"passes"`
 Trick []hrCard `json:"trick"`
 Completed []hrTrick `json:"completed"`
 History []hrRound `json:"history"`
 Broken bool `json:"broken"`
}
type hrMove struct{Type string `json:"type"`;Revision int `json:"revision"`;Cards []string `json:"cards,omitempty"`;Card string `json:"card,omitempty"`}
var hrRanks=[]string{"2","3","4","5","6","7","8","9","10","j","q","k","a"}
var hrSuits=[]string{"clubs","diamonds","hearts","spades"}
var hrDirections=[]string{"left","right","across","hold"}
var hrOffsets=[]int{1,3,2,0}
func NewHeartsRulesAdapter()(*RulesAdapter,error){return NewRulesAdapter(hrRules{})}
func(hrRules)Definition()RuleDefinition{return RuleDefinition{HeartsGameID,"v1","HR-3 standard four-player Hearts: private simultaneous exchange, sequential submission, follow suit, opening two of clubs, first trick restrictions, broken hearts, moon scoring and target 100."}}
func(hrRules)MaxReplayActions()int{return 8192}
func hrSuit(c string)string{p:=strings.Split(c,":");if len(p)!=2{return ""};return p[1]}
func hrRank(c string)int{p:=strings.Split(c,":");for i,r:=range hrRanks{if p[0]==r{return i+2}};return 0}
func hrPenalty(c string)int64{if c=="q:spades"{return 13};if hrSuit(c)=="hearts"{return 1};return 0}
func hrHas(h []string,c string)bool{for _,x:=range h{if x==c{return true}};return false}
func hrDeck()[]string{d:=[]string{};for _,s:=range hrSuits{for _,r:=range hrRanks{d=append(d,r+":"+s)}};return d}
func hrDeal(f *RuleFrame,s *hrState)error{
 raw,e:=hex.DecodeString(f.Seed);if e!=nil||len(raw)!=32{return ErrInvalid};var seed [32]byte;copy(seed[:],raw)
 rng:=RuleRandom{Seed:seed,Domain:"hearts-v1-round-"+strconv.Itoa(f.Round)}
 d:=hrDeck();for i:=51;i>0;i--{j,e:=rng.Intn(uint64(i+1));if e!=nil{return e};d[i],d[j]=d[j],d[i]}
 s.Hands=make([][]string,4);s.Passes=make([][]string,4);s.Trick=[]hrCard{};s.Completed=[]hrTrick{};s.Broken=false
 for i:=0;i<52;i++{j:=(s.Dealer+1+i)%4;s.Hands[j]=append(s.Hands[j],d[i])};for _,h:=range s.Hands{sort.Strings(h)}
 f.Phase="pass";f.Turn=(s.Dealer+1)%4
 if hrOffsets[(f.Round-1)%4]==0{f.Phase="play";f.Turn=hrOpening(s.Hands)}
 return nil
}
func hrOpening(h [][]string)int{for i,c:=range h{if hrHas(c,"2:clubs"){return i}};return -1}
func hrEncode(f RuleFrame,s hrState)(RuleFrame,error){var e error;f.Data,e=json.Marshal(s);return f,e}
func(hrRules)Initial(seed [32]byte,n int,b *RuleBudget)(RuleFrame,error){
 if n!=4{return RuleFrame{},ErrInvalid};if e:=b.Charge(64);e!=nil{return RuleFrame{},e}
 f:=RuleFrame{SeatCount:4,Round:1,Seed:hex.EncodeToString(seed[:]),Scores:make([]int64,4)}
 s:=hrState{Dealer:3,History:[]hrRound{}};if e:=hrDeal(&f,&s);e!=nil{return f,e};return hrEncode(f,s)
}
func hrWinner(c []hrCard)int{w:=c[0];for _,x:=range c[1:]{if hrSuit(x.Card)==hrSuit(w.Card)&&hrRank(x.Card)>hrRank(w.Card){w=x}};return w.Seat}
func hrPoints(raw []int64)[]int64{p:=append([]int64(nil),raw...);for i,n:=range raw{if n==26{for j:=range p{p[j]=26};p[i]=0}};return p}
func hrDecode(f RuleFrame)(hrState,error){
 var s hrState;if f.Variant!=""||f.SeatCount!=4||f.Round<1||f.Round>32||!strictRuleJSON(f.Data,&s)||len(s.Hands)!=4||len(s.Passes)!=4||s.Dealer<0||s.Dealer>3||s.Revision<0||s.Revision>8192||len(s.Completed)>13||len(s.Trick)>3||len(f.Scores)!=4{return s,ErrInvalid}
 // Revision is the number of authoritative moves since genesis. Each
 // completed round contains 52 plays, zero or four private passes and
 // exactly one transition to the next round (except the current round).
 if s.Dealer!=(f.Round+2)%4{return s,ErrInvalid}
 expected:=0
 for round:=1;round<f.Round;round++{expected+=53;if hrOffsets[(round-1)%4]!=0{expected+=4}}
 expected+=4*len(s.Completed)+len(s.Trick)
 if hrOffsets[(f.Round-1)%4]!=0{if f.Phase=="pass"{for _,p:=range s.Passes{if p!=nil{expected++}}}else{expected+=4}}
 if s.Revision!=expected{return s,ErrInvalid}
 seen:=map[string]bool{};deck:=map[string]bool{};for _,c:=range hrDeck(){deck[c]=true}
 add:=func(c string)bool{if !deck[c]||seen[c]{return false};seen[c]=true;return true}
 for _,h:=range s.Hands{for _,c:=range h{if !add(c){return s,ErrInvalid}}}
 broken:=false;lead:=-1;raw:=make([]int64,4)
 check:=func(cards []hrCard)bool{for i,x:=range cards{if x.Seat<0||x.Seat>3||!add(x.Card)||x.Seat!=(cards[0].Seat+i)%4{return false};if hrSuit(x.Card)=="hearts"{broken=true}};return len(cards)==0||(lead<0&&cards[0].Card=="2:clubs"||lead>=0&&cards[0].Seat==lead)}
 for _,t:=range s.Completed{if len(t.Cards)!=4||!check(t.Cards)||t.Winner!=hrWinner(t.Cards){return s,ErrInvalid};lead=t.Winner;for _,c:=range t.Cards{raw[lead]+=hrPenalty(c.Card)}}
 if !check(s.Trick)||len(seen)!=52||broken!=s.Broken{return s,ErrInvalid}
 for i,h:=range s.Hands{n:=13-len(s.Completed);for _,x:=range s.Trick{if x.Seat==i{n--}};if len(h)!=n{return s,ErrInvalid}}
 ended:=f.Phase=="between-rounds"||f.Phase=="finished"
 count:=f.Round-1;if ended{count++};if len(s.History)!=count{return s,ErrInvalid}
 totals:=make([]int64,4);for _,h:=range s.History{if len(h.Raw)!=4||len(h.Points)!=4{return s,ErrInvalid};var sum int64;for _,p:=range h.Raw{if p<0||p>26{return s,ErrInvalid};sum+=p};if sum!=26||!reflect.DeepEqual(hrPoints(h.Raw),h.Points){return s,ErrInvalid};for i,p:=range h.Points{totals[i]+=p}}
 if !reflect.DeepEqual(totals,f.Scores){return s,ErrInvalid}
 hit:=false;for _,p:=range totals{if p>=100{hit=true}}
 if hit!=f.Terminal{return s,ErrInvalid}
 switch f.Phase{
 case "pass":
  if len(s.Completed)!=0||len(s.Trick)!=0||hrOffsets[(f.Round-1)%4]==0||f.Terminal{return s,ErrInvalid}
  first:=-1;for j:=1;j<=4;j++{i:=(s.Dealer+j)%4;p:=s.Passes[i];if p==nil{if first<0{first=i};continue};if first>=0||len(p)!=3||p[0]>=p[1]||p[1]>=p[2]{return s,ErrInvalid};for _,c:=range p{if !hrHas(s.Hands[i],c){return s,ErrInvalid}}};if first<0||f.Turn!=first{return s,ErrInvalid}
 case "play":
  if ended||f.Terminal||len(s.Completed)==13{return s,ErrInvalid};next:=lead;if len(s.Trick)>0{next=(s.Trick[len(s.Trick)-1].Seat+1)%4}else if lead<0{next=hrOpening(s.Hands)};if f.Turn!=next{return s,ErrInvalid}
 case "between-rounds","finished":
  if len(s.Completed)!=13||len(s.Trick)!=0||!reflect.DeepEqual(s.History[len(s.History)-1].Raw,raw){return s,ErrInvalid}
  if f.Phase=="finished"{if !f.Terminal||f.Turn!=-1||!reflect.DeepEqual(f.Winner,hrMatchWinner(totals)){return s,ErrInvalid}}else if f.Terminal||f.Turn!=(s.Dealer+1)%4{return s,ErrInvalid}
 default:return s,ErrInvalid
 }
 if f.Phase!="pass"{for _,p:=range s.Passes{if p!=nil{return s,ErrInvalid}}}
 return s,nil
}
func hrMatchWinner(scores []int64)*int{best:=int64(1<<60);var w *int;for i,n:=range scores{if n<best{best=n;x:=i;w=&x}else if n==best{w=nil}};return w}
func(hrRules)Validate(f RuleFrame)error{_,e:=hrDecode(f);return e}
func hrPlayable(f RuleFrame,s hrState,i int)[]string{
 h:=s.Hands[i];out:=[]string{};if f.Phase!="play"||f.Turn!=i{return out}
 if len(s.Trick)==0&&len(s.Completed)==0{return []string{"2:clubs"}}
 if len(s.Trick)>0{for _,c:=range h{if hrSuit(c)==hrSuit(s.Trick[0].Card){out=append(out,c)}};if len(out)>0{return out};if len(s.Completed)==0{for _,c:=range h{if hrPenalty(c)==0{out=append(out,c)}};if len(out)>0{return out}}}else if !s.Broken{for _,c:=range h{if hrSuit(c)!="hearts"{out=append(out,c)}};if len(out)>0{return out}}
 return append(out,h...)
}
func hrLegal(f RuleFrame,s hrState,i int)[]hrMove{
 out:=[]hrMove{};if f.Terminal||i!=f.Turn{return out}
 if f.Phase=="between-rounds"{return append(out,hrMove{Type:"next-round",Revision:s.Revision})}
 if f.Phase=="pass"{h:=append([]string(nil),s.Hands[i]...);sort.Strings(h);for a:=0;a<len(h);a++{for b:=a+1;b<len(h);b++{for c:=b+1;c<len(h);c++{out=append(out,hrMove{Type:"pass",Revision:s.Revision,Cards:[]string{h[a],h[b],h[c]}})}}};return out}
 for _,c:=range hrPlayable(f,s,i){out=append(out,hrMove{Type:"play",Revision:s.Revision,Card:c})};return out
}
func(hrRules)Legal(f RuleFrame,i int,b *RuleBudget)([]json.RawMessage,error){if e:=b.Charge(64);e!=nil{return nil,e};s,e:=hrDecode(f);if e!=nil{return nil,e};out:=[]json.RawMessage{};for _,m:=range hrLegal(f,s,i){x,_:=json.Marshal(m);out=append(out,x)};return out,nil}
func(hrRules)Step(f RuleFrame,i int,raw json.RawMessage,b *RuleBudget)(RuleFrame,error){
 if e:=b.Charge(64);e!=nil{return f,e};s,e:=hrDecode(f);if e!=nil{return f,e};var m hrMove;if !strictRuleJSON(raw,&m){return f,ErrInvalid};ok:=false;for _,a:=range hrLegal(f,s,i){if reflect.DeepEqual(a,m){ok=true;break}};if !ok{return f,ErrInvalid}
 switch m.Type{
 case "next-round":f.Round++;s.Dealer=(s.Dealer+1)%4;if e=hrDeal(&f,&s);e!=nil{return f,e}
 case "pass":
  s.Passes[i]=m.Cards;next:=(i+1)%4
  if s.Passes[next]!=nil{offset:=hrOffsets[(f.Round-1)%4];for j,h:=range s.Hands{keep:=[]string{};for _,c:=range h{if !hrHas(s.Passes[j],c){keep=append(keep,c)}};s.Hands[j]=keep};for j,p:=range s.Passes{k:=(j+offset)%4;s.Hands[k]=append(s.Hands[k],p...);sort.Strings(s.Hands[k])};s.Passes=make([][]string,4);f.Phase="play";f.Turn=hrOpening(s.Hands)}else{f.Turn=next}
 case "play":
  h:=[]string{};for _,c:=range s.Hands[i]{if c!=m.Card{h=append(h,c)}};s.Hands[i]=h;s.Trick=append(s.Trick,hrCard{i,m.Card});if hrSuit(m.Card)=="hearts"{s.Broken=true}
  f.Turn=(i+1)%4;if len(s.Trick)==4{w:=hrWinner(s.Trick);s.Completed=append(s.Completed,hrTrick{w,s.Trick});s.Trick=[]hrCard{};f.Turn=w}
  if len(s.Completed)==13{raw:=make([]int64,4);for _,t:=range s.Completed{for _,c:=range t.Cards{raw[t.Winner]+=hrPenalty(c.Card)}};p:=hrPoints(raw);s.History=append(s.History,hrRound{raw,p});for j,n:=range p{f.Scores[j]+=n;if f.Scores[j]>=100{f.Terminal=true}};f.Phase="between-rounds";f.Turn=(s.Dealer+1)%4;if f.Terminal{f.Phase="finished";f.Turn=-1;f.Winner=hrMatchWinner(f.Scores)}}
 }
 s.Revision++;return hrEncode(f,s)
}
func(hrRules)View(f RuleFrame,i int)(json.RawMessage,error){
 s,e:=hrDecode(f);if e!=nil||i<0||i>3{return nil,ErrInvalid};sizes:=[]int{};passed:=[]bool{};for j,h:=range s.Hands{sizes=append(sizes,len(h));passed=append(passed,s.Passes[j]!=nil)}
 // Completed cards are public; expose only the last trick and per-round score history to bound the transport.
 var last *hrTrick;if len(s.Completed)>0{t:=s.Completed[len(s.Completed)-1];last=&t}
 return json.Marshal(map[string]any{"seat":i,"players":4,"revision":s.Revision,"round":f.Round,"phase":f.Phase,"turn":f.Turn,"target":100,"direction":hrDirections[(f.Round-1)%4],"hand":s.Hands[i],"sizes":sizes,"passed":passed,"trick":s.Trick,"lastTrick":last,"trickCount":len(s.Completed),"broken":s.Broken,"scores":f.Scores,"history":s.History,"legalCards":hrPlayable(f,s,i),"winner":f.Winner})
}
