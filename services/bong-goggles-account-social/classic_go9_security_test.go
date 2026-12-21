package social
import("encoding/json";"testing";"time";"reflect")
func TestGO9NewCommandBoundary(t *testing.T){
 a,e:=NewGoRulesAdapter();if e!=nil{t.Fatal(e)};raw,e:=a.initial([32]byte{},2);if e!=nil{t.Fatal(e)}
 for _,bad:=range []string{`{"type":"place","Type":"pass","point":180}`,`{"Type":"pass"}`,`{"type":"place","point":180,"POINT":181}`,`{"type":"pass","point":null}`,`{"type":"pass","type":"pass"}`,`{"type":"place","point":-1}`,`{"type":"place","point":361}`,`{"type":"timeout"}`,`{"type":"place","point":180,"actor":2}`,`{"type":"pass","scores":[100,0]}`,`{"type":"pass","elapsed":100}`,`{"type":"pass","board":[]}`,`{"type":"pass","clock":100}`,`null`,`[]`}{
  if goValidateNewCommand(raw,a,0,json.RawMessage(bad))==nil{t.Fatal("accepted",bad)}
 }
 if e=goValidateNewCommand(raw,a,0,json.RawMessage(`{"type":"place","point":180}`));e!=nil{t.Fatal(e)}
 for _,seat:=range []int{0,1,0}{action:=`{"type":"pass"}`;if seat==0{f,e:=a.decode(raw);if e!=nil{t.Fatal(e)};if f.Phase=="scoring"{action=`{"type":"accept"}`}};raw,_,_,_,e=a.Apply(raw,seat,json.RawMessage(action));if e!=nil{t.Fatal(e)}}
 if goValidateNewCommand(raw,a,0,json.RawMessage(`{"type":"accept"}`))==nil{t.Fatal("fresh duplicate consent")}
 if e=goValidateNewCommand(raw,a,1,json.RawMessage(`{"type":"accept"}`));e!=nil{t.Fatal("second consent",e)}
}
func TestGO9BotResourceBoundary(t *testing.T){
 s,e:=NewGoState(0,13,0);if e!=nil{t.Fatal(e)};before:=append([]int(nil),s.Board...)
 for _,level:=range []string{"easy","medium","hard"}{t.Run(level,func(t *testing.T){
  cfg,_:=goBotLevel(level);b:=NewRuleBudget(cfg.work);start:=time.Now();m,e:=goBotChoose(go4View(s),level,321,b);if e!=nil||b.spent>cfg.work||time.Since(start)>2*time.Second{t.Fatal("decision budget",m,e,b.spent)}
  if _,e=goBotChoose(go4View(s),level,321,NewRuleBudget(1));e==nil{t.Fatal("budget bypass")}
  if !reflect.DeepEqual(before,s.Board){t.Fatal("AI mutated board")}
  t.Logf("level=%s work=%d cap=%d",level,b.spent,cfg.work)
 })}
}
