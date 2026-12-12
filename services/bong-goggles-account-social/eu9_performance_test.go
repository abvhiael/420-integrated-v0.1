package social

import (
 "testing"
 "time"
 "sort"
)
func TestEU9BotMatchPerformance(t *testing.T){
 a,e:=NewEuchreRulesAdapter();if e!=nil{t.Fatal(e)}
 for i,level:=range []string{"easy","medium","hard"}{
  result,e:=QualifyBotMatch(a,[32]byte{byte(i+11)},[]string{level,level,level,level},NewEuchreBotPolicies());if e!=nil{t.Fatal(level,e)}
  if len(result.Trace)==0||result.Winner==nil{t.Fatal("incomplete match",level)}
  t.Logf("EU9 complete authoritative %s match actions=%d",level,len(result.Trace))
 }
}
func TestEU9RulesProcessing(t *testing.T){
 var samples []time.Duration
 suits:=map[string]bool{};phases:=map[string]bool{};alone:=map[bool]bool{};outcomes:=map[int]bool{}
 for seed:=0;seed<24;seed++{
  f:=euTestFrame(t,byte(seed))
  for step:=0;step<2000&&!f.Terminal;step++{
   s:=euTestState(t,f);phases[s.Phase]=true
   legal:=euMoves(s,s.Turn);m:=legal[(seed+step)%len(legal)]
   if s.Phase=="bid-first"&&seed%2==0{m=legal[0]}
   if m.Type=="call"{suits[m.Suit]=true;alone[m.Alone]=true}
   start:=time.Now();next:=euTestStep(t,f,m);samples=append(samples,time.Since(start))
   if next.Phase=="hand-over"||next.Phase=="finished"{for i:=range next.Scores{d:=next.Scores[i]-f.Scores[i];if d>0{outcomes[int(d)]=true}}}
   f=next
  }
  if !f.Terminal{t.Fatal("incomplete seeded match",seed)}
 }
 sort.Slice(samples,func(i,j int)bool{return samples[i]<samples[j]})
 p95:=samples[(95*len(samples)+99)/100-1];if p95>250*time.Millisecond{t.Fatal("rules processing p95",p95)}
 if len(suits)!=4||!phases["bid-first"]||!phases["bid-second"]||len(alone)!=2{t.Fatal("coverage",suits,phases,alone)}
 t.Logf("EU9 rules samples=%d p95=%s scoring increments=%v",len(samples),p95,outcomes)
}
