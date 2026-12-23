package complianceauth

import (
 "context"
 "strings"
 "time"
)

// R09LifecycleEvidence is a current, independently verified order snapshot.
// The authorized broker obtains the actual order, actor grant, partner
// licences, custody and previous committed receipt from canonical sources,
// not from caller-provided assertions. No private address or identity document
// is transported. The existing R08 provider signatures bind the exact
// snapshot and request; the broker cannot substitute a positive boolean.
type R09LifecycleEvidence struct {
 TenantID,OrderID,ActorID,ActorRole,State,Municipality,RegionID string
 Revision uint64
 RequestBinding,PriorReceiptDigest,AuthorityDigest string
 RetailerLicenceDigest,CarrierLicenceDigest,CustodyDigest string
 Fence PublicationFence
 Custody string
 ActorAuthorized,RetailerCurrent,CarrierCurrent,SaleHalted,SafetyAuthorized bool
 ObservedAt,ExpiresAt time.Time
}
type R09LifecycleAuthority interface{
 CurrentDOOBrLifecycle(context.Context,RM06Request,PublicationFence,time.Time)(R09LifecycleEvidence,error)
}
type r09Edge struct{states,role,custody string; retailer,carrier,safety bool}
var r09Edges=map[string]r09Edge{
 "ADMIT":{"DRAFT","RETAILER","NONE",true,false,false},
 "APPROVE_ELIGIBILITY":{"ELIGIBILITY_PENDING","OPERATOR","NONE",true,false,false},
 "READY_PICKUP":{"ELIGIBLE","RETAILER","NONE",true,false,false},
 "MATCH":{"RETAILER_READY","OPERATOR","NONE",true,false,false},
 "OFFER":{"RETAILER_READY","OPERATOR","NONE",true,true,false},
 "ASSIGN":{"OFFERED","COURIER","NONE",true,true,false},
 "DECLINE":{"OFFERED","COURIER","NONE",false,false,false},
 "RELEASE":{"ASSIGNED","OPERATOR","NONE",false,false,false},
 "PICKUP":{"ASSIGNED","COURIER","NONE",true,true,false},
 "START_TRANSIT":{"PICKED_UP","COURIER","HELD",true,true,false},
 "START_HANDOFF":{"IN_TRANSIT","COURIER","HELD",true,true,false},
 "DELIVER":{"HANDOFF_PENDING","COURIER","HELD",true,true,false},
 "CLOSE":{"DELIVERED","OPERATOR","HANDED_OVER",false,false,false},
 "DISPUTE":{"DELIVERED","OPERATOR","HANDED_OVER",false,false,false},
 "CANCEL":{"DRAFT|ELIGIBILITY_PENDING|ELIGIBLE","CONSUMER","NONE",false,false,false},
 "EXPIRE":{"DRAFT|ELIGIBILITY_PENDING","OPERATOR","NONE",false,false,false},
 "FAIL_DELIVERY":{"HANDOFF_PENDING","COURIER","HELD",false,false,true},
 "REQUIRE_RETURN":{"DELIVERY_FAILED","OPERATOR","HELD",false,false,true},
 "RETURN":{"RETURN_REQUIRED","COURIER","SECURED",false,false,true},
 "RECONCILE":{"RETURNED","OPERATOR","RETURNED",false,false,true},
}
func r09StateAllowed(states,state string)bool{
 for _,s:=range strings.Split(states,"|"){if s==state{return true}};return false
}
func r09LifecycleValid(r RM06Request,f PublicationFence,v R09LifecycleEvidence,now time.Time)bool{
 e,ok:=r09Edges[r.Action]
 if !ok||!rm06RequestValid(r)||!r09StateAllowed(e.states,r.State)||!ValidPublicationFence(f,now)||!r03SameFence(f,v.Fence)||
  v.RequestBinding!=rm06Binding(r)||v.TenantID!=r.TenantID||v.OrderID!=r.OrderID||v.ActorID!=r.ActorID||
  v.Municipality!=r.Municipality||v.RegionID!=r.RegionID||v.State!=r.State||v.Revision!=r.ExpectedRevision||
  v.PriorReceiptDigest!=r.PriorReceiptDigest||!v.ActorAuthorized||v.ActorRole!=e.role||v.Custody!=e.custody||
  !digestValid(v.AuthorityDigest)||v.AuthorityDigest==strings.Repeat("0",64)||
  v.ObservedAt.IsZero()||v.ObservedAt.After(now)||now.Sub(v.ObservedAt)>10*time.Second||
  !now.Before(v.ExpiresAt)||v.ExpiresAt.After(v.ObservedAt.Add(time.Minute)){return false}
 zero:=strings.Repeat("0",64)
 if r.State=="DRAFT"{
  if r.ExpectedRevision!=1||r.PriorReceiptDigest!=zero{return false}
 }else if r.PriorReceiptDigest==zero{return false}
 if e.custody!="NONE"&&(!digestValid(v.CustodyDigest)||v.CustodyDigest==zero){return false}
 if e.retailer&&(!v.RetailerCurrent||!digestValid(v.RetailerLicenceDigest)||v.RetailerLicenceDigest==zero){return false}
 if e.carrier&&(!v.CarrierCurrent||!digestValid(v.CarrierLicenceDigest)||v.CarrierLicenceDigest==zero){return false}
 // A refused/halted sale never resumes. Safety is separately authorized,
 // and does not require a revoked commercial licence to become current.
 if e.safety{
  if !v.SafetyAuthorized||(r.Action!="FAIL_DELIVERY"&&!v.SaleHalted){return false}
 }else if v.SaleHalted{return false}
 return true
}
func r09Stable(a,b R09LifecycleEvidence)bool{
 a.ObservedAt=time.Time{};a.ExpiresAt=time.Time{}
 b.ObservedAt=time.Time{};b.ExpiresAt=time.Time{}
 return a==b
}
func(b *r03Broker) CurrentDOOBrLifecycle(ctx context.Context,r RM06Request,f PublicationFence,now time.Time)(R09LifecycleEvidence,error){
 if ctx==nil||ctx.Err()!=nil||b==nil{return R09LifecycleEvidence{},ErrUnauthorized}
 token,_:=ctx.Value(r03TokenKey{}).(string)
 if token==""||r.TenantID!=b.scope.Tenant{return R09LifecycleEvidence{},ErrUnauthorized}
 q:=struct{Token string;Request RM06Request;Fence PublicationFence;Now time.Time}{token,r,f,now}
 v,e:=r03Call[R09LifecycleEvidence](ctx,b,"doobr-lifecycle-evidence",q)
 if e!=nil||!r09LifecycleValid(r,f,v,time.Now().UTC()){return R09LifecycleEvidence{},ErrUnauthorized}
 bound:=struct{CredentialDigest string;Request RM06Request;Fence PublicationFence}{Digest([]byte(token)),r,f}
 if b.r08Authorize(ctx,"operation-identity",bound,v)!=nil||!r09LifecycleValid(r,f,v,time.Now().UTC()){return R09LifecycleEvidence{},ErrUnauthorized}
 return v,nil
}
