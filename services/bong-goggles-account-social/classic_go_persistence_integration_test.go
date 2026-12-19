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
