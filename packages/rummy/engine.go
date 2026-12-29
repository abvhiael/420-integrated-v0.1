// Package rummy implements the frozen v1 rules authority. Service code must
// authenticate seat identities and supply authority time; never bind these
// arguments directly to client input.
package rummy

import (
 "bytes"
 "crypto/rand"
 _ "embed"
 "encoding/json"
 "errors"
 "fmt"
 "math/big"
 "sort"
 "strings"
 "unicode/utf8"
 "sync"
)

//go:embed profile.json
var profileBytes []byte
const Version="1.0.0"
const maxSafe int64=9007199254740991
type cardInfo struct{ ID string; Suit string; Rank string; Order int; Points int }
type variantInfo struct{ CardCount int; MaxJokersPerMeld int }
var profile struct{
 Version string
 Cards []cardInfo
 Jokers []cardInfo
 SuitOrder []string
 Variants map[string]variantInfo
 HandSize map[string]int
 Match struct{ HandLimits,PointTargets []int; PointsHandCap int }
 Turn struct{ RummyMultiplier,TurnLimit int }
 Stock struct{ MaxRecycles int }
 Online struct{ TurnTimeoutMs,DisconnectGraceMs int64 }
}
var info=map[string]cardInfo{}
var cardOrder=map[string]int{}
var standard=[]string{}
var all=[]string{}
func init(){if err:=json.Unmarshal(profileBytes,&profile);err!=nil||profile.Version!=Version{panic("invalid frozen Rummy profile")};for _,c:=range profile.Cards{standard=append(standard,c.ID)};for _,c:=range append(append([]cardInfo{},profile.Cards...),profile.Jokers...){cardOrder[c.ID]=len(all);all=append(all,c.ID);info[c.ID]=c}}
func cp[T any](s []T)[]T{return append([]T{},s...)}
func ptr[T any](v T)*T{return &v}
func has[T comparable](s []T,v T)bool{for _,x:=range s{if x==v{return true}};return false}
func errCode(s string)error{return errors.New(s)}
func safe(n int64)bool{return n>=0&&n<=maxSafe}
func seatOK(s,n int)bool{return s>=0&&s<n}
func marshal(v any)[]byte{var b bytes.Buffer;e:=json.NewEncoder(&b);e.SetEscapeHTML(false);if err:=e.Encode(v);err!=nil{panic(err)};return bytes.TrimSuffix(b.Bytes(),[]byte("\n"))}
func canonical(v any)string{var m any;d:=json.NewDecoder(bytes.NewReader(marshal(v)));d.UseNumber();if err:=d.Decode(&m);err!=nil{panic(err)};return string(marshal(m))}
func copyJSON[T any](s T)T{var out T;if err:=json.Unmarshal(marshal(s),&out);err!=nil{panic(err)};return out}
func DeckFor(variant string)[]string{switch variant{case"classic":return cp(standard);case"joker":return cp(all)};return nil}
func Permutation(source,result []string)bool{if len(source)!=len(result){return false};m:=map[string]bool{};for _,x:=range source{if m[x]{return false};m[x]=true};for _,x:=range result{if !m[x]{return false};delete(m,x)};return len(m)==0}
type Shuffle func([]string)([]string,error)
func secureIndex(n int)(int,error){x,e:=rand.Int(rand.Reader,big.NewInt(int64(n)));if e!=nil{return 0,e};return int(x.Int64()),nil}
func SecureShuffle(ids []string)([]string,error){a:=cp(ids);for i:=len(a)-1;i>0;i--{j,e:=secureIndex(i+1);if e!=nil{return nil,e};a[i],a[j]=a[j],a[i]};return a,nil}
func Rotate(dealer,n int)int{return (dealer+1)%n}
func sortHand(h []string)[]string{sort.Slice(h,func(i,j int)bool{return cardOrder[h[i]]<cardOrder[h[j]]});return h}
type DealResult struct{Hands [][]string `json:"hands"`;Discard []string `json:"discard"`;Stock []string `json:"stock"`;Turn int `json:"turn"`}
func Deal(variant string,n,dealer int,deck []string)(DealResult,error){var d DealResult;h,ok:=profile.HandSize[fmt.Sprint(n)];if !ok||!seatOK(dealer,n)||DeckFor(variant)==nil||!Permutation(DeckFor(variant),deck){return d,errCode("ILLEGAL_ACTION")};d.Hands=make([][]string,n);at:=0;for i:=0;i<h;i++{for k:=1;k<=n;k++{s:=(dealer+k)%n;d.Hands[s]=append(d.Hands[s],deck[at]);at++}};for i:=range d.Hands{sortHand(d.Hands[i])};d.Discard=[]string{deck[at]};d.Stock=cp(deck[at+1:]);d.Turn=Rotate(dealer,n);return d,nil}
type Card struct{ID string `json:"id"`;As *string `json:"as"`}
func represented(c Card)cardInfo{if c.As!=nil{return info[*c.As]};return info[c.ID]}
func joker(id string)bool{return strings.HasPrefix(id,"joker-")}
func ValidMeld(variant,kind string,cards []Card)bool{v,ok:=profile.Variants[variant];if !ok||(kind!="set"&&kind!="run")||len(cards)<3||kind=="set"&&len(cards)>4||kind=="run"&&len(cards)>13{return false};physical,reps:=map[string]bool{},map[string]bool{};j:=0;rr:=[]cardInfo{};for _,c:=range cards{_,ok:=info[c.ID];if !ok||physical[c.ID]{return false};physical[c.ID]=true;if joker(c.ID){j++;if c.As==nil||!has(standard,*c.As){return false}}else if c.As!=nil{return false};r:=represented(c);if reps[r.ID]{return false};reps[r.ID]=true;rr=append(rr,r)};if j>v.MaxJokersPerMeld||len(cards)-j<2{return false};if kind=="set"{for _,r:=range rr{if r.Rank!=rr[0].Rank{return false}};return true};ord:=[]int{};for _,r:=range rr{if r.Suit!=rr[0].Suit{return false};ord=append(ord,r.Order)};sort.Ints(ord);for i:=1;i<len(ord);i++{if ord[i]!=ord[i-1]+1{return false}};return true}
func sameCard(a,b Card)bool{return a.ID==b.ID&&(a.As==nil&&b.As==nil||a.As!=nil&&b.As!=nil&&*a.As==*b.As)}
func ValidLayoff(variant,kind string,old,result []Card)bool{if len(result)<=len(old)||!ValidMeld(variant,kind,result){return false};for _,x:=range old{found:=false;for _,y:=range result{if sameCard(x,y){found=true;break}};if !found{return false}};return true}
func canonicalMeld(kind string,cards []Card)[]Card{a:=cp(cards);sort.Slice(a,func(i,j int)bool{x,y:=represented(a[i]),represented(a[j]);if kind=="set"{return x.Suit<y.Suit};return x.Order<y.Order});return a}
func HandValues(hands [][]string)[]int{v:=make([]int,len(hands));for i,h:=range hands{for _,id:=range h{v[i]+=info[id].Points}};return v}
func Score(hands [][]string,eligible bool,reason string,winner *int)[]int{v:=HandValues(hands);a:=make([]int,len(v));if reason=="out"&&winner!=nil{for i,x:=range v{if i!=*winner{a[*winner]+=x}};if eligible{a[*winner]*=profile.Turn.RummyMultiplier}};return a}
type Config struct{Kind string `json:"kind"`;Limit int `json:"limit"`}
type MatchResult struct{Done bool `json:"done"`;Winners []int `json:"winners"`}
func Match(config Config,hand int,scores []int)MatchResult{max:=0;for _,v:=range scores{if v>max{max=v}};d:=config.Kind=="hands"&&hand>=config.Limit||config.Kind=="points"&&(hand>=profile.Match.PointsHandCap||max>=config.Limit);r:=MatchResult{d,[]int{}};if d{for i,v:=range scores{if v==max{r.Winners=append(r.Winners,i)}}};return r}
func Blocked(turns,stock,discard,recycles int)bool{return turns>=profile.Turn.TurnLimit||stock==0&&(recycles>=profile.Stock.MaxRecycles||discard==0)}
type DrawResult struct{Card string `json:"card"`;Stock []string `json:"stock"`;Discard []string `json:"discard"`;Recycles int `json:"recycles"`}
func DrawCards(stock,discard []string,recycles int,source string,shuffle Shuffle)(DrawResult,error){d:=DrawResult{Stock:cp(stock),Discard:cp(discard),Recycles:recycles};if len(stock)==0&&(len(discard)==0||recycles>=profile.Stock.MaxRecycles){return d,errCode("BLOCKED")};if source=="discard"{if len(discard)==0{return d,errCode("ILLEGAL_ACTION")};d.Card=d.Discard[len(discard)-1];d.Discard=d.Discard[:len(discard)-1];return d,nil};if source!="stock"{return d,errCode("ILLEGAL_ACTION")};if len(stock)==0{if len(discard)<2{return d,errCode("ILLEGAL_ACTION")};tail:=cp(discard[:len(discard)-1]);p,e:=shuffle(cp(tail));if e!=nil{return d,e};if !Permutation(tail,p){return d,errCode("ILLEGAL_ACTION")};d.Stock=cp(p);d.Discard=cp(discard[len(discard)-1:]);d.Recycles++};d.Card=d.Stock[0];d.Stock=d.Stock[1:];return d,nil}
type DiscardResult struct{Hand []string `json:"hand"`;Out bool `json:"out"`}
func DiscardCard(hand []string,drawn *string,id string)(DiscardResult,error){r:=DiscardResult{Hand:[]string{}};if !has(hand,id)||drawn!=nil&&id==*drawn{return r,errCode("ILLEGAL_ACTION")};for _,x:=range hand{if x!=id{r.Hand=append(r.Hand,x)}};r.Out=len(r.Hand)==0;return r,nil}
func Expiry(now int64,deadline *int64,grace []*int64)*string{var result *string;earliest:=maxSafe+1;consider:=func(at *int64,label string){if at!=nil&&*at<=now&&*at<earliest{earliest=*at;result=ptr(label)}};consider(deadline,"TURN_TIMEOUT");for i,at:=range grace{consider(at,fmt.Sprintf("DISCONNECT_%d",i))};return result}
func GoingRummy(playedBefore,empty bool)bool{return !playedBefore&&empty}
var keys=map[string][]string{"START":{"deck","dealer"},"NEXT_HAND":{"deck"},"DISCONNECT":{"seat","nowMs"},"RECONNECT":{"seat","nowMs"},"EXPIRE":{"nowMs"},"DRAW_STOCK":{},"DRAW_DISCARD":{},"MELD":{"kind","cards"},"LAY_OFF":{"meldId","cards"},"DISCARD":{"cardId"},"LEAVE":{}}
func system(t string)bool{return has([]string{"START","NEXT_HAND","DISCONNECT","RECONNECT","EXPIRE"},t)}
type GuardInput struct{Authorized bool;Invalid bool;Ledger string;Revision,Expected int64;Status string;Actor,Turn int;Phase,Type string}
func Guard(g GuardInput)string{if !g.Authorized{return "UNAUTHORIZED"};if _,ok:=keys[g.Type];!ok||g.Invalid{return "INVALID_COMMAND"};if g.Ledger=="same"{return "REPLAY"};if g.Ledger=="different"{return "COMMAND_ID_REUSED"};if g.Revision!=g.Expected{return "STALE_REVISION"};status:=g.Status;if status==""{status="active"};if g.Type=="START"{if status=="waiting"{return "OK"};return "MATCH_NOT_ACTIVE"};if g.Type=="NEXT_HAND"{if status=="hand_complete"{return "OK"};return "MATCH_NOT_ACTIVE"};if g.Type=="LEAVE"{if has([]string{"waiting","active","hand_complete"},status){return "OK"};return "MATCH_NOT_ACTIVE"};if status!="active"{return "MATCH_NOT_ACTIVE"};if system(g.Type){return "OK"};if g.Actor!=g.Turn{return "NOT_YOUR_TURN"};phase:="play";if strings.HasPrefix(g.Type,"DRAW_"){phase="draw"};if g.Phase!=phase{return "WRONG_PHASE"};return "OK"}
type Meld struct{ID string `json:"id"`;Owner int `json:"owner"`;Kind string `json:"kind"`;Cards []Card `json:"cards"`}
type Settlement struct{Reason string `json:"reason"`;Winner *int `json:"winner"`;Awards []int `json:"awards"`;Rummy bool `json:"rummy"`;HandValues []int `json:"handValues"`}
type Abandonment struct{Reason string `json:"reason"`;Seat int `json:"seat"`;AtMs *int64 `json:"atMs"`}
type Event struct{Type string `json:"type"`;CardID string `json:"cardId"`}
type Receipt struct{CommandID string `json:"commandId"`;Revision int64 `json:"revision"`;Status string `json:"status"`;Events []Event `json:"events"`}
type LedgerEntry struct{Fingerprint string `json:"fingerprint"`;Receipt Receipt `json:"receipt"`;NowMs int64 `json:"nowMs"`;RecyclePermutation []string `json:"recyclePermutation"`}
type Settings struct{MatchID string `json:"matchId"`;Variant string `json:"variant"`;Mode string `json:"mode"`;PlayerCount int `json:"playerCount"`;Config Config `json:"config"`;Avatars []string `json:"avatars"`}
type State struct{
 Version string `json:"version"`
 MatchID string `json:"matchId"`
 Variant string `json:"variant"`
 Mode string `json:"mode"`
 PlayerCount int `json:"playerCount"`
 Config Config `json:"config"`
 Status string `json:"status"`
 Revision int64 `json:"revision"`
 HandNumber int `json:"handNumber"`
 Dealer int `json:"dealer"`
 Turn *int `json:"turn"`
 Phase *string `json:"phase"`
 Hands [][]string `json:"hands"`
 Stock []string `json:"stock"`
 Discard []string `json:"discard"`
 Melds []Meld `json:"melds"`
 PlayedBefore []bool `json:"playedBefore"`
 RummyEligibleThisTurn bool `json:"rummyEligibleThisTurn"`
 DrawnDiscard *string `json:"drawnDiscard"`
 Recycles int `json:"recycles"`
 TurnsCompleted int `json:"turnsCompleted"`
 Scores []int `json:"scores"`
 Settlement *Settlement `json:"settlement"`
 DeadlineMs *int64 `json:"deadlineMs"`
 DisconnectedUntil []*int64 `json:"disconnectedUntil"`
 CommandLedger map[string]LedgerEntry `json:"commandLedger"`
 SettlementHistory []Settlement `json:"settlementHistory"`
 Avatars []string `json:"avatars"`
 Abandonment *Abandonment `json:"abandonment"`
 MatchWinners []int `json:"matchWinners"`
 Connected []bool `json:"connected"`
}
func value[T any](p *T,def T)T{if p!=nil{return *p};return def}
func AssertConservation(s State)error{physical:=[]string{};expected:=[]string{};if s.HandNumber>0{expected=DeckFor(s.Variant)};for _,h:=range s.Hands{physical=append(physical,h...);if canonical(h)!=canonical(sortHand(cp(h))){return errCode("STATE_INVARIANT")}};physical=append(physical,s.Stock...);physical=append(physical,s.Discard...);for i,m:=range s.Melds{if m.ID!=fmt.Sprintf("m%d",i+1)||!seatOK(m.Owner,s.PlayerCount)||!ValidMeld(s.Variant,m.Kind,m.Cards)||canonical(m.Cards)!=canonical(canonicalMeld(m.Kind,m.Cards)){return errCode("STATE_INVARIANT")};for _,c:=range m.Cards{physical=append(physical,c.ID)}};if !Permutation(expected,physical)||s.Recycles<0||s.Recycles>profile.Stock.MaxRecycles||s.TurnsCompleted<0||s.TurnsCompleted>profile.Turn.TurnLimit{return errCode("STATE_INVARIANT")};for _,v:=range s.Scores{if v<0{return errCode("STATE_INVARIANT")}};if s.Status=="active"{if !seatOK(value(s.Turn,-1),s.PlayerCount)||!has([]string{"draw","play"},value(s.Phase,"")){return errCode("STATE_INVARIANT")}}else if s.Turn!=nil||s.Phase!=nil{return errCode("STATE_INVARIANT")};if value(s.Phase,"")!="play"&&s.DrawnDiscard!=nil{return errCode("STATE_INVARIANT")};unfinished:=0;if s.HandNumber>0&&(s.Status=="active"||s.Status=="abandoned"&&s.HandNumber>len(s.SettlementHistory)){unfinished=1};if len(s.SettlementHistory)!=s.HandNumber-unfinished{return errCode("STATE_INVARIANT")};return nil}
func avatarOK(a string)bool{for i:=1;i<=25;i++{if a==fmt.Sprintf("avatar-%02d",i){return true}};return false}
func configOK(c Config)bool{return c.Kind=="hands"&&has(profile.Match.HandLimits,c.Limit)||c.Kind=="points"&&has(profile.Match.PointTargets,c.Limit)}
type Authority struct{mu sync.Mutex;s State;shuffle Shuffle}
func New(settings Settings)(*Authority,error){return newAuthority(settings,SecureShuffle)}
// NewForTest is restricted to trusted tests/replay tooling; not an HTTP API.
func NewForTest(settings Settings,shuffle Shuffle)(*Authority,error){if shuffle==nil{return nil,errCode("INVALID_COMMAND")};return newAuthority(settings,shuffle)}
func newAuthority(x Settings,shuffle Shuffle)(*Authority,error){n:=x.PlayerCount;if x.MatchID==""||DeckFor(x.Variant)==nil||!has([]string{"local","online"},x.Mode)||!has([]int{2,3,4},n)||!configOK(x.Config)||len(x.Avatars)!=n{return nil,errCode("INVALID_COMMAND")};for _,a:=range x.Avatars{if !avatarOK(a){return nil,errCode("INVALID_COMMAND")}};s:=State{Version:Version,MatchID:x.MatchID,Variant:x.Variant,Mode:x.Mode,PlayerCount:n,Config:x.Config,Status:"waiting",Hands:make([][]string,n),Stock:[]string{},Discard:[]string{},Melds:[]Meld{},PlayedBefore:make([]bool,n),Scores:make([]int,n),DisconnectedUntil:make([]*int64,n),CommandLedger:map[string]LedgerEntry{},SettlementHistory:[]Settlement{},Avatars:cp(x.Avatars),MatchWinners:[]int{},Connected:make([]bool,n)};for i:=range s.Hands{s.Hands[i]=[]string{};s.Connected[i]=true};return &Authority{s:s,shuffle:shuffle},nil}
func (a *Authority)PrivateState()State{a.mu.Lock();defer a.mu.Unlock();return copyJSON(a.s)}
func endTurn(s *State){s.Turn=nil;s.Phase=nil;s.DrawnDiscard=nil;s.DeadlineMs=nil;s.RummyEligibleThisTurn=false}
func settle(s *State,reason string,winner *int){r:=reason=="out"&&s.RummyEligibleThisTurn;aw:=Score(s.Hands,r,reason,winner);s.Settlement=&Settlement{reason,winner,aw,r,HandValues(s.Hands)};for i,v:=range aw{s.Scores[i]+=v};s.SettlementHistory=append(s.SettlementHistory,copyJSON(*s.Settlement));m:=Match(s.Config,s.HandNumber,s.Scores);s.Status="hand_complete";if m.Done{s.Status="complete"};s.MatchWinners=m.Winners;endTurn(s)}
func abandon(s *State,reason string,seat int,at *int64){s.Status="abandoned";s.Abandonment=&Abandonment{reason,seat,at};s.MatchWinners=[]int{};endTurn(s);s.DisconnectedUntil=make([]*int64,s.PlayerCount)}
func begin(s *State,dealer int,deck []string,now int64)error{d,e:=Deal(s.Variant,s.PlayerCount,dealer,deck);if e!=nil{return e};s.Hands=d.Hands;s.Stock=d.Stock;s.Discard=d.Discard;s.Turn=ptr(d.Turn);s.Dealer=dealer;s.HandNumber++;s.Status="active";s.Phase=ptr("draw");s.Melds=[]Meld{};s.PlayedBefore=make([]bool,s.PlayerCount);s.RummyEligibleThisTurn=true;s.DrawnDiscard=nil;s.Recycles=0;s.TurnsCompleted=0;s.Settlement=nil;s.DeadlineMs=nil;if s.Mode=="online"{s.DeadlineMs=ptr(now+profile.Online.TurnTimeoutMs)};s.Abandonment=nil;s.MatchWinners=[]int{};return nil}
func due(s *State,now int64)bool{if s.Status!="active"||s.Mode!="online"{return false};d:=Expiry(now,s.DeadlineMs,s.DisconnectedUntil);if d==nil{return false};if *d=="TURN_TIMEOUT"{abandon(s,"turn_timeout",*s.Turn,ptr(now))}else{var seat int;fmt.Sscanf(*d,"DISCONNECT_%d",&seat);abandon(s,"disconnect_expired",seat,ptr(now))};return true}
func continuation(s State,c []Card)bool{if s.DrawnDiscard==nil||!has(s.Hands[*s.Turn],*s.DrawnDiscard)||len(s.Hands[*s.Turn])-len(c)!=1{return true};for _,x:=range c{if x.ID==*s.DrawnDiscard{return true}};return false}
func owned(s *State,c []Card)bool{if len(c)==0{return false};seen:=map[string]bool{};for _,x:=range c{if seen[x.ID]||!has(s.Hands[*s.Turn],x.ID){return false};seen[x.ID]=true};return true}
func remove(s *State,c []Card){seat:=*s.Turn;h:=[]string{};for _,id:=range s.Hands[seat]{found:=false;for _,x:=range c{if x.ID==id{found=true;break}};if !found{h=append(h,id)}};s.Hands[seat]=h;s.PlayedBefore[seat]=true;if len(h)==0{settle(s,"out",ptr(seat))}}
type Envelope struct{Version string `json:"version"`;MatchID string `json:"matchId"`;CommandID string `json:"commandId"`;ExpectedRevision int64 `json:"expectedRevision"`;Type string `json:"type"`;Payload json.RawMessage `json:"payload"`}
type payload struct{Deck []string;Dealer int;Seat int;NowMs int64;Kind string;Cards []Card;MeldID string;CardID string}
func exactKeys(m map[string]json.RawMessage,k []string)bool{if m==nil||len(m)!=len(k){return false};for _,s:=range k{if _,ok:=m[s];!ok{return false}};return true}
func decodeField[T any](m map[string]json.RawMessage,k string,target *T)bool{v,ok:=m[k];return ok&&string(v)!="null"&&json.Unmarshal(v,target)==nil}
func decodeCards(v json.RawMessage)([]Card,bool){var arr []map[string]json.RawMessage;if json.Unmarshal(v,&arr)!=nil||arr==nil{return nil,false};out:=[]Card{};for _,m:=range arr{var c Card;if !exactKeys(m,[]string{"id","as"})||!decodeField(m,"id",&c.ID)||json.Unmarshal(m["as"],&c.As)!=nil{return nil,false};out=append(out,c)};return out,true}
func DecodeEnvelope(raw []byte)(Envelope,error){var e Envelope;var m map[string]json.RawMessage;if json.Unmarshal(raw,&m)!=nil||!exactKeys(m,[]string{"version","matchId","commandId","expectedRevision","type","payload"})||!decodeField(m,"version",&e.Version)||!decodeField(m,"matchId",&e.MatchID)||!decodeField(m,"commandId",&e.CommandID)||!decodeField(m,"expectedRevision",&e.ExpectedRevision)||!decodeField(m,"type",&e.Type){return e,errCode("INVALID_COMMAND")};e.Payload=m["payload"];return e,nil}
func validateEnvelope(e Envelope,match string,now int64)(payload,error){var p payload;var m map[string]json.RawMessage;k,ok:=keys[e.Type];if !ok||e.Version!=Version||e.MatchID!=match||e.CommandID==""||utf8.RuneCountInString(e.CommandID)>128||!safe(e.ExpectedRevision)||!safe(now)||now>maxSafe-profile.Online.DisconnectGraceMs||json.Unmarshal(e.Payload,&m)!=nil||!exactKeys(m,k){return p,errCode("INVALID_COMMAND")};valid:=true;switch e.Type{case"START","NEXT_HAND":valid=decodeField(m,"deck",&p.Deck)&&p.Deck!=nil;if e.Type=="START"{valid=valid&&decodeField(m,"dealer",&p.Dealer)&&p.Dealer>=0};case"DISCONNECT","RECONNECT":valid=decodeField(m,"seat",&p.Seat)&&p.Seat>=0&&decodeField(m,"nowMs",&p.NowMs)&&safe(p.NowMs);case"EXPIRE":valid=decodeField(m,"nowMs",&p.NowMs)&&safe(p.NowMs);case"MELD","LAY_OFF":p.Cards,valid=decodeCards(m["cards"]);if e.Type=="MELD"{valid=valid&&decodeField(m,"kind",&p.Kind)}else{valid=valid&&decodeField(m,"meldId",&p.MeldID)};case"DISCARD":valid=decodeField(m,"cardId",&p.CardID)};if !valid{return p,errCode("INVALID_COMMAND")};return p,nil}
func transition(s *State,t string,p payload,now int64,shuffle Shuffle)([]Event,error){events:=[]Event{};bad:=errCode("ILLEGAL_ACTION");switch t{case"START","NEXT_HAND":dealer:=p.Dealer;if t=="NEXT_HAND"{dealer=Rotate(s.Dealer,s.PlayerCount)};if e:=begin(s,dealer,p.Deck,now);e!=nil{return nil,e};case"DRAW_STOCK","DRAW_DISCARD":source:="stock";if t=="DRAW_DISCARD"{source="discard"};d,e:=DrawCards(s.Stock,s.Discard,s.Recycles,source,shuffle);if e!=nil{return nil,e};s.Stock=d.Stock;s.Discard=d.Discard;s.Recycles=d.Recycles;s.Hands[*s.Turn]=sortHand(append(s.Hands[*s.Turn],d.Card));s.DrawnDiscard=nil;if source=="discard"{s.DrawnDiscard=ptr(d.Card)};s.Phase=ptr("play");events=append(events,Event{"draw",d.Card});case"MELD":if !owned(s,p.Cards)||!continuation(*s,p.Cards)||!ValidMeld(s.Variant,p.Kind,p.Cards){return nil,bad};s.Melds=append(s.Melds,Meld{fmt.Sprintf("m%d",len(s.Melds)+1),*s.Turn,p.Kind,canonicalMeld(p.Kind,p.Cards)});remove(s,p.Cards);case"LAY_OFF":i:=-1;for j,m:=range s.Melds{if m.ID==p.MeldID{i=j;break}};if i<0||!owned(s,p.Cards)||!continuation(*s,p.Cards){return nil,bad};m:=&s.Melds[i];result:=append(cp(m.Cards),p.Cards...);if !ValidLayoff(s.Variant,m.Kind,m.Cards,result){return nil,bad};m.Cards=canonicalMeld(m.Kind,result);remove(s,p.Cards);case"DISCARD":seat:=*s.Turn;d,e:=DiscardCard(s.Hands[seat],s.DrawnDiscard,p.CardID);if e!=nil{return nil,e};s.Hands[seat]=d.Hand;s.Discard=append(s.Discard,p.CardID);if d.Out{settle(s,"out",ptr(seat));break};s.TurnsCompleted++;s.Turn=ptr(Rotate(seat,s.PlayerCount));s.Phase=ptr("draw");s.DrawnDiscard=nil;s.RummyEligibleThisTurn=!s.PlayedBefore[*s.Turn];if Blocked(s.TurnsCompleted,len(s.Stock),len(s.Discard),s.Recycles){settle(s,"blocked",nil);break};s.DeadlineMs=nil;if s.Mode=="online"{s.DeadlineMs=ptr(now+profile.Online.TurnTimeoutMs)};case"DISCONNECT":if s.Mode!="online"||!seatOK(p.Seat,s.PlayerCount)||p.NowMs!=now||!s.Connected[p.Seat]{return nil,bad};s.Connected[p.Seat]=false;s.DisconnectedUntil[p.Seat]=ptr(now+profile.Online.DisconnectGraceMs);case"RECONNECT":if s.Mode!="online"||!seatOK(p.Seat,s.PlayerCount)||p.NowMs!=now||s.Connected[p.Seat]{return nil,bad};s.Connected[p.Seat]=true;s.DisconnectedUntil[p.Seat]=nil;case"EXPIRE":if p.NowMs!=now||!due(s,now){return nil,bad};default:return nil,errCode("INVALID_COMMAND")};return events,nil}
// Apply atomically validates and commits one trusted-seat or authority command.
// actor=nil is reserved for the authenticated service, not a client field.
func(a *Authority)Apply(actor *int,e Envelope,now int64)(Receipt,error){a.mu.Lock();defer a.mu.Unlock();return a.apply(actor,e,now)}
func(a *Authority)apply(actor *int,e Envelope,now int64)(Receipt,error){s:=a.s;var zero Receipt;if actor==nil&&!system(e.Type)||actor!=nil&&(!seatOK(*actor,s.PlayerCount)||system(e.Type)||s.Mode=="online"&&!s.Connected[*actor]){return zero,errCode("UNAUTHORIZED")};p,er:=validateEnvelope(e,s.MatchID,now);if er!=nil{return zero,er};if strings.HasPrefix(e.CommandID,"@expiry:")&&(actor!=nil||e.Type!="EXPIRE"||e.CommandID!=fmt.Sprintf("@expiry:%d",e.ExpectedRevision)){return zero,errCode("INVALID_COMMAND")};key:="system:"+e.CommandID;if actor!=nil{key=fmt.Sprintf("%d:%s",*actor,e.CommandID)};fp:=canonical(e);if old,ok:=s.CommandLedger[key];ok{if old.Fingerprint!=fp{return zero,errCode("COMMAND_ID_REUSED")};return copyJSON(old.Receipt),nil};n:=copyJSON(s);if e.Type!="EXPIRE"&&due(&n,now){id:=fmt.Sprintf("@expiry:%d",n.Revision);internal:=Envelope{Version,n.MatchID,id,n.Revision,"EXPIRE",marshal(map[string]any{"nowMs":now})};n.Revision++;n.CommandLedger["system:"+id]=LedgerEntry{canonical(internal),Receipt{id,n.Revision,n.Status,[]Event{}},now,nil};if er:=AssertConservation(n);er!=nil{return zero,er};a.s=n;return zero,errCode("MATCH_NOT_ACTIVE")};g:=Guard(GuardInput{Authorized:true,Revision:s.Revision,Expected:e.ExpectedRevision,Status:s.Status,Actor:value(actor,-1),Turn:value(s.Turn,-1),Phase:value(s.Phase,""),Type:e.Type});if g!="OK"{return zero,errCode(g)};events:=[]Event{};var recyclePermutation []string;if e.Type=="LEAVE"{var at *int64;if n.Mode=="online"{at=ptr(now)};abandon(&n,"leave",*actor,at)}else{events,er=transition(&n,e.Type,p,now,func(tail []string)([]string,error){p,e:=a.shuffle(tail);if e==nil{recyclePermutation=cp(p)};return p,e});if er!=nil{return zero,er}};n.Revision++;r:=Receipt{e.CommandID,n.Revision,n.Status,events};n.CommandLedger[key]=LedgerEntry{fp,copyJSON(r),now,recyclePermutation};if er:=AssertConservation(n);er!=nil{return zero,er};a.s=n;return copyJSON(r),nil}
func(a *Authority)Start(id string,now int64)(Receipt,error){a.mu.Lock();defer a.mu.Unlock();if old,ok:=a.s.CommandLedger["system:"+id];ok{var prior Envelope;if json.Unmarshal([]byte(old.Fingerprint),&prior)!=nil||prior.Type!="START"{return Receipt{},errCode("COMMAND_ID_REUSED")};return copyJSON(old.Receipt),nil};d,e:=SecureShuffle(DeckFor(a.s.Variant));if e!=nil{return Receipt{},e};dealer,e:=secureIndex(a.s.PlayerCount);if e!=nil{return Receipt{},e};return a.apply(nil,Envelope{Version,a.s.MatchID,id,a.s.Revision,"START",marshal(map[string]any{"deck":d,"dealer":dealer})},now)}
func(a *Authority)NextHand(id string,now int64)(Receipt,error){a.mu.Lock();defer a.mu.Unlock();if old,ok:=a.s.CommandLedger["system:"+id];ok{var prior Envelope;if json.Unmarshal([]byte(old.Fingerprint),&prior)!=nil||prior.Type!="NEXT_HAND"{return Receipt{},errCode("COMMAND_ID_REUSED")};return copyJSON(old.Receipt),nil};d,e:=SecureShuffle(DeckFor(a.s.Variant));if e!=nil{return Receipt{},e};return a.apply(nil,Envelope{Version,a.s.MatchID,id,a.s.Revision,"NEXT_HAND",marshal(map[string]any{"deck":d})},now)}
type Action map[string]any
var patterns=map[string][][]string{"set":{},"run":{}}
func init(){for _,rank:=range []string{"a","2","3","4","5","6","7","8","9","10","j","q","k"}{ids:=[]string{};for _,s:=range profile.SuitOrder{ids=append(ids,s+"-"+rank)};for omit:=0;omit<4;omit++{a:=[]string{};for i,id:=range ids{if i!=omit{a=append(a,id)}};patterns["set"]=append(patterns["set"],a)};patterns["set"]=append(patterns["set"],ids)};for _,s:=range profile.SuitOrder{ids:=[]string{};for _,c:=range profile.Cards{if c.Suit==s{ids=append(ids,c.ID)}};for start:=0;start<13;start++{for end:=start+3;end<=13;end++{patterns["run"]=append(patterns["run"],cp(ids[start:end]))}}}}
func proposals(variant string,hand []string,kind string,existing []Card)[][]Card{reps:=[]string{};hasJoker:=false;for _,c:=range existing{reps=append(reps,represented(c).ID);if c.As!=nil{hasJoker=true}};jokers:=[]string{};if variant=="joker"&&!hasJoker{for _,id:=range hand{if joker(id){jokers=append(jokers,id)}}};out:=[][]Card{};for _,pattern:=range patterns[kind]{if len(pattern)<=len(existing){continue};contains:=true;for _,id:=range reps{if !has(pattern,id){contains=false;break}};if !contains{continue};rest,missing:=[]string{},[]string{};for _,id:=range pattern{if !has(reps,id){rest=append(rest,id);if !has(hand,id){missing=append(missing,id)}}};if len(rest)>len(hand){continue};if len(missing)==0{a:=[]Card{};for _,id:=range rest{a=append(a,Card{id,nil})};out=append(out,a)};if len(missing)>1{continue};assignments:=rest;if len(missing)>0{assignments=missing};for _,j:=range jokers{for _,as:=range assignments{a:=[]Card{};for _,id:=range rest{if id==as{a=append(a,Card{j,ptr(as)})}else{a=append(a,Card{id,nil})}};if ValidMeld(variant,kind,append(cp(existing),a...)){out=append(out,a)}}}};return out}
func LegalActions(s State,viewer int)[]Action{out:=[]Action{};if s.Status!="active"||s.Turn==nil||viewer!=*s.Turn{return out};if value(s.Phase,"")=="draw"{if len(s.Stock)>0||s.Recycles<profile.Stock.MaxRecycles&&len(s.Discard)>=2{out=append(out,Action{"type":"DRAW_STOCK"})};if len(s.Discard)>0{out=append(out,Action{"type":"DRAW_DISCARD"})};return out};h:=s.Hands[viewer];for _,id:=range h{if s.DrawnDiscard==nil||id!=*s.DrawnDiscard{out=append(out,Action{"type":"DISCARD","cardId":id})}};sets:=[]Action{};for _,kind:=range []string{"set","run"}{for _,cards:=range proposals(s.Variant,h,kind,nil){sets=append(sets,Action{"type":"MELD","kind":kind,"cards":canonicalMeld(kind,cards)})}};for _,m:=range s.Melds{for _,cards:=range proposals(s.Variant,h,m.Kind,m.Cards){sets=append(sets,Action{"type":"LAY_OFF","meldId":m.ID,"cards":canonicalMeld(m.Kind,cards)})}};sort.Slice(sets,func(i,j int)bool{return canonical(sets[i])<canonical(sets[j])});for _,a:=range sets{if continuation(s,a["cards"].([]Card)){out=append(out,a)}};return out}
func ProjectSubset(s State,viewer int)map[string]any{counts:=[]int{};for _,h:=range s.Hands{counts=append(counts,len(h))};var top *string;if len(s.Discard)>0{top=ptr(s.Discard[len(s.Discard)-1])};var reveal [][]string;if s.Status=="complete"||s.Status=="hand_complete"{reveal=copyJSON(s.Hands)};return map[string]any{"handCounts":counts,"stockCount":len(s.Stock),"discardTop":top,"discardCount":len(s.Discard),"seat":viewer,"hand":cp(s.Hands[viewer]),"revealedHands":reveal}}
func PublicProjection(s State)map[string]any{var src map[string]any;json.Unmarshal(marshal(s),&src);out:=map[string]any{};for _,k:=range strings.Fields("version matchId variant mode playerCount config status revision handNumber dealer turn phase melds scores settlementHistory settlement deadlineMs connected avatars turnsCompleted recycles matchWinners abandonment"){out[k]=src[k]};p:=ProjectSubset(s,0);for _,k:=range []string{"handCounts","stockCount","discardTop","discardCount","revealedHands"}{out[k]=p[k]};return out}
func SeatProjection(s State,seat int)(map[string]any,error){if !seatOK(seat,s.PlayerCount){return nil,errCode("UNAUTHORIZED")};p:=PublicProjection(s);p["seat"]=seat;p["hand"]=cp(s.Hands[seat]);var draw *string;if s.Turn!=nil&&*s.Turn==seat{draw=s.DrawnDiscard};p["drawnDiscard"]=draw;p["legalActions"]=LegalActions(s,seat);return p,nil}
func(a *Authority)PublicState()map[string]any{return PublicProjection(a.PrivateState())}
func(a *Authority)SeatState(seat int)(map[string]any,error){return SeatProjection(a.PrivateState(),seat)}

type ReplayRecord struct{Actor *int `json:"actor"`;Envelope Envelope `json:"envelope"`;NowMs int64 `json:"nowMs"`;RecyclePermutation []string `json:"recyclePermutation"`;Revision int64 `json:"revision"`}
type Transcript struct{Settings Settings `json:"settings"`;Records []ReplayRecord `json:"records"`}
// PrivateTranscript is authority-only; it includes concealed deck permutations.
func PrivateTranscript(s State)(Transcript,error){t:=Transcript{Settings:Settings{s.MatchID,s.Variant,s.Mode,s.PlayerCount,s.Config,cp(s.Avatars)},Records:[]ReplayRecord{}};for key,v:=range s.CommandLedger{var actor *int;if !strings.HasPrefix(key,"system:"){var seat int;if _,e:=fmt.Sscanf(key,"%d:",&seat);e!=nil{return t,e};actor=ptr(seat)};e,err:=DecodeEnvelope([]byte(v.Fingerprint));if err!=nil{return t,err};t.Records=append(t.Records,ReplayRecord{actor,e,v.NowMs,v.RecyclePermutation,v.Receipt.Revision})};sort.Slice(t.Records,func(i,j int)bool{return t.Records[i].Revision<t.Records[j].Revision});return t,nil}
func Replay(t Transcript)(*Authority,error){return ReplayChecked(t,nil)}
// ReplayChecked verifies each reconstructed authority revision, including its private digest.
func ReplayChecked(t Transcript,check func(State)error)(*Authority,error){var current []string;a,e:=NewForTest(t.Settings,func(_ []string)([]string,error){if current==nil{return nil,errCode("STATE_INVARIANT")};return cp(current),nil});if e!=nil{return nil,e};for _,r:=range t.Records{current=r.RecyclePermutation;got,e:=a.Apply(r.Actor,r.Envelope,r.NowMs);if e!=nil{return nil,e};if got.Revision!=r.Revision{return nil,errCode("STATE_INVARIANT")};if check!=nil{if e:=check(a.PrivateState());e!=nil{return nil,e}}};a.shuffle=SecureShuffle;return a,nil}

// RestoreVerifiedSnapshot is for trusted persistence adapters that have verified
// the canonical state digest and replay journal. Never use on client input.
func RestoreVerifiedSnapshot(s State)(*Authority,error){if s.Version!=Version||AssertConservation(s)!=nil{return nil,errCode("STATE_INVARIANT")};return &Authority{s:copyJSON(s),shuffle:SecureShuffle},nil}
