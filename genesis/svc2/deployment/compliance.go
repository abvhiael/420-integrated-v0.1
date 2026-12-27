package deployment

import (
 "context"
 "crypto/rand"
 "encoding/hex"
 "encoding/json"
 "errors"
 "net/http"
 "time"
 "github.com/420integrated/420-integrated/services/complianceauth"
 "github.com/420integrated/420-integrated/location/model"
 "github.com/420integrated/420-integrated/location/uikit"
)

type DiscoveryPolicy interface{
 ReadDiscovery(context.Context,complianceauth.R10DiscoveryRequest)(complianceauth.R10DiscoveryResult,error)
}
type filteredPlaces []model.Place
func(p filteredPlaces)ListAll()[]model.Place{return p}

// Public Location, Travel and Maps use the same independently scoped read.
// A missing policy provider suppresses policy-sensitive categories; configured
// consumers must fail closed on every read, never fall back to a stale result.
func policySensitive(p model.Place)bool{
 switch p.Category{case model.CategoryDispensary,model.CategoryRental,model.CategoryHotel,model.CategoryServiceProvider:return true};return false
}
func filterPlaces(ctx context.Context,places []model.Place,tenant string,policy DiscoveryPolicy)(filteredPlaces,error){
 out:=filteredPlaces{};pending:=[]model.Place{}
 count:=0
 for _,p:=range places{
  if p.Visibility!=model.VisibilityPublic{continue}
  count++;if count>uikit.MaxPublicDirectoryItems{return nil,errors.New("public place bound exceeded")}
  if p.Validate()!=nil{return nil,errors.New("invalid public place")}
  if policy==nil{if !policySensitive(p){out=append(out,p)};continue}
  pending=append(pending,p)
 }
 var fence complianceauth.PublicationFence
 var expiry time.Time
 for len(pending)>0{
  n:=min(40,len(pending));batch:=pending[:n];pending=pending[n:]
  var nonce [32]byte;if _,e:=rand.Read(nonce[:]);e!=nil{return nil,e}
  q:=complianceauth.R10DiscoveryRequest{Tenant:tenant,Consumer:"420location",Challenge:hex.EncodeToString(nonce[:])}
  for _,p:=range batch{
   view,e:=uikit.Build([]model.Place{p});if e!=nil||len(view.Items)!=1{return nil,errors.New("unavailable public projection")}
   raw,e:=json.Marshal(view.Items[0]);if e!=nil{return nil,e}
   q.Places=append(q.Places,complianceauth.R10Place{ID:p.ID,Region:p.Region,Country:p.Country,Category:string(p.Category),Precision:string(p.Precision),Version:p.Version,PublicDigest:complianceauth.Digest(raw)})
  }
  result,e:=policy.ReadDiscovery(ctx,q)
  if e!=nil||result.TransactionAuthorized||!time.Now().Before(result.ExpiresAt)||!complianceauth.ValidPublicationFence(result.Fence,time.Now().UTC()){return nil,errors.New("current discovery policy unavailable")}
  if fence.Scope!=""&&(fence.Scope!=result.Fence.Scope||fence.Sequence!=result.Fence.Sequence||fence.RevocationEpoch!=result.Fence.RevocationEpoch||fence.PolicyDigest!=result.Fence.PolicyDigest||fence.DependencyDigest!=result.Fence.DependencyDigest){return nil,errors.New("discovery publication changed")}
  fence=result.Fence;if expiry.IsZero()||result.ExpiresAt.Before(expiry){expiry=result.ExpiresAt}
  allowed:=map[string]bool{};for _,p:=range batch{allowed[p.ID]=true}
  visible:=map[string]bool{};for _,id:=range result.VisibleIDs{if !allowed[id]||visible[id]{return nil,errors.New("invalid discovery response")};visible[id]=true}
  for _,p:=range batch{if visible[p.ID]{out=append(out,p)}}
 }
 if !expiry.IsZero()&&!time.Now().Before(expiry)||ctx.Err()!=nil{return nil,errors.New("discovery policy expired")}
 return out,nil
}
func CompliancePolicyFromEnv(get func(string)string)(DiscoveryPolicy,string,error){
 origin,tenant,file:=get("SVC2_COMPLIANCE_ORIGIN"),get("SVC2_COMPLIANCE_TENANT"),get("SVC2_COMPLIANCE_CREDENTIAL_FILE")
 if origin==""&&tenant==""&&file==""{return nil,"",nil}
 if origin==""||tenant==""||file==""{return nil,"",errors.New("incomplete Compliance discovery configuration")}
 return complianceauth.C051Client{BaseURL:origin,ApprovedOrigin:origin,Audience:"420location",HTTP:&http.Client{Timeout:5*time.Second},Credentials:complianceauth.R10FileCredential{Path:file,Origin:origin,Audience:"420location",Tenant:tenant}},tenant,nil
}
