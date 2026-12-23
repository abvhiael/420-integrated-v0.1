//go:build account420_integration

package account

import(
 "bytes"
 "context"
 "encoding/json"
 "crypto/x509"
 "crypto/sha256"
 "encoding/hex"
 "strconv"
 "io"
 "os"
 "os/exec"
 "sync/atomic"
 "net/http"
 "net/http/httptest"
 "net/url"
 "strings"
 "testing"

 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
 ss "github.com/420integrated/420-integrated/services/smoke-signals"
)

func TestSS12CanonicalSponsorInvitation(t *testing.T){
 ctx:=context.Background();db:=sessionDB(t);if e:=gateway.Migrate(ctx,db);e!=nil{t.Fatal(e)};if e:=ss.Migrate(ctx,db);e!=nil{t.Fatal(e)}
 store,e:=NewStore(db,[]string{"bong-goggles",ss.AppID});if e!=nil{t.Fatal(e)}
 mail:=&testMailer{};auth,e:=NewAuth(store,mail,testOrigin,testRP);if e!=nil{t.Fatal(e)}
 uid1,_:=newID();uid2,_:=newID();uid3,_:=newID();emails:=[]string{uid1+"@example.org",uid2+"@example.org",uid3+"@example.org"};secret:=bytes.Repeat([]byte{42},32)
 central,e:=NewAcceptanceHandler(auth,AcceptanceConfig{Emails:emails,RateKey:mustRandom(t),SessionApp:"bong-goggles",SSOClients:[]SSOClient{{App:ss.AppID,Name:"SmokeSignals",RedirectURI:ss.Origin+gateway.APIPath+"auth/callback",Secret:encodeBytes(secret)}}});if e!=nil{t.Fatal(e)}
 client:=&http.Client{Transport:ssTransport(func(r *http.Request)(*http.Response,error){
  q:=httptest.NewRequest(r.Method,testOrigin+r.URL.Path,r.Body);q.Header=r.Header.Clone();q.RemoteAddr="127.0.0.23:12345";w:=httptest.NewRecorder();central.ServeHTTP(w,q);return w.Result(),nil
 })}
 g,e:=gateway.New(gateway.Config{AppID:ss.AppID,DB:db,ClientSecret:secret,SessionKey:bytes.Repeat([]byte{31},32),TrustedTLSProxy:true,Client:client});if e!=nil{t.Fatal(e)}
 h,e:=ss.New(db,g);if e!=nil{t.Fatal(e)}
 call:=func(method,path string,cookie *http.Cookie,body,origin string)*httptest.ResponseRecorder{
  r:=httptest.NewRequest(method,ss.Origin+path,strings.NewReader(body));r.RemoteAddr="198.51.100.91:12345";if cookie!=nil{r.AddCookie(cookie)}
  if method!="GET"{r.Header.Set("Origin",origin);if body!=""{r.Header.Set("Content-Type","application/json")}}
  w:=httptest.NewRecorder();h.ServeHTTP(w,r);return w
 }
 get:=func(path string,c *http.Cookie,want int)*httptest.ResponseRecorder{t.Helper();r:=call("GET",path,c,"","");if r.Code!=want{t.Fatalf("GET %s: %d want %d %s",path,r.Code,want,r.Body.String())};return r}
 send:=func(method,path string,c *http.Cookie,body string,want int)*httptest.ResponseRecorder{t.Helper();r:=call(method,path,c,body,ss.Origin);if r.Code!=want{t.Fatalf("%s %s: %d want %d %s",method,path,r.Code,want,r.Body.String())};return r}
 signIn:=func(email,uid string)(*http.Cookie,string){
  t.Helper();source:=mustIssueSession(t,central.sessions,freshEmail(t,auth,mail,email).Proof)
  start:=get(gateway.APIPath+"auth/start",nil,303)
  u,e:=url.Parse(start.Header().Get("Location"));if e!=nil{t.Fatal(e)};q:=u.Query()
  req:=SSORequest{App:q.Get("app"),RedirectURI:q.Get("redirect_uri"),State:q.Get("state"),CodeChallenge:q.Get("code_challenge")}
  transfer,e:=central.sso.Authorize(ctx,source.Token,req,true,mustRandom(t));if e!=nil{t.Fatal(e)}
  callback,e:=url.Parse(transfer.RedirectURI);if e!=nil{t.Fatal(e)}
  finish:=get(callback.RequestURI(),start.Result().Cookies()[0],303);var cookie *http.Cookie;for _,c:=range finish.Result().Cookies(){if c.Name==gateway.CookieSession{cookie=c}};if cookie==nil||!cookie.HttpOnly||!cookie.Secure{t.Fatal("missing secure app session")}
  status:=get(gateway.APIPath+"auth/session",cookie,200)
  var sess struct{Subject string;Authenticated bool};if e=json.Unmarshal(status.Body.Bytes(),&sess);e!=nil||!sess.Authenticated||sess.Subject==""{t.Fatal("session",e,status.Body.String())}
  handle:="ss_"+strings.ReplaceAll(uid,"-","")[:20]
  b,_:=json.Marshal(ss.Input{Handle:handle,DisplayName:handle,Public:true});send("PUT","/api/v1/me",cookie,string(b),200)
  return cookie,sess.Subject
 }

 // Disposable EVM only: authentic app SSO, real payment contracts and a
 // fixture-installed association with independently held local EOA accounts.
 seller,subjectSeller:=signIn(emails[0],uid1);buyer,subjectBuyer:=signIn(emails[1],uid2);foreign,subjectForeign:=signIn(emails[2],uid3)
 const base="/api/v1/studio"
 get(base,nil,401)
 raw:=get(base+"/commerce",buyer,200).Body.String();if !strings.Contains(raw,`"available":false`){t.Fatal("unconfigured commerce")}
 rpcURL:=os.Getenv("SS12_ANVIL_RPC");if rpcURL!="http://127.0.0.1:8545"{t.Fatal("local chain only")}
 cast:=func(args ...string)string{t.Helper();v,e:=exec.Command("cast",args...).CombinedOutput();if e!=nil{t.Fatalf("cast %v: %s (%v)",args,v,e)};return strings.TrimSpace(string(v))}
 mine:=func(){cast("rpc","--rpc-url",rpcURL,"anvil_mine","0x45","0x0")}
 var wallets []string;if e=json.Unmarshal([]byte(cast("rpc","--rpc-url",rpcURL,"eth_accounts")),&wallets);e!=nil||len(wallets)<4{t.Fatal("accounts",e)}
 walletSeller,walletBuyer,walletForeign:=strings.ToLower(wallets[1]),strings.ToLower(wallets[2]),strings.ToLower(wallets[3])
 for _,v:=range []struct{s,w string}{{subjectSeller,walletSeller},{subjectBuyer,walletBuyer},{subjectForeign,walletForeign}}{
  var account string;if e=db.QueryRow("SELECT account_id::text FROM account420.app_subjects WHERE subject_id=$1 AND app_id=$2",v.s,ss.AppID).Scan(&account);e!=nil{t.Fatal(e)}
  id,_:=newID();if _,e=db.Exec("INSERT INTO account420.wallet_links(id,account_id,chain_id,wallet_address,kind) VALUES($1,$2,31337,$3,'eoa')",id,account,v.w);e!=nil{t.Fatal(e)}
 }
 var cfg ss.CommerceConfig;data,e:=os.ReadFile(os.Getenv("SS12_DEPLOYMENT"));if e!=nil||json.Unmarshal(data,&cfg)!=nil{t.Fatal("actual deployment manifest",e)}
 var outage atomic.Bool
 proxy:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if outage.Load(){w.WriteHeader(503);return}
  req,e:=http.NewRequestWithContext(r.Context(),"POST",rpcURL,r.Body);if e!=nil{w.WriteHeader(500);return};req.Header.Set("Content-Type","application/json")
  response,e:=http.DefaultClient.Do(req);if e!=nil{w.WriteHeader(502);return};defer response.Body.Close();w.WriteHeader(response.StatusCode);_,_=io.Copy(w,response.Body)
 }));defer proxy.Close();roots:=x509.NewCertPool();roots.AddCert(proxy.Certificate());cfg.RPC=proxy.URL;cfg.Identity=db
 if e=h.ConfigureCommerceWithRoots(cfg,roots);e!=nil{t.Fatal("configuration",e)}
 parse:=func(r *httptest.ResponseRecorder,out any){t.Helper();if e=json.Unmarshal(r.Body.Bytes(),out);e!=nil{t.Fatal("decode",e,r.Body.String())}}
 sendIntent:=func(v ss.CommerceIntent,from string){
  t.Helper();if v.From!=from||v.ChainID!="0x7a69"||v.To==""||v.Data==""{t.Fatal("wrong Wallet intent",v)}
  cast("send","--rpc-url",rpcURL,"--unlocked","--from",from,v.To,"--data",v.Data,"--value",v.Value);mine()
 }
 var reg struct{Merchant string;Intent ss.CommerceIntent};parse(send("POST",base+"/merchant-intent",seller,"",200),&reg);sendIntent(reg.Intent,walletSeller)
 send("PUT",base+"/business",seller,`{"merchant":"`+reg.Merchant+`","label":"Independent creator"}`,200)

 // Use a distinct sponsor-owned campaign on the exact same canonical chain
 // as the merchant. Fixture governance approves; the EOA creates and funds.
 fixture:=strings.ToLower(os.Getenv("SS12_SPONSOR_FIXTURE"));if len(fixture)!=42{t.Fatal("missing sponsor fixture")}
 read:=func(name,typ string)string{return strings.ToLower(cast("call","--rpc-url",rpcURL,fixture,name+"()("+typ+")"))}
 sc:=ss.SponsoredConfig{RPC:proxy.URL,ChainID:cfg.ChainID,GenesisHash:cfg.GenesisHash,Campaigns:read("campaigns","address"),Treasury:read("treasury","address"),Proofs:read("proofs","address"),Consent:read("consent","address"),Rewards:read("rewards","address"),Verifier:read("gate","address"),DeploymentBlock:"0x0",ApprovalManifest:"0x"+strings.Repeat("f",64),CodeSHA256:map[string]string{},SourceCredential:strings.Repeat("v",40),SubjectKey:bytes.Repeat([]byte{8},32),EngagementKey:bytes.Repeat([]byte{7},32),Identity:db}
 policy:=read("policy","bytes32")
 creative:=ss.SponsoredCreative{Policy:policy,Title:"Approved fixture creative",Body:"Static reviewed text only",SponsorLabel:"Local sponsor"}
 metadataBytes,_:=json.Marshal([]string{"420/SMOKE_SIGNALS/SPONSORED/V1","Sponsored",creative.Title,creative.Body,creative.SponsorLabel,policy})
 digest:=sha256.Sum256(metadataBytes);metadata:="0x"+hex.EncodeToString(digest[:])
 var block struct{Timestamp string};if e=json.Unmarshal([]byte(cast("rpc","--rpc-url",rpcURL,"eth_getBlockByNumber","latest","false")),&block);e!=nil{t.Fatal(e)}
 now,e:=strconv.ParseInt(strings.TrimPrefix(block.Timestamp,"0x"),16,64);if e!=nil{t.Fatal(e)}
 args:=[]string{metadata,policy,sc.Verifier,"100000000000000000","10000000000000000","100000000000000000",strconv.FormatInt(now-60,10),strconv.FormatInt(now+8*86400,10)}
 sig:="createCampaign(bytes32,bytes32,address,uint256,uint256,uint256,uint64,uint64)"
 id:=strings.ToLower(cast(append([]string{"call","--rpc-url",rpcURL,"--from",walletSeller,sc.Campaigns,sig+"(bytes32)"},args...)...))
 if len(id)!=66{t.Fatal("campaign id",id)}
 cast(append([]string{"send","--rpc-url",rpcURL,"--unlocked","--from",walletSeller,sc.Campaigns,sig},args...)...)
 cast("send","--rpc-url",rpcURL,"--unlocked","--from",strings.ToLower(wallets[0]),fixture,"approveSponsorCampaign(bytes32)",id)
 cast("send","--rpc-url",rpcURL,"--unlocked","--from",walletSeller,sc.Treasury,"fundCampaign(bytes32)",id,"--value","100000000000000000")
 cast("send","--rpc-url",rpcURL,"--unlocked","--from",walletSeller,sc.Campaigns,"activate(bytes32)",id);mine()
 creative.ID=id;sc.Creative=[]ss.SponsoredCreative{creative}
 for _,address:=range []string{sc.Campaigns,sc.Treasury,sc.Proofs,sc.Consent,sc.Rewards,sc.Verifier}{raw:=cast("code","--rpc-url",rpcURL,address);v,e:=hex.DecodeString(strings.TrimPrefix(raw,"0x"));if e!=nil||len(v)==0{t.Fatal("code",e)};digest:=sha256.Sum256(v);sc.CodeSHA256[address]=hex.EncodeToString(digest[:])}
 if e=h.ConfigureSponsoredWithRoots(sc,roots);e!=nil{t.Fatal("sponsored configuration",e)}
 if _,e=db.Exec("INSERT INTO smoke_signals.safety_adults(subject,expires_at,assertion_digest) VALUES($1,clock_timestamp()+interval '1 day',$2)",subjectSeller,strings.Repeat("a",64));e!=nil{t.Fatal(e)}
 if _,e=db.Exec("INSERT INTO smoke_signals.safety_ad_policy(campaign,approval_digest,expires_at,creative_digest) VALUES($1,$2,clock_timestamp()+interval '1 day',$3)",id,strings.Repeat("b",64),metadata);e!=nil{t.Fatal(e)}
 var view struct{Available bool;Items []ss.SponsoredView};parse(get("/api/v1/sponsored",seller,200),&view)
 if !view.Available||len(view.Items)!=1||view.Items[0].Sponsor!=walletSeller||!view.Items[0].Approved||view.Items[0].Closed||view.Items[0].State!="2"{t.Fatal("canonical sponsor projection",view)}
 handle:="ss_"+strings.ReplaceAll(uid2,"-","")[:20]
 bodyBytes,_:=json.Marshal(map[string]string{"creator":handle,"campaign":id,"kind":"sponsored"});body:=string(bodyBytes)
 // Foreign merchant registration succeeds independently; it must not grant
 // rights over this campaign. No direct insertion of invitation rows.
 var otherReg struct{Merchant string;Intent ss.CommerceIntent};parse(send("POST",base+"/merchant-intent",foreign,"",200),&otherReg);sendIntent(otherReg.Intent,walletForeign)
 send("PUT",base+"/business",foreign,`{"merchant":"`+otherReg.Merchant+`","label":"Other sponsor"}`,200)
 send("POST",base+"/collaboration",foreign,body,403)
 var invite struct{ID,State string};parse(send("POST",base+"/collaboration",seller,body,200),&invite)
 if invite.ID==""||invite.State!="invited"{t.Fatal("invitation",invite)}
 var sponsor,creator,campaign,kind,state string
 if e=db.QueryRow("SELECT sponsor::text,creator::text,campaign,kind,state FROM smoke_signals.studio_collaborations WHERE id=$1",invite.ID).Scan(&sponsor,&creator,&campaign,&kind,&state);e!=nil||sponsor!=subjectSeller||creator!=subjectBuyer||campaign!=id||kind!="sponsored"||state!="invited"{t.Fatal("durable invitation binding",e,sponsor,creator,campaign,kind,state)}
 send("POST",base+"/collaboration",seller,body,409)
 response:=`{"id":"`+invite.ID+`","action":"accepted"}`
 send("POST",base+"/collaboration/respond",foreign,response,403)
 send("POST",base+"/collaboration/respond",buyer,response,200)
 if e=db.QueryRow("SELECT state FROM smoke_signals.studio_collaborations WHERE id=$1",invite.ID).Scan(&state);e!=nil||state!="accepted"{t.Fatal("durable creator acceptance",e,state)}
 t.Log("Canonical EOA sponsor, actual Pay merchant, authenticated creator invitation, participant binding and acceptance verified")
}
