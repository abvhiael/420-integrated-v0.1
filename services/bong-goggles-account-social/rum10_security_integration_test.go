//go:build account420_integration

package social

import (
 "bytes"
 "context"
 "database/sql"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "net/http"
 "os"
 "os/exec"
 "reflect"
 "strings"
 "testing"
 "time"
 ru "github.com/420integrated/420-integrated/packages/rummy"
)

type rum10Snap struct{Digest string; Revision int64; Events, Requests, Hands, Results, Stats int}
func rum10Snapshot(t *testing.T,db *sql.DB,id string)rum10Snap{
 t.Helper();var s rum10Snap
 e:=db.QueryRow(`SELECT encode(digest,'hex'),revision,
 (SELECT count(*) FROM bg_account_social.rummy_events WHERE match_id=$1),
 (SELECT count(*) FROM bg_account_social.rummy_requests WHERE match_id=$1),
 (SELECT count(*) FROM bg_account_social.rummy_hands WHERE match_id=$1),
 (SELECT count(*) FROM bg_account_social.rummy_results WHERE match_id=$1),
 (SELECT count(*) FROM bg_account_social.rummy_statistics WHERE match_id=$1)
 FROM bg_account_social.rummy_matches WHERE id=$1`,id).Scan(&s.Digest,&s.Revision,&s.Events,&s.Requests,&s.Hands,&s.Results,&s.Stats)
 if e!=nil{t.Fatal(e)};return s
}
func TestRUM10AuthenticatedAdversarial(t *testing.T){
 store,h,_,ids,cookies:=rum07Fixture(t);ctx:=context.Background();ca06EnableChat(t,store,h)
 priv:=bc05Create(t,h,cookies[0],"rummy","private",2)
 if w:=request(h,"GET","/v1/classic-rooms/"+priv.ID,"",cookies[4]);w.Code!=404{t.Fatal("private room leak",w.Code)}
 if w:=request(h,"GET",rumBase+"/rooms/"+priv.ID+"/ready","",cookies[4]);w.Code!=404{t.Fatal("private lobby leak",w.Code)}
 if c,_:=bc05Change(t,h,cookies[4],priv.ID,priv.Revision,1,"join",nil);c!=404{t.Fatal("outsider joined",c)}
 r:=rumRoom(t,h,cookies,4,4,"joker")
 config:=rumBase+"/rooms/"+r.ID+"/config"
 badConfig:=fmt.Sprintf(`{"expectedRevision":%d,"config":{"variant":"classic","variant":"joker","kind":"hands","target":1}}`,r.Revision)
 if w:=request(h,"POST",config,badConfig,cookies[0]);w.Code!=400{t.Fatal("nested duplicate config",w.Code)}
 if w:=request(h,"POST",config,body(map[string]any{"expectedRevision":r.Revision,"config":map[string]any{"variant":"classic","kind":"hands","target":1}}),cookies[1]);w.Code!=403{t.Fatal("nonhost config",w.Code)}
 v:=rumStart(t,h,cookies[0],r);s:=rumState(t,store.DB,v.ID);actor:=*s.Turn;path:=rumBase+"/"+v.ID+"/action"
 for i:=0;i<4;i++{w:=request(h,"GET",rumBase+"/"+v.ID,"",cookies[i]);if w.Code!=200{t.Fatal("participant read",w.Code)};rumAssertPrivate(t,s,rumDecode(t,w.Body.Bytes()))}
 draw:=rumReq(t,s,ru.Action{"type":"DRAW_STOCK"})
 deny:=func(name string,who int,want int,raw string){t.Helper();before:=rum10Snapshot(t,store.DB,v.ID);var wcode int;if who<0{wcode=request(h,"POST",path,raw).Code}else{wcode=request(h,"POST",path,raw,cookies[who]).Code};if wcode!=want||rum10Snapshot(t,store.DB,v.ID)!=before{t.Fatalf("%s HTTP=%d expected=%d or durable mutation",name,wcode,want)}}
 deny("anonymous",-1,401,body(draw));deny("outsider",4,404,body(draw));deny("wrong turn",(actor+1)%4,409,body(draw))
 before:=rum10Snapshot(t,store.DB,v.ID);if w:=request(h,"POST",path,body(draw),&http.Cookie{Name:sessionCookieName,Value:"forged"});w.Code!=401||rum10Snapshot(t,store.DB,v.ID)!=before{t.Fatal("forged session")}
 for _,field:=range []string{"seat","actor","stock","deck","score","wager","wallet","deadlineMs","nowMs"}{x:=draw;x.Payload=rummyJSON(map[string]any{field:1});deny("injection "+field,actor,400,body(x))}
 for _,kind:=range []string{"START","EXPIRE","REWARD","TRANSFER"}{x:=draw;x.Type=kind;deny("authority "+kind,actor,400,body(x))}
 deny("oversize",actor,400,strings.Repeat("x",4097))
 deny("duplicate envelope",actor,400,strings.Replace(body(draw),`"type":"DRAW_STOCK"`,`"type":"DRAW_STOCK","type":"LEAVE"`,1))
 if w:=request(h,"POST",path,body(draw),cookies[actor]);w.Code!=200{t.Fatal("draw",w.Code,w.Body.String())}
 accepted:=rum10Snapshot(t,store.DB,v.ID);if w:=request(h,"POST",path,body(draw),cookies[actor]);w.Code!=200||rum10Snapshot(t,store.DB,v.ID)!=accepted{t.Fatal("identical replay")}
 changed:=draw;changed.Type="LEAVE";deny("reused request id",actor,409,body(changed))
 stale:=rumReq(t,s,ru.Action{"type":"LEAVE"});deny("stale revision",actor,409,body(stale))
 s=rumState(t,store.DB,v.ID)
 for _,id:=range []string{s.Hands[(actor+1)%4][0],s.Stock[0]}{deny("concealed card injection",actor,409,body(rumReq(t,s,ru.Action{"type":"DISCARD","cardId":id})))}
 invalid:=rumReq(t,s,ru.Action{"type":"DISCARD","cardId":"<img src=x onerror=alert(1)>"});deny("reflected XSS card",actor,409,body(invalid))
 duplicate:=rumReq(t,s,ru.Action{"type":"MELD","kind":"set","cards":[]ru.Card{{ID:s.Hands[actor][0]},{ID:s.Hands[actor][0]},{ID:s.Hands[actor][1]}}})
 deny("duplicate physical card",actor,409,body(duplicate))
 endpoint:="/v1/classic-rooms/"+r.ID+"/chat";message:="<img src=x onerror=alert(1)><script>alert(2)</script> ' SQL"
 mid,e:=newID();if e!=nil{t.Fatal(e)};payload:=body(map[string]any{"requestId":mid,"body":message})
 if w:=request(h,"POST",endpoint,payload,cookies[0]);w.Code!=200{t.Fatal("literal chat",w.Code,w.Body.String())}
 if w:=request(h,"POST",endpoint,payload,cookies[0]);w.Code!=200{t.Fatal("chat replay",w.Code)}
 if w:=request(h,"GET",endpoint,"",cookies[4]);w.Code!=404{t.Fatal("outsider chat",w.Code)}
 for _,bad:=range []string{body(map[string]any{"requestId":mid,"body":"x","sender":ids[1]}),body(map[string]any{"requestId":mid,"body":strings.Repeat("x",501)}),body(map[string]any{"requestId":"bad","body":"x"})}{if w:=request(h,"POST",endpoint,bad,cookies[0]);w.Code!=400{t.Fatal("malformed chat",w.Code)}}
 w:=request(h,"GET",endpoint+"?after=0","",cookies[1]);var result struct{Chat ClassicRoomChat};if w.Code!=200||json.Unmarshal(w.Body.Bytes(),&result)!=nil||len(result.Chat.Messages)!=1||result.Chat.Messages[0].Body!=message{t.Fatal("chat storage/replay",w.Code,w.Body.String())}
 if e=store.Relationship(ctx,ids[1],ids[0],"block",true);e!=nil{t.Fatal(e)}
 if w=request(h,"GET",endpoint,"",cookies[0]);w.Code!=404{t.Fatal("blocked chat",w.Code)}
 if w=request(h,"POST",endpoint,payload,cookies[1]);w.Code!=404{t.Fatal("blocked replay",w.Code)}
 if w=request(h,"GET",rumBase+"/"+v.ID,"",cookies[0]);w.Code!=403{t.Fatal("blocked match projection",w.Code)}
 t.Log("RUM10 AUTHENTICATION ROOM SEAT PRIVATE STATE MALICIOUS PAYLOAD CHAT MODERATION PASS")
}

func TestRUM10ConcurrencyAndTerminal(t *testing.T){
 store,h,broker,ids,cookies:=rum07Fixture(t);ctx,cancel:=context.WithTimeout(context.Background(),8*time.Minute);defer cancel()
 db,e:=sql.Open("postgres",os.Getenv("ACCOUNT420_TEST_DSN"));if e!=nil{t.Fatal(e)};defer db.Close();otherStore,e:=NewStore(db);if e!=nil{t.Fatal(e)};other:=&RummyMatches{Store:otherStore}
 room:=rumRoom(t,h,cookies,2,2,"classic");v:=rumStart(t,h,cookies[0],room);id:=v.ID
 type ans struct{v RummyView;e error};race:=func(actor int,a,b RummyRequest)(ans,ans){start:=make(chan struct{});out:=make(chan ans,2);for i,svc:=range []*RummyMatches{h.Rummy,other}{go func(svc *RummyMatches,req RummyRequest){<-start;v,e:=svc.Act(ctx,ids[actor],id,req);out<-ans{v,e}}(svc,[]RummyRequest{a,b}[i])};close(start);return <-out,<-out}
 s:=rumState(t,store.DB,id);actor:=*s.Turn;before:=rum10Snapshot(t,store.DB,id)
 a:=rumReq(t,s,ru.Action{"type":"DRAW_STOCK"});b:=rumReq(t,s,ru.Action{"type":"DRAW_DISCARD"})
 x,y:=race(actor,a,b);if x.e!=nil{x,y=y,x};if x.e!=nil||!errors.Is(y.e,ErrConflict){t.Fatal("competing revision",x.e,y.e)}
 after:=rum10Snapshot(t,store.DB,id);if after.Revision!=before.Revision+1||after.Events!=before.Events+1||after.Requests!=before.Requests+1{t.Fatal("non-atomic command race",before,after)}
 var last RummyRequest;lastActor:=-1
 for i:=0;i<600;i++{
  s=rumState(t,store.DB,id);if s.Status=="complete"{break};if s.Status!="active"||s.Turn==nil{t.Fatal("unexpected status",s.Status)}
  actor=*s.Turn;p,e:=ru.SeatProjection(s,actor);if e!=nil{t.Fatal(e)};action,e:=rummyComputer(p,"hard");if e!=nil{t.Fatal(e)}
  req:=rumReq(t,s,action)
  // Inspect the result using the actual engine, then race only a terminal
  // transition. Recycled stock is nondeterministic, but a draw cannot settle.
  witness,e:=ru.RestoreVerifiedSnapshot(s);if e!=nil{t.Fatal(e)}
  cmd:=ru.Envelope{Version:ru.Version,MatchID:id,CommandID:"witness",ExpectedRevision:s.Revision,Type:req.Type,Payload:req.Payload}
  if _,e=witness.Apply(&actor,cmd,*s.DeadlineMs-1);e!=nil{t.Fatal("witness",e)}
  if witness.PrivateState().Status=="complete"{
   before=rum10Snapshot(t,store.DB,id);x,y=race(actor,req,req)
   if x.e!=nil||y.e!=nil||x.v.AcceptedRevision!=s.Revision+1||y.v.AcceptedRevision!=s.Revision+1{t.Fatal("terminal replay",x.e,y.e)}
   after=rum10Snapshot(t,store.DB,id)
   if after.Revision!=before.Revision+1||after.Events!=before.Events+1||after.Requests!=before.Requests+1||after.Hands!=before.Hands+1||after.Results!=1||after.Stats!=2{t.Fatal("settlement duplicate or torn transaction",before,after)}
   last=req;lastActor=actor;break
  }
  if _,e=h.Rummy.Act(ctx,ids[actor],id,req);e!=nil{t.Fatal("action",i,e)}
 }
 s=rumState(t,store.DB,id);if s.Status!="complete"||lastActor<0{t.Fatal("terminal race not reached",s.Status)}
 if e=ru.AssertConservation(s);e!=nil{t.Fatal(e)}
 after=rum10Snapshot(t,store.DB,id)
 // A real new OS process, distinct pool and empty verified snapshot cache:
 // verify durable terminal state and exact request replay after restart.
 exe,e:=os.Executable();if e!=nil{t.Fatal(e)}
 cmd:=exec.CommandContext(ctx,exe,"-test.run=^TestRUM07ColdChild$","-test.v")
 broker.mu.Lock();tokens:=rummyJSON(broker.tokens);broker.mu.Unlock();key:=h.SignOn.key
 cmd.Env=append(os.Environ(),"RUM07_CHILD_ID="+id,"RUM07_CHILD_VIEWER="+ids[lastActor],"RUM07_CHILD_REV="+fmt.Sprint(s.Revision),"RUM07_CHILD_KEY="+hex.EncodeToString(key[:]),"RUM07_CHILD_TOKENS="+string(tokens),"RUM07_CHILD_COOKIE_NAME="+cookies[lastActor].Name,"RUM07_CHILD_COOKIE_VALUE="+cookies[lastActor].Value,"RUM07_CHILD_REPLAY="+string(rummyJSON(last)),"RUM07_CHILD_ACCEPTED="+fmt.Sprint(s.Revision))
 if raw,e:=cmd.CombinedOutput();e!=nil||!bytes.Contains(raw,[]byte("RUM07 COLD SERVICE PROCESS PASS")){t.Fatal("cold terminal restart",e,string(raw))}
 if rum10Snapshot(t,store.DB,id)!=after{t.Fatal("cold replay mutated settlement")}
 for _,svc:=range []*RummyMatches{h.Rummy,other}{p,e:=svc.Get(ctx,ids[0],id);if e!=nil{t.Fatal(e)};rumAssertPrivate(t,s,p)}
 if _,e=other.Act(ctx,ids[0],id,rumReq(t,s,ru.Action{"type":"DRAW_STOCK"}));!errors.Is(e,ErrConflict)||rum10Snapshot(t,store.DB,id)!=after{t.Fatal("post-terminal mutation",e)}
 var work sql.NullTime;if e=db.QueryRow("SELECT work_at FROM bg_account_social.rummy_matches WHERE id=$1",id).Scan(&work);e!=nil||work.Valid{t.Fatal("terminal scheduler not cleared",e)}
 history,e:=other.History(ctx,ids[0]);if e!=nil||history["matches"].(int64)!=1||history["hands"].(int64)!=1{t.Fatal("duplicate history",e,history)}
 // Independently replayed journal must fail closed when an operator corrupts
 // a historical digest; a new service has no previously verified cache.
 if _,e=db.Exec("UPDATE bg_account_social.rummy_events SET after_digest=$2 WHERE match_id=$1 AND revision=1",id,bytes.Repeat([]byte{0},32));e!=nil{t.Fatal(e)}
 corrupt:=&RummyMatches{Store:otherStore};if _,e=corrupt.Get(ctx,ids[0],id);!errors.Is(e,ErrUnavailable){t.Fatal("corrupt journal admitted",e)}
 t.Log("RUM10 COMPETING COMMANDS TERMINAL SETTLEMENT COLD PROCESS CORRUPT JOURNAL FAIL-CLOSED PASS")
}

func TestRUM10BoundedCache(t *testing.T){
 svc:=&RummyMatches{};for i:=0;i<1000;i++{svc.remember(rummyRecord{id:fmt.Sprint(i),digest:[]byte{1,2,3}});if len(svc.verified)>128{t.Fatal("unbounded verified cache")}}
 if !reflect.DeepEqual(svc.verified["999"],string([]byte{1,2,3})){t.Fatal("latest cache entry absent")}
 t.Log("RUM10 VERIFIED CACHE BOUND PASS")
}
