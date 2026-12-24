//go:build account420_integration

package social
import(
 "bytes"
 "context"
 "database/sql"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "net"
 "net/http"
 "net/http/httptest"
 "os"
 "os/exec"
 "path/filepath"
 "reflect"
 "strings"
 "testing"
 "time"
 sp "github.com/420integrated/420-integrated/packages/spadesdeck"
)
const sp6Base="/v1/spades-matches"
func sp6Fixture(t *testing.T)(*Store,*Handler,*fakeBroker,[]string,[]*http.Cookie){
 t.Helper();store,h,broker,ids,cookies:=mjFixture(t);h.Spades=&SpadesMatches{store};return store,h,broker,ids,cookies
}
func sp6Response(t *testing.T,w *httptest.ResponseRecorder,code int)SpadesView{
 t.Helper();if w.Code!=code{t.Fatalf("HTTP %d expected %d: %s",w.Code,code,w.Body.String())};var v struct{Match SpadesView};if e:=json.Unmarshal(w.Body.Bytes(),&v);e!=nil{t.Fatal(e)};return v.Match
}
func sp6Room(t *testing.T,h *Handler,cookies []*http.Cookie,seats []int,visibility string)ClassicRoomView{
 t.Helper();r:=bc05Create(t,h,cookies[0],"spades",visibility,4);human:=map[int]int{0:0};for i,s:=range seats[1:]{human[s]=i+1}
 for seat:=1;seat<4;seat++{var status int;if person,ok:=human[seat];ok{
  if visibility!="public"{t.Fatal("use public configuration fixture")}
  status,r=bc05Change(t,h,cookies[person],r.ID,r.Revision,seat,"join",nil)
 }else{status,r=bc05Change(t,h,cookies[0],r.ID,r.Revision,seat,"bot",map[string]any{"difficulty":[]string{"easy","medium","hard"}[seat-1]})};if status!=200{t.Fatal("seat change",status)}}
 if r.Status!="ready"{t.Fatal("room occupancy readiness",r.Status)}
 if w:=request(h,"POST",sp6Base,body(map[string]string{"roomId":r.ID}),cookies[0]);w.Code!=409{t.Fatal("start without consent",w.Code)}
 for i:=range seats{w:=request(h,"POST",sp6Base+"/rooms/"+r.ID+"/ready",body(map[string]any{"expectedRevision":r.Revision,"ready":true}),cookies[i]);if w.Code!=200{t.Fatal("ready",w.Code,w.Body.String())}}
 return r
}
func sp6Start(t *testing.T,h *Handler,cookies []*http.Cookie,seats []int)SpadesView{
 t.Helper();r:=sp6Room(t,h,cookies,seats,"public");return sp6Response(t,request(h,"POST",sp6Base,body(map[string]string{"roomId":r.ID}),cookies[0]),201)
}
func sp6Read(t *testing.T,db *sql.DB,id string)sp.DurableSnapshot{
 t.Helper();var raw []byte;if e:=db.QueryRow("SELECT state FROM bg_account_social.spades_matches WHERE id=$1",id).Scan(&raw);e!=nil{t.Fatal(e)};var s sp.DurableSnapshot;if e:=json.Unmarshal(raw,&s);e!=nil{t.Fatal(e)};return s
}
func sp6Due(t *testing.T,db *sql.DB,id string){t.Helper();if _,e:=db.Exec("UPDATE bg_account_social.spades_matches SET work_at=clock_timestamp()-interval '1 second' WHERE id=$1 AND work_at IS NOT NULL",id);e!=nil{t.Fatal(e)}}
func sp6Command(t *testing.T,v SpadesView,level string)SpadesAction{
 t.Helper();a:=SpadesAction{RequestID:bc06ActionID(t),ExpectedRevision:v.Revision,HandNumber:v.State.HandNumber}
 if v.State.CanAdvance{a.Action="advance";return a}
 c,e:=sp.ChooseComputer(v.State,v.Seat,level);if e!=nil{t.Fatal(e)}
 if c.Bid!=nil{a.Action="bid";a.Bid=c.Bid}else{a.Action="play";a.Card=c.Card};return a
}
func sp6Get(t *testing.T,s *SpadesMatches,viewer,id string)SpadesView{t.Helper();v,e:=s.Get(context.Background(),viewer,id);if e!=nil{t.Fatal(e)};return v}
func TestSP6AuthenticatedMatrix(t *testing.T){
 store,h,_,ids,cookies:=sp6Fixture(t);ctx:=context.Background()
 if w:=request(h,"GET",sp6Base,"");w.Code!=401{t.Fatal("anonymous access",w.Code)}
 for _,seats:=range [][]int{{0},{0,2},{0,1},{0,1,2},{0,1,2,3}}{t.Run(fmt.Sprint(seats),func(t *testing.T){
  v:=sp6Start(t,h,cookies,seats);id:=v.ID
  if v.Revision!=1||len(v.Seats)!=4{t.Fatal("genesis")}
  if same:=sp6Response(t,request(h,"POST",sp6Base,body(map[string]string{"roomId":v.RoomID}),cookies[0]),201);same.ID!=id||same.Revision!=1{t.Fatal("duplicate start")}
  if w:=request(h,"GET",sp6Base+"/"+id,"",cookies[4]);w.Code!=404{t.Fatal("outsider",w.Code)}
  if w:=request(h,"POST",sp6Base+"/"+id+"/action",body(SpadesAction{RequestID:bc06ActionID(t),ExpectedRevision:1,HandNumber:1,Action:"advance"}),cookies[4]);w.Code!=404{t.Fatal("outsider write",w.Code)}
  raw:=sp6Read(t,store.DB,id);humans:=map[int]int{}
  for person,seat:=range seats{humans[seat]=person;w:=request(h,"GET",sp6Base+"/"+id,"",cookies[person]);if w.Code!=200{t.Fatal("seat view",w.Code)}
   for i,hand:=range raw.Bidding.Deal.Hands{for _,c:=range hand{present:=bytes.Contains(w.Body.Bytes(),[]byte("\""+c+"\""));if present!=(i==seat){t.Fatal("concealed card boundary",seat,i)}}}
  }
  moves,bots,advances:=0,0,0;firstHTTP:=false
  for step:=0;step<57*200;step++{
   v=sp6Get(t,h.Spades,ids[0],id)
   if v.State.Phase=="match-complete"{
    if v.State.WinnerTeam==nil||v.State.Summary==nil||v.State.CompletedHands<1||!firstHTTP||len(seats)<4&&bots==0{t.Fatal("incomplete match")}
    var hands,events,results,broken int
    if e:=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.spades_hands WHERE match_id=$1",id).Scan(&hands);e!=nil||hands!=v.State.CompletedHands{t.Fatal("settlements",hands,e)}
    if e:=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.spades_events WHERE match_id=$1",id).Scan(&events);e!=nil||int64(events)!=v.Revision{t.Fatal("event continuity",events,e)}
    if e:=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.spades_results WHERE match_id=$1",id).Scan(&results);e!=nil||results!=1{t.Fatal("terminal result",results,e)}
    if e:=store.DB.QueryRow(`SELECT count(*) FROM bg_account_social.spades_events c LEFT JOIN bg_account_social.spades_events p ON p.match_id=c.match_id AND p.revision=c.revision-1 WHERE c.match_id=$1 AND c.revision>1 AND (p.revision IS NULL OR c.before_digest IS DISTINCT FROM p.after_digest)`,id).Scan(&broken);e!=nil||broken!=0{t.Fatal("digest chain",broken,e)}
    if moves+bots!=56*hands+advances||advances!=hands-1{t.Fatal("command count",moves,bots,advances,hands)}
    status:="";if e:=store.DB.QueryRow("SELECT status FROM bg_account_social.classic_rooms WHERE id=$1",v.RoomID).Scan(&status);e!=nil||status!="completed"{t.Fatal("room completion",e)}
    // Final response must survive a new service instance and remain participant-only.
    recovered:=sp6Get(t,&SpadesMatches{store},ids[0],id);if !reflect.DeepEqual(v,recovered){t.Fatal("terminal restore")}
    t.Logf("SP6 MATRIX PASS seats=%v hands=%d humanCommands=%d botCommands=%d scores=%v",seats,hands,moves,bots,v.State.Scores);return
   }
   if v.State.CanAdvance{a:=sp6Command(t,v,"medium");if _,e:=h.Spades.Act(ctx,ids[0],id,a);e!=nil{t.Fatal("advance",e)};moves++;advances++;continue}
   turn:=-1;switch a:=v.State.Active.(type){case sp.BiddingView:turn=a.Turn;case sp.TrickView:turn=*a.Turn};if turn<0{t.Fatal("turn")}
   person,ok:=humans[turn];if !ok{sp6Due(t,store.DB,id);if e:=h.Spades.sweepOne(ctx,id);e!=nil{t.Fatal("bot",e)};bots++;continue}
   // Verify the real account cookie for each accelerated service command.
   // Only the production rate bucket is bypassed in the long-running test loop.
   actor,e:=h.SignOn.Verify(ctx,cookies[person].Value);if e!=nil||actor!=ids[person]{t.Fatal("authentication",e)}
   v=sp6Get(t,h.Spades,actor,id);a:=sp6Command(t,v,"medium")
   if !firstHTTP{
    path:=sp6Base+"/"+id+"/action";bad:=a;bad.RequestID=bc06ActionID(t);bad.ExpectedRevision++
    if w:=request(h,"POST",path,body(bad),cookies[person]);w.Code!=409{t.Fatal("stale",w.Code)}
    if w:=request(h,"POST",path,body(map[string]any{"requestId":bc06ActionID(t),"expectedRevision":v.Revision,"handNumber":v.State.HandNumber,"action":"bid","bid":1,"seat":turn}),cookies[person]);w.Code!=400{t.Fatal("seat spoof",w.Code)}
    n:=sp6Response(t,request(h,"POST",path,body(a),cookies[person]),200);if n.Revision!=v.Revision+1{t.Fatal("revision")}
    retry:=sp6Response(t,request(h,"POST",path,body(a),cookies[person]),200);if retry.Revision!=n.Revision{t.Fatal("duplicate applied")}
    firstHTTP=true
   }else if _,e=h.Spades.Act(ctx,actor,id,a);e!=nil{t.Fatal("human",e)}
   moves++
  };t.Fatal("match did not finish within bound")
 })}
}
func TestSP6ColdRestart(t *testing.T){
 store,h,broker,ids,cookies:=sp6Fixture(t);ctx:=context.Background();v:=sp6Start(t,h,cookies,[]int{0,1,2,3})
 turn:=sp6Read(t,store.DB,v.ID).Bidding.Turn;before:=sp6Get(t,h.Spades,ids[turn],v.ID);a:=sp6Command(t,before,"medium")
 accepted:=sp6Response(t,request(h,"POST",sp6Base+"/"+v.ID+"/action",body(a),cookies[turn]),200)
 container:=os.Getenv("SP6_PG_CONTAINER");if container==""{t.Fatal("isolated database restart container required")}
 if out,e:=exec.Command("docker","restart",container).CombinedOutput();e!=nil{t.Fatal("database restart",e,string(out))}
 ready:=false;for until:=time.Now().Add(45*time.Second);time.Now().Before(until);{ping,cancel:=context.WithTimeout(ctx,time.Second);e:=store.DB.PingContext(ping);cancel();if e==nil{ready=true;break};time.Sleep(250*time.Millisecond)};if !ready{t.Fatal("database reconnect")}
 broker.mu.Lock();tokens,e:=json.Marshal(broker.tokens);broker.mu.Unlock();if e!=nil{t.Fatal(e)}
 exe,e:=os.Executable();if e!=nil{t.Fatal(e)};readyFile:=filepath.Join(t.TempDir(),"ready")
 child:=exec.Command(exe,"-test.run=^TestSP6BackendChild$");child.Env=append(os.Environ(),"SP6_CHILD_READY="+readyFile,"SP6_CHILD_KEY="+hex.EncodeToString(h.SignOn.key[:]),"SP6_CHILD_TOKENS="+string(tokens))
 if e=child.Start();e!=nil{t.Fatal(e)};defer func(){_ =child.Process.Kill();_ =child.Wait()}()
 addr:="";for until:=time.Now().Add(20*time.Second);time.Now().Before(until);{if b,e:=os.ReadFile(readyFile);e==nil&&len(b)>0{addr=string(b);break};time.Sleep(50*time.Millisecond)};if addr==""{t.Fatal("child unavailable")}
 req,e:=http.NewRequest("GET","http://"+addr+sp6Base+"/"+v.ID,nil);if e!=nil{t.Fatal(e)};req.Host="bonggoggles.420integrated.org";req.Header.Set("X-Forwarded-Proto","https");req.AddCookie(cookies[turn])
 client:=http.Client{Timeout:8*time.Second};res,e:=client.Do(req);if e!=nil{t.Fatal(e)};defer res.Body.Close();var got struct{Match SpadesView};if e=json.NewDecoder(res.Body).Decode(&got);e!=nil||res.StatusCode!=200||!reflect.DeepEqual(got.Match,accepted){t.Fatal("cold recovery mismatch",e,res.StatusCode)}
 // The interrupted client can retry the same command after process/database restart.
 fresh:=&SpadesMatches{store};retry,e:=fresh.Act(ctx,ids[turn],v.ID,a);if e!=nil||retry.Revision!=accepted.Revision{t.Fatal("duplicate after cold restart",e)}
 t.Logf("SP6 COLD RECOVERY PASS revision=%d interrupted bidding",retry.Revision)
}
func TestSP6BackendChild(t *testing.T){
 path:=os.Getenv("SP6_CHILD_READY");if path==""{return}
 db,e:=sql.Open("postgres",os.Getenv("ACCOUNT420_TEST_DSN"));if e!=nil{t.Fatal(e)};defer db.Close();store,e:=NewStore(db);if e!=nil{t.Fatal(e)}
 key,e:=hex.DecodeString(os.Getenv("SP6_CHILD_KEY"));if e!=nil{t.Fatal(e)};tokens:=map[string]string{};if e=json.Unmarshal([]byte(os.Getenv("SP6_CHILD_TOKENS")),&tokens);e!=nil{t.Fatal(e)}
 sso,e:=NewSignOn(store,&fakeBroker{codes:map[string]string{},tokens:tokens},key);if e!=nil{t.Fatal(e)};h,e:=NewHandler(store,sso,"https://bonggoggles.420integrated.org");if e!=nil{t.Fatal(e)};h.Spades=&SpadesMatches{store}
 l,e:=net.Listen("tcp","127.0.0.1:0");if e!=nil{t.Fatal(e)};if e=os.WriteFile(path,[]byte(l.Addr().String()),0600);e!=nil{t.Fatal(e)};if e=http.Serve(l,h);e!=nil{t.Fatal(e)}
}
func TestSP6AuthenticatedBrowser(t *testing.T){
 store,h,_,_,cookies:=sp6Fixture(t);v:=sp6Start(t,h,cookies,[]int{0,1,2,3});raw:=sp6Read(t,store.DB,v.ID);turn:=raw.Bidding.Turn
 root,e:=filepath.Abs("../../bong-goggles/web");if e!=nil{t.Fatal(e)};dist:=filepath.Join(root,"dist");files:=http.FileServer(http.Dir(dist))
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if strings.HasPrefix(r.URL.Path,"/social-api/"){r.URL.Path=strings.TrimPrefix(r.URL.Path,"/social-api");r.Host="bonggoggles.420integrated.org";r.Header.Set("X-Forwarded-Proto","https");if r.Method!="GET"{r.Header.Set("Origin","https://bonggoggles.420integrated.org")};h.ServeHTTP(w,r);return}
  if r.URL.Path=="/games/spades/online"{http.ServeFile(w,r,filepath.Join(dist,"index.html"));return};files.ServeHTTP(w,r)
 }));defer server.Close()
 hand,e:=json.Marshal(raw.Bidding.Deal.Hands[turn]);if e!=nil{t.Fatal(e)}
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Minute);defer cancel();cmd:=exec.CommandContext(ctx,"node","scripts/qualify-sp6-browser.mjs");cmd.Dir=root
 cmd.Env=append(os.Environ(),"SP6_URL="+server.URL,"SP6_MATCH="+v.ID,"SP6_COOKIE_NAME="+cookies[turn].Name,"SP6_COOKIE="+cookies[turn].Value,"SP6_OUTSIDER="+cookies[4].Value,"SP6_HAND="+string(hand))
 out,e:=cmd.CombinedOutput();if e!=nil{t.Fatalf("browser %v\n%s",e,out)};t.Logf("%s",out)
 var rev int64;if e=store.DB.QueryRow("SELECT revision FROM bg_account_social.spades_matches WHERE id=$1",v.ID).Scan(&rev);e!=nil||rev!=2{t.Fatal("browser command count",rev,e)}
}

func TestSP6PrivateRoomConsent(t *testing.T){
 store,h,_,ids,cookies:=sp6Fixture(t);ctx:=context.Background();r:=bc05Create(t,h,cookies[0],"spades","private",4)
 if w:=request(h,"GET","/v1/classic-rooms/"+r.ID,"",cookies[4]);w.Code!=404{t.Fatal("private discovery",w.Code)}
 if status,_:=bc05Change(t,h,cookies[4],r.ID,r.Revision+1,1,"join",nil);status!=404{t.Fatal("private revision leak",status)}
 for _,p:=range [][2]string{{ids[0],ids[1]},{ids[1],ids[0]}}{if e:=store.Relationship(ctx,p[0],p[1],"follow",true);e!=nil{t.Fatal(e)}}
 status,r:=bc05Change(t,h,cookies[0],r.ID,r.Revision,2,"invite",map[string]any{"target":ids[1]});if status!=200{t.Fatal("invite",status)}
 status,r=bc05Change(t,h,cookies[1],r.ID,r.Revision,2,"accept",nil);if status!=200||r.Seats[2].Team!=r.Seats[0].Team{t.Fatal("partnership",status)}
 for _,seat:=range []int{1,3}{status,r=bc05Change(t,h,cookies[0],r.ID,r.Revision,seat,"bot",map[string]any{"difficulty":"hard"});if status!=200{t.Fatal("bot",status)}}
 rev:=r.Revision
 if _,e:=h.Spades.SetReady(ctx,ids[0],r.ID,rev,true);e!=nil{t.Fatal(e)}
 status,r=bc05Change(t,h,cookies[0],r.ID,r.Revision,1,"bot",map[string]any{"difficulty":"medium"});if status!=200{t.Fatal("changed bot",status)}
 if ready,e:=h.Spades.Ready(ctx,ids[0],r.ID);e!=nil||len(ready)!=0{t.Fatal("stale consent",ready,e)}
 for _,p:=range ids[:2]{if _,e:=h.Spades.SetReady(ctx,p,r.ID,r.Revision,true);e!=nil{t.Fatal(e)}}
 if _,e:=h.Spades.Start(ctx,ids[0],r.ID);e!=nil{t.Fatal(e)}
 t.Log("SP6 PRIVATE ROOM PASS invitations, partner seating, consent invalidation and start")
}
