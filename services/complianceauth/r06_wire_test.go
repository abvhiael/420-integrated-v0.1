package complianceauth

import (
 "context"
 "crypto/ed25519"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "strings"
 "sync"
 "sync/atomic"
 "testing"
 "time"
)

func r06Request()C051DecisionRequest{return C051DecisionRequest{TenantID:"tenant",OperationRef:"order",Stage:"dispatch",Action:"review",PolicyDigest:Digest([]byte("policy")),FactsDigest:Digest([]byte("facts"))}}
type r06UnscopedAuth struct{}
func(r06UnscopedAuth)AuthorizeEvaluation(ctx context.Context,_,_ string)(context.Context,error){return ctx,nil}
type r06ChangingAuth struct{calls int;mode string}
func(a *r06ChangingAuth)AuthorizeEvaluation(ctx context.Context,_,_ string)(context.Context,error){return ctx,nil}
func(a *r06ChangingAuth)AuthorizeService(ctx context.Context,token string,s R06ServiceScope)(context.Context,R06ServiceIdentity,error){
 a.calls++;v:=R06ServiceIdentity{ServiceID:"fixture",Scope:s,ExpiresAt:time.Now().Add(time.Minute)}
 if token!="valid"{return nil,v,ErrUnauthorized};switch a.mode{
 case "wrong-route":v.Scope.Route="other"
 case "wrong-audience":v.Scope.Audience="other"
 case "wrong-binding":v.Scope.Binding=Digest(nil)
 case "expired":v.ExpiresAt=time.Now().Add(-time.Second)
 case "changed":if a.calls>1{v.ServiceID="other"}
 case "revoked":if a.calls>1{return nil,v,ErrUnauthorized}
 };return ctx,v,nil
}
type r06WrongBackend struct{c051Backend}
func(r06WrongBackend)Evaluate(context.Context,C051DecisionRequest)(C051Decision,error){return C051Decision{Outcome:"ALLOW",ExecutionAuthorized:true,PolicyDigest:r06Request().PolicyDigest,Reason:"bad"},nil}
func TestR06ExactWireRecoveryAndScope(t *testing.T){
 req:=r06Request();raw,_:=json.Marshal(req);body:=string(raw)
 api:=C051API{Backend:c051Backend{},Auth:c051Auth{},RecoveryGate:rm06RecoveryGate{},RecoveryScope:"test-bc",RecoveryGeneration:1}
 call:=func(a C051API,path,value string,extra bool)*httptest.ResponseRecorder{
  q:=httptest.NewRequest("POST",path,strings.NewReader(value));q.Header.Set("Content-Type","application/json");q.Header.Set("Authorization","Bearer valid");if extra{q.Header.Add("Authorization","Bearer other")};w:=httptest.NewRecorder();a.ServeHTTP(w,q);return w
 }
 if w:=call(api,"/api/v1/evaluate",body,false);w.Code!=200||!strings.Contains(w.Body.String(),"\"execution_authorized\":false"){t.Fatal("informational assessment missing",w.Code,w.Body.String())}
 for _,tc:=range []struct{name,body,path string;extra bool;want int}{
  {"case alias",strings.Replace(body,"tenant_id","TENANT_ID",1),"/api/v1/evaluate",false,400},
  {"duplicate",body[:len(body)-1]+",\"tenant_id\":\"tenant\"}","/api/v1/evaluate",false,400},
  {"escaped duplicate",body[:len(body)-1]+",\"tenant_\\u0069d\":\"tenant\"}","/api/v1/evaluate",false,400},
  {"null",strings.Replace(body,"\"tenant\"","null",1),"/api/v1/evaluate",false,400},
  {"unexpected",body[:len(body)-1]+",\"extra\":true}","/api/v1/evaluate",false,400},
  {"trailing",body+"{}","/api/v1/evaluate",false,400},
  {"query",body,"/api/v1/evaluate?tenant=other",false,400},
  {"duplicated header",body,"/api/v1/evaluate",true,401},
 }{t.Run(tc.name,func(t *testing.T){if w:=call(api,tc.path,tc.body,tc.extra);w.Code!=tc.want{t.Fatal(w.Code,tc.want)}})}
 absent:=api;absent.RecoveryGate=nil;absent.RecoveryScope="";absent.RecoveryGeneration=0
 if call(absent,"/api/v1/evaluate",body,false).Code!=503{t.Fatal("all-zero recovery bypass")}
 old:=api;old.Auth=r06UnscopedAuth{};if call(old,"/api/v1/evaluate",body,false).Code!=403{t.Fatal("tenant-only legacy auth authorized")}
 for _,mode:=range []string{"wrong-route","wrong-audience","wrong-binding","expired","changed","revoked"}{t.Run(mode,func(t *testing.T){a:=api;a.Auth=&r06ChangingAuth{mode:mode};w:=call(a,"/api/v1/evaluate",body,false);if w.Code==200{t.Fatal("unsafe service scope accepted")}})}
 bad:=api;bad.Backend=r06WrongBackend{};if call(bad,"/api/v1/evaluate",body,false).Code!=503{t.Fatal("unsigned execution authorization")}
 for _,path:=range []string{"/api/v1/guidance?region=BC&region=ON","/api/v1/guidance?region=BC%ZZ","/api/v1/policies/status?scope=BC&scope=ON"}{w:=httptest.NewRecorder();api.ServeHTTP(w,httptest.NewRequest("GET",path,nil));if w.Code!=400{t.Fatal("ambiguous query accepted",path,w.Code)}}
 var nested struct{Evidence struct{Revoked bool}}
 for _,b:=range []string{"{\"Evidence\":{\"revoked\":false}}","{\"Evidence\":{}}","{\"Evidence\":{\"Revoked\":null}}","{\"Evidence\":{\"Revoked\":false,\"Revoked\":true}}"}{if r06JSON([]byte(b),&nested,true)==nil{t.Fatal("ambiguous nested authority response accepted",b)}}
 if r06JSON([]byte("{\"Evidence\":{\"Revoked\":false}}"),&nested,true)!=nil{t.Fatal("exact nested authority response rejected")}
}
type r06ProviderFunc func(context.Context,R06CredentialRequest)(string,error)
func(f r06ProviderFunc)Credential(c context.Context,r R06CredentialRequest)(string,error){return f(c,r)}
func TestR06SDKBoundedTransportAndCredentialProvider(t *testing.T){
 var stolen atomic.Int32
 other:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){stolen.Add(1);w.WriteHeader(200)}));defer other.Close()
 var mode atomic.Int32;var credentials atomic.Int32
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Header.Get("Authorization")!="Bearer valid-scoped-fixture-token"{w.WriteHeader(403);return}
  w.Header().Set("Content-Type","application/json");body,_:=json.Marshal(C051Decision{Outcome:"REVIEW_REQUIRED",Reason:"review",PolicyDigest:r06Request().PolicyDigest})
  switch mode.Load(){
  case 1:http.Redirect(w,r,other.URL+"/stolen",307);return
  case 2:body=append(body,[]byte("{}")...)
  case 3:body=[]byte(strings.Replace(string(body),"outcome","OUTCOME",1))
  case 4:body=[]byte(strings.Replace(string(body),"false","true",1))
  case 5:body=append(body,[]byte(strings.Repeat(" ",maxC051Body))...)
  case 6:w.Header().Set("Content-Type","text/html")
  case 7:select{case <-r.Context().Done():return;case <-time.After(time.Second):}
  case 8:body=[]byte(strings.Replace(string(body),"\"execution_authorized\":false,","",1))
  }
  w.Write(body)
 }));defer server.Close()
 c:=C051Client{BaseURL:server.URL,ApprovedOrigin:server.URL,Audience:"420compliance-evaluate",HTTP:server.Client(),Credentials:r06ProviderFunc(func(ctx context.Context,s R06CredentialRequest)(string,error){
  credentials.Add(1);if s.Origin!=server.URL||s.Audience!="420compliance-evaluate"||s.Tenant!="tenant"||s.Operation!="order"||s.Stage!="dispatch"||s.Action!="review"{return "",ErrUnauthorized};return "valid-scoped-fixture-token",nil
 })}
 if _,e:=c.Evaluate(context.Background(),r06Request());e!=nil{t.Fatal(e)}
 for _,i:=range []int32{1,2,3,4,5,6,7,8}{mode.Store(i);ctx,cancel:=context.WithTimeout(context.Background(),200*time.Millisecond);_,e:=c.Evaluate(ctx,r06Request());cancel();if e==nil{t.Fatal("unsafe response accepted",i)}}
 if stolen.Load()!=0||credentials.Load()!=9{t.Fatal("redirect or cached credential",stolen.Load(),credentials.Load())}
 mode.Store(0);bad:=c;bad.BaseURL=other.URL;if _,e:=bad.Evaluate(context.Background(),r06Request());e==nil{t.Fatal("unapproved service origin")}
 bad=c;bad.Token="static-secret";if _,e:=bad.Evaluate(context.Background(),r06Request());e==nil{t.Fatal("static SDK credential")}
 bad=c;bad.Credentials=nil;if _,e:=bad.Evaluate(context.Background(),r06Request());e==nil{t.Fatal("anonymous SDK evaluation")}
}
func TestR06PostgreSQLChallengeCrossInstanceAndPrivilege(t *testing.T){
 f:=c072Setup(t);ctx:=f.ctx;challenge:=c073Nonce();binding:=Digest([]byte("request"))
 var wins atomic.Int32;var wg sync.WaitGroup
 for i:=0;i<16;i++{wg.Add(1);go func(i int){defer wg.Done();store:=f.a.Durable;kind:="DOOBR";if i%2==1{store=f.b.Durable;kind="REGIONAL"};if store.ReserveChallenge(ctx,f.scope.Tenant,kind,challenge,binding)==nil{wins.Add(1)}}(i)}
 wg.Wait();if wins.Load()!=1{t.Fatal("challenge replay race",wins.Load())}
 if f.b.Durable.ReserveChallenge(ctx,f.scope.Tenant,"REGIONAL",challenge,Digest([]byte("changed")))==nil{t.Fatal("challenge reused across endpoint or request")}
 if f.other.Durable.ReserveChallenge(ctx,f.scope.Tenant,"DOOBR",c073Nonce(),binding)==nil{t.Fatal("cross-tenant reservation")}
 var count int;var stored string;if e:=f.admin.QueryRowContext(ctx,"SELECT count(*),min(challenge_digest) FROM public.compliance_receipt_challenges").Scan(&count,&stored);e!=nil||count!=1||stored==challenge{t.Fatal("raw challenge or nonunique record",e,count)}
 for _,sql:=range []string{"UPDATE public.compliance_receipt_challenges SET kind='REGIONAL'","DELETE FROM public.compliance_receipt_challenges","TRUNCATE public.compliance_receipt_challenges"}{if _,e:=f.a.Durable.DB.ExecContext(ctx,sql);e==nil{t.Fatal("runtime mutated replay record",sql)}}
}
type r06SignerHook struct{rm06Signer;changed bool;after func()}
func(s *r06SignerHook)Sign(ctx context.Context,key string,b []byte)([]byte,error){sig,e:=s.rm06Signer.Sign(ctx,key,b);if s.after!=nil{s.after()};return sig,e}
func(s *r06SignerHook)PublicKey(ctx context.Context,key string)(ed25519.PublicKey,error){if s.changed{return nil,ErrUnauthorized};return s.rm06Signer.PublicKey(ctx,key)}
func TestR06FinalIssuanceRechecks(t *testing.T){
 for _,mode:=range []string{"key","policy","recovery","expiry","credential"}{t.Run(mode,func(t *testing.T){
  a,src,store,_,r:=rm06Fixture(t);now:=a.Clock();ctx:=context.Background();gate:=&c076GateFixture{allow:true};ctx=r06WithServing(ctx,gate,a.PublicationScope,1)
  ctx,e:=r06Authorize(ctx,&r06ChangingAuth{},"valid",R06ServiceScope{r.TenantID,"doobr","doobr-decision",rm06Binding(r)});if e!=nil{t.Fatal(e)}
  hook:=&r06SignerHook{rm06Signer:a.Signer.(rm06Signer)}
  hook.after=func(){switch mode{
  case "key":hook.changed=true
  case "policy":f:=src.resolved.Fence;f.Sequence++;store.entries[f.Scope]=f
  case "recovery":gate.allow=false
  case "expiry":a.Clock=func()time.Time{return now.Add(16*time.Second)}
  case "credential":a.Evaluator.Credentials=stubEvidence{valid:false}
  }}
  // Clock and evaluator are copied by value on issue; change observable
  // independent authority objects rather than the caller's local copy.
  if mode=="expiry"{expired:=false;hook.after=func(){expired=true};a.Clock=func()time.Time{if expired{return now.Add(16*time.Second)};return now}}
  if mode=="credential"{g:=&r06RevocableEvidence{e:stubEvidence{true,Evidence{SourceVerified:true,CredentialsVerified:true,GeographyVerified:true,CurrentRevocation:true,PartnerVerified:true,RequiredFacts:map[string]bool{"verified":true}}}};a.Evaluator.Credentials=g;hook.after=func(){g.revoked=true}}
  a.Signer=hook;if _,e=a.issue(ctx,r);e==nil{t.Fatal("stale final authority accepted",mode)}
 })}
 a,_,_,_,r:=rm06Fixture(t);if _,e:=a.issue(context.Background(),r);e!=nil{t.Fatal(e)};if _,e:=a.issue(context.Background(),r);e==nil{t.Fatal("action challenge replay")}
 // Missing challenge store may never degrade to process-local permission.
 a.Challenges=nil;r.Challenge=c073Nonce();if _,e:=a.issue(context.Background(),r);e==nil{t.Fatal("missing replay store")}
}
type r06RevocableEvidence struct{e stubEvidence;revoked bool}
func(s *r06RevocableEvidence)VerifyEvidence(r EvaluationRequest,now time.Time)(Evidence,error){if s.revoked{return Evidence{},ErrUnauthorized};return s.e.VerifyEvidence(r,now)}
