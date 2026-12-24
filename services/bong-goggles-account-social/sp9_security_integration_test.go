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
 "net/http/httptest"
 "os"
 "os/exec"
 "path/filepath"
 "reflect"
 "runtime"
 "strings"
 "sync"
 "testing"
 "time"
 sp "github.com/420integrated/420-integrated/packages/spadesdeck"
)

func sp9Ledger(t *testing.T,db *sql.DB,id string,rev int64){
 t.Helper();var count,broken int;var actual int64
 e:=db.QueryRow("SELECT revision FROM bg_account_social.spades_matches WHERE id=$1",id).Scan(&actual);if e!=nil||actual!=rev{t.Fatal("revision",actual,rev,e)}
 e=db.QueryRow("SELECT count(*) FROM bg_account_social.spades_events WHERE match_id=$1",id).Scan(&count);if e!=nil||int64(count)!=rev{t.Fatal("journal length",count,e)}
 e=db.QueryRow(`SELECT count(*) FROM bg_account_social.spades_events c LEFT JOIN bg_account_social.spades_events p ON p.match_id=c.match_id AND p.revision=c.revision-1 WHERE c.match_id=$1 AND c.revision>1 AND (p.revision IS NULL OR c.before_digest IS DISTINCT FROM p.after_digest)`,id).Scan(&broken);if e!=nil||broken!=0{t.Fatal("journal continuity",broken,e)}
}
func sp9Probe(t *testing.T,h *Handler,method,path,raw string,c *http.Cookie,want int){
 t.Helper();sp7Check(t,h,method,path,raw,c,want)
}
func sp9Command(t *testing.T,v SpadesView,bid int)SpadesAction{
 t.Helper();return SpadesAction{RequestID:bc06ActionID(t),ExpectedRevision:v.Revision,HandNumber:v.State.HandNumber,Action:"bid",Bid:&bid}
}
func sp9PrivateProjection(t *testing.T,h *Handler,db *sql.DB,id string,c []*http.Cookie){
 t.Helper();s:=sp6Read(t,db,id);hands:=s.Bidding.Deal.Hands;if s.Phase=="playing"{hands=s.Hand.Hands}
 for seat:=0;seat<4;seat++{w:=sp7Check(t,h,"GET",sp6Base+"/"+id,"",c[seat],200)
  for i,hand:=range hands{for _,card:=range hand{if bytes.Contains(w.Body.Bytes(),[]byte("\""+card+"\""))!=(i==seat){t.Fatalf("concealed card boundary seat=%d owner=%d",seat,i)}}}
  for _,forbidden:=range []string{"\"stateDigest\"","\"requestDigest\"","\"originalHands\"","\"deal\""}{if bytes.Contains(w.Body.Bytes(),[]byte(forbidden)){t.Fatal("private state field exposed",forbidden)}}
 }
}
func TestSP9AuthenticatedAdversarial(t *testing.T){
 store,h,_,ids,c:=sp6Fixture(t);ctx:=context.Background()
 v:=sp6Start(t,h,c,[]int{0,1,2,3});base:=sp6Base+"/"+v.ID;path:=base+"/action";chat:=sp6Base+"/rooms/"+v.RoomID+"/chat"
 turn:=sp6Read(t,store.DB,v.ID).Bidding.Turn;other:=(turn+1)%4
 v=sp6Get(t,h.Spades,ids[turn],v.ID);a:=sp9Command(t,v,3);raw:=body(a)
 sp9Probe(t,h,"GET",base,"",nil,401);sp9Probe(t,h,"POST",path,raw,nil,401);sp9Probe(t,h,"GET",base,"",c[4],404);sp9Probe(t,h,"POST",path,raw,c[4],404)
 for _,p:=range []string{base+"/history",chat,sp6Base+"/rooms/"+v.RoomID+"/ready"}{sp9Probe(t,h,"GET",p,"",c[4],404)}
 sp9PrivateProjection(t,h,store.DB,v.ID,c)
 me:=sp7Check(t,h,"GET","/v1/me","",c[turn],200);if !strings.Contains(me.Body.String(),"\"walletRequired\":false"){t.Fatal("wallet-independent authentication")}
 sp9Probe(t,h,"POST",path,raw,c[other],409)
 for _,field:=range []string{",\"seat\":0",",\"score\":999",",\"bags\":[0,0]",",\"state\":{}",",\"wallet\":\"x\"",",\"wager\":1",",\"Bid\":1"}{
  sp9Probe(t,h,"POST",path,strings.TrimSuffix(raw,"}")+field+"}",c[turn],400)
 }
 bad:=a;fourteen:=-1;bad.Bid=&fourteen;sp9Probe(t,h,"POST",path,body(bad),c[turn],400);fourteen=14;sp9Probe(t,h,"POST",path,body(bad),c[turn],400)
 bad=a;bad.ExpectedRevision++;sp9Probe(t,h,"POST",path,body(bad),c[turn],409)
 bad=a;bad.HandNumber++;sp9Probe(t,h,"POST",path,body(bad),c[turn],409)
 sp9Probe(t,h,"POST",path,strings.Repeat(" ",4097)+raw,c[turn],400)
 r:=httptest.NewRequest("POST","https://bonggoggles.420integrated.org"+path,strings.NewReader(raw));r.Header.Set("X-Forwarded-Proto","https");r.Header.Set("Origin","https://untrusted.invalid");r.Header.Set("Content-Type","application/json");r.AddCookie(c[turn]);w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=403{t.Fatal("cross-origin mutation",w.Code)}
 sp9Ledger(t,store.DB,v.ID,1)
 accepted:=sp6Response(t,request(h,"POST",path,raw,c[turn]),200);if accepted.Revision!=2{t.Fatal("bid revision")}
 same:=sp6Response(t,request(h,"POST",path,raw,c[turn]),200);if same.Revision!=2{t.Fatal("duplicate mutation")}
 sp9Probe(t,h,"POST",path,raw,c[other],409)
 bad=a;changed:=4;bad.Bid=&changed;sp9Probe(t,h,"POST",path,body(bad),c[turn],409)
 bad=a;bad.RequestID=bc06ActionID(t);bad.ExpectedRevision=2;sp9Probe(t,h,"POST",path,body(bad),c[turn],409)
 for i:=1;i<4;i++{seat:=(turn+i)%4;p:=sp6Get(t,h.Spades,ids[seat],v.ID);sp9Probe(t,h,"POST",path,body(sp9Command(t,p,3)),c[seat],200)}
 sp9PrivateProjection(t,h,store.DB,v.ID,c)
 // Examine the real authoritative active state, selecting a card which
 // the current player does not own and a held card forbidden by the rules.
 testedIllegal:=false
 for step:=0;step<52;step++{
  snapshot:=sp6Read(t,store.DB,v.ID);seat:=*snapshot.Hand.Turn;p:=sp6Get(t,h.Spades,ids[seat],v.ID);tv:=p.State.Active.(sp.TrickView)
  cmd:=SpadesAction{RequestID:bc06ActionID(t),ExpectedRevision:p.Revision,HandNumber:p.State.HandNumber,Action:"play",Card:tv.LegalPlays[0]}
  if step==0{
   bad:=cmd;bad.Card="fake-joker";sp9Probe(t,h,"POST",path,body(bad),c[seat],400)
   bad.Card=snapshot.Hand.Hands[(seat+1)%4][0];sp9Probe(t,h,"POST",path,body(bad),c[seat],409)
   sp9Probe(t,h,"POST",path,body(cmd),c[(seat+1)%4],409)
  }
  for _,card:=range tv.Hand{found:=false;for _,legal:=range tv.LegalPlays{if legal==card{found=true}};if !found{bad:=cmd;bad.Card=card;sp9Probe(t,h,"POST",path,body(bad),c[seat],409);sp9Ledger(t,store.DB,v.ID,p.Revision);testedIllegal=true;break}}
  if testedIllegal{break}
  if _,e:=h.Spades.Act(ctx,ids[seat],v.ID,cmd);e!=nil{t.Fatal(e)}
 };if !testedIllegal{t.Fatal("fixture lacked illegal follow/trump example")}
 // The old generic chat endpoint must not offer an alternate unmoderated
 // message stream even when classic communications are enabled.
 h.ClassicCommunicationsEnabled=true
 legacy:="/v1/classic-rooms/"+v.RoomID+"/chat"
 sp9Probe(t,h,"GET",legacy,"",c[0],404)
 sp9Probe(t,h,"POST",legacy,body(map[string]string{"requestId":bc06ActionID(t),"body":"bypass"}),c[0],404)
 // User-generated content remains bounded, reportable and participant-bound.
 sp9Probe(t,h,"POST",chat,body(SpadesChatAction{Action:"send",RequestID:bc06ActionID(t),Body:strings.Repeat("x",501)}),c[0],400)
 msg:=SpadesChatAction{Action:"send",RequestID:bc06ActionID(t),Body:"SP9 adversarial chat"}
 sp9Probe(t,h,"POST",chat,body(msg),c[0],200);sp9Probe(t,h,"POST",chat,body(msg),c[0],200)
 msg.Body="altered";sp9Probe(t,h,"POST",chat,body(msg),c[0],409)
 sp9Probe(t,h,"POST",chat,body(SpadesChatAction{Action:"hide",Sequence:1}),c[1],403)
 sp9Probe(t,h,"POST",chat,body(SpadesChatAction{Action:"react",Sequence:1,Emoji:"<script>"}),c[1],400)
 sp9Probe(t,h,"POST",chat,body(SpadesChatAction{Action:"report",Sequence:1,Reason:"test report"}),c[1],200)
 sp9Probe(t,h,"POST",chat,body(SpadesChatAction{Action:"hide",Sequence:1}),c[0],200)
 if e:=store.Relationship(ctx,ids[1],ids[0],"block",true);e!=nil{t.Fatal(e)};sp9Probe(t,h,"GET",chat,"",c[1],404)
 sp9Probe(t,h,"POST",base+"/share","{}",c[0],409);sp9Probe(t,h,"POST",base+"/share","{\"score\":999}",c[0],400)
 sp9Probe(t,h,"POST",base+"/history","{}",c[0],405)
 st:=sp7Stats(t,sp7Check(t,h,"GET",sp6Base+"/statistics","",c[0],200));if st.GamesPlayed!=0{t.Fatal("active match counted")}
 // Separate uninvited room membership and revision checks.
 private:=bc05Create(t,h,c[0],"spades","private",4)
 sp9Probe(t,h,"GET","/v1/classic-rooms/"+private.ID,"",c[4],404)
 if code,_:=bc05Change(t,h,c[4],private.ID,private.Revision+100,1,"join",nil);code!=404{t.Fatal("private revision leak",code)}
 sp9Probe(t,h,"GET",sp6Base+"/rooms/"+private.ID+"/ready","",c[4],404)
 sp9Probe(t,h,"POST",sp6Base,body(map[string]string{"roomId":private.ID}),c[4],404)
 if e:=store.Relationship(ctx,ids[0],ids[3],"follow",true);e!=nil{t.Fatal(e)}
 if e:=store.Relationship(ctx,ids[3],ids[0],"follow",true);e!=nil{t.Fatal(e)}
 code,invited:=bc05Change(t,h,c[0],private.ID,private.Revision,2,"invite",map[string]any{"target":ids[3]});if code!=200{t.Fatal("private invite",code)}
 sp9Probe(t,h,"GET",sp6Base+"/rooms/"+private.ID+"/chat","",c[3],404)
 if code,_:=bc05Change(t,h,c[4],private.ID,invited.Revision,2,"accept",nil);code!=404{t.Fatal("invite impersonation",code)}
 code,joined:=bc05Change(t,h,c[3],private.ID,invited.Revision,2,"accept",nil);if code!=200||joined.Seats[2].Subject!=ids[3]{t.Fatal("private acceptance",code)}
 sp9Probe(t,h,"GET",sp6Base+"/rooms/"+private.ID+"/chat","",c[3],200)
 t.Log("SP9 SECURITY PASS auth, origin, seat spoof, concealed cards, bid/turn/card rules, score injection, replay, chat moderation, private rooms, fabricated statistics and payload bound")
}
func TestSP9RateBoundaries(t *testing.T){
 _,h,_,_,c:=sp6Fixture(t)
 // Existing DB-backed minute buckets, not a fake limiter. Alternate paths
 // to prove that changing match IDs or endpoint names cannot evade the budget.
 for i:=0;i<180;i++{path:=sp6Base;if i%2==1{path=sp6Base+"/rooms"};sp9Probe(t,h,"GET",path,"",c[0],200)}
 sp9Probe(t,h,"GET",sp6Base,"",c[0],429);sp9Probe(t,h,"GET",sp6Base,"",c[1],200)
 for i:=0;i<20;i++{path:=sp6Base+"/statistics";if i%2==1{path=sp6Base+"/leaderboard"};sp9Probe(t,h,"GET",path,"",c[0],200)}
 sp9Probe(t,h,"GET",sp6Base+"/statistics","",c[0],429)
 for i:=0;i<60;i++{path:=sp6Base;if i%2==1{path=sp6Base+"/leaderboard"};sp9Probe(t,h,"POST",path,"{\"unknown\":true}",c[2],400)}
 sp9Probe(t,h,"POST",sp6Base+"/leaderboard","{\"enabled\":true}",c[2],429)
 t.Log("SP9 RATE PASS reads=180 expensiveReads=20 writes=60 per authenticated principal/minute, cross-path and independent-principal checks")
}
func sp9Race(n int,fn func(int)error)[]error{
 errs:=make([]error,n);gate:=make(chan struct{});var wg sync.WaitGroup
 for i:=0;i<n;i++{wg.Add(1);go func(i int){defer wg.Done();<-gate;errs[i]=fn(i)}(i)};close(gate);wg.Wait();return errs
}
func TestSP9ConcurrentAuthority(t *testing.T){
 store,h,_,ids,c:=sp6Fixture(t);ctx,cancel:=context.WithTimeout(context.Background(),8*time.Minute);defer cancel();store.DB.SetMaxOpenConns(12)
 v:=sp6Start(t,h,c,[]int{0,1,2,3});seat:=sp6Read(t,store.DB,v.ID).Bidding.Turn;p:=sp6Get(t,h.Spades,ids[seat],v.ID)
 actions:=make([]SpadesAction,12);for i:=range actions{actions[i]=sp9Command(t,p,i)}
 errs:=sp9Race(len(actions),func(i int)error{_,e:=h.Spades.Act(ctx,ids[seat],v.ID,actions[i]);return e})
 wins:=0;var winner SpadesAction;for i,e:=range errs{if e==nil{wins++;winner=actions[i]}else if !errors.Is(e,ErrConflict){t.Fatal("contention",e)}};if wins!=1{t.Fatal("concurrent mutation count",wins)}
 sp9Ledger(t,store.DB,v.ID,2)
 errs=sp9Race(12,func(i int)error{x,e:=h.Spades.Act(ctx,ids[seat],v.ID,winner);if e==nil&&x.Revision!=2{return fmt.Errorf("replayed revision %d",x.Revision)};return e})
 for _,e:=range errs{if e!=nil{t.Fatal("same request replay",e)}};sp9Ledger(t,store.DB,v.ID,2)
 // Four independent, simultaneously progressing full matches. Reverify
 // real authenticated sessions per command; bypass only the separately
 // qualified HTTP minute throttle for accelerated sustained play.
 games:=[]SpadesView{v};for i:=1;i<4;i++{games=append(games,sp6Start(t,h,c,[]int{0,1,2,3}))}
 runtime.GC();var before,after runtime.MemStats;runtime.ReadMemStats(&before);started:=time.Now()
 type result struct{moves,hands int;rev int64};results:=make([]result,len(games))
 errs=sp9Race(len(games),func(i int)error{
  g:=games[i];n:=0;for step:=0;step<57*200;step++{
   if ctx.Err()!=nil{return ctx.Err()}
   q,e:=h.Spades.Get(ctx,ids[0],g.ID);if e!=nil{return e}
   if q.State.Phase=="match-complete"{if q.State.Summary==nil||q.State.WinnerTeam==nil{return errors.New("missing terminal summary")};results[i]=result{n,q.State.CompletedHands,q.Revision};return nil}
   seat:=0;switch a:=q.State.Active.(type){case sp.BiddingView:seat=a.Turn;case sp.TrickView:seat=*a.Turn}
   actor,e:=h.SignOn.Verify(ctx,c[seat].Value);if e!=nil||actor!=ids[seat]{return fmt.Errorf("session verification %v",e)}
   q,e=h.Spades.Get(ctx,actor,g.ID);if e!=nil{return e}
   rid,e:=newID();if e!=nil{return e};a:=SpadesAction{RequestID:rid,ExpectedRevision:q.Revision,HandNumber:q.State.HandNumber,Action:"advance"}
   if !q.State.CanAdvance{cmd,e:=sp.ChooseComputer(q.State,seat,"medium");if e!=nil{return e};if cmd.Bid!=nil{a.Action="bid";a.Bid=cmd.Bid}else{a.Action="play";a.Card=cmd.Card}}
   next,e:=h.Spades.Act(ctx,actor,g.ID,a);if e!=nil{return e};if next.ID!=g.ID||next.Seat!=seat||next.Revision!=q.Revision+1{return errors.New("cross-match or revision mismatch")};n++
  };return errors.New("match exceeded bound")
 })
 total,hands:=0,0
 for i,e:=range errs{if e!=nil{t.Fatalf("room %d: %v",i,e)};g:=games[i];r:=results[i];if r.rev!=int64(r.hands*57)||r.moves!=int(r.rev-1)-map[bool]int{true:1,false:0}[i==0]{t.Fatal("terminal command count",r)}
  sp9Ledger(t,store.DB,g.ID,r.rev);history,e:=h.Spades.SocialHistory(ctx,ids[0],g.ID);if e!=nil||len(history.Hands)!=r.hands||history.Summary==nil{t.Fatal("history",e)}
  var count int;if e=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.spades_results WHERE match_id=$1",g.ID).Scan(&count);e!=nil||count!=1{t.Fatal("terminal result",count,e)}
  terminal:=sp6Get(t,h.Spades,ids[0],g.ID);a:=SpadesAction{RequestID:bc06ActionID(t),ExpectedRevision:terminal.Revision,HandNumber:terminal.State.HandNumber,Action:"advance"}
  sp9Probe(t,h,"POST",sp6Base+"/"+g.ID+"/action",body(a),c[0],409);sp9Probe(t,h,"GET",sp6Base+"/"+g.ID,"",c[4],404)
  sp9Ledger(t,store.DB,g.ID,r.rev);total+=r.moves;hands+=r.hands
 }
 runtime.GC();runtime.ReadMemStats(&after);if after.HeapAlloc>before.HeapAlloc+48*1024*1024{t.Fatal("retained multiplayer heap growth",before.HeapAlloc,after.HeapAlloc)}
 t.Logf("SP9 CONCURRENT PASS matches=4 hands=%d moves=%d exclusiveRace=12 replayRace=12 baselineHeap=%d finalHeap=%d elapsedMs=%d",hands,total,before.HeapAlloc,after.HeapAlloc,time.Since(started).Milliseconds())
}
func TestSP9WorkerRecoveryGrants(t *testing.T){
 store,h,broker,ids,c:=sp6Fixture(t);ctx:=context.Background()
 // Force both rooms to a due computer turn. A locked room must not
 // prevent another independent room from committing its computer move.
 games:=[]SpadesView{sp6Start(t,h,c,[]int{0}),sp6Start(t,h,c,[]int{0})}
 for i,g:=range games{p:=sp6Get(t,h.Spades,ids[0],g.ID);if p.State.Active.(sp.BiddingView).Turn==0{a:=sp9Command(t,p,3);if _,e:=h.Spades.Act(ctx,ids[0],g.ID,a);e!=nil{t.Fatal(e)}};sp6Due(t,store.DB,g.ID);games[i]=sp6Get(t,h.Spades,ids[0],g.ID)}
 tx,e:=store.DB.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)};defer tx.Rollback();var locked string
 if e=tx.QueryRow("SELECT id FROM bg_account_social.spades_matches WHERE id=$1 FOR UPDATE",games[0].ID).Scan(&locked);e!=nil{t.Fatal(e)}
 sweep,done:=context.WithTimeout(ctx,5*time.Second);e=h.Spades.Sweep(sweep);done();if e!=nil{t.Fatal("sweep with locked room",e)}
 second:=sp6Get(t,h.Spades,ids[0],games[1].ID);if second.Revision!=games[1].Revision+1{t.Fatal("independent room starved",second.Revision)}
 if e=tx.Rollback();e!=nil{t.Fatal(e)};sp9Ledger(t,store.DB,games[0].ID,games[0].Revision)
 if e=h.Spades.sweepOne(ctx,games[0].ID);e!=nil{t.Fatal(e)};sp9Ledger(t,store.DB,games[0].ID,games[0].Revision+1)
 // Cancel an actual human command blocked on a PostgreSQL row lock.
 g:=sp6Start(t,h,c,[]int{0,1,2,3});seat:=sp6Read(t,store.DB,g.ID).Bidding.Turn;v:=sp6Get(t,h.Spades,ids[seat],g.ID);a:=sp9Command(t,v,2)
 tx,e=store.DB.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)};defer tx.Rollback();if e=tx.QueryRow("SELECT id FROM bg_account_social.spades_matches WHERE id=$1 FOR UPDATE",g.ID).Scan(&locked);e!=nil{t.Fatal(e)}
 deadline,cancel:=context.WithTimeout(ctx,200*time.Millisecond);_,e=h.Spades.Act(deadline,ids[seat],g.ID,a);cancel();if e==nil{t.Fatal("cancelled transaction applied")}
 if e=tx.Rollback();e!=nil{t.Fatal(e)};sp9Ledger(t,store.DB,g.ID,1)
 accepted:=sp6Response(t,request(h,"POST",sp6Base+"/"+g.ID+"/action",body(a),c[seat]),200)
 container:=os.Getenv("SP9_PG_CONTAINER");if container==""{t.Fatal("isolated database restart required")}
 if out,e:=exec.Command("docker","restart",container).CombinedOutput();e!=nil{t.Fatal(e,string(out))}
 ready:=false;for until:=time.Now().Add(45*time.Second);time.Now().Before(until);{ping,stop:=context.WithTimeout(ctx,time.Second);e=store.DB.PingContext(ping);stop();if e==nil{ready=true;break};time.Sleep(250*time.Millisecond)};if !ready{t.Fatal("database restart unavailable")}
 broker.mu.Lock();tokens,e:=json.Marshal(broker.tokens);broker.mu.Unlock();if e!=nil{t.Fatal(e)}
 exe,e:=os.Executable();if e!=nil{t.Fatal(e)};readyFile:=filepath.Join(t.TempDir(),"ready")
 child:=exec.Command(exe,"-test.run=^TestSP6BackendChild$");child.Env=append(os.Environ(),"SP6_CHILD_READY="+readyFile,"SP6_CHILD_KEY="+hex.EncodeToString(h.SignOn.key[:]),"SP6_CHILD_TOKENS="+string(tokens))
 if e=child.Start();e!=nil{t.Fatal(e)};defer func(){_ =child.Process.Kill();_ =child.Wait()}()
 addr:="";for until:=time.Now().Add(20*time.Second);time.Now().Before(until);{if b,e:=os.ReadFile(readyFile);e==nil&&len(b)>0{addr=string(b);break};time.Sleep(50*time.Millisecond)};if addr==""{t.Fatal("fresh process unavailable")}
 req,e:=http.NewRequest("GET","http://"+addr+sp6Base+"/"+g.ID,nil);if e!=nil{t.Fatal(e)};req.Host="bonggoggles.420integrated.org";req.Header.Set("X-Forwarded-Proto","https");req.AddCookie(c[seat])
 client:=http.Client{Timeout:8*time.Second};res,e:=client.Do(req);if e!=nil{t.Fatal(e)};defer res.Body.Close();var got struct{Match SpadesView};if e=json.NewDecoder(res.Body).Decode(&got);e!=nil||res.StatusCode!=200||!reflect.DeepEqual(got.Match,accepted){t.Fatal("cold process recovery",res.StatusCode,e)}
 retry,e:=(&SpadesMatches{store}).Act(ctx,ids[seat],g.ID,a);if e!=nil||retry.Revision!=2{t.Fatal("lost response replay",e)};sp9Ledger(t,store.DB,g.ID,2)
 const role="sp9_runtime"
 if _,e=store.DB.Exec("CREATE ROLE "+role+" NOLOGIN");e!=nil{t.Fatal(e)};defer store.DB.Exec("DROP OWNED BY "+role+"; DROP ROLE "+role)
 grants,e:=os.ReadFile("../../deployments/bong-goggles-spades/runtime-grants.sql");if e!=nil{t.Fatal(e)}
 if _,e=store.DB.Exec("GRANT USAGE ON SCHEMA bg_account_social TO "+role+";"+strings.ReplaceAll(string(grants),`:"runtime_role"`,role));e!=nil{t.Fatal(e)}
 roleDB,e:=sql.Open("postgres",os.Getenv("ACCOUNT420_TEST_DSN"));if e!=nil{t.Fatal(e)};defer roleDB.Close();roleDB.SetMaxOpenConns(1);roleDB.SetMaxIdleConns(1);if _,e=roleDB.Exec("SET ROLE "+role);e!=nil{t.Fatal(e)}
 restricted,e:=NewStore(roleDB);if e!=nil{t.Fatal(e)};if e=restricted.ReadySpades(ctx);e!=nil{t.Fatal("runtime grants",e)};if e=restricted.ReadySpadesSocial(ctx);e!=nil{t.Fatal("social grants",e)}
 for _,table:=range []string{"spades_seats","spades_events","spades_hands","spades_results","spades_chat","spades_reactions","spades_chat_reports","spades_chat_hidden","spades_rematch_votes","spades_rematches","spades_shares"}{
  if _,e=roleDB.Exec("DELETE FROM bg_account_social."+table+" WHERE false");e==nil{t.Fatal("history deletion permitted",table)}
  var mutable bool;if e=roleDB.QueryRow("SELECT has_any_column_privilege(current_user,$1,'UPDATE') OR has_table_privilege(current_user,$1,'TRUNCATE')","bg_account_social."+table).Scan(&mutable);e!=nil||mutable{t.Fatal("history mutation allowed",table,e)}
 }
 if _,e=store.DB.Exec("GRANT UPDATE ON bg_account_social.spades_hands TO "+role);e!=nil{t.Fatal(e)};if e=restricted.ReadySpades(ctx);!errors.Is(e,ErrUnavailable){t.Fatal("overprivileged runtime accepted",e)}
 if _,e=store.DB.Exec("REVOKE UPDATE ON bg_account_social.spades_hands FROM "+role);e!=nil{t.Fatal(e)};if e=restricted.ReadySpades(ctx);e!=nil{t.Fatal(e)}
 t.Log("SP9 RECOVERY PASS locked-room isolation, worker progress, cancelled transaction, database restart, separate backend process, exact replay and immutable runtime grants")
}
