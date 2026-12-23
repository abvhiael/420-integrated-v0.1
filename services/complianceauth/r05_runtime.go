package complianceauth

import (
 "context"
 "crypto/ed25519"
 "encoding/json"
 "os"
 "path/filepath"
 "time"
)

// An enabled R05 profile requires the existing independently managed
// reviewer key, a separate fact issuer, and a protected history mount.
// This is an explicit migration option for the generic evidence API; it
// cannot silently degrade to the legacy boolean-only evaluator.
type R05RuntimeConfig struct {
 FactsIssuer string
 FactsPublicKey []byte
 HistoryDirectory string
}
func(c *R05RuntimeConfig)valid(o *R03OperationalConfig)bool{
 if c==nil{return true}
 if !c051Scope(c.FactsIssuer)||c.FactsIssuer==o.ReviewerKeyID||c.FactsIssuer==o.PolicyKeyID||c.FactsIssuer==o.ReceiptKeyID||c.FactsIssuer==o.RecoveryIssuer||!r03PublicKey(c.FactsPublicKey)||!filepath.IsAbs(c.HistoryDirectory){return false}
 for _,k:=range [][]byte{o.ReviewerPublicKey,o.PolicyPublicKey,o.ReceiptPublicKey,o.RecoveryPublicKey}{if ed25519.PublicKey(c.FactsPublicKey).Equal(ed25519.PublicKey(k)){return false}}
 st,e:=os.Lstat(c.HistoryDirectory);return e==nil&&st.IsDir()&&st.Mode().Perm()&0077==0
}
type R05Resolved struct{Policy R05Policy; Facts R05Facts}
type r05RuntimeAssessment struct{Trust R05Trust; Archive R05Archive}
func(r r05RuntimeAssessment)prepare(ctx context.Context,b *r03Broker,store R05PublicationReader,req C051DecisionRequest,requestBinding,runtimeReviewDigest string,x *R05Resolved,fence PublicationFence)(R05DecisionRecord,error){
 if b==nil||x==nil||ctx==nil||ctx.Err()!=nil{return R05DecisionRecord{},ErrUnauthorized}
 f:=x.Facts
 evidence,e:=json.Marshal(f.Evidence)
 if e!=nil||f.Tenant!=req.TenantID||f.Operation!=req.OperationRef||f.Stage!=req.Stage||f.Action!=req.Action||f.RequestBinding!=requestBinding||!digestValid(requestBinding)||x.Policy.RuntimePolicyDigest!=req.PolicyDigest||x.Policy.RuntimeReviewDigest!=runtimeReviewDigest||Digest(evidence)!=req.FactsDigest{return R05DecisionRecord{},ErrUnauthorized}
 // Protected retention and external head witness are independent obligations.
 // The provider cannot substitute a positive response for the signed facts,
 // local evaluation or encrypted archive.
 binding:=struct{Tenant,Operation,Stage,Action,PolicyDigest,FactsDigest,RequestBinding,RuntimeReviewDigest string}{f.Tenant,f.Operation,f.Stage,f.Action,R05PolicyDigest(x.Policy),Digest(R05FactsBytes(f)),requestBinding,runtimeReviewDigest}
 if b.verify(ctx,"authorize-policy-history",binding)!=nil{return R05DecisionRecord{},ErrUnauthorized}
 rcd,e:=EvaluateCurrentR05(ctx,store,r.Archive,r.Trust,x.Policy,f,fence,time.Now)
 if e!=nil{return R05DecisionRecord{},e}
 if b.verify(ctx,"retain-policy-history",struct{RecordDigest string;Binding any}{rcd.RecordDigest,binding})!=nil||!r05Current(ctx,store,fence,time.Now().UTC())||!time.Now().UTC().Before(r05Expiry(rcd)){return R05DecisionRecord{},ErrUnavailable}
 return rcd,nil
}

func r05GenericBinding(r C051DecisionRequest)string{raw,_:=json.Marshal(r);return Digest(raw)}
type r05DOOBrPreparation struct{ assessment *r05RuntimeAssessment; broker *r03Broker; store R05PublicationReader }
func(p r05DOOBrPreparation)PrepareDOOBr(ctx context.Context,r RM06Request,x RM06Resolved)(time.Time,error){
 if p.assessment==nil{return time.Time{},ErrUnauthorized}
 e:=x.Evaluation;req:=C051DecisionRequest{TenantID:e.TenantID,OperationRef:e.OperationRef,Stage:e.Stage,Action:e.Action,PolicyDigest:x.Fence.PolicyDigest,FactsDigest:e.FactsDigest}
 record,err:=p.assessment.prepare(ctx,p.broker,p.store,req,rm06Binding(r),x.Policy.Manifest.Manifest.ReviewDigest,x.Assessment,x.Fence)
 if err!=nil||record.Outcome!="REVIEWED_CANDIDATE_AUTHORIZATION_REQUIRED"{return time.Time{},ErrUnauthorized}
 return r05Expiry(record),nil
}
