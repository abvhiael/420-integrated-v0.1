package social

import (
 "bytes"
 "encoding/json"
 "testing"
 fh "github.com/420integrated/420-integrated/packages/fivehundred"
)
func TestFH05AdapterReplayAndInformationBoundary(t *testing.T){
 a,e:=NewFiveHundredRulesAdapter();if e!=nil{t.Fatal(e)};p:=NewFiveHundredBotPolicies()
 if classicSeatsValid(FiveHundredGameID,3)||!classicSeatsValid(FiveHundredGameID,4){t.Fatal("four seats only")}
 for i,level:=range []string{"easy","medium","hard"}{
  var seed [32]byte;seed[0]=byte(17+i)
  state,e:=a.initial(seed,4);if e!=nil{t.Fatal(e)};trace:=[]RuleTrace{}
  for step:=0;step<2500;step++{
   f,e:=a.decode(state);if e!=nil{t.Fatal(e)};if f.Terminal{if f.Winner==nil||f.Scores[*f.Winner]<1000{t.Fatal("invalid terminal")};break}
   for seat:=0;seat<4;seat++{view,e:=a.View(state,seat);if e!=nil{t.Fatal(e)};var v map[string]json.RawMessage;_ =json.Unmarshal(view,&v);for _,k:=range []string{"seed","hands","kitty","discards"}{if _,ok:=v[k];ok{t.Fatal("private field",k)}};if seat!=f.Turn&&(!bytes.Equal(v["legalCards"],[]byte("[]"))||!bytes.Equal(v["legalBids"],[]byte("[]"))){t.Fatal("nonturn legal list")}}
   policy,_:=p.policy(level);move,e:=a.ChooseMove(state,f.Turn,level,policy);if e!=nil{t.Fatalf("%s %s %v",level,f.Phase,e)}
   if _,_,_,_,e=a.Apply(state,(f.Turn+1)%4,move);e==nil{t.Fatal("foreign seat")}
   next,_,_,_,e:=a.Apply(state,f.Turn,move);if e!=nil{t.Fatal(e)}
   trace=append(trace,RuleTrace{Sequence:int64(step+2),Seat:f.Turn,Action:move,BeforeHash:RuleHash(state),AfterHash:RuleHash(next)});state=next
  }
  f,e:=a.decode(state);if e!=nil||!f.Terminal{t.Fatal("match incomplete",level,e)};replayed,e:=a.Replay(seed,4,trace);if e!=nil||!bytes.Equal(replayed,state){t.Fatal("replay mismatch",e)}
  t.Logf("FH05 AI PASS level=%s commands=%d scores=%v",level,len(trace),f.Scores)
 }
}
func TestFH05SubmittedDiscardValidation(t *testing.T){
 a,e:=NewFiveHundredRulesAdapter();if e!=nil{t.Fatal(e)};var seed [32]byte;seed[0]=51;raw,e:=a.initial(seed,4);if e!=nil{t.Fatal(e)}
 for i:=0;i<4;i++{f,e:=a.decode(raw);if e!=nil{t.Fatal(e)};m,e:=fhRestore(f);if e!=nil{t.Fatal(e)};s:=m.Snapshot();bid:="pass";if i==0{bid="6-spades"};cmd,_:=json.Marshal(fh.Command{Kind:"bid",Version:s.Version,Seat:s.Turn,Contract:bid});raw,_,_,_,e=a.Apply(raw,s.Turn,cmd);if e!=nil{t.Fatal(e)}}
 f,e:=a.decode(raw);if e!=nil{t.Fatal(e)};m,e:=fhRestore(f);if e!=nil{t.Fatal(e)};s:=m.Snapshot();h:=s.Hands[s.Turn]
 good:=fh.Command{Kind:"discard",Version:s.Version,Seat:s.Turn,Cards:h[10:16]}
 for _,bad:=range []fh.Command{{Kind:"discard",Version:s.Version,Seat:s.Turn,Cards:[]string{h[0],h[0],h[1],h[2],h[3],h[4]}},{Kind:"discard",Version:s.Version+1,Seat:s.Turn,Cards:h[:6]},{Kind:"discard",Version:s.Version,Seat:(s.Turn+1)%4,Cards:h[:6]}}{b,_:=json.Marshal(bad);if _,_,_,_,e=a.Apply(raw,s.Turn,b);e==nil{t.Fatal("invalid discard accepted")}}
 b,_:=json.Marshal(good);if _,_,_,_,e=a.Apply(raw,s.Turn,b);e!=nil{t.Fatal("arbitrary legal six-card subset rejected",e)}
}
