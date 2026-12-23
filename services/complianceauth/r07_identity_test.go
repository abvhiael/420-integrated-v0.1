package complianceauth

import (
 "testing"
 "time"
)

func TestR07IdentityAssuranceAndSeparation(t *testing.T){
 now:=time.Now().UTC();scope:=C064AuthorScope{"tenant-a","delivery","BC"}
 for _,role:=range []string{"author","reviewer","approver","publisher","operator","auditor"}{
  t.Run(role,func(t *testing.T){
   q:=r07IdentityRequest{Role:role,SubjectID:"subject-a",SessionID:"session-a",Purpose:"private-session",Binding:Digest([]byte("exact"))}
   p:=r07IdentityProof{Scope:scope,Environment:"production",SubjectID:q.SubjectID,SessionID:q.SessionID,Role:role,Purpose:q.Purpose,Binding:q.Binding,Roles:[]string{role},IssuedAt:now.Add(-time.Second),ExpiresAt:now.Add(20*time.Second),SessionIssuedAt:now.Add(-time.Minute),SessionExpiresAt:now.Add(time.Minute),AuthenticatedAt:now.Add(-time.Minute),MFAAt:now.Add(-time.Minute),DeviceVerifiedAt:now.Add(-time.Second),MandateExpiresAt:now.Add(time.Hour),DeviceTrusted:true,DeviceID:"device-a"}
   if !r07ProofValid(p,q,scope,"production",now){t.Fatal("valid role denied")}
   cases:=map[string]func(*r07IdentityProof){"conflicting-role":func(p *r07IdentityProof){p.Roles=[]string{role,"administrator"}},"wallet":func(p *r07IdentityProof){p.Roles=[]string{"wallet"}},"ai":func(p *r07IdentityProof){p.Roles=[]string{"ai"}},"governance":func(p *r07IdentityProof){p.Roles=[]string{"governance"}},"device":func(p *r07IdentityProof){p.DeviceTrusted=false},"stale-device":func(p *r07IdentityProof){p.DeviceVerifiedAt=now.Add(-5*time.Minute)},"missing-mfa":func(p *r07IdentityProof){p.MFAAt=time.Time{}},"stale-mfa":func(p *r07IdentityProof){p.MFAAt=now.Add(-5*time.Minute)},"revoked":func(p *r07IdentityProof){p.Revoked=true},"expired":func(p *r07IdentityProof){p.SessionExpiresAt=now},"wrong-environment":func(p *r07IdentityProof){p.Environment="testnet"},"wrong-scope":func(p *r07IdentityProof){p.Scope.Tenant="other"},"wrong-session":func(p *r07IdentityProof){p.SessionID="other"},"wrong-binding":func(p *r07IdentityProof){p.Binding=Digest(nil)},"expired-mandate":func(p *r07IdentityProof){p.MandateExpiresAt=now},"expired-proof":func(p *r07IdentityProof){p.ExpiresAt=now}}
   for label,change:=range cases{t.Run(label,func(t *testing.T){v:=p;change(&v);if r07ProofValid(v,q,scope,"production",now){t.Fatal("invalid assurance accepted")}})}
   if role=="reviewer"{q.PolicyDigest=Digest([]byte("policy"));q.AuthorID="author-a";p.PolicyDigest=q.PolicyDigest;p.AuthorID=q.AuthorID;p.DelegatedBy="mandate-a";if !r07ProofValid(p,q,scope,"production",now){t.Fatal("valid mandate denied")};p.DelegatedBy=p.AuthorID;if r07ProofValid(p,q,scope,"production",now){t.Fatal("author delegation accepted")}}
  })
 }
 a:=PublicationApproval{ReviewerID:"reviewer-a",PublisherID:"publisher-a"}
 r:=r07IdentityProof{SubjectID:a.ReviewerID,AuthorID:"author-a",SessionID:"review-a",DelegatedBy:"mandate-a"};p:=r07IdentityProof{SubjectID:a.PublisherID,AuthorID:"author-a",SessionID:"publish-a",DelegatedBy:"mandate-b"}
 if !r07PublicationPairValid(a,r,p){t.Fatal("independent publication denied")}
 p.AuthorID=a.PublisherID;if r07PublicationPairValid(a,r,p){t.Fatal("self publication accepted")};p.AuthorID=r.AuthorID;p.DelegatedBy=r.SubjectID;if r07PublicationPairValid(a,r,p){t.Fatal("conflicting delegation accepted")}
}
