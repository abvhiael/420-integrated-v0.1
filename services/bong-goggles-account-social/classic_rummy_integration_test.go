//go:build account420_integration

package social

import(
 "bytes"
 "context"
 "database/sql"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "net/http"
 "net/url"
 "os"
 "os/exec"
 "reflect"
 "strings"
 "sync"
 "testing"
 "time"
 ru "github.com/420integrated/420-integrated/packages/rummy"
)
const rumBase="/v1/rummy-matches"
func rum07Fixture(t *testing.T)(*Store,*Handler,*fakeBroker,[]string,[]*http.Cookie){
 t.Helper();if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("isolated PostgreSQL required")}
 store,broker,_,h:=fixture(t);messages,e:=NewMessageService(store,bytes.Repeat([]byte{41},32));if e!=nil{t.Fatal(e)};games,e:=NewAccountGames(store);if e!=nil{t.Fatal(e)};if e=h.EnableAccountExtras(messages,games);e!=nil{t.Fatal(e)};rooms,e:=NewClassicRooms(store);if e!=nil{t.Fatal(e)};if e=h.EnableClassicRooms(rooms);e!=nil{t.Fatal(e)}
 ids:=[]string{};cookies:=[]*http.Cookie{};for i:=0;i<5;i++{id,e:=newID();if e!=nil{t.Fatal(e)};ids=append(ids,id);cookies=append(cookies,bc05Login(t,h,broker,id,fmt.Sprintf("198.51.100.%d",170+i)))}
 if w:=request(h,"POST","/v1/classic-rooms",body(map[string]any{"gameId":"rummy","visibility":"public","seatCount":2}),cookies[0]);w.Code!=404{t.Fatal("disabled room admission",w.Code)}
 h.Rummy=&RummyMatches{Store:store};return store,h,broker,ids,cookies
}
func rumDecode(t *testing.T,raw []byte)RummyView{t.Helper();var x struct{Match RummyView};if e:=json.Unmarshal(raw,&x);e!=nil{t.Fatal(e)};return x.Match}
func rumRoom(t *testing.T,h *Handler,cookies []*http.Cookie,n,humans int,variant string)ClassicRoomView{
 t.Helper();r:=bc05Create(t,h,cookies[0],"rummy","public",n)
 for i:=1;i<n;i++{var code int;if i<humans{code,r=bc05Change(t,h,cookies[i],r.ID,r.Revision,i,"join",nil)}else{code,r=bc05Change(t,h,cookies[0],r.ID,r.Revision,i,"bot",map[string]any{"difficulty":[]string{"easy","medium","hard"}[(i-1)%3]})};if code!=200{t.Fatal("reserve seat",code)}}
 if r.Status!="ready"{t.Fatal("room not ready")};if w:=request(h,"POST",rumBase,body(map[string]any{"roomId":r.ID}),cookies[0]);w.Code!=409{t.Fatal("start without consent",w.Code)}
 config:=map[string]any{"expectedRevision":r.Revision,"config":map[string]any{"variant":variant,"kind":"hands","target":1}}
 w:=request(h,"POST",rumBase+"/rooms/"+r.ID+"/config",body(config),cookies[0]);if w.Code!=200{t.Fatal("configure",w.Code,w.Body.String())};var l RummyLobby;if e:=json.Unmarshal(w.Body.Bytes(),&l);e!=nil{t.Fatal(e)}
 if l.Revision!=r.Revision+1{t.Fatal("config revision")};if w=request(h,"POST",rumBase+"/rooms/"+r.ID+"/ready",body(map[string]any{"expectedRevision":r.Revision,"ready":true,"avatar":"avatar-01"}),cookies[0]);w.Code!=409{t.Fatal("stale consent",w.Code)}
 r.Revision=l.Revision;for i:=0;i<humans;i++{w=request(h,"POST",rumBase+"/rooms/"+r.ID+"/ready",body(map[string]any{"expectedRevision":r.Revision,"ready":true,"avatar":rummyAvatar(i+10)}),cookies[i]);if w.Code!=200{t.Fatal("ready",w.Code,w.Body.String())}};return r
}
func rumStart(t *testing.T,h *Handler,cookie *http.Cookie,r ClassicRoomView)RummyView{t.Helper();w:=request(h,"POST",rumBase,body(map[string]any{"roomId":r.ID}),cookie);if w.Code!=201{t.Fatal("start",w.Code,w.Body.String())};return rumDecode(t,w.Body.Bytes())}
func rumState(t *testing.T,db *sql.DB,id string)ru.State{t.Helper();var raw []byte;var s ru.State;if e:=db.QueryRow("SELECT state FROM bg_account_social.rummy_matches WHERE id=$1",id).Scan(&raw);e!=nil{t.Fatal(e)};if json.Unmarshal(raw,&s)!=nil{t.Fatal("invalid persisted state")};return s}
func rumReq(t *testing.T,s ru.State,a ru.Action)RummyRequest{t.Helper();id,e:=newID();if e!=nil{t.Fatal(e)};p:=map[string]any{};for k,v:=range a{if k!="type"{p[k]=v}};return RummyRequest{ru.Version,id,s.Revision,a["type"].(string),rummyJSON(p)}}
func rumAssertPrivate(t *testing.T,s ru.State,v RummyView){t.Helper();if v.Seat<0||v.Seat>=s.PlayerCount||len(v.Seats)!=s.PlayerCount{t.Fatal("seat mismatch")};for _,k:=range []string{"stock","hands","discard","commandLedger","disconnectedUntil","playedBefore","rummyEligibleThisTurn"}{if _,ok:=v.State[k];ok{t.Fatal("concealed key",k)}};if s.Status=="active"{if v.State["revealedHands"]!=nil{b:=rummyJSON(v.State["revealedHands"]);if string(b)!="null"{t.Fatal("revealed active hands")}}};if !bytes.Equal(rummyJSON(v.State["hand"]),rummyJSON(s.Hands[v.Seat])){t.Fatal("own hand mismatch")};expected,e:=ru.SeatProjection(s,v.Seat);if e!=nil||!bytes.Equal(rummyCanonical(rummyJSON(expected)),rummyCanonical(rummyJSON(v.State))){t.Fatal("projection not exact")}}
func TestRUM07AuthenticatedTransactions(t *testing.T){
 store,h,broker,ids,cookies:=rum07Fixture(t);ctx:=context.Background();if w:=request(h,"GET",rumBase,"");w.Code!=401{t.Fatal("anonymous",w.Code)}
 priv:=bc05Create(t,h,cookies[0],"rummy","private",2);if w:=request(h,"GET",rumBase+"/rooms/"+priv.ID+"/ready","",cookies[4]);w.Code!=404{t.Fatal("private consent leak",w.Code)};if code,_:=bc05Change(t,h,cookies[4],priv.ID,priv.Revision,1,"join",nil);code!=404{t.Fatal("private join leak",code)}
 for _,cfg:=range []struct{n,humans int;variant string}{{2,2,"classic"},{3,1,"joker"},{4,1,"classic"}}{t.Run(fmt.Sprintf("%d-seats",cfg.n),func(t *testing.T){
  room:=rumRoom(t,h,cookies,cfg.n,cfg.humans,cfg.variant);v:=rumStart(t,h,cookies[0],room);id:=v.ID;if dup:=rumStart(t,h,cookies[0],room);dup.ID!=id{t.Fatal("duplicate genesis")}
  if w:=request(h,"GET",rumBase+"/"+id,"",cookies[4]);w.Code!=404{t.Fatal("outsider",w.Code)}
  st:=rumState(t,store.DB,id);for i:=0;i<cfg.humans;i++{pv,e:=h.Rummy.Get(ctx,ids[i],id);if e!=nil{t.Fatal(e)};rumAssertPrivate(t,st,pv)}
  if cfg.humans==2{
   actor:=*st.Turn;req:=rumReq(t,st,ru.Action{"type":"DRAW_STOCK"});path:=rumBase+"/"+id+"/action"
   if w:=request(h,"POST",path,body(req),cookies[1-actor]);w.Code!=409{t.Fatal("wrong turn",w.Code)}
   malformed:=map[string]any{"version":ru.Version,"requestId":req.RequestID,"expectedRevision":st.Revision,"type":"DRAW_STOCK","payload":map[string]any{"deck":[]string{"clubs-a"}}}
   if w:=request(h,"POST",path,body(malformed),cookies[actor]);w.Code!=400{t.Fatal("client deck",w.Code)}
   w:=request(h,"POST",path,body(req),cookies[actor]);if w.Code!=200{t.Fatal("draw",w.Code,w.Body.String())};accepted:=rumDecode(t,w.Body.Bytes());if accepted.AcceptedRevision!=st.Revision+1{t.Fatal("accepted revision")}
   // Identical concurrent retry across separate service instances commits once.
   nowState:=rumState(t,store.DB,id);discard:=ru.LegalActions(nowState,actor)[0];x:=rumReq(t,nowState,discard)
   var wg sync.WaitGroup;errs:=make(chan error,2);for i:=0;i<2;i++{wg.Add(1);go func(){defer wg.Done();fresh:=&RummyMatches{Store:store};got,e:=fresh.Act(ctx,ids[actor],id,x);if e==nil&&got.AcceptedRevision!=nowState.Revision+1{e=ErrConflict};errs<-e}()};wg.Wait();close(errs);for e:=range errs{if e!=nil{t.Fatal("idempotent race",e)}}
   next:=rumState(t,store.DB,id);if next.Revision!=nowState.Revision+1{t.Fatal("double move")};bad:=x;bad.Type="LEAVE";bad.Payload=rummyJSON(map[string]any{});if _,e:=h.Rummy.Act(ctx,ids[actor],id,bad);!errors.Is(e,ErrConflict){t.Fatal("reused id",e)};stale:=rumReq(t,nowState,ru.Action{"type":"LEAVE"});if _,e:=h.Rummy.Act(ctx,ids[actor],id,stale);!errors.Is(e,ErrConflict){t.Fatal("stale revision",e)}
   deadline:=*next.DeadlineMs;disconnect:=rumReq(t,next,ru.Action{"type":"DISCONNECT"});if _,e:=h.Rummy.Act(ctx,ids[actor],id,disconnect);e!=nil{t.Fatal(e)};dis:=rumState(t,store.DB,id);if dis.Connected[actor]||*dis.DeadlineMs!=deadline{t.Fatal("disconnect clock")};reconnect:=rumReq(t,dis,ru.Action{"type":"RECONNECT"});if _,e:=h.Rummy.Act(ctx,ids[actor],id,reconnect);e!=nil{t.Fatal(e)};st=rumState(t,store.DB,id);if !st.Connected[actor]||*st.DeadlineMs!=deadline{t.Fatal("reconnect reset clock")}
   // Startup migrations must be replayable over already-created Rummy rooms.
   if e:=Migrate(ctx,store.DB);e!=nil{t.Fatal("migration replay",e)}
   // Actual cold OS process, new DB connection, no verified-tip cache.
   exe,e:=os.Executable();if e!=nil{t.Fatal(e)};cmd:=exec.Command(exe,"-test.run=^TestRUM07ColdChild$","-test.v");broker.mu.Lock();tokens:=rummyJSON(broker.tokens);broker.mu.Unlock();key:=h.SignOn.key;cmd.Env=append(os.Environ(),"RUM07_CHILD_ID="+id,"RUM07_CHILD_VIEWER="+ids[actor],"RUM07_CHILD_REV="+fmt.Sprint(st.Revision),"RUM07_CHILD_KEY="+hex.EncodeToString(key[:]),"RUM07_CHILD_TOKENS="+string(tokens),"RUM07_CHILD_COOKIE_NAME="+cookies[actor].Name,"RUM07_CHILD_COOKIE_VALUE="+cookies[actor].Value,"RUM07_CHILD_REPLAY="+string(rummyJSON(x)),"RUM07_CHILD_ACCEPTED="+fmt.Sprint(nowState.Revision+1));if b,e:=cmd.CombinedOutput();e!=nil{t.Fatal("cold process",e,string(b))}else if !bytes.Contains(b,[]byte("RUM07 COLD SERVICE PROCESS PASS")){t.Fatal("cold process marker absent")}else{t.Log("RUM07 COLD SERVICE PROCESS PASS")}
  }
  // Execute real bot worker transactions and full server-authoritative settlement.
  botMoves:=0;for i:=0;i<700;i++{st=rumState(t,store.DB,id);if st.Status!="active"{break};actor:=*st.Turn;seat:=v.Seats[actor];if seat.Difficulty!=""{if _,e:=store.DB.Exec("UPDATE bg_account_social.rummy_matches SET work_at=clock_timestamp()-interval '1 second' WHERE id=$1",id);e!=nil{t.Fatal(e)};if e:=h.Rummy.work(ctx,id);e!=nil{t.Fatal("bot work",e)};botMoves++}else{p,e:=ru.SeatProjection(st,actor);if e!=nil{t.Fatal(e)};a,e:=rummyComputer(p,"hard");if e!=nil{t.Fatal(e)};if _,e=h.Rummy.Act(ctx,seat.Subject,id,rumReq(t,st,a));e!=nil{t.Fatal("human action",e)}}}
  st=rumState(t,store.DB,id);if st.Status!="complete"||cfg.humans<cfg.n&&botMoves==0{t.Fatal("match did not complete",st.Status,botMoves)};if e:=ru.AssertConservation(st);e!=nil{t.Fatal(e)}
  var hands,results,stats,events int;for q,dst:=range map[string]*int{"rummy_hands":&hands,"rummy_results":&results,"rummy_statistics":&stats,"rummy_events":&events}{if e:=store.DB.QueryRow("SELECT count(*) FROM bg_account_social."+q+" WHERE match_id=$1",id).Scan(dst);e!=nil{t.Fatal(e)}};if hands!=1||results!=1||stats!=cfg.humans||int64(events)!=st.Revision{t.Fatal("settlement/event counts",hands,results,stats,events,st.Revision)}
  cold:=&RummyMatches{Store:store};a,e:=h.Rummy.Get(ctx,ids[0],id);if e!=nil{t.Fatal(e)};b,e:=cold.Get(ctx,ids[0],id);if e!=nil||!reflect.DeepEqual(a,b){t.Fatal("cold terminal projection",e)};history,e:=cold.History(ctx,ids[0]);if e!=nil||history["matches"].(int64)<1{t.Fatal("history",e)}
 })}
 // Time advances from server-owned clock; no forged client deadline or score.
 room:=rumRoom(t,h,cookies,2,2,"joker");v:=rumStart(t,h,cookies[0],room);s:=rumState(t,store.DB,v.ID);h.Rummy.mu.Lock();h.Rummy.clockUTC=*s.DeadlineMs;h.Rummy.clockAnchor=time.Now();h.Rummy.mu.Unlock()
 if _,e:=h.Rummy.Get(ctx,ids[0],v.ID);e!=nil{t.Fatal(e)};s=rumState(t,store.DB,v.ID);if s.Status!="abandoned"||s.Abandonment==nil{t.Fatal("timeout not persisted")};var count int;if e:=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.rummy_results WHERE match_id=$1",v.ID).Scan(&count);e!=nil||count!=1{t.Fatal("abandonment settlement",e,count)}
 fresh:=&RummyMatches{Store:store};room=rumRoom(t,h,cookies,2,2,"classic");h.Rummy=fresh;v=rumStart(t,h,cookies[0],room);s=rumState(t,store.DB,v.ID);req:=rumReq(t,s,ru.Action{"type":"LEAVE"});if _,e:=fresh.Act(ctx,ids[0],v.ID,req);e!=nil{t.Fatal("explicit abandonment",e)};if got,e:=fresh.Act(ctx,ids[0],v.ID,req);e!=nil||got.AcceptedRevision!=s.Revision+1{t.Fatal("abandonment replay",e)};if rumState(t,store.DB,v.ID).Status!="abandoned"{t.Fatal("explicit leave not persisted")}
 t.Log("RUM07 AUTHENTICATED TRANSACTIONS AND SETTLEMENT PASS")
}
func TestRUM07ColdChild(t *testing.T){
 id:=os.Getenv("RUM07_CHILD_ID");if id==""{return};db,e:=sql.Open("postgres",os.Getenv("ACCOUNT420_TEST_DSN"));if e!=nil{t.Fatal(e)};defer db.Close();store,e:=NewStore(db);if e!=nil{t.Fatal(e)}
 key,e:=hex.DecodeString(os.Getenv("RUM07_CHILD_KEY"));if e!=nil{t.Fatal(e)};tokens:=map[string]string{};if json.Unmarshal([]byte(os.Getenv("RUM07_CHILD_TOKENS")),&tokens)!=nil{t.Fatal("invalid broker fixture")};broker:=&fakeBroker{codes:map[string]string{},tokens:tokens};sso,e:=NewSignOn(store,broker,key);if e!=nil{t.Fatal(e)};h,e:=NewHandler(store,sso,"https://bonggoggles.420integrated.org");if e!=nil{t.Fatal(e)};h.Rummy=&RummyMatches{Store:store}
 cookie:=&http.Cookie{Name:os.Getenv("RUM07_CHILD_COOKIE_NAME"),Value:os.Getenv("RUM07_CHILD_COOKIE_VALUE")};path:=rumBase+"/"+id;w:=request(h,"GET",path,"",cookie);if w.Code!=200{t.Fatal("cold authenticated read",w.Code)};v:=rumDecode(t,w.Body.Bytes());if fmt.Sprint(v.State["revision"])!=os.Getenv("RUM07_CHILD_REV")||v.Seats[v.Seat].Subject!=os.Getenv("RUM07_CHILD_VIEWER"){t.Fatal("cold revision/seat mismatch")}
 w=request(h,"POST",path+"/action",os.Getenv("RUM07_CHILD_REPLAY"),cookie);if w.Code!=200{t.Fatal("cold authenticated retry",w.Code)};again:=rumDecode(t,w.Body.Bytes());if fmt.Sprint(again.AcceptedRevision)!=os.Getenv("RUM07_CHILD_ACCEPTED")||!reflect.DeepEqual(v.State,again.State){t.Fatal("cold idempotency mismatch")}
 t.Log("RUM07 COLD SERVICE PROCESS PASS")
}
func TestRUM07RestrictedGrants(t *testing.T){store,_,_,_,_:=rum07Fixture(t);ctx:=context.Background();id,e:=newID();if e!=nil{t.Fatal(e)};role:="rum07_"+strings.ReplaceAll(id,"-","");if _,e=store.DB.Exec("CREATE ROLE "+role+" NOLOGIN");e!=nil{t.Fatal(e)};defer func(){_,_=store.DB.Exec("DROP OWNED BY "+role);_,_=store.DB.Exec("DROP ROLE "+role)}();if _,e=store.DB.Exec("GRANT USAGE ON SCHEMA bg_account_social TO "+role);e!=nil{t.Fatal(e)};grants,e:=os.ReadFile("../../deployments/bong-goggles-rummy/runtime-grants.sql");if e!=nil{t.Fatal(e)};if _,e=store.DB.Exec(strings.ReplaceAll(string(grants),":\"runtime_role\"",role));e!=nil{t.Fatal(e)};dsn,e:=url.Parse(os.Getenv("ACCOUNT420_TEST_DSN"));if e!=nil{t.Fatal(e)};q:=dsn.Query();q.Set("options","-c role="+role);dsn.RawQuery=q.Encode();db,e:=sql.Open("postgres",dsn.String());if e!=nil{t.Fatal(e)};defer db.Close();restricted,e:=NewStore(db);if e!=nil{t.Fatal(e)};if e=restricted.ReadyRummy(ctx);e!=nil{t.Fatal("restricted role",e)};if _,e=store.DB.Exec("GRANT UPDATE ON bg_account_social.rummy_events TO "+role);e!=nil{t.Fatal(e)};if e=restricted.ReadyRummy(ctx);!errors.Is(e,ErrUnavailable){t.Fatal("mutable journal accepted",e)};t.Log("RUM07 RESTRICTED GRANTS PASS")}
