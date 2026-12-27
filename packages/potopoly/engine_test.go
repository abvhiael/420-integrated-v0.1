package potopoly

import (
 "bufio"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "os"
 "testing"
)

func digestState(t *testing.T,s State)string{t.Helper();b,e:=json.Marshal(s);if e!=nil{t.Fatal(e)};var obj any;if e=json.Unmarshal(b,&obj);e!=nil{t.Fatal(e)};b,e=json.Marshal(obj);if e!=nil{t.Fatal(e)};h:=sha256.Sum256(b);return hex.EncodeToString(h[:])}
func TestDefinitions(t *testing.T){
 r:=Rules();if len(r.Board)!=40||r.Start!=r.Harvest||r.Board[r.Chill].Kind!="chill"||r.Board[r.Harvest].Kind!="harvest"||r.Board[r.Lockup].Kind!="lockup"{t.Fatal("board corners")}
 kinds:=map[string]int{};seen:=map[int]bool{};for i,b:=range r.Board{if b.Index!=i{t.Fatal("position")};kinds[b.Kind]++;if b.ID>0{if seen[b.ID]{t.Fatal("duplicate deed")};seen[b.ID]=true}}
 if len(seen)!=29||kinds["property"]!=23||kinds["network"]!=4||kinds["utility"]!=2{t.Fatal("board inventory")}
 for i:=2;i<=6;i++{s,e:=New(i);if e!=nil||Validate(s)!=nil{t.Fatal("new state",i,e)};for _,p:=range s.Players{if p.Position!=r.Harvest||p.Cash!=r.StartingCash{t.Fatal("Harvest Day setup",p)}}}
 if _,e:=New(7);e==nil{t.Fatal("accepted invalid seat count")}
}
type traceRow struct {
 Scenario string `json:"scenario"`
 Count int `json:"count"`
 Seed uint32 `json:"seed"`
 MatchID string `json:"matchId"`
 Initial *State `json:"initial"`
 Digest string `json:"digest"`
 Command *Command `json:"command"`
 Error string `json:"error"`
}
func TestJSGoParity(t *testing.T){
 path:=os.Getenv("PT05_TRACE");if path==""{t.Fatal("PT05_TRACE must point to actual JS transition trace")}
 f,e:=os.Open(path);if e!=nil{t.Fatal(e)};defer f.Close();sc:=bufio.NewScanner(f);sc.Buffer(make([]byte,65536),1024*1024)
 var s State;name:="";accepted,rejected,scenarios,completed:=0,0,0,0;cardCoverage:=map[int]bool{};entries,contributions,collections,writeOffs:=0,0,0,0
 for sc.Scan(){var r traceRow;if e:=json.Unmarshal(sc.Bytes(),&r);e!=nil{t.Fatal(e)}
  if r.Scenario!=""{name=r.Scenario;scenarios++;s,e=NewMatch(r.Count,r.Seed,r.MatchID);if e!=nil{t.Fatal(e)};if r.Initial!=nil{s=*r.Initial};if e=Validate(s);e!=nil{t.Fatalf("%s invalid initial: %v",name,e)};if digestState(t,s)!=r.Digest{t.Fatalf("%s initial digest",name)};continue}
  if r.Command==nil||name==""{t.Fatal("malformed trace")};before:=digestState(t,s);n,e:=Apply(s,*r.Command);if digestState(t,s)!=before{t.Fatal("Go input mutation")}
  if r.Error!=""{rejected++;if e==nil||e.Error()!=r.Error||digestState(t,n)!=before{t.Fatalf("%s seq %d expected rejection %s got %v",name,s.Seq,r.Error,e)}}else{accepted++;if e!=nil{t.Fatalf("%s seq %d %s rejected: %v",name,s.Seq,r.Command.Kind,e)};if err:=Validate(n);err!=nil{t.Fatalf("%s seq %d invalid result: %v",name,n.Seq,err)};if len(n.Ledger)<len(s.Ledger){t.Fatal("ledger truncated")};for i,old:=range s.Ledger{if n.Ledger[i]!=old{t.Fatal("ledger modified")}};for _,entry:=range n.Ledger[len(s.Ledger):]{entries++;if entry.Reason=="chill"{collections++}else{contributions++};if entry.WriteOff>0{writeOffs++}};if n.Phase=="complete"&&s.Phase!="complete"&&len(name)>=6&&name[:6]=="match-"{completed++};s=n}
  if r.Error==""&&r.Command.Kind=="draw-card"&&len(name)>5&&name[:5]=="card-"{cardCoverage[n.LastCard]=true};raw,e:=json.Marshal(n);if e!=nil{t.Fatal(e)};restored,e:=Restore(raw);if e!=nil||digestState(t,restored)!=digestState(t,n){t.Fatalf("%s recovery mismatch %v",name,e)}
  if got:=digestState(t,n);got!=r.Digest{t.Fatalf("%s seq %d %s mismatch: got %s expected %s",name,n.Seq,r.Command.Kind,got,r.Digest)}
 }
 if e:=sc.Err();e!=nil{t.Fatal(e)};if accepted<100||rejected<10||scenarios<20||completed!=3||len(cardCoverage)!=64||contributions<20||collections<3||writeOffs<2{t.Fatalf("insufficient parity %d %d %d %d",accepted,rejected,scenarios,completed)}
 summary:=map[string]any{"status":"PASS","accepted":accepted,"rejected":rejected,"scenarios":scenarios,"completedMatches":completed,"cards":len(cardCoverage),"ledgerEntries":entries,"contributions":contributions,"collections":collections,"writeOffs":writeOffs};t.Logf("%+v",summary)
 p:=os.Getenv("PT05_GO_SUMMARY");if p!=""{b,_:=json.MarshalIndent(summary,"","  ");if e:=os.WriteFile(p,append(b,'\n'),0644);e!=nil{t.Fatal(e)}}
}

func TestCardRecoveryRejectsCorruptInventory(t *testing.T){
 s,e:=NewSeeded(2,123);if e!=nil{t.Fatal(e)}
 s.Decks[0][0]=s.Decks[0][1];raw,_:=json.Marshal(s);if _,e:=Restore(raw);e==nil{t.Fatal("accepted duplicated/missing card")}
 s,e=New(2);if e!=nil{t.Fatal(e)};s.Version=2;raw,_=json.Marshal(s);if _,e:=Restore(raw);e==nil{t.Fatal("accepted old snapshot")}
 s,e=New(2);if e!=nil{t.Fatal(e)};s.ReleaseOwners[0]=0;raw,_=json.Marshal(s);if _,e:=Restore(raw);e==nil{t.Fatal("accepted duplicate held card")}
 if _,e:=NewSeeded(2,0);e==nil{t.Fatal("accepted zero seed")}
}
