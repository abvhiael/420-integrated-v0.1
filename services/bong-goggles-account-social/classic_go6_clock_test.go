package social
import ("testing";"encoding/json";"reflect")
func TestGO6ByoYomiBoundaries(t *testing.T){
 const at int64=1700000000000
 for _,profile:=range []string{"10+5x30","30+5x30","5+3x60"}{
  clock,e:=goInitialTiming(profile,at);if e!=nil{t.Fatal(e)};main,_:=goClockForProfile(profile);n,period:=goOvertimeProfile(profile)
  if clock.available(0)!=main+int64(n)*period||clock.deadline("scoring",0)!=nil{t.Fatal("initial deadline")}
  old:=*clock;if !clock.consume(0,main+period-1)||clock.Remaining[0]!=0||clock.Periods[0]!=n||old.Periods[0]!=n{t.Fatal("first period must survive")}
  if !clock.consume(0,period)||clock.Periods[0]!=n-1||clock.Periods[1]!=n||old.Periods[0]!=n{t.Fatal("exact boundary or alias")}
  if !clock.consume(0,int64(n-2)*period+period-1)||clock.Periods[0]!=1{t.Fatal("last period")}
  if clock.consume(0,period)||clock.deadline("active",0).UnixMilli()!=at+period{t.Fatal("terminal equality")}
  if !clock.consume(0,period-1)||clock.Periods[0]!=1{t.Fatal("period reset")}
 }
 old,_:=goInitialTiming("timed",at);raw,_:=json.Marshal(old);if string(raw)!="{\"profile\":\"timed\",\"remaining\":[600000,600000],\"at\":1700000000000}"{t.Fatal("legacy encoding",string(raw))}
}
func TestGO6ByoYomiAdapter(t *testing.T){
 adapter,e:=NewGoRulesAdapter();if e!=nil{t.Fatal(e)}
 room:=ClassicRoom{GameID:"go",SeatCount:2,Format:"handicap-2"}
 seats:=[]ClassicSeat{{Index:0,Controller:"human",Subject:"10000000-1111-4111-8111-111111111111"},{Index:1,Controller:"human",Subject:"20000000-2222-4222-8222-222222222222"}}
 raw,turn,e:=adapter.InitialWithSeed([32]byte{1},room,seats);if e!=nil||turn!=1{t.Fatal(turn,e)}
 const at int64=1700000000000;clock,_:=goInitialTiming("10+5x30",at);raw,e=goFrameWithTiming(adapter,raw,clock);if e!=nil{t.Fatal(e)}
 move:=func(seat int,at int64,m string){t.Helper();next,_,_,_,err:=adapter.applyGoTime(raw,seat,goTimedEvent{At:at,Move:json.RawMessage(m)});if err!=nil{t.Fatal(err)};raw=next}
 move(1,at+630001,`{"type":"pass"}`);move(0,at+630101,`{"type":"pass"}`)
 frame,e:=adapter.decode(raw);if e!=nil||frame.Phase!="scoring"{t.Fatal(frame.Phase,e)}
 paused,e:=goTimingFromFrame(frame);if e!=nil||paused.Periods[1]!=4||paused.Remaining[1]!=0||paused.deadline(frame.Phase,0)!=nil{t.Fatal(paused,e)}
 move(0,at+700000,`{"type":"resume"}`);frame,e=adapter.decode(raw);if e!=nil||frame.Phase!="active"{t.Fatal(e)}
 resumed,e:=goTimingFromFrame(frame);if e!=nil||!reflect.DeepEqual(resumed.Periods,paused.Periods)||resumed.Remaining!=paused.Remaining{t.Fatal("pause spent time",resumed,paused,e)}
 due:=resumed.deadline("active",frame.Turn);if due.UnixMilli()<=at+700000{t.Fatal("resumed deadline")}
 if _,_,_,_,e=adapter.applyGoTime(raw,frame.Turn,goTimedEvent{At:due.UnixMilli()-1});e==nil{t.Fatal("early timeout")}
 next,_,done,winner,e:=adapter.applyGoTime(raw,frame.Turn,goTimedEvent{At:due.UnixMilli()});if e!=nil||!done||winner==nil||*winner!=1-frame.Turn{t.Fatal(done,winner,e)}
 final,e:=adapter.decode(next);if e!=nil||!final.Terminal{t.Fatal("terminal codec",e)}
}
