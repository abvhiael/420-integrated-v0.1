package mahjongwall

import("encoding/json";"os";"reflect";"testing")
type handTraceStep struct{Cmd *HandCommand `json:"cmd"`;Expire *int `json:"expire"`;Reject bool `json:"reject"`;State *HandState `json:"state"`}
type handTrace struct{Name string `json:"name"`;Wall []string `json:"wall"`;Dealer int `json:"dealer"`;Round string `json:"round"`;Points []int `json:"points"`;Initial HandState `json:"initial"`;Steps []handTraceStep `json:"steps"`}
func TestHandSecureConstructor(t *testing.T){s,e:=NewSecureHand("east",[]int{25000,25000,25000,25000});if e!=nil||ValidateHand(s)!=nil{t.Fatalf("secure hand %v",e)}}
func TestHandExactParity(t *testing.T){path:=os.Getenv("MJ33_TRACE");if path==""{t.Skip("dedicated JS trace required")};raw,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};var traces []handTrace;if e=json.Unmarshal(raw,&traces);e!=nil{t.Fatal(e)};if len(traces)<12{t.Fatal("incomplete traces")};total,rejects:=0,0
 for _,tr:=range traces{t.Run(tr.Name,func(t *testing.T){s,e:=HandFromFixtureWall(tr.Wall,tr.Dealer,tr.Round,tr.Points);if e!=nil||!reflect.DeepEqual(s,tr.Initial){t.Fatalf("initial divergence: %v",e)};total++
  for i,step:=range tr.Steps{var n HandState;var e error;if step.Cmd!=nil{n,e=ApplyHandCommand(s,*step.Cmd)}else if step.Expire!=nil{n,e=ExpireClaimWindow(s,*step.Expire)}else{t.Fatal("missing operation")};if step.Reject{if e==nil{t.Fatalf("step %d accepted rejection",i)};rejects++;continue};if e!=nil{t.Fatalf("step %d: %v",i,e)};if step.State==nil||!reflect.DeepEqual(n,*step.State){a,_:=json.Marshal(n);b,_:=json.Marshal(step.State);t.Fatalf("step %d divergence: actual %s expected %s",i,a,b)};s=n;total++}
 })}
 if t.Failed(){return};if out:=os.Getenv("MJ33_PARITY_REPORT");out!=""{data,_:=json.MarshalIndent(map[string]any{"status":"PASS","scenarios":len(traces),"identicalStates":total,"matchingRejections":rejects},"","  ");if e=os.WriteFile(out,append(data,'\n'),0600);e!=nil{t.Fatal(e)}};t.Logf("identical states=%d matching rejections=%d",total,rejects)
}

func TestHandMinimumFaan(t *testing.T){
 ctx:=scoreContext{hand:[]string{"wan-1#1","wan-2#1","wan-3#1","bamboo-1#1","bamboo-2#1","bamboo-3#1","circle-1#1","circle-2#1","circle-3#1","wind-east#1","wind-east#2"},melds:[]Meld{{Kind:"chow",IDs:[]string{"wan-4#1","wan-5#1","wan-6#1"}}},bonuses:[]string{"flower-orchid#1"},winningID:"wind-east#2",mode:"discard",seatWind:"east",roundWind:"east"}
 if scoreHand(ctx)!=nil{t.Fatal("below minimum")};ctx.bonuses=append(ctx.bonuses,"special-leaf#1","special-bong#1");sc:=scoreHand(ctx);if sc==nil||sc.Faan!=3{t.Fatal(sc)};d,e:=SettleWin(sc,2,ptr(0));if e!=nil||!reflect.DeepEqual(d,[]int{-80,0,80,0}){t.Fatal(d,e)};if _,e=SettleWin(sc,2,ptr(2));e==nil{t.Fatal("self payment")}
}
