package social

import (
 "context"
 "encoding/json"
 "testing"
)

func TestBackgammonStatisticsProjection(t *testing.T){
 p:=InitialBackgammonPosition()
 for seat:=0;seat<2;seat++{if bgPips(p,seat)!=167{t.Fatal("initial pips",seat,bgPips(p,seat))}}
 p=BackgammonPosition{};p.Bar[0]=1;p.Points[0]=2;p.Off[0]=12;p.Off[1]=15
 if bgPips(p,0)!=27||bgPips(p,1)!=0{t.Fatal("bar and off pip count")}
 a,e:=NewBackgammonRulesAdapter();if e!=nil{t.Fatal(e)}
 var seed [32]byte
 initial,e:=a.initialConfigured(seed,2,"single");if e!=nil{t.Fatal(e)}
 state:=initial;trace:=[]RuleTrace{}
 for i:=0;i<8192;i++{
  f,e:=a.decode(state);if e!=nil{t.Fatal(e)};if f.Terminal{break}
  legal,e:=a.LegalActions(state,f.Turn);if e!=nil||len(legal)==0{t.Fatal("legal",e)}
  raw:=legal[0]
  for _,x:=range legal{var m backgammonDiceAction;if json.Unmarshal(x,&m)!=nil{t.Fatal("action")};if m.Type=="roll"{raw=x;break}}
  next,_,_,_,e:=a.Apply(state,f.Turn,raw);if e!=nil{t.Fatal(e)}
  trace=append(trace,RuleTrace{Sequence:int64(i+2),Seat:f.Turn,Action:raw,BeforeHash:RuleHash(state),AfterHash:RuleHash(next)})
  state=next
 }
 f,e:=a.decode(state);if e!=nil||!f.Terminal{t.Fatal("terminal",e)}
 d,e:=bgDiceDecode(f);if e!=nil||len(d.Results)!=1{t.Fatal("result",e)}
 for seat:=0;seat<2;seat++{
  s,e:=bgStatsForTrace(context.Background(),a,initial,trace,seat);if e!=nil||s.MatchPoints!=f.Scores[seat]||s.PointsAgainst!=f.Scores[1-seat]||s.PipSamples!=1||s.PipTotal!=bgPips(d.Position,seat){t.Fatal("statistics",seat,s,e)}
  total:=bgAddStats(s,s);if total.AveragePips==nil||*total.AveragePips!=float64(s.PipTotal)||total.PipSamples!=2{t.Fatal("weighted average",total)}
 }
 trace[0].AfterHash="bad"
 if _,e:=bgStatsForTrace(context.Background(),a,initial,trace,0);e==nil{t.Fatal("corrupt journal")}
}
