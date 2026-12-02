package social

import (
 "bytes"
 "encoding/json"
 "math/rand"
 "testing"
)

// Independent conservation oracle, not a call to the engine's Validate.
func bgQualificationConservation(t *testing.T,p BackgammonPosition){
 t.Helper()
 totals:=[2]int{}
 for _,n:=range p.Points{if n>0{totals[0]+=n}else{totals[1]-=n}}
 for seat:=0;seat<2;seat++{if p.Bar[seat]<0||p.Off[seat]<0||totals[seat]+p.Bar[seat]+p.Off[seat]!=15{t.Fatalf("seat %d checker conservation: %+v",seat,p)}}
}
func TestBackgammonQualificationOpeningAllOrderedRolls(t *testing.T){
 p:=InitialBackgammonPosition()
 want:=[24]int{-2,0,0,0,0,5,0,3,0,0,0,-5,5,0,0,0,-3,0,-5,0,0,0,0,2}
 if p.Points!=want||p.Bar!=[2]int{}||p.Off!=[2]int{}{t.Fatal(p)}
 bgQualificationConservation(t,p)
 for seat:=0;seat<2;seat++{for x:=1;x<=6;x++{for y:=1;y<=6;y++{
  dice:=[2]int{x,y};seq,e:=LegalBackgammonTurns(p,seat,dice);if e!=nil||len(seq)==0{t.Fatal(seat,dice,e)}
  required:=2;if x==y{required=4}
  for _,moves:=range seq{
   if len(moves)!=required{t.Fatal(seat,dice,moves)}
   n:=p;used:=[7]int{}
   for _,m:=range moves{
    if m.Die!=x&&m.Die!=y{t.Fatal("foreign die")};used[m.Die]++
    if m.From<0||m.From>23||m.To<0||m.To>23||n.Points[m.From]*bgSign(seat)<=0||n.Points[m.To]*bgSign(seat) < -1||bgRelative(seat,m.From)-bgRelative(seat,m.To)!=m.Die{t.Fatal("illegal opening move",m)}
    n=n.bgApply(seat,m);bgQualificationConservation(t,n)
   }
   if x==y&&used[x]!=4||x!=y&&(used[x]!=1||used[y]!=1){t.Fatal("dice consumption",used)}
  }
 }}}
}
func TestBackgammonQualificationInvalidSnapshots(t *testing.T){
 a,e:=NewBackgammonRulesAdapter();if e!=nil{t.Fatal(e)}
 raw,e:=a.initial([32]byte{},2);if e!=nil{t.Fatal(e)}
 f,e:=a.decode(raw);if e!=nil{t.Fatal(e)}
 d,e:=bgDiceDecode(f);if e!=nil{t.Fatal(e)}
 for name,mutate:=range map[string]func(*RuleFrame,*backgammonDiceState){
  "missing-checker":func(_ *RuleFrame,d *backgammonDiceState){d.Position.Points[23]--},
  "extra-bar":func(_ *RuleFrame,d *backgammonDiceState){d.Position.Bar[0]++},
  "negative-off":func(_ *RuleFrame,d *backgammonDiceState){d.Position.Off[1]=-1},
  "bad-origin":func(_ *RuleFrame,d *backgammonDiceState){d.Origin.Points[23]--},
  "bad-die":func(_ *RuleFrame,d *backgammonDiceState){d.Dice[0]=7},
  "bad-counter":func(_ *RuleFrame,d *backgammonDiceState){d.Counter=0},
  "bad-cube":func(_ *RuleFrame,d *backgammonDiceState){d.Cube.Value=3},
  "orphan-offer":func(_ *RuleFrame,d *backgammonDiceState){d.Cube.Offer=0},
  "fake-crawford":func(_ *RuleFrame,d *backgammonDiceState){d.Crawford=true},
  "score-injection":func(f *RuleFrame,_ *backgammonDiceState){f.Scores=[]int64{1,0}},
  "fake-result":func(_ *RuleFrame,d *backgammonDiceState){d.Results=[]BackgammonGameResult{{Winner:0,Kind:"normal",Base:1,Cube:1,Points:1}}},
  "fake-target":func(_ *RuleFrame,d *backgammonDiceState){d.Target=15},
  "fake-phase":func(f *RuleFrame,_ *backgammonDiceState){f.Phase="roll"},
 }{t.Run(name,func(t *testing.T){ff,dd:=f,d;mutate(&ff,&dd);ff,e:=bgDiceEncode(ff,dd);if e!=nil{t.Fatal(e)};bad,_:=json.Marshal(ff);if a.ValidateSaved(bad)==nil{t.Fatal("invalid snapshot accepted")}})}
 for _,key:=range []string{"position","origin","dice","cube","crawford","prefix","results"}{
  var fields map[string]json.RawMessage;_ =json.Unmarshal(f.Data,&fields);delete(fields,key);ff:=f;ff.Data,_=json.Marshal(fields);bad,_:=json.Marshal(ff);if a.ValidateSaved(bad)==nil{t.Fatal("missing field",key)}
 }
 var fields map[string]json.RawMessage;_ =json.Unmarshal(f.Data,&fields)
 fields["dice"]=json.RawMessage(`[1,2,3]`);f.Data,_=json.Marshal(fields);bad,_:=json.Marshal(f);if a.ValidateSaved(bad)==nil{t.Fatal("oversized dice accepted")}
 if (BackgammonPosition{Off:[2]int{15,15}}).Validate()==nil{t.Fatal("two winners accepted")}
}
func TestBackgammonQualificationCompleteAdapterGames(t *testing.T){
 a,e:=NewBackgammonRulesAdapter();if e!=nil{t.Fatal(e)}
 for game,variant:=range []string{"single","single","single","single","match-1","match-3","match-5","match-7","match-9","match-11","match-15"}{
  t.Run(variant,func(t *testing.T){
   seed:=[32]byte{byte(game+1),42,0,19}
   r:=rand.New(rand.NewSource(int64(420+game)))
   raw,e:=a.initialConfigured(seed,2,variant);if e!=nil{t.Fatal(e)}
   var trace []RuleTrace
   for step:=0;step<8192;step++{
    f,e:=a.decode(raw);if e!=nil{t.Fatal(step,e)}
    d,e:=bgDiceDecode(f);if e!=nil{t.Fatal(e)}
    bgQualificationConservation(t,d.Position);bgQualificationConservation(t,d.Origin)
    if f.Terminal{
     if f.Winner==nil||len(d.Results)==0||f.Scores[*f.Winner]<1||d.Target>0&&f.Scores[*f.Winner]<int64(d.Target){t.Fatal("invalid winner",f)}
     cold,e:=NewBackgammonRulesAdapter();if e!=nil{t.Fatal(e)}
     replay,e:=cold.ReplayConfigured(seed,2,variant,trace);if e!=nil||!bytes.Equal(raw,replay){t.Fatal("complete replay mismatch",e)}
     if _,_,_,_,e=a.Apply(raw,0,json.RawMessage(`{"type":"roll"}`));e==nil{t.Fatal("terminal action accepted")}
     t.Logf("seed=%x actions=%d games=%d score=%v",seed,len(trace),d.Game,f.Scores)
     return
    }
    legal,e:=a.LegalActions(raw,f.Turn);if e!=nil||len(legal)==0{t.Fatal(step,e)}
    choice:=legal[r.Intn(len(legal))]
    // Single games and one-point match play to bearing off; longer
    // matches exercise random cube offers and responses as well.
    if d.Target<=1&&f.Phase=="roll"{choice=legal[0]}
    if d.Target<=1&&f.Phase=="cube_response"{t.Fatal("unexpected cube")}
    if _,_,_,_,e=a.Apply(raw,1-f.Turn,choice);e==nil{t.Fatal("wrong seat")}
    next,_,_,_,e:=a.Apply(raw,f.Turn,choice);if e!=nil{t.Fatal(step,string(choice),e)}
    nf,e:=a.decode(next);if e!=nil{t.Fatal(e)};nd,e:=bgDiceDecode(nf);if e!=nil{t.Fatal(e)}
    bgQualificationConservation(t,nd.Position)
    var act backgammonDiceAction;if !strictRuleJSON(choice,&act){t.Fatal("invalid legal action")}
    if act.Type!="roll"&&act.Type!="next-game"&&d.Counter!=nd.Counter{t.Fatal("non-roll consumed entropy")}
    if act.Type!="next-game"&&nd.Game!=d.Game{t.Fatal("unexpected new game")}
    if len(nd.Results)<len(d.Results)||len(nd.Results)>len(d.Results)+1{t.Fatal("history length")}
    for i,v:=range d.Results{if nd.Results[i]!=v{t.Fatal("rewritten result")}}
    trace=append(trace,RuleTrace{Sequence:int64(step+2),Seat:f.Turn,Action:choice,BeforeHash:RuleHash(raw),AfterHash:RuleHash(next)})
    raw=next
   }
   t.Fatal("game or match exceeded bounded replay capacity")
  })
 }
}
