//go:build account420_integration
package social
import (
 "context"
 "encoding/json"
 "net/http"
 "strings"
 "testing"
)
func TestSS13AchievementConsent(t *testing.T){
 ctx:=context.Background();store,h,host,peer,broker:=bc06FixtureWithBroker(t,"198.51.100.219")
 adapter,e:=NewCheckersRulesAdapter();if e!=nil{t.Fatal(e)}
 h.Sessions.Rules=func(game string)ClassicRule{if game=="checkers"{return adapter};return nil}
 // Disposable operator role deliberately bypasses readiness solely in this
 // fixture; the production EnableEcosystemShares requires restricted grants.
 h.EcosystemSharesEnabled=true
 path:="/v1/ecosystem-shares"
 create:=func(who *http.Cookie,achievement string)*http.Response{return request(h,"POST",path,body(map[string]string{"Action":"create","Achievement":achievement}),who).Result()}
 if res:=create(host,"champion");res.StatusCode!=403{t.Fatal("unearned achievement accepted",res.StatusCode)}
 room:=bc05Create(t,h,host,"checkers","public",2);status,room:=bc05Change(t,h,peer,room.ID,room.Revision,1,"join",nil);if status!=200{t.Fatal(status)}
 match:=bc06Start(t,h,host,room.ID)
 // Play legal moves through the authoritative journal, preferring advancement.
 earnedSeat:=-1
 for i:=0;i<160&&match.Status=="active";i++{
  p,e:=DecodeCheckersProjection(match.PrivateView);if e!=nil||p.Turn==nil{t.Fatal("projection",e)}
  seat:=0;if *p.Turn=="red"{seat=1}
  d:=checkersData{Continuation:-1};copy(d.Board[:],p.Board);if p.Continuation!=nil{d.Continuation=*p.Continuation}
  moves:=ckBoardMoves(d,seat);if len(moves)==0{t.Fatal("missing moves")}
  move:=moves[0];score:=-10000
  for _,m:=range moves{advance:=*m.To/8;if seat==1{advance=7-advance};if ckMan(d.Board[*m.From]){advance+=20};if advance>score{score=advance;move=m}}
  crown:=ckMan(d.Board[*move.From])&&(seat==0&&*move.To/8==7||seat==1&&*move.To/8==0)
  raw,_:=json.Marshal(move);viewer:=memberA;if seat==1{viewer=memberB}
  match,e=h.Sessions.Act(ctx,viewer,match.ID,ClassicSessionAction{RequestID:bc06ActionID(t),Action:"move",ExpectedSequence:match.Sequence+1,Move:raw});if e!=nil{t.Fatal("move",e)}
  if crown{earnedSeat=seat;break}
 }
 if earnedSeat<0{t.Fatal("no promotion achieved")}
 if match.Status=="active"{loser:=memberB;if earnedSeat==1{loser=memberA};if _,e=h.Sessions.Act(ctx,loser,match.ID,ClassicSessionAction{RequestID:bc06ActionID(t),Action:"resign",ExpectedSequence:match.Sequence+1});e!=nil{t.Fatal(e)}}
 who,other:=host,peer;if earnedSeat==1{who,other=peer,host}
 issue:=func()string{w:=request(h,"POST",path,body(map[string]string{"Action":"create","Achievement":"first-crown"}),who);if w.Code!=201{t.Fatal("consent",w.Code,w.Body.String())};var out map[string]string;if e:=json.Unmarshal(w.Body.Bytes(),&out);e!=nil||!uuid.MatchString(out["id"]){t.Fatal("id",e)};return out["id"]}
 id:=issue();w:=request(h,"GET",path+"/"+id,"");if w.Code!=200||!strings.Contains(w.Body.String(),"First Crown")||strings.Contains(w.Body.String(),memberA)||strings.Contains(w.Body.String(),memberB){t.Fatal("public projection",w.Code,w.Body.String())}
 revoke:=func(cookie *http.Cookie,id string)*http.Response{return request(h,"POST",path,body(map[string]string{"Action":"revoke","ID":id}),cookie).Result()}
 if res:=revoke(other,id);res.StatusCode!=404{t.Fatal("foreign revoke",res.StatusCode)}
 if res:=revoke(who,id);res.StatusCode!=200{t.Fatal("revoke",res.StatusCode)}
 if w=request(h,"GET",path+"/"+id,"");w.Code!=404{t.Fatal("revoked projection",w.Code)}
 id=issue();broker.mu.Lock();broker.offline=true;broker.mu.Unlock()
 if w=request(h,"GET",path+"/"+id,"");w.Code!=404{t.Fatal("identity outage leak",w.Code)}
 broker.mu.Lock();broker.offline=false;broker.mu.Unlock()
 if w=request(h,"POST","/auth/logout","{}",who);w.Code!=200{t.Fatal("logout",w.Code)}
 if w=request(h,"GET",path+"/"+id,"");w.Code!=404{t.Fatal("revoked session leak",w.Code)}
 var n int;if e=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.ecosystem_shares WHERE id=$1",id).Scan(&n);e!=nil||n!=1{t.Fatal("durable consent",e,n)}
}
