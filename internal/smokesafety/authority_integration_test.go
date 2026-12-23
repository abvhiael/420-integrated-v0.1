//go:build ss14_authority
package smokesafety
import(
 "context"
 "crypto/sha256"
 "crypto/x509"
 "database/sql"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "strings"
 "testing"
 "time"
 account "github.com/420integrated/420-integrated/services/420id"
 "github.com/420integrated/420-integrated/reputation/httpapi"
 "github.com/420integrated/420-integrated/reputation/model"
 "github.com/420integrated/420-integrated/reputation/repository"
 "github.com/420integrated/420-integrated/reputation/service"
 _ "github.com/lib/pq"
)
type readFixture struct{service.TrustReader;service.InteractionVerifier;service.DelegationAuthorizer;service.ModeratorAuthorizer;service.ReviewAbuseGuard;subject model.SubjectRef}
func(f readFixture)ValidateSubject(_ context.Context,s model.SubjectRef)error{if s!=f.subject{return fmt.Errorf("wrong subject")};return nil}
func TestSS14CanonicalAuthorityReadComposition(t *testing.T){
 ctx:=context.Background();db,e:=sql.Open("postgres",os.Getenv("ACCOUNT420_TEST_DSN"));if e!=nil{t.Fatal(e)};defer db.Close()
 var name string;if e=db.QueryRow("SELECT current_database()").Scan(&name);e!=nil||name!="account420_test"{t.Fatal("disposable database required")}
 if e=account.Migrate(ctx,db);e!=nil{t.Fatal(e)};store,e:=account.NewStore(db,[]string{"smoke-signals"});if e!=nil{t.Fatal(e)}
 a,e:=store.Provision(ctx);if e!=nil{t.Fatal(e)};subject,e:=store.Enroll(ctx,a.ID,"smoke-signals");if e!=nil{t.Fatal(e)}
 wallet:="0x"+strings.Repeat("a",40);profile:="0x"+strings.Repeat("b",64);identity:="0x"+strings.Repeat("1",40);names:="0x"+strings.Repeat("2",40);trustAddr:="0x"+strings.Repeat("3",40)
 block:="0x"+strings.Repeat("4",64);genesis:="0x"+strings.Repeat("5",64);typ:="0x"+strings.Repeat("6",64);metric:="0x"+strings.Repeat("7",64);domain:="0x"+strings.Repeat("8",64);unit:="0x"+strings.Repeat("9",64)
 if _,e=db.Exec("INSERT INTO account420.wallet_links(id,account_id,chain_id,wallet_address,kind) VALUES('12345678-1234-4234-8234-123456789abc',$1,420,$2,'contract')",a.ID,wallet);e!=nil{t.Fatal(e)}
 if _,e=db.Exec("INSERT INTO account420.identity_names_preferences(account_id,chain_id,wallet_address,identity_profile_id) VALUES($1,420,$2,$3)",a.ID,wallet,profile);e!=nil{t.Fatal(e)}
 ref:=model.SubjectRef{Type:"PROFILE",ID:profile};reps,e:=repository.OpenFileStore(filepath.Join(t.TempDir(),"reviews.json"));if e!=nil{t.Fatal(e)}
 for i:=0;i<5;i++{now:=time.Now().UTC();_,e=reps.Create(model.Review{ID:fmt.Sprintf("review-%d",i),Domain:model.DomainCommunity,Subject:ref,Author:model.SubjectRef{Type:"PROFILE",ID:fmt.Sprintf("reviewer-%d",i)},Rating:4,Verification:model.VerificationVerified,InteractionKind:"fixture",VerifiedInteractionRef:fmt.Sprintf("evidence-%d",i),VerificationIssuerID:"fixture",VerifiedOccurredAt:now,Status:model.ReviewActive,Version:1,CreatedAt:now,UpdatedAt:now});if e!=nil{t.Fatal(e)}}
 deps:=readFixture{subject:ref};svc,e:=service.New(service.Dependencies{Subjects:deps,Trust:deps,Reviews:reps,Interactions:deps,Delegations:deps,Moderators:deps,AbuseGuard:deps});if e!=nil{t.Fatal(e)}
 rep,e:=httpapi.New(svc);if e!=nil{t.Fatal(e)};repServer:=httptest.NewTLSServer(rep.Handler());defer repServer.Close()
 word:=func(n int)string{return fmt.Sprintf("%064x",n)};zero:=word(0);var wrongTrust bool;var badIdentity bool
 rpcServer:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  var req struct{JSONRPC string;ID uint64;Method string;Params []json.RawMessage};if e:=json.NewDecoder(r.Body).Decode(&req);e!=nil{t.Error(e);w.WriteHeader(400);return}
  var result any
  switch req.Method{
  case "eth_chainId":result="0x1a4"
  case "eth_getBlockByNumber":
   if string(req.Params[0])=="\"0x0\""{result=map[string]string{"hash":genesis}}else if string(req.Params[0])=="\"finalized\""{result=map[string]string{"hash":block,"number":"0x100","timestamp":fmt.Sprintf("0x%x",time.Now().Unix())}}else{t.Error("unexpected block");result=nil}
  case "eth_getCode","eth_call":
   var pin struct{BlockHash string;RequireCanonical bool};if json.Unmarshal(req.Params[1],&pin)!=nil||pin.BlockHash!=block||!pin.RequireCanonical{t.Error("unpinned canonical read")}
   if req.Method=="eth_getCode"{var to string;_ =json.Unmarshal(req.Params[0],&to);switch to{case identity:result="0x60016001";case names:result="0x60026002";case trustAddr:result="0x60036003";if wrongTrust{result="0x6000"};default:t.Error("unexpected contract")};break}
   var call map[string]string;_ =json.Unmarshal(req.Params[0],&call);data:=call["data"];if len(data)<10{t.Error("missing selector");break}
   switch data[:10]{
   case "0x2ae9c600":result="0x"+word(3)
   case "0x52f33682":if call["to"]!=identity||data[10:]!=profile[2:]{t.Error("identity binding mismatch")};controller:=wallet;if badIdentity{controller="0x"+strings.Repeat("c",40)};result="0x"+strings.Repeat("0",24)+controller[2:]+zero+zero+zero+word(1)+word(1)+word(1)
   case "0xdbbfe445":if call["to"]!=trustAddr||data[10:]!=typ[2:]+profile[2:]+metric[2:]{t.Error("Trust binding mismatch")};result="0x"+domain[2:]+unit[2:]+word(1)+word(1)+word(10)+word(5)
   default:t.Error("unexpected selector",data[:10])
   }
  default:t.Error("unexpected method",req.Method)
  }
  w.Header().Set("Content-Type","application/json");_ =json.NewEncoder(w).Encode(map[string]any{"jsonrpc":"2.0","id":req.ID,"result":result})
 }));defer rpcServer.Close()
 roots:=x509.NewCertPool();roots.AddCert(rpcServer.Certificate());roots.AddCert(repServer.Certificate());raw,_:=hex.DecodeString("60036003");sum:=sha256.Sum256(raw)
 cfg:=Config{RPC:rpcServer.URL,GenesisHash:genesis,ChainID:420,Identity:identity,IdentityCodeHash:"0xe3f692da70c47018a18623a0b9f5a3fa1536819c36d4377c27ec4bccfda58d02",Names:names,NamesCodeHash:"0xd2ee78b8bc95f6a8df6f94c6e4c0a49d77639f5b7697eaf06b0c6b6b38134766",Trust:trustAddr,TrustCodeSHA256:hex.EncodeToString(sum[:]),TrustSubjectType:typ,MetricID:metric,MetricDomain:domain,MetricUnit:unit,ReadMetricSelector:"dbbfe445",ReputationOrigin:repServer.URL,IdentityDB:db}
 reader,e:=New(cfg,roots);if e!=nil{t.Fatal(e)}
 v,e:=reader.Review(ctx,subject.ID);if e!=nil||!v.IdentityVerified||!v.TrustAvailable||!v.ReputationAvailable||v.VisibleReviews!=5||v.VerifiedReviews!=5||v.TrustActiveSignals!=5||!v.ContextOnly{t.Fatal("composed authority",v,e)}
 data,_:=json.Marshal(v);for _,x:=range []string{wallet,profile,string(a.ID),subject.ID}{if strings.Contains(string(data),x){t.Fatal("private identifier leaked")}}
 wrongTrust=true;v,e=reader.Review(ctx,subject.ID);if e!=nil||!v.IdentityVerified||v.TrustAvailable||!v.ReputationAvailable{t.Fatal("wrong Trust code not isolated",v,e)};wrongTrust=false
 badIdentity=true;if v,e=reader.Review(ctx,subject.ID);e==nil||v.IdentityVerified{t.Fatal("wrong controller accepted",v,e)};badIdentity=false
 if _,e=db.Exec("UPDATE account420.wallet_links SET unlinked_at=clock_timestamp() WHERE account_id=$1",a.ID);e!=nil{t.Fatal(e)};if v,e=reader.Review(ctx,subject.ID);e==nil||v.IdentityVerified{t.Fatal("unlinked profile accepted",v,e)}
}
