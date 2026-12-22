//go:build account420_integration

package account

import(
 "bytes"
 "context"
 "encoding/json"
 "crypto/x509"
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

func TestSS12ActualCommerceHTTP(t *testing.T){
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
 if r:=send("PUT",base+"/business",foreign,`{"merchant":"`+reg.Merchant+`","label":"Impersonator"}`,403);r.Code!=403{t.Fatal("merchant impersonation")}
 send("PUT",base+"/business",seller,`{"merchant":"`+reg.Merchant+`","label":"Independent creator"}`,200)
 type offerResult struct{ID string};var sub,tip,premium offerResult
 parse(send("POST",base+"/offer",seller,`{"kind":"subscription","title":"30 day membership","price":"10000000000000000"}`,200),&sub)
 parse(send("POST",base+"/offer",seller,`{"kind":"tip","title":"Creator tip","price":"1000000000000000"}`,200),&tip)
 parse(send("POST",base+"/premium",seller,`{"offer":"`+sub.ID+`","title":"Subscriber article","body":"Private membership body, never organic"}`,200),&premium)
 get(base+"/premium/"+premium.ID,nil,401);get(base+"/premium/"+premium.ID,buyer,403);get(base+"/premium/"+premium.ID,foreign,403)
 get(base+"/premium/"+premium.ID,seller,200)
 raw=get(base+"/commerce",buyer,200).Body.String();if !strings.Contains(raw,"Subscriber article")||strings.Contains(raw,"Private membership body")||strings.Contains(raw,subjectSeller)||strings.Contains(raw,subjectBuyer){t.Fatal("catalog or privacy",raw)}
 get("/api/v1/signals/"+premium.ID,buyer,404)
 if r:=call("POST",base+"/order",buyer,`{"offer":"`+sub.ID+`"}`,"https://evil.example.org");r.Code!=401{t.Fatal("cross-origin purchase",r.Code)}
 type orderResult struct{Order string};var order orderResult
 parse(send("POST",base+"/order",buyer,`{"offer":"`+sub.ID+`"}`,200),&order)
 intent:=func(cookie *http.Cookie,action,id string,want int)ss.CommerceIntent{var v ss.CommerceIntent;r:=send("POST",base+"/transaction-intent",cookie,`{"order":"`+id+`","action":"`+action+`"}`,want);if want==200{parse(r,&v)};return v}
 intent(foreign,"invoice",order.Order,403);intent(buyer,"invoice",order.Order,403);intent(buyer,"checkout",order.Order,403)
 sendIntent(intent(seller,"invoice",order.Order,200),walletSeller)
 intent(foreign,"checkout",order.Order,403);get(base+"/premium/"+premium.ID,buyer,403)
 sendIntent(intent(buyer,"checkout",order.Order,200),walletBuyer)
 r:=get(base+"/premium/"+premium.ID,buyer,200);if !strings.Contains(r.Body.String(),"Private membership body"){t.Fatal("paid subscriber denied")}
 get(base+"/premium/"+premium.ID,foreign,403);intent(buyer,"refund",order.Order,403);intent(foreign,"refund",order.Order,403)
 var history struct{Available bool;History []ss.CommerceState;GrossKief string `json:"grossKief"`;NetDeliveredKief string `json:"netDeliveredKief"`}
 parse(get(base+"/commerce",seller,200),&history)
 if !history.Available||len(history.History)!=1||history.History[0].State!="paid"||history.GrossKief!="10000000000000000"||history.NetDeliveredKief!=history.GrossKief{t.Fatal("canonical seller earnings",history)}
 // Cancellation is an explicit no-renewal setting; the already earned
 // term survives until expiry/refund. No app wallet custody.
 send("POST",base+"/cancel",buyer,`{"order":"`+order.Order+`"}`,200);get(base+"/premium/"+premium.ID,buyer,200)
 // Verify real 420Pay merchant funded refund, not a local boolean or balance.
 sendIntent(intent(seller,"refund",order.Order,200),walletSeller)
 get(base+"/premium/"+premium.ID,buyer,403)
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
 outage.Store(true);get(base+"/premium/"+premium.ID,buyer,503);get(base,buyer,200);get("/api/v1/feed/latest",buyer,200);get(base+"/export",buyer,200)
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
