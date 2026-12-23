package complianceauth

import(
 "crypto/ed25519"
 "crypto/rand"
 "encoding/json"
 "testing"
 "time"
)
func r08Fixture(t *testing.T)(R08ServiceConfig,map[string]ed25519.PrivateKey){
 t.Helper();c:=R08ServiceConfig{};keys:=map[string]ed25519.PrivateKey{}
 for name:=range r08ServiceIDs{pub,key,e:=ed25519.GenerateKey(rand.Reader);if e!=nil{t.Fatal(e)};c[name]=R08ServiceTrust{Issuer:"fixture-"+name,KeyID:"key-"+name,ManifestDigest:Digest([]byte("manifest-"+name)),Version:1,PublicKey:pub};keys[name]=key};return c,keys
}
func r08SignedFixture(q r08Request,c R08ServiceConfig,keys map[string]ed25519.PrivateKey,now time.Time)r08Bundle{
 k:=c["Registry"];r:=r08RegistryProof{RequestDigest:r08Digest(q),Environment:q.Environment,Scope:q.Scope,Issuer:k.Issuer,KeyID:k.KeyID,IssuedAt:now,ExpiresAt:now.Add(50*time.Second)}
 b:=r08Bundle{}
 for _,name:=range q.Services{
  k:=c[name];r.Resolutions=append(r.Resolutions,r08Resolution{Service:name,ServiceID:r08ServiceIDs[name],Issuer:k.Issuer,KeyID:k.KeyID,ManifestDigest:k.ManifestDigest,PublicKeyDigest:Digest(k.PublicKey),Version:k.Version,Active:true})
  p:=r08ServiceProof{RequestDigest:r.RequestDigest,Service:name,ServiceID:r08ServiceIDs[name],Environment:q.Environment,Scope:q.Scope,Issuer:k.Issuer,KeyID:k.KeyID,ManifestDigest:k.ManifestDigest,Version:k.Version,IssuedAt:now,ExpiresAt:now.Add(50*time.Second),Verified:true}
  p.Signature=ed25519.Sign(keys[name],r08ServiceBytes(p));b.Proofs=append(b.Proofs,p)
 };r.Signature=ed25519.Sign(keys["Registry"],r08RegistryBytes(r));b.Registry=r;return b
}
func TestR08CanonicalServiceEvidence(t *testing.T){
 c,keys:=r08Fixture(t);now:=time.Now().UTC();scope:=C064AuthorScope{Tenant:"tenant-a",Domain:"delivery",Jurisdiction:"BC"}
 for _,purpose:=range []string{"service-identity","human-identity","operation-identity","evaluation","payment-reference","regional-discovery","invalidation-delivery"}{
  t.Run(purpose,func(t *testing.T){
   q:=r08Request{Nonce:Digest([]byte("nonce")),Environment:"production",Purpose:purpose,Scope:scope,Input:json.RawMessage(`{"request":"exact"}`),Evidence:json.RawMessage(`{"verified":true}`),Services:r08Services(purpose)}
   fresh:=func()r08Bundle{return r08SignedFixture(q,c,keys,now)}
   if !r08Verify(c,q,fresh(),now){t.Fatal("valid canonical proof denied")}
   cases:=map[string]func(*r08Bundle){"forged-service":func(b *r08Bundle){b.Proofs[0].Signature[0]^=1},"missing-service":func(b *r08Bundle){b.Proofs=b.Proofs[:0]},"revoked":func(b *r08Bundle){b.Proofs[0].Revoked=true},"stale-version":func(b *r08Bundle){b.Registry.Resolutions[0].Version++},"deprecated":func(b *r08Bundle){b.Registry.Resolutions[0].Active=false},"wrong-key":func(b *r08Bundle){b.Registry.Resolutions[0].PublicKeyDigest=Digest(nil)},"wrong-manifest":func(b *r08Bundle){b.Registry.Resolutions[0].ManifestDigest=Digest(nil)},"wrong-tenant":func(b *r08Bundle){b.Proofs[0].Scope.Tenant="other"},"wrong-jurisdiction":func(b *r08Bundle){b.Proofs[0].Scope.Jurisdiction="ON"},"wrong-network":func(b *r08Bundle){b.Registry.Environment="testnet"},"expired":func(b *r08Bundle){b.Proofs[0].ExpiresAt=now},"forged-registry":func(b *r08Bundle){b.Registry.Signature[0]^=1},"governance-override":func(b *r08Bundle){b.Proofs[0].Service="Governance";b.Proofs[0].ServiceID="420/service/governance/v1"}}
   for name,change:=range cases{t.Run(name,func(t *testing.T){b:=fresh();change(&b);if name!="forged-service"&&name!="forged-registry"&&len(b.Proofs)>0{b.Proofs[0].Signature=ed25519.Sign(keys[q.Services[0]],r08ServiceBytes(b.Proofs[0]));b.Registry.Signature=ed25519.Sign(keys["Registry"],r08RegistryBytes(b.Registry))};if r08Verify(c,q,b,now){t.Fatal("invalid proof accepted")}})}
   b:=fresh();q.Nonce=Digest([]byte("different"));if r08Verify(c,q,b,now){t.Fatal("replayed proof")}
  })
 }
 bad:=R08ServiceConfig{};for k,v:=range c{bad[k]=v};v:=bad["Verify"];v.PublicKey=bad["Identity"].PublicKey;bad["Verify"]=v;if bad.valid(){t.Fatal("shared signing authority")}
 if c.valid(c["Identity"].PublicKey){t.Fatal("policy key reused as provider key")}
 if r08Services("governance-override")!=nil{t.Fatal("governance authority accepted")}
}
