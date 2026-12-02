package social

import (
 "encoding/json"
 "testing"
 "bytes"
)
func bgCubeApply(t *testing.T,a *RulesAdapter,raw json.RawMessage,seat int,kind string)json.RawMessage{
 t.Helper();act,_:=json.Marshal(backgammonDiceAction{Type:kind});next,_,_,_,e:=a.Apply(raw,seat,act);if e!=nil{t.Fatal(kind,e)};return next
}
func bgCubeReject(t *testing.T,a *RulesAdapter,raw json.RawMessage,seat int,kind string){
 t.Helper();act,_:=json.Marshal(backgammonDiceAction{Type:kind});if _,_,_,_,e:=a.Apply(raw,seat,act);e==nil{t.Fatal("accepted",kind,seat)}
}
func bgCubeRollFixture(t *testing.T,a *RulesAdapter,variant string)(json.RawMessage,RuleFrame,backgammonDiceState){
 t.Helper();raw,e:=a.initialConfigured([32]byte{},2,variant);if e!=nil{t.Fatal(e)}
 for i:=0;i<5;i++{f,e:=a.decode(raw);if e!=nil{t.Fatal(e)};d,_:=bgDiceDecode(f)
 if f.Phase=="roll"{return raw,f,d}
 bgCubeReject(t,a,raw,f.Turn,"double")
 legal,e:=a.LegalActions(raw,f.Turn);if e!=nil{t.Fatal(e)}
 raw,_,_,_,e=a.Apply(raw,f.Turn,legal[0]);if e!=nil{t.Fatal(e)}
 };t.Fatal("no roll phase");return nil,RuleFrame{},backgammonDiceState{}
}
func TestBackgammonCubeOwnershipAndCap(t *testing.T){
 a,e:=NewBackgammonRulesAdapter();if e!=nil{t.Fatal(e)}
 raw,f,d:=bgCubeRollFixture(t,a,"single")
 if d.Cube!=bgCenteredCube(){t.Fatal(d.Cube)}
 for value:=1;value<64;value*=2{
  offer:=f.Turn;counter:=d.Counter
  if value>1{ // advance a legal turn until the cube owner may redouble
   for f.Turn!=d.Cube.Owner||f.Phase!="roll"{
    if f.Phase=="roll"{bgCubeReject(t,a,raw,f.Turn,"double")}
    legal,e:=a.LegalActions(raw,f.Turn);if e!=nil{t.Fatal(e)}
    raw,_,_,_,e=a.Apply(raw,f.Turn,legal[0]);if e!=nil{t.Fatal(e)}
    f,e=a.decode(raw);if e!=nil{t.Fatal(e)};d,_=bgDiceDecode(f)
   };offer=f.Turn;counter=d.Counter
  }
  bgCubeReject(t,a,raw,1-offer,"double")
  pending:=bgCubeApply(t,a,raw,offer,"double")
  pf,_:=a.decode(pending);pd,_:=bgDiceDecode(pf)
  if pf.Turn!=1-offer||pd.Cube.Value!=value||pd.Counter!=counter||pd.Cube.Offer!=offer{t.Fatal(pd)}
  bgCubeReject(t,a,pending,offer,"take");bgCubeReject(t,a,pending,1-offer,"double");bgCubeReject(t,a,pending,1-offer,"roll")
  raw=bgCubeApply(t,a,pending,1-offer,"take")
  retry:=bgCubeApply(t,a,pending,1-offer,"take");if !bytes.Equal(raw,retry){t.Fatal("retry changed state")}
  f,_=a.decode(raw);d,_=bgDiceDecode(f)
  if f.Turn!=offer||d.Cube.Value!=2*value||d.Cube.Owner!=1-offer||d.Counter!=counter||d.Cube.Offer!=-1{t.Fatal(d)}
  bgCubeReject(t,a,raw,offer,"double");bgCubeReject(t,a,raw,offer,"take")
 }
 // Cap independent of ownership.
 f.Turn=d.Cube.Owner;f,_=bgDiceEncode(f,d);raw,e=a.encode(f);if e!=nil{t.Fatal(e)};bgCubeReject(t,a,raw,f.Turn,"double")
}
func TestBackgammonCubeDropAndCrawford(t *testing.T){
 a,e:=NewBackgammonRulesAdapter();if e!=nil{t.Fatal(e)}
 raw,f,_:=bgCubeRollFixture(t,a,"match-3");offer:=f.Turn
 raw=bgCubeApply(t,a,raw,offer,"double");raw=bgCubeApply(t,a,raw,1-offer,"take")
 f,_=a.decode(raw);d,_:=bgDiceDecode(f)
 // Owner is now on roll (fixture); reject a drop of the offered value.
 f.Turn=d.Cube.Owner;f,_=bgDiceEncode(f,d);raw,e=a.encode(f);if e!=nil{t.Fatal(e)}
 offer=f.Turn;raw=bgCubeApply(t,a,raw,offer,"double");raw=bgCubeApply(t,a,raw,1-offer,"drop")
 f,_=a.decode(raw);d,_=bgDiceDecode(f)
 if f.Terminal||f.Phase!="next_game"||f.Scores[offer]!=2||d.Results[0].Kind!="drop"||d.Results[0].Points!=2{t.Fatal(f,d)}
 raw=bgCubeApply(t,a,raw,offer,"next-game");f,_=a.decode(raw);d,_=bgDiceDecode(f)
 if !d.Crawford||d.Cube!=bgCenteredCube(){t.Fatal(d)}
 for f.Phase!="roll"{legal,e:=a.LegalActions(raw,f.Turn);if e!=nil{t.Fatal(e)};raw,_,_,_,e=a.Apply(raw,f.Turn,legal[0]);if e!=nil{t.Fatal(e)};f,_=a.decode(raw)}
 bgCubeReject(t,a,raw,f.Turn,"double")
 if bgCrawfordForGame(3,[]BackgammonGameResult{{Winner:offer,Points:2},{Winner:1-offer,Points:1}}){t.Fatal("repeated Crawford")}
 if !bgCrawfordForGame(1,nil)||bgCrawfordForGame(0,nil){t.Fatal("initial Crawford")}
}
