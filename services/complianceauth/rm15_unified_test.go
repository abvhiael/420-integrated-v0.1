package complianceauth

import (
 "context"
 "crypto/subtle"
 "encoding/pem"
 "net/http/httptest"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
 "time"
)

// These independently controlled synthetic inputs drive the actual signed
// Compliance evaluator, not a fabricated receipt. Legal facts, external
// approvals, identity and provider authorizations are NOT operationally certified.
type rm15Resolver struct {
 source *rm06Source
 control string
 tenant string
}
func(s rm15Resolver)ResolveDOOBr(ctx context.Context,r RM06Request,at time.Time)(RM06Resolved,error){
 b,e:=os.ReadFile(s.control);if e!=nil||string(b)!="allow"||r.TenantID!=s.tenant{return RM06Resolved{},ErrUnavailable}
 local:=*s.source
 switch r.Action{
 case "APPROVE_ELIGIBILITY":local.priorStage=""
 case "PICKUP":local.priorStage=DOOBrAccept
 case "START_TRANSIT":local.priorStage=DOOBrPickup
 case "DELIVER":local.priorStage=DOOBrDispatch
 case "FAIL_DELIVERY":local.phase="AT_DOOR"
 case "REQUIRE_RETURN":local.phase="REFUSED";local.halted=true
 case "RETURN":local.phase="SECURED";local.halted=true
 case "RECONCILE":local.phase="RETURNED";local.halted=true
 }
 return local.ResolveDOOBr(ctx,r,at)
}
type rm15Auth struct{tenant,secret string}
func(a rm15Auth)AuthorizeEvaluation(ctx context.Context,token,tenant string)(context.Context,error){
 if tenant!=a.tenant||subtle.ConstantTimeCompare([]byte(token),[]byte(a.secret))!=1{return nil,ErrUnauthorized}
 return ctx,nil
}
func TestRM15UnifiedActualComplianceAndNotifications(t *testing.T){
 if os.Getenv("RM05_ADMIN_DSN")==""{t.Fatal("isolated PostgreSQL required")}
 binary:=os.Getenv("RM15_NOTIFICATIONS_TEST")
 if !filepath.IsAbs(binary){t.Fatal("absolute Notifications test binary required")}
 a,s,_,_,_:=rm06Fixture(t)
 dir:=t.TempDir();control:=filepath.Join(dir,"control")
 if e:=os.WriteFile(control,[]byte("allow"),0600);e!=nil{t.Fatal(e)}
 tenant:="00112233-4455-4677-8899-aabbccddeeff";secret:=strings.Repeat("s",32)
 a.Resolver=rm15Resolver{source:s,control:control,tenant:tenant}
 a.Clock=func()time.Time{return time.Now().UTC()}
 api:=C051API{Auth:rm15Auth{tenant,secret},DOOBr:&a,RecoveryGate:rm06RecoveryGate{},RecoveryScope:a.PublicationScope,RecoveryGeneration:1}
 server:=httptest.NewTLSServer(api);defer server.Close()
 cert,key:=filepath.Join(dir,"cert.pem"),filepath.Join(dir,"receipt-key")
 if e:=os.WriteFile(cert,pem.EncodeToMemory(&pem.Block{Type:"CERTIFICATE",Bytes:server.Certificate().Raw}),0600);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(key,a.ReceiptKey,0600);e!=nil{t.Fatal(e)}
 // One tenant, one real PostgreSQL schema and actual service handlers.
 // Nested Go binary is already compiled; no second unrelated Go test suite.
 cmd:=exec.Command(binary,"-test.run=^TestRM15UnifiedNotifications$","-test.v","-test.timeout=3m")
 cmd.Dir="../../notifications/runtime"
 cmd.Env=append(os.Environ(),"RM15_COMPLIANCE_URL="+server.URL+"/api/v1/doobr/decision","RM15_COMPLIANCE_CERT="+cert,"RM15_COMPLIANCE_KEY="+key,"RM15_COMPLIANCE_TOKEN="+secret,"RM15_CONTROL="+control)
 output,e:=cmd.CombinedOutput();t.Log(string(output));if e!=nil{t.Fatal(e)}
 if !strings.Contains(string(output),"RM15_UNIFIED_JOURNEYS_PASS"){t.Fatal("missing explicit unified acceptance marker")}
}
