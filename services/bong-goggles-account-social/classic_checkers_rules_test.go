package social

import (
 "encoding/json"
 "testing"
 "bytes"
)

func ckTestFrame(t *testing.T,seat int,pieces map[int]string)RuleFrame{
 t.Helper()
 d:=checkersData{Continuation:-1,DrawOffer:-1}
 for i,p:=range pieces{d.Board[i]=p}
 d.History=[]string{ckKey(d,seat)}
 f,e:=ckEncode(RuleFrame{SeatCount:2,Round:1,Phase:"play",Turn:seat,Scores:[]int64{0,0}},d)
 if e!=nil|| (checkersRules{}).Validate(f)!=nil{t.Fatal("invalid test position",e)}
 return f
}
func ckTestStep(t *testing.T,f RuleFrame,from,to int,offer bool)RuleFrame{
 t.Helper()
 m:=checkersMove{Type:"move",From:&from,To:&to};if offer{m.Type="move-offer-draw"}
 raw,_:=json.Marshal(m);next,e:=(checkersRules{}).Step(f,f.Turn,raw,NewRuleBudget(100000))
 if e!=nil{t.Fatal("step",from,to,e)}
 if e=(checkersRules{}).Validate(next);e!=nil{t.Fatal("invalid result",e)}
 return next
}
func TestCheckersStandardInitialAndReplay(t *testing.T){
 a,e:=NewCheckersRulesAdapter();if e!=nil{t.Fatal(e)}
 var seed [32]byte
 raw,e:=a.initial(seed,2);if e!=nil{t.Fatal(e)}
 f,e:=a.decode(raw);if e!=nil||f.Turn!=0{t.Fatal("initial turn",e)}
 d,_:=ckDecode(f)
 for i,p:=range d.Board{
  want:="";if ckDark(i){if i<24{want="b"}else if i>=40{want="r"}}
  if p!=want{t.Fatalf("square %d: %q",i,p)}
 }
 moves,e:=a.LegalActions(raw,0);if e!=nil||len(moves)!=15{t.Fatal("initial seven moves plus offers and resignation",len(moves),e)}
 if nonturn,e:=a.LegalActions(raw,1);e!=nil||len(nonturn)!=1||string(nonturn[0])!=`{"type":"resign"}`{t.Fatal("wrong seat allowed board action",nonturn,e)}
 if _,_,_,_,e=a.Apply(raw,1,json.RawMessage(`{"type":"move","from":40,"to":33}`));e==nil{t.Fatal("wrong seat board move accepted")}
 trace:=[]RuleTrace{}
 for i:=0;i<150;i++{
  f,e=a.decode(raw);if e!=nil{t.Fatal(e)};if f.Terminal{break}
  legal,e:=a.LegalActions(raw,f.Turn);if e!=nil{t.Fatal(e)}
  move:=legal[0]
  next,_,_,_,e:=a.Apply(raw,f.Turn,move);if e!=nil{t.Fatal(e)}
  trace=append(trace,RuleTrace{Sequence:int64(i+2),Seat:f.Turn,Action:move,BeforeHash:RuleHash(raw),AfterHash:RuleHash(next)})
  raw=next
 }
 replay,e:=a.Replay(seed,2,trace);if e!=nil||!bytes.Equal(raw,replay){t.Fatal("replay mismatch",e)}
 view,e:=a.View(raw,0);if e!=nil{t.Fatal(e)}
 if _,e=DecodeCheckersProjection(view);e!=nil{t.Fatal(e)}
 if len(trace)==0{t.Fatal("empty replay")}
 trace[0].AfterHash="tampered";if _,e=a.Replay(seed,2,trace);e==nil{t.Fatal("tampered journal accepted")}
}
func TestCheckersMandatoryCaptureAndContinuation(t *testing.T){
 f:=ckTestFrame(t,0,map[int]string{17:"b",21:"b",26:"r",44:"r",62:"R"})
 d,_:=ckDecode(f);moves:=ckBoardMoves(d,0)
 if len(moves)!=1||*moves[0].From!=17||*moves[0].To!=35{t.Fatal("mandatory capture",moves)}
 raw:=json.RawMessage(`{"type":"move","from":21,"to":28}`)
 if _,e:=(checkersRules{}).Step(f,0,raw,NewRuleBudget(100000));e==nil{t.Fatal("quiet move accepted")}
 f=ckTestStep(t,f,17,35,false);d,_=ckDecode(f)
 if f.Turn!=0||d.Continuation!=35||d.Board[26]!=""{t.Fatal("continuation")}
 f=ckTestStep(t,f,35,53,false);d,_=ckDecode(f)
 if f.Turn!=1||d.Continuation!=-1||d.Board[44]!=""{t.Fatal("capture completion")}
}
func TestCheckersCaptureChoiceAndPromotion(t *testing.T){
 f:=ckTestFrame(t,0,map[int]string{35:"b",42:"r",44:"r",60:"R"})
 d,_:=ckDecode(f);if len(ckBoardMoves(d,0))!=2{t.Fatal("capture choice")}
 f=ckTestStep(t,f,35,49,false)
 d,_=ckDecode(f);if d.Board[42]!=""{t.Fatal("selected branch")}
 f=ckTestFrame(t,0,map[int]string{42:"b",51:"r",53:"r",1:"R"})
 f=ckTestStep(t,f,42,60,false);d,_=ckDecode(f)
 if d.Board[60]!="B"||f.Turn!=1||d.Continuation!=-1{t.Fatal("crowning must end turn")}
}
func TestCheckersKingsMenAndVictory(t *testing.T){
 f:=ckTestFrame(t,0,map[int]string{35:"B",26:"r",62:"R"})
 f=ckTestStep(t,f,35,17,false);d,_:=ckDecode(f)
 if d.Board[17]!="B"||d.Board[26]!=""{t.Fatal("king backward capture")}
 f=ckTestFrame(t,0,map[int]string{35:"b",26:"r",62:"R"})
 d,_=ckDecode(f);for _,m:=range ckBoardMoves(d,0){if *m.To<35{t.Fatal("backward man move")}}
 f=ckTestFrame(t,0,map[int]string{17:"b",26:"r"})
 f=ckTestStep(t,f,17,35,false)
 if !f.Terminal||f.Winner==nil||*f.Winner!=0{t.Fatal("capture victory")}
}
func TestCheckersAgreementAndRepetition(t *testing.T){
 f:=ckTestFrame(t,0,map[int]string{1:"B",62:"R"})
 f=ckTestStep(t,f,1,10,true)
 next,e:=(checkersRules{}).Step(f,1,json.RawMessage(`{"type":"accept-draw"}`),NewRuleBudget(100000))
 if e!=nil||!next.Terminal||next.Winner!=nil||(checkersRules{}).Validate(next)!=nil{t.Fatal("mutual draw",e)}
 f=ckTestFrame(t,0,map[int]string{1:"B",62:"R"})
 for i:=0;i<2;i++{f=ckTestStep(t,f,1,10,false);f=ckTestStep(t,f,62,53,false);f=ckTestStep(t,f,10,1,false);f=ckTestStep(t,f,53,62,false)}
 d,_:=ckDecode(f);if !f.Terminal||f.Winner!=nil||d.Reason!="threefold"{t.Fatal("threefold")}
}

func TestCheckersQuietLimitBoundary(t *testing.T){
 f:=ckTestFrame(t,0,map[int]string{1:"B",62:"R"})
 d,_:=ckDecode(f)
 // Synthetic threshold fixture: distinct valid position encodings, not a
 // claim that this history is reachable. Full replay is tested separately.
 d.Quiet=79;d.Revision=79;f.Round=80
 d.History=make([]string,80)
 for i:=0;i<79;i++{
  var h checkersData
  h.Board[1]="B";h.Board[62]="R"
  dark:=[]int{}
  for j:=0;j<64;j++{if ckDark(j)&&j!=1&&j!=62{dark=append(dark,j)}}
  h.Board[dark[i%30]]="B";h.Board[dark[(i/30+10+i%30)%30]]="R"
  d.History[i]=ckKey(h,i%2)
 }
 d.History[79]=ckKey(d,0)
 f,_=ckEncode(f,d)
 if e:=(checkersRules{}).Validate(f);e!=nil{t.Fatal(e)}
 f=ckTestStep(t,f,1,10,false);d,_=ckDecode(f)
 if !f.Terminal||f.Winner!=nil||d.Reason!="quiet-limit"||d.Quiet!=80{t.Fatal("quiet threshold")}
}
func TestCheckersImmobilizationVictory(t *testing.T){
 // Red at 8 cannot move to row 0 because 1 is occupied, nor jump beyond it.
 f:=ckTestFrame(t,0,map[int]string{1:"B",8:"r",35:"B"})
 f=ckTestStep(t,f,35,44,false)
 if !f.Terminal||f.Winner==nil||*f.Winner!=0{t.Fatal("immobilization")}
 d,_:=ckDecode(f);if d.Board[8]!="r"{t.Fatal("red piece must remain")}
}
func TestCheckersAdversarialActions(t *testing.T){
 f:=ckTestFrame(t,0,map[int]string{17:"b",21:"b",26:"r",44:"r",62:"R"})
 for _,raw:=range []string{
  `{"type":"move","from":17,"to":35,"to":33}`,
  `{"type":"move","from":17,"to":35,"extra":true}`,
  `{"type":"move","from":-1,"to":35}`,
  `{"type":"move","from":17,"to":64}`,
  `{"type":"move","from":17,"to":null}`,
  `{"type":"move","from":17,"to":53}`,
  `{"type":"move-offer-draw","from":17,"to":35}`,
  `{"type":"accept-draw"}`,
 }{
  if _,e:=(checkersRules{}).Step(f,0,json.RawMessage(raw),NewRuleBudget(100000));e==nil{t.Fatalf("accepted %s",raw)}
 }
 if _,e:=(checkersRules{}).Step(f,1,json.RawMessage(`{"type":"move","from":17,"to":35}`),NewRuleBudget(100000));e==nil{t.Fatal("wrong seat")}
 if _,e:=(checkersRules{}).Legal(f,0,NewRuleBudget(1));e==nil{t.Fatal("budget bypass")}
 f=ckTestStep(t,f,17,35,false)
 if _,e:=(checkersRules{}).Step(f,0,json.RawMessage(`{"type":"move","from":21,"to":28}`),NewRuleBudget(100000));e==nil{t.Fatal("switched piece")}
 f=ckTestStep(t,f,35,53,true)
 d,_:=ckDecode(f);if d.DrawOffer!=0||f.Turn!=1{t.Fatal("final jump offer")}
}
func TestCheckersPromotionAndShortKingsBothColors(t *testing.T){
 f:=ckTestFrame(t,1,map[int]string{10:"r",62:"B"})
 f=ckTestStep(t,f,10,1,false);d,_:=ckDecode(f)
 if d.Board[1]!="R"||f.Turn!=0{t.Fatal("red crown")}
 f=ckTestFrame(t,0,map[int]string{35:"B",62:"R"})
 d,_=ckDecode(f);moves:=ckBoardMoves(d,0)
 if len(moves)!=4{t.Fatal("king four directions")}
 for _,m:=range moves{delta:=*m.To/8-*m.From/8;if delta!=1&&delta!=-1{t.Fatal("flying king")}}
}
func FuzzCheckersActionBoundary(f *testing.F){
 f.Add([]byte(`{"type":"move","from":17,"to":35}`))
 f.Add([]byte(`{"type":"move","from":-1,"to":999}`))
 f.Fuzz(func(t *testing.T,raw []byte){
  frame:=ckTestFrame(t,0,map[int]string{17:"b",26:"r",62:"R"})
  next,e:=(checkersRules{}).Step(frame,0,raw,NewRuleBudget(100000))
  if e==nil&& (checkersRules{}).Validate(next)!=nil{t.Fatal("accepted action produced invalid state")}
 })
}
