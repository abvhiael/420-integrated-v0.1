package social

import (
 "crypto/hmac"
 "crypto/sha256"
 "encoding/binary"
 "encoding/hex"
 "encoding/json"
 "strings"
 "fmt"
)

const CrazyEightsGameID = "crazy-eights"
var ceSuits = []string{"hearts","diamonds","clubs","spades"}
var ceRanks = []string{"A","2","3","4","5","6","7","8","9","10","J","Q","K"}
type ceRules struct{}
type ceState struct {
 Hands [][]string `json:"hands"`
 Stock []string `json:"stock"`
 Discard []string `json:"discard"`
 ActiveSuit string `json:"activeSuit"`
 Turn int `json:"turn"`
 Phase string `json:"phase"`
 Passes int `json:"passes"`
 Winner *int `json:"winner"`
 Shuffle uint64 `json:"shuffle"`
 Direction int `json:"direction"`
 PendingDraw int `json:"pendingDraw"`
 Announcement string `json:"announcement"`
}
type ceMove struct {
 Type string `json:"type"`
 Card string `json:"card,omitempty"`
 Suit string `json:"suit,omitempty"`
}
func NewCrazyEightsRulesAdapter()(*RulesAdapter,error){return NewRulesAdapter(ceRules{})}
func(ceRules)Definition()RuleDefinition{return RuleDefinition{GameID:CrazyEightsGameID,Version:"v2",Specification:"Stackable twos, queen of spades draw five, other queens skip, aces reverse; CE-2 five-card shedding; mandatory legal play or one draw with automatic playable draw; eight wild suit selection; recycle discard; consecutive blocked passes draw; CE-5 HMAC-SHA256 private shuffle and seat-local projection"}}
func(ceRules)MaxReplayActions()int{return 8192}
func ceContains(xs []string,x string)bool{for _,v:=range xs{if v==x{return true}};return false}
func ceRank(c string)string{return strings.SplitN(c,":",2)[0]}
func ceSuit(c string)string{p:=strings.SplitN(c,":",2);if len(p)!=2{return ""};return p[1]}
func ceDeck()[]string{d:=make([]string,0,52);for _,s:=range ceSuits{for _,r:=range ceRanks{d=append(d,r+":"+s)}};return d}
func ceShuffle(cards []string,seed []byte,epoch uint64){
 var counter uint64
 for i:=len(cards)-1;i>0;i--{
  n:=uint64(i+1);threshold:=-n%n
  for {
   var p [16]byte;binary.BigEndian.PutUint64(p[:8],epoch);binary.BigEndian.PutUint64(p[8:],counter);counter++
   mac:=hmac.New(sha256.New,seed);mac.Write([]byte("crazy-eights-shuffle-v1"));mac.Write(p[:]);v:=binary.BigEndian.Uint64(mac.Sum(nil)[:8])
   if v<threshold{continue};j:=int(v%n);cards[i],cards[j]=cards[j],cards[i];break
  }
 }
}
func cePop(xs *[]string)string{v:=(*xs)[len(*xs)-1];*xs=(*xs)[:len(*xs)-1];return v}
func ceFrame(f RuleFrame,s ceState)(RuleFrame,error){
 f.Round=1;f.Phase=s.Phase;f.Turn=s.Turn;f.Terminal=s.Phase=="complete";f.Winner=s.Winner
 if f.Terminal{f.Turn=-1}
 f.Scores=make([]int64,len(s.Hands));if s.Winner!=nil{f.Scores[*s.Winner]=1}
 var e error;f.Data,e=json.Marshal(s);return f,e
}
func ceDecode(f RuleFrame)(ceState,error){
 var s ceState
 if !strictRuleJSON(f.Data,&s)||len(s.Hands)!=f.SeatCount||len(s.Hands)<2||len(s.Hands)>4||len(s.Discard)==0||s.Turn<0||s.Turn>=len(s.Hands)||s.Passes<0||s.Passes>len(s.Hands)||f.Round!=1{return s,ErrInvalid}
 seen:=map[string]bool{};all:=append([][]string{s.Stock,s.Discard},s.Hands...)
 for _,pile:=range all{for _,c:=range pile{if !ceContains(ceRanks,ceRank(c))||!ceContains(ceSuits,ceSuit(c))||seen[c]{return s,ErrInvalid};seen[c]=true}}
 if len(seen)!=52{return s,ErrInvalid}
 top:=s.Discard[len(s.Discard)-1]
 if (s.Direction!=1&&s.Direction!=-1)||s.PendingDraw<0||s.PendingDraw>8||s.PendingDraw%2!=0||s.PendingDraw>0&&(s.Phase!="play"||ceRank(top)!="2"){return s,ErrInvalid}
 if !ceContains([]string{"","+2 cards","+4 cards","+6 cards","+8 cards","+5 cards","miss a turn","reverse direction"},s.Announcement){return s,ErrInvalid}
 switch s.Phase{
 case "play":if !ceContains(ceSuits,s.ActiveSuit)||s.Winner!=nil||s.Passes>=len(s.Hands)||(ceRank(top)!="8"&&ceSuit(top)!=s.ActiveSuit){return s,ErrInvalid}
 case "choose-suit":if s.ActiveSuit!=""||ceRank(top)!="8"||s.Winner!=nil||s.Passes!=0{return s,ErrInvalid}
 case "complete":if s.Winner!=nil{if *s.Winner!=s.Turn||len(s.Hands[s.Turn])!=0{return s,ErrInvalid}}else if s.Passes!=len(s.Hands){return s,ErrInvalid}
 default:return s,ErrInvalid
 }
 for i,h:=range s.Hands{if len(h)==0&&(s.Winner==nil||*s.Winner!=i){return s,ErrInvalid}}
 check,e:=ceFrame(f,s);if e!=nil||check.Phase!=f.Phase||check.Turn!=f.Turn||check.Terminal!=f.Terminal||len(f.Scores)!=len(check.Scores)||(f.Winner==nil)!=(s.Winner==nil){return s,ErrInvalid}
 if f.Winner!=nil&&*f.Winner!=*s.Winner{return s,ErrInvalid}
 for i,n:=range check.Scores{if n!=f.Scores[i]{return s,ErrInvalid}}
 return s,nil
}
func(ceRules)Initial(seed [32]byte,n int,b *RuleBudget)(RuleFrame,error){
 if n<2||n>4{return RuleFrame{},ErrInvalid};if e:=b.Charge(52);e!=nil{return RuleFrame{},e}
 s:=ceState{Hands:make([][]string,n),Stock:ceDeck(),Turn:1,Phase:"play",Direction:1};ceShuffle(s.Stock,seed[:],0)
 for k:=0;k<5;k++{for i:=1;i<=n;i++{seat:=i%n;s.Hands[seat]=append(s.Hands[seat],cePop(&s.Stock))}}
 var eights []string
 for ceRank(s.Stock[len(s.Stock)-1])=="8"{eights=append(eights,cePop(&s.Stock))}
 s.Discard=[]string{cePop(&s.Stock)};s.ActiveSuit=ceSuit(s.Discard[0])
 if len(eights)>0{s.Stock=append(s.Stock,eights...);s.Shuffle++;ceShuffle(s.Stock,seed[:],s.Shuffle)}
 return ceFrame(RuleFrame{SeatCount:n},s)
}
func(ceRules)Validate(f RuleFrame)error{_,e:=ceDecode(f);return e}
func ceCards(s ceState,seat int)[]string{
 out:=[]string{};if s.Phase!="play"||seat!=s.Turn{return out};top:=s.Discard[len(s.Discard)-1]
 if s.PendingDraw>0{for _,c:=range s.Hands[seat]{if ceRank(c)=="2"{out=append(out,c)}};return out}
 for _,c:=range s.Hands[seat]{if ceRank(c)=="8"||ceSuit(c)==s.ActiveSuit||(ceRank(top)!="8"&&ceRank(c)==ceRank(top)){out=append(out,c)}};return out
}
func ceMoves(s ceState,seat int)[]ceMove{
 if s.Phase=="complete"||seat!=s.Turn{return nil}
 out:=[]ceMove{}
 if s.Phase=="choose-suit"{for _,suit:=range ceSuits{out=append(out,ceMove{Type:"choose-suit",Suit:suit})};return out}
 for _,c:=range ceCards(s,seat){out=append(out,ceMove{Type:"play",Card:c})}
 if s.PendingDraw>0{return append(out,ceMove{Type:"draw"})}
 if len(out)==0{kind:="pass";if len(s.Stock)>0||len(s.Discard)>1{kind="draw"};out=append(out,ceMove{Type:kind})};return out
}
func(ceRules)Legal(f RuleFrame,seat int,b *RuleBudget)([]json.RawMessage,error){
 if e:=b.Charge(52);e!=nil{return nil,e};s,e:=ceDecode(f);if e!=nil{return nil,e};out:=[]json.RawMessage{}
 for _,m:=range ceMoves(s,seat){raw,e:=json.Marshal(m);if e!=nil{return nil,e};out=append(out,raw)};return out,nil
}
func ceAdvance(s *ceState){s.Turn=(s.Turn+s.Direction+len(s.Hands))%len(s.Hands);s.Phase="play"}
func ceDrawOne(s *ceState,seed []byte)string{
 if len(s.Stock)==0{if len(s.Discard)<=1{return ""};top:=cePop(&s.Discard);s.Stock=s.Discard;s.Discard=[]string{top};s.Shuffle++;ceShuffle(s.Stock,seed,s.Shuffle)}
 return cePop(&s.Stock)
}
func cePenalty(s *ceState,count int,seed []byte){
 for i:=0;i<count;i++{c:=ceDrawOne(s,seed);if c==""{break};s.Hands[s.Turn]=append(s.Hands[s.Turn],c)}
 s.PendingDraw=0;s.Passes=0;ceAdvance(s)
}
func cePlay(s *ceState,c string,seed []byte){
 seat:=s.Turn;for i,v:=range s.Hands[seat]{if v==c{s.Hands[seat]=append(s.Hands[seat][:i],s.Hands[seat][i+1:]...);break}}
 s.Discard=append(s.Discard,c);s.Passes=0;s.ActiveSuit=ceSuit(c);if ceRank(c)=="8"{s.ActiveSuit=""}
 switch {case ceRank(c)=="2":s.PendingDraw+=2;s.Announcement=fmt.Sprintf("+%d cards",s.PendingDraw)
 case c=="Q:spades":s.Announcement="+5 cards"
 case ceRank(c)=="Q":s.Announcement="miss a turn"
 case ceRank(c)=="A":s.Direction=-s.Direction;s.Announcement="reverse direction"}
 if len(s.Hands[seat])==0{s.PendingDraw=0;s.Phase="complete";s.Winner=&seat;return}
 if ceRank(c)=="8"{s.Phase="choose-suit";return}
 ceAdvance(s)
 if c=="Q:spades"{cePenalty(s,5,seed)}else if ceRank(c)=="Q"{ceAdvance(s)}
}
func(ceRules)Step(f RuleFrame,seat int,raw json.RawMessage,b *RuleBudget)(RuleFrame,error){
 if e:=b.Charge(52);e!=nil{return f,e};s,e:=ceDecode(f);if e!=nil{return f,e}
 var m ceMove;if !strictRuleJSON(raw,&m){return f,ErrInvalid};ok:=false;for _,legal:=range ceMoves(s,seat){if legal==m{ok=true;break}};if !ok{return f,ErrInvalid}
 seed,e:=hex.DecodeString(f.Seed);if e!=nil||len(seed)!=32{return f,ErrInvalid}
 s.Announcement=""
 switch m.Type{
 case "play":cePlay(&s,m.Card,seed)
 case "choose-suit":s.ActiveSuit=m.Suit;ceAdvance(&s)
 case "draw":
  if s.PendingDraw>0{s.Announcement=fmt.Sprintf("+%d cards",s.PendingDraw);cePenalty(&s,s.PendingDraw,seed);break}
  c:=ceDrawOne(&s,seed);if c==""{return f,ErrInvalid};s.Hands[seat]=append(s.Hands[seat],c);s.Passes=0;if ceContains(ceCards(s,seat),c){cePlay(&s,c,seed)}else{ceAdvance(&s)}
 case "pass":s.Passes++;if s.Passes==len(s.Hands){s.Phase="complete"}else{ceAdvance(&s)}
 }
 return ceFrame(f,s)
}
func(ceRules)View(f RuleFrame,seat int)(json.RawMessage,error){
 s,e:=ceDecode(f);if e!=nil||seat<0||seat>=len(s.Hands){return nil,ErrInvalid}
 counts:=make([]int,len(s.Hands));for i,h:=range s.Hands{counts[i]=len(h)}
 var outcome any
 if s.Phase=="complete"{if s.Winner!=nil{outcome=map[string]any{"type":"win","seat":*s.Winner}}else{outcome=map[string]any{"type":"draw"}}}
 return json.Marshal(map[string]any{"direction":s.Direction,"pendingDraw":s.PendingDraw,"announcement":s.Announcement,"hand":append([]string{},s.Hands[seat]...),"handCounts":counts,"turn":f.Turn,"seat":seat,"topDiscard":s.Discard[len(s.Discard)-1],"activeSuit":s.ActiveSuit,"stockCount":len(s.Stock),"recyclable":len(s.Discard)>1,"discardCount":len(s.Discard),"phase":s.Phase,"outcome":outcome,"legal":ceCards(s,seat),"scores":f.Scores})
}

type ceBot struct{level string}
func NewCrazyEightsBotPolicies()ClassicBotPolicies{return ClassicBotPolicies{Easy:ceBot{"easy"},Medium:ceBot{"medium"},Hard:ceBot{"hard"}}}
func(p ceBot)ChooseMove(raw json.RawMessage,level string,legal []json.RawMessage,b *RuleBudget)(json.RawMessage,error){
 if p.level!=level||len(legal)==0{return nil,ErrInvalid}
 if e:=b.Charge(len(legal)*52);e!=nil{return nil,e}
 var v struct{Hand []string `json:"hand"`; HandCounts []int `json:"handCounts"`; Seat int `json:"seat"`}
 if json.Unmarshal(raw,&v)!=nil||v.Seat<0||v.Seat>=len(v.HandCounts){return nil,ErrInvalid}
 if level=="easy"{h:=sha256.Sum256(raw);return legal[binary.BigEndian.Uint64(h[:8])%uint64(len(legal))],nil}
 best:=0;bestScore:=-100000
 for i,item:=range legal{
  var m ceMove;if !strictRuleJSON(item,&m){return nil,ErrInvalid}
  score:=0
  if m.Type=="draw"{score-=1000}
  if m.Type=="choose-suit"{for _,c:=range v.Hand{if ceRank(c)!="8"&&ceSuit(c)==m.Suit{score++}}}
  if m.Type=="play"{
   if ceRank(m.Card)=="8"{score-=5}
   if level=="hard"{for _,c:=range v.Hand{if c!=m.Card&&ceRank(c)!="8"{if ceSuit(c)==ceSuit(m.Card){score+=3};if ceRank(c)==ceRank(m.Card){score+=2}}}}
  }
  if score>bestScore{best=i;bestScore=score}
 }
 return legal[best],nil
}
