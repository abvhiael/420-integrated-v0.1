package complianceauth

import (
 "context"
 "crypto/ed25519"
 "crypto/tls"
 "crypto/x509"
 "database/sql"
 "errors"
 "io"
 "net"
 "net/http"
 "net/url"
 "os"
 "path/filepath"
 "strings"
 "sync"
 "sync/atomic"
 "time"
)

var ErrR03Config=errors.New("compliance runtime configuration invalid")
var ErrR03Dependency=errors.New("compliance runtime dependency unavailable")

// Public-only mode is explicitly non-operational. No synthetic authority or
// in-memory private store exists in this executable.
type R03Config struct{
 Mode string
 Listen string
 PublicDirectory string
 Origin string
 TLSCertificate string
 TLSKey string
 ShutdownSeconds int
 Operational *R03OperationalConfig
}
type R03Provider struct{
 Origin,Issuer,Audience,ClientIdentity,ServerIdentity,CAFile,CertificateFile,KeyFile string
 MinimumGeneration uint64
}
type R03OperationalConfig struct{
 Scope C064AuthorScope
 Managed,Authority R03Provider
 DatabaseHost string
 ManifestAudience string
 PolicyKeyID string
 PolicyPublicKey []byte
 ReviewerKeyID string
 ReviewerPublicKey []byte
 ReceiptIssuer,ReceiptKeyID string
 ReceiptPublicKey []byte
 RecoveryDSNFile,RecoveryIssuer string
 RecoveryPublicKey []byte
 RecoveryGeneration uint64
 PublicGuidanceHost string
 Sources []SourcePolicy
 PollSeconds int
 PolicyPreparation *R05RuntimeConfig
 CanonicalServices R08ServiceConfig
}
func r03Origin(s string)bool{u,e:=url.Parse(s);return e==nil&&u.Scheme=="https"&&u.Hostname()!=""&&u.User==nil&&u.Path==""&&u.RawQuery==""&&u.Fragment==""}
func r03PublicKey(k []byte)bool{if len(k)!=ed25519.PublicKeySize{return false};var any byte;for _,v:=range k{any|=v};return any!=0}
func r03Regular(path string,secret bool)bool{
 if path==""||!filepath.IsAbs(path){return false};st,e:=os.Stat(path);return e==nil&&st.Mode().IsRegular()&&(!secret||st.Mode().Perm()&0077==0)
}
func r03ProviderValid(p R03Provider)bool{
 return r03Origin(p.Origin)&&c051Scope(p.Issuer)&&c051Scope(p.Audience)&&c073Identity(p.ClientIdentity)&&c073Identity(p.ServerIdentity)&&p.ClientIdentity!=p.ServerIdentity&&p.MinimumGeneration>0&&r03Regular(p.CAFile,false)&&r03Regular(p.CertificateFile,false)&&r03Regular(p.KeyFile,true)
}
func(c R03Config) Validate()error{
 host,port,e:=net.SplitHostPort(c.Listen);if e!=nil||port==""||host!=""&&net.ParseIP(host)==nil||c.ShutdownSeconds<1||c.ShutdownSeconds>60||c.PublicDirectory==""||!filepath.IsAbs(c.PublicDirectory){return ErrR03Config}
 if _,e:=net.LookupPort("tcp",port);e!=nil{return ErrR03Config}
 if (c.TLSCertificate=="")!=(c.TLSKey==""){return ErrR03Config}
 if c.TLSCertificate!=""&&(!r03Regular(c.TLSCertificate,false)||!r03Regular(c.TLSKey,true)){return ErrR03Config}
 if c.Mode=="public-only"{if c.Operational!=nil{return ErrR03Config};return nil}
 if c.Mode!="operational"||c.Operational==nil||!r03Origin(c.Origin)||c.TLSCertificate==""{return ErrR03Config}
 o:=c.Operational
 if !c051Scope(o.Scope.Tenant)||!c051Scope(o.Scope.Domain)||!c051Scope(o.Scope.Jurisdiction)||!r03ProviderValid(o.Managed)||!r03ProviderValid(o.Authority)||o.Managed.Origin==o.Authority.Origin||o.Managed.ServerIdentity==o.Authority.ServerIdentity||o.DatabaseHost==""||strings.ContainsAny(o.DatabaseHost,",/\\ \n\r")||o.ManifestAudience!="doobr"||!c051Scope(o.PolicyKeyID)||!c051Scope(o.ReceiptIssuer)||!c051Scope(o.ReceiptKeyID)||o.PolicyKeyID==o.ReceiptKeyID||!r03PublicKey(o.PolicyPublicKey)||!c051Scope(o.ReviewerKeyID)||o.ReviewerKeyID==o.PolicyKeyID||o.ReviewerKeyID==o.ReceiptKeyID||!r03PublicKey(o.ReviewerPublicKey)||ed25519.PublicKey(o.ReviewerPublicKey).Equal(ed25519.PublicKey(o.PolicyPublicKey))||ed25519.PublicKey(o.ReviewerPublicKey).Equal(ed25519.PublicKey(o.ReceiptPublicKey))||ed25519.PublicKey(o.ReviewerPublicKey).Equal(ed25519.PublicKey(o.RecoveryPublicKey))||!r03PublicKey(o.ReceiptPublicKey)||!r03PublicKey(o.RecoveryPublicKey)||ed25519.PublicKey(o.PolicyPublicKey).Equal(ed25519.PublicKey(o.ReceiptPublicKey))||ed25519.PublicKey(o.PolicyPublicKey).Equal(ed25519.PublicKey(o.RecoveryPublicKey))||ed25519.PublicKey(o.ReceiptPublicKey).Equal(ed25519.PublicKey(o.RecoveryPublicKey))||!c051Scope(o.RecoveryIssuer)||o.RecoveryGeneration<2||o.RecoveryGeneration>9223372036854775807||!r03Regular(o.RecoveryDSNFile,true)||!r03Origin("https://"+o.PublicGuidanceHost)||o.PollSeconds<2||o.PollSeconds>60||len(o.Sources)==0||len(o.Sources)>32{return ErrR03Config}
 if !o.PolicyPreparation.valid(o)||!o.CanonicalServices.valid(o.PolicyPublicKey,o.ReviewerPublicKey,o.ReceiptPublicKey,o.RecoveryPublicKey){return ErrR03Config}
 seen:=map[string]bool{}
 for _,p:=range o.Sources{
  // Archive payload is transported as bounded JSON through the authority.
  if !c051Scope(p.ID)||seen[p.ID]||validateSource(p)!=nil||!p.AllowArchive||p.MaxBytes>80<<10||p.MinInterval<time.Minute||p.MinInterval>30*24*time.Hour{return ErrR03Config};seen[p.ID]=true
 }
 return nil
}
func LoadR03Config(path string)(R03Config,error){
 var c R03Config
 f,e:=os.Open(path);if e!=nil{return c,ErrR03Config};defer f.Close()
 raw,e:=io.ReadAll(io.LimitReader(f,128<<10+1));if e!=nil||len(raw)>128<<10||c064JSON(raw,&c)!=nil||c.Validate()!=nil{return R03Config{},ErrR03Config}
 return c,nil
}
type r03CertSource struct{cert,key string}
func(s r03CertSource)Certificate(ctx context.Context)(tls.Certificate,error){
 if ctx.Err()!=nil||!r03Regular(s.key,true){return tls.Certificate{},ErrR03Dependency}
 return tls.LoadX509KeyPair(s.cert,s.key)
}
func r03ProviderClient(p R03Provider,o *R03OperationalConfig)(*C073Client,error){
 raw,e:=os.ReadFile(p.CAFile);if e!=nil||len(raw)>1<<20{return nil,ErrR03Config};roots:=x509.NewCertPool();if !roots.AppendCertsFromPEM(raw){return nil,ErrR03Config}
 return NewC073Client(C073Config{Origin:p.Origin,Issuer:p.Issuer,Audience:p.Audience,Environment:"production",ClientIdentity:p.ClientIdentity,ServerIdentity:p.ServerIdentity,ManifestAudience:o.ManifestAudience,DatabaseHost:o.DatabaseHost,Scope:o.Scope,MinimumGeneration:p.MinimumGeneration,Timeout:3*time.Second},roots,r03CertSource{p.CertificateFile,p.KeyFile})
}
type r03Asset struct{body []byte; kind string}
func r03Assets(dir string)(map[string]r03Asset,error){
 files:=map[string]string{
 "index.html":"text/html; charset=utf-8","browser.html":"text/html; charset=utf-8","scenarios.html":"text/html; charset=utf-8",
 "jurisdiction-british-columbia.html":"text/html; charset=utf-8","jurisdiction-federal.html":"text/html; charset=utf-8","jurisdiction-vancouver.html":"text/html; charset=utf-8",
 "rule-bc-delivery.html":"text/html; charset=utf-8","rule-bc-travel.html":"text/html; charset=utf-8","rule-federal-product.html":"text/html; charset=utf-8","rule-vancouver-business.html":"text/html; charset=utf-8",
 "topic-business.html":"text/html; charset=utf-8","topic-delivery.html":"text/html; charset=utf-8","topic-product.html":"text/html; charset=utf-8","topic-travel.html":"text/html; charset=utf-8",
 "logo-mark.svg":"image/svg+xml","logo-wordmark.svg":"image/svg+xml","guidance-ui.js":"text/javascript; charset=utf-8","scenarios-ui.js":"text/javascript; charset=utf-8","scenarios.js":"text/javascript; charset=utf-8","styles.css":"text/css; charset=utf-8",
 }
 assets:=map[string]r03Asset{}
 for name,kind:=range files{
  path:=filepath.Join(dir,name);st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular()||st.Size()>2<<20{return nil,ErrR03Config}
  raw,e:=os.ReadFile(path);if e!=nil||int64(len(raw))!=st.Size(){return nil,ErrR03Config}
  assets["/"+name]=r03Asset{raw,kind}
 }
 assets["/"]=assets["/index.html"];return assets,nil
}
type r03RecoveryGate struct{managed *C073Client; durable *C072Store; external *C076ExternalPostgres; dsnDigest string; scope string; generation uint64}
type r03BoundIdentity struct{ managed *C073Client; digest string }
func(i r03BoundIdentity)VerifyServiceIdentity(ctx context.Context)error{v,e:=i.managed.read(ctx,"database-credential");if e!=nil||Digest([]byte(v.DatabaseDSN))!=i.digest{return ErrR03Dependency};return nil}
func(g *r03RecoveryGate) CanServe(ctx context.Context,scope string,generation uint64)(bool,error){
 if g==nil||scope!=g.scope||generation!=g.generation{return false,ErrR03Dependency}
 if e:=(r03BoundIdentity{g.managed,g.dsnDigest}).VerifyServiceIdentity(ctx);e!=nil{return false,ErrR03Dependency}
 ok,e:=g.external.CanServe(ctx,scope,generation);if e!=nil||!ok{return false,ErrR03Dependency}
 signed,e:=g.external.ReadSigned(ctx,scope);if e!=nil||signed.Checkpoint.Generation+1!=generation{return false,ErrR03Dependency}
 f,e:=g.durable.Load(ctx,scope);if e!=nil||!ValidPublicationFence(f,time.Now().UTC())||!r03SameFence(f,signed.Checkpoint.Fence)||r11CheckServing(ctx,g.durable.DB,g.external,signed.Checkpoint,generation)!=nil{return false,ErrR03Dependency}
 ok,e=g.external.CanServe(ctx,scope,generation);if e!=nil||!ok||ctx.Err()!=nil{return false,ErrR03Dependency};return true,nil
}
func r03SameFence(a,b PublicationFence)bool{a.ExpiresAt=a.ExpiresAt.UTC();b.ExpiresAt=b.ExpiresAt.UTC();return a==b}
type r03DraftLookup struct{drafts C064PostgreSQLDrafts; scope C064AuthorScope}
func(d r03DraftLookup)Lookup(ctx context.Context,s C064AuthorScope,id string)(C064DraftVersion,error){
 if s!=d.scope||!c064ID.MatchString(id){return C064DraftVersion{},ErrUnauthorized}
 var author string
 if e:=d.drafts.DB.QueryRowContext(ctx,"SELECT author_id FROM public.compliance_author_heads WHERE tenant=$1 AND domain=$2 AND jurisdiction=$3 AND draft_id=$4",s.Tenant,s.Domain,s.Jurisdiction,id).Scan(&author);e!=nil{return C064DraftVersion{},ErrUnavailable}
 return d.drafts.Load(ctx,s,id,author,0)
}
type r03Backend struct{b *r03Broker; evaluator EvaluationService; runtime *ProductionPublicationRuntime; gate *r03RecoveryGate; travel TravelGuidanceAdapter; preparation *r05RuntimeAssessment}
func(b r03Backend)Evaluate(ctx context.Context,r C051DecisionRequest)(C051Decision,error){
 // A generic evaluation is evidence only, not a DOOBr signed execution receipt.
 deny:=C051Decision{Outcome:"REVIEW_REQUIRED",Reason:"independent_authority_unavailable"}
 token,_:=ctx.Value(r03TokenKey{}).(string);if token==""||r.TenantID!=b.b.scope.Tenant{return deny,ErrUnauthorized}
 x,e:=r03Call[struct{Policy ReviewedPolicy;Evaluation EvaluationRequest;Fence PublicationFence;Assessment *R05Resolved}](ctx,b.b,"resolve-evaluation",struct{Token string;Request C051DecisionRequest}{token,r})
 if e!=nil{return deny,e}
 v:=x.Evaluation;m:=x.Policy.Manifest.Manifest
 if v.TenantID!=r.TenantID||v.OperationRef!=r.OperationRef||v.Stage!=r.Stage||v.Action!=r.Action||v.FactsDigest!=r.FactsDigest||m.PolicyDigest!=r.PolicyDigest||m.PolicyDigest!=x.Fence.PolicyDigest||m.Sequence!=x.Fence.Sequence||m.RevocationEpoch!=x.Fence.RevocationEpoch||x.Fence.Scope!=b.gate.scope{return deny,ErrUnauthorized}
 check:=func()bool{ok,e:=b.gate.CanServe(ctx,b.gate.scope,b.gate.generation);if e!=nil||!ok{return false};p,e:=b.runtime.Durable.Load(ctx,b.gate.scope);return e==nil&&r03SameFence(p,x.Fence)}
 if !check(){return deny,ErrUnavailable}
 var preparationExpiry time.Time
 if b.preparation!=nil{
  prepared,e:=b.preparation.prepare(ctx,b.b,b.runtime.Durable,r,r05GenericBinding(r),m.ReviewDigest,x.Assessment,x.Fence);if e!=nil{return deny,e}
  if prepared.Outcome=="DENY"{return C051Decision{Outcome:"DENY",Reason:"reviewed_jurisdiction_requirement_failed",PolicyDigest:r.PolicyDigest},nil}
  if prepared.Outcome!="REVIEWED_CANDIDATE_AUTHORIZATION_REQUIRED"{return deny,nil}
  preparationExpiry=r05Expiry(prepared)
  if !check(){return deny,ErrUnavailable}
 }else if x.Assessment!=nil{return deny,ErrUnauthorized}
 result:=b.evaluator.EvaluateContext(ctx,x.Policy,v,time.Now().UTC())
 if !check()||b.b.verify(ctx,"authorize-evaluation",struct{Token,Tenant string}{token,r.TenantID})!=nil{return deny,ErrUnavailable}
 if result.Outcome=="ALLOW"{final:=b.evaluator.EvaluateContext(ctx,x.Policy,v,time.Now().UTC());if final.Outcome!="ALLOW"||final.PolicyDigest!=result.PolicyDigest||final.RequestDigest!=result.RequestDigest{return deny,ErrUnavailable}}
 if result.Outcome=="ALLOW"&&(!r06Recheck(ctx)||!check()||!time.Now().Before(result.ExpiresAt)||(!preparationExpiry.IsZero()&&!time.Now().Before(preparationExpiry))||b.evaluator.Trust.Verify(x.Policy.Manifest,time.Now().UTC())!=nil){return deny,ErrUnavailable}
 if result.Outcome=="UNKNOWN"{return deny,nil}
 reason:="policy_review_required";if len(result.ReasonCodes)>0{reason=result.ReasonCodes[0]}
 return C051Decision{Outcome:result.Outcome,Reason:reason,PolicyDigest:result.PolicyDigest},nil
}
func(b r03Backend) currentReviewedTravel(ctx context.Context,region string)(TravelPublicGuidance,error){
 empty:=TravelPublicGuidance{Region:region,Domain:"TRANSPORT",CoverageStatus:"UNKNOWN",Summary:"Current policy coverage requires independent review"}
 if b.gate==nil||b.runtime==nil||!r06Gate(ctx,b.gate,b.gate.scope,b.gate.generation){return empty,ErrUnavailable}
 f,e:=b.runtime.Durable.Load(ctx,b.gate.scope);if e!=nil||!ValidPublicationFence(f,time.Now().UTC()){return empty,ErrUnavailable}
 v,e:=b.travel.Read(ctx,region,"TRANSPORT",time.Now().UTC());if e!=nil{return empty,e}
 if v.CoverageStatus!="REVIEWED"{return empty,nil}
 if v.LegalAuthorization||v.PolicyDigest!=f.PolicyDigest||!time.Now().Before(v.EffectiveUntil){return empty,ErrUnavailable}
 final,e:=b.runtime.Durable.Load(ctx,b.gate.scope)
 if e!=nil||!r03SameFence(f,final)||!ValidPublicationFence(final,time.Now().UTC())||!r06Gate(ctx,b.gate,b.gate.scope,b.gate.generation){return empty,ErrUnavailable}
 if !time.Now().Before(v.EffectiveUntil){return empty,ErrUnavailable}
 return v,nil
}
func(b r03Backend)Guidance(ctx context.Context,region string,limit,offset int)(C051ListPage[C051Guidance],error){
 empty:=C051ListPage[C051Guidance]{Items:[]C051Guidance{}}
 v,e:=b.currentReviewedTravel(ctx,region);if e!=nil{return empty,e};if v.CoverageStatus!="REVIEWED"{return empty,nil}
 if offset==0{empty.Items=append(empty.Items,C051Guidance{Region:region,Message:v.Summary,PolicyDigest:v.PolicyDigest,CoverageStatus:v.CoverageStatus,PolicyVersion:v.PolicyVersion,EffectiveUntil:&v.EffectiveUntil})};return empty,nil
}
func(b r03Backend)PolicyStatuses(ctx context.Context,scope string,limit,offset int)(C051ListPage[C051PolicyStatus],error){
 if scope!=b.gate.scope{return C051ListPage[C051PolicyStatus]{},ErrUnavailable}
 if ok,e:=b.gate.CanServe(ctx,scope,b.gate.generation);e!=nil||!ok{return C051ListPage[C051PolicyStatus]{},ErrUnavailable}
 f,e:=b.runtime.Durable.Load(ctx,scope);if e!=nil||!ValidPublicationFence(f,time.Now().UTC()){return C051ListPage[C051PolicyStatus]{},ErrUnavailable}
 items:=[]C051PolicyStatus{};if offset==0{items=append(items,C051PolicyStatus{Scope:scope,Status:"CURRENT_INFORMATIONAL",PolicyDigest:f.PolicyDigest})};return C051ListPage[C051PolicyStatus]{Items:items},nil
}
type R03Runtime struct{
 cfg R03Config
 assets map[string]r03Asset
 managed,authority *C073Client
 broker *r03Broker
 rt *ProductionPublicationRuntime
 control *PublicationControl
 gate *r03RecoveryGate
 api C051API
 author,review,operator,auditor http.Handler
 operations C066Operations
 workers *r03Workers
 closing atomic.Bool
 slots,recoverySlots,readinessSlots chan struct{}
 capacityDB *sql.DB
 admission C074Admission
 closeOnce sync.Once
}
func OpenR03Runtime(ctx context.Context,c R03Config)(out *R03Runtime,err error){
 if ctx==nil||ctx.Err()!=nil||c.Validate()!=nil{return nil,ErrR03Config}
 assets,e:=r03Assets(c.PublicDirectory);if e!=nil{return nil,e}
 r:=&R03Runtime{cfg:c,assets:assets,slots:make(chan struct{},16),recoverySlots:make(chan struct{},2),readinessSlots:make(chan struct{},2)}
 if c.TLSCertificate!=""{cert,e:=tls.LoadX509KeyPair(c.TLSCertificate,c.TLSKey);if e!=nil||len(cert.Certificate)==0{return nil,ErrR03Config};leaf,e:=x509.ParseCertificate(cert.Certificate[0]);if e!=nil||time.Now().Before(leaf.NotBefore)||!time.Now().Before(leaf.NotAfter){return nil,ErrR03Config};if c.Mode=="operational"{u,_:=url.Parse(c.Origin);if leaf.VerifyHostname(u.Hostname())!=nil{return nil,ErrR03Config}}}
 if c.Mode=="public-only"{return r,nil}
 defer func(){if err!=nil{r.Close()}}()
 o:=c.Operational
 r.managed,e=r03ProviderClient(o.Managed,o);if e!=nil{return nil,ErrR03Dependency}
 r.authority,e=r03ProviderClient(o.Authority,o);if e!=nil{return nil,ErrR03Dependency}
 r.broker=&r03Broker{client:r.authority,scope:o.Scope,managed:r.managed,policyKey:o.PolicyKeyID,receiptKey:o.ReceiptKeyID,receiptPublic:ed25519.PublicKey(o.ReceiptPublicKey),services:o.CanonicalServices}
 if r.broker.verify(ctx,"runtime-readiness",struct{Version string}{"COMP-R03/v1"})!=nil{return nil,ErrR03Dependency}
 credentials,e:=r.managed.read(ctx,"database-credential");if e!=nil{return nil,ErrR03Dependency}
 cipher,e:=NewC073ManagedCipher(ctx,r.managed);if e!=nil{return nil,ErrR03Dependency}
 publisher:=SignedIndependentPublicationAuthority{TrustedReviewerKeys:map[string]ed25519.PublicKey{o.ReviewerKeyID:ed25519.PublicKey(o.ReviewerPublicKey)},Provider:r.broker,Clock:func()time.Time{return time.Now().UTC()}}
 r.rt,e=OpenC072ProductionRuntime(ctx,credentials.DatabaseDSN,o.Scope,controlScope("production",o.Scope.Domain,o.Scope.Jurisdiction),cipher,publisher);if e!=nil{return nil,ErrR03Dependency}
 r.rt.Durable.Identity=r03BoundIdentity{r.managed,Digest([]byte(credentials.DatabaseDSN))};r.broker.durable=r.rt.Durable
 // Admission holds advisory locks on a separate pool, never the request storage pool.
 capacity,e:=OpenPostgreSQLPublicationStore(credentials.DatabaseDSN);if e!=nil{return nil,ErrR03Dependency}
 r.capacityDB=capacity.DB;r.capacityDB.SetMaxOpenConns(20);r.capacityDB.SetMaxIdleConns(2)
 var capacityRows int
 if c071RuntimeBinding(ctx,r.capacityDB,o.Scope,r.rt.Durable.PublicationScope)!=nil||r.capacityDB.QueryRowContext(ctx,"SELECT count(*) FROM public.compliance_capacity WHERE scope=$1",r.rt.Durable.PublicationScope).Scan(&capacityRows)!=nil||capacityRows!=2{return nil,ErrR03Dependency}
 r.admission=C074RateStore{DB:r.capacityDB,Scope:r.rt.Durable.PublicationScope,Identity:r.rt.Durable.Identity}
 r.control=NewPublicationControl();r.control.ExternalKeys=r.managed
 // Never silently switch to an unencrypted or unbound store.
 if r.rt.Durable==nil||r.rt.Durable.Cipher==nil||r.rt.Durable.Identity==nil{return nil,ErrR03Dependency}
 raw,e:=os.ReadFile(o.RecoveryDSNFile);if e!=nil||len(raw)>8192{return nil,ErrR03Config}
 dsn:=strings.TrimSpace(string(raw));u,e:=url.Parse(dsn);if e!=nil||strings.EqualFold(u.Hostname(),o.DatabaseHost)||ValidProductionDSN(dsn)!=nil{return nil,ErrR03Config}
 ext,e:=OpenPostgreSQLPublicationStore(dsn);if e!=nil{return nil,ErrR03Dependency}
 r.gate=&r03RecoveryGate{managed:r.managed,durable:r.rt.Durable,external:&C076ExternalPostgres{DB:ext.DB,IssuerKeys:map[string]ed25519.PublicKey{o.RecoveryIssuer:ed25519.PublicKey(o.RecoveryPublicKey)}},dsnDigest:Digest([]byte(credentials.DatabaseDSN)),scope:r.rt.Durable.PublicationScope,generation:o.RecoveryGeneration}
 var safe bool
 // The recovery connection is read-only and must not be the independently
 // privileged checkpoint writer. Refuse superuser, schema ownership or writes.
 e=ext.DB.QueryRowContext(ctx,"SELECT NOT pg_is_in_recovery() AND (SELECT ssl FROM pg_stat_ssl WHERE pid=pg_backend_pid()) AND NOT (SELECT rolsuper OR rolbypassrls OR rolcreaterole OR rolcreatedb FROM pg_roles WHERE rolname=current_user) AND NOT EXISTS (SELECT 1 FROM pg_auth_members WHERE member=(SELECT oid FROM pg_roles WHERE rolname=current_user)) AND NOT EXISTS (SELECT 1 FROM pg_class WHERE relnamespace='public'::regnamespace AND relname IN ('c076_authority','c076_release_permits','c076_deletion_journal') AND relowner=(SELECT oid FROM pg_roles WHERE rolname=current_user)) AND NOT has_schema_privilege(current_user,'public','CREATE') AND NOT has_table_privilege(current_user,'public.c076_authority','INSERT,UPDATE,DELETE,TRUNCATE') AND NOT has_table_privilege(current_user,'public.c076_release_permits','INSERT,UPDATE,DELETE,TRUNCATE') AND NOT has_table_privilege(current_user,'public.c076_deletion_journal','INSERT,UPDATE,DELETE,TRUNCATE')").Scan(&safe)
 if e!=nil||!safe{return nil,ErrR03Dependency}
 // DNS aliases are not independent failure domains. Require distinct actual PostgreSQL cluster identities.
 var primaryID,recoveryID string
 if r.rt.Store.DB.QueryRowContext(ctx,"SELECT system_identifier::text FROM pg_control_system()").Scan(&primaryID)!=nil||ext.DB.QueryRowContext(ctx,"SELECT system_identifier::text FROM pg_control_system()").Scan(&recoveryID)!=nil||primaryID==""||recoveryID==""||primaryID==recoveryID{return nil,ErrR03Dependency}
 if _,e=r.gate.external.ReadSigned(ctx,r.gate.scope);e!=nil{return nil,ErrR03Dependency}
 r.rt.Durable.recoveryGuard=func(ctx context.Context)error{ok,e:=r.gate.CanServe(ctx,r.gate.scope,r.gate.generation);if e!=nil||!ok{return ErrR03Dependency};return nil}
 key,epoch,e:=r.managed.PublicationKey(ctx,o.PolicyKeyID);if e!=nil||key.Compromised||!ed25519.PublicKey(o.PolicyPublicKey).Equal(key.PublicKey)||time.Now().Before(key.NotBefore)||!time.Now().Before(key.NotAfter){return nil,ErrR03Dependency}
 if _,e=r.broker.PublicKey(ctx,o.ReceiptKeyID);e!=nil{return nil,ErrR03Dependency}
 trust:=Trust{Keys:map[string]Key{o.PolicyKeyID:{Public:ed25519.PublicKey(o.PolicyPublicKey),Environment:"production"}},MinimumSequence:1,MinimumEpoch:epoch,Environment:"production",Audience:o.ManifestAudience,Domain:o.Scope.Domain,Jurisdiction:o.Scope.Jurisdiction}
 ea:=r03EvalAuthority{b:r.broker,trust:trust};evaluator:=EvaluationService{Trust:trust,Approvals:ea,Credentials:ea}
 travel:=TravelGuidanceAdapter{Source:r.broker,AllowedPublicHost:o.PublicGuidanceHost}
 backend:=r03Backend{b:r.broker,evaluator:evaluator,runtime:r.rt,gate:r.gate,travel:travel}
 if q:=o.PolicyPreparation;q!=nil{
  backend.preparation=&r05RuntimeAssessment{Trust:R05Trust{PolicyIssuer:o.ReviewerKeyID,FactsIssuer:q.FactsIssuer,Tenant:o.Scope.Tenant,Domain:o.Scope.Domain,Audience:o.ManifestAudience,Environment:"production",PublicationScope:r.gate.scope,LegalJurisdiction:o.Scope.Jurisdiction,PolicyKey:ed25519.PublicKey(o.ReviewerPublicKey),FactsKey:ed25519.PublicKey(q.FactsPublicKey)},Archive:R05Archive{Root:q.HistoryDirectory,Cipher:cipher}}
  if backend.preparation.Archive.dir()!=nil{return nil,ErrR03Config}
 }
 r.api=C051API{Backend:backend,Auth:r.broker,RecoveryGate:r.gate,RecoveryScope:r.gate.scope,RecoveryGeneration:o.RecoveryGeneration,
 Discovery:&R10DiscoveryAPI{Source:r.broker,Publications:r.rt.Durable,Scope:o.Scope,PublicationScope:r.gate.scope},
 DOOBr:&RM06API{Challenges:r.rt.Durable,Resolver:r.broker,Evaluator:evaluator,Publications:r.rt.Durable,Operational:r.broker,Lifecycle:r.broker,Stages:r.broker,Safety:r.broker,Signer:r.broker,Issuer:o.ReceiptIssuer,KeyID:o.ReceiptKeyID,PublicationScope:r.gate.scope,ReceiptKey:ed25519.PublicKey(o.ReceiptPublicKey)},
 DOOBrRegional:&RM08API{Challenges:r.rt.Durable,Publications:r.rt.Durable,Environment:"production",Domain:o.Scope.Domain,Jurisdiction:o.Scope.Jurisdiction,PublicationScope:r.gate.scope,Guidance:travel,Regions:r.broker,Signer:r.broker,Issuer:o.ReceiptIssuer,KeyID:o.ReceiptKeyID,ReceiptKey:ed25519.PublicKey(o.ReceiptPublicKey)}}
 if backend.preparation!=nil{r.api.DOOBr.Preparation=r05DOOBrPreparation{backend.preparation,r.broker,r.rt.Durable}}
 drafts:=C064PostgreSQLDrafts{DB:r.rt.Store.DB,Cipher:r.rt.Durable.Cipher}
 reviews:=C065PostgreSQLReviews{DB:r.rt.Store.DB,Cipher:r.rt.Durable.Cipher}
 audit:=C067PostgreSQLAccessLog{DB:r.rt.Store.DB,Cipher:r.rt.Durable.Cipher}
 r.author=C064AuthorWorkspace{Authority:r.broker,Sources:r.broker,Store:drafts,Origin:c.Origin}
 r.review=C065ReviewConsole{Sessions:r.broker,Lookup:r03DraftLookup{drafts,o.Scope},Service:C065ReviewService{Impacts:r.broker,Drafts:drafts,Reviews:reviews,Authority:r.broker,Signatures:r.broker},Origin:c.Origin}
 r.operations=C066Operations{Sessions:r.broker,Sources:r.broker,Apps:r.broker,Keys:r.broker,Control:r.control,Runtime:r.rt}
 r.operator=C066OperatorHTTP{Sessions:r.broker,Operations:r.operations,Origin:c.Origin}
 caseRepo:=r03CaseRepository{local:C075AuditorRepository{DB:r.rt.Store.DB,Scope:o.Scope,PublicationScope:r.gate.scope,Mapping:r.broker,Repository:r.broker},broker:r.broker}
 r.auditor=C067AuditorHTTP{Sessions:r.broker,Service:C067AuditorService{Authority:r.broker,Repository:caseRepo,Log:audit},Origin:c.Origin}
 r.workers,e=newR03Workers(r);if e!=nil{return nil,e}
 return r,nil
}
func(r *R03Runtime)Close(){if r==nil{return};r.closeOnce.Do(func(){r.closing.Store(true);if r.capacityDB!=nil{r.capacityDB.Close()};if r.gate!=nil{r.gate.external.DB.Close()};if r.rt!=nil{r.rt.Close()};if r.managed!=nil{r.managed.Close()};if r.authority!=nil{r.authority.Close()}})}
func(r *R03Runtime)ready(ctx context.Context)bool{
 if r.closing.Load(){return false};if r.cfg.Mode=="public-only"{return true}
 if r.gate==nil||r.rt.Store.DB.PingContext(ctx)!=nil||r.broker.verify(ctx,"runtime-readiness",struct{Version string}{"COMP-R03/v1"})!=nil{return false}
 ok,e:=r.gate.CanServe(ctx,r.gate.scope,r.gate.generation);return e==nil&&ok
}
func(r *R03Runtime) ServeHTTP(w http.ResponseWriter,q *http.Request){
 w.Header().Set("X-Content-Type-Options","nosniff")
 if q.URL.RawPath!=""{c051Fail(w,400);return}
 if q.URL.Path=="/health/live"||q.URL.Path=="/health/ready"{
  if q.Method!="GET"{c051Fail(w,405);return}
  ready:=true;if q.URL.Path=="/health/ready"{
   if r.cfg.Mode=="operational"{select{case r.readinessSlots<-struct{}{}:defer func(){<-r.readinessSlots}();default:c051Fail(w,503);return}}
   ctx,cancel:=context.WithTimeout(q.Context(),10*time.Second);defer cancel();ready=r.ready(ctx)
  }
  code:=200;if !ready{code=503};c051JSON(w,code,struct{Ready bool;Mode string;Operational bool}{ready,r.cfg.Mode,r.cfg.Mode=="operational"&&q.URL.Path=="/health/ready"&&ready});return
 }
 if a,ok:=r.assets[q.URL.Path];ok{
  if q.Method!="GET"&&q.Method!="HEAD"{c051Fail(w,405);return}
  w.Header().Set("Content-Type",a.kind);w.Header().Set("Content-Security-Policy","default-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'");w.Header().Set("Cache-Control","no-cache")
  if q.Method=="GET"{_,_=w.Write(a.body)};return
 }
 if !strings.HasPrefix(q.URL.Path,"/api/v1/")&&!strings.HasPrefix(q.URL.Path,"/private/"){c051Fail(w,404);return}
 if r.cfg.Mode!="operational"||r.closing.Load(){c051Fail(w,503);return}
 if q.TLS==nil{c051Fail(w,403);return}
 origin,_:=url.Parse(r.cfg.Origin);if q.Host!=origin.Host{c051Fail(w,403);return}
 lane,slots:="work",r.slots;if c074Recovery(q){lane,slots="recovery",r.recoverySlots}
 overload:=func(){w.Header().Set("Retry-After","1");c051Fail(w,503)}
 select{case slots<-struct{}{}:defer func(){<-slots}();default:overload();return}
 ctx,cancel:=context.WithTimeout(q.Context(),35*time.Second);defer cancel();q=q.WithContext(ctx)
 if q.ContentLength>C071MaxPrivateBytes{c051Fail(w,413);return}
 if q.Body!=nil{q.Body=http.MaxBytesReader(w,q.Body,C071MaxPrivateBytes)}
 if r.admission==nil{overload();return}
 release,e:=r.admission.Acquire(ctx,lane);if e!=nil||release==nil{overload();return};defer release()
 if ctx.Err()!=nil{overload();return}
 if strings.HasPrefix(q.URL.Path,"/private/")||strings.HasPrefix(q.URL.Path,"/api/v1/author/")||strings.HasPrefix(q.URL.Path,"/api/v1/review/")||strings.HasPrefix(q.URL.Path,"/api/v1/operator/")||strings.HasPrefix(q.URL.Path,"/api/v1/auditor/"){c064Headers(w)}
 // Do not allow private writes or reads from a restored, unreleased database.
 // The existing API also rechecks the gate at its authorization boundary.
 if strings.HasPrefix(q.URL.Path,"/private/")||strings.HasPrefix(q.URL.Path,"/api/v1/author/")||strings.HasPrefix(q.URL.Path,"/api/v1/review/")||strings.HasPrefix(q.URL.Path,"/api/v1/operator/")||strings.HasPrefix(q.URL.Path,"/api/v1/auditor/")||q.URL.Path=="/api/v1/publisher/activation"{ok,e:=r.gate.CanServe(ctx,r.gate.scope,r.gate.generation);if e!=nil||!ok{c051Fail(w,503);return}}
 // Private handlers retain their own origin, cookie, CSRF and role checks.
 p:=q.URL.Path
 switch {
 case p=="/private/author"||strings.HasPrefix(p,"/private/author/")||strings.HasPrefix(p,"/api/v1/author/"):r.author.ServeHTTP(w,q)
 case p=="/private/review"||strings.HasPrefix(p,"/private/review/")||strings.HasPrefix(p,"/api/v1/review/"):r.review.ServeHTTP(w,q)
 case p=="/private/operator"||strings.HasPrefix(p,"/private/operator/")||strings.HasPrefix(p,"/api/v1/operator/"):r.operator.ServeHTTP(w,q)
 case p=="/private/auditor"||strings.HasPrefix(p,"/private/auditor/")||strings.HasPrefix(p,"/api/v1/auditor/"):r.auditor.ServeHTTP(w,q)
 case p=="/api/v1/browser/guidance":r12BrowserGuidance(w,q,r.api.Backend)
 case p=="/api/v1/publisher/activation":r.queueActivation(w,q)
 default:r.api.ServeHTTP(w,q)
 }
}
func(r *R03Runtime) queueActivation(w http.ResponseWriter,q *http.Request){
 if q.Method!="POST"||q.Header.Get("Content-Type")!="application/json"||q.URL.RawQuery!=""{c051Fail(w,400);return}
 token:=q.Header.Get("Authorization");if !strings.HasPrefix(token,"Bearer ")||!c073Token([]byte(token[7:])){c051Fail(w,401);return}
 var v struct{ID string;Activation C072Activation}
 raw,e:=io.ReadAll(http.MaxBytesReader(w,q.Body,C071MaxPrivateBytes));if e!=nil||c064JSON(raw,&v)!=nil||!c051Scope(v.ID){c051Fail(w,400);return}
 // Scheduling is not publication; the durable worker independently checks
 // the signed manifest, fence, authority and event again at execution.
 if r.broker.verify(q.Context(),"authorize-scheduler",struct{Token string;ID string;Activation C072Activation}{token[7:],v.ID,v.Activation})!=nil||r.operations.QueueActivation(q.Context(),token[7:],v.ID,v.Activation)!=nil{c051Fail(w,403);return}
 c051JSON(w,202,map[string]string{"status":"QUEUED_NOT_PUBLISHED"})
}
func(r *R03Runtime) Run(ctx context.Context)error{
 if ctx==nil||ctx.Err()!=nil{return ErrR03Dependency}
 defer r.Close()
 listener,e:=net.Listen("tcp",r.cfg.Listen);if e!=nil{return e};defer listener.Close()
 return r.serve(ctx,listener)
}
// Shutdown must not wait for the HTTP server's implicit five-second StateNew
// heuristic: incomplete TLS handshakes are not in-flight application work.
type r03ConnectionDrain struct{ mu sync.Mutex; connections map[net.Conn]http.ConnState; stopping bool }
func(d *r03ConnectionDrain)state(c net.Conn,s http.ConnState){
 d.mu.Lock()
 if s==http.StateClosed||s==http.StateHijacked{delete(d.connections,c)}else{d.connections[c]=s}
 closeNow:=d.stopping&&(s==http.StateNew||s==http.StateIdle)
 d.mu.Unlock()
 if closeNow{_ = c.Close()}
}
func(d *r03ConnectionDrain)stop(){
 d.mu.Lock();d.stopping=true
 var closeNow []net.Conn
 for c,s:=range d.connections{if s==http.StateNew||s==http.StateIdle{closeNow=append(closeNow,c)}}
 d.mu.Unlock()
 for _,c:=range closeNow{_ = c.Close()}
}
func(r *R03Runtime)serve(ctx context.Context,listener net.Listener)error{
 workerCtx,cancel:=context.WithCancel(ctx);defer cancel()
 var wg sync.WaitGroup
 if r.workers!=nil{r.workers.start(workerCtx,&wg)}
 drain:=&r03ConnectionDrain{connections:map[net.Conn]http.ConnState{}}
 srv:=&http.Server{Handler:r,ConnState:drain.state,ReadHeaderTimeout:5*time.Second,ReadTimeout:15*time.Second,WriteTimeout:40*time.Second,IdleTimeout:30*time.Second,MaxHeaderBytes:16<<10,TLSConfig:&tls.Config{MinVersion:tls.VersionTLS13},BaseContext:func(net.Listener)context.Context{return workerCtx}}
 done:=make(chan error,1)
 go func(){if r.cfg.TLSCertificate!=""{done<-srv.ServeTLS(listener,r.cfg.TLSCertificate,r.cfg.TLSKey)}else{done<-srv.Serve(listener)}}()
 var result error
 select{case <-ctx.Done():case result=<-done:if errors.Is(result,http.ErrServerClosed){result=nil}}
 r.closing.Store(true);cancel();srv.SetKeepAlivesEnabled(false);drain.stop()
 shutdown,stop:=context.WithTimeout(context.Background(),time.Duration(r.cfg.ShutdownSeconds)*time.Second);defer stop()
 if e:=srv.Shutdown(shutdown);e!=nil{_ = srv.Close();result=errors.Join(result,e)}
 workersDone:=make(chan struct{});go func(){wg.Wait();close(workersDone)}()
 select{case <-workersDone:case <-shutdown.Done():result=errors.Join(result,shutdown.Err())}
 return result
}
