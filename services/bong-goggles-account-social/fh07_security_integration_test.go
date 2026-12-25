//go:build account420_integration && fh05_multiplayer

package social

import(
 "bytes"
 "context"
 "encoding/json"
 "fmt"
 "net/http"
 "net/http/httptest"
 "strings"
 "sync"
 "testing"
 fh "github.com/420integrated/420-integrated/packages/fivehundred"
)

func TestFH07AuthenticatedAdversarialConcurrency(t *testing.T){
 store,h,host,peer,broker:=bg81IsolatedFixture(t,"198.51.100.211")
 third:=bc05Login(t,h,broker,extraThird,"198.51.100.212");fourth:=bc05Login(t,h,broker,fhFourth,"198.51.100.213");outsider:=bc05Login(t,h,broker,fhOutsider,"198.51.100.214")
 cookies:=[]*http.Cookie{host,peer,third,fourth};ids:=[]string{memberA,memberB,extraThird,fhFourth};a:=fh05Service(t,store,h);ctx:=context.Background()
 r:=fh05Public(t,store,h,cookies,15,false,ids,outsider);m:=bc06Start(t,h,host,r.ID);seat:=*m.TurnSeat;base:="/v1/classic-sessions/"+m.ID;path:=base+"/action"
 check:=func(method,path,raw string,c *http.Cookie,want int){t.Helper();var w *httptest.ResponseRecorder;if c==nil{w=request(h,method,path,raw)}else{w=request(h,method,path,raw,c)};if w.Code!=want{t.Fatalf("%s %s got %d want %d: %s",method,path,w.Code,want,w.Body.String())}}
 rawState:=func()fh.State{t.Helper();var raw json.RawMessage;if e:=store.DB.QueryRow("SELECT engine_state FROM bg_account_social.classic_sessions WHERE id=$1",m.ID).Scan(&raw);e!=nil{t.Fatal(e)};f,e:=a.decode(raw);if e!=nil{t.Fatal(e)};x,e:=fhRestore(f);if e!=nil{t.Fatal(e)};return x.Snapshot()}
 s:=rawState()
 for i,c:=range cookies{w:=request(h,"GET",base,"",c);if w.Code!=200{t.Fatal(w.Code)};for owner,hand:=range s.Hands{for _,card:=range hand{if bytes.Contains(w.Body.Bytes(),[]byte("\""+card+"\""))!=(owner==i){t.Fatal("hidden card",i,owner,card)}}};for _,card:=range s.Kitty{if bytes.Contains(w.Body.Bytes(),[]byte("\""+card+"\"")){t.Fatal("kitty leak")}}}
 move:=fh.Command{Kind:"bid",Version:0,Seat:seat,Contract:"6-spades"};rid:=bc06ActionID(t);raw:=body(ClassicSessionAction{RequestID:rid,Action:"move",ExpectedSequence:2,Move:json.RawMessage(body(move))})
 check("GET",base,"",nil,401);check("GET",base,"",outsider,404);check("POST",path,raw,outsider,404)
 check("POST",path,strings.Repeat(" ",4097)+raw,cookies[seat],400)
 check("POST",path,strings.TrimSuffix(raw,"}")+",\"winnerSeat\":0}",cookies[seat],400)
 cross:=httptest.NewRequest("POST","https://bonggoggles.420integrated.org"+path,strings.NewReader(raw));cross.Header.Set("X-Forwarded-Proto","https");cross.Header.Set("Origin","https://untrusted.invalid");cross.Header.Set("Content-Type","application/json");cross.AddCookie(cookies[seat]);w:=httptest.NewRecorder();h.ServeHTTP(w,cross);if w.Code!=403{t.Fatal("cross origin",w.Code)}
 if bad:=bc06Act(t,h,cookies[(seat+1)%4],m.ID,"move",2,move,bc06ActionID(t));bad.Code==200{t.Fatal("wrong actor")}
 bad:=move;bad.Seat=(seat+1)%4;if x:=bc06Act(t,h,cookies[seat],m.ID,"move",2,bad,bc06ActionID(t));x.Code==200{t.Fatal("seat spoof")}
 if rawState().Version!=0{t.Fatal("rejected mutation")}
 // Simultaneous distinct commands at the same sequence: exactly one commits.
 var wg sync.WaitGroup;start:=make(chan struct{});results:=make(chan int,8);requests:=make([]string,8)
 for i:=range requests{requests[i]=body(ClassicSessionAction{RequestID:bc06ActionID(t),Action:"move",ExpectedSequence:2,Move:json.RawMessage(body(move))});wg.Add(1);go func(i int){defer wg.Done();<-start;results<-request(h,"POST",path,requests[i],cookies[seat]).Code}(i)}
 close(start);wg.Wait();close(results);wins:=0;for code:=range results{if code==200{wins++}else if code!=409{t.Fatal("concurrent result",code)}};if wins!=1{t.Fatal("exclusive command",wins)}
 // Identical retries of the actual accepted receipt cannot mutate the journal.
 var accepted string;for _,candidate:=range requests{if request(h,"POST",path,candidate,cookies[seat]).Code==200{accepted=candidate;break}};if accepted==""{t.Fatal("accepted receipt missing")}
 start=make(chan struct{});results=make(chan int,8);for i:=0;i<8;i++{wg.Add(1);go func(){defer wg.Done();<-start;results<-request(h,"POST",path,accepted,cookies[seat]).Code}()};close(start);wg.Wait();close(results);for code:=range results{if code!=200{t.Fatal("idempotent retry",code)}}
 var n int;if e:=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.classic_rule_moves WHERE session_id=$1",m.ID).Scan(&n);e!=nil||n!=1{t.Fatal("journal",n,e)}
 // Two simultaneously progressing independent authoritative matches. Direct
 // service calls use authenticated fixture subjects, bypassing only HTTP rate
 // limiting; the earlier adversarial requests exercised actual HTTP authority.
 rooms:=[]ClassicRoomView{r,fh05Public(t,store,h,cookies,15,false,ids,outsider)};matches:=[]ClassicSessionView{fh05Get(t,h,host,m.ID),bc06Start(t,h,host,rooms[1].ID)}
 errCh:=make(chan error,2);counts:=make([]int,2)
 for i:=range matches{wg.Add(1);go func(i int){defer wg.Done();v:=matches[i];for step:=0;step<2500&&v.Status=="active";step++{
  s:=*v.TurnSeat;view,e:=h.Sessions.Get(ctx,ids[s],v.ID);if e!=nil{errCh<-e;return};move,e:=(fhBot{"hard"}).ChooseMove(view.PrivateView,"hard",[]json.RawMessage{json.RawMessage("{}")},NewRuleBudget(100000));if e!=nil{errCh<-e;return}
  if _,e=store.DB.Exec("UPDATE bg_account_social.classic_sessions SET updated_at=clock_timestamp()-interval '2 seconds' WHERE id=$1",v.ID);e!=nil{errCh<-e;return};rid,e:=newID();if e!=nil{errCh<-e;return}
  v,e=h.Sessions.Act(ctx,ids[s],v.ID,ClassicSessionAction{RequestID:rid,Action:"move",ExpectedSequence:view.Sequence+1,Move:move});if e!=nil{errCh<-fmt.Errorf("match %d step %d: %w",i,step,e);return};counts[i]++
 };if v.Status!="finished"{errCh<-fmt.Errorf("match %d incomplete",i);return};if e:=h.Sessions.VerifyRules(ctx,v.ID);e!=nil{errCh<-e;return};matches[i]=v;errCh<-nil}(i)}
 wg.Wait();close(errCh);for e:=range errCh{if e!=nil{t.Fatal(e)}};if matches[0].ID==matches[1].ID{t.Fatal("isolation")}
 for _,v:=range matches{if e:=h.Sessions.VerifyRules(ctx,v.ID);e!=nil{t.Fatal(e)}}
 t.Logf("FH07 SECURITY CONCURRENCY PASS matches=2 commands=%d distinct=8 retries=8 hiddenCards=true crossOrigin=true",counts[0]+counts[1])
}
