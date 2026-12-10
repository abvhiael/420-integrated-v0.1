package social
import("testing";"encoding/json";"strings")
func ceSpecialFixture(t *testing.T,hands [][]string,top string)RuleFrame{
 t.Helper();used:=map[string]bool{top:true};for _,h:=range hands{for _,c:=range h{used[c]=true}}
 s:=ceState{Hands:hands,Discard:[]string{top},ActiveSuit:ceSuit(top),Direction:1,Phase:"play"}
 for _,c:=range ceDeck(){if !used[c]{s.Stock=append(s.Stock,c)}}
 f,e:=ceFrame(RuleFrame{SeatCount:len(hands),Seed:strings.Repeat("00",32)},s);if e!=nil{t.Fatal(e)};return f
}
func ceSpecialStep(t *testing.T,f RuleFrame,m ceMove)RuleFrame{
 t.Helper();raw,_:=json.Marshal(m);next,e:=(ceRules{}).Step(f,f.Turn,raw,NewRuleBudget(1000));if e!=nil{t.Fatal(e)}
 if e=(ceRules{}).Validate(next);e!=nil{t.Fatal(e)};return next
}
func TestCrazyEightsSpecialStack(t *testing.T){
 f:=ceSpecialFixture(t,[][]string{{"2:hearts","3:clubs"},{"2:clubs","4:clubs"},{"2:diamonds","5:clubs"},{"2:spades","6:clubs"}},"3:hearts")
 for i,c:=range []string{"2:hearts","2:clubs","2:diamonds","2:spades"}{f=ceSpecialStep(t,f,ceMove{Type:"play",Card:c});s,_:=ceDecode(f);if s.PendingDraw!=2*(i+1){t.Fatal(s.PendingDraw)}}
 f=ceSpecialStep(t,f,ceMove{Type:"draw"});s,_:=ceDecode(f);if len(s.Hands[0])!=9||s.Turn!=1||s.PendingDraw!=0||s.Announcement!="+8 cards"{t.Fatal(s)}
}
func TestCrazyEightsSpecialQueensAndReverse(t *testing.T){
 for _,c:=range []struct{card,top,notice string;count,dir int}{{"Q:spades","3:spades","+5 cards",6,1},{"Q:hearts","3:hearts","miss a turn",1,1},{"A:hearts","3:hearts","reverse direction",1,-1}}{
 f:=ceSpecialFixture(t,[][]string{{c.card,"3:clubs"},{"4:clubs"},{"5:clubs"}},c.top);f=ceSpecialStep(t,f,ceMove{Type:"play",Card:c.card});s,_:=ceDecode(f);if s.Turn!=2||len(s.Hands[1])!=c.count||s.Direction!=c.dir||s.Announcement!=c.notice{t.Fatal(s)}
 }
}
func TestCrazyEightsSpecialLegacyIdentity(t *testing.T){
 a,e:=newCrazyEightsLegacyAdapter();if e!=nil{t.Fatal(e)};b,e:=NewCrazyEightsRulesAdapter();if e!=nil{t.Fatal(e)}
 v,h:=a.Identity();nv,nh:=b.Identity();if v!="v1"||nv!="v2"||h==nh{t.Fatal(v,nv)}
}
