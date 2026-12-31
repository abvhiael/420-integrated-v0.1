//go:build account420_integration

package social

import(
 "bytes"
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "fmt"
 "net/http"
 "os"
 "os/exec"
 "strings"
 "sync"
 "testing"
 ff "github.com/420integrated/420-integrated/packages/forty-fives/rulesgo"
)
const ffBase="/v1/forty-fives-matches"
func ffFixture(t *testing.T)(*Store,*Handler,[]string,[]*http.Cookie){
 t.Helper();if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("isolated PostgreSQL required")}
 store,broker,_,h:=fixture(t);messages,e:=NewMessageService(store,bytes.Repeat([]byte{47},32));if e!=nil{t.Fatal(e)};games,e:=NewAccountGames(store);if e!=nil{t.Fatal(e)}
 if e=h.EnableAccountExtras(messages,games);e!=nil{t.Fatal(e)};rooms,e:=NewClassicRooms(store);if e!=nil{t.Fatal(e)};if e=h.EnableClassicRooms(rooms);e!=nil{t.Fatal(e)}
 ids:=[]string{};cookies:=[]*http.Cookie{};for i:=0;i<5;i++{id,e:=newID();if e!=nil{t.Fatal(e)};ids=append(ids,id);cookies=append(cookies,bc05Login(t,h,broker,id,fmt.Sprintf("198.51.100.%d",200+i)))}
 if w:=request(h,"POST","/v1/classic-rooms",body(map[string]any{"gameId":"45s","visibility":"public","seatCount":2}),cookies[0]);w.Code!=404{t.Fatal("disabled room admission",w.Code)}
 h.FortyFives=&FortyFivesMatches{Store:store};return store,h,ids,cookies
}
func ffReadTest(t *testing.T,s *FortyFivesMatches,id string)*ffMatch{
 t.Helper();tx,e:=s.Store.DB.BeginTx(context.Background(),nil);if e!=nil{t.Fatal(e)};defer tx.Rollback();m,e:=ffReadMatch(context.Background(),tx,id);if e!=nil{t.Fatal("read authority",e)};return m
}
func ffReq(t *testing.T,rev int64,kind,card string)FFRequest{t.Helper();id,e:=newID();if e!=nil{t.Fatal(e)};return FFRequest{1,id,rev,kind,card}}
func ffAction(t *testing.T,m *ffMatch)FFRequest{t.Helper();a:=ff.LegalActions(m.Engine)[0];return ffReq(t,m.Private.Revision,a.Type,a.Card)}
func ffDecode(t *testing.T,b []byte)FFView{t.Helper();var v struct{Match FFView};if e:=json.Unmarshal(b,&v);e!=nil||!uuid.MatchString(v.Match.ID){t.Fatal("invalid view",e)};return v.Match}
func ffOpenRoom(t *testing.T,h *Handler,ids []string,n,humans int,visibility string,c FFConfig)ClassicRoomView{
 t.Helper();ctx:=context.Background();r,e:=h.Rooms.Create(ctx,ids[0],"45s",visibility,n);if e!=nil{t.Fatal("room",e)}
 for i:=1;i<n;i++{if i<humans{if visibility=="private"{for j:=0;j<i;j++{if e=h.Store.Relationship(ctx,ids[j],ids[i],"follow",true);e!=nil{t.Fatal(e)};if e=h.Store.Relationship(ctx,ids[i],ids[j],"follow",true);e!=nil{t.Fatal(e)}};r,e=h.Rooms.Change(ctx,ids[0],r.ID,RoomChange{Action:"invite",ExpectedRevision:r.Revision,Seat:i,Target:ids[i]});if e!=nil{t.Fatal("invite",e)};r,e=h.Rooms.Change(ctx,ids[i],r.ID,RoomChange{Action:"accept",ExpectedRevision:r.Revision,Seat:i})}else{r,e=h.Rooms.Change(ctx,ids[i],r.ID,RoomChange{Action:"join",ExpectedRevision:r.Revision,Seat:i})}}else{r,e=h.Rooms.Change(ctx,ids[0],r.ID,RoomChange{Action:"bot",ExpectedRevision:r.Revision,Seat:i,Difficulty:[]string{"easy","medium","hard"}[i%3]})};if e!=nil{t.Fatal("seat admission",n,i,e)}}
 if r.Status!="ready"||len(r.Seats)!=n{t.Fatal("room not ready")}
 if _,e=h.FortyFives.Start(ctx,ids[0],r.ID,r.Revision);!errors.Is(e,ErrConflict){t.Fatal("start without consent",e)}
 l,e:=h.FortyFives.Configure(ctx,ids[0],r.ID,r.Revision,c);if e!=nil{t.Fatal("configure",e)}
 if _,e=h.FortyFives.Ready(ctx,ids[0],r.ID,r.Revision,true);!errors.Is(e,ErrConflict){t.Fatal("stale consent",e)}
 r.Revision=l.Revision;for i:=0;i<humans;i++{if _,e=h.FortyFives.Ready(ctx,ids[i],r.ID,r.Revision,true);e!=nil{t.Fatal("ready",e)}}
 return r
}
func ffStartTest(t *testing.T,h *Handler,ids []string,r ClassicRoomView)FFView{t.Helper();v,e:=h.FortyFives.Start(context.Background(),ids[0],r.ID,r.Revision);if e!=nil{t.Fatal("start",e)};return v}
func ffAdvanceWork(t *testing.T,s *FortyFivesMatches,m *ffMatch){
 t.Helper();if m.Private.WorkAt<=0{t.Fatal("missing due time")};at:=m.Private.WorkAt
 if e:=s.workWithClock(context.Background(),m.Private.ID,func(context.Context,*sql.Tx)(int64,error){return at,nil});e!=nil{t.Fatal("worker",e)}
}
func ffDurableCounts(t *testing.T,s *Store,id string)(int64,int,int,int){
 t.Helper();var rev int64;var events,requests,results int
 e:=s.DB.QueryRow("SELECT revision,(SELECT count(*) FROM bg_account_social.ff_events WHERE match_id=$1),(SELECT count(*) FROM bg_account_social.ff_requests WHERE match_id=$1),(SELECT count(*) FROM bg_account_social.ff_results WHERE match_id=$1) FROM bg_account_social.ff_matches WHERE id=$1",id).Scan(&rev,&events,&requests,&results);if e!=nil{t.Fatal(e)};return rev,events,requests,results
}
func TestFF08AuthenticatedLifecycle(t *testing.T){
 store,h,ids,cookies:=ffFixture(t);ctx:=context.Background();svc:=h.FortyFives
 if w:=request(h,"POST","/v1/classic-rooms",body(map[string]any{"gameId":"45s","visibility":"public","seatCount":7}),cookies[0]);w.Code!=400{t.Fatal("invalid seating",w.Code)}
 c:=ffDefaultConfig();c.TurnSeconds=30;r:=ffOpenRoom(t,h,ids,4,2,"private",c)
 if w:=request(h,"GET","/v1/classic-rooms/"+r.ID,"",cookies[4]);w.Code!=404{t.Fatal("private room exposed",w.Code)}
 if w:=request(h,"GET",ffBase+"/rooms/"+r.ID+"/ready","",cookies[4]);w.Code!=404{t.Fatal("private configuration exposed",w.Code)}
 if _,e:=svc.Configure(ctx,ids[1],r.ID,r.Revision,c);!errors.Is(e,ErrForbidden){t.Fatal("nonhost configure",e)}
 if w:=request(h,"POST",ffBase,body(map[string]any{"roomId":r.ID,"expectedRevision":r.Revision}),cookies[1]);w.Code!=403{t.Fatal("nonhost start",w.Code)}
 w:=request(h,"POST",ffBase,body(map[string]any{"roomId":r.ID,"expectedRevision":r.Revision}),cookies[0]);if w.Code!=201{t.Fatal("HTTP start",w.Code,w.Body.String())};v:=ffDecode(t,w.Body.Bytes());id:=v.ID
 if w=request(h,"GET",ffBase+"/"+id,"");w.Code!=401{t.Fatal("unauthenticated read",w.Code)}
 if w=request(h,"GET",ffBase+"/"+id,"",cookies[4]);w.Code!=404{t.Fatal("private match read",w.Code)}
 if w=request(h,"GET",ffBase+"/rooms/"+r.ID+"/match","",cookies[0]);w.Code!=200||ffDecode(t,w.Body.Bytes()).ID!=id{t.Fatal("room reconnect",w.Code)}
 // Compare both projections in the same decoded wire representation. Nested
 // typed structs and decoded JSON maps have different key serialization orders.
 m:=ffReadTest(t,svc,id);for i:=0;i<2;i++{w=request(h,"GET",ffBase+"/"+id,"",cookies[i]);if w.Code!=200{t.Fatal("participant read",w.Code)};actual:=ffDecode(t,w.Body.Bytes());var expected FFView;if e:=json.Unmarshal(ffJSON(ffProject(m,ids[i],0)),&expected);e!=nil{t.Fatal("expected wire projection",e)};if !bytes.Equal(ffJSON(actual),ffJSON(expected)){t.Fatal("projection",i,"wire projection differs from authority")}}
 for ffIsBot(m,*m.Engine.Active){ffAdvanceWork(t,svc,m);m=ffReadTest(t,svc,id)}
 actor:=*m.Engine.Active;action:=ffAction(t,m);path:=ffBase+"/"+id+"/action"
 deny:=func(who int,raw string,code int){t.Helper();a,b,c,d:=ffDurableCounts(t,store,id);w:=request(h,"POST",path,raw,cookies[who]);aa,bb,cc,dd:=ffDurableCounts(t,store,id);if w.Code!=code||a!=aa||b!=bb||c!=cc||d!=dd{t.Fatal("denial",w.Code,code,w.Body.String())}}
 deny(1-actor,body(action),409);deny(4,body(action),404)
 deny(actor,strings.Replace(body(action),`"version":1`,`"version":1,"seat":0`,1),400)
 deny(actor,strings.Replace(body(action),`"version":1`,`"version":1,"version":1`,1),400)
 if m.Engine.Phase=="trick"{foreign:=m.Engine.Hands[(actor+1)%4][0];deny(actor,body(ffReq(t,m.Private.Revision,"play",foreign)),409)}
 // Two independent connections race on one accepted revision and one request id.
 db,e:=sql.Open("postgres",os.Getenv("ACCOUNT420_TEST_DSN"));if e!=nil{t.Fatal(e)};defer db.Close();other:=&FortyFivesMatches{Store:&Store{DB:db}}
 before,events,requests,results:=ffDurableCounts(t,store,id);var wg sync.WaitGroup;out:=make(chan error,2);barrier:=make(chan struct{})
 for _,s:=range []*FortyFivesMatches{svc,other}{wg.Add(1);go func(s *FortyFivesMatches){defer wg.Done();<-barrier;_,e:=s.Act(ctx,ids[actor],id,action);out<-e}(s)}
 close(barrier);wg.Wait();close(out);for e:=range out{if e!=nil{t.Fatal("idempotent race",e)}}
 after,ev,rq,rs:=ffDurableCounts(t,store,id);if after!=before+1||ev!=events+1||rq!=requests+1||rs!=results{t.Fatal("duplicate mutation")}
 changed:=action;changed.Type="heartbeat";changed.Card="";if _,e=other.Act(ctx,ids[actor],id,changed);!errors.Is(e,ErrConflict){t.Fatal("request id collision",e)}
 if _,e=other.Act(ctx,ids[actor],id,ffReq(t,before,"heartbeat",""));!errors.Is(e,ErrConflict){t.Fatal("stale revision",e)}
 m=ffReadTest(t,svc,id);disconnect:=ffReq(t,m.Private.Revision,"disconnect","");v,e=svc.Act(ctx,ids[0],id,disconnect);if e!=nil{t.Fatal("disconnect",e)}
 v,e=other.Act(ctx,ids[0],id,ffReq(t,v.Revision,"reconnect",""));if e!=nil||v.Seat!=0{t.Fatal("reconnect",e)}
 // An independent OS process opens a new database connection and reconstructs
 // the complete authority from durable private records, not process memory.
 expected,e:=other.Get(ctx,ids[0],id);if e!=nil{t.Fatal(e)}
 proc:=exec.Command(os.Args[0],"-test.run=^TestFF08ColdProcess$","-test.v");proc.Env=append(os.Environ(),"FF08_COLD_MATCH="+id,"FF08_COLD_VIEWER="+ids[0],"FF08_COLD_DIGEST="+fmt.Sprintf("%x",ffDigest(expected)))
 log,e:=proc.CombinedOutput();if e!=nil||!bytes.Contains(log,[]byte("FF08_COLD_PASS")){t.Fatal("cold process",e,string(log))}
 m=ffReadTest(t,svc,id);v,e=svc.Act(ctx,ids[1],id,ffReq(t,m.Private.Revision,"abandon",""));if e!=nil||v.Seat!=-1{t.Fatal("substitute",e)}
 if _,e=svc.Act(ctx,ids[1],id,ffReq(t,v.Revision,"reconnect",""));!errors.Is(e,ErrForbidden){t.Fatal("substitution reverted",e)}
 v,e=svc.Act(ctx,ids[0],id,ffReq(t,v.Revision,"abandon",""));if e!=nil||v.Status!="abandoned"{t.Fatal("abandon terminal",e)}
 _,_,_,rs=ffDurableCounts(t,store,id);if rs!=1{t.Fatal("missing result")}
 t.Log("FF08 authenticated admission, privacy, idempotency, reconnect, independent process and abandonment PASS")
}
func TestFF08ColdProcess(t *testing.T){
 id:=os.Getenv("FF08_COLD_MATCH");if id==""{t.Log("helper invoked by lifecycle test");return}
 db,e:=sql.Open("postgres",os.Getenv("ACCOUNT420_TEST_DSN"));if e!=nil{t.Fatal(e)};defer db.Close();svc:=&FortyFivesMatches{Store:&Store{DB:db}}
 v,e:=svc.Get(context.Background(),os.Getenv("FF08_COLD_VIEWER"),id);if e!=nil||fmt.Sprintf("%x",ffDigest(v))!=os.Getenv("FF08_COLD_DIGEST"){t.Fatal("cold projection mismatch",e)}
 t.Log("FF08_COLD_PASS")
}
func TestFF08PostgresEndurance(t *testing.T){
 store,h,ids,_:=ffFixture(t);svc:=h.FortyFives;ctx:=context.Background();actions,matches,projections,robDecisions:=0,0,0,0
 for _,n:=range []int{2,3,4,5,6,8,10}{
  c:=ffDefaultConfig();c.TurnSeconds=0
  r:=ffOpenRoom(t,h,ids,n,1,"public",c);v:=ffStartTest(t,h,ids,r);id:=v.ID
  for step:=0;step<1800;step++{
   m:=ffReadTest(t,svc,id)
   if m.Private.Status=="complete"{matches++;_,events,_,results:=ffDurableCounts(t,store,id);if events!=int(m.Private.Revision)||results!=1{t.Fatal("terminal journal",n)};break}
   if m.Private.Status!="active"{t.Fatal("unexpected abandonment",n)}
   spectator,e:=svc.Get(ctx,ids[4],id);if e!=nil||spectator.Seat!=-1||len(spectator.State["hand"].([]string))!=0||len(spectator.State["legalActions"].([]ff.Action))!=0{t.Fatal("public spectator",n,e)};projections++
   seat:=*m.Engine.Active
   if m.Engine.Phase=="rob"{robDecisions++}
   if ffIsBot(m,seat)||m.Engine.Phase=="deal"||m.Engine.Phase=="hand-settlement"||m.Engine.Phase=="setup"{ffAdvanceWork(t,svc,m)}else{if _,e=svc.Act(ctx,ids[0],id,ffAction(t,m));e!=nil{t.Fatal("human action",n,step,e)}}
   actions++
   if step==1799{t.Fatal("endurance limit",n)}
  }
 }
 if matches!=7{t.Fatal("missing completed configurations",matches)}
 // A due timed human is substituted exactly once; the other human continues.
 c:=ffDefaultConfig();c.TurnSeconds=15;r:=ffOpenRoom(t,h,ids,2,2,"public",c);v:=ffStartTest(t,h,ids,r);m:=ffReadTest(t,svc,v.ID);active:=*m.Engine.Active
 if m.Private.Deadline<=0{t.Fatal("missing persisted timer")}
 ffAdvanceWork(t,svc,m);m=ffReadTest(t,svc,v.ID)
 if !m.Private.Presence[active].Substituted||ffAllHumansGone(m)||m.Private.Status!="active"{t.Fatal("timeout substitution")}
 if _,e:=svc.Act(ctx,ids[active],v.ID,ffReq(t,m.Private.Revision,"reconnect",""));!errors.Is(e,ErrForbidden){t.Fatal("expired controller reclaimed",e)}
 // Expired disconnect and worker recovery across separate service instances.
 survivor:=1-active;v,e:=svc.Act(ctx,ids[survivor],v.ID,ffReq(t,m.Private.Revision,"disconnect",""));if e!=nil{t.Fatal(e)}
 m=ffReadTest(t,svc,v.ID);due:=m.Private.Presence[survivor].DisconnectUntil
 if e=svc.workWithClock(ctx,v.ID,func(context.Context,*sql.Tx)(int64,error){return due,nil});e!=nil{t.Fatal(e)}
 m=ffReadTest(t,svc,v.ID);if m.Private.Status!="abandoned"{t.Fatal("expired abandonment")}
 t.Logf("FF08_ENDURANCE matches=%d actions=%d spectator_projections=%d rob_decisions=%d timer_substitution=true",matches,actions,projections,robDecisions)
}
