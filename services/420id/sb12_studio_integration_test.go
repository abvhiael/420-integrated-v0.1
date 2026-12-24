//go:build account420_integration

package account
import(
 "bytes"
 "context"
 "database/sql"
 "fmt"
 "crypto/sha256"
 "crypto/x509"
 "encoding/json"
 "image"
 "image/png"
 "io"
 "net/http"
 "net/http/httptest"
 "net/url"
 "os"
 "os/exec"
 "path/filepath"
 "strconv"
 "strings"
 "sync/atomic"
 "testing"
 "time"
 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
 sb "github.com/420integrated/420-integrated/services/shutterbud"
)
func TestSB12ActualStudioAndCommerce(t *testing.T){
 ctx:=context.Background();db:=sessionDB(t)
 admin,e:=sql.Open("postgres",os.Getenv("SB03_OPERATOR_DSN"));if e!=nil{t.Fatal(e)};defer admin.Close()
 runtime,e:=sql.Open("postgres",os.Getenv("SB03_RUNTIME_DSN"));if e!=nil{t.Fatal(e)};defer runtime.Close()
 if _,e=admin.Exec("CREATE SCHEMA IF NOT EXISTS shutterbud");e!=nil{t.Fatal(e)}
 if _,e=admin.Exec("CREATE TABLE shutterbud.schema_versions(version integer PRIMARY KEY CHECK(version>0),sha256 text NOT NULL CHECK(sha256 ~ '^[0-9a-f]{64}$'),applied_at timestamptz NOT NULL DEFAULT clock_timestamp())");e!=nil{t.Fatal(e)}
 for i,path:=range []string{"schema.sql","migrations/002_social.sql","migrations/003_publishing.sql","migrations/004_visual.sql","migrations/005_canonical_media.sql","migrations/006_social_experience.sql","migrations/007_creator_rewards.sql","migrations/008_sponsored_attention.sql"}{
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

 // Disposable EVM only: authentic app SSO, real payment contracts and a
 // fixture-installed association with independently held local EOA accounts.
 seller,subjectSeller:=signIn(emails[0],uid1);buyer,subjectBuyer:=signIn(emails[1],uid2);foreign,subjectForeign:=signIn(emails[2],uid3)
 const base="/api/v1/studio"
 get(base,nil,401)
 if _,e=runtime.Exec("UPDATE shutterbud.studio_orders SET amount=1");e==nil{t.Fatal("runtime can modify immutable order terms")}
 if _,e=runtime.Exec("DELETE FROM shutterbud.studio_orders");e==nil{t.Fatal("runtime can delete commercial history")}
 a4,s4:=signIn(emails[3],uid4);a5,s5:=signIn(emails[4],uid5);a6,s6:=signIn(emails[5],uid6)
 var photo bytes.Buffer;if e=png.Encode(&photo,image.NewRGBA(image.Rect(0,0,40,40)));e!=nil{t.Fatal(e)}
 command:=func(c *http.Cookie,route,action string,fields map[string]any,want int)string{t.Helper();id,_:=newID();in:=map[string]any{"commandId":id,"action":action};for k,v:=range fields{in[k]=v};raw,_:=json.Marshal(in);send("POST",route,c,string(raw),want);return id}
 pub:="/api/v1/publishing/"
 rev:=func(c *http.Cookie,id string)int64{t.Helper();var v struct{Revision int64};if e:=json.Unmarshal(get(pub+"posts/"+id,c,200).Body.Bytes(),&v);e!=nil||v.Revision<1{t.Fatal("publication revision",e,v)};return v.Revision}
 makePhoto:=func(c *http.Cookie,aud string)string{t.Helper();id:=command(c,pub+"commands","create",map[string]any{"audience":aud,"caption":"Studio photograph"},200)
  req:=httptest.NewRequest("PUT",sb.Origin+pub+"posts/"+id+"/image/1",bytes.NewReader(photo.Bytes()));req.Header.Set("Content-Type","image/png");req.Header.Set("If-Match",strconv.FormatInt(rev(c,id),10));req.Header.Set("Origin",sb.Origin);req.AddCookie(c);w:=httptest.NewRecorder();h.ServeHTTP(w,req);if w.Code!=200{t.Fatal("upload",w.Code,w.Body.String())};command(c,pub+"commands","alt",map[string]any{"post":id,"revision":rev(c,id),"slot":1,"alt":"Test photograph"},200);return id}
 organic:=makePhoto(seller,"public")
 command(seller,pub+"commands","publish",map[string]any{"post":organic,"revision":rev(seller,organic)},200)
 paid:=makePhoto(seller,"public")
 send("POST",base+"/disclosure",buyer,"{\"id\":\""+paid+"\",\"kind\":\"post\",\"label\":\"Untrusted\"}",403)
 send("POST",base+"/disclosure",seller,"{\"id\":\""+paid+"\",\"kind\":\"post\",\"label\":\"Fixture sponsor\"}",200)
 send("POST",base+"/disclosure",seller,"{\"id\":\""+paid+"\",\"kind\":\"post\",\"label\":\"Altered\"}",403)
 command(buyer,base+"/schedule","schedule",map[string]any{"post":paid,"revision":rev(seller,paid),"scheduledAt":time.Now().Add(time.Hour).UTC().Format(time.RFC3339)},404)
 command(seller,base+"/schedule","schedule",map[string]any{"post":paid,"revision":rev(seller,paid),"scheduledAt":time.Now().Add(time.Hour).UTC().Format(time.RFC3339)},200)
 var scheduled sb.StudioDashboard;if e=json.Unmarshal(get(base,seller,200).Body.Bytes(),&scheduled);e!=nil||scheduled.Scheduled!=1{t.Fatal("schedule projection",scheduled,e)}
 if _,e=admin.Exec("UPDATE shutterbud.posts SET scheduled_at=clock_timestamp()-interval '1 minute' WHERE id=$1",paid);e!=nil{t.Fatal(e)};if e=h.RunDue(ctx);e!=nil{t.Fatal(e)}
 if !strings.Contains(get(pub+"posts/"+paid,buyer,200).Body.String(),"\"sponsorship\":\"Fixture sponsor\""){t.Fatal("disclosure missing")}
 send("POST",base+"/disclosure",seller,"{\"id\":\""+paid+"\",\"kind\":\"post\",\"label\":\"Altered\"}",403)
 for _,viewer:=range []*http.Cookie{buyer,foreign,a4,a5,a6}{command(viewer,pub+"commands","like",map[string]any{"post":organic},200);command(viewer,pub+"commands","comment",map[string]any{"post":organic,"body":"Private commenter identity must not export"},200);command(viewer,pub+"commands","like",map[string]any{"post":paid},200)}
 command(seller,pub+"commands","like",map[string]any{"post":organic},200)
 var dash sb.StudioDashboard;if e=json.Unmarshal(get(base,seller,200).Body.Bytes(),&dash);e!=nil{t.Fatal(e)}
 var found,disclosed bool;for _,p:=range dash.Publications{if p.ID==organic{found=p.Likes!=nil&&*p.Likes==5&&p.Comments!=nil&&*p.Comments==5};if p.ID==paid{disclosed=p.Sponsorship=="Fixture sponsor"&&p.Likes==nil}}
 if !found||!disclosed||dash.EngagedAudience==nil||*dash.EngagedAudience!=5||dash.Published!=2{t.Fatal("organic analytics",dash)}
 if strings.Contains(get(base,buyer,200).Body.String(),organic){t.Fatal("foreign creator dashboard leaked")}
 csv:=get(base+"/export",seller,200);if !strings.HasPrefix(csv.Header().Get("Content-Type"),"text/csv")||!strings.Contains(csv.Body.String(),organic)||!strings.Contains(csv.Body.String(),",5,5,"){t.Fatal("CSV projection",csv.Body.String())};for _,private:=range []string{subjectBuyer,subjectForeign,s4,s5,s6,"Private commenter identity","Fixture sponsor"}{if strings.Contains(csv.Body.String(),private){t.Fatal("CSV privacy leak",private)}}
 send("POST","/api/v1/social/commands",seller,"{\"action\":\"block\",\"handle\":\"sb_"+strings.ReplaceAll(uid6,"-","")[:20]+"\"}",200)
 if e=json.Unmarshal(get(base,seller,200).Body.Bytes(),&dash);e!=nil{t.Fatal(e)};for _,p:=range dash.Publications{if p.ID==organic&&(p.Likes!=nil||p.Comments!=nil){t.Fatal("small cohort not suppressed",p)}};if dash.EngagedAudience!=nil{t.Fatal("small audience not suppressed")}
 
 raw:=get(base+"/commerce",buyer,200).Body.String();if !strings.Contains(raw,`"available":false`){t.Fatal("unconfigured commerce")}
 rpcURL:=os.Getenv("SB12_ANVIL_RPC");if rpcURL!="http://127.0.0.1:8545"{t.Fatal("local chain only")}
 cast:=func(args ...string)string{t.Helper();v,e:=exec.Command("cast",args...).CombinedOutput();if e!=nil{t.Fatalf("cast %v: %s (%v)",args,v,e)};return strings.TrimSpace(string(v))}
 mine:=func(){cast("rpc","--rpc-url",rpcURL,"anvil_mine","0x45","0x0")}
 var wallets []string;if e=json.Unmarshal([]byte(cast("rpc","--rpc-url",rpcURL,"eth_accounts")),&wallets);e!=nil||len(wallets)<4{t.Fatal("accounts",e)}
 walletSeller,walletBuyer,walletForeign:=strings.ToLower(wallets[1]),strings.ToLower(wallets[2]),strings.ToLower(wallets[3])
 for _,v:=range []struct{s,w string}{{subjectSeller,walletSeller},{subjectBuyer,walletBuyer},{subjectForeign,walletForeign}}{
  var account string;if e=db.QueryRow("SELECT account_id::text FROM account420.app_subjects WHERE subject_id=$1 AND app_id=$2",v.s,sb.AppID).Scan(&account);e!=nil{t.Fatal(e)}
  id,_:=newID();if _,e=db.Exec("INSERT INTO account420.wallet_links(id,account_id,chain_id,wallet_address,kind) VALUES($1,$2,31337,$3,'eoa')",id,account,v.w);e!=nil{t.Fatal(e)}
 }
 var cfg sb.CommerceConfig;data,e:=os.ReadFile(os.Getenv("SB12_DEPLOYMENT"));if e!=nil||json.Unmarshal(data,&cfg)!=nil{t.Fatal("actual deployment manifest",e)}
 var outage atomic.Bool
 proxy:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if outage.Load(){w.WriteHeader(503);return}
  req,e:=http.NewRequestWithContext(r.Context(),"POST",rpcURL,r.Body);if e!=nil{w.WriteHeader(500);return};req.Header.Set("Content-Type","application/json")
  response,e:=http.DefaultClient.Do(req);if e!=nil{w.WriteHeader(502);return};defer response.Body.Close();w.WriteHeader(response.StatusCode);_,_=io.Copy(w,response.Body)
 }));defer proxy.Close();roots:=x509.NewCertPool();roots.AddCert(proxy.Certificate());cfg.RPC=proxy.URL;cfg.Identity=binding
 if e=h.ConfigureCommerceWithRoots(cfg,roots);e!=nil{t.Fatal("configuration",e)}
 parse:=func(r *httptest.ResponseRecorder,out any){t.Helper();if e=json.Unmarshal(r.Body.Bytes(),out);e!=nil{t.Fatal("decode",e,r.Body.String())}}
 sendIntent:=func(v sb.CommerceIntent,from string){
  t.Helper();if v.From!=from||v.ChainID!="0x7a69"||v.To==""||v.Data==""{t.Fatal("wrong Wallet intent",v)}
  cast("send","--rpc-url",rpcURL,"--unlocked","--from",from,v.To,"--data",v.Data,"--value",v.Value);mine()
 }
 var reg struct{Merchant string;Intent sb.CommerceIntent};parse(send("POST",base+"/merchant-intent",seller,"",200),&reg);sendIntent(reg.Intent,walletSeller)
 if r:=send("PUT",base+"/business",foreign,`{"merchant":"`+reg.Merchant+`","label":"Impersonator"}`,403);r.Code!=403{t.Fatal("merchant impersonation")}
 send("PUT",base+"/business",seller,`{"merchant":"`+reg.Merchant+`","label":"Independent creator"}`,200)
 type offerResult struct{ID string};var sub,tip,premium offerResult
 parse(send("POST",base+"/offer",seller,`{"kind":"subscription","title":"30 day membership","price":"10000000000000000"}`,200),&sub)
 parse(send("POST",base+"/offer",seller,`{"kind":"tip","title":"Creator tip","price":"1000000000000000"}`,200),&tip)
 parse(send("POST",base+"/premium",seller,`{"offer":"`+sub.ID+`","title":"Subscriber article","body":"Private membership body, never organic"}`,200),&premium)
 get(base+"/premium/"+premium.ID,nil,401);get(base+"/premium/"+premium.ID,buyer,403);get(base+"/premium/"+premium.ID,foreign,403)
 get(base+"/premium/"+premium.ID,seller,200)
 uploadPremium:=func(c *http.Cookie,want int){t.Helper();req:=httptest.NewRequest("PUT",sb.Origin+base+"/premium-image/"+premium.ID,bytes.NewReader(photo.Bytes()));req.Header.Set("Content-Type","image/png");req.Header.Set("Origin",sb.Origin);req.AddCookie(c);w:=httptest.NewRecorder();h.ServeHTTP(w,req);if w.Code!=want{t.Fatal("premium upload",w.Code,w.Body.String())}}
 uploadPremium(foreign,403);uploadPremium(seller,200);get(base+"/premium-image/"+premium.ID,buyer,403);get(base+"/premium-image/"+premium.ID,foreign,403);if w:=get(base+"/premium-image/"+premium.ID,seller,200);w.Header().Get("Content-Type")!="image/png"{t.Fatal("premium mime")}
 
 raw=get(base+"/commerce",buyer,200).Body.String();if !strings.Contains(raw,"Subscriber article")||strings.Contains(raw,"Private membership body")||strings.Contains(raw,subjectSeller)||strings.Contains(raw,subjectBuyer){t.Fatal("catalog or privacy",raw)}
 get("/api/v1/publishing/posts/"+premium.ID,buyer,404)
 if r:=call("POST",base+"/order",buyer,`{"offer":"`+sub.ID+`"}`,"https://evil.example.org");r.Code!=401{t.Fatal("cross-origin purchase",r.Code)}
 type orderResult struct{Order string};var order orderResult
 parse(send("POST",base+"/order",buyer,`{"offer":"`+sub.ID+`"}`,200),&order)
 intent:=func(cookie *http.Cookie,action,id string,want int)sb.CommerceIntent{var v sb.CommerceIntent;r:=send("POST",base+"/transaction-intent",cookie,`{"order":"`+id+`","action":"`+action+`"}`,want);if want==200{parse(r,&v)};return v}
 intent(foreign,"invoice",order.Order,403);intent(buyer,"invoice",order.Order,403);intent(buyer,"checkout",order.Order,403)
 sendIntent(intent(seller,"invoice",order.Order,200),walletSeller)
 intent(foreign,"checkout",order.Order,403);get(base+"/premium/"+premium.ID,buyer,403)
 sendIntent(intent(buyer,"checkout",order.Order,200),walletBuyer)
 r:=get(base+"/premium/"+premium.ID,buyer,200);if !strings.Contains(r.Body.String(),"Private membership body"){t.Fatal("paid subscriber denied")};w:=get(base+"/premium-image/"+premium.ID,buyer,200);if _,e=png.Decode(w.Body);e!=nil{t.Fatal("paid premium image",e)}
 server:=httptest.NewTLSServer(h);defer server.Close()
 root,e:=filepath.Abs("../../");if e!=nil{t.Fatal(e)}
 browser:=exec.Command("python3",filepath.Join(root,"shutterbud/qualification/sb12-browser.py"))
 browser.Env=append(os.Environ(),"SB12_BROWSER_ENDPOINT="+strings.TrimPrefix(server.URL,"https://"),"SB12_BROWSER_COOKIE_NAME="+gateway.CookieSession,"SB12_BROWSER_SELLER="+seller.Value,"SB12_BROWSER_BUYER="+buyer.Value,"SB12_BROWSER_FOREIGN="+foreign.Value)
 browser.Stdout=os.Stdout;browser.Stderr=os.Stderr;if e=browser.Run();e!=nil{t.Fatal("studio browser",e)}
 get(base+"/premium/"+premium.ID,foreign,403);intent(buyer,"refund",order.Order,403);intent(foreign,"refund",order.Order,403)
 var history struct{Available bool;History []sb.CommerceState;GrossKief string `json:"grossKief"`;NetDeliveredKief string `json:"netDeliveredKief"`}
 parse(get(base+"/commerce",seller,200),&history)
 if !history.Available||len(history.History)!=1||history.History[0].State!="paid"||history.GrossKief!="10000000000000000"||history.NetDeliveredKief!=history.GrossKief{t.Fatal("canonical seller earnings",history)}
 // Cancellation is an explicit no-renewal setting; the already earned
 // term survives until expiry/refund. No app wallet custody.
 send("POST",base+"/cancel",buyer,`{"order":"`+order.Order+`"}`,200);get(base+"/premium/"+premium.ID,buyer,200)
 // Verify real 420Pay merchant funded refund, not a local boolean or balance.
 sendIntent(intent(seller,"refund",order.Order,200),walletSeller)
 get(base+"/premium/"+premium.ID,buyer,403);get(base+"/premium-image/"+premium.ID,buyer,403)
 parse(get(base+"/commerce",seller,200),&history);if !history.Available||history.NetDeliveredKief!="0"||history.History[0].State!="refunded"{t.Fatal("delivered refund reconciliation",history)}
 // Tip and subscription remain different products: a paid tip grants
 // no premium access and is a canonical commercial receipt.
 var tipOrder orderResult;parse(send("POST",base+"/order",buyer,`{"offer":"`+tip.ID+`"}`,200),&tipOrder)
 sendIntent(intent(seller,"invoice",tipOrder.Order,200),walletSeller);sendIntent(intent(buyer,"checkout",tipOrder.Order,200),walletBuyer)
 get(base+"/premium/"+premium.ID,buyer,403)
 parse(get(base+"/commerce",seller,200),&history);if !history.Available||len(history.History)!=2||history.NetDeliveredKief!="1000000000000000"{t.Fatal("tip reconciliation",history)}
 // A new subscription can be purchased after explicitly cancelling the
 // previous order. Real finalized state remains authoritative after restart.
 var renewed orderResult;parse(send("POST",base+"/order",buyer,`{"offer":"`+sub.ID+`"}`,200),&renewed)
 sendIntent(intent(seller,"invoice",renewed.Order,200),walletSeller);sendIntent(intent(buyer,"checkout",renewed.Order,200),walletBuyer)
 get(base+"/premium/"+premium.ID,buyer,200)
 outage.Store(true);get(base+"/premium/"+premium.ID,buyer,503);get(base,buyer,200);get("/api/v1/experience/feed?mode=latest",buyer,200);get(base+"/export",buyer,200)
 outage.Store(false);get(base+"/premium/"+premium.ID,buyer,200)
 // On the disposable chain, move past the actual paid 30-day term.
 // Finalized history must show expiry; stale/future clock protection also
 // denies paid access rather than accepting the artificially advanced clock.
 cast("rpc","--rpc-url",rpcURL,"evm_increaseTime","0x289980");cast("rpc","--rpc-url",rpcURL,"evm_mine");mine()
 parse(get(base+"/commerce",seller,200),&history);expired:=false;for _,v:=range history.History{if v.ID==renewed.Order&&v.State=="expired"{expired=true}}
 if !history.Available||!expired{t.Fatal("subscription term did not expire",history)}
 if r:=call("GET",base+"/premium/"+premium.ID,buyer,"","");r.Code==200||strings.Contains(r.Body.String(),"Private membership body"){t.Fatal("expired access leaked")}
 send("POST",base+"/withdraw-premium",seller,`{"id":"`+premium.ID+`"}`,200);get(base+"/premium/"+premium.ID,buyer,403)
 export:=get(base+"/export",seller,200).Body.String();for _,secret:=range []string{subjectSeller,subjectBuyer,walletSeller,walletBuyer,"Private membership body"}{if strings.Contains(export,secret){t.Fatal("analytics export leak")}}
}
