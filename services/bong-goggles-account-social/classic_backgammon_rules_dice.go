package social

import (
 "encoding/hex"
 "encoding/json"
)

// Backgammon uses a private, crypto-random session seed supplied by the
// existing RulesAdapter. RuleRandom is deterministic for durable replay,
// domain separated and uses rejection sampling for unbiased dice.
const backgammonDiceDomain = "backgammon-dice-v1"
const backgammonDiceSpec = "standard-backgammon;two-seats;opening-high-die-first-ties-repeat;server-seeded-dice;roll-phase;full-roll-prefix;append-only-replay;single-and-point-matches;gammon-scoring;owned-cube;crawford;drop-scoring;strict-snapshot-v4"
type backgammonDiceRules struct{}
type backgammonDiceState struct {
 Position BackgammonPosition `json:"position"`
 Origin BackgammonPosition `json:"origin"`
 Dice [2]int `json:"dice"`
 Counter uint64 `json:"counter"`
 OpeningAttempts int `json:"openingAttempts"`
 RollNumber int `json:"rollNumber"`
 Game int `json:"game"`
 Target int `json:"target"`
 Results []BackgammonGameResult `json:"results"`
 Cube BackgammonCube `json:"cube"`
 Crawford bool `json:"crawford"`
 Prefix []BackgammonMove `json:"prefix"`
}
type backgammonDiceAction struct {
 Type string `json:"type"`
 Move *BackgammonMove `json:"move,omitempty"`
}
func NewBackgammonRulesAdapter()(*RulesAdapter,error){return NewRulesAdapter(backgammonDiceRules{})}
func (backgammonDiceRules) Definition()RuleDefinition{return RuleDefinition{GameID:BackgammonGameID,Version:"v4",Specification:backgammonDiceSpec}}
func (backgammonDiceRules) MaxReplayActions()int{return 8192}
func bgDiceDecode(f RuleFrame)(backgammonDiceState,error){
 var d backgammonDiceState
 if !strictRuleJSON(f.Data,&d){return d,ErrInvalid}
 var fields map[string]json.RawMessage
 if json.Unmarshal(f.Data,&fields)!=nil||len(fields)!=12{return d,ErrInvalid}
 for _,k:=range []string{"position","origin","dice","counter","openingAttempts","rollNumber","game","target","results","cube","crawford","prefix"}{if v,ok:=fields[k];!ok||string(v)=="null"{return d,ErrInvalid}}
 for _,k:=range []string{"position","origin"}{var p map[string]json.RawMessage;if json.Unmarshal(fields[k],&p)!=nil||len(p)!=3{return d,ErrInvalid};for key,size:=range map[string]int{"points":24,"bar":2,"off":2}{if !bgExactArray(p[key],size){return d,ErrInvalid}}}
 if !bgExactArray(fields["dice"],2){return d,ErrInvalid}
 var cube map[string]json.RawMessage;if json.Unmarshal(fields["cube"],&cube)!=nil||len(cube)!=3{return d,ErrInvalid};for _,k:=range []string{"value","owner","offer"}{if v,ok:=cube[k];!ok||string(v)=="null"{return d,ErrInvalid}}
 return d,nil
}
func bgExactArray(raw json.RawMessage,size int)bool{var a []json.RawMessage;if json.Unmarshal(raw,&a)!=nil||len(a)!=size{return false};for _,v:=range a{if string(v)=="null"{return false}};return true}
func bgDiceEncode(f RuleFrame,d backgammonDiceState)(RuleFrame,error){
 var e error;f.Data,e=json.Marshal(d);return f,e
}
func bgRollPair(r *RuleRandom)([2]int,error){
 var dice [2]int
 for i:=range dice{n,e:=r.Intn(6);if e!=nil{return dice,e};dice[i]=int(n)+1}
 return dice,nil
}
func bgOpening(r *RuleRandom)([2]int,int,int,error){
 for i:=1;i<=128;i++{
  dice,e:=bgRollPair(r);if e!=nil{return dice,0,0,e}
  if dice[0]>dice[1]{return dice,0,i,nil}
  if dice[1]>dice[0]{return dice,1,i,nil}
 }
 return [2]int{},0,0,ErrUnavailable
}
func (backgammonDiceRules) Initial(seed [32]byte,count int,b *RuleBudget)(RuleFrame,error){
 return (backgammonDiceRules{}).InitialVariant(seed,count,"single",b)
}
func (backgammonDiceRules) InitialVariant(seed [32]byte,count int,variant string,b *RuleBudget)(RuleFrame,error){
 target,e:=bgMatchTarget(variant);if e!=nil||count!=2{return RuleFrame{},ErrInvalid}
 if e:=b.Charge(256);e!=nil{return RuleFrame{},e}
 r:=RuleRandom{Seed:seed,Domain:backgammonDiceDomain}
 dice,seat,attempts,e:=bgOpening(&r);if e!=nil{return RuleFrame{},e}
 p:=InitialBackgammonPosition()
 return bgDiceEncode(RuleFrame{Variant:variant,SeatCount:2,Round:1,Phase:"move",Turn:seat,Scores:[]int64{0,0}},backgammonDiceState{Position:p,Origin:p,Dice:dice,Counter:r.Counter,OpeningAttempts:attempts,RollNumber:1,Game:1,Target:target,Cube:bgCenteredCube(),Crawford:target==1,Results:[]BackgammonGameResult{},Prefix:[]BackgammonMove{}})
}
func bgDiceOptions(f RuleFrame,d backgammonDiceState)([]backgammonDiceAction,error){
 if f.Phase=="next_game"{return []backgammonDiceAction{{Type:"next-game"}},nil}
 if f.Phase=="cube_response"{return []backgammonDiceAction{{Type:"take"},{Type:"drop"}},nil}
 if f.Phase=="roll"{out:=[]backgammonDiceAction{{Type:"roll"}};if bgCanDouble(d,f.Turn){out=append(out,backgammonDiceAction{Type:"double"})};return out,nil}
 if f.Phase!="move"{return nil,ErrInvalid}
 g,e:=AdvanceBackgammonTurn(d.Origin,f.Turn,d.Dice,d.Prefix);if e!=nil{return nil,e}
 if g.Complete{return []backgammonDiceAction{{Type:"pass"}},nil}
 out:=make([]backgammonDiceAction,0,len(g.Next))
 for _,m:=range g.Next{m:=m;out=append(out,backgammonDiceAction{Type:"move",Move:&m})}
 return out,nil
}
func (backgammonDiceRules) Legal(f RuleFrame,seat int,b *RuleBudget)([]json.RawMessage,error){
 if e:=b.Charge(1024);e!=nil{return nil,e}
 if f.Terminal||seat!=f.Turn||seat<0||seat>1{return nil,ErrForbidden}
 d,e:=bgDiceDecode(f);if e!=nil{return nil,e}
 options,e:=bgDiceOptions(f,d);if e!=nil{return nil,e}
 out:=make([]json.RawMessage,0,len(options))
 for _,a:=range options{raw,e:=json.Marshal(a);if e!=nil{return nil,e};out=append(out,raw)}
 return out,nil
}
func (backgammonDiceRules) Step(f RuleFrame,seat int,raw json.RawMessage,b *RuleBudget)(RuleFrame,error){
 if e:=b.Charge(2048);e!=nil{return f,e}
 if f.Terminal||seat!=f.Turn||seat<0||seat>1{return f,ErrForbidden}
 d,e:=bgDiceDecode(f);if e!=nil{return f,e}
 var a backgammonDiceAction
 if !strictRuleJSON(raw,&a){return f,ErrInvalid}
 canonical,e:=canonicalRuleAction(raw);if e!=nil{return f,e}
 opts,e:=bgDiceOptions(f,d);if e!=nil{return f,e}
 allowed:=false
 for _,o:=range opts{x,_:=json.Marshal(o);x,e=canonicalRuleAction(x);if e==nil&&string(x)==string(canonical){allowed=true;break}}
 if !allowed{return f,ErrInvalid}
 if a.Type=="double"{d.Cube.Offer=seat;f.Turn=1-seat;f.Phase="cube_response";return bgDiceEncode(f,d)}
 if a.Type=="take"{offer:=d.Cube.Offer;d.Cube.Value*=2;d.Cube.Owner=seat;d.Cube.Offer=-1;f.Turn=offer;f.Phase="roll";return bgDiceEncode(f,d)}
 if a.Type=="drop"{winner:=d.Cube.Offer;d.Cube.Offer=-1;bgAwardGame(&f,&d,BackgammonGameResult{Winner:winner,Kind:"drop",Base:1,Cube:d.Cube.Value,Points:d.Cube.Value});return bgDiceEncode(f,d)}
 if a.Type=="next-game"{
  seedBytes,e:=hex.DecodeString(f.Seed);if e!=nil||len(seedBytes)!=32{return f,ErrInvalid};var seed [32]byte;copy(seed[:],seedBytes)
  r:=RuleRandom{Seed:seed,Domain:backgammonDiceDomain,Counter:d.Counter};dice,seat,attempts,e:=bgOpening(&r);if e!=nil{return f,e}
  d.Game++;d.Cube=bgCenteredCube();d.Crawford=bgCrawfordForGame(d.Target,d.Results);d.Position=InitialBackgammonPosition();d.Origin=d.Position;d.Dice=dice;d.Counter=r.Counter;d.OpeningAttempts=attempts;d.RollNumber++;d.Prefix=[]BackgammonMove{};f.Round=d.RollNumber;f.Phase="move";f.Turn=seat
  return bgDiceEncode(f,d)
 }
 if a.Type=="roll"{
  seedBytes,e:=hex.DecodeString(f.Seed);if e!=nil||len(seedBytes)!=32{return f,ErrInvalid}
  var seed [32]byte;copy(seed[:],seedBytes)
  r:=RuleRandom{Seed:seed,Domain:backgammonDiceDomain,Counter:d.Counter}
  dice,e:=bgRollPair(&r);if e!=nil{return f,e}
  d.Dice=dice;d.Counter=r.Counter;d.RollNumber++;f.Phase="move"
  return bgDiceEncode(f,d)
 }
 if a.Type=="move"{d.Prefix=append(d.Prefix,*a.Move)}
 g,e:=AdvanceBackgammonTurn(d.Origin,seat,d.Dice,d.Prefix);if e!=nil{return f,e}
 d.Position=g.Position
 if !g.Complete{return bgDiceEncode(f,d)}
 if winner:=d.Position.Winner();winner>=0{
  result,e:=BackgammonScoreGame(d.Position,d.Cube.Value);if e!=nil{return f,e};bgAwardGame(&f,&d,result)
 }else{
  f.Turn=1-seat;f.Round++;f.Phase="roll";d.Origin=d.Position;d.Prefix=[]BackgammonMove{};d.Dice=[2]int{}
 }
 return bgDiceEncode(f,d)
}
func (backgammonDiceRules) Validate(f RuleFrame)error{
 d,e:=bgDiceDecode(f);if e!=nil{return e}
 if f.SeatCount!=2||len(f.Scores)!=2||f.Round<1||d.Position.Validate()!=nil||d.Origin.Validate()!=nil||d.Prefix==nil||len(d.Prefix)>4||d.OpeningAttempts<1||d.OpeningAttempts>128||d.RollNumber<1||d.RollNumber>f.Round||d.Counter<uint64(2*(d.OpeningAttempts+d.RollNumber-1)){return ErrInvalid}
 if e:=bgValidateCube(f,d);e!=nil{return e}
 if e:=bgValidateMatch(f,d);e!=nil{return e}
 if f.Terminal||f.Phase=="next_game"{
  if d.Results[len(d.Results)-1].Kind=="drop"{if d.Position.Winner()!=-1||d.RollNumber!=f.Round-1||d.Dice!=[2]int{}||len(d.Prefix)!=0||d.Origin!=d.Position{return ErrInvalid};return nil}
  w:=d.Position.Winner();if w<0||d.RollNumber!=f.Round{return ErrInvalid}
  g,e:=AdvanceBackgammonTurn(d.Origin,w,d.Dice,d.Prefix);if e!=nil||!g.Complete||g.Position!=d.Position{return ErrInvalid}
  return nil
 }
 if f.Turn<0||f.Turn>1||f.Winner!=nil||d.Position.Winner()!=-1{return ErrInvalid}
 switch f.Phase{
 case "roll","cube_response":
  if d.RollNumber!=f.Round-1||d.Dice!=[2]int{}||len(d.Prefix)!=0||d.Origin!=d.Position{return ErrInvalid}
 case "move":
  if d.RollNumber!=f.Round{return ErrInvalid}
  g,e:=AdvanceBackgammonTurn(d.Origin,f.Turn,d.Dice,d.Prefix);if e!=nil||g.Position!=d.Position||(g.Complete&&len(d.Prefix)!=0){return ErrInvalid}
 default:return ErrInvalid
 }
 return nil
}
func (backgammonDiceRules) View(f RuleFrame,seat int)(json.RawMessage,error){
 if seat<0||seat>1{return nil,ErrForbidden}
 d,e:=bgDiceDecode(f);if e!=nil{return nil,e}
 // Never expose the seed or random counter. History is reconstructed
 // from the immutable genesis and action journal, not a client ledger.
 return json.Marshal(struct{
 Position BackgammonPosition `json:"position"`
 Dice [2]int `json:"dice"`
 RollNumber int `json:"rollNumber"`
 OpeningAttempts int `json:"openingAttempts"`
 Phase string `json:"phase"`
 Turn int `json:"turn"`
 Game int `json:"game"`
 Target int `json:"target"`
 Scores []int64 `json:"scores"`
 Results []BackgammonGameResult `json:"results"`
 Cube BackgammonCube `json:"cube"`
 Crawford bool `json:"crawford"`
 }{d.Position,d.Dice,d.RollNumber,d.OpeningAttempts,f.Phase,f.Turn,d.Game,d.Target,f.Scores,d.Results,d.Cube,d.Crawford})
}
var _ RuleModule=backgammonDiceRules{}
