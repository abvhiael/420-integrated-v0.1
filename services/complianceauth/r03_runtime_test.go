package complianceauth

import (
 "bytes"
 "context"
 "crypto/ed25519"
 "crypto/ecdsa"
 "crypto/elliptic"
 "crypto/rand"
 "crypto/tls"
 "crypto/x509"
 "crypto/x509/pkix"
 "math/big"
 "encoding/base64"
 "encoding/json"
 "encoding/pem"
 "io"
 "net"
 "net/http"
 "net/http/httptest"
 "net/url"
 "os"
 "os/exec"
 "path/filepath"
 "strconv"
 "strings"
 "sync"
 "sync/atomic"
 "testing"
 "time"

 "github.com/lib/pq"
)

func r03PublicConfig(t *testing.T)R03Config{
 t.Helper();dir,e:=filepath.Abs("../../compliance/web");if e!=nil{t.Fatal(e)}
 return R03Config{Mode:"public-only",Listen:"127.0.0.1:0",PublicDirectory:dir,ShutdownSeconds:5}
}
func TestR03PublicOnlyConfigurationAndLifecycle(t *testing.T){
 c:=r03PublicConfig(t);ctx,cancel:=context.WithCancel(context.Background());defer cancel()
 r,e:=OpenR03Runtime(ctx,c);if e!=nil{t.Fatal(e)};defer r.Close()
 for _,tc:=range []struct{path string;code int}{{"/",200},{"/health/live",200},{"/health/ready",200},{"/styles.css",200},{"/private/author",503},{"/private/review",503},{"/private/operator",503},{"/api/v1/auditor/evidence",503},{"/api/v1/evaluate",503},{"/api/v1/doobr/decision",503},{"/api/v1/publisher/activation",503},{"/not-found",404}}{
  w:=httptest.NewRecorder();r.ServeHTTP(w,httptest.NewRequest("GET","http://localhost"+tc.path,nil));if w.Code!=tc.code{t.Fatalf("%s got %d want %d",tc.path,w.Code,tc.code)}
  if tc.path=="/health/ready"&&!strings.Contains(w.Body.String(),`"Operational":false`){t.Fatal("public-only implies operational")}
 }
 for _,bad:=range []R03Config{
  {Mode:""}, {Mode:"operational",Listen:c.Listen,PublicDirectory:c.PublicDirectory,ShutdownSeconds:5},
  {Mode:"public-only",Listen:c.Listen,PublicDirectory:c.PublicDirectory,ShutdownSeconds:5,Operational:&R03OperationalConfig{}},
  {Mode:"public-only",Listen:"invalid",PublicDirectory:c.PublicDirectory,ShutdownSeconds:5},
  {Mode:"public-only",Listen:c.Listen,PublicDirectory:c.PublicDirectory,ShutdownSeconds:0},
 }{if _,e:=OpenR03Runtime(ctx,bad);e==nil{t.Fatal("invalid configuration accepted")}}
 path:=filepath.Join(t.TempDir(),"config.json")
 raw,_:=json.Marshal(c)
 for _,v:=range [][]byte{append(append([]byte{},raw[:len(raw)-1]...),[]byte(`,"Mode":"public-only"}`)...),append(append([]byte{},raw[:len(raw)-1]...),[]byte(`,"Bogus":true}`)...),append(raw,[]byte("{}")...)}{
  if e=os.WriteFile(path,v,0600);e!=nil{t.Fatal(e)};if _,e=LoadR03Config(path);e==nil{t.Fatal("ambiguous config accepted")}
 }
 listener,e:=net.Listen("tcp","127.0.0.1:0");if e!=nil{t.Fatal(e)}
 done:=make(chan error,1);go func(){done<-r.serve(ctx,listener)}()
 client:=&http.Client{Timeout:2*time.Second}
 response,e:=client.Get("http://"+listener.Addr().String()+"/health/ready");if e!=nil||response.StatusCode!=200{t.Fatal("listener unavailable",e)};response.Body.Close()
 cancel()
 select{case e=<-done:if e!=nil{t.Fatal(e)};case <-time.After(6*time.Second):t.Fatal("shutdown deadline exceeded")}
 w:=httptest.NewRecorder();r.ServeHTTP(w,httptest.NewRequest("GET","http://localhost/health/ready",nil));if w.Code!=503{t.Fatal("ready during shutdown")}
}
func r03WriteCertificate(t *testing.T,dir,name string,cert tls.Certificate)(string,string){
 t.Helper();cp,kp:=filepath.Join(dir,name+".crt"),filepath.Join(dir,name+".key")
 key,e:=x509.MarshalPKCS8PrivateKey(cert.PrivateKey);if e!=nil{t.Fatal(e)}
 if e=os.WriteFile(cp,pem.EncodeToMemory(&pem.Block{Type:"CERTIFICATE",Bytes:cert.Certificate[0]}),0644);e!=nil{t.Fatal(e)}
 if e=os.WriteFile(kp,pem.EncodeToMemory(&pem.Block{Type:"PRIVATE KEY",Bytes:key}),0600);e!=nil{t.Fatal(e)}
 return cp,kp
}
type r03TestTransport func(*http.Request)(*http.Response,error)
func(f r03TestTransport)RoundTrip(q *http.Request)(*http.Response,error){return f(q)}

func TestR03OperationalCompositionAndIndependentRecovery(t *testing.T){r03OperationalQualification(t,false,false)}
func TestR03DatabaseAvailabilityAndInterruptedCollection(t *testing.T){r03OperationalQualification(t,true,false)}
func TestR05ConfiguredRuntimeAndPublicationRace(t *testing.T){r03OperationalQualification(t,false,true)}
func TestR12PackagedBrowserRuntime(t *testing.T){if os.Getenv("COMP_R12_BROWSER")==""||os.Getenv("COMP_R12_PUBLIC")==""{t.Fatal("packaged browser fixtures required")};r03OperationalQualification(t,false,false,true)}
func r03OperationalQualification(t *testing.T,supplement,policyMode bool,browserFlags ...bool){
 browserOnly:=len(browserFlags)==1&&browserFlags[0]
 unified:=len(browserFlags)==2&&browserFlags[1]
 pg:=c072Setup(t);ctx:=pg.ctx
 if browserOnly{var cancel context.CancelFunc;ctx,cancel=context.WithTimeout(context.Background(),15*time.Minute);defer cancel()}
 recoveryDSN:=os.Getenv("COMP_R03_RECOVERY_POSTGRES_DSN");if recoveryDSN==""{t.Fatal("separate TLS recovery PostgreSQL required")}
 recAdmin,e:=OpenPostgreSQLPublicationStore(recoveryDSN);if e!=nil{t.Fatal(e)};defer recAdmin.DB.Close()
 suffix:=strconv.FormatInt(time.Now().UnixNano(),10)
 recRole:="r03_reader_"+suffix
 if _,e=recAdmin.DB.ExecContext(ctx,C076ExternalAuthoritySQL);e!=nil{t.Fatal(e)}
 if _,e=recAdmin.DB.ExecContext(ctx,"CREATE ROLE "+pq.QuoteIdentifier(recRole)+" LOGIN NOINHERIT NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE PASSWORD 'r03-disposable-recovery'");e!=nil{t.Fatal(e)}
 defer func(){recAdmin.DB.Exec("DROP OWNED BY "+pq.QuoteIdentifier(recRole));recAdmin.DB.Exec("DROP ROLE "+pq.QuoteIdentifier(recRole))}()
 if _,e=recAdmin.DB.ExecContext(ctx,"GRANT SELECT ON public.c076_authority,public.c076_release_permits,public.c076_deletion_journal TO "+pq.QuoteIdentifier(recRole)+"; GRANT EXECUTE ON FUNCTION pg_catalog.pg_control_system() TO "+pq.QuoteIdentifier(recRole));e!=nil{t.Fatal(e)}
 var role,db string
 if e=pg.a.Store.DB.QueryRowContext(ctx,"SELECT current_user,current_database()").Scan(&role,&db);e!=nil{t.Fatal(e)}
 if _,e=pg.admin.ExecContext(ctx,"GRANT EXECUTE ON FUNCTION pg_catalog.pg_control_system() TO "+pq.QuoteIdentifier(role));e!=nil{t.Fatal(e)}
 u,_:=url.Parse(os.Getenv("COMPLIANCE_POSTGRES_TEST_DSN"));u.Path="/"+db;u.User=url.UserPassword(role,"c072-disposable-fixture")
 managed:=c073Setup(t)
 managed.mu.Lock();managed.dsn=u.String();managed.config.ManifestAudience="doobr";k:=managed.signing["managed-1"];k.Audience="doobr";managed.signing["managed-1"]=k;managed.mu.Unlock()
 serviceTrust,serviceKeys:=r08Fixture(t)
 receiptPub,receiptKey,_:=ed25519.GenerateKey(rand.Reader)
 reviewerPub,reviewerKey,_:=ed25519.GenerateKey(rand.Reader)
 recoveryPub,recoveryKey,_:=ed25519.GenerateKey(rand.Reader)
 facts:=Evidence{SourceVerified:true,CredentialsVerified:true,GeographyVerified:true,CurrentRevocation:true,PartnerVerified:true,RequiredFacts:map[string]bool{"verified":true}}
 rules:=[]Requirement{{ID:"r1",Fact:"verified",Mandatory:true}}
 rb,_:=json.Marshal(rules);fb,_:=json.Marshal(facts)
 now:=time.Now().UTC().Truncate(time.Microsecond)
 fence:=pg.initial;fence.PolicyDigest=Digest(rb)
 factPub,factPriv,_:=ed25519.GenerateKey(rand.Reader)
 var assessment R05Resolved
 if policyMode{
  assessment.Policy=R05Policy{Version:R05EngineVersion,PolicyID:"runtime-assessment",Issuer:"reviewer-1",Tenant:pg.scope.Tenant,Domain:pg.scope.Domain,Audience:"doobr",Environment:"production",PublicationScope:fence.Scope,LegalJurisdiction:pg.scope.Jurisdiction,RuntimePolicyDigest:fence.PolicyDigest,RuntimeReviewDigest:Digest([]byte("r03-reviewed-fixture")),RuntimeRules:rules,Sequence:fence.Sequence,RevocationEpoch:fence.RevocationEpoch,EffectiveFrom:now.Add(-time.Minute),EffectiveUntil:fence.ExpiresAt,ReviewExpiresAt:fence.ExpiresAt,Graph:AuthorityGraph{Version:"fixture-graph",AsOf:now,Nodes:[]AuthorityNode{r05Node("ca","FEDERAL","","CA",now),r05Node("bc","PROVINCE","ca",pg.scope.Jurisdiction,now)}},RequiredScopes:[]string{"eligibility"},Rules:[]R05Rule{r05Rule("federal","eligibility","CA","MANDATORY_FACTS",now),r05Rule("bc","eligibility",pg.scope.Jurisdiction,"MANDATORY_FACTS",now)}}
  // Entire UTC day except the final minute; use a window centred on now
  // to avoid dependence on the real runner's hour.
  start,end:=now.Add(-time.Hour).Format("15:04"),now.Add(time.Hour).Format("15:04")
  for i:=range assessment.Policy.Rules{q:=&assessment.Policy.Rules[i].Temporal;q.StartLocal=start;q.EndLocal=end;q.Overnight=start>end}
  assessment.Facts=R05Facts{Issuer:"facts-r05",Tenant:pg.scope.Tenant,Operation:"order-a",Stage:"ACCEPT",Action:"APPROVE_ELIGIBILITY",Domain:pg.scope.Domain,Audience:"doobr",Environment:"production",At:now,KnowledgeAt:now,VerifiedAt:now,ExpiresAt:now.Add(time.Minute),Location:AuthorityLocation{OperatingZoneID:"fixture-zone",CandidateJurisdictions:[]string{pg.scope.Jurisdiction},Confidence:BoundaryVerified,BoundaryEvidenceDigest:Digest([]byte("boundary"))},Evidence:facts}
  r05Seal(&assessment.Policy,&assessment.Facts,&fence,reviewerKey,factPriv)
 }
 if _,e=pg.admin.ExecContext(ctx,"UPDATE public.compliance_publication_fences SET policy_digest=$1,dependency_digest=$2 WHERE scope=$3",fence.PolicyDigest,fence.DependencyDigest,fence.Scope);e!=nil{t.Fatal(e)}
 manifest:=Manifest{Schema:"420compliance-policy/v1",PolicyDigest:fence.PolicyDigest,ReviewDigest:Digest([]byte("r03-reviewed-fixture")),Domain:pg.scope.Domain,Jurisdiction:pg.scope.Jurisdiction,Audience:"doobr",Environment:"production",KeyID:"managed-1",Sequence:fence.Sequence,RevocationEpoch:fence.RevocationEpoch,EffectiveFrom:now.Add(-time.Minute),EffectiveUntil:now.Add(time.Hour),ReviewExpiresAt:now.Add(time.Hour)}
 rawManifest,_:=canonical(manifest);policy:=ReviewedPolicy{Manifest:SignedManifest{manifest,ed25519.Sign(managed.private["managed-1"],rawManifest)},ReviewID:"review",ApprovalToken:"independent-approval-fixture",Rules:rules}
 makeCheckpoint:=func(g uint64,p PublicationFence)C076SignedCheckpoint{v:=C076SignedCheckpoint{Checkpoint:C076Checkpoint{Scope:p.Scope,Generation:g,Fence:p,PrivacyReceiptsDigest:Digest(nil)},Issuer:"recovery-fixture"};v.Signature=ed25519.Sign(recoveryKey,c076SignedBytes(v));return v}
 first:=makeCheckpoint(1,fence);raw,_:=json.Marshal(first)
 if _,e=recAdmin.DB.ExecContext(ctx,"INSERT INTO public.c076_authority(scope,generation,sequence,revocation_epoch,receipt_count,signed_checkpoint) VALUES($1,1,$2,$3,0,$4)",fence.Scope,fence.Sequence,fence.RevocationEpoch,string(raw));e!=nil{t.Fatal(e)}
 defer func(){recAdmin.DB.Exec("DELETE FROM public.c076_release_permits WHERE scope=$1",fence.Scope);recAdmin.DB.Exec("DELETE FROM public.c076_deletion_journal WHERE scope=$1",fence.Scope);recAdmin.DB.Exec("DELETE FROM public.c076_authority WHERE scope=$1",fence.Scope)}()
 ext:=&C076ExternalPostgres{DB:recAdmin.DB,IssuerKeys:map[string]ed25519.PublicKey{"recovery-fixture":recoveryPub}}
 if e=ext.WithCurrent(ctx,first.Checkpoint,func(context.Context)error{return nil});e!=nil{t.Fatal(e)}
 ru,_:=url.Parse(recoveryDSN);ru.User=url.UserPassword(recRole,"r03-disposable-recovery")
 dir:=t.TempDir();dsnPath:=filepath.Join(dir,"recovery.dsn");if e=os.WriteFile(dsnPath,[]byte(ru.String()),0600);e!=nil{t.Fatal(e)}
 caPath:=filepath.Join(dir,"ca.pem");if e=os.WriteFile(caPath,pem.EncodeToMemory(&pem.Block{Type:"CERTIFICATE",Bytes:managed.ca.Raw}),0644);e!=nil{t.Fatal(e)}
 mcp,mkp:=r03WriteCertificate(t,dir,"managed-client",managed.source.cert)
 authorityClientID:="spiffe://compliance.fixture/production/r03-authority-client"
 authorityServerID:="spiffe://compliance.fixture/production/r03-authority"
 acp,akp:=r03WriteCertificate(t,dir,"authority-client",managed.cert(t,authorityClientID,true))
 serverCert:=managed.cert(t,"spiffe://compliance.fixture/production/r03-runtime",false)
 if browserOnly{key,e:=ecdsa.GenerateKey(elliptic.P256(),rand.Reader);if e!=nil{t.Fatal(e)};at:=time.Now();cert:=&x509.Certificate{SerialNumber:big.NewInt(1200),Subject:pkix.Name{CommonName:"isolated browser test"},NotBefore:at.Add(-time.Minute),NotAfter:at.Add(time.Hour),IPAddresses:[]net.IP{net.ParseIP("127.0.0.1")},DNSNames:[]string{"localhost"},KeyUsage:x509.KeyUsageDigitalSignature,ExtKeyUsage:[]x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}};der,e:=x509.CreateCertificate(rand.Reader,cert,cert,&key.PublicKey,key);if e!=nil{t.Fatal(e)};serverCert=tls.Certificate{Certificate:[][]byte{der},PrivateKey:key}}
 scp,skp:=r03WriteCertificate(t,dir,"server",serverCert)
 var mode atomic.Int32;var snapshots,notifications,retained atomic.Int32
 token:="independent-r03-evaluation-token";authorToken:="independent-r03-author-token";reviewToken:="independent-r03-review-token";operatorToken:="independent-r03-operator-token";auditToken:="independent-r03-audit-token"
 csrf:=strings.Repeat("C",64);expires:=now.Add(10*time.Minute)
 control:=filepath.Join(dir,"browser-control");if browserOnly{if e=os.WriteFile(control,[]byte("0"),0600);e!=nil{t.Fatal(e)}}
 var browserActive atomic.Bool;var loggedOut sync.Map
 var unifiedSource *r04Fixture;var unifiedRecord R04Record
 if unified{unifiedSource=r04Setup(t);unifiedSource.now=now.Add(-3*time.Minute)}
 // Evidence was collected before the export request, not at provider response time.
 evidenceObservedAt:=now.Add(-time.Second)
 haltToken:="independent-r03-operator-halt-token"
 browserSigningPub,browserSigningKey,_:=ed25519.GenerateKey(rand.Reader)
 reviewDigest:=func()(string,error){if !browserActive.Load()&&!unified{return Digest([]byte("r07-reviewed-draft")),nil};var d string;e:=pg.admin.QueryRowContext(ctx,"SELECT document_digest FROM compliance_author_versions WHERE tenant=$1 AND draft_id='draft1' ORDER BY revision DESC LIMIT 1",pg.scope.Tenant).Scan(&d);return d,e}
 provider:=httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter,q *http.Request){
  currentMode:=mode.Load();now,expires:=now,expires
  if browserActive.Load(){now=time.Now().UTC().Truncate(time.Microsecond);if raw,e:=os.ReadFile(control);e==nil{v:=string(raw);if strings.HasPrefix(v,"expiry:"){if millis,e:=strconv.ParseInt(strings.TrimPrefix(v,"expiry:"),10,64);e==nil{expires=time.UnixMilli(millis).UTC()}}else if x,e:=strconv.Atoi(v);e==nil{currentMode=int32(x)}};if currentMode==24{expires=now.Add(-time.Second)}}
  if q.TLS==nil||len(q.TLS.PeerCertificates)!=1||len(q.TLS.PeerCertificates[0].URIs)!=1||q.TLS.PeerCertificates[0].URIs[0].String()!=authorityClientID||q.URL.Path!="/v1/compliance/runtime"||currentMode==1{w.WriteHeader(503);return}
  var req r03Request;if json.NewDecoder(q.Body).Decode(&req)!=nil||req.Scope!=pg.scope||req.Audience!="r03-runtime"||req.Environment!="production"||req.Workload!=authorityClientID{w.WriteHeader(403);return}
  var out any;verified:=struct{Verified bool}{true};deny:=func(){w.WriteHeader(403)}
  isToken:=func(v string)bool{var x string;_,ended:=loggedOut.Load(v);return !ended&&json.Unmarshal(req.Input,&x)==nil&&x==v}
  switch req.Operation{
  case "runtime-readiness":out=verified
  case "authorize-evaluation":
   var v struct{Token,Tenant string};if json.Unmarshal(req.Input,&v)!=nil||v.Token!=token||v.Tenant!=pg.scope.Tenant{deny();return};out=verified
  case "authorize-service":
   var v struct{Token string;Scope R06ServiceScope};if json.Unmarshal(req.Input,&v)!=nil||v.Token!=token||v.Scope.Tenant!=pg.scope.Tenant||!digestValid(v.Scope.Binding){deny();return}
   if (v.Scope.Route=="evaluate"&&v.Scope.Audience!="420compliance-evaluate")||(v.Scope.Route=="doobr-decision"&&v.Scope.Audience!="doobr")||(v.Scope.Route=="doobr-regional"&&v.Scope.Audience!="doobr-regional")||(v.Scope.Route=="consumer-discovery"&&!r10Consumer(v.Scope.Audience)){deny();return}
   out=R06ServiceIdentity{ServiceID:"fixture-app",Scope:v.Scope,ExpiresAt:time.Now().UTC().Add(time.Minute)}
  case "receipt-public-key":if !isToken("receipt-1"){deny();return};out=struct{PublicKey []byte}{receiptPub}
  case "sign-receipt":
   var v struct{Key string;Payload []byte};if json.Unmarshal(req.Input,&v)!=nil||v.Key!="receipt-1"{deny();return};out=struct{Signature []byte}{ed25519.Sign(receiptKey,v.Payload)}
  case "verify-approval":out=verified
  case "verify-evidence":out=facts
  case "travel-policy":
   var v struct{Region,Domain string};if json.Unmarshal(req.Input,&v)!=nil{deny();return};at:=time.Now().UTC()
   p:=TravelPolicyPublication{Region:v.Region,Domain:v.Domain,PolicyVersion:"v1",PolicyDigest:fence.PolicyDigest,SourceDigest:Digest([]byte("source")),ReviewDigest:Digest([]byte("review")),LastReviewedAt:at.Add(-time.Minute),EffectiveFrom:at.Add(-time.Minute),EffectiveUntil:at.Add(time.Hour),Coverage:"REVIEWED",PublicSummary:"REVIEW_RULES",PublicDeepLink:"https://compliance.example/travel/policy/current"}
   if currentMode==22{p.EffectiveUntil=at.Add(-time.Second)};if currentMode==23{p.PolicyDigest=Digest([]byte("stale"))};if currentMode==27{p.Coverage="UNKNOWN"};if currentMode==28{p.Coverage="PARTIAL"};if currentMode==29{p.EffectiveFrom=at.Add(time.Minute)};out=p
  case "consumer-discovery-policy":
   var v struct{Token string;Request R10DiscoveryRequest;Fence PublicationFence};if json.Unmarshal(req.Input,&v)!=nil||v.Token!=token||!r03SameFence(v.Fence,fence){deny();return}
   a:=r10FixtureEvidence(v.Request,v.Fence,pg.scope.Jurisdiction,time.Now().UTC());if currentMode==22{a.Assessments[0].Disposition="WITHDRAWN"};if currentMode==23{a.Assessments[0].Jurisdiction="WRONG"};out=a
  case "canonical-service-evidence":
   var v r08Request;if json.Unmarshal(req.Input,&v)!=nil||v.Scope!=pg.scope||v.Environment!="production"||currentMode==14{deny();return}
   b:=r08SignedFixture(v,serviceTrust,serviceKeys,time.Now().UTC())
   if currentMode==17&&v.Purpose=="payment-reference"{for i:=range b.Proofs{if b.Proofs[i].Service=="Wallet"||b.Proofs[i].Service=="Pay"{b.Proofs[i].Revoked=true;b.Proofs[i].Signature=ed25519.Sign(serviceKeys[b.Proofs[i].Service],r08ServiceBytes(b.Proofs[i]))}}}
   if currentMode==18&&v.Purpose=="regional-discovery"{for i:=range b.Proofs{if b.Proofs[i].Service=="Location"{b.Proofs[i].Revoked=true;b.Proofs[i].Signature=ed25519.Sign(serviceKeys["Location"],r08ServiceBytes(b.Proofs[i]))}}}
   if currentMode==15&&len(b.Proofs)>0{b.Proofs[0].Revoked=true;b.Proofs[0].Signature=ed25519.Sign(serviceKeys[v.Services[0]],r08ServiceBytes(b.Proofs[0]))}
   if currentMode==16&&len(b.Registry.Resolutions)>0{b.Registry.Resolutions[0].Version++;b.Registry.Signature=ed25519.Sign(serviceKeys["Registry"],r08RegistryBytes(b.Registry))}
   out=b
  case "resolve-evaluation":
   var v struct{Token string;Request C051DecisionRequest};if json.Unmarshal(req.Input,&v)!=nil||v.Token!=token{deny();return};p:=v.Request
   var a *R05Resolved
   if policyMode&&currentMode!=7{
    v:=assessment;at:=time.Now().UTC();v.Facts.RequestBinding=r05GenericBinding(p);v.Facts.At=at;v.Facts.KnowledgeAt=at;v.Facts.VerifiedAt=at;v.Facts.ExpiresAt=at.Add(time.Minute)
    if currentMode==8{v.Facts.Operation="other"}
    v.Facts.Signature=ed25519.Sign(factPriv,R05FactsBytes(v.Facts));a=&v
   }
   out=struct{Policy ReviewedPolicy;Evaluation EvaluationRequest;Fence PublicationFence;Assessment *R05Resolved}{policy,EvaluationRequest{TenantID:p.TenantID,Audience:"doobr",OperationRef:p.OperationRef,Stage:p.Stage,Action:p.Action,Domain:pg.scope.Domain,Jurisdiction:pg.scope.Jurisdiction,FactsDigest:p.FactsDigest},fence,a}
  case "authorize-policy-history":if !policyMode||currentMode==9{deny();return};out=verified
  case "retain-policy-history":
   if !policyMode||currentMode==10{deny();return};retained.Add(1)
   if currentMode==11{if _,e:=pg.admin.ExecContext(q.Context(),"UPDATE public.compliance_publication_fences SET sequence=sequence+1 WHERE scope=$1",fence.Scope);e!=nil{deny();return}}
   out=verified
  case "resolve-doobr":
   var v struct{Token string;Request RM06Request;Now time.Time};if json.Unmarshal(req.Input,&v)!=nil||v.Token!=token{deny();return};p:=v.Request
   var a *R05Resolved
   if policyMode&&currentMode==12{
    v:=assessment;at:=time.Now().UTC();v.Facts.Operation=p.OrderID;v.Facts.Stage=p.Stage;v.Facts.Action=p.Action;v.Facts.RequestBinding=rm06Binding(p);v.Facts.At=at;v.Facts.KnowledgeAt=at;v.Facts.VerifiedAt=at;v.Facts.ExpiresAt=at.Add(time.Minute)
    v.Facts.Signature=ed25519.Sign(factPriv,R05FactsBytes(v.Facts));a=&v
   }
   out=RM06Resolved{Policy:policy,Evaluation:EvaluationRequest{TenantID:p.TenantID,Audience:"doobr",OperationRef:p.OrderID,Stage:p.Stage,Action:p.Action,Domain:pg.scope.Domain,Jurisdiction:pg.scope.Jurisdiction,FactsDigest:Digest(fb)},Fence:fence,RequestBinding:rm06Binding(p),StageState:DOOBrStageState{TenantID:p.TenantID,OrderID:p.OrderID,Revision:p.ExpectedRevision},Assessment:a}
  case "doobr-lifecycle-evidence":
   var v struct{Token string;Request RM06Request;Fence PublicationFence;Now time.Time}
   if json.Unmarshal(req.Input,&v)!=nil||v.Token!=token||v.Request.TenantID!=pg.scope.Tenant||!r03SameFence(v.Fence,fence){deny();return}
   proof:=r09FixtureEvidence(v.Request,v.Fence,time.Now().UTC())
   if currentMode==19{proof.RetailerCurrent=false}
   if currentMode==20{proof.ActorAuthorized=false}
   if currentMode==21{proof.Revision++}
   out=proof
  case "verify-doobr-operation","verify-stage","verify-safety":out=verified
  case "verify-regional-discovery":
   var v struct{Token string;Request RM08RegionRequest;Digest string;Now time.Time}
   if json.Unmarshal(req.Input,&v)!=nil||v.Token!=token||v.Request.TenantID!=pg.scope.Tenant||v.Digest!=fence.PolicyDigest{deny();return}
   out=RM08RegionEvidence{RequestBinding:rm08Binding(v.Request),PolicyDigest:v.Digest,Precision:"APPROXIMATE_AREA",PublicDiscovery:true,AnonymityFloor:5,ExpiresAt:expires}
  case "identity-assurance":
   var v r07IdentityRequest;if json.Unmarshal(req.Input,&v)!=nil||!digestValid(v.Binding){deny();return}
   at:=time.Now().UTC()
   sessions:=map[string]struct{subject,session,token string}{"author":{"author-a","author-session",authorToken},"reviewer":{"reviewer-a","review-session",reviewToken},"operator":{"operator-a","operator-session",operatorToken},"auditor":{"auditor-a","audit-session",auditToken}}
   session:=v.SessionID
   if v.Purpose=="private-session"{x,ok:=sessions[v.Role];if v.Role=="operator"&&v.SessionID=="operator-halt-session"&&browserActive.Load(){x.session="operator-halt-session";x.token=haltToken};_,ended:=loggedOut.Load(x.token);if !ok||ended||v.SubjectID!=x.subject||v.SessionID!=x.session||v.CredentialDigest!=Digest([]byte(x.token)){deny();return}}else if v.Purpose=="publication-approval"||v.Purpose=="correction-approval"{
    if (v.Role!="reviewer"||v.SubjectID!="reviewer-a")&&(v.Role!="publisher"||v.SubjectID!="publisher-a"){deny();return};session=v.SubjectID+"-publication"
   }else if v.Purpose=="review-decision"{if v.Role!="reviewer"||v.SubjectID!="reviewer-a"||v.SessionID!="review-session"||v.AuthorID!="author-a"||!digestValid(v.PolicyDigest){deny();return}}else{deny();return}
   out=r07IdentityProof{Scope:pg.scope,Environment:"production",SubjectID:v.SubjectID,SessionID:session,Role:v.Role,Purpose:v.Purpose,PolicyDigest:v.PolicyDigest,AuthorID:"author-a",Binding:v.Binding,DelegatedBy:"legal-mandate-a",DeviceID:"device-a",Roles:[]string{v.Role},IssuedAt:at,ExpiresAt:at.Add(20*time.Second),SessionIssuedAt:now.Add(-time.Minute),SessionExpiresAt:expires,AuthenticatedAt:now.Add(-time.Minute),MFAAt:now.Add(-time.Minute),DeviceVerifiedAt:at,MandateExpiresAt:expires,DeviceTrusted:currentMode!=13}
  case "author-session":
   if !isToken(authorToken){deny();return}
   out=C064AuthorSession{Scope:pg.scope,SubjectID:"author-a",SessionID:"author-session",Role:"author",Audience:"420compliance-author",CSRFToken:csrf,IssuedAt:now.Add(-time.Minute),ExpiresAt:expires,GrantExpiresAt:expires,AuthenticatedAt:now.Add(-time.Minute),MFAAt:now.Add(-time.Minute)}
  case "citation":
   var ref C064CitationRef;if json.Unmarshal(req.Input,&ref)!=nil{deny();return};if unified{if ref.SourceID!=unifiedRecord.Observation.SourceID||ref.Digest!=unifiedRecord.Observation.RawDigest||ref.Locator!="section:1"{deny();return};out=C064CitedText{C064CitationRef:ref,Excerpt:unifiedRecord.Provisions[0].OriginalText,RetrievedAt:unifiedRecord.Observation.RetrievedAt,Status:"PARSED_PENDING_REVIEW"}}else{out=C064CitedText{C064CitationRef:ref,Excerpt:"fixture citation",RetrievedAt:now.Add(-time.Minute),Status:"PARSED_PENDING_REVIEW"}}
  case "review-console-session":
   if !isToken(reviewToken){deny();return};out=C065Session{Scope:pg.scope,ReviewerID:"reviewer-a",SessionID:"review-session",Role:"reviewer",CSRFToken:csrf,ExpiresAt:expires}
  case "reviewer-grant":
   var v struct{ID,Domain,Jurisdiction string};if json.Unmarshal(req.Input,&v)!=nil||v.ID!="reviewer-a"||v.Domain!=pg.scope.Domain||v.Jurisdiction!=pg.scope.Jurisdiction{deny();return}
   d,e:=reviewDigest();if e!=nil{deny();return};out=ReviewerGrant{SubjectID:v.ID,DelegatedBy:"legal-mandate-a",Role:"reviewer",Domain:v.Domain,Jurisdiction:v.Jurisdiction,PolicyDigest:d,IssuedAt:now.Add(-time.Minute),ExpiresAt:expires,QualificationExpiresAt:expires}
  case "reviewer-session":
   if !isToken("review-session"){deny();return};out=ReviewerSession{SubjectID:"reviewer-a",SessionID:"review-session",Audience:"420compliance-review",IssuedAt:now.Add(-time.Minute),ExpiresAt:expires,AuthenticatedAt:now.Add(-time.Minute),MFAAuthenticatedAt:now.Add(-time.Minute)}
  case "operator-session","operator-web-session":
   id:="operator-session";if !isToken(operatorToken){if !browserActive.Load()||!isToken(haltToken){deny();return};id="operator-halt-session"};session:=C066OperatorSession{SubjectID:"operator-a",Role:"publisher_operator",Scope:pg.scope,SessionID:id,ExpiresAt:expires}
   if req.Operation=="operator-session"{out=session}else{out=C066HTTPSession{C066OperatorSession:session,CSRFToken:csrf}}
  case "author-logout","review-logout","operator-logout","auditor-logout":
   tokens:=map[string]string{"author-logout":authorToken,"review-logout":reviewToken,"operator-logout":operatorToken,"auditor-logout":auditToken};credential:=tokens[req.Operation];if !isToken(credential){deny();return};loggedOut.Store(credential,true);out=verified
  case "review-impact":
   var v struct{Draft C064DraftVersion;Impact ImpactReport};d,e:=reviewDigest();if (!browserActive.Load()&&!unified)||e!=nil||json.Unmarshal(req.Input,&v)!=nil||v.Draft.Scope!=pg.scope||v.Draft.ID!="draft1"||v.Draft.DocumentDigest!=d{deny();return};expected,e:=SimulatePolicyImpact([]SimulationFlow{{FlowID:"fixture-flow",OperationRef:"fixture-operation",Stage:"ACCEPT",Before:"DENY",After:"DENY",BeforePolicyDigest:fence.PolicyDigest,AfterPolicyDigest:d}});if e!=nil||c065Digest(expected)!=c065Digest(v.Impact){deny();return};out=verified
  case "review-signature":
   var v struct{ID,Key string;Payload,Signature []byte};if (!browserActive.Load()&&!unified)||json.Unmarshal(req.Input,&v)!=nil||v.ID!="reviewer-a"||v.Key!="browser-independent-key"||!ed25519.Verify(browserSigningPub,v.Payload,v.Signature){deny();return};out=verified
  case "source-status":out=[]SourceHealthDecision{}
  case "affected-apps":out=[]C066AffectedApp{}
  case "auditor-web-session":
   if !isToken(auditToken){deny();return};out=C067HTTPSession{Token:auditToken,CSRFToken:csrf,ExpiresAt:expires}
  case "auditor-session":
   if !isToken(auditToken){deny();return};out=C067AuditorSession{SubjectID:"auditor-a",SessionID:"audit-session",Scope:pg.scope,CaseID:func()string{if currentMode==26{return "case-b"};return "case-a"}(),Role:"auditor",ExpiresAt:expires}
  case "privacy-ref":out=C075Ref{Kind:"DRAFT",ID:"draft1"}
  case "case-evidence":
   if browserActive.Load(){var v struct{Session C067AuditorSession;Source,ID,Purpose string};if json.Unmarshal(req.Input,&v)!=nil||v.Session.CaseID!="case-a"||v.Session.Scope!=pg.scope||v.Source!="source-a"||v.ID!="evidence-a"||v.Purpose!="LEGAL_AUDIT"{deny();return}}
   observed:=evidenceObservedAt;if currentMode==30{observed=now.Add(time.Minute)}
   if unified{var v struct{Session C067AuditorSession;Source,ID,Purpose string};if json.Unmarshal(req.Input,&v)!=nil||v.Session.CaseID!="case-a"||v.Session.Scope!=pg.scope||v.Source!=unifiedRecord.Observation.SourceID||v.ID!="evidence-a"||v.Purpose!="LEGAL_AUDIT"{deny();return};out=C067EvidenceItem{SourceID:v.Source,EvidenceID:v.ID,Digest:unifiedRecord.RecordDigest,Status:"PARSED_PENDING_REVIEW",ObservedAt:unifiedRecord.Observation.RetrievedAt,PublicCitation:"section:1"}}else{out=C067EvidenceItem{SourceID:"source-a",EvidenceID:"evidence-a",Digest:Digest([]byte("fixture")),Status:"PARSED_PENDING_REVIEW",ObservedAt:observed,PublicCitation:"fixture citation"}}
  case "case-revalidate":
   if browserActive.Load()||unified{var v struct{Session C067AuditorSession;Source,ID,Purpose string};source:="source-a";if unified{source=unifiedRecord.Observation.SourceID};if json.Unmarshal(req.Input,&v)!=nil||v.Session.CaseID!="case-a"||v.Session.Scope!=pg.scope||v.Source!=source||v.ID!="evidence-a"||v.Purpose!="LEGAL_AUDIT"||currentMode==26{deny();return}}
   out=verified
  case "authorize-scheduler":out=verified
  case "publication-approval":
   var v struct{Before,After PublicationFence};if json.Unmarshal(req.Input,&v)!=nil{deny();return};a:=PublicationApproval{KeyID:"reviewer-1",ReviewerID:"reviewer-a",PublisherID:"publisher-a",Before:v.Before,After:v.After,ValidUntil:time.Now().UTC().Add(time.Minute)};b,_:=publicationApprovalBytes(a);a.Signature=ed25519.Sign(reviewerKey,b);out=a
  case "correction-approval":
   var v struct{History CorrectionHistory;IntentDigest string};if json.Unmarshal(req.Input,&v)!=nil||!digestValid(v.IntentDigest)||v.History.From.Scope!=fence.Scope{deny();return}
   a:=R07CorrectionApproval{KeyID:"reviewer-1",ReviewerID:"reviewer-a",PublisherID:"publisher-a",IntentDigest:v.IntentDigest,Before:v.History.From,After:v.History.To,ValidUntil:time.Now().UTC().Add(time.Minute)};raw,_:=r07CorrectionBytes(a);a.Signature=ed25519.Sign(reviewerKey,raw);out=a
  case "collection-plan":out=struct{AlreadyCommitted bool;ETag,LastModified string}{}
  case "commit-source-snapshot":
   var v struct{JobID string;Lease uint64;Snapshot Snapshot};if json.Unmarshal(req.Input,&v)!=nil||v.Lease==0||v.JobID==""||v.Snapshot.Digest!=Digest(v.Snapshot.Body)||!v.Snapshot.Archived{deny();return};snapshots.Add(1);out=verified
  case "deliver-invalidation":
   var v r08Request;if json.Unmarshal(req.Input,&v)!=nil||v.Purpose!="invalidation-delivery"{deny();return}
   var input struct{Subscriber string;Event ComplianceImpactEvent}
   if json.Unmarshal(v.Input,&input)!=nil||input.Subscriber!="doobr"||!VerifyComplianceImpact(input.Event,receiptPub){deny();return}
   if unified{if ConsumeComplianceImpact(q.Context(),input.Event,receiptPub,r15FenceReader{pg.a.Store})!=nil{deny();return}};notifications.Add(1);out=r08SignedFixture(v,serviceTrust,serviceKeys,time.Now().UTC())
  default:deny();return
  }
  data,_:=json.Marshal(out);response:=r03Response{Nonce:req.Nonce,Operation:req.Operation,Issuer:"r03-authority",Audience:req.Audience,Environment:req.Environment,Workload:req.Workload,Scope:req.Scope,InputDigest:Digest(req.Input),Generation:1,ExpiresAt:time.Now().UTC().Add(10*time.Second),Output:data}
  switch currentMode{case 2:response.Nonce="replay";case 3:response.Scope.Tenant="other";case 4:response.InputDigest=Digest(nil);case 5:response.Generation=0;case 6:response.ExpiresAt=time.Now().Add(-time.Second)}
  w.Header().Set("Content-Type","application/json");json.NewEncoder(w).Encode(response)
 }))
 provider.TLS=&tls.Config{MinVersion:tls.VersionTLS13,Certificates:[]tls.Certificate{managed.cert(t,authorityServerID,false)},ClientAuth:tls.RequireAndVerifyClientCert,ClientCAs:managed.roots};provider.StartTLS();defer provider.Close()
 listener,e:=net.Listen("tcp","127.0.0.1:0");if e!=nil{t.Fatal(e)};defer listener.Close()
 cfg:=r03PublicConfig(t);if assetDir:=os.Getenv("COMP_R12_PUBLIC");browserOnly&&assetDir!=""{cfg.PublicDirectory=assetDir};cfg.Mode="operational";cfg.TLSCertificate=scp;cfg.TLSKey=skp;cfg.Origin="https://"+listener.Addr().String()
 cfg.Operational=&R03OperationalConfig{Scope:pg.scope,CanonicalServices:serviceTrust,Managed:R03Provider{Origin:managed.server.URL,Issuer:managed.config.Issuer,Audience:managed.config.Audience,ClientIdentity:managed.config.ClientIdentity,ServerIdentity:managed.config.ServerIdentity,CAFile:caPath,CertificateFile:mcp,KeyFile:mkp,MinimumGeneration:1},
 Authority:R03Provider{Origin:provider.URL,Issuer:"r03-authority",Audience:"r03-runtime",ClientIdentity:authorityClientID,ServerIdentity:authorityServerID,CAFile:caPath,CertificateFile:acp,KeyFile:akp,MinimumGeneration:1},
 DatabaseHost:u.Hostname(),ManifestAudience:"doobr",PolicyKeyID:"managed-1",PolicyPublicKey:k.PublicKey,ReviewerKeyID:"reviewer-1",ReviewerPublicKey:reviewerPub,ReceiptIssuer:"420Compliance",ReceiptKeyID:"receipt-1",ReceiptPublicKey:receiptPub,RecoveryDSNFile:dsnPath,RecoveryIssuer:"recovery-fixture",RecoveryPublicKey:recoveryPub,RecoveryGeneration:2,PublicGuidanceHost:"compliance.example",PollSeconds:2,Sources:[]SourcePolicy{{ID:"fixture-source",URL:"https://example.invalid/official",Host:"example.invalid",MaxBytes:1024,MinInterval:time.Minute,AllowArchive:true}}}
 if policyMode{history:=filepath.Join(dir,"policy-history");if e=os.Mkdir(history,0700);e!=nil{t.Fatal(e)};cfg.Operational.PolicyPreparation=&R05RuntimeConfig{FactsIssuer:"facts-r05",FactsPublicKey:factPub,HistoryDirectory:history}}
 // Contradictory or unavailable production dependencies must not construct a runtime.
 for _,mutate:=range []func(*R03OperationalConfig){func(o *R03OperationalConfig){o.Authority.Origin=o.Managed.Origin},func(o *R03OperationalConfig){o.RecoveryGeneration=0},func(o *R03OperationalConfig){o.PolicyPublicKey=receiptPub},func(o *R03OperationalConfig){o.ReceiptPublicKey=reviewerPub},func(o *R03OperationalConfig){o.Authority.ServerIdentity="spiffe://wrong/authority"}}{
  bad:=cfg;copyOp:=*cfg.Operational;bad.Operational=&copyOp;mutate(bad.Operational)
  if opened,e:=OpenR03Runtime(ctx,bad);e==nil{opened.Close();t.Fatal("bad operational configuration accepted")}
 }
 r,e:=OpenR03Runtime(ctx,cfg);if e!=nil{t.Fatal("operational composition",e)};defer r.Close()
 invoke:=func(method,path,cookie,credential string,body any)*httptest.ResponseRecorder{
  var data []byte;if body!=nil{data,_=json.Marshal(body)}
  q:=httptest.NewRequest(method,cfg.Origin+path,bytes.NewReader(data));q.Header.Set("Content-Type","application/json");q.Header.Set("Origin",cfg.Origin);q.Header.Set("X-CSRF-Token",csrf)
  if cookie!=""{q.AddCookie(&http.Cookie{Name:"__Host-420Compliance"+cookie,Value:credential})}else if credential!=""{q.Header.Set("Authorization","Bearer "+credential)}
  w:=httptest.NewRecorder();r.ServeHTTP(w,q);return w
 }
 want:=func(w *httptest.ResponseRecorder,code int){t.Helper();if w.Code!=code{t.Fatalf("HTTP %d want %d: %s",w.Code,code,w.Body.String())}}
 want(invoke("GET","/health/ready","","",nil),200)

 if unified{
  // All fourteen stages share the same tenant, durable store, source/review
  // identities, policy fence and independently signed checkpoint lineage.
  // External source bytes, legal judgment, keys and facts are fixtures.
  report:=r15Report{FixtureBoundaries:[]string{"controlled authoritative source HTTP transport and signed source/status attestation","independent legal reviewer and managed signing keys","external identity/device/service grants and consumer facts","independent recovery checkpoint issuer and Notifications acknowledgement transport"}}
  mark:=func(n int,name string,v any){t.Helper();report.add(t,n,name,v)}
  id:="FED-ACT"
  collect:=func(text string,at time.Time,previous *R04Record)R04Record{
   o,body:=unifiedSource.observation(id,text,at,previous)
   att:=r04AttestorFunc(func(_ context.Context,s R04Source,snap Snapshot,err error,last *R04Record)(R04Observation,error){
    if err!=nil||s.Policy.ID!=id||snap.Digest!=o.RawDigest||!bytes.Equal(snap.Body,body)||((last==nil)!=(previous==nil)){return R04Observation{},ErrR04Evidence};if last!=nil&&last.RecordDigest!=previous.RecordDigest{return R04Observation{},ErrR04Evidence};return o,nil
   })
   rec,e:=unifiedSource.a.Collect(ctx,id,r04Transport(body,o.ContentType,200,o.ETag),att,at);if e!=nil||rec.State!="PREPARED_PENDING_REVIEW"||rec.PolicyActivated{t.Fatal("source collection",e,rec.State)};return rec
  }
  original:=collect("Fixture original operative requirement",now.Add(-2*time.Minute),nil)
  mark(1,"controlled source acquisition",original.Observation)
  if unifiedSource.a.VerifyHead(id,1,original.RecordDigest)!=nil{t.Fatal("source head")}
  mark(2,"immutable source evidence",original)
  unifiedRecord=collect("Fixture revised operative requirement",now.Add(-time.Minute),&original)
  if len(unifiedRecord.Changes.Changes)==0||len(unifiedRecord.Queue)==0||unifiedRecord.Changes.PolicyActivated{t.Fatal("change detection")}
  mark(3,"regulatory change and review queue",unifiedRecord)
  proposal:=AIExtractionProposal{SourceID:id,SnapshotDigest:unifiedRecord.Observation.RawDigest,Label:"UNTRUSTED_AI_PROPOSAL",SuggestedChange:"review revised fixture requirement",Spans:[]CitedSpan{{Locator:"section:1",Quote:"Fixture revised operative requirement"}}}
  proposed,e:=unifiedSource.a.Propose(ctx,id,unifiedRecord.RecordDigest,"fixture-model",Digest([]byte("fixture prompt")),AIProposalValidator{Proposer:fakeAIProposer{proposal:proposal},MaxTextBytes:4096},now)
  if e!=nil||proposed.PolicyActivated||proposed.Result.Authorized||!proposed.Result.ReviewRequired{t.Fatal("proposal",e)}
  mark(4,"untrusted amendment proposal",proposed)
  draft:=c064FixtureRequest();draft.Schema.LegalJurisdictionID=pg.scope.Jurisdiction;draft.Citations=[]C064CitationRef{{SourceID:id,Digest:unifiedRecord.Observation.RawDigest,Locator:"section:1"}}
  want(invoke("PUT","/api/v1/author/drafts/draft1","Author",authorToken,draft),200)
  console,ok:=r.review.(C065ReviewConsole);if !ok{t.Fatal("operational review console not installed")}
  storedDraft,e:=console.Service.Drafts.Load(ctx,pg.scope,"draft1","author-a",0);if e!=nil||len(storedDraft.Citations)!=1||storedDraft.Citations[0].C064CitationRef!=draft.Citations[0]{t.Fatal("source-bound draft",e)}
  impact,e:=SimulatePolicyImpact([]SimulationFlow{{FlowID:"fixture-flow",OperationRef:"fixture-operation",Stage:"ACCEPT",Before:"DENY",After:"DENY",BeforePolicyDigest:fence.PolicyDigest,AfterPolicyDigest:storedDraft.DocumentDigest}});if e!=nil{t.Fatal(e)}
  reviewReq:=C065ReviewInput{Draft:storedDraft,SessionID:"review-session",ReviewerID:"reviewer-a",ReviewerRole:"reviewer",Decision:"APPROVED_CANDIDATE",Impact:impact}
  candidate,e:=console.Service.PrepareCandidate(ctx,reviewReq);if e!=nil{t.Fatal("independent review preparation",e)}
  stamp:=candidate.At;var zero uint64
  signingBytes,e:=c065CandidatePayload(candidate,stamp,zero,reviewReq.SessionID);if e!=nil{t.Fatal(e)}
  reviewReq.Signature=C065ApprovalProof{SignerID:"reviewer-a",KeyID:"browser-independent-key",Signature:ed25519.Sign(browserSigningKey,signingBytes),SignedAt:&stamp,ExpectedReviewRevision:&zero,SessionID:reviewReq.SessionID}
  approved,e:=console.Service.Review(ctx,reviewReq);if e!=nil||approved.State!="APPROVED_CANDIDATE"||approved.DocumentDigest!=storedDraft.DocumentDigest{t.Fatal("durable independent review",e)}
  mark(5,"independent signed exact-version review",approved)
  // The fixture reviewer selects runtime rules; legal interpretation is
  // deliberately external. Bind the signed review and archived source to
  // the actual published fence and never infer authority from AI output.
  publish:=func(eventID string,revocation bool)(PublicationFence,SignedManifest,ComplianceImpactEvent){
   next:=fence;next.Sequence++;if revocation{next.RevocationEpoch++}
   nextRules:=[]Requirement{{ID:"r15-"+eventID,Fact:"verified",Mandatory:true}}
   raw,_:=json.Marshal(nextRules);next.PolicyDigest=Digest(raw);next.DependencyDigest=Digest([]byte(unifiedRecord.RecordDigest+approved.DocumentDigest))
   nm:=manifest;nm.Sequence=next.Sequence;nm.RevocationEpoch=next.RevocationEpoch;nm.PolicyDigest=next.PolicyDigest;nm.ReviewDigest=c065Digest(approved)
   signed,e:=r.control.SignScheduledManifest(ctx,r.managed,nm,time.Now().UTC());if e!=nil{t.Fatal("sign publication",e)}
   kind:="POLICY_CHANGED";if revocation{kind="POLICY_REVOKED"}
   event,e:=SignComplianceImpact(ComplianceImpactEvent{EventID:eventID,Scope:next.Scope,Sequence:next.Sequence,PolicyDigest:next.PolicyDigest,RevocationEpoch:next.RevocationEpoch,Kind:kind,IssuedAt:time.Now().UTC(),KeyID:"receipt-1"},receiptKey);if e!=nil{t.Fatal(e)}
   activation:=C072Activation{Before:fence,After:next,Signed:signed,ScheduledAt:time.Now().UTC().Add(-time.Second),Event:event,Subscribers:[]string{"doobr"}}
   want(invoke("POST","/api/v1/publisher/activation","",operatorToken,struct{ID string;Activation C072Activation}{eventID,activation}),202)
   leader,e:=r.rt.Durable.AcquireLeader(ctx,"ACTIVATION",r.workers.owner,time.Minute);if e!=nil{t.Fatal("activation lease",e)}
   r.workers.activation(ctx,leader)
   var state string;if e=pg.admin.QueryRowContext(ctx,"SELECT state FROM compliance_durable_jobs WHERE id=$1",eventID).Scan(&state);e!=nil||state!="COMPLETE"{t.Fatal("activation",state,e)}
   want(invoke("GET","/health/ready","","",nil),503)
   // Independent authority is advanced before a replacement process can serve.
   cp:=makeCheckpoint(first.Checkpoint.Generation+1,next);if e=ext.AdvanceSignedCheckpoint(ctx,first,cp,nil);e!=nil{t.Fatal(e)};if e=ext.WithCurrent(ctx,cp.Checkpoint,func(context.Context)error{return nil});e!=nil{t.Fatal(e)}
   want(invoke("GET","/health/ready","","",nil),503)
   r.Close();if _,e=pg.admin.ExecContext(ctx,"UPDATE public.compliance_job_leaders SET expires_at=clock_timestamp()-interval '1 second' WHERE name='ACTIVATION'");e!=nil{t.Fatal(e)}
   first=cp;fence=next;manifest=nm;policy=ReviewedPolicy{Manifest:signed,ReviewID:"review",ApprovalToken:"independent-approval-fixture",Rules:nextRules}
   cfg.Operational.RecoveryGeneration=cp.Checkpoint.Generation+1;r,e=OpenR03Runtime(ctx,cfg);if e!=nil{t.Fatal("cold restart",e)}
   want(invoke("GET","/health/ready","","",nil),200)
   return next,signed,event
  }
  next,signed,event:=publish("r15-amendment",false);defer func(){r.Close()}()
  mark(6,"signed policy and atomic activation",signed)
  if e=DeliverComplianceImpact(ctx,C072Outbox{Store:r.rt.Durable,Owner:r.workers.owner},r.broker,time.Now().UTC(),10);e!=nil{t.Fatal("initial invalidation",e)}
  decision:=C051DecisionRequest{TenantID:pg.scope.Tenant,OperationRef:"order-a",Stage:"ACCEPT",Action:"APPROVE_ELIGIBILITY",PolicyDigest:next.PolicyDigest,FactsDigest:Digest(fb)}
  response:=invoke("POST","/api/v1/evaluate","",token,decision);want(response,200);var evaluated C051Decision;if json.Unmarshal(response.Body.Bytes(),&evaluated)!=nil||evaluated.Outcome!="ALLOW"{t.Fatal("evaluation",response.Body.String())}
  wrong:=decision;wrong.TenantID="other";want(invoke("POST","/api/v1/evaluate","",token,wrong),403)
  mark(7,"authenticated current consumer evaluation",evaluated)
  _,_,_,_,order:=rm06Fixture(t);order.TenantID=pg.scope.Tenant
  response=invoke("POST","/api/v1/doobr/decision","",token,order);want(response,200);var envelope RM06Envelope;if json.Unmarshal(response.Body.Bytes(),&envelope)!=nil{t.Fatal("receipt envelope")}
  raw,e:=base64.RawURLEncoding.DecodeString(envelope.Payload);if e!=nil{t.Fatal(e)};var receipt RM06Receipt;if json.Unmarshal(raw,&receipt)!=nil||receipt.PolicyDigest!=next.PolicyDigest||receipt.ReviewDigest!=signed.Manifest.ReviewDigest{t.Fatal("receipt binding")}
  r15ConsumerVerify(t,dir,envelope,order,receiptPub,next,false)
  mark(8,"actual DOOBr signed receipt verification",struct{Envelope RM06Envelope;Receipt RM06Receipt;PublicKey []byte}{envelope,receipt,receiptPub})
  old:=next;newFence,_,revoked:=publish("r15-revocation",true)
  if newFence.RevocationEpoch<=old.RevocationEpoch||newFence.Sequence<=old.Sequence{t.Fatal("revocation fence")}
  mark(9,"policy revocation",revoked)
  if e=DeliverComplianceImpact(ctx,C072Outbox{Store:r.rt.Durable,Owner:r.workers.owner},r.broker,time.Now().UTC(),10);e!=nil||notifications.Load()!=2{t.Fatal("durable invalidation",e)}
  var acks int;if e=pg.admin.QueryRowContext(ctx,"SELECT count(*) FROM compliance_impact_outbox WHERE scope=$1 AND acknowledged",fence.Scope).Scan(&acks);e!=nil||acks!=2{t.Fatal("acknowledgements",acks,e)}
  mark(10,"durable consumer invalidations and acknowledgements",[]ComplianceImpactEvent{event,revoked})
  r15ConsumerVerify(t,dir,envelope,order,receiptPub,newFence,true)
  want(invoke("POST","/api/v1/doobr/decision","",token,order),403)
  stale:=invoke("POST","/api/v1/evaluate","",token,decision);if stale.Code==200{var d C051Decision;if json.Unmarshal(stale.Body.Bytes(),&d)!=nil||d.Outcome=="ALLOW"{t.Fatal("superseded decision allowed")}}
  mark(11,"superseded receipt and replay rejected",Digest(raw))
  r.Close();r,e=OpenR03Runtime(ctx,cfg);if e!=nil{t.Fatal("restart",e)};want(invoke("GET","/health/ready","","",nil),200)
  mark(12,"runtime cold restart",cfg.Operational.RecoveryGeneration)
  durable,e:=r.rt.Durable.Load(ctx,newFence.Scope);if e!=nil||!r03SameFence(durable,newFence)||unifiedSource.a.VerifyHead(id,2,unifiedRecord.RecordDigest)!=nil{t.Fatal("recovered state",e)}
  witness,e:=ext.ReadSigned(ctx,newFence.Scope);if e!=nil||!r03SameFence(witness.Checkpoint.Fence,newFence){t.Fatal("independent witness",e)}
  mark(13,"authoritative state without rollback",witness)
  ownerPub,ownerKey,_:=ed25519.GenerateKey(rand.Reader);privacyPub,privacyKey,_:=ed25519.GenerateKey(rand.Reader)
  retention:=C075Policy{Scope:pg.scope,Kind:"DRAFT",Version:1,RetainDays:30,ApprovalDigest:Digest([]byte("fixture retention")),OwnerID:"owner-a",ReviewerID:"privacy-reviewer",ExpiresAt:now.Add(time.Hour)}
  retention.OwnerSignature=ed25519.Sign(ownerKey,c075PolicyBytes(retention));retention.ReviewerSignature=ed25519.Sign(privacyKey,c075PolicyBytes(retention))
  if e=InstallC075RetentionPolicy(ctx,pg.admin,newFence.Scope,retention,C075SignedPolicies{Owners:map[string]ed25519.PublicKey{"owner-a":ownerPub},Reviewers:map[string]ed25519.PublicKey{"privacy-reviewer":privacyPub}});e!=nil{t.Fatal(e)}
  auditRequest:=map[string]any{"items":[]C067EvidenceRequest{{SourceID:id,EvidenceID:"evidence-a",Purpose:"LEGAL_AUDIT"}}}
  response=invoke("POST","/api/v1/auditor/evidence","Auditor",auditToken,auditRequest);want(response,200)
  var exported C067AuditorExport;if json.Unmarshal(response.Body.Bytes(),&exported)!=nil||exported.PolicyApproved||len(exported.Evidence)!=1||exported.Evidence[0].Digest!=unifiedRecord.RecordDigest||exported.ExportDigest!=Digest([]byte(id+"\x00evidence-a\x00"+unifiedRecord.RecordDigest+"\x00")){t.Fatal("independent audit export",response.Body.String())}
  sourceExport,e:=unifiedSource.a.Export(unifiedSource.grant(unifiedRecord,"EXPORT",now),now);if e!=nil||sourceExport.PolicyApproved||Digest(sourceExport.Original)!=unifiedRecord.Observation.RawDigest{t.Fatal("source export",e)}
  var auditCount int;if e=pg.admin.QueryRowContext(ctx,"SELECT count(*) FROM compliance_auditor_access WHERE evidence_id='evidence-a'").Scan(&auditCount);e!=nil||auditCount!=1{t.Fatal("durable audit",auditCount,e)}
  mark(14,"independent case-scoped audit and source digest verification",struct{Audit C067AuditorExport;Source EvidenceExport;DurableAccessCount int}{exported,sourceExport,auditCount})
  report.write(t)
  t.Log("COMP_R15_UNIFIED_PASS 14/14 continuous controlled stages")
  return
 }
 // Exercise the production runtime admission path, not only the isolated C074 wrapper.
 if !browserOnly&&!supplement&&!policyMode{
  for i:=0;i<cap(r.slots);i++{r.slots<-struct{}{}}
  want(invoke("GET","/private/author","Author",authorToken,nil),503)
  for _,path:=range []string{"/api/v1/operator/halt","/api/v1/author/logout","/api/v1/review/logout","/api/v1/operator/logout","/api/v1/auditor/logout"}{w:=invoke("POST",path,"","",nil);if w.Code!=401&&w.Code!=403{t.Fatalf("recovery reserve bypassed or blocked: %s HTTP %d",path,w.Code)}}
  want(invoke("GET","/api/v1/operator/halt","","",nil),503)
  for i:=0;i<cap(r.slots);i++{<-r.slots}
  for i:=0;i<cap(r.readinessSlots);i++{r.readinessSlots<-struct{}{}};want(invoke("GET","/health/ready","","",nil),503);for i:=0;i<cap(r.readinessSlots);i++{<-r.readinessSlots}
  var leases []func()
  for i:=0;i<16;i++{release,e:=r.admission.Acquire(ctx,"work");if e!=nil{t.Fatal("runtime distributed slot",i,e)};leases=append(leases,release)}
  want(invoke("GET","/private/author","Author",authorToken,nil),503)
  w:=invoke("POST","/api/v1/auditor/logout","","",nil);if w.Code!=401&&w.Code!=403{t.Fatal("distributed recovery reserve",w.Code)}
  for _,release:=range leases{release()}
  want(invoke("GET","/private/author","Author",authorToken,nil),200)
  t.Log("COMP_R13_RUNTIME_ADMISSION_PASS bounded work, distributed slots, readiness, restrictive recovery authorization")
 }
 if browserOnly{
  draft:=c064FixtureRequest();draft.Schema.LegalJurisdictionID=pg.scope.Jurisdiction
  want(invoke("PUT","/api/v1/author/drafts/draft1","Author",authorToken,draft),200)
  ownerPub,ownerKey,_:=ed25519.GenerateKey(rand.Reader);privacyPub,privacyKey,_:=ed25519.GenerateKey(rand.Reader)
  retention:=C075Policy{Scope:pg.scope,Kind:"DRAFT",Version:1,RetainDays:30,ApprovalDigest:Digest([]byte("fixture retention")),OwnerID:"owner-a",ReviewerID:"privacy-reviewer",ExpiresAt:now.Add(time.Hour)}
  retention.OwnerSignature=ed25519.Sign(ownerKey,c075PolicyBytes(retention));retention.ReviewerSignature=ed25519.Sign(privacyKey,c075PolicyBytes(retention))
  if e=InstallC075RetentionPolicy(ctx,pg.admin,fence.Scope,retention,C075SignedPolicies{Owners:map[string]ed25519.PublicKey{"owner-a":ownerPub},Reviewers:map[string]ed25519.PublicKey{"privacy-reviewer":privacyPub}});e!=nil{t.Fatal("signed retention fixture",e)}
  browserActive.Store(true)
  srv:=&http.Server{Handler:r,TLSConfig:&tls.Config{MinVersion:tls.VersionTLS13},ReadHeaderTimeout:5*time.Second};go srv.ServeTLS(listener,scp,skp);defer srv.Close()
  // Independently check the actual TLS endpoint with a pinned fixture root.
  roots:=x509.NewCertPool();cert,e:=x509.ParseCertificate(serverCert.Certificate[0]);if e!=nil{t.Fatal(e)};roots.AddCert(cert)
  client:=&http.Client{Transport:&http.Transport{TLSClientConfig:&tls.Config{MinVersion:tls.VersionTLS13,RootCAs:roots}},Timeout:5*time.Second}
  response,e:=client.Get(cfg.Origin+"/health/ready");if e!=nil||response.StatusCode!=200{t.Fatal("actual browser TLS origin unavailable",e)};response.Body.Close()
  key,e:=x509.MarshalPKCS8PrivateKey(browserSigningKey);if e!=nil{t.Fatal(e)}
  cmd:=exec.Command("node",os.Getenv("COMP_R12_BROWSER"));cmd.Env=append(os.Environ(),"R12_ORIGIN="+cfg.Origin,"R12_AUTHOR="+authorToken,"R12_REVIEW="+reviewToken,"R12_OPERATOR="+operatorToken,"R12_OPERATOR_HALT="+haltToken,"R12_AUDITOR="+auditToken,"R12_CONTROL="+control,"R12_SIGNER="+base64.StdEncoding.EncodeToString(key),"R12_POLICY_DIGEST="+fence.PolicyDigest)
  output,err:=cmd.CombinedOutput();t.Log(string(output));if err!=nil{t.Fatal("browser qualification",err)}
  var drafts,reviews,audits,halts int
  for _,q:=range []struct{query string;value *int}{{"SELECT count(*) FROM compliance_author_versions WHERE tenant=$1",&drafts},{"SELECT count(*) FROM compliance_review_versions WHERE tenant=$1",&reviews},{"SELECT count(*) FROM compliance_auditor_access WHERE tenant=$1",&audits}}{if e=pg.admin.QueryRowContext(ctx,q.query,pg.scope.Tenant).Scan(q.value);e!=nil{t.Fatal(e)}}
  if e=pg.admin.QueryRowContext(ctx,"SELECT count(*) FROM compliance_durable_halts WHERE scope=$1",fence.Scope).Scan(&halts);e!=nil{t.Fatal(e)}
  if os.Getenv("COMP_R12_REMAINING")=="1"{
    if drafts!=1||reviews!=0||audits<2||halts!=1{t.Fatalf("durable remaining browser evidence drafts=%d reviews=%d audits=%d halts=%d",drafts,reviews,audits,halts)}
   }else if drafts<3||reviews!=4||audits<2||halts!=1{t.Fatalf("durable browser evidence drafts=%d reviews=%d audits=%d halts=%d",drafts,reviews,audits,halts)}
   var stored string;if e=pg.admin.QueryRowContext(ctx,"SELECT purpose FROM compliance_auditor_access WHERE evidence_id='evidence-a' LIMIT 1").Scan(&stored);e!=nil||strings.Contains(stored,"LEGAL_AUDIT"){t.Fatal("unprotected durable audit log",e)}
  t.Logf("COMP_R12_DURABLE_BROWSER_PASS drafts=%d reviews=%d audits=%d halts=%d",drafts,reviews,audits,halts)
  return
 }
 if !supplement&&!policyMode{
  q:=r10FixtureRequest(pg.scope.Tenant,"420location")
  w:=invoke("POST","/api/v1/consumer-discovery","",token,q);want(w,200)
  var result R10DiscoveryResult;if json.Unmarshal(w.Body.Bytes(),&result)!=nil||len(result.VisibleIDs)!=1||result.TransactionAuthorized{t.Fatalf("consumer discovery %+v",result)}
  w=invoke("GET","/api/v1/guidance?region=BC","","",nil);want(w,200);if !strings.Contains(w.Body.String(),"REVIEWED"){t.Fatal(w.Body.String())}
  mode.Store(22);w=invoke("POST","/api/v1/consumer-discovery","",token,q);want(w,200);if json.Unmarshal(w.Body.Bytes(),&result)!=nil||len(result.VisibleIDs)!=0{t.Fatal("withdrawn result visible")}
  w=invoke("GET","/api/v1/guidance?region=BC","","",nil);want(w,200);if strings.Contains(w.Body.String(),"REVIEWED"){t.Fatal("expired guidance visible")}
  mode.Store(23);want(invoke("POST","/api/v1/consumer-discovery","",token,q),503);want(invoke("GET","/api/v1/guidance?region=BC","","",nil),503)
  mode.Store(18);want(invoke("POST","/api/v1/consumer-discovery","",token,q),503);want(invoke("GET","/api/v1/guidance?region=BC","","",nil),503)
  mode.Store(0);q.Tenant="other-tenant";want(invoke("POST","/api/v1/consumer-discovery","",token,q),403)
 }
 if supplement {
  // The actual PostgreSQL primary rejects new connections after its existing
  // role-bound sessions are terminated. Neither database uses a mock.
  for _,target:=range []struct{role string;admin *PostgreSQLPublicationStore}{
   {role,&PostgreSQLPublicationStore{DB:pg.admin}},{recRole,recAdmin},
  }{
   if _,e=target.admin.DB.ExecContext(ctx,"ALTER ROLE "+pq.QuoteIdentifier(target.role)+" NOLOGIN");e!=nil{t.Fatal(e)}
   // Always restore this disposable role, even if the denial assertion fails.
   func(){
    defer func(){if _,e:=target.admin.DB.Exec("ALTER ROLE "+pq.QuoteIdentifier(target.role)+" LOGIN");e!=nil{t.Errorf("restore fixture login: %v",e)}}()
    if _,e=target.admin.DB.ExecContext(ctx,"SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE usename=$1 AND pid<>pg_backend_pid()",target.role);e!=nil{t.Fatal(e)}
    want(invoke("GET","/health/live","","",nil),200)
    want(invoke("GET","/health/ready","","",nil),503)
    want(invoke("GET","/private/author","Author",authorToken,nil),503)
   }()
   want(invoke("GET","/health/ready","","",nil),200)
  }
  // A privileged recovery reader must never construct an operational runtime.
  bad:=cfg;copyOp:=*cfg.Operational;bad.Operational=&copyOp
  elevated:=filepath.Join(dir,"elevated-recovery.dsn")
  if e=os.WriteFile(elevated,[]byte(recoveryDSN),0600);e!=nil{t.Fatal(e)}
  bad.Operational.RecoveryDSNFile=elevated
  if opened,e:=OpenR03Runtime(ctx,bad);e==nil{opened.Close();t.Fatal("privileged recovery connection accepted")}
  // A worker really holds a durable lease when its network request is cancelled.
  entered:=make(chan struct{});workCtx,cancelWork:=context.WithCancel(ctx);defer cancelWork()
  r.workers.fetcher.Client=&http.Client{Transport:r03TestTransport(func(q *http.Request)(*http.Response,error){close(entered);<-q.Context().Done();return nil,q.Context().Err()})}
  oldLeader,e:=r.rt.Durable.AcquireLeader(ctx,"COLLECTION",r.workers.owner,time.Minute);if e!=nil{t.Fatal(e)}
  r.workers.schedule(ctx)
  done:=make(chan struct{});go func(){r.workers.collection(workCtx,oldLeader);close(done)}()
  select{case <-entered:case <-time.After(5*time.Second):t.Fatal("collection never entered source fetch")}
  cancelWork();select{case <-done:case <-time.After(5*time.Second):t.Fatal("cancelled collection did not stop")}
  var id,state string;var tokenBefore,attemptBefore uint64
  if e=pg.admin.QueryRowContext(ctx,"SELECT id,state,token,attempts FROM public.compliance_durable_jobs WHERE kind='COLLECTION'").Scan(&id,&state,&tokenBefore,&attemptBefore);e!=nil||state!="LEASED"||attemptBefore!=1||tokenBefore==0||snapshots.Load()!=0{t.Fatal("interrupted job not retained as a recoverable lease",e,state)}
  // Advance only disposable test clock state, avoiding a one-minute sleep.
  if _,e=pg.admin.ExecContext(ctx,"UPDATE public.compliance_job_leaders SET expires_at=clock_timestamp()-interval '1 second' WHERE name='COLLECTION'");e!=nil{t.Fatal(e)}
  if _,e=pg.admin.ExecContext(ctx,"UPDATE public.compliance_durable_jobs SET lease_until=clock_timestamp()-interval '1 second' WHERE id=$1",id);e!=nil{t.Fatal(e)}
  replacement,e:=newR03Workers(r);if e!=nil{t.Fatal(e)}
  replacement.fetcher.Client=&http.Client{Transport:r03TestTransport(func(q *http.Request)(*http.Response,error){return &http.Response{StatusCode:200,Header:http.Header{"Content-Type":[]string{"text/html"}},Body:io.NopCloser(strings.NewReader("<p>recovered fixture source</p>")),Request:q},nil})}
  freshLeader,e:=r.rt.Durable.AcquireLeader(ctx,"COLLECTION",replacement.owner,time.Minute);if e!=nil||freshLeader.Token<=oldLeader.Token{t.Fatal("new leader not fenced",e)}
  replacement.collection(ctx,freshLeader)
  var tokenAfter,attemptAfter uint64
  if e=pg.admin.QueryRowContext(ctx,"SELECT state,token,attempts FROM public.compliance_durable_jobs WHERE id=$1",id).Scan(&state,&tokenAfter,&attemptAfter);e!=nil||state!="COMPLETE"||tokenAfter<=tokenBefore||attemptAfter!=2||snapshots.Load()!=1{t.Fatal("interrupted job not recovered",e,state)}
  if r.rt.Durable.FinishJob(ctx,oldLeader,C072Job{ID:id,Kind:"COLLECTION",Owner:oldLeader.Owner,Token:tokenBefore,Attempts:1},true)==nil{t.Fatal("stale worker finished recovered job")}
  t.Log("PASS: application and independent recovery PostgreSQL login outages deny readiness/private access; availability recovers; privileged recovery reader denied; actual cancelled durable source collection is reclaimed by a fenced replacement")
  return
 }
 decision:=C051DecisionRequest{TenantID:pg.scope.Tenant,OperationRef:"order-a",Stage:"ACCEPT",Action:"APPROVE_ELIGIBILITY",PolicyDigest:fence.PolicyDigest,FactsDigest:Digest(fb)}
 resp:=invoke("POST","/api/v1/evaluate","",token,decision);want(resp,200);var d C051Decision;if json.Unmarshal(resp.Body.Bytes(),&d)!=nil||d.Outcome!="ALLOW"{t.Fatal("no real evaluator result",resp.Body.String())}
 wrong:=decision;wrong.TenantID="other";want(invoke("POST","/api/v1/evaluate","",token,wrong),403)
 for _,m:=range []int32{14,15,16}{mode.Store(m);v:=invoke("POST","/api/v1/evaluate","",token,decision);if v.Code==200{t.Fatal("unavailable, revoked or stale canonical authority accepted",m,v.Body.String())}}
 mode.Store(0)
 if !policyMode{
  for _,action:=range []string{"PAY_PREAUTH","PAY_CAPTURE","WALLET_PRESENT"}{
   request:=decision;request.Action=action
   want(invoke("POST","/api/v1/evaluate","",token,request),200)
   mode.Store(17);v:=invoke("POST","/api/v1/evaluate","",token,request)
   if v.Code==200{var d C051Decision;if json.Unmarshal(v.Body.Bytes(),&d)!=nil||d.Outcome=="ALLOW"{t.Fatal("revoked independent Wallet/Pay fact allowed")}}
   mode.Store(0)
  }
  regional:=RM08RegionRequest{TenantID:pg.scope.Tenant,PrivateRegionID:"private-region",RegionID:rm08Region,LocationPlaceID:"place-a",Operation:"public-regional-presence-v2",Challenge:Digest([]byte("regional"))}
  regctx:=context.WithValue(ctx,r03TokenKey{},token)
  if v,e:=r.broker.VerifyRegionalDiscovery(regctx,regional,fence.PolicyDigest,time.Now().UTC());e!=nil||!v.PublicDiscovery{t.Fatal("canonical regional broker path",e)}
  mode.Store(18);if _,e:=r.broker.VerifyRegionalDiscovery(regctx,regional,fence.PolicyDigest,time.Now().UTC());e==nil{t.Fatal("revoked Location proof accepted")};mode.Store(0)
 }
 if policyMode{
  if retained.Load()!=1{t.Fatal("R05 history not witnessed")}
  _,_,_,_,order:=rm06Fixture(t);order.TenantID=pg.scope.Tenant;want(invoke("POST","/api/v1/doobr/decision","",token,order),403) // no signed R05 assessment supplied for this ordinary action
  entries,e:=os.ReadDir(cfg.Operational.PolicyPreparation.HistoryDirectory);if e!=nil||len(entries)!=1{t.Fatal("encrypted R05 record absent",e)}
  prep:=r.api.Backend.(r03Backend).preparation
  digest:=strings.TrimSuffix(entries[0].Name(),".json");record,e:=prep.Archive.Read(ctx,prep.Trust,digest);if e!=nil||record.Outcome!="REVIEWED_CANDIDATE_AUTHORIZATION_REQUIRED"||record.PolicyAuthorized||record.RuntimeRuleOutcome!="ALLOW"||record.Policy.RuntimeReviewDigest!=manifest.ReviewDigest||len(record.Policy.RuntimeRules)!=len(rules){t.Fatal("runtime history replay",e)}
  mode.Store(12);signedResp:=invoke("POST","/api/v1/doobr/decision","",token,order);want(signedResp,200)
  var signedEnvelope RM06Envelope;if json.Unmarshal(signedResp.Body.Bytes(),&signedEnvelope)!=nil{t.Fatal("invalid decision envelope")};payload,_:=base64.RawURLEncoding.DecodeString(signedEnvelope.Payload);sig,_:=base64.RawURLEncoding.DecodeString(signedEnvelope.Signature);if !ed25519.Verify(receiptPub,payload,sig)||retained.Load()!=2{t.Fatal("R05-gated receipt not signed or retained")}
  for _,m:=range []int32{7,8,9,10}{mode.Store(m);want(invoke("POST","/api/v1/evaluate","",token,decision),503)}
  mode.Store(11);want(invoke("POST","/api/v1/evaluate","",token,decision),503)
  mode.Store(0);want(invoke("GET","/health/ready","","",nil),503)
  t.Log("PASS: configured R05 runtime, exact signed scope/facts, encrypted retained history, missing assessment, substitution and witness outage rejected, actual PostgreSQL concurrent publication denied")
  return
 }
 _,_,_,_,order:=rm06Fixture(t);order.TenantID=pg.scope.Tenant
 resp=invoke("POST","/api/v1/doobr/decision","",token,order);want(resp,200);var envelope RM06Envelope;if json.Unmarshal(resp.Body.Bytes(),&envelope)!=nil{t.Fatal("signed envelope")};payload,_:=base64.RawURLEncoding.DecodeString(envelope.Payload);sig,_:=base64.RawURLEncoding.DecodeString(envelope.Signature);if !ed25519.Verify(receiptPub,payload,sig){t.Fatal("forged receipt")}
 want(invoke("POST","/api/v1/doobr/decision","",token,order),403) // actual PostgreSQL one-use challenge
 for _,m:=range []int32{19,20,21}{mode.Store(m);attempt:=order;attempt.Challenge=c073Nonce();want(invoke("POST","/api/v1/doobr/decision","",token,attempt),403)}
 mode.Store(0)
 for _,route:=range []string{"/private/author","/private/review","/private/operator"}{want(invoke("GET",route,"","",nil),401)}
 draft:=c064FixtureRequest();draft.Schema.LegalJurisdictionID=pg.scope.Jurisdiction
 want(invoke("PUT","/api/v1/author/drafts/draft1","Author",authorToken,draft),200)
 want(invoke("GET","/api/v1/review/drafts/draft1","Reviewer",reviewToken,nil),200)
 want(invoke("GET","/api/v1/operator/dashboard","Operator",operatorToken,nil),200)
 req:=ReviewAuthorizationRequest{ReviewerID:"reviewer-a",AuthorID:"author-a",SessionID:"review-session",Domain:pg.scope.Domain,Jurisdiction:pg.scope.Jurisdiction,PolicyDigest:Digest([]byte("r07-reviewed-draft")),Role:"reviewer",Now:time.Now().UTC()}
 if _,e:=AuthorizeReview(ctx,r.broker,req);e!=nil{t.Fatal("actual independent reviewer mandate",e)}
 mode.Store(13)
 if _,e:=r.broker.VerifyAuthorSession(ctx,authorToken);e==nil{t.Fatal("author device denial bypass")}
 if _,e:=r.broker.VerifyReviewConsoleSession(ctx,reviewToken);e==nil{t.Fatal("reviewer device denial bypass")}
 if _,e:=r.broker.VerifyOperator(ctx,operatorToken);e==nil{t.Fatal("operator device denial bypass")}
 if _,e:=r.broker.VerifyAuditor(ctx,auditToken);e==nil{t.Fatal("auditor device denial bypass")}
 if _,e:=AuthorizeReview(ctx,r.broker,req);e==nil{t.Fatal("review mandate without device assurance")}
 mode.Store(0)
 want(invoke("POST","/api/v1/operator/release","Operator",operatorToken,nil),403)
 auditRequest:=map[string]any{"items":[]C067EvidenceRequest{{SourceID:"source-a",EvidenceID:"evidence-a",Purpose:"LEGAL_AUDIT"}}}
 want(invoke("POST","/api/v1/auditor/evidence","Auditor",auditToken,auditRequest),403) // no signed retention policy
 ownerPub,ownerKey,_:=ed25519.GenerateKey(rand.Reader);privacyPub,privacyKey,_:=ed25519.GenerateKey(rand.Reader)
 retention:=C075Policy{Scope:pg.scope,Kind:"DRAFT",Version:1,RetainDays:30,ApprovalDigest:Digest([]byte("fixture retention")),OwnerID:"owner-a",ReviewerID:"privacy-reviewer",ExpiresAt:now.Add(time.Hour)}
 retention.OwnerSignature=ed25519.Sign(ownerKey,c075PolicyBytes(retention));retention.ReviewerSignature=ed25519.Sign(privacyKey,c075PolicyBytes(retention))
 if e=InstallC075RetentionPolicy(ctx,pg.admin,fence.Scope,retention,C075SignedPolicies{Owners:map[string]ed25519.PublicKey{"owner-a":ownerPub},Reviewers:map[string]ed25519.PublicKey{"privacy-reviewer":privacyPub}});e!=nil{t.Fatal("signed retention fixture",e)}
 want(invoke("POST","/api/v1/auditor/evidence","Auditor",auditToken,auditRequest),200)

 var stored string;if e=pg.admin.QueryRowContext(ctx,"SELECT document::text FROM compliance_author_versions WHERE draft_id='draft1'").Scan(&stored);e!=nil||strings.Contains(stored,"fixture citation")||!strings.Contains(stored,"ciphertext"){t.Fatal("unprotected private draft",e)}
 if e=pg.admin.QueryRowContext(ctx,"SELECT purpose FROM compliance_auditor_access WHERE evidence_id='evidence-a'").Scan(&stored);e!=nil||strings.Contains(stored,"LEGAL_AUDIT"){t.Fatal("unprotected audit log",e)}
 for _,m:=range []int32{1,2,3,4,5,6}{mode.Store(m);want(invoke("GET","/health/ready","","",nil),503)}
 mode.Store(0);want(invoke("GET","/health/ready","","",nil),200)
 // Credential rotation invalidates the bound runtime until explicitly restarted.
 managed.mu.Lock();originalDSN:=managed.dsn;managed.dsn=strings.Replace(originalDSN,"c072-disposable-fixture","rotated-fixture",1);managed.mu.Unlock()
 want(invoke("GET","/health/ready","","",nil),503)
 managed.mu.Lock();managed.dsn=originalDSN;managed.mu.Unlock()
 // Real durable lease and worker processing; only network source response is a test fixture.
 r.workers.fetcher.Client=&http.Client{Transport:r03TestTransport(func(q *http.Request)(*http.Response,error){return &http.Response{StatusCode:200,Header:http.Header{"Content-Type":[]string{"text/html"}},Body:io.NopCloser(strings.NewReader("<p>fixture official source</p>")),Request:q},nil})}
 collection,e:=r.rt.Durable.AcquireLeader(ctx,"COLLECTION",r.workers.owner,time.Minute);if e!=nil{t.Fatal(e)}
 r.workers.schedule(ctx);r.workers.collection(ctx,collection)
 if snapshots.Load()!=1{t.Fatal("durable collection did not commit")}
 var state string;if e=pg.admin.QueryRowContext(ctx,"SELECT state FROM compliance_durable_jobs WHERE kind='COLLECTION'").Scan(&state);e!=nil||state!="COMPLETE"{t.Fatal("collection not completed",e,state)}
 // Queue through authenticated publisher route, sign remotely, then execute the
 // existing atomic activation/outbox transaction using the independent reviewer.
 next:=fence;next.Sequence++;next.PolicyDigest=Digest([]byte("next-reviewed-policy"))
 nm:=manifest;nm.Sequence=next.Sequence;nm.PolicyDigest=next.PolicyDigest
 signed,e:=r.control.SignScheduledManifest(ctx,r.managed,nm,time.Now().UTC());if e!=nil{t.Fatal("managed signer",e)}
 event,e:=SignComplianceImpact(ComplianceImpactEvent{EventID:"event-r03",Scope:next.Scope,Sequence:next.Sequence,PolicyDigest:next.PolicyDigest,RevocationEpoch:next.RevocationEpoch,Kind:"POLICY_CHANGED",IssuedAt:now,KeyID:"receipt-1"},receiptKey);if e!=nil{t.Fatal(e)}
 history:=[]byte("historical decision error evidence")
 plan,e:=PlanCorrection(fence,CorrectionCandidate{Target:next,SourceDigest:Digest([]byte("corrected source")),ReviewDigest:nm.ReviewDigest,LegalApprovalExpiresAt:next.ExpiresAt,ApprovedNow:true,CurrentLawVerified:true,ScopeVerified:true,ReviewerID:"reviewer-a",PublisherID:"publisher-a",AuthorID:"author-a",Reason:"independently reviewed correction"},history,time.Now().UTC());if e!=nil{t.Fatal("correction plan",e)}
 activation:=C072Activation{Before:fence,After:next,Signed:signed,ScheduledAt:now.Add(-time.Second),Event:event,Subscribers:[]string{"doobr"},Correction:&R07CorrectionIntent{Plan:plan,ErrorEvidence:history}}
 if e:=r.rt.Publisher.(SignedIndependentPublicationAuthority).VerifyCorrection(ctx,*activation.Correction);e!=nil{t.Fatal("actual independent correction approval",e)}
 mode.Store(13);if e:=r.rt.Publisher.(SignedIndependentPublicationAuthority).VerifyCorrection(ctx,*activation.Correction);e==nil{t.Fatal("correction accepted without current device assurance")};mode.Store(0)
 want(invoke("POST","/api/v1/publisher/activation","",operatorToken,struct{ID string;Activation C072Activation}{"activate-r03",activation}),202)
 leader,e:=r.rt.Durable.AcquireLeader(ctx,"ACTIVATION",r.workers.owner,time.Minute);if e!=nil{t.Fatal(e)};r.workers.activation(ctx,leader)
 if e=pg.admin.QueryRowContext(ctx,"SELECT state FROM compliance_durable_jobs WHERE id='activate-r03'").Scan(&state);e!=nil||state!="COMPLETE"{t.Fatal("activation not complete",e,state)}
 want(invoke("GET","/health/ready","","",nil),503)
 // Only separate authority advances the signed checkpoint and reissues release.
 second:=makeCheckpoint(2,next);if e=ext.AdvanceSignedCheckpoint(ctx,first,second,nil);e!=nil{t.Fatal("advance independent checkpoint",e)}
 if e=ext.WithCurrent(ctx,second.Checkpoint,func(context.Context)error{return nil});e!=nil{t.Fatal(e)}
 want(invoke("GET","/health/ready","","",nil),503)
 r.Close();cfg.Operational.RecoveryGeneration=3
 r,e=OpenR03Runtime(ctx,cfg);if e!=nil{t.Fatal("cold restart",e)};defer r.Close()
 want(invoke("GET","/health/ready","","",nil),200)
 if e=DeliverComplianceImpact(ctx,C072Outbox{Store:r.rt.Durable,Owner:r.workers.owner},r.broker,time.Now().UTC(),10);e!=nil||notifications.Load()!=1{t.Fatal("outbox delivery",e)}
 var ack bool;if e=pg.admin.QueryRowContext(ctx,"SELECT acknowledged FROM compliance_impact_outbox WHERE event_id='event-r03'").Scan(&ack);e!=nil||!ack{t.Fatal("missing outbox acknowledgement",e)}
 // Revoked release, despite a live process and intact application database.
 if _,e=recAdmin.DB.ExecContext(ctx,"DELETE FROM public.c076_release_permits WHERE scope=$1",fence.Scope);e!=nil{t.Fatal(e)}
 want(invoke("GET","/health/live","","",nil),200);want(invoke("GET","/health/ready","","",nil),503);want(invoke("GET","/private/author","Author",authorToken,nil),503)
 liveCtx,stopLive:=context.WithCancel(ctx);defer stopLive();done:=make(chan error,1);go func(){done<-r.serve(liveCtx,listener)}()
 httpClient:=&http.Client{Transport:&http.Transport{TLSClientConfig:&tls.Config{MinVersion:tls.VersionTLS13,RootCAs:managed.roots}},Timeout:5*time.Second}
 for _,v:=range []struct{path string;code int}{{"/health/live",200},{"/health/ready",503},{"/private/author",503}}{response,e:=httpClient.Get(cfg.Origin+v.path);if e!=nil{t.Fatal("actual TLS server",e)};_,_=io.Copy(io.Discard,response.Body);response.Body.Close();if response.StatusCode!=v.code{t.Fatal("actual TLS route",v.path,response.StatusCode)}}
 // Deliberately retain an incomplete TLS handshake and an idle keep-alive.
 half,e:=net.Dial("tcp",listener.Addr().String());if e!=nil{t.Fatal(e)};defer half.Close()
 stopLive();select{case e=<-done:if e!=nil{t.Fatal("operational shutdown",e)};case <-time.After(6*time.Second):t.Fatal("operational shutdown deadline")}
 _=half.SetReadDeadline(time.Now().Add(time.Second));var scratch [1]byte;if _,e=half.Read(scratch[:]);e==nil{t.Fatal("incomplete handshake not closed")};httpClient.CloseIdleConnections()
 t.Log("PASS: protected PostgreSQL, independent cluster and release, authenticated mTLS authority, real evaluator and remote signature, private routes, encrypted author/audit, durable collection/activation/outbox, cold restart, revoked permit")
}
