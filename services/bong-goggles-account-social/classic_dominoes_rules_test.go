package social

import (
 "encoding/json"
 "math/rand"
 "reflect"
 "testing"
)

func dmFixture(t *testing.T,c DominoesConfig,hands [][]DominoesTile,board []DominoesPlacement,turn int) DominoesState {
 t.Helper()
 used:=map[DominoesTile]bool{}
 for _,h:=range hands{for _,tile:=range h{used[tile]=true}}
 for _,p:=range board{used[p.Tile]=true}
 s:=DominoesState{DominoesPublicState:DominoesPublicState{Config:c,Round:2,Phase:"playing",Turn:dmInt(turn),Board:board,Scores:make([]int,dmTeamCount(c))},Hands:hands}
 for _,tile:=range DominoesTiles(){if !used[tile]{s.Boneyard=append(s.Boneyard,tile)}}
 var e error;s.Endpoints,e=dmBoard(c,board);if e!=nil{t.Fatal(e)};dmSync(&s)
 if e=s.Validate();e!=nil{t.Fatal(e)};return s
}

func TestDominoesRulesOpeningAndDeal(t *testing.T){
 deck:=DominoesTiles()
 for _,seats:=range []int{2,3,4}{
  c:=DominoesConfig{"draw",seats,false,100}
  s,e:=dmDeal(c,1,0,make([]int,seats),deck);if e!=nil{t.Fatal(e)}
  want:=5;if seats==2{want=7}
  for _,h:=range s.Hands{if len(h)!=want{t.Fatal("deal")}}
  if len(s.Boneyard)!=28-seats*want{t.Fatal("stock")}
  seat,tile:=dmOpening(s.Hands);moves,e:=LegalDominoesMoves(s,seat)
  if e!=nil||len(moves)!=1||*moves[0].Tile!=tile||moves[0].Endpoint!="opening"{t.Fatal(moves,e)}
  n,e:=ApplyDominoesMove(s,seat,moves[0]);if e!=nil||len(n.Board)!=1||*n.Turn!=(seat+1)%seats{t.Fatal(n,e)}
  if len(s.Board)!=0||len(s.Hands[seat])!=want{t.Fatal("mutated input")}
 }
 seat,tile:=dmOpening([][]DominoesTile{{{5,6}},{{4,6}}});if seat!=0||tile!=(DominoesTile{5,6}){t.Fatal("fallback")}
 seat,tile=dmOpening([][]DominoesTile{{{5,6}},{{0,0}}});if seat!=1||tile!=(DominoesTile{0,0}){t.Fatal("double priority")}
}

func TestDominoesRulesDrawPassAndOrientation(t *testing.T){
 for _,variant:=range []string{"block","draw","all-fives"}{
  c:=DominoesConfig{variant,2,false,100}
  s:=dmFixture(t,c,[][]DominoesTile{{{2,3}},{{1,6},{4,5}}},[]DominoesPlacement{{DominoesTile{0,1},false,"opening","p1"}},0)
  moves,e:=LegalDominoesMoves(s,0);if e!=nil||len(moves)!=1{t.Fatal(e,moves)}
  want:="draw";if variant=="block"{want="pass"};if moves[0].Kind!=want{t.Fatal(moves)}
  if _,e=ApplyDominoesMove(s,0,DominoesMove{Kind:"place",Tile:&s.Hands[0][0],Endpoint:"p1:a"});e==nil{t.Fatal("illegal match")}
  n,e:=ApplyDominoesMove(s,0,moves[0]);if e!=nil{t.Fatal(e)}
  if variant=="block"{if *n.Turn!=1||len(n.Boneyard)!=len(s.Boneyard){t.Fatal("block pass")}}else{if *n.Turn!=0||len(n.Hands[0])!=2||len(n.Boneyard)!=len(s.Boneyard)-1{t.Fatal("forced draw")}}
 }
 c:=DominoesConfig{"draw",2,false,100}
 s:=dmFixture(t,c,[][]DominoesTile{{{1,5},{2,2}},{{3,4}}},[]DominoesPlacement{{DominoesTile{5,6},false,"opening","p1"}},0)
 m:=DominoesMove{Kind:"place",Tile:&s.Hands[0][0],Endpoint:"p1:a"}
 n,e:=ApplyDominoesMove(s,0,m);if e!=nil||!n.Board[1].Reversed||n.Endpoints[1].Pip!=1{t.Fatal(n,e)}
 for _,bad:=range []DominoesMove{{Kind:"draw"},{Kind:"pass"},{Kind:"place",Tile:m.Tile,Endpoint:"missing"},{Kind:"next-round"}}{
  before,_:=json.Marshal(s);out,e:=ApplyDominoesMove(s,0,bad);after,_:=json.Marshal(s)
  if e==nil||!reflect.DeepEqual(out,s)||string(before)!=string(after){t.Fatal("invalid mutation",bad)}
 }
}

func TestDominoesRulesSpinnerAndScore(t *testing.T){
 c:=DominoesConfig{"all-fives",2,false,50}
 s:=dmFixture(t,c,[][]DominoesTile{{{5,5},{0,5},{2,5}},{{1,5},{3,5},{4,5}}},nil,0)
 n,e:=ApplyDominoesMove(s,0,DominoesMove{Kind:"place",Tile:&s.Hands[0][0],Endpoint:"opening"})
 if e!=nil||n.Scores[0]!=10||len(n.Endpoints)!=4{t.Fatal(n,e)}
 n,e=ApplyDominoesMove(n,1,DominoesMove{Kind:"place",Tile:&n.Hands[1][0],Endpoint:"p1:s0"})
 if e!=nil{t.Fatal(e)}
 sum:=0;for _,end:=range n.Endpoints{sum+=end.Contribution};if sum!=11{t.Fatal("one arm",sum)}
 n,e=ApplyDominoesMove(n,0,DominoesMove{Kind:"place",Tile:&n.Hands[0][0],Endpoint:"p1:s1"})
 if e!=nil{t.Fatal(e)}
 sum=0;for _,end:=range n.Endpoints{sum+=end.Contribution};if sum!=1{t.Fatal("two arms",sum)}
 n,e=ApplyDominoesMove(n,1,DominoesMove{Kind:"place",Tile:&n.Hands[1][0],Endpoint:"p1:s2"});if e!=nil{t.Fatal(e)}
 n,e=ApplyDominoesMove(n,0,DominoesMove{Kind:"place",Tile:&n.Hands[0][0],Endpoint:"p1:s3"});if e!=nil||n.RoundWinnerTeam==nil||*n.RoundWinnerTeam!=0{t.Fatal(n,e)}
}

func TestDominoesRulesSettlement(t *testing.T){
 c:=DominoesConfig{"block",4,true,100}
 s:=dmFixture(t,c,[][]DominoesTile{{{0,1}},{{5,6}},{{2,4}},{{3,4}}},nil,0)
 n,e:=ApplyDominoesMove(s,0,DominoesMove{Kind:"place",Tile:&s.Hands[0][0],Endpoint:"opening"})
 if e!=nil||n.Scores[0]!=18||n.Phase!="round-over"||*n.Turn!=0{t.Fatal(n,e)}
 n,e=ApplyDominoesMove(n,0,DominoesMove{Kind:"next-round"});if e!=nil||n.Round!=3||n.Scores[0]!=18||*n.Turn!=0||len(n.Board)!=0{t.Fatal(n,e)}
 // Settlement fixtures explicitly exercise combined team remainder and ties.
 s=dmFixture(t,c,[][]DominoesTile{{{0,1}},{{5,6}},{{0,2}},{{3,4}}},nil,0)
 dmSettle(&s,0,true);if s.Scores[0]!=15||*s.RoundWinnerTeam!=0{t.Fatal(s.Scores)}
 s=dmFixture(t,c,[][]DominoesTile{{{0,1}},{{0,2}},{{1,3}},{{0,3}}},nil,0)
 dmSettle(&s,0,true);if s.Scores[0]!=0||*s.RoundWinnerTeam!=0{t.Fatal("tie")}
}

func TestDominoesRulesCompleteMatches(t *testing.T){
 rng:=rand.New(rand.NewSource(420))
 for _,variant:=range []string{"block","draw","all-fives"}{
 for _,seats:=range []int{2,3,4}{
 for _,target:=range []int{50,100,150,200,250}{
 for _,partners:=range []bool{false,true}{
  c:=DominoesConfig{variant,seats,partners,target};if c.Validate()!=nil{continue}
  deck:=DominoesTiles();rng.Shuffle(len(deck),func(i,j int){deck[i],deck[j]=deck[j],deck[i]})
  s,e:=dmDeal(c,1,0,make([]int,dmTeamCount(c)),deck);if e!=nil{t.Fatal(e)}
  for step:=0;s.Phase!="finished";step++{
   if step>=20000{t.Fatal("match failed to terminate",c)}
   if e=s.Validate();e!=nil{t.Fatal(c,step,e)}
   seat:=*s.Turn;moves,e:=LegalDominoesMoves(s,seat);if e!=nil||len(moves)==0{t.Fatal(c,step,e)}
   m:=moves[rng.Intn(len(moves))]
   if m.Kind=="next-round"{deck=DominoesTiles();rng.Shuffle(28,func(i,j int){deck[i],deck[j]=deck[j],deck[i]});s,e=dmDeal(c,s.Round+1,seat,s.Scores,deck)}else{s,e=ApplyDominoesMove(s,seat,m)}
   if e!=nil{t.Fatal(c,step,m,e)}
   b,e:=EncodeDominoesState(s);if e!=nil||len(b)>16*1024{t.Fatal("state budget",len(b),e)}
   v,e:=s.Project(seat);if e!=nil{t.Fatal(e)};b,e=json.Marshal(v);if e!=nil||len(b)>4096{t.Fatal("projection budget",len(b),e)}
  }
  if s.WinnerTeam==nil||s.Scores[*s.WinnerTeam]<target||s.Turn!=nil{t.Fatal("terminal")}
  if _,e=ApplyDominoesMove(s,0,DominoesMove{Kind:"pass"});e==nil{t.Fatal("terminal action")}
 }}}}
}
func TestDominoesRulesConservationRejectsCorruption(t *testing.T){
 s,e:=NewDominoesState(DominoesConfig{"draw",2,false,100});if e!=nil{t.Fatal(e)}
 s.Boneyard[0]=s.Hands[0][0];if s.Validate()==nil{t.Fatal("duplicate tile")}
}
