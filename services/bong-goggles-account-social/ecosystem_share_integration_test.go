//go:build account420_integration
package social
import (
 "context"
 "bytes"
 "crypto/x509"
 "encoding/base64"
 "io"
 "net/http/httptest"
 "net/url"
 "time"
 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
 ss "github.com/420integrated/420-integrated/services/smoke-signals"
 "encoding/json"
 "net/http"
 "strings"
 "testing"
)
func TestSS13AchievementConsent(t *testing.T){ testAchievementConsent(t,false) }
func TestSB17ActualBongGogglesReference(t *testing.T){ testAchievementConsent(t,true) }
func testAchievementConsent(t *testing.T, shutterOnly bool){
 ctx:=context.Background();store,h,host,peer,broker:=bc06FixtureWithBroker(t,"198.51.100.219")
 adapter,e:=NewCheckersRulesAdapter();if e!=nil{t.Fatal(e)}
 h.Sessions.Rules=func(game string)ClassicRule{if game=="checkers"{return adapter};return nil}
 // Disposable operator role deliberately bypasses readiness solely in this
 // fixture; the production EnableEcosystemShares requires restricted grants.
 h.EcosystemSharesEnabled=true
 path:="/v1/ecosystem-shares"
 create:=func(who *http.Cookie,achievement string)*http.Response{return request(h,"POST",path,body(map[string]string{"Action":"create","Achievement":achievement}),who).Result()}
 if res:=create(host,"champion");res.StatusCode!=403{t.Fatal("unearned achievement accepted",res.StatusCode)}
 room:=bc05Create(t,h,host,"checkers","public",2);status,room:=bc05Change(t,h,peer,room.ID,room.Revision,1,"join",nil);if status!=200{t.Fatal(status)}
 match:=bc06Start(t,h,host,room.ID)
 // Play legal moves through the authoritative journal, preferring advancement.
 earnedSeat:=-1
 for i:=0;i<160&&match.Status=="active";i++{
  p,e:=DecodeCheckersProjection(match.PrivateView);if e!=nil||p.Turn==nil{t.Fatal("projection",e)}
  seat:=0;if *p.Turn=="red"{seat=1}
  d:=checkersData{Continuation:-1};copy(d.Board[:],p.Board);if p.Continuation!=nil{d.Continuation=*p.Continuation}
  moves:=ckBoardMoves(d,seat);if len(moves)==0{t.Fatal("missing moves")}
  move:=moves[0];score:=-10000
  for _,m:=range moves{advance:=*m.To/8;if seat==1{advance=7-advance};if ckMan(d.Board[*m.From]){advance+=20};if advance>score{score=advance;move=m}}
  crown:=ckMan(d.Board[*move.From])&&(seat==0&&*move.To/8==7||seat==1&&*move.To/8==0)
  raw,_:=json.Marshal(move);viewer:=memberA;if seat==1{viewer=memberB}
  match,e=h.Sessions.Act(ctx,viewer,match.ID,ClassicSessionAction{RequestID:bc06ActionID(t),Action:"move",ExpectedSequence:match.Sequence+1,Move:raw});if e!=nil{t.Fatal("move",e)}
  if crown{earnedSeat=seat;break}
 }
 if earnedSeat<0{t.Fatal("no promotion achieved")}
 if match.Status=="active"{loser:=memberB;if earnedSeat==1{loser=memberA};if _,e=h.Sessions.Act(ctx,loser,match.ID,ClassicSessionAction{RequestID:bc06ActionID(t),Action:"resign",ExpectedSequence:match.Sequence+1});e!=nil{t.Fatal(e)}}
 who,other:=host,peer;if earnedSeat==1{who,other=peer,host}
 issue:=func()string{w:=request(h,"POST",path,body(map[string]string{"Action":"create","Achievement":"first-crown"}),who);if w.Code!=201{t.Fatal("consent",w.Code,w.Body.String())};var out map[string]string;if e:=json.Unmarshal(w.Body.Bytes(),&out);e!=nil||!uuid.MatchString(out["id"]){t.Fatal("id",e)};return out["id"]}
 id:=issue();w:=request(h,"GET",path+"/"+id,"");if w.Code!=200||!strings.Contains(w.Body.String(),"First Crown")||strings.Contains(w.Body.String(),memberA)||strings.Contains(w.Body.String(),memberB){t.Fatal("public projection",w.Code,w.Body.String())}
 if shutterOnly {
  sb17AchievementConsumer(t,ctx,h,id,path,func(){w:=request(h,"POST",path,body(map[string]string{"Action":"revoke","ID":id}),who);if w.Code!=200{t.Fatal("revoke",w.Code,w.Body.String())}})
  return
 }
 // Compose the actual SmokeSignals HTTP application with the actual
 // achievement service over verified TLS and separate app-scoped identity.
 // Disposable fixture identity is not production identity authorization.
 tlsSource:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){r.Host="bonggoggles.420integrated.org";h.ServeHTTP(w,r)}));defer tlsSource.Close()
 roots:=x509.NewCertPool();roots.AddCert(tlsSource.Certificate())
 if e=ss.Migrate(ctx,store.DB);e!=nil{t.Fatal(e)};if e=gateway.Migrate(ctx,store.DB);e!=nil{t.Fatal(e)}
 ssSubject:=bc06ActionID(t)
 g,e:=gateway.New(gateway.Config{AppID:"smoke-signals",DB:store.DB,ClientSecret:bytes.Repeat([]byte{31},32),SessionKey:bytes.Repeat([]byte{32},32),TrustedTLSProxy:true,Client:&http.Client{Transport:shareTransport(func(r *http.Request)(*http.Response,error){
  if r.URL.Host!="auth.420integrated.org"{t.Fatal("wrong identity authority")}
  now:=time.Now();subject:=map[string]string{"app":"smoke-signals","sub":ssSubject};session:=map[string]any{"subject":subject,"method":"sso","expiresAt":now.Add(time.Hour),"idleUntil":now.Add(time.Hour)}
  var out any
  switch r.URL.Path{case "/v1/sso/token":out=map[string]any{"accessToken":base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{22},32)),"tokenType":"Bearer","session":session};case "/v1/sso/introspect":session["active"]=true;out=session;default:t.Fatal("unexpected identity operation",r.URL.Path)}
  raw,_:=json.Marshal(out);return &http.Response{StatusCode:200,Header:http.Header{"Content-Type":[]string{"application/json"}},Body:io.NopCloser(bytes.NewReader(raw))},nil
 })}});if e!=nil{t.Fatal(e)}
 receiver,e:=ss.New(store.DB,g);if e!=nil{t.Fatal(e)}
 if e=receiver.ConfigureCommunitySourcesWithRoots(map[string]ss.CommunitySource{"bong-goggles":{Endpoint:tlsSource.URL+path,Origin:"https://bonggoggles.420integrated.org"}},roots);e!=nil{t.Fatal(e)}
 call:=func(method,p,body string,cookie *http.Cookie)*httptest.ResponseRecorder{r:=httptest.NewRequest(method,ss.Origin+p,strings.NewReader(body));if method!="GET"{r.Header.Set("Origin",ss.Origin);r.Header.Set("Content-Type","application/json")};if cookie!=nil{r.AddCookie(cookie)};w:=httptest.NewRecorder();receiver.ServeHTTP(w,r);return w}
 start:=call("GET",gateway.APIPath+"auth/start","",nil);if start.Code!=303{t.Fatal("SS login",start.Code,start.Body.String())}
 dest,e:=url.Parse(start.Header().Get("Location"));if e!=nil{t.Fatal(e)}
 callback:=call("GET",gateway.APIPath+"auth/callback?state="+dest.Query().Get("state")+"&code="+base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{23},32)),"",start.Result().Cookies()[0]);if callback.Code!=303{t.Fatal("SS callback",callback.Code,callback.Body.String())}
 var ssCookie *http.Cookie;for _,c:=range callback.Result().Cookies(){if c.Name==gateway.CookieSession{ssCookie=c}};if ssCookie==nil{t.Fatal("SS cookie absent")}
 if w:=call("PUT","/api/v1/me",`{"handle":"ss_achievement","displayName":"Achievement","public":true}`,ssCookie);w.Code!=200{t.Fatal("SS profile",w.Code,w.Body.String())}
 created:=call("POST","/api/v1/communities",`{"Action":"create","Name":"Achievement community","Visibility":"public"}`,ssCookie);if created.Code!=200{t.Fatal("SS community",created.Code,created.Body.String())}
 var community map[string]string;if e=json.Unmarshal(created.Body.Bytes(),&community);e!=nil{t.Fatal(e)}
 shareBody:=body(map[string]string{"Action":"share","Community":community["id"],"App":"bong-goggles","Source":id})
 for i:=0;i<2;i++{if w:=call("POST","/api/v1/communities",shareBody,ssCookie);w.Code!=200{t.Fatal("actual BG -> SS share",w.Code,w.Body.String())}}
 feedPath:="/api/v1/communities/"+community["id"]
 if w:=call("GET",feedPath,"",nil);w.Code!=200||strings.Count(w.Body.String(),"First Crown")!=2||strings.Contains(w.Body.String(),memberA)||strings.Contains(w.Body.String(),memberB){t.Fatal("actual BG preview",w.Code,w.Body.String())}
 var count int;if e=store.DB.QueryRow("SELECT count(*) FROM smoke_signals.reward_requests WHERE subject=$1",ssSubject).Scan(&count);e!=nil||count!=0{t.Fatal("cross-app reward isolation",count,e)}
 if w:=request(h,"GET",path,"",who);w.Code!=200||!strings.Contains(w.Body.String(),id){t.Fatal("owner list",w.Code,w.Body.String())}
 if w:=request(h,"GET",path,"",other);w.Code!=200||strings.Contains(w.Body.String(),id){t.Fatal("foreign list",w.Code,w.Body.String())}
 revoke:=func(cookie *http.Cookie,id string)*http.Response{return request(h,"POST",path,body(map[string]string{"Action":"revoke","ID":id}),cookie).Result()}
 if res:=revoke(other,id);res.StatusCode!=404{t.Fatal("foreign revoke",res.StatusCode)}
 if res:=revoke(who,id);res.StatusCode!=200{t.Fatal("revoke",res.StatusCode)}
 if w=request(h,"GET",path+"/"+id,"");w.Code!=404{t.Fatal("revoked projection",w.Code)}
 if w:=call("GET",feedPath,"",nil);w.Code!=200||w.Body.String()!="[]\n"{t.Fatal("revoked cross-app projection leaked",w.Code,w.Body.String())}
 if w:=call("POST","/api/v1/communities",shareBody,ssCookie);w.Code!=403{t.Fatal("revoked share recreated",w.Code,w.Body.String())}
 id=issue();broker.mu.Lock();broker.offline=true;broker.mu.Unlock()
 if w=request(h,"GET",path+"/"+id,"");w.Code!=404{t.Fatal("identity outage leak",w.Code)}
 broker.mu.Lock();broker.offline=false;broker.mu.Unlock()
 if w=request(h,"POST","/auth/logout","{}",who);w.Code!=200{t.Fatal("logout",w.Code)}
 if w=request(h,"GET",path+"/"+id,"");w.Code!=404{t.Fatal("revoked session leak",w.Code)}
 var n int;if e=store.DB.QueryRow("SELECT count(*) FROM bg_account_social.ecosystem_shares WHERE id=$1",id).Scan(&n);e!=nil||n!=1{t.Fatal("durable consent",e,n)}
}

type shareTransport func(*http.Request)(*http.Response,error)
func(f shareTransport)RoundTrip(r *http.Request)(*http.Response,error){return f(r)}
