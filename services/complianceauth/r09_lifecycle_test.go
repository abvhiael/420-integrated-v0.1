package complianceauth

import (
 "context"
 "crypto/ed25519"
 "encoding/base64"
 "encoding/json"
 "strings"
 "testing"
 "time"
)

func r09FixtureEvidence(r RM06Request,f PublicationFence,at time.Time)R09LifecycleEvidence{
 e:=r09Edges[r.Action]
 return R09LifecycleEvidence{TenantID:r.TenantID,OrderID:r.OrderID,ActorID:r.ActorID,ActorRole:e.role,State:r.State,Municipality:r.Municipality,RegionID:r.RegionID,Revision:r.ExpectedRevision,RequestBinding:rm06Binding(r),PriorReceiptDigest:r.PriorReceiptDigest,AuthorityDigest:Digest([]byte("fixture-authority")),RetailerLicenceDigest:Digest([]byte("retailer")),CarrierLicenceDigest:Digest([]byte("carrier")),CustodyDigest:Digest([]byte("custody")),Fence:f,Custody:e.custody,ActorAuthorized:true,RetailerCurrent:true,CarrierCurrent:true,SaleHalted:e.safety&&r.Action!="FAIL_DELIVERY",SafetyAuthorized:e.safety,ObservedAt:at,ExpiresAt:at.Add(time.Minute)}
}
type r09LifecycleFixture struct{v R09LifecycleEvidence;fail bool}
func(s *r09LifecycleFixture) CurrentDOOBrLifecycle(context.Context,RM06Request,PublicationFence,time.Time)(R09LifecycleEvidence,error){
 if s.fail{return R09LifecycleEvidence{},ErrUnavailable};return s.v,nil
}
type r09MutatingSigner struct{rm06Signer;change func()}
func(s r09MutatingSigner)Sign(ctx context.Context,key string,raw []byte)([]byte,error){sig,e:=s.rm06Signer.Sign(ctx,key,raw);s.change();return sig,e}

func TestR09LifecyclePolicyAndFinalFence(t *testing.T){
 for action,edge:=range r09Edges{
  t.Run(action,func(t *testing.T){
   a,s,_,_,r:=rm06Fixture(t)
   r.Action=action;r.Stage=rm06ActionStages[action];r.State=strings.Split(edge.states,"|")[0]
   if r.State=="DRAFT"{r.ExpectedRevision=1;r.PriorReceiptDigest=strings.Repeat("0",64)}
   if stage,ok:=rm06Milestones[action];ok{switch stage{case DOOBrAccept:s.priorStage="";case DOOBrPickup:s.priorStage=DOOBrAccept;case DOOBrDispatch:s.priorStage=DOOBrPickup;case DOOBrHandover:s.priorStage=DOOBrDispatch}}
   if edge.safety{switch action{case "FAIL_DELIVERY":s.phase="AT_DOOR";case "REQUIRE_RETURN":s.phase="REFUSED";case "RETURN":s.phase="SECURED";case "RECONCILE":s.phase="RETURNED"};s.halted=action!="FAIL_DELIVERY"}
   v:=r09FixtureEvidence(r,s.resolved.Fence,a.Clock())
   if edge.safety{v.RetailerCurrent=false;v.CarrierCurrent=false}
   auth:=&r09LifecycleFixture{v:v};a.Lifecycle=auth
   if !r09LifecycleValid(r,s.resolved.Fence,v,a.Clock()){t.Fatal("valid lifecycle denied")}
   env,e:=a.issue(context.Background(),r);if e!=nil{t.Fatal("actual signed lifecycle receipt denied",e)}
   raw,_:=base64.RawURLEncoding.DecodeString(env.Payload);sig,_:=base64.RawURLEncoding.DecodeString(env.Signature)
   var receipt RM06Receipt;if json.Unmarshal(raw,&receipt)!=nil||!ed25519.Verify(a.ReceiptKey,raw,sig)||receipt.SaleHalted!=edge.safety||receipt.Request!=r{t.Fatal("incorrect signed action binding")}
   for name,change:=range map[string]func(*R09LifecycleEvidence){"wrong-actor":func(p *R09LifecycleEvidence){p.ActorID="other"},"wrong-role":func(p *R09LifecycleEvidence){p.ActorRole="ADMINISTRATOR"},"wrong-state":func(p *R09LifecycleEvidence){p.State="CLOSED"},"wrong-revision":func(p *R09LifecycleEvidence){p.Revision++},"wrong-prior":func(p *R09LifecycleEvidence){p.PriorReceiptDigest=Digest(nil)},"wrong-region":func(p *R09LifecycleEvidence){p.RegionID="other"},"wrong-scope":func(p *R09LifecycleEvidence){p.TenantID="other"},"wrong-custody":func(p *R09LifecycleEvidence){p.Custody="UNKNOWN"},"stale":func(p *R09LifecycleEvidence){p.ExpiresAt=a.Clock()},"unverified-actor":func(p *R09LifecycleEvidence){p.ActorAuthorized=false},"changed-publication":func(p *R09LifecycleEvidence){p.Fence.Sequence++}}{
    t.Run(name,func(t *testing.T){bad:=v;change(&bad);if r09LifecycleValid(r,s.resolved.Fence,bad,a.Clock()){t.Fatal("invalid lifecycle accepted")}})
   }
   if edge.retailer{bad:=v;bad.RetailerCurrent=false;if r09LifecycleValid(r,s.resolved.Fence,bad,a.Clock()){t.Fatal("revoked retailer accepted")}}
   if edge.carrier{bad:=v;bad.CarrierCurrent=false;if r09LifecycleValid(r,s.resolved.Fence,bad,a.Clock()){t.Fatal("revoked carrier accepted")}}
   if edge.safety{bad:=v;bad.SafetyAuthorized=false;if r09LifecycleValid(r,s.resolved.Fence,bad,a.Clock()){t.Fatal("missing safety authority")}}else{bad:=v;bad.SaleHalted=true;if r09LifecycleValid(r,s.resolved.Fence,bad,a.Clock()){t.Fatal("halted sale reopened")}}
  })
 }
 for _,name:=range []string{"revision","authority","licence","provider-outage","custody","publication"}{
  t.Run("during-signing-"+name,func(t *testing.T){
   a,s,p,_,r:=rm06Fixture(t);auth:=&r09LifecycleFixture{v:r09FixtureEvidence(r,s.resolved.Fence,a.Clock())};a.Lifecycle=auth
   a.Signer=r09MutatingSigner{a.Signer.(rm06Signer),func(){switch name{case "revision":auth.v.Revision++;case "authority":auth.v.AuthorityDigest=Digest(nil);case "licence":auth.v.RetailerLicenceDigest=Digest(nil);case "provider-outage":auth.fail=true;case "custody":auth.v.Custody="HELD";case "publication":f:=s.resolved.Fence;f.Sequence++;p.entries[f.Scope]=f}}}
   if _,e:=a.issue(context.Background(),r);e==nil{t.Fatal("changed order authority escaped signing fence")}
   auth.fail=false;auth.v=r09FixtureEvidence(r,s.resolved.Fence,a.Clock());p.entries[s.resolved.Fence.Scope]=s.resolved.Fence
   a.Signer=a.Signer.(r09MutatingSigner).rm06Signer
   if _,e:=a.issue(context.Background(),r);e==nil{t.Fatal("failed signed attempt did not burn challenge")}
  })
 }
}
