package complianceauth

import (
 "context"
 "crypto/ed25519"
 "testing"
 "time"
)

type r07CorrectionFixture struct{c072ApprovalProvider; denied,forged bool; calls int; revokeSecond bool}
func(p *r07CorrectionFixture)CorrectionApproval(_ context.Context,c R07CorrectionIntent)(R07CorrectionApproval,error){
 p.calls++;if p.denied||(p.revokeSecond&&p.calls>=2){return R07CorrectionApproval{},ErrUnauthorized}
 a:=R07CorrectionApproval{KeyID:"review",ReviewerID:"legal-reviewer",PublisherID:"publisher",IntentDigest:r07CorrectionDigest(c),Before:c.Plan.History.From,After:c.Plan.Next,ValidUntil:time.Now().UTC().Add(time.Minute)}
 raw,_:=r07CorrectionBytes(a);a.Signature=ed25519.Sign(p.key,raw);if p.forged{a.Signature[0]^=1};return a,nil
}
func TestR07DurableIndependentCorrection(t *testing.T){
 f:=c072Setup(t);ctx:=f.ctx;s:=f.a.Durable
 leader,e:=s.AcquireLeader(ctx,"ACTIVATION","r07-worker",5*time.Minute);if e!=nil{t.Fatal(e)}
 a:=f.activation(t,f.initial,"r07-correction")
 raw:=[]byte("private original correction evidence")
 plan,e:=PlanCorrection(a.Before,CorrectionCandidate{Target:a.After,SourceDigest:Digest([]byte("new source")),ReviewDigest:a.Signed.Manifest.ReviewDigest,LegalApprovalExpiresAt:a.After.ExpiresAt,ApprovedNow:true,CurrentLawVerified:true,ScopeVerified:true,ReviewerID:"legal-reviewer",PublisherID:"publisher",AuthorID:"author",Reason:"independent correction"},raw,time.Now().UTC());if e!=nil{t.Fatal(e)}
 a.Correction=&R07CorrectionIntent{Plan:plan,ErrorEvidence:raw}
 if !r07CorrectionValid(*a.Correction,a,time.Now().UTC()){t.Fatal("valid plan denied")}
 tampered:=*a.Correction;tampered.ErrorEvidence=[]byte("changed");if r07CorrectionValid(tampered,a,time.Now().UTC()){t.Fatal("error evidence substitution")}
 tampered=*a.Correction;tampered.Plan.History.ReviewDigest=Digest([]byte("wrong review"));if r07CorrectionValid(tampered,a,time.Now().UTC()){t.Fatal("review substitution")}
 if e=s.Enqueue(ctx,"r07-job","ACTIVATION",a,a.ScheduledAt,10);e!=nil{t.Fatal(e)};j,e:=s.Claim(ctx,leader,"ACTIVATION",time.Minute);if e!=nil{t.Fatal(e)}
 if s.Activate(ctx,leader,j,a,f.authority,f.control,f.public)==nil{t.Fatal("ordinary publication approval used for correction")}
 provider:=&r07CorrectionFixture{c072ApprovalProvider:f.authority.Provider.(c072ApprovalProvider),forged:true}
 authority:=f.authority;authority.Provider=provider
 if s.Activate(ctx,leader,j,a,authority,f.control,f.public)==nil{t.Fatal("forged correction")}
 provider.forged=false;provider.revokeSecond=true;provider.calls=0
 if s.Activate(ctx,leader,j,a,authority,f.control,f.public)==nil{t.Fatal("revocation at final correction fence ignored")}
 if current,e:=f.b.Durable.Load(ctx,a.Before.Scope);e!=nil||current!=a.Before{t.Fatal("denied correction changed publication",e)}
 provider.revokeSecond=false;provider.calls=0
 if e=s.Activate(ctx,leader,j,a,authority,f.control,f.public);e!=nil{t.Fatal("valid independently approved correction",e)}
 if current,e:=f.b.Durable.Load(ctx,a.After.Scope);e!=nil||current!=a.After{t.Fatal("correction not committed",e)}
 var stored string;if e=f.admin.QueryRowContext(ctx,"SELECT payload::text FROM public.compliance_durable_jobs WHERE id='r07-job'").Scan(&stored);e!=nil||len(stored)==0||containsR07(stored,string(raw)){t.Fatal("correction evidence not encrypted",e)}
 if e=s.Halt(ctx,f.scope,"operator");e!=nil{t.Fatal(e)}
 if s.Activate(ctx,leader,j,a,authority,f.control,f.public)==nil{t.Fatal("correction cleared emergency halt")}
}
func containsR07(s,sub string)bool{for i:=0;i+len(sub)<=len(s);i++{if s[i:i+len(sub)]==sub{return true}};return false}
func TestR07ManagedInventoryRollbackAndAlias(t *testing.T){
 f:=c073Setup(t);ctx:=context.Background()
 if _,_,e:=f.client.PublicationKey(ctx,"managed-1");e!=nil{t.Fatal(e)}
 f.mu.Lock();f.addSigning("managed-2");f.active="managed-2";f.generation=2;f.epoch=2;first:=f.signing["managed-1"];first.Compromised=true;f.signing["managed-1"]=first;f.mu.Unlock()
 if _,_,e:=f.client.PublicationKey(ctx,"managed-2");e!=nil{t.Fatal(e)}
 if _,_,e:=f.client.PublicationKey(ctx,"managed-1");e==nil{t.Fatal("compromised key")}
 f.mu.Lock();f.epoch=1;f.mu.Unlock()
 if _,_,e:=f.client.PublicationKey(ctx,"managed-2");e==nil{t.Fatal("same-generation epoch rollback")}
 f.mu.Lock();f.epoch=3;f.generation=3;first.Compromised=false;f.signing["managed-1"]=first;f.mu.Unlock()
 if _,_,e:=f.client.PublicationKey(ctx,"managed-1");e==nil{t.Fatal("compromise tombstone reset")}
 f.mu.Lock();delete(f.signing,"managed-1");alias:=first;alias.KeyID="alias";f.signing["alias"]=alias;f.mu.Unlock()
 if _,_,e:=f.client.PublicationKey(ctx,"managed-2");e==nil{t.Fatal("compromised public key reintroduced under alias")}
 f.mu.Lock();delete(f.signing,"alias");alias=f.signing["managed-2"];alias.KeyID="duplicate";f.signing["duplicate"]=alias;f.mu.Unlock()
 if _,_,e:=f.client.PublicationKey(ctx,"managed-2");e==nil{t.Fatal("duplicate current public key")}
 f.mu.Lock();delete(f.signing,"duplicate");f.mu.Unlock()
 if _,_,e:=f.client.PublicationKey(ctx,"managed-2");e!=nil{t.Fatal("valid inventory did not recover",e)}
}
