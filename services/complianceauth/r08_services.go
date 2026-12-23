package complianceauth

import (
 "context"
 "crypto/ed25519"
 "encoding/json"
 "time"
 locationmodel "github.com/420integrated/420-integrated/location/model"
)

// R08 adds independent provider signatures to the existing authenticated
// broker exchange. The broker is a relay, not the signer of every assertion.
// The Registry resolution is a service/version manifest commitment, never a
// legal approval, chain transaction, or credential by itself.
type R08ServiceTrust struct {
 Issuer,KeyID,ManifestDigest string
 Version uint64
 PublicKey []byte
}
type R08ServiceConfig map[string]R08ServiceTrust
var r08ServiceIDs=map[string]string{
 "Identity":"420/service/identity/v1","Verify":"420/service/verify/v1",
 "Registry":"420/service/protocol-registry/v1","Location":locationmodel.ServiceID,
 "Wallet":"420/service/wallet/v1","Pay":"420/service/pay/v1",
 "Notifications":"420/service/notifications/v1",
}
func(c R08ServiceConfig)valid(forbidden ...[]byte)bool{
 if len(c)!=len(r08ServiceIDs){return false}
 seen:=map[string]bool{};issuers:=map[string]bool{}
 for _,k:=range forbidden{seen[string(k)]=true}
 for name:=range r08ServiceIDs{
  v,ok:=c[name]
  if !ok||!c051Scope(v.Issuer)||!c051Scope(v.KeyID)||!r03PublicKey(v.PublicKey)||
   !digestValid(v.ManifestDigest)||v.Version==0||v.Version>4294967295||seen[string(v.PublicKey)]||issuers[v.Issuer]{return false}
  seen[string(v.PublicKey)]=true;issuers[v.Issuer]=true
 };return true
}
type r08Request struct{
 Nonce,Environment,Purpose string
 Scope C064AuthorScope
 Input, Evidence json.RawMessage
 Services []string
}
type r08Resolution struct{
 Service,ServiceID,Issuer,KeyID,ManifestDigest,PublicKeyDigest string
 Version uint64
 Active bool
}
type r08RegistryProof struct{
 RequestDigest,Environment,Issuer,KeyID string
 Scope C064AuthorScope
 Resolutions []r08Resolution
 IssuedAt,ExpiresAt time.Time
 Signature []byte
}
type r08ServiceProof struct{
 RequestDigest,Service,ServiceID,Environment,Issuer,KeyID,ManifestDigest string
 Scope C064AuthorScope
 Version uint64
 IssuedAt,ExpiresAt time.Time
 Verified,Revoked bool
 Signature []byte
}
type r08Bundle struct{
 Registry r08RegistryProof
 Proofs []r08ServiceProof
}
func r08Digest(v any)string{raw,e:=json.Marshal(v);if e!=nil{return ""};return Digest(raw)}
func r08RegistryBytes(p r08RegistryProof)[]byte{p.Signature=nil;v,_:=json.Marshal(struct{Domain string;Proof r08RegistryProof}{"420compliance/r08/registry/v1",p});return v}
func r08ServiceBytes(p r08ServiceProof)[]byte{p.Signature=nil;v,_:=json.Marshal(struct{Domain string;Proof r08ServiceProof}{"420compliance/r08/service-evidence/v1",p});return v}
func r08Services(purpose string)[]string{
 switch purpose{
 case "service-identity","human-identity":return []string{"Identity"}
 case "operation-identity":return []string{"Identity","Verify","Location"}
 case "evaluation":return []string{"Identity","Verify","Location"}
 case "payment-reference":return []string{"Identity","Verify","Location","Wallet","Pay"}
 case "regional-discovery":return []string{"Verify","Location"}
 case "invalidation-delivery":return []string{"Notifications"}
 default:return nil
 }
}
func r08Fresh(issued,expires,now time.Time)bool{
 return !now.IsZero()&&!issued.IsZero()&&!issued.After(now)&&now.Sub(issued)<=10*time.Second&&
  expires.After(now.Add(25*time.Second))&&!expires.After(issued.Add(time.Minute))
}
func r08Verify(c R08ServiceConfig,q r08Request,b r08Bundle,now time.Time)bool{
 if !c.valid()||!digestValid(q.Nonce)||(q.Environment!="production"&&q.Environment!="testnet")||!c051Scope(q.Scope.Tenant)||!c051Scope(q.Scope.Domain)||!c051Scope(q.Scope.Jurisdiction)||len(q.Input)==0||len(q.Evidence)==0{return false}
 names:=r08Services(q.Purpose);if len(names)==0||len(q.Services)!=len(names)||len(b.Registry.Resolutions)!=len(names)||len(b.Proofs)!=len(names){return false}
 digest:=r08Digest(q);r:=b.Registry;k:=c["Registry"]
 if r.RequestDigest!=digest||r.Environment!=q.Environment||r.Scope!=q.Scope||r.Issuer!=k.Issuer||r.KeyID!=k.KeyID||!r08Fresh(r.IssuedAt,r.ExpiresAt,now)||!ed25519.Verify(ed25519.PublicKey(k.PublicKey),r08RegistryBytes(r),r.Signature){return false}
 for i,name:=range names{
  if q.Services[i]!=name{return false};p:=b.Proofs[i];d:=r.Resolutions[i];t:=c[name]
  if d.Service!=name||d.ServiceID!=r08ServiceIDs[name]||d.Issuer!=t.Issuer||d.KeyID!=t.KeyID||d.ManifestDigest!=t.ManifestDigest||d.PublicKeyDigest!=Digest(t.PublicKey)||d.Version!=t.Version||!d.Active{return false}
  if p.RequestDigest!=digest||p.Service!=name||p.ServiceID!=d.ServiceID||p.Environment!=q.Environment||p.Scope!=q.Scope||p.Issuer!=d.Issuer||p.KeyID!=d.KeyID||p.ManifestDigest!=d.ManifestDigest||p.Version!=d.Version||!p.Verified||p.Revoked||!r08Fresh(p.IssuedAt,p.ExpiresAt,now)||!ed25519.Verify(ed25519.PublicKey(t.PublicKey),r08ServiceBytes(p),p.Signature){return false}
 }
 return true
}
func(b *r03Broker) r08Request(purpose string,input,evidence any)(r08Request,error){
 if b==nil||b.client==nil||!b.services.valid(){return r08Request{},ErrUnauthorized}
 names:=r08Services(purpose);if len(names)==0{return r08Request{},ErrUnauthorized}
 in,e:=json.Marshal(input);if e!=nil||len(in)>32<<10{return r08Request{},ErrUnauthorized};ev,e:=json.Marshal(evidence);if e!=nil||len(ev)>32<<10{return r08Request{},ErrUnauthorized}
 nonce:=c073Nonce();if nonce==""{return r08Request{},ErrUnavailable}
 // c073Nonce is a hex random nonce; use a domain-separated commitment
 // to normalize its length while preserving the per-request randomness.
 return r08Request{Nonce:Digest([]byte("420compliance/r08/"+nonce)),Environment:b.client.config.Environment,Purpose:purpose,Scope:b.scope,Input:in,Evidence:ev,Services:names},nil
}
func(b *r03Broker) r08Authorize(ctx context.Context,purpose string,input,evidence any)error{
 q,e:=b.r08Request(purpose,input,evidence);if e!=nil{return e}
 proof,e:=r03Call[r08Bundle](ctx,b,"canonical-service-evidence",q)
 if e!=nil||!r08Verify(b.services,q,proof,time.Now().UTC())||ctx.Err()!=nil{return ErrUnauthorized};return nil
}
func r08EvidencePurpose(action string)string{
 switch action{case "PAY_PREAUTH","PAY_CAPTURE","WALLET_PRESENT":return "payment-reference";default:return "evaluation"}
}
