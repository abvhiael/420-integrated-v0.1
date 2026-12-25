//go:build account420_integration && fh05_multiplayer

package social

import (
 "bytes"
 "context"
 "encoding/json"
 "net/http"
 "testing"
 "os"
 "time"
 fh "github.com/420integrated/420-integrated/packages/fivehundred"
)
const fhFourth="40000000-4444-4444-8444-444444444444"
const fhOutsider="50000000-5555-4555-8555-555555555555"
func fh05Service(t *testing.T,store *Store,h *Handler)*RulesAdapter{
 t.Helper();a,e:=NewFiveHundredRulesAdapter();if e!=nil{t.Fatal(e)}
 s,e:=NewClassicSessions(store,h.Rooms,func(game string)ClassicRule{if game==FiveHundredGameID{return a};return nil});if e!=nil{t.Fatal(e)}
 if e=s.EnableBots(map[string]ClassicBotPolicies{FiveHundredGameID:NewFiveHundredBotPolicies()});e!=nil{t.Fatal(e)};h.Sessions=s;return a
}
func fh05Get(t *testing.T,h *Handler,c *http.Cookie,id string)ClassicSessionView{
 t.Helper();w:=request(h,"GET","/v1/classic-sessions/"+id,"",c);if w.Code!=200{t.Fatalf("resume %d %s",w.Code,w.Body.String())};var p struct{Session ClassicSessionView};if e:=json.Unmarshal(w.Body.Bytes(),&p);e!=nil{t.Fatal(e)};return p.Session
}
func fh05Choose(t *testing.T,v ClassicSessionView)json.RawMessage{
 t.Helper();move,e:=(fhBot{"hard"}).ChooseMove(v.PrivateView,"hard",[]json.RawMessage{json.RawMessage("{}")},NewRuleBudget(100000));if e!=nil{t.Fatal(e)};return move
}
func fh05Public(t *testing.T,store *Store,h *Handler,cookies []*http.Cookie,mask int,private bool,subjects []string,outsider *http.Cookie)ClassicRoomView{
 t.Helper();vis:="public";if private{vis="private"};bc15AdvanceRateWindow(t,store);r:=bc05Create(t,h,cookies[0],FiveHundredGameID,vis,4)
 if private{w:=request(h,"GET","/v1/classic-rooms/"+r.ID,"",outsider);if w.Code!=404{t.Fatal("private discovery",w.Code)};if code,_:=bc05Change(t,h,outsider,r.ID,r.Revision+1,1,"join",nil);code!=404{t.Fatal("private mutation oracle",code)}}
 for i:=1;i<4;i++{var code int
  if mask&(1<<i)!=0{
   if private{for _,p:=range [][2]string{{subjects[0],subjects[i]},{subjects[i],subjects[0]}}{if e:=store.Relationship(context.Background(),p[0],p[1],"follow",true);e!=nil{t.Fatal(e)}};code,r=bc05Change(t,h,cookies[0],r.ID,r.Revision,i,"invite",map[string]any{"target":subjects[i]});if code!=200{t.Fatal("invite",i,code)};code,r=bc05Change(t,h,cookies[i],r.ID,r.Revision,i,"accept",nil)}else{code,r=bc05Change(t,h,cookies[i],r.ID,r.Revision,i,"join",nil)}
  }else{code,r=bc05Change(t,h,cookies[0],r.ID,r.Revision,i,"bot",map[string]any{"difficulty":[]string{"easy","medium","hard"}[i-1]})}
  if code!=200{t.Fatal("seat admission",i,code)}
 }
 if r.Status!="ready"{t.Fatal("not ready")};return r
}
func TestFH05AuthenticatedPostgresCompositionMatrix(t *testing.T){
 if os.Getenv("ACCOUNT420_TEST_DSN")==""{t.Fatal("PostgreSQL required")}
 store,h,host,peer,broker:=bg81IsolatedFixture(t,"198.51.100.201");third:=bc05Login(t,h,broker,extraThird,"198.51.100.202");fourth:=bc05Login(t,h,broker,fhFourth,"198.51.100.203");outsider:=bc05Login(t,h,broker,fhOutsider,"198.51.100.204")
 cookies:=[]*http.Cookie{host,peer,third,fourth};subjects:=[]string{memberA,memberB,extraThird,fhFourth};a:=fh05Service(t,store,h);ctx:=context.Background()
 if w:=request(h,"POST","/v1/classic-rooms",body(map[string]any{"gameId":"500","visibility":"public","seatCount":3}),host);w.Code!=400{t.Fatal("three seats accepted",w.Code)}
 for _,mask:=range []int{1,3,5,9,7,11,13,15}{
  r:=fh05Public(t,store,h,cookies,mask,mask%4==3,subjects,outsider)
  var seed [32]byte;seed[0]=byte(30+mask)
  match,e:=h.Sessions.startWithSeedSource(ctx,memberA,r.ID,"",func()([32]byte,error){return seed,nil});if e!=nil{t.Fatal("start",mask,e)}
  if w:=request(h,"GET","/v1/classic-sessions/"+match.ID,"",outsider);w.Code!=404{t.Fatal("outsider",w.Code)}
  if w:=request(h,"GET","/v1/classic-sessions/"+match.ID,"");w.Code!=401{t.Fatal("guest",w.Code)}
  check:=func(s ClassicSessionView){
   var raw json.RawMessage;if e:=store.DB.QueryRow("SELECT engine_state FROM bg_account_social.classic_sessions WHERE id=$1",s.ID).Scan(&raw);e!=nil{t.Fatal(e)}
   f,e:=a.decode(raw);if e!=nil{t.Fatal(e)};m,e:=fhRestore(f);if e!=nil{t.Fatal(e)};state:=m.Snapshot()
   for i:=0;i<4;i++{if mask&(1<<i)==0{continue};v:=fh05Get(t,h,cookies[i],s.ID);var projection map[string]json.RawMessage;if json.Unmarshal(v.PrivateView,&projection)!=nil{t.Fatal("projection")};for _,k:=range []string{"seed","hands","kitty","discards"}{if _,ok:=projection[k];ok{t.Fatal("private leak",k)}}
    expected,_:=json.Marshal(state.Hands[i]);if v.ViewerSeat!=i||v.Sequence!=s.Sequence||v.Status!=s.Status||!bytes.Equal(projection["hand"],expected){t.Fatal("seat synchronization",mask,i,v.Sequence,s.Sequence)}}
  }
  check(match);human,computer:=0,0;duplicate:=false;hold:=false;botPace:=false
  for step:=0;step<2500&&match.Status=="active";step++{
   if step%20==0{bc15AdvanceRateWindow(t,store)}
   if step==12{a=fh05Service(t,store,h);check(match)}
   seat:=*match.TurnSeat
   var raw json.RawMessage;if e=store.DB.QueryRow("SELECT engine_state FROM bg_account_social.classic_sessions WHERE id=$1",match.ID).Scan(&raw);e!=nil{t.Fatal(e)}
   frame,e:=a.decode(raw);if e!=nil{t.Fatal(e)};m,e:=fhRestore(frame);if e!=nil{t.Fatal(e)}
   if mask&(1<<seat)!=0{
    current:=fh05Get(t,h,cookies[seat],match.ID);move:=fh05Choose(t,current)
    if !hold&&fhCompletedTrickHold(frame){if _,e=store.DB.Exec("UPDATE bg_account_social.classic_sessions SET updated_at=clock_timestamp() WHERE id=$1",match.ID);e!=nil{t.Fatal(e)};cmd:=bc06Act(t,h,cookies[seat],match.ID,"move",match.Sequence+1,move,bc06ActionID(t));if cmd.Code!=409{t.Fatal("early completed trick advance",cmd.Code)};hold=true}
    if _,e=store.DB.Exec("UPDATE bg_account_social.classic_sessions SET updated_at=clock_timestamp()-interval '2 seconds' WHERE id=$1",match.ID);e!=nil{t.Fatal(e)}
    id:=bc06ActionID(t);seq:=match.Sequence+1
    w:=bc06Act(t,h,cookies[seat],match.ID,"move",seq,move,id);if w.Code!=200{t.Fatalf("human mask=%d step=%d phase=%s code=%d %s",mask,step,frame.Phase,w.Code,w.Body.String())}
    var payload struct{Session ClassicSessionView};if json.Unmarshal(w.Body.Bytes(),&payload)!=nil{t.Fatal("response")};match=payload.Session;human++
    if !duplicate{retry:=bc06Act(t,h,cookies[seat],match.ID,"move",seq,move,id);if retry.Code!=200{t.Fatal("duplicate retry",retry.Code)};var ack struct{Session ClassicSessionView};_ =json.Unmarshal(retry.Body.Bytes(),&ack);if ack.Session.Sequence!=seq{t.Fatal("duplicate mutation")};duplicate=true}
   }else{
    if !botPace{if _,e=store.DB.Exec("UPDATE bg_account_social.classic_sessions SET updated_at=clock_timestamp() WHERE id=$1",match.ID);e!=nil{t.Fatal(e)};moved,err:=h.Sessions.RunBotTurn(ctx,match.ID);if err!=nil||moved{t.Fatal("early bot",moved,err)};botPace=true}
    if _,e=store.DB.Exec("UPDATE bg_account_social.classic_sessions SET updated_at=clock_timestamp()-interval '2 seconds' WHERE id=$1",match.ID);e!=nil{t.Fatal(e)}
    moved,err:=h.Sessions.RunBotTurn(ctx,match.ID);if err!=nil||!moved{t.Fatalf("bot mask=%d step=%d phase=%s %v",mask,step,frame.Phase,err)};computer++;match=fh05Get(t,h,host,match.ID)
   }
   if match.Sequence!=int64(step+2){t.Fatal("sequence",match.Sequence,step)}
   if m.Snapshot().Version!=step{t.Fatal("prior engine version")}
   if step%25==0||match.Status!="active"{check(match)}
  }
  if match.Status!="finished"||human==0||mask!=15&&computer==0{t.Fatal("incomplete composition",mask,match.Status,human,computer)}
  if e=h.Sessions.VerifyRules(ctx,match.ID);e!=nil{t.Fatal("cold journal replay",e)}
  var v struct{Scores [2]int;Winner int};if json.Unmarshal(match.PrivateView,&v)!=nil||v.Winner<0||v.Scores[v.Winner]<1000{t.Fatal("terminal score")}
  t.Logf("FH05 MATRIX PASS mask=%d visibility=%s human=%d computer=%d sequence=%d scores=%v",mask,r.Visibility,human,computer,match.Sequence,v.Scores)
 }
 // Timeout uses the existing immutable event model. Only the disposable test
 // database's deadline and matching latest metadata are advanced.
 r:=fh05Public(t,store,h,cookies,1,true,subjects,outsider);match:=bc06Start(t,h,host,r.ID)
 if _,e:=store.DB.Exec(`WITH expired AS (UPDATE bg_account_social.classic_sessions SET turn_deadline=clock_timestamp()-interval '5 seconds' WHERE id=$1 RETURNING id,sequence,turn_deadline) UPDATE bg_account_social.classic_session_events ev SET public_state=jsonb_set(ev.public_state,'{deadline}',to_jsonb(expired.turn_deadline)) FROM expired WHERE ev.session_id=expired.id AND ev.sequence=expired.sequence`,match.ID);e!=nil{t.Fatal(e)}
 if e:=h.Sessions.Expire(ctx,match.ID);e!=nil{t.Fatal(e)};ended:=fh05Get(t,h,host,match.ID);if ended.Status!="timed_out"||ended.Sequence!=2||ended.TurnSeat!=nil{t.Fatal("timeout",ended)};if e:=h.Sessions.Expire(ctx,match.ID);e!=nil{t.Fatal(e)};if fh05Get(t,h,host,match.ID).Sequence!=2{t.Fatal("duplicate timeout")};t.Log("FH05 TIMEOUT PASS")
}
var _ = time.Second
var _ = fh.Ruleset
