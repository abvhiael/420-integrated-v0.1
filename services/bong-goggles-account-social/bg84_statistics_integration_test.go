//go:build account420_integration

package social

import (
 "context"
 "encoding/json"
 "testing"
 "reflect"
)

func TestBG84Statistics(t *testing.T){
 store,h,a,b,broker:=bg81IsolatedFixture(t,"198.51.100.235")
 outsider:=bc05Login(t,h,broker,extraThird,"198.51.100.236")
 endpoint:="/v1/classic-sessions/history-backgammon"
 if w:=request(h,"GET",endpoint,"");w.Code!=401{t.Fatal("anonymous statistics",w.Code)}
 room:=bg73Room(t,h,a,"single","public")
 code,room:=bc05Change(t,h,b,room.ID,room.Revision,1,"join",nil);if code!=200{t.Fatal("join",code)}
 match:=bc06Start(t,h,a,room.ID)
 if w:=bc06Act(t,h,b,match.ID,"resign",match.Sequence+1,nil,bc06ActionID(t));w.Code!=200{t.Fatal("resign",w.Code,w.Body.String())}
 for _,level:=range []string{"easy","medium","hard"}{
  room:=bg73Room(t,h,a,"single","private")
  code,room:=bc05Change(t,h,a,room.ID,room.Revision,1,"bot",map[string]any{"difficulty":level});if code!=200{t.Fatal("bot",code)}
  match:=bc06Start(t,h,a,room.ID)
  if w:=bc06Act(t,h,a,match.ID,"resign",match.Sequence+1,nil,bc06ActionID(t));w.Code!=200{t.Fatal("resign",level,w.Code,w.Body.String())}
 }
 w:=request(h,"GET",endpoint,"",a)
 var envelope struct{Statistics BackgammonStatistics;OnChain,Wager,Rewards bool}
 if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&envelope)!=nil||envelope.OnChain||envelope.Wager||envelope.Rewards{t.Fatal("statistics",w.Code,w.Body.String())}
 s:=envelope.Statistics
 if len(s.Matches)!=4||s.Totals.Completed!=4||s.Totals.Wins!=1||s.Totals.Losses!=3||s.Totals.MatchPoints!=0||s.Totals.PipSamples!=0||s.Totals.AveragePips!=nil{t.Fatal("totals",s)}
 if s.ByOpponent["human"].Wins!=1{t.Fatal("human wins")}
 for _,level:=range []string{"easy","medium","hard"}{if s.ByOpponent[level].Losses!=1{t.Fatal("difficulty",level)}}
 other,e:=h.Sessions.BackgammonPersonalStatistics(context.Background(),memberB);if e!=nil||other.Totals.Losses!=1||len(other.Matches)!=1{t.Fatal("other participant",other,e)}
 w=request(h,"GET",endpoint,"",outsider)
 if w.Code!=200{t.Fatal("outsider personal stats",w.Code)}
 var empty struct{Statistics BackgammonStatistics}
 if json.Unmarshal(w.Body.Bytes(),&empty)!=nil||len(empty.Statistics.Matches)!=0||empty.Statistics.Totals.Completed!=0{t.Fatal("cross-account exposure")}
 fresh:=&ClassicSessions{Store:h.Sessions.Store,Rooms:h.Sessions.Rooms,Rules:h.Sessions.Rules}
 again,e:=fresh.BackgammonPersonalStatistics(context.Background(),memberA);if e!=nil||!reflect.DeepEqual(s,again){t.Fatal("cold recovery",e,again)}
 if e=store.Relationship(context.Background(),memberB,memberA,"block",true);e!=nil{t.Fatal(e)}
 blocked,e:=h.Sessions.BackgammonPersonalStatistics(context.Background(),memberA);if e!=nil||blocked.Totals.Completed!=3||blocked.ByOpponent["human"].Completed!=0{t.Fatal("blocked record",blocked,e)}
}
