package social

import (
 "crypto/hmac"
 "crypto/sha256"
 "encoding/binary"
 "encoding/hex"
 "encoding/json"
 "math/big"
)

type dominoesSessionRules struct{}
func NewDominoesRulesAdapter()(*RulesAdapter,error){return NewRulesAdapter(dominoesSessionRules{})}
func(dominoesSessionRules)Definition()RuleDefinition{return RuleDefinition{GameID:DominoesGameID,Version:"v1",Specification:"DM-3 dominoes double-six; DM-6 sealed format; HMAC-SHA256 round shuffle v1; seat-only projection; representative team winner"}}
func(dominoesSessionRules)MaxReplayActions()int{return 8192}
func(dominoesSessionRules)DefaultVariant(n int)(string,error){c,e:=ParseDominoesFormat("",n);if e!=nil{return "",e};return c.Format()}
func(dominoesSessionRules)VariantForSeats(r ClassicRoom,seats []ClassicSeat)(string,error){
 c,e:=ParseDominoesFormat(r.Format,r.SeatCount);if e!=nil||len(seats)!=c.SeatCount{return "",ErrInvalid}
 for i,s:=range seats{if s.Index!=i||s.Team!=dmTeam(c,i){return "",ErrInvalid}}
 return c.Format()
}
// A private genesis seed gives reproducible, unbiased round shuffles for
// journal replay. Neither the seed nor future stock is exposed to clients.
func dmSessionDeck(seed []byte,round int)[]DominoesTile{
 tiles:=DominoesTiles()
 var counter uint64
 for i:=len(tiles)-1;i>0;i--{
  modulus:=big.NewInt(int64(i+1))
  bound:=new(big.Int).Lsh(big.NewInt(1),256)
  bound.Sub(bound,new(big.Int).Mod(new(big.Int).Set(bound),modulus))
  for {
   var input [16]byte;binary.BigEndian.PutUint64(input[:8],uint64(round));binary.BigEndian.PutUint64(input[8:],counter);counter++
   mac:=hmac.New(sha256.New,seed);mac.Write([]byte("dominoes-round-v1"));mac.Write(input[:])
   n:=new(big.Int).SetBytes(mac.Sum(nil));if n.Cmp(bound)>=0{continue}
   j:=int(n.Mod(n,modulus).Int64());tiles[i],tiles[j]=tiles[j],tiles[i];break
  }
 }
 return tiles
}
func dmSessionFrame(f RuleFrame,s DominoesState)(RuleFrame,error){
 f.Round=s.Round;f.Phase=s.Phase;f.Turn=-1;f.Terminal=s.Phase=="finished";f.Winner=nil
 if s.Turn!=nil{f.Turn=*s.Turn}
 if s.WinnerTeam!=nil{f.Winner=dmInt(dmRepresentative(s.Config,*s.WinnerTeam))}
 f.Scores=make([]int64,s.Config.SeatCount)
 for i:=range f.Scores{f.Scores[i]=int64(s.Scores[dmTeam(s.Config,i)])}
 var e error;f.Data,e=EncodeDominoesState(s);return f,e
}
func dmSessionState(f RuleFrame)(DominoesState,error){
 var s DominoesState
 if !strictRuleJSON(f.Data,&s)||s.Validate()!=nil{return s,ErrInvalid}
 variant,e:=s.Config.Format();if e!=nil||variant!=f.Variant||s.Config.SeatCount!=f.SeatCount||s.Round!=f.Round||s.Phase!=f.Phase{return s,ErrInvalid}
 check,e:=dmSessionFrame(f,s);if e!=nil||check.Turn!=f.Turn||check.Terminal!=f.Terminal||len(check.Scores)!=len(f.Scores){return s,ErrInvalid}
 if (check.Winner==nil)!=(f.Winner==nil)||check.Winner!=nil&&*check.Winner!=*f.Winner{return s,ErrInvalid}
 for i,n:=range check.Scores{if n!=f.Scores[i]{return s,ErrInvalid}}
 return s,nil
}
func(r dominoesSessionRules)Initial(seed [32]byte,n int,b *RuleBudget)(RuleFrame,error){v,e:=r.DefaultVariant(n);if e!=nil{return RuleFrame{},e};return r.InitialVariant(seed,n,v,b)}
func(dominoesSessionRules)InitialVariant(seed [32]byte,n int,v string,b *RuleBudget)(RuleFrame,error){
 if e:=b.Charge(28);e!=nil{return RuleFrame{},e}
 c,e:=ParseDominoesFormat(v,n);if e!=nil{return RuleFrame{},e}
 s,e:=dmDeal(c,1,0,make([]int,dmTeamCount(c)),dmSessionDeck(seed[:],1));if e!=nil{return RuleFrame{},e}
 return dmSessionFrame(RuleFrame{SeatCount:n,Variant:v},s)
}
func(dominoesSessionRules)Validate(f RuleFrame)error{_,e:=dmSessionState(f);return e}
func(dominoesSessionRules)View(f RuleFrame,seat int)(json.RawMessage,error){
 s,e:=dmSessionState(f);if e!=nil{return nil,e};v,e:=s.Project(seat);if e!=nil{return nil,e};return json.Marshal(v)
}
func(dominoesSessionRules)Legal(f RuleFrame,seat int,b *RuleBudget)([]json.RawMessage,error){
 if e:=b.Charge(28);e!=nil{return nil,e};s,e:=dmSessionState(f);if e!=nil{return nil,e}
 moves,e:=LegalDominoesMoves(s,seat);if e!=nil{return nil,e};out:=make([]json.RawMessage,0,len(moves))
 for _,m:=range moves{raw,e:=json.Marshal(m);if e!=nil{return nil,e};out=append(out,raw)}
 return out,nil
}
func(dominoesSessionRules)Step(f RuleFrame,seat int,raw json.RawMessage,b *RuleBudget)(RuleFrame,error){
 if e:=b.Charge(28);e!=nil{return f,e};s,e:=dmSessionState(f);if e!=nil{return f,e}
 var m DominoesMove;if !strictRuleJSON(raw,&m)||m.Validate()!=nil{return f,ErrInvalid}
 if m.Kind=="next-round"{
  if s.Phase!="round-over"||s.Turn==nil||*s.Turn!=seat{return f,ErrInvalid}
  seed,e:=hex.DecodeString(f.Seed);if e!=nil||len(seed)!=32{return f,ErrInvalid}
  s,e=dmDeal(s.Config,s.Round+1,seat,s.Scores,dmSessionDeck(seed,s.Round+1));if e!=nil{return f,e}
 }else{s,e=ApplyDominoesMove(s,seat,m);if e!=nil{return f,e}}
 return dmSessionFrame(f,s)
}

type dominoesSessionBot struct{level string}
func NewDominoesBotPolicies()ClassicBotPolicies{return ClassicBotPolicies{Easy:dominoesSessionBot{"easy"},Medium:dominoesSessionBot{"medium"},Hard:dominoesSessionBot{"hard"}}}
func(p dominoesSessionBot)ChooseMove(raw json.RawMessage,level string,legal []json.RawMessage,b *RuleBudget)(json.RawMessage,error){
 if p.level!=level||len(legal)==0{return nil,ErrInvalid}
 var v DominoesView;if !strictRuleJSON(raw,&v)||v.Turn==nil{return nil,ErrInvalid}
 if e:=b.Charge(len(legal));e!=nil{return nil,e}
 if level=="easy"{
  // The framework calls policies twice. Select reproducible pseudo-random
  // variety from the visible view, never from the private genesis seed.
  h:=sha256.Sum256(raw);return legal[binary.BigEndian.Uint64(h[:8])%uint64(len(legal))],nil
 }
 m,e:=ChooseDominoesMove(v,*v.Turn,level);if e!=nil{return nil,e};return json.Marshal(m)
}
