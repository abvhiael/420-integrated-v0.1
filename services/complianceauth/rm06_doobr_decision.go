package complianceauth

import (
 "context"
 "bytes"
 "crypto/ed25519"
 "encoding/base64"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "strings"
 "time"
)

// RM06 extends C05.1 with an independently signed, action-specific decision.
// C05.1's unsigned ALLOW is not a DOOBr execution receipt.
type RM06Request struct {
 TenantID string `json:"tenant_id"`
 OrderID string `json:"order_id"`
 ActorID string `json:"actor_id"`
 Municipality string `json:"municipality"`
 RegionID string `json:"region_id"`
 Stage string `json:"stage"`
 Action string `json:"action"`
 Entry string `json:"entry"`
 State string `json:"state"`
 ExpectedRevision uint64 `json:"expected_revision"`
 IdempotencyKey string `json:"idempotency_key"`
 ContextDigest string `json:"context_digest"`
 PriorReceiptDigest string `json:"prior_receipt_digest"`
 Challenge string `json:"challenge"`
}
type RM06Resolved struct {
 Policy ReviewedPolicy
 Evaluation EvaluationRequest
 Fence PublicationFence
 RequestBinding string
 StageState DOOBrStageState
 RecoveryState DOOBrRecoveryState
 Assessment *R05Resolved
}
// Implemented by the independently approved Compliance evidence/active-policy
// resolver, not a caller-provided policy or client claims. Its binding must
// cover the complete request, including tenant, actor, entry and action context.
type RM06Resolver interface {
 ResolveDOOBr(context.Context, RM06Request, time.Time)(RM06Resolved,error)
}
// This independent authority checks the current emergency and operational
// approval gates. Safety may be considered separately only by this authority;
// an unavailable or indeterminate decision is an error.
type RM06PolicyPreparation interface{PrepareDOOBr(context.Context,RM06Request,RM06Resolved)(time.Time,error)}
type RM06OperationalGate interface {
 VerifyDOOBrOperation(context.Context,RM06Request,PublicationFence,time.Time)error
}
type RM06Receipt struct {
 Schema string `json:"schema"`
 Issuer string `json:"issuer"`
 KeyID string `json:"key_id"`
 Audience string `json:"audience"`
 Environment string `json:"environment"`
 Domain string `json:"domain"`
 Jurisdiction string `json:"jurisdiction"`
 Request RM06Request `json:"request"`
 Outcome string `json:"outcome"`
 PolicyDigest string `json:"policy_digest"`
 ReviewDigest string `json:"review_digest"`
 PublicationScope string `json:"publication_scope"`
 Sequence uint64 `json:"sequence"`
 RevocationEpoch uint64 `json:"revocation_epoch"`
 DependencyDigest string `json:"dependency_digest"`
 FactsDigest string `json:"facts_digest"`
 RequestDigest string `json:"request_digest"`
 IssuedAt int64 `json:"issued_at"`
 ExpiresAt int64 `json:"expires_at"`
 SaleHalted bool `json:"sale_halted"`
}
type RM06Envelope struct {
 Payload string `json:"payload"`
 Signature string `json:"signature"`
}
type RM06API struct {
 Resolver RM06Resolver
 Preparation RM06PolicyPreparation
 Evaluator EvaluationService
 Publications interface{ Load(context.Context,string)(PublicationFence,error) }
 Operational RM06OperationalGate
 Stages DOOBrStageAuthority
 Safety DOOBrRecoveryAuthority
 Signer Signer
 Issuer,KeyID,PublicationScope string
 ReceiptKey ed25519.PublicKey
 Clock func()time.Time // server-owned; test clock only when explicitly injected
}
var rm06ActionStages=map[string]string{
 "ADMIT":"PRE_ACCEPT","APPROVE_ELIGIBILITY":"ACCEPT","READY_PICKUP":"PRE_PICKUP",
 "OFFER":"PRE_PICKUP","ASSIGN":"PRE_PICKUP","DECLINE":"PRE_PICKUP","RELEASE":"PRE_PICKUP",
 "MATCH":"PRE_PICKUP","PICKUP":"PICKUP","START_TRANSIT":"DISPATCH","START_HANDOFF":"IN_TRANSIT",
 "DELIVER":"HANDOVER","FAIL_DELIVERY":"RECOVERY","REQUIRE_RETURN":"RECOVERY",
 "RETURN":"RECOVERY","RECONCILE":"RECOVERY","CANCEL":"ADMIN","EXPIRE":"ADMIN",
 "CLOSE":"ADMIN","DISPUTE":"ADMIN","GRANT_LOCATION":"TRACKING",
 "REVOKE_LOCATION":"TRACKING","WRITE_LOCATION":"TRACKING","NAVIGATE":"TRACKING",
}
var rm06Milestones=map[string]DOOBrStage{
 "APPROVE_ELIGIBILITY":DOOBrAccept,"PICKUP":DOOBrPickup,
 "START_TRANSIT":DOOBrDispatch,"DELIVER":DOOBrHandover,
}
func rm06RequestValid(r RM06Request)bool {
 if rm06ActionStages[r.Action]!=r.Stage||r.Stage==""||r.ExpectedRevision==0||
  r.ExpectedRevision>9223372036854775807||!digestValid(r.ContextDigest)||
  !digestValid(r.PriorReceiptDigest)||!digestValid(r.Challenge){return false}
 for _,v:=range []string{r.TenantID,r.OrderID,r.ActorID,r.Municipality,r.RegionID,r.Stage,r.Action,r.State,r.IdempotencyKey}{
  if !c051Scope(v){return false}
 }
 // Mobile replay is informational only; workers use the alternate entry.
 switch DOOBrEntry(r.Entry){case EntryAPI,EntryAlternate,EntryOperator:return true}
 return false
}
func rm06Binding(r RM06Request)string{b,_:=json.Marshal(r);return Digest(b)}
func (a RM06API) issue(ctx context.Context,r RM06Request)(RM06Envelope,error){
 var zero RM06Envelope
 if ctx==nil||ctx.Err()!=nil||!rm06RequestValid(r)||a.Resolver==nil||a.Publications==nil||
  a.Operational==nil||a.Stages==nil||a.Safety==nil||a.Signer==nil||
  !c051Scope(a.Issuer)||!c051Scope(a.KeyID)||!c051Scope(a.PublicationScope)||
  len(a.ReceiptKey)!=ed25519.PublicKeySize{return zero,ErrUnauthorized}
 clock:=a.Clock;if clock==nil{clock=func()time.Time{return time.Now().UTC()}}
 now:=clock()
 x,err:=a.Resolver.ResolveDOOBr(ctx,r,now)
 if err!=nil||x.RequestBinding!=rm06Binding(r)||x.Fence.Scope!=a.PublicationScope||
  !ValidPublicationFence(x.Fence,now){return zero,ErrUnavailable}
 m:=x.Policy.Manifest.Manifest
 e:=x.Evaluation
 if e.TenantID!=r.TenantID||e.OperationRef!=r.OrderID||e.Stage!=r.Stage||e.Action!=r.Action||
  e.Audience!="doobr"||e.Audience!=a.Evaluator.Trust.Audience||
  e.Domain!=a.Evaluator.Trust.Domain||e.Jurisdiction!=a.Evaluator.Trust.Jurisdiction||
  m.PolicyDigest!=x.Fence.PolicyDigest||m.Sequence!=x.Fence.Sequence||
  m.RevocationEpoch!=x.Fence.RevocationEpoch||!digestValid(e.FactsDigest){return zero,ErrUnauthorized}
 check:=func(at time.Time)error{
  current,err:=a.Publications.Load(ctx,a.PublicationScope)
  if err!=nil||current!=x.Fence||!ValidPublicationFence(current,at)||
   a.Operational.VerifyDOOBrOperation(ctx,r,current,at)!=nil{return ErrPublicationStale}
  // The authority call may block while another instance publishes.
  after,e:=a.Publications.Load(ctx,a.PublicationScope);if e!=nil||!r03SameFence(after,x.Fence)||ctx.Err()!=nil{return ErrPublicationStale}
  return nil
 }
 if check(now)!=nil{return zero,ErrUnavailable}
 // The configured profile never permits an ordinary action to bypass its
 // independently signed jurisdiction assessment. Safety recovery remains
 // separately scoped and must pass the existing independent safety gate.
 var assessmentExpiry time.Time
 if a.Preparation!=nil&&r.Stage!="RECOVERY"{assessmentExpiry,err=a.Preparation.PrepareDOOBr(ctx,r,x);if err!=nil||assessmentExpiry.IsZero()||!clock().Before(assessmentExpiry){return zero,ErrUnauthorized}}else if a.Preparation==nil&&x.Assessment!=nil{return zero,ErrUnauthorized}
 if stage,ok:=rm06Milestones[r.Action];ok{
  old:=x.StageState
  if old.TenantID!=r.TenantID||old.OrderID!=r.OrderID||old.Revision!=r.ExpectedRevision||
   doobrStep(stage)!=doobrStep(old.Stage)+1||old.LastIdempotencyKey==r.IdempotencyKey{
    return zero,ErrDOOBrStageDenied
  }
  if a.Stages.VerifyStage(ctx,DOOBrStageRequest{TenantID:r.TenantID,OrderID:r.OrderID,
    ActorID:r.ActorID,Stage:stage,Entry:DOOBrEntry(r.Entry),ExpectedRevision:r.ExpectedRevision,
    IdempotencyKey:r.IdempotencyKey,FactsDigest:e.FactsDigest},now)!=nil{return zero,ErrDOOBrStageDenied}
 }
 halted:=r.Stage=="RECOVERY"
 if halted{
  old:=x.RecoveryState
  if old.TenantID!=r.TenantID||old.OrderID!=r.OrderID||old.Revision!=r.ExpectedRevision||
   old.LastIdempotencyKey==r.IdempotencyKey||old.PriorReceiptDigest!=r.PriorReceiptDigest||
   old.NewPolicyDigest!=m.PolicyDigest||r.PriorReceiptDigest==strings.Repeat("0",64){return zero,ErrRecoveryDenied}
  var action DOOBrRecoveryAction
  switch r.Action{
  case "FAIL_DELIVERY":action=RecoveryRefuse;if old.Phase!="IN_TRANSIT"&&old.Phase!="AT_DOOR"{return zero,ErrRecoveryDenied}
  case "REQUIRE_RETURN":action=RecoverySecure;if !old.SaleHalted||old.Phase!="REFUSED"{return zero,ErrRecoveryDenied}
  case "RETURN":action=RecoveryReturn;if !old.SaleHalted||(old.Phase!="REFUSED"&&old.Phase!="SECURED"){return zero,ErrRecoveryDenied}
  case "RECONCILE":action=RecoveryReturn;if !old.SaleHalted||old.Phase!="RETURNED"{return zero,ErrRecoveryDenied}
  default:return zero,ErrRecoveryDenied
  }
  if a.Safety.VerifySafetyAction(ctx,DOOBrRecoveryRequest{TenantID:r.TenantID,OrderID:r.OrderID,
   ActorID:r.ActorID,IdempotencyKey:r.IdempotencyKey,FactsDigest:e.FactsDigest,
   PriorReceiptDigest:r.PriorReceiptDigest,NewPolicyDigest:m.PolicyDigest,Action:action,
   ExpectedRevision:r.ExpectedRevision,PolicyChange:old.SaleHalted},old,now)!=nil{return zero,ErrRecoveryDenied}
 }
 // The existing evaluator checks signed reviewed manifest, current legal
 // approval, independently verified evidence, partner and revocation facts.
 decision:=a.Evaluator.EvaluateContext(ctx,x.Policy,e,now)
 if decision.Outcome!="ALLOW"||decision.PolicyDigest!=m.PolicyDigest||!digestValid(decision.RequestDigest){return zero,ErrUnauthorized}
 end:=clock()
 if end.Before(now)||end.Sub(now)>10*time.Second||check(end)!=nil||ctx.Err()!=nil||
  a.Evaluator.Trust.Verify(x.Policy.Manifest,end)!=nil{return zero,ErrUnavailable}
 expiry:=end.Add(15*time.Second)
 if !assessmentExpiry.IsZero()&&assessmentExpiry.Before(expiry){expiry=assessmentExpiry}
 for _,v:=range []time.Time{decision.ExpiresAt,x.Fence.ExpiresAt,m.ReviewExpiresAt,m.EffectiveUntil}{
  if v.Before(expiry){expiry=v}
 }
 if expiry.Unix()<=end.Unix(){return zero,ErrUnavailable}
 receipt:=RM06Receipt{Schema:"420compliance-doobr-decision/v1",Issuer:a.Issuer,KeyID:a.KeyID,
  Audience:e.Audience,Environment:m.Environment,Domain:e.Domain,Jurisdiction:e.Jurisdiction,
  Request:r,Outcome:"ALLOW",PolicyDigest:m.PolicyDigest,ReviewDigest:m.ReviewDigest,
  PublicationScope:x.Fence.Scope,Sequence:x.Fence.Sequence,RevocationEpoch:x.Fence.RevocationEpoch,
  DependencyDigest:x.Fence.DependencyDigest,FactsDigest:e.FactsDigest,RequestDigest:decision.RequestDigest,
  IssuedAt:end.Unix(),ExpiresAt:expiry.Unix(),SaleHalted:halted}
 payload,err:=json.Marshal(receipt);if err!=nil{return zero,ErrUnavailable}
 pub,err:=a.Signer.PublicKey(ctx,a.KeyID)
 if err!=nil||!a.ReceiptKey.Equal(pub){return zero,ErrUnauthorized}
 sig,err:=a.Signer.Sign(ctx,a.KeyID,payload)
 final:=clock()
 if err!=nil||!ed25519.Verify(a.ReceiptKey,payload,sig)||final.Before(end)||
  !final.Before(expiry)||check(final)!=nil||ctx.Err()!=nil{
  return zero,ErrUnavailable
 }
 // The final independent operation check itself may have consumed time.
 after:=clock();if after.Before(final)||!after.Before(expiry)||ctx.Err()!=nil{return zero,ErrUnavailable}
 return RM06Envelope{base64.RawURLEncoding.EncodeToString(payload),base64.RawURLEncoding.EncodeToString(sig)},nil
}
func(a RM06API) serve(w http.ResponseWriter,r *http.Request,auth C051Authenticator,gate C076ServingGate,scope string,generation uint64){
 if r.Method!="POST"{w.Header().Set("Allow","POST");c051Fail(w,405);return}
 if auth==nil||gate==nil||scope!=a.PublicationScope||generation==0{c051Fail(w,503);return}
 if r.Header.Get("Content-Type")!="application/json"{c051Fail(w,415);return}
 token:=r.Header.Get("Authorization")
 if !strings.HasPrefix(token,"Bearer ")||len(token)<=7||len(token)>4096{c051Fail(w,401);return}
 raw,err:=io.ReadAll(http.MaxBytesReader(w,r.Body,maxC051Body))
 if err!=nil{c051Fail(w,400);return}
 // The request is flat: reject duplicate members, unknown fields and trailing JSON.
 members:=json.NewDecoder(bytes.NewReader(raw))
 open,err:=members.Token();if err!=nil||open!=json.Delim('{'){c051Fail(w,400);return}
 seen:=map[string]bool{}
 for members.More(){
  k,e:=members.Token();key,ok:=k.(string)
  if e!=nil||!ok||seen[key]{c051Fail(w,400);return};seen[key]=true
  var v json.RawMessage;if members.Decode(&v)!=nil{c051Fail(w,400);return}
 }
 if end,e:=members.Token();e!=nil||end!=json.Delim('}')||len(seen)!=14{c051Fail(w,400);return}
 var extra any
 if !errors.Is(members.Decode(&extra),io.EOF){c051Fail(w,400);return}
 decoder:=json.NewDecoder(bytes.NewReader(raw));decoder.DisallowUnknownFields()
 var request RM06Request
 if decoder.Decode(&request)!=nil||!rm06RequestValid(request){c051Fail(w,400);return}
 ctx,err:=auth.AuthorizeEvaluation(r.Context(),token[7:],request.TenantID)
 if err!=nil||ctx==nil||ctx.Err()!=nil{c051Fail(w,403);return}
 ok,err:=gate.CanServe(ctx,scope,generation)
 if err!=nil||!ok{c051Fail(w,503);return}
 response,err:=a.issue(ctx,request)
 if err!=nil{c051Fail(w,403);return}
 ok,err=gate.CanServe(ctx,scope,generation)
 if err!=nil||!ok{c051Fail(w,503);return}
 c051JSON(w,200,response)
}
