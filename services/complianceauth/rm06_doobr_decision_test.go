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
 "strings"
 "sync"
 "testing"
 "time"
)

// Fixture only; deployed issuance uses the role-bound PostgreSQL store.
type r06FixtureChallenges struct{mu sync.Mutex;used map[string]bool}
func(s *r06FixtureChallenges)ReserveChallenge(ctx context.Context,tenant,kind,challenge,binding string)error{
 s.mu.Lock();defer s.mu.Unlock();if ctx.Err()!=nil||!digestValid(challenge)||!digestValid(binding){return ErrUnauthorized};key:=tenant+"/"+challenge
 if s.used==nil{s.used=map[string]bool{}};if s.used[key]{return ErrUnauthorized};s.used[key]=true;return nil
}
type rm06Signer struct{private ed25519.PrivateKey}
func(s rm06Signer)Sign(_ context.Context,_ string,b []byte)([]byte,error){return ed25519.Sign(s.private,b),nil}
func(s rm06Signer)PublicKey(_ context.Context,_ string)(ed25519.PublicKey,error){return s.private.Public().(ed25519.PublicKey),nil}
type rm06Source struct{resolved RM06Resolved; unavailable bool; mismatch bool; priorStage DOOBrStage; phase string; halted bool}
func(s *rm06Source)ResolveDOOBr(_ context.Context,r RM06Request,_ time.Time)(RM06Resolved,error){
 if s.unavailable{return RM06Resolved{},ErrUnavailable}
 x:=s.resolved;x.RequestBinding=rm06Binding(r)
 if s.mismatch{x.RequestBinding=Digest([]byte("wrong"))}
 x.Evaluation.TenantID=r.TenantID;x.Evaluation.OperationRef=r.OrderID;x.Evaluation.Stage=r.Stage;x.Evaluation.Action=r.Action
 x.StageState=DOOBrStageState{TenantID:r.TenantID,OrderID:r.OrderID,Stage:s.priorStage,Revision:r.ExpectedRevision}
 x.RecoveryState=DOOBrRecoveryState{TenantID:r.TenantID,OrderID:r.OrderID,Revision:r.ExpectedRevision,
   Phase:s.phase,SaleHalted:s.halted,PriorReceiptDigest:r.PriorReceiptDigest,NewPolicyDigest:x.Fence.PolicyDigest}
 return x,nil
}
type rm06Operation struct{deny bool; calls int; stopAfter int}
func(g *rm06Operation)VerifyDOOBrOperation(context.Context,RM06Request,PublicationFence,time.Time)error{
 g.calls++;if g.deny||(g.stopAfter>0&&g.calls>=g.stopAfter){return ErrUnauthorized};return nil
}
type rm06RecoveryGate struct{deny bool}
func(g rm06RecoveryGate)CanServe(context.Context,string,uint64)(bool,error){return !g.deny,nil}
type rm06StageAuthority struct{deny bool}
func(g rm06StageAuthority)VerifyStage(context.Context,DOOBrStageRequest,time.Time)error{if g.deny{return ErrUnauthorized};return nil}
type rm06SafetyAuthority struct{deny bool}
func(g rm06SafetyAuthority)VerifySafetyAction(context.Context,DOOBrRecoveryRequest,DOOBrRecoveryState,time.Time)error{if g.deny{return ErrUnauthorized};return nil}

func rm06Fixture(t *testing.T)(RM06API,*rm06Source,*MemoryPublicationStore,*rm06Operation,RM06Request){
 t.Helper()
 now:=time.Now().UTC().Truncate(time.Second)
 pub,priv,e:=ed25519.GenerateKey(rand.Reader);if e!=nil{t.Fatal(e)}
 receiptPub,receiptPriv,e:=ed25519.GenerateKey(rand.Reader);if e!=nil{t.Fatal(e)}
 facts:=Evidence{SourceVerified:true,CredentialsVerified:true,GeographyVerified:true,CurrentRevocation:true,PartnerVerified:true,RequiredFacts:map[string]bool{"verified":true}}
 rules:=[]Requirement{{ID:"r1",Fact:"verified",Mandatory:true}}
 rb,_:=json.Marshal(rules);fb,_:=json.Marshal(facts)
 m:=Manifest{Schema:"420compliance-policy/v1",PolicyDigest:Digest(rb),ReviewDigest:Digest([]byte("review")),
  Domain:"delivery",Jurisdiction:"BC",Audience:"doobr",Environment:"test",KeyID:"manifest-key",Sequence:7,RevocationEpoch:3,
  EffectiveFrom:now.Add(-time.Minute),EffectiveUntil:now.Add(time.Hour),ReviewExpiresAt:now.Add(time.Hour)}
 signed,e:=Publish(m,Approval{Digest:m.PolicyDigest,AuthorID:"author",ReviewerID:"reviewer",PublisherID:"publisher",IndependentlyVerified:true},priv)
 if e!=nil{t.Fatal(e)}
 trust:=Trust{Keys:map[string]Key{"manifest-key":{Public:pub,Environment:"test"}},MinimumSequence:7,MinimumEpoch:3,
  Environment:"test",Audience:"doobr",Domain:"delivery",Jurisdiction:"BC"}
 fence:=PublicationFence{Scope:"test-bc",Sequence:7,RevocationEpoch:3,PolicyDigest:m.PolicyDigest,
  DependencyDigest:Digest([]byte("dependencies")),ExpiresAt:now.Add(time.Hour)}
 src:=&rm06Source{resolved:RM06Resolved{Policy:ReviewedPolicy{Manifest:signed,ReviewID:"review",ApprovalToken:"approved-review",Rules:rules},
  Evaluation:EvaluationRequest{Audience:"doobr",Domain:"delivery",Jurisdiction:"BC",FactsDigest:Digest(fb)},Fence:fence}}
 store:=&MemoryPublicationStore{entries:map[string]PublicationFence{fence.Scope:fence}}
 op:=&rm06Operation{}
 a:=RM06API{Challenges:&r06FixtureChallenges{},Resolver:src,Evaluator:EvaluationService{Trust:trust,Approvals:stubApproval{true},Credentials:stubEvidence{true,facts}},
  Publications:store,Operational:op,Stages:rm06StageAuthority{},Safety:rm06SafetyAuthority{},Signer:rm06Signer{receiptPriv},
  Issuer:"420Compliance",KeyID:"receipt-key",PublicationScope:fence.Scope,ReceiptKey:receiptPub,Clock:func()time.Time{return now}}
 r:=RM06Request{TenantID:"tenant",OrderID:"order",ActorID:"actor",Municipality:"Vancouver",RegionID:"region",
  Stage:"ACCEPT",Action:"APPROVE_ELIGIBILITY",Entry:"API",State:"ELIGIBILITY_PENDING",ExpectedRevision:2,
  IdempotencyKey:"command",ContextDigest:Digest([]byte("context")),PriorReceiptDigest:Digest([]byte("prior")),
  Challenge:Digest([]byte("challenge"))}
 return a,src,store,op,r
}
func TestRM06SignedDecisionAndWire(t *testing.T){
 a,_,_,_,r:=rm06Fixture(t)
 api:=C051API{Auth:c051Auth{},DOOBr:&a,RecoveryGate:rm06RecoveryGate{},RecoveryScope:a.PublicationScope,RecoveryGeneration:1}
 body,_:=json.Marshal(r)
 invoke:=func(handler C051API,body []byte,token string)*httptest.ResponseRecorder{
  q:=httptest.NewRequest("POST","/api/v1/doobr/decision",bytes.NewReader(body))
  q.Header.Set("Content-Type","application/json");q.Header.Set("Authorization","Bearer "+token)
  w:=httptest.NewRecorder();handler.ServeHTTP(w,q);return w
 }
 w:=invoke(api,body,"valid")
 if w.Code!=200{t.Fatalf("signed API %d %s",w.Code,w.Body.String())}
 var env RM06Envelope;if e:=json.Unmarshal(w.Body.Bytes(),&env);e!=nil{t.Fatal(e)}
 raw,e:=base64.RawURLEncoding.DecodeString(env.Payload);if e!=nil{t.Fatal(e)}
 sig,e:=base64.RawURLEncoding.DecodeString(env.Signature);if e!=nil||!ed25519.Verify(a.ReceiptKey,raw,sig){t.Fatal("signature invalid")}
 var p RM06Receipt;if e=json.Unmarshal(raw,&p);e!=nil||p.Request!=r||p.Outcome!="ALLOW"||p.Sequence!=7||p.RevocationEpoch!=3||p.ExpiresAt-p.IssuedAt>15{t.Fatalf("bad signed receipt %+v %v",p,e)}
 if w=invoke(api,body,"wrong");w.Code!=403{t.Fatal("wrong credential accepted")}
 duplicate:=append(append([]byte{},body[:len(body)-1]...),[]byte(",\"tenant_id\":\"tenant\"}")...)
 if w=invoke(api,duplicate,"valid");w.Code!=400{t.Fatal("duplicate member accepted")}
 noRecovery:=api;noRecovery.RecoveryGate=nil
 if w=invoke(noRecovery,body,"valid");w.Code!=503{t.Fatal("missing recovery gate accepted")}
 denied:=api;denied.RecoveryGate=rm06RecoveryGate{true}
 if w=invoke(denied,body,"valid");w.Code!=503{t.Fatal("recovery isolation bypassed")}
 // Export real Go-produced signature and public key for the Python consumer.
 // The vector carries no private key and represents synthetic evidence only.
 if path:=os.Getenv("RM06_GO_VECTOR");path!=""{
  vector:=map[string]any{"request":r,"envelope":env,"public_key":base64.RawURLEncoding.EncodeToString(a.ReceiptKey),"issued_at":p.IssuedAt}
  b,_:=json.Marshal(vector);if e=os.WriteFile(path,b,0600);e!=nil{t.Fatal(e)}
 }
}
func TestRM06DenyOutageRevocationAndConflict(t *testing.T){
 for _,name:=range []string{"resolver","binding","emergency","emergency-change","approval","credential","stale-fence","conflict","revoked-key","stage","signer","mobile","skip","tenant"}{
  t.Run(name,func(t *testing.T){
   a,s,p,g,r:=rm06Fixture(t)
   switch name{
   case "resolver":s.unavailable=true
   case "binding":s.mismatch=true
   case "emergency":g.deny=true
   case "emergency-change":g.stopAfter=2
   case "approval":a.Evaluator.Approvals=stubApproval{false}
   case "credential":a.Evaluator.Credentials=stubEvidence{valid:false}
   case "stale-fence":f:=s.resolved.Fence;f.Sequence++;p.entries[f.Scope]=f
   case "conflict":f:=s.resolved.Fence;f.DependencyDigest=Digest([]byte("conflict"));p.entries[f.Scope]=f
   case "revoked-key":k:=a.Evaluator.Trust.Keys["manifest-key"];k.Revoked=true;a.Evaluator.Trust.Keys["manifest-key"]=k
   case "stage":a.Stages=rm06StageAuthority{true}
   case "signer":a.Signer=nil
   case "mobile":r.Entry="MOBILE_REPLAY"
   case "skip":r.Action="DELIVER";r.Stage="HANDOVER"
   case "tenant":r.TenantID=""
   }
   if _,e:=a.issue(context.Background(),r);e==nil{t.Fatalf("%s authorized",name)}
  })
 }
}
func TestRM06StagesAndIndependentSafety(t *testing.T){
 a,s,_,_,r:=rm06Fixture(t)
 for i,x:=range []struct{action,stage string;prior DOOBrStage;entry string}{
  {"APPROVE_ELIGIBILITY","ACCEPT","","API"},{"PICKUP","PICKUP",DOOBrAccept,"OPERATOR"},
  {"START_TRANSIT","DISPATCH",DOOBrPickup,"ALTERNATE_ENDPOINT"},{"DELIVER","HANDOVER",DOOBrDispatch,"API"},
 }{
  r.Action,r.Stage,r.Entry=x.action,x.stage,x.entry;s.priorStage=x.prior;r.ExpectedRevision=uint64(i+2);r.Challenge=c073Nonce()
  if _,e:=a.issue(context.Background(),r);e!=nil{t.Fatalf("%s %v",x.action,e)}
 }
 r.Action,r.Stage,r.Entry="FAIL_DELIVERY","RECOVERY","OPERATOR";s.phase="AT_DOOR";r.PriorReceiptDigest=strings.Repeat("a",64);r.Challenge=c073Nonce()
 if _,e:=a.issue(context.Background(),r);e!=nil{t.Fatal(e)}
 a.Safety=rm06SafetyAuthority{true}
 if _,e:=a.issue(context.Background(),r);e==nil{t.Fatal("independent safety denial bypassed")}
 a.Safety=rm06SafetyAuthority{};r.Action="RETURN";s.phase="AT_DOOR";s.halted=true
 if _,e:=a.issue(context.Background(),r);e==nil{t.Fatal("return before refusal/secure accepted")}
 s.phase="SECURED";r.Challenge=c073Nonce()
 if _,e:=a.issue(context.Background(),r);e!=nil{t.Fatal(e)}
}
