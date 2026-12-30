package storage

import (
 "bytes"
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "errors"
 "io"
 "os"
 "path/filepath"
 "strings"
 "syscall"
 "time"

 provider "github.com/420integrated/420-integrated/execution/storage"
 "github.com/420integrated/420-integrated/media/authority"
 medianode "github.com/420integrated/420-integrated/media/node"
 "github.com/420integrated/420-integrated/media/node/mediaprocessor"
 "github.com/420integrated/420-integrated/media/security"
)

// CanonicalDerivativeRuntime is a trusted Media-owner composition, not a
// browser API. It reads the current Media job and the existing canonical
// upload/placement and Rights authority. It never signs as a requester,
// creates reservations, publishes an asset, or asserts Compute settlement.
type ComputeBindingVerifier interface {
 VerifyBoundJob(context.Context,medianode.Job)error
}

type CanonicalDerivativeRuntime struct {
 uploads *ScopedVideoUploads
 chain medianode.ChainAdapter
 funding ComputeBindingVerifier
 operator [32]byte
 codec *mediaprocessor.IsolatedExecutor
 root string
}

type DerivativePlacement struct {
 Kind string
 Placement provider.MediaPlacement
 Rights authority.Binding
}

type derivativeJournal struct {
 JobID, InputRef [32]byte
 Requester string
 Set mediaprocessor.DerivativeSet
 OutputRef [32]byte
 Placements []DerivativePlacement
 SubmissionAttempted bool
}

func NewCanonicalDerivativeRuntime(u *ScopedVideoUploads,chain medianode.ChainAdapter,operator [32]byte,cfg mediaprocessor.IsolatedConfig,scanner security.Scanner,funding ComputeBindingVerifier)(*CanonicalDerivativeRuntime,error){
 if u==nil||chain==nil||operator==([32]byte{})||u.Guard.Rights==nil||funding==nil{return nil,ErrAccessDenied}
 codec,err:=mediaprocessor.NewIsolatedExecutor(cfg,scanner)
 if err!=nil{return nil,err}
 // Keep upload records separate from codec staging and journals.
 rel,err:=filepath.Rel(u.Root,cfg.Root)
 if err!=nil||rel=="."||rel!=".."&&!strings.HasPrefix(rel,".."+string(os.PathSeparator)){return nil,ErrAccessDenied}
 reverse,err:=filepath.Rel(cfg.Root,u.Root)
 if err!=nil||reverse=="."||reverse!=".."&&!strings.HasPrefix(reverse,".."+string(os.PathSeparator)){return nil,ErrAccessDenied}
 return &CanonicalDerivativeRuntime{uploads:u,chain:chain,funding:funding,operator:operator,codec:codec,root:filepath.Clean(cfg.Root)},nil
}

func (r *CanonicalDerivativeRuntime) job(ctx context.Context,id [32]byte)(medianode.Job,error){
 if id==([32]byte{})||ctx.Err()!=nil{return medianode.Job{},ErrAccessDenied}
 j,err:=r.chain.RefreshJob(ctx,id)
 if err!=nil{return j,err}
 if j.ID!=id||j.OperatorID!=r.operator||j.Status!=medianode.JobRunning||j.FundedAmount==0||j.FundedAmount>j.MaxSpend||j.InputRef==([32]byte{})||!scopedWallet.MatchString(strings.ToLower(j.Requester))||j.Deadline.IsZero()||!time.Now().Before(j.Deadline){return j,ErrAccessDenied}
 if err=r.uploads.Provider.Reader.Backend.VerifyMediaChain(ctx,r.uploads.ChainID);err!=nil{return j,err}
 if err=r.funding.VerifyBoundJob(ctx,j);err!=nil{return j,err}
 return j,nil
}

func (r *CanonicalDerivativeRuntime) source(ctx context.Context,j medianode.Job,read bool)(scopedRecord,[]byte,error){
 u:=r.uploads
 unlock,err:=u.lock(ctx)
 if err!=nil{return scopedRecord{},nil,err};defer unlock()
 rec,err:=u.load(hex.EncodeToString(j.InputRef[:]))
 if err!=nil{return rec,nil,err}
 if rec.View.State!="STORED"||!rec.Deletion.RequestedAt.IsZero()||caseRestricted(rec.Cases)||!strings.EqualFold(rec.Wallet,j.Requester){return rec,nil,ErrAccessDenied}
 if _,err=u.verify(ctx,rec);err!=nil{return rec,nil,err}
 if !read{return rec,nil,nil}
 data,ev,err:=u.Provider.ReadStored(ctx,placement(rec))
 if err!=nil{return rec,nil,err}
 if ev.DataShards!=1||ev.TotalShards!=1||ev.ObjectSize!=rec.Admission.Size||ev.ObjectRoot!="0x"+rec.Admission.Digest||uint64(len(data))!=rec.Admission.Size{return rec,nil,ErrDependencyMismatch}
 sum:=sha256.Sum256(data)
 if hex.EncodeToString(sum[:])!=rec.Admission.Digest{return rec,nil,ErrDependencyMismatch}
 if _,err=u.verify(ctx,rec);err!=nil{return rec,nil,err}
 return rec,data,nil
}

func (r *CanonicalDerivativeRuntime) lock(id [32]byte)(func(),error){
 f,err:=os.OpenFile(filepath.Join(r.root,"job-"+hex.EncodeToString(id[:])+".lock"),os.O_CREATE|os.O_RDWR,0600)
 if err!=nil{return nil,err}
 if err=syscall.Flock(int(f.Fd()),syscall.LOCK_EX|syscall.LOCK_NB);err!=nil{_ = f.Close();return nil,err}
 return func(){_ = syscall.Flock(int(f.Fd()),syscall.LOCK_UN);_ = f.Close()},nil
}
func (r *CanonicalDerivativeRuntime) path(id [32]byte)string{return filepath.Join(r.root,"job-"+hex.EncodeToString(id[:])+".json")}
func (r *CanonicalDerivativeRuntime) load(id [32]byte)(derivativeJournal,error){
 var j derivativeJournal
 st,err:=os.Lstat(r.path(id))
 if err!=nil{return j,err}
 if !st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()>65536{return j,ErrDependencyMismatch}
 f,err:=os.Open(r.path(id));if err!=nil{return j,err};defer f.Close()
 d:=json.NewDecoder(io.LimitReader(f,65537));d.DisallowUnknownFields()
 if err=d.Decode(&j);err!=nil||j.JobID!=id{return derivativeJournal{},ErrDependencyMismatch}
 var extra any;if d.Decode(&extra)!=io.EOF{return derivativeJournal{},ErrDependencyMismatch}
 return j,nil
}
func (r *CanonicalDerivativeRuntime) save(j derivativeJournal)error{
 b,err:=json.Marshal(j);if err!=nil||len(b)>65536{return ErrDependencyMismatch}
 f,err:=os.CreateTemp(r.root,".processing-");if err!=nil{return err};defer os.Remove(f.Name())
 if _,err=f.Write(b);err!=nil{_ = f.Close();return err}
 if err=f.Sync();err!=nil{_ = f.Close();return err}
 if err=f.Close();err!=nil{return err}
 if err=os.Rename(f.Name(),r.path(j.JobID));err!=nil{return err}
 return syncDir(r.root)
}
func (r *CanonicalDerivativeRuntime) bytes(item mediaprocessor.Derivative)([]byte,error){
 if item.Size==0||item.Size>16<<20||!scopedID.MatchString(item.SHA256){return nil,ErrDependencyMismatch}
 rel,err:=filepath.Rel(r.root,item.Path)
 if err!=nil||rel=="."||rel==".."||strings.HasPrefix(rel,".."+string(os.PathSeparator)){return nil,ErrDependencyMismatch}
 actual,err:=filepath.EvalSymlinks(item.Path)
 if err!=nil||actual!=item.Path{return nil,ErrDependencyMismatch}
 st,err:=os.Lstat(item.Path)
 if err!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()!=int64(item.Size){return nil,ErrDependencyMismatch}
 f,err:=os.Open(item.Path);if err!=nil{return nil,err};defer f.Close()
 opened,err:=f.Stat();if err!=nil||!os.SameFile(st,opened){return nil,ErrDependencyMismatch}
 b,err:=io.ReadAll(io.LimitReader(f,int64(item.Size)+1))
 sum:=sha256.Sum256(b)
 if err!=nil||uint64(len(b))!=item.Size||hex.EncodeToString(sum[:])!=item.SHA256{return nil,ErrDependencyMismatch}
 return b,nil
}
func (r *CanonicalDerivativeRuntime) validate(j medianode.Job,rec scopedRecord,s derivativeJournal)error{
 if s.JobID!=j.ID||s.InputRef!=j.InputRef||!strings.EqualFold(s.Requester,j.Requester)||s.Set.SourceSHA256!=rec.Admission.Digest||!scopedID.MatchString(s.Set.EvidenceSHA256)||len(s.Set.Items)!=3{return ErrDependencyMismatch}
 for i,kind:=range []string{"thumbnail","poster","preview"}{
  if s.Set.Items[i].Kind!=kind{return ErrDependencyMismatch}
  if _,err:=r.bytes(s.Set.Items[i]);err!=nil{return err}
 }
 return nil
}

// Generate retrieves exact owner-authorized source bytes, generates private
// artifacts, and durably records the local result. No result reference is
// returned to the chain from this stage.
func (r *CanonicalDerivativeRuntime) Generate(parent context.Context,id [32]byte)(mediaprocessor.DerivativeSet,error){
 var zero mediaprocessor.DerivativeSet
 j,err:=r.job(parent,id);if err!=nil{return zero,err}
 ctx,cancel:=context.WithDeadline(parent,j.Deadline);defer cancel()
 unlock,err:=r.lock(id);if err!=nil{return zero,err};defer unlock()
 rec,data,err:=r.source(ctx,j,true);if err!=nil{return zero,err}
 if saved,x:=r.load(id);x==nil{
  if err=r.validate(j,rec,saved);err!=nil{return zero,err}
  return saved.Set,nil
 }else if !errors.Is(x,os.ErrNotExist){return zero,x}
 f,err:=os.CreateTemp(r.root,"source-");if err!=nil{return zero,err}
 defer os.Remove(f.Name())
 if _,err=f.Write(data);err!=nil{_ = f.Close();return zero,err}
 if err=f.Close();err!=nil{return zero,err}
 set,err:=r.codec.GenerateDerivatives(ctx,f.Name());if err!=nil{return zero,err}
 keep:=false;defer func(){if !keep{_ = os.RemoveAll(set.Directory)}}()
 current,err:=r.job(ctx,id);if err!=nil{return zero,err}
 if current.InputRef!=j.InputRef||current.Requester!=j.Requester{return zero,ErrDependencyMismatch}
 if _,_,err=r.source(ctx,current,false);err!=nil{return zero,err}
 journal:=derivativeJournal{JobID:id,InputRef:j.InputRef,Requester:j.Requester,Set:set}
 if err=r.validate(current,rec,journal);err!=nil{return zero,err}
 if ctx.Err()!=nil{return zero,ctx.Err()}
 if err=r.save(journal);err!=nil{return zero,err}
 keep=true
 return set,nil
}

// CommitArtifacts verifies the exact three pre-existing owner-authorized
// placements. The journal binds one immutable placement set before any
// external storage operation; replay uses the same provider idempotency keys.
// The returned reference is private processing evidence, not public readiness.
func (r *CanonicalDerivativeRuntime) CommitArtifacts(parent context.Context,id [32]byte,placements []DerivativePlacement)(medianode.Result,error){
 var zero medianode.Result
 started:=time.Now()
 j,err:=r.job(parent,id);if err!=nil{return zero,err}
 ctx,cancel:=context.WithDeadline(parent,j.Deadline);defer cancel()
 unlock,err:=r.lock(id);if err!=nil{return zero,err};defer unlock()
 rec,_,err:=r.source(ctx,j,false);if err!=nil{return zero,err}
 saved,err:=r.load(id);if err!=nil{return zero,err}
 if err=r.validate(j,rec,saved);err!=nil{return zero,err}
 if len(placements)!=3{return zero,ErrDependencyMismatch}
 // Copy the caller's slice; no subsequent changes may alter the plan.
 placements=append([]DerivativePlacement(nil),placements...)
 if len(saved.Placements)!=0{
  a,_:=json.Marshal(saved.Placements);b,_:=json.Marshal(placements)
  if !bytes.Equal(a,b){return zero,ErrDependencyMismatch}
 }
 // Validate every placement and right before any provider mutation.
 for i,p:=range placements{
  item:=saved.Set.Items[i]
  if p.Kind!=item.Kind||!strings.EqualFold(p.Placement.Consumer,j.Requester)||p.Placement.Object.ShardIndex!=0||p.Placement.Object.ShardRoot!=item.SHA256||p.Placement.Object.SizeBytes!=item.Size||hex.EncodeToString(p.Rights.ProvenanceHash[:])!=item.SHA256||p.Placement.Object.ObjectID==rec.Admission.ObjectID||p.Placement.Object.CommitmentID==rec.Admission.CommitmentID{return zero,ErrDependencyMismatch}
  for k:=0;k<i;k++{if p.Placement.Object.ObjectID==placements[k].Placement.Object.ObjectID||p.Placement.Object.CommitmentID==placements[k].Placement.Object.CommitmentID{return zero,ErrDependencyMismatch}}
  if err=r.checkPlacement(ctx,j,p);err!=nil{return zero,err}
 }
 if len(saved.Placements)==0{
  saved.Placements=placements
  if err=r.save(saved);err!=nil{return zero,err}
 }
 for i,p:=range placements{
  current,x:=r.job(ctx,id);if x!=nil{return zero,x}
  if current.InputRef!=j.InputRef||current.Requester!=j.Requester{return zero,ErrDependencyMismatch}
  if _,_,x=r.source(ctx,current,false);x!=nil{return zero,x}
  if x=r.checkPlacement(ctx,current,p);x!=nil{return zero,x}
  body,x:=r.bytes(saved.Set.Items[i]);if x!=nil{return zero,x}
  if saved.OutputRef==([32]byte{}){
   idem:=hashID("420/MEDIA/DERIVATIVE/INGEST/V1",id,p.Kind,p.Placement.Object.CommitmentID)
   plan,x:=r.uploads.Provider.Prepare(ctx,p.Placement,idem);if x!=nil{return zero,x}
   if _,x=r.uploads.Provider.Ingest(ctx,p.Placement,plan,bytes.NewReader(body));x!=nil{return zero,x}
  }
  readback,ev,x:=r.uploads.Provider.ReadStored(ctx,p.Placement)
  if x!=nil{return zero,x}
  if !bytes.Equal(readback,body)||!wholeDerivative(p,ev){return zero,ErrDependencyMismatch}
 }
 current,err:=r.job(ctx,id);if err!=nil{return zero,err}
 if current.InputRef!=j.InputRef||current.Requester!=j.Requester{return zero,ErrDependencyMismatch}
 if _,_,err=r.source(ctx,current,false);err!=nil{return zero,err}
 for _,p:=range placements{if err=r.checkPlacement(ctx,current,p);err!=nil{return zero,err}}
 evidence:=word(saved.Set.EvidenceSHA256)
 if evidence==([32]byte{}){return zero,ErrDependencyMismatch}
 // Bind the result reference to the exact job, source, portable local
 // processing evidence, canonical output placements and Rights records.
 raw,err:=json.Marshal(struct{
  Domain string
  Job,Input [32]byte
  Requester,Source,Evidence string
  Placements []DerivativePlacement
 }{"420/MEDIA/CANONICAL-DERIVATIVES/V1",id,j.InputRef,j.Requester,saved.Set.SourceSHA256,saved.Set.EvidenceSHA256,placements})
 if err!=nil{return zero,err}
 ref:=sha256.Sum256(raw)
 if saved.OutputRef!=([32]byte{})&&saved.OutputRef!=ref{return zero,ErrDependencyMismatch}
 if ctx.Err()!=nil{return zero,ctx.Err()}
 saved.OutputRef=ref
 if err=r.save(saved);err!=nil{return zero,err}
 return medianode.Result{OutputRef:ref,EvidenceHash:evidence,StartedAt:started,FinishedAt:time.Now()},nil
}
func wholeDerivative(p DerivativePlacement,ev provider.MediaPlacementEvidence)bool{
 now:=time.Now()
 return ev.DataShards==1&&ev.TotalShards==1&&ev.ObjectSize==p.Placement.Object.SizeBytes&&ev.ObjectRoot=="0x"+p.Placement.Object.ShardRoot&&ev.Assignment.Active&&!ev.Assignment.StartTime.After(now)&&ev.Assignment.EndTime.After(now)
}
func (r *CanonicalDerivativeRuntime) checkPlacement(ctx context.Context,j medianode.Job,p DerivativePlacement)error{
 if ctx.Err()!=nil{return ctx.Err()}
 if !strings.EqualFold(p.Placement.Consumer,j.Requester){return ErrAccessDenied}
 if err:=r.uploads.Guard.AuthorizePublication(ctx,authority.Actor{Wallet:j.Requester},p.Rights);err!=nil{return err}
 ev,err:=r.uploads.Provider.Reader.VerifyMediaPlacement(ctx,p.Placement,false)
 if err!=nil{return err}
 if !wholeDerivative(p,ev){return ErrCanonicalNotReady}
 return nil
}

// CommitResult is the explicit owner-side entrypoint for the canonical
// Media market. It refuses to submit a result until every output is verified.
func (r *CanonicalDerivativeRuntime) CommitResult(ctx context.Context,id [32]byte,placements []DerivativePlacement)(medianode.Result,error){
 result,err:=r.CommitArtifacts(ctx,id,placements)
 if err!=nil{return medianode.Result{},err}
 j,err:=r.job(ctx,id)
 if err!=nil{return medianode.Result{},err}
 if _,_,err=r.source(ctx,j,false);err!=nil{return medianode.Result{},err}
 for _,p:=range placements{if err=r.checkPlacement(ctx,j,p);err!=nil{return medianode.Result{},err}}
 if err=ctx.Err();err!=nil{return medianode.Result{},err}
 if err=r.chain.CommitResult(ctx,id,result.OutputRef);err!=nil{return medianode.Result{},err}
 // The chain adapter submits the transaction; confirmation remains
 // separate and must be observed from the canonical market.
 return result,nil
}

// CommitConfirmed is the executable worker's result boundary. The immutable
// result journal is written before the one permitted submission. Any lost
// acknowledgement or process interruption thereafter requires observation,
// not blind resubmission. Only finalized exact-output state counts as success.
var ErrResultPending = errors.New("420media: result submission requires canonical reconciliation")

func (r *CanonicalDerivativeRuntime) CommitConfirmed(ctx context.Context,id [32]byte,placements []DerivativePlacement)(medianode.Result,error){
 var zero medianode.Result
 observer,ok:=r.chain.(interface{ObserveResult(context.Context,[32]byte,[32]byte)(bool,error)})
 if !ok{return zero,ErrResultPending}
 // Reconcile an already-recorded intent before attempting any new custody.
 reconcile:=func()(medianode.Result,bool,error){
  unlock,err:=r.lock(id);if err!=nil{return zero,true,err};defer unlock()
  j,err:=r.load(id);if errors.Is(err,os.ErrNotExist){return zero,false,nil};if err!=nil{return zero,true,err}
  if !j.SubmissionAttempted{return zero,false,nil}
  a,_:=json.Marshal(j.Placements);b,_:=json.Marshal(placements)
  if !bytes.Equal(a,b)||j.OutputRef==([32]byte{}){return zero,true,ErrDependencyMismatch}
  if err=r.uploads.Provider.Reader.Backend.VerifyMediaChain(ctx,r.uploads.ChainID);err!=nil{return zero,true,err}
  confirmed,err:=observer.ObserveResult(ctx,id,j.OutputRef)
  if err!=nil{return zero,true,err}
  if !confirmed{return zero,true,ErrResultPending}
  return medianode.Result{OutputRef:j.OutputRef,EvidenceHash:word(j.Set.EvidenceSHA256),FinishedAt:time.Now()},true,nil
 }
 if result,done,err:=reconcile();done{return result,err}
 result,err:=r.CommitArtifacts(ctx,id,placements);if err!=nil{return zero,err}
 unlock,err:=r.lock(id);if err!=nil{return zero,err};defer unlock()
 saved,err:=r.load(id);if err!=nil{return zero,err}
 a,_:=json.Marshal(saved.Placements);b,_:=json.Marshal(placements)
 if !bytes.Equal(a,b)||saved.OutputRef!=result.OutputRef{return zero,ErrDependencyMismatch}
 if saved.SubmissionAttempted{return zero,ErrResultPending}
 j,err:=r.job(ctx,id);if err!=nil{return zero,err}
 if j.InputRef!=saved.InputRef||!strings.EqualFold(j.Requester,saved.Requester){return zero,ErrDependencyMismatch}
 if _,_,err=r.source(ctx,j,false);err!=nil{return zero,err}
 for _,p:=range placements{if err=r.checkPlacement(ctx,j,p);err!=nil{return zero,err}}
 if err=ctx.Err();err!=nil{return zero,err}
 saved.SubmissionAttempted=true
 if err=r.save(saved);err!=nil{return zero,err}
 // Even if the signer returns an error, the transaction could have reached
 // the network. Read the canonical result once, and retain the intent.
 _ = r.chain.CommitResult(ctx,id,result.OutputRef)
 confirmed,err:=observer.ObserveResult(ctx,id,result.OutputRef)
 if err!=nil{return zero,err}
 if !confirmed{return zero,ErrResultPending}
 return result,nil
}
