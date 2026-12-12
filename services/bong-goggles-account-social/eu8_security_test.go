package social

import (
 "encoding/json"
 "bytes"
 "testing"
 "reflect"
 "time"
)

func TestEU8AdversarialRules(t *testing.T) {
 rules:=euchreRules{}
 for seed:=0;seed<32;seed++ {
  f:=euTestFrame(t,byte(seed))
  for step:=0;step<80&&!f.Terminal;step++ {
   s:=euTestState(t,f)
   for seat:=0;seat<4;seat++ {
    raw,e:=rules.View(f,seat);if e!=nil{t.Fatal(e)}
    var obj map[string]json.RawMessage
    if e=json.Unmarshal(raw,&obj);e!=nil{t.Fatal(e)}
    allowed:=map[string]bool{"seat":true,"team":true,"teams":true,"round":true,"revision":true,"dealer":true,"turn":true,"phase":true,"hand":true,"handCounts":true,"upcard":true,"trump":true,"maker":true,"alone":true,"trick":true,"completed":true,"tricks":true,"scores":true,"legal":true,"target":true,"winner":true}
    if len(obj)!=len(allowed){t.Fatal("unexpected projection shape")}
    for k:=range obj{if !allowed[k]{t.Fatal("private field exposed",k)}}
    var hand []string; if json.Unmarshal(obj["hand"],&hand)!=nil||!reflect.DeepEqual(hand,append([]string{},s.Hands[seat]...)){t.Fatal("seat isolation")}
    visible:=map[string]bool{};for _,c:=range hand{visible[c]=true};for _,p:=range s.Trick{visible[p.Card]=true};for _,tr:=range s.Completed{for _,p:=range tr{visible[p.Card]=true}}
    var up string;_ = json.Unmarshal(obj["upcard"],&up);visible[up]=true
    for _,c:=range EuchreDeck(){if !visible[c]&&bytes.Contains(raw,[]byte("\""+c+"\"")){t.Fatal("unseen card leaked")}}
    if seat!=s.Turn {var moves []euMove;_ = json.Unmarshal(obj["legal"],&moves);if len(moves)!=0{t.Fatal("unauthorized legal moves")}}
   }
   legal:=euMoves(s,s.Turn);if len(legal)==0{t.Fatal("missing legal action")}
   m:=legal[0];if s.Phase=="bid-first"{m=legal[1]}
   reject:=func(seat int,move euMove){t.Helper();raw,_:=json.Marshal(move);got,e:=rules.Step(f,seat,raw,NewRuleBudget(100000));if e==nil||!reflect.DeepEqual(got,f){t.Fatal("invalid transition changed state",move.Type)}}
   reject((s.Turn+1)%4,m)
   stale:=m;stale.Revision++;reject(s.Turn,stale)
   reject(s.Turn,euMove{Type:"call",Revision:s.Revision,Suit:"forged"})
   if s.Phase=="play"||s.Phase=="discard" {
    for _,card:=range EuchreDeck(){candidate:=euMove{Type:m.Type,Revision:s.Revision,Card:card};ok:=false;for _,l:=range legal{if l==candidate{ok=true}};if !ok{reject(s.Turn,candidate)}}
   }
   raw,_:=json.Marshal(m);if _,e:=rules.Step(f,s.Turn,raw,NewRuleBudget(1));e==nil{t.Fatal("budget bypass")}
   next:=euTestStep(t,f,m)
   if !next.Terminal{if _,e:=rules.Step(next,next.Turn,raw,NewRuleBudget(100000));e==nil{t.Fatal("replayed transition accepted")}}
   f=next
  }
 }
}
func TestEU8BotIsolationAndBudget(t *testing.T){
 a,e:=NewEuchreRulesAdapter();if e!=nil{t.Fatal(e)}
 raw,e:=a.initial([32]byte{42},4);if e!=nil{t.Fatal(e)}
 f,e:=a.decode(raw);if e!=nil{t.Fatal(e)}
 for _,level:=range []string{"easy","medium","hard"}{
  p,e:=NewEuchreBotPolicies().policy(level);if e!=nil{t.Fatal(e)}
  if _,e=a.ChooseMoveBounded(raw,f.Turn,level,p,1,time.Now().Add(time.Second));e==nil{t.Fatal("bot budget bypass")}
  if _,e=a.ChooseMoveBounded(raw,(f.Turn+1)%4,level,p,100000,time.Now().Add(time.Second));e==nil{t.Fatal("bot seat bypass")}
 }
}
