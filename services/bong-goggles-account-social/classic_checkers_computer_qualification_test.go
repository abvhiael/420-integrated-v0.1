package social

import (
 "bytes"
 "encoding/json"
 "runtime"
 "sync"
 "testing"
 "time"
)

func ck33Fixture(t *testing.T,a *RulesAdapter,seat int,pieces map[int]string)json.RawMessage{
 t.Helper()
 f:=ckTestFrame(t,seat,pieces)
 f.GameID=a.definition.GameID;f.Version=a.definition.Version;f.RulesHash=a.hash
 f.Seed="0000000000000000000000000000000000000000000000000000000000000000"
 raw,e:=a.encode(f);if e!=nil{t.Fatal(e)};return raw
}

func ck33Decision(t *testing.T,a *RulesAdapter,raw json.RawMessage,level string) (json.RawMessage,RuleFrame){
 t.Helper()
 f,e:=a.decode(raw);if e!=nil||f.Terminal{t.Fatal("invalid active state",e)}
 limit,duration,e:=botLimits(level);if e!=nil{t.Fatal(e)}
 move,e:=a.ChooseMoveBounded(raw,f.Turn,level,checkersBotPolicy{level},limit,time.Now().Add(duration))
 if e!=nil{t.Fatal("decision",level,e)}
 var m checkersMove
 if !strictRuleJSON(move,&m)||m.Type!="move"||m.From==nil||m.To==nil{t.Fatal("non-board decision",string(move))}
 next,_,_,_,e:=a.Apply(raw,f.Turn,move);if e!=nil{t.Fatal("illegal decision",e)}
 n,e:=a.decode(next);if e!=nil{t.Fatal(e)}
 d,e:=ckDecode(n);if e!=nil{t.Fatal(e)}
 if !n.Terminal{
  if d.Continuation>=0{if n.Turn!=f.Turn||d.Continuation!=*m.To||n.Round!=f.Round{t.Fatal("broken capture continuation")}}else if n.Turn!=1-f.Turn||n.Round!=f.Round+1{t.Fatal("broken alternating turn")}
 }
 return next,n
}

func TestCheckersComputerTactics(t *testing.T){
 a,e:=NewCheckersRulesAdapter();if e!=nil{t.Fatal(e)}
 for _,level:=range []string{"easy","medium","hard"}{t.Run(level,func(t *testing.T){
  raw:=ck33Fixture(t,a,0,map[int]string{17:"b",21:"b",26:"r",44:"r",62:"R"})
  next,f:=ck33Decision(t,a,raw,level);d,_:=ckDecode(f)
  if f.Turn!=0||d.Continuation!=35||d.Board[26]!=""{t.Fatal("mandatory first jump")}
  _,f=ck33Decision(t,a,next,level);d,_=ckDecode(f)
  if f.Turn!=1||d.Continuation!=-1||d.Board[53]!="b"||d.Board[44]!=""{t.Fatal("mandatory second jump")}
  raw=ck33Fixture(t,a,0,map[int]string{42:"b",51:"r",53:"r",1:"R"})
  _,f=ck33Decision(t,a,raw,level);d,_=ckDecode(f)
  if f.Turn!=1||d.Continuation!=-1||d.Board[56]!="B"&&d.Board[60]!="B"{t.Fatal("promotion ends turn")}
  raw=ck33Fixture(t,a,1,map[int]string{10:"r",62:"B"})
  _,f=ck33Decision(t,a,raw,level);d,_=ckDecode(f)
  if f.Turn!=0||d.Board[1]!="R"&&d.Board[3]!="R"{t.Fatal("red promotion")}
  raw=ck33Fixture(t,a,0,map[int]string{17:"b",26:"r"})
  _,f=ck33Decision(t,a,raw,level)
  if !f.Terminal||f.Winner==nil||*f.Winner!=0{t.Fatal("capture endgame")}
  raw=ck33Fixture(t,a,0,map[int]string{1:"B",62:"R"})
  for i:=0;i<81;i++{
   raw,f=ck33Decision(t,a,raw,level)
   if f.Terminal{break}
  }
  d,_=ckDecode(f)
  if !f.Terminal{t.Fatal("king endgame did not conclude")}
  if f.Winner==nil&&d.Reason!="threefold"&&d.Reason!="quiet-limit"{t.Fatal("incorrect draw reason",d.Reason)}
  // Force a genuine third repetition: each legal successor already appears
  // twice in a valid bounded synthetic history. Any computer board move draws.
  raw=ck33Fixture(t,a,0,map[int]string{1:"B",62:"R"})
  f,e=a.decode(raw);if e!=nil{t.Fatal(e)}
  d,_=ckDecode(f);history:=[]string{}
  for _,m:=range ckBoardMoves(d,0){n,who:=ckBotAdvance(d,0,m);key:=ckKey(n,who);history=append(history,key,key)}
  d.History=append(history,ckKey(d,0));d.Quiet=len(history);d.Revision=int64(d.Quiet);f.Round=d.Quiet+1
  f,e=ckEncode(f,d);if e!=nil{t.Fatal(e)};raw,e=a.encode(f);if e!=nil{t.Fatal(e)}
  _,f=ck33Decision(t,a,raw,level);d,_=ckDecode(f)
  if !f.Terminal||f.Winner!=nil||d.Reason!="threefold"{t.Fatal("automatic draw not respected",d.Reason)}
 })}
}

func ck33CompleteMatch(t *testing.T,a *RulesAdapter,seed [32]byte,levels []string){
 t.Helper()
 result,e:=QualifyBotMatch(a,seed,levels,NewCheckersBotPolicies())
 if e!=nil{t.Fatal("complete match",levels,e)}
 if len(result.Trace)<2||len(result.Trace)>a.replayLimit(){t.Fatal("invalid match length",len(result.Trace))}
 f,e:=a.decode(result.State);if e!=nil||!f.Terminal{t.Fatal("match not terminal",e)}
 raw,e:=a.Replay(seed,2,result.Trace);if e!=nil||!bytes.Equal(raw,result.State){t.Fatal("replay mismatch",e)}
 d,_:=ckDecode(f)
 t.Logf("complete %s/%s: %d actions, %s, scores=%v",levels[0],levels[1],len(result.Trace),d.Reason,result.Scores)
}

func TestCheckersComputerCompleteMatches(t *testing.T){
 a,e:=NewCheckersRulesAdapter();if e!=nil{t.Fatal(e)}
 levels:=[]string{"easy","medium","hard"}
 for i,left:=range levels{for j,right:=range levels{
  t.Run(left+"-"+right,func(t *testing.T){ck33CompleteMatch(t,a,[32]byte{byte(i*3+j+1)},[]string{left,right})})
 }}
}

func TestCheckersComputerConcurrentGameplayMemory(t *testing.T){
 a,e:=NewCheckersRulesAdapter();if e!=nil{t.Fatal(e)}
 salad,e:=NewProductionWordSaladRulesAdapter();if e!=nil{t.Fatal(e)}
 policies,e:=NewWordSaladBotPolicies(salad);if e!=nil{t.Fatal(e)}
 runtime.GC();var baseline runtime.MemStats;runtime.ReadMemStats(&baseline)
 for round:=0;round<2;round++{
  var wg sync.WaitGroup
  for worker:=0;worker<3;worker++{
   worker:=worker;wg.Add(1);go func(){defer wg.Done()
    levels:=[]string{"easy","medium","hard"}
    ck33CompleteMatch(t,a,[32]byte{byte(round*3+worker+1)},[]string{levels[worker],levels[(worker+1)%3]})
   }()
  }
  wg.Wait();runtime.GC();var m runtime.MemStats;runtime.ReadMemStats(&m)
  t.Logf("concurrent match batch %d heap=%d baseline=%d sys=%d",round,m.HeapAlloc,baseline.HeapAlloc,m.Sys)
  if m.HeapAlloc>128<<20||m.HeapAlloc>baseline.HeapAlloc+(16<<20)||len(ckBotSearchSlots)!=0{t.Fatal("concurrent gameplay resource limit")}
 }
 runtime.KeepAlive(policies)
}
