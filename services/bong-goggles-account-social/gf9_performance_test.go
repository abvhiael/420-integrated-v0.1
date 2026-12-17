package social
import("testing";"time";"sort";"encoding/json")
func TestGF9BotDecisionLatency(t *testing.T){
 rules:=gfRules{}
 for _,level:=range []string{"easy","medium","hard"}{
  p,e:=NewGoFishBotPolicies().policy(level);if e!=nil{t.Fatal(e)}
  for n:=2;n<=4;n++{
   samples:=[]time.Duration{}
   for seed:=0;seed<8;seed++{
    f,e:=rules.InitialVariant([32]byte{byte(seed),byte(n)},n,"best-of-1",NewRuleBudget(100000));if e!=nil{t.Fatal(e)}
    for step:=0;step<128&&!f.Terminal;step++{
     s,e:=gfDecode(f);if e!=nil{t.Fatal(e)}
     legal:=gfLegal(f,s,f.Turn);moves:=make([]json.RawMessage,len(legal))
     for i,m:=range legal{moves[i],e=json.Marshal(m);if e!=nil{t.Fatal(e)}}
     view,e:=rules.View(f,f.Turn);if e!=nil{t.Fatal(e)}
     start:=time.Now();move,e:=p.ChooseMove(view,level,moves,NewRuleBudget(100000));samples=append(samples,time.Since(start));if e!=nil{t.Fatal(level,e)}
     f,e=rules.Step(f,f.Turn,move,NewRuleBudget(100000));if e!=nil{t.Fatal(e)}
    }
   }
   if len(samples)<100{t.Fatal("insufficient decisions")};sort.Slice(samples,func(i,j int)bool{return samples[i]<samples[j]});p95:=samples[(95*len(samples)+99)/100-1];t.Logf("GF9 BOT PASS level=%s seats=%d samples=%d p95=%s",level,n,len(samples),p95);if p95>=250*time.Millisecond{t.Fatal("decision p95",p95)}
  }
 }
}
