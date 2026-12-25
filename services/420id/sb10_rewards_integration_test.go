//go:build account420_integration && ss07_canonical_fixture

package account
import(
 "bytes"
 "context"
 "crypto/sha256"
 "database/sql"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "os/exec"
 "strings"
 "sync/atomic"
 "testing"
 sb "github.com/420integrated/420-integrated/services/shutterbud"
)
func sb10Cast(t *testing.T,args ...string)string{t.Helper();cmd:=exec.Command("cast",args...);out,e:=cmd.CombinedOutput();if e!=nil{t.Fatalf("local fixture cast %s: %s",args[0],out)};return strings.TrimSpace(string(out))}
func sb10RewardJourney(t *testing.T,h *sb.Handler,admin *sql.DB,call func(string,string,*http.Cookie,string)*httptest.ResponseRecorder,a,b *http.Cookie,post,actor,accountID,wallet string,created int64,photo []byte,rights *atomic.Bool,reopen func()*sb.Handler){
 t.Helper();ctx:=context.Background()
 fixture,rpc,key:=os.Getenv("SB10_FIXTURE"),os.Getenv("SB10_ANVIL_RPC"),os.Getenv("SB10_TEST_KEY")
 if len(fixture)!=42||rpc!="http://127.0.0.1:8545"||key==""{t.Fatal("isolated Anvil fixture required")}
 fixture=strings.ToLower(fixture)
 get:=func(to,signature string)string{return strings.ToLower(sb10Cast(t,"call","--rpc-url",rpc,to,signature))}
 cfg:=sb.RewardConfig{ChainID:"0x7a69",Registry:get(fixture,"registry()(address)"),Campaigns:get(fixture,"campaigns()(address)"),Pool:get(fixture,"pool()(address)"),Distributor:get(fixture,"distributor()(address)"),Admission:get(fixture,"gate()(address)"),Adapter:get(fixture,"adapter()(address)"),Authorization:get(fixture,"auth()(address)"),Capabilities:get(fixture,"caps()(address)"),DeploymentBlock:"0x0",HistoryManifest:get(fixture,"manifest()(bytes32)"),ApprovalManifest:"0x"+strings.Repeat("f",64),Explorer:"https://explorer.example.invalid",EvidenceKey:bytes.Repeat([]byte{7},32),SourceKey:bytes.Repeat([]byte{8},32),SourceCredential:strings.Repeat("r",40),CodeSHA256:map[string]string{}}
 cfg.Verifier=get(cfg.Adapter,"verifier()(address)")
 proxy:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  q,e:=http.NewRequestWithContext(r.Context(),"POST",rpc,r.Body);if e!=nil{w.WriteHeader(500);return};q.Header.Set("Content-Type","application/json");resp,e:=http.DefaultClient.Do(q);if e!=nil{w.WriteHeader(502);return};defer resp.Body.Close();w.WriteHeader(resp.StatusCode);_,_=io.Copy(w,resp.Body)
 }));defer proxy.Close();cfg.RPC=proxy.URL;cfg.HTTP=proxy.Client()
 rpcCall:=func(method string,params ...any)json.RawMessage{t.Helper();raw,_:=json.Marshal(map[string]any{"jsonrpc":"2.0","id":1,"method":method,"params":append([]any{},params...)});res,e:=cfg.HTTP.Post(proxy.URL,"application/json",bytes.NewReader(raw));if e!=nil{t.Fatal(e)};defer res.Body.Close();var env struct{Result json.RawMessage;Error json.RawMessage};if e=json.NewDecoder(res.Body).Decode(&env);e!=nil||len(env.Error)>0{t.Fatal(method,e,string(env.Error))};return env.Result}
 var genesis struct{Hash string};if e:=json.Unmarshal(rpcCall("eth_getBlockByNumber","0x0",false),&genesis);e!=nil{t.Fatal(e)};cfg.GenesisHash=genesis.Hash
 for _,address:=range []string{cfg.Registry,cfg.Campaigns,cfg.Pool,cfg.Distributor,cfg.Admission,cfg.Adapter,cfg.Verifier,cfg.Authorization,cfg.Capabilities}{var code string;if e:=json.Unmarshal(rpcCall("eth_getCode",address,"latest"),&code);e!=nil{t.Fatal(e)};raw,e:=hex.DecodeString(code[2:]);if e!=nil||len(raw)==0{t.Fatal("empty code")};cfg.CodeSHA256[address]=fmt.Sprintf("%x",sha256.Sum256(raw))}
 if e:=h.ConfigureRewards(cfg);e!=nil{t.Fatal(e)}
 const path="/api/v1/rewards"
 want:=func(w *httptest.ResponseRecorder,n int){t.Helper();if w.Code!=n{t.Fatalf("want %d got %d %s",n,w.Code,w.Body.String())}}
 request:=func(c *http.Cookie,n int)*httptest.ResponseRecorder{w:=call("POST",path+"/request",c,fmt.Sprintf("{\"rootKind\":\"post\",\"publication\":%q}",post));want(w,n);return w}
 request(a,403)
 want(call("PUT",path+"/consent",a,`{"enabled":true}`),200);request(a,403)
 if _,e:=admin.Exec("UPDATE shutterbud.posts SET published_at=clock_timestamp()-interval '2 days' WHERE id=$1",post);e!=nil{t.Fatal(e)}
 request(b,403);first:=request(a,200);var out struct{Source,Kind string};if e:=json.Unmarshal(first.Body.Bytes(),&out);e!=nil||out.Kind!="PHOTO"{t.Fatal("source request",e)}
 if request(a,200).Body.String()!=first.Body.String(){t.Fatal("stable request identity changed")}
 // A public community and multiple collections must refer to precisely the
 // original publication request, never a newly issued reward identity.
 group,_:=newID();collection,_:=newID();otherCollection,_:=newID()
 community:=func(c *http.Cookie,action string,fields map[string]any,n int){t.Helper();v:=map[string]any{"community":group,"action":action};for k,x:=range fields{v[k]=x};raw,_:=json.Marshal(v);want(call("POST","/api/v1/communities/commands",c,string(raw)),n)}
 community(a,"create",map[string]any{"title":"Reward provenance gallery","access":"public"},200)
 for _,cid:=range []string{collection,otherCollection}{community(a,"create-collection",map[string]any{"collection":cid,"kind":"film-roll","title":"Same original"},200);community(a,"contribute",map[string]any{"collection":cid,"post":post,"consent":true},200)}
 payload,_:=json.Marshal(map[string]string{"community":group,"post":post})
 for i:=0;i<2;i++{w:=call("POST","/api/v1/communities/reward",a,string(payload));want(w,200);if w.Body.String()!=first.Body.String(){t.Fatal("community minted different source",w.Body.String())}}
 want(call("POST","/api/v1/communities/reward",b,string(payload)),403)
 var requests int;if e:=admin.QueryRow("SELECT count(*) FROM shutterbud.reward_requests WHERE publication_id=$1",post).Scan(&requests);e!=nil||requests!=1{t.Fatal("duplicate community reward requests",requests,e)}
 community(a,"hide-entry",map[string]any{"collection":collection,"post":post},200)
 community(a,"hide-entry",map[string]any{"collection":otherCollection,"post":post},200)
 want(call("POST","/api/v1/communities/reward",a,string(payload)),403)
 if request(a,200).Body.String()!=first.Body.String(){t.Fatal("public original review unexpectedly changed")}
 t.Log("SB14 community/original reward identity and moderation eligibility PASS")
 source:=func(secret string,n int)sb.RewardSource{t.Helper();q:=httptest.NewRequest("POST",sb.Origin+"/api/v1/internal/reward-source",strings.NewReader(fmt.Sprintf("{\"source\":%q}",out.Source)));q.Header.Set("Content-Type","application/json");if secret!=""{q.Header.Set("Authorization","Bearer "+secret)};w:=httptest.NewRecorder();h.ServeHTTP(w,q);want(w,n);var v sb.RewardSource;if n==200{if e:=json.Unmarshal(w.Body.Bytes(),&v);e!=nil{t.Fatal(e)}};return v}
 source("",403);v:=source(cfg.SourceCredential,200);if v.Subject!=actor||len(v.Media)!=1||v.Media[0]!=fmt.Sprintf("%x",sha256.Sum256(photo)){t.Fatal("original upload fingerprint absent")}
 rights.Store(false);source(cfg.SourceCredential,403);rights.Store(true)
 if _,e:=admin.Exec("INSERT INTO shutterbud.safety_restrictions(kind,target,hidden) VALUES('post',$1,true) ON CONFLICT(kind,target) DO UPDATE SET hidden=true",post);e!=nil{t.Fatal(e)}
 request(a,403);source(cfg.SourceCredential,403)
 if _,e:=admin.Exec("DELETE FROM shutterbud.safety_restrictions WHERE kind='post' AND target=$1",post);e!=nil{t.Fatal(e)}
 source(cfg.SourceCredential,200)
 t.Log("SB16 revoked canonical original-work review PASS")
 want(call("PUT",path+"/consent",a,`{"enabled":false}`),200);source(cfg.SourceCredential,403)
 want(call("PUT",path+"/consent",a,`{"enabled":true}`),200);latest:=source(cfg.SourceCredential,200);if latest.Source!=v.Source||latest.Evidence==v.Evidence{t.Fatal("consent revision not bound")}
 if _,e:=admin.Exec("SELECT 1");e!=nil{t.Fatal(e)}
 campaign:=get(fixture,"campaign()(bytes32)")
 // Actual independent reviewer field derivation from the app-owned snapshot
 // and the previously verified central Wallet association; local chain only.
 var nowBlock struct{Timestamp string};if e:=json.Unmarshal(rpcCall("eth_getBlockByNumber","latest",false),&nowBlock);e!=nil{t.Fatal(e)}
 raw,_:=json.Marshal(map[string]any{"snapshot":latest,"account":accountID,"created":created,"wallet":wallet,"campaign":campaign,"adapter":cfg.Adapter,"now":nowBlock.Timestamp})
 script:=`import json,sys
sys.path.insert(0,"../../shutterbud/integrations/economics")
import review_original as review
q=json.load(sys.stdin);s=q["snapshot"];d={"source":s["source"],"evidence":s["evidence"],"reviewReference":"independent fixture","originalityReviewed":True,"rightsVerified":True,"moderationClear":True,"substantive":True,"provenanceComplete":True,"historicalCoverageComplete":True}
now=int(q["now"],16)
v,k=review.reviewed_fields(s,d,bytes([9])*32,q["account"],q["created"],q["wallet"],q["campaign"],q["adapter"],now)
print(json.dumps({"tuple":"("+",".join(map(str,v+[now+90]))+")","keys":"["+",".join(k)+"]"}))`
 cmd:=exec.Command("python3","-c",script);cmd.Stdin=bytes.NewReader(raw);result,e:=cmd.Output();if e!=nil{t.Fatal("review field derivation",e)};var review struct{Tuple,Keys string};if e=json.Unmarshal(result,&review);e!=nil{t.Fatal(e)}
 send:=func(private,to,sig string,args ...string){t.Helper();v:=append([]string{"send","--rpc-url",rpc,"--private-key",private,to,sig},args...);sb10Cast(t,v...)}
 beneficiaryKey:="0x"+strings.Repeat("42",32)
 rpcCall("anvil_setBalance",wallet,"0x56bc75e2d63100000")
 send(beneficiaryKey,cfg.Admission,"setConsent(bytes32,bool)","0xf853af19b836ea756f48746e8dd6478f9cacfef8962e6e3f975320097cee1791","true")
 send(key,cfg.Admission,"recordReview((bytes32,bytes32,bytes32,bytes32,address,address,bytes32,bytes32,uint64,uint64,uint64),bytes32[])",review.Tuple,review.Keys)
 send(key,cfg.Adapter,"submit(bytes32)",latest.Source)
 sb10Cast(t,"rpc","--rpc-url",rpc,"anvil_mine","0x45")
 history:=func(c *http.Cookie)[]map[string]any{t.Helper();w:=call("GET",path,c,"");want(w,200);var v struct{History []map[string]any};if e:=json.Unmarshal(w.Body.Bytes(),&v);e!=nil{t.Fatal(e)};return v.History}
 studioHistory:=func(cookie *http.Cookie,state string){t.Helper();w:=call("GET","/api/v1/studio",cookie,"");want(w,200);var v sb.StudioDashboard;if e:=json.Unmarshal(w.Body.Bytes(),&v);e!=nil||!v.RewardAvailable{t.Fatal("studio reward projection unavailable",e,w.Body.String())};if state==""{if len(v.Rewards)!=0||len(v.Eligibility)!=0{t.Fatal("foreign studio reward disclosure")};return};if len(v.Rewards)!=1||v.Rewards[0].State!=state||len(v.Eligibility)!=1||v.Eligibility[0].Publication!=post{t.Fatal("studio creator reconciliation",v)}} 
 studioHistory(a,"reserved");studioHistory(b,"")
 rows:=history(a);if len(rows)!=1||rows[0]["state"]!="reserved"||rows[0]["beneficiary"]!=wallet||rows[0]["publication"]!=post||rows[0]["amountKief"]!="1000000000000000"{t.Fatal("reserved projection",rows)}
 if len(history(b))!=0{t.Fatal("foreign reward projection")}
 reward:=rows[0]["rewardId"].(string)
 view:=func(wantReserved,wantPaid string){w:=call("POST",path+"/campaign",a,fmt.Sprintf("{\"campaign\":%q}",campaign));want(w,200);var v map[string]any;if e:=json.Unmarshal(w.Body.Bytes(),&v);e!=nil||v["Reserved"]!=wantReserved||v["Paid"]!=wantPaid{t.Fatal("funding accounting",v,e)}}
 view("1000000000000000","0")
 var snap string;if e=json.Unmarshal(rpcCall("anvil_snapshot"),&snap);e!=nil{t.Fatal(e)}
 send(beneficiaryKey,cfg.Distributor,"claim(bytes32,address)",reward,wallet)
 sb10Cast(t,"rpc","--rpc-url",rpc,"anvil_mine","0x45")
 if v:=history(a);len(v)!=1||v[0]["state"]!="paid"||v[0]["paymentTx"]==nil{t.Fatal("confirmed payment",v)}
 studioHistory(a,"paid")
 view("0","1000000000000000")
 var reverted bool;if e=json.Unmarshal(rpcCall("anvil_revert",snap),&reverted);e!=nil||!reverted{t.Fatal("local reorg",e)}
 if v:=history(a);len(v)!=1||v[0]["state"]!="reserved"||v[0]["paymentTx"]!=nil{t.Fatal("reorg retained stale paid state",v)}
 studioHistory(a,"reserved")
 send(beneficiaryKey,cfg.Distributor,"claim(bytes32,address)",reward,wallet)
 sb10Cast(t,"rpc","--rpc-url",rpc,"anvil_mine","0x45")
 studioHistory(a,"paid")
 if v:=history(a);len(v)!=1||v[0]["state"]!="paid"{t.Fatal("replayed canonical claim recovery",v)}
 before:=history(a);h=reopen();if e=h.ConfigureRewards(cfg);e!=nil{t.Fatal(e)}
 after:=history(a);beforeJSON,_:=json.Marshal(before);afterJSON,_:=json.Marshal(after);if !bytes.Equal(beforeJSON,afterJSON){t.Fatal("reward reconciliation changed across restart",before,after)}
 studioHistory(a,"paid");view("0","1000000000000000");if len(history(b))!=0{t.Fatal("foreign projection after restart")}
 if e=admin.QueryRow("SELECT count(*) FROM shutterbud.reward_requests WHERE publication_id=$1",post).Scan(&requests);e!=nil||requests!=1{t.Fatal("durable reward identity",requests,e)}
 t.Log("SB20 canonical paid reward reconciliation across fresh handler and DB connection PASS")
 _=ctx
}
