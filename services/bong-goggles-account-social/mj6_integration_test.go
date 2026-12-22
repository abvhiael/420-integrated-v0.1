//go:build account420_integration

package social

import (
 "bytes"
 "context"
 "encoding/hex"
 "encoding/json"
 "database/sql"
 "fmt"
 "net"
 "net/http"
 "net/http/httptest"
 "os"
 "os/exec"
 "path/filepath"
 "reflect"
 "testing"
 "time"
 mj "github.com/420integrated/420-integrated/services/bong-goggles-account-social/mahjongwall"
)

const mjTestBase="/v1/mahjong-matches"
func mjFixture(t *testing.T)(*Store,*Handler,*fakeBroker,[]string,[]*http.Cookie){
 t.Helper();if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("isolated PostgreSQL required")}
 store,broker,_,h:=fixture(t);messages,e:=NewMessageService(store,bytes.Repeat([]byte{42},32));if e!=nil{t.Fatal(e)}
 games,e:=NewAccountGames(store);if e!=nil{t.Fatal(e)};if e=h.EnableAccountExtras(messages,games);e!=nil{t.Fatal(e)}
 rooms,e:=NewClassicRooms(store);if e!=nil{t.Fatal(e)};if e=h.EnableClassicRooms(rooms);e!=nil{t.Fatal(e)}
 // Owner-only fixture connection provisions seats and injected fault times.
 // Production startup readiness is independently tested with restricted role.
 h.Mahjong=&MahjongMatches{store}
 ids:=[]string{};cookies:=[]*http.Cookie{}
 for i:=0;i<5;i++{id,e:=newID();if e!=nil{t.Fatal(e)};ids=append(ids,id);cookies=append(cookies,bc05Login(t,h,broker,id,fmt.Sprintf("198.51.100.%d",150+i)))}
 return store,h,broker,ids,cookies
}
func mjResponse(t *testing.T,w *httptest.ResponseRecorder,code int)MahjongView{
 t.Helper();if w.Code!=code{t.Fatalf("HTTP %d expected %d: %s",w.Code,code,w.Body.String())};var v struct{Match MahjongView};if e:=json.Unmarshal(w.Body.Bytes(),&v);e!=nil{t.Fatal(e)};return v.Match
}
func mjRoom(t *testing.T,h *Handler,cookies []*http.Cookie,humans int)ClassicRoomView{
 t.Helper();r:=bc05Create(t,h,cookies[0],"mahjong","public",4)
 for i:=1;i<4;i++{var status int;if i<humans{status,r=bc05Change(t,h,cookies[i],r.ID,r.Revision,i,"join",nil)}else{status,r=bc05Change(t,h,cookies[0],r.ID,r.Revision,i,"bot",map[string]any{"difficulty":[]string{"easy","medium","hard"}[i-1]})};if status!=200{t.Fatal("room seat",status)}}
 if r.Status!="ready"{t.Fatal("ready",r.Status)};return r
}
func mjStart(t *testing.T,h *Handler,cookies []*http.Cookie,humans int)MahjongView{
 t.Helper();r:=mjRoom(t,h,cookies,humans);return mjResponse(t,request(h,"POST",mjTestBase,body(map[string]string{"roomId":r.ID}),cookies[0]),201)
}
func mjGet(t *testing.T,h *Handler,id string,c *http.Cookie)MahjongView{
 t.Helper();return mjResponse(t,request(h,"GET",mjTestBase+"/"+id,"",c),200)
}
func mjAction(t *testing.T,v MahjongView,c mj.HandCommand)MahjongAction{
 t.Helper();raw,e:=json.Marshal(c);if e!=nil{t.Fatal(e)};return MahjongAction{bc06ActionID(t),v.Revision,v.State.HandNumber,"move",raw}
}
func mjReadRaw(t *testing.T,db *sql.DB,id string)mj.MatchSnapshot{
 t.Helper();var raw []byte;if e:=db.QueryRow("SELECT state FROM bg_account_social.mahjong_matches WHERE id=$1",id).Scan(&raw);e!=nil{t.Fatal(e)};var s mj.MatchSnapshot;if e:=json.Unmarshal(raw,&s);e!=nil{t.Fatal(e)};return s
}
func mjDue(t *testing.T,db *sql.DB,id string,expire bool){
 t.Helper();q:="UPDATE bg_account_social.mahjong_matches SET work_at=clock_timestamp()-interval '1 second' WHERE id=$1 AND work_at IS NOT NULL";if expire{q="UPDATE bg_account_social.mahjong_matches SET work_at=clock_timestamp()-interval '1 second',claim_deadline=clock_timestamp()-interval '1 second' WHERE id=$1 AND claim_deadline IS NOT NULL"}
 if _,e:=db.Exec(q,id);e!=nil{t.Fatal(e)}
}
func TestMJ6AuthenticatedMatrix(t *testing.T){
 store,h,_,ids,cookies:=mjFixture(t);ctx:=context.Background()
 if w:=request(h,"GET",mjTestBase,"");w.Code!=401{t.Fatal("anonymous access",w.Code)}
 for humans:=4;humans>=1;humans--{t.Run(fmt.Sprintf("%dhuman",humans),func(t *testing.T){
  v:=mjStart(t,h,cookies,humans);id:=v.ID
  if v.Revision!=1||len(v.Seats)!=4||v.RulesetBlob!=mj.RulesetBlob{t.Fatal("invalid creation")}
  if same:=mjResponse(t,request(h,"POST",mjTestBase,body(map[string]string{"roomId":v.RoomID}),cookies[0]),201);same.ID!=id||same.Revision!=1{t.Fatal("duplicate start")}
  if w:=request(h,"GET",mjTestBase+"/"+id,"",cookies[4]);w.Code!=404{t.Fatal("outsider",w.Code)}
  if w:=request(h,"POST",mjTestBase+"/"+id+"/action",body(map[string]any{"requestId":bc06ActionID(t),"expectedRevision":1,"handNumber":1,"action":"next"}),cookies[4]);w.Code!=404{t.Fatal("outsider mutation",w.Code)}
  for i:=0;i<4;i++{if (v.Seats[i].Subject!="")!=(i<humans){t.Fatal("seat composition")};if i<humans&&v.Seats[i].Subject!=ids[i]{t.Fatal("seat binding")}}
  raw:=mjReadRaw(t,store.DB,id);for i:=0;i<humans;i++{view:=mjGet(t,h,id,cookies[i]);if !reflect.DeepEqual(view.State.Hand,raw.Hand.Players[i].Hand){t.Fatal("private hand mismatch")};b,_:=json.Marshal(view);for _,other:=range raw.Hand.Wall[raw.Hand.Head:raw.Hand.Tail]{if bytes.Contains(b,[]byte("\""+other+"\"")){t.Fatal("wall leak")}};for j,p:=range raw.Hand.Players{if j!=i{for _,other:=range p.Hand{if bytes.Contains(b,[]byte("\""+other+"\"")){t.Fatal("private hand leak")}}}}}
  // Drive actual authenticated human commands or durable computer scheduler.
  moves,bots,claims:=0,0,0
  for step:=0;step<36;step++{
   raw=mjReadRaw(t,store.DB,id);v=mjGet(t,h,id,cookies[0]);if raw.Phase!="playing"{break}
   seat:=raw.Hand.Turn;if w:=raw.Hand.Window;w!=nil{claims++;seat=-1;for n:=1;n<4;n++{i:=(w.From+n)%4;if w.Responses[i]==nil{seat=i;break}}}
   if seat<0{t.Fatal("unresolved claim")}
   if seat>=humans{mjDue(t,store.DB,id,false);if e:=h.Mahjong.sweepOne(ctx,id);e!=nil{t.Fatal("bot",e)};bots++;continue}
   view:=mjGet(t,h,id,cookies[seat]);if len(view.State.Actions)==0{t.Fatal("missing human legal actions")}
   cmd:=view.State.Actions[0].Command
   for _,a:=range view.State.Actions{if a.Kind=="pass"||a.Kind=="discard"||a.Kind=="draw"{cmd=a.Command;break}}
   a:=mjAction(t,view,cmd);path:=mjTestBase+"/"+id+"/action"
   if moves==0{
    bad:=a;bad.RequestID=bc06ActionID(t);wrong:=cmd;wrong.Seat=(seat+1)%4;bad.Command,_=json.Marshal(wrong)
    if w:=request(h,"POST",path,body(bad),cookies[seat]);w.Code!=403{t.Fatal("seat impersonation",w.Code)}
    bad=a;bad.RequestID=bc06ActionID(t);bad.ExpectedRevision++;if w:=request(h,"POST",path,body(bad),cookies[seat]);w.Code!=409{t.Fatal("stale revision",w.Code)}
   }
   next:=mjResponse(t,request(h,"POST",path,body(a),cookies[seat]),200);if next.Revision!=view.Revision+1{t.Fatal("revision")}
   if moves==0{retry:=mjResponse(t,request(h,"POST",path,body(a),cookies[seat]),200);if retry.Revision!=next.Revision{t.Fatal("duplicate accepted")};bad:=a;bad.ExpectedRevision++;if w:=request(h,"POST",path,body(bad),cookies[seat]);w.Code!=409{t.Fatal("changed replay",w.Code)}}
   moves++
  }
  if moves+bots==0||claims==0||humans<4&&bots==0{t.Fatal("insufficient transitions",moves,bots,claims)}
  t.Logf("MJ6 MATRIX PASS humans=%d bots=%d humanCommands=%d computerCommands=%d claimWindows=%d",humans,4-humans,moves,bots,claims)
 })}
}
func TestMJ6ColdRecovery(t *testing.T){
 store,h,broker,ids,cookies:=mjFixture(t);ctx:=context.Background();v:=mjStart(t,h,cookies,4);id:=v.ID
 // Open real discard claim, leave it interrupted and persist at least one response.
 raw:=mjReadRaw(t,store.DB,id);if raw.Phase!="playing"{t.Fatal("unexpected immediate settlement")}
 a:=mjGet(t,h,id,cookies[raw.Hand.Turn]);var discard mj.HandCommand;for _,x:=range a.State.Actions{if x.Kind=="discard"{discard=x.Command;break}}
 if discard.Type==""{t.Fatal("initial discard missing")}
 accepted:=mjAction(t,a,discard);opened:=mjResponse(t,request(h,"POST",mjTestBase+"/"+id+"/action",body(accepted),cookies[discard.Seat]),200)
 if opened.State.Claim==nil||opened.ClaimDeadline==nil{t.Fatal("no claim window")}
 claimant:=(discard.Seat+1)%4;peer:=mjGet(t,h,id,cookies[claimant]);var pass mj.HandCommand;for _,x:=range peer.State.Actions{if x.Kind=="pass"{pass=x.Command}}
 responded:=mjResponse(t,request(h,"POST",mjTestBase+"/"+id+"/action",body(mjAction(t,peer,pass)),cookies[claimant]),200)
 before:=mjReadRaw(t,store.DB,id);container:=os.Getenv("MJ6_PG_CONTAINER");if container==""{t.Fatal("cold restart container ID required")}
 if out,e:=exec.Command("docker","restart",container).CombinedOutput();e!=nil{t.Fatal("database cold restart",e,string(out))}
 ready:=false;for until:=time.Now().Add(45*time.Second);time.Now().Before(until);{ping,cancel:=context.WithTimeout(ctx,time.Second);e:=store.DB.PingContext(ping);cancel();if e==nil{ready=true;break};time.Sleep(250*time.Millisecond)};if !ready{t.Fatal("database not recovered")}
 // Separate operating-system process uses same DB and genuine session cookie.
 broker.mu.Lock();tokens,e:=json.Marshal(broker.tokens);broker.mu.Unlock();if e!=nil{t.Fatal(e)}
 exe,e:=os.Executable();if e!=nil{t.Fatal(e)};dir:=t.TempDir();readyFile:=filepath.Join(dir,"ready");log,e:=os.Create(filepath.Join(dir,"child.log"));if e!=nil{t.Fatal(e)};defer log.Close()
 child:=exec.Command(exe,"-test.run=^TestMJ6BackendChild$","-test.v");child.Env=append(os.Environ(),"MJ6_CHILD_READY="+readyFile,"MJ6_CHILD_KEY="+hex.EncodeToString(h.SignOn.key[:]),"MJ6_CHILD_TOKENS="+string(tokens));child.Stdout=log;child.Stderr=log
 if e=child.Start();e!=nil{t.Fatal(e)};defer func(){_ =child.Process.Kill();_ =child.Wait()}()
 var addr string;for until:=time.Now().Add(20*time.Second);time.Now().Before(until);{if b,e:=os.ReadFile(readyFile);e==nil&&len(b)>0{addr=string(b);break};time.Sleep(50*time.Millisecond)};if addr==""{t.Fatal("child not ready")}
 req,e:=http.NewRequest("GET","http://"+addr+mjTestBase+"/"+id,nil);if e!=nil{t.Fatal(e)};req.Host="bonggoggles.420integrated.org";req.Header.Set("X-Forwarded-Proto","https");req.AddCookie(cookies[claimant]);client:=http.Client{Timeout:8*time.Second};resp,e:=client.Do(req);if e!=nil{t.Fatal(e)};var got struct{Match MahjongView};e=json.NewDecoder(resp.Body).Decode(&got);resp.Body.Close()
 if e!=nil||resp.StatusCode!=200||got.Match.Revision!=responded.Revision||!reflect.DeepEqual(got.Match.State,responded.State)||!reflect.DeepEqual(before,mjReadRaw(t,store.DB,id)){t.Fatal("cold recovery mismatch",e,resp.StatusCode)}
 // Expiry is one accepted transition even across two service instances.
 mjDue(t,store.DB,id,true);if e=h.Mahjong.sweepOne(ctx,id);e!=nil{t.Fatal(e)};recovered:=&MahjongMatches{store};if e=recovered.sweepOne(ctx,id);e!=nil{t.Fatal(e)}
 final,e:=recovered.Get(ctx,ids[0],id);if e!=nil||final.Revision!=responded.Revision+1||final.State.Claim!=nil{t.Fatal("claim expiry recovery",e)}
 retry:=mjResponse(t,request(h,"POST",mjTestBase+"/"+id+"/action",body(accepted),cookies[discard.Seat]),200);if retry.Revision!=final.Revision{t.Fatal("replayed discard")}
 t.Log("MJ6 COLD RECOVERY PASS database restart, separate backend process, interrupted claim, replay")
}
func TestMJ6BackendChild(t *testing.T){
 ready:=os.Getenv("MJ6_CHILD_READY");if ready==""{return}
 db,e:=sql.Open("postgres",os.Getenv("ACCOUNT420_TEST_DSN"));if e!=nil{t.Fatal(e)};defer db.Close();store,e:=NewStore(db);if e!=nil{t.Fatal(e)}
 key,e:=hex.DecodeString(os.Getenv("MJ6_CHILD_KEY"));if e!=nil{t.Fatal(e)};tokens:=map[string]string{};if e=json.Unmarshal([]byte(os.Getenv("MJ6_CHILD_TOKENS")),&tokens);e!=nil{t.Fatal(e)}
 sso,e:=NewSignOn(store,&fakeBroker{codes:map[string]string{},tokens:tokens},key);if e!=nil{t.Fatal(e)};h,e:=NewHandler(store,sso,"https://bonggoggles.420integrated.org");if e!=nil{t.Fatal(e)};h.Mahjong=&MahjongMatches{store}
 listener,e:=net.Listen("tcp","127.0.0.1:0");if e!=nil{t.Fatal(e)};if e=os.WriteFile(ready,[]byte(listener.Addr().String()),0600);e!=nil{t.Fatal(e)};if e=http.Serve(listener,h);e!=nil{t.Fatal(e)}
}
func TestMJ6SettlementAndComputerRecovery(t *testing.T){
 store,h,_,ids,cookies:=mjFixture(t);ctx:=context.Background();v:=mjStart(t,h,cookies,1);id:=v.ID;botMoves:=0;lastHand:=0
 // Full authoritative hand(s) including genuine server-selected computer commands,
 // durable settlement, restart and next-hand generation. No HTTP rate limit bypass
 // in production; long simulation invokes the same account-bound service directly.
 for step:=0;step<20000;step++{
  r:=mjReadRaw(t,store.DB,id)
  if r.Phase!="playing"{
   before,e:=h.Mahjong.Get(ctx,ids[0],id);if e!=nil{t.Fatal(e)}
   var count int;if e=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.mahjong_settlements WHERE match_id=$1",id).Scan(&count);e!=nil||count!=len(r.History){t.Fatal("settlement count",count,e)}
   if r.Phase=="complete"{
    if r.Rotations!=16||len(r.Placements)!=4||botMoves==0||lastHand==0{t.Fatal("complete match integrity")}
    var roomStatus string;if e=store.DB.QueryRow("SELECT status FROM bg_account_social.classic_rooms WHERE id=$1",v.RoomID).Scan(&roomStatus);e!=nil||roomStatus!="completed"{t.Fatal("room completion",e)}
    var journalCount int64;var broken int
    if e=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.mahjong_commands WHERE match_id=$1",id).Scan(&journalCount);e!=nil||journalCount!=before.Revision{t.Fatal("journal continuity",e)}
    if e=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.mahjong_commands c LEFT JOIN bg_account_social.mahjong_commands p ON p.match_id=c.match_id AND p.revision=c.revision-1 WHERE c.match_id=$1 AND c.revision>1 AND (p.revision IS NULL OR c.before_digest IS DISTINCT FROM p.after_digest)",id).Scan(&broken);e!=nil||broken!=0{t.Fatal("journal chain",e)}
    t.Logf("MJ6 SETTLEMENT PASS settled=%d computerMoves=%d rotations=%d revisions=%d",count,botMoves,r.Rotations,before.Revision);return
   }
   h.Mahjong=&MahjongMatches{store};after,e:=h.Mahjong.Get(ctx,ids[0],id);if e!=nil||!reflect.DeepEqual(after,before){t.Fatal("settlement restart",e)}
   a:=MahjongAction{RequestID:bc06ActionID(t),ExpectedRevision:before.Revision,HandNumber:r.HandNumber,Action:"next"}
   after,e=h.Mahjong.Act(ctx,ids[0],id,a);if e!=nil{t.Fatal(e)};retry,e:=h.Mahjong.Act(ctx,ids[0],id,a);if e!=nil||!reflect.DeepEqual(retry,after){t.Fatal("next replay",e)}
   lastHand=r.HandNumber;continue
  }
  view,e:=h.Mahjong.Get(ctx,ids[0],id);if e!=nil{t.Fatal(e)}
  if len(view.State.Actions)>0{cmd,e:=mj.ChooseComputer(view.State,"medium");if e!=nil{t.Fatal(e)};if _,e=h.Mahjong.Act(ctx,ids[0],id,mjAction(t,view,cmd));e!=nil{t.Fatal(e)}}else{
   // Recover interrupted computer work using a fresh service instance.
   h.Mahjong=&MahjongMatches{store};mjDue(t,store.DB,id,false);if e=h.Mahjong.sweepOne(ctx,id);e!=nil{t.Fatal(e)};botMoves++
  }
 };t.Fatal("settlement did not complete")
}
func TestMJ6RestrictedGrants(t *testing.T){
 store,_,_,_,_:=mjFixture(t);ctx:=context.Background();db:=store.DB
 if _,e:=db.Exec("CREATE ROLE mj6_runtime NOLOGIN");e!=nil{t.Fatal(e)};defer db.Exec("DROP OWNED BY mj6_runtime; DROP ROLE mj6_runtime")
 if _,e:=db.Exec("GRANT USAGE ON SCHEMA bg_account_social TO mj6_runtime; GRANT SELECT,INSERT ON bg_account_social.mahjong_matches TO mj6_runtime; GRANT UPDATE(revision,phase,state,digest,claim_deadline,work_at,updated_at) ON bg_account_social.mahjong_matches TO mj6_runtime; GRANT SELECT,INSERT ON bg_account_social.mahjong_seats,bg_account_social.mahjong_commands,bg_account_social.mahjong_settlements TO mj6_runtime");e!=nil{t.Fatal(e)}
 // Dedicated connection pinned to test role via single connection pool.
 roleDB,e:=sql.Open("postgres",os.Getenv("ACCOUNT420_TEST_DSN"));if e!=nil{t.Fatal(e)};defer roleDB.Close();roleDB.SetMaxOpenConns(1);roleDB.SetMaxIdleConns(1)
 if _,e=roleDB.Exec("SET ROLE mj6_runtime");e!=nil{t.Fatal(e)};restricted,_:=NewStore(roleDB);if e=restricted.ReadyMahjong(ctx);e!=nil{t.Fatal("least privilege readiness",e)}
 if _,e=roleDB.Exec("UPDATE bg_account_social.mahjong_commands SET kind='start'");e==nil{t.Fatal("journal mutable")}
 if _,e=roleDB.Exec("DELETE FROM bg_account_social.mahjong_settlements");e==nil{t.Fatal("settlement deletable")}
 if _,e=db.Exec("GRANT UPDATE ON bg_account_social.mahjong_commands TO mj6_runtime");e!=nil{t.Fatal(e)};if e=restricted.ReadyMahjong(ctx);e==nil{t.Fatal("unsafe grants accepted")}
 t.Log("MJ6 GRANTS PASS")
}
