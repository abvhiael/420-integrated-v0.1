package complianceauth

import (
 "context"
 "encoding/json"
 "time"
)

// R07 binds independently verified human identity to the exact operational
// role, session, scope and purpose. Assertions arrive only over the existing
// mutually authenticated, nonce- and input-bound R03 authority exchange.
// A Wallet, administrator, governance role, AI or caller-selected role is
// never an alternative identity or regulatory approval authority.
type r07IdentityRequest struct {
 Role, SubjectID, SessionID, CredentialDigest, Purpose, PolicyDigest, AuthorID, Binding string
}
type r07IdentityProof struct {
 Scope C064AuthorScope
 Environment, SubjectID, SessionID, Role, Purpose, PolicyDigest, AuthorID, Binding, DelegatedBy, DeviceID string
 Roles []string
 IssuedAt, ExpiresAt, SessionIssuedAt, SessionExpiresAt, AuthenticatedAt, MFAAt, DeviceVerifiedAt, MandateExpiresAt time.Time
 Revoked, DeviceTrusted bool
}

func r07ProofValid(p r07IdentityProof,q r07IdentityRequest,scope C064AuthorScope,env string,now time.Time) bool {
 switch q.Role {case "author","reviewer","approver","publisher","operator","auditor":default:return false}
 if now.IsZero() || !c064ID.MatchString(q.SubjectID) || !c064ID.MatchString(p.SessionID) ||
  p.Scope!=scope || p.Environment!=env || (env!="production"&&env!="testnet") ||
  p.SubjectID!=q.SubjectID || (q.SessionID!=""&&p.SessionID!=q.SessionID) ||
  p.Role!=q.Role || len(p.Roles)!=1 || p.Roles[0]!=q.Role ||
  p.Purpose!=q.Purpose || p.PolicyDigest!=q.PolicyDigest || p.Binding!=q.Binding ||
  (q.AuthorID!=""&&p.AuthorID!=q.AuthorID) || p.Revoked || !p.DeviceTrusted ||
  !c064ID.MatchString(p.DeviceID) || p.IssuedAt.IsZero() || p.IssuedAt.After(now) ||
  now.Sub(p.IssuedAt)>30*time.Second || !now.Before(p.ExpiresAt) || p.ExpiresAt.After(p.IssuedAt.Add(30*time.Second)) ||
  p.SessionIssuedAt.IsZero() || p.SessionIssuedAt.After(now) || !now.Before(p.SessionExpiresAt) ||
  p.SessionExpiresAt.Sub(p.SessionIssuedAt)>15*time.Minute ||
  p.AuthenticatedAt.IsZero() || p.AuthenticatedAt.After(now) || now.Sub(p.AuthenticatedAt)>=15*time.Minute ||
  p.MFAAt.IsZero() || p.MFAAt.After(now) || p.MFAAt.Before(p.AuthenticatedAt) || now.Sub(p.MFAAt)>=5*time.Minute ||
  p.DeviceVerifiedAt.IsZero() || p.DeviceVerifiedAt.After(now) || now.Sub(p.DeviceVerifiedAt)>=5*time.Minute ||
  !now.Before(p.MandateExpiresAt) {return false}
 if q.PolicyDigest!="" {
  if !digestValid(q.PolicyDigest)||!c064ID.MatchString(p.AuthorID)||p.AuthorID==p.SubjectID||
   !c064ID.MatchString(p.DelegatedBy)||p.DelegatedBy==p.SubjectID||p.DelegatedBy==p.AuthorID{return false}
 }
 return true
}

func(b *r03Broker) r07Identity(ctx context.Context,q r07IdentityRequest)(r07IdentityProof,error){
 if b==nil||b.client==nil||ctx==nil||ctx.Err()!=nil{return r07IdentityProof{},ErrUnauthorized}
 p,e:=r03Call[r07IdentityProof](ctx,b,"identity-assurance",q)
 if e!=nil||!r07ProofValid(p,q,b.scope,b.client.config.Environment,time.Now().UTC())||b.r08Authorize(ctx,"human-identity",q,p)!=nil||ctx.Err()!=nil||!r07ProofValid(p,q,b.scope,b.client.config.Environment,time.Now().UTC()){return r07IdentityProof{},ErrUnauthorized}
 return p,nil
}
func(b *r03Broker) r07Session(ctx context.Context,token,subject,session,role string,expires time.Time) error{
 if !c073Token([]byte(token))||!c064ID.MatchString(session){return ErrUnauthorized}
 q:=r07IdentityRequest{Role:role,SubjectID:subject,SessionID:session,CredentialDigest:Digest([]byte(token)),Purpose:"private-session"}
 raw,_:=json.Marshal(q);q.Binding=Digest(raw)
 p,e:=b.r07Identity(ctx,q);if e!=nil||!time.Now().Before(expires)||expires.After(p.SessionExpiresAt)||expires.After(p.MandateExpiresAt){return ErrUnauthorized}
 return nil
}

// The policy-specific authorization is rechecked independently of the
// review-console session, including for direct service calls.
func(b *r03Broker) VerifyReviewAssurance(ctx context.Context,r ReviewAuthorizationRequest,g ReviewerGrant)(time.Time,error){
 q:=r07IdentityRequest{Role:r.Role,SubjectID:r.ReviewerID,SessionID:r.SessionID,Purpose:"review-decision",PolicyDigest:r.PolicyDigest,AuthorID:r.AuthorID}
 raw,_:=json.Marshal(r);q.Binding=Digest(raw)
 p,e:=b.r07Identity(ctx,q)
 if e!=nil||p.DelegatedBy!=g.DelegatedBy||p.DelegatedBy==r.ApproverID||p.DelegatedBy==r.PublisherID{return time.Time{},ErrUnauthorized}
 until:=p.ExpiresAt
 for _,v:=range []time.Time{p.SessionExpiresAt,p.MandateExpiresAt,p.MFAAt.Add(5*time.Minute),p.DeviceVerifiedAt.Add(5*time.Minute),p.AuthenticatedAt.Add(15*time.Minute)}{if v.Before(until){until=v}}
 return until,nil
}

func r07PublicationPairValid(a PublicationApproval,r,p r07IdentityProof)bool{
 return r.SubjectID==a.ReviewerID&&p.SubjectID==a.PublisherID&&r.SubjectID!=p.SubjectID&&
  r.AuthorID==p.AuthorID&&r.AuthorID!=r.SubjectID&&r.AuthorID!=p.SubjectID&&
  r.DelegatedBy!=p.SubjectID&&p.DelegatedBy!=r.SubjectID&&r.SessionID!=p.SessionID
}
func(b *r03Broker) r07Publication(ctx context.Context,a PublicationApproval)error{
 if a.ReviewerID==a.PublisherID||a.Before.Scope!=a.After.Scope||a.After.Sequence<=a.Before.Sequence||a.After.RevocationEpoch<a.Before.RevocationEpoch||!digestValid(a.After.PolicyDigest){return ErrUnauthorized}
 raw,e:=publicationApprovalBytes(a);if e!=nil{return ErrUnauthorized}
 return b.r07ApprovalIdentities(ctx,a.ReviewerID,a.PublisherID,a.After.PolicyDigest,Digest(raw),"publication-approval")
}
func(b *r03Broker) r07ApprovalIdentities(ctx context.Context,reviewer,publisher,policy,binding,purpose string)error{
 if reviewer==publisher||!digestValid(policy)||!digestValid(binding)||(purpose!="publication-approval"&&purpose!="correction-approval"){return ErrUnauthorized}
 q:=r07IdentityRequest{Role:"reviewer",SubjectID:reviewer,Purpose:purpose,PolicyDigest:policy,Binding:binding}
 r,e:=b.r07Identity(ctx,q);if e!=nil{return ErrUnauthorized}
 q.Role="publisher";q.SubjectID=publisher;q.AuthorID=r.AuthorID
 p,e:=b.r07Identity(ctx,q)
 now:=time.Now().UTC()
 if e!=nil||!r07PublicationPairValid(PublicationApproval{ReviewerID:reviewer,PublisherID:publisher},r,p)||!now.Before(r.ExpiresAt)||!now.Before(r.SessionExpiresAt)||!now.Before(r.MandateExpiresAt)||now.Sub(r.MFAAt)>=5*time.Minute||now.Sub(r.DeviceVerifiedAt)>=5*time.Minute||ctx.Err()!=nil{return ErrUnauthorized}
 return nil
}
