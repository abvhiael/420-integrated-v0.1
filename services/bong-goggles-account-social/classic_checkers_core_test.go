package social

import (
 "bytes"
 "encoding/json"
 "reflect"
 "testing"
)

func TestCheckersCoreCaptureSequences(t *testing.T){
 f:=ckTestFrame(t,0,map[int]string{17:"b",26:"r",42:"r",44:"r",62:"R"})
 d,_:=ckDecode(f)
 paths,e:=ckCaptureSequences(d,0,NewRuleBudget(100000))
 want:=[]CheckersCaptureSequence{{[]int{17,35,49},[]int{26,42},false},{[]int{17,35,53},[]int{26,44},false}}
 if e!=nil||!reflect.DeepEqual(paths,want){t.Fatal(paths,e)}
 if p,e:=ckCaptureSequences(d,0,NewRuleBudget(1));e==nil||p!=nil{t.Fatal("partial paths on budget exhaustion")}
 for _,p:=range paths{
  next:=f
  for i:=1;i<len(p.Squares);i++{next=ckTestStep(t,next,p.Squares[i-1],p.Squares[i],false)}
  n,_:=ckDecode(next);m:=ckMaterial(n.Board)
  if m.RedRemaining!=2||m.RedCaptured!=10||m.BlackRemaining!=1||next.Turn!=1{t.Fatal(m)}
 }
 f=ckTestStep(t,f,17,35,false);d,_=ckDecode(f)
 paths,e=ckCaptureSequences(d,0,NewRuleBudget(100000))
 if e!=nil||len(paths)!=2||paths[0].Squares[0]!=35||paths[1].Squares[0]!=35{t.Fatal("continuation",paths,e)}
 f=ckTestFrame(t,0,map[int]string{42:"b",51:"r",53:"r",1:"R"})
 d,_=ckDecode(f);paths,e=ckCaptureSequences(d,0,NewRuleBudget(100000))
 if e!=nil||len(paths)!=1||!paths[0].Promotes||!reflect.DeepEqual(paths[0].Squares,[]int{42,60}){t.Fatal("promotion stop",paths,e)}
}
func TestCheckersCoreKingCycle(t *testing.T){
 f:=ckTestFrame(t,0,map[int]string{19:"B",26:"r",42:"r",44:"r",28:"r",62:"R"})
 d,_:=ckDecode(f);paths,e:=ckCaptureSequences(d,0,NewRuleBudget(100000))
 if e!=nil||len(paths)!=2{t.Fatal(paths,e)}
 for _,p:=range paths{
  if len(p.Captured)!=4||p.Squares[0]!=19||p.Squares[4]!=19{t.Fatal("king loop",p)}
  seen:=map[int]bool{}
  for _,c:=range p.Captured{if seen[c]{t.Fatal("double capture")};seen[c]=true}
 }
}
func TestCheckersCoreResignationReplay(t *testing.T){
 a,e:=NewCheckersRulesAdapter();if e!=nil{t.Fatal(e)}
 var seed [32]byte
 for _,seat:=range []int{0,1}{
  initial,e:=a.initial(seed,2);if e!=nil{t.Fatal(e)}
  m,e:=a.CheckersMaterial(initial);if e!=nil||m!=(CheckersMaterial{12,12,0,0}){t.Fatal(m,e)}
  paths,e:=a.CheckersCaptureSequences(initial,0,NewRuleBudget(100000));if e!=nil||len(paths)!=0{t.Fatal(paths,e)}
  if _,e=a.CheckersCaptureSequences(initial,1,NewRuleBudget(100000));e==nil{t.Fatal("wrong turn")}
  action:=json.RawMessage(`{"type":"resign"}`)
  next,turn,finished,winner,e:=a.Apply(initial,seat,action)
  if e!=nil||turn!=-1||!finished||winner==nil||*winner!=1-seat{t.Fatal("resign",e)}
  trace:=[]RuleTrace{{Sequence:2,Seat:seat,Action:action,BeforeHash:RuleHash(initial),AfterHash:RuleHash(next)}}
  replay,e:=a.Replay(seed,2,trace);if e!=nil||!bytes.Equal(next,replay){t.Fatal("resignation replay",e)}
  if _,_,_,_,e=a.Apply(next,seat,action);e==nil{t.Fatal("terminal action accepted")}
  m,e=a.CheckersMaterial(next);if e!=nil||m!=(CheckersMaterial{12,12,0,0}){t.Fatal(m,e)}
 }
}
func TestCheckersCoreMaterialAndDeterministicGames(t *testing.T){
 a,e:=NewCheckersRulesAdapter();if e!=nil{t.Fatal(e)}
 for game:=0;game<12;game++{
  var seed [32]byte;seed[0]=byte(game)
  raw,e:=a.initial(seed,2);if e!=nil{t.Fatal(e)}
  trace:=[]RuleTrace{}
  for i:=0;i<240;i++{
   f,e:=a.decode(raw);if e!=nil{t.Fatal(e)}
   if f.Terminal{break}
   d,_:=ckDecode(f);moves:=ckBoardMoves(d,f.Turn)
   paths,e:=a.CheckersCaptureSequences(raw,f.Turn,NewRuleBudget(100000));if e!=nil{t.Fatal(e)}
   if len(ckMoves(d,f.Turn,true))>0{
    covered:=map[[2]int]bool{}
    for _,p:=range paths{covered[[2]int{p.Squares[0],p.Squares[1]}]=true}
    for _,m:=range moves{if !covered[[2]int{*m.From,*m.To}]{t.Fatal("missing capture branch")}}
   }else if len(paths)!=0{t.Fatal("spurious capture")}
   m:=moves[(i*7+game)%len(moves)]
   action,_:=json.Marshal(m)
   before,_:=a.CheckersMaterial(raw)
   next,_,_,_,e:=a.Apply(raw,f.Turn,action);if e!=nil{t.Fatal(e)}
   after,_:=a.CheckersMaterial(next)
   delta:=0;if *m.From/8-*m.To/8==2||*m.To/8-*m.From/8==2{delta=1}
   if before.BlackRemaining+before.RedRemaining-after.BlackRemaining-after.RedRemaining!=delta||after.BlackRemaining+after.BlackCaptured!=12||after.RedRemaining+after.RedCaptured!=12{t.Fatal("material",before,after)}
   trace=append(trace,RuleTrace{Sequence:int64(i+2),Seat:f.Turn,Action:action,BeforeHash:RuleHash(raw),AfterHash:RuleHash(next)})
   raw=next
  }
  replay,e:=a.Replay(seed,2,trace);if e!=nil||!bytes.Equal(raw,replay){t.Fatal("game replay",game,e)}
 }
}
