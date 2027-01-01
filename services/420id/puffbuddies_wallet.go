package account

// PuffBuddies uses the existing 420ID wallet cryptographic primitives, but a
// distinct, short-lived grant. Optional wallet linking is not authentication.
import (
 "context"
 "crypto/hmac"
 "crypto/rand"
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "sync"
 "time"
)

type PBWalletChallenge struct {
 ID string `json:"challenge_id"`
 Message string `json:"message"`
 Expires int64 `json:"expires_at_epoch"`
}
// SigningDigest returns the EIP-191 digest of the exact challenge message.
func (c PBWalletChallenge) SigningDigest() [32]byte {return walletMessageDigest(c.Message)}

type PBWalletSession struct {
 SessionRef string `json:"session_ref"`
 SubjectRef string `json:"subject_ref"`
 Expires int64 `json:"expires_at_epoch"`
 Generation uint64 `json:"authority_generation"`
 Revoked bool `json:"revoked"`
}
type pbChallenge struct {
 challenge PBWalletChallenge
 address,kind string
}
type pbGrant struct {
 session PBWalletSession
 proof pbChallenge
 signature string
}
type PBWalletOwner struct {
 mu sync.Mutex
 chain int64
 key []byte
 contract ContractSignatureVerifier
 clock func() time.Time
 pending map[string]pbChallenge
 inflight map[string]pbChallenge
 grants map[[32]byte]pbGrant
}
func NewPBWalletOwner(chain int64, key []byte, contract ContractSignatureVerifier, clock func() time.Time) (*PBWalletOwner,error) {
 if chain<=0 || len(key)!=32 || clock==nil {return nil,ErrInvalid}
 return &PBWalletOwner{chain:chain,key:append([]byte(nil),key...),contract:contract,clock:clock,
 pending:make(map[string]pbChallenge),inflight:make(map[string]pbChallenge),grants:make(map[[32]byte]pbGrant)},nil
}
func pbRandom() (string,error) {
 var b [32]byte
 if _,e:=rand.Read(b[:]);e!=nil{return "",e}
 return hex.EncodeToString(b[:]),nil
}
func (w *PBWalletOwner) prune(now int64) {
 for k,v:=range w.pending {if v.challenge.Expires<=now {delete(w.pending,k)}}
 for k,v:=range w.inflight {if v.challenge.Expires<=now {delete(w.inflight,k)}}
 for k,v:=range w.grants {if v.session.Expires<=now {delete(w.grants,k)}}
}
func (w *PBWalletOwner) Begin(address,kind string) (PBWalletChallenge,error) {
 a,e:=canonicalWalletAddress(address)
 if e!=nil || !validWalletKind(kind) || kind=="contract" && w.contract==nil {return PBWalletChallenge{},ErrInvalid}
 id,e:=pbRandom();if e!=nil{return PBWalletChallenge{},e}
 now:=w.clock().Unix()
 v:=PBWalletChallenge{ID:id,Expires:now+120}
 v.Message=fmt.Sprintf("420Wallet PuffBuddies Session Grant\nVersion: 1\nOrigin: https://puffbuddies.420integrated.org\nApplication: puffbuddies\nChain ID: %d\nWallet: %s\nWallet Kind: %s\nNonce: %s\nExpires (Unix): %d\nPurpose: authenticate to PuffBuddies only; no transaction, spending, identity, age, consent or profile authority.",w.chain,a,kind,id,v.Expires)
 w.mu.Lock();defer w.mu.Unlock()
 w.prune(now)
 if len(w.pending)+len(w.inflight)>=4096{return PBWalletChallenge{},ErrUnavailable}
 w.pending[id]=pbChallenge{challenge:v,address:a,kind:kind}
 return v,nil
}
func (w *PBWalletOwner) verify(ctx context.Context, p pbChallenge, sig string) (bool,error) {
 if !validWalletSignature(p.kind,sig){return false,nil}
 if p.kind=="eoa"{return verifyEOAWallet(p.challenge.Message,p.address,sig),nil}
 if w.contract==nil{return false,ErrUnavailable}
 return w.contract.VerifyContractSignature(ctx,w.chain,p.address,p.challenge.Message,sig)
}
// Complete consumes the challenge on every attempt. A grant expires no later
// than 15 minutes and is in memory only: restart revokes it, not restores it.
func (w *PBWalletOwner) Complete(ctx context.Context,id,sig string) (string,error) {
 now:=w.clock().Unix()
 w.mu.Lock();w.prune(now);p,ok:=w.pending[id];delete(w.pending,id);if ok{w.inflight[id]=p};w.mu.Unlock()
 if !ok{return "",ErrAuthentication}
 defer func(){w.mu.Lock();delete(w.inflight,id);w.mu.Unlock()}()
 valid,e:=w.verify(ctx,p,sig)
 if e!=nil || !valid || w.clock().Unix()>=p.challenge.Expires{return "",ErrAuthentication}
 token,e:=pbRandom();if e!=nil{return "",e}
 ref,e:=pbRandom();if e!=nil{return "",e}
 mac:=hmac.New(sha256.New,w.key)
 fmt.Fprintf(mac,"420Wallet/puffbuddies/subject/v1:%d:%s",w.chain,p.address)
 subject:="pb:"+hex.EncodeToString(mac.Sum(nil))
 digest:=sha256.Sum256([]byte(token))
 now=w.clock().Unix()
 w.mu.Lock();defer w.mu.Unlock()
 w.prune(now)
 if _,ok:=w.inflight[id];!ok{return "",ErrAuthentication}
 if len(w.grants)>=4096{return "",ErrUnavailable}
 w.grants[digest]=pbGrant{session:PBWalletSession{SessionRef:"session:"+ref,SubjectRef:subject,Expires:now+900,Generation:1},proof:p,signature:sig}
 return token,nil
}
func (w *PBWalletOwner) Introspect(ctx context.Context,token string) (*PBWalletSession,error) {
 if len(token)!=64{return nil,nil}
 digest:=sha256.Sum256([]byte(token))
 w.mu.Lock();w.prune(w.clock().Unix());g,ok:=w.grants[digest];w.mu.Unlock()
 if !ok{return nil,nil}
 if g.proof.kind=="contract" {
  valid,e:=w.verify(ctx,g.proof,g.signature)
  if e!=nil{return nil,ErrUnavailable}
  if !valid{w.Revoke(token);return nil,nil}
 }
 w.mu.Lock();defer w.mu.Unlock()
 w.prune(w.clock().Unix())
 current,ok:=w.grants[digest];if !ok{return nil,nil}
 v:=current.session
 return &v,nil
}
func (w *PBWalletOwner) Revoke(token string) {
 digest:=sha256.Sum256([]byte(token))
 w.mu.Lock();delete(w.grants,digest);w.mu.Unlock()
}

// RevokeAll invalidates only the authenticated wallet's PuffBuddies grants and
// outstanding proof attempts. No other application or wallet is affected.
func (w *PBWalletOwner) RevokeAll(token string) bool {
 digest:=sha256.Sum256([]byte(token))
 w.mu.Lock();defer w.mu.Unlock()
 w.prune(w.clock().Unix())
 g,ok:=w.grants[digest];if !ok{return false}
 for k,v:=range w.grants{if v.session.SubjectRef==g.session.SubjectRef{delete(w.grants,k)}}
 for k,v:=range w.pending{if v.address==g.proof.address{delete(w.pending,k)}}
 for k,v:=range w.inflight{if v.address==g.proof.address{delete(w.inflight,k)}}
 return true
}

// PaymentAccount is a confidential, operation-scoped payer lookup for an
// already-authenticated current PuffBuddies session. It creates no new grant,
// does not persist a dating profile/wallet association, and never signs payment.
func (w *PBWalletOwner) PaymentAccount(ctx context.Context, sessionRef, subjectRef string, generation uint64) (string,error) {
 w.mu.Lock()
 w.prune(w.clock().Unix())
 var selected pbGrant
 var digest [32]byte
 found:=false
 for k,v:=range w.grants {
  if v.session.SessionRef==sessionRef && v.session.SubjectRef==subjectRef && v.session.Generation==generation {
   selected=v;digest=k;found=true;break
  }
 }
 w.mu.Unlock()
 if !found{return "",ErrAuthentication}
 if selected.proof.kind=="contract" {
  valid,e:=w.verify(ctx,selected.proof,selected.signature)
  if e!=nil{return "",ErrUnavailable}
  if !valid{w.mu.Lock();delete(w.grants,digest);w.mu.Unlock();return "",ErrAuthentication}
 }
 w.mu.Lock();defer w.mu.Unlock()
 w.prune(w.clock().Unix())
 current,ok:=w.grants[digest]
 if !ok || current.session!=selected.session || current.session.Revoked{return "",ErrAuthentication}
 return current.proof.address,nil
}
