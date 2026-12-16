package social

import (
 "bytes"
 "encoding/json"
 "reflect"
 "testing"
 "time"
)

func TestGF8AdversarialRules(t *testing.T){
 rules:=gfRules{}
 for n:=2;n<=4;n++{for seed:=0;seed<16;seed++{
  f,e:=rules.InitialVariant([32]byte{byte(seed),byte(n)},n,"best-of-3",NewRuleBudget(100000));if e!=nil{t.Fatal(e)}
  for step:=0;step<80&&!f.Terminal;step++{
   s,e:=gfDecode(f);if e!=nil{t.Fatal(e)}
   for seat:=0;seat<n;seat++{
    raw,e:=rules.View(f,seat);if e!=nil{t.Fatal(e)}
    var obj map[string]json.RawMessage;if e=json.Unmarshal(raw,&obj);e!=nil{t.Fatal(e)}
    allowed:=map[string]bool{"seat":true,"variant":true,"players":true,"revision":true,"game":true,"bestOf":true,"phase":true,"betweenGames":true,"turn":true,"hand":true,"sizes":true,"books":true,"pondCount":true,"scores":true,"wins":true,"winner":true}
    if len(obj)!=len(allowed){t.Fatal("projection shape")}
    for k:=range obj{if !allowed[k]{t.Fatal("unexpected field",k)}}
    var hand []string;if e=json.Unmarshal(obj["hand"],&hand);e!=nil||!reflect.DeepEqual(hand,s.Hands[seat]){t.Fatal("private hand mismatch",e)}
    for i,cards:=range s.Hands{if i!=seat{for _,c:=range cards{if bytes.Contains(raw,[]byte("\""+c+"\"")){t.Fatal("opponent card leaked")}}}}
    for _,c:=range s.Pond{if bytes.Contains(raw,[]byte("\""+c+"\"")){t.Fatal("Pond card leaked")}}
   }
   legal:=gfLegal(f,s,f.Turn);if len(legal)==0{t.Fatal("missing legal move")}
   m:=legal[step%len(legal)];raw,_:=json.Marshal(m)
   reject:=func(seat int,b []byte){t.Helper();got,e:=rules.Step(f,seat,b,NewRuleBudget(100000));if e==nil||!reflect.DeepEqual(got,f){t.Fatal("illegal action mutated state")}}
   reject((f.Turn+1)%n,raw)
   invalid:=m;invalid.Revision++;b,_:=json.Marshal(invalid);reject(f.Turn,b)
   for _,field:=range []string{"seed","pond","hands","books","winner","scores","computer"}{var o map[string]any;_ = json.Unmarshal(raw,&o);o[field]=1;b,_=json.Marshal(o);reject(f.Turn,b)}
   if m.Type=="ask"{for _,rank:=range append(append([]string{},gfRanks...),"impossible"){if gfHas(s.Hands[f.Turn],rank){continue};bad:=m;bad.Rank=rank;b,_=json.Marshal(bad);reject(f.Turn,b)}
    for _,target:=range []int{-1,f.Turn,n}{bad:=m;bad.Target=&target;b,_=json.Marshal(bad);reject(f.Turn,b)}
   }
   next,e:=rules.Step(f,f.Turn,raw,NewRuleBudget(100000));if e!=nil{t.Fatal(e)}
   if _,e=rules.Step(next,f.Turn,raw,NewRuleBudget(100000));e==nil{t.Fatal("replayed transition")}
   f=next
  }
 }}
}
func TestGF8BotIsolationAndBudget(t *testing.T){
 a,e:=NewGoFishRulesAdapter();if e!=nil{t.Fatal(e)}
 raw,e:=a.initialConfigured([32]byte{42},4,"best-of-1");if e!=nil{t.Fatal(e)}
 f,e:=a.decode(raw);if e!=nil{t.Fatal(e)}
 for _,level:=range []string{"easy","medium","hard"}{
  p,e:=NewGoFishBotPolicies().policy(level);if e!=nil{t.Fatal(e)}
  if _,e=a.ChooseMoveBounded(raw,f.Turn,level,p,1,time.Now().Add(time.Second));e==nil{t.Fatal("bot budget bypass")}
  if _,e=a.ChooseMoveBounded(raw,(f.Turn+1)%4,level,p,100000,time.Now().Add(time.Second));e==nil{t.Fatal("bot seat bypass")}
 }
}
