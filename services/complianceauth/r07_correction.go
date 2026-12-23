package complianceauth

import (
 "context"
 "crypto/ed25519"
 "encoding/json"
 "time"
)

// A correction is an immutable, encrypted durable activation intent, not an
// unhalt, rollback or reuse of a previous approval. The historic error is
// retained in the existing encrypted job; its digest is independently signed.
type R07CorrectionIntent struct {
 Plan CorrectionPlan
 ErrorEvidence []byte
}
type R07CorrectionApproval struct {
 KeyID,ReviewerID,PublisherID,IntentDigest string
 Before,After PublicationFence
 ValidUntil time.Time
 Signature []byte
}
type r07CorrectionAuthority interface {
 VerifyCorrection(context.Context,R07CorrectionIntent) error
}
type r07CorrectionProvider interface {
 CorrectionApproval(context.Context,R07CorrectionIntent)(R07CorrectionApproval,error)
}
func r07CorrectionDigest(c R07CorrectionIntent)string{
 raw,e:=json.Marshal(c);if e!=nil{return ""};return Digest(raw)
}
func r07CorrectionValid(c R07CorrectionIntent,a C072Activation,now time.Time)bool{
 h:=c.Plan.History;m:=a.Signed.Manifest
 if now.IsZero()||!c.Plan.RequiresIndependentPublication||c.Plan.Authorized||
  !r03SameFence(h.From,a.Before)||!r03SameFence(h.To,a.After)||!r03SameFence(c.Plan.Next,a.After)||
  !ValidPublicationFence(a.Before,now)||!ValidPublicationFence(a.After,now)||a.After.Scope!=a.Before.Scope||
  a.After.Sequence<=a.Before.Sequence||a.After.RevocationEpoch<a.Before.RevocationEpoch||
  !digestValid(h.HistoricErrorDigest)||!digestValid(h.SourceDigest)||!digestValid(h.ReviewDigest)||
  h.ReviewDigest!=m.ReviewDigest||h.PreviousApprovalDigest!=a.Before.PolicyDigest||
  h.At.IsZero()||h.At.After(now)||!now.Before(h.LegalApprovalExpiresAt)||a.After.ExpiresAt.After(h.LegalApprovalExpiresAt)||
  h.Reason==""||len(h.Reason)>1024||len(c.ErrorEvidence)==0||len(c.ErrorEvidence)>64<<10{return false}
 raw,e:=json.Marshal(struct{Old PublicationFence;Reason string;Evidence []byte}{h.From,h.Reason,c.ErrorEvidence})
 return e==nil&&Digest(raw)==h.HistoricErrorDigest
}
func r07CorrectionBytes(a R07CorrectionApproval)([]byte,error){
 a.Signature=nil
 return json.Marshal(struct{Domain string;Approval R07CorrectionApproval}{"420compliance-independent-correction/v1",a})
}
func(a SignedIndependentPublicationAuthority) VerifyCorrection(ctx context.Context,c R07CorrectionIntent)error{
 if ctx==nil||ctx.Err()!=nil||a.Clock==nil{return ErrUnauthorized}
 provider,ok:=a.Provider.(r07CorrectionProvider);if !ok{return ErrUnauthorized}
 proof,e:=provider.CorrectionApproval(ctx,c)
 now:=a.Clock();key:=a.TrustedReviewerKeys[proof.KeyID]
 if e!=nil||ctx.Err()!=nil||now.IsZero()||len(key)!=ed25519.PublicKeySize||len(proof.Signature)!=ed25519.SignatureSize||
  !c064ID.MatchString(proof.ReviewerID)||!c064ID.MatchString(proof.PublisherID)||proof.ReviewerID==proof.PublisherID||
  proof.IntentDigest!=r07CorrectionDigest(c)||!r03SameFence(proof.Before,c.Plan.History.From)||!r03SameFence(proof.After,c.Plan.Next)||
  !now.Before(proof.ValidUntil)||proof.ValidUntil.After(now.Add(5*time.Minute))||!now.Before(c.Plan.History.LegalApprovalExpiresAt){return ErrUnauthorized}
 raw,e:=r07CorrectionBytes(proof);if e!=nil||!ed25519.Verify(key,raw,proof.Signature){return ErrUnauthorized};return nil
}
func(b *r03Broker) CorrectionApproval(ctx context.Context,c R07CorrectionIntent)(R07CorrectionApproval,error){
 // No historic source contents are transmitted; independent authority
 // receives the complete immutable history and exact evidence commitment.
 q:=struct{History CorrectionHistory;IntentDigest string}{c.Plan.History,r07CorrectionDigest(c)}
 a,e:=r03Call[R07CorrectionApproval](ctx,b,"correction-approval",q)
 if e!=nil||a.IntentDigest!=q.IntentDigest||!r03SameFence(a.Before,c.Plan.History.From)||!r03SameFence(a.After,c.Plan.Next){return R07CorrectionApproval{},ErrUnauthorized}
 raw,e:=r07CorrectionBytes(a)
 if e!=nil||b.r07ApprovalIdentities(ctx,a.ReviewerID,a.PublisherID,a.After.PolicyDigest,Digest(raw),"correction-approval")!=nil{return R07CorrectionApproval{},ErrUnauthorized}
 return a,nil
}
func r07VerifyCorrection(ctx context.Context,authority IndependentPublicationAuthority,a C072Activation,now time.Time)error{
 if a.Correction==nil{return nil}
 if !r07CorrectionValid(*a.Correction,a,now){return ErrUnauthorized}
 v,ok:=authority.(r07CorrectionAuthority);if !ok||v.VerifyCorrection(ctx,*a.Correction)!=nil||ctx.Err()!=nil{return ErrUnauthorized};return nil
}
