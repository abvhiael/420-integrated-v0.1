package social

import (
 "crypto/hmac"
 "crypto/sha256"
 "encoding/binary"
 "encoding/hex"
 "encoding/json"
 "strings"
)

var ceLegacySuits = []string{"hearts","diamonds","clubs","spades"}
var ceLegacyRanks = []string{"A","2","3","4","5","6","7","8","9","10","J","Q","K"}
type ceLegacyRules struct{}
type ceLegacyState struct {
 Hands [][]string `json:"hands"`
 Stock []string `json:"stock"`
 Discard []string `json:"discard"`
 ActiveSuit string `json:"activeSuit"`
 Turn int `json:"turn"`
 Phase string `json:"phase"`
 Passes int `json:"passes"`
 Winner *int `json:"winner"`
 Shuffle uint64 `json:"shuffle"`
}
type ceLegacyMove struct {
 Type string `json:"type"`
 Card string `json:"card,omitempty"`
 Suit string `json:"suit,omitempty"`
}
func newCrazyEightsLegacyAdapter()(*RulesAdapter,error){return NewRulesAdapter(ceLegacyRules{})}
func(ceLegacyRules)Definition()RuleDefinition{return RuleDefinition{GameID:CrazyEightsGameID,Version:"v1",Specification:"CE-2 five-card shedding; mandatory legal play or one draw with automatic playable draw; eight wild suit selection; recycle discard; consecutive blocked passes draw; CE-5 HMAC-SHA256 private shuffle and seat-local projection"}}
func(ceLegacyRules)MaxReplayActions()int{return 8192}
func ceLegacyContains(xs []string,x string)bool{for _,v:=range xs{if v==x{return true}};return false}
func ceLegacyRank(c string)string{return strings.SplitN(c,":",2)[0]}
func ceLegacySuit(c string)string{p:=strings.SplitN(c,":",2);if len(p)!=2{return ""};return p[1]}
func ceLegacyDeck()[]string{d:=make([]string,0,52);for _,s:=range ceLegacySuits{for _,r:=range ceLegacyRanks{d=append(d,r+":"+s)}};return d}
func ceLegacyShuffle(cards []string,seed []byte,epoch uint64){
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
func ceLegacyPop(xs *[]string)string{v:=(*xs)[len(*xs)-1];*xs=(*xs)[:len(*xs)-1];return v}
func ceLegacyFrame(f RuleFrame,s ceLegacyState)(RuleFrame,error){
 f.Round=1;f.Phase=s.Phase;f.Turn=s.Turn;f.Terminal=s.Phase=="complete";f.Winner=s.Winner
 if f.Terminal{f.Turn=-1}
 f.Scores=make([]int64,len(s.Hands));if s.Winner!=nil{f.Scores[*s.Winner]=1}
 var e error;f.Data,e=json.Marshal(s);return f,e
}
func ceLegacyDecode(f RuleFrame)(ceLegacyState,error){
 var s ceLegacyState
 if !strictRuleJSON(f.Data,&s)||len(s.Hands)!=f.SeatCount||len(s.Hands)<2||len(s.Hands)>4||len(s.Discard)==0||s.Turn<0||s.Turn>=len(s.Hands)||s.Passes<0||s.Passes>len(s.Hands)||f.Round!=1{return s,ErrInvalid}
 seen:=map[string]bool{};all:=append([][]string{s.Stock,s.Discard},s.Hands...)
 for _,pile:=range all{for _,c:=range pile{if !ceLegacyContains(ceLegacyRanks,ceLegacyRank(c))||!ceLegacyContains(ceLegacySuits,ceLegacySuit(c))||seen[c]{return s,ErrInvalid};seen[c]=true}}
 if len(seen)!=52{return s,ErrInvalid}
 top:=s.Discard[len(s.Discard)-1]
 switch s.Phase{
 case "play":if !ceLegacyContains(ceLegacySuits,s.ActiveSuit)||s.Winner!=nil||s.Passes>=len(s.Hands)||(ceLegacyRank(top)!="8"&&ceLegacySuit(top)!=s.ActiveSuit){return s,ErrInvalid}
 case "choose-suit":if s.ActiveSuit!=""||ceLegacyRank(top)!="8"||s.Winner!=nil||s.Passes!=0{return s,ErrInvalid}
 case "complete":if s.Winner!=nil{if *s.Winner!=s.Turn||len(s.Hands[s.Turn])!=0{return s,ErrInvalid}}else if s.Passes!=len(s.Hands){return s,ErrInvalid}
 default:return s,ErrInvalid
 }
 for i,h:=range s.Hands{if len(h)==0&&(s.Winner==nil||*s.Winner!=i){return s,ErrInvalid}}
 check,e:=ceLegacyFrame(f,s);if e!=nil||check.Phase!=f.Phase||check.Turn!=f.Turn||check.Terminal!=f.Terminal||len(f.Scores)!=len(check.Scores)||(f.Winner==nil)!=(s.Winner==nil){return s,ErrInvalid}
 if f.Winner!=nil&&*f.Winner!=*s.Winner{return s,ErrInvalid}
 for i,n:=range check.Scores{if n!=f.Scores[i]{return s,ErrInvalid}}
 return s,nil
}
func(ceLegacyRules)Initial(seed [32]byte,n int,b *RuleBudget)(RuleFrame,error){
 if n<2||n>4{return RuleFrame{},ErrInvalid};if e:=b.Charge(52);e!=nil{return RuleFrame{},e}
 s:=ceLegacyState{Hands:make([][]string,n),Stock:ceLegacyDeck(),Turn:1,Phase:"play"};ceLegacyShuffle(s.Stock,seed[:],0)
 for k:=0;k<5;k++{for i:=1;i<=n;i++{seat:=i%n;s.Hands[seat]=append(s.Hands[seat],ceLegacyPop(&s.Stock))}}
 var eights []string
 for ceLegacyRank(s.Stock[len(s.Stock)-1])=="8"{eights=append(eights,ceLegacyPop(&s.Stock))}
 s.Discard=[]string{ceLegacyPop(&s.Stock)};s.ActiveSuit=ceLegacySuit(s.Discard[0])
 if len(eights)>0{s.Stock=append(s.Stock,eights...);s.Shuffle++;ceLegacyShuffle(s.Stock,seed[:],s.Shuffle)}
 return ceLegacyFrame(RuleFrame{SeatCount:n},s)
}
func(ceLegacyRules)Validate(f RuleFrame)error{_,e:=ceLegacyDecode(f);return e}
func ceLegacyCards(s ceLegacyState,seat int)[]string{
 out:=[]string{};if s.Phase!="play"||seat!=s.Turn{return out};top:=s.Discard[len(s.Discard)-1]
 for _,c:=range s.Hands[seat]{if ceLegacyRank(c)=="8"||ceLegacySuit(c)==s.ActiveSuit||(ceLegacyRank(top)!="8"&&ceLegacyRank(c)==ceLegacyRank(top)){out=append(out,c)}};return out
}
func ceLegacyMoves(s ceLegacyState,seat int)[]ceLegacyMove{
 if s.Phase=="complete"||seat!=s.Turn{return nil}
 out:=[]ceLegacyMove{}
 if s.Phase=="choose-suit"{for _,suit:=range ceLegacySuits{out=append(out,ceLegacyMove{Type:"choose-suit",Suit:suit})};return out}
 for _,c:=range ceLegacyCards(s,seat){out=append(out,ceLegacyMove{Type:"play",Card:c})}
 if len(out)==0{kind:="pass";if len(s.Stock)>0||len(s.Discard)>1{kind="draw"};out=append(out,ceLegacyMove{Type:kind})};return out
}
func(ceLegacyRules)Legal(f RuleFrame,seat int,b *RuleBudget)([]json.RawMessage,error){
 if e:=b.Charge(52);e!=nil{return nil,e};s,e:=ceLegacyDecode(f);if e!=nil{return nil,e};out:=[]json.RawMessage{}
 for _,m:=range ceLegacyMoves(s,seat){raw,e:=json.Marshal(m);if e!=nil{return nil,e};out=append(out,raw)};return out,nil
}
func ceLegacyAdvance(s *ceLegacyState){s.Turn=(s.Turn+1)%len(s.Hands);s.Phase="play"}
func ceLegacyPlay(s *ceLegacyState,c string){
 seat:=s.Turn;for i,v:=range s.Hands[seat]{if v==c{s.Hands[seat]=append(s.Hands[seat][:i],s.Hands[seat][i+1:]...);break}}
 s.Discard=append(s.Discard,c);s.Passes=0;s.ActiveSuit=ceLegacySuit(c);if ceLegacyRank(c)=="8"{s.ActiveSuit=""}
 if len(s.Hands[seat])==0{s.Phase="complete";s.Winner=&seat;return}
 if ceLegacyRank(c)=="8"{s.Phase="choose-suit"}else{ceLegacyAdvance(s)}
}
func(ceLegacyRules)Step(f RuleFrame,seat int,raw json.RawMessage,b *RuleBudget)(RuleFrame,error){
 if e:=b.Charge(52);e!=nil{return f,e};s,e:=ceLegacyDecode(f);if e!=nil{return f,e}
 var m ceLegacyMove;if !strictRuleJSON(raw,&m){return f,ErrInvalid};ok:=false;for _,legal:=range ceLegacyMoves(s,seat){if legal==m{ok=true;break}};if !ok{return f,ErrInvalid}
 switch m.Type{
 case "play":ceLegacyPlay(&s,m.Card)
 case "choose-suit":s.ActiveSuit=m.Suit;ceLegacyAdvance(&s)
 case "draw":
  if len(s.Stock)==0{top:=ceLegacyPop(&s.Discard);s.Stock=s.Discard;s.Discard=[]string{top};seed,e:=hex.DecodeString(f.Seed);if e!=nil||len(seed)!=32{return f,ErrInvalid};s.Shuffle++;ceLegacyShuffle(s.Stock,seed,s.Shuffle)}
  c:=ceLegacyPop(&s.Stock);s.Hands[seat]=append(s.Hands[seat],c);s.Passes=0;if ceLegacyContains(ceLegacyCards(s,seat),c){ceLegacyPlay(&s,c)}else{ceLegacyAdvance(&s)}
 case "pass":s.Passes++;if s.Passes==len(s.Hands){s.Phase="complete"}else{ceLegacyAdvance(&s)}
 }
 return ceLegacyFrame(f,s)
}
func(ceLegacyRules)View(f RuleFrame,seat int)(json.RawMessage,error){
 s,e:=ceLegacyDecode(f);if e!=nil||seat<0||seat>=len(s.Hands){return nil,ErrInvalid}
 counts:=make([]int,len(s.Hands));for i,h:=range s.Hands{counts[i]=len(h)}
 var outcome any
 if s.Phase=="complete"{if s.Winner!=nil{outcome=map[string]any{"type":"win","seat":*s.Winner}}else{outcome=map[string]any{"type":"draw"}}}
 return json.Marshal(map[string]any{"hand":append([]string{},s.Hands[seat]...),"handCounts":counts,"turn":f.Turn,"seat":seat,"topDiscard":s.Discard[len(s.Discard)-1],"activeSuit":s.ActiveSuit,"stockCount":len(s.Stock),"recyclable":len(s.Discard)>1,"discardCount":len(s.Discard),"phase":s.Phase,"outcome":outcome,"legal":ceLegacyCards(s,seat),"scores":f.Scores})
}

