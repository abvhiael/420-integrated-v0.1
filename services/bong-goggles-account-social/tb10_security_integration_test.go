//go:build account420_integration && tb07_multiplayer

package social

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"

	tb "github.com/420integrated/420-integrated/packages/tarabish"
)

func TestTB10SecurityBoundary(t *testing.T) {
	if os.Getenv("ACCOUNT420_TEST_DSN")=="" { t.Fatal("disposable PostgreSQL required") }
	store,h,host,peer,broker:=bg81IsolatedFixture(t,"198.51.100.221")
	third:=bc05Login(t,h,broker,extraThird,"198.51.100.222")
	fourth:=bc05Login(t,h,broker,tb07Fourth,"198.51.100.223")
	outsider:=bc05Login(t,h,broker,tb07Outsider,"198.51.100.224")
	cookies:=[]*http.Cookie{host,peer,third,fourth}
	subjects:=[]string{memberA,memberB,extraThird,tb07Fourth}
	a:=tb07Service(t,store,h)
	ctx:=context.Background()
	room:=tb07Public(t,store,h,cookies,15,true,subjects,outsider)
	otherRoom:=tb07Public(t,store,h,[]*http.Cookie{outsider,nil,nil,nil},1,true,[]string{tb07Outsider,"","",""},host)
	var seed [32]byte
	found:=false
	for i:=0;i<10000;i++ {
		seed=sha256.Sum256([]byte("tb10-security-"+string(rune(i))))
		rng:=RuleRandom{Seed:seed,Domain:"tarabish-cb-v1-dealer"}
		dealer,e:=rng.Intn(4);if e!=nil{t.Fatal(e)}
		if dealer!=3{continue}
		d,e:=tbDeck(seed,1);if e!=nil{t.Fatal(e)}
		p,e:=tb.Deal(d,3);if e!=nil{t.Fatal(e)}
		cards:=append(append([]string{},p[0].Visible...),p[0].Kitty...)
		if len(tb.Runs(cards,"H"))==0{found=true;break}
	}
	if !found{t.Fatal("no deterministic declaration-negative fixture")}
	m,e:=h.Sessions.startWithSeedSource(ctx,memberA,room.ID,"",func()([32]byte,error){return seed,nil})
	if e!=nil||m.TurnSeat==nil||*m.TurnSeat!=0{t.Fatal("fixture",e)}
	otherSeed:=sha256.Sum256([]byte("tb10-other-room"))
	other,e:=h.Sessions.startWithSeedSource(ctx,tb07Outsider,otherRoom.ID,"",func()([32]byte,error){return otherSeed,nil})
	if e!=nil{t.Fatal(e)}
	path:="/v1/classic-sessions/"+m.ID
	roomPath:="/v1/classic-rooms/"+room.ID
	for _,p:=range []string{path,path+"/events",roomPath,roomPath+"/chat",roomPath+"/chat-control","/v1/classic-sessions/history-tarabish"} {
		if w:=request(h,"GET",p,"");w.Code!=401{t.Fatal("guest",p,w.Code)}
	}
	for _,p:=range []string{path,path+"/events",roomPath,roomPath+"/chat",roomPath+"/chat-control"} {
		if w:=request(h,"GET",p,"",outsider);w.Code!=404{t.Fatal("cross-room disclosure",p,w.Code)}
	}
	if w:=request(h,"GET","/v1/classic-sessions/"+other.ID,"",host);w.Code!=404{t.Fatal("reverse cross-room disclosure",w.Code)}
	if w:=request(h,"POST",roomPath+"/chat",body(map[string]any{"requestId":bc06ActionID(t),"body":"unauthorized"}),outsider);w.Code!=404{t.Fatal("cross-room chat write",w.Code)}
	snapshot:=func()([]byte,int64) {
		t.Helper()
		var raw []byte;var n int64
		if e:=store.DB.QueryRow("SELECT engine_state FROM bg_account_social.classic_sessions WHERE id=$1",m.ID).Scan(&raw);e!=nil{t.Fatal(e)}
		if e:=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.classic_rule_moves WHERE session_id=$1",m.ID).Scan(&n);e!=nil{t.Fatal(e)}
		return raw,n
	}
	read:=func()tb.State{t.Helper();raw,_:=snapshot();f,e:=a.decode(raw);if e!=nil{t.Fatal(e)};s,e:=tbRestore(f);if e!=nil{t.Fatal(e)};return s}
	denyMove:=func(label string,who *http.Cookie,seq int64,move string,id string){
		t.Helper();before,count:=snapshot()
		if id==""{id=bc06ActionID(t)}
		var w *httptest.ResponseRecorder
		if who==nil {w=request(h,"POST",path+"/action",body(map[string]any{"action":"move","expectedSequence":seq,"requestId":id,"move":json.RawMessage(move)}))}
		else {w=bc06Act(t,h,who,m.ID,"move",seq,json.RawMessage(move),id)}
		if w.Code<400||w.Code>=500{t.Fatal(label,w.Code,w.Body.String())}
		after,n:=snapshot();if !bytes.Equal(before,after)||count!=n{t.Fatal(label,"mutation despite rejection")}
		t.Logf("TB10 REJECTION PASS %s status=%d",label,w.Code)
	}
	privacy:=func(){
		t.Helper();s:=read()
		for i,c:=range cookies {
			v:=tb07Get(t,h,c,m.ID)
			if v.ViewerSeat!=i{t.Fatal("wrong viewer seat")}
			var p map[string]json.RawMessage
			if json.Unmarshal(v.PrivateView,&p)!=nil{t.Fatal("projection JSON")}
			for _,k:=range []string{"seed","hands","packets","claims","captured","history"}{if _,ok:=p[k];ok{t.Fatal("private field",k)}}
			expected,_:=json.Marshal(s.Hands[i]);if !bytes.Equal(p["ownCards"],expected){t.Fatal("other seat's cards",i)}
			kitty:=[]string{};if s.Trump!=nil{kitty=s.Packets[i].Kitty}
			expected,_=json.Marshal(kitty);if !bytes.Equal(p["ownKitty"],expected){t.Fatal("kitty disclosure",i)}
			if string(p["completedDeal"])!="null"{t.Fatal("early deal disclosure")}
		}
	}
	privacy()
	seq:=m.Sequence+1
	call:=`{"type":"call","suit":"H"}`
	denyMove("unauthenticated call",nil,seq,call,"")
	denyMove("cross-room call",outsider,seq,call,"")
	denyMove("wrong-seat call",peer,seq,call,"")
	denyMove("malformed trump",host,seq,`{"type":"call","suit":"X"}`,"")
	denyMove("client score injection",host,seq,`{"type":"call","suit":"H","scores":[500,0]}`,"")
	denyMove("client supplied deck",host,seq,`{"type":"advance_hand","deck":["H6"]}`,"")
	id:=bc06ActionID(t)
	if w:=bc06Act(t,h,host,m.ID,"move",seq,json.RawMessage(call),id);w.Code!=200{t.Fatal("valid call",w.Code,w.Body.String())}
	raw,n:=snapshot()
	if w:=bc06Act(t,h,host,m.ID,"move",seq,json.RawMessage(call),id);w.Code!=200{t.Fatal("exact retry",w.Code)}
	raw2,n2:=snapshot();if !bytes.Equal(raw,raw2)||n!=n2{t.Fatal("replay changed authoritative state")}
	denyMove("changed payload replay",host,seq,`{"type":"call","suit":"D"}`,id)
	denyMove("stale sequence",host,seq,`{"type":"pass"}`,"")
	privacy()
	m=tb07Get(t,h,host,m.ID)
	s:=read()
	if s.ActiveSeat==nil||*s.ActiveSeat!=0||s.Trump==nil||*s.Trump!="H"{t.Fatal("post-call fixture")}
	legal:=tb.LegalActions(s,0)
	if len(legal.Cards)<1||legal.AnnounceRun||len(legal.BellaCards)>0{t.Fatal("declaration-negative fixture")}
	card:=legal.Cards[0]
	play:=body(map[string]any{"type":"play","card":card})
	seq=m.Sequence+1
	bc15AdvanceRateWindow(t,store)
	denyMove("other seat play",peer,seq,play,"")
	denyMove("cross-room play",outsider,seq,play,"")
	denyMove("foreign card",host,seq,body(map[string]any{"type":"play","card":s.Hands[1][0]}),"")
	denyMove("fraudulent run announcement",host,seq,body(map[string]any{"type":"play","card":card,"announceRun":true}),"")
	denyMove("fraudulent early run reveal",host,seq,body(map[string]any{"type":"play","card":card,"runs":[][]string{{"C6","C7","C8"}}}),"")
	denyMove("fraudulent Bella",host,seq,body(map[string]any{"type":"play","card":card,"bella":true}),"")
	denyMove("client score manipulation",host,seq,body(map[string]any{"type":"play","card":card,"score":500}),"")
	// Concurrent valid same-version submissions must settle exactly one move.
	_,beforeCount:=snapshot()
	requests:=[]ClassicSessionAction{{Action:"move",ExpectedSequence:seq,RequestID:bc06ActionID(t),Move:json.RawMessage(play)},{Action:"move",ExpectedSequence:seq,RequestID:bc06ActionID(t),Move:json.RawMessage(play)}}
	results:=make(chan error,2);start:=make(chan struct{});var wg sync.WaitGroup
	for _,x:=range requests{wg.Add(1);go func(action ClassicSessionAction){defer wg.Done();<-start;_,e:=h.Sessions.Act(ctx,memberA,m.ID,action);results<-e}(x)}
	close(start);wg.Wait();close(results);ok,conflict:=0,0
	for e:=range results{if e==nil{ok++}else if errors.Is(e,ErrConflict){conflict++}else{t.Fatal("unexpected race rejection",e)}}
	_,afterCount:=snapshot()
	if ok!=1||conflict!=1||afterCount!=beforeCount+1||tb07Get(t,h,host,m.ID).Sequence!=seq{t.Fatal("concurrent double mutation",ok,conflict,afterCount)}
	if e=h.Sessions.VerifyRules(ctx,m.ID);e!=nil{t.Fatal("journal replay",e)}
	bc15AdvanceRateWindow(t,store)
	if w:=request(h,"POST",roomPath+"/chat",body(map[string]any{"requestId":bc06ActionID(t),"body":strings.Repeat("a",501)}),host);w.Code!=400{t.Fatal("oversized chat",w.Code)}
	history:="/v1/classic-sessions/history-tarabish"
	for i:=0;i<13;i++{w:=request(h,"GET",history,"",host);want:=200;if i==12{want=429};if w.Code!=want{t.Fatal("history limit",i,w.Code,want)}}
	if w:=request(h,"GET",history,"",peer);w.Code!=200{t.Fatal("rate limit leaked across accounts",w.Code)}
	t.Log("TB10 SECURITY PASS: authenticated room/seat isolation, cross-room reads/writes, private cards and kitty, declaration/score/input rejection, replay, stale/concurrent mutation, journal and rate limit")
}

const tb10XSSPayload = `<img src=x onerror="window.__tb10XSS=1"><script>window.__tb10XSS=1</script>`
func TestTB10StoredChatXSS(t *testing.T){
	dist:=os.Getenv("TB08_DIST");if dist==""{t.Fatal("restricted publication required")}
	store,h,host,peer,broker:=bg81IsolatedFixture(t,"198.51.100.231")
	outsider:=bc05Login(t,h,broker,tb07Outsider,"198.51.100.232")
	tb07Service(t,store,h)
	room:=tb07Public(t,store,h,[]*http.Cookie{host,peer,nil,nil},3,true,[]string{memberA,memberB,"",""},outsider)
	m:=bc06Start(t,h,host,room.ID)
	files:=http.FileServer(http.Dir(dist))
	server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		if strings.HasPrefix(r.URL.Path,"/social-api/"){r.URL.Path=strings.TrimPrefix(r.URL.Path,"/social-api");r.Host="bonggoggles.420integrated.org";r.Header.Set("X-Forwarded-Proto","https");if r.Method!="GET"{r.Header.Set("Origin","https://bonggoggles.420integrated.org")};h.ServeHTTP(w,r);return}
		files.ServeHTTP(w,r)
	}))
	defer server.Close()
	cmd:=exec.Command("node","../../qualification/tb10/verify-chat-xss.mjs")
	cmd.Env=append(os.Environ(),"TB08_BASE="+server.URL,"TB08_COOKIE_NAME="+host.Name,"TB08_COOKIE_A="+host.Value,"TB08_COOKIE_B="+peer.Value,"TB08_COOKIE_OUTSIDER="+outsider.Value,"TB08_MATCH="+m.ID,"TB10_PAYLOAD="+tb10XSSPayload)
	raw,e:=cmd.CombinedOutput();t.Log(string(raw));if e!=nil{t.Fatal(e)}
	var count int
	if e=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.classic_room_messages WHERE room_id=$1 AND sender=$2 AND body=$3",room.ID,memberA,tb10XSSPayload).Scan(&count);e!=nil||count!=1{t.Fatal("literal stored message",count,e)}
	t.Log("TB10 STORED CHAT XSS PASS: literal database text, DOM text, reload and outsider isolation")
}
