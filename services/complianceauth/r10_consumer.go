package complianceauth

import (
 "context"
 "encoding/json"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "strings"
 "time"
 locationmodel "github.com/420integrated/420-integrated/location/model"
)

// Discovery is read-only visibility, never legal, booking, purchase or delivery
// authorization. Only public identifiers and coarse geography cross this boundary.
// PublicDigest binds the original public Location projection, including version.
type R10Place struct {
 ID,Region,Country,Category,Precision,PublicDigest string
 Version uint32
}
type R10DiscoveryRequest struct {
 Tenant,Consumer,Challenge string
 Places []R10Place
}
type R10PlaceAssessment struct {
 Place R10Place
 Jurisdiction,MappingDigest,Disposition string
 Reviewed,Revoked bool
 ExpiresAt time.Time
}
type R10DiscoveryEvidence struct {
 Binding,Tenant,Consumer string
 Fence PublicationFence
 Assessments []R10PlaceAssessment
 ObservedAt time.Time
}
type R10DiscoveryResult struct {
 Binding string
 Fence PublicationFence
 VisibleIDs []string
 ExpiresAt time.Time
 TransactionAuthorized bool
}
type R10DiscoverySource interface{
 CurrentDiscovery(context.Context,R10DiscoveryRequest,PublicationFence)(R10DiscoveryEvidence,error)
}
type R10DiscoveryAPI struct{
 Source R10DiscoverySource
 Publications R05PublicationReader
 Scope C064AuthorScope
 PublicationScope string
 Clock func()time.Time
}
func r10Consumer(s string)bool{
 switch s{case "420location","420travel","420search","420bnb":return true};return false
}
func r10PublicText(s string)bool{
 return len(s)>0&&len(s)<=128&&s==strings.TrimSpace(s)&&!strings.ContainsAny(s,"\x00\r\n\t")
}
func r10RequestValid(r R10DiscoveryRequest)bool{
 if !c051Scope(r.Tenant)||!r10Consumer(r.Consumer)||!digestValid(r.Challenge)||r.Challenge==strings.Repeat("0",64)||len(r.Places)==0||len(r.Places)>40{return false}
 seen:=map[string]bool{}
 for _,p:=range r.Places{
  if !rm08ID.MatchString(p.ID)||seen[p.ID]||!r10PublicText(p.Region)||!r10PublicText(p.Country)||!locationmodel.ValidCategory(locationmodel.Category(p.Category))||p.Version==0||!digestValid(p.PublicDigest)||(p.Precision!="EXACT_PUBLIC_PLACE"&&p.Precision!="APPROXIMATE_AREA"){return false}
  seen[p.ID]=true
 };return true
}
func r10Assess(r R10DiscoveryRequest,f PublicationFence,scope C064AuthorScope,v R10DiscoveryEvidence,now time.Time)(R10DiscoveryResult,error){
 var zero R10DiscoveryResult
 if !r10RequestValid(r)||r.Tenant!=scope.Tenant||!ValidPublicationFence(f,now)||v.Binding!=r08Digest(r)||v.Tenant!=r.Tenant||v.Consumer!=r.Consumer||!r03SameFence(v.Fence,f)||len(v.Assessments)!=len(r.Places)||v.ObservedAt.IsZero()||v.ObservedAt.After(now)||now.Sub(v.ObservedAt)>10*time.Second{return zero,ErrUnauthorized}
 out:=R10DiscoveryResult{Binding:v.Binding,Fence:f,VisibleIDs:[]string{},ExpiresAt:now.Add(5*time.Second)}
 if f.ExpiresAt.Before(out.ExpiresAt){out.ExpiresAt=f.ExpiresAt}
 for i,p:=range v.Assessments{
  if p.Place!=r.Places[i]||p.Jurisdiction!=scope.Jurisdiction||!digestValid(p.MappingDigest)||!now.Before(p.ExpiresAt)||p.ExpiresAt.After(v.ObservedAt.Add(time.Minute)){return zero,ErrUnauthorized}
  if p.ExpiresAt.Before(out.ExpiresAt){out.ExpiresAt=p.ExpiresAt}
  switch p.Disposition{
  case "REVIEWED_PUBLIC_INFORMATION","NO_APPLICABLE_RESTRICTION":
   if p.Reviewed&&!p.Revoked{out.VisibleIDs=append(out.VisibleIDs,p.Place.ID)}
  case "PROHIBITED","WITHDRAWN","UNKNOWN": // always suppressed
  default:return zero,ErrUnauthorized
  }
 }
 return out,nil
}
func(b *r03Broker) CurrentDiscovery(ctx context.Context,r R10DiscoveryRequest,f PublicationFence)(R10DiscoveryEvidence,error){
 if b==nil||ctx==nil||ctx.Err()!=nil||r.Tenant!=b.scope.Tenant{return R10DiscoveryEvidence{},ErrUnauthorized}
 token,_:=ctx.Value(r03TokenKey{}).(string);if token==""{return R10DiscoveryEvidence{},ErrUnauthorized}
 v,e:=r03Call[R10DiscoveryEvidence](ctx,b,"consumer-discovery-policy",struct{Token string;Request R10DiscoveryRequest;Fence PublicationFence}{token,r,f})
 if e!=nil||b.r08Authorize(ctx,"regional-discovery",struct{CredentialDigest string;Request R10DiscoveryRequest;Fence PublicationFence}{Digest([]byte(token)),r,f},v)!=nil{return R10DiscoveryEvidence{},ErrUnavailable}
 return v,nil
}
func(a R10DiscoveryAPI) read(ctx context.Context,r R10DiscoveryRequest)(R10DiscoveryResult,error){
 var zero R10DiscoveryResult
 if ctx==nil||ctx.Err()!=nil||a.Source==nil||a.Publications==nil||!r10RequestValid(r)||r.Tenant!=a.Scope.Tenant{return zero,ErrUnauthorized}
 clock:=a.Clock;if clock==nil{clock=time.Now}
 f,e:=a.Publications.Load(ctx,a.PublicationScope)
 if e!=nil||f.Scope!=a.PublicationScope||!ValidPublicationFence(f,clock()){return zero,ErrUnavailable}
 v,e:=a.Source.CurrentDiscovery(ctx,r,f);if e!=nil{return zero,ErrUnavailable}
 out,e:=r10Assess(r,f,a.Scope,v,clock());if e!=nil{return zero,e}
 if !r06Recheck(ctx)||!r06Serving(ctx){return zero,ErrUnauthorized}
 after,e:=a.Publications.Load(ctx,a.PublicationScope)
 if e!=nil||!r03SameFence(after,f)||!ValidPublicationFence(after,clock())||!clock().Before(out.ExpiresAt)||ctx.Err()!=nil{return zero,ErrUnavailable}
 return out,nil
}
func(a R10DiscoveryAPI) serve(w http.ResponseWriter,r *http.Request,auth C051Authenticator,gate C076ServingGate,scope string,generation uint64){
 if r.Method!="POST"{w.Header().Set("Allow","POST");c051Fail(w,405);return}
 if auth==nil||gate==nil||scope!=a.PublicationScope||generation==0{c051Fail(w,503);return}
 if r.URL.RawQuery!=""||r.Header.Get("Content-Type")!="application/json"{c051Fail(w,400);return}
 token,ok:=r06Bearer(r);if !ok{c051Fail(w,401);return}
 raw,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,maxC051Body));var q R10DiscoveryRequest
 if e!=nil||r06JSON(raw,&q,true)!=nil||!r10RequestValid(q){c051Fail(w,400);return}
 ctx,e:=r06Authorize(r.Context(),auth,token,R06ServiceScope{q.Tenant,q.Consumer,"consumer-discovery",r08Digest(q)})
 if e!=nil||q.Tenant!=a.Scope.Tenant{c051Fail(w,403);return}
 if !r06Gate(ctx,gate,scope,generation){c051Fail(w,503);return}
 result,e:=a.read(r06WithServing(ctx,gate,scope,generation),q);if e!=nil{c051Fail(w,503);return}
 c051JSON(w,200,result)
}

// R10FileCredential rereads the restricted issuer-provisioned file for every
// request. It cannot grant a scope: the independent issuer must attest it.
type R10FileCredential struct{Path,Origin,Audience,Tenant string}
func(c R10FileCredential) Credential(ctx context.Context,q R06CredentialRequest)(string,error){
 if ctx==nil||ctx.Err()!=nil||q.Origin!=c.Origin||q.Audience!=c.Audience||q.Tenant!=c.Tenant||q.Stage!="DISCOVERY"||q.Action!="READ_PUBLIC_POLICY"||!filepath.IsAbs(c.Path)||!r03Regular(c.Path,true){return "",ErrUnauthorized}
 f,e:=os.Open(c.Path);if e!=nil{return "",ErrUnavailable};defer f.Close()
 stat,e:=f.Stat();if e!=nil||!stat.Mode().IsRegular()||stat.Mode().Perm()&0077!=0{return "",ErrUnauthorized}
 raw,e:=io.ReadAll(io.LimitReader(f,4098));if e!=nil{return "",ErrUnavailable}
 token:=strings.TrimSuffix(string(raw),"\n");if !c073Token([]byte(token)){return "",ErrUnauthorized};return token,nil
}
func(c C051Client) ReadDiscovery(ctx context.Context,r R10DiscoveryRequest)(R10DiscoveryResult,error){
 var zero R10DiscoveryResult
 if !r10RequestValid(r)||c.Audience!=r.Consumer{return zero,ErrUnauthorized}
 raw,e:=json.Marshal(r);if e!=nil{return zero,e}
 var v R10DiscoveryResult
 if c.exchange(ctx,"POST","/api/v1/consumer-discovery",raw,&R06CredentialRequest{Tenant:r.Tenant,Operation:r08Digest(r),Stage:"DISCOVERY",Action:"READ_PUBLIC_POLICY"},&v)!=nil{return zero,ErrUnavailable}
 now:=time.Now().UTC()
 if v.Binding!=r08Digest(r)||v.TransactionAuthorized||!ValidPublicationFence(v.Fence,now)||!now.Before(v.ExpiresAt)||v.ExpiresAt.After(now.Add(5*time.Second))||v.ExpiresAt.After(v.Fence.ExpiresAt)||v.VisibleIDs==nil{return zero,ErrUnauthorized}
 allowed:=map[string]bool{};for _,p:=range r.Places{allowed[p.ID]=true};for _,id:=range v.VisibleIDs{if !allowed[id]{return zero,ErrUnauthorized};delete(allowed,id)}
 return v,nil
}
