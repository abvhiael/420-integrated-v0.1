//go:build account420_integration

package social

import("context";"encoding/json";"sync";"testing";"reflect")

func TestGO8ScoringPostgres(t *testing.T){
 store,h,host,peer:=bc06Fixture(t,"198.51.100.236");a,e:=NewGoRulesAdapter();if e!=nil{t.Fatal(e)}
 resolve:=func(game string)ClassicRule{if game=="go"{return a};return nil};h.Sessions.Rules=resolve;ctx:=context.Background()
 room:=bc05Create(t,h,host,"go","public",2);status,joined:=bc05Change(t,h,peer,room.ID,room.Revision,1,"join",nil);if status!=200||joined.Status!="ready"{t.Fatal(status,joined)}
 match,e:=h.Sessions.startWithClock(ctx,memberA,room.ID,"5+3x60");if e!=nil{t.Fatal(e)}
 command:=func(seq int64,move string)ClassicSessionAction{return ClassicSessionAction{RequestID:bc06ActionID(t),ExpectedSequence:seq,Action:"move",Move:json.RawMessage(move)}}
 for i,actor:=range []string{memberA,memberB}{if _,e=h.Sessions.Act(ctx,actor,match.ID,command(int64(i+2),`{"type":"pass"}`));e!=nil{t.Fatal(e)}}
 view,e:=h.Sessions.Get(ctx,memberA,match.ID);if e!=nil||view.Sequence!=3||view.Deadline!=nil{t.Fatal("scoring",e,view)}
 var wg sync.WaitGroup;results:=make(chan bool,2)
 for _,actor:=range []string{memberA,memberB}{cmd:=command(4,`{"type":"accept"}`);wg.Add(1);go func(actor string,c ClassicSessionAction){defer wg.Done();_,err:=h.Sessions.Act(ctx,actor,match.ID,c);results<-err==nil}(actor,cmd)}
 wg.Wait();close(results);wins:=0;for ok:=range results{if ok{wins++}};if wins!=1{t.Fatal("concurrent score acceptance",wins)}
 cold,e:=NewClassicSessions(store,h.Rooms,resolve);if e!=nil{t.Fatal(e)}
 recovered,e:=cold.Get(ctx,memberA,match.ID);if e!=nil||recovered.Sequence!=4||recovered.Deadline!=nil||recovered.Status!="active"{t.Fatal("scoring recovery",recovered,e)}
 var v struct{Accepted []bool;Phase string};if e=json.Unmarshal(recovered.PrivateView,&v);e!=nil||v.Phase!="scoring"||v.Accepted[0]==v.Accepted[1]{t.Fatal("single consent",v,e)}
 actor:=memberA;if v.Accepted[0]{actor=memberB}
 final,e:=cold.Act(ctx,actor,match.ID,command(5,`{"type":"accept"}`));if e!=nil||final.Status!="finished"||final.WinnerSeat==nil||*final.WinnerSeat!=1{t.Fatal("final",final,e)}
 first,e:=cold.GoReview(ctx,memberA,match.ID);if e!=nil{t.Fatal(e)};second,e:=cold.GoReview(ctx,memberB,match.ID);if e!=nil||!reflect.DeepEqual(first,second){t.Fatal("participant review mismatch",e)}
 history,e:=goUnpack(first.Journal);if e!=nil||len(history)!=4||first.Sequence!=5{t.Fatal("review journal",history,e)}
 if _,e=cold.GoReview(ctx,extraThird,match.ID);e==nil{t.Fatal("outsider review")}
 if _,e=cold.Act(ctx,memberA,match.ID,command(6,`{"type":"resume"}`));e==nil{t.Fatal("completed match mutation")}
 after,e:=cold.GoReview(ctx,memberA,match.ID);if e!=nil||!reflect.DeepEqual(first,after){t.Fatal("review mutated completed journal",e)}
}
