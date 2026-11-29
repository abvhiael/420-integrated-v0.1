package social

import (
 "bytes"
 "encoding/json"
 "fmt"
 "math/rand"
 "testing"
)

// Independent destination-first oracle: deliberately does not call any
// production movement, ownership, capture or promotion helper.
func ckOracle(board [64]string,seat,locked int)map[[2]int]bool{
 own,opp:="bB","rR";if seat==1{own,opp=opp,own}
 contains:=func(s,p string)bool{return p!=""&&(p==s[:1]||p==s[1:])}
 abs:=func(x int)int{if x<0{return -x};return x}
 quiet,jumps:=map[[2]int]bool{},map[[2]int]bool{}
 for from,p:=range board{
  if !contains(own,p)||(locked>=0&&from!=locked){continue}
  for to,q:=range board{
   if q!=""||(to/8+to%8)%2==0{continue}
   dr,dc:=to/8-from/8,to%8-from%8
   if abs(dr)!=abs(dc)||dr==0{continue}
   if p==own[:1]&&((seat==0&&dr<0)||(seat==1&&dr>0)){continue}
   pair:=[2]int{from,to}
   if abs(dr)==1{quiet[pair]=true}
   if abs(dr)==2&&contains(opp,board[(from+to)/2]){jumps[pair]=true}
  }
 }
 if locked>=0||len(jumps)>0{return jumps};return quiet
}
func ckCompareOracle(t *testing.T,d checkersData,seat int)map[[2]int]bool{
 t.Helper();want:=ckOracle(d.Board,seat,d.Continuation);got:=ckBoardMoves(d,seat)
 if len(got)!=len(want){t.Fatalf("move count seat=%d board=%v lock=%d got=%v want=%v",seat,d.Board,d.Continuation,len(got),want)}
 seen:=map[[2]int]bool{}
 for _,m:=range got{p:=[2]int{*m.From,*m.To};if !want[p]||seen[p]{t.Fatal("illegal or duplicate generated move",p)};seen[p]=true}
 return want
}
func TestCheckersAdversarialExhaustiveLocal(t *testing.T){
 // Every legal origin, every possible single blocker square, all four
 // blocker identities, both colors and both ranks, all 64 destinations.
 cases:=0
 for seat:=0;seat<2;seat++{
  for _,piece:=range []string{"b","B","r","R"}{
   if (seat==0&&(piece=="r"||piece=="R"))||(seat==1&&(piece=="b"||piece=="B")){continue}
   for from:=0;from<64;from++{
    if (from/8+from%8)%2==0||(piece=="b"&&from/8==7)||(piece=="r"&&from/8==0){continue}
    for block:=-1;block<64;block++{
     if block==from||(block>=0&&(block/8+block%8)%2==0){continue}
     for _,other:=range []string{"b","B","r","R"}{
      if block>=0&&((other=="b"&&block/8==7)||(other=="r"&&block/8==0)){continue}
      d:=checkersData{Continuation:-1,DrawOffer:-1};d.Board[from]=piece;if block>=0{d.Board[block]=other}
      ckCompareOracle(t,d,seat);cases++
     }
    }
   }
  }
 }
 t.Logf("exhaustive local configurations: %d",cases)
 if cases<10000{t.Fatal("coverage unexpectedly reduced",cases)}
}
func TestCheckersAdversarialAllDestinations(t *testing.T){
 positions:=[]RuleFrame{
  ckTestFrame(t,0,map[int]string{17:"b",21:"b",26:"r",44:"r",62:"R"}),
  ckTestFrame(t,1,map[int]string{46:"r",37:"b",1:"B"}),
  ckTestFrame(t,0,map[int]string{35:"B",44:"r",62:"R"}),
  ckTestFrame(t,1,map[int]string{28:"R",19:"b",1:"B"}),
 }
 positions=append(positions,ckTestStep(t,positions[0],17,35,false))
 for _,f:=range positions{
  d,_:=ckDecode(f);want:=ckCompareOracle(t,d,f.Turn)
  for from:=0;from<64;from++{for to:=0;to<64;to++{
   raw:=json.RawMessage(fmt.Sprintf(`{"type":"move","from":%d,"to":%d}`,from,to))
   next,e:=(checkersRules{}).Step(f,f.Turn,raw,NewRuleBudget(100000))
   if (e==nil)!=want[[2]int{from,to}]{t.Fatal("step differs from independent oracle",from,to,e)}
   if e==nil&&(checkersRules{}).Validate(next)!=nil{t.Fatal("invalid successor")}
  }}
 }
}
func TestCheckersAdversarialRandomGames(t *testing.T){
 a,e:=NewCheckersRulesAdapter();if e!=nil{t.Fatal(e)}
 rng:=rand.New(rand.NewSource(42023));total:=0
 for game:=0;game<48;game++{
  var seed [32]byte;rng.Read(seed[:])
  raw,e:=a.initial(seed,2);if e!=nil{t.Fatal(e)}
  trace:=[]RuleTrace{}
  for i:=0;i<8192;i++{
   f,e:=a.decode(raw);if e!=nil{t.Fatal(e)};if f.Terminal{break}
   d,_:=ckDecode(f);want:=ckCompareOracle(t,d,f.Turn)
   moves:=ckBoardMoves(d,f.Turn);if len(want)==0{t.Fatal("active immobile")}
   m:=moves[rng.Intn(len(moves))];from,to:=*m.From,*m.To
   action,_:=json.Marshal(m)
   next,_,_,_,e:=a.Apply(raw,f.Turn,action);if e!=nil{t.Fatal(e)}
   if _,_,_,_,e=a.Apply(next,f.Turn,action);e==nil{t.Fatal("duplicate immediate submission accepted")}
   nf,e:=a.decode(next);if e!=nil{t.Fatal(e)};nd,_:=ckDecode(nf)
   expected:=d.Board;piece:=expected[from];expected[from]=""
   dr:=to/8-from/8;capture:=dr==2||dr==-2
   if capture{expected[(from+to)/2]=""}
   crown:=piece=="b"&&to/8==7||piece=="r"&&to/8==0
   if crown{if piece=="b"{piece="B"}else{piece="R"}}
   expected[to]=piece
   if nd.Board!=expected||nd.Revision!=d.Revision+1{t.Fatal("material or revision mutation")}
   if !nf.Terminal{
    continues:=capture&&!crown&&len(ckOracle(expected,f.Turn,to))>0
    if continues{if nf.Turn!=f.Turn||nd.Continuation!=to||nf.Round!=f.Round{t.Fatal("continuation transition")}}else if nf.Turn!=1-f.Turn||nd.Continuation!=-1||nf.Round!=f.Round+1{t.Fatal("turn transition")}
   }
   trace=append(trace,RuleTrace{Sequence:int64(i+2),Seat:f.Turn,Action:action,BeforeHash:RuleHash(raw),AfterHash:RuleHash(next)})
   raw=next;total++
  }
  f,e:=a.decode(raw);if e!=nil||!f.Terminal{t.Fatal("game did not terminate",game,e)}
  replay,e:=a.Replay(seed,2,trace);if e!=nil||!bytes.Equal(raw,replay){t.Fatal("replay divergence",game,e)}
  if _,_,_,_,e=a.Apply(raw,0,json.RawMessage(`{"type":"resign"}`));e==nil{t.Fatal("terminal action")}
  if len(trace)>1{
   bad:=append([]RuleTrace(nil),trace...);bad[1]=bad[0]
   if _,e=a.Replay(seed,2,bad);e==nil{t.Fatal("duplicate journal accepted")}
   bad=append([]RuleTrace(nil),trace...);bad[0].Seat=1-bad[0].Seat
   if _,e=a.Replay(seed,2,bad);e==nil{t.Fatal("forged actor accepted")}
   bad=append([]RuleTrace(nil),trace...);bad[0].BeforeHash=bad[0].AfterHash
   if _,e=a.Replay(seed,2,bad);e==nil{t.Fatal("forged predecessor accepted")}
  }
 }
 t.Logf("48 complete seeded randomized games; %d accepted actions",total)
}
func TestCheckersAdversarialMalformedState(t *testing.T){
 a,e:=NewCheckersRulesAdapter();if e!=nil{t.Fatal(e)}
 raw,e:=a.initial([32]byte{},2);if e!=nil{t.Fatal(e)}
 f,e:=a.decode(raw);if e!=nil{t.Fatal(e)}
 for _,mutate:=range []func(*checkersData){
  func(d *checkersData){d.Board[0]="B"},
  func(d *checkersData){d.Board[1]="r"},
  func(d *checkersData){d.Board[24]="b"},
  func(d *checkersData){d.Board[1]="alien"},
  func(d *checkersData){d.Continuation=63},
  func(d *checkersData){d.Revision=-1},
  func(d *checkersData){d.History=nil},
  func(d *checkersData){d.Quiet=80},
  func(d *checkersData){d.DrawOffer=0},
 }{
  d,_:=ckDecode(f);mutate(&d);bad,_:=ckEncode(f,d)
  if (checkersRules{}).Validate(bad)==nil{t.Fatal("invalid state accepted",string(bad.Data))}
 }
 for _,action:=range []string{
  "null","[]","{}",`{"type":"move","from":17,"to":24,"promote":true}`,
  `{"type":"move","from":17.1,"to":24}`,`{"type":"move","from":17,"to":24,"to":26}`,
  `{"type":"move","from":17,"to":24,"winner":0}`,`{"type":"resign","from":null}`,
  `{"type":"move","from":17,"to":24} {}`,`{"type":"promote","from":17,"to":24}`,
 }{if _,_,_,_,e=a.Apply(raw,0,json.RawMessage(action));e==nil{t.Fatal("malformed action accepted",action)}}
}

func FuzzCheckersStateBoundary(f *testing.F){
 a,e:=NewCheckersRulesAdapter();if e!=nil{f.Fatal(e)}
 initial,e:=a.initial([32]byte{},2);if e!=nil{f.Fatal(e)}
 f.Add([]byte(initial));f.Add([]byte("{}"));f.Add([]byte("null"))
 f.Fuzz(func(t *testing.T,raw []byte){
  frame,e:=a.decode(raw);if e!=nil{return}
  encoded,e:=a.encode(frame);if e!=nil{t.Fatal("accepted state cannot serialize",e)}
  again,e:=a.decode(encoded);if e!=nil{t.Fatal(e)}
  d,_:=ckDecode(frame);d2,_:=ckDecode(again)
  if d.Board!=d2.Board||d.Revision!=d2.Revision||frame.Turn!=again.Turn{t.Fatal("serialization drift")}
  if !frame.Terminal{ckCompareOracle(t,d,frame.Turn)}
 })
}
