package mahjongwall
import("compress/gzip";"crypto/sha256";"encoding/json";"fmt";"os";"path/filepath";"reflect";"testing")
type canonicalEntry struct{State string `json:"state"`;Actions string `json:"actions"`;Count int `json:"count"`}
type canonicalScenario struct{Name string `json:"name"`;States []canonicalEntry `json:"states"`}
type canonicalWall struct{Seed uint32 `json:"seed"`;States []string `json:"states"`}
type canonicalReport struct{Wall []canonicalWall `json:"wall"`;Hand []canonicalScenario `json:"hand"`;Match []canonicalScenario `json:"match"`}
func readCanonicalFixture(t *testing.T,path string,out any){t.Helper();f,e:=os.Open(path);if e!=nil{t.Fatal(e)};defer f.Close();r,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)};defer r.Close();if e=json.NewDecoder(r).Decode(out);e!=nil{t.Fatal(e)}}
func canon(t *testing.T,v any)string{t.Helper();b,e:=CanonicalEngineJSON(v);if e!=nil{t.Fatal(e)};return string(b)}
func canonHash(t *testing.T,v any)string{return fmt.Sprintf("%x",sha256.Sum256([]byte(canon(t,v))))}
func TestCanonicalParityScalars(t *testing.T){
 if got:=canon(t,map[string]any{"z":[]any{nil,true,-3,0},"a":"x <&>"});got!="{\"a\":\"x <&>\",\"z\":[null,true,-3,0]}"{t.Fatal(got)}
 for _,x:=range []any{1.5,int64(9007199254740992),"é",map[string]any{"é":1}}{if _,e:=CanonicalEngineJSON(x);e==nil{t.Fatal("invalid canonical scalar",x)}}
}
func TestCanonicalParityReplay(t *testing.T){
 path:=os.Getenv("MJ39_JS_TRACE");root:=os.Getenv("MJ39_FIXTURES");if path==""||root==""{t.Skip("dedicated replay evidence required")}
 raw,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};var expected canonicalReport;if e=json.Unmarshal(raw,&expected);e!=nil{t.Fatal(e)}
 actual:=canonicalReport{Wall:[]canonicalWall{},Hand:[]canonicalScenario{},Match:[]canonicalScenario{}}
 kinds,phases:=map[string]bool{},map[string]bool{};commands,rejections:=0,0
 entry:=func(s HandState,m *MatchSnapshot)canonicalEntry{phases[s.Phase]=true;choices:=[][]HandCommand{};count:=0;for seat:=0;seat<4;seat++{var list []HandCommand;var e error;if m==nil{list,e=LegalHandActions(s,seat)}else{list,e=LegalMatchActions(*m,seat)};if e!=nil{t.Fatal(e)};seen:=map[string]bool{};for _,c:=range list{kinds[c.Type]=true;key:=canon(t,c);if seen[key]{t.Fatal("duplicate command")};seen[key]=true;if _,e=ApplyHandCommand(s,c);e!=nil{t.Fatal("advertised illegal action",c,e)}};count+=len(list);choices=append(choices,list)};commands+=count;var v any=s;if m!=nil{v=*m};return canonicalEntry{canonHash(t,v),canonHash(t,choices),count}}
 listed:=func(s HandState,c HandCommand){list,e:=LegalHandActions(s,c.Seat);if e!=nil{t.Fatal(e)};if c.Type=="claim"{c.Rev=nil};if len(c.IDs)>0{c.IDs=sortedIDs(c.IDs)};for _,x:=range list{if canon(t,x)==canon(t,c){return}};t.Fatal("missing legal action",c)}
 var wallFixtures [][]State;readCanonicalFixture(t,filepath.Join(root,"mj3-2","go-traces.json.gz"),&wallFixtures);if len(wallFixtures)!=5{t.Fatal("wall inventory")}
 wallStates:=0;for i,seed:=range []uint32{0,1,2,42,4294967295}{s,e:=NewSeededFixture(seed);if e!=nil{t.Fatal(e)};out:=canonicalWall{Seed:seed,States:[]string{}};for j,want:=range wallFixtures[i]{if canon(t,s)!=canon(t,want){t.Fatal("wall state divergence",seed,j)};out.States=append(out.States,canonHash(t,s));wallStates++;if j+1<len(wallFixtures[i]){switch s.Phase{case "discard":s,e=DiscardTile(s,s.Turn,s.Players[s.Turn].Hand[0]);case "claims":s,e=ResolveUnclaimed(s);case "draw":s,e=DrawLive(s,s.Turn);default:t.Fatal("wall phase")};if e!=nil{t.Fatal(e)}}};if s.Phase!="terminal"{t.Fatal("wall not terminal")};actual.Wall=append(actual.Wall,out)}
 handStates:=0;for _,group:=range []struct{name,file string;count int}{{"hand","hand-traces.json.gz",16},{"special","special-hand-traces.json.gz",4},{"cannabis","cannabis-traces.json.gz",6},{"goddess","goddess-hand-traces.json.gz",4}}{
  var traces []handTrace;readCanonicalFixture(t,filepath.Join(root,"mj3-7",group.file),&traces);if len(traces)!=group.count{t.Fatal("hand inventory")}
  for _,tr:=range traces{s,e:=HandFromFixtureWall(tr.Wall,tr.Dealer,tr.Round,tr.Points);if e!=nil||canon(t,s)!=canon(t,tr.Initial){t.Fatal("initial hand divergence",tr.Name,e)};out:=canonicalScenario{group.name+"/"+tr.Name,[]canonicalEntry{entry(s,nil)}}
   for _,step:=range tr.Steps{var n HandState;var e error;if step.Cmd!=nil{if !step.Reject{listed(s,*step.Cmd)};n,e=ApplyHandCommand(s,*step.Cmd)}else if step.Expire!=nil{n,e=ExpireClaimWindow(s,*step.Expire)}else{t.Fatal("missing operation")};if step.Reject{if e==nil{t.Fatal("accepted invalid command")};rejections++;continue};if e!=nil||step.State==nil||canon(t,n)!=canon(t,*step.State){t.Fatal("hand divergence",tr.Name,e)};s=n;out.States=append(out.States,entry(s,nil))}
   handStates+=len(out.States);actual.Hand=append(actual.Hand,out)
  }
 }
 var matches []matchTrace;readCanonicalFixture(t,filepath.Join(root,"mj3-8","match-traces.json.gz"),&matches);if len(matches)!=4{t.Fatal("match inventory")};matchStates:=0
 for _,tr:=range matches{m,e:=matchFromFixtureWalls(tr.Walls,tr.Dealer);if e!=nil{t.Fatal(e)};s,e:=m.Snapshot();if e!=nil||canon(t,s)!=canon(t,tr.Initial){t.Fatal("initial match divergence",e)};out:=canonicalScenario{tr.Name,[]canonicalEntry{entry(s.Hand,&s)}}
  for _,step:=range tr.Steps{var n MatchSnapshot;var e error;switch step.Kind{case "apply":if !step.Reject{var c HandCommand;if e=json.Unmarshal(step.Command,&c);e!=nil{t.Fatal(e)};listed(s.Hand,c)};n,e=m.ApplyJSON(step.Number,step.Command);case "expire":n,e=m.Expire(step.Number,step.Token);case "next":n,e=m.Next(step.Number);default:t.Fatal("unknown match command")};if step.Reject{if e==nil{t.Fatal("accepted invalid match command")};rejections++;continue};if e!=nil||step.Snapshot==nil||canon(t,n)!=canon(t,*step.Snapshot){t.Fatal("match divergence",tr.Name,e)};s=n;out.States=append(out.States,entry(s.Hand,&s))}
  matchStates+=len(out.States);actual.Match=append(actual.Match,out)
 }
 if !reflect.DeepEqual(actual,expected){for i,x:=range actual.Hand{if i>=len(expected.Hand)||!reflect.DeepEqual(x,expected.Hand[i]){t.Fatalf("canonical hand/action digest divergence %s",x.Name)}};for i,x:=range actual.Match{if i>=len(expected.Match)||!reflect.DeepEqual(x,expected.Match[i]){t.Fatalf("canonical match/action digest divergence %s",x.Name)}};t.Fatal("canonical wall or inventory digest divergence")}
 if wallStates!=1260||handStates!=1148||matchStates!=310||rejections!=48||len(kinds)!=6||len(phases)!=6||commands<=1000{t.Fatal("coverage",wallStates,handStates,matchStates,rejections,kinds,phases,commands)}
 if out:=os.Getenv("MJ39_GO_REPORT");out!=""{b,_:=json.MarshalIndent(map[string]any{"status":"PASS","wallStates":wallStates,"handStates":handStates,"matchStates":matchStates,"canonicalStates":wallStates+handStates+matchStates,"legalActionStateSets":handStates+matchStates,"verifiedCommands":commands,"matchingRejections":rejections,"actionKinds":kinds,"handPhases":phases,"handScenarios":30,"matchScenarios":4},"","  ");if e=os.WriteFile(out,append(b,'\n'),0600);e!=nil{t.Fatal(e)}}
}
