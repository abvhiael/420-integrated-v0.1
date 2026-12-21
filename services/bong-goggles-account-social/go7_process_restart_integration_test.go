//go:build account420_integration

package social

import (
 "bytes"
 "context"
 "database/sql"
 "encoding/hex"
 "encoding/json"
 "io"
 "net"
 "net/http"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
 "time"
)

// Real HTTP handler and PostgreSQL session store in a separate OS process.
// The upstream identity broker is a stable test fixture across restarts.
func TestGO7BackendChild(t *testing.T) {
 addr:=os.Getenv("GO7_CHILD_ADDR");if addr==""{return}
 db,e:=sql.Open("postgres",os.Getenv("ACCOUNT420_TEST_DSN"));if e!=nil{t.Fatal(e)};defer db.Close()
 if e=db.PingContext(context.Background());e!=nil{t.Fatal(e)}
 store,e:=NewStore(db);if e!=nil{t.Fatal(e)}
 key,e:=hex.DecodeString(os.Getenv("GO7_CHILD_KEY"));if e!=nil{t.Fatal(e)}
 tokens:=map[string]string{};if e=json.Unmarshal([]byte(os.Getenv("GO7_CHILD_TOKENS")),&tokens);e!=nil{t.Fatal(e)}
 broker:=&fakeBroker{codes:map[string]string{},tokens:tokens}
 sso,e:=NewSignOn(store,broker,key);if e!=nil{t.Fatal(e)}
 h,e:=NewHandler(store,sso,"https://bonggoggles.420integrated.org");if e!=nil{t.Fatal(e)}
 messages,e:=NewMessageService(store,bytes.Repeat([]byte{41},32));if e!=nil{t.Fatal(e)}
 games,e:=NewAccountGames(store);if e!=nil{t.Fatal(e)}
 if e=h.EnableAccountExtras(messages,games);e!=nil{t.Fatal(e)}
 rooms,e:=NewClassicRooms(store);if e!=nil{t.Fatal(e)}
 if e=h.EnableClassicRooms(rooms);e!=nil{t.Fatal(e)}
 adapter,e:=NewGoRulesAdapter();if e!=nil{t.Fatal(e)}
 sessions,e:=NewClassicSessions(store,rooms,func(game string)ClassicRule{if game=="go"{return adapter};return nil});if e!=nil{t.Fatal(e)}
 if e=h.EnableClassicSessions(sessions);e!=nil{t.Fatal(e)}
 if e=h.EnableClassicCommunications();e!=nil{t.Fatal(e)}
 listener,e:=net.Listen("tcp",addr);if e!=nil{t.Fatal(e)}
 if e=os.WriteFile(os.Getenv("GO7_CHILD_READY"),[]byte(listener.Addr().String()),0600);e!=nil{t.Fatal(e)}
 if e=http.Serve(listener,h);e!=nil{t.Fatal(e)}
}

func TestGO7SocialProcessRestart(t *testing.T) {
 if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("GO7 requires isolated PostgreSQL")}
 store,h,host,peer,broker:=bg81IsolatedFixture(t,"198.51.100.213")
 adapter,e:=NewGoRulesAdapter();if e!=nil{t.Fatal(e)}
 h.Sessions.Rules=func(game string)ClassicRule{if game=="go"{return adapter};return nil}
 oldRoom:=bc05Create(t,h,host,"go","public",2);code,oldRoom:=bc05Change(t,h,peer,oldRoom.ID,oldRoom.Revision,1,"join",nil);if code!=200{t.Fatal(code)}
 oldMatch:=bc06Start(t,h,host,oldRoom.ID);if w:=bc06Act(t,h,host,oldMatch.ID,"move",2,map[string]any{"type":"resign"},bc06ActionID(t));w.Code!=200{t.Fatal(w.Code,w.Body.String())}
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
 choose:=func() (int,json.RawMessage){var raw json.RawMessage;if e:=store.DB.QueryRow("SELECT engine_state FROM bg_account_social.classic_sessions WHERE id=$1",match.ID).Scan(&raw);e!=nil{t.Fatal(e)};f,e:=adapter.decode(raw);if e!=nil{t.Fatal(e)};legal,e:=adapter.LegalActions(raw,f.Turn);if e!=nil||len(legal)==0{t.Fatal("legal",e)};for _,m:=range legal{var a goSubmitted;if json.Unmarshal(m,&a)==nil&&a.Type=="place"{return f.Turn,m}};t.Fatal("no legal placement");return 0,nil}
 move:=func(base string,cookie *http.Cookie,seq int64,action json.RawMessage,id string){
  status,raw,e:=call(base,"POST",endpoint+"/action",body(map[string]any{"action":"move","requestId":id,"expectedSequence":seq,"move":action}),cookie)
  if e!=nil||status!=200{t.Fatalf("move %d %s %v",status,raw,e)}
 }
 first,base:=start("before")
 cookies:=[]*http.Cookie{host,peer};seat,action:=choose();id:=bc06ActionID(t);move(base,cookies[seat],2,action,id)
 chatPath:="/v1/classic-rooms/"+room.ID+"/chat";chatBody:=body(map[string]any{"requestId":bc06ActionID(t),"body":"GO7 durable message"})
 if code,raw,e:=call(base,"POST",chatPath,chatBody,host);e!=nil||code!=200{t.Fatal("chat",code,string(raw),e)}
 before:=read(base,host);if before.Sequence!=2||before.Status!="active"{t.Fatal("not active",before)}
 pid:=first.Process.Pid
 if e=first.Process.Kill();e!=nil{t.Fatal(e)}
 if e=first.Wait();e==nil{t.Fatal("expected killed process exit")}
 if _,_,e=call(base,"GET",endpoint,"",host);e==nil{t.Fatal("old listener still reachable")}
 second,next:=start("after");if second.Process.Pid==pid{t.Fatal("same process")}
 for _,cookie:=range []*http.Cookie{host,peer}{
  recovered:=read(next,cookie)
  if recovered.ID!=before.ID||recovered.Sequence!=before.Sequence||recovered.Status!="active"||recovered.Deadline==nil||before.Deadline==nil||!recovered.Deadline.Equal(*before.Deadline)|| (cookie==host&&!bytes.Equal(recovered.PrivateView,before.PrivateView)){t.Fatal("recovery diverged",recovered)}
 }
 for _,cookie:=range []*http.Cookie{host,peer}{status,raw,e:=call(next,"GET","/v1/classic-sessions/history-go","",cookie);if e!=nil||status!=200{t.Fatal("history restart",status,string(raw),e)};var h struct{History ClassicHistory};if e=json.Unmarshal(raw,&h);e!=nil||len(h.History.Matches)!=2||h.History.Stats.Completed!=1||go7Match(t,h.History,oldMatch.ID).GoReason!="resign"||go7Match(t,h.History,match.ID).Sequence!=2{t.Fatal("history recovery",h,e)}}
 if status,raw,e:=call(next,"POST",chatPath,chatBody,host);e!=nil||status!=200||strings.Count(string(raw),"GO7 durable message")!=1{t.Fatal("chat retry",status,string(raw),e)}
 if status,raw,e:=call(next,"GET",chatPath+"?after=0","",peer);e!=nil||status!=200||strings.Count(string(raw),"GO7 durable message")!=1{t.Fatal("chat history",status,string(raw),e)}
 if status,_,e:=call(next,"GET",endpoint,"",nil);e!=nil||status!=401{t.Fatal("guest access",status,e)}
 move(next,cookies[seat],2,action,id)
 if got:=read(next,host);got.Sequence!=2{t.Fatal("duplicate journal advance")}
 nextSeat,nextAction:=choose();move(next,cookies[nextSeat],3,nextAction,bc06ActionID(t))
 after:=read(next,host);if after.Sequence!=3||after.Status!="active"||bytes.Equal(after.PrivateView,before.PrivateView){t.Fatal("next move not committed",after)}
 if e=h.Sessions.VerifyRules(context.Background(),match.ID);e!=nil{t.Fatal("replay",e)}
 var count int
 if e=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.classic_rule_moves WHERE session_id=$1",match.ID).Scan(&count);e!=nil||count!=2{t.Fatal("journal",count,e)}
 t.Logf("GO7 authenticated process restart verified with persisted history and deduplicated chat: old PID=%d new PID=%d sequence=2->3 journal=2",pid,second.Process.Pid)
}
