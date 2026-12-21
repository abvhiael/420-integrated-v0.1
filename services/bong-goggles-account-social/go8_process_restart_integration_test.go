//go:build account420_integration

package social

import("bytes";"context";"encoding/hex";"encoding/json";"io";"net/http";"os";"os/exec";"path/filepath";"strings";"testing";"time")

func TestGO8ScoringProcessRestart(t *testing.T) {
 if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("GO8 requires isolated PostgreSQL")}
 store,h,host,peer,broker:=bg81IsolatedFixture(t,"198.51.100.213")
 adapter,e:=NewGoRulesAdapter();if e!=nil{t.Fatal(e)}
 h.Sessions.Rules=func(game string)ClassicRule{if game=="go"{return adapter};return nil}
 room:=bc05Create(t,h,host,"go","public",2)
 status,room:=bc05Change(t,h,peer,room.ID,room.Revision,1,"join",nil);if status!=200||room.Status!="ready"{t.Fatal("join",status)}
 match,e:=h.Sessions.startWithClock(context.Background(),memberA,room.ID,"10+5x30");if e!=nil||match.Deadline==nil{t.Fatal("timed start",e)}
 key:=h.SignOn.key
 broker.mu.Lock();tokens,e:=json.Marshal(broker.tokens);broker.mu.Unlock();if e!=nil{t.Fatal(e)}
 exe,e:=os.Executable();if e!=nil{t.Fatal(e)}
 dir:=t.TempDir()
 client:=&http.Client{Timeout:5*time.Second,Transport:&http.Transport{DisableKeepAlives:true}}
 defer client.CloseIdleConnections()
 start:=func(label string)(*exec.Cmd,string){
  ready:=filepath.Join(dir,label+".ready")
  log,e:=os.Create(filepath.Join(dir,label+".log"));if e!=nil{t.Fatal(e)}
  cmd:=exec.Command(exe,"-test.run=^TestGO7BackendChild$","-test.v")
  cmd.Env=append(os.Environ(),"GO7_CHILD_ADDR=127.0.0.1:0","GO7_CHILD_READY="+ready,"GO7_CHILD_KEY="+hex.EncodeToString(key[:]),"GO7_CHILD_TOKENS="+string(tokens))
  cmd.Stdout=log;cmd.Stderr=log
  if e=cmd.Start();e!=nil{log.Close();t.Fatal(e)}
  t.Cleanup(func(){if cmd.ProcessState==nil{_ = cmd.Process.Kill();_ = cmd.Wait()};_ = log.Close()})
  for deadline:=time.Now().Add(20*time.Second);time.Now().Before(deadline);{
   if b,e:=os.ReadFile(ready);e==nil&&len(b)>0{return cmd,"http://"+string(b)}
   time.Sleep(50*time.Millisecond)
  }
  b,_:=os.ReadFile(log.Name());t.Fatalf("child did not start: %s",b);return nil,""
 }
 call:=func(base,method,path,data string,cookie *http.Cookie)(int,[]byte,error){
  req,e:=http.NewRequest(method,base+path,strings.NewReader(data));if e!=nil{return 0,nil,e}
  req.Host="bonggoggles.420integrated.org";req.Header.Set("X-Forwarded-Proto","https")
  if method!="GET"{req.Header.Set("Origin","https://bonggoggles.420integrated.org");req.Header.Set("Content-Type","application/json")}
  if cookie!=nil{req.AddCookie(cookie)}
  resp,e:=client.Do(req);if e!=nil{return 0,nil,e};defer resp.Body.Close()
  raw,e:=io.ReadAll(resp.Body);return resp.StatusCode,raw,e
 }
 endpoint:="/v1/classic-sessions/"+match.ID
 read:=func(base string,cookie *http.Cookie)ClassicSessionView{
  status,raw,e:=call(base,"GET",endpoint,"",cookie);if e!=nil||status!=200{t.Fatalf("read %d %s %v",status,raw,e)}
  var v struct{Session ClassicSessionView};if e=json.Unmarshal(raw,&v);e!=nil{t.Fatal(e)};return v.Session
 }
 move:=func(base string,cookie *http.Cookie,seq int64,action json.RawMessage,id string){
  status,raw,e:=call(base,"POST",endpoint+"/action",body(map[string]any{"action":"move","requestId":id,"expectedSequence":seq,"move":action}),cookie)
  if e!=nil||status!=200{t.Fatalf("move %d %s %v",status,raw,e)}
 }
 first,base:=start("before")
 move(base,host,2,json.RawMessage(`{"type":"pass"}`),bc06ActionID(t))
 move(base,peer,3,json.RawMessage(`{"type":"pass"}`),bc06ActionID(t))
 accept:=bc06ActionID(t);move(base,host,4,json.RawMessage(`{"type":"accept"}`),accept)
 before:=read(base,host);if before.Sequence!=4||before.Status!="active"||before.Deadline!=nil{t.Fatal("not suspended scoring",before)}
 var v struct{Phase string;Accepted []bool;Territory string};if e=json.Unmarshal(before.PrivateView,&v);e!=nil||v.Phase!="scoring"||!v.Accepted[0]||v.Accepted[1]||len(v.Territory)!=361{t.Fatal("scoring state",v,e)}
 pid:=first.Process.Pid;if e=first.Process.Kill();e!=nil{t.Fatal(e)};if e=first.Wait();e==nil{t.Fatal("expected killed process exit")}
 if _,_,e=call(base,"GET",endpoint,"",host);e==nil{t.Fatal("old listener still reachable")}
 second,next:=start("after");if second.Process.Pid==pid{t.Fatal("same process")}
 after:=read(next,host);if after.Sequence!=4||after.Deadline!=nil||!bytes.Equal(after.PrivateView,before.PrivateView){t.Fatal("scoring recovery diverged",after)}
 move(next,host,4,json.RawMessage(`{"type":"accept"}`),accept)
 if got:=read(next,host);got.Sequence!=4{t.Fatal("duplicate consent advanced journal")}
 move(next,peer,5,json.RawMessage(`{"type":"accept"}`),bc06ActionID(t))
 final:=read(next,peer);if final.Sequence!=5||final.Status!="finished"||final.WinnerSeat==nil||*final.WinnerSeat!=1||final.Deadline!=nil{t.Fatal("final scoring",final)}
 status,raw,e:=call(next,"GET",endpoint+"/go-review","",host);if e!=nil||status!=200{t.Fatal("review",status,string(raw),e)}
 var reply struct{Review GoReviewRecord};if e=json.Unmarshal(raw,&reply);e!=nil||reply.Review.Sequence!=5{t.Fatal("review",reply,e)}
 if e=h.Sessions.VerifyRules(context.Background(),match.ID);e!=nil{t.Fatal("journal",e)}
 var count int;if e=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.classic_rule_moves WHERE session_id=$1",match.ID).Scan(&count);e!=nil||count!=4{t.Fatal("journal",count,e)}
 t.Logf("GO8 scoring agreement survived actual process restart: old PID=%d new PID=%d sequence=4->5",pid,second.Process.Pid)
}
