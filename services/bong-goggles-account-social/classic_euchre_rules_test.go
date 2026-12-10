package social

import (
 "bytes"
 "encoding/json"
 "math/rand"
 "reflect"
 "testing"
)
func euTestFrame(t *testing.T,seed byte)RuleFrame{t.Helper();f,e:= (euchreRules{}).Initial([32]byte{seed},4,NewRuleBudget(100000));if e!=nil{t.Fatal(e)};return f}
func euTestState(t *testing.T,f RuleFrame)euState{t.Helper();s,e:=euDecode(f);if e!=nil{t.Fatal(e)};return s}
func euTestStep(t *testing.T,f RuleFrame,m euMove)RuleFrame{t.Helper();raw,_:=json.Marshal(m);next,e:=(euchreRules{}).Step(f,f.Turn,raw,NewRuleBudget(100000));if e!=nil{t.Fatalf("step %v: %v",m,e)};euTestState(t,next);return next}
func TestEuchreDeckDeal(t *testing.T){
 d:=EuchreDeck();seen:=map[string]bool{};for _,c:=range d{if seen[c]{t.Fatal(c)};seen[c]=true};if len(seen)!=24{t.Fatal(len(seen))}
 a:=euTestFrame(t,1);b:=euTestFrame(t,1);if !reflect.DeepEqual(a,b){t.Fatal("nondeterministic")};if bytes.Equal(a.Data,euTestFrame(t,2).Data){t.Fatal("same deal")}
 s:=euTestState(t,a);for _,h:=range s.Hands{if len(h)!=5{t.Fatal(h)}};if len(s.Kitty)!=4||s.Dealer!=0||s.Turn!=1{t.Fatal(s)}
 if _,e:=NewEuchreRulesAdapter();e!=nil{t.Fatal(e)}
}
func TestEuchreBowersFollowSuit(t *testing.T){
 for _,trump:=range euSuits{for _,other:=range euSuits{if other==trump||!euSameColor(other,trump){continue};right,left:="J:"+trump,"J:"+other
 if euEffective(left,trump)!=trump||euStrength(right,trump,other)<=euStrength(left,trump,other)||euStrength(left,trump,other)<=euStrength("A:"+trump,trump,other){t.Fatal(trump)}
 s:=euState{Phase:"play",Turn:1,Trump:trump,Maker:0,Hands:[4][]string{nil,{left,"9:"+other,"A:"+trump}}}
 s.Trick=[]euPlay{{0,"K:"+other}};m:=euMoves(s,1);if len(m)!=1||m[0].Card!="9:"+other{t.Fatal(m)}
 s.Trick=[]euPlay{{0,"K:"+trump}};m=euMoves(s,1);if len(m)!=2||m[0].Card!=left{t.Fatal(m)}
 if euWinner([]euPlay{{0,"A:"+other},{1,left},{2,right}},trump)!=2{t.Fatal("right bower")}
 }}
}
func TestEuchreBiddingDiscardRedeal(t *testing.T){
 f:=euTestFrame(t,3)
 for i:=0;i<8;i++{s:=euTestState(t,f);if s.Turn!=(i+1)%4{t.Fatal(s.Turn)};f=euTestStep(t,f,euMoves(s,s.Turn)[0])}
 s:=euTestState(t,f);if s.Phase!="redeal"||s.Scores!=[2]int{}{t.Fatal(s)};f=euTestStep(t,f,euMoves(s,s.Turn)[0]);s=euTestState(t,f);if s.Dealer!=1||s.Round!=2||s.Turn!=2{t.Fatal(s)}
 f=euTestStep(t,f,euMoves(s,s.Turn)[2]);s=euTestState(t,f);if s.Phase!="discard"||len(s.Hands[s.Dealer])!=6||!s.Alone||len(s.Kitty)!=3{t.Fatal(s)}
 f=euTestStep(t,f,euMoves(s,s.Turn)[0]);s=euTestState(t,f);if s.Phase!="play"||len(s.Kitty)!=4||len(s.Hands[s.Dealer])!=5||euInactive(s,s.Turn){t.Fatal(s)}
 f=euTestFrame(t,4);for i:=0;i<4;i++{s=euTestState(t,f);f=euTestStep(t,f,euMoves(s,s.Turn)[0])};s=euTestState(t,f);for _,m:=range euMoves(s,s.Turn){if m.Type=="call"&&m.Suit==euSuit(s.Upcard){t.Fatal("turned down suit")}};f=euTestStep(t,f,euMoves(s,s.Turn)[1]);if euTestState(t,f).Phase!="play"{t.Fatal("second round pickup")}
}
func TestEuchreScoring(t *testing.T){for team:=0;team<2;team++{for tricks:=0;tricks<=5;tricks++{for _,alone:=range []bool{false,true}{got,p:=euPoints(team,tricks,alone);wantTeam,want:=team,1;if tricks<3{wantTeam,want=1-team,2}else if tricks==5{want=2;if alone{want=4}};if got!=wantTeam||p!=want{t.Fatal(team,tricks,alone,got,p)}}}}}
func TestEuchreAdversarial(t *testing.T){
 f:=euTestFrame(t,7);s:=euTestState(t,f);m:=euMoves(s,s.Turn)[0];raw,_:=json.Marshal(m)
 for _,seat:=range []int{-1,0,2,3,4}{if _,e:=(euchreRules{}).Step(f,seat,raw,NewRuleBudget(100000));e==nil{t.Fatal("out of turn",seat)}}
 next:=euTestStep(t,f,m);if _,e:=(euchreRules{}).Step(next,next.Turn,raw,NewRuleBudget(100000));e==nil{t.Fatal("duplicate pass")}
 for _,bad:=range []string{`{"type":"pass","revision":0,"revision":0}`,`{"type":"call","revision":0,"suit":"bogus"}`,`{"type":"pass","revision":0,"extra":true}`}{if _,e:=(euchreRules{}).Step(f,f.Turn,json.RawMessage(bad),NewRuleBudget(100000));e==nil{t.Fatal(bad)}}
 s.Hands[0][0]=s.Hands[1][0];corrupt,_:=euFrame(f,s);if (euchreRules{}).Validate(corrupt)==nil{t.Fatal("duplicate card accepted")}
 s=euTestState(t,f);s.Scores[0]=9;corrupt,_=euFrame(f,s);if (euchreRules{}).Validate(corrupt)==nil{t.Fatal("forged score")}
 for seat:=0;seat<4;seat++{v,e:=(euchreRules{}).View(f,seat);if e!=nil{t.Fatal(e)};var obj map[string]json.RawMessage;json.Unmarshal(v,&obj);for _,key:=range []string{"hands","kitty","seed","journal","priorScores"}{if _,ok:=obj[key];ok{t.Fatal(key)}};var hand []string;json.Unmarshal(obj["hand"],&hand);if !reflect.DeepEqual(hand,euTestState(t,f).Hands[seat]){t.Fatal("wrong hand")}}
}
func TestEuchreRandomizedMatches(t *testing.T){
 rng:=rand.New(rand.NewSource(420));for trial:=0;trial<100;trial++{f:=euTestFrame(t,byte(trial));finished:=false
 for step:=0;step<2000;step++{s:=euTestState(t,f);seen:=map[string]bool{};add:=func(c string){if seen[c]{t.Fatalf("duplicate %s",c)};seen[c]=true};for _,h:=range s.Hands{for _,c:=range h{add(c)}};for _,c:=range s.Kitty{add(c)};for _,p:=range s.Trick{add(p.Card)};for _,tr:=range s.Completed{for _,p:=range tr{add(p.Card)}}
 if len(seen)!=24||s.Tricks[0]+s.Tricks[1]!=len(s.Completed)||len(s.Completed)>5{t.Fatal("conservation")}
 if f.Terminal{if s.Scores[0]<10&&s.Scores[1]<10||s.Turn!=-1||len(s.Completed)!=5{t.Fatal("terminal")};if len(euMoves(s,0))!=0{t.Fatal("terminal move")};finished=true;break}
 if s.Phase=="play"&&euInactive(s,s.Turn){t.Fatal("inactive turn")}
 for seat:=0;seat<4;seat++{if seat!=s.Turn&&len(euMoves(s,seat))!=0{t.Fatal("out of turn legal")}}
 moves:=euMoves(s,s.Turn);if len(moves)==0{t.Fatal("deadlock")};m:=moves[rng.Intn(len(moves))];next:=euTestStep(t,f,m)
 if next.Round==f.Round&&next.Phase!="hand-over"&&next.Phase!="finished"&&!reflect.DeepEqual(next.Scores,f.Scores){t.Fatal("early scoring")}
 f=next
 };if !finished{t.Fatal("match did not terminate",trial)}}
}
