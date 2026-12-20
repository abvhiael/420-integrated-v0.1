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

func TestGO3TimedJournalCapacity(t *testing.T){
 a,e:=NewGoRulesAdapter();if e!=nil{t.Fatal(e)}
 raw,e:=a.initial([32]byte{},2);if e!=nil{t.Fatal(e)}
 h:=[]GoAction{{Type:"pass",Actor:1},{Type:"pass",Actor:2},{Type:"confirm-start",Actor:1}}
 for len(h)<goAdapterLimit-1{actor:=2;if (len(h)-3)%2==1{actor=1};h=append(h,GoAction{Type:"confirm-pass",Actor:actor})}
 s,e:=ReplayGo(0,13,0,h);if e!=nil||s.Phase!="confirmation"{t.Fatal(e)}
 f,e:=a.decode(raw);if e!=nil{t.Fatal(e)};f,e=goAdapterFrame(f,s);if e!=nil{t.Fatal(e)};raw,e=a.encode(f);if e!=nil{t.Fatal(e)}
 start:=int64(1000000);raw,e=goFrameWithTiming(a,raw,&goTimedState{Profile:"timed",Remaining:[2]int64{599000,598000},At:start});if e!=nil{t.Fatal(e)}
 actor:=s.ConfirmationTurn-1
 next,turn,terminal,winner,e:=a.applyGoTime(raw,actor,goTimedEvent{At:start+900000,Move:json.RawMessage(`{"type":"confirm-pass"}`)})
 if e!=nil||!terminal||turn!=-1||winner!=nil{t.Fatal("timed capacity",turn,terminal,winner,e)}
 f,e=a.decode(next);if e!=nil{t.Fatal(e)};s,e=goAdapterDecode(f);if e!=nil||s.Reason!="journal-capacity"||len(s.History)!=goAdapterLimit{t.Fatal("terminal replay",e)}
 timing,e:=goTimingFromFrame(f);if e!=nil||timing.Remaining!=[2]int64{599000,598000}||timing.deadline(f.Phase,f.Turn)!=nil{t.Fatal("terminal timing",timing,e)}
 if _,_,_,_,e=a.applyGoTime(next,actor,goTimedEvent{At:start+900001,Move:json.RawMessage(`{"type":"resign"}`)});e==nil{t.Fatal("post-terminal move")}
}

func TestGO3CapacityTimeoutPriority(t *testing.T){
 a,e:=NewGoRulesAdapter();if e!=nil{t.Fatal(e)}
 raw,e:=a.initial([32]byte{},2);if e!=nil{t.Fatal(e)}
 h:=[]GoAction{{Type:"pass",Actor:1},{Type:"pass",Actor:2},{Type:"confirm-start",Actor:1}}
 for len(h)<goAdapterLimit-3{actor:=2;if (len(h)-3)%2==1{actor=1};h=append(h,GoAction{Type:"confirm-pass",Actor:actor})}
 h=append(h,GoAction{Type:"confirm-end",Actor:1},GoAction{Type:"resume",Actor:2})
 s,e:=ReplayGo(0,13,0,h);if e!=nil||len(s.History)!=goAdapterLimit-1||s.Phase!="active"||s.Turn!=1{t.Fatal("active final slot",e)}
 f,e:=a.decode(raw);if e!=nil{t.Fatal(e)};f,e=goAdapterFrame(f,s);if e!=nil{t.Fatal(e)};raw,e=a.encode(f);if e!=nil{t.Fatal(e)}
 at:=int64(1000000);raw,e=goFrameWithTiming(a,raw,&goTimedState{Profile:"timed",Remaining:[2]int64{1000,2000},At:at});if e!=nil{t.Fatal(e)}
 next,turn,terminal,winner,e:=a.applyGoTime(raw,0,goTimedEvent{At:at+1000})
 if e!=nil||!terminal||turn!=-1||winner==nil||*winner!=1{t.Fatal("timeout priority",turn,terminal,winner,e)}
 f,e=a.decode(next);if e!=nil{t.Fatal(e)};s,e=goAdapterDecode(f);if e!=nil||s.Reason!="timeout"||len(s.History)!=goAdapterLimit{t.Fatal("timeout replay",e)}
 timing,e:=goTimingFromFrame(f);if e!=nil||timing.Remaining!=[2]int64{0,2000}||timing.deadline(f.Phase,f.Turn)!=nil{t.Fatal("timeout balances",e)}
}
