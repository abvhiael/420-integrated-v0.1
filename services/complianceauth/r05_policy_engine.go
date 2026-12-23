package complianceauth

// R05 is a deterministic, independently attested policy preparation engine.
// It composes existing C03/C04 components; it does not grant legal permission,
// sign execution receipts or replace the runtime's independent approval gate.
import (
 "bytes"
 "context"
 "crypto/ed25519"
 "encoding/json"
 "errors"
 "os"
 "path/filepath"
 "sort"
 "time"
)

var ErrR05Policy=errors.New("policy evidence invalid, stale or unavailable")
const R05EngineVersion="420compliance-jurisdiction-engine/v1"

type R05Rule struct {
 ID,Version,Scope,Jurisdiction,Kind,SourceDigest,ReviewDigest string
 Temporal TemporalRequest // At and KnowledgeAt are supplied by the signed fact snapshot.
 MandatoryFacts []string
 Quantity *CompiledPolicy
 Federal *FederalProductPolicy
 Travel *TravelPolicyPack
}
type R05Policy struct {
 Version,PolicyID,Issuer,Tenant,Domain,Audience,Environment,PublicationScope string
 SourceDigest,ReviewDigest string
 Sequence,RevocationEpoch uint64
 EffectiveFrom,EffectiveUntil,ReviewExpiresAt time.Time
 Graph AuthorityGraph
 RequiredScopes []string
 Rules []R05Rule
 Signature []byte
}
type R05Facts struct {
 Issuer,Tenant,Operation,Domain,Audience,Environment,PolicyDigest string
 VerifiedAt,ExpiresAt,At,KnowledgeAt time.Time
 Location AuthorityLocation
 Evidence Evidence
 Quantity PolicyEvalInput
 Federal *FederalProductFacts
 Delivery *BCDeliveryJourney
 Vancouver *VancouverBusinessEvidence
 Travel *TravelContext
 Signature []byte
}
type R05Trust struct {
 PolicyIssuer,FactsIssuer,Tenant,Domain,Audience,Environment,PublicationScope string
 PolicyKey,FactsKey ed25519.PublicKey
}
type R05RuleTrace struct {
 ID,Version,Scope,Jurisdiction,Kind,SourceDigest,ReviewDigest string
 Temporal TemporalDecision
 Outcome string
 Reasons []string
 Quantity *PolicyEvalResult
 Federal *FederalProductAssessment
 Delivery *BCJourneyResult
 Vancouver *VancouverBusinessResult
 Travel *TravelAdvice
}
type R05DecisionRecord struct {
 EngineVersion,PolicyDigest,SourceDigest,ReviewDigest,FactsDigest,RecordDigest string
 At time.Time
 Fence PublicationFence
 Policy R05Policy
 Facts R05Facts
 Resolution AuthorityResolution
 Rules []R05RuleTrace
 Composition CompositionDecision
 Outcome string
 Reasons []string
 PolicyAuthorized bool
}
func R05PolicyBytes(p R05Policy)[]byte{p.Signature=nil;b,_:=json.Marshal(p);return b}
func R05FactsBytes(f R05Facts)[]byte{f.Signature=nil;b,_:=json.Marshal(f);return b}
func R05PolicyDigest(p R05Policy)string{return Digest(R05PolicyBytes(p))}
func r05RecordDigest(r R05DecisionRecord)string{r.RecordDigest="";return r04Digest(r)}
func(t R05Trust)valid()bool{
 return c051Scope(t.PolicyIssuer)&&c051Scope(t.FactsIssuer)&&t.PolicyIssuer!=t.FactsIssuer&&len(t.PolicyKey)==32&&len(t.FactsKey)==32&&!bytes.Equal(t.PolicyKey,t.FactsKey)&&c051Scope(t.Tenant)&&c051Scope(t.Domain)&&c051Scope(t.Audience)&&c051Scope(t.Environment)&&c051Scope(t.PublicationScope)
}
func r05RuleValid(r R05Rule,p R05Policy)bool{
 if !c051Scope(r.ID)||!c051Scope(r.Version)||!c051Scope(r.Scope)||!c051Scope(r.Jurisdiction)||!digestValid(r.SourceDigest)||!digestValid(r.ReviewDigest)||!validNames(r.MandatoryFacts)||!r.Temporal.At.IsZero()||!r.Temporal.KnowledgeAt.IsZero()||len(r.Temporal.Versions)==0||len(r.Temporal.Versions)>256{return false}
 // Each rule's independently reviewed source is the latest record known in
 // this signed policy; historical evaluation may select an older source.
 hasSource:=false;for _,v:=range r.Temporal.Versions{if v.SourceDigest==r.SourceDigest{hasSource=true}}
 if !hasSource{return false}
 switch r.Kind{
 case "MANDATORY_FACTS","BC_DELIVERY","VANCOUVER_BUSINESS":return r.Quantity==nil&&r.Federal==nil&&r.Travel==nil
 case "QUANTITY":
  if r.Quantity==nil||r.Federal!=nil||r.Travel!=nil{return false};_,e:=CompileBoundedPolicy(*r.Quantity);return e==nil
 case "FEDERAL_PRODUCT":return r.Quantity==nil&&r.Travel==nil&&r.Federal!=nil&&r.Federal.SourceDigest==r.SourceDigest&&r.Federal.ReviewDigest==r.ReviewDigest&&digestValid(r.Federal.PolicyDigest)
 case "TRAVEL":return r.Quantity==nil&&r.Federal==nil&&r.Travel!=nil&&r.Travel.SourceDigest==r.SourceDigest&&r.Travel.ReviewDigest==r.ReviewDigest&&r.Travel.Domain==p.Domain&&r.Travel.Jurisdiction==r.Jurisdiction&&digestValid(r.Travel.PolicyDigest)
 };return false
}
func r05PolicyValid(t R05Trust,p R05Policy,f R05Facts,fence PublicationFence,now time.Time)bool{
 if !t.valid()||now.IsZero()||p.Version!=R05EngineVersion||!c051Scope(p.PolicyID)||p.Issuer!=t.PolicyIssuer||p.Tenant!=t.Tenant||p.Domain!=t.Domain||p.Audience!=t.Audience||p.Environment!=t.Environment||p.PublicationScope!=t.PublicationScope||!digestValid(p.SourceDigest)||!digestValid(p.ReviewDigest)||!ValidPublicationFence(fence,now)||fence.Scope!=p.PublicationScope||fence.Sequence!=p.Sequence||fence.RevocationEpoch!=p.RevocationEpoch||fence.PolicyDigest!=R05PolicyDigest(p)||p.EffectiveFrom.IsZero()||!p.EffectiveFrom.Before(p.EffectiveUntil)||now.Before(p.EffectiveFrom)||!now.Before(p.EffectiveUntil)||!now.Before(p.ReviewExpiresAt)||fence.ExpiresAt.After(p.EffectiveUntil)||fence.ExpiresAt.After(p.ReviewExpiresAt)||len(p.Rules)==0||len(p.Rules)>128||!validNames(p.RequiredScopes)||p.Graph.AsOf.IsZero()||p.Graph.AsOf.After(now)||len(p.Graph.Nodes)>256{return false}
 pb,fb:=R05PolicyBytes(p),R05FactsBytes(f)
 if len(pb)>512<<10||len(fb)>128<<10||!ed25519.Verify(t.PolicyKey,pb,p.Signature)||!ed25519.Verify(t.FactsKey,fb,f.Signature){return false}
 if f.Issuer!=t.FactsIssuer||f.Tenant!=t.Tenant||f.Domain!=t.Domain||f.Audience!=t.Audience||f.Environment!=t.Environment||!c051Scope(f.Operation)||f.PolicyDigest!=fence.PolicyDigest||f.At.IsZero()||f.KnowledgeAt.IsZero()||!f.At.Equal(now)||f.KnowledgeAt.After(now)||f.VerifiedAt.IsZero()||f.VerifiedAt.After(now)||now.Sub(f.VerifiedAt)>5*time.Minute||!now.Before(f.ExpiresAt)||f.ExpiresAt.Sub(f.VerifiedAt)>5*time.Minute||len(f.Evidence.RequiredFacts)>maxPolicyFacts||len(f.Quantity.Facts)>maxPolicyFacts{return false}
 seen:=map[string]bool{};sources,reviews:=[]string{},[]string{}
 for _,r:=range p.Rules{
  if !r05RuleValid(r,p)||seen[r.ID]{return false};seen[r.ID]=true;sources=append(sources,r.SourceDigest);reviews=append(reviews,r.ReviewDigest)
 }
 // Aggregate commitments are deterministic and must bind every rule's
 // actual source and independent review, not merely a caller-supplied label.
 sort.Strings(sources);sort.Strings(reviews)
 return p.SourceDigest==r04Digest(sources)&&p.ReviewDigest==r04Digest(reviews)
}
func r05Trace(rule R05Rule,p R05Policy,f R05Facts,now time.Time)R05RuleTrace{
 r:=R05RuleTrace{ID:rule.ID,Version:rule.Version,Scope:rule.Scope,Jurisdiction:rule.Jurisdiction,Kind:rule.Kind,SourceDigest:rule.SourceDigest,ReviewDigest:rule.ReviewDigest,Outcome:"REVIEW_REQUIRED"}
 fail:=func(reason string)R05RuleTrace{r.Reasons=[]string{reason};return r}
 q:=rule.Temporal;q.At=f.At;q.KnowledgeAt=f.KnowledgeAt
 d,e:=EvaluateTemporalApplicability(q);r.Temporal=d
 if e!=nil||d.State!="TEMPORALLY_APPLICABLE_REVIEW_REQUIRED"{return fail("TEMPORAL_REVIEW_REQUIRED")}
 matched:=false;for _,v:=range q.Versions{if v.EvidenceID==d.EvidenceID&&v.SourceDigest==rule.SourceDigest{matched=true}}
 if !matched{return fail("SELECTED_SOURCE_VERSION_NOT_REVIEWED")}
 missing,failed:=false,false
 for _,fact:=range rule.MandatoryFacts{v,ok:=f.Evidence.RequiredFacts[fact];if !ok{missing=true}else if !v{failed=true}}
 if failed{r.Outcome="DENY";return fail("MANDATORY_FACT_FAILED")}
 if missing{return fail("MANDATORY_FACT_MISSING")}
 switch rule.Kind{
 case "QUANTITY":
  v:=EvaluateBoundedPolicy(*rule.Quantity,f.Quantity);r.Quantity=&v;r.Reasons=append([]string(nil),v.ReasonCodes...)
  if v.Outcome=="DENY"{r.Outcome="DENY";return r};if v.Outcome!="CANDIDATE_AUTHORIZATION_REQUIRED"{return r}
 case "FEDERAL_PRODUCT":
  if f.Federal==nil{return fail("FEDERAL_FACTS_MISSING")}
  v:=AssessFederalProduct(*rule.Federal,*f.Federal,now);r.Federal=&v;r.Reasons=append([]string(nil),v.Reasons...);if v.State!="CANDIDATE_REVIEW_REQUIRED"{return r}
 case "BC_DELIVERY":
  if f.Delivery==nil{return fail("DELIVERY_FACTS_MISSING")}
  v:=EvaluateBCDeliveryJourney(*f.Delivery,now);r.Delivery=&v;r.Reasons=append([]string(nil),v.Reasons...);if v.Outcome!="CANDIDATE_REVIEW_REQUIRED"{return r}
 case "VANCOUVER_BUSINESS":
  if f.Vancouver==nil{return fail("BUSINESS_FACTS_MISSING")}
  v:=EvaluateVancouverBusiness(*f.Vancouver);r.Vancouver=&v;r.Reasons=append([]string(nil),v.Reasons...);if v.Outcome!="CANDIDATE_REVIEW_REQUIRED"{return r}
  if f.Delivery==nil||f.Delivery.OriginStoreID!=f.Vancouver.RetailerEntityID{return fail("BUSINESS_DELIVERY_ENTITY_MISMATCH")}
 case "TRAVEL":
  if f.Travel==nil{return fail("TRAVEL_FACTS_MISSING")}
  v:=EvaluateTravelGuidance(*rule.Travel,*f.Travel,now);r.Travel=&v;r.Reasons=append([]string(nil),v.Reasons...);if v.Outcome!="CANDIDATE_GUIDANCE_REVIEW_REQUIRED"{return r}
 case "MANDATORY_FACTS":
 default:return fail("UNKNOWN_RULE_KIND")
 }
 r.Outcome="ALLOW_CANDIDATE";return r
}
// ReproduceR05 computes a historical record using the exact independently
// signed policy/facts, historical public keys and evaluation time. It has no
// serving authority. Call EvaluateCurrentR05 for a current, durably retained
// preparation and never use a historical record as an authorization receipt.
func ReproduceR05(t R05Trust,p R05Policy,f R05Facts,fence PublicationFence,now time.Time)(R05DecisionRecord,error){
 out:=R05DecisionRecord{EngineVersion:R05EngineVersion,Outcome:"REVIEW_REQUIRED",PolicyAuthorized:false}
 if !r05PolicyValid(t,p,f,fence,now){return out,ErrR05Policy}
 // Own the immutable snapshot rather than retaining maps/slices supplied by
 // the caller after validation. Only bounded, serializable types occur here.
 raw,_:=json.Marshal(p);if c064JSON(raw,&out.Policy)!=nil{return out,ErrR05Policy}
 raw,_=json.Marshal(f);if c064JSON(raw,&out.Facts)!=nil{return out,ErrR05Policy}
 p,f=out.Policy,out.Facts
 out.PolicyDigest=fence.PolicyDigest;out.SourceDigest=p.SourceDigest;out.ReviewDigest=p.ReviewDigest;out.FactsDigest=Digest(R05FactsBytes(f));out.At=now;out.Fence=fence
 finish:=func()(R05DecisionRecord,error){out.RecordDigest=r05RecordDigest(out);return out,nil}
 if !f.Evidence.SourceVerified||!f.Evidence.CredentialsVerified||!f.Evidence.GeographyVerified||!f.Evidence.CurrentRevocation||!f.Evidence.PartnerVerified{out.Reasons=[]string{"MANDATORY_EVIDENCE_UNAVAILABLE"};return finish()}
 g:=p.Graph;g.AsOf=now
 loc,e:=ResolveAuthority(g,f.Location);out.Resolution=loc
 if e!=nil{out.Reasons=[]string{"JURISDICTION_REVIEW_REQUIRED"};return finish()}
 rules:=append([]R05Rule(nil),p.Rules...);sort.Slice(rules,func(i,j int)bool{return rules[i].ID<rules[j].ID})
 req:=CompositionRequest{RequiredScopes:p.RequiredScopes,ApplicableJurisdictions:loc.Jurisdictions}
 applicable:=map[string]bool{};for _,id:=range loc.Jurisdictions{applicable[id]=true}
 for _,rule:=range rules{
  if !applicable[rule.Jurisdiction]{continue}
  trace:=r05Trace(rule,p,f,now);out.Rules=append(out.Rules,trace)
  req.Requirements=append(req.Requirements,ComposedRequirement{Scope:rule.Scope,Jurisdiction:rule.Jurisdiction,RuleID:rule.ID,PolicyDigest:fence.PolicyDigest,ReviewDigest:rule.ReviewDigest,ReviewState:"INDEPENDENTLY_REVIEWED",Outcome:trace.Outcome})
 }
 comp,e:=ComposeReviewedPolicy(req);out.Composition=comp
 if e!=nil{out.Reasons=[]string{"COMPOSITION_REVIEW_REQUIRED"};return finish()}
 out.Outcome=comp.Outcome;out.Reasons=append([]string(nil),comp.Reasons...)
 return finish()
}
type R05Archive struct{Root string}
func(a R05Archive)dir()error{if !filepath.IsAbs(a.Root){return ErrR05Policy};s,e:=os.Lstat(a.Root);if e!=nil||!s.IsDir()||s.Mode().Perm()&0077!=0{return ErrR05Policy};return nil}
func(a R05Archive)retain(name string,raw []byte)error{
 if a.dir()!=nil||len(raw)>r04MaxRecord{return ErrR05Policy}
 if e:=r04Write(a.Root,name,raw);e!=nil{
  if !os.IsExist(e){return e};old,e:=r04Read(filepath.Join(a.Root,name),r04MaxRecord);if e!=nil||!bytes.Equal(old,raw){return ErrR05Policy}
 };return nil
}
func(a R05Archive)Record(t R05Trust,r R05DecisionRecord)error{
 if !digestValid(r.RecordDigest){return ErrR05Policy}
 expected,e:=ReproduceR05(t,r.Policy,r.Facts,r.Fence,r.At);if e!=nil||expected.RecordDigest!=r.RecordDigest||r05RecordDigest(r)!=r.RecordDigest{return ErrR05Policy}
 raw,e:=json.Marshal(r);if e!=nil{return ErrR05Policy};return a.retain(r.RecordDigest+".json",raw)
}
func(a R05Archive)Read(t R05Trust,digest string)(R05DecisionRecord,error){
 var r R05DecisionRecord
 if a.dir()!=nil||!digestValid(digest){return r,ErrR05Policy}
 raw,e:=r04Read(filepath.Join(a.Root,digest+".json"),r04MaxRecord);if e!=nil||c064JSON(raw,&r)!=nil||r.RecordDigest!=digest||r05RecordDigest(r)!=digest{return R05DecisionRecord{},ErrR05Policy}
 expected,e:=ReproduceR05(t,r.Policy,r.Facts,r.Fence,r.At);if e!=nil||expected.RecordDigest!=digest{return R05DecisionRecord{},ErrR05Policy};return expected,nil
}
func r05Current(ctx context.Context,store PublicationStore,fence PublicationFence,now time.Time)bool{
 if ctx==nil||ctx.Err()!=nil||store==nil||!ValidPublicationFence(fence,now){return false};p,e:=store.Load(ctx,fence.Scope);return e==nil&&r03SameFence(p,fence)&&ctx.Err()==nil
}
func EvaluateCurrentR05(ctx context.Context,store PublicationStore,archive R05Archive,t R05Trust,p R05Policy,f R05Facts,fence PublicationFence,clock func()time.Time)(R05DecisionRecord,error){
 if clock==nil{return R05DecisionRecord{},ErrR05Policy}
 now:=clock().UTC();if !r05Current(ctx,store,fence,now){return R05DecisionRecord{},ErrPublicationStale}
 r,e:=ReproduceR05(t,p,f,fence,now);if e!=nil{return r,e}
 check:=func()bool{at:=clock().UTC();return !at.Before(now)&&at.Sub(now)<=10*time.Second&&at.Before(f.ExpiresAt)&&at.Before(p.ReviewExpiresAt)&&at.Before(p.EffectiveUntil)&&r05Current(ctx,store,fence,at)}
 if !check(){return R05DecisionRecord{},ErrPublicationStale}
 if e=archive.Record(t,r);e!=nil{return R05DecisionRecord{},ErrR05Policy}
 // Durable history does not imply a still-current serving permit. Retain the
 // historical record if a later publication wins, but never return its result.
 if !check(){return R05DecisionRecord{},ErrPublicationStale}
 return r,nil
}
type R05CorrectionRecord struct{
 Version string
 Plan CorrectionPlan
 ErrorEvidence []byte
 Digest string
}
func(a R05Archive)RecordCorrection(plan CorrectionPlan,errorEvidence []byte)(R05CorrectionRecord,error){
 r:=R05CorrectionRecord{Version:R05EngineVersion,Plan:plan,ErrorEvidence:append([]byte(nil),errorEvidence...)}
 h:=plan.History
 if !plan.RequiresIndependentPublication||plan.Authorized||h.To!=plan.Next||h.From.Scope!=plan.Next.Scope||h.From.Sequence>=plan.Next.Sequence||h.From.RevocationEpoch>plan.Next.RevocationEpoch||!digestValid(h.SourceDigest)||!digestValid(h.ReviewDigest)||h.PreviousApprovalDigest!=h.From.PolicyDigest||h.At.IsZero()||!h.At.Before(h.LegalApprovalExpiresAt)||len(errorEvidence)==0||len(errorEvidence)>1<<20{return R05CorrectionRecord{},ErrR05Policy}
 payload,_:=json.Marshal(struct{Old PublicationFence;Reason string;Evidence []byte}{h.From,h.Reason,errorEvidence})
 if Digest(payload)!=h.HistoricErrorDigest{return R05CorrectionRecord{},ErrR05Policy}
 r.Digest=r04Digest(r);raw,_:=json.Marshal(r);if e:=a.retain("correction-"+r.Digest+".json",raw);e!=nil{return R05CorrectionRecord{},e};return r,nil
}
func(a R05Archive)ReadCorrection(digest string)(R05CorrectionRecord,error){
 var r R05CorrectionRecord
 if a.dir()!=nil||!digestValid(digest){return r,ErrR05Policy}
 raw,e:=r04Read(filepath.Join(a.Root,"correction-"+digest+".json"),r04MaxRecord);if e!=nil||c064JSON(raw,&r)!=nil||r.Digest!=digest{return R05CorrectionRecord{},ErrR05Policy}
 r.Digest="";if r04Digest(r)!=digest||r.Version!=R05EngineVersion{return R05CorrectionRecord{},ErrR05Policy};r.Digest=digest
 h:=r.Plan.History;payload,_:=json.Marshal(struct{Old PublicationFence;Reason string;Evidence []byte}{h.From,h.Reason,r.ErrorEvidence})
 if Digest(payload)!=h.HistoricErrorDigest{return R05CorrectionRecord{},ErrR05Policy};return r,nil
}
// Persist the exact historical error before requesting independent publication.
// A recorded plan is not proof of application; CAS remains authoritative.
func ApplyRecordedR05Correction(ctx context.Context,store PublicationStore,authority IndependentPublicationAuthority,archive R05Archive,plan CorrectionPlan,errorEvidence []byte,now time.Time)(R05CorrectionRecord,error){
 if ctx==nil||ctx.Err()!=nil{return R05CorrectionRecord{},ErrUnauthorized}
 r,e:=archive.RecordCorrection(plan,errorEvidence);if e!=nil{return R05CorrectionRecord{},e}
 return r,ApplyCorrection(ctx,store,authority,plan,now)
}
