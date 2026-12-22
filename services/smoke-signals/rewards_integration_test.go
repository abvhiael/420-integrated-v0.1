//go:build ss04_integration

package smokesignals

import(
 "bytes"
 "context"
 "crypto/ed25519"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "os/exec"
 "strings"
 "strconv"
 "testing"
 "sync/atomic"
 notify "github.com/420integrated/420-integrated/notifications/runtime"
)
func TestSS10RewardSource(t *testing.T){
 ctx:=context.Background();db:=ss04DB(t);a,b:=ss04Profile(t,db,true),ss04Profile(t,db,true);key:=bytes.Repeat([]byte{7},32)
 p:=ss04Publish(t,db,a,ss04Draft(t,db,a,"public","A substantive original public root."))
 if _,e:=prepareReward(ctx,db,a,p.ID,key);e==nil{t.Fatal("default consent bypass")}
 if e:=setRewardConsent(ctx,db,a,true);e!=nil{t.Fatal(e)}
 if _,e:=prepareReward(ctx,db,a,p.ID,key);e==nil{t.Fatal("maturity bypass")}
 if _,e:=db.Exec("UPDATE smoke_signals.publications SET published_at=clock_timestamp()-interval '2 days' WHERE id=$1",p.ID);e!=nil{t.Fatal(e)}
 if _,e:=prepareReward(ctx,db,b,p.ID,key);e==nil{t.Fatal("foreign source")}
 first,e:=prepareReward(ctx,db,a,p.ID,key);if e!=nil||first.Kind!="POST"||!rewardHash.MatchString(first.Evidence){t.Fatal("prepare",first,e)}
 second,e:=prepareReward(ctx,ss04DB(t),a,p.ID,key);if e!=nil||first.Source!=second.Source||first.Evidence!=second.Evidence{t.Fatal("restart/idempotence",second,e)}
 h:=&Handler{db:db,rewards:&RewardConfig{SourceCredential:strings.Repeat("s",40),EvidenceKey:key}}
 call:=func(secret string,want int){r:=httptest.NewRequest("POST","https://source.invalid/api/v1/internal/reward-source",strings.NewReader(`{"source":"`+first.Source+`"}`));r.Header.Set("Content-Type","application/json");if secret!=""{r.Header.Set("Authorization","Bearer "+secret)};w:=httptest.NewRecorder();h.serveRewardSource(w,r);if w.Code!=want{t.Fatal("review source",w.Code,w.Body.String())}}
 call("",403);call(h.rewards.SourceCredential,200)
 if _,e=db.Exec("UPDATE smoke_signals.publications SET parts=ARRAY['Revised substantive source'],revision=revision+1 WHERE id=$1",p.ID);e!=nil{t.Fatal(e)}
 edited,e:=prepareReward(ctx,db,a,p.ID,key);if e!=nil||edited.Source!=first.Source||edited.Evidence==first.Evidence{t.Fatal("revision not bound",edited,e)}
 if e=setRewardConsent(ctx,db,a,false);e!=nil{t.Fatal(e)};call(h.rewards.SourceCredential,403)
 if e=setRewardConsent(ctx,db,a,true);e!=nil{t.Fatal(e)}
 if _,e=db.Exec("UPDATE smoke_signals.publications SET audience='followers' WHERE id=$1",p.ID);e!=nil{t.Fatal(e)};call(h.rewards.SourceCredential,403)
 private:=ss04Publish(t,db,a,ss04Draft(t,db,a,"private","private original"))
 if _,e=db.Exec("UPDATE smoke_signals.publications SET published_at=clock_timestamp()-interval '2 days' WHERE id=$1",private.ID);e!=nil{t.Fatal(e)}
 if _,e=prepareReward(ctx,db,a,private.ID,key);e==nil{t.Fatal("private contribution")}
}
func ss10Cast(t *testing.T,args ...string)string{t.Helper();cmd:=exec.Command("cast",args...);out,e:=cmd.CombinedOutput();if e!=nil{t.Fatalf("local fixture cast %v: %s",e,out)};return strings.TrimSpace(string(out))}
func TestSS10ActualChainProjectionAndNotices(t *testing.T){
 ctx:=context.Background();db:=ss04DB(t);subject,other:=ss04Profile(t,db,true),ss04Profile(t,db,true)
 fixture,rpcURL,devKey:=os.Getenv("SS10_FIXTURE"),os.Getenv("SS10_ANVIL_RPC"),os.Getenv("SS10_TEST_KEY");if !rewardAddress.MatchString(strings.ToLower(fixture))||rpcURL!="http://127.0.0.1:8545"||devKey==""{t.Fatal("isolated Anvil fixture required")}
 fixture=strings.ToLower(fixture)
 getter:=func(name string)string{return strings.ToLower(ss10Cast(t,"call","--rpc-url",rpcURL,fixture,name+"()(address)"))}
 cfg:=RewardConfig{ChainID:"0x7a69",Registry:getter("registry"),Campaigns:getter("campaigns"),Pool:getter("pool"),Distributor:getter("distributor"),Admission:getter("gate"),Adapter:getter("adapter"),DeploymentBlock:"0x0",HistoryManifest:strings.ToLower(ss10Cast(t,"call","--rpc-url",rpcURL,fixture,"manifest()(bytes32)")),ApprovalManifest:"0x"+strings.Repeat("f",64),Explorer:"https://explorer.example.invalid",EvidenceKey:bytes.Repeat([]byte{7},32),SourceCredential:strings.Repeat("r",40),CodeSHA256:map[string]string{}}
 proxy:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  q,e:=http.NewRequestWithContext(r.Context(),"POST",rpcURL,r.Body);if e!=nil{w.WriteHeader(500);return};q.Header.Set("Content-Type","application/json");resp,e:=http.DefaultClient.Do(q);if e!=nil{w.WriteHeader(502);return};defer resp.Body.Close();w.WriteHeader(resp.StatusCode);_,_=io.Copy(w,resp.Body)
 }));defer proxy.Close();cfg.RPC=proxy.URL;cfg.client=proxy.Client()
 g,e:=cfg.block(ctx,"0x0");if e!=nil{t.Fatal(e)};cfg.GenesisHash=g.Hash
 for _,address:=range []string{cfg.Registry,cfg.Campaigns,cfg.Pool,cfg.Distributor,cfg.Admission,cfg.Adapter}{var code string;if e=cfg.rpc(ctx,"eth_getCode",[]any{address,"latest"},&code);e!=nil{t.Fatal(e)};b,e:=hex.DecodeString(code[2:]);if e!=nil||len(b)==0{t.Fatal("empty code",e)};hash:=sha256.Sum256(b);cfg.CodeSHA256[address]=hex.EncodeToString(hash[:])}
 h:=&Handler{db:db};if e=h.ConfigureRewards(cfg);e!=nil{t.Fatal(e)};h.rewards.client=proxy.Client()
 if e=setRewardConsent(ctx,db,subject,true);e!=nil{t.Fatal(e)}
 p:=ss04Publish(t,db,subject,ss04Draft(t,db,subject,"public","This verified publication is connected to the actual local EVM."))
 if _,e=db.Exec("UPDATE smoke_signals.publications SET published_at=clock_timestamp()-interval '2 days' WHERE id=$1",p.ID);e!=nil{t.Fatal(e)}
 source,e:=prepareReward(ctx,db,subject,p.ID,cfg.EvidenceKey);if e!=nil{t.Fatal(e)}
 send:=func(sig string,args ...string){v:=append([]string{"send","--rpc-url",rpcURL,"--private-key",devKey,fixture,sig},args...);ss10Cast(t,v...);ss10Cast(t,"rpc","--rpc-url",rpcURL,"anvil_mine","0x45")}
 // Real local contracts, actual source key/evidence from the PostgreSQL
 // publication, separate fixture reviewer and beneficiary authority.
 send("submit(bytes32,bytes32,uint64)",source.Source,source.Evidence,strconv.FormatInt(source.PublishedAt,10))
 history,e:=h.rewardHistory(ctx,subject);if e!=nil||len(history)!=1||history[0].State!="reserved"||history[0].Publication!=p.ID||history[0].Amount!="1000000000000000"||history[0].Beneficiary!=fixture{t.Fatal("canonical reserved projection",history,e)}
 if foreign,e:=h.rewardHistory(ctx,other);e!=nil||len(foreign)!=0{t.Fatal("foreign history",foreign,e)}
 view,e:=h.rewards.campaignProjection(ctx,history[0].Campaign);if e!=nil||view.Reserved!="1000000000000000"||view.Paid!="0"||view.Funded!="50000000000000000"{t.Fatal("campaign accounting",view,e)}
 sourceKey,ownerKey,providerKey:=strings.Repeat("s",40),strings.Repeat("o",40),strings.Repeat("p",40);var owner http.Handler
 ownerPub,ownerPriv,_:=ed25519.GenerateKey(nil);providerPub,providerPriv,_:=ed25519.GenerateKey(nil)
 var providerCalls atomic.Int32
 tls:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 switch r.URL.Path{
 case "/source":h.serveNotificationSource(w,r)
 case "/owner":owner.ServeHTTP(w,r)
 case "/provider":
  raw,_:=io.ReadAll(r.Body);var p struct{Key string `json:"idempotencyKey"`;Recipient string `json:"recipient"`;Channel string `json:"channel"`;Template string `json:"template"`}
  if r.Header.Get("Authorization")!="Bearer "+providerKey||json.Unmarshal(raw,&p)!=nil||p.Recipient!=subject||p.Template!="private_update"||bytes.Contains(raw,[]byte(fixture))||bytes.Contains(raw,[]byte(history[0].Amount)){t.Error("notification privacy");w.WriteHeader(400);return}
  providerCalls.Add(1);sig:=ed25519.Sign(providerPriv,append(raw,[]byte("\ndelivered")...));_=json.NewEncoder(w).Encode(map[string]any{"idempotencyKey":p.Key,"status":"delivered","signature":sig})
 default:w.WriteHeader(404)
 }
 }));defer tls.Close()
 owner,e=notify.NewSmokeNoticeHandler(notify.SmokeNoticeConfig{Credential:ownerKey,SourceURL:tls.URL+"/source",SourceCredential:sourceKey,ProviderURL:tls.URL+"/provider",ProviderCredential:providerKey,SigningSeed:ownerPriv.Seed(),ProviderReceiptKey:providerPub},tls.Client());if e!=nil{t.Fatal(e)}
 client,e:=notify.NewSmokeNoticeClient(tls.URL+"/owner",ownerKey,ownerPub,tls.Client());if e!=nil{t.Fatal(e)}
 h.noticeDelivery=&NoticeDeliveryConfig{SourceCredential:sourceKey,client:client}
 for _,channel:=range []string{"email","push"}{if e=setRewardNoticePreference(ctx,db,subject,channel,true);e!=nil{t.Fatal(e)}}
 if e=h.captureRewardNotices(ctx,subject,history);e!=nil{t.Fatal(e)}
 if e=h.captureRewardNotices(ctx,subject,history);e!=nil{t.Fatal(e)}
 var count int;if e=db.QueryRow("SELECT count(*) FROM smoke_signals.reward_notice_events WHERE subject=$1",subject).Scan(&count);e!=nil||count!=1{t.Fatal("notice dedup",count,e)}
 if e=setRewardNoticePreference(ctx,db,subject,"push",false);e!=nil{t.Fatal(e)}
 if e=h.RunRewardNoticeDelivery(ctx);e!=nil||providerCalls.Load()!=1{t.Fatal("canonical reserve notice",providerCalls.Load(),e)}
 send("claim()")
 h.db=ss04DB(t);history,e=h.rewardHistory(ctx,subject);if e!=nil||len(history)!=1||history[0].State!="paid"||!rewardHash.MatchString(history[0].PaymentTx){t.Fatal("paid recovery",history,e)}
 view,e=h.rewards.campaignProjection(ctx,history[0].Campaign);if e!=nil||view.Reserved!="0"||view.Paid!="1000000000000000"||view.Funded!="49000000000000000"{t.Fatal("paid accounting",view,e)}
 if e=h.captureRewardNotices(ctx,subject,history);e!=nil{t.Fatal(e)}
 if e=h.RunRewardNoticeDelivery(ctx);e!=nil||providerCalls.Load()!=2{t.Fatal("canonical paid notice",providerCalls.Load(),e)}
}
