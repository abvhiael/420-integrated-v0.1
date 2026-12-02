package social

import (
 "bytes"
 "encoding/json"
 "testing"
)

func TestBackgammonBotLegalDeterministic(t *testing.T){
 a,e:=NewBackgammonRulesAdapter();if e!=nil{t.Fatal(e)}
 policies:=NewBackgammonBotPolicies()
 for _,level:=range []string{"easy","medium","hard"}{
  p,e:=policies.policy(level);if e!=nil{t.Fatal(e)}
  raw,e:=a.initial([32]byte{42},2);if e!=nil{t.Fatal(e)}
  for step:=0;step<100;step++{
   f,e:=a.decode(raw);if e!=nil{t.Fatal(e)};if f.Terminal{break}
   d,e:=bgDiceDecode(f);if e!=nil{t.Fatal(e)}
   view,e:=a.View(raw,f.Turn);if e!=nil{t.Fatal(e)}
   if bytes.Contains(view,[]byte(f.Seed))||bytes.Contains(view,[]byte("counter")){t.Fatal("private randomness exposed")}
   legal,e:=a.LegalActions(raw,f.Turn);if e!=nil{t.Fatal(e)}
   limit,_,_:=botLimits(level)
   move,e:=p.ChooseMove(view,level,legal,NewRuleBudget(limit));if e!=nil{t.Fatal(level,step,e)}
   reversed:=append([]json.RawMessage(nil),legal...);for i,j:=0,len(reversed)-1;i<j;i,j=i+1,j-1{reversed[i],reversed[j]=reversed[j],reversed[i]}
   retry,e:=p.ChooseMove(view,level,reversed,NewRuleBudget(limit));if e!=nil||!bytes.Equal(move,retry){t.Fatal("non deterministic",e)}
   next,_,_,_,e:=a.Apply(raw,f.Turn,move);if e!=nil{t.Fatal(level,step,e)}
   nf,e:=a.decode(next);if e!=nil{t.Fatal(e)};nd,e:=bgDiceDecode(nf);if e!=nil{t.Fatal(e)}
   bgQualificationConservation(t,nd.Position)
   var act backgammonDiceAction;_ =json.Unmarshal(move,&act)
   if act.Type!="roll"&&act.Type!="next-game"&&nd.Counter!=d.Counter{t.Fatal("bot consumed dice entropy")}
   raw=next
  }
 }
}
func TestBackgammonBotDifficultyAndCube(t *testing.T){
 a,e:=NewBackgammonRulesAdapter();if e!=nil{t.Fatal(e)}
 raw,f,d:=bgCubeRollFixture(t,a,"single")
 // A clear race advantage; easy rolls, medium and hard offer.
 d.Position=bgFixture(f.Turn,map[int]int{0:5},map[int]int{20:15},0);d.Origin=d.Position
 f,e=bgDiceEncode(f,d);if e!=nil{t.Fatal(e)};raw,e=a.encode(f);if e!=nil{t.Fatal(e)}
 p:=NewBackgammonBotPolicies()
 for _,level:=range []string{"easy","medium","hard"}{
  policy,_:=p.policy(level);move,e:=a.ChooseMove(raw,f.Turn,level,policy);if e!=nil{t.Fatal(level,e)}
  var act backgammonDiceAction;_ =json.Unmarshal(move,&act);want:="double";if level=="easy"{want="roll"};if act.Type!=want{t.Fatal(level,act)}
 }
 raw=bgCubeApply(t,a,raw,f.Turn,"double");f,e=a.decode(raw);if e!=nil{t.Fatal(e)}
 for _,level:=range []string{"easy","medium","hard"}{
  policy,_:=p.policy(level);move,e:=a.ChooseMove(raw,f.Turn,level,policy);if e!=nil{t.Fatal(level,e)}
  var act backgammonDiceAction;_ =json.Unmarshal(move,&act);want:="drop";if level=="easy"{want="take"};if act.Type!=want{t.Fatal(level,act)}
 }
}
func TestBackgammonBotCompleteGames(t *testing.T){
 a,e:=NewBackgammonRulesAdapter();if e!=nil{t.Fatal(e)}
 p:=NewBackgammonBotPolicies()
 for i,levels:=range [][]string{{"easy","easy"},{"medium","easy"},{"hard","medium"}}{
  result,e:=QualifyBotMatch(a,[32]byte{byte(i+1),42},levels,p)
  if e!=nil||result.Winner==nil||len(result.Trace)==0{t.Fatal(levels,e)}
  f,e:=a.decode(result.State);if e!=nil||!f.Terminal{t.Fatal(e)}
  d,e:=bgDiceDecode(f);if e!=nil{t.Fatal(e)};bgQualificationConservation(t,d.Position)
  t.Logf("levels=%v actions=%d scores=%v",levels,len(result.Trace),result.Scores)
 }
}
