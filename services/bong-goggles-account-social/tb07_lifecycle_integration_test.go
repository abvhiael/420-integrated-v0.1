//go:build account420_integration && tb07_multiplayer

package social

import (
 "context"
 "net/http"
 "os"
 "testing"
)

func TestTB07IdleAbandonmentAndPresence(t *testing.T){
 if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("PostgreSQL required")}
 store,h,host,peer,broker:=bg81IsolatedFixture(t,"198.51.100.221")
 third:=bc05Login(t,h,broker,extraThird,"198.51.100.222")
 fourth:=bc05Login(t,h,broker,tb07Fourth,"198.51.100.223")
 outsider:=bc05Login(t,h,broker,tb07Outsider,"198.51.100.224")
 cookies:=[]*http.Cookie{host,peer,third,fourth};subjects:=[]string{memberA,memberB,extraThird,tb07Fourth}
 tb07Service(t,store,h);ctx:=context.Background()
 r:=tb07Public(t,store,h,cookies,15,true,subjects,outsider)
 m:=bc06Start(t,h,host,r.ID)
 if _,e:=store.DB.Exec("UPDATE bg_account_social.classic_sessions SET updated_at=clock_timestamp()-interval '25 hours' WHERE id=$1",m.ID);e!=nil{t.Fatal(e)}
 if _,e:=h.Rooms.Presence(ctx,memberA,r.ID,true);e!=nil{t.Fatal("authenticated presence",e)}
 if e:=h.Sessions.Expire(ctx,m.ID);e!=nil{t.Fatal(e)}
 active:=tb07Get(t,h,host,m.ID);if active.Status!="active"||active.Sequence!=m.Sequence{t.Fatal("online participant abandoned",active)}
 if _,e:=store.DB.Exec("UPDATE bg_account_social.classic_room_presence SET last_seen=clock_timestamp()-interval '25 hours' WHERE room_id=$1",r.ID);e!=nil{t.Fatal(e)}
 if _,e:=h.Sessions.Sweep(ctx);e!=nil{t.Fatal(e)}
 ended:=tb07Get(t,h,host,m.ID);if ended.Status!="timed_out"||ended.Sequence!=m.Sequence+1||ended.TurnSeat!=nil{t.Fatal("idle abandonment",ended)}
 if e:=h.Sessions.Expire(ctx,m.ID);e!=nil{t.Fatal(e)}
 if tb07Get(t,h,host,m.ID).Sequence!=ended.Sequence{t.Fatal("duplicate abandonment")}
 if e:=h.Sessions.VerifyRules(ctx,m.ID);e!=nil{t.Fatal("abandoned journal",e)}
 t.Log("TB07 IDLE ABANDONMENT AND PRESENCE PASS")
}

func TestTB07ExpiredPrivateInvitation(t *testing.T){
 if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("PostgreSQL required")}
 store,h,host,peer,_:=bg81IsolatedFixture(t,"198.51.100.231")
 tb07Service(t,store,h)
 ctx:=context.Background()
 for _,p:=range [][2]string{{memberA,memberB},{memberB,memberA}}{if e:=store.Relationship(ctx,p[0],p[1],"follow",true);e!=nil{t.Fatal(e)}}
 r:=bc05Create(t,h,host,TarabishGameID,"private",4)
 code,r:=bc05Change(t,h,host,r.ID,r.Revision,1,"invite",map[string]any{"target":memberB});if code!=200{t.Fatal("invite",code)}
 if w:=request(h,"GET","/v1/classic-rooms/"+r.ID,"",peer);w.Code!=200{t.Fatal("valid invitation",w.Code)}
 if _,e:=store.DB.Exec("UPDATE bg_account_social.classic_room_invites SET expires_at=clock_timestamp()-interval '1 second' WHERE room_id=$1 AND target=$2",r.ID,memberB);e!=nil{t.Fatal(e)}
 if w:=request(h,"GET","/v1/classic-rooms/"+r.ID,"",peer);w.Code!=404{t.Fatal("expired invitation disclosure",w.Code)}
 if code,_:=bc05Change(t,h,peer,r.ID,r.Revision+1,1,"accept",nil);code!=404{t.Fatal("expired mutation revision oracle",code)}
 t.Log("TB07 EXPIRED PRIVATE INVITATION PASS")
}
