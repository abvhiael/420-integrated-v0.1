package account

// PBIdentityOwner verifies independently issued, signed minimum-disclosure
// policy conclusions. It is not an identity-document collector or a self
// attestation mechanism; no signing key is held by this verifier.
import (
 "crypto/ed25519"
 "encoding/base64"
 "encoding/json"
 "errors"
 "regexp"
 "sync"
 "time"

 "github.com/420integrated/420-integrated/puffbuddies/ownerstate"
)
const PBEligibilityScheme = "ed25519-minimum-disclosure-v1"
const PBEligibilityRelease = "420identity-pb-v1"
var pbOpaque=regexp.MustCompile(`^[A-Za-z0-9._:-]{1,192}$`)
type PBEligibilityAssertion struct {
 Issuer string `json:"issuer"`
 Profile string `json:"profile_id"`
 Policy string `json:"policy_version"`
 Audience string `json:"audience"`
 Predicate string `json:"predicate"`
 Decision string `json:"decision"`
 Revision uint64 `json:"revision"`
 Issued int64 `json:"issued_at_epoch"`
 Expires int64 `json:"expires_at_epoch"`
 Revoked bool `json:"revoked"`
}
type PBSignedEligibility struct {
 Assertion PBEligibilityAssertion `json:"assertion"`
 Signature string `json:"signature"`
}
type PBEligibilityChallenge struct {
 Profile string `json:"profile_id"`
 Policy string `json:"policy_version"`
 Nonce string `json:"nonce"`
 Audience string `json:"audience"`
 Predicate string `json:"predicate"`
 Requested int64 `json:"requested_at_epoch"`
}
type PBEligibilityResult struct {
 Profile string `json:"profile_id"`
 Policy string `json:"policy_version"`
 Nonce string `json:"nonce"`
 Audience string `json:"audience"`
 Predicate string `json:"predicate"`
 Source string `json:"verifier_source"`
 Version string `json:"verifier_version"`
 Scheme string `json:"proof_scheme"`
 Decision string `json:"decision"`
 Verified int64 `json:"verified_at_epoch"`
 Expires *int64 `json:"expires_at_epoch"`
 Revoked bool `json:"revoked"`
}
type PBIdentityOwner struct {
 mu sync.Mutex
 issuer,policy string
 key ed25519.PublicKey
 clock func() time.Time
 file *ownerstate.File
 rows map[string]PBSignedEligibility
 failed bool
}
// PBEligibilitySigningBytes is the exact issuer protocol, domain-separated
// from all Wallet, transaction, other-app and general credential signatures.
func PBEligibilitySigningBytes(a PBEligibilityAssertion) []byte {
 b,_:=json.Marshal(a)
 return append([]byte("420Identity/PuffBuddies/eligibility/v1\n"),b...)
}
func NewPBIdentityOwner(issuer,policy string,key ed25519.PublicKey,dir string,clock func() time.Time)(*PBIdentityOwner,error){
 if !pbOpaque.MatchString(issuer)||!pbOpaque.MatchString(policy)||len(key)!=ed25519.PublicKeySize||clock==nil{return nil,ErrInvalid}
 f,e:=ownerstate.Open(dir,"identity.json");if e!=nil{return nil,e}
 w:=&PBIdentityOwner{issuer:issuer,policy:policy,key:append(ed25519.PublicKey(nil),key...),clock:clock,file:f,rows:map[string]PBSignedEligibility{}}
 if e=f.Read(&w.rows);e!=nil||w.rows==nil{f.Close();return nil,ErrUnavailable}
 // Reject corrupted or unauthorized records even on restart. Expired or revoked
 // records remain as revision tombstones.
 for k,v:=range w.rows{if k!=v.Assertion.Profile||!w.valid(v){f.Close();return nil,ErrUnavailable}}
 return w,nil
}
func (w *PBIdentityOwner) Close() error {w.mu.Lock();defer w.mu.Unlock();w.failed=true;return w.file.Close()}
func (w *PBIdentityOwner) valid(v PBSignedEligibility)bool{
 a:=v.Assertion
 if a.Issuer!=w.issuer||a.Policy!=w.policy||!pbOpaque.MatchString(a.Profile)||
 a.Audience!="PuffBuddies"||a.Predicate!="adult-eligibility"||
 (a.Decision!="ELIGIBLE"&&a.Decision!="INELIGIBLE")||a.Revision==0||
 a.Issued<0||a.Expires<=a.Issued||a.Expires-a.Issued>86400*30{return false}
 sig,e:=base64.RawURLEncoding.Strict().DecodeString(v.Signature)
 return e==nil&&len(sig)==ed25519.SignatureSize&&ed25519.Verify(w.key,PBEligibilitySigningBytes(a),sig)
}
func (w *PBIdentityOwner) Admit(v PBSignedEligibility)error{
 w.mu.Lock();defer w.mu.Unlock()
 if w.failed{return ErrUnavailable}
 now:=w.clock().Unix()
 if !w.valid(v)||v.Assertion.Issued>now||(!v.Assertion.Revoked&&v.Assertion.Expires<=now){return ErrAuthentication}
 old,exists:=w.rows[v.Assertion.Profile]
 if exists&&(v.Assertion.Revision<=old.Assertion.Revision||v.Assertion.Issued<old.Assertion.Issued){return errors.New("stale eligibility revision")}
 if !exists&&len(w.rows)>=10000{return ErrUnavailable}
 next:=make(map[string]PBSignedEligibility,len(w.rows)+1);for k,x:=range w.rows{next[k]=x};next[v.Assertion.Profile]=v
 if e:=w.file.Write(next);e!=nil{w.failed=true;return ErrUnavailable}
 w.rows=next;return nil
}
func (w *PBIdentityOwner) Verify(c PBEligibilityChallenge)(PBEligibilityResult,error){
 w.mu.Lock();defer w.mu.Unlock()
 now:=w.clock().Unix()
 if w.failed{return PBEligibilityResult{},ErrUnavailable}
 if !pbOpaque.MatchString(c.Profile)||c.Policy!=w.policy||!pbOpaque.MatchString(c.Nonce)||len(c.Nonce)<16||
 c.Audience!="PuffBuddies"||c.Predicate!="adult-eligibility"||c.Requested<now-300||c.Requested>now{return PBEligibilityResult{},ErrInvalid}
 out:=PBEligibilityResult{Profile:c.Profile,Policy:c.Policy,Nonce:c.Nonce,Audience:c.Audience,Predicate:c.Predicate,
 Source:"420Identity",Version:PBEligibilityRelease,Scheme:PBEligibilityScheme,Decision:"UNKNOWN",Verified:now}
 v,ok:=w.rows[c.Profile];if !ok{return out,nil}
 if !w.valid(v){return PBEligibilityResult{},ErrUnavailable}
 a:=v.Assertion
 if a.Revoked {out.Decision=a.Decision;out.Revoked=true;out.Expires=&a.Expires;return out,nil}
 if a.Issued>now||a.Expires<=now{return out,nil}
 out.Decision=a.Decision;out.Expires=&a.Expires
 return out,nil
}
