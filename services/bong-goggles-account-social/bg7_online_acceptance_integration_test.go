//go:build account420_integration

package social

import (
 "bytes"
 "context"
 "crypto/hmac"
 "crypto/sha256"
 "encoding/json"
 "io"
 "net"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "time"
)

// Both seats use real authenticated HTTP requests over TCP. A separate
// reconnectable TCP listener provides an actual transport interruption;
// the backend and PostgreSQL remain running throughout.
func TestBackgammonAuthenticatedOnlineCompletionAndNetworkRecovery(t *testing.T){
 store,h,host,peer:=bc06Fixture(t,"198.51.100.221")
 adapter,e:=NewBackgammonRulesAdapter();if e!=nil{t.Fatal(e)}
 h.Sessions.Rules=func(game string)ClassicRule{if game=="backgammon"{return adapter};return nil}
 room:=bc05Create(t,h,host,"backgammon","public",2)
 status,room:=bc05Change(t,h,peer,room.ID,room.Revision,1,"join",nil)
 if status!=200||room.Status!="ready"{t.Fatal("join",status)}
 match:=bc06Start(t,h,host,room.ID)
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Minute);defer cancel()
 backend:=httptest.NewServer(h);defer backend.Close()
 // A client-facing TCP relay is independent of the authoritative backend.
 // Closing the listener and all active connections makes that path fail
 // at the socket level, not via an injected HTTP error.
 var relay *net.TCPListener
 var done chan struct{}
 var addr string
 start:=func(){
  bind:=addr;if bind==""{bind="127.0.0.1:0"}
  a,e:=net.ResolveTCPAddr("tcp",bind);if e!=nil{t.Fatal(e)}
  listener,e:=net.ListenTCP("tcp",a);if e!=nil{t.Fatal(e)}
  relay=listener;addr=listener.Addr().String()
  done=make(chan struct{});finished:=done
  go func(){defer close(finished)
   for {
    downstream,e:=listener.Accept();if e!=nil{return}
    upstream,e:=net.DialTimeout("tcp",strings.TrimPrefix(backend.URL,"http://"),time.Second)
    if e!=nil{downstream.Close();continue}
    go func(){defer downstream.Close();defer upstream.Close()
     copied:=make(chan struct{});go func(){_,_=io.Copy(upstream,downstream);upstream.Close();close(copied)}()
     _,_=io.Copy(downstream,upstream);downstream.Close();<-copied
    }()
   }
  }()
 }
 stop:=func(){if relay!=nil{_ = relay.Close();<-done;relay=nil}}
 start();defer stop()
 transport:=&http.Transport{DisableKeepAlives:true};defer transport.CloseIdleConnections()
 client:=&http.Client{Transport:transport,Timeout:5*time.Second}
 endpoint:="/v1/classic-sessions/"+match.ID
 call:=func(method,path,data string,cookie *http.Cookie)(int,[]byte,error){
  req,e:=http.NewRequestWithContext(ctx,method,"http://"+addr+path,strings.NewReader(data));if e!=nil{return 0,nil,e}
  req.Host="bonggoggles.420integrated.org";req.Header.Set("X-Forwarded-Proto","https")
  if method!="GET"{req.Header.Set("Origin","https://bonggoggles.420integrated.org");req.Header.Set("Content-Type","application/json")}
  req.AddCookie(cookie);resp,e:=client.Do(req);if e!=nil{return 0,nil,e};defer resp.Body.Close()
  raw,e:=io.ReadAll(resp.Body);return resp.StatusCode,raw,e
 }
 read:=func(cookie *http.Cookie)ClassicSessionView{
  status,raw,e:=call("GET",endpoint,"",cookie);if e!=nil||status!=200{t.Fatalf("read: %d %s %v",status,raw,e)}
  var v struct{Session ClassicSessionView};if e=json.Unmarshal(raw,&v);e!=nil{t.Fatal(e)}
  if v.Session.ID!=match.ID{t.Fatal("wrong match")};return v.Session
 }
 cookies:=[]*http.Cookie{host,peer};counts:=[2]int{};interrupted:=false
 for i:=0;i<adapter.replayLimit();i++{
  if e=ctx.Err();e!=nil{t.Fatal(e)}
  if match.Status=="finished"{break}
  var raw json.RawMessage
  if e=store.DB.QueryRowContext(ctx,"SELECT engine_state FROM bg_account_social.classic_sessions WHERE id=$1",match.ID).Scan(&raw);e!=nil{t.Fatal(e)}
  f,e:=adapter.decode(raw);if e!=nil{t.Fatal(e)}
  if f.Terminal||match.TurnSeat==nil||*match.TurnSeat!=f.Turn{t.Fatal("turn mismatch")}
  legal,e:=adapter.LegalActions(raw,f.Turn);if e!=nil{t.Fatal(e)}
  if len(legal)==0{t.Fatal("no legal move")};move:=legal[0];for _,candidate:=range legal{var a backgammonDiceAction;if json.Unmarshal(candidate,&a)==nil&&a.Type!="double"&&a.Type!="drop"{move=candidate;break}}
  seq:=match.Sequence;seat:=f.Turn
  data:=body(map[string]any{"action":"move","requestId":bc06ActionID(t),"expectedSequence":seq+1,"move":move})
  status,response,e:=call("POST",endpoint+"/action",data,cookies[seat])
  // Exercise the real rate limit, then advance only the isolated fixture's
  // authenticated principal window instead of waiting a minute per 60 moves.
  // Production admission and request-ID idempotency remain unchanged.
  if e==nil&&status==429{
   principal:=[]string{memberA,memberB}[seat]
   mac:=hmac.New(sha256.New,h.SignOn.key[:]);_,_=mac.Write([]byte(principal))
   result,err:=store.DB.ExecContext(ctx,"UPDATE bg_account_social.rate_buckets SET started_at=clock_timestamp()-interval '61 seconds' WHERE principal_digest=$1 AND action='social-write'",mac.Sum(nil))
   if err!=nil{t.Fatal(err)};n,err:=result.RowsAffected();if err!=nil||n!=1{t.Fatal("fixture rate window",n,err)}
   status,response,e=call("POST",endpoint+"/action",data,cookies[seat])
  }
  if e!=nil||status!=200{t.Fatalf("move %d %s %v",status,response,e)}
  counts[seat]++
  match=read(host);other:=read(peer)
  if match.Sequence!=seq+1||other.Sequence!=match.Sequence||!bytes.Equal(match.PrivateView,other.PrivateView){t.Fatal("authoritative state diverged")}
  if !interrupted&&match.Status=="active"{
   checkpoint:=match
   stop()
   if _,_,e=call("GET",endpoint,"",host);e==nil{t.Fatal("network path still reachable")}
   if _,_,e=call("POST",endpoint+"/action",data,cookies[seat]);e==nil{t.Fatal("move reached disconnected path")}
   start()
   for _,cookie:=range cookies{
    recovered:=read(cookie)
    if recovered.Sequence!=checkpoint.Sequence||recovered.Status!="active"||!bytes.Equal(recovered.PrivateView,checkpoint.PrivateView){t.Fatal("reconnect lost state")}
   }
   status,response,e=call("POST",endpoint+"/action",data,cookies[seat])
   if e!=nil||status!=200{t.Fatalf("idempotent reconnect retry %d %s %v",status,response,e)}
   if got:=read(host);got.Sequence!=checkpoint.Sequence{t.Fatal("duplicate reconnect move")}
   interrupted=true
   t.Logf("actual TCP interruption and recovery at sequence %d; both original authenticated cookies preserved",checkpoint.Sequence)
  }
 }
 if !interrupted||match.Status!="finished"||counts[0]<2||counts[1]<2{t.Fatal("incomplete online game",match.Status,counts)}
 var projection struct{Phase string;Turn int};if e=json.Unmarshal(match.PrivateView,&projection);e!=nil||projection.Phase!="finished"{t.Fatal("terminal projection",e)}
 if e=h.Sessions.VerifyRules(ctx,match.ID);e!=nil{t.Fatal("replay",e)}
 var moves int
 if e=store.DB.QueryRowContext(ctx,"SELECT count(*) FROM bg_account_social.classic_rule_moves WHERE session_id=$1",match.ID).Scan(&moves);e!=nil||moves!=counts[0]+counts[1]{t.Fatal("journal",moves,e)}
 t.Logf("natural authenticated online completion: host=%d peer=%d journal=%d sequence=%d winner=%v",counts[0],counts[1],moves,match.Sequence,match.WinnerSeat)
}
