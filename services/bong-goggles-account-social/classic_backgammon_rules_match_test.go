package social
import("testing";"encoding/json";"encoding/hex";"bytes")
func TestBackgammonMatchScoring(t *testing.T){
 for w:=0;w<2;w++{
  for _,tc:=range []struct{kind string;off,bar,point,base int}{{"normal",1,0,23,1},{"gammon",0,0,23,2},{"backgammon",0,0,0,3},{"backgammon",0,1,23,3}}{
   p:=bgFixture(w,map[int]int{},map[int]int{tc.point:15-tc.off-tc.bar},0);p.Bar[1-w]=tc.bar;p.Off[1-w]=tc.off
   r,e:=BackgammonScoreGame(p,4);if e!=nil||r.Kind!=tc.kind||r.Points!=4*tc.base||r.Winner!=w{t.Fatal(r,e)}
  }
 }
 if _,e:=BackgammonScoreGame(InitialBackgammonPosition(),1);e==nil{t.Fatal("unfinished score")}
}
func TestBackgammonMatchVariantsAndTransition(t *testing.T){
 a,e:=NewBackgammonRulesAdapter();if e!=nil{t.Fatal(e)}
 var seed [32]byte
 for _,v:=range []string{"single","match-1","match-3","match-5","match-7","match-9","match-11","match-15"}{
  raw,e:=a.initialConfigured(seed,2,v);if e!=nil{t.Fatal(v,e)}
  f,e:=a.decode(raw);if e!=nil{t.Fatal(e)}
  d,e:=bgDiceDecode(f);if e!=nil{t.Fatal(e)}
  d.Position=bgFixture(0,map[int]int{0:1},map[int]int{23:14},0);d.Origin=d.Position;d.Dice=[2]int{1,6};f.Turn=0
  f.Seed=hex.EncodeToString(seed[:]);f,e=bgDiceEncode(f,d);if e!=nil{t.Fatal(e)}
  raw,e=a.encode(f);if e!=nil{t.Fatal(e)}
  legal,e:=a.LegalActions(raw,0);if e!=nil||len(legal)!=1{t.Fatal(legal,e)}
  next,_,terminal,_,e:=a.Apply(raw,0,legal[0]);if e!=nil{t.Fatal(e)}
  nf,e:=a.decode(next);if e!=nil||nf.Scores[0]!=1||terminal!=(v=="single"||v=="match-1"){t.Fatal(nf,e)}
  if !terminal{
   nd,_:=bgDiceDecode(nf);if nd.Game!=1||len(nd.Results)!=1{t.Fatal(nd)}
   action:=json.RawMessage(`{"type":"next-game"}`)
   fresh,_,_,_,e:=a.Apply(next,0,action);if e!=nil{t.Fatal(e)}
   retry,_,_,_,e:=a.Apply(next,0,action);if e!=nil||!bytes.Equal(fresh,retry){t.Fatal("non-deterministic opening")}
   ff,e:=a.decode(fresh);if e!=nil{t.Fatal(e)};dd,_:=bgDiceDecode(ff)
   if dd.Game!=2||dd.Position!=InitialBackgammonPosition()||dd.Counter<=nd.Counter||ff.Scores[0]!=1||dd.Dice[0]==dd.Dice[1]{t.Fatal(dd)}
   if _,_,_,_,e=a.Apply(fresh,ff.Turn,action);e==nil{t.Fatal("duplicate next game")}
  }
 }
 if _,e=a.initialConfigured(seed,2,"match-2");e==nil{t.Fatal("unsupported match")}
}
