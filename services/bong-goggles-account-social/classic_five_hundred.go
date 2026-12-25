package social

import (
 "encoding/hex"
 "encoding/json"
 "strconv"
 fh "github.com/420integrated/420-integrated/packages/fivehundred"
)

const FiveHundredGameID="500"
type fhRules struct{}
func NewFiveHundredRulesAdapter()(*RulesAdapter,error){return NewRulesAdapter(fhRules{})}
func(fhRules)Definition()RuleDefinition{return RuleDefinition{FiveHundredGameID,"v1","Canadian 500 v1.0.0: four opposite partners, 46 cards, six-card veuve, dual jokers, Nullo, strict follow suit, 1000-point settlement; replayable server-only seed."}}
func(fhRules)MaxReplayActions()int{return 8192}
func(fhRules)ValidateSeats(r ClassicRoom,seats []ClassicSeat)error{if r.SeatCount!=4||len(seats)!=4{return ErrInvalid};for i,s:=range seats{if s.Index!=i||s.Team!=i%2{return ErrInvalid}};return nil}
func fhDeckProvider(seed [32]byte)fh.Provider{return func(n int)([]string,error){
 if n<1||n>8193{return nil,ErrInvalid};d:=fh.CanonicalDeck();rng:=RuleRandom{Seed:seed,Domain:"canadian-500-v1-deal-"+strconv.Itoa(n)}
 for i:=len(d)-1;i>0;i--{j,e:=rng.Intn(uint64(i+1));if e!=nil{return nil,e};d[i],d[j]=d[j],d[i]};return d,nil
}}
func fhRestore(f RuleFrame)(*fh.Match,error){
 var s fh.State
 if f.SeatCount!=4||f.Variant!=""||!strictRuleJSON(f.Data,&s)||len(f.Scores)!=4||s.DealNumber!=f.Round||s.Phase!=f.Phase||s.Turn!=f.Turn||f.Terminal!=(s.Phase=="match-complete"){return nil,ErrInvalid}
 for i,n:=range f.Scores{if n!=int64(s.Scores[i%2]){return nil,ErrInvalid}}
 if f.Terminal{if f.Winner==nil||*f.Winner!=s.Winner{return nil,ErrInvalid}}else if f.Winner!=nil{return nil,ErrInvalid}
 raw,e:=hex.DecodeString(f.Seed);if e!=nil||len(raw)!=32{return nil,ErrInvalid};var seed [32]byte;copy(seed[:],raw)
 m,e:=fh.RestoreTrusted(s,fhDeckProvider(seed));if e!=nil{return nil,ErrInvalid};return m,nil
}
func fhFrame(f RuleFrame,s fh.State)(RuleFrame,error){
 f.Round=s.DealNumber;f.Phase=s.Phase;f.Turn=s.Turn;f.Terminal=s.Phase=="match-complete";f.Winner=nil
 if f.Terminal{w:=s.Winner;f.Winner=&w}
 f.Scores=[]int64{int64(s.Scores[0]),int64(s.Scores[1]),int64(s.Scores[0]),int64(s.Scores[1])}
 var e error;f.Data,e=json.Marshal(s);return f,e
}
func(fhRules)Initial(seed [32]byte,n int,b *RuleBudget)(RuleFrame,error){
 f:=RuleFrame{SeatCount:4,Seed:hex.EncodeToString(seed[:])};if n!=4{return f,ErrInvalid};if e:=b.Charge(64);e!=nil{return f,e}
 rng:=RuleRandom{Seed:seed,Domain:"canadian-500-v1-dealer"};dealer,e:=rng.Intn(4);if e!=nil{return f,e}
 p:=fhDeckProvider(seed);deck,e:=p(1);if e!=nil{return f,e};m,e:=fh.NewMatchFromDeck(int(dealer),deck,p);if e!=nil{return f,e};return fhFrame(f,m.Snapshot())
}
func(fhRules)Validate(f RuleFrame)error{_,e:=fhRestore(f);return e}
func(fhRules)View(f RuleFrame,seat int)(json.RawMessage,error){m,e:=fhRestore(f);if e!=nil{return nil,e};v,e:=m.Project(seat);if e!=nil{return nil,ErrInvalid};return json.Marshal(v)}
func(fhRules)Legal(f RuleFrame,seat int,b *RuleBudget)([]json.RawMessage,error){
 if e:=b.Charge(64);e!=nil{return nil,e};m,e:=fhRestore(f);if e!=nil{return nil,e};s:=m.Snapshot();out:=[]json.RawMessage{};if s.Turn!=seat||f.Terminal{return out,nil}
 add:=func(c fh.Command){c.Seat=seat;c.Version=s.Version;r,_:=json.Marshal(c);out=append(out,r)}
 switch s.Phase{
 case "bidding":for _,c:=range fh.LegalBids(s){add(fh.Command{Kind:"bid",Contract:c})}
 case "playing":for _,c:=range fh.LegalCards(s){add(fh.Command{Kind:"play",Card:c.Card,Nominate:c.Nominate})}
 case "nullo-exchange":for _,c:=range s.Hands[seat]{add(fh.Command{Kind:"exchange",Card:c})}
 case "nullo-discard":for _,c:=range s.Hands[seat]{add(fh.Command{Kind:"discard",Cards:[]string{c}})}
 case "kitty-discard": // A representative legal action; arbitrary six-card subsets are validated by Step.
  if len(s.Hands[seat])!=16{return nil,ErrInvalid};add(fh.Command{Kind:"discard",Cards:append([]string(nil),s.Hands[seat][:6]...)})
 case "hand-complete":add(fh.Command{Kind:"advance"})
 default:return nil,ErrInvalid
 };return out,nil
}
func(fhRules)Step(f RuleFrame,seat int,raw json.RawMessage,b *RuleBudget)(RuleFrame,error){
 if e:=b.Charge(64);e!=nil{return f,e};m,e:=fhRestore(f);if e!=nil{return f,e};var c fh.Command
 if !strictRuleJSON(raw,&c)||c.Seat!=seat||seat!=f.Turn{return f,ErrInvalid};s,e:=m.Apply(c);if e!=nil{return f,ErrInvalid};return fhFrame(f,s)
}
func(r fhRules)ValidateSubmitted(f RuleFrame,seat int,raw json.RawMessage,b *RuleBudget)error{_,e:=r.Step(f,seat,raw,b);return e}
func isCanonicalFHModule(m RuleModule)bool{_,ok:=m.(fhRules);return ok}

// A committed completed trick is held even across a server restart; the
// database session updated_at is the authoritative presentation boundary.
func fhCompletedTrickHold(f RuleFrame)bool{var s fh.State;return json.Unmarshal(f.Data,&s)==nil&&len(s.History)>0&&len(s.Trick)==0&&(s.Phase=="playing"||s.Phase=="hand-complete")}
