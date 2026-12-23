package complianceauth

import (
 "context"
 "crypto/ed25519"
 "crypto/rand"
 "encoding/json"
 "encoding/base64"
 "errors"
 "os"
 "path/filepath"
 "reflect"
 "sort"
 "strings"
 "testing"
 "time"
)

type r05Fixture struct{
 trust R05Trust
 reviewer,factKey ed25519.PrivateKey
 policy R05Policy
 facts R05Facts
 fence PublicationFence
 archive R05Archive
 now time.Time
}
func r05Node(id,kind,parent,jur string,now time.Time)AuthorityNode{
 return AuthorityNode{ID:id,Kind:kind,ParentID:parent,LegalJurisdictionID:jur,SourceDigest:Digest([]byte(id)),EffectiveFrom:now.Add(-24*time.Hour)}
}
func r05Rule(id,scope,jur,kind string,now time.Time)R05Rule{
 source:=Digest([]byte("source-"+id))
 return R05Rule{ID:id,Version:"rule-v1",Scope:scope,Jurisdiction:jur,Kind:kind,SourceDigest:source,ReviewDigest:Digest([]byte("review-"+id)),MandatoryFacts:[]string{"verified"},Temporal:TemporalRequest{Timezone:"UTC",StartLocal:"00:00",EndLocal:"23:59",Versions:[]TemporalVersion{{EvidenceID:"source-"+id,SourceDigest:source,RecordedAt:now.Add(-time.Hour),EffectiveFrom:now.Add(-24*time.Hour)}}}}
}
func r05Seal(p *R05Policy,f *R05Facts,fence *PublicationFence,reviewer,factKey ed25519.PrivateKey){
 sources,reviews:=[]string{},[]string{}
 for _,r:=range p.Rules{sources=append(sources,r.SourceDigest);reviews=append(reviews,r.ReviewDigest)}
 sort.Strings(sources);sort.Strings(reviews);p.SourceDigest=r04Digest(sources);p.ReviewDigest=r04Digest(reviews)
 p.Signature=ed25519.Sign(reviewer,R05PolicyBytes(*p));fence.DependencyDigest=R05PolicyDigest(*p)
 f.PolicyDigest=fence.DependencyDigest;f.Signature=ed25519.Sign(factKey,R05FactsBytes(*f))
}
func r05Setup(t *testing.T)*r05Fixture{
 t.Helper()
 now:=time.Date(2026,10,10,18,0,0,0,time.UTC)
 pub,priv,_:=ed25519.GenerateKey(rand.Reader);fp,fk,_:=ed25519.GenerateKey(rand.Reader)
 trust:=R05Trust{PolicyIssuer:"reviewer-a",FactsIssuer:"facts-a",Tenant:"tenant-a",Domain:"delivery",Audience:"doobr",Environment:"test",PublicationScope:"test/delivery/BC",LegalJurisdiction:"BC",PolicyKey:pub,FactsKey:fp}
 runtimeRules:=[]Requirement{{ID:"runtime-verified",Fact:"verified",Mandatory:true}};runtimeRaw,_:=json.Marshal(runtimeRules)
 fence:=PublicationFence{Scope:trust.PublicationScope,Sequence:7,RevocationEpoch:3,PolicyDigest:Digest(runtimeRaw),DependencyDigest:Digest(nil),ExpiresAt:now.Add(time.Hour)}
 p:=R05Policy{Version:R05EngineVersion,PolicyID:"fixture-policy",Issuer:trust.PolicyIssuer,Tenant:trust.Tenant,Domain:trust.Domain,Audience:trust.Audience,Environment:trust.Environment,PublicationScope:trust.PublicationScope,LegalJurisdiction:trust.LegalJurisdiction,RuntimePolicyDigest:fence.PolicyDigest,RuntimeReviewDigest:Digest([]byte("runtime-review")),RuntimeRules:runtimeRules,Sequence:fence.Sequence,RevocationEpoch:fence.RevocationEpoch,EffectiveFrom:now.Add(-time.Hour),EffectiveUntil:now.Add(time.Hour),ReviewExpiresAt:now.Add(time.Hour),Graph:AuthorityGraph{Version:"graph-v1",AsOf:now.Add(-time.Minute),Nodes:[]AuthorityNode{r05Node("fed","FEDERAL","","CA",now),r05Node("bc","PROVINCE","fed","BC",now),r05Node("van","MUNICIPALITY","bc","VAN",now)}},RequiredScopes:[]string{"regulatory","quantity"}}
 fed:=r05Rule("federal","regulatory","CA","FEDERAL_PRODUCT",now)
 fed.Federal=&FederalProductPolicy{PolicyDigest:Digest([]byte("federal-fixture")),SourceDigest:fed.SourceDigest,ReviewDigest:fed.ReviewDigest,EffectiveFrom:now.Add(-time.Hour),EffectiveUntil:now.Add(time.Hour),NonMedical:true,ClassEquivalencies:map[string]PolicyEquivalency{"sample":{Unit:"mg",Numerator:"2",Denominator:"3"}},PackagingRequired:true,PromotionProhibited:true,PaymentRouteReviewed:true,ReviewedPaymentRoutes:map[string]bool{"approved-rail":true}}
 qty:=r05Rule("limit","quantity","CA","QUANTITY",now);qty.Quantity=&CompiledPolicy{Version:"420compliance-bounded/v1",Limits:[]PolicyLimit{{RuleID:"limit",Fact:"quantity",Unit:"mg",MaximumDecimal:"9007199254740993",Obligation:"record"}}}
 p.Rules=[]R05Rule{fed,r05Rule("delivery","regulatory","BC","BC_DELIVERY",now),r05Rule("business","regulatory","VAN","VANCOUVER_BUSINESS",now),qty,r05Rule("bc-quantity","quantity","BC","MANDATORY_FACTS",now),r05Rule("city-quantity","quantity","VAN","MANDATORY_FACTS",now)}
 carrier:=BCDeliveryEvidence{Class:BCDeliveryPerson,RetailStoreAuthorized:true,OrderFromOriginStore:true,PreparedInsideStore:true,PaidBeforeDispatch:true,RecipientAdultVerified:true,RecipientNameAndSignature:true,DeliveryInBC:true,ToPurchasedAddress:true,StaffCarriesLicenceCopy:true,DriverOver19Verified:true,SellingItRightValid:true,CommonCarrierFederalPackagingVerified:true,CommonCarrierInaccessibleInMotion:true,DeliveryWithinApprovedHours:true,NoMinorsInVehicle:true,SecureTransport:true}
 f:=R05Facts{Issuer:trust.FactsIssuer,Tenant:trust.Tenant,Operation:"order-a",Stage:"HANDOVER",Action:"DELIVER",RequestBinding:Digest([]byte("fixture-request")),Domain:trust.Domain,Audience:trust.Audience,Environment:trust.Environment,At:now,KnowledgeAt:now,VerifiedAt:now.Add(-time.Second),ExpiresAt:now.Add(time.Minute),Location:AuthorityLocation{OperatingZoneID:"delivery-zone",CandidateJurisdictions:[]string{"VAN"},Confidence:BoundaryVerified,BoundaryEvidenceDigest:Digest([]byte("verified boundary"))},Evidence:Evidence{SourceVerified:true,CredentialsVerified:true,GeographyVerified:true,CurrentRevocation:true,PartnerVerified:true,RequiredFacts:map[string]bool{"verified":true}},Quantity:PolicyEvalInput{Facts:map[string]PolicyQuantity{"quantity":{Unit:"mg",Decimal:"9007199254740993"}}},Federal:&FederalProductFacts{Class:"sample",Unit:"mg",Quantity:"9",PackageVerified:true,PaymentRoute:"approved-rail"},Delivery:&BCDeliveryJourney{Carrier:carrier,OrderID:"order-a",OriginStoreID:"store-a",ManifestStoreID:"store-a",PaymentCapturedBeforeDispatch:true,TransportCustodyRecorded:true,RecipientIdentityVerified:true,RecipientAgeVerified:true,RecipientSignatureRecorded:true,DispatchAt:now.Add(-time.Hour),CompletionAt:now.Add(-time.Minute),RecordOrder:true,RecordInvoice:true,RecordRecipient:true,RecordDelivery:true},Vancouver:&VancouverBusinessEvidence{RetailerEntityID:"store-a",CourierEntityID:"courier-a",RetailProvincialLicence:true,RetailMunicipalLicence:true,RetailDevelopmentPermit:true,RetailZoningApproved:true,RetailSiteRestrictionsChecked:true,RetailLicenceCurrent:true,CourierOperatingInVancouver:true,CourierMunicipalBusinessLicenceVerified:true,CourierClassificationIndependentlyApproved:true,CourierBusinessAuthorityCurrent:true,Jurisdiction:"Vancouver, BC"}}
 dir:=t.TempDir();if e:=os.Chmod(dir,0700);e!=nil{t.Fatal(e)}
 x:=&r05Fixture{trust:trust,reviewer:priv,factKey:fk,policy:p,facts:f,fence:fence,archive:R05Archive{Root:dir,Cipher:c071TestCipher(t)},now:now}
 x.seal();return x
}
func(x *r05Fixture)seal(){r05Seal(&x.policy,&x.facts,&x.fence,x.reviewer,x.factKey)}
func(x *r05Fixture)reproduce(t *testing.T)R05DecisionRecord{t.Helper();x.seal();r,e:=ReproduceR05(x.trust,x.policy,x.facts,x.fence,x.now);if e!=nil||r.PolicyAuthorized||!digestValid(r.RecordDigest){t.Fatal("replay",e,r.Outcome)};return r}
func TestR05DeterministicPolicyCompositionReplay(t *testing.T){
 x:=r05Setup(t);ctx:=context.Background();store:=&MemoryPublicationStore{entries:map[string]PublicationFence{x.fence.Scope:x.fence}}
 r,e:=EvaluateCurrentR05(ctx,store,x.archive,x.trust,x.policy,x.facts,x.fence,func()time.Time{return x.now})
 if e!=nil||r.Outcome!="REVIEWED_CANDIDATE_AUTHORIZATION_REQUIRED"||r.PolicyAuthorized||len(r.Rules)!=6||len(r.Composition.CoveredScopes)!=6{t.Fatal("integrated source evaluation",e,r.Outcome,r.Reasons)}
 if r.SourceDigest!=x.policy.SourceDigest||r.ReviewDigest!=x.policy.ReviewDigest||r.FactsDigest!=Digest(R05FactsBytes(x.facts))||r.Fence!=x.fence{t.Fatal("missing exact source/review/facts/fence commitments")}
 again,e:=x.archive.Read(ctx,x.trust,r.RecordDigest);if e!=nil||!reflect.DeepEqual(r,again){t.Fatal("immutable historical replay",e)}
 if e=x.archive.Record(ctx,x.trust,r);e!=nil{t.Fatal("idempotent archive",e)}
 raw,e:=os.ReadFile(filepath.Join(x.archive.Root,r.RecordDigest+".json"));if e!=nil||strings.Contains(string(raw),"order-a")||strings.Contains(string(raw),"approved-rail"){t.Fatal("private facts in plaintext",e)}
 // A new publication can never inherit the old result, even with the same
 // content digest. The original record remains reproducible as history.
 next:=x.fence;next.Sequence++;next.RevocationEpoch++
 if e=AdvancePublication(ctx,store,x.fence,next,x.now);e!=nil{t.Fatal(e)}
 if _,e=EvaluateCurrentR05(ctx,store,x.archive,x.trust,x.policy,x.facts,x.fence,func()time.Time{return x.now});!errors.Is(e,ErrPublicationStale){t.Fatal("stale publication accepted",e)}
 if old,e:=x.archive.Read(ctx,x.trust,r.RecordDigest);e!=nil||old.RecordDigest!=r.RecordDigest{t.Fatal("history changed after publication")}
 // Substituting evidence metadata, rules, or encrypted bytes cannot replay.
 bad:=r;bad.Outcome="ALLOW";if e=x.archive.Record(ctx,x.trust,bad);e==nil{t.Fatal("record forged")}
 raw[len(raw)/2]^=1;if e=os.WriteFile(filepath.Join(x.archive.Root,r.RecordDigest+".json"),raw,0600);e!=nil{t.Fatal(e)}
 if _,e=x.archive.Read(ctx,x.trust,r.RecordDigest);e==nil{t.Fatal("tampered encrypted history accepted")}
}
func TestR05TemporalJurisdictionAndMandatoryEvidence(t *testing.T){
 for _,tc:=range []struct{name string;mutate func(*r05Fixture);want string}{
  {"duplicate legal jurisdiction",func(x *r05Fixture){n:=x.policy.Graph.Nodes[2];n.ID="duplicate-city";x.policy.Graph.Nodes=append(x.policy.Graph.Nodes,n)},"REVIEW_REQUIRED"},
  {"missing provincial parent",func(x *r05Fixture){x.policy.Graph.Nodes[2].ParentID="fed"},"REVIEW_REQUIRED"},
  {"unknown border",func(x *r05Fixture){x.facts.Location.Confidence=BoundaryBorder},"REVIEW_REQUIRED"},
  {"unknown jurisdiction",func(x *r05Fixture){x.facts.Location.CandidateJurisdictions=[]string{"UNKNOWN"}},"REVIEW_REQUIRED"},
  {"overlapping unresolved authority",func(x *r05Fixture){x.facts.Location.CandidateJurisdictions=[]string{"VAN","BC"}},"REVIEW_REQUIRED"},
  {"expired boundary",func(x *r05Fixture){x.policy.Graph.Nodes[2].EffectiveUntil=x.now},"REVIEW_REQUIRED"},
  {"future commencement",func(x *r05Fixture){x.policy.Rules[0].Temporal.Versions[0].EffectiveFrom=x.now.Add(time.Second)},"REVIEW_REQUIRED"},
  {"repeal at evaluation",func(x *r05Fixture){x.policy.Rules[0].Temporal.Versions[0].RepealedAt=x.now},"REVIEW_REQUIRED"},
  {"expiry at evaluation",func(x *r05Fixture){x.policy.Rules[0].Temporal.Versions[0].EffectiveUntil=x.now},"REVIEW_REQUIRED"},
  {"future knowledge not retroactive",func(x *r05Fixture){q:=&x.policy.Rules[0];old:=q.Temporal.Versions[0];q.Temporal.Versions[0].RecordedAt=x.now.Add(time.Minute);old.EvidenceID="historical";old.SourceDigest=Digest([]byte("old source"));old.RecordedAt=x.now.Add(-2*time.Hour);q.Temporal.Versions=append(q.Temporal.Versions,old)},"REVIEW_REQUIRED"},
  {"missing source evidence",func(x *r05Fixture){x.facts.Evidence.SourceVerified=false},"REVIEW_REQUIRED"},
  {"missing mandatory fact",func(x *r05Fixture){delete(x.facts.Evidence.RequiredFacts,"verified")},"REVIEW_REQUIRED"},
  {"failed mandatory fact",func(x *r05Fixture){x.facts.Evidence.RequiredFacts["verified"]=false},"DENY"},
  {"omitted municipal scope",func(x *r05Fixture){x.policy.Rules=append(x.policy.Rules[:2],x.policy.Rules[3:]...)},"REVIEW_REQUIRED"},
  {"conflicting rule restrictive wins",func(x *r05Fixture){r:=r05Rule("conflict","regulatory","VAN","MANDATORY_FACTS",x.now);r.MandatoryFacts=[]string{"denied"};x.facts.Evidence.RequiredFacts["denied"]=false;x.policy.Rules=append(x.policy.Rules,r)},"DENY"},
 }{t.Run(tc.name,func(t *testing.T){x:=r05Setup(t);tc.mutate(x);r:=x.reproduce(t);if r.Outcome!=tc.want{t.Fatal(r.Outcome,tc.want,r.Reasons)}})}
 for _,name:=range []string{"signature","facts","source commitment","scope","issuer","time","same authority"}{t.Run(name,func(t *testing.T){x:=r05Setup(t)
  switch name{
  case "signature":x.policy.Signature[0]^=1
  case "facts":x.facts.Evidence.RequiredFacts["verified"]=false
  case "source commitment":x.policy.SourceDigest=Digest(nil);x.policy.Signature=ed25519.Sign(x.reviewer,R05PolicyBytes(x.policy));x.fence.DependencyDigest=R05PolicyDigest(x.policy);x.facts.PolicyDigest=x.fence.DependencyDigest;x.facts.Signature=ed25519.Sign(x.factKey,R05FactsBytes(x.facts))
  case "scope":x.facts.Tenant="other";x.seal()
  case "issuer":x.facts.Issuer="reviewer-a";x.seal()
  case "time":x.facts.ExpiresAt=x.now;x.seal()
  case "same authority":x.trust.FactsKey=x.trust.PolicyKey
  }
  if r,e:=ReproduceR05(x.trust,x.policy,x.facts,x.fence,x.now);e==nil||r.PolicyAuthorized{t.Fatal("forged evidence accepted",r.Outcome,e)}
 })}
}
func TestR05DeliveryFederalTravelAndQuantity(t *testing.T){
 for _,tc:=range []struct{name string;mutate func(*r05Fixture);want string}{
  {"licensee employee",func(x *r05Fixture){x.facts.Delivery.Carrier.Class=BCLicenseeEmployee},"REVIEWED_CANDIDATE_AUTHORIZATION_REQUIRED"},
  {"delivery person",func(x *r05Fixture){},"REVIEWED_CANDIDATE_AUTHORIZATION_REQUIRED"},
  {"common carrier",func(x *r05Fixture){x.facts.Delivery.Carrier.Class=BCCommonCarrier},"REVIEWED_CANDIDATE_AUTHORIZATION_REQUIRED"},
  {"common carrier accessible cargo",func(x *r05Fixture){x.facts.Delivery.Carrier.Class=BCCommonCarrier;x.facts.Delivery.Carrier.CommonCarrierInaccessibleInMotion=false},"REVIEW_REQUIRED"},
  {"wrong delivery location",func(x *r05Fixture){x.facts.Delivery.Carrier.CurbsideImmediatelyOutsideStore=true},"REVIEW_REQUIRED"},
  {"unverified classification",func(x *r05Fixture){x.facts.Delivery.Carrier.Class="UNKNOWN"},"REVIEW_REQUIRED"},
  {"recipient age",func(x *r05Fixture){x.facts.Delivery.RecipientAgeVerified=false},"REVIEW_REQUIRED"},
  {"custody",func(x *r05Fixture){x.facts.Delivery.TransportCustodyRecorded=false},"REVIEW_REQUIRED"},
  {"refusal",func(x *r05Fixture){x.facts.Delivery.DeliveryRefused=true},"REVIEW_REQUIRED"},
  {"contradictory return",func(x *r05Fixture){x.facts.Delivery.GoodsReturnedToOrigin=true},"REVIEW_REQUIRED"},
  {"wrong order",func(x *r05Fixture){x.facts.Delivery.OrderID="other"},"REVIEW_REQUIRED"},
  {"different municipal retailer",func(x *r05Fixture){x.facts.Vancouver.RetailerEntityID="other"},"REVIEW_REQUIRED"},
  {"unreviewed courier",func(x *r05Fixture){x.facts.Vancouver.CourierClassificationIndependentlyApproved=false},"REVIEW_REQUIRED"},
  {"payment route substitution",func(x *r05Fixture){x.facts.Federal.PaymentRoute="unreviewed-rail"},"REVIEW_REQUIRED"},
  {"quantity beyond 2^53",func(x *r05Fixture){x.facts.Quantity.Facts["quantity"]=PolicyQuantity{Unit:"mg",Decimal:"9007199254740994"}},"DENY"},
  {"unit mismatch",func(x *r05Fixture){x.facts.Quantity.Facts["quantity"]=PolicyQuantity{Unit:"g",Decimal:"1"}},"REVIEW_REQUIRED"},
  {"fractional smallest unit",func(x *r05Fixture){x.facts.Quantity.Facts["quantity"]=PolicyQuantity{Unit:"mg",Decimal:"1.5"}},"REVIEW_REQUIRED"},
 }{t.Run(tc.name,func(t *testing.T){x:=r05Setup(t);tc.mutate(x);r:=x.reproduce(t);if r.Outcome!=tc.want{t.Fatal(r.Outcome,tc.want,r.Reasons)};if tc.name=="delivery person"{for _,v:=range r.Rules{if v.Kind=="FEDERAL_PRODUCT"&&(v.Federal.EquivalentNumerator!="18"||v.Federal.EquivalentDenominator!="3"){t.Fatal("inexact conversion")}}}})}
 for _,name:=range []string{"positive","border","indigenous","unknown venue","quantity","driver","storage"}{t.Run("travel/"+name,func(t *testing.T){
  x:=r05Setup(t);x.trust.Domain="travel";x.policy.Domain="travel";x.facts.Domain="travel";x.policy.RequiredScopes=[]string{"travel"}
  v:=r05Rule("travel","travel","VAN","TRAVEL",x.now)
  v.Travel=&TravelPolicyPack{PolicyDigest:Digest([]byte("travel-policy")),SourceDigest:v.SourceDigest,ReviewDigest:v.ReviewDigest,Jurisdiction:"VAN",Domain:"travel",EffectiveFrom:x.now.Add(-time.Hour),EffectiveUntil:x.now.Add(time.Hour),ApprovedLocations:map[string]bool{"VAN":true},ApprovedVenues:map[string]bool{"venue-a":true},ReviewedActivities:map[string]bool{"TRANSPORT":true,"CONSUMPTION":true},MaximumQuantities:map[string]string{"mg":"30"}}
  x.policy.Rules=[]R05Rule{r05Rule("ca","travel","CA","MANDATORY_FACTS",x.now),r05Rule("bc","travel","BC","MANDATORY_FACTS",x.now),v}
  x.facts.Travel=&TravelContext{Domain:"travel",Jurisdiction:"VAN",VenueID:"venue-a",Activity:"TRANSPORT",LocationValidated:true,VenueValidated:true,AdultVerified:true,VehicleStorageSecure:true,QuantityDecimal:"30",QuantityUnit:"mg"}
  switch name{case "border":x.facts.Travel.CrossingBorder=true;case "indigenous":x.facts.Travel.IndigenousJurisdictionUnreviewed=true;case "unknown venue":x.facts.Travel.VenueID="other";case "quantity":x.facts.Travel.QuantityDecimal="31";case "driver":x.facts.Travel.Activity="CONSUMPTION";x.facts.Travel.DriverOperating=true;case "storage":x.facts.Travel.VehicleStorageSecure=false}
  r:=x.reproduce(t);if name=="positive" {if r.Outcome!="REVIEWED_CANDIDATE_AUTHORIZATION_REQUIRED"{t.Fatal(r.Outcome,r.Reasons)}}else if r.Outcome!="REVIEW_REQUIRED"{t.Fatal("unsafe travel candidate",r.Outcome)}
 })}
}
type r05ReadHook struct{store R05PublicationReader; calls int; onRead func(int)}
func(s *r05ReadHook)Load(ctx context.Context,scope string)(PublicationFence,error){s.calls++;if s.onRead!=nil{s.onRead(s.calls)};return s.store.Load(ctx,scope)}
func TestR05PublicationRaceAndCorrectionHistory(t *testing.T){
 ctx:=context.Background()
 for _,after:=range []int{2,3}{t.Run(string(rune('0'+after)),func(t *testing.T){
  x:=r05Setup(t);store:=&MemoryPublicationStore{entries:map[string]PublicationFence{x.fence.Scope:x.fence}};next:=x.fence;next.Sequence++
  hook:=&r05ReadHook{store:store,onRead:func(i int){if i==after{if e:=AdvancePublication(ctx,store,x.fence,next,x.now);e!=nil{t.Fatal(e)}}}}
  if r,e:=EvaluateCurrentR05(ctx,hook,x.archive,x.trust,x.policy,x.facts,x.fence,func()time.Time{return x.now});!errors.Is(e,ErrPublicationStale)||r.RecordDigest!=""{t.Fatal("concurrent publication escaped gate",e)}
  entries,e:=os.ReadDir(x.archive.Root);if e!=nil||len(entries)!=after-2{t.Fatal("unexpected retained history",e,len(entries))}
 })}
 x:=r05Setup(t);old:=x.fence;next:=old;next.Sequence++;next.PolicyDigest=Digest([]byte("corrected policy"))
 candidate:=CorrectionCandidate{Target:next,SourceDigest:Digest([]byte("new source")),ReviewDigest:Digest([]byte("new review")),LegalApprovalExpiresAt:x.now.Add(time.Minute),ApprovedNow:true,CurrentLawVerified:true,ScopeVerified:true,ReviewerID:"reviewer",PublisherID:"publisher",AuthorID:"author",Reason:"current independently reviewed correction"}
 original:=[]byte("original error evidence");plan,e:=PlanCorrection(old,candidate,original,x.now);if e!=nil{t.Fatal(e)}
 store:=&MemoryPublicationStore{entries:map[string]PublicationFence{old.Scope:old}}
 if _,e=ApplyRecordedR05Correction(ctx,store,c0410IndependentApproval{},x.archive,plan,[]byte("changed evidence"),x.now);e==nil{t.Fatal("forged correction evidence")}
 if _,e=ApplyRecordedR05Correction(ctx,store,c0410IndependentApproval{},x.archive,plan,original,x.now.Add(time.Minute));e==nil{t.Fatal("expired correction accepted")}
 record,e:=ApplyRecordedR05Correction(ctx,store,c0410IndependentApproval{},x.archive,plan,original,x.now);if e!=nil{t.Fatal(e)}
 read,e:=x.archive.ReadCorrection(ctx,record.Digest);if e!=nil||!reflect.DeepEqual(read,record){t.Fatal("correction history",e)}
 if _,e=ApplyRecordedR05Correction(ctx,store,c0410IndependentApproval{},x.archive,plan,original,x.now);e==nil{t.Fatal("correction replay")}
 current,e:=store.Load(ctx,next.Scope);if e!=nil||current!=next{t.Fatal("correction lost",e)}
}
func TestR05EvaluatorOrderAndDuplicateRules(t *testing.T){
 now:=time.Date(2026,10,10,18,0,0,0,time.UTC);pub,key,_:=ed25519.GenerateKey(rand.Reader)
 e:=Evidence{SourceVerified:true,CredentialsVerified:true,GeographyVerified:true,CurrentRevocation:true,PartnerVerified:true,RequiredFacts:map[string]bool{"denied":false}}
 raw,_:=json.Marshal(e)
 req:=EvaluationRequest{TenantID:"tenant",Audience:"doobr",OperationRef:"order",Stage:"stage",Action:"action",Domain:"delivery",Jurisdiction:"BC",FactsDigest:Digest(raw)}
 svc:=EvaluationService{Trust:Trust{Keys:map[string]Key{"key":{Public:pub,Environment:"test"}},MinimumSequence:1,MinimumEpoch:1,Environment:"test",Audience:"doobr",Domain:"delivery",Jurisdiction:"BC"},Approvals:stubApproval{true},Credentials:stubEvidence{true,e}}
 a:=Requirement{ID:"a",Fact:"missing",Mandatory:true};b:=Requirement{ID:"b",Fact:"denied",Mandatory:true}
 for _,tc:=range []struct{rules []Requirement;want string}{{[]Requirement{a,b},"DENY"},{[]Requirement{b,a},"DENY"},{[]Requirement{a,a},"UNKNOWN"},{[]Requirement{a},"REVIEW_REQUIRED"}}{
  rb,_:=json.Marshal(tc.rules);m:=Manifest{Schema:"420compliance-policy/v1",PolicyDigest:Digest(rb),ReviewDigest:Digest([]byte("review")),Domain:"delivery",Jurisdiction:"BC",Audience:"doobr",Environment:"test",KeyID:"key",Sequence:1,RevocationEpoch:1,EffectiveFrom:now.Add(-time.Hour),EffectiveUntil:now.Add(time.Hour),ReviewExpiresAt:now.Add(time.Hour)}
  signed,e:=Publish(m,Approval{Digest:m.PolicyDigest,AuthorID:"a",ReviewerID:"b",PublisherID:"c",IndependentlyVerified:true},key);if e!=nil{t.Fatal(e)}
  d:=svc.Evaluate(ReviewedPolicy{Manifest:signed,ReviewID:"review",ApprovalToken:"fixture",Rules:tc.rules},req,now);if d.Outcome!=tc.want{t.Fatal(d,tc.want)}
 }
}

type r05ExpiryPreparation struct{expiry time.Time}
func(p r05ExpiryPreparation)PrepareDOOBr(context.Context,RM06Request,RM06Resolved)(time.Time,error){return p.expiry,nil}
func TestR05RuntimeRuleBindingAndExpiry(t *testing.T){
 x:=r05Setup(t)
 x.policy.RuntimeRules=[]Requirement{{ID:"a",Fact:"missing",Mandatory:true},{ID:"b",Fact:"denied",Mandatory:true}}
 x.facts.Evidence.RequiredFacts["denied"]=false
 raw,_:=json.Marshal(x.policy.RuntimeRules);x.fence.PolicyDigest=Digest(raw);x.policy.RuntimePolicyDigest=x.fence.PolicyDigest
 rec:=x.reproduce(t)
 if rec.Outcome!="DENY"||rec.RuntimeRuleOutcome!="DENY"||len(rec.Policy.RuntimeRules)!=2||rec.Policy.RuntimeReviewDigest!=x.policy.RuntimeReviewDigest{t.Fatal("runtime rule bytes/review not reproducible",rec.Outcome)}
 bad:=x.policy;bad.RuntimeRules=append([]Requirement(nil),bad.RuntimeRules...);bad.RuntimeRules[0].Fact="other";bad.Signature=ed25519.Sign(x.reviewer,R05PolicyBytes(bad));f:=x.facts;fence:=x.fence;fence.DependencyDigest=R05PolicyDigest(bad);f.PolicyDigest=fence.DependencyDigest;f.Signature=ed25519.Sign(x.factKey,R05FactsBytes(f))
 if _,e:=ReproduceR05(x.trust,bad,f,fence,x.now);e==nil{t.Fatal("runtime rule digest substitution accepted")}
 x=r05Setup(t);store:=&MemoryPublicationStore{entries:map[string]PublicationFence{x.fence.Scope:x.fence}};calls:=0
 clock:=func()time.Time{calls++;if calls==1{return x.now};return x.now.Add(10*time.Second)}
 if _,e:=EvaluateCurrentR05(context.Background(),store,x.archive,x.trust,x.policy,x.facts,x.fence,clock);!errors.Is(e,ErrPublicationStale){t.Fatal("expired fact freshness accepted",e)}
 a,_,_,_,request:=rm06Fixture(t);now:=a.Clock();a.Preparation=r05ExpiryPreparation{now.Add(2*time.Second)}
 envelope,e:=a.issue(context.Background(),request);if e!=nil{t.Fatal("bounded receipt",e)}
 body,_:=base64.RawURLEncoding.DecodeString(envelope.Payload);var receipt RM06Receipt
 if json.Unmarshal(body,&receipt)!=nil||receipt.ExpiresAt!=now.Add(2*time.Second).Unix(){t.Fatal("receipt extended past signed assessment",receipt.ExpiresAt)}
 request.Challenge=c073Nonce();calls=0;a.Clock=func()time.Time{calls++;if calls>=5{return now.Add(2*time.Second)};return now}
 if _,e=a.issue(context.Background(),request);e==nil{t.Fatal("receipt issued after final independent check expired")}
}
