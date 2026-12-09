//go:build account420_integration

package social

import (
 "context"
 "encoding/json"
 "testing"
)

func TestCheckersLifecycleTwoHumanPlayers(t *testing.T){
 store,h,host,peer:=bc06Fixture(t,"198.51.100.204")
 adapter,e:=NewCheckersRulesAdapter();if e!=nil{t.Fatal(e)}
 resolve:=func(game string)ClassicRule{if game=="checkers"{return adapter};return nil}
 h.Sessions.Rules=resolve
 room:=bc05Create(t,h,host,"checkers","public",2)
 status,room:=bc05Change(t,h,peer,room.ID,room.Revision,1,"join",nil)
 if status!=200||room.Status!="ready"{t.Fatal(status,room)}
 ctx:=context.Background()
 match:=bc06Start(t,h,host,room.ID)
 if match.Deadline!=nil||match.Sequence!=1{t.Fatal("untimed default",match)}
 if w:=bc06Act(t,h,host,match.ID,"move",2,map[string]any{"type":"move","from":17,"to":24},bc06ActionID(t));w.Code!=200{t.Fatal(w.Code,w.Body.String())}
 resumed,e:=NewClassicSessions(store,h.Rooms,resolve);if e!=nil{t.Fatal(e)}
 a,e:=resumed.Get(ctx,memberA,match.ID);if e!=nil{t.Fatal(e)}
 b,e:=resumed.Get(ctx,memberB,match.ID);if e!=nil{t.Fatal(e)}
 if a.Sequence!=2||b.Sequence!=2||a.Deadline!=nil||string(a.PrivateView)!=string(b.PrivateView){t.Fatal("divergent resumed views",a,b)}
 h.Sessions=resumed
 if w:=bc06Act(t,h,peer,match.ID,"resign",3,nil,bc06ActionID(t));w.Code!=200{t.Fatal(w.Code,w.Body.String())}
 a,e=resumed.Get(ctx,memberA,match.ID);if e!=nil||a.Status!="finished"||a.Sequence!=3{t.Fatal(a,e)}
 b,e=resumed.Get(ctx,memberB,match.ID);if e!=nil||string(a.PrivateView)!=string(b.PrivateView){t.Fatal(b,e)}
 rematch,e:=resumed.Rematch(ctx,memberA,match.ID,bc06ActionID(t));if e!=nil||rematch.ID==room.ID{t.Fatal(rematch,e)}
 var invite string
 if e=store.DB.QueryRow("SELECT id FROM bg_account_social.classic_room_invites WHERE room_id=$1 AND target=$2",rematch.ID,memberB).Scan(&invite);e!=nil{t.Fatal(e)}
 if invite==""{t.Fatal("missing rematch consent")}
 if e=resumed.VerifyRules(ctx,match.ID);e!=nil{t.Fatal(e)}
 // A second room proves that stale untimed sessions expire once, without
 // adding a fabricated board action, and retain a readable final projection.
 room=bc05Create(t,h,host,"checkers","public",2)
 status,room=bc05Change(t,h,peer,room.ID,room.Revision,1,"join",nil);if status!=200{t.Fatal(status)}
 match=bc06Start(t,h,host,room.ID)
 if _,e=store.DB.Exec("UPDATE bg_account_social.classic_sessions SET updated_at=clock_timestamp()-interval '23 hours' WHERE id=$1",match.ID);e!=nil{t.Fatal(e)}
 if e=resumed.Expire(ctx,match.ID);e!=nil{t.Fatal(e)}
 a,e=resumed.Get(ctx,memberA,match.ID);if e!=nil||a.Status!="active"{t.Fatal("grace lost",a,e)}
 if _,e=store.DB.Exec("UPDATE bg_account_social.classic_sessions SET updated_at=clock_timestamp()-interval '25 hours' WHERE id=$1",match.ID);e!=nil{t.Fatal(e)}
 if _,e=store.DB.Exec("DELETE FROM bg_account_social.classic_room_presence WHERE room_id=$1",room.ID);e!=nil{t.Fatal(e)}
 for i:=0;i<2;i++{if e=resumed.Expire(ctx,match.ID);e!=nil{t.Fatal(e)}}
 a,e=resumed.Get(ctx,memberA,match.ID);if e!=nil||a.Status!="timed_out"||a.Sequence!=2{t.Fatal(a,e)}
 var projection CheckersProjection
 if e=json.Unmarshal(a.PrivateView,&projection);e!=nil||projection.Phase!="finished"||projection.Winner!=nil{t.Fatal(projection,e)}
 if e=resumed.VerifyRules(ctx,match.ID);e!=nil{t.Fatal(e)}
}
