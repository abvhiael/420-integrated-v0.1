package social
import("testing";"encoding/json";"os";"reflect";"crypto/sha256";"encoding/hex")
func TestGO3Parity(t *testing.T){var f struct{Cases []struct{Name string;Handicap,Komi,Clock int;Actions []GoAction;Captures []int;Scores []int;Phase string;Winner *int}};b,e:=os.ReadFile("../../docs/games/classics/GO-3-fixtures.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&f);e!=nil{t.Fatal(e)};states:=[]json.RawMessage{};for _,c:=range f.Cases{s,e:=ReplayGo(c.Handicap,c.Komi,c.Clock,c.Actions);if e!=nil||!reflect.DeepEqual(s.Captures,c.Captures)||s.Phase!=c.Phase||(c.Scores!=nil&&!reflect.DeepEqual(s.Scores,c.Scores))||(c.Winner!=nil&&s.Winner!=*c.Winner){t.Fatalf("%s: %v %+v",c.Name,e,s)};raw,e:=CanonicalGo(s);if e!=nil{t.Fatal(e)};states=append(states,raw)};out,e:=json.Marshal(map[string]any{"hash":GoRulesHash(),"states":states});if e!=nil{t.Fatal(e)};if path:=os.Getenv("GO3_PARITY_OUT");path!=""{if e=os.WriteFile(path,append(out,'\n'),0600);e!=nil{t.Fatal(e)}}}

func TestGO3ConfirmationKoPass(t *testing.T){p:=func(x int)*int{return &x};a:=[]GoAction{{Type:"place",Actor:1,Point:p(19)},{Type:"place",Actor:2,Point:p(0)},{Type:"place",Actor:1,Point:p(100)},{Type:"place",Actor:2,Point:p(2)},{Type:"place",Actor:1,Point:p(101)},{Type:"place",Actor:2,Point:p(20)},{Type:"pass",Actor:1},{Type:"pass",Actor:2},{Type:"confirm-start",Actor:2},{Type:"confirm-place",Actor:1,Point:p(1)}};s,e:=ReplayGo(0,13,0,a);if e!=nil{t.Fatal(e)};if _,e=ApplyGo(s,GoAction{Type:"confirm-place",Actor:2,Point:p(0)});e==nil{t.Fatal("immediate recapture")};s,e=ApplyGo(s,GoAction{Type:"confirm-pass",Actor:2});if e!=nil{t.Fatal(e)};s,e=ApplyGo(s,GoAction{Type:"confirm-pass",Actor:1});if e!=nil{t.Fatal(e)};if _,e=ApplyGo(s,GoAction{Type:"confirm-place",Actor:2,Point:p(0)});e==nil{t.Fatal("ordinary pass cleared ko")};s,e=ApplyGo(s,GoAction{Type:"confirm-ko-pass",Actor:2,Point:p(0)});if e!=nil{t.Fatal(e)};s,e=ApplyGo(s,GoAction{Type:"confirm-pass",Actor:1});if e!=nil{t.Fatal(e)};s,e=ApplyGo(s,GoAction{Type:"confirm-place",Actor:2,Point:p(0)});if e!=nil||s.Board[0]!=2||s.Board[1]!=0||s.Captures[0]!=0||s.Captures[1]!=0{t.Fatal("confirmation changed actual board",e)}}

func TestGO3MaximumLegalHistory(t *testing.T){
 h:=[]GoAction{{Type:"pass",Actor:1},{Type:"pass",Actor:2},{Type:"confirm-start",Actor:1}}
 for len(h)<goAdapterLimit{actor:=2;if (len(h)-3)%2==1{actor=1};h=append(h,GoAction{Type:"confirm-pass",Actor:actor})}
 s,e:=ReplayGo(0,13,0,h);if e!=nil||len(s.History)!=goAdapterLimit||s.Phase!="finished"||s.Reason!="journal-capacity"||s.Winner!=0{t.Fatal("legal history",e)}
 a,e:=NewGoRulesAdapter();if e!=nil{t.Fatal(e)}
 raw,e:=a.initial([32]byte{},2);if e!=nil{t.Fatal(e)};frame,e:=a.decode(raw);if e!=nil{t.Fatal(e)}
 frame,e=goAdapterFrame(frame,s);if e!=nil{t.Fatal(e)};raw,e=a.encode(frame);if e!=nil{t.Fatal(e)}
 decoded,e:=goAdapterDecode(frame);if e!=nil||!reflect.DeepEqual(s,decoded){t.Fatal("packed legal replay",e)}
 if _,e=ApplyGo(s,GoAction{Type:"confirm-end",Actor:1});e==nil{t.Fatal("history overflow accepted")}
 prior,e:=ReplayGo(0,13,0,h[:len(h)-1]);if e!=nil||prior.Phase!="confirmation"{t.Fatal("prior",e)}
 resigned,e:=ApplyGo(prior,GoAction{Type:"resign",Actor:1});if e!=nil||resigned.Reason!="resign"||resigned.Winner!=2{t.Fatal("terminal priority",e)}
 if !frame.Terminal||frame.Winner!=nil||frame.Turn!=-1{t.Fatal("capacity must terminate without a winner")}
}

func TestGO3Article8Classification(t *testing.T){
 s,e:=NewGoState(0,13,0);if e!=nil{t.Fatal(e)}
 s.Board[1]=1;s.Board[19]=1;s.Board[20]=1;s.Board[359]=2;s.Board[360]=2
 c:=classifyGoTerritory(s);if c.Cells[0]!=8||c.Cells[1]!=3||c.Cells[180]!=7||!reflect.DeepEqual(c.Scores,[]int{0,13}){t.Fatal("dame and seki eye",c)}
 s.Board[2]=2;s.Dead=[]int{2};c=classifyGoTerritory(s);if len(c.Removed)!=0||c.Cells[2]!=11||!reflect.DeepEqual(c.Scores,[]int{0,13}){t.Fatal("nonremovable dead stone",c)}
 s.Board[359]=0;s.Board[360]=0;c=classifyGoTerritory(s);if !reflect.DeepEqual(c.Removed,[]int{2})||c.Cells[2]!=5||!reflect.DeepEqual(c.Scores,[]int{718,13}){t.Fatal("territorial dead prisoner",c)}
}

func TestGO3UnconditionalLife(t *testing.T){
 p:=func(x int)*int{return &x}
 points:=[]int{1,360,3,359,19,358,20,357,21,356,22}
 actions:=[]GoAction{};for i,n:=range points{actions=append(actions,GoAction{Type:"place",Actor:i%2+1,Point:p(n)})}
 actions=append(actions,GoAction{Type:"pass",Actor:2},GoAction{Type:"pass",Actor:1})
 s,e:=ReplayGo(0,13,0,actions);if e!=nil{t.Fatal(e)}
 live:=goUnconditionalAlive(s.Board);for _,n:=range []int{1,3,19,20,21,22}{if !live[n]{t.Fatal("two vital eyes",n)}}
 if live[360]{t.Fatal("unproven white group")}
 if _,e=ApplyGo(s,GoAction{Type:"dead",Actor:2,Point:p(1)});e==nil{t.Fatal("proved living group marked dead")}
 falseEye:=append([]int{},s.Board...);falseEye[21]=0
 if goUnconditionalAlive(falseEye)[1]{t.Fatal("one broken eye incorrectly proves life")}
}

func TestGO3OfficialArticle12(t *testing.T){var fixture struct{Cases []struct{Name string;Handicap,Komi,Clock int;Actions []GoAction;Source *struct{SetupActions int}}};raw,e:=os.ReadFile("../../docs/games/classics/GO-3-fixtures.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&fixture);e!=nil{t.Fatal(e)};n:=0;for _,f:=range fixture.Cases{if len(f.Name)<19||f.Name[:19]!="official Article 12"{continue};n++;if f.Source==nil{t.Fatal(f.Name)};start,e:=ReplayGo(f.Handicap,f.Komi,f.Clock,f.Actions[:f.Source.SetupActions]);if e!=nil{t.Fatal(e)};cycle,e:=ReplayGo(f.Handicap,f.Komi,f.Clock,f.Actions[:len(f.Actions)-2]);if e!=nil||cycle.Phase!="cycle"||!cycle.Cycle||!reflect.DeepEqual(start.Board,cycle.Board){t.Fatal(f.Name,e)};one,e:=ApplyGo(cycle,GoAction{Type:"noresult",Actor:1});if e!=nil||one.Phase!="cycle"{t.Fatal(f.Name,e)};end,e:=ApplyGo(one,GoAction{Type:"noresult",Actor:2});if e!=nil||end.Reason!="no-result"{t.Fatal(f.Name,e)};resume,e:=ApplyGo(one,GoAction{Type:"resume",Actor:2});if e!=nil||resume.Phase!="active"||resume.Cycle||!reflect.DeepEqual(resume.Accepted,[]bool{false,false})||!reflect.DeepEqual(resume.Board,cycle.Board){t.Fatal(f.Name,e)};p:=360;if _,e=ApplyGo(cycle,GoAction{Type:"place",Actor:cycle.Turn,Point:&p});e==nil{t.Fatal("cycle accepted ordinary placement")}};if n!=3{t.Fatal("missing official cases",n)}}

func TestGO3OfficialArticle7(t *testing.T){
 var corpus struct{Positions []struct{ID string;Rows []string;Context []int;Targets []struct{P int;Status string}}}
 raw,e:=os.ReadFile("../../docs/games/classics/GO-3-official-reference.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&corpus);e!=nil{t.Fatal(e)};if len(corpus.Positions)!=28{t.Fatal("missing reference panels")}
 type result struct{ID string `json:"id"`;P int `json:"p"`;Expected string `json:"expected"`;Actual string `json:"actual"`}
 results:=[]result{};conflicts,proven,unknown:=0,0,0
 for _,f:=range corpus.Positions{
  board:=make([]int,361);for y,row:=range f.Rows{for x,v:=range row{if v=='B'{board[y*19+x]=1}else if v=='W'{board[y*19+x]=2}else if v!='.'{t.Fatal(f.ID,"invalid diagram")}}}
  fixed:=make([]bool,361);for _,p:=range f.Context{if board[p]==0{t.Fatal(f.ID,"missing context",p)};g,_:=goGroup(board,p);for _,q:=range g{fixed[q]=true}}
  for _,target:=range f.Targets{if board[target.P]==0||fixed[target.P]{t.Fatal(f.ID,"invalid target",target.P)};actual:=goArticle7Proof(board,target.P,fixed);results=append(results,result{f.ID,target.P,target.Status,actual});if actual==target.Status{proven++}else if actual=="unknown"{unknown++}else{conflicts++}}
 }
 if path:=os.Getenv("GO3_REFERENCE_OUT");path!=""{b,e:=json.Marshal(results);if e!=nil{t.Fatal(e)};if e=os.WriteFile(path,append(b,'\n'),0600);e!=nil{t.Fatal(e)}}
 t.Logf("Article 7 reference coverage %d proven %d unknown %d conflicts %d",len(results),proven,unknown,conflicts)
 if conflicts!=0{t.Fatal("a proof contradicts the official reference")}
 // Owner-authorized GO-3 exception: only the exact archived unknowns
 // may remain unknown; all known proofs and all reference identities stay gated.
 baselineRaw,e:=os.ReadFile("../../docs/games/classics/GO-3-evidence/local-82fdccf/reference-verdicts.json");if e!=nil{t.Fatal(e)}
 digest:=sha256.Sum256(baselineRaw);if hex.EncodeToString(digest[:])!="d6d3a42b54142ff97511dbd0b1920529e319ef455d2c435677b6a41b39ffd076"{t.Fatal("authorized baseline integrity")}
 var baseline []result;if e=json.Unmarshal(baselineRaw,&baseline);e!=nil{t.Fatal(e)}
 if len(results)!=112||len(baseline)!=112{t.Fatal("reference count")}
 strict:=os.Getenv("GO3_STRICT_REFERENCE")=="1";priorProven,priorUnknown:=0,0;seen:=map[[2]interface{}]bool{}
 for i,a:=range results{b:=baseline[i];key:=[2]interface{}{b.ID,b.P};if seen[key]{t.Fatal("duplicate reference identity",key)};seen[key]=true
  if a.ID!=b.ID||a.P!=b.P||a.Expected!=b.Expected||(b.Expected!="alive"&&b.Expected!="dead"){t.Fatal("reference identity changed",a,b)}
  if b.Actual==b.Expected{priorProven++}else if b.Actual=="unknown"{priorUnknown++}else{t.Fatal("invalid baseline",b)}
  if a.Actual!=a.Expected&&(strict||a.Actual!="unknown"||b.Actual!="unknown"){t.Fatal("contradiction, unapproved unknown or lost proof",a)}
 };if priorProven!=60||priorUnknown!=52{t.Fatal("authorized baseline count")}
 if unknown!=0{t.Logf("Exhaustive gate FAIL (nonblocking authorized exception): %d unknown",unknown)}else{t.Log("Exhaustive gate PASS")}
}
func TestGO3Article7Proof(t *testing.T){
 b:=make([]int,361);b[0]=1;b[19]=2;b[20]=2;b[2]=2;fixed:=make([]bool,361);for _,p:=range []int{19,20,2}{fixed[p]=true}
 if s:=goArticle7Proof(b,0,fixed);s!="dead"{t.Fatal("permanent capture",s)}
 if s:=goArticle7Status(b,0);s!="unknown"{t.Fatal("unbounded region",s)}
}

func TestGO3Article7RecursiveReplacement(t *testing.T){
 var corpus struct{Positions []struct{ID string;Rows []string;Context []int}}
 raw,e:=os.ReadFile("../../docs/games/classics/GO-3-official-reference.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&corpus);e!=nil{t.Fatal(e)}
 for _,f:=range corpus.Positions{if f.ID!="1"{continue};board:=make([]int,361);for y,row:=range f.Rows{for x,v:=range row{if v=='B'{board[y*19+x]=1}else if v=='W'{board[y*19+x]=2}}}
 fixed:=make([]bool,361);for _,p:=range f.Context{g,_:=goGroup(board,p);for _,q:=range g{fixed[q]=true}}
 for _,p:=range []int{1,19}{if result:=goArticle7Proof(board,p,fixed);result!="alive"{t.Fatalf("recursive replacement %d: %s",p,result)}};return
 };t.Fatal("missing official example 1")
}

func TestGO3OfficialArticle7Witnesses(t *testing.T){
 var corpus struct{Cases []struct{Name string;Handicap,Komi,Clock int;Actions []GoAction;Source *struct{WitnessStart int;ExpectedCaptures [][]int}}}
 raw,e:=os.ReadFile("../../docs/games/classics/GO-3-fixtures.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&corpus);e!=nil{t.Fatal(e)}
 count:=0
 for _,f:=range corpus.Cases{
  if f.Source==nil||f.Source.WitnessStart==0{continue};count++
  start,e:=ReplayGo(f.Handicap,f.Komi,f.Clock,f.Actions[:f.Source.WitnessStart]);if e!=nil{t.Fatal(f.Name,e)};s:=start
  for i,a:=range f.Actions[f.Source.WitnessStart:]{
   before:=s
   if a.Type=="confirm-ko-pass"{
    if !goHas(before.ConfirmationBans[a.Actor-1],*a.Point){t.Fatal(f.Name,"missing ko")}
    if _,e=ApplyGo(before,GoAction{Type:"confirm-place",Actor:a.Actor,Point:a.Point});e==nil{t.Fatal(f.Name,"banned recapture")}
   }
   s,e=ApplyGo(before,a);if e!=nil{t.Fatal(f.Name,i,e)}
   removed:=[]int{};for p,v:=range before.Confirmation{if v!=0&&v!=a.Actor&&s.Confirmation[p]==0{removed=append(removed,p)}}
   if !reflect.DeepEqual(removed,f.Source.ExpectedCaptures[i])||!reflect.DeepEqual(s.Board,start.Board)||!reflect.DeepEqual(s.Captures,start.Captures){t.Fatal(f.Name,i,removed)}
   if a.Type=="confirm-ko-pass"{expected:=[]int{};for _,p:=range before.ConfirmationBans[a.Actor-1]{if p!=*a.Point{expected=append(expected,p)}};if !reflect.DeepEqual(s.ConfirmationBans[a.Actor-1],expected){t.Fatal("pass affected another ko")}}
  }
 }
 if count!=5{t.Fatal("missing witnesses",count)}
}
func TestGO3OfficialArticle8And10(t *testing.T){
 var corpus struct{Positions []struct{ID string;Rows []string;Dead []int;Cells map[int]int;Removed []int}}
 raw,e:=os.ReadFile("../../docs/games/classics/GO-3-official-scoring.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&corpus);e!=nil{t.Fatal(e)};if len(corpus.Positions)!=7{t.Fatal("missing commentary diagrams")}
 for _,f:=range corpus.Positions{s,e:=NewGoState(0,13,0);if e!=nil{t.Fatal(e)};for y,row:=range f.Rows{for x,v:=range row{if v=='B'{s.Board[y*19+x]=1}else if v=='W'{s.Board[y*19+x]=2}}};s.Dead=f.Dead;c:=classifyGoTerritory(s);for p,want:=range f.Cells{if c.Cells[p]!=want{t.Fatal("diagram",f.ID,p,c.Cells[p],want)}};if !reflect.DeepEqual(c.Removed,f.Removed){t.Fatal("diagram",f.ID,"prisoners",c.Removed)}}
}

func TestGO3NoncaptureSafety(t *testing.T){
 var corpus struct{Positions []struct{ID string;Rows []string;Context []int}}
 raw,e:=os.ReadFile("../../docs/games/classics/GO-3-official-reference.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&corpus);e!=nil{t.Fatal(e)}
 targets:=map[string][]int{"2":{2,4},"7-1":{0},"11B":{2,7},"13":{0,3,21},"18":{1,19}}
 for _,f:=range corpus.Positions{pts,ok:=targets[f.ID];if !ok{continue}
 b:=make([]int,361);for y,row:=range f.Rows{for x,v:=range row{if v=='B'{b[y*19+x]=1}else if v=='W'{b[y*19+x]=2}}}
 fixed:=make([]bool,361);for _,p:=range f.Context{g,_:=goGroup(b,p);for _,q:=range g{fixed[q]=true}}
 for _,p:=range pts{if !goArticle7NoncaptureProof(b,p,fixed)||goArticle7Proof(b,p,fixed)!="alive"{t.Fatal(f.ID,p)}}
 rotated:=make([]int,361);rf:=make([]bool,361);for p,v:=range b{if v!=0{rotated[360-p]=3-v};rf[360-p]=fixed[p]}
 for _,p:=range pts{if !goArticle7NoncaptureProof(rotated,360-p,rf){t.Fatal("rotation/color inversion",f.ID,p)}}
 if f.ID=="2"{bad:=append([]bool{},fixed...);bad[f.Context[0]]=false;if goArticle7NoncaptureProof(b,2,bad){t.Fatal("partial fixed boundary")}}
 }
}

func TestGO3CompactRecursiveProof(t *testing.T){
 var corpus struct{Positions []struct{ID string;Rows []string;Context []int}}
 raw,e:=os.ReadFile("../../docs/games/classics/GO-3-official-reference.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&corpus);e!=nil{t.Fatal(e)}
 targets:=map[string]map[int]string{"2":{1:"alive",19:"alive"},"5":{1:"alive",5:"alive"},"8":{95:"alive"},"9":{0:"dead",3:"dead"},"10":{0:"alive"},"11A":{4:"dead"},"22":{2:"alive"}}
 for _,f:=range corpus.Positions{pts,ok:=targets[f.ID];if !ok{continue};b:=make([]int,361);fixed:=make([]bool,361)
 for y,row:=range f.Rows{for x,v:=range row{if v=='B'{b[y*19+x]=1}else if v=='W'{b[y*19+x]=2}}}
 for _,p:=range f.Context{g,_:=goGroup(b,p);for _,q:=range g{fixed[q]=true}}
 for p,want:=range pts{if got:=goArticle7RecursiveLocalProof(b,p,fixed);got!=want{t.Fatal(f.ID,p,want,got)}}
 }
}

func TestGO3CompactTransitionParity(t *testing.T){
 var corpus struct{Positions []struct{ID string;Rows []string;Context []int;Targets []struct{P int}}}
 raw,e:=os.ReadFile("../../docs/games/classics/GO-3-official-reference.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&corpus);e!=nil{t.Fatal(e)}
 checked,legal,illegal,kos,exact:=0,0,0,0,0
 for _,f:=range corpus.Positions{
  board:=make([]int,361);fixed:=make([]bool,361)
  for y,row:=range f.Rows{for x,v:=range row{if v=='B'{board[y*19+x]=1}else if v=='W'{board[y*19+x]=2}}}
  for _,p:=range f.Context{g,_:=goGroup(board,p);for _,q:=range g{fixed[q]=true}}
  regions:=map[int]bool{}
  for _,target:=range f.Targets{
   m:=goArticle7LocalModelMode(board,target.P,fixed,true);if m==nil{continue};if f.ID=="18"&&(target.P==5||target.P==81||target.P==99){if !m.exactBoundary||goArticle7LocalModel(board,target.P,fixed)!=nil{t.Fatal("expected exact boundary fallback",target.P)};exact++};if regions[m.reg[0]]{continue};regions[m.reg[0]]=true
   compare:=func(actual []int,bits [2]uint64){
    for turn:=1;turn<=2;turn++{for i,p:=range m.reg{
     s:=GoState{Board:actual,Turn:turn,Ko:-1,Captures:[]int{0,0}}
     err:=goPlace(&s,p);valid:=err==nil;if valid{for q,v:=range fixed{if v&&s.Board[q]!=actual[q]{valid=false;break}}}
     a:=m.move(bits,turn-1,i);checked++
     if (a!=nil)!=valid{t.Fatal(f.ID,"legality",p,turn)}
     if a==nil{illegal++;continue};legal++;if s.Ko>=0{kos++}
     projected:=append([]int{},actual...);ko:=-1
     for j,q:=range m.reg{bit:=m.bits[j];projected[q]=0;if a.b[0]&bit!=0{projected[q]=1}else if a.b[1]&bit!=0{projected[q]=2};if a.ko==bit{ko=q}
      removed:=actual[q]==3-turn&&s.Board[q]==0;if (a.removed&bit!=0)!=removed{t.Fatal(f.ID,"capture",p,q)}
     }
     if !reflect.DeepEqual(projected,s.Board)||ko!=s.Ko{t.Fatal(f.ID,"board or ko",p,turn,ko,s.Ko)}
    }}
   }
   compare(board,m.start)
   for turn:=1;turn<=2;turn++{for i,p:=range m.reg{a:=m.move(m.start,turn-1,i);if a==nil{continue};s:=GoState{Board:board,Turn:turn,Ko:-1,Captures:[]int{0,0}};if err:=goPlace(&s,p);err!=nil{t.Fatal(err)};compare(s.Board,a.b)}}
  }
 }
 if exact!=3{t.Fatal("missing exact boundary targets",exact)}
 if checked<=5000||legal==0||illegal==0||kos==0{t.Fatal("insufficient transition coverage",checked,legal,illegal,kos)}
 t.Logf("Compact transition comparisons %d legal %d illegal %d ko %d",checked,legal,illegal,kos)
}

func TestGO3BestFirstProof(t *testing.T){
 var corpus struct{Positions []struct{ID string;Rows []string;Context []int}}
 raw,e:=os.ReadFile("../../docs/games/classics/GO-3-official-reference.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&corpus);e!=nil{t.Fatal(e)}
 for _,f:=range corpus.Positions{want:="";if f.ID=="6"{want="alive"}else if f.ID=="24"{want="dead"}else{continue};b:=make([]int,361);fixed:=make([]bool,361)
  for y,row:=range f.Rows{for x,v:=range row{if v=='B'{b[y*19+x]=1}else if v=='W'{b[y*19+x]=2}}}
  for _,p:=range f.Context{g,_:=goGroup(b,p);for _,q:=range g{fixed[q]=true}}
  if got:=goArticle7BestFirstProof(b,1,fixed);got!=want{t.Fatal(f.ID,want,got)}
  if got:=goArticle7Proof(b,1,fixed);got!=want{t.Fatal(f.ID,want,got)}
 }
}

func TestGO3NonKoCaptureAtBannedPoint(t *testing.T){
 var corpus struct{Cases []struct{Name string;Handicap,Komi,Clock int;Actions []GoAction}}
 raw,e:=os.ReadFile("../../docs/games/classics/GO-3-fixtures.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&corpus);e!=nil{t.Fatal(e)}
 for _,f:=range corpus.Cases{if len(f.Name)<38||f.Name[:38]!="official Article 7 example 8 triple-ko"{continue}
  before,e:=ReplayGo(f.Handicap,f.Komi,f.Clock,f.Actions[:len(f.Actions)-1]);if e!=nil{t.Fatal(e)}
  if !goHas(before.ConfirmationBans[1],95){t.Fatal("missing prior ko ban")}
  after,e:=ApplyGo(before,f.Actions[len(f.Actions)-1]);if e!=nil{t.Fatal(e)}
  if goHas(after.ConfirmationBans[1],95)||after.Confirmation[95]!=2||!reflect.DeepEqual(before.Board,after.Board)||!reflect.DeepEqual(before.Captures,after.Captures){t.Fatal("non-ko capture")}
  removed:=0;for p,v:=range before.Confirmation{if v==1&&after.Confirmation[p]==0{removed++}};if removed!=8{t.Fatal("capture count",removed)};return
 };t.Fatal("missing official triple-ko witness")
}

func TestGO3ExtendedClosedRegionProofs(t *testing.T){
 var corpus struct{Positions []struct{ID string;Rows []string;Context []int}}
 raw,e:=os.ReadFile("../../docs/games/classics/GO-3-official-reference.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&corpus);e!=nil{t.Fatal(e)}
 targets:=map[string]map[int]string{"3":{57:"alive"},"4":{1:"alive"},"5":{19:"alive"},"7-2B":{0:"alive"},"8":{58:"dead",116:"dead"},"12":{0:"alive"}}
 for _,f:=range corpus.Positions{pts,ok:=targets[f.ID];if !ok{continue};b:=make([]int,361);fixed:=make([]bool,361)
  for y,row:=range f.Rows{for x,v:=range row{if v=='B'{b[y*19+x]=1}else if v=='W'{b[y*19+x]=2}}}
  for _,p:=range f.Context{g,_:=goGroup(b,p);for _,q:=range g{fixed[q]=true}}
  for p,want:=range pts{if got:=goArticle7Proof(b,p,fixed);got!=want{t.Fatal(f.ID,p,want,got)}}
 }
}

func TestGO3PermanentOccupationProof(t *testing.T){
 var corpus struct{Positions []struct{ID string;Rows []string;Context []int;Targets []struct{P int}}}
 raw,e:=os.ReadFile("../../docs/games/classics/GO-3-official-reference.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&corpus);e!=nil{t.Fatal(e)}
 targets:=map[string][]int{"7-1":{4},"7-2A":{4},"8":{38},"14":{228,248},"22":{0,4,6}}
 for _,f:=range corpus.Positions{pts,ok:=targets[f.ID];if !ok&&f.ID!="1"{continue};b:=make([]int,361);fixed:=make([]bool,361)
  for y,row:=range f.Rows{for x,v:=range row{if v=='B'{b[y*19+x]=1}else if v=='W'{b[y*19+x]=2}}}
  for _,p:=range f.Context{g,_:=goGroup(b,p);for _,q:=range g{fixed[q]=true}}
  if f.ID=="1"{for _,p:=range f.Targets{if goArticle7PermanentOccupationProof(b,p.P,fixed){t.Fatal("living seki",p.P)}};continue}
  for _,p:=range pts{
   if !goArticle7PermanentOccupationProof(b,p,fixed)||goArticle7Proof(b,p,fixed)!="dead"{t.Fatal(f.ID,p)}
   if goArticle7PermanentOccupationProof(b,p,make([]bool,361)){t.Fatal("open boundary",f.ID,p)}
  }
 }
}

func TestGO3PartitionedOccupationProof(t *testing.T){
 var corpus struct{Positions []struct{ID string;Rows []string;Context []int}}
 raw,e:=os.ReadFile("../../docs/games/classics/GO-3-official-reference.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&corpus);e!=nil{t.Fatal(e)}
 for _,f:=range corpus.Positions{if f.ID!="18"{continue};b:=make([]int,361);fixed:=make([]bool,361)
  for y,row:=range f.Rows{for x,v:=range row{if v=='B'{b[y*19+x]=1}else if v=='W'{b[y*19+x]=2}}}
  for _,p:=range f.Context{g,_:=goGroup(b,p);for _,q:=range g{fixed[q]=true}}
  if !goArticle7PermanentOccupationProof(b,3,fixed)||goArticle7Proof(b,3,fixed)!="dead"{t.Fatal("corner death")}
  for _,p:=range []int{1,19}{if goArticle7PermanentOccupationProof(b,p,fixed){t.Fatal("living group",p)}}
  if goArticle7PermanentOccupationProof(b,3,make([]bool,361)){t.Fatal("open boundary")}
  return
 };t.Fatal("missing official example 18")
}

func TestGO3StrictReplacementProof(t *testing.T){
 var corpus struct{Positions []struct{ID string;Rows []string;Context []int}}
 raw,e:=os.ReadFile("../../docs/games/classics/GO-3-official-reference.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&corpus);e!=nil{t.Fatal(e)}
 targets:=map[string]map[int]string{"6":{1:"alive"},"25":{3:"dead",1:"alive",4:"alive"}}
 for _,f:=range corpus.Positions{pts,ok:=targets[f.ID];if !ok{continue};b:=make([]int,361);fixed:=make([]bool,361)
  for y,row:=range f.Rows{for x,v:=range row{if v=='B'{b[y*19+x]=1}else if v=='W'{b[y*19+x]=2}}}
  for _,p:=range f.Context{g,_:=goGroup(b,p);for _,q:=range g{fixed[q]=true}}
  for p,want:=range pts{
   if got:=goArticle7BestFirstProofMode(b,p,fixed,true);got!=want{t.Fatal(f.ID,p,want,got)}
   if want=="dead"&&goArticle7BestFirstProofWithLimit(b,p,fixed,true,0)!="unknown"{t.Fatal("open recursive continuation") }
   if got:=goArticle7Proof(b,p,fixed);got!=want{t.Fatal("integrated",f.ID,p,want,got)}
   if got:=goArticle7BestFirstProofMode(b,p,make([]bool,361),true);got!="unknown"{t.Fatal("open boundary",got)}
  }
 }
}

func TestGO3OccupationContinuation(t *testing.T){
 var corpus struct{Positions []struct{ID string;Rows []string;Context []int}}
 raw,e:=os.ReadFile("../../docs/games/classics/GO-3-official-reference.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&corpus);e!=nil{t.Fatal(e)}
 for _,f:=range corpus.Positions{if f.ID!="6"{continue};b:=make([]int,361);fixed:=make([]bool,361)
  for y,row:=range f.Rows{for x,v:=range row{if v=='B'{b[y*19+x]=1}else if v=='W'{b[y*19+x]=2}}}
  for _,p:=range f.Context{g,_:=goGroup(b,p);for _,q:=range g{fixed[q]=true}}
  m:=goArticle7LocalModel(b,6,fixed);shared:=&goOccupationBudget{limit:300000,good:map[goOccupationState]bool{}}
  for _,white:=range []uint64{0x1c87,0x4e0}{if !goArticle7OccupationFrom(m,[2]uint64{0,white},0,[2]uint64{},shared){t.Fatal("occupation continuation",white)}}
  if shared.work>shared.limit{t.Fatal("budget exceeded")}
  if goArticle7OccupationFrom(m,[2]uint64{0,0x1c87},0,[2]uint64{},&goOccupationBudget{limit:0,good:map[goOccupationState]bool{}}){t.Fatal("exhausted budget")}
  if goArticle7OccupationFrom(nil,[2]uint64{},0,[2]uint64{},nil){t.Fatal("missing closed region")}
  return
 };t.Fatal("missing official example 6")
}

func TestGO3SekiCollapseProof(t *testing.T){
 var corpus struct{Positions []struct{ID string;Rows []string;Context []int;Targets []struct{P int;Status string}}}
 raw,e:=os.ReadFile("../../docs/games/classics/GO-3-official-reference.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&corpus);e!=nil{t.Fatal(e)}
 for _,f:=range corpus.Positions{b:=make([]int,361);fixed:=make([]bool,361)
  for y,row:=range f.Rows{for x,v:=range row{if v=='B'{b[y*19+x]=1}else if v=='W'{b[y*19+x]=2}}}
  for _,p:=range f.Context{g,_:=goGroup(b,p);for _,q:=range g{fixed[q]=true}}
  before,_:=json.Marshal([]interface{}{b,fixed})
  for _,a:=range f.Targets{expected:=f.ID=="18"&&(a.P==5||a.P==81||a.P==99)
   if actual:=goArticle7SekiCollapseProof(b,a.P,fixed);actual!=expected{t.Fatal(f.ID,a.P,actual,expected)}
   if expected{if a.Status!="dead"||goArticle7Proof(b,a.P,fixed)!="dead"||goArticle7SekiCollapseProof(b,a.P,make([]bool,361)){t.Fatal("dependent seki",f.ID,a.P)}}
   after,_:=json.Marshal([]interface{}{b,fixed});if string(after)!=string(before){t.Fatal("board or boundary mutation",f.ID,a.P)}
  }
 }
}

func TestGO3ExactProofGraph(t *testing.T){
 var corpus struct{Positions []struct{ID string;Rows []string;Context []int}}
 raw,e:=os.ReadFile("../../docs/games/classics/GO-3-official-reference.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&corpus);e!=nil{t.Fatal(e)}
 for _,f:=range corpus.Positions{p,limit,want:=-1,0,"alive";switch f.ID{case "6":p,limit=1,20160;case "11B":p,limit=7,18796;case "25":p,limit,want=3,80832,"dead"};if p<0{continue}
  b:=make([]int,361);fixed:=make([]bool,361);for y,row:=range f.Rows{for x,v:=range row{if v=='B'{b[y*19+x]=1}else if v=='W'{b[y*19+x]=2}}};for _,q:=range f.Context{g,_:=goGroup(b,q);for _,n:=range g{fixed[n]=true}}
  stats:=goArticle7ProofStats{};if got:=goArticle7BestFirstProofGraph(b,p,fixed,true,1024,&stats);got!=want||stats.Reused==0||stats.ClosedCycles==0||stats.Nodes>=limit{t.Fatal(f.ID,got,stats)}
  if f.ID=="25"&&(stats.Deferred==0||goArticle7BestFirstProofGraph(b,p,fixed,true,0,nil)!="unknown"){t.Fatal("open replacement accepted")}
 }
}
