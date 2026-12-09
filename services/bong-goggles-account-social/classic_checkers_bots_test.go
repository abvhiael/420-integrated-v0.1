package social

import (
 "bytes"
 "context"
 "encoding/json"
 "math/rand"
 "testing"
 "time"
)

func TestCheckersBotEvaluation(t *testing.T){
 d:=checkersData{Continuation:-1};d.Board[17]="b";d.Board[46]="r"
 if ckBotEval(d,0)!=-ckBotEval(d,1){t.Fatal("asymmetric evaluation")}
 start:=ckBotEval(d,0);d.Board[17]="";d.Board[35]="b"
 if ckBotEval(d,0)<=start{t.Fatal("advancement not rewarded")}
 start=ckBotEval(d,0);d.Board[35]="B"
 if ckBotEval(d,0)<=start{t.Fatal("king not rewarded")}
}
func TestCheckersBotCompleteCapture(t *testing.T){
 f:=ckTestFrame(t,0,map[int]string{17:"b",26:"r",42:"r",44:"R",62:"R"})
 d,_:=ckDecode(f)
 first:=ckBoardMoves(d,0)[0]
 next,turn:=ckBotAdvance(d,0,first)
 if turn!=0||next.Continuation!=35{t.Fatal("first jump ended turn")}
 s:=ckBotSearch{ctx:context.Background(),budget:NewRuleBudget(1000),nodes:1000}
 score,ok:=s.search(next,turn,0,0,-1000000,1000000)
 if !ok{t.Fatal("search failed")}
 best:=-1000000
 for _,m:=range ckBoardMoves(next,0){
  end,who:=ckBotAdvance(next,0,m)
  if who!=1||end.Continuation!=-1{t.Fatal("fixture did not finish")}
  v:=ckBotEval(end,0);if v>best{best=v}
 }
 if score!=best{t.Fatal("partial capture evaluated",score,best)}
}
func TestCheckersBotBudgetAndCancellation(t *testing.T){
 a,e:=NewCheckersRulesAdapter();if e!=nil{t.Fatal(e)}
 raw,e:=a.initial([32]byte{},2);if e!=nil{t.Fatal(e)}
 view,e:=a.View(raw,0);if e!=nil{t.Fatal(e)}
 legal,e:=a.LegalActions(raw,0);if e!=nil{t.Fatal(e)}
 for _,level:=range []string{"easy","medium","hard"}{
  p:=checkersBotPolicy{level}
  want:=ckBotFallback(legal)
  move,e:=p.ChooseMove(view,level,legal,NewRuleBudget(1));if e!=nil||!bytes.Equal(move,want){t.Fatal("node fallback",level,e)}
  move,e=a.ChooseMoveBounded(raw,0,level,p,1,time.Time{});if e!=nil||!bytes.Equal(move,want){t.Fatal("adapter node fallback",level,e)}
  move,e=a.ChooseMoveBounded(raw,0,level,p,1000,time.Now().Add(-time.Second));if e!=nil||!bytes.Equal(move,want){t.Fatal("adapter deadline fallback",level,e)}
  ctx,cancel:=context.WithCancel(context.Background());cancel()
  move,e=p.choose(ctx,view,level,legal,NewRuleBudget(1000));if e!=context.Canceled||!bytes.Equal(move,want){t.Fatal("cancel",level,e)}
  if _,_,_,_,e=a.Apply(raw,0,want);e!=nil{t.Fatal("illegal fallback",e)}
 }
}
func TestCheckersBotSeededDecisions(t *testing.T){
 a,e:=NewCheckersRulesAdapter();if e!=nil{t.Fatal(e)}
 rng:=rand.New(rand.NewSource(42031))
 raw,e:=a.initial([32]byte{},2);if e!=nil{t.Fatal(e)}
 for i:=0;i<36;i++{
  f,e:=a.decode(raw);if e!=nil{t.Fatal(e)};if f.Terminal{break}
  level:=[]string{"easy","medium","hard"}[i%3];p:=checkersBotPolicy{level}
  _,limit:=ckBotLimits(level)
  first,e:=a.ChooseMoveBounded(raw,f.Turn,level,p,limit,time.Time{});if e!=nil{t.Fatal(e)}
  second,e:=a.ChooseMoveBounded(raw,f.Turn,level,p,limit,time.Time{});if e!=nil||!bytes.Equal(first,second){t.Fatal("nondeterministic",i,e)}
  view,e:=a.View(raw,f.Turn);if e!=nil{t.Fatal(e)}
  legal,e:=a.LegalActions(raw,f.Turn);if e!=nil{t.Fatal(e)}
  rng.Shuffle(len(legal),func(i,j int){legal[i],legal[j]=legal[j],legal[i]})
  third,e:=p.ChooseMove(view,level,legal,NewRuleBudget(limit));if e!=nil||!bytes.Equal(first,third){t.Fatal("order dependent",i,e)}
  next,_,_,_,e:=a.Apply(raw,f.Turn,first);if e!=nil{t.Fatal(e)};raw=next
 }
}
func TestCheckersBotRejectForgedLegalList(t *testing.T){
 a,e:=NewCheckersRulesAdapter();if e!=nil{t.Fatal(e)}
 raw,e:=a.initial([32]byte{},2);if e!=nil{t.Fatal(e)}
 view,e:=a.View(raw,0);if e!=nil{t.Fatal(e)}
 legal,e:=a.LegalActions(raw,0);if e!=nil{t.Fatal(e)}
 p:=checkersBotPolicy{"easy"}
 bad:=append(append([]json.RawMessage(nil),legal...),json.RawMessage(`{"type":"move","from":0,"to":63}`))
 if _,e=p.ChooseMove(view,"easy",bad,NewRuleBudget(1000));e==nil{t.Fatal("forged legal action accepted")}
 if _,e=p.ChooseMove(view,"hard",legal,NewRuleBudget(1000));e==nil{t.Fatal("wrong difficulty")}
}
