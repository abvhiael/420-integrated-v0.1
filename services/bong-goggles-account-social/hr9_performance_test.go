package social

import (
 "bytes"
 "encoding/json"
 "sort"
 "testing"
 "time"
)

// Measure complete paired adapter decisions including verified preparation;
// separately check policy latency against the unchanged production budget.
func TestHR9BotDecisionLatency(t *testing.T){
 a,e:=NewHeartsRulesAdapter();if e!=nil{t.Fatal(e)}
 for _,level:=range []string{"easy","medium","hard"}{
  policy,e:=NewHeartsBotPolicies().policy(level);if e!=nil{t.Fatal(e)}
  limit,deadline,e:=botLimits(level);if e!=nil{t.Fatal(e)}
  samples:=[]time.Duration{};passes:=0
  for seed:=0;seed<4;seed++{
   raw,e:=a.initialConfigured([32]byte{byte(seed),42},4,"");if e!=nil{t.Fatal(e)}
   for step:=0;step<115;step++{
    f,e:=a.decode(raw);if e!=nil{t.Fatal(e)};if f.Terminal{break}
    legal,e:=a.LegalActions(raw,f.Turn);if e!=nil{t.Fatal(e)}
    if f.Phase=="pass"{if len(legal)!=286{t.Fatal("pass enumeration")};passes++}
    start:=time.Now();move,e:=a.ChooseMoveBounded(raw,f.Turn,level,policy,limit,start.Add(deadline));samples=append(samples,time.Since(start))
    if e!=nil{t.Fatal("bounded decision",level,e)}
    found:=false;for _,candidate:=range legal{if bytes.Equal(candidate,move){found=true;break}};if !found{t.Fatal("illegal choice")}
    next,_,_,_,e:=a.Apply(raw,f.Turn,json.RawMessage(move));if e!=nil{t.Fatal(e)};raw=next
   }
  }
  if len(samples)<400||passes<32{t.Fatal("insufficient decision samples",len(samples),passes)}
  sort.Slice(samples,func(i,j int)bool{return samples[i]<samples[j]});p95:=samples[(95*len(samples)+99)/100-1]
  t.Logf("HR9 BOT PASS level=%s samples=%d passSamples=%d p95=%s max=%s",level,len(samples),passes,p95,samples[len(samples)-1])
  if p95>=250*time.Millisecond{t.Fatal("end-to-end bot p95",p95)}
 }
}
