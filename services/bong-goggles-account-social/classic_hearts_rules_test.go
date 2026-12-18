package social
import("testing";"encoding/json";"bytes")
func TestHR6Rules(t *testing.T){
 a,e:=NewHeartsRulesAdapter();if e!=nil{t.Fatal(e)}
 for seed:=byte(1);seed<=3;seed++{var key [32]byte;key[0]=seed;raw,e:=a.initial(key,4);if e!=nil{t.Fatal(e)};for i:=0;i<2000;i++{f,e:=a.decode(raw);if e!=nil{t.Fatal(e)};if f.Terminal{break};if i==1999{t.Fatal("match did not terminate")}
 v,e:=a.View(raw,f.Turn);if e!=nil{t.Fatal(e)};var p map[string]json.RawMessage;if json.Unmarshal(v,&p)!=nil||p["hands"]!=nil||p["passes"]!=nil||p["seed"]!=nil{t.Fatal("hidden state")};legal,e:=a.LegalActions(raw,f.Turn);if e!=nil||len(legal)==0{t.Fatal(e)};if f.Phase=="pass"&&len(legal)!=286{t.Fatal("missing pass combinations",len(legal))}
 if _,_,_,_,e=a.Apply(raw,(f.Turn+1)%4,legal[0]);e==nil{t.Fatal("wrong seat")}
 next,_,_,_,e:=a.Apply(raw,f.Turn,legal[0]);if e!=nil||bytes.Equal(next,raw){t.Fatal("move",e)};raw=next
 }}
}
