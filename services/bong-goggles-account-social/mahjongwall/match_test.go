package mahjongwall
import("encoding/json";"os";"reflect";"testing")
type matchStepTrace struct{Kind string `json:"kind"`;Number int `json:"number"`;Command json.RawMessage `json:"command"`;Token int `json:"token"`;Reject bool `json:"reject"`;Snapshot *MatchSnapshot `json:"snapshot"`}
type matchTrace struct{Name string `json:"name"`;Walls [][]string `json:"walls"`;Dealer int `json:"dealer"`;Initial MatchSnapshot `json:"initial"`;Steps []matchStepTrace `json:"steps"`}
type paymentTrace struct{Score Score `json:"score"`;Winner int `json:"winner"`;Payer *int `json:"payer"`;Deltas []int `json:"deltas"`}
func TestMatchPaymentParity(t *testing.T){
 path:=os.Getenv("MJ38_PAYMENT_TRACE");if path==""{t.Skip("dedicated JS trace required")};raw,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};var traces []paymentTrace;if e=json.Unmarshal(raw,&traces);e!=nil{t.Fatal(e)};if len(traces)!=176{t.Fatal("payment inventory",len(traces))}
 seen:=map[[3]int]bool{};for _,x:=range traces{payer:=-1;if x.Payer!=nil{payer=*x.Payer};key:=[3]int{x.Score.Faan,x.Winner,payer};if seen[key]{t.Fatal("duplicate payment case")};seen[key]=true;d,e:=SettleWin(&x.Score,x.Winner,x.Payer);if e!=nil||!reflect.DeepEqual(d,x.Deltas)||d[0]+d[1]+d[2]+d[3]!=0{t.Fatal("settlement",key,d,e)}}
 for _,f:=range []int{0,1,2,14}{if _,e:=SettleWin(&Score{Faan:f,Points:10},0,nil);e==nil{t.Fatal("invalid faan",f)}};if _,e:=SettleWin(&Score{Faan:3,Points:3840},0,nil);e==nil{t.Fatal("forged points")};if _,e:=SettleWin(&Score{Faan:3,Points:80},0,ptr(0));e==nil{t.Fatal("self payer")}
 if out:=os.Getenv("MJ38_PAYMENT_REPORT");out!=""{b,_:=json.MarshalIndent(map[string]any{"status":"PASS","identicalPayments":len(traces)},"","  ");if e=os.WriteFile(out,append(b,'\n'),0600);e!=nil{t.Fatal(e)}}
}
func TestMatchExactParity(t *testing.T){
 path:=os.Getenv("MJ38_MATCH_TRACE");if path==""{t.Skip("dedicated JS trace required")};raw,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};var traces []matchTrace;if e=json.Unmarshal(raw,&traces);e!=nil{t.Fatal(e)};if len(traces)!=4{t.Fatal("match inventory",len(traces))};states,rejects,settled:=0,0,0
 for _,tr:=range traces{t.Run(tr.Name,func(t *testing.T){m,e:=matchFromFixtureWalls(tr.Walls,tr.Dealer);if e!=nil{t.Fatal(e)};s,e:=m.Snapshot();if e!=nil||!reflect.DeepEqual(s,tr.Initial){t.Fatal("initial divergence",e)};states++
  for i,step:=range tr.Steps{var n MatchSnapshot;var e error;switch step.Kind{case "apply":n,e=m.ApplyJSON(step.Number,step.Command);case "expire":n,e=m.Expire(step.Number,step.Token);case "next":n,e=m.Next(step.Number);default:t.Fatal("unknown operation")}
   if step.Reject{if e==nil{t.Fatal("accepted rejection",i)};after,_:=m.Snapshot();if !reflect.DeepEqual(s,after){t.Fatal("rejection mutated state",i)};rejects++;continue}
   if e!=nil||step.Snapshot==nil||!reflect.DeepEqual(n,*step.Snapshot){t.Fatalf("transition divergence %d: %v",i,e)};if !validPoints(n.Points){t.Fatal("conservation")};s=n;states++
  };settled+=len(s.History)
  if tr.Name=="full-match"{if s.Phase!="complete"||s.Rotations!=16||len(s.History)!=31||!reflect.DeepEqual(s.Points,[]int{105640,-1880,-1880,-1880})||s.Placements[1].Place!=2||s.Placements[2].Place!=2||s.Placements[3].Place!=2{t.Fatal("final standings")}}
  detached,_:=m.Snapshot();detached.Points[0]=999999;if len(detached.History)>0{detached.History[0].Result.Deltas[0]=999999};actual,_:=m.Snapshot();if !reflect.DeepEqual(actual,s){t.Fatal("snapshot mutation")}
 })}
 if t.Failed(){return};if out:=os.Getenv("MJ38_MATCH_REPORT");out!=""{b,_:=json.MarshalIndent(map[string]any{"status":"PASS","scenarios":len(traces),"identicalStates":states,"matchingRejections":rejects,"settledHands":settled,"completeMatchRotations":16},"","  ");if e=os.WriteFile(out,append(b,'\n'),0600);e!=nil{t.Fatal(e)}}
}
func TestMatchSecureConstructor(t *testing.T){m,e:=NewSecureMatch();if e!=nil{t.Fatal(e)};s,e:=m.Snapshot();if e!=nil||s.HandNumber!=1||!validPoints(s.Points)||s.InitialDealer!=s.Hand.Dealer||ValidateHand(s.Hand)!=nil{t.Fatal("secure match",e)}}
