package mahjongwall

import (
 "encoding/json"
 "os"
 "reflect"
 "testing"
)
type conventionalContext struct {
 Hand []string `json:"hand"`
 Melds []Meld `json:"melds"`
 Bonuses []string `json:"bonuses"`
 WinningID string `json:"winningId"`
 Mode string `json:"mode"`
 SeatWind string `json:"seatWind"`
 RoundWind string `json:"roundWind"`
 Opening bool `json:"opening"`
 Earthly bool `json:"earthly"`
 Last bool `json:"last"`
 KongChain int `json:"kongChain"`
}
func (c conventionalContext) context()scoreContext{return scoreContext{hand:c.Hand,melds:c.Melds,bonuses:c.Bonuses,winningID:c.WinningID,mode:c.Mode,seatWind:c.SeatWind,roundWind:c.RoundWind,opening:c.Opening,earthly:c.Earthly,last:c.Last,kongChain:c.KongChain}}
type conventionalCase struct{Name string `json:"name"`;Ctx conventionalContext `json:"ctx"`;Expected *Score `json:"expected"`;Invalid bool `json:"invalid"`;Keys []string `json:"keys"`;ShapeCount *int `json:"shapeCount"`}
func verifyConventional(t *testing.T,f conventionalCase){
 t.Helper();sc:=scoreHand(f.Ctx.context());if !reflect.DeepEqual(sc,f.Expected){a,_:=json.Marshal(sc);b,_:=json.Marshal(f.Expected);t.Fatalf("score actual %s expected %s",a,b)}
 if f.Invalid{return}
 shapes:=winningShapes(f.Ctx.Hand,f.Ctx.Melds);if f.ShapeCount!=nil&&len(shapes)!=*f.ShapeCount{t.Fatalf("shape count %d != %d",len(shapes),*f.ShapeCount)}
 if f.Keys!=nil{keys:=[]string{};for _,s:=range shapes{keys=append(keys,shapeKey(s))};if !reflect.DeepEqual(keys,f.Keys){t.Fatalf("decomposition mismatch %v != %v",keys,f.Keys)}}
}
func TestConventionalFixtures(t *testing.T){
 raw,e:=os.ReadFile("../../../qualification/mj3-4/CONVENTIONAL-FIXTURES.json");if e!=nil{t.Fatal(e)}
 var f struct{RulesetBlob string `json:"rulesetBlob"`;Cases []conventionalCase `json:"cases"`};if e=json.Unmarshal(raw,&f);e!=nil{t.Fatal(e)}
 if f.RulesetBlob!="d93a159a74e08ced2f2595b3838f1f449df022a3"||len(f.Cases)!=48{t.Fatal("fixture inventory")}
 for _,c:=range f.Cases{t.Run(c.Name,func(t *testing.T){verifyConventional(t,c)})}
}
func TestConventionalParity(t *testing.T){
 path:=os.Getenv("MJ34_SCORE_TRACE");if path==""{t.Skip("dedicated oracle evidence required")}
 raw,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};var trace struct{Fixed,Generated []conventionalCase};if e=json.Unmarshal(raw,&trace);e!=nil{t.Fatal(e)}
 if len(trace.Fixed)!=48||len(trace.Generated)!=256{t.Fatal("incomplete oracle evidence")}
 for _,c:=range append(trace.Fixed,trace.Generated...){t.Run(c.Name,func(t *testing.T){verifyConventional(t,c)})}
 if t.Failed(){return};if out:=os.Getenv("MJ34_SCORE_REPORT");out!=""{b,_:=json.MarshalIndent(map[string]any{"status":"PASS","fixedCases":len(trace.Fixed),"generatedCases":len(trace.Generated),"identicalScoringCases":len(trace.Fixed)+len(trace.Generated),"oracleComparedCases":len(trace.Generated)+38},"","  ");if e=os.WriteFile(out,append(b,'\n'),0600);e!=nil{t.Fatal(e)}}
}
func TestConventionalSettlement(t *testing.T){for f:=3;f<=13;f++{for w:=0;w<4;w++{sc:=&Score{Faan:f,Points:faanPoints[f]};d,e:=SettleWin(sc,w,nil);if e!=nil||d[w]!=3*sc.Points/2||d[0]+d[1]+d[2]+d[3]!=0{t.Fatal("self settlement")};for p:=0;p<4;p++{if p==w{continue};d,e=SettleWin(sc,w,&p);if e!=nil||d[w]!=sc.Points||d[p]!=-sc.Points||d[0]+d[1]+d[2]+d[3]!=0{t.Fatal("discard settlement")}}}}}
