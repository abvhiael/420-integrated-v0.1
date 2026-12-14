//go:build account420_integration && rs6_acceptance

package social

import (
 "context"
 "database/sql"
 "encoding/json"
 "os"
 "testing"
 _ "github.com/lib/pq"
)

func TestRS6PostgreSQLMultiplayer(t *testing.T){
 dsn:=os.Getenv("ACCOUNT420_TEST_DSN");if dsn==""{t.Fatal("ACCOUNT420_TEST_DSN not configured")}
 ctx:=context.Background();db,e:=sql.Open("postgres",dsn);if e!=nil{t.Fatal(e)};defer db.Close()
 if e=Migrate(ctx,db);e!=nil{t.Fatal("migration",e)};if e=Migrate(ctx,db);e!=nil{t.Fatal("idempotency",e)}
 store,e:=NewStore(db);if e!=nil{t.Fatal(e)}
 rooms,e:=NewClassicRooms(store);if e!=nil{t.Fatal(e)}
 a,e:=NewRollinStonedRulesAdapter();if e!=nil{t.Fatal(e)}
 sessions,e:=NewClassicSessions(store,rooms,func(game string)ClassicRule{if game==RollinStonedGameID{return a};return nil});if e!=nil{t.Fatal(e)}
 if e=sessions.EnableBots(map[string]ClassicBotPolicies{RollinStonedGameID:NewRollinStonedBotPolicies()});e!=nil{t.Fatal(e)}
 ids:=make([]string,5);for i:=range ids{ids[i],e=newID();if e!=nil{t.Fatal(e)};if e=store.EnsureMember(ctx,ids[i]);e!=nil{t.Fatal(e)}}
 for _,n:=range []int{2,3,4}{
 for _,format:=range []string{"classic","double","triple","deluxe"}{
 room,e:=rooms.CreateWithFormat(ctx,ids[0],RollinStonedGameID,"public",n,format);if e!=nil{t.Fatal(e)}
 if room.VariantID!=format{t.Fatal("format lost")}
 for i:=1;i<n;i++{room,e=rooms.Change(ctx,ids[i],room.ID,RoomChange{Action:"join",Seat:i,ExpectedRevision:room.Revision});if e!=nil{t.Fatal("join",e)}}
 if _,e=sessions.Start(ctx,ids[1],room.ID);e==nil{t.Fatal("nonhost start accepted")}
 session,e:=sessions.Start(ctx,ids[0],room.ID);if e!=nil{t.Fatal("start",e)}
 if _,e=sessions.Get(ctx,ids[4],session.ID);e==nil{t.Fatal("outsider access accepted")}
 for i:=0;i<n;i++{v,e:=sessions.Get(ctx,ids[i],session.ID);if e!=nil||v.ViewerSeat!=i{t.Fatal("seat projection",e)}}
 if session.TurnSeat==nil{t.Fatal("missing turn")}
 seat:=*session.TurnSeat;v,e:=sessions.Get(ctx,ids[seat],session.ID);if e!=nil{t.Fatal(e)}
 if v.ViewerSeat!=seat{t.Fatal("viewer seat")}; var view map[string]any;if e=json.Unmarshal(v.PrivateView,&view);e!=nil||view["variant"]!=format{t.Fatal("variant projection",e)}
 var raw json.RawMessage;if e=db.QueryRowContext(ctx,"SELECT engine_state FROM bg_account_social.classic_sessions WHERE id=$1",session.ID).Scan(&raw);e!=nil{t.Fatal(e)}
 legal,e:=a.LegalActions(raw,seat);if e!=nil||len(legal)==0{t.Fatal("legal",e)}
 request,e:=newID();if e!=nil{t.Fatal(e)}
 action:=ClassicSessionAction{RequestID:request,Action:"move",ExpectedSequence:session.Sequence+1,Move:legal[0]}
 if _,e=sessions.Act(ctx,ids[(seat+1)%n],session.ID,action);e==nil{t.Fatal("wrong actor accepted")}
 next,e:=sessions.Act(ctx,ids[seat],session.ID,action);if e!=nil{t.Fatal("move",e)}
 again,e:=sessions.Act(ctx,ids[seat],session.ID,action);if e!=nil||again.Sequence!=next.Sequence{t.Fatal("duplicate mutation",e)}
 for i:=0;i<n;i++{v,e:=sessions.Get(ctx,ids[i],session.ID);if e!=nil||v.Sequence!=next.Sequence{t.Fatal("synchronization",e)}}
 if e=Migrate(ctx,db);e!=nil{t.Fatal("populated database migration replay",e)}
 resumed,e:=sessions.Get(ctx,ids[seat],session.ID);if e!=nil||resumed.Sequence!=next.Sequence{t.Fatal("session lost after migration replay",e)}
 if e=sessions.VerifyRules(ctx,session.ID);e!=nil{t.Fatal("journal",e)}
 restarted,e:=NewClassicSessions(store,rooms,func(game string)ClassicRule{if game==RollinStonedGameID{return a};return nil});if e!=nil{t.Fatal(e)}
 recovered,e:=restarted.Get(ctx,ids[seat],session.ID);if e!=nil||recovered.Sequence!=next.Sequence{t.Fatal("restart recovery",e)}
 // Close each qualified match through the authoritative lifecycle, not by deleting rows.
 request,e=newID();if e!=nil{t.Fatal(e)}
 ended,e:=sessions.Act(ctx,ids[0],session.ID,ClassicSessionAction{RequestID:request,Action:"resign",ExpectedSequence:next.Sequence+1});if e!=nil||ended.Status!="resigned"{t.Fatal("terminal cleanup",e)}
 if e=sessions.VerifyRules(ctx,session.ID);e!=nil{t.Fatal("terminal journal",e)}
 var active int
 if e=db.QueryRowContext(ctx,"SELECT count(*) FROM bg_account_social.classic_rooms WHERE host=$1 AND status IN ('open','ready','in_game')",ids[0]).Scan(&active);e!=nil||active!=0{t.Fatal("room quota not released",active,e)}
 t.Logf("RS6 PostgreSQL seats=%d format=%s sequence=%d",n,format,next.Sequence)
 }
 }
 if _,e=rooms.CreateWithFormat(ctx,ids[0],RollinStonedGameID,"private",3,"invalid");e==nil{t.Fatal("invalid variant accepted")}
}
