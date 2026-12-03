//go:build account420_integration

package social

import (
 "testing"
 "context"
 "database/sql"
 "net/http"
 "net/url"
 "os"
 "strings"
 "bytes"
 "encoding/json"
)

// Rematch acceptance retains a source-session foreign key. Use a fresh
// database in the disposable local PostgreSQL test service, rather than
// sharing mutable records with the legacy integration fixtures.
func bg81IsolatedFixture(t *testing.T,ip string)(*Store,*Handler,*http.Cookie,*http.Cookie,*fakeBroker){
 t.Helper()
 dsn:=os.Getenv("ACCOUNT420_TEST_DSN")
 if dsn==""{t.Skip("requires PostgreSQL 16 test DSN")}
 u,e:=url.Parse(dsn)
 if e!=nil||u.Scheme!="postgres"||(u.Hostname()!="127.0.0.1"&&u.Hostname()!="localhost")||u.Path!="/account420_test"{t.Fatal("BG81 requires disposable local account420_test database")}
 id,e:=newID();if e!=nil{t.Fatal(e)}
 name:="bg81_test_"+strings.ReplaceAll(id,"-","")
 admin,e:=sql.Open("postgres",dsn);if e!=nil{t.Fatal(e)}
 _,e=admin.ExecContext(context.Background(),"CREATE DATABASE "+name)
 admin.Close()
 if e!=nil{t.Fatal("isolated database provisioning",e)}
 u.Path="/"+name
 t.Setenv("ACCOUNT420_TEST_DSN",u.String())
 store,broker,_,h:=fixture(t)
 messages,e:=NewMessageService(store,bytes.Repeat([]byte{41},32));if e!=nil{t.Fatal(e)}
 games,e:=NewAccountGames(store);if e!=nil{t.Fatal(e)}
 if e=h.EnableAccountExtras(messages,games);e!=nil{t.Fatal(e)}
 rooms,e:=NewClassicRooms(store);if e!=nil{t.Fatal(e)}
 if e=h.EnableClassicRooms(rooms);e!=nil{t.Fatal(e)}
 sessions,e:=NewClassicSessions(store,rooms,bc06Resolver);if e!=nil{t.Fatal(e)}
 if e=h.EnableClassicSessions(sessions);e!=nil{t.Fatal(e)}
 adapter,e:=NewBackgammonRulesAdapter();if e!=nil{t.Fatal(e)}
 h.Sessions.Rules=func(game string)ClassicRule{if game==BackgammonGameID{return adapter};return nil}
 if e=h.Sessions.EnableBots(map[string]ClassicBotPolicies{BackgammonGameID:NewBackgammonBotPolicies()});e!=nil{t.Fatal(e)}
 if e=h.EnableClassicCommunications();e!=nil{t.Fatal(e)}
 a:=bc05Login(t,h,broker,memberA,ip);b:=bc05Login(t,h,broker,memberB,ip)
 return store,h,a,b,broker
}

func TestBG81MatchLifecycle(t *testing.T) {
 store,h,a,b,broker:=bg81IsolatedFixture(t,"198.51.100.229")
 outsider:=bc05Login(t,h,broker,extraThird,"198.51.100.230")
 r:=bg73Room(t,h,a,"match-7","public")
 code,r:=bc05Change(t,h,b,r.ID,r.Revision,1,"join",nil)
 if code!=200{t.Fatal("join",code)}
 s:=bc06Start(t,h,a,r.ID)
 path:="/v1/classic-sessions/"+s.ID+"/rematch"
 id:=bc06ActionID(t)
 payload:=body(map[string]any{"requestId":id})
 if w:=request(h,"POST",path,payload,a);w.Code!=409{t.Fatal("active rematch",w.Code,w.Body.String())}
 if w:=bc06Act(t,h,b,s.ID,"resign",s.Sequence+1,nil,bc06ActionID(t));w.Code!=200{t.Fatal("resign",w.Code,w.Body.String())}
 ended:=bg73Read(t,h,a,s.ID)
 if ended.Status!="resigned"||ended.WinnerSeat==nil||*ended.WinnerSeat!=0{t.Fatal("resignation outcome")}
 if w:=request(h,"POST",path,payload,outsider);w.Code!=404{t.Fatal("outsider rematch",w.Code)}
 w:=request(h,"POST",path,payload,a)
 if w.Code!=201{t.Fatal("rematch",w.Code,w.Body.String())}
 next:=bc05Read(t,w.Body.Bytes())
 if next.ID==r.ID||next.VariantID!="match-7"||next.Visibility!="private"||next.Seats[1].Controller!="invited"{t.Fatal("fresh consent lobby",next)}
 retry:=request(h,"POST",path,payload,a)
 if retry.Code!=201||bc05Read(t,retry.Body.Bytes()).ID!=next.ID{t.Fatal("idempotent retry",retry.Code)}
 if w:=request(h,"POST",path,body(map[string]any{"requestId":bc06ActionID(t)}),b);w.Code!=409{t.Fatal("duplicate rematch",w.Code)}
 // Ordinary invitation acceptance still requires mutual friendship.
 if code,_:=bc05Change(t,h,b,next.ID,next.Revision,1,"accept",nil);code!=403{t.Fatal("nonfriend consent",code)}
 for _,pair:=range [][2]string{{memberA,memberB},{memberB,memberA}}{if e:=store.Relationship(context.Background(),pair[0],pair[1],"follow",true);e!=nil{t.Fatal(e)}}
 code,next=bc05Change(t,h,b,next.ID,next.Revision,1,"accept",nil)
 if code!=200{t.Fatal("consent",code)}
 fresh:=bc06Start(t,h,a,next.ID)
 view:=bg73Read(t,h,a,fresh.ID)
 var v struct{Game,Target int;Scores []int;Crawford bool;Cube BackgammonCube;Results []BackgammonGameResult}
 if e:=json.Unmarshal(view.PrivateView,&v);e!=nil||v.Game!=1||v.Target!=7||len(v.Scores)!=2||v.Scores[0]!=0||v.Scores[1]!=0||v.Cube!=bgCenteredCube()||v.Crawford||len(v.Results)!=0||fresh.ID==s.ID{t.Fatal("fresh match state",e,v)}
}
