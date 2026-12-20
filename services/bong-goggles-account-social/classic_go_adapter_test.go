package social
import("testing";"encoding/json";"bytes";"os";"reflect")
func TestGO3Adapter(t *testing.T){a,e:=NewGoRulesAdapter();if e!=nil{t.Fatal(e)};_,h:=a.Identity();if h!=GoRulesHash(){t.Fatal("hash mismatch")};var seed [32]byte;raw,e:=a.initial(seed,2);if e!=nil{t.Fatal(e)};legal,e:=a.LegalActions(raw,0);if e!=nil||len(legal)!=363{t.Fatalf("legal %d %v",len(legal),e)};if _,_,_,_,e=a.Apply(raw,1,json.RawMessage(`{"type":"place","point":0}`));e==nil{t.Fatal("wrong turn")};trace:=[]RuleTrace{};for i,m:=range []string{`{"type":"place","point":1}`,`{"type":"place","point":0}`,`{"type":"place","point":19}`,`{"type":"pass"}`,`{"type":"pass"}`,`{"type":"accept"}`,`{"type":"accept"}`}{actor:=i%2;next,_,_,_,err:=a.Apply(raw,actor,json.RawMessage(m));if err!=nil{t.Fatalf("step %d: %v",i,err)};trace=append(trace,RuleTrace{Sequence:int64(i+2),Seat:actor,Action:json.RawMessage(m),BeforeHash:RuleHash(raw),AfterHash:RuleHash(next)});raw=next};replayed,e:=a.Replay(seed,2,trace);if e!=nil||!bytes.Equal(raw,replayed){t.Fatal("cold replay",e)};trace[0].AfterHash="forged";if _,e=a.Replay(seed,2,trace);e==nil{t.Fatal("forged journal accepted")};f,e:=a.decode(raw);if e!=nil||!f.Terminal{t.Fatal("terminal",e)};f.Scores[0]++;b,_:=json.Marshal(f);if a.ValidateSaved(b)==nil{t.Fatal("forged score accepted")}}
func TestGO3PackedCapacity(t *testing.T){h:=make([]GoAction,4096);for i:=range h{p:=i%361;h[i]=GoAction{Type:"place",Actor:1+i%2,Point:&p}};j,e:=goPack(h);if e!=nil||len(j)>10924{t.Fatal("packed capacity",e)};r,e:=goUnpack(j);if e!=nil||len(r)!=len(h){t.Fatal("unpack",e)};if _,e=goPack(append(h,h[0]));e==nil{t.Fatal("unbounded history")}}

func TestGO3HandicapAdapter(t *testing.T){a,e:=NewGoRulesAdapter();if e!=nil{t.Fatal(e)};for n:=2;n<=9;n++{v:="handicap-"+string(rune('0'+n));raw,e:=a.initialConfigured([32]byte{},2,v);if e!=nil{t.Fatal(n,e)};f,e:=a.decode(raw);if e!=nil||f.Turn!=1{t.Fatal(n,e)};s,e:=goAdapterDecode(f);if e!=nil{t.Fatal(e)};count:=0;for _,c:=range s.Board{if c==1{count++}};if count!=n||s.Komi!=1{t.Fatal(n,count,s.Komi)};if _,_,_,_,e=a.Apply(raw,0,json.RawMessage(`{"type":"place","point":0}`));e==nil{t.Fatal("black starts handicap")}}}

func TestGO3ScoringLegalProjection(t *testing.T){
 a,e:=NewGoRulesAdapter();if e!=nil{t.Fatal(e)}
 raw,e:=a.initial([32]byte{},2);if e!=nil{t.Fatal(e)}
 points:=[]int{1,360,3,359,19,358,20,357,21,356,22}
 for i,p:=range points{m,_:=json.Marshal(goSubmitted{Type:"place",Point:&p});raw,_,_,_,e=a.Apply(raw,i%2,m);if e!=nil{t.Fatal(i,e)}}
 for _,seat:=range []int{1,0}{raw,_,_,_,e=a.Apply(raw,seat,json.RawMessage(`{"type":"pass"}`));if e!=nil{t.Fatal(e)}}
 for seat:=0;seat<2;seat++{
  legal,e:=a.LegalActions(raw,seat);if e!=nil{t.Fatal(e)}
  if len(legal)==0{t.Fatal("empty scoring projection")}
  sawUnproved:=false
  for _,move:=range legal{var m goSubmitted;if e=json.Unmarshal(move,&m);e!=nil{t.Fatal(e)};if m.Type=="dead"&&m.Point!=nil{if *m.Point==1{t.Fatal("proved living group exposed as dead-mark action")};sawUnproved=true};if _,_,_,_,e=a.Apply(raw,seat,move);e!=nil{t.Fatal("advertised action rejected",string(move),e)}}
  if !sawUnproved{t.Fatal("unproved group cannot be marked")}
 }
}

func TestGO3AuthoritativeScoreAcceptance(t *testing.T){
 var corpus struct{Cases []struct{Name string;Handicap,Komi,Clock int;Actions []GoAction}}
 data,e:=os.ReadFile("../../docs/games/classics/GO-3-fixtures.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(data,&corpus);e!=nil{t.Fatal(e)}
 for _,f:=range corpus.Cases{if f.Name!="Article 7 proved death and authoritative score acceptance"{continue}
  a,e:=NewGoRulesAdapter();if e!=nil{t.Fatal(e)};raw,e:=a.initial([32]byte{},2);if e!=nil{t.Fatal(e)}
  for _,move:=range f.Actions[:len(f.Actions)-3]{m,_:=json.Marshal(goSubmitted{Type:move.Type,Point:move.Point});raw,_,_,_,e=a.Apply(raw,move.Actor-1,m);if e!=nil{t.Fatal(move,e)}}
  frame,e:=a.decode(raw);if e!=nil{t.Fatal(e)};s,e:=goAdapterDecode(frame);if e!=nil{t.Fatal(e)}
  want:=[]goArticle7Review{{0,"alive",false},{58,"dead",true}};if got:=goArticle7ScoringReview(s);!reflect.DeepEqual(got,want){t.Fatal("review",got)}
  for seat:=0;seat<2;seat++{
   legal,e:=a.LegalActions(raw,seat);if e!=nil{t.Fatal(e)};dead,confirm,resume:=false,false,false
   for _,m:=range legal{var move goSubmitted;if e=json.Unmarshal(m,&move);e!=nil{t.Fatal(e)};if move.Type=="accept"||move.Type=="seki"&&move.Point!=nil&&*move.Point==58||move.Type=="dead"&&move.Point!=nil&&*move.Point==0{t.Fatal("contradictory projection",string(m))};if move.Type=="dead"&&move.Point!=nil&&*move.Point==58{dead=true};if move.Type=="confirm-start"{confirm=true};if move.Type=="resume"{resume=true}}
   if !dead||!confirm||!resume{t.Fatal("correction and dispute paths missing")}
   if _,_,_,_,e=a.Apply(raw,seat,json.RawMessage("{\"type\":\"accept\"}"));e==nil{t.Fatal("accepted contradiction")}
  }
  mark:=f.Actions[len(f.Actions)-3];m,_:=json.Marshal(goSubmitted{Type:mark.Type,Point:mark.Point});raw,_,_,_,e=a.Apply(raw,0,m);if e!=nil{t.Fatal(e)}
  for seat:=0;seat<2;seat++{
   legal,e:=a.LegalActions(raw,seat);if e!=nil{t.Fatal(e)};accept:=false;for _,m:=range legal{var move goSubmitted;if e=json.Unmarshal(m,&move);e!=nil{t.Fatal(e)};if move.Type=="accept"{accept=true}};if !accept{t.Fatal("correct score not acceptable")}
  }
  frame,e=a.decode(raw);if e!=nil{t.Fatal(e)};s,e=goAdapterDecode(frame);if e!=nil{t.Fatal(e)}
  if got:=classifyGoTerritory(s);!reflect.DeepEqual(got.Removed,[]int{58})||!reflect.DeepEqual(got.Scores,[]int{682,13}){t.Fatal("Article 8/10",got)}
  first,_,_,_,e:=a.Apply(raw,0,json.RawMessage("{\"type\":\"accept\"}"));if e!=nil{t.Fatal(e)}
  unmarked,_,_,_,e:=a.Apply(first,1,m);if e!=nil{t.Fatal(e)};frame,e=a.decode(unmarked);if e!=nil{t.Fatal(e)};s,e=goAdapterDecode(frame);if e!=nil||!reflect.DeepEqual(s.Accepted,[]bool{false,false}){t.Fatal("approval invalidation",e)}
  if _,_,_,_,e=a.Apply(unmarked,1,json.RawMessage("{\"type\":\"accept\"}"));e==nil{t.Fatal("unmarked death accepted")}
  raw,_,_,_,e=a.Apply(first,1,json.RawMessage("{\"type\":\"accept\"}"));if e!=nil{t.Fatal(e)}
  frame,e=a.decode(raw);if e!=nil{t.Fatal(e)};s,e=goAdapterDecode(frame);if e!=nil||s.Phase!="finished"||!reflect.DeepEqual(s.Scores,[]int{682,13})||s.Board[58]!=2||!reflect.DeepEqual(s.Captures,[]int{0,0}){t.Fatal("final score",e,s.Scores)}
  return
 };t.Fatal("missing authoritative scoring fixture")
}
