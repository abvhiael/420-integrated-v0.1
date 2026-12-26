//go:build account420_integration

package social
import(
 "bufio"
 "bytes"
 "compress/gzip"
 "context"
 "database/sql"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "net"
 "net/http"
 "net/http/httptest"
 "net/url"
 "os"
 "os/exec"
 "path/filepath"
 "reflect"
 "strings"
 "testing"
 "time"
 ca "github.com/420integrated/420-integrated/packages/canasta"
)
const ca05Base="/v1/canasta-matches"
func ca05Fixture(t *testing.T)(*Store,*Handler,*fakeBroker,[]string,[]*http.Cookie){
 t.Helper();if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("isolated PostgreSQL required")}
 store,broker,_,h:=fixture(t);messages,e:=NewMessageService(store,bytes.Repeat([]byte{42},32));if e!=nil{t.Fatal(e)}
 games,e:=NewAccountGames(store);if e!=nil{t.Fatal(e)};if e=h.EnableAccountExtras(messages,games);e!=nil{t.Fatal(e)}
 rooms,e:=NewClassicRooms(store);if e!=nil{t.Fatal(e)};if e=h.EnableClassicRooms(rooms);e!=nil{t.Fatal(e)}
 h.Canasta=&CanastaMatches{Store:store};ids:=[]string{};cookies:=[]*http.Cookie{}
 for i:=0;i<5;i++{id,e:=newID();if e!=nil{t.Fatal(e)};ids=append(ids,id);cookies=append(cookies,bc05Login(t,h,broker,id,fmt.Sprintf("198.51.100.%d",160+i)))}
 return store,h,broker,ids,cookies
}
func ca05Response(t *testing.T,w *httptest.ResponseRecorder,code int)CanastaView{
 t.Helper();if w.Code!=code{t.Fatalf("HTTP %d expected %d: %s",w.Code,code,w.Body.String())};var v struct{Match CanastaView};if e:=json.Unmarshal(w.Body.Bytes(),&v);e!=nil{t.Fatal(e)};return v.Match
}
func ca05Room(t *testing.T,h *Handler,cookies []*http.Cookie,players,humans int)ClassicRoomView{
 t.Helper();r:=bc05Create(t,h,cookies[0],"canasta","public",players)
 for i:=1;i<players;i++{var status int;if i<humans{status,r=bc05Change(t,h,cookies[i],r.ID,r.Revision,i,"join",nil)}else{status,r=bc05Change(t,h,cookies[0],r.ID,r.Revision,i,"bot",map[string]any{"difficulty":[]string{"easy","medium","hard"}[(i-1)%3]})};if status!=200{t.Fatal("room seat",status)}}
 if r.Status!="ready"{t.Fatal("ready",r.Status)}
 if w:=request(h,"POST",ca05Base,body(map[string]string{"roomId":r.ID}),cookies[0]);w.Code!=409{t.Fatal("start without consent",w.Code)}
 for i:=0;i<humans;i++{w:=request(h,"POST",ca05Base+"/rooms/"+r.ID+"/ready",body(map[string]any{"expectedRevision":r.Revision,"ready":true,"avatar":canastaAvatar(i+7)}),cookies[i]);if w.Code!=200{t.Fatal("ready",w.Code,w.Body.String())}}
 return r
}
func ca05Read(t *testing.T,db *sql.DB,id string)*ca.State{
 t.Helper();var raw []byte;if e:=db.QueryRow("SELECT state FROM bg_account_social.canasta_matches WHERE id=$1",id).Scan(&raw);e!=nil{t.Fatal(e)};var s ca.State;if e:=json.Unmarshal(raw,&s);e!=nil{t.Fatal(e)};return &s
}
func ca05Action(t *testing.T,s *ca.State,c ca.Command)CanastaAction{
 t.Helper();raw,e:=json.Marshal(c);if e!=nil{t.Fatal(e)};return CanastaAction{RequestID:bc06ActionID(t),ExpectedRevision:int64(s.Version)+1,Command:raw}
}
func ca05Due(t *testing.T,db *sql.DB,id string){t.Helper();if _,e:=db.Exec("UPDATE bg_account_social.canasta_matches SET work_at=clock_timestamp()-interval '1 second' WHERE id=$1 AND work_at IS NOT NULL",id);e!=nil{t.Fatal(e)}}
func ca05Get(t *testing.T,s *CanastaMatches,viewer,id string)CanastaView{t.Helper();v,e:=s.Get(context.Background(),viewer,id);if e!=nil{t.Fatal("get",e)};return v}
func ca05AssertPrivate(t *testing.T,s *ca.State,v CanastaView){
 t.Helper();if v.Seat<0||v.Seat>=s.Players||v.Revision!=int64(s.Version)+1||len(v.Seats)!=s.Players{t.Fatal("projection identity")};b,e:=json.Marshal(v);if e!=nil{t.Fatal(e)}
 for _,k:=range []string{"stock","hands","events","discard","deck","seed"}{if _,ok:=v.State[k];ok{t.Fatal("private key",k)}}
 for _,id:=range s.Stock{if bytes.Contains(b,[]byte("\""+id+"\"")){t.Fatal("stock leak",id)}}
 for j,hand:=range s.Hands{for _,id:=range hand{if bytes.Contains(b,[]byte("\""+id+"\""))!=(j==v.Seat){t.Fatal("hand leak",j,v.Seat,id)}}}
 for _,id:=range s.Discard[:max(0,len(s.Discard)-1)]{if bytes.Contains(b,[]byte("\""+id+"\"")){t.Fatal("buried discard leak",id)}}
 own,e:=json.Marshal(v.State["handCards"]);want,_:=json.Marshal(s.Hands[v.Seat]);if e!=nil||!bytes.Equal(own,want){t.Fatal("own hand mismatch")}
}
func TestCA05AuthenticatedMatrix(t *testing.T){
 store,h,_,ids,cookies:=ca05Fixture(t);ctx:=context.Background()
 if w:=request(h,"GET",ca05Base,"");w.Code!=401{t.Fatal("anonymous access",w.Code)}
 for players:=2;players<=4;players++{t.Run(fmt.Sprintf("%d-seats",players),func(t *testing.T){
  humans:=players-1;r:=ca05Room(t,h,cookies,players,humans);v:=ca05Response(t,request(h,"POST",ca05Base,body(map[string]string{"roomId":r.ID}),cookies[0]),201);id:=v.ID;path:=ca05Base+"/"+id+"/action"
  if same:=ca05Response(t,request(h,"POST",ca05Base,body(map[string]string{"roomId":r.ID}),cookies[0]),201);same.ID!=id||same.Revision!=1{t.Fatal("duplicate start")}
  if w:=request(h,"GET",ca05Base+"/"+id,"",cookies[4]);w.Code!=404{t.Fatal("outsider read",w.Code)}
  raw:=ca05Read(t,store.DB,id);for i:=0;i<humans;i++{pv:=ca05Response(t,request(h,"GET",ca05Base+"/"+id,"",cookies[i]),200);ca05AssertPrivate(t,raw,pv);if pv.Seats[i].Avatar!=canastaAvatar(i+7){t.Fatal("avatar persistence")}}
  first:=false;humanMoves,bots:=0,0
  for step:=0;step<12000;step++{raw=ca05Read(t,store.DB,id);if raw.Phase=="match"{
    if len(raw.Winners)==0||len(raw.History)==0||!first||bots==0||humanMoves==0{t.Fatal("incomplete mixed match")}
    if e:=h.Canasta.Verify(ctx,id);e!=nil{t.Fatal("journal",e)}
    var hands,events,results int;var status string
    if e:=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.canasta_hands WHERE match_id=$1",id).Scan(&hands);e!=nil||hands!=len(raw.History){t.Fatal("hand settlements",hands,e)}
    if e:=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.canasta_events WHERE match_id=$1",id).Scan(&events);e!=nil||events!=raw.Version+1{t.Fatal("journal count",events,e)}
    if e:=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.canasta_results WHERE match_id=$1",id).Scan(&results);e!=nil||results!=1{t.Fatal("result",results,e)}
    if e:=store.DB.QueryRow("SELECT status FROM bg_account_social.classic_rooms WHERE id=$1",r.ID).Scan(&status);e!=nil||status!="completed"{t.Fatal("room lifecycle",status,e)}
    final:=ca05Get(t,h.Canasta,ids[0],id);cold:=ca05Get(t,&CanastaMatches{Store:store},ids[0],id);if !reflect.DeepEqual(final,cold){t.Fatal("cold terminal projection mismatch")};ca05AssertPrivate(t,raw,cold)
    t.Logf("CA05 MATRIX PASS players=%d humans=%d hands=%d commands=%d human=%d computer=%d scores=%v winners=%v",players,humans,raw.Hand,raw.Version,humanMoves,bots,raw.Scores,raw.Winners);return
   }
   seat:=canastaTurn(raw);if seat<0{t.Fatal("deadlock")}
   if seat>=humans{ca05Due(t,store.DB,id);if e:=h.Canasta.sweepOne(ctx,id);e!=nil{t.Fatal("computer",raw.Version,e)};bots++;continue}
   actor,e:=h.SignOn.Verify(ctx,cookies[seat].Value);if e!=nil||actor!=ids[seat]{t.Fatal("auth",e)}
   c,e:=canastaComputer(raw,seat,"hard");if e!=nil{t.Fatal("legal command",raw.Version,e)}
   a:=ca05Action(t,raw,c)
   if !first{
    wrong:=c;wrong.Seat=(seat+1)%players;bad:=ca05Action(t,raw,wrong);if w:=request(h,"POST",path,body(bad),cookies[seat]);w.Code!=403{t.Fatal("seat spoof",w.Code)}
    if w:=request(h,"POST",path,body(a),cookies[4]);w.Code!=404{t.Fatal("outsider mutation",w.Code)}
    bad=a;bad.RequestID=bc06ActionID(t);bad.ExpectedRevision++;if w:=request(h,"POST",path,body(bad),cookies[seat]);w.Code!=409{t.Fatal("stale",w.Code)}
    b:=a;b.RequestID=bc06ActionID(t);type response struct{action CanastaAction;view CanastaView;err error};ch:=make(chan response,2)
    for _,x:=range []CanastaAction{a,b}{go func(x CanastaAction){v,e:=h.Canasta.Act(ctx,actor,id,x);ch<-response{x,v,e}}(x)}
    x,y:=<-ch,<-ch;if x.err!=nil{x,y=y,x};if x.err!=nil||!errors.Is(y.err,ErrConflict)||x.view.Revision!=a.ExpectedRevision+1{t.Fatal("concurrency",x.err,y.err)}
    retry:=ca05Response(t,request(h,"POST",path,body(x.action),cookies[seat]),200);if retry.Revision!=x.view.Revision{t.Fatal("idempotency")}
    altered:=x.action;altered.ExpectedRevision++;if w:=request(h,"POST",path,body(altered),cookies[seat]);w.Code!=409{t.Fatal("modified replay",w.Code)};first=true
   }else if _,e=h.Canasta.Act(ctx,actor,id,a);e!=nil{t.Fatal("human",raw.Version,c.Type,e)}
   humanMoves++
  };t.Fatal("match exceeded command limit")
 })}
}
func TestCA05PrivateRoomConsent(t *testing.T){
 store,h,_,ids,cookies:=ca05Fixture(t);ctx:=context.Background();r:=bc05Create(t,h,cookies[0],"canasta","private",3)
 if w:=request(h,"GET","/v1/classic-rooms/"+r.ID,"",cookies[4]);w.Code!=404{t.Fatal("private discovery",w.Code)}
 if status,_:=bc05Change(t,h,cookies[4],r.ID,r.Revision+1,1,"join",nil);status!=404{t.Fatal("private revision leak",status)}
 for _,p:=range [][2]string{{ids[0],ids[1]},{ids[1],ids[0]}}{if e:=store.Relationship(ctx,p[0],p[1],"follow",true);e!=nil{t.Fatal(e)}}
 status,r:=bc05Change(t,h,cookies[0],r.ID,r.Revision,1,"invite",map[string]any{"target":ids[1]});if status!=200{t.Fatal("invite",status)}
 status,r=bc05Change(t,h,cookies[1],r.ID,r.Revision,1,"accept",nil);if status!=200{t.Fatal("accept",status)}
 status,r=bc05Change(t,h,cookies[0],r.ID,r.Revision,2,"bot",map[string]any{"difficulty":"hard"});if status!=200{t.Fatal("bot",status)}
 if _,e:=h.Canasta.SetReady(ctx,ids[0],r.ID,r.Revision,true,"avatar-09.png");e!=nil{t.Fatal(e)}
 status,r=bc05Change(t,h,cookies[0],r.ID,r.Revision,2,"bot",map[string]any{"difficulty":"medium"});if status!=200{t.Fatal("bot change",status)}
 if ready,e:=h.Canasta.Ready(ctx,ids[0],r.ID);e!=nil||len(ready)!=0{t.Fatal("stale consent",ready,e)}
 for i:=0;i<2;i++{if _,e:=h.Canasta.SetReady(ctx,ids[i],r.ID,r.Revision,true,canastaAvatar(10+i));e!=nil{t.Fatal(e)}}
 if _,e:=h.Canasta.SetReady(ctx,ids[4],r.ID,r.Revision,true,"avatar-01.png");!errors.Is(e,ErrNotFound){t.Fatal("outsider ready",e)}
 v:=ca05Response(t,request(h,"POST",ca05Base,body(map[string]string{"roomId":r.ID}),cookies[0]),201)
 if v.Seats[0].Avatar!="avatar-10.png"||v.Seats[1].Avatar!="avatar-11.png"||v.Seats[2].Difficulty!="medium"{t.Fatal("roster")}
 h.Canasta=nil;if w:=request(h,"GET",ca05Base+"/"+v.ID,"",cookies[0]);w.Code!=404{t.Fatal("disabled route",w.Code)}
 t.Log("CA05 PRIVATE ROOM CONSENT PASS")
}
type ca05Vector struct{Players int;Dealer int;Deck []string;Replay bool;Steps []struct{Command ca.Command}}
func ca05PermissionVector(t *testing.T)ca05Vector{
 t.Helper();raw,e:=os.ReadFile("../../packages/canasta/testdata/match-lifecycle-vectors.json");if e!=nil{t.Fatal(e)};var rows []ca05Vector;if e=json.Unmarshal(raw,&rows);e!=nil{t.Fatal(e)};for _,v:=range rows{if v.Players==4&&v.Replay{return v}};t.Fatal("permission fixture missing");return ca05Vector{}
}
func ca05FixtureStart(t *testing.T,h *Handler,ids []string,cookies []*http.Cookie,players,dealer int,deck []string)CanastaView{
 t.Helper();r:=ca05Room(t,h,cookies,players,players);v,e:=h.Canasta.startWithFactory(context.Background(),ids[0],r.ID,func(n int)(*ca.State,error){return ca.NewFixture(n,dealer,deck)});if e!=nil{t.Fatal("fixture start",e)};return v
}
func ca05ApplyFixture(t *testing.T,store *Store,h *Handler,ids []string,id string,c ca.Command)CanastaView{
 t.Helper();s:=ca05Read(t,store.DB,id);v,e:=h.Canasta.Act(context.Background(),ids[c.Seat],id,ca05Action(t,s,c));if e!=nil{t.Fatal("fixture action",c.Type,c.Version,e)};return v
}
func ca05PermissionStart(t *testing.T,store *Store,h *Handler,ids []string,cookies []*http.Cookie)(CanastaView,ca.Command){
 t.Helper();f:=ca05PermissionVector(t);v:=ca05FixtureStart(t,h,ids,cookies,4,f.Dealer,f.Deck);ca05ApplyFixture(t,store,h,ids,v.ID,f.Steps[0].Command);c:=f.Steps[1].Command;c.Type="ask";v=ca05ApplyFixture(t,store,h,ids,v.ID,c);if v.State["phase"]!="permission"||v.Deadline==nil{t.Fatal("permission not persisted")};return v,c
}
func TestCA05PermissionDeadline(t *testing.T){
 store,h,_,ids,cookies:=ca05Fixture(t);ctx:=context.Background()
 for _,accept:=range []bool{true,false}{v,c:=ca05PermissionStart(t,store,h,ids,cookies);s:=ca05Read(t,store.DB,v.ID);seat:=canastaTurn(s);if seat!=2{t.Fatal("partner acting seat",seat)}
  fresh:=&CanastaMatches{Store:store};p:=ca05Get(t,fresh,ids[seat],v.ID);ca05AssertPrivate(t,s,p);if p.Deadline==nil||!p.Deadline.Equal(*v.Deadline){t.Fatal("deadline not durable")}
  yes:=true;cmd:=ca.Command{Type:"respond",Seat:seat,Version:s.Version,Accept:&yes};a:=ca05Action(t,s,cmd)
  if accept{if _,e:=fresh.Act(ctx,ids[seat],v.ID,a);e!=nil{t.Fatal("partner response",e)};s=ca05Read(t,store.DB,v.ID);c.Type="out";c.Version=s.Version;ca05ApplyFixture(t,store,h,ids,v.ID,c);s=ca05Read(t,store.DB,v.ID);if s.Phase!="hand"{t.Fatal("accepted exit did not settle")};n:=ca.Command{Type:"next",Seat:canastaTurn(s),Version:s.Version};ca05ApplyFixture(t,store,h,ids,v.ID,n);if ca05Read(t,store.DB,v.ID).Hand!=2{t.Fatal("between-hand recovery")}
  }else{ca05Due(t,store.DB,v.ID);if _,e:=fresh.Act(ctx,ids[seat],v.ID,a);!errors.Is(e,ErrConflict){t.Fatal("late response",e)};if e:=fresh.sweepOne(ctx,v.ID);e!=nil{t.Fatal("timeout",e)};s=ca05Read(t,store.DB,v.ID);if s.Phase!="meld"||s.Permission!="no"||s.Version!=cmd.Version+1{t.Fatal("timeout must refuse, not forfeit")};if e:=fresh.sweepOne(ctx,v.ID);e!=nil{t.Fatal("duplicate sweep",e)};if ca05Read(t,store.DB,v.ID).Version!=s.Version{t.Fatal("timeout repeated")}}
  if e:=fresh.Verify(ctx,v.ID);e!=nil{t.Fatal("permission journal",e)}
 }
 t.Log("CA05 PERMISSION ACCEPTANCE TIMEOUT AND BETWEEN-HAND RECOVERY PASS")
}
type ca05Corpus struct{Players int;Dealer int;Decks [][]string;Commands []ca.Command;Error string}
func ca05CaptureVector(t *testing.T)(ca05Corpus,int){
 t.Helper();for shard:=0;shard<10;shard++{p:=fmt.Sprintf("../../qualification/ca04/run-51986655289/ca04-sim-2-%d/matches.jsonl.gz",shard);f,e:=os.Open(p);if e!=nil{t.Fatal(e)};g,e:=gzip.NewReader(f);if e!=nil{f.Close();t.Fatal(e)}
  scan:=bufio.NewScanner(g);scan.Buffer(make([]byte,65536),8<<20);for scan.Scan(){var x ca05Corpus;if e=json.Unmarshal(scan.Bytes(),&x);e!=nil{t.Fatal(e)};if x.Error!=""{continue};for i,c:=range x.Commands{if c.Type=="next"||i>60{break};if c.Type=="capture"{g.Close();f.Close();return x,i}}};e=scan.Err();g.Close();f.Close();if e!=nil{t.Fatal(e)}
 };t.Fatal("capture fixture not found in qualified corpus");return ca05Corpus{},0
}
func ca05CaptureStart(t *testing.T,store *Store,h *Handler,ids []string,cookies []*http.Cookie)(CanastaView,ca.Command){
 t.Helper();f,n:=ca05CaptureVector(t);v:=ca05FixtureStart(t,h,ids,cookies,f.Players,f.Dealer,f.Decks[0]);for _,c:=range f.Commands[:n]{ca05ApplyFixture(t,store,h,ids,v.ID,c)};s:=ca05Read(t,store.DB,v.ID);c:=f.Commands[n];return ca05Get(t,h.Canasta,ids[c.Seat],v.ID),ca.Command{Type:c.Type,Seat:c.Seat,Version:s.Version,Melds:c.Melds}
}
func TestCA05ColdProcessRecovery(t *testing.T){
 store,h,broker,ids,cookies:=ca05Fixture(t);ctx:=context.Background();v,c:=ca05CaptureStart(t,store,h,ids,cookies);s:=ca05Read(t,store.DB,v.ID);a:=ca05Action(t,s,c)
 accepted:=ca05Response(t,request(h,"POST",ca05Base+"/"+v.ID+"/action",body(a),cookies[c.Seat]),200);if accepted.Revision!=v.Revision+1{t.Fatal("capture revision")}
 container:=os.Getenv("CA05_PG_CONTAINER");if container==""{t.Fatal("isolated database restart container required")}
 if out,e:=exec.Command("docker","restart",container).CombinedOutput();e!=nil{t.Fatal("database restart",e,string(out))}
 ready:=false;for until:=time.Now().Add(45*time.Second);time.Now().Before(until);{ping,cancel:=context.WithTimeout(ctx,time.Second);e:=store.DB.PingContext(ping);cancel();if e==nil{ready=true;break};time.Sleep(250*time.Millisecond)};if !ready{t.Fatal("database reconnect")}
 broker.mu.Lock();tokens,e:=json.Marshal(broker.tokens);broker.mu.Unlock();if e!=nil{t.Fatal(e)}
 exe,e:=os.Executable();if e!=nil{t.Fatal(e)};readyFile:=filepath.Join(t.TempDir(),"ready")
 child:=exec.Command(exe,"-test.run=^TestCA05BackendChild$");child.Env=append(os.Environ(),"CA05_CHILD_READY="+readyFile,"CA05_CHILD_KEY="+hex.EncodeToString(h.SignOn.key[:]),"CA05_CHILD_TOKENS="+string(tokens))
 if e=child.Start();e!=nil{t.Fatal(e)};defer func(){_ =child.Process.Kill();_ =child.Wait()}()
 addr:="";for until:=time.Now().Add(20*time.Second);time.Now().Before(until);{if b,e:=os.ReadFile(readyFile);e==nil&&len(b)>0{addr=string(b);break};time.Sleep(50*time.Millisecond)};if addr==""{t.Fatal("child unavailable")}
 req,e:=http.NewRequest("GET","http://"+addr+ca05Base+"/"+v.ID,nil);if e!=nil{t.Fatal(e)};req.Host="bonggoggles.420integrated.org";req.Header.Set("X-Forwarded-Proto","https");req.AddCookie(cookies[c.Seat])
 client:=http.Client{Timeout:8*time.Second};res,e:=client.Do(req);if e!=nil{t.Fatal(e)};defer res.Body.Close();var got struct{Match CanastaView};if e=json.NewDecoder(res.Body).Decode(&got);e!=nil||res.StatusCode!=200||!reflect.DeepEqual(got.Match,accepted){t.Fatal("cold recovery mismatch",e,res.StatusCode)}
 fresh:=&CanastaMatches{Store:store};retry,e:=fresh.Act(ctx,ids[c.Seat],v.ID,a);if e!=nil||retry.Revision!=accepted.Revision{t.Fatal("duplicate after cold restart",e)};ca05AssertPrivate(t,ca05Read(t,store.DB,v.ID),retry)
 t.Logf("CA05 COLD PROCESS AND DATABASE RESTART PASS revision=%d capture",retry.Revision)
}
func TestCA05BackendChild(t *testing.T){
 path:=os.Getenv("CA05_CHILD_READY");if path==""{return}
 db,e:=sql.Open("postgres",os.Getenv("ACCOUNT420_TEST_DSN"));if e!=nil{t.Fatal(e)};defer db.Close();store,e:=NewStore(db);if e!=nil{t.Fatal(e)}
 key,e:=hex.DecodeString(os.Getenv("CA05_CHILD_KEY"));if e!=nil{t.Fatal(e)};tokens:=map[string]string{};if e=json.Unmarshal([]byte(os.Getenv("CA05_CHILD_TOKENS")),&tokens);e!=nil{t.Fatal(e)}
 sso,e:=NewSignOn(store,&fakeBroker{codes:map[string]string{},tokens:tokens},key);if e!=nil{t.Fatal(e)};h,e:=NewHandler(store,sso,"https://bonggoggles.420integrated.org");if e!=nil{t.Fatal(e)};h.Canasta=&CanastaMatches{Store:store}
 l,e:=net.Listen("tcp","127.0.0.1:0");if e!=nil{t.Fatal(e)};if e=os.WriteFile(path,[]byte(l.Addr().String()),0600);e!=nil{t.Fatal(e)};if e=http.Serve(l,h);e!=nil{t.Fatal(e)}
}
func TestCA05AuthenticatedBrowserRecovery(t *testing.T){
 store,h,_,ids,cookies:=ca05Fixture(t);capture,c:=ca05CaptureStart(t,store,h,ids,cookies);permission,_:=ca05PermissionStart(t,store,h,ids,cookies)
 cs:=ca05Read(t,store.DB,capture.ID);ps:=ca05Read(t,store.DB,permission.ID);partner:=canastaTurn(ps)
 root,e:=filepath.Abs("../../bong-goggles/web");if e!=nil{t.Fatal(e)};dist:=filepath.Join(root,"dist");files:=http.FileServer(http.Dir(dist))
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if strings.HasPrefix(r.URL.Path,"/social-api/"){r.URL.Path=strings.TrimPrefix(r.URL.Path,"/social-api");r.Host="bonggoggles.420integrated.org";r.Header.Set("X-Forwarded-Proto","https");if r.Method!="GET"{r.Header.Set("Origin","https://bonggoggles.420integrated.org")};h.ServeHTTP(w,r);return};files.ServeHTTP(w,r)
 }));defer server.Close()
 ch,_:=json.Marshal(cs.Hands[c.Seat]);ph,_:=json.Marshal(ps.Hands[partner])
 ctx,cancel:=context.WithTimeout(context.Background(),5*time.Minute);defer cancel();cmd:=exec.CommandContext(ctx,"node","scripts/qualify-ca05-browser.mjs");cmd.Dir=root
 cmd.Env=append(os.Environ(),"CA05_URL="+server.URL,"CA05_CAPTURE="+capture.ID,"CA05_CAPTURE_REV="+fmt.Sprint(capture.Revision),"CA05_PERMISSION="+permission.ID,"CA05_PERMISSION_REV="+fmt.Sprint(permission.Revision),"CA05_COOKIE_NAME="+cookies[0].Name,"CA05_CAPTURE_COOKIE="+cookies[c.Seat].Value,"CA05_PARTNER_COOKIE="+cookies[partner].Value,"CA05_REQUESTER_COOKIE="+cookies[ps.Turn].Value,"CA05_OUTSIDER="+cookies[4].Value,"CA05_CAPTURE_HAND="+string(ch),"CA05_PARTNER_HAND="+string(ph))
 out,e:=cmd.CombinedOutput();if e!=nil{t.Fatalf("browser %v\n%s",e,out)};t.Logf("%s",out)
 if raw:=ca05Read(t,store.DB,capture.ID);int64(raw.Version)+1!=capture.Revision+1{t.Fatal("capture duplicated")}
 if raw:=ca05Read(t,store.DB,permission.ID);raw.Permission!="yes"||int64(raw.Version)+1!=permission.Revision+1{t.Fatal("permission duplicated")}
 for _,id:=range []string{capture.ID,permission.ID}{if e=h.Canasta.Verify(context.Background(),id);e!=nil{t.Fatal("browser journal",e)}}
}

func TestCA05RestrictedGrants(t *testing.T){
 store,_,_,_,_:=ca05Fixture(t);ctx:=context.Background();id,e:=newID();if e!=nil{t.Fatal(e)};role:="ca05_"+strings.ReplaceAll(id,"-","")
 if _,e=store.DB.Exec("CREATE ROLE "+role+" NOLOGIN");e!=nil{t.Fatal(e)}
 defer func(){_,_=store.DB.Exec("DROP OWNED BY "+role);_,_=store.DB.Exec("DROP ROLE "+role)}()
 if _,e=store.DB.Exec("GRANT USAGE ON SCHEMA bg_account_social TO "+role);e!=nil{t.Fatal(e)}
 grants,e:=os.ReadFile("../../deployments/bong-goggles-canasta/runtime-grants.sql");if e!=nil{t.Fatal(e)}
 if _,e=store.DB.Exec(strings.ReplaceAll(string(grants),":\"runtime_role\"",role));e!=nil{t.Fatal(e)}
 dsn,e:=url.Parse(os.Getenv("ACCOUNT420_TEST_DSN"));if e!=nil{t.Fatal(e)};q:=dsn.Query();q.Set("options","-c role="+role);dsn.RawQuery=q.Encode()
 db,e:=sql.Open("postgres",dsn.String());if e!=nil{t.Fatal(e)};defer db.Close();restricted,e:=NewStore(db);if e!=nil{t.Fatal(e)}
 if e=restricted.ReadyCanasta(ctx);e!=nil{t.Fatal("restricted grants rejected",e)}
 if _,e=store.DB.Exec("GRANT UPDATE ON bg_account_social.canasta_events TO "+role);e!=nil{t.Fatal(e)}
 if e=restricted.ReadyCanasta(ctx);!errors.Is(e,ErrUnavailable){t.Fatal("mutable journal role accepted",e)}
 t.Log("CA05 RESTRICTED GRANTS FAIL-CLOSED PASS")
}
