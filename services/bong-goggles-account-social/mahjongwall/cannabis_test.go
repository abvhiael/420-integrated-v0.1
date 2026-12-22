package mahjongwall
import("encoding/json";"os";"reflect";"testing")
func TestCannabisInventory(t *testing.T){if len(inventory)!=148||len(cannabis)!=4{t.Fatal("inventory")};for _,f:=range cannabis{n:=0;for _,tile:=range inventory{if tile.Face==f{n++;if !tile.Bonus{t.Fatal("not bonus",f)}}};if n!=1{t.Fatal("physical copies",f,n)}}}
func TestCannabisTransitionParity(t *testing.T){
 path:=os.Getenv("MJ36_TRACE");if path==""{t.Skip("dedicated JS trace required")};raw,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};var traces []handTrace;if e=json.Unmarshal(raw,&traces);e!=nil{t.Fatal(e)};if len(traces)!=6{t.Fatal("incomplete trace",len(traces))}
 states,rejects:=0,0
 for _,tr:=range traces{t.Run(tr.Name,func(t *testing.T){s,e:=HandFromFixtureWall(tr.Wall,tr.Dealer,tr.Round,tr.Points);if e!=nil||!reflect.DeepEqual(s,tr.Initial){t.Fatalf("initial divergence %v",e)};states++
  for seat,p:=range s.Players{a,e:=CannabisCollection(s,seat);if e!=nil||!reflect.DeepEqual(a,cannabisIDs(p)){t.Fatal("derived collection")}}
  if tr.Name=="four-in-deal"{n,e:=copyHand(s);if e!=nil{t.Fatal(e)};id:=n.Players[0].Bonuses[0];n.Players[0].Bonuses=n.Players[0].Bonuses[1:];n.Players[1].Bonuses=append(n.Players[1].Bonuses,id);if ValidateHand(n)!=nil||ValidateCannabisTransition(s,n)==nil{t.Fatal("transfer accepted")}}
  for i,step:=range tr.Steps{var n HandState;var e error;if step.Cmd!=nil{n,e=ApplyHandCommand(s,*step.Cmd)}else if step.Expire!=nil{n,e=ExpireClaimWindow(s,*step.Expire)}else{t.Fatal("missing operation")};if step.Reject{if e==nil{t.Fatal("accepted rejection",i)};rejects++;continue};if e!=nil||step.State==nil||!reflect.DeepEqual(n,*step.State){t.Fatalf("transition divergence %d %v",i,e)};if ValidateCannabisTransition(s,n)!=nil{t.Fatal("ownership transition")};s=n;states++}
 })}
 if t.Failed(){return};if out:=os.Getenv("MJ36_REPORT");out!=""{b,_:=json.MarshalIndent(map[string]any{"status":"PASS","scenarios":len(traces),"identicalStates":states,"matchingRejections":rejects,"physicalCannabisTiles":4},"","  ");if e=os.WriteFile(out,append(b,'\n'),0600);e!=nil{t.Fatal(e)}}
}
