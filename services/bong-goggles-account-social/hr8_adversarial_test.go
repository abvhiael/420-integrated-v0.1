package social

import(
 "bytes"
 "encoding/json"
 "reflect"
 "testing"
 "time"
)
func TestHR8AdversarialRules(t *testing.T){
 rules:=hrRules{}
 for seed:=0;seed<12;seed++{
  f,e:=rules.Initial([32]byte{byte(seed)},4,NewRuleBudget(100000));if e!=nil{t.Fatal(e)}
  for step:=0;step<115&&!f.Terminal;step++{
   state,e:=hrDecode(f);if e!=nil{t.Fatal(e)}
   for seat:=0;seat<4;seat++{
    raw,e:=rules.View(f,seat);if e!=nil{t.Fatal(e)}
    var obj map[string]json.RawMessage;if e=json.Unmarshal(raw,&obj);e!=nil{t.Fatal(e)}
    keys:=[]string{"seat","players","revision","round","phase","turn","target","direction","hand","sizes","passed","trick","lastTrick","trickCount","broken","scores","history","legalCards","winner"}
    if len(obj)!=len(keys){t.Fatal("projection shape")};for _,k:=range keys{if _,ok:=obj[k];!ok{t.Fatal("missing",k)}}
    var hand []string;if e=json.Unmarshal(obj["hand"],&hand);e!=nil||!reflect.DeepEqual(hand,state.Hands[seat]){t.Fatal("private hand",e)}
    for i,cards:=range state.Hands{if i!=seat{for _,c:=range cards{if bytes.Contains(raw,[]byte("\""+c+"\"")){t.Fatal("opponent card leaked",c)}}}}
   }
   legal:=hrLegal(f,state,f.Turn);if len(legal)==0{t.Fatal("legal")}
   move:=legal[step%len(legal)];raw,_:=json.Marshal(move)
   reject:=func(seat int,action []byte){t.Helper();got,e:=rules.Step(f,seat,action,NewRuleBudget(100000));if e==nil||!reflect.DeepEqual(got,f){t.Fatal("invalid move accepted",string(action))}}
   reject((f.Turn+1)%4,raw);reject(-1,raw);reject(4,raw)
   stale:=move;stale.Revision++;b,_:=json.Marshal(stale);reject(f.Turn,b)
   for _,key:=range []string{"seed","hands","passes","scores","winner","target","dealer","seat"}{var obj map[string]any;_ = json.Unmarshal(raw,&obj);obj[key]=1;b,_:=json.Marshal(obj);reject(f.Turn,b)}
   if move.Type=="pass"{bad:=move;bad.Cards=[]string{move.Cards[0],move.Cards[0],move.Cards[2]};b,_:=json.Marshal(bad);reject(f.Turn,b);for _,c:=range state.Hands[(f.Turn+1)%4]{bad.Cards=[]string{move.Cards[0],move.Cards[1],c};b,_=json.Marshal(bad);reject(f.Turn,b);break}}
   if move.Type=="play"{for _,c:=range hrDeck(){if hrHas(hrPlayable(f,state,f.Turn),c){continue};bad:=move;bad.Card=c;b,_:=json.Marshal(bad);reject(f.Turn,b)}}
   if _,e=rules.Step(f,f.Turn,raw,NewRuleBudget(1));e==nil{t.Fatal("budget bypass")}
   next,e:=rules.Step(f,f.Turn,raw,NewRuleBudget(100000));if e!=nil{t.Fatal(e)}
   if _,e=rules.Step(next,f.Turn,raw,NewRuleBudget(100000));e==nil{t.Fatal("replay")}
   f=next
  }
 }
}
func TestHR8BotIsolationAndBudget(t *testing.T){
 a,e:=NewHeartsRulesAdapter();if e!=nil{t.Fatal(e)}
 raw,e:=a.initialConfigured([32]byte{42},4,"");if e!=nil{t.Fatal(e)}
 f,e:=a.decode(raw);if e!=nil{t.Fatal(e)}
 for _,level:=range []string{"easy","medium","hard"}{
  p,e:=NewHeartsBotPolicies().policy(level);if e!=nil{t.Fatal(e)}
  if _,e=a.ChooseMoveBounded(raw,f.Turn,level,p,1,time.Now().Add(time.Second));e==nil{t.Fatal("bot budget bypass")}
  if _,e=a.ChooseMoveBounded(raw,(f.Turn+1)%4,level,p,100000,time.Now().Add(time.Second));e==nil{t.Fatal("bot seat bypass")}
  if _,e=a.ChooseMoveBounded(raw,f.Turn,level,p,100000,time.Now().Add(-time.Second));e==nil{t.Fatal("expired bot deadline")}
 }
}
func TestHR8SnapshotTampering(t *testing.T){
 a,e:=NewHeartsRulesAdapter();if e!=nil{t.Fatal(e)}
 raw,e:=a.initialConfigured([32]byte{5},4,"");if e!=nil{t.Fatal(e)}
 f,e:=a.decode(raw);if e!=nil{t.Fatal(e)}
 for _,mutate:=range []func(*RuleFrame,*hrState){
  func(f *RuleFrame,s *hrState){s.Hands[0][0]=s.Hands[1][0]},
  func(f *RuleFrame,s *hrState){f.Scores[0]=1},
  func(f *RuleFrame,s *hrState){s.Broken=true},
  func(f *RuleFrame,s *hrState){s.Revision=50},
  func(f *RuleFrame,s *hrState){s.Dealer=0;f.Turn=1},
  func(f *RuleFrame,s *hrState){s.Passes[0]=[]string{s.Hands[1][0],s.Hands[1][1],s.Hands[1][2]}},
  func(f *RuleFrame,s *hrState){f.Variant="forged"},
 }{
  copy:=cloneRuleFrame(f);state,e:=hrDecode(copy);if e!=nil{t.Fatal(e)};mutate(&copy,&state);copy.Data,_=json.Marshal(state);bad,_:=json.Marshal(copy);if a.ValidateSaved(bad)==nil{t.Fatal("tampered frame accepted",string(bad))}
 }
 legal,e:=a.LegalActions(raw,f.Turn);if e!=nil{t.Fatal(e)}
 for _,bad:=range []string{`{"type":"pass","type":"pass","revision":0,"cards":[]}`,`{"type":"pass","revision":0,"cards":[],"seed":1}`,`null`,`[]`,string(legal[0])+"{}"}{if _,_,_,_,e=a.Apply(raw,f.Turn,json.RawMessage(bad));e==nil{t.Fatal("malformed action accepted")}}
}
