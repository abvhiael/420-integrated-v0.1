package ownerhttp

import (
 "bytes"
 "context"
 "crypto/ed25519"
 "crypto/sha256"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "encoding/pem"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
 "time"

 worker "github.com/420integrated/420-integrated/compute/worker"
 account "github.com/420integrated/420-integrated/services/420id"
 "github.com/420integrated/420-integrated/notifications/subscriptions"
)

const now int64=1000
func clock()time.Time{return time.Unix(now,0)}
func keys(t *testing.T,marker byte)(ed25519.PublicKey,ed25519.PrivateKey){
 t.Helper()
 priv:=ed25519.NewKeyFromSeed(bytes.Repeat([]byte{marker},32))
 return priv.Public().(ed25519.PublicKey),priv
}
func stateDir(t *testing.T)string{t.Helper();p:=t.TempDir();if e:=os.Chmod(p,0700);e!=nil{t.Fatal(e)};return p}
func signed(a account.PBEligibilityAssertion,k ed25519.PrivateKey)account.PBSignedEligibility{
 return account.PBSignedEligibility{Assertion:a,Signature:base64.RawURLEncoding.EncodeToString(ed25519.Sign(k,account.PBEligibilitySigningBytes(a)))}
}
func consent(g subscriptions.PBConsentGrant,k ed25519.PrivateKey)subscriptions.PBSignedConsent{
 return subscriptions.PBSignedConsent{Grant:g,Signature:base64.RawURLEncoding.EncodeToString(ed25519.Sign(k,subscriptions.PBConsentSigningBytes(g)))}
}
type rig struct{
 cfg Config
 server *httptest.Server
 identityKey,notificationKey ed25519.PrivateKey
 identityDir,notificationDir string
 walletKey *worker.Secp256k1ExecutionKey
}
func setup(t *testing.T)*rig{
 t.Helper();x:=&rig{identityDir:stateDir(t),notificationDir:stateDir(t)}
 ik,ip:=keys(t,11);nk,np:=keys(t,12);x.identityKey=ip;x.notificationKey=np
 wallet,e:=account.NewPBWalletOwner(420,bytes.Repeat([]byte{21},32),nil,clock);if e!=nil{t.Fatal(e)}
 identity,e:=account.NewPBIdentityOwner("identity-fixture-issuer","policy",ik,x.identityDir,clock);if e!=nil{t.Fatal(e)}
 notification,e:=subscriptions.NewPBSubscriptionOwner("notification-fixture-issuer",nk,x.notificationDir,clock);if e!=nil{t.Fatal(e)}
 x.cfg=Config{ChainID:420,Revisions:map[string]uint32{},ReadCredentials:map[string]string{},ControlCredentials:map[string]string{},Wallet:wallet,Identity:identity,Notifications:notification,Clock:clock}
 for _,n:=range names{x.cfg.Revisions[n]=7;x.cfg.ReadCredentials[n]=strings.Repeat("read-"+n+"-",4);x.cfg.ControlCredentials[n]=strings.Repeat("control-"+n+"-",4)}
 h,e:=New(x.cfg);if e!=nil{t.Fatal(e)}
 x.server=httptest.NewTLSServer(h)
 x.walletKey,e=worker.NewSecp256k1ExecutionKey(bytes.Repeat([]byte{0x42},32));if e!=nil{t.Fatal(e)}
 t.Cleanup(func(){x.server.Close();x.cfg.Identity.Close();x.cfg.Notifications.Close()})
 return x
}
func (x *rig) post(t *testing.T,path,credential string,v any,status int,out any){
 t.Helper()
 raw,e:=json.Marshal(v);if e!=nil{t.Fatal(e)}
 r,e:=http.NewRequest("POST",x.server.URL+path,bytes.NewReader(raw));if e!=nil{t.Fatal(e)}
 r.Header.Set("Authorization","Bearer "+credential);r.Header.Set("Content-Type","application/json")
 res,e:=x.server.Client().Do(r);if e!=nil{t.Fatal(e)};defer res.Body.Close()
 if res.StatusCode!=status{t.Fatalf("status %d expected %d for %s",res.StatusCode,status,path)}
 if out!=nil{if e=json.NewDecoder(res.Body).Decode(out);e!=nil{t.Fatal(e)}}else{io.Copy(io.Discard,res.Body)}
}
func (x *rig) grant(t *testing.T)string{
 t.Helper()
 key:=x.cfg.ControlCredentials["420Wallet"]
 var ch account.PBWalletChallenge
 x.post(t,"/control/420Wallet/begin",key,map[string]string{"address":x.walletKey.Address(),"kind":"eoa"},200,&ch)
 if !strings.Contains(ch.Message,"Application: puffbuddies")||!strings.Contains(ch.Message,"Chain ID: 420"){t.Fatal("scope missing")}
 sig,e:=x.walletKey.SignDigest(ch.SigningDigest());if e!=nil{t.Fatal(e)}
 in:=map[string]string{"challenge_id":ch.ID,"signature":"0x"+hex.EncodeToString(sig)}
 var out map[string]string
 x.post(t,"/control/420Wallet/complete",key,in,200,&out)
 x.post(t,"/control/420Wallet/complete",key,in,403,nil)
 if len(out["token"])!=64{t.Fatal("grant not issued")}
 return out["token"]
}
func assertion()account.PBEligibilityAssertion{
 return account.PBEligibilityAssertion{Issuer:"identity-fixture-issuer",Profile:"p",Policy:"policy",Audience:"PuffBuddies",Predicate:"adult-eligibility",Decision:"ELIGIBLE",Revision:1,Issued:now-10,Expires:now+600}
}
func registration()subscriptions.PBConsentGrant{
 return subscriptions.PBConsentGrant{Issuer:"notification-fixture-issuer",Recipient:"p",SubscriptionID:"sub",Revision:1,Issued:now-10,Expires:now+600,
 Selection:subscriptions.PBSelection{Sources:[]string{"puffbuddies"},Topics:[]string{"relationships"},Events:[]string{"matched"},MinimumSeverity:subscriptions.SeverityInfo,Channels:[]subscriptions.Channel{subscriptions.ChannelInApp},Active:true,OperationalConsent:true,Destinations:map[subscriptions.Channel]string{subscriptions.ChannelInApp:"private:destination"}}}
}
func (x *rig) enroll(t *testing.T){
 t.Helper()
 x.post(t,"/control/420Identity/admit",x.cfg.ControlCredentials["420Identity"],signed(assertion(),x.identityKey),200,nil)
 x.post(t,"/control/420Notifications/admit",x.cfg.ControlCredentials["420Notifications"],consent(registration(),x.notificationKey),200,nil)
}
func envelope(service,operation string,request any)Envelope{
 raw,_:=json.Marshal(request)
 return Envelope{Schema:Schema,Application:Application,Service:service,Revision:7,ChainID:420,Operation:operation,Nonce:strings.Repeat("a",48),Requested:now,Request:raw}
}
func TestPBActualOwnerComposition(t *testing.T){
 x:=setup(t);token:=x.grant(t);x.enroll(t)
 // Python consumer runs against the actual Go TLS owner handler; only the
 // not-yet-deployed canonical blockchain RPC is a separately labelled fixture.
 cert:=pem.EncodeToMemory(&pem.Block{Type:"CERTIFICATE",Bytes:x.server.Certificate().Raw})
 file:=filepath.Join(t.TempDir(),"ca.pem");if e:=os.WriteFile(file,cert,0600);e!=nil{t.Fatal(e)}
 cmd:=exec.Command("python3","-m","puffbuddies.tests.pb_r03_actual_owner_client")
 cmd.Dir=filepath.Join("..","..")
 cmd.Env=append(os.Environ(),"SSL_CERT_FILE="+file,"PB_R03_OWNER_ORIGIN="+x.server.URL,"PB_R03_TEST_TOKEN="+token,
 "PB_R03_WALLET_READ="+x.cfg.ReadCredentials["420Wallet"],"PB_R03_IDENTITY_READ="+x.cfg.ReadCredentials["420Identity"],"PB_R03_NOTIFICATIONS_READ="+x.cfg.ReadCredentials["420Notifications"])
 output,e:=cmd.CombinedOutput();if e!=nil{t.Fatalf("actual Python owner composition failed: %v\n%s",e,output)}
 t.Log(string(output))
 // Consumer credential cannot create grants, register proof or change consent.
 x.post(t,"/control/420Wallet/begin",x.cfg.ReadCredentials["420Wallet"],map[string]string{"address":x.walletKey.Address(),"kind":"eoa"},403,nil)
 x.post(t,"/control/420Identity/admit",x.cfg.ReadCredentials["420Identity"],signed(assertion(),x.identityKey),403,nil)
 x.post(t,"/control/420Notifications/admit",x.cfg.ReadCredentials["420Notifications"],consent(registration(),x.notificationKey),403,nil)
 q:=envelope("420Wallet","session-introspection",map[string]string{"token":token})
 var result struct{Result struct{Active bool;TokenSHA256 string `json:"token_sha256"`;Session *account.PBWalletSession}}
 x.post(t,"/private/420Wallet",x.cfg.ReadCredentials["420Wallet"],q,200,&result)
 digest:=sha256.Sum256([]byte(token))
 if !result.Result.Active||result.Result.TokenSHA256!=hex.EncodeToString(digest[:])||result.Result.Session==nil||strings.Contains(result.Result.Session.SubjectRef,x.walletKey.Address()){t.Fatal("Wallet session boundary")}
 x.post(t,"/private/420Wallet",x.cfg.ReadCredentials["420Identity"],q,403,nil)
 q.Application="another-app";x.post(t,"/private/420Wallet",x.cfg.ReadCredentials["420Wallet"],q,400,nil)
 q.Application=Application;q.ChainID=421;x.post(t,"/private/420Wallet",x.cfg.ReadCredentials["420Wallet"],q,400,nil)
 x.post(t,"/control/420Wallet/revoke",x.cfg.ControlCredentials["420Wallet"],map[string]string{"token":token},200,nil)
 if s,e:=x.cfg.Wallet.Introspect(context.Background(),token);e!=nil||s!=nil{t.Fatal("revoked session survived")}
}
func TestPBActualIssuerRevocationAndRecipientOwnership(t *testing.T){
 x:=setup(t);x.enroll(t)
 a:=assertion();a.Profile="other"
 x.post(t,"/control/420Identity/admit",x.cfg.ControlCredentials["420Identity"],signed(a,x.notificationKey),403,nil)
 a=assertion();a.Revision=2;a.Revoked=true;a.Issued=now
 x.post(t,"/control/420Identity/admit",x.cfg.ControlCredentials["420Identity"],signed(a,x.identityKey),200,nil)
 x.post(t,"/control/420Identity/admit",x.cfg.ControlCredentials["420Identity"],signed(assertion(),x.identityKey),403,nil)
 c:=account.PBEligibilityChallenge{Profile:"p",Policy:"policy",Nonce:"0123456789abcdef",Audience:"PuffBuddies",Predicate:"adult-eligibility",Requested:now}
 proof,e:=x.cfg.Identity.Verify(c);if e!=nil||!proof.Revoked{t.Fatal("revocation not effective")}
 c.Profile="other";proof,e=x.cfg.Identity.Verify(c);if e!=nil||proof.Decision!="UNKNOWN"{t.Fatal("unknown profile admitted")}
 if v,e:=x.cfg.Notifications.Selection("other","sub");e!=nil||v!=nil{t.Fatal("cross-recipient selection")}
 g:=registration();g.Recipient="other";g.Revision=2
 x.post(t,"/control/420Notifications/admit",x.cfg.ControlCredentials["420Notifications"],consent(g,x.notificationKey),403,nil)
 g=registration();g.Revision=2;g.Issued=now;g.Revoked=true;g.Selection.Active=false;g.Selection.OperationalConsent=false
 x.post(t,"/control/420Notifications/admit",x.cfg.ControlCredentials["420Notifications"],consent(g,x.notificationKey),200,nil)
 x.post(t,"/control/420Notifications/admit",x.cfg.ControlCredentials["420Notifications"],consent(registration(),x.notificationKey),403,nil)
 if v,e:=x.cfg.Notifications.Selection("p","sub");e!=nil||v!=nil{t.Fatal("withdrawn consent delivered")}
 // Reload the actual durable owner stores, not a simulated status.
 x.cfg.Identity.Close();x.cfg.Notifications.Close()
 id,e:=account.NewPBIdentityOwner("identity-fixture-issuer","policy",x.identityKey.Public().(ed25519.PublicKey),x.identityDir,clock);if e!=nil{t.Fatal(e)};defer id.Close()
 n,e:=subscriptions.NewPBSubscriptionOwner("notification-fixture-issuer",x.notificationKey.Public().(ed25519.PublicKey),x.notificationDir,clock);if e!=nil{t.Fatal(e)};defer n.Close()
 c.Profile="p";proof,e=id.Verify(c);if e!=nil||!proof.Revoked{t.Fatal("identity revocation not durable")}
 if v,e:=n.Selection("p","sub");e!=nil||v!=nil{t.Fatal("notification revocation not durable")}
 if e=id.Admit(signed(assertion(),x.identityKey));e==nil{t.Fatal("identity replay after restart")}
 if e=n.Admit(consent(registration(),x.notificationKey));e==nil{t.Fatal("notification replay after restart")}
}
func TestPBActualOwnerStrictRequest(t *testing.T){
 x:=setup(t)
 h,e:=New(x.cfg);if e!=nil{t.Fatal(e)}
 cfg:=x.cfg;cfg.ReadCredentials=map[string]string{};for k,v:=range x.cfg.ReadCredentials{cfg.ReadCredentials[k]=v};cfg.ReadCredentials["420Identity"]=cfg.ReadCredentials["420Wallet"]
 if _,e=New(cfg);e==nil{t.Fatal("shared credentials accepted")}
 raw:=[]byte(`{"schema":"first","schema":"second"}`)
 var q Envelope;if decode(raw,&q)==nil{t.Fatal("duplicate accepted")}
 r:=httptest.NewRequest("POST","http://localhost/private/420Wallet",bytes.NewReader(raw));r.Header.Set("Authorization","Bearer "+x.cfg.ReadCredentials["420Wallet"]);r.Header.Set("Content-Type","application/json")
 out:=httptest.NewRecorder();h.ServeHTTP(out,r);if out.Code!=403{t.Fatal("plaintext accepted")}
}

func TestPBSubscriptionPaymentAccount(t *testing.T){
 x:=setup(t);token:=x.grant(t)
 session,e:=x.cfg.Wallet.Introspect(context.Background(),token)
 if e!=nil||session==nil{t.Fatal("session unavailable")}
 req:=map[string]any{"session_ref":session.SessionRef,"subject_ref":session.SubjectRef,"authority_generation":session.Generation}
 q:=envelope("420Wallet","subscription-payment-account",req)
 var out struct{Result struct{Payer string `json:"payer_ref"`}}
 x.post(t,"/private/420Wallet",x.cfg.ReadCredentials["420Wallet"],q,200,&out)
 if !strings.EqualFold(out.Result.Payer,x.walletKey.Address()){t.Fatal("payer binding mismatch")}
 x.post(t,"/private/420Wallet",x.cfg.ReadCredentials["420Identity"],q,403,nil)
 req["subject_ref"]="wrong";x.post(t,"/private/420Wallet",x.cfg.ReadCredentials["420Wallet"],envelope("420Wallet","subscription-payment-account",req),403,nil)
 req["subject_ref"]=session.SubjectRef
 x.post(t,"/control/420Wallet/revoke",x.cfg.ControlCredentials["420Wallet"],map[string]string{"token":token},200,nil)
 x.post(t,"/private/420Wallet",x.cfg.ReadCredentials["420Wallet"],q,403,nil)
}
