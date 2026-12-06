package social
import("testing";"encoding/json";"strings")
func TestDominoesContractMatrix(t *testing.T){
 count:=0
 for _,variant:=range []string{"block","draw","all-fives"}{
 for _,seats:=range []int{2,3,4}{
 for _,target:=range []int{50,100,150,200,250}{
 for _,partners:=range []bool{false,true}{
 c:=DominoesConfig{variant,seats,partners,target}
 f,e:=c.Format()
 if partners&&seats!=4{if e==nil{t.Fatal("invalid partnership accepted")};continue}
 if e!=nil{t.Fatal(e)}
 parsed,e:=ParseDominoesFormat(f,seats);if e!=nil||parsed!=c{t.Fatal(f,parsed,e)}
 for seat:=0;seat<seats;seat++{team,e:=c.Team(seat);want:=seat;if partners{want=seat%2};if e!=nil||team!=want{t.Fatal("team",seat,team,e)}}
 count++
 }}}}
 if count!=60{t.Fatal(count)}
 for _,f:=range []string{"draw:individual:050","draw:individual:75","unknown:individual:100","draw:bad:100","draw:individual:100:extra"}{if _,e:=ParseDominoesFormat(f,4);e==nil{t.Fatal(f)}}
}
func TestDominoesPrivateProjection(t *testing.T){
 s:=DominoesState{DominoesPublicState:DominoesPublicState{Config:DominoesConfig{"draw",2,false,100}},Hands:[][]DominoesTile{{{0,1}},{{5,6}}},Boneyard:[]DominoesTile{{6,6}}}
 for _,seat:=range []int{-1,0,1}{
 v,e:=s.Project(seat);if e!=nil{t.Fatal(e)}
 b,e:=json.Marshal(v);if e!=nil{t.Fatal(e)}
 if strings.Contains(string(b),"\"hands\"")||strings.Contains(string(b),"\"boneyard\""){t.Fatal(string(b))}
 if seat==-1&&len(v.Hand)!=0{t.Fatal("public hand")}
 if seat>=0&&(len(v.Hand)!=1||v.Hand[0]!=s.Hands[seat][0]){t.Fatal("private hand")}
 }
 for _,seat:=range []int{-2,2}{if _,e:=s.Project(seat);e==nil{t.Fatal(seat)}}
}
func TestDominoesMoveContract(t *testing.T){
 n:=0;for a:=0;a<=6;a++{for b:=0;b<=6;b++{if (DominoesTile{a,b}).Valid(){n++}}};if n!=28{t.Fatal(n)}
 tile:=DominoesTile{1,6}
 for _,m:=range []DominoesMove{{Kind:"place",Tile:&tile,Endpoint:"opening"},{Kind:"draw"},{Kind:"pass"},{Kind:"next-round"}}{if e:=m.Validate();e!=nil{t.Fatal(e)}}
 for _,m:=range []DominoesMove{{Kind:"place"},{Kind:"draw",Tile:&tile},{Kind:"pass",Endpoint:"x"},{Kind:"unknown"}}{if e:=m.Validate();e==nil{t.Fatal(m)}}
}
