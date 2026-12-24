//go:build account420_integration

package social
import(
 "context"
 "encoding/json"
 "fmt"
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
func sp7Check(t *testing.T,h *Handler,method,path,raw string,c *http.Cookie,status int)*httptest.ResponseRecorder{
 t.Helper();var cookies []*http.Cookie;if c!=nil{cookies=append(cookies,c)}
 w:=request(h,method,path,raw,cookies...);if w.Code!=status{t.Fatalf("%s %s: got %d want %d: %s",method,path,w.Code,status,w.Body.String())};return w
}
func sp7History(t *testing.T,w *httptest.ResponseRecorder)SpadesHistory{t.Helper();var x struct{History SpadesHistory};if e:=json.Unmarshal(w.Body.Bytes(),&x);e!=nil{t.Fatal(e)};return x.History}
func sp7Stats(t *testing.T,w *httptest.ResponseRecorder)SpadesStats{t.Helper();var x struct{Statistics SpadesStats};if e:=json.Unmarshal(w.Body.Bytes(),&x);e!=nil{t.Fatal(e)};return x.Statistics}
func sp7Complete(t *testing.T,h *Handler,ids []string,v SpadesView)SpadesView{
 t.Helper();ctx:=context.Background()
 for step:=0;step<57*200;step++{
  v=sp6Get(t,h.Spades,ids[0],v.ID);if v.State.Phase=="match-complete"{return v}
  if v.State.CanAdvance{if _,e:=h.Spades.Act(ctx,ids[0],v.ID,sp6Command(t,v,"medium"));e!=nil{t.Fatal(e)};continue}
  var seat int;switch a:=v.State.Active.(type){case sp.BiddingView:seat=a.Turn;case sp.TrickView:seat=*a.Turn;default:t.Fatal("missing active")}
  p:=sp6Get(t,h.Spades,ids[seat],v.ID);if _,e:=h.Spades.Act(ctx,ids[seat],v.ID,sp6Command(t,p,"medium"));e!=nil{t.Fatal(e)}
 };t.Fatal("match bound exceeded");return v
}
func TestSP7SocialHistoryStats(t *testing.T){
 store,h,_,ids,cookies:=sp6Fixture(t);h.XP=&Contributions{Store:store};ctx:=context.Background()
 v:=sp6Start(t,h,cookies,[]int{0,1,2,3});base:=sp6Base+"/"+v.ID;chat:=sp6Base+"/rooms/"+v.RoomID+"/chat"
 sp7Check(t,h,"GET",base+"/history","",nil,401);sp7Check(t,h,"GET",base+"/history","",cookies[4],404)
 initial:=sp7History(t,sp7Check(t,h,"GET",base+"/history","",cookies[1],200));if len(initial.Hands)!=0||initial.Summary!=nil||initial.Seat!=1{t.Fatal("initial history leak")}
 sp7Check(t,h,"POST",base+"/share","{}",cookies[0],409);sp7Check(t,h,"POST",base+"/rematch","{}",cookies[0],409)
 sp7Check(t,h,"GET",chat,"",cookies[4],404)
 msg:=SpadesChatAction{Action:"send",RequestID:bc06ActionID(t),Body:"Hello from our Spades table"}
 w:=sp7Check(t,h,"POST",chat,body(msg),cookies[0],200);if !strings.Contains(w.Body.String(),msg.Body){t.Fatal("chat missing")}
 sp7Check(t,h,"POST",chat,body(msg),cookies[0],200);msg.Body="changed";sp7Check(t,h,"POST",chat,body(msg),cookies[0],409)
 react:=SpadesChatAction{Action:"react",Sequence:1,Emoji:"👍"};sp7Check(t,h,"POST",chat,body(react),cookies[1],200)
 w=sp7Check(t,h,"POST",chat,body(react),cookies[1],200);if !strings.Contains(w.Body.String(),"\"👍\":1"){t.Fatal("reaction duplicate")}
 react.Emoji="arbitrary";sp7Check(t,h,"POST",chat,body(react),cookies[1],400)
 sp7Check(t,h,"POST",chat,body(SpadesChatAction{Action:"hide",Sequence:1}),cookies[1],403)
 sp7Check(t,h,"POST",chat,body(SpadesChatAction{Action:"report",Sequence:1,Reason:"Test moderation"}),cookies[1],200)
 sp7Check(t,h,"POST",chat,body(SpadesChatAction{Action:"hide",Sequence:1}),cookies[0],200)
 w=sp7Check(t,h,"GET",chat,"",cookies[2],200);if strings.Contains(w.Body.String(),"Hello from"){t.Fatal("hidden message exposed")}
 if e:=store.Relationship(ctx,ids[2],ids[1],"block",true);e!=nil{t.Fatal(e)}
 sp7Check(t,h,"GET",chat,"",cookies[1],404);sp7Check(t,h,"GET",chat,"",cookies[2],404)
 if e:=store.Relationship(ctx,ids[2],ids[1],"block",false);e!=nil{t.Fatal(e)}
 if st:=sp7Stats(t,sp7Check(t,h,"GET",sp6Base+"/statistics","",cookies[0],200));st.GamesPlayed!=0||st.HandsPlayed!=0{t.Fatal("active match counted")}
 v=sp7Complete(t,h,ids,v);if v.State.Summary==nil{t.Fatal("terminal summary")}
 history:=sp7History(t,sp7Check(t,h,"GET",base+"/history","",cookies[2],200))
 if len(history.Hands)!=v.State.CompletedHands||!reflect.DeepEqual(history.Summary,v.State.Summary){t.Fatal("history mismatch")}
 for _,hand:=range history.Hands{if len(hand.Tricks)!=13||len(hand.OriginalHands)!=4{t.Fatal("missing complete trick review")}}
 for i:=0;i<4;i++{
  st:=sp7Stats(t,sp7Check(t,h,"GET",sp6Base+"/statistics","",cookies[i],200));var bids,tricks,errSum,contracts,bags,penalties,nilGood,nilBad int
  for _,r:=range v.State.Summary.Entries{bids+=r.Bids[i];tricks+=r.Taken[i];d:=r.Bids[i]-r.Taken[i];if d<0{d=-d};errSum+=d;s:=r.Breakdown[i%2];if s.Made&&s.Bid>0{contracts++};bags+=s.BagPoints;penalties+=-s.Penalty/100;if r.Bids[i]==0{if r.Taken[i]==0{nilGood++}else{nilBad++}}}
  wins:=0;if *v.State.WinnerTeam==i%2{wins=1};n:=float64(v.State.CompletedHands)
  if st.GamesPlayed!=1||st.Wins!=wins||st.Losses!=1-wins||st.WinPercentage!=100*float64(wins)||st.HandsPlayed!=int(n)||st.AverageBid!=float64(bids)/n||st.AverageTricks!=float64(tricks)/n||st.BiddingAccuracy!=float64(errSum)/n||st.ContractsFulfilled!=contracts||st.BagsAccumulated!=bags||st.BagPenalties!=penalties||st.SuccessfulNil!=nilGood||st.FailedNil!=nilBad||st.WinningStreak!=wins||st.BestPartnership!=nil{t.Fatal("statistics mismatch",i,st)}
 }
 w=sp7Check(t,h,"POST",base+"/share","{}",cookies[0],200);var share struct{PostID string};if e:=json.Unmarshal(w.Body.Bytes(),&share);e!=nil||!uuid.MatchString(share.PostID){t.Fatal("share response")}
 w=sp7Check(t,h,"POST",base+"/share","{}",cookies[0],200);if !strings.Contains(w.Body.String(),share.PostID){t.Fatal("share not idempotent")}
 var content string;var count int;if e:=store.DB.QueryRow("SELECT body FROM bg_account_social.posts WHERE id=$1 AND author=$2",share.PostID,ids[0]).Scan(&content);e!=nil||!strings.Contains(content,"completed BongGoggles Spades partnership match")||strings.Contains(content,ids[1])||strings.Contains(content,v.ID){t.Fatal("share privacy",content,e)}
 if e:=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.contribution_xp_events WHERE source_id=$1 AND subject=$2 AND action='grant'",share.PostID,ids[0]).Scan(&count);e!=nil||count!=1{t.Fatal("XP integration",count,e)}
 sp7Check(t,h,"POST",base+"/share",body(map[string]int{"score":9999}),cookies[0],400)
 sp7Check(t,h,"POST",base+"/share","{}",cookies[4],404)
 w=sp7Check(t,h,"POST",sp6Base+"/leaderboard",body(map[string]bool{"enabled":true}),cookies[0],200);if !strings.Contains(w.Body.String(),"\"leaderboard\":[]"){t.Fatal("ineligible leaderboard entry")}
 for i:=0;i<4;i++{r:=sp7History(t,sp7Check(t,h,"POST",base+"/rematch","{}",cookies[i],200));if i<3&&r.RematchRoom!=""{t.Fatal("premature rematch")};if i==3{if r.RematchRoom==""{t.Fatal("missing rematch")};room,e:=h.Rooms.Get(ctx,ids[0],r.RematchRoom);if e!=nil||room.Status!="ready"||room.Visibility!="private"{t.Fatal("rematch room",e)};for j,p:=range room.Seats{if p.Subject!=ids[j]||p.Team!=j%2{t.Fatal("rematch roster")}};again:=sp7History(t,sp7Check(t,h,"POST",base+"/rematch","{}",cookies[0],200));if again.RematchRoom!=r.RematchRoom{t.Fatal("duplicate rematch")}}}
 t.Logf("SP7 SOCIAL PASS hands=%d complete history, chat/reactions/moderation/block, canonical stats, XP share, opt-in eligibility and unanimous rematch",v.State.CompletedHands)
 sp7Browser(t,h,cookies,v,false)
 sp7LeaderboardFixture(t,store,h,ids,cookies,v)
}
func TestSP7CorrectiveBrowserLeaderboard(t *testing.T){
 store,h,_,ids,cookies:=sp6Fixture(t)
 // Fresh isolated database needs one canonical completed match for the browser and
 // leaderboard fixtures. The previously passing social assertions are not rerun.
 v:=sp7Complete(t,h,ids,sp6Start(t,h,cookies,[]int{0,1,2,3}))
 if e:=h.Spades.RankConsent(context.Background(),ids[0],true);e!=nil{t.Fatal(e)}
 t.Logf("SP7 CORRECTIVE FIXTURE hands=%d authoritative completed match",v.State.CompletedHands)
 sp7Browser(t,h,cookies,v,true)
 sp7LeaderboardFixture(t,store,h,ids,cookies,v)
}
func sp7Browser(t *testing.T,h *Handler,cookies []*http.Cookie,v SpadesView,corrective bool){
 t.Helper();ctx:=context.Background()
 // Browser checks actual published UI against this authenticated completed match.
 root,e:=filepath.Abs("../../bong-goggles/web");if e!=nil{t.Fatal(e)};dist:=filepath.Join(root,"dist");files:=http.FileServer(http.Dir(dist))
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if strings.HasPrefix(r.URL.Path,"/social-api/"){r.URL.Path=strings.TrimPrefix(r.URL.Path,"/social-api");r.Host="bonggoggles.420integrated.org";r.Header.Set("X-Forwarded-Proto","https");if r.Method!="GET"{r.Header.Set("Origin","https://bonggoggles.420integrated.org")};h.ServeHTTP(w,r);return}
  if r.URL.Path=="/games/spades/online"{http.ServeFile(w,r,filepath.Join(dist,"index.html"));return};files.ServeHTTP(w,r)
 }));defer server.Close()
 run,cancel:=context.WithTimeout(ctx,3*time.Minute);defer cancel();cmd:=exec.CommandContext(run,"node","scripts/qualify-sp7-browser.mjs");cmd.Dir=root
 cmd.Env=append(os.Environ(),"SP7_CORRECTIVE="+map[bool]string{true:"1",false:"0"}[corrective],"SP7_URL="+server.URL,"SP7_MATCH="+v.ID,"SP7_COOKIE_NAME="+cookies[0].Name,"SP7_COOKIE="+cookies[0].Value,"SP7_OUTSIDER="+cookies[4].Value,"SP7_HANDS="+fmt.Sprint(v.State.CompletedHands))
 out,e:=cmd.CombinedOutput();if e!=nil{t.Fatalf("browser %v\n%s",e,out)};t.Logf("%s",out)
}


func sp7LeaderboardFixture(t *testing.T,store *Store,h *Handler,ids []string,cookies []*http.Cookie,v SpadesView){
 t.Helper();ctx:=context.Background()
 // The source is the actual completed authoritative match. These isolated
 // projection fixtures are never network commands or evidence of live play.
 for i:=0;i<6;i++{
  id,e:=newID();if e!=nil{t.Fatal(e)};room,e:=newID();if e!=nil{t.Fatal(e)}
  state:=sp6Read(t,store.DB,v.ID);state.ID=id;raw,digest,e:=spadesEncode(state);if e!=nil{t.Fatal(e)}
  m:=*v.State.Summary;m.MatchID=id;result,e:=json.Marshal(m);if e!=nil{t.Fatal(e)}
  visibility:="public";if i==4{visibility="private"}
  tx,e:=store.DB.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)}
  exec:=func(q string,args ...any){t.Helper();if _,e:=tx.ExecContext(ctx,q,args...);e!=nil{tx.Rollback();t.Fatal(e)}}
  exec("INSERT INTO bg_account_social.classic_rooms(id,host,game_id,visibility,seat_count,format,status) VALUES($1,$2,'spades',$3,4,'','completed')",room,ids[0],visibility)
  exec("INSERT INTO bg_account_social.spades_matches(id,room_id,revision,phase,state,digest) VALUES($1,$2,$3,'match-complete',$4,$5)",id,room,state.Version+1,string(raw),digest)
  for j:=0;j<4;j++{var subject,difficulty any=ids[j],nil;if i==5&&j==3{subject=nil;difficulty="medium"};exec("INSERT INTO bg_account_social.spades_seats(match_id,seat,subject,difficulty) VALUES($1,$2,$3,$4)",id,j,subject,difficulty)}
  req,e:=newID();if e!=nil{t.Fatal(e)}
  exec("INSERT INTO bg_account_social.spades_events(match_id,revision,request_id,actor_seat,kind,command,request_digest,after_digest) VALUES($1,$2,$3,0,'human','{}'::jsonb,$4,$4)",id,state.Version+1,req,digest)
  exec("INSERT INTO bg_account_social.spades_results(match_id,revision,winner_team,result) VALUES($1,$2,$3,$4)",id,state.Version+1,*m.WinnerTeam,string(result))
  if e=tx.Commit();e!=nil{t.Fatal(e)}
 }
 ranks,e:=h.Spades.Leaderboard(ctx,ids[4]);if e!=nil||len(ranks)!=1||ranks[0].Subject!=ids[0]||ranks[0].Games!=5{t.Fatal("leaderboard eligibility",ranks,e)}
 st,e:=h.Spades.Statistics(ctx,ids[0]);if e!=nil||st.GamesPlayed!=7||st.BestPartnership==nil||st.BestPartnership.Subject!=ids[2]||st.BestPartnership.Games!=7{t.Fatal("career partnership projection",st,e)}
 if e=store.Relationship(ctx,ids[4],ids[0],"block",true);e!=nil{t.Fatal(e)}
 ranks,e=h.Spades.Leaderboard(ctx,ids[4]);if e!=nil||len(ranks)!=0{t.Fatal("blocked leaderboard",ranks,e)}
 if e=store.Relationship(ctx,ids[4],ids[0],"block",false);e!=nil{t.Fatal(e)}
 sp7Check(t,h,"POST",sp6Base+"/leaderboard",body(map[string]bool{"enabled":false}),cookies[0],200)
 ranks,e=h.Spades.Leaderboard(ctx,ids[4]);if e!=nil||len(ranks)!=0{t.Fatal("withdrawn consent",ranks,e)}
 t.Log("SP7 LEADERBOARD PASS projection fixtures: minimum five public four-human completed matches; opt-in/withdrawal; blocks; private and computer exclusion; best partnership")
}
