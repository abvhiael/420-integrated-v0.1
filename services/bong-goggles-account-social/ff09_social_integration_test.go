//go:build account420_integration

package social
import("context";"encoding/json";"errors";"slices";"sync";"testing")
func TestFF09PostgresSocial(t *testing.T){
 store,h,ids,cookies:=ffFixture(t);svc:=h.FortyFives;ctx:=context.Background()
 if w:=request(h,"GET",ffBase+"/history","");w.Code!=401{t.Fatal("unauthenticated history",w.Code)}
 if w:=request(h,"POST",ffBase+"/history",body(map[string]any{"wins":500}),cookies[0]);w.Code!=404{t.Fatal("client achievement claim accepted",w.Code)}
 if w:=request(h,"POST",ffBase+"/appearance",body(map[string]any{"avatar":20,"frame":0}),cookies[0]);w.Code!=400{t.Fatal("out of range appearance",w.Code)}
 if w:=request(h,"POST",ffBase+"/appearance",body(map[string]any{"avatar":3,"frame":8}),cookies[0]);w.Code!=200{t.Fatal("appearance",w.Code,w.Body.String())}
 if x,e:=svc.Appearance(ctx,ids[0],nil);e!=nil||x.Avatar!=3||x.Frame!=8{t.Fatal("appearance durable",x,e)}
 c:=ffDefaultConfig();c.TurnSeconds=0;r:=ffOpenRoom(t,h,ids,6,2,"private",c);v:=ffStartTest(t,h,ids,r)
 if _,e:=svc.MatchAppearance(ctx,ids[4],v.ID);!errors.Is(e,ErrNotFound){t.Fatal("private appearance exposed",e)}
 for i:=0;i<1800;i++{m:=ffReadTest(t,svc,v.ID);if m.Private.Status=="complete"{break};if m.Private.Status!="active"{t.Fatal("unexpected terminal")};seat:=*m.Engine.Active
  if ffIsBot(m,seat)||m.Engine.Phase=="setup"||m.Engine.Phase=="deal"||m.Engine.Phase=="hand-settlement"{ffAdvanceWork(t,svc,m)}else{if _,e:=svc.Act(ctx,ids[seat],v.ID,ffAction(t,m));e!=nil{t.Fatal(e)}}
  if i==1799{t.Fatal("match not complete")}
 }
 m:=ffReadTest(t,svc,v.ID);if m.Private.Status!="complete"{t.Fatal("no result")}
 var n int;if e:=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.ff_player_results WHERE match_id=$1",v.ID).Scan(&n);e!=nil||n!=2{t.Fatal("one immutable row per human",n,e)}
 for i:=0;i<2;i++{w:=request(h,"GET",ffBase+"/history","",cookies[i]);var hist FFHistory;if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&hist)!=nil||len(hist.History)!=1||hist.History[0].ID!=v.ID||hist.History[0].Outcome!=ffOutcome(m,i)||hist.Stats.Completed!=1||!slices.Contains(hist.Stats.Achievements,"Kitchen Party"){t.Fatal("history",w.Code,w.Body.String())}}
 if hist,e:=svc.History(ctx,ids[4]);e!=nil||hist.Stats.Completed!=0||len(hist.Stats.Achievements)!=0||len(hist.History)!=0{t.Fatal("spectator awards",hist,e)}
 yes,no:=true,false
 if _,e:=svc.Rematch(ctx,ids[4],v.ID,&yes);!errors.Is(e,ErrNotFound){t.Fatal("outsider vote",e)}
 vote,e:=svc.Rematch(ctx,ids[0],v.ID,&yes);if e!=nil||vote.Yes!=1||vote.RoomID!=""{t.Fatal("premature room",vote,e)}
 vote,e=svc.Rematch(ctx,ids[1],v.ID,&no);if e!=nil||vote.Yes!=1||vote.RoomID!=""{t.Fatal("decline ignored",vote,e)}
 var wg sync.WaitGroup;results:=make(chan FFRematch,2);errs:=make(chan error,2)
 for i:=0;i<2;i++{wg.Add(1);go func(){defer wg.Done();x,e:=svc.Rematch(ctx,ids[1],v.ID,&yes);results<-x;errs<-e}()};wg.Wait();close(results);close(errs)
 for e:=range errs{if e!=nil{t.Fatal(e)}};room:="";for x:=range results{if x.Yes!=2||x.RoomID==""||room!=""&&room!=x.RoomID{t.Fatal("duplicate rematch",x)};room=x.RoomID}
 newRoom,e:=h.Rooms.Get(ctx,ids[0],room);if e!=nil||newRoom.Visibility!="private"||newRoom.Status!="ready"||newRoom.SeatCount!=6{t.Fatal("rematch roster",newRoom,e)}
 if _,e=svc.Start(ctx,ids[0],room,newRoom.Revision);!errors.Is(e,ErrConflict){t.Fatal("rematch bypassed fresh consent",e)}
 if _,e=h.Rooms.Get(ctx,ids[4],room);!errors.Is(e,ErrNotFound){t.Fatal("private rematch exposed",e)}
 if e=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.ff_rematches WHERE match_id=$1",v.ID).Scan(&n);e!=nil||n!=1{t.Fatal("rematch count",n,e)}
 t.Log("FF09_SOCIAL_PASS complete history, ten achievement predicates, appearance, privacy and one unanimous rematch")
}
