//go:build account420_integration

package account
import(
 "bytes"
 "context"
 "database/sql"
 "fmt"
 "crypto/sha256"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "net/url"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
 "time"
 "sync/atomic"
 "crypto/x509"
 "encoding/hex"
 "io"
 "sync"
 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
 sb "github.com/420integrated/420-integrated/services/shutterbud"
)
func TestSB15ActualLive(t *testing.T){
 ctx:=context.Background();db:=sessionDB(t)
 admin,e:=sql.Open("postgres",os.Getenv("SB03_OPERATOR_DSN"));if e!=nil{t.Fatal(e)};defer admin.Close()
 runtime,e:=sql.Open("postgres",os.Getenv("SB03_RUNTIME_DSN"));if e!=nil{t.Fatal(e)};defer runtime.Close()
 if _,e=admin.Exec("CREATE SCHEMA IF NOT EXISTS shutterbud");e!=nil{t.Fatal(e)}
 if _,e=admin.Exec("CREATE TABLE shutterbud.schema_versions(version integer PRIMARY KEY CHECK(version>0),sha256 text NOT NULL CHECK(sha256 ~ '^[0-9a-f]{64}$'),applied_at timestamptz NOT NULL DEFAULT clock_timestamp())");e!=nil{t.Fatal(e)}
 for i,path:=range []string{"schema.sql","migrations/002_social.sql","migrations/003_publishing.sql","migrations/004_visual.sql","migrations/005_canonical_media.sql","migrations/006_social_experience.sql","migrations/007_creator_rewards.sql","migrations/008_sponsored_attention.sql","migrations/009_creator_studio.sql","migrations/010_darkroom.sql","migrations/011_communities.sql"}{
  raw,e:=os.ReadFile("../shutterbud/"+path);if e!=nil{t.Fatal(e)};if _,e=admin.Exec(string(raw));e!=nil{t.Fatal(path,e)}
  if _,e=admin.Exec("INSERT INTO shutterbud.schema_versions(version,sha256) VALUES($1,$2)",i+1,fmt.Sprintf("%x",sha256.Sum256(raw)));e!=nil{t.Fatal(e)}
 }
 if e=sb.Migrate(ctx,admin);e!=nil{t.Fatal(e)};if e=sb.Migrate(ctx,admin);e!=nil{t.Fatal(e)}
 grants,e:=os.ReadFile("../shutterbud/grants.sql");if e!=nil{t.Fatal(e)};if _,e=admin.Exec(string(grants));e!=nil{t.Fatal(e)}
 if e=sb.Ready(ctx,runtime);e!=nil{t.Fatal(e)}
 if _,e=runtime.Exec("UPDATE shutterbud.sponsored_admissions SET adult_verified=true");e==nil{t.Fatal("runtime can self-admit")}
 var count int;if e=admin.QueryRow("SELECT count(*) FROM shutterbud.schema_versions").Scan(&count);e!=nil||count!=13{t.Fatal("migration ledger",count,e)}
 store,e:=NewStore(db,[]string{"bong-goggles",sb.AppID});if e!=nil{t.Fatal(e)}
 mail:=&testMailer{};auth,e:=NewAuth(store,mail,testOrigin,testRP);if e!=nil{t.Fatal(e)}
 uid1,_:=newID();uid2,_:=newID();uid3,_:=newID();uid4,_:=newID();uid5,_:=newID();uid6,_:=newID();emails:=[]string{uid1+"@example.org",uid2+"@example.org",uid3+"@example.org",uid4+"@example.org",uid5+"@example.org",uid6+"@example.org"};secret:=bytes.Repeat([]byte{42},32)
 central,e:=NewAcceptanceHandler(auth,AcceptanceConfig{Emails:emails,RateKey:mustRandom(t),SessionApp:"bong-goggles",WalletChainID:31337,ShutterBudEconomicsKey:bytes.Repeat([]byte{8},32),SSOClients:[]SSOClient{{App:sb.AppID,Name:"ShutterBud",RedirectURI:sb.Origin+gateway.APIPath+"auth/callback",Secret:encodeBytes(secret)}}});if e!=nil{t.Fatal(e)}
 identityTLS:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){r.Host="id.420integrated.org";central.ServeHTTP(w,r)}));defer identityTLS.Close()
 binding:=sb.WalletBindingClient{Origin:identityTLS.URL,Credential:encodeBytes(secret),HTTP:identityTLS.Client()}
 client:=&http.Client{Transport:sb08Transport(func(r *http.Request)(*http.Response,error){
  q:=httptest.NewRequest(r.Method,testOrigin+r.URL.Path,r.Body);q.Header=r.Header.Clone();q.RemoteAddr="127.0.0.23:12345";w:=httptest.NewRecorder();central.ServeHTTP(w,q);return w.Result(),nil
 })}
 g,e:=gateway.New(gateway.Config{AppID:sb.AppID,DB:runtime,ClientSecret:secret,SessionKey:bytes.Repeat([]byte{31},32),TrustedTLSProxy:true,Client:client});if e!=nil{t.Fatal(e)}
 h,e:=sb.New(ctx,runtime,g);if e!=nil{t.Fatal(e)}
 call:=func(method,path string,cookie *http.Cookie,body,origin string)*httptest.ResponseRecorder{
  r:=httptest.NewRequest(method,sb.Origin+path,strings.NewReader(body));r.RemoteAddr="198.51.100.91:12345";if cookie!=nil{r.AddCookie(cookie)}
  if method!="GET"{r.Header.Set("Origin",origin);if body!=""{r.Header.Set("Content-Type","application/json")}}
  w:=httptest.NewRecorder();h.ServeHTTP(w,r);return w
 }
 get:=func(path string,c *http.Cookie,want int)*httptest.ResponseRecorder{t.Helper();r:=call("GET",path,c,"","");if r.Code!=want{t.Fatalf("GET %s: %d want %d %s",path,r.Code,want,r.Body.String())};return r}
 send:=func(method,path string,c *http.Cookie,body string,want int)*httptest.ResponseRecorder{t.Helper();r:=call(method,path,c,body,sb.Origin);if r.Code!=want{t.Fatalf("%s %s: %d want %d %s",method,path,r.Code,want,r.Body.String())};return r}
 signIn:=func(email,uid string)(*http.Cookie,string){
  t.Helper();source:=mustIssueSession(t,central.sessions,freshEmail(t,auth,mail,email).Proof)
  start:=get(gateway.APIPath+"auth/start",nil,303)
  u,e:=url.Parse(start.Header().Get("Location"));if e!=nil{t.Fatal(e)};q:=u.Query()
  req:=SSORequest{App:q.Get("app"),RedirectURI:q.Get("redirect_uri"),State:q.Get("state"),CodeChallenge:q.Get("code_challenge")}
  transfer,e:=central.sso.AuthorizeWithWalletStatus(ctx,source.Token,req,true,false,mustRandom(t));if e!=nil{t.Fatal(e)}
  callback,e:=url.Parse(transfer.RedirectURI);if e!=nil{t.Fatal(e)}
  var flow *http.Cookie;for _,c:=range start.Result().Cookies(){if c.Name==gateway.CookieFlow{flow=c}};if flow==nil{t.Fatal("flow cookie absent")};finish:=get(callback.RequestURI(),flow,303);var cookie *http.Cookie;for _,c:=range finish.Result().Cookies(){if c.Name==gateway.CookieSession{cookie=c}};if cookie==nil||!cookie.HttpOnly||!cookie.Secure{t.Fatal("missing secure app session")}
  status:=get(gateway.APIPath+"auth/session",cookie,200)
  var sess struct{Subject string;Authenticated bool};if e=json.Unmarshal(status.Body.Bytes(),&sess);e!=nil||!sess.Authenticated||sess.Subject==""{t.Fatal("session",e,status.Body.String())}
  handle:="sb_"+strings.ReplaceAll(uid,"-","")[:20]
  b,_:=json.Marshal(sb.Input{Handle:handle,DisplayName:handle,Classification:"personal",Public:true,Discoverable:true});send("PUT","/api/v1/me",cookie,string(b),200)
  return cookie,sess.Subject
 }

 const live="/api/v1/live"
 const studio="/api/v1/studio"
 host,hostSubject:=signIn(emails[0],uid1);viewer,viewerSubject:=signIn(emails[1],uid2);mod,modSubject:=signIn(emails[2],uid3);other,otherSubject:=signIn(emails[3],uid4);v5,_:=signIn(emails[4],uid5);v6,_:=signIn(emails[5],uid6)
 handle:=func(uid string)string{return "sb_"+strings.ReplaceAll(uid,"-","")[:20]}
 id:=func()string{v,_:=newID();return v}
 get(live,nil,401)
 if !strings.Contains(get(live,host,200).Body.String(), "\"available\":false"){t.Fatal("default activation must be disabled")}
 send("POST",live+"/commands",host,"{}",503)
 for _,q:=range []string{"UPDATE shutterbud.live_rooms SET controller='0x'","UPDATE shutterbud.live_segments SET digest=repeat('0',64)","UPDATE shutterbud.live_reviews SET approved=true","INSERT INTO shutterbud.live_reviews(room,recording_hash,policy_hash,score,approved) VALUES(NULL,'x','x',1,true)","DELETE FROM shutterbud.live_audit","TRUNCATE shutterbud.live_rooms"}{if _,e=runtime.Exec(q);e==nil{t.Fatal("runtime authority escalation",q)}}
 rpc:=os.Getenv("SB15_ANVIL_RPC");if rpc!="http://127.0.0.1:8545"{t.Fatal("isolated local chain required")}
 cast:=func(args ...string)string{t.Helper();v,e:=exec.Command("cast",args...).CombinedOutput();if e!=nil{t.Fatalf("cast %v: %s (%v)",args,v,e)};return strings.TrimSpace(string(v))}
 var wallets []string;if e=json.Unmarshal([]byte(cast("rpc","--rpc-url",rpc,"eth_accounts")),&wallets);e!=nil||len(wallets)<5{t.Fatal("local accounts",e)}
 wallet:=strings.ToLower(wallets[1]);buyerWallet:=strings.ToLower(wallets[2])
 registry:=strings.TrimSpace(os.Getenv("SB15_REGISTRY"));if len(registry)!=42{t.Fatal("missing actual registry")}
 registry=strings.ToLower(registry)
 chainSend:=func(from,to,signature string,args ...string){t.Helper();a:=[]string{"send","--rpc-url",rpc,"--unlocked","--from",from,to,signature};cast(append(a,args...)...)}
 refs:=[]string{"0x"+strings.Repeat("1",64),"0x"+strings.Repeat("2",64),"0x"+strings.Repeat("3",64)}
 for _,ref:=range refs{chainSend(wallet,registry,"registerStream(bytes32,address,address,bytes32)",ref,wallet,wallet,ref);chainSend(wallet,registry,"setLive(bytes32,bool)",ref,"true")}
 // Real canonical state is read through TLS; the isolated issuer fixture
 // exercises application scope, actor binding, revocation and expiry.
 var revoked,outage atomic.Bool
 const token="fixture-sb15-host-grant"
 const otherToken="fixture-sb15-foreign-grant"
 const issuerCredential="local-fixture-issuer-credential-0123456789"
 proxy:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.URL.Path=="/issuer"{
   var request map[string]string;if r.Header.Get("Authorization")!="Bearer "+issuerCredential||json.NewDecoder(r.Body).Decode(&request)!=nil||request["application"]!="shutterbud"||request["audience"]!="420/service/media/v1"{w.WriteHeader(403);return}
   actor,address:=hostSubject,wallet
   if request["token"]==otherToken{actor,address=viewerSubject,buyerWallet}else if request["token"]!=token{w.WriteHeader(403);return}
   _=json.NewEncoder(w).Encode(map[string]any{"active":true,"revoked":revoked.Load(),"walletVerified":true,"audience":"420/service/media/v1","application":"shutterbud","sessionId":"fixture-session","actor":actor,"wallet":address,"chainId":31337,"network":"fixture","expiresAt":time.Now().Add(time.Hour).UTC(),"capabilities":[]string{"media.livestream","media.shutterbud"}});return
  }
  if outage.Load(){w.WriteHeader(503);return}
  q,e:=http.NewRequestWithContext(r.Context(),"POST",rpc,r.Body);if e!=nil{w.WriteHeader(500);return};q.Header.Set("Content-Type","application/json");resp,e:=http.DefaultClient.Do(q);if e!=nil{w.WriteHeader(502);return};defer resp.Body.Close();w.WriteHeader(resp.StatusCode);_,_=io.Copy(w,resp.Body)
 }));defer proxy.Close()
 rpcCall:=func(method string,args ...any)json.RawMessage{t.Helper();raw,_:=json.Marshal(map[string]any{"jsonrpc":"2.0","id":1,"method":method,"params":append([]any{},args...)});res,e:=proxy.Client().Post(proxy.URL,"application/json",bytes.NewReader(raw));if e!=nil{t.Fatal(e)};defer res.Body.Close();var env struct{Result json.RawMessage;Error json.RawMessage};if e=json.NewDecoder(res.Body).Decode(&env);e!=nil||len(env.Error)>0{t.Fatal(method,e,string(env.Error))};return env.Result}
 var genesis struct{Hash string};if e=json.Unmarshal(rpcCall("eth_getBlockByNumber","0x0",false),&genesis);e!=nil{t.Fatal(e)}
 var code string;if e=json.Unmarshal(rpcCall("eth_getCode",registry,"latest"),&code);e!=nil{t.Fatal(e)};raw,e:=hex.DecodeString(code[2:]);if e!=nil||len(raw)==0{t.Fatal("registry code",e)}
 spool:=t.TempDir();if e=os.Chmod(spool,0700);e!=nil{t.Fatal(e)}
 scan:=filepath.Join(t.TempDir(),"fixture.ndb");if e=os.WriteFile(scan,[]byte("SB15.Test.Signature:0:*:534231354d414c574152455349474e4154555245\n"),0600);e!=nil{t.Fatal(e)}
 policy:="0x"+strings.Repeat("a",64)
 cfg:=sb.LiveConfig{RPC:proxy.URL,ChainID:"0x7a69",Network:"fixture",GenesisHash:genesis.Hash,Registry:registry,RegistrySHA256:fmt.Sprintf("%x",sha256.Sum256(raw)),ApprovalManifest:"0x"+strings.Repeat("b",64),ScorePolicy:policy,IssuerEndpoint:proxy.URL+"/issuer",IssuerCredential:issuerCredential,MediaRoot:spool,ScanDB:scan,MaxAudience:3,MaxRooms:2,HTTP:proxy.Client()}
 if e=h.ConfigureLive(cfg);e!=nil{t.Fatal("live config",e)}
 // Reuse the actual canonical Pay fixture already qualified for Studio.
 for _,v:=range []struct{s,w string}{{hostSubject,wallet},{viewerSubject,buyerWallet},{otherSubject,strings.ToLower(wallets[3])}}{
  var account string;if e=db.QueryRow("SELECT account_id::text FROM account420.app_subjects WHERE subject_id=$1 AND app_id=$2",v.s,sb.AppID).Scan(&account);e!=nil{t.Fatal(e)}
  if _,e=db.Exec("INSERT INTO account420.wallet_links(id,account_id,chain_id,wallet_address,kind) VALUES($1,$2,31337,$3,'eoa')",id(),account,v.w);e!=nil{t.Fatal(e)}
 }
 var pay sb.CommerceConfig;raw,e=os.ReadFile(os.Getenv("SB15_PAY_DEPLOYMENT"));if e!=nil||json.Unmarshal(raw,&pay)!=nil{t.Fatal("Pay manifest",e)}
 roots:=x509.NewCertPool();roots.AddCert(proxy.Certificate());pay.RPC=proxy.URL;pay.Identity=binding
 if e=h.ConfigureCommerceWithRoots(pay,roots);e!=nil{t.Fatal(e)}
 parse:=func(w *httptest.ResponseRecorder,v any){t.Helper();if e:=json.Unmarshal(w.Body.Bytes(),v);e!=nil{t.Fatal(e,w.Body.String())}}
 mine:=func(){cast("rpc","--rpc-url",rpc,"anvil_mine","0x45","0x0")}
 sendIntent:=func(v sb.CommerceIntent,from string){t.Helper();if v.From!=from||v.ChainID!="0x7a69"||v.To==""||v.Data==""{t.Fatal("incorrect intent",v)};cast("send","--rpc-url",rpc,"--unlocked","--from",from,v.To,"--data",v.Data,"--value",v.Value);mine()}
 var reg struct{Merchant string;Intent sb.CommerceIntent};parse(send("POST",studio+"/merchant-intent",host,"",200),&reg);sendIntent(reg.Intent,wallet)
 send("PUT",studio+"/business",host,"{\"merchant\":\""+reg.Merchant+"\",\"label\":\"Live creator\"}",200)
 var offer struct{ID string};parse(send("POST",studio+"/offer",host,"{\"kind\":\"tip\",\"title\":\"Live tip\",\"price\":\"1000000000000000\"}",200),&offer)
 cmdRaw:=func(c *http.Cookie,room,action,grant,origin string,fields map[string]any)*httptest.ResponseRecorder{v:=map[string]any{"room":room,"action":action};for k,x:=range fields{v[k]=x};raw,_:=json.Marshal(v);r:=httptest.NewRequest("POST",sb.Origin+live+"/commands",bytes.NewReader(raw));r.Header.Set("Content-Type","application/json");r.Header.Set("Origin",origin);if grant!=""{r.Header.Set("X-Media-Session",grant)};if c!=nil{r.AddCookie(c)};w:=httptest.NewRecorder();h.ServeHTTP(w,r);return w}
 cmd:=func(c *http.Cookie,room,action,grant string,fields map[string]any,want int){t.Helper();w:=cmdRaw(c,room,action,grant,sb.Origin,fields);if w.Code!=want{t.Fatalf("command %s got %d want %d %s",action,w.Code,want,w.Body.String())}}
 room,emergency,expired:=id(),id(),id()
 fields:=map[string]any{"ref":refs[0],"title":"Actual live fixture","audience":"public","rights":true,"recording":true,"scoring":true,"tip":offer.ID}
 cmd(host,room,"start","",fields,403);cmd(viewer,room,"start",token,fields,403);cmd(viewer,room,"start",otherToken,fields,403)
 if w:=cmdRaw(host,room,"start",token,"https://evil.example",fields);w.Code!=401{t.Fatal("cross-origin start",w.Code)}
 revoked.Store(true);cmd(host,room,"start",token,fields,403);revoked.Store(false)
 cmd(host,room,"start",token,fields,200);cmd(host,room,"start",token,fields,200)
 cmd(host,room,"join","",nil,200);cmd(viewer,room,"join","",nil,200);cmd(mod,room,"join","",nil,200);cmd(other,room,"join","",nil,409)
 cmd(host,room,"moderator","",map[string]any{"handle":handle(uid3)},200)
 cmd(mod,room,"ban","",map[string]any{"handle":handle(uid1)},403)
 cmd(viewer,room,"terminate","",nil,403);cmd(mod,room,"moderator","",map[string]any{"handle":handle(uid2)},403)
 fixture:=filepath.Join(t.TempDir(),"segment.webm")
 if out,e:=exec.Command("ffmpeg","-nostdin","-v","error","-f","lavfi","-i","testsrc2=size=96x64:rate=24:duration=2","-c:v","libvpx","-threads","1","-deadline","realtime","-cpu-used","6","-b:v","120k","-f","webm",fixture).CombinedOutput();e!=nil{t.Fatal("video fixture",e,string(out))}
 segment,e:=os.ReadFile(fixture);if e!=nil{t.Fatal(e)}
 upload:=func(c *http.Cookie,rid,grant string,seq int,data []byte,want int){t.Helper();r:=httptest.NewRequest("PUT",fmt.Sprintf("%s%s/%s/segments/%d",sb.Origin,live,rid,seq),bytes.NewReader(data));r.Header.Set("Content-Type","video/webm");r.Header.Set("Origin",sb.Origin);if grant!=""{r.Header.Set("X-Media-Session",grant)};if c!=nil{r.AddCookie(c)};w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=want{t.Fatalf("segment %d got %d want %d %s",seq,w.Code,want,w.Body.String())}}
 upload(viewer,room,otherToken,1,segment,403);upload(host,room,"",1,segment,403);upload(host,room,token,2,segment,409);upload(host,room,token,1,[]byte("invalid"),400)
 upload(host,room,token,1,append(append([]byte{},segment...),[]byte("SB15MALWARESIGNATURE")...),403)
 upload(host,room,token,1,segment,200);upload(host,room,token,1,segment,200);upload(host,room,token,1,append(append([]byte{},segment...),1),409)
 get(live+"/"+room+"/segments/1",other,403)
 media:=get(live+"/"+room+"/segments/1",viewer,200);if media.Header().Get("Content-Type")!="video/webm"||len(media.Body.Bytes())<4{t.Fatal("real visual playback")}
 normalized:=append([]byte{},media.Body.Bytes()...);var digest string;if e=admin.QueryRow("SELECT digest FROM shutterbud.live_segments WHERE room=$1 AND seq=1",room).Scan(&digest);e!=nil||digest!=fmt.Sprintf("%x",sha256.Sum256(normalized)){t.Fatal("recorded bytes mismatch",e)}
 revoked.Store(true);upload(host,room,token,2,segment,403);cmd(host,room,"heartbeat",token,nil,403);revoked.Store(false)
 outage.Store(true);get(live+"/"+room+"/segments/1",viewer,403);outage.Store(false)
 cmd(viewer,room,"chat","",map[string]any{"message":"Audience hello"},200)
 var detail struct{Chat []struct{ID int64;Message string};Online,Peak,DistinctViewers,Next int;RecordingHash string;ApprovedScore *int}
 parse(get(live+"/"+room,host,200),&detail);if len(detail.Chat)!=1||detail.Chat[0].Message!="Audience hello"||detail.Online!=2||detail.Peak!=2||detail.Next!=2{t.Fatal("metrics/chat",detail)}
 cmd(mod,room,"hide-chat","",map[string]any{"chatID":detail.Chat[0].ID},200)
 if strings.Contains(get(live+"/"+room,viewer,200).Body.String(),"Audience hello"){t.Fatal("hidden chat leak")}
 cmd(mod,room,"mute","",map[string]any{"handle":handle(uid2)},200);cmd(viewer,room,"chat","",map[string]any{"message":"Muted"},403);cmd(mod,room,"unmute","",map[string]any{"handle":handle(uid2)},200)
 cmd(viewer,room,"report","",map[string]any{"reason":"rights"},200);cmd(viewer,room,"report","",map[string]any{"reason":"rights"},200)
 if strings.Contains(get(live+"/"+room,viewer,200).Body.String(),"reports"){t.Fatal("report privacy")}
 if !strings.Contains(get(live+"/"+room,mod,200).Body.String(),"rights"){t.Fatal("report missing")}
 cmd(mod,room,"ban","",map[string]any{"handle":handle(uid2)},200);get(live+"/"+room+"/segments/1",viewer,403);cmd(viewer,room,"join","",nil,404)
 cmd(mod,room,"unban","",map[string]any{"handle":handle(uid2)},200);cmd(viewer,room,"join","",nil,200)
 // A live tip can only create the existing immutable canonical Studio order.
 send("POST",live+"/tip",other,"{\"room\":\""+room+"\"}",403)
 var order struct{Order string};parse(send("POST",live+"/tip",viewer,"{\"room\":\""+room+"\"}",200),&order)
 intent:=func(c *http.Cookie,action string,want int)sb.CommerceIntent{t.Helper();var v sb.CommerceIntent;w:=send("POST",studio+"/transaction-intent",c,"{\"order\":\""+order.Order+"\",\"action\":\""+action+"\"}",want);if want==200{parse(w,&v)};return v}
 intent(other,"checkout",403);intent(viewer,"invoice",403);sendIntent(intent(host,"invoice",200),wallet);sendIntent(intent(viewer,"checkout",200),buyerWallet)
 var history struct{Available bool;History []sb.CommerceState};parse(get(studio+"/commerce",host,200),&history);if !history.Available||len(history.History)!=1||history.History[0].State!="paid"||history.History[0].Kind!="tip"{t.Fatal("canonical live tip settlement",history)}
 t.Log("SB15 actual canonical live tip settlement PASS")
 // Release leases, then contend for a hard bound using real distinct sessions.
 for _,c:=range []*http.Cookie{host,viewer,mod}{cmd(c,room,"leave","",nil,200)}
 contestants:=[]*http.Cookie{viewer,mod,other,v5,v6}
 var wg sync.WaitGroup;results:=make(chan int,len(contestants));for _,c:=range contestants{wg.Add(1);go func(c *http.Cookie){defer wg.Done();results<-cmdRaw(c,room,"join","",sb.Origin,nil).Code}(c)};wg.Wait();close(results)
 admitted,rejected:=0,0;for n:=range results{switch n{case 200:admitted++;case 409:rejected++;default:t.Fatal("unexpected load result",n)}}
 if admitted!=3||rejected!=2{t.Fatal("capacity race",admitted,rejected)}
 if e=admin.QueryRow("SELECT count(*) FROM shutterbud.live_viewers WHERE room=$1 AND lease_until>clock_timestamp()",room).Scan(&count);e!=nil||count!=3{t.Fatal("capacity persisted",count,e)}
 for _,c:=range contestants{cmd(c,room,"leave","",nil,200)}
 cmd(host,room,"join","",nil,200);cmd(viewer,room,"join","",nil,200);cmd(mod,room,"join","",nil,200)
 // Reconstruct the app handler with the same runtime and approved spool.
 restarted,e:=sb.New(ctx,runtime,g);if e!=nil{t.Fatal(e)};if e=restarted.ConfigureLive(cfg);e!=nil{t.Fatal(e)}
 h=restarted
 cmd(host,room,"heartbeat",token,nil,200);get(live+"/"+room+"/segments/1",viewer,200);upload(host,room,token,2,segment,200)
 // Actual Chromium camera capture, viewer playback, chat, mobile sizing.
 server:=httptest.NewTLSServer(h);defer server.Close();root,e:=filepath.Abs("../../");if e!=nil{t.Fatal(e)}
 browser:=exec.Command("python3",filepath.Join(root,"shutterbud/qualification/sb15-browser.py"));browser.Env=append(os.Environ(),"SB15_BROWSER_ENDPOINT="+strings.TrimPrefix(server.URL,"https://"),"SB15_BROWSER_COOKIE_NAME="+gateway.CookieSession,"SB15_BROWSER_HOST="+host.Value,"SB15_BROWSER_VIEWER="+viewer.Value,"SB15_BROWSER_TOKEN="+token,"SB15_BROWSER_ROOM="+room)
 browser.Stdout=os.Stdout;browser.Stderr=os.Stderr;if e=browser.Run();e!=nil{t.Fatal("live browser",e)}
 cmd(host,room,"end","",nil,200);chainSend(wallet,registry,"setLive(bytes32,bool)",refs[0],"false")
 cmd(viewer,room,"join","",nil,200);get(live+"/"+room+"/segments/1",viewer,200)
 detail.ApprovedScore=nil;parse(get(live+"/"+room,host,200),&detail);if detail.RecordingHash==""||detail.ApprovedScore!=nil{t.Fatal("unapproved score",detail)}
 if _,e=admin.Exec("INSERT INTO shutterbud.live_reviews(room,recording_hash,policy_hash,score,approved) VALUES($1,$2,$3,82,true)",room,strings.Repeat("0",64),policy);e!=nil{t.Fatal(e)}
 detail.ApprovedScore=nil;parse(get(live+"/"+room,host,200),&detail);if detail.ApprovedScore!=nil{t.Fatal("wrong recording approved")}
 if _,e=admin.Exec("UPDATE shutterbud.live_reviews SET recording_hash=$2 WHERE room=$1",room,detail.RecordingHash);e!=nil{t.Fatal(e)}
 parse(get(live+"/"+room,host,200),&detail);if detail.ApprovedScore==nil||*detail.ApprovedScore!=82{t.Fatal("independent approved score",detail)}
 if strings.Contains(get(live+"/"+room,viewer,200).Body.String(),"approvedScore"){t.Fatal("private score leaked")}
 // A fresh stream ref is needed for another session. Emergency termination
 // works during canonical outage and immediately denies media/replay.
 cmd(host,emergency,"start",token,map[string]any{"ref":refs[1],"title":"Emergency stream","audience":"public","rights":true,"recording":true},200)
 cmd(mod,emergency,"join","",nil,200);cmd(host,emergency,"moderator","",map[string]any{"handle":handle(uid3)},200)
 upload(host,emergency,token,1,segment,200);outage.Store(true);cmd(mod,emergency,"terminate","",nil,200);outage.Store(false)
 get(live+"/"+emergency+"/segments/1",mod,403);upload(host,emergency,token,2,segment,403)
 if e=h.RunLiveRetention(ctx);e!=nil{t.Fatal(e)};if _,e=os.Stat(filepath.Join(spool,emergency+"-001.webm"));!os.IsNotExist(e){t.Fatal("terminated spool retained",e)}
 cmd(host,expired,"start",token,map[string]any{"ref":refs[2],"title":"Followers stream","audience":"followers","rights":true},200)
 cmd(viewer,expired,"join","",nil,404)
 send("POST","/api/v1/social/commands",viewer,"{\"action\":\"follow\",\"handle\":\""+handle(uid1)+"\"}",200)
 cmd(viewer,expired,"join","",nil,200)
 chainSend(wallet,registry,"retire(bytes32)",refs[2]);cmd(host,expired,"heartbeat",token,nil,403);upload(host,expired,token,1,segment,403)
 if _,e=admin.Exec("UPDATE shutterbud.live_rooms SET heartbeat=clock_timestamp()-interval '61 seconds' WHERE id=$1",expired);e!=nil{t.Fatal(e)}
 if e=h.RunLiveRetention(ctx);e!=nil{t.Fatal(e)};var state string;if e=admin.QueryRow("SELECT state FROM shutterbud.live_rooms WHERE id=$1",expired).Scan(&state);e!=nil||state!="expired"{t.Fatal("stale session expiration",state,e)}
 send("POST","/api/v1/me/lifecycle",host,"{\"action\":\"deactivate\"}",200);get(live+"/"+room+"/segments/1",viewer,403)
 if e=h.RunLiveRetention(ctx);e!=nil{t.Fatal(e)};if _,e=os.Stat(filepath.Join(spool,room+"-001.webm"));!os.IsNotExist(e){t.Fatal("host lifecycle spool retained",e)}
 _=modSubject
 t.Log("SB15 actual stream authority, WebM recording/replay, reconnect, moderation, independent score, capacity 3/5, and lifecycle PASS")
}
