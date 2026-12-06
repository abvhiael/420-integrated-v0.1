package social

import (
 "encoding/json"
 "math/rand"
 "reflect"
 "testing"
 "time"
)

func TestDominoesAIHiddenIsolation(t *testing.T){
 rng:=rand.New(rand.NewSource(420))
 for _,variant:=range []string{"block","draw","all-fives"}{
  c:=DominoesConfig{variant,4,true,100}
  deck:=DominoesTiles();rng.Shuffle(len(deck),func(i,j int){deck[i],deck[j]=deck[j],deck[i]})
  s,e:=dmDeal(c,2,0,[]int{0,0},deck);if e!=nil{t.Fatal(e)}
  v,e:=s.Project(0);if e!=nil{t.Fatal(e)}
  before,_:=json.Marshal(s)
  for _,level:=range []string{"medium","hard"}{
   first,e:=ChooseDominoesMove(v,0,level);if e!=nil{t.Fatal(e)}
   for i:=0;i<12;i++{
    other:=s;other.Hands=make([][]DominoesTile,4);other.Hands[0]=append([]DominoesTile{},s.Hands[0]...)
    pool:=append([]DominoesTile{},s.Boneyard...)
    for j:=1;j<4;j++{pool=append(pool,s.Hands[j]...)}
    rng.Shuffle(len(pool),func(a,b int){pool[a],pool[b]=pool[b],pool[a]})
    at:=0;for j:=1;j<4;j++{n:=len(s.Hands[j]);other.Hands[j]=pool[at:at+n];at+=n}
    other.Boneyard=pool[at:]
    if e=other.Validate();e!=nil{t.Fatal(e)}
    projected,e:=other.Project(0);if e!=nil||!reflect.DeepEqual(projected,v){t.Fatal("changed observation")}
    _,move,e:=ApplyDominoesComputerTurn(other,0,level);if e!=nil||!reflect.DeepEqual(move,first){t.Fatal("concealed-state influence",level,move,first,e)}
   }
  }
  after,_:=json.Marshal(s);if string(before)!=string(after){t.Fatal("mutation")}
 }
}

func TestDominoesAIStrategy(t *testing.T){
 c:=DominoesConfig{"block",2,false,100}
 s:=dmFixture(t,c,[][]DominoesTile{{{1,1},{1,6},{0,2}},{{3,4},{4,5}}},[]DominoesPlacement{{DominoesTile{0,1},false,"opening","p1"}},0)
 v,_:=s.Project(0)
 // Easy must sample more than a single deterministic move.
 seen:=map[string]bool{}
 for i:=0;i<96;i++{m,e:=ChooseDominoesMove(v,0,"easy");if e!=nil{t.Fatal(e)};b,_:=json.Marshal(m);seen[string(b)]=true}
 if len(seen)<2{t.Fatal("easy lacks random variation")}
 // Immediate All Fives target attainment dominates all positional scores.
 c=DominoesConfig{"all-fives",2,false,50}
 s=dmFixture(t,c,[][]DominoesTile{{{0,4},{1,6},{2,3}},{{4,5},{5,6}}},[]DominoesPlacement{{DominoesTile{0,1},false,"opening","p1"}},0)
 s.Scores[0]=45;v,_=s.Project(0)
 for _,level:=range []string{"medium","hard"}{
  m,e:=ChooseDominoesMove(v,0,level);if e!=nil{t.Fatal(e)}
  n,e:=ApplyDominoesMove(s,0,m);if e!=nil||n.WinnerTeam==nil||*n.WinnerTeam!=0{t.Fatal("missed target",level,m,e)}
 }
 // Exact probability fixtures: 7 matching tiles among 14 unknown.
 if p:=dmAINoMatch(14,7,2);p<0.2307||p>0.2308{t.Fatal("hypergeometric",p)}
 if dmAINoMatch(7,7,1)!=0||dmAINoMatch(7,0,3)!=1{t.Fatal("probability boundary")}
}

func TestDominoesAIDifficultyDifferentiation(t *testing.T){
 rng:=rand.New(rand.NewSource(987))
 differences:=0
 for i:=0;i<48;i++{
  c:=DominoesConfig{"block",4,true,100}
  deck:=DominoesTiles();rng.Shuffle(28,func(i,j int){deck[i],deck[j]=deck[j],deck[i]})
  s,e:=dmDeal(c,2,0,[]int{0,0},deck);if e!=nil{t.Fatal(e)}
  // Compare on a non-opening position with actual exposed endpoints.
  moves,_:=LegalDominoesMoves(s,0);s,e=ApplyDominoesMove(s,0,moves[0]);if e!=nil{t.Fatal(e)}
  v,_:=s.Project(1)
  medium,e:=ChooseDominoesMove(v,1,"medium");if e!=nil{t.Fatal(e)}
  hard,e:=ChooseDominoesMove(v,1,"hard");if e!=nil{t.Fatal(e)}
  if !reflect.DeepEqual(medium,hard){differences++}
 }
 if differences==0{t.Fatal("hard policy indistinguishable from medium")}
 t.Logf("DM-4 hard/medium decision differences: %d/48",differences)
}

func TestDominoesAIInvalidView(t *testing.T){
 s,e:=NewDominoesState(DominoesConfig{"draw",2,false,100});if e!=nil{t.Fatal(e)}
 seat:=*s.Turn;v,_:=s.Project(seat)
 if _,e=ChooseDominoesMove(v,seat,"impossible");e==nil{t.Fatal("invalid difficulty")}
 if _,e=ChooseDominoesMove(v,1-seat,"hard");e==nil{t.Fatal("wrong actor")}
 bad:=v;bad.Hand=append([]DominoesTile{},v.Hand...);bad.Hand[0]=bad.Hand[1]
 if _,e=ChooseDominoesMove(bad,seat,"hard");e==nil{t.Fatal("duplicate tile")}
 bad=v;bad.BoneyardCount++
 if _,e=ChooseDominoesMove(bad,seat,"easy");e==nil{t.Fatal("invalid count")}
 bad=v;bad.Endpoints=[]DominoesEndpoint{{"fake",6,6}}
 if _,e=ChooseDominoesMove(bad,seat,"medium");e==nil{t.Fatal("invalid endpoint")}
}

func TestDominoesAICompleteMatches(t *testing.T){
 start:=time.Now()
 rng:=rand.New(rand.NewSource(42));matches,actions:=0,0
 for _,variant:=range []string{"block","draw","all-fives"}{
 for _,seats:=range []int{2,3,4}{
 for _,partners:=range []bool{false,true}{
  c:=DominoesConfig{variant,seats,partners,50};if c.Validate()!=nil{continue}
  for offset:=0;offset<3;offset++{
   deck:=DominoesTiles();rng.Shuffle(28,func(i,j int){deck[i],deck[j]=deck[j],deck[i]})
   s,e:=dmDeal(c,1,0,make([]int,dmTeamCount(c)),deck);if e!=nil{t.Fatal(e)}
   for step:=0;s.Phase!="finished";step++{
    if step>=10000{t.Fatal("nonterminating match",c)}
    seat:=*s.Turn;level:=[]string{"easy","medium","hard"}[(seat+offset)%3]
    legal,e:=LegalDominoesMoves(s,seat);if e!=nil{t.Fatal(e)}
    n,m,e:=ApplyDominoesComputerTurn(s,seat,level);if e!=nil{t.Fatal(c,seat,level,step,e)}
    found:=false;for _,candidate:=range legal{if reflect.DeepEqual(candidate,m){found=true}}
    if !found||n.Validate()!=nil{t.Fatal("illegal bot transition",c,m)}
    s=n;actions++
   }
   if s.WinnerTeam==nil||s.Scores[*s.WinnerTeam]<c.Target{t.Fatal("bad winner")}
   matches++
  }
 }}}
 if matches!=36||actions<36{t.Fatal(matches,actions)}
 t.Logf("DM-4 complete matches=%d legal actions=%d elapsed=%s",matches,actions,time.Since(start))
}

func TestDominoesAIForcedActions(t *testing.T){
 for _,level:=range []string{"easy","medium","hard"}{
  for _,variant:=range []string{"block","draw","all-fives"}{
   c:=DominoesConfig{variant,2,false,100}
   s:=dmFixture(t,c,[][]DominoesTile{{{2,3}},{{1,6},{4,5}}},[]DominoesPlacement{{DominoesTile{0,1},false,"opening","p1"}},0)
   _,m,e:=ApplyDominoesComputerTurn(s,0,level)
   want:="draw";if variant=="block"{want="pass"}
   if e!=nil||m.Kind!=want{t.Fatal(level,variant,m,e)}
  }
  s:=dmFixture(t,DominoesConfig{"block",2,false,100},[][]DominoesTile{{{0,1}},{{5,6}}},nil,0)
  n,_,e:=ApplyDominoesComputerTurn(s,0,level);if e!=nil{t.Fatal(e)}
  next,m,e:=ApplyDominoesComputerTurn(n,0,level);if e!=nil||m.Kind!="next-round"||next.Round!=3{t.Fatal(level,m,e)}
 }
}
