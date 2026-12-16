package social
import("testing";"encoding/json")
func TestGF6AuthoritativeRules(t *testing.T){
 for _,v:=range []string{"best-of-1","best-of-3","best-of-5"}{for n:=2;n<=4;n++{
 a,e:=NewGoFishRulesAdapter();if e!=nil{t.Fatal(e)}
 raw,e:=a.initialConfigured([32]byte{7,byte(n)},n,v);if e!=nil{t.Fatal(v,n,e)}
 for i:=0;i<8192;i++{
 f,e:=a.decode(raw);if e!=nil{t.Fatal(e)};if f.Terminal{break}
 for seat:=0;seat<n;seat++{view,e:=gfRules{}.View(f,seat);if e!=nil{t.Fatal(e)};var m map[string]json.RawMessage;if e=json.Unmarshal(view,&m);e!=nil{t.Fatal(e)};for _,k:=range []string{"seed","hands","pond"}{if _,ok:=m[k];ok{t.Fatal("private field exposed",k)}}}
 legal,e:=a.LegalActions(raw,f.Turn);if e!=nil||len(legal)==0{t.Fatal("no legal moves",e)}
 next,_,_,_,e:=a.Apply(raw,f.Turn,legal[i%len(legal)]);if e!=nil{t.Fatal(e)}
 retry,_,_,_,e:=a.Apply(raw,f.Turn,legal[i%len(legal)]);if e!=nil||string(retry)!=string(next){t.Fatal("determinism")}
 if _,_,_,_,e=a.Apply(raw,f.Turn,json.RawMessage(`{"type":"ask","revision":0,"target":1,"rank":"ace","seed":4}`));e==nil{t.Fatal("client entropy accepted")}
 raw=next
 }
 f,e:=a.decode(raw);if e!=nil||!f.Terminal{t.Fatal("match did not complete",v,n,e)}
 }}
}
