//go:build account420_integration

package social
import("context";"encoding/json";"net/http";"strings";"testing";"bytes";"fmt";"sync";"time";"runtime";"os")

func TestGO9AuthenticatedSecurity(t *testing.T){
 if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("isolated PostgreSQL required")}
 store,h,a,b,broker:=bg81IsolatedFixture(t,"198.51.100.226");ctx:=context.Background();third:=bc05Login(t,h,broker,extraThird,"198.51.100.227")
 adapter,e:=NewGoRulesAdapter();if e!=nil{t.Fatal(e)};h.Sessions.Rules=func(game string)ClassicRule{if game=="go"{return adapter};return nil}
 create:=body(map[string]any{"gameId":"go","visibility":"private","seatCount":2})
 probe:=func(method,path,payload string,c *http.Cookie,want int){t.Helper();var cookies []*http.Cookie;if c!=nil{cookies=append(cookies,c)};r:=request(h,method,path,payload,cookies...);if r.Code!=want{t.Fatalf("%s %s got %d want %d: %s",method,path,r.Code,want,r.Body.String())}}
 probe("POST","/v1/classic-rooms",create,nil,401);probe("POST","/v1/classic-rooms",create,&http.Cookie{Name:sessionCookieName,Value:"forged"},401)
 for _,field:=range []string{"host","subject","color","wager","escrow","token","settlement","bet"}{p:=map[string]any{"gameId":"go","visibility":"private","seatCount":2,field:memberB};probe("POST","/v1/classic-rooms",body(p),a,400)}
 room:=bc05Create(t,h,a,"go","private",2);rp:="/v1/classic-rooms/"+room.ID
 probe("GET",rp,"",third,404);probe("POST",rp+"/change",body(map[string]any{"action":"join","seat":1,"expectedRevision":room.Revision}),third,404)
 for _,p:=range [][2]string{{memberA,memberB},{memberB,memberA}}{if e=store.Relationship(ctx,p[0],p[1],"follow",true);e!=nil{t.Fatal(e)}}
 code,room:=bc05Change(t,h,a,room.ID,room.Revision,1,"invite",map[string]any{"target":memberB});if code!=200{t.Fatal("invite",code)}
 probe("GET",rp+"/chat","",b,404)
 code,room=bc05Change(t,h,b,room.ID,room.Revision,1,"accept",nil);if code!=200||room.Status!="ready"{t.Fatal("accept",code)}
 start:=body(map[string]any{"roomId":room.ID,"clockProfile":"untimed"})
 probe("POST","/v1/classic-sessions",start,b,404);probe("POST","/v1/classic-sessions",start,nil,401)
 probe("POST","/v1/classic-sessions",body(map[string]any{"roomId":room.ID,"clockProfile":"untimed","scores":[]int{999,0}}),a,400)
 match:=bc06Start(t,h,a,room.ID);path:="/v1/classic-sessions/"+match.ID
 read:=func(c *http.Cookie)ClassicSessionView{t.Helper();r:=request(h,"GET",path,"",c);if r.Code!=200{t.Fatal(r.Code,r.Body.String())};var v struct{Session ClassicSessionView;OnChain,Wager,Rewards bool};if json.Unmarshal(r.Body.Bytes(),&v)!=nil||v.OnChain||v.Wager||v.Rewards{t.Fatal("authority")};return v.Session}
 first:=read(a);if first.ViewerSeat!=0||read(b).ViewerSeat!=1{t.Fatal("seat binding")}
 command:=func(seq int64,id,move string)string{return body(map[string]any{"action":"move","expectedSequence":seq,"requestId":id,"move":json.RawMessage(move)})}
 for _,suffix:=range []string{"","/events?after=0","/go-review"}{probe("GET",path+suffix,"",nil,401);probe("GET",path+suffix,"",third,404)}
 for _,bad:=range []string{`{"type":"place","point":180,"actor":2}`,`{"type":"place","point":180,"POINT":181}`,`{"type":"place","Type":"pass","point":180}`,`{"type":"place","point":180,"board":[]}`,`{"type":"pass","scores":[0,100]}`,`{"type":"pass","elapsed":0}`,`{"type":"timeout"}`,`{"type":"place","point":361}`,`{"type":"place","point":180,"color":"White"}`}{probe("POST",path+"/action",command(2,bc06ActionID(t),bad),a,400)}
 probe("POST",path+"/action",strings.Repeat("x",4097),a,400)
 id:=bc06ActionID(t);valid:=command(2,id,`{"type":"place","point":180}`)
 for _,c:=range []*http.Cookie{b,third}{r:=request(h,"POST",path+"/action",valid,c);if r.Code==200||r.Code>=500{t.Fatal("unauthorized move",r.Code)}}
 if now:=read(a);now.Sequence!=first.Sequence||!bytes.Equal(now.PrivateView,first.PrivateView){t.Fatal("denials modified board")}
 probe("POST",path+"/action",valid,a,200);probe("POST",path+"/action",valid,a,200)
 probe("POST",path+"/action",command(2,id,`{"type":"place","point":181}`),a,409)
 probe("POST",path+"/action",valid,b,409);probe("POST",path+"/action",command(2,bc06ActionID(t),`{"type":"pass"}`),b,409)
 if r:=request(h,"POST",path+"/action",command(3,bc06ActionID(t),`{"type":"place","point":180}`),b);r.Code==200||r.Code>=500{t.Fatal("occupied move",r.Code)}
 probe("POST",path+"/action",command(3,bc06ActionID(t),`{"type":"pass"}`),b,200)
 probe("POST",path+"/action",command(4,bc06ActionID(t),`{"type":"pass"}`),a,200)
 consent:=command(5,bc06ActionID(t),`{"type":"accept"}`);probe("POST",path+"/action",consent,a,200);probe("POST",path+"/action",consent,a,200)
 probe("POST",path+"/action",command(6,bc06ActionID(t),`{"type":"accept"}`),a,409)
 // Do not assume an isolated stone is proved dead. Use a new hypothetical
 // confirmation to invalidate consent, then restore the original board.
 probe("POST",path+"/action",command(6,bc06ActionID(t),`{"type":"confirm-start"}`),b,200)
 probe("POST",path+"/action",command(7,bc06ActionID(t),`{"type":"confirm-end"}`),a,200)
 var v struct{Accepted []bool;Phase string;Board []int};cur:=read(a);if json.Unmarshal(cur.PrivateView,&v)!=nil||v.Phase!="scoring"||v.Accepted[0]||v.Accepted[1]||v.Board[180]!=1{t.Fatal("dispute restoration",v)}
 probe("POST",path+"/action",command(8,bc06ActionID(t),`{"type":"resign"}`),b,200)
 final:=read(a);if final.Status!="finished"||final.Sequence!=8{t.Fatal("terminal",final)}
 probe("POST",path+"/action",command(9,bc06ActionID(t),`{"type":"pass"}`),a,409)
 probe("POST",path+"/go-review",`{}`,a,404);probe("GET",path+"/go-review","",third,404)
 chatID:=bc06ActionID(t);chat:=body(map[string]any{"requestId":chatID,"body":"<script>literal</script>"})
 probe("POST",rp+"/chat",chat,a,200);probe("POST",rp+"/chat",chat,a,200)
 probe("POST",rp+"/chat",body(map[string]any{"requestId":chatID,"body":"tamper"}),a,409)
 probe("POST",rp+"/chat",body(map[string]any{"requestId":bc06ActionID(t),"body":"x","sender":memberB}),a,400)
 probe("POST",rp+"/chat",body(map[string]any{"requestId":bc06ActionID(t),"body":strings.Repeat("x",501)}),a,400)
 probe("GET",rp+"/chat","",third,404)
 if e=store.Relationship(ctx,memberB,memberA,"block",true);e!=nil{t.Fatal(e)}
 probe("GET",rp+"/chat","",a,404);probe("POST",rp+"/chat",chat,b,404);probe("GET",path+"/go-review","",a,404)
 if e=store.Relationship(ctx,memberB,memberA,"block",false);e!=nil{t.Fatal(e)}
 if e=h.Sessions.VerifyRules(ctx,match.ID);e!=nil{t.Fatal(e)}
 var moves,commands int;if e=store.DB.QueryRowContext(ctx,"SELECT (SELECT count(*) FROM bg_account_social.classic_rule_moves WHERE session_id=$1),(SELECT count(*) FROM bg_account_social.classic_session_commands WHERE session_id=$1)",match.ID).Scan(&moves,&commands);e!=nil||moves!=7||commands!=7{t.Fatal("journal cardinality",moves,commands,e)}
 // A separate restricted database role cannot alter Go history; the
 // isolated operator deliberately corrupts a durable trace and must be
 // detected even after the replay prefix has been cached.
 var hash string
 if e=store.DB.QueryRowContext(ctx,"SELECT after_hash FROM bg_account_social.classic_rule_moves WHERE session_id=$1 AND sequence=2",match.ID).Scan(&hash);e!=nil{t.Fatal(e)}
 tx,e:=store.DB.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)}
 for _,q:=range []string{"CREATE ROLE go9_history_test NOLOGIN","GRANT USAGE ON SCHEMA bg_account_social TO go9_history_test","GRANT SELECT,INSERT ON bg_account_social.classic_rule_moves,bg_account_social.classic_rule_genesis,bg_account_social.classic_room_messages TO go9_history_test","SET LOCAL ROLE go9_history_test"}{if _,e=tx.ExecContext(ctx,q);e!=nil{tx.Rollback();t.Fatal(e)}}
 for _,name:=range []string{"classic_rule_moves","classic_rule_genesis","classic_room_messages"}{var forbidden bool;if e=tx.QueryRowContext(ctx,"SELECT has_any_column_privilege(current_user,$1,'UPDATE') OR has_table_privilege(current_user,$1,'DELETE') OR has_table_privilege(current_user,$1,'TRUNCATE')","bg_account_social."+name).Scan(&forbidden);e!=nil||forbidden{tx.Rollback();t.Fatal("history mutation privilege",name,e)}}
 if e=tx.Rollback();e!=nil{t.Fatal(e)}
 if _,e=store.DB.ExecContext(ctx,"UPDATE bg_account_social.classic_rule_moves SET after_hash=$3 WHERE session_id=$1 AND sequence=$2",match.ID,2,strings.Repeat("f",64));e!=nil{t.Fatal(e)}
 if e=h.Sessions.VerifyRules(ctx,match.ID);e==nil{t.Fatal("tampered journal accepted")}
 if _,e=store.DB.ExecContext(ctx,"UPDATE bg_account_social.classic_rule_moves SET after_hash=$3 WHERE session_id=$1 AND sequence=$2",match.ID,2,hash);e!=nil{t.Fatal(e)}
 if e=h.Sessions.VerifyRules(ctx,match.ID);e!=nil{t.Fatal("restored journal rejected",e)}
 // Exactly one shared review budget for each authenticated subject; the
 // earlier blocked review consumed one slot, including unauthorized probes.
 for i:=0;i<19;i++{probe("GET",path+"/go-review","",a,200)}
 probe("GET",path+"/go-review","",a,429);probe("GET",path+"/go-review","",b,200)
 // The standard write limiter is shared by long action paths. Exhaust a
 // separate subject's bucket with malformed requests, never valid moves.
 limited:=false;for i:=0;i<61;i++{r:=request(h,"POST",path+"/action","{}",third);if r.Code==429{limited=true;break};if r.Code!=400{t.Fatal("rate fixture",r.Code)}}
 if !limited{t.Fatal("write rate limit missing")}
 if now:=read(a);now.Sequence!=final.Sequence||!bytes.Equal(now.PrivateView,final.PrivateView){t.Fatal("post-completion mutation")}
 t.Log("GO9 SECURITY PASS guest/forged/outsider, private consent, strict payload, stale and conflicting replays, scoring dispute, chat block and sanitization, write/review limits, immutable journal, nonfinancial flags")
}

func TestGO9ConcurrentCapacity(t *testing.T){
 if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("isolated PostgreSQL required")}
 store,h,_,_,_:=bg81IsolatedFixture(t,"198.51.100.225");ctx,cancel:=context.WithTimeout(context.Background(),2*time.Minute);defer cancel()
 a,e:=NewGoRulesAdapter();if e!=nil{t.Fatal(e)};s:=h.Sessions;s.Rules=func(game string)ClassicRule{if game=="go"{return a};return nil};store.DB.SetMaxOpenConns(12)
 type match struct{id string;subjects [2]string};matches:=make([]match,4)
 for i:=range matches{for j:=range matches[i].subjects{v,e:=newID();if e!=nil{t.Fatal(e)};matches[i].subjects[j]=v;if e=store.EnsureMember(ctx,v);e!=nil{t.Fatal(e)}};m:=&matches[i];r,e:=s.Rooms.CreateWithFormat(ctx,m.subjects[0],"go","public",2,"");if e!=nil{t.Fatal(e)};r,e=s.Rooms.Change(ctx,m.subjects[1],r.ID,RoomChange{Action:"join",Seat:1,ExpectedRevision:r.Revision});if e!=nil{t.Fatal(e)};v,e:=s.Start(ctx,m.subjects[0],r.ID);if e!=nil{t.Fatal(e)};m.id=v.ID}
 runtime.GC();var baseline runtime.MemStats;runtime.ReadMemStats(&baseline);peak:=baseline.HeapAlloc;started:=time.Now();var wg sync.WaitGroup
 for i,m:=range matches{wg.Add(1);go func(i int,m match){defer wg.Done()
  for j:=0;j<24;j++{id,e:=newID();if e!=nil{t.Error(e);return};p:=i*36+j;raw:=json.RawMessage(fmt.Sprintf("{\"type\":\"place\",\"point\":%d}",p));v,e:=s.Act(ctx,m.subjects[j%2],m.id,ClassicSessionAction{RequestID:id,ExpectedSequence:int64(j+2),Action:"move",Move:raw});if e!=nil||v.Sequence!=int64(j+2){t.Error("capacity",i,j,e);return}}
  if e:=s.VerifyRules(ctx,m.id);e!=nil{t.Error(e)}
 }(i,m)}
 done:=make(chan struct{});go func(){wg.Wait();close(done)}();tick:=time.NewTicker(20*time.Millisecond);defer tick.Stop()
 sample:for{select{case <-done:break sample;case <-tick.C:var m runtime.MemStats;runtime.ReadMemStats(&m);if m.HeapAlloc>peak{peak=m.HeapAlloc}}}
 for _,m:=range matches{v,e:=s.Get(ctx,m.subjects[0],m.id);if e!=nil||v.Sequence!=25{t.Fatal("incomplete capacity",v.Sequence,e)};var n int;if e=store.DB.QueryRowContext(ctx,"SELECT count(*) FROM bg_account_social.classic_rule_moves WHERE session_id=$1",m.id).Scan(&n);e!=nil||n!=24{t.Fatal("journal",n,e)}}
 if peak>128<<20||time.Since(started)>2*time.Minute{t.Fatal("capacity ceiling",peak,time.Since(started))}
 t.Logf("GO9 CAPACITY PASS matches=4 actions=96 peakHeap=%d elapsedMs=%d",peak,time.Since(started).Milliseconds())
}
