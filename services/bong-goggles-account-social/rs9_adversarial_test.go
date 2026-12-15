//go:build rs9_acceptance

package social

import (
 "bytes"
 "encoding/json"
 "fmt"
 "math/rand"
 "testing"
)

func TestRS9AdversarialRules(t *testing.T) {
 for _,variant:=range []string{"classic","double","triple","deluxe"} {
  for seats:=2;seats<=4;seats++ {
   t.Run(fmt.Sprintf("%s/%d",variant,seats),func(t *testing.T){
    a,err:=NewRollinStonedRulesAdapter();if err!=nil{t.Fatal(err)}
    raw,err:=a.initialConfigured([32]byte{19,byte(seats),byte(rsColumns(variant))},seats,variant);if err!=nil{t.Fatal(err)}
    rng:=rand.New(rand.NewSource(int64(seats*100+rsColumns(variant))))
    scores:=0
    for step:=0;;step++ {
     f,err:=a.decode(raw);if err!=nil{t.Fatal(err)}
     s,err:=rsDecode(f);if err!=nil{t.Fatal(err)}
     if f.Terminal {if scores!=13*rsColumns(variant)*seats{t.Fatal("incomplete scorecard",scores)};break}
     if step>=8192{t.Fatal("unbounded gameplay")}
     snapshot:=append([]byte(nil),raw...)
     reject:=func(seat int,move string){t.Helper();if _,_,_,_,e:=a.Apply(raw,seat,json.RawMessage(move));e==nil{t.Fatal("accepted illegal move",move)};if !bytes.Equal(snapshot,raw){t.Fatal("mutated input")}}
     reject(f.Turn,fmt.Sprintf(`{"type":"roll","revision":%d,"values":[6,6,6,6,6]}`,s.Revision))
     reject(f.Turn,fmt.Sprintf(`{"type":"roll","revision":%d,"revision":%d}`,s.Revision,s.Revision))
     reject(f.Turn,fmt.Sprintf(`{"type":"roll","revision":%d}`,s.Revision+1))
     reject(f.Turn,fmt.Sprintf(`{"type":"roll","revision":%d}`,s.Revision-1))
     reject(f.Turn,fmt.Sprintf(`{"type":"hold","revision":%d,"index":5,"held":true}`,s.Revision))
     reject(f.Turn,fmt.Sprintf(`{"type":"score","revision":%d,"column":6,"category":"chance"}`,s.Revision))
     reject(f.Turn,fmt.Sprintf(`{"type":"score","revision":%d,"column":0,"category":"chance","score":999}`,s.Revision))
     legal,err:=a.LegalActions(raw,f.Turn);if err!=nil||len(legal)==0{t.Fatal("missing legal actions",err)}
     reject((f.Turn+1)%seats,string(legal[0]))
     for i,c:=range s.Cards[f.Turn]{for k,v:=range c.Cells{if v!=nil{reject(f.Turn,fmt.Sprintf(`{"type":"score","revision":%d,"column":%d,"category":%q}`,s.Revision,i,rsCategories[k]));break}}}
     var selected json.RawMessage
     if s.Rolls>0&&(s.Rolls==3||rng.Intn(3)==0||step%11==0){for _,m:=range legal{var x rsMove;_ = json.Unmarshal(m,&x);if x.Type=="score"{selected=m;break}}}
     if selected==nil{selected=legal[rng.Intn(len(legal))]}
     var move rsMove;if err=json.Unmarshal(selected,&move);err!=nil{t.Fatal(err)}
     next,_,_,_,err:=a.Apply(raw,f.Turn,selected);if err!=nil{t.Fatal(err)}
     replay,_,_,_,err:=a.Apply(raw,f.Turn,selected);if err!=nil||!bytes.Equal(next,replay){t.Fatal("non deterministic replay",err)}
     after,err:=a.decode(next);if err!=nil{t.Fatal(err)}
     v,err:=rsDecode(after);if err!=nil||v.Revision!=s.Revision+1{t.Fatal("revision continuity",err)}
     if move.Type=="roll"{for i,h:=range s.Held{if h&&s.Dice[i]!=v.Dice[i]{t.Fatal("held die changed")}}}
     if move.Type=="score"{scores++;if rsFilled(v.Cards[f.Turn])!=rsFilled(s.Cards[f.Turn])+1{t.Fatal("score mutation")}}
     view,err:=a.View(next,f.Turn);if err!=nil||bytes.Contains(view,[]byte(after.Seed)){t.Fatal("seed leaked",err)}
     raw=next
    }
    t.Logf("RS9 ADVERSARIAL PASS variant=%s seats=%d scores=%d",variant,seats,scores)
   })
  }
 }
}

func TestRS9RandomnessDistribution(t *testing.T){
 const count=120000
 r:=RuleRandom{Seed:[32]byte{81,19},Domain:"rollin-stoned-rs9-statistical"}
 var faces [6]int;var pairs [36]int;prev:=-1
 for i:=0;i<count;i++{n,e:=r.Intn(6);if e!=nil||n>5{t.Fatal(n,e)};faces[n]++;if prev>=0{pairs[prev*6+int(n)]++};prev=int(n)}
 chi:=func(values []int,total int)float64{expected:=float64(total)/float64(len(values));sum:=0.0;for _,n:=range values{d:=float64(n)-expected;sum+=d*d/expected};return sum}
 // Fixed seed makes the statistical regression reproducible. This is a
 // distribution sanity check, not a proof of cryptographic unpredictability.
 a,b:=chi(faces[:],count),chi(pairs[:],count-1)
 if a>30||b>85{t.Fatal("distribution regression",a,b)}
 t.Logf("RS9 RANDOMNESS samples=%d faceChiSquare=%.4f pairChiSquare=%.4f",count,a,b)
}
