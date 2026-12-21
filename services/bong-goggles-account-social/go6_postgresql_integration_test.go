//go:build account420_integration

package social
import("context";"encoding/json";"sync";"testing";"time")
func TestGO6ConcurrentRevisionAndByoYomiPostgres(t *testing.T){
 store,h,host,peer:=bc06Fixture(t,"198.51.100.239");a,e:=NewGoRulesAdapter();if e!=nil{t.Fatal(e)};resolve:=func(game string)ClassicRule{if game=="go"{return a};return nil};h.Sessions.Rules=resolve;ctx:=context.Background()
 room:=bc05Create(t,h,host,"go","public",2);status,joined:=bc05Change(t,h,peer,room.ID,room.Revision,1,"join",nil);if status!=200||joined.Status!="ready"{t.Fatal(status,joined)}
 match,e:=h.Sessions.startWithClock(ctx,memberA,room.ID,"5+3x60");if e!=nil||match.Deadline==nil{t.Fatal("start",e)}
 cmd:=ClassicSessionAction{RequestID:bc06ActionID(t),ExpectedSequence:2,Action:"move",Move:json.RawMessage(`{"type":"place","point":180}`)}
 if _,e=h.Sessions.Act(ctx,memberB,match.ID,cmd);e==nil{t.Fatal("out of turn accepted")}
 if _,e=h.Sessions.Act(ctx,extraThird,match.ID,cmd);e==nil{t.Fatal("spectator accepted")}
 other:=cmd;other.RequestID=bc06ActionID(t);other.Move=json.RawMessage(`{"type":"place","point":181}`)
 var wg sync.WaitGroup;result:=make(chan ClassicSessionAction,2)
 for _,c:=range []ClassicSessionAction{cmd,other}{wg.Add(1);go func(c ClassicSessionAction){defer wg.Done();if _,err:=h.Sessions.Act(ctx,memberA,match.ID,c);err==nil{result<-c}}(c)};wg.Wait();close(result);if len(result)!=1{t.Fatal("concurrent commits",len(result))};accepted:=<-result
 v,e:=h.Sessions.Act(ctx,memberA,match.ID,accepted);if e!=nil||v.Sequence!=2{t.Fatal("idempotency",v,e)}
 stale:=accepted;stale.RequestID=bc06ActionID(t);if _,e=h.Sessions.Act(ctx,memberA,match.ID,stale);e==nil{t.Fatal("stale revision")}
 restarted,e:=NewClassicSessions(store,h.Rooms,resolve);if e!=nil{t.Fatal(e)};if e=restarted.VerifyRules(ctx,match.ID);e!=nil{t.Fatal(e)}
 recovered,e:=restarted.Get(ctx,memberB,match.ID);if e!=nil||recovered.Sequence!=2||recovered.Deadline==nil{t.Fatal("recover",e)}
 tx,e:=store.DB.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)};defer tx.Rollback();var roomStatus string;if e=tx.QueryRowContext(ctx,"SELECT status FROM bg_account_social.classic_rooms WHERE id=$1 FOR UPDATE",room.ID).Scan(&roomStatus);e!=nil{t.Fatal(e)}
 rec,e:=scanClassicSession(tx.QueryRowContext(ctx,"SELECT "+classicSessionFields+" FROM bg_account_social.classic_sessions WHERE id=$1 FOR UPDATE",match.ID));if e!=nil{t.Fatal(e)}
 frame,e:=a.decode(rec.State);if e!=nil{t.Fatal(e)};timing,e:=goTimingFromFrame(frame);if e!=nil||timing.Periods==nil||*timing.Periods!=[2]int{3,3}{t.Fatal("overtime persisted",timing,e)}
 if e=restarted.expireLocked(ctx,tx,&rec,rec.Deadline.Add(-time.Millisecond));e!=nil||rec.Status!="active"{t.Fatal("early timeout",e)}
 if e=restarted.expireLocked(ctx,tx,&rec,*rec.Deadline);e!=nil{t.Fatal("deadline",e)};if e=tx.Commit();e!=nil{t.Fatal(e)}
 cold,e:=NewClassicSessions(store,h.Rooms,resolve);if e!=nil{t.Fatal(e)};v,e=cold.Get(ctx,memberA,match.ID);if e!=nil||v.Status!="finished"||v.WinnerSeat==nil||*v.WinnerSeat!=0||v.Deadline!=nil{t.Fatal("terminal recovery",v,e)}
 if e=cold.VerifyRules(ctx,match.ID);e!=nil{t.Fatal("timeout journal",e)};t.Log("GO6 concurrent revision, idempotency, spectator denial and byo-yomi timeout recovery PASS")
}
