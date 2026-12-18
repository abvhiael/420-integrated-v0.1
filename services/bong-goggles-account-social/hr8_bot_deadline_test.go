package social

import (
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "testing"
 "time"
)

// Exercise all 286 pass candidates with actual per-level production limits.
// Repeated full deterministic adapter decisions must retain legal membership.
func TestHR8HeartsBotDeadline(t *testing.T){
 a,e:=NewHeartsRulesAdapter();if e!=nil{t.Fatal(e)}
 for seed:=0;seed<8;seed++{
  raw,e:=a.initialConfigured([32]byte{byte(seed)},4,"");if e!=nil{t.Fatal(e)}
  f,e:=a.decode(raw);if e!=nil{t.Fatal(e)}
  legal,e:=a.LegalActions(raw,f.Turn);if e!=nil||len(legal)!=286{t.Fatal("pass enumeration",len(legal),e)}
  for _,level:=range []string{"easy","medium","hard"}{
   p,e:=NewHeartsBotPolicies().policy(level);if e!=nil{t.Fatal(e)}
   limit,duration,e:=botLimits(level);if e!=nil{t.Fatal(e)}
   want,e:=a.ChooseMove(raw,f.Turn,level,p);if e!=nil{t.Fatal(e)}
   got,e:=a.ChooseMoveBounded(raw,f.Turn,level,p,limit,time.Now().Add(duration));if e!=nil||!bytes.Equal(got,want){t.Fatal("bounded choice",seed,level,e)}
   if _,_,_,_,e=a.Apply(raw,f.Turn,got);e!=nil{t.Fatal("authoritative apply",e)}
   if _,e=a.ChooseMoveBounded(raw,f.Turn,level,p,1,time.Now().Add(duration));e==nil{t.Fatal("budget bypass")}
   if _,e=a.ChooseMoveBounded(raw,f.Turn,level,p,limit,time.Now().Add(-time.Second));!errors.Is(e,errBotDecisionDeadline){t.Fatal("expired deadline",e)}
   ctx,cancel:=context.WithCancel(context.Background());cancel()
   if _,e=a.chooseMoveBoundedContext(ctx,raw,f.Turn,level,p,limit,time.Now().Add(duration));!errors.Is(e,context.Canceled){t.Fatal("cancel bypass",e)}
  }
 }
}
func TestHR8HeartsBotCanonicalPolicyParity(t *testing.T){
 a,e:=NewHeartsRulesAdapter();if e!=nil{t.Fatal(e)}
 raw,e:=a.initialConfigured([32]byte{91},4,"");if e!=nil{t.Fatal(e)}
 f,e:=a.decode(raw);if e!=nil{t.Fatal(e)}
 for step:=0;step<57;step++{
  legal,e:=a.LegalActions(raw,f.Turn);if e!=nil{t.Fatal(e)}
  for _,level:=range []string{"easy","medium","hard"}{
   p,e:=NewHeartsBotPolicies().policy(level);if e!=nil{t.Fatal(e)}
   move,e:=a.ChooseMove(raw,f.Turn,level,p);if e!=nil{t.Fatal(e)}
   found:=false;for _,item:=range legal{if bytes.Equal(item,move){found=true}}
   if !found{t.Fatal("illegal policy output")}
  }
  next,_,_,_,e:=a.Apply(raw,f.Turn,json.RawMessage(legal[0]));if e!=nil{t.Fatal(e)}
  raw=next;f,e=a.decode(raw);if e!=nil{t.Fatal(e)}
  if f.Terminal{break}
 }
}
