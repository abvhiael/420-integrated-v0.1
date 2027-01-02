package social
import("encoding/json";"os";"reflect";"testing")
func TestBAC08CanonicalParity(t *testing.T){
 raw,e:=os.ReadFile("../../packages/baccarat/testdata/round-vectors.json");if e!=nil{t.Fatal(e)}
 var vectors struct{Cases []struct{Cards []bacCard; Expected struct{Player []bacCard;Banker []bacCard;Result bacResult;Consumed int}}}
 if e=json.Unmarshal(raw,&vectors);e!=nil{t.Fatal(e)};if len(vectors.Cases)!=190{t.Fatal(len(vectors.Cases))}
 for i,v:=range vectors.Cases{r,n,e:=bacDeal(v.Cards);if e!=nil||n!=v.Expected.Consumed||r.Result!=v.Expected.Result||!reflect.DeepEqual(r.Player,v.Expected.Player)||!reflect.DeepEqual(r.Banker,v.Expected.Banker){t.Fatal(i,r,n,e)}}
 for i:=0;i<25;i++{d,c,e:=bacNewShoe();if e!=nil||len(d)!=416||c<2||c>11{t.Fatal(c,e)};seen:=map[bacCard]bool{};for _,card:=range d{if seen[card]{t.Fatal("duplicate")};seen[card]=true}}
 for _,stake:=range []int64{100,500,1000,50000}{for _,sel:=range []string{"PLAYER","BANKER","TIE"}{for _,out:=range []string{"PLAYER","BANKER","TIE"}{expected:=int64(500000);if sel==out{switch sel{case "PLAYER":expected+=stake;case "BANKER":expected+=stake*19/20;case "TIE":expected+=stake*8}}else if out!="TIE"||sel=="TIE"{expected-=stake};got,e:=bacCredit(500000,stake,sel,out);if e!=nil||got!=expected{t.Fatal(stake,sel,out,got,e)}}}}
 t.Log("190 shared round vectors, 25 cryptographic shoes, 36 settlement cases PASS")
}
