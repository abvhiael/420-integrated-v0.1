package social
import("testing";"math/rand")
func bgFixture(seat int, own,enemy map[int]int,bar int) BackgammonPosition{
 var p BackgammonPosition; p.Off=[2]int{15,15};p.Bar[seat]=bar;p.Off[seat]-=bar
 for i,n:=range own{p.Points[bgPoint(seat,i)]=n*bgSign(seat);p.Off[seat]-=n}
 for i,n:=range enemy{p.Points[bgPoint(seat,i)]=-n*bgSign(seat);p.Off[1-seat]-=n}
 return p
}
func TestBackgammonStandardBarHitBlock(t *testing.T){
 for seat:=0;seat<2;seat++{
  p:=bgFixture(seat,map[int]int{5:13},map[int]int{23:1,22:2},2)
  seq,e:=LegalBackgammonTurns(p,seat,[2]int{1,2});if e!=nil||len(seq)==0{t.Fatal(e)}
  for _,s:=range seq{if len(s)!=1||s[0]!=(BackgammonMove{BackgammonBar,bgPoint(seat,23),1}){t.Fatal(s)}
   n,e:=ApplyBackgammonTurn(p,seat,[2]int{1,2},s);if e!=nil||n.Bar[1-seat]!=1||n.Bar[seat]!=1||n.Validate()!=nil{t.Fatal(n,e)}}
  if n,e:=ApplyBackgammonTurn(p,seat,[2]int{1,2},nil);e==nil||n!=p{t.Fatal("accepted pass")}
 }
}
func TestBackgammonStandardDoublesAndBlocked(t *testing.T){
 p:=InitialBackgammonPosition()
 for seat:=0;seat<2;seat++{s,e:=LegalBackgammonTurns(p,seat,[2]int{3,3});if e!=nil||len(s)==0{t.Fatal(e)};for _,m:=range s{if len(m)!=4{t.Fatal(m)}}}
 q:=bgFixture(0,map[int]int{5:14},map[int]int{23:2,22:2},1)
 s,e:=LegalBackgammonTurns(q,0,[2]int{1,2});if e!=nil||len(s)!=1||len(s[0])!=0{t.Fatal(s,e)}
 if n,e:=ApplyBackgammonTurn(q,0,[2]int{1,2},nil);e!=nil||n!=q{t.Fatal(n,e)}
}
func TestBackgammonStandardBearOff(t *testing.T){
 for seat:=0;seat<2;seat++{
  p:=bgFixture(seat,map[int]int{0:1,4:1},map[int]int{23:15},0)
  for _,m:=range p.bgMoves(seat,6){if m.From!=bgPoint(seat,4)||m.To!=BackgammonOff{t.Fatal(m)}}
  s,e:=LegalBackgammonTurns(p,seat,[2]int{5,6});if e!=nil{t.Fatal(e)};for _,m:=range s{n,e:=ApplyBackgammonTurn(p,seat,[2]int{5,6},m);if e!=nil||n.Winner()!=seat{t.Fatal(n,e)}}
  q:=bgFixture(seat,map[int]int{0:1,6:1},map[int]int{23:15},0)
  for _,m:=range q.bgMoves(seat,6){if m.To==BackgammonOff{t.Fatal("premature off")}}
 }
}
func TestBackgammonStandardHigherDieAndMaxUse(t *testing.T){
 p:=bgFixture(0,map[int]int{0:1},map[int]int{23:15},0)
 s,e:=LegalBackgammonTurns(p,0,[2]int{1,6});if e!=nil||len(s)!=1||len(s[0])!=1||s[0][0].Die!=6{t.Fatal(s,e)}
 q:=InitialBackgammonPosition();s,e=LegalBackgammonTurns(q,0,[2]int{1,2});if e!=nil||len(s)==0{t.Fatal(e)};for _,m:=range s{if len(m)!=2{t.Fatal(m)}}
 if _,e=ApplyBackgammonTurn(q,0,[2]int{1,2},s[0][:1]);e==nil{t.Fatal("partial turn accepted")}
 for _,d:=range [][2]int{{0,1},{7,1},{-1,2}}{if _,e:=LegalBackgammonTurns(q,0,d);e==nil{t.Fatal(d)}}
}
func TestBackgammonStandardRandomGames(t *testing.T){
 r:=rand.New(rand.NewSource(420))
 for game:=0;game<12;game++{p:=InitialBackgammonPosition();for turn:=0;turn<3000&&p.Winner()<0;turn++{seat:=turn%2;d:=[2]int{1+r.Intn(6),1+r.Intn(6)};s,e:=LegalBackgammonTurns(p,seat,d);if e!=nil||len(s)==0{t.Fatal(e)};p,e=ApplyBackgammonTurn(p,seat,d,s[r.Intn(len(s))]);if e!=nil||p.Validate()!=nil{t.Fatal(p,e)}};if p.Winner()<0{t.Fatal("game did not terminate",game)}}
}
