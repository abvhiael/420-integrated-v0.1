package complianceauth

import (
 "bytes"
 "context"
 "crypto/ed25519"
 "encoding/base64"
 "encoding/json"
 "io"
 "net/http"
 "regexp"
 "strings"
 "time"
)

const rm08Region="ca-bc-vancouver"
var rm08UUID=regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$")
var rm08ID=regexp.MustCompile("^[A-Za-z0-9_-]{1,128}$")
type RM08RegionRequest struct{
 TenantID string `json:"tenant_id"`
 PrivateRegionID string `json:"private_region_id"`
 RegionID string `json:"region_id"`
 LocationPlaceID string `json:"location_place_id"`
 Operation string `json:"operation"`
 Challenge string `json:"challenge"`
}
type RM08RegionEvidence struct{
 RequestBinding,PolicyDigest,Precision string
 PublicDiscovery,Revoked bool
 AnonymityFloor int
 ExpiresAt time.Time
}
// Independent approved mapping/evidence source. The implementation must bind
// tenant, private region, canonical Location ID and current policy digest.
// Client-provided mapping or a public guidance page is never approval.
type RM08RegionalAuthority interface{
 VerifyRegionalDiscovery(context.Context,RM08RegionRequest,string,time.Time)(RM08RegionEvidence,error)
}
type RM08API struct{
 Guidance TravelGuidanceAdapter
 Regions RM08RegionalAuthority
 Signer Signer
 Issuer,KeyID string
 ReceiptKey ed25519.PublicKey
 Clock func()time.Time
}
type rm08Approval struct{
 Schema string `json:"schema"`
 Issuer string `json:"issuer"`
 KeyID string `json:"key_id"`
 Request RM08RegionRequest `json:"request"`
 Outcome string `json:"outcome"`
 Revoked bool `json:"revoked"`
 PublicDiscovery bool `json:"public_discovery"`
 LocationPrecision string `json:"location_precision"`
 PolicyDigest string `json:"policy_digest"`
 AnonymityFloor int `json:"anonymity_floor"`
 IssuedAt int64 `json:"issued_at"`
 ExpiresAt int64 `json:"expires_at"`
}
func rm08Valid(r RM08RegionRequest)bool{
 return rm08UUID.MatchString(r.TenantID)&&rm08UUID.MatchString(r.PrivateRegionID)&&r.RegionID==rm08Region&&
  rm08ID.MatchString(r.LocationPlaceID)&&r.Operation=="public-regional-presence-v2"&&digestValid(r.Challenge)
}
func rm08Binding(r RM08RegionRequest)string{b,_:=json.Marshal(r);return Digest(b)}
func(a RM08API) issue(ctx context.Context,r RM08RegionRequest)(RM06Envelope,error){
 var zero RM06Envelope
 if ctx==nil||ctx.Err()!=nil||!rm08Valid(r)||a.Regions==nil||a.Signer==nil||a.Guidance.Source==nil||
  len(a.ReceiptKey)!=ed25519.PublicKeySize||!c051Scope(a.Issuer)||!rm08ID.MatchString(a.KeyID){return zero,ErrUnauthorized}
 clock:=a.Clock;if clock==nil{clock=time.Now}
 start:=clock()
 check:=func(at time.Time)(TravelPolicyPublication,RM08RegionEvidence,error){
  advice,e:=a.Guidance.Read(ctx,r.RegionID,"TRANSPORT",at)
  if e!=nil||advice.CoverageStatus!="REVIEWED"||advice.LegalAuthorization{return TravelPolicyPublication{},RM08RegionEvidence{},ErrUnavailable}
  p,e:=a.Guidance.Source.CurrentTravelPolicy(ctx,r.RegionID,"TRANSPORT")
  if e!=nil||p.Region!=r.RegionID||p.Domain!="TRANSPORT"||p.Coverage!="REVIEWED"||p.PolicyDigest!=advice.PolicyDigest||
   p.PolicyVersion!=advice.PolicyVersion||!digestValid(p.SourceDigest)||!digestValid(p.ReviewDigest)||p.LastReviewedAt.IsZero()||
   p.LastReviewedAt.After(at)||p.EffectiveFrom.IsZero()||p.EffectiveFrom.After(at)||!at.Before(p.EffectiveUntil){return p,RM08RegionEvidence{},ErrUnavailable}
  evidence,e:=a.Regions.VerifyRegionalDiscovery(ctx,r,p.PolicyDigest,at)
  if e!=nil||evidence.RequestBinding!=rm08Binding(r)||evidence.PolicyDigest!=p.PolicyDigest||!evidence.PublicDiscovery||
   evidence.Revoked||evidence.Precision!="APPROXIMATE_AREA"||evidence.AnonymityFloor<5||evidence.AnonymityFloor>1000||
   !at.Before(evidence.ExpiresAt){return p,evidence,ErrUnauthorized}
  return p,evidence,nil
 }
 p,x,e:=check(start);if e!=nil{return zero,e}
 end:=clock();if end.Before(start)||end.Sub(start)>5*time.Second{return zero,ErrUnavailable}
 current,y,e:=check(end);if e!=nil||current!=p||x!=y{return zero,ErrUnavailable}
 expiry:=end.Add(15*time.Second)
 for _,t:=range []time.Time{p.EffectiveUntil,x.ExpiresAt}{if t.Before(expiry){expiry=t}}
 if expiry.Unix()<=end.Unix(){return zero,ErrUnavailable}
 receipt:=rm08Approval{Schema:"420compliance-doobr-regional-approval/v1",Issuer:a.Issuer,KeyID:a.KeyID,Request:r,Outcome:"ALLOW",
  PublicDiscovery:true,LocationPrecision:"APPROXIMATE_AREA",PolicyDigest:p.PolicyDigest,AnonymityFloor:x.AnonymityFloor,IssuedAt:end.Unix(),ExpiresAt:expiry.Unix()}
 payload,e:=json.Marshal(receipt);if e!=nil{return zero,ErrUnavailable}
 pub,e:=a.Signer.PublicKey(ctx,a.KeyID);if e!=nil||!a.ReceiptKey.Equal(pub){return zero,ErrUnauthorized}
 sig,e:=a.Signer.Sign(ctx,a.KeyID,payload)
 final:=clock();if e!=nil||!ed25519.Verify(a.ReceiptKey,payload,sig)||final.Before(end)||!final.Before(expiry)||ctx.Err()!=nil{return zero,ErrUnavailable}
 current,y,e=check(final);if e!=nil||current!=p||x!=y{return zero,ErrUnavailable}
 return RM06Envelope{Payload:base64.RawURLEncoding.EncodeToString(payload),Signature:base64.RawURLEncoding.EncodeToString(sig)},nil
}
func(a RM08API)serve(w http.ResponseWriter,r *http.Request,auth C051Authenticator,gate C076ServingGate,scope string,generation uint64){
 if r.Method!="POST"{w.Header().Set("Allow","POST");c051Fail(w,405);return}
 if auth==nil||gate==nil||!c051Scope(scope)||generation==0{c051Fail(w,503);return}
 if r.URL.RawQuery!=""||r.Header.Get("Content-Type")!="application/json"{c051Fail(w,400);return}
 token:=r.Header.Get("Authorization");if !strings.HasPrefix(token,"Bearer ")||len(token)<=7||len(token)>4096{c051Fail(w,401);return}
 raw,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,maxC051Body));if e!=nil{c051Fail(w,400);return}
 d:=json.NewDecoder(bytes.NewReader(raw))
 start,e:=d.Token();if e!=nil||start!=json.Delim('{'){c051Fail(w,400);return}
 seen:=map[string]bool{}
 for d.More(){k,e:=d.Token();key,ok:=k.(string);if e!=nil||!ok||seen[key]{c051Fail(w,400);return};seen[key]=true;var v json.RawMessage;if d.Decode(&v)!=nil{c051Fail(w,400);return}}
 if end,e:=d.Token();e!=nil||end!=json.Delim('}')||len(seen)!=6{c051Fail(w,400);return}
 var extra any;if d.Decode(&extra)!=io.EOF{c051Fail(w,400);return}
 decoder:=json.NewDecoder(bytes.NewReader(raw));decoder.DisallowUnknownFields()
 var request RM08RegionRequest;if decoder.Decode(&request)!=nil||!rm08Valid(request){c051Fail(w,400);return}
 ctx,e:=auth.AuthorizeEvaluation(r.Context(),token[7:],request.TenantID);if e!=nil||ctx==nil||ctx.Err()!=nil{c051Fail(w,403);return}
 ok,e:=gate.CanServe(ctx,scope,generation);if e!=nil||!ok{c051Fail(w,503);return}
 response,e:=a.issue(ctx,request);if e!=nil{c051Fail(w,403);return}
 ok,e=gate.CanServe(ctx,scope,generation);if e!=nil||!ok{c051Fail(w,503);return}
 c051JSON(w,200,response)
}
