//go:build account420_integration

package social
import("context";"testing";"strings";"encoding/json";"bytes")
func TestGO3PostgresRecovery(t *testing.T){
 store,h,host,peer:=bc06Fixture(t,"198.51.100.193")
 adapter,e:=NewGoRulesAdapter();if e!=nil{t.Fatal(e)}
 resolver:=func(game string)ClassicRule{if game=="go"{return adapter};return nil}
 h.Sessions.Rules=resolver
 room:=bc05Create(t,h,host,"go","public",2)
 status,joined:=bc05Change(t,h,peer,room.ID,room.Revision,1,"join",nil);if status!=200||joined.Status!="ready"{t.Fatal(status,joined)}
 match:=bc06Start(t,h,host,room.ID);if match.Deadline!=nil{t.Fatal("untimed deadline")}
 for i,m:=range []string{`{"type":"place","point":1}`,`{"type":"place","point":0}`,`{"type":"place","point":19}`,`{"type":"pass"}`,`{"type":"pass"}`}{actor:=host;if i%2==1{actor=peer};w:=bc06Act(t,h,actor,match.ID,"move",int64(i+2),json.RawMessage(m),bc06ActionID(t));if w.Code!=200{t.Fatal(i,w.Code,w.Body.String())}}
 ctx:=context.Background();recovered,e:=NewClassicSessions(store,h.Rooms,resolver);if e!=nil{t.Fatal(e)};h.Sessions=recovered
 if e=recovered.VerifyRules(ctx,match.ID);e!=nil{t.Fatal(e)};view,e:=recovered.Get(ctx,memberA,match.ID);if e!=nil||view.Sequence!=6||!bytes.Contains(view.PrivateView,[]byte(`"phase":"scoring"`)){t.Fatal(view,e)}
 // Black is not the nominal next turn, but either player can confirm scoring.
 for i,actor:=range []int{0,1}{cookie:=host;if actor==1{cookie=peer};w:=bc06Act(t,h,cookie,match.ID,"move",int64(i+7),map[string]string{"type":"accept"},bc06ActionID(t));if w.Code!=200{t.Fatal(w.Code,w.Body.String())}}
 if e=recovered.VerifyRules(ctx,match.ID);e!=nil{t.Fatal(e)}
 if _,_,e=recovered.Events(ctx,memberA,match.ID,0);e!=nil{t.Fatal("untimed event replay",e)}
 var digest string;if e=store.DB.QueryRow("SELECT after_hash FROM bg_account_social.classic_rule_moves WHERE session_id=$1 AND sequence=2",match.ID).Scan(&digest);e!=nil{t.Fatal(e)}
 if _,e=store.DB.Exec("UPDATE bg_account_social.classic_rule_moves SET after_hash=$2 WHERE session_id=$1 AND sequence=2",match.ID,strings.Repeat("0",64));e!=nil{t.Fatal(e)}
 if e=recovered.VerifyRules(ctx,match.ID);e==nil{t.Fatal("tampered history accepted")}
 if _,e=store.DB.Exec("UPDATE bg_account_social.classic_rule_moves SET after_hash=$2 WHERE session_id=$1 AND sequence=2",match.ID,digest);e!=nil{t.Fatal(e)}
 if e=recovered.VerifyRules(ctx,match.ID);e!=nil{t.Fatal(e)}
}

func TestGO3TimedPostgresRecovery(t *testing.T){
 store,h,host,peer:=bc06Fixture(t,"198.51.100.194")
 adapter,e:=NewGoRulesAdapter();if e!=nil{t.Fatal(e)}
 resolver:=func(game string)ClassicRule{if game=="go"{return adapter};return nil}
 h.Sessions.Rules=resolver
 room:=bc05Create(t,h,host,"go","public",2)
 status,joined:=bc05Change(t,h,peer,room.ID,room.Revision,1,"join",nil);if status!=200||joined.Status!="ready"{t.Fatal(status,joined)}
 ctx:=context.Background()
 match,e:=h.Sessions.startWithClock(ctx,memberA,room.ID,"timed");if e!=nil||match.Deadline==nil{t.Fatal("start",match,e)}
 if w:=bc06Act(t,h,host,match.ID,"move",2,json.RawMessage(`{"type":"pass","elapsed":0}`),bc06ActionID(t));w.Code==200{t.Fatal("client clock accepted")}
 if w:=bc06Act(t,h,host,match.ID,"move",2,json.RawMessage(`{"type":"timeout"}`),bc06ActionID(t));w.Code==200{t.Fatal("client timeout accepted")}
 for i,m:=range []string{`{"type":"pass"}`,`{"type":"pass"}`,`{"type":"confirm-start"}`,`{"type":"confirm-pass"}`,`{"type":"confirm-end"}`}{
  cookie:=host;if i%2==1{cookie=peer}
  w:=bc06Act(t,h,cookie,match.ID,"move",int64(i+2),json.RawMessage(m),bc06ActionID(t));if w.Code!=200{t.Fatal(i,w.Code,w.Body.String())}
 }
 scoring,e:=h.Sessions.Get(ctx,memberA,match.ID);if e!=nil||scoring.Deadline!=nil||!bytes.Contains(scoring.PrivateView,[]byte(`"phase":"scoring"`)){t.Fatal("paused",scoring,e)}
 restarted,e:=NewClassicSessions(store,h.Rooms,resolver);if e!=nil{t.Fatal(e)};h.Sessions=restarted
 restored,e:=restarted.Get(ctx,memberB,match.ID);if e!=nil||restored.Deadline!=nil||!bytes.Equal(scoring.PrivateView,restored.PrivateView){t.Fatal("restored scoring",e)}
 if w:=bc06Act(t,h,peer,match.ID,"move",7,json.RawMessage(`{"type":"resume"}`),bc06ActionID(t));w.Code!=200{t.Fatal("resume",w.Code,w.Body.String())}
 active,e:=restarted.Get(ctx,memberA,match.ID);if e!=nil||active.Deadline==nil||active.TurnSeat==nil||*active.TurnSeat!=0{t.Fatal("resumed deadline",active,e)}
 tx,e:=store.DB.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)};defer tx.Rollback()
 var roomStatus string
 if e=tx.QueryRowContext(ctx,"SELECT status FROM bg_account_social.classic_rooms WHERE id=$1 FOR UPDATE",room.ID).Scan(&roomStatus);e!=nil{t.Fatal(e)}
 rec,e:=scanClassicSession(tx.QueryRowContext(ctx,"SELECT "+classicSessionFields+" FROM bg_account_social.classic_sessions WHERE id=$1 FOR UPDATE",match.ID));if e!=nil{t.Fatal(e)}
 frame,e:=adapter.decode(rec.State);if e!=nil{t.Fatal(e)};timing,e:=goTimingFromFrame(frame);if e!=nil||timing==nil||timing.Remaining[0]>600000||timing.Remaining[1]>600000{t.Fatal("balances",timing,e)}
 // Controlled trusted instant exercises the same locked expiry used by Sweep.
 if e=restarted.expireLocked(ctx,tx,&rec,*rec.Deadline);e!=nil{t.Fatal(e)}
 if e=tx.Commit();e!=nil{t.Fatal(e)}
 cold,e:=NewClassicSessions(store,h.Rooms,resolver);if e!=nil{t.Fatal(e)}
 final,e:=cold.Get(ctx,memberA,match.ID);if e!=nil||final.Status!="finished"||final.WinnerSeat==nil||*final.WinnerSeat!=1||final.Deadline!=nil||!bytes.Contains(final.PrivateView,[]byte(`"reason":"timeout"`)){t.Fatal("cold timeout",final,e)}
 if e=cold.VerifyRules(ctx,match.ID);e!=nil{t.Fatal(e)}
 events,seq,e:=cold.Events(ctx,memberB,match.ID,0);if e!=nil||seq!=8||len(events)!=8||events[7].Kind!="finished"{t.Fatal("terminal journal",seq,e)}
}
