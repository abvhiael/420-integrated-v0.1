package social

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "strconv"
 "time"
 tb "github.com/420integrated/420-integrated/packages/tarabish"
)

const TarabishGameID = "tarabish"
type tarabishRules struct{}
type tarabishMove struct {
 Type string `json:"type"`
 Suit string `json:"suit,omitempty"`
 Card string `json:"card,omitempty"`
 AnnounceRun *bool `json:"announceRun,omitempty"`
 Runs *[][]string `json:"runs,omitempty"`
 Bella *bool `json:"bella,omitempty"`
}
func NewTarabishRulesAdapter() (*RulesAdapter,error) { return NewRulesAdapter(tarabishRules{}) }
func (tarabishRules) Definition() RuleDefinition {
 return RuleDefinition{TarabishGameID,"v1","Cape Breton Tarabish cb-v1; four opposite partners; server-seeded deals, sealed declarations and replayable scoring; authenticated seat actions."}
}
func (tarabishRules) MaxReplayActions() int { return 8192 }
func (tarabishRules) ValidateSeats(r ClassicRoom, seats []ClassicSeat) error {
 if r.SeatCount!=4 || len(seats)!=4 { return ErrInvalid }
 for i,s:=range seats { if s.Index!=i || s.Team!=i%2 { return ErrInvalid } }
 return nil
}
func tbSeed(f RuleFrame) ([32]byte,error) {
 var seed [32]byte
 raw,e:=hex.DecodeString(f.Seed)
 if e!=nil || len(raw)!=32 { return seed,ErrInvalid }
 copy(seed[:],raw);return seed,nil
}
func tbDeck(seed [32]byte,hand int) ([]string,error) {
 if hand<1 || hand>8193 { return nil,ErrInvalid }
 rng:=RuleRandom{Seed:seed,Domain:"tarabish-cb-v1-deal-"+strconv.Itoa(hand)}
 return tb.Shuffle(func()(uint32,error){x,e:=rng.Uint64();return uint32(x),e})
}
func tbMatchID(seed [32]byte) string {
 h:=sha256.Sum256(append([]byte("tarabish-match-id-v1:"),seed[:]...))
 return hex.EncodeToString(h[:16])
}
// Acknowledging a completed trick or hand is assigned to its winning seat
// (dealer after a redeal/settlement). The seat never supplies the next deck.
func tbTurn(s tb.State) int {
 if s.ActiveSeat!=nil {return *s.ActiveSeat}
 switch s.Phase {
 case "trick_complete": if len(s.CompletedTricks)>0 { return s.CompletedTricks[len(s.CompletedTricks)-1].Winner }
 case "hand_complete","redeal_pending": return s.Dealer
 }
 return -1
}
func tbFrame(f RuleFrame,s tb.State)(RuleFrame,error){
 // Completed hand history is retained by the immutable private replay journal.
 // Avoid duplicating unbounded dealt-card history in the mutable snapshot.
 s.History=[]tb.HandHistory{}
 f.Round=s.HandNumber;f.Phase=s.Phase;f.Turn=tbTurn(s);f.Terminal=s.Phase=="match_complete";f.Winner=s.WinnerTeam
 f.Scores=[]int64{int64(s.Scores[0]),int64(s.Scores[1]),int64(s.Scores[0]),int64(s.Scores[1])}
 var e error;f.Data,e=json.Marshal(s);return f,e
}
func tbRestore(f RuleFrame)(tb.State,error){
 var s tb.State
 seed,e:=tbSeed(f)
 if e!=nil || f.SeatCount!=4 || !tbValidFormat(f.Variant) || !strictRuleJSON(f.Data,&s) || s.Profile!=tb.DefaultProfile() || s.MatchID!=tbMatchID(seed) || s.HandNumber!=f.Round || s.Phase!=f.Phase || s.Dealer<0 || s.Dealer>3 || s.Version<0 || len(s.History)!=0 || len(f.Scores)!=4 || f.Turn!=tbTurn(s) || f.Terminal!=(s.Phase=="match_complete") {return s,ErrInvalid}
 for i,n:=range f.Scores {if n!=int64(s.Scores[i%2]){return s,ErrInvalid}}
 if (s.WinnerTeam==nil)!=(f.Winner==nil) || s.WinnerTeam!=nil&&*s.WinnerTeam!=*f.Winner{return s,ErrInvalid}
 if s.ActiveSeat!=nil&&(*s.ActiveSeat<0||*s.ActiveSeat>3){return s,ErrInvalid}
 if s.Phase=="playing"&&(s.Trump==nil||s.ActiveSeat==nil){return s,ErrInvalid}
 if s.Phase=="trick_complete"&&(len(s.CompletedTricks)==0||s.Trump==nil||s.CallerTeam==nil){return s,ErrInvalid}
 if s.RunWinner!=nil&&(*s.RunWinner<0||*s.RunWinner>3){return s,ErrInvalid}
 return s,nil
}
func tbValidFormat(format string)bool{return format==""||format=="untimed"||format=="timed-120"||format=="timed-300"}
func (tarabishRules) DefaultVariant(n int)(string,error){if n!=4{return "",ErrInvalid};return "untimed",nil}
func (tarabishRules) VariantForSeats(r ClassicRoom,seats []ClassicSeat)(string,error){if !tbValidFormat(r.Format){return "",ErrInvalid};if r.Format==""{return "untimed",nil};return r.Format,nil}
func tbDeadline(f RuleFrame,now time.Time)*time.Time{
 var seconds int;switch f.Variant{case "timed-120":seconds=120;case "timed-300":seconds=300;default:return nil}
 due:=now.Add(time.Duration(seconds)*time.Second);return &due
}
func (r tarabishRules) Initial(seed [32]byte,n int,b *RuleBudget)(RuleFrame,error){return r.InitialVariant(seed,n,"untimed",b)}
func (tarabishRules) InitialVariant(seed [32]byte,n int,variant string,b *RuleBudget)(RuleFrame,error){
 f:=RuleFrame{SeatCount:n,Seed:hex.EncodeToString(seed[:]),Variant:variant}
 if !tbValidFormat(variant){return f,ErrInvalid}
 if n!=4{return f,ErrInvalid};if e:=b.Charge(64);e!=nil{return f,e}
 rng:=RuleRandom{Seed:seed,Domain:"tarabish-cb-v1-dealer"};dealer,e:=rng.Intn(4);if e!=nil{return f,e}
 deck,e:=tbDeck(seed,1);if e!=nil{return f,e}
 s,e:=tb.NewMatch(tb.DefaultProfile(),int(dealer),deck,tbMatchID(seed));if e!=nil{return f,e}
 return tbFrame(f,s)
}
func (tarabishRules) Validate(f RuleFrame)error{_,e:=tbRestore(f);return e}
func (tarabishRules) View(f RuleFrame,seat int)(json.RawMessage,error){
 s,e:=tbRestore(f);if e!=nil{return nil,e}
 return json.Marshal(tb.Project(s,seat))
}
func tbCommand(s tb.State,m tarabishMove,seed [32]byte)([]byte,int,error){
 p:=map[string]any{};actor:=tbTurn(s)
 switch m.Type {
 case "pass": if m.Suit!=""||m.Card!=""||m.AnnounceRun!=nil||m.Runs!=nil||m.Bella!=nil{return nil,0,ErrInvalid}
 case "call": if m.Suit==""||m.Card!=""||m.AnnounceRun!=nil||m.Runs!=nil||m.Bella!=nil{return nil,0,ErrInvalid};p["suit"]=m.Suit
 case "play":
  if m.Card==""||m.Suit!=""{return nil,0,ErrInvalid};p["card"]=m.Card
  if m.AnnounceRun!=nil{p["announceRun"]=*m.AnnounceRun};if m.Runs!=nil{p["runs"]=*m.Runs};if m.Bella!=nil{p["bella"]=*m.Bella}
 case "advance_trick","advance_hand":
  if m.Card!=""||m.Suit!=""||m.AnnounceRun!=nil||m.Runs!=nil||m.Bella!=nil{return nil,0,ErrInvalid}
  actor=-1;if m.Type=="advance_hand"{d,e:=tbDeck(seed,s.HandNumber+1);if e!=nil{return nil,0,e};p["deck"]=d}
 default:return nil,0,ErrInvalid
 }
 raw,e:=json.Marshal(map[string]any{"rulesVersion":tb.RulesVersion,"matchId":s.MatchID,"commandId":fmt.Sprintf("server-%d",s.Version+1),"expectedVersion":s.Version,"type":m.Type,"payload":p})
 return raw,actor,e
}
func (tarabishRules) Step(f RuleFrame,seat int,raw json.RawMessage,b *RuleBudget)(RuleFrame,error){
 if e:=b.Charge(64);e!=nil{return f,e}
 s,e:=tbRestore(f);if e!=nil{return f,e};if f.Terminal||seat!=f.Turn{return f,ErrForbidden}
 var m tarabishMove;if !strictRuleJSON(raw,&m){return f,ErrInvalid}
 seed,e:=tbSeed(f);if e!=nil{return f,e}
 cmd,actor,e:=tbCommand(s,m,seed);if e!=nil{return f,e}
 result:=tb.Apply(s,cmd,actor);if !result.Accepted{return f,ErrInvalid}
 return tbFrame(f,result.State)
}
func(r tarabishRules) ValidateSubmitted(f RuleFrame,seat int,raw json.RawMessage,b *RuleBudget)error{_,e:=r.Step(f,seat,raw,b);return e}
func (tarabishRules) Legal(f RuleFrame,seat int,b *RuleBudget)([]json.RawMessage,error){
 if e:=b.Charge(64);e!=nil{return nil,e};s,e:=tbRestore(f);if e!=nil{return nil,e}
 out:=[]json.RawMessage{};if f.Terminal||seat!=f.Turn{return out,nil}
 add:=func(m tarabishMove){raw,_:=json.Marshal(m);out=append(out,raw)}
 switch s.Phase{
 case "trick_complete":add(tarabishMove{Type:"advance_trick"})
 case "hand_complete","redeal_pending":add(tarabishMove{Type:"advance_hand"})
 case "bidding":
  a:=tb.LegalActions(s,seat);if a.Pass{add(tarabishMove{Type:"pass"})};for _,suit:=range a.Call{add(tarabishMove{Type:"call",Suit:suit})}
 case "playing":
  a:=tb.LegalActions(s,seat)
  for _,card:=range a.Cards{
   add(tarabishMove{Type:"play",Card:card})
   m:=tarabishMove{Type:"play",Card:card};yes:=true
   if a.AnnounceRun{m.AnnounceRun=&yes}
   if len(a.RunClaims)>0{runs:=[][]string{};for _,r:=range a.RunClaims{runs=append(runs,r.Cards)};m.Runs=&runs}
   for _,c:=range a.BellaCards{if c==card{m.Bella=&yes}}
   if len(a.BellaRunClaims)>0&&m.Runs!=nil{m.Bella=&yes}
   if m.AnnounceRun!=nil||m.Runs!=nil||m.Bella!=nil{
    seed,_:=tbSeed(f);cmd,actor,err:=tbCommand(s,m,seed);if err==nil&&tb.Apply(s,cmd,actor).Accepted{add(m)}
   }
  }
 default:return nil,ErrInvalid
 };return out,nil
}
func isCanonicalTarabishModule(m RuleModule)bool{_,ok:=m.(tarabishRules);return ok}
