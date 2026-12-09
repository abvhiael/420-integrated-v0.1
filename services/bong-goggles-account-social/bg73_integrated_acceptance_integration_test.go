//go:build account420_integration

package social

import (
 "context"
 "crypto/hmac"
 "crypto/sha256"
 "encoding/json"
 "encoding/binary"
 "net/http"
 "strings"
 "sync"
 "testing"
)

func bg73Fixture(t *testing.T,ip string)(*Store,*Handler,*http.Cookie,*http.Cookie,*fakeBroker){
 t.Helper()
 store,h,a,b,broker:=bc06FixtureWithBroker(t,ip)
 adapter,e:=NewBackgammonRulesAdapter();if e!=nil{t.Fatal(e)}
 h.Sessions.Rules=func(game string)ClassicRule{if game==BackgammonGameID{return adapter};return nil}
 if e=h.Sessions.EnableBots(map[string]ClassicBotPolicies{BackgammonGameID:NewBackgammonBotPolicies()});e!=nil{t.Fatal(e)}
 if e=h.EnableClassicCommunications();e!=nil{t.Fatal(e)}
 return store,h,a,b,broker
}

func bg73Room(t *testing.T,h *Handler,a *http.Cookie,format,visibility string)ClassicRoomView{
 t.Helper()
 w:=request(h,"POST","/v1/classic-rooms",body(map[string]any{"gameId":"backgammon","format":format,"visibility":visibility,"seatCount":2}),a)
 if w.Code!=201{t.Fatal("create",w.Code,w.Body.String())}
 r:=bc05Read(t,w.Body.Bytes());if r.VariantID!=format{t.Fatal("format",r.VariantID,format)}
 return r
}
func bg73Read(t *testing.T,h *Handler,a *http.Cookie,id string)ClassicSessionView{
 t.Helper()
 w:=request(h,"GET","/v1/classic-sessions/"+id,"",a)
 if w.Code!=200{t.Fatal("read",w.Code,w.Body.String())}
 var v struct{Session ClassicSessionView;OnChain,Wager,Rewards bool}
 if e:=json.Unmarshal(w.Body.Bytes(),&v);e!=nil||v.Session.ID!=id||v.OnChain||v.Wager||v.Rewards{t.Fatal("session envelope",e)}
 return v.Session
}
func bg73Actions(t *testing.T,h *Handler,a *http.Cookie,s ClassicSessionView)[]json.RawMessage{
 t.Helper()
 w:=request(h,"GET","/v1/classic-sessions/"+s.ID+"/backgammon-actions","",a)
 if w.Code!=200{t.Fatal("actions",w.Code,w.Body.String())}
 var v struct{Actions []json.RawMessage;Sequence int64}
 if e:=json.Unmarshal(w.Body.Bytes(),&v);e!=nil||v.Sequence!=s.Sequence{t.Fatal("action revision",e,v.Sequence,s.Sequence)}
 return v.Actions
}
func bg73Move(t *testing.T,h *Handler,a *http.Cookie,s ClassicSessionView,move json.RawMessage)ClassicSessionView{
 t.Helper();id:=bc06ActionID(t)
 w:=bc06Act(t,h,a,s.ID,"move",s.Sequence+1,move,id)
 if w.Code!=200{t.Fatal("move",w.Code,w.Body.String())}
 var v struct{Session ClassicSessionView;Acknowledgement struct{RequestID string;Sequence int64}}
 if e:=json.Unmarshal(w.Body.Bytes(),&v);e!=nil||v.Acknowledgement.RequestID!=id||v.Acknowledgement.Sequence!=s.Sequence+1||v.Session.Sequence!=s.Sequence+1{t.Fatal("acknowledgement",e,v)}
 return v.Session
}
func bg73Choose(t *testing.T,actions []json.RawMessage,kind string)json.RawMessage{
 t.Helper()
 for _,raw:=range actions{var a backgammonDiceAction;if json.Unmarshal(raw,&a)==nil&&a.Type==kind{return raw}}
 t.Fatalf("missing legal %s",kind);return nil
}

// No engine-state mutation or synthetic dice: all cube and game transitions
// go through authenticated HTTP and the persisted real rules journal.
// Pick a reproducible genesis using only the real adapter and the same
// action policy as the HTTP acceptance run. No live snapshot is rewritten.
func bg73ScenarioSeed(t *testing.T) [32]byte {
 t.Helper()
 a,e:=NewBackgammonRulesAdapter();if e!=nil{t.Fatal(e)}
 for n:=uint64(0);n<128;n++{
  var seed [32]byte;binary.BigEndian.PutUint64(seed[:8],n)
  raw,e:=a.initialConfigured(seed,2,"match-3");if e!=nil{t.Fatal(e)}
  offered,taken,dropped,crawford,post:=false,false,false,false,false
  for i:=0;i<8192;i++{
   f,e:=a.decode(raw);if e!=nil{t.Fatal(e)}
   if f.Terminal{if offered&&taken&&dropped&&crawford&&post{return seed};break}
   v,e:=bgDiceDecode(f);if e!=nil{t.Fatal(e)}
   legal,e:=a.LegalActions(raw,f.Turn);if e!=nil||len(legal)==0{t.Fatal("seed fixture legal",e)}
   if v.Crawford{crawford=true}
   if crawford&&!v.Crawford{post=true}
   move:=legal[0]
   if f.Phase=="roll"&&!v.Crawford{
    move=bg73Choose(t,legal,"roll")
    for _,x:=range legal{var m backgammonDiceAction;_ = json.Unmarshal(x,&m);if m.Type=="double"&&(!offered||v.Game>1){move=x;offered=true;break}}
   }
   if f.Phase=="cube_response"{if !taken{move=bg73Choose(t,legal,"take");taken=true}else{move=bg73Choose(t,legal,"drop");dropped=true}}
   raw,_,_,_,e=a.Apply(raw,f.Turn,move);if e!=nil{t.Fatal(e)}
  }
 }
 t.Fatal("no reproducible complete cube/Crawford scenario");return [32]byte{}
}
func TestBG73PointMatchCubeAndCrawford(t *testing.T){
 _,h,a,b,_:=bg73Fixture(t,"198.51.100.225")
 r:=bg73Room(t,h,a,"match-3","public")
 code,r:=bc05Change(t,h,b,r.ID,r.Revision,1,"join",nil);if code!=200{t.Fatal("join",code)}
 seed:=bg73ScenarioSeed(t)
 s,e:=h.Sessions.startWithSeedSource(context.Background(),memberA,r.ID,"",func()([32]byte,error){return seed,nil});if e!=nil{t.Fatal(e)}
 s=bg73Read(t,h,a,s.ID)
 cookies:=[]*http.Cookie{a,b}
 offered,taken,dropped,crawford,post:=false,false,false,false,false
 cubeRecovered,betweenRecovered:=false,false
 // Drop a centered cube for one point, then take and redouble for two.
 // A natural Crawford game is played without doubling when a player is one away.
 for i:=0;i<8192&&s.Status=="active";i++{
  var v bgBotView;if e:=json.Unmarshal(s.PrivateView,&v);e!=nil{t.Fatal(e)}
  if v.Target!=3||s.TurnSeat==nil{t.Fatal("match target or turn")}
  actor:=cookies[*s.TurnSeat];legal:=bg73Actions(t,h,actor,s)
  if len(legal)==0{t.Fatal("empty turn")}
  if v.Phase=="cube_response"&&!cubeRecovered{bg74Recover(t,h,actor,s);cubeRecovered=true}
  if v.Phase=="next_game"&&!betweenRecovered{bg74Recover(t,h,actor,s);betweenRecovered=true}
  move:=legal[0]
  if v.Crawford{crawford=true;for _,x:=range legal{var m backgammonDiceAction;_ = json.Unmarshal(x,&m);if m.Type=="double"{t.Fatal("Crawford double")}}}
  if crawford&&!v.Crawford{post=true}
  if v.Phase=="roll"&&!v.Crawford{
   move=bg73Choose(t,legal,"roll")
   // In game one a double/take is exercised; the owner can later
   // redouble. Subsequent games use centered drops to exercise scoring.
   for _,x:=range legal{var m backgammonDiceAction;_ = json.Unmarshal(x,&m)
    if m.Type=="double"&&(!offered||v.Game>1){move=x;offered=true;break}
   }
  }
  if v.Phase=="cube_response"{if !taken{move=bg73Choose(t,legal,"take");taken=true}else{move=bg73Choose(t,legal,"drop");dropped=true}}
  s=bg73Move(t,h,actor,s,move)
  other:=bg73Read(t,h,cookies[1-*sViewerForTest(actor,a)],s.ID)
  if other.Sequence!=s.Sequence||string(other.PrivateView)!=string(s.PrivateView){t.Fatal("seat divergence")}
  // Bound the isolated fixture's distributed write windows, never
  // bypass production admission or change the rules journal.
  if i%25==24{bg73AdvanceWindow(t,h)}
 }
 if s.Status!="finished"||s.WinnerSeat==nil||!offered||!taken||!dropped||!crawford||!post||!cubeRecovered||!betweenRecovered{t.Fatal("point match incomplete",s.Status,offered,taken,dropped,crawford,post)}
 if e:=h.Sessions.VerifyRules(context.Background(),s.ID);e!=nil{t.Fatal(e)}
 t.Logf("point match completed; cube taken=%v dropped=%v Crawford=%v post-Crawford=%v",taken,dropped,crawford,post)
}
func sViewerForTest(actor,a *http.Cookie)*int{n:=1;if actor==a{n=0};return &n}
func bg73Digest(h *Handler,principal string)[]byte{m:=hmac.New(sha256.New,h.SignOn.key[:]);_,_=m.Write([]byte(principal));return m.Sum(nil)}
func bg73AdvanceWindow(t *testing.T,h *Handler){
 t.Helper()
 // Only the two fixture identities use this handler's HMAC key.
 for _,principal:=range []string{memberA,memberB}{
  mac:=bg73Digest(h,principal)
  if _,e:=h.Sessions.Store.DB.Exec("UPDATE bg_account_social.rate_buckets SET started_at=clock_timestamp()-interval '61 seconds' WHERE principal_digest=$1 AND action='social-write'",mac);e!=nil{t.Fatal(e)}
 }
}
func TestBG73AuthenticatedBots(t *testing.T){
 for _,level:=range []string{"easy","medium","hard"}{t.Run(level,func(t *testing.T){
  _,h,a,_,_:=bg73Fixture(t,"198.51.100.226")
  r:=bg73Room(t,h,a,"single","private")
  code,r:=bc05Change(t,h,a,r.ID,r.Revision,1,"bot",map[string]any{"difficulty":level});if code!=200{t.Fatal("bot seat",code)}
  s:=bc06Start(t,h,a,r.ID);human,bot:=0,0;botRecovered:=false
  for i:=0;i<8192&&s.Status=="active";i++{
   if s.TurnSeat==nil{t.Fatal("missing turn")}
   if *s.TurnSeat==1{
    if !botRecovered{bg74Recover(t,h,a,s);botRecovered=true}
    ok,e:=h.Sessions.RunBotTurn(context.Background(),s.ID);if e!=nil||!ok{t.Fatal("bot worker",e,ok)}
    next:=bg73Read(t,h,a,s.ID);if next.Sequence!=s.Sequence+1{t.Fatal("bot revision")};s=next;bot++
   }else{
    legal:=bg73Actions(t,h,a,s);if len(legal)==0{t.Fatal("human actions")}
    move:=legal[0];for _,x:=range legal{var m backgammonDiceAction;_ = json.Unmarshal(x,&m);if m.Type!="double"&&m.Type!="drop"{move=x;break}}
    s=bg73Move(t,h,a,s,move);human++
   }
   if i%25==24{bg73AdvanceWindow(t,h)}
  }
  if s.Status!="finished"||human<1||bot<1||!botRecovered{t.Fatal("incomplete bot game",level,s.Status,human,bot)}
  if e:=h.Sessions.VerifyRules(context.Background(),s.ID);e!=nil{t.Fatal(e)}
 })}
}
func TestBG73PrivateRoomAuthorizationConcurrentReplayResignationChat(t *testing.T){
 store,h,a,b,broker:=bg73Fixture(t,"198.51.100.227")
 third:=bc05Login(t,h,broker,extraThird,"198.51.100.228")
 ctx:=context.Background()
 for _,pair:=range [][2]string{{memberA,memberB},{memberB,memberA}}{if e:=store.Relationship(ctx,pair[0],pair[1],"follow",true);e!=nil{t.Fatal(e)};defer store.Relationship(ctx,pair[0],pair[1],"follow",false)}
 r:=bg73Room(t,h,a,"single","private")
 if w:=request(h,"GET","/v1/classic-rooms/"+r.ID,"",third);w.Code!=404{t.Fatal("private room exposure",w.Code)}
 code,r:=bc05Change(t,h,a,r.ID,r.Revision,1,"invite",map[string]any{"target":memberB});if code!=200{t.Fatal("invite",code)}
 code,r=bc05Change(t,h,b,r.ID,r.Revision,1,"accept",nil);if code!=200{t.Fatal("accept",code)}
 s:=bc06Start(t,h,a,r.ID)
 endpoint:="/v1/classic-sessions/"+s.ID
 for _,suffix:=range []string{"","/backgammon-actions","/backgammon-players","/events?after=0"}{if w:=request(h,"GET",endpoint+suffix,"",third);w.Code!=404{t.Fatal("outsider",suffix,w.Code)}}
 cookies:=[]*http.Cookie{a,b};actor:=cookies[*s.TurnSeat];opponent:=cookies[1-*s.TurnSeat];legal:=bg73Actions(t,h,actor,s);if len(legal)==0{t.Fatal("no actions")}
 if w:=bc06Act(t,h,opponent,s.ID,"move",s.Sequence+1,legal[0],bc06ActionID(t));w.Code!=403{t.Fatal("stolen turn",w.Code)}
 id:=bc06ActionID(t);var wg sync.WaitGroup;results:=make(chan int,4)
 for i:=0;i<4;i++{wg.Add(1);go func(){defer wg.Done();results<-request(h,"POST",endpoint+"/action",body(map[string]any{"requestId":id,"action":"move","expectedSequence":s.Sequence+1,"move":legal[0]}),actor).Code}()}
 wg.Wait();close(results);for status:=range results{if status!=200{t.Fatal("duplicate retry",status)}}
 next:=bg73Read(t,h,a,s.ID);if next.Sequence!=s.Sequence+1{t.Fatal("duplicate commit",next.Sequence)}
 chat:="/v1/classic-rooms/"+r.ID+"/chat";msg:=bc06ActionID(t)
 for i:=0;i<2;i++{if w:=request(h,"POST",chat,body(map[string]any{"requestId":msg,"body":"BG73 recovery"}),a);w.Code!=200{t.Fatal("chat",w.Code)}}
 if w:=request(h,"GET",chat+"?after=0","",b);w.Code!=200||strings.Count(w.Body.String(),msg)!=1{t.Fatal("chat recovery",w.Code,w.Body.String())}
 if w:=request(h,"GET",chat,"",third);w.Code!=404{t.Fatal("outsider chat",w.Code)}
 w:=bc06Act(t,h,b,s.ID,"resign",next.Sequence+1,nil,bc06ActionID(t));if w.Code!=200{t.Fatal("resign",w.Code,w.Body.String())}
 result:=bg73Read(t,h,a,s.ID);if result.Status!="resigned"||result.WinnerSeat==nil||*result.WinnerSeat!=0{t.Fatal("settlement",result)}
 if w:=bc06Act(t,h,a,s.ID,"move",result.Sequence+1,legal[0],bc06ActionID(t));w.Code!=409{t.Fatal("terminal move",w.Code)}
}

 // Verify a fresh session service reconstructs the authoritative phase and
 // legal commands using the persisted journal, not the old in-memory cache.
func bg74Recover(t *testing.T,h *Handler,actor *http.Cookie,s ClassicSessionView) {
 t.Helper()
 fresh:=*h
 sessions:=&ClassicSessions{Store:h.Sessions.Store,Rooms:h.Sessions.Rooms,Rules:h.Sessions.Rules}
 if e:=sessions.EnableBots(map[string]ClassicBotPolicies{BackgammonGameID:NewBackgammonBotPolicies()});e!=nil{t.Fatal(e)}
 fresh.Sessions=sessions
 got:=bg73Read(t,&fresh,actor,s.ID)
 if got.Sequence!=s.Sequence||got.Status!=s.Status||string(got.PrivateView)!=string(s.PrivateView){t.Fatal("recovery projection diverged",s.ID,s.Sequence)}
 before:=bg73Actions(t,h,actor,s);after:=bg73Actions(t,&fresh,actor,got)
 if len(before)!=len(after){t.Fatal("recovery legal actions diverged")}
 for i:=range before{if string(before[i])!=string(after[i]){t.Fatal("recovery legal action changed")}}
 if e:=sessions.VerifyRules(context.Background(),s.ID);e!=nil{t.Fatal(e)}
 t.Logf("BG74 fresh service recovery verified session=%s sequence=%d",s.ID,s.Sequence)
}
