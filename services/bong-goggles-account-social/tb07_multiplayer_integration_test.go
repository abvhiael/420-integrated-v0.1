//go:build account420_integration && tb07_multiplayer

package social

import (
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "sync"
 "net/http"
 "testing"
 "os"
 "time"
 tb "github.com/420integrated/420-integrated/packages/tarabish"
)
const tb07Fourth="40000000-4444-4444-8444-444444444444"
const tb07Outsider="50000000-5555-4555-8555-555555555555"
func tb07Service(t *testing.T,store *Store,h *Handler)*RulesAdapter{
 t.Helper();a,e:=NewTarabishRulesAdapter();if e!=nil{t.Fatal(e)}
 s,e:=NewClassicSessions(store,h.Rooms,func(game string)ClassicRule{if game==TarabishGameID{return a};return nil});if e!=nil{t.Fatal(e)}
 if e=s.EnableBots(map[string]ClassicBotPolicies{TarabishGameID:NewTarabishBotPolicies()});e!=nil{t.Fatal(e)};h.Sessions=s;return a
}
func tb07Get(t *testing.T,h *Handler,c *http.Cookie,id string)ClassicSessionView{
 t.Helper();w:=request(h,"GET","/v1/classic-sessions/"+id,"",c);if w.Code!=200{t.Fatalf("resume %d %s",w.Code,w.Body.String())};var p struct{Session ClassicSessionView};if e:=json.Unmarshal(w.Body.Bytes(),&p);e!=nil{t.Fatal(e)};return p.Session
}
func tb07Public(t *testing.T,store *Store,h *Handler,cookies []*http.Cookie,mask int,private bool,subjects []string,outsider *http.Cookie)ClassicRoomView{
 t.Helper();vis:="public";if private{vis="private"};bc15AdvanceRateWindow(t,store);r:=bc05Create(t,h,cookies[0],TarabishGameID,vis,4)
 if private{w:=request(h,"GET","/v1/classic-rooms/"+r.ID,"",outsider);if w.Code!=404{t.Fatal("private discovery",w.Code)};if code,_:=bc05Change(t,h,outsider,r.ID,r.Revision+1,1,"join",nil);code!=404{t.Fatal("private mutation oracle",code)}}
 for i:=1;i<4;i++{var code int
  if mask&(1<<i)!=0{
   if private{for _,p:=range [][2]string{{subjects[0],subjects[i]},{subjects[i],subjects[0]}}{if e:=store.Relationship(context.Background(),p[0],p[1],"follow",true);e!=nil{t.Fatal(e)}};code,r=bc05Change(t,h,cookies[0],r.ID,r.Revision,i,"invite",map[string]any{"target":subjects[i]});if code!=200{t.Fatal("invite",i,code)};code,r=bc05Change(t,h,cookies[i],r.ID,r.Revision,i,"accept",nil)}else{code,r=bc05Change(t,h,cookies[i],r.ID,r.Revision,i,"join",nil)}
  }else{code,r=bc05Change(t,h,cookies[0],r.ID,r.Revision,i,"bot",map[string]any{"difficulty":[]string{"easy","medium","hard"}[i-1]})}
  if code!=200{t.Fatal("seat admission",i,code)}
 }
 if r.Status!="ready"{t.Fatal("not ready")};return r
}
func TestTB07AuthenticatedPostgresCompositionMatrix(t *testing.T){
 if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("PostgreSQL required")}
 store,h,host,peer,broker:=bg81IsolatedFixture(t,"198.51.100.201");third:=bc05Login(t,h,broker,extraThird,"198.51.100.202");fourth:=bc05Login(t,h,broker,tb07Fourth,"198.51.100.203");outsider:=bc05Login(t,h,broker,tb07Outsider,"198.51.100.204")
 cookies:=[]*http.Cookie{host,peer,third,fourth};subjects:=[]string{memberA,memberB,extraThird,tb07Fourth};a:=tb07Service(t,store,h);ctx:=context.Background()
 if w:=request(h,"POST","/v1/classic-rooms",body(map[string]any{"gameId":"tarabish","visibility":"public","seatCount":3}),host);w.Code!=400{t.Fatal("three seats accepted",w.Code)}
 for _,mask:=range []int{1,3,5,7,15}{
  r:=tb07Public(t,store,h,cookies,mask,mask%4==3,subjects,outsider)
  var seed [32]byte;seed[0]=byte(30+mask)
  match,e:=h.Sessions.startWithSeedSource(ctx,memberA,r.ID,"",func()([32]byte,error){return seed,nil});if e!=nil{t.Fatal("start",mask,e)}
  if w:=request(h,"GET","/v1/classic-sessions/"+match.ID,"",outsider);w.Code!=404{t.Fatal("outsider",w.Code)}
  if w:=request(h,"GET","/v1/classic-sessions/"+match.ID,"");w.Code!=401{t.Fatal("guest",w.Code)}
  check:=func(s ClassicSessionView){
   var raw json.RawMessage;if e:=store.DB.QueryRow("SELECT engine_state FROM bg_account_social.classic_sessions WHERE id=$1",s.ID).Scan(&raw);e!=nil{t.Fatal(e)}
   f,e:=a.decode(raw);if e!=nil{t.Fatal(e)};state,e:=tbRestore(f);if e!=nil{t.Fatal(e)}
   for i:=0;i<4;i++{if mask&(1<<i)==0{continue};v:=tb07Get(t,h,cookies[i],s.ID);var projection map[string]json.RawMessage;if json.Unmarshal(v.PrivateView,&projection)!=nil{t.Fatal("projection")};for _,k:=range []string{"seed","hands","packets","claims","captured","history"}{if _,ok:=projection[k];ok{t.Fatal("private leak",k)}}
    expected,_:=json.Marshal(state.Hands[i]);if v.ViewerSeat!=i||v.Sequence!=s.Sequence||v.Status!=s.Status||!bytes.Equal(projection["ownCards"],expected){t.Fatal("seat synchronization",mask,i,v.Sequence,s.Sequence)}}
  }
  check(match);human,computer:=0,0;duplicate:=false;hold:=false;botPace:=false
  for step:=0;step<2500&&match.Status=="active";step++{
   if step%20==0{bc15AdvanceRateWindow(t,store)}
   if step==12{a=tb07Service(t,store,h);check(match)}
   seat:=*match.TurnSeat
   var raw json.RawMessage;if e=store.DB.QueryRow("SELECT engine_state FROM bg_account_social.classic_sessions WHERE id=$1",match.ID).Scan(&raw);e!=nil{t.Fatal(e)}
   frame,e:=a.decode(raw);if e!=nil{t.Fatal(e)};state,e:=tbRestore(frame);if e!=nil{t.Fatal(e)}
   if mask&(1<<seat)!=0{
    current:=tb07Get(t,h,cookies[seat],match.ID);if current.Sequence!=match.Sequence{t.Fatal("stale projection")};move,e:=a.ChooseMove(raw,seat,"hard",tarabishBot{"hard"});if e!=nil{t.Fatal(e)}
    if !hold&&frame.Phase=="trick_complete"{if _,e=store.DB.Exec("UPDATE bg_account_social.classic_sessions SET updated_at=clock_timestamp() WHERE id=$1",match.ID);e!=nil{t.Fatal(e)};cmd:=bc06Act(t,h,cookies[seat],match.ID,"move",match.Sequence+1,move,bc06ActionID(t));if cmd.Code!=409{t.Fatal("early completed trick advance",cmd.Code)};hold=true}
    if _,e=store.DB.Exec("UPDATE bg_account_social.classic_sessions SET updated_at=clock_timestamp()-interval '2 seconds' WHERE id=$1",match.ID);e!=nil{t.Fatal(e)}
    id:=bc06ActionID(t);seq:=match.Sequence+1
    w:=bc06Act(t,h,cookies[seat],match.ID,"move",seq,move,id);if w.Code!=200{t.Fatalf("human mask=%d step=%d phase=%s code=%d %s",mask,step,frame.Phase,w.Code,w.Body.String())}
    var payload struct{Session ClassicSessionView};if json.Unmarshal(w.Body.Bytes(),&payload)!=nil{t.Fatal("response")};match=payload.Session;human++
    if !duplicate{retry:=bc06Act(t,h,cookies[seat],match.ID,"move",seq,move,id);if retry.Code!=200{t.Fatal("duplicate retry",retry.Code)};var ack struct{Session ClassicSessionView};_ =json.Unmarshal(retry.Body.Bytes(),&ack);if ack.Session.Sequence!=seq{t.Fatal("duplicate mutation")};duplicate=true}
   }else{
    if !botPace{if _,e=store.DB.Exec("UPDATE bg_account_social.classic_sessions SET updated_at=clock_timestamp() WHERE id=$1",match.ID);e!=nil{t.Fatal(e)};moved,err:=h.Sessions.RunBotTurn(ctx,match.ID);if err!=nil||moved{t.Fatal("early bot",moved,err)};botPace=true}
    if _,e=store.DB.Exec("UPDATE bg_account_social.classic_sessions SET updated_at=clock_timestamp()-interval '2 seconds' WHERE id=$1",match.ID);e!=nil{t.Fatal(e)}
    moved,err:=h.Sessions.RunBotTurn(ctx,match.ID);if err!=nil||!moved{t.Fatalf("bot mask=%d step=%d phase=%s %v",mask,step,frame.Phase,err)};computer++;match=tb07Get(t,h,host,match.ID)
   }
   if match.Sequence!=int64(step+2){t.Fatal("sequence",match.Sequence,step)}
   if state.Version!=step{t.Fatal("prior engine version")}
   if step%25==0||match.Status!="active"||state.Phase=="trick_complete"&&state.TrickNumber==2||state.Phase=="hand_complete"{check(match)}
  }
  if match.Status!="finished"||human==0||mask!=15&&computer==0{t.Fatal("incomplete composition",mask,match.Status,human,computer)}
  if e=h.Sessions.VerifyRules(ctx,match.ID);e!=nil{t.Fatal("cold journal replay",e)}
  if mask==15{rr:=request(h,"POST","/v1/classic-sessions/"+match.ID+"/rematch",body(map[string]any{"requestId":bc06ActionID(t)}),host);if rr.Code!=201{t.Fatal("rematch",rr.Code,rr.Body.String())}}
  var v struct{Scores [2]int;WinnerTeam *int};if json.Unmarshal(match.PrivateView,&v)!=nil||v.WinnerTeam==nil||v.Scores[*v.WinnerTeam]<500{t.Fatal("terminal score")}
  t.Logf("TB07 MATRIX PASS mask=%d visibility=%s human=%d computer=%d sequence=%d scores=%v",mask,r.Visibility,human,computer,match.Sequence,v.Scores)
 }
 // Timeout uses the existing immutable event model. Only the disposable test
 // database's deadline and matching latest metadata are advanced.
 r:=tb07Public(t,store,h,cookies,1,true,subjects,outsider);if _,e:=store.DB.Exec("UPDATE bg_account_social.classic_rooms SET format='timed-120' WHERE id=$1",r.ID);e!=nil{t.Fatal(e)};match:=bc06Start(t,h,host,r.ID)
 if _,e:=store.DB.Exec(`WITH expired AS (UPDATE bg_account_social.classic_sessions SET turn_deadline=clock_timestamp()-interval '5 seconds' WHERE id=$1 RETURNING id,sequence,turn_deadline) UPDATE bg_account_social.classic_session_events ev SET public_state=jsonb_set(ev.public_state,'{deadline}',to_jsonb(expired.turn_deadline)) FROM expired WHERE ev.session_id=expired.id AND ev.sequence=expired.sequence`,match.ID);e!=nil{t.Fatal(e)}
 if e:=h.Sessions.Expire(ctx,match.ID);e!=nil{t.Fatal(e)};ended:=tb07Get(t,h,host,match.ID);if ended.Status!="timed_out"||ended.Sequence!=2||ended.TurnSeat!=nil{t.Fatal("timeout",ended)};if e:=h.Sessions.Expire(ctx,match.ID);e!=nil{t.Fatal(e)};if tb07Get(t,h,host,match.ID).Sequence!=2{t.Fatal("duplicate timeout")};t.Log("TB07 TIMEOUT PASS")
}
var _ = time.Second
var _ = tb.RulesVersion

func TestTB07ConcurrentAuthenticatedActions(t *testing.T){
 if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("PostgreSQL required")}
 store,h,host,peer,broker:=bg81IsolatedFixture(t,"198.51.100.211")
 third:=bc05Login(t,h,broker,extraThird,"198.51.100.212")
 fourth:=bc05Login(t,h,broker,tb07Fourth,"198.51.100.213")
 outsider:=bc05Login(t,h,broker,tb07Outsider,"198.51.100.214")
 cookies:=[]*http.Cookie{host,peer,third,fourth};subjects:=[]string{memberA,memberB,extraThird,tb07Fourth}
 a:=tb07Service(t,store,h);ctx:=context.Background()
 room:=tb07Public(t,store,h,cookies,15,false,subjects,outsider);m:=bc06Start(t,h,host,room.ID)
 var raw json.RawMessage;if e:=store.DB.QueryRow("SELECT engine_state FROM bg_account_social.classic_sessions WHERE id=$1",m.ID).Scan(&raw);e!=nil{t.Fatal(e)}
 seat:=*m.TurnSeat;legal,e:=a.LegalActions(raw,seat);if e!=nil||len(legal)<1{t.Fatal("legal",e)}
 // Invalid card and foreign actor must not consume a version.
 if _,e=h.Sessions.Act(ctx,subjects[seat],m.ID,ClassicSessionAction{Action:"move",ExpectedSequence:m.Sequence+1,RequestID:bc06ActionID(t),Move:json.RawMessage(`{"type":"play","card":"XX"}`)});e==nil{t.Fatal("invalid command accepted")}
 if _,e=h.Sessions.Act(ctx,subjects[(seat+1)%4],m.ID,ClassicSessionAction{Action:"move",ExpectedSequence:m.Sequence+1,RequestID:bc06ActionID(t),Move:legal[0]});e==nil{t.Fatal("wrong seat accepted")}
 requests:=[]ClassicSessionAction{{Action:"move",ExpectedSequence:m.Sequence+1,RequestID:bc06ActionID(t),Move:legal[0]},{Action:"move",ExpectedSequence:m.Sequence+1,RequestID:bc06ActionID(t),Move:legal[0]}}
 var wg sync.WaitGroup;start:=make(chan struct{});results:=make(chan error,2)
 for _,x:=range requests{wg.Add(1);go func(action ClassicSessionAction){defer wg.Done();<-start;_,e:=h.Sessions.Act(ctx,subjects[seat],m.ID,action);results<-e}(x)}
 close(start);wg.Wait();close(results)
 successes,conflicts:=0,0
 for e:=range results{if e==nil{successes++}else if errors.Is(e,ErrConflict){conflicts++}else{t.Fatal("unexpected race error",e)}}
 if successes!=1||conflicts!=1{t.Fatal("race",successes,conflicts)}
 end:=tb07Get(t,h,host,m.ID);if end.Sequence!=m.Sequence+1{t.Fatal("double mutation")}
 var count int;if e=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.classic_rule_moves WHERE session_id=$1",m.ID).Scan(&count);e!=nil||count!=1{t.Fatal("journal",count,e)}
 if e=h.Sessions.VerifyRules(ctx,m.ID);e!=nil{t.Fatal(e)}
 t.Log("TB07 CONCURRENT ACTION PASS")
}
