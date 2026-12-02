package social

import (
 "bytes"
 "encoding/json"
 "testing"
)

func TestBackgammonDiceOpeningAndReplay(t *testing.T){
 a,e:=NewBackgammonRulesAdapter();if e!=nil{t.Fatal(e)}
 var seed [32]byte
 found:=false
 for i:=0;i<256;i++{seed[0]=byte(i);r:=RuleRandom{Seed:seed,Domain:backgammonDiceDomain};dice,_,attempts,e:=bgOpening(&r);if e!=nil{t.Fatal(e)};if attempts>1&&dice[0]!=dice[1]{found=true;break}}
 if !found{t.Fatal("no deterministic tie fixture")}
 state,e:=a.initial(seed,2);if e!=nil{t.Fatal(e)}
 same,e:=a.initial(seed,2);if e!=nil||!bytes.Equal(state,same){t.Fatal("opening changed",e)}
 f,e:=a.decode(state);if e!=nil{t.Fatal(e)}
 d,e:=bgDiceDecode(f);if e!=nil||d.OpeningAttempts<2||d.Dice[0]==d.Dice[1]||d.Dice[f.Turn]<=d.Dice[1-f.Turn]{t.Fatal(d,e)}
 for seat:=0;seat<2;seat++{view,e:=a.View(state,seat);if e!=nil||bytes.Contains(view,[]byte(f.Seed))||bytes.Contains(view,[]byte("counter")){t.Fatal("secret leaked",e)}}
 initial:=append(json.RawMessage(nil),state...)
 var trace []RuleTrace
 for step:=0;step<25;step++{
  f,e=a.decode(state);if e!=nil{t.Fatal(e)};if f.Terminal{break}
  legal,e:=a.LegalActions(state,f.Turn);if e!=nil||len(legal)==0{t.Fatal(e)}
  if f.Phase=="move"{if _,_,_,_,e=a.Apply(state,f.Turn,json.RawMessage(`{"type":"roll"}`));e==nil{t.Fatal("duplicate roll accepted")}}
  if _,_,_,_,e=a.Apply(state,f.Turn,json.RawMessage(`{"type":"roll","dice":[6,6]}`));e==nil{t.Fatal("client roll substitution accepted")}
  if _,_,_,_,e=a.Apply(state,1-f.Turn,legal[0]);e==nil{t.Fatal("wrong seat accepted")}
  next,_,_,_,e:=a.Apply(state,f.Turn,legal[0]);if e!=nil{t.Fatal(e)}
  retry,_,_,_,e:=a.Apply(state,f.Turn,legal[0]);if e!=nil||!bytes.Equal(next,retry){t.Fatal("same input rerolled",e)}
  trace=append(trace,RuleTrace{Sequence:int64(step+2),Seat:f.Turn,Action:legal[0],BeforeHash:RuleHash(state),AfterHash:RuleHash(next)})
  state=next
 }
 cold,e:=NewBackgammonRulesAdapter();if e!=nil{t.Fatal(e)}
 replay,e:=cold.Replay(seed,2,trace);if e!=nil||!bytes.Equal(replay,state){t.Fatal("cold recovery changed dice",e)}
 history,e:=backgammonRollHistory(cold,initial,trace);if e!=nil||len(history)<3||!history[0].Tie{t.Fatal(history,e)}
 for i,r:=range history{if r.Dice[0]<1||r.Dice[0]>6||r.Dice[1]<1||r.Dice[1]>6||i>0&&r.Sequence<history[i-1].Sequence{t.Fatal(r)}}
 f,e=cold.decode(replay);if e!=nil{t.Fatal(e)}
 d,e=bgDiceDecode(f);if e!=nil||history[len(history)-1].Number!=d.RollNumber{t.Fatal(d,e)}
 trace[0].AfterHash="tampered"
 if _,e=backgammonRollHistory(cold,initial,trace);e==nil{t.Fatal("tampered history accepted")}
}
func TestBackgammonDiceDistribution(t *testing.T){
 r:=RuleRandom{Domain:backgammonDiceDomain}
 counts:=[6]int{}
 for i:=0;i<30000;i++{d,e:=bgRollPair(&r);if e!=nil{t.Fatal(e)};for _,n:=range d{if n<1||n>6{t.Fatal(n)};counts[n-1]++}}
 for _,n:=range counts{if n<9500||n>10500{t.Fatal(counts)}}
}
