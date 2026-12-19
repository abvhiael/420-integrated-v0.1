package social

import("testing";"encoding/json";"bytes")

func TestGO3AuthoritativeClock(t *testing.T){
 a,e:=NewGoRulesAdapter();if e!=nil{t.Fatal(e)}
 raw,e:=a.initial([32]byte{},2);if e!=nil{t.Fatal(e)}
 start:=int64(1000000)
 raw,e=goFrameWithTiming(a,raw,&goTimedState{Profile:"timed",Remaining:[2]int64{600000,600000},At:start});if e!=nil{t.Fatal(e)}
 genesis:=raw
 trace:=[]RuleTrace{}
 step:=func(seat int,at int64,move string){
  t.Helper();event:=goTimedEvent{At:at,Move:json.RawMessage(move)}
  next,_,_,_,e:=a.applyGoTime(raw,seat,event);if e!=nil{t.Fatal(move,e)}
  action,_:=json.Marshal(event);trace=append(trace,RuleTrace{Sequence:int64(len(trace)+2),Seat:seat,Action:action,BeforeHash:RuleHash(raw),AfterHash:RuleHash(next)});raw=next
 }
 check:=func(phase string,balance [2]int64){
  t.Helper();f,e:=a.decode(raw);if e!=nil{t.Fatal(e)};clock,e:=goTimingFromFrame(f)
  if e!=nil||clock==nil||clock.Remaining!=balance||f.Phase!=phase{t.Fatal(f.Phase,clock,e)}
  if (clock.deadline(f.Phase,f.Turn)!=nil)!=(phase=="active"){t.Fatal("deadline mismatch")}
 }
 if _,_,_,_,e=a.applyGoTime(raw,0,goTimedEvent{At:start-1,Move:json.RawMessage(`{"type":"pass"}`)});e==nil{t.Fatal("backwards clock")}
 if _,_,_,_,e=a.Apply(raw,0,json.RawMessage(`{"type":"pass","elapsed":0}`));e==nil{t.Fatal("client elapsed")}
 if _,_,_,_,e=a.Apply(raw,0,json.RawMessage(`{"type":"timeout"}`));e==nil{t.Fatal("client timeout")}
 if _,_,_,_,e=a.Apply(raw,0,json.RawMessage(`{"type":"pass"}`));e==nil{t.Fatal("timed adapter bypass")}
 bad,e:=a.decode(raw);if e!=nil{t.Fatal(e)};bad.Data=bytes.Replace(bad.Data,[]byte(`[600000,600000]`),[]byte(`[600000,600000,1]`),1);forged,_:=json.Marshal(bad);if a.ValidateSaved(forged)==nil{t.Fatal("extra clock balance accepted")}
 step(0,start+1000,`{"type":"pass"}`)
 step(1,start+3000,`{"type":"pass"}`)
 check("scoring",[2]int64{599000,598000})
 step(0,start+900000,`{"type":"confirm-start"}`)
 step(1,start+1000000,`{"type":"confirm-pass"}`)
 step(0,start+1100000,`{"type":"confirm-end"}`)
 step(1,start+1200000,`{"type":"resume"}`)
 check("active",[2]int64{599000,598000})
 if _,_,_,_,e=a.applyGoTime(raw,0,goTimedEvent{At:start+1200001});e==nil{t.Fatal("early timeout")}
 step(0,start+1799000,"")
 check("finished",[2]int64{0,598000})
 f,e:=a.decode(raw);if e!=nil||f.Winner==nil||*f.Winner!=1{t.Fatal("timeout winner",e)}
 s,e:=goAdapterDecode(f);if e!=nil||s.Reason!="timeout"{t.Fatal("timeout reason",e)}
 replay,e:=a.replayFromVerified(genesis,1,trace);if e!=nil||!bytes.Equal(raw,replay){t.Fatal("cold replay",e)}
 trace[0].Action=json.RawMessage(`{"at":1000001,"move":{"type":"pass"}}`)
 if _,e=a.replayFromVerified(genesis,1,trace);e==nil{t.Fatal("tampered clock journal")}
}
