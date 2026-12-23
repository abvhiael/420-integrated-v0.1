package complianceauth
import (
 "bytes"
 "context"
 "crypto/ed25519"
 "crypto/rand"
 "encoding/base64"
 "encoding/json"
 "net/http/httptest"
 "os"
 "testing"
 "time"
)
type rm08Auth struct{}
func(rm08Auth)AuthorizeEvaluation(ctx context.Context,token,tenant string)(context.Context,error){
 if token!="valid"||tenant!="00000000-0000-4000-8000-000000000001"{return nil,ErrUnauthorized};return ctx,nil
}
func(a rm08Auth)AuthorizeService(ctx context.Context,token string,s R06ServiceScope)(context.Context,R06ServiceIdentity,error){ctx,e:=a.AuthorizeEvaluation(ctx,token,s.Tenant);return ctx,R06ServiceIdentity{ServiceID:"regional-fixture",Scope:s,ExpiresAt:time.Now().UTC().Add(time.Minute)},e}
type rm08Map struct{mode string;calls int}
func(m *rm08Map)VerifyRegionalDiscovery(_ context.Context,r RM08RegionRequest,p string,at time.Time)(RM08RegionEvidence,error){
 m.calls++
 x:=RM08RegionEvidence{RequestBinding:rm08Binding(r),PolicyDigest:p,Precision:"APPROXIMATE_AREA",PublicDiscovery:true,AnonymityFloor:5,ExpiresAt:at.Add(time.Hour)}
 switch m.mode{case "outage":return x,ErrUnavailable;case "binding":x.RequestBinding=Digest([]byte("wrong"));case "small":x.AnonymityFloor=4;case "exact":x.Precision="EXACT_PUBLIC_PLACE";case "revoked":x.Revoked=true;case "changed":if m.calls>1{x.AnonymityFloor=6}}
 return x,nil
}
func TestRM08RegionalApprovalWireAndDenials(t *testing.T){
 at:=time.Now().UTC().Truncate(time.Second)
 pub,priv,e:=ed25519.GenerateKey(rand.Reader);if e!=nil{t.Fatal(e)}
 policy:=TravelPolicyPublication{Region:rm08Region,Domain:"TRANSPORT",PolicyVersion:"v1",PolicyDigest:Digest([]byte("policy")),SourceDigest:Digest([]byte("source")),ReviewDigest:Digest([]byte("review")),LastReviewedAt:at.Add(-time.Hour),EffectiveFrom:at.Add(-time.Hour),EffectiveUntil:at.Add(time.Hour),Coverage:"REVIEWED",PublicSummary:"REVIEW_RULES",PublicDeepLink:"https://travel.420integrated.org/travel/policy/bc-transport"}
 regions:=&rm08Map{}
 fence:=PublicationFence{Scope:"test-bc",Sequence:7,RevocationEpoch:3,PolicyDigest:policy.PolicyDigest,DependencyDigest:Digest([]byte("dependencies")),ExpiresAt:at.Add(time.Hour)}
 store:=&MemoryPublicationStore{entries:map[string]PublicationFence{fence.Scope:fence}}
 a:=RM08API{Publications:store,Challenges:&r06FixtureChallenges{},Environment:"test",Domain:"delivery",Jurisdiction:"BC",PublicationScope:fence.Scope,Guidance:TravelGuidanceAdapter{Source:c056Source{publication:policy},AllowedPublicHost:"travel.420integrated.org"},Regions:regions,
  Signer:rm06Signer{priv},Issuer:"420Compliance",KeyID:"regional-key",ReceiptKey:pub,Clock:func()time.Time{return at}}
 request:=RM08RegionRequest{TenantID:"00000000-0000-4000-8000-000000000001",PrivateRegionID:"00000000-0000-4000-8000-000000000002",
  RegionID:rm08Region,LocationPlaceID:"public-vancouver-area",Operation:"public-regional-presence-v2",Challenge:Digest([]byte("challenge"))}
 api:=C051API{Auth:rm08Auth{},RecoveryGate:rm06RecoveryGate{},RecoveryScope:"test-bc",RecoveryGeneration:1,DOOBrRegional:&a}
 body,_:=json.Marshal(request)
 call:=func(b []byte,token string)*httptest.ResponseRecorder{
  r:=httptest.NewRequest("POST","/api/v1/doobr/regional-approval",bytes.NewReader(b));r.Header.Set("Content-Type","application/json");r.Header.Set("Authorization","Bearer "+token)
  w:=httptest.NewRecorder();api.ServeHTTP(w,r);return w
 }
 w:=call(body,"valid");if w.Code!=200{t.Fatalf("%d %s",w.Code,w.Body.String())}
 var envelope RM06Envelope;if json.Unmarshal(w.Body.Bytes(),&envelope)!=nil{t.Fatal("envelope")}
 raw,_:=base64.RawURLEncoding.DecodeString(envelope.Payload);sig,_:=base64.RawURLEncoding.DecodeString(envelope.Signature)
 var p rm08Approval;if !ed25519.Verify(pub,raw,sig)||json.Unmarshal(raw,&p)!=nil||p.Request!=request||p.Outcome!="ALLOW"||p.ExpiresAt-p.IssuedAt>15||p.AnonymityFloor!=5||p.Schema!="420compliance-doobr-regional-approval/v2"||p.Audience!="doobr-regional"||p.Sequence!=fence.Sequence||p.RevocationEpoch!=fence.RevocationEpoch||p.DependencyDigest!=fence.DependencyDigest||p.ReviewDigest!=policy.ReviewDigest||p.RequestDigest!=rm08Binding(request){t.Fatal("invalid approval")}
 if path:=os.Getenv("RM08_GO_VECTOR");path!=""{v,_:=json.Marshal(map[string]any{"request":request,"envelope":envelope,"public_key":base64.RawURLEncoding.EncodeToString(pub),"issued_at":p.IssuedAt});if e=os.WriteFile(path,v,0600);e!=nil{t.Fatal(e)}}
 if call(body,"valid").Code!=403{t.Fatal("regional challenge replay accepted")}
 if call(body,"wrong").Code!=403{t.Fatal("auth")}
 duplicate:=append(append([]byte{},body[:len(body)-1]...),[]byte(",\"region_id\":\"ca-bc-vancouver\"}")...)
 if call(duplicate,"valid").Code!=400{t.Fatal("duplicate accepted")}
 for _,mode:=range []string{"outage","binding","small","exact","revoked","changed"}{
  t.Run(mode,func(t *testing.T){regions.mode=mode;regions.calls=0;request.Challenge=c073Nonce();fresh,_:=json.Marshal(request);if call(fresh,"valid").Code!=403{t.Fatal("unsafe region accepted")}})
 }
 regions.mode="ok";request.Challenge=c073Nonce();body,_=json.Marshal(request);api.RecoveryGate=rm06RecoveryGate{true};if call(body,"valid").Code!=503{t.Fatal("recovery gate bypass")}
 api.RecoveryGate=rm06RecoveryGate{};policy.EffectiveUntil=at;a.Guidance.Source=c056Source{publication:policy}
 if call(body,"valid").Code!=403{t.Fatal("expired policy accepted")}
}
