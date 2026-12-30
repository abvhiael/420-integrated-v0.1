package storage

import (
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
type CanonicalDerivativeRuntime struct {
 uploads *ScopedVideoUploads
 chain medianode.ChainAdapter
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
}

func NewCanonicalDerivativeRuntime(u *ScopedVideoUploads,chain medianode.ChainAdapter,operator [32]byte,cfg mediaprocessor.IsolatedConfig,scanner security.Scanner)(*CanonicalDerivativeRuntime,error){
 if u==nil||chain==nil||operator==([32]byte{})||u.Guard.Rights==nil{return nil,ErrAccessDenied}
 codec,err:=mediaprocessor.NewIsolatedExecutor(cfg,scanner)
 if err!=nil{return nil,err}
 // Keep upload records separate from codec staging and journals.
 rel,err:=filepath.Rel(u.Root,cfg.Root)
 if err!=nil||rel=="."||rel!=".."&&!strings.HasPrefix(rel,".."+string(os.PathSeparator)){return nil,ErrAccessDenied}
 return &CanonicalDerivativeRuntime{uploads:u,chain:chain,operator:operator,codec:codec,root:filepath.Clean(cfg.Root)},nil
}

func (r *CanonicalDerivativeRuntime) job(ctx context.Context,id [32]byte)(medianode.Job,error){
 if id==([32]byte{})||ctx.Err()!=nil{return medianode.Job{},ErrAccessDenied}
 j,err:=r.chain.RefreshJob(ctx,id)
 if err!=nil{return j,err}
 if j.ID!=id||j.OperatorID!=r.operator||j.Status!=medianode.JobRunning||j.FundedAmount==0||j.FundedAmount>j.MaxSpend||j.InputRef==([32]byte{})||!scopedWallet.MatchString(strings.ToLower(j.Requester))||j.Deadline.IsZero()||!time.Now().Before(j.Deadline){return j,ErrAccessDenied}
 if err=r.uploads.Provider.Reader.Backend.VerifyMediaChain(ctx,r.uploads.ChainID);err!=nil{return j,err}
 return j,nil
}

func (r *CanonicalDerivativeRuntime) source(ctx context.Context,j medianode.Job,read bool)(scopedRecord,[]byte,error){
 u:=r.uploads
 unlock,err:=u.lock(ctx)
 if err!=nil{return scopedRecord{},nil,err};defer unlock()
 rec,err:=u.load(hex.EncodeToString(j.InputRef[:]))
 if err!=nil{return rec,nil,err}
 if rec.View.State!="STORED"||!strings.EqualFold(rec.Wallet,j.Requester){return rec,nil,ErrAccessDenied}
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
