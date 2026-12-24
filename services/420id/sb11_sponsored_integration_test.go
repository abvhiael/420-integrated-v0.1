//go:build account420_integration

package account

import(
 "bytes"
 "context"
 "database/sql"
 "fmt"
 "encoding/json"
 "crypto/hmac"
 "crypto/sha256"
 "crypto/x509"
 "encoding/hex"
 "io"
 "os"
 "os/exec"
 "path/filepath"
 "sync/atomic"
 "net/http"
 "net/http/httptest"
 "net/url"
 "strings"
 "testing"
 "strconv"

 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
 sb "github.com/420integrated/420-integrated/services/shutterbud"
)

func TestSB11ActualSponsoredHTTPAndSettlement(t *testing.T){
 ctx:=context.Background();db:=sessionDB(t)
 admin,e:=sql.Open("postgres",os.Getenv("SB03_OPERATOR_DSN"));if e!=nil{t.Fatal(e)};defer admin.Close()
 runtime,e:=sql.Open("postgres",os.Getenv("SB03_RUNTIME_DSN"));if e!=nil{t.Fatal(e)};defer runtime.Close()
 if _,e=admin.Exec("CREATE SCHEMA IF NOT EXISTS shutterbud");e!=nil{t.Fatal(e)}
 if _,e=admin.Exec("CREATE TABLE shutterbud.schema_versions(version integer PRIMARY KEY CHECK(version>0),sha256 text NOT NULL CHECK(sha256 ~ '^[0-9a-f]{64}$'),applied_at timestamptz NOT NULL DEFAULT clock_timestamp())");e!=nil{t.Fatal(e)}
 for i,path:=range []string{"schema.sql","migrations/002_social.sql","migrations/003_publishing.sql","migrations/004_visual.sql","migrations/005_canonical_media.sql","migrations/006_social_experience.sql","migrations/007_creator_rewards.sql"}{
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
 uid1,_:=newID();uid2,_:=newID();emails:=[]string{uid1+"@example.org",uid2+"@example.org"};secret:=bytes.Repeat([]byte{42},32)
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

 // Real disposable-chain deployment with an independent operator, viewer
 // and canonical sponsor fixture. Use the existing actual central SSO handler.
 a,subjectA:=signIn(emails[0],uid1);b,subjectB:=signIn(emails[1],uid2)
 const path="/api/v1/sponsored"
 get(path,nil,401)
 if !strings.Contains(get(path,a,200).Body.String(),`"available":false`){t.Fatal("disabled advertising not isolated")}
 rpcURL,fixture:=os.Getenv("SB11_ANVIL_RPC"),strings.ToLower(os.Getenv("SB11_FIXTURE"))
 if rpcURL!="http://127.0.0.1:8545"||len(fixture)!=42{t.Fatal("disposable local chain required")}
 cast:=func(args ...string)string{t.Helper();cmd:=exec.Command("cast",args...);out,e:=cmd.CombinedOutput();if e!=nil{t.Fatalf("cast fixture failure %v: %s",e,out)};return strings.TrimSpace(string(out))}
 var accounts []string;if e=json.Unmarshal([]byte(cast("rpc","--rpc-url",rpcURL,"eth_accounts")),&accounts);e!=nil||len(accounts)<3{t.Fatal("local accounts",e)}
 operator,viewer,other:=strings.ToLower(accounts[0]),strings.ToLower(accounts[1]),strings.ToLower(accounts[2])
 read:=func(name,typ string)string{return strings.ToLower(cast("call","--rpc-url",rpcURL,fixture,name+"()("+typ+")"))}
 cfg:=sb.SponsoredConfig{ChainID:"0x7a69",Campaigns:read("campaigns","address"),Treasury:read("treasury","address"),Proofs:read("proofs","address"),Consent:read("consent","address"),Rewards:read("rewards","address"),Verifier:read("gate","address"),DeploymentBlock:"0x0",ApprovalManifest:"0x"+strings.Repeat("f",64),HistoryManifest:read("manifest","bytes32"),CodeSHA256:map[string]string{},SourceCredential:strings.Repeat("v",40),EngagementKey:bytes.Repeat([]byte{7},32),Identity:binding}
 id,policy:=read("campaign","bytes32"),read("policy","bytes32")
 var prepared struct{Creative sb.SponsoredCreative;Assets []sb.SponsoredAsset;Metadata string}
 raw,e:=os.ReadFile(os.Getenv("SB11_CREATIVE"));if e!=nil||json.Unmarshal(raw,&prepared)!=nil{t.Fatal("prepared visual fixture",e)}
 if prepared.Creative.Policy!=policy||prepared.Metadata!=sb.SponsoredDigest(prepared.Creative){t.Fatal("prepared creative commitment")}
 prepared.Creative.ID=id;prepared.Creative.Frames=nil;cfg.Creative=[]sb.SponsoredCreative{prepared.Creative};cfg.Assets=map[string][]sb.SponsoredAsset{id:prepared.Assets}
 
 var genesis struct{Hash string};if e=json.Unmarshal([]byte(cast("rpc","--rpc-url",rpcURL,"eth_getBlockByNumber","0x0","false")),&genesis);e!=nil||len(genesis.Hash)!=66{t.Fatal("genesis",e)};cfg.GenesisHash=strings.ToLower(genesis.Hash)
 for _,address:=range []string{cfg.Campaigns,cfg.Treasury,cfg.Proofs,cfg.Consent,cfg.Rewards,cfg.Verifier}{raw:=cast("code","--rpc-url",rpcURL,address);v,e:=hex.DecodeString(strings.TrimPrefix(raw,"0x"));if e!=nil||len(v)==0{t.Fatal("code",e)};digest:=sha256.Sum256(v);cfg.CodeSHA256[address]=hex.EncodeToString(digest[:])}
 var outage atomic.Bool
 proxy:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if outage.Load(){w.WriteHeader(503);return};q,e:=http.NewRequestWithContext(r.Context(),"POST",rpcURL,r.Body);if e!=nil{w.WriteHeader(500);return};q.Header.Set("Content-Type","application/json")
  resp,e:=http.DefaultClient.Do(q);if e!=nil{w.WriteHeader(502);return};defer resp.Body.Close();w.WriteHeader(resp.StatusCode);_,_=io.Copy(w,resp.Body)
 }));defer proxy.Close();roots:=x509.NewCertPool();roots.AddCert(proxy.Certificate());cfg.RPC=proxy.URL
 if e=h.ConfigureSponsoredWithRoots(cfg,roots);e!=nil{t.Fatal("sponsored config",e)}
 // The test owns both local EOA keys. This fixture installs the already
 // verified association; it does not claim to requalify Wallet-link signatures.
 link:=func(subject,wallet string)string{
  t.Helper();var account string;if e=db.QueryRow("SELECT account_id::text FROM account420.app_subjects WHERE subject_id=$1 AND app_id=$2",subject,sb.AppID).Scan(&account);e!=nil{t.Fatal(e)}
  wid,_:=newID();if _,e=db.Exec("INSERT INTO account420.wallet_links(id,account_id,chain_id,wallet_address,kind) VALUES($1,$2,31337,$3,'eoa')",wid,account,wallet);e!=nil{t.Fatal(e)}
  mac:=hmac.New(sha256.New,cfg.SubjectKey);mac.Write([]byte("420/ATTENTION/SUBJECT/V1\x00"+account));return "0x"+hex.EncodeToString(mac.Sum(nil))
 }
 key:=link(subjectA,viewer);_ = link(subjectB,other)
 transact:=func(from,to,sig string,args ...string){t.Helper();v:=[]string{"send","--rpc-url",rpcURL,"--unlocked","--from",from,to,sig};cast(append(v,args...)...);cast("rpc","--rpc-url",rpcURL,"anvil_mine","0x45","0x0")}
 type campaignView struct{Creative sb.SponsoredCreative;Eligible,CanObserve,OptedIn bool;Funded,Reserved,Paid,Refunded,State string}
 type rewardView struct{ID,Account,Amount,State,PaymentTx string}
 type stateView struct{Available bool;Items []campaignView;History []rewardView}
 state:=func(cookie *http.Cookie)stateView{t.Helper();var v stateView;raw:=get(path,cookie,200).Body.String();if strings.Contains(raw,subjectA)||strings.Contains(raw,subjectB)||strings.Contains(raw,key){t.Fatal("private identity leak")};if e=json.Unmarshal([]byte(raw),&v);e!=nil||!v.Available{t.Fatal("canonical discovery",e,raw)};return v}
 cast("rpc","--rpc-url",rpcURL,"anvil_mine","0x45","0x0")
 if v:=state(a);len(v.Items)!=0{t.Fatal("unadmitted creative shown")}
 // Independent operator admission binds the shared stable subject commitment,
 // not a campaign-supplied or browser-supplied identity.
 transact(operator,cfg.Proofs,"setEligibility(bytes32,address,bytes32,bool)",id,viewer,key,"true")
 if _,e=admin.Exec("INSERT INTO shutterbud.sponsored_admissions(subject,campaign,wallet,audience_key,approved_until,policy,adult_verified,jurisdiction_approved) VALUES($1,$2,$3,$4,clock_timestamp()+interval '1 day',$5,false,false)",subjectA,id,viewer,key,policy);e!=nil{t.Fatal(e)}
 if len(state(a).Items)!=0{t.Fatal("unknown adult admission disclosed")}
 if _,e=admin.Exec("UPDATE shutterbud.sponsored_admissions SET adult_verified=true,revision=revision+1 WHERE subject=$1",subjectA);e!=nil{t.Fatal(e)}
 if len(state(a).Items)!=0{t.Fatal("unknown jurisdiction disclosed")}
 if _,e=admin.Exec("UPDATE shutterbud.sponsored_admissions SET jurisdiction_approved=true,revision=revision+1 WHERE subject=$1",subjectA);e!=nil{t.Fatal(e)}
 v:=state(a);if len(v.Items)!=1||v.Items[0].Creative.Title!=""||v.Items[0].Eligible{t.Fatal("default opt-out leaked creative",v)}
 if v:=state(b);len(v.Items)!=0{t.Fatal("foreign audience access",v)}
 if r:=call("PUT",path+"/consent",a,`{"scope":"all","enabled":true}`,"https://evil.example.org");r.Code>=200&&r.Code<300{t.Fatal("cross-site consent mutation",r.Code)}
 send("PUT",path+"/consent",a,`{"scope":"all","enabled":true}`,200);send("PUT",path+"/consent",a,`{"scope":"`+id+`","enabled":true}`,200)
 transact(viewer,cfg.Verifier,"setAppConsent(bool)","true")
 transact(viewer,cfg.Consent,"setGlobal(address,bool,bytes32)",viewer,"true",policy)
 transact(viewer,cfg.Consent,"setCampaign(address,bytes32,bool,bytes32)",viewer,id,"true",policy)
 v=state(a);if len(v.Items)!=1||!v.Items[0].Eligible||!v.Items[0].CanObserve||v.Items[0].Creative.Title!=cfg.Creative[0].Title||v.Items[0].Funded!="1000000000000000"{t.Fatal("eligible creative",v)}
 // A separately configured tampered creative cannot be rendered, even though
 // the same canonical campaign and SSO account are valid.
 bad:=cfg;bad.Creative=append([]sb.SponsoredCreative(nil),cfg.Creative...);bad.Creative[0].Body="Tampered creative"
 badHandler,e:=sb.New(ctx,runtime,g);if e!=nil||badHandler.ConfigureSponsoredWithRoots(bad,roots)!=nil{t.Fatal("bad fixture setup",e)}
 q:=httptest.NewRequest("GET",sb.Origin+path,nil);q.AddCookie(a);w:=httptest.NewRecorder();badHandler.ServeHTTP(w,q)
 if w.Code!=200||strings.Contains(w.Body.String(),"Tampered creative")||strings.Contains(w.Body.String(),cfg.Creative[0].Title){t.Fatal("creative commitment bypass",w.Code,w.Body.String())}
 for i,asset:=range prepared.Assets{resp:=get(path+"/media/"+id+"/"+strconv.Itoa(i)+"/asset",a,200);if !bytes.Equal(resp.Body.Bytes(),asset.Data)||resp.Header().Get("Content-Type")!=asset.MIME{t.Fatal("creative bytes changed")}}
 get(path+"/media/"+id+"/0/asset",b,403)
 if _,e=admin.Exec("INSERT INTO shutterbud.safety_restrictions(kind,target,hidden) VALUES('account',$1,true)",subjectA);e!=nil{t.Fatal(e)}
 get(path+"/media/"+id+"/0/asset",a,403)
 if _,e=admin.Exec("DELETE FROM shutterbud.safety_restrictions WHERE kind='account' AND target=$1",subjectA);e!=nil{t.Fatal(e)}
 get(path+"/media/"+id+"/0/asset",a,200)
 t.Log("SB16 suspended account canonical advertising delivery denied PASS")
 body:=`{"campaign":"`+id+`"}`
 if _,e=admin.Exec("UPDATE shutterbud.sponsored_admissions SET approved_until=clock_timestamp()-interval '1 second',revision=revision+1 WHERE subject=$1",subjectA);e!=nil{t.Fatal(e)}
 if v:=state(a);len(v.Items)!=0{t.Fatal("expired adult approval disclosed",v)};send("POST",path+"/start",a,body,403)
 if _,e=admin.Exec("UPDATE shutterbud.sponsored_admissions SET approved_until=clock_timestamp()+interval '1 day',revision=revision+1 WHERE subject=$1",subjectA);e!=nil{t.Fatal(e)}
 send("POST",path+"/start",b,body,403)
 var begun struct{Engagement string;MinimumSeconds int};if e=json.Unmarshal(send("POST",path+"/start",a,body,200).Body.Bytes(),&begun);e!=nil||len(begun.Engagement)!=66||begun.MinimumSeconds!=15{t.Fatal("engagement",e)}
 finish:=`{"campaign":"`+id+`","engagement":"`+begun.Engagement+`"}`
 send("POST",path+"/start",a,body,403);send("POST",path+"/finish",a,finish,403)
 // Cancel the premature attempt and exercise actual browser observation.
 send("POST",path+"/cancel",a,finish,200)
 server:=httptest.NewTLSServer(h);defer server.Close()
 root,e:=filepath.Abs("../../");if e!=nil{t.Fatal(e)}
 evidence:=os.Getenv("SB11_BROWSER_EVIDENCE");if evidence==""{t.Fatal("browser evidence required")}
 browser:=exec.Command("python3",filepath.Join(root,"shutterbud/qualification/sb11-browser.py"))
 browser.Env=append(os.Environ(),"SB11_BROWSER_ENDPOINT="+strings.TrimPrefix(server.URL,"https://"),"SB11_BROWSER_COOKIE_NAME="+gateway.CookieSession,"SB11_BROWSER_COOKIE_A="+a.Value,"SB11_BROWSER_COOKIE_B="+b.Value,"SB11_CAMPAIGN="+id)
 browser.Stdout=os.Stdout;browser.Stderr=os.Stderr
 if e=browser.Run();e!=nil{t.Fatal("actual browser observation",e)}
 report,e:=os.ReadFile(filepath.Join(evidence,"browser.json"));if e!=nil||json.Unmarshal(report,&begun)!=nil||len(begun.Engagement)!=66{t.Fatal("browser engagement evidence",e)}
 finish=`{"campaign":"`+id+`","engagement":"`+begun.Engagement+`"}`
 send("POST",path+"/finish",b,finish,403);send("POST",path+"/finish",a,finish,403)
 // Align the disposable block timestamp with the actual recorded finish.
 // This changes no production timestamp and does not bypass any verifier check.
 var observed int64
 if e=admin.QueryRow("SELECT floor(extract(epoch FROM finished_at))::bigint FROM shutterbud.sponsored_observations WHERE engagement=$1",begun.Engagement).Scan(&observed);e!=nil{t.Fatal(e)}
 var latest struct{Timestamp string}
 if e=json.Unmarshal([]byte(cast("rpc","--rpc-url",rpcURL,"eth_getBlockByNumber","latest","false")),&latest);e!=nil{t.Fatal(e)}
 chainTime,e:=strconv.ParseInt(strings.TrimPrefix(latest.Timestamp,"0x"),16,64);if e!=nil{t.Fatal(e)}
 t.Logf("SB11 observation time=%d chain time=%d",observed,chainTime)
 if observed>=chainTime{cast("rpc","--rpc-url",rpcURL,"evm_setNextBlockTimestamp",strconv.FormatInt(observed+1,10));cast("rpc","--rpc-url",rpcURL,"evm_mine")}
 planBody:=`{"engagement":"`+begun.Engagement+`","reviewCommitment":"0x`+strings.Repeat("b",64)+`","observationID":"0x`+strings.Repeat("c",64)+`","reviewed":true}`
 proof:=func(credential,payload string,want int)*httptest.ResponseRecorder{
  t.Helper();q:=httptest.NewRequest("POST",sb.Origin+"/api/v1/internal/sponsored-proof",strings.NewReader(payload));q.Header.Set("Content-Type","application/json");q.Header.Set("Authorization","Bearer "+credential);w:=httptest.NewRecorder();h.ServeHTTP(w,q);if w.Code!=want{t.Fatal("operator boundary",w.Code,want,w.Body.String())};return w
 }
 proof("bad",planBody,403);proof(cfg.SourceCredential,strings.Replace(planBody,"true","false",1),400)
 var plan struct{ChainID,To,Data,Value string;RequiresIndependentReview bool}
 if e=json.Unmarshal(proof(cfg.SourceCredential,planBody,200).Body.Bytes(),&plan);e!=nil||plan.ChainID!=cfg.ChainID||plan.To!=cfg.Verifier||!plan.RequiresIndependentReview||len(plan.Data)<10{t.Fatal("proof intent",e,plan)}
 // Actual submitted unsigned-intent calldata is executed by the authorized
 // local Wallet account, never by the app or an in-memory fake reward ledger.
 cast("send","--rpc-url",rpcURL,"--unlocked","--from",operator,plan.To,"--data",plan.Data)
 cast("rpc","--rpc-url",rpcURL,"anvil_mine","0x45","0x0")
 v=state(a);if len(v.History)!=1||v.History[0].State!="reserved"||v.History[0].Account!=viewer||v.History[0].Amount!="100000000000000"||v.Items[0].Reserved!="100000000000000"||v.Items[0].CanObserve{t.Fatal("atomic canonical reserve",v)}
 if v:=state(b);len(v.History)!=0{t.Fatal("private reward history leak",v)}
 studioHistory:=func(cookie *http.Cookie,state string){t.Helper();w:=get("/api/v1/studio",cookie,200);var d sb.StudioDashboard;if e:=json.Unmarshal(w.Body.Bytes(),&d);e!=nil||!d.AttentionAvailable{t.Fatal("studio attention projection unavailable",e,w.Body.String())};if state==""{if len(d.Attention)!=0{t.Fatal("foreign studio attention leak")};return};if len(d.Attention)!=1||d.Attention[0].State!=state||d.Attention[0].Amount!="100000000000000"{t.Fatal("studio attention reconciliation",d)}}
 studioHistory(a,"reserved");studioHistory(b,"")
 reward:=v.History[0].ID
 send("PUT",path+"/consent",a,`{"scope":"all","enabled":false}`,200)
 proof(cfg.SourceCredential,planBody,403)
 transact(viewer,cfg.Verifier,"setAppConsent(bool)","false")
 transact(operator,fixture,"cancel()")
 transact(viewer,cfg.Rewards,"claim(bytes32,address)",reward,viewer)
 transact(operator,fixture,"refund()")
 v=state(a);if len(v.History)!=1||v.History[0].State!="paid"||len(v.History[0].PaymentTx)!=66||v.Items[0].Reserved!="0"||v.Items[0].Paid!="100000000000000"||v.Items[0].Refunded!="900000000000000"||v.Items[0].State!="5"{t.Fatal("settlement and refund",v)}
 studioHistory(a,"paid");studioHistory(b,"")
 outage.Store(true);if !strings.Contains(get(path,a,200).Body.String(),`"available":false`){t.Fatal("outage not isolated")}
 get("/api/v1/me",a,200)
 send("PUT",path+"/consent",a,`{"scope":"all","enabled":false}`,200)
 if _,e=admin.Exec("UPDATE shutterbud.sponsored_observations SET started_at=clock_timestamp()-interval '25 hours' WHERE subject=$1",subjectA);e!=nil{t.Fatal(e)}
 if e=sb.PurgeSponsored(ctx,runtime);e!=nil{t.Fatal(e)};if e=admin.QueryRow("SELECT count(*) FROM shutterbud.sponsored_observations WHERE subject=$1",subjectA).Scan(&count);e!=nil||count!=0{t.Fatal("retention",count,e)}
}
