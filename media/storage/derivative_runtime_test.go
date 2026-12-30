//go:build ss07_canonical_fixture

package storage

import (
 "context"
 "encoding/hex"
 "errors"
 "os"
 "path/filepath"
 "strconv"
 "testing"
 "time"

 provider "github.com/420integrated/420-integrated/execution/storage"
 "github.com/420integrated/420-integrated/media/authority"
 medianode "github.com/420integrated/420-integrated/media/node"
 "github.com/420integrated/420-integrated/media/node/mediaprocessor"
 "github.com/420integrated/420-integrated/media/security"
)

type dt09FixtureChain struct{ job medianode.Job; submitted [32]byte; denyFunding bool; finalized bool; submits int; loseAck bool }
func(c *dt09FixtureChain) VerifyBoundJob(_ context.Context,j medianode.Job)error{if c.denyFunding||j.ID!=c.job.ID||j.FundedAmount!=c.job.FundedAmount{return ErrAccessDenied};return nil}
func(c *dt09FixtureChain) PendingJobs(context.Context)([]medianode.Job,error){return nil,nil}
func(c *dt09FixtureChain) AcceptJob(context.Context,[32]byte)error{return errors.New("unexpected accept")}
func(c *dt09FixtureChain) RefreshJob(_ context.Context,id [32]byte)(medianode.Job,error){if id!=c.job.ID{return medianode.Job{},ErrAccessDenied};return c.job,nil}
func(c *dt09FixtureChain) MarkRunning(context.Context,[32]byte)error{return errors.New("unexpected mark")}
func(c *dt09FixtureChain) CommitResult(_ context.Context,id,ref [32]byte)error{if id!=c.job.ID||ref==([32]byte{}){return ErrAccessDenied};c.submitted=ref;c.submits++;if c.loseAck{return errors.New("lost acknowledgement")};return nil}
func(c *dt09FixtureChain) ObserveResult(_ context.Context,id,ref [32]byte)(bool,error){if id!=c.job.ID{return false,ErrAccessDenied};if c.submitted!=([32]byte{})&&c.submitted!=ref{return false,ErrDependencyMismatch};return c.finalized&&c.submitted==ref,nil}
type dt09CleanScanner struct{}
func(dt09CleanScanner) Scan(_ context.Context,i security.Inspection)(security.ScanResult,error){if i.SizeBytes==0{return security.ScanResult{},security.ErrInvalidMedia};return security.ScanResult{Verdict:security.ScanClean,ScannerID:"qualified-fixture"},nil}

// Reuse the actual DT08 canonical provider fixture and its durable upload.
// The job state and Rights records here are explicit qualification fixtures.
func qualifyDT09CanonicalDerivatives(t *testing.T,u *ScopedVideoUploads,sourceID string,source *dt08Placement,add func(*dt08Placement),rights dt08Rights){
 t.Helper()
 image:=os.Getenv("DT09_CODEC_IMAGE");if image==""{t.Skip("requires immutable codec fixture")}
 root:=t.TempDir();if err:=os.Chmod(root,0700);err!=nil{t.Fatal(err)}
 cfg:=mediaprocessor.IsolatedConfig{Root:root,Image:image,User:strconv.Itoa(os.Getuid())+":"+strconv.Itoa(os.Getgid()),CPUs:1,Pids:64,MemoryBytes:512<<20,TempBytes:16<<20,MaxInputBytes:16<<20,MaxOutputBytes:16<<20,MaxMediaSeconds:30}
 chain:=&dt09FixtureChain{job:medianode.Job{ID:dt08word(9011),InputRef:word(sourceID),Requester:source.wallet,OperatorID:dt08word(9012),Status:medianode.JobRunning,MaxSpend:100,FundedAmount:100,Deadline:time.Now().Add(5*time.Minute)}}
 rt,err:=NewCanonicalDerivativeRuntime(u,chain,chain.job.OperatorID,cfg,dt09CleanScanner{},chain);if err!=nil{t.Fatal(err)}
 ctx,cancel:=context.WithTimeout(context.Background(),2*time.Minute);defer cancel()
 chain.job.FundedAmount=0
 if _,err=rt.Generate(ctx,chain.job.ID);err==nil{t.Fatal("unfunded source admitted")}
 chain.job.FundedAmount=100
 chain.denyFunding=true
 if _,err=rt.Generate(ctx,chain.job.ID);err==nil{t.Fatal("unverified Compute binding admitted")}
 chain.denyFunding=false
 chain.job.Requester=dt08wallet(dt08word(9999))
 if _,err=rt.Generate(ctx,chain.job.ID);err==nil{t.Fatal("foreign source admitted")}
 chain.job.Requester=source.wallet
 set,err:=rt.Generate(ctx,chain.job.ID);if err!=nil{t.Fatal(err)}
 if len(set.Items)!=3||set.SourceSHA256!=source.admission.Digest||chain.submitted!=([32]byte{}){t.Fatal("invalid staging receipt")}
 restored,err:=NewCanonicalDerivativeRuntime(u,chain,chain.job.OperatorID,cfg,dt09CleanScanner{},chain);if err!=nil{t.Fatal(err)}
 replay,err:=restored.Generate(ctx,chain.job.ID);if err!=nil||replay.EvidenceSHA256!=set.EvidenceSHA256{t.Fatal("restart receipt mismatch",err)}
 var plans []DerivativePlacement
 for i,item:=range set.Items{
  data,err:=os.ReadFile(item.Path);if err!=nil{t.Fatal(err)}
  p:=dt08new(5000+uint64(i)*100,data,time.Now())
  p.wallet=source.wallet;p.agreement[0]=source.agreement[0];p.manifest[0]=source.agreement[0]
  add(p)
  sid,rid:=word(p.admission.RightsSubject),word(p.admission.RightID)
  rights.subjects[sid]=authority.RightsSubject{Controller:p.wallet,ProvenanceHash:word(item.SHA256)}
  rights.rights[rid]=authority.Right{SubjectID:sid,Holder:p.wallet,Effective:true}
  plans=append(plans,DerivativePlacement{Kind:item.Kind,Placement:placement(scopedRecord{Admission:p.admission,Wallet:p.wallet}),Rights:authority.Binding{SubjectID:sid,RightID:rid,ProvenanceHash:word(item.SHA256)}})
 }
 invalid:=append([]DerivativePlacement(nil),plans...)
 invalid[0].Rights.ProvenanceHash=dt08word(99)
 if _,err=rt.CommitConfirmed(ctx,chain.job.ID,invalid);err==nil||chain.submitted!=([32]byte{}){t.Fatal("invalid provenance submitted")}
 // Revoked output rights must block all canonical result submission.
 rid:=plans[1].Rights.RightID;old:=rights.rights[rid];revoked:=old;revoked.Effective=false;rights.rights[rid]=revoked
 if _,err=rt.CommitConfirmed(ctx,chain.job.ID,plans);err==nil||chain.submitted!=([32]byte{}){t.Fatal("revoked rights submitted")}
 rights.rights[rid]=old
 chain.loseAck=true
 if _,err=restored.CommitConfirmed(ctx,chain.job.ID,plans);!errors.Is(err,ErrResultPending)||chain.submits!=1{t.Fatal("lost acknowledgement did not retain intent",err)}
 recovered,err:=NewCanonicalDerivativeRuntime(u,chain,chain.job.OperatorID,cfg,dt09CleanScanner{},chain);if err!=nil{t.Fatal(err)}
 if _,err=recovered.CommitConfirmed(ctx,chain.job.ID,plans);!errors.Is(err,ErrResultPending)||chain.submits!=1{t.Fatal("ambiguous submission repeated",err)}
 chain.finalized=true
 chain.job.Status=medianode.JobResultCommitted
 result,err:=recovered.CommitConfirmed(ctx,chain.job.ID,plans);if err!=nil{t.Fatal(err)}
 if _,err=recovered.CommitConfirmed(ctx,chain.job.ID,plans);err!=nil||chain.submits!=1{t.Fatal("confirmed replay resubmitted",err)}
 if _,err=recovered.CommitConfirmed(ctx,chain.job.ID,invalid);err==nil{t.Fatal("altered replay admitted")}
 chain.job.Status=medianode.JobRunning
 if result.OutputRef==([32]byte{})||result.OutputRef!=chain.submitted||hex.EncodeToString(result.EvidenceHash[:])!=set.EvidenceSHA256{t.Fatal("canonical result mismatch")}
 again,err:=rt.CommitArtifacts(ctx,chain.job.ID,plans);if err!=nil||again.OutputRef!=result.OutputRef{t.Fatal("duplicate output",err)}
 // Verify actual provider readback from every canonical placement.
 for i,p:=range plans{
  data,_,err:=u.Provider.ReadStored(ctx,p.Placement);if err!=nil||uint64(len(data))!=set.Items[i].Size{t.Fatal("provider readback",err)}
 }
 // Tampering with a staged artifact after a successful receipt cannot
 // produce a second admitted result.
 if err=os.WriteFile(filepath.Clean(set.Items[0].Path),[]byte("changed"),0600);err!=nil{t.Fatal(err)}
 if _,err=rt.CommitArtifacts(ctx,chain.job.ID,plans);err==nil{t.Fatal("changed artifact admitted")}
}

var _ = provider.MediaPlacement{}
