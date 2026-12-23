package complianceauth

import (
 "context"
 "crypto/ed25519"
 "crypto/rand"
 "database/sql"
 "encoding/json"
 "encoding/pem"
 "errors"
 "net/http/httptest"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
 "time"
)

// This provider is a synthetic qualification fixture, never an operational
// issuer. It reads committed DOOBr PostgreSQL rows independently of the
// requesting transaction; the production broker must independently resolve
// the actual approved issuers, grants, licence and custody evidence.
type r09IntegratedSource struct{
 db *sql.DB
 control string
 initial,amended RM06Resolved
}
func(s *r09IntegratedSource) mode()(string,error){
 b,e:=os.ReadFile(s.control);if e!=nil{return "",e}
 m:=string(b)
 switch m{case "allow","carrier-revoked","retailer-revoked","amended","amended-carrier-revoked","amended-safety-denied":return m,nil}
 return "",ErrUnavailable
}
func(s *r09IntegratedSource) current()(RM06Resolved,error){
 m,e:=s.mode();if e!=nil{return RM06Resolved{},e}
 if strings.HasPrefix(m,"amended"){return s.amended,nil};return s.initial,nil
}
func(s *r09IntegratedSource)Load(ctx context.Context,scope string)(PublicationFence,error){
 x,e:=s.current();if e!=nil||ctx.Err()!=nil||x.Fence.Scope!=scope{return PublicationFence{},ErrUnavailable};return x.Fence,nil
}
func(s *r09IntegratedSource)VerifyDOOBrOperation(ctx context.Context,r RM06Request,f PublicationFence,at time.Time)error{
 x,e:=s.Load(ctx,f.Scope);if e!=nil||!r03SameFence(x,f)||!ValidPublicationFence(x,at){return ErrUnauthorized};return nil
}
type r09CommittedState struct{
 evidence R09LifecycleEvidence
 milestone DOOBrStage
 phase string
}
func(s *r09IntegratedSource) snapshot(ctx context.Context,r RM06Request,f PublicationFence,at time.Time)(r09CommittedState,error){
 var zero r09CommittedState
 m,e:=s.mode();if e!=nil{return zero,e}
 tx,e:=s.db.BeginTx(ctx,&sql.TxOptions{Isolation:sql.LevelRepeatableRead,ReadOnly:true});if e!=nil{return zero,e};defer tx.Rollback()
 v:=r09FixtureEvidence(r,f,at)
 var consumer,retailer,actorState string
 e=tx.QueryRowContext(ctx,`SELECT o.tenant_id::text,o.order_id::text,o.state,o.revision,o.region_id::text,g.municipality_ref,o.consumer_id::text,o.retailer_id::text,a.actor_id::text,a.kind,a.state
 FROM doobr_private.delivery_orders o JOIN doobr_private.service_regions g USING(tenant_id,region_id)
 JOIN doobr_private.actors a ON a.tenant_id=o.tenant_id AND a.actor_id=$3::uuid
 WHERE o.tenant_id=$1::uuid AND o.order_id=$2::uuid`,r.TenantID,r.OrderID,r.ActorID).Scan(&v.TenantID,&v.OrderID,&v.State,&v.Revision,&v.RegionID,&v.Municipality,&consumer,&retailer,&v.ActorID,&v.ActorRole,&actorState)
 if e!=nil{return zero,e}
 v.ActorAuthorized=actorState=="ACTIVE"
 switch v.ActorRole{
 case "RETAILER":v.ActorAuthorized=v.ActorAuthorized&&v.ActorID==retailer
 case "CONSUMER":v.ActorAuthorized=v.ActorAuthorized&&v.ActorID==consumer
 case "COURIER":
  var assigned bool
  if v.State=="OFFERED"{
   e=tx.QueryRowContext(ctx,`SELECT EXISTS(SELECT 1 FROM doobr_private.dispatch_offers WHERE tenant_id=$1 AND order_id=$2 AND courier_id=$3 AND state='OFFERED' AND expires_at>clock_timestamp())`,r.TenantID,r.OrderID,r.ActorID).Scan(&assigned)
  }else{
   e=tx.QueryRowContext(ctx,`SELECT EXISTS(SELECT 1 FROM doobr_private.dispatch_assignments WHERE tenant_id=$1 AND order_id=$2 AND courier_id=$3 AND state='ACTIVE')`,r.TenantID,r.OrderID,r.ActorID).Scan(&assigned)
  };if e!=nil{return zero,e};v.ActorAuthorized=v.ActorAuthorized&&assigned
 case "OPERATOR": // synthetic fixture tenant operator; production requires scoped grant
 default:v.ActorAuthorized=false
 }
 v.AuthorityDigest=r08Digest(struct{Tenant,Order,Actor,Role,Context string;Revision uint64}{v.TenantID,v.OrderID,v.ActorID,v.ActorRole,r.ContextDigest,v.Revision})
 v.PriorReceiptDigest=strings.Repeat("0",64);v.SaleHalted=false
 e=tx.QueryRowContext(ctx,`SELECT receipt_digest,sale_halted FROM doobr_private.compliance_receipts WHERE tenant_id=$1 AND order_id=$2 AND mutates_order ORDER BY expected_revision DESC LIMIT 1`,r.TenantID,r.OrderID).Scan(&v.PriorReceiptDigest,&v.SaleHalted)
 if e!=nil&&!errors.Is(e,sql.ErrNoRows){return zero,e}
 var stage DOOBrStage
 e=tx.QueryRowContext(ctx,`SELECT stage FROM doobr_private.compliance_receipts WHERE tenant_id=$1 AND order_id=$2 AND mutates_order AND action IN ('APPROVE_ELIGIBILITY','PICKUP','START_TRANSIT','DELIVER') ORDER BY expected_revision DESC LIMIT 1`,r.TenantID,r.OrderID).Scan(&stage)
 if e!=nil&&!errors.Is(e,sql.ErrNoRows){return zero,e}
 v.RetailerLicenceDigest="";v.RetailerCurrent=false
 e=tx.QueryRowContext(ctx,`SELECT encode(a.evidence_digest,'hex') FROM doobr_private.retailer_authorizations a
 WHERE a.tenant_id=$1 AND a.retailer_id=$2 AND a.municipality_ref=$3 AND a.revoked_at IS NULL AND a.valid_from<=clock_timestamp() AND a.valid_until>clock_timestamp()
 AND ($4='DRAFT' OR EXISTS(SELECT 1 FROM doobr_private.retailer_prepaid_evidence p WHERE p.tenant_id=a.tenant_id AND p.order_id=$5 AND p.authorization_id=a.authorization_id)) ORDER BY a.authorization_id LIMIT 1`,r.TenantID,retailer,v.Municipality,v.State,r.OrderID).Scan(&v.RetailerLicenceDigest)
 if e==nil{v.RetailerCurrent=m!="retailer-revoked"}else if !errors.Is(e,sql.ErrNoRows){return zero,e}
 // Independent carrier qualification is explicitly synthetic. It is
 // separate from the actual committed assignment and actor checks above.
 v.CarrierCurrent=!strings.Contains(m,"carrier-revoked")
 v.CarrierLicenceDigest=Digest([]byte("synthetic-carrier-licence:"+v.TenantID+":"+v.RegionID))
 v.Custody="NONE";v.CustodyDigest=""
 phase:=""
 var pickup,handoff,secured,returned int
 if e=tx.QueryRowContext(ctx,`SELECT count(*) FILTER(WHERE evidence_type='PICKUP'),count(*) FILTER(WHERE evidence_type='HANDOFF') FROM doobr_private.custody_evidence WHERE tenant_id=$1 AND order_id=$2`,r.TenantID,r.OrderID).Scan(&pickup,&handoff);e!=nil{return zero,e}
 if e=tx.QueryRowContext(ctx,`SELECT count(*) FILTER(WHERE action='REQUIRE_RETURN'),count(*) FILTER(WHERE action='RETURN') FROM doobr_private.return_events WHERE tenant_id=$1 AND order_id=$2`,r.TenantID,r.OrderID).Scan(&secured,&returned);e!=nil{return zero,e}
 switch v.State{
 case "PICKED_UP","IN_TRANSIT","HANDOFF_PENDING","DELIVERY_FAILED":
  if pickup!=1||handoff!=0{return zero,ErrUnauthorized}
  v.Custody="HELD"
  if v.State=="IN_TRANSIT"{phase="IN_TRANSIT"}else if v.State=="HANDOFF_PENDING"{phase="AT_DOOR"}else if v.State=="DELIVERY_FAILED"{phase="REFUSED"}
 case "RETURN_REQUIRED":
  if pickup!=1||handoff!=0||secured!=1{return zero,ErrUnauthorized};v.Custody="SECURED";phase="SECURED"
 case "RETURNED":
  if pickup!=1||handoff!=0||returned!=1{return zero,ErrUnauthorized};v.Custody="RETURNED";phase="RETURNED"
 case "DELIVERED":
  if pickup!=1||handoff!=1{return zero,ErrUnauthorized};v.Custody="HANDED_OVER"
 }
 if v.Custody!="NONE"{v.CustodyDigest=r08Digest(struct{Tenant,Order,State string;Pickup,Handoff,Secured,Returned int}{v.TenantID,v.OrderID,v.Custody,pickup,handoff,secured,returned})}
 v.SafetyAuthorized=r09Edges[r.Action].safety&&m!="amended-safety-denied"
 v.ObservedAt=time.Now().UTC();v.ExpiresAt=v.ObservedAt.Add(45*time.Second)
 if e=tx.Commit();e!=nil{return zero,e}
 return r09CommittedState{v,stage,phase},nil
}
func(s *r09IntegratedSource)CurrentDOOBrLifecycle(ctx context.Context,r RM06Request,f PublicationFence,at time.Time)(R09LifecycleEvidence,error){
 x,e:=s.snapshot(ctx,r,f,at);if e!=nil{return R09LifecycleEvidence{},e};return x.evidence,nil
}
func(s *r09IntegratedSource)ResolveDOOBr(ctx context.Context,r RM06Request,at time.Time)(RM06Resolved,error){
 x,e:=s.current();if e!=nil{return RM06Resolved{},e}
 v,e:=s.snapshot(ctx,r,x.Fence,at);if e!=nil{return RM06Resolved{},e}
 x.RequestBinding=rm06Binding(r);x.Evaluation.TenantID=r.TenantID;x.Evaluation.OperationRef=r.OrderID;x.Evaluation.Stage=r.Stage;x.Evaluation.Action=r.Action
 x.StageState=DOOBrStageState{TenantID:v.evidence.TenantID,OrderID:v.evidence.OrderID,Stage:v.milestone,Revision:v.evidence.Revision}
 x.RecoveryState=DOOBrRecoveryState{TenantID:v.evidence.TenantID,OrderID:v.evidence.OrderID,Revision:v.evidence.Revision,Phase:v.phase,SaleHalted:v.evidence.SaleHalted,PriorReceiptDigest:v.evidence.PriorReceiptDigest,NewPolicyDigest:x.Fence.PolicyDigest}
 return x,nil
}
type r09IntegratedAuth struct{db *sql.DB;secret string}
func(a r09IntegratedAuth)AuthorizeEvaluation(ctx context.Context,token,tenant string)(context.Context,error){
 if token!=a.secret{return nil,ErrUnauthorized};var found bool
 if e:=a.db.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM doobr_private.tenants WHERE tenant_id=$1::uuid AND label='synthetic')",tenant).Scan(&found);e!=nil||!found{return nil,ErrUnauthorized};return ctx,nil
}
func(a r09IntegratedAuth)AuthorizeService(ctx context.Context,token string,scope R06ServiceScope)(context.Context,R06ServiceIdentity,error){
 c,e:=a.AuthorizeEvaluation(ctx,token,scope.Tenant);if e!=nil||scope.Audience!="doobr"||scope.Route!="doobr-decision"{return nil,R06ServiceIdentity{},ErrUnauthorized}
 return c,R06ServiceIdentity{ServiceID:"synthetic-doobr",Scope:scope,ExpiresAt:time.Now().UTC().Add(time.Minute)},nil
}

func TestR09ActualDOOBrPostgreSQLJourneys(t *testing.T){r09RunIntegrated(t)}
func TestR09DOOBrColdRestartRecovery(t *testing.T){r09RunIntegrated(t,"--cold-restart")}
func r09RunIntegrated(t *testing.T,args ...string){
 t.Helper()
 dsn:=os.Getenv("COMP_R09_DOOBR_READ_DSN");if dsn==""||os.Getenv("RM05_ADMIN_DSN")==""{t.Fatal("isolated certificate-verified DOOBr database required")}
 db,e:=sql.Open("postgres",dsn);if e!=nil{t.Fatal(e)};defer db.Close()
 if e=db.Ping();e!=nil{t.Fatal(e)}
 a,fixture,_,_,_:=rm06Fixture(t)
 pub,priv,e:=ed25519.GenerateKey(rand.Reader);if e!=nil{t.Fatal(e)}
 a.Evaluator.Trust.Keys=map[string]Key{"manifest-key":{Public:pub,Environment:"test"}}
 policy:=func(amended bool)RM06Resolved{
  x:=fixture.resolved
  m:=x.Policy.Manifest.Manifest
  if amended{
   x.Policy.Rules=[]Requirement{{ID:"r09-amendment",Fact:"verified",Mandatory:true}}
   raw,_:=json.Marshal(x.Policy.Rules);m.PolicyDigest=Digest(raw);m.Sequence++;m.RevocationEpoch++;m.ReviewDigest=Digest([]byte("reviewed synthetic amendment"))
   x.Fence.Sequence=m.Sequence;x.Fence.RevocationEpoch=m.RevocationEpoch;x.Fence.PolicyDigest=m.PolicyDigest;x.Fence.DependencyDigest=Digest([]byte("amended synthetic dependencies"))
  }
  signed,e:=Publish(m,Approval{Digest:m.PolicyDigest,AuthorID:"author",ReviewerID:"reviewer",PublisherID:"publisher",IndependentlyVerified:true},priv);if e!=nil{t.Fatal(e)}
  x.Policy.Manifest=signed;return x
 }
 dir:=t.TempDir();control:=filepath.Join(dir,"mode")
 if e=os.WriteFile(control,[]byte("allow"),0600);e!=nil{t.Fatal(e)}
 provider:=&r09IntegratedSource{db:db,control:control,initial:policy(false),amended:policy(true)}
 a.Resolver=provider;a.Publications=provider;a.Operational=provider;a.Lifecycle=provider;a.Clock=func()time.Time{return time.Now().UTC()}
 secret:=strings.Repeat("synthetic",4)
 api:=C051API{Auth:r09IntegratedAuth{db,secret},DOOBr:&a,RecoveryGate:rm06RecoveryGate{},RecoveryScope:a.PublicationScope,RecoveryGeneration:1}
 server:=httptest.NewTLSServer(api);defer server.Close()
 cert,key,token:=filepath.Join(dir,"ca.pem"),filepath.Join(dir,"receipt-key"),filepath.Join(dir,"token")
 if e=os.WriteFile(cert,pem.EncodeToMemory(&pem.Block{Type:"CERTIFICATE",Bytes:server.Certificate().Raw}),0600);e!=nil{t.Fatal(e)}
 if e=os.WriteFile(key,a.ReceiptKey,0600);e!=nil{t.Fatal(e)}
 if e=os.WriteFile(token,[]byte(secret),0600);e!=nil{t.Fatal(e)}
 root,e:=filepath.Abs("../..");if e!=nil{t.Fatal(e)}
 cmd:=exec.Command("python3",append([]string{"services/complianceauth/testdata/r09_lifecycle.py"},args...)...)
 cmd.Dir=root;cmd.Env=append(os.Environ(),"PYTHONPATH="+root,"R09_ORIGIN="+server.URL,"R09_CERT="+cert,"R09_RECEIPT_KEY="+key,"R09_TOKEN="+token,"R09_CONTROL="+control)
 output,e:=cmd.CombinedOutput()
 if out:=os.Getenv("COMP_R09_OUT");out!=""{if err:=os.WriteFile(filepath.Join(out,"doobr-journeys.log"),output,0600);err!=nil{t.Fatal(err)}}
 t.Log(string(output));if e!=nil{t.Fatal(e)}
 if !strings.Contains(string(output),"COMP_R09_DOOBR_JOURNEYS_PASS"){t.Fatal("missing integrated acceptance marker")}
}
