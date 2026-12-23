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
 "path/filepath"
 "math/big"
 "time"
 idxapi "github.com/420integrated/420-integrated/indexer/api"
 idxstore "github.com/420integrated/420-integrated/indexer/store"
 idxmodel "github.com/420integrated/420-integrated/indexer/model"
 exapi "github.com/420integrated/420-integrated/explorer/api"
 exclient "github.com/420integrated/420-integrated/explorer/indexerclient"
 exsvc "github.com/420integrated/420-integrated/explorer/service"

 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
 ss "github.com/420integrated/420-integrated/services/smoke-signals"
)

func TestSS15ActualPayDisputeAndProjectionHTTP(t *testing.T){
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
 var tip struct{ID string};parse(send("POST",base+"/offer",seller,`{"kind":"tip","title":"Creator tip","price":"1000000000000000"}`,200),&tip)
 var order struct{Order string};parse(send("POST",base+"/order",buyer,`{"offer":"`+tip.ID+`"}`,200),&order)
 intent:=func(cookie *http.Cookie,action string)ss.CommerceIntent{var v ss.CommerceIntent;parse(send("POST",base+"/transaction-intent",cookie,`{"order":"`+order.Order+`","action":"`+action+`"}`,200),&v);return v}
 sendIntent(intent(seller,"invoice"),walletSeller);sendIntent(intent(buyer,"checkout"),walletBuyer)
 var history struct{History []ss.CommerceState};parse(get(base+"/commerce",buyer,200),&history)
 if len(history.History)!=1||history.History[0].State!="paid"{t.Fatal("paid canonical order required",history)}
 paid:=history.History[0];if paid.Transaction==""||paid.Payment==""{t.Fatal("missing canonical transaction")}
 // Rebuild actual durable Indexer receipt projection from canonical RPC data.
 var receipt struct{TransactionHash,BlockHash,BlockNumber,Status,TransactionIndex,GasUsed,EffectiveGasPrice string}
 if e=json.Unmarshal([]byte(cast("rpc","--rpc-url",rpcURL,"eth_getTransactionReceipt",paid.Transaction)),&receipt);e!=nil{t.Fatal(e)}
 n:=func(s string)uint64{t.Helper();v,ok:=new(big.Int).SetString(strings.TrimPrefix(s,"0x"),16);if !ok||!v.IsUint64(){t.Fatal("invalid quantity",s)};return v.Uint64()}
 var tx struct{Hash,From,To,Input,Value string};if e=json.Unmarshal([]byte(cast("rpc","--rpc-url",rpcURL,"eth_getTransactionByHash",paid.Transaction)),&tx);e!=nil{t.Fatal(e)}
 var block struct{Hash,ParentHash,Timestamp string};if e=json.Unmarshal([]byte(cast("rpc","--rpc-url",rpcURL,"eth_getBlockByNumber",receipt.BlockNumber,"false")),&block);e!=nil{t.Fatal(e)}
 val,ok:=new(big.Int).SetString(strings.TrimPrefix(tx.Value,"0x"),16);if !ok{t.Fatal("value")}
 gasPrice,ok:=new(big.Int).SetString(strings.TrimPrefix(receipt.EffectiveGasPrice,"0x"),16);if !ok{t.Fatal("gas price")}
 height,index:=n(receipt.BlockNumber),n(receipt.TransactionIndex)
 path:=filepath.Join(t.TempDir(),"indexer.json");storeIndex,e:=idxstore.NewFileStore(path);if e!=nil{t.Fatal(e)}
 if e=storeIndex.PutBundle(idxmodel.BlockRecord{ChainID:31337,Number:height,Hash:block.Hash,ParentHash:block.ParentHash,Timestamp:n(block.Timestamp),Finality:idxmodel.FinalityFinalized,SchemaVersion:"1"},[]idxmodel.TransactionRecord{{ChainID:31337,BlockNumber:height,BlockHash:block.Hash,Hash:tx.Hash,Index:index,From:tx.From,To:tx.To,ValueWei:val.String(),Input:tx.Input}},[]idxmodel.ReceiptRecord{{ChainID:31337,BlockNumber:height,BlockHash:block.Hash,TransactionHash:tx.Hash,TransactionIndex:index,Status:n(receipt.Status),GasUsed:n(receipt.GasUsed),EffectiveGasPriceWei:gasPrice.String(),ActualFeeWei:new(big.Int).Mul(gasPrice,new(big.Int).SetUint64(n(receipt.GasUsed))).String()}},nil);e!=nil{t.Fatal(e)}
 reopened,e:=idxstore.NewFileStore(path);if e!=nil{t.Fatal(e)}
 var indexDown atomic.Bool
 idxHandler:=idxapi.NewServer(idxapi.NewStoreBackend(reopened,nil)).Handler()
 idx:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){if indexDown.Load(){w.WriteHeader(503);return};idxHandler.ServeHTTP(w,r)}));defer idx.Close()
 ic,e:=exclient.NewWithHTTPClient(idx.URL,idx.Client());if e!=nil{t.Fatal(e)};es,e:=exsvc.New(ic,31337,time.Minute);if e!=nil{t.Fatal(e)};ea,e:=exapi.NewServer(es);if e!=nil{t.Fatal(e)}
 explorer:=httptest.NewTLSServer(ea.Handler());defer explorer.Close()
 roots.AddCert(idx.Certificate());roots.AddCert(explorer.Certificate())
 var ecosystem struct{ss.EcosystemRegistryConfig;Policy,Rulings string};data,e=os.ReadFile(os.Getenv("SS15_DEPLOYMENT"));if e!=nil||json.Unmarshal(data,&ecosystem)!=nil{t.Fatal("registry fixture",e)}
 ecosystem.RPC=proxy.URL;ecosystem.AppStoreOrigin=idx.URL;ecosystem.IndexerOrigin=idx.URL;ecosystem.ExplorerOrigin=explorer.URL
 if e=h.ConfigureEcosystemRegistryWithRoots(ecosystem.EcosystemRegistryConfig,roots);e!=nil{t.Fatal(e)}
 verifyPath:="/api/v1/ecosystem/transaction?kind=payment&record="+order.Order
 var verification ss.EcosystemTransaction;parse(get(verifyPath,buyer,200),&verification)
 if !verification.CanonicalReceipt||!verification.IndexerVerified||!verification.ExplorerVerified||verification.Hash!=paid.Transaction{t.Fatal("receipt composition",verification)}
 get(verifyPath,foreign,403);indexDown.Store(true);parse(get(verifyPath,buyer,200),&verification);if !verification.CanonicalReceipt||verification.IndexerVerified||verification.ExplorerVerified{t.Fatal("projection outage",verification)};indexDown.Store(false)
 claim,remedy:="0x"+strings.Repeat("11",32),"0x"+strings.Repeat("22",32)
 body:=`{"Order":"`+order.Order+`","ClaimHash":"`+claim+`","RemedyHash":"`+remedy+`"}`
 d:="/api/v1/ecosystem/dispute";send("POST",d,foreign,body,403);var dispute ss.CommerceIntent;parse(send("POST",d,buyer,body,200),&dispute)
 if dispute.To!=ecosystem.ArbitrationCaseRegistry||dispute.Value!="0x0"||!strings.HasPrefix(dispute.Data,"0x9a1a3815"){t.Fatal("unsafe intent",dispute)}
 var opened struct{Logs []struct{Address string;Topics []string}}
 if e=json.Unmarshal([]byte(cast("send","--json","--rpc-url",rpcURL,"--unlocked","--from",walletBuyer,dispute.To,"--data",dispute.Data,"--value",dispute.Value)),&opened);e!=nil{t.Fatal(e)};mine()
 id:="";for _,lg:=range opened.Logs{if strings.EqualFold(lg.Address,dispute.To)&&len(lg.Topics)==4{id=lg.Topics[1]}}
 if id==""{t.Fatal("canonical CaseOpened absent")}
 casePath:=d+"?order="+order.Order+"&case="+id;var cv ss.DisputeCaseView;parse(get(casePath,seller,200),&cv)
 if cv.Case!=id||cv.Payment!=paid.Payment||cv.State!="open"||cv.SettlementAuthority!="420Pay"{t.Fatal("case binding",cv)}
 get(casePath,foreign,403)
 // A ruling never turns SmokeSignals into a refund authority.
 cast("send","--rpc-url",rpcURL,"--unlocked","--from",wallets[0],ecosystem.Rulings,"submitRuling(bytes32,uint32,bytes32,bytes32,bytes32)",id,"1",claim,remedy,claim);mine()
 parse(get(casePath,buyer,200),&cv);if cv.State!="ruled"{t.Fatal("ruling not projected",cv)}
 parse(get(base+"/commerce",buyer,200),&history);if history.History[0].State!="paid"{t.Fatal("local ruling altered settlement")}
 outage.Store(true);get(casePath,buyer,503);get(base,buyer,200);outage.Store(false)
 parse(get(casePath,buyer,200),&cv);if cv.State!="ruled"{t.Fatal("recovery",cv)}
}
