package complianceauth

// R03 composes the existing independent authorities; it never creates an
// identity, approval, publication key or recovery permit.
import (
 "context"
 "crypto/ed25519"
 "encoding/json"
 "time"
)

type r03Broker struct{ client *C073Client; scope C064AuthorScope; managed *C073Client; durable *C072Store; policyKey,receiptKey string; receiptPublic ed25519.PublicKey; services R08ServiceConfig }
type r03Request struct { Nonce,Operation,Audience,Environment,Workload string; Scope C064AuthorScope; Input json.RawMessage }
type r03Response struct { Nonce,Operation,Issuer,Audience,Environment,Workload string; Scope C064AuthorScope; InputDigest string; Generation uint64; ExpiresAt time.Time; Output json.RawMessage }
func r03Call[T any](ctx context.Context,b *r03Broker,op string,input any)(T,error){
 var zero T
 if b==nil||b.client==nil||ctx==nil||ctx.Err()!=nil{return zero,ErrUnavailable}
 raw,e:=json.Marshal(input);if e!=nil{return zero,ErrUnavailable}
 nonce:=c073Nonce();if nonce==""{return zero,ErrUnavailable}
 cfg:=b.client.config
 request:=r03Request{nonce,op,cfg.Audience,cfg.Environment,cfg.ClientIdentity,b.scope,raw}
 var response r03Response
 if b.client.exchange(ctx,"/v1/compliance/runtime",request,&response,nil)!=nil{return zero,ErrUnavailable}
 now:=time.Now().UTC()
 if response.Nonce!=nonce||response.Operation!=op||response.Scope!=b.scope||response.Issuer!=cfg.Issuer||response.Audience!=cfg.Audience||response.Environment!=cfg.Environment||response.Workload!=cfg.ClientIdentity||response.InputDigest!=Digest(raw)||!now.Before(response.ExpiresAt)||response.ExpiresAt.After(now.Add(30*time.Second)){return zero,ErrUnavailable}
 if len(response.Output)==0||string(response.Output)=="null"||r06JSON(response.Output,&zero,true)!=nil||!b.client.acceptGeneration("runtime",response.Generation){return zero,ErrUnavailable}
 return zero,nil
}
func(b *r03Broker) verify(ctx context.Context,op string,input any)error{
 v,e:=r03Call[struct{Verified bool}](ctx,b,op,input);if e!=nil||!v.Verified{return ErrUnauthorized};return nil
}
type r03TokenKey struct{}
func(b *r03Broker) AuthorizeEvaluation(ctx context.Context,token,tenant string)(context.Context,error){
 if tenant!=b.scope.Tenant||!c073Token([]byte(token)){return nil,ErrUnauthorized}
 if e:=b.verify(ctx,"authorize-evaluation",struct{Token,Tenant string}{token,tenant});e!=nil{return nil,e}
 return context.WithValue(ctx,r03TokenKey{},token),nil
}
// Broker responses are mTLS-authenticated and nonce/input-bound by r03Call.
func(b *r03Broker) AuthorizeService(ctx context.Context,token string,s R06ServiceScope)(context.Context,R06ServiceIdentity,error){
 if b==nil||s.Tenant!=b.scope.Tenant||!c073Token([]byte(token))||!digestValid(s.Binding){return nil,R06ServiceIdentity{},ErrUnauthorized}
 if (s.Route=="evaluate"&&s.Audience!="420compliance-evaluate")||(s.Route=="doobr-decision"&&s.Audience!="doobr")||(s.Route=="doobr-regional"&&s.Audience!="doobr-regional")||(s.Route=="consumer-discovery"&&!r10Consumer(s.Audience))||(s.Route!="evaluate"&&s.Route!="doobr-decision"&&s.Route!="doobr-regional"&&s.Route!="consumer-discovery"){return nil,R06ServiceIdentity{},ErrUnauthorized}
 id,e:=r03Call[R06ServiceIdentity](ctx,b,"authorize-service",struct{Token string;Scope R06ServiceScope}{token,s});if e!=nil||!r06IdentityValid(id,s,time.Now().UTC())||b.r08Authorize(ctx,"service-identity",struct{CredentialDigest string;Scope R06ServiceScope}{Digest([]byte(token)),s},id)!=nil{return nil,R06ServiceIdentity{},ErrUnauthorized}
 return context.WithValue(ctx,r03TokenKey{},token),id,nil
}
func(b *r03Broker) Approval(ctx context.Context,old,next PublicationFence)(PublicationApproval,error){
 a,e:=r03Call[PublicationApproval](ctx,b,"publication-approval",struct{Before,After PublicationFence}{old,next})
 if e!=nil||a.Before!=old||a.After!=next||b.r07Publication(ctx,a)!=nil{return PublicationApproval{},ErrUnauthorized};return a,nil
}
func(b *r03Broker) VerifyAuthorSession(ctx context.Context,token string)(C064AuthorSession,error){
 v,e:=r03Call[C064AuthorSession](ctx,b,"author-session",token);if e!=nil||v.Scope!=b.scope||v.Role!="author"||v.Revoked||b.r07Session(ctx,token,v.SubjectID,v.SessionID,"author",v.ExpiresAt)!=nil{return C064AuthorSession{},ErrUnauthorized};return v,nil
}
func(b *r03Broker) EndAuthorSession(ctx context.Context,token string)error{return b.verify(ctx,"author-logout",token)}
func(b *r03Broker) Citation(ctx context.Context,s C064AuthorScope,r C064CitationRef)(C064CitedText,error){
 if s!=b.scope{return C064CitedText{},ErrUnauthorized};return r03Call[C064CitedText](ctx,b,"citation",r)
}
func(b *r03Broker) VerifyReviewConsoleSession(ctx context.Context,token string)(C065Session,error){
 v,e:=r03Call[C065Session](ctx,b,"review-console-session",token);if e!=nil||v.Scope!=b.scope||v.Revoked||(v.Role!="reviewer"&&v.Role!="approver")||b.r07Session(ctx,token,v.ReviewerID,v.SessionID,v.Role,v.ExpiresAt)!=nil{return C065Session{},ErrUnauthorized};return v,nil
}
func(b *r03Broker) EndReviewConsoleSession(ctx context.Context,token string)error{return b.verify(ctx,"review-logout",token)}
func(b *r03Broker) VerifyReviewerGrant(ctx context.Context,id,domain,jurisdiction string)(ReviewerGrant,error){
 if domain!=b.scope.Domain||jurisdiction!=b.scope.Jurisdiction{return ReviewerGrant{},ErrUnauthorized}
 return r03Call[ReviewerGrant](ctx,b,"reviewer-grant",struct{ID,Domain,Jurisdiction string}{id,domain,jurisdiction})
}
func(b *r03Broker) VerifyReviewerSession(ctx context.Context,id string)(ReviewerSession,error){return r03Call[ReviewerSession](ctx,b,"reviewer-session",id)}
func(b *r03Broker) VerifyReviewSignature(ctx context.Context,id,key string,payload,signature []byte)error{return b.verify(ctx,"review-signature",struct{ID,Key string;Payload,Signature []byte}{id,key,payload,signature})}
func(b *r03Broker) VerifyReviewImpact(ctx context.Context,d C064DraftVersion,i ImpactReport)error{
 if d.Scope!=b.scope{return ErrUnauthorized};return b.verify(ctx,"review-impact",struct{Draft C064DraftVersion;Impact ImpactReport}{d,i})
}
func(b *r03Broker) VerifyOperator(ctx context.Context,token string)(C066OperatorSession,error){
 v,e:=r03Call[C066OperatorSession](ctx,b,"operator-session",token);if e!=nil||v.Scope!=b.scope||v.Role!="publisher_operator"||v.Revoked||b.r07Session(ctx,token,v.SubjectID,v.SessionID,"operator",v.ExpiresAt)!=nil{return C066OperatorSession{},ErrUnauthorized};return v,nil
}
func(b *r03Broker) VerifyOperatorWebSession(ctx context.Context,token string)(C066HTTPSession,error){
 v,e:=r03Call[C066HTTPSession](ctx,b,"operator-web-session",token);if e!=nil||v.Scope!=b.scope||v.Role!="publisher_operator"||v.Revoked||b.r07Session(ctx,token,v.SubjectID,v.SessionID,"operator",v.ExpiresAt)!=nil{return C066HTTPSession{},ErrUnauthorized};return v,nil
}
func(b *r03Broker) SourceStatus(ctx context.Context,s C064AuthorScope,now time.Time)([]SourceHealthDecision,error){
 if s!=b.scope{return nil,ErrUnauthorized};return r03Call[[]SourceHealthDecision](ctx,b,"source-status",now)
}
func(b *r03Broker) AffectedApps(ctx context.Context,s C064AuthorScope)([]C066AffectedApp,error){
 if s!=b.scope{return nil,ErrUnauthorized};return r03Call[[]C066AffectedApp](ctx,b,"affected-apps",s)
}
func(b *r03Broker) KeyStatus(ctx context.Context,s C064AuthorScope,now time.Time)([]PublicationKeyState,error){
 if s!=b.scope{return nil,ErrUnauthorized};k,_,e:=b.managed.PublicationKey(ctx,b.policyKey);if e!=nil{return nil,e};return []PublicationKeyState{k},nil
}
func(b *r03Broker) VerifyAuditor(ctx context.Context,token string)(C067AuditorSession,error){
 v,e:=r03Call[C067AuditorSession](ctx,b,"auditor-session",token);if e!=nil||v.Scope!=b.scope||v.Role!="auditor"||v.Revoked||b.r07Session(ctx,token,v.SubjectID,v.SessionID,"auditor",v.ExpiresAt)!=nil{return C067AuditorSession{},ErrUnauthorized};return v,nil
}
func(b *r03Broker) VerifyAuditorWebSession(ctx context.Context,token string)(C067HTTPSession,error){
 v,e:=r03Call[C067HTTPSession](ctx,b,"auditor-web-session",token);if e!=nil||v.Revoked||v.Token!=token{return C067HTTPSession{},ErrUnauthorized}
 a,e:=b.VerifyAuditor(ctx,token);if e!=nil||v.ExpiresAt.After(a.ExpiresAt)||!time.Now().Before(v.ExpiresAt){return C067HTTPSession{},ErrUnauthorized};return v,nil
}
// Protected audit storage requires case-specific evidence, never the legacy
// scope-only inspection path.
func(b *r03Broker) Inspect(context.Context,C064AuthorScope,string,string)(C067EvidenceItem,error){return C067EvidenceItem{},ErrUnauthorized}
func(b *r03Broker) InspectForCase(ctx context.Context,a C067AuditorSession,source,id,purpose string)(C067EvidenceItem,error){
 if a.Scope!=b.scope{return C067EvidenceItem{},ErrUnauthorized};return r03Call[C067EvidenceItem](ctx,b,"case-evidence",struct{Session C067AuditorSession;Source,ID,Purpose string}{a,source,id,purpose})
}
func(b *r03Broker) PrivacyRef(ctx context.Context,s C064AuthorScope,source,id string)(C075Ref,error){
 if s!=b.scope{return C075Ref{},ErrUnauthorized};v,e:=r03Call[C075Ref](ctx,b,"privacy-ref",struct{Source,ID string}{source,id});if e!=nil||!c075Ref(v,false){return C075Ref{},ErrUnauthorized};return v,nil
}
func(b *r03Broker) RevalidateCase(ctx context.Context,a C067AuditorSession,source,id,purpose string)error{
 if a.Scope!=b.scope{return ErrUnauthorized};return b.verify(ctx,"case-revalidate",struct{Session C067AuditorSession;Source,ID,Purpose string}{a,source,id,purpose})
}
func(b *r03Broker) CurrentTravelPolicy(ctx context.Context,region,domain string)(TravelPolicyPublication,error){
 q:=struct{Region,Domain string}{region,domain}
 v,e:=r03Call[TravelPolicyPublication](ctx,b,"travel-policy",q)
 if e!=nil||v.Region!=region||v.Domain!=domain||b.r08Authorize(ctx,"regional-discovery",q,v)!=nil{return TravelPolicyPublication{},ErrUnavailable}
 return v,nil
}
func(b *r03Broker) ResolveDOOBr(ctx context.Context,r RM06Request,now time.Time)(RM06Resolved,error){
 token,_:=ctx.Value(r03TokenKey{}).(string);if token==""||r.TenantID!=b.scope.Tenant{return RM06Resolved{},ErrUnauthorized}
 return r03Call[RM06Resolved](ctx,b,"resolve-doobr",struct{Token string;Request RM06Request;Now time.Time}{token,r,now})
}
func(b *r03Broker) VerifyDOOBrOperation(ctx context.Context,r RM06Request,f PublicationFence,now time.Time)error{
 token,_:=ctx.Value(r03TokenKey{}).(string);if token==""||r.TenantID!=b.scope.Tenant{return ErrUnauthorized}
 if b.verify(ctx,"verify-doobr-operation",struct{Token string;Request RM06Request;Fence PublicationFence;Now time.Time}{token,r,f,now})!=nil{return ErrUnauthorized}
 return b.r08Authorize(ctx,"operation-identity",struct{CredentialDigest string;Request RM06Request;Fence PublicationFence}{Digest([]byte(token)),r,f},struct{Verified bool}{true})
}
func(b *r03Broker) VerifyStage(ctx context.Context,r DOOBrStageRequest,now time.Time)error{return b.verify(ctx,"verify-stage",struct{Request DOOBrStageRequest;Now time.Time}{r,now})}
func(b *r03Broker) VerifySafetyAction(ctx context.Context,r DOOBrRecoveryRequest,state DOOBrRecoveryState,now time.Time)error{return b.verify(ctx,"verify-safety",struct{Request DOOBrRecoveryRequest;State DOOBrRecoveryState;Now time.Time}{r,state,now})}
func(b *r03Broker) VerifyRegionalDiscovery(ctx context.Context,r RM08RegionRequest,digest string,now time.Time)(RM08RegionEvidence,error){
 token,_:=ctx.Value(r03TokenKey{}).(string);if token==""||r.TenantID!=b.scope.Tenant{return RM08RegionEvidence{},ErrUnauthorized}
 if b.durable==nil{return RM08RegionEvidence{},ErrUnavailable};f,e:=b.durable.Load(ctx,b.durable.PublicationScope);if e!=nil||f.PolicyDigest!=digest||!ValidPublicationFence(f,now){return RM08RegionEvidence{},ErrUnavailable}
 v,e:=r03Call[RM08RegionEvidence](ctx,b,"verify-regional-discovery",struct{Token string;Request RM08RegionRequest;Digest string;Now time.Time}{token,r,digest,now})
 if e!=nil||b.r08Authorize(ctx,"regional-discovery",struct{CredentialDigest string;Request RM08RegionRequest;Fence PublicationFence}{Digest([]byte(token)),r,f},v)!=nil{return RM08RegionEvidence{},ErrUnauthorized};return v,nil
}
func(b *r03Broker) PublicKey(ctx context.Context,key string)(ed25519.PublicKey,error){
 if key!=b.receiptKey{return nil,ErrUnauthorized}
 v,e:=r03Call[struct{PublicKey []byte}](ctx,b,"receipt-public-key",key);if e!=nil||!b.receiptPublic.Equal(ed25519.PublicKey(v.PublicKey)){return nil,ErrUnauthorized};return ed25519.PublicKey(v.PublicKey),nil
}
func(b *r03Broker) Sign(ctx context.Context,key string,payload []byte)([]byte,error){
 if key!=b.receiptKey||len(payload)==0||len(payload)>16384{return nil,ErrUnauthorized}
 v,e:=r03Call[struct{Signature []byte}](ctx,b,"sign-receipt",struct{Key string;Payload []byte}{key,payload})
 if e!=nil||!ed25519.Verify(b.receiptPublic,payload,v.Signature){return nil,ErrUnauthorized};if _,e=b.PublicKey(ctx,key);e!=nil{return nil,e};return v.Signature,nil
}
func(b *r03Broker) SendInvalidation(ctx context.Context,subscriber string,event ComplianceImpactEvent)error{
 if b==nil||!c051Scope(subscriber)||event.KeyID!=b.receiptKey||!VerifyComplianceImpact(event,b.receiptPublic)||event.RevocationEpoch==0||event.IssuedAt.After(time.Now().UTC()){return ErrImpactUnavailable}
 q,e:=b.r08Request("invalidation-delivery",struct{Subscriber string;Event ComplianceImpactEvent}{subscriber,event},struct{Acknowledged bool}{true});if e!=nil{return ErrImpactUnavailable}
 proof,e:=r03Call[r08Bundle](ctx,b,"deliver-invalidation",q)
 if e!=nil||!r08Verify(b.services,q,proof,time.Now().UTC())||ctx.Err()!=nil{return ErrImpactUnavailable};return nil
}
type r03EvalAuthority struct{b *r03Broker; trust Trust}
func(a r03EvalAuthority) VerifyApproval(string,string,string,time.Time)error{return ErrUnauthorized}
func(a r03EvalAuthority) VerifyEvidence(EvaluationRequest,time.Time)(Evidence,error){return Evidence{},ErrUnauthorized}
func(a r03EvalAuthority) VerifyApprovalContext(ctx context.Context,policy,review,token string,now time.Time)error{
 k,epoch,e:=a.b.managed.PublicationKey(ctx,a.b.policyKey)
 pinned:=a.trust.Keys[a.b.policyKey]
 if e!=nil||k.Compromised||epoch>a.trust.MinimumEpoch||!pinned.Public.Equal(k.PublicKey)||now.Before(k.NotBefore)||!now.Before(k.NotAfter){return ErrUnauthorized}
 return a.b.verify(ctx,"verify-approval",struct{Policy,Review,Token string;Now time.Time}{policy,review,token,now})
}
func(a r03EvalAuthority) VerifyEvidenceContext(ctx context.Context,r EvaluationRequest,now time.Time)(Evidence,error){
 token,_:=ctx.Value(r03TokenKey{}).(string)
 if token==""||r.TenantID!=a.b.scope.Tenant{return Evidence{},ErrUnauthorized}
 binding,ok:=ctx.Value(r06IdentityKey{}).(r06IdentityState)
 if !ok||binding.identity.Scope.Tenant!=r.TenantID||!digestValid(binding.identity.Scope.Binding)||!time.Now().UTC().Before(binding.identity.ExpiresAt){return Evidence{},ErrUnauthorized}
 v,e:=r03Call[Evidence](ctx,a.b,"verify-evidence",struct{Token string;Request EvaluationRequest;Now time.Time}{token,r,now})
 if e!=nil||r08Digest(v)!=r.FactsDigest||a.b.r08Authorize(ctx,r08EvidencePurpose(r.Action),struct{CredentialDigest string;Service R06ServiceIdentity;Request EvaluationRequest}{Digest([]byte(token)),binding.identity,r},v)!=nil{return Evidence{},ErrUnauthorized};return v,nil
}

// Compose the canonical local retention/tombstone/hold gate with the independently
// authenticated external case repository. Neither check may substitute for the other.
type r03CaseRepository struct{ local C075AuditorRepository; broker *r03Broker }
func(r r03CaseRepository)Inspect(context.Context,C064AuthorScope,string,string)(C067EvidenceItem,error){return C067EvidenceItem{},ErrUnauthorized}
func(r r03CaseRepository)InspectForCase(ctx context.Context,a C067AuditorSession,source,id,purpose string)(C067EvidenceItem,error){
 if r.local.CheckCase(ctx,a,source,id,purpose)!=nil{return C067EvidenceItem{},ErrC075Denied}
 item,e:=r.broker.InspectForCase(ctx,a,source,id,purpose);if e!=nil||r.RevalidateCase(ctx,a,source,id,purpose)!=nil{return C067EvidenceItem{},ErrC075Denied};return item,nil
}
func(r r03CaseRepository)RevalidateCase(ctx context.Context,a C067AuditorSession,source,id,purpose string)error{
 if r.local.CheckCase(ctx,a,source,id,purpose)!=nil||r.broker.RevalidateCase(ctx,a,source,id,purpose)!=nil||r.local.CheckCase(ctx,a,source,id,purpose)!=nil{return ErrC075Denied};return nil
}

func(b *r03Broker) EndOperatorSession(ctx context.Context,token string)error{return b.verify(ctx,"operator-logout",token)}
func(b *r03Broker) EndAuditorSession(ctx context.Context,token string)error{return b.verify(ctx,"auditor-logout",token)}
