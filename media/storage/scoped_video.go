package storage

import (
 "bytes"
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "regexp"
 "strings"
 "syscall"
 "time"

 provider "github.com/420integrated/420-integrated/execution/storage"
 "github.com/420integrated/420-integrated/media/api"
 "github.com/420integrated/420-integrated/media/authority"
)

const scopedLease = 15*time.Minute
const scopedMaxActiveBytes = 256 << 20
const scopedMaxRecords = 4096
var scopedID=regexp.MustCompile("^[0-9a-f]{64}$")
var scopedWord=regexp.MustCompile("^0x[0-9a-f]{64}$")
var scopedWallet=regexp.MustCompile("^0x[0-9a-f]{40}$")
type scopedError struct{ code api.ErrorCode }
func(e scopedError) Error()string{return "scoped upload "+string(e.code)}
func(e scopedError) APIErrorCode()api.ErrorCode{return e.code}
func denied()error{return scopedError{api.CodeForbidden}}
func invalid()error{return scopedError{api.CodeInvalidRequest}}
func conflict()error{return scopedError{api.CodeConflict}}
func unavailable()error{return scopedError{api.CodeUnavailable}}

// The production adapter is the actual canonical provider and Rights guard.
// No local capacity ledger or synthesized agreement is accepted as authority.
type ScopedVideoUploads struct{
 Root string
 ChainID uint64
 Network string
 Provider provider.MediaProvider
 Guard authority.Guard
 RetirementRuntime *provider.Runtime
 publication *VideoPublication
 placementRetirer PlacementRetirer
}
type scopedRecord struct{
 View api.UploadView
 Admission api.UploadAdmission
 Wallet string
 Chain uint64
 Network string
 Plan provider.DeveloperUploadPlan
 Publication videoPublicationRecord
 Cases []api.CaseEvent `json:",omitempty"`
 Deletion deletionRecord `json:",omitempty"`
}
func NewScopedVideoUploads(root string,chain uint64,network string,p provider.MediaProvider,g authority.Guard,retire *provider.Runtime)(*ScopedVideoUploads,error){
 if !filepath.IsAbs(root)||chain==0||network==""||g.Rights==nil{return nil,unavailable()}
 st,e:=os.Lstat(root);if e!=nil||!st.IsDir()||st.Mode().Perm()&0077!=0{return nil,unavailable()}
 return &ScopedVideoUploads{Root:root,ChainID:chain,Network:network,Provider:p,Guard:g,RetirementRuntime:retire},nil
}
// Explicit server composition: no insecure default, no browser provisioning.
func ConfigureScopedVideoUploads(s *api.Server,root string,p provider.MediaProvider,g authority.Guard,retire *provider.Runtime)(*ScopedVideoUploads,error){
 if s==nil||s.Security==nil{return nil,unavailable()}
 u,e:=NewScopedVideoUploads(root,s.Security.ExpectedChainID,s.Security.ExpectedNetwork,p,g,retire);if e!=nil{return nil,e}
 if e=s.ConfigureScopedUploads(u);e!=nil{return nil,e};return u,nil
}
func (u *ScopedVideoUploads) lock(ctx context.Context)(func(),error){
 if ctx.Err()!=nil{return nil,ctx.Err()}
 f,e:=os.OpenFile(filepath.Join(u.Root,".lock"),os.O_CREATE|os.O_RDWR,0600);if e!=nil{return nil,unavailable()}
 // Across workers and process restarts, prevent conflicting chunk offsets,
 // publication and cleanup. A crash automatically releases the OS lock.
 if e=syscall.Flock(int(f.Fd()),syscall.LOCK_EX|syscall.LOCK_NB);e!=nil{f.Close();return nil,unavailable()}
 return func(){syscall.Flock(int(f.Fd()),syscall.LOCK_UN);f.Close()},nil
}
func (u *ScopedVideoUploads) path(id,ext string)string{return filepath.Join(u.Root,id+ext)}
func syncDir(root string)error{f,e:=os.Open(root);if e!=nil{return e};defer f.Close();return f.Sync()}
func (u *ScopedVideoUploads) save(r scopedRecord)error{
 b,e:=json.Marshal(r);if e!=nil||len(b)>131072{return unavailable()}
 f,e:=os.CreateTemp(u.Root,".journal-");if e!=nil{return unavailable()};defer os.Remove(f.Name())
 if _,e=f.Write(b);e!=nil{f.Close();return unavailable()};if e=f.Sync();e!=nil{f.Close();return unavailable()};if e=f.Close();e!=nil{return unavailable()}
 if e=os.Rename(f.Name(),u.path(r.View.ID,".json"));e!=nil{return unavailable()};if e=syncDir(u.Root);e!=nil{return unavailable()};return nil
}
func (u *ScopedVideoUploads) load(id string)(scopedRecord,error){
 var r scopedRecord
 if !scopedID.MatchString(id){return r,invalid()}
 path:=u.path(id,".json");st,e:=os.Lstat(path)
 if errors.Is(e,os.ErrNotExist){return r,scopedError{api.CodeNotFound}}
 if e!=nil||!st.Mode().IsRegular()||st.Size()>131072||st.Mode().Perm()&0077!=0{return r,unavailable()}
 f,e:=os.Open(path);if e!=nil{return r,unavailable()};defer f.Close()
 d:=json.NewDecoder(io.LimitReader(f,131073));d.DisallowUnknownFields()
 if e=d.Decode(&r);e!=nil||r.View.ID!=id||r.View.Offset>r.View.Size||r.View.Size!=r.Admission.Size||r.View.ChunkBytes!=api.UploadChunkBytes{return scopedRecord{},unavailable()}
 var extra any;if d.Decode(&extra)!=io.EOF||!validCaseJournal(r.Cases)||!validDeletionRecord(r){return scopedRecord{},unavailable()}
 return r,nil
}
func validAdmission(a api.UploadAdmission)bool{
 for _,s:=range []string{a.ObjectID,a.ManifestID,a.AgreementID,a.ReservationID,a.CommitmentID,a.NodeID,a.RightsSubject,a.RightID}{if !scopedWord.MatchString(s)||s=="0x"+strings.Repeat("0",64){return false}}
 return scopedID.MatchString(a.Digest)&&a.Size>0&&a.Size<=api.UploadMaxBytes&&(a.Mime=="video/mp4"||a.Mime=="video/webm")&&(a.Visibility=="PRIVATE"||a.Visibility=="PUBLIC"||a.Visibility=="UNLISTED")
}
func hashID(fields ...any)string{b,_:=json.Marshal(fields);sum:=sha256.Sum256(b);return hex.EncodeToString(sum[:])}
func placement(r scopedRecord)provider.MediaPlacement{
 a:=r.Admission
 return provider.MediaPlacement{Consumer:r.Wallet,NodeID:a.NodeID,Object:provider.DeveloperObjectRef{ObjectID:a.ObjectID,ManifestID:a.ManifestID,ShardIndex:0,ShardRoot:a.Digest,SizeBytes:a.Size,CommitmentID:a.CommitmentID},Preconditions:provider.DeveloperUploadPreconditions{AgreementID:a.AgreementID,CapacityReservationID:a.ReservationID,CommitmentID:a.CommitmentID}}
}
func word(s string)[32]byte{var out [32]byte;b,_:=hex.DecodeString(strings.TrimPrefix(s,"0x"));copy(out[:],b);return out}
func (u *ScopedVideoUploads) rights(ctx context.Context,r scopedRecord)error{
 a:=r.Admission
 if e:=u.Guard.AuthorizePublication(ctx,authority.Actor{Wallet:r.Wallet},authority.Binding{SubjectID:word(a.RightsSubject),RightID:word(a.RightID),ProvenanceHash:word(a.Digest)});e!=nil{return denied()};return nil
}
func (u *ScopedVideoUploads) verify(ctx context.Context,r scopedRecord)(provider.MediaPlacementEvidence,error){
 var zero provider.MediaPlacementEvidence
 if r.Chain!=u.ChainID||r.Network!=u.Network{return zero,denied()}
 if e:=u.Provider.Reader.Backend.VerifyMediaChain(ctx,u.ChainID);e!=nil{return zero,unavailable()}
 if e:=u.rights(ctx,r);e!=nil{return zero,e}
 p:=placement(r);v,e:=u.Provider.Reader.VerifyMediaPlacement(ctx,p,false)
 if e!=nil{return zero,unavailable()}
 if v.DataShards!=1||v.TotalShards!=1||v.Assignment.StartTime.After(time.Now())||v.ObjectSize!=r.Admission.Size||v.ObjectRoot!="0x"+r.Admission.Digest||!v.Assignment.EndTime.After(time.Now()){return zero,conflict()}
 return v,nil
}
func lease(end time.Time)time.Time{v:=time.Now().UTC().Add(scopedLease);if end.Before(v){v=end.UTC()};return v}
func claims(ctx context.Context,cap string)(string,uint64,string,error){
 c,ok:=api.AuthenticatedActor(ctx);w:=strings.ToLower(c.Wallet)
 if !ok||!c.Capabilities[cap]||!c.ExpiresAt.After(time.Now())||!scopedWallet.MatchString(w)||w=="0x"+strings.Repeat("0",40)||c.ChainID==0||c.Network==""{return "",0,"",denied()}
 return w,c.ChainID,c.Network,nil
}
func (u *ScopedVideoUploads) owned(ctx context.Context,id,cap string)(scopedRecord,error){
 w,c,n,e:=claims(ctx,cap);if e!=nil{return scopedRecord{},e}
 r,e:=u.load(id);if e!=nil{return scopedRecord{},e}
 if c!=u.ChainID||n!=u.Network||r.Wallet!=w||r.Chain!=c||r.Network!=n{return scopedRecord{},denied()}
 return r,nil
}
func (u *ScopedVideoUploads) budget(size uint64)error{
 es,e:=os.ReadDir(u.Root);if e!=nil{return unavailable()}
 var used uint64;count:=0
 for _,v:=range es{
  if !strings.HasSuffix(v.Name(),".json"){continue}
  count++;if count>=scopedMaxRecords{return unavailable()}
  r,e:=u.load(strings.TrimSuffix(v.Name(),".json"));if e!=nil{return e}
  if r.View.State=="RECEIVING"||r.View.State=="INGESTING"||r.View.State=="STORED_PENDING_CONFIRM"{used+=r.View.Size}
 }
 if size>scopedMaxActiveBytes||used>scopedMaxActiveBytes-size{return unavailable()};return nil
}
func (u *ScopedVideoUploads) Admit(ctx context.Context,a api.UploadAdmission)(api.UploadView,error){
 var zero api.UploadView
 w,c,n,e:=claims(ctx,"media.upload");if e!=nil{return zero,e}
 if c!=u.ChainID||n!=u.Network{return zero,denied()}
 if !validAdmission(a){return zero,invalid()}
 unlock,e:=u.lock(ctx);if e!=nil{return zero,e};defer unlock()
 // Transport identity is scoped to the authenticated creator and exact
 // canonical placement, NOT a content digest or a browser-generated owner ID.
 id:=hashID("420/MEDIA/UPLOAD/V1",w,c,n,a.CommitmentID)
 r,e:=u.load(id)
 if e==nil{
  if r.Admission!=a||r.Wallet!=w||r.Chain!=c||r.Network!=n{return zero,conflict()}
  if r.View.State=="ABANDONED"||r.View.State=="RETIRE_PENDING"||r.View.State=="RETIRED"{return zero,conflict()}
  v,e:=u.verify(ctx,r);if e!=nil{return zero,e}
  current,e:=u.Provider.Prepare(ctx,placement(r),id);if e!=nil||current!=r.Plan{return zero,unavailable()}
  r.View.ExpiresAt=lease(v.Assignment.EndTime)
  if e=u.save(r);e!=nil{return zero,e};return r.View,nil
 }
 if se,ok:=e.(scopedError);!ok||se.code!=api.CodeNotFound{return zero,e}
 if e=u.budget(a.Size);e!=nil{return zero,e}
 r=scopedRecord{Admission:a,Wallet:w,Chain:c,Network:n}
 v,e:=u.verify(ctx,r);if e!=nil{return zero,e}
 plan,e:=u.Provider.Prepare(ctx,placement(r),id);if e!=nil{return zero,unavailable()}
 r.Plan=plan
 r.View=api.UploadView{ID:id,AssetID:"dt-"+hashID("420/MEDIA/ASSET/V1",w,c,n,a.ObjectID,a.ManifestID,a.CommitmentID),Size:a.Size,State:"RECEIVING",ExpiresAt:lease(v.Assignment.EndTime),ChunkBytes:api.UploadChunkBytes}
 // Commit journal before staging bytes. No owner/provider credentials are
 // persisted. Empty spool can be recreated safely at offset zero.
 if e=u.save(r);e!=nil{return zero,e};return r.View,nil
}
func (u *ScopedVideoUploads) Status(ctx context.Context,id string)(api.UploadView,error){
 unlock,e:=u.lock(ctx);if e!=nil{return api.UploadView{},e};defer unlock()
 r,e:=u.owned(ctx,id,"media.upload");if e!=nil{return api.UploadView{},e}
 return r.View,nil
}
func (u *ScopedVideoUploads) openSpool(r scopedRecord)(*os.File,error){
 path:=u.path(r.View.ID,".part")
 if st,e:=os.Lstat(path);e==nil&&(!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0){return nil,unavailable()}else if e!=nil&&!errors.Is(e,os.ErrNotExist){return nil,unavailable()}
 f,e:=os.OpenFile(path,os.O_CREATE|os.O_RDWR,0600);if e!=nil{return nil,unavailable()}
 st,e:=f.Stat()
 if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()<int64(r.View.Offset){f.Close();return nil,unavailable()}
 // If the previous process died after fsync but before publishing the
 // journal, discard uncommitted trailing bytes; acknowledged offsets survive.
 if st.Size()>int64(r.View.Offset){if e=f.Truncate(int64(r.View.Offset));e!=nil{f.Close();return nil,unavailable()}}
 return f,nil
}
func (u *ScopedVideoUploads) Append(ctx context.Context,id string,ch api.UploadChunk)(api.UploadView,error){
 var zero api.UploadView
 unlock,e:=u.lock(ctx);if e!=nil{return zero,e};defer unlock()
 r,e:=u.owned(ctx,id,"media.upload");if e!=nil{return zero,e}
 if r.View.State!="RECEIVING"||!r.View.ExpiresAt.After(time.Now()){return zero,conflict()}
 n:=uint64(len(ch.Data));sum:=sha256.Sum256(ch.Data)
 if n==0||n>api.UploadChunkBytes||ch.Offset>r.View.Size||n>r.View.Size-ch.Offset||ch.SHA256!=hex.EncodeToString(sum[:]){return zero,invalid()}
 f,e:=u.openSpool(r);if e!=nil{return zero,e};defer f.Close()
 if ch.Offset<r.View.Offset{
  if n>r.View.Offset-ch.Offset{return zero,conflict()}
  old:=make([]byte,len(ch.Data));if _,e=f.ReadAt(old,int64(ch.Offset));e!=nil||!bytes.Equal(old,ch.Data){return zero,conflict()}
  return r.View,nil
 }
 if ch.Offset!=r.View.Offset{return zero,conflict()}
 if n!=api.UploadChunkBytes&&ch.Offset+n!=r.View.Size{return zero,invalid()}
 written,e:=f.WriteAt(ch.Data,int64(ch.Offset));if e!=nil||written!=len(ch.Data)||f.Sync()!=nil{return zero,unavailable()}
 r.View.Offset+=n
 if e=u.save(r);e!=nil{return zero,e};return r.View,nil
}
func validateSpool(f *os.File,a api.UploadAdmission)error{
 if _,e:=f.Seek(0,io.SeekStart);e!=nil{return unavailable()}
 head:=make([]byte,512);n,e:=io.ReadFull(f,head);if e!=nil&&e!=io.ErrUnexpectedEOF&&e!=io.EOF{return unavailable()}
 if n<16||http.DetectContentType(head[:n])!=a.Mime{return invalid()}
 // The bounded container probe rejects mismatched declared media and
 // truncated top-level MP4 boxes. Decode/transcoding is Media's next stage.
 if a.Mime=="video/mp4"{if e=validateMP4(f,a.Size);e!=nil{return e}}
 if a.Mime=="video/webm"{if e=validateWebM(f,a.Size);e!=nil{return e}}
 if _,e=f.Seek(0,io.SeekStart);e!=nil{return unavailable()}
 h:=sha256.New();count,e:=io.CopyBuffer(h,io.LimitReader(f,int64(a.Size)+1),make([]byte,64<<10))
 if e!=nil||uint64(count)!=a.Size||hex.EncodeToString(h.Sum(nil))!=a.Digest{return invalid()}
 _,e=f.Seek(0,io.SeekStart);return e
}
func (u *ScopedVideoUploads) Finish(ctx context.Context,id string)(api.UploadView,error){
 var zero api.UploadView
 unlock,e:=u.lock(ctx);if e!=nil{return zero,e};defer unlock()
 r,e:=u.owned(ctx,id,"media.upload");if e!=nil{return zero,e}
 if !r.View.ExpiresAt.After(time.Now()){return zero,conflict()}
 if r.View.State!="RECEIVING"&&r.View.State!="INGESTING"&&r.View.State!="STORED_PENDING_CONFIRM"&&r.View.State!="STORED"{return zero,conflict()}
 if r.View.Offset!=r.View.Size{return zero,conflict()}
 if _,e=u.verify(ctx,r);e!=nil{return zero,e}
 if r.View.State=="STORED"{if _,e=u.Provider.VerifyStored(ctx,placement(r));e!=nil{return zero,unavailable()};return r.View,nil}
 f,e:=u.openSpool(r);if e!=nil{return zero,e};defer f.Close()
 if e=validateSpool(f,r.Admission);e!=nil{return zero,e}
 // Persist intent BEFORE external effect; replay the same provider plan
 // and canonical commitment after lost responses. Provider PUT is idempotent.
 if r.View.State!="STORED_PENDING_CONFIRM"{
  r.View.State="INGESTING";if e=u.save(r);e!=nil{return zero,e}
  if _,e=u.Provider.Ingest(ctx,placement(r),r.Plan,f);e!=nil{return zero,unavailable()}
  r.View.State="STORED_PENDING_CONFIRM";if e=u.save(r);e!=nil{return zero,e}
 }
 if _,e=u.Provider.VerifyStored(ctx,placement(r));e!=nil{return zero,unavailable()}
 if _,e=u.verify(ctx,r);e!=nil{return zero,e}
 // STORED confirms custody, never public READY or processing completion.
 r.View.State="STORED";if e=u.save(r);e!=nil{return zero,e}
 if e=os.Remove(u.path(id,".part"));e!=nil&&!errors.Is(e,os.ErrNotExist){return zero,unavailable()};if e=syncDir(u.Root);e!=nil{return zero,unavailable()}
 return r.View,nil
}
func (u *ScopedVideoUploads) Abandon(ctx context.Context,id string)(api.UploadView,error){
 var zero api.UploadView
 unlock,e:=u.lock(ctx);if e!=nil{return zero,e};defer unlock()
 r,e:=u.owned(ctx,id,"media.upload");if e!=nil{return zero,e}
 if r.Deletion.Hold||caseRetentionHold(r.Cases)||!r.Deletion.RequestedAt.IsZero(){return zero,conflict()}
 switch r.View.State{
 case "RECEIVING","ABANDONED":r.View.State="ABANDONED"
 case "INGESTING","STORED_PENDING_CONFIRM","RETIRE_PENDING":r.View.State="RETIRE_PENDING"
 default:return zero,conflict()
 }
 if e=u.save(r);e!=nil{return zero,e}
 if e=os.Remove(u.path(id,".part"));e!=nil&&!errors.Is(e,os.ErrNotExist){return zero,unavailable()};if e=syncDir(u.Root);e!=nil{return zero,unavailable()}
 // Neither abandoning staging nor uncertain provider outcome releases
 // canonical capacity. Provider retirement requires canonical completion.
 return r.View,nil
}
// Trusted scheduled reconciliation. Expired receive sessions retain a
// bounded grace period for re-admission. Uncertain writes are not erased
// from the journal, and an active reservation is never cancelled.
func (u *ScopedVideoUploads) Reconcile(ctx context.Context,now time.Time)(int,error){
 unlock,e:=u.lock(ctx);if e!=nil{return 0,e};defer unlock()
 if e:=u.Provider.Reader.Backend.VerifyMediaChain(ctx,u.ChainID);e!=nil{return 0,unavailable()}
 es,e:=os.ReadDir(u.Root);if e!=nil{return 0,e};count:=0
 for _,v:=range es{
  if ctx.Err()!=nil{return count,ctx.Err()}
  if strings.HasPrefix(v.Name(),".journal-"){if e=os.Remove(filepath.Join(u.Root,v.Name()));e!=nil{return count,e};continue}
  if strings.HasSuffix(v.Name(),".part"){
   id:=strings.TrimSuffix(v.Name(),".part");if !scopedID.MatchString(id){return count,unavailable()};if _,e=os.Lstat(u.path(id,".json"));errors.Is(e,os.ErrNotExist){if e=os.Remove(u.path(id,".part"));e!=nil{return count,e}}else if e!=nil{return count,e};continue
  }
  if !strings.HasSuffix(v.Name(),".json"){continue}
  id:=strings.TrimSuffix(v.Name(),".json");r,e:=u.load(id);if e!=nil{return count,e}
  if r.Chain!=u.ChainID||r.Network!=u.Network{return count,unavailable()}
  if !r.Deletion.RequestedAt.IsZero(){if u.publication!=nil{if e=u.publication.reconcileDeletion(ctx,&r,now);e!=nil{return count,e}};continue}
  if r.Deletion.Hold||caseRetentionHold(r.Cases){continue}
  if r.Publication.Job!=([32]byte{})&&(r.View.State=="RETIRE_PENDING"||r.View.State=="ABANDONED"){if u.publication!=nil{if e=u.publication.requestDeletion(ctx,&r,pubRevision(r));e!=nil{return count,e}};continue}
  if (r.View.State=="RECEIVING"||r.View.State=="INGESTING"||r.View.State=="STORED_PENDING_CONFIRM")&&now.After(r.View.ExpiresAt.Add(24*time.Hour)){
   if r.View.State=="RECEIVING"{r.View.State="ABANDONED"}else{r.View.State="RETIRE_PENDING"};if e=u.save(r);e!=nil{return count,e};count++
  }
  if r.View.State=="ABANDONED"||r.View.State=="RETIRE_PENDING"||r.View.State=="RETIRED"||r.View.State=="STORED"{
   if e=os.Remove(u.path(id,".part"));e!=nil&&!errors.Is(e,os.ErrNotExist){return count,e}
  }
  if r.View.State=="RETIRE_PENDING"||r.View.State=="ABANDONED"{
   if u.RetirementRuntime==nil{continue}
   // Existing canonical retirement verifies completed agreement, released
   // capacity/collateral, expired commitment and exact provider identity.
   if _,e=u.RetirementRuntime.RetireMediaPlacement(ctx,u.Provider.Reader,placement(r));e!=nil{continue}
   r.View.State="RETIRED";if e=u.save(r);e!=nil{return count,e};count++
  }
 }
 return count,syncDir(u.Root)
}
// Trusted owner-only retrieval. No provider credential/endpoint leaves the
// service; no generic public Storage read is created. Audience publication
// remains separate. Revalidate Rights and canonical placement before/after.
func (u *ScopedVideoUploads) ReadPrivate(ctx context.Context,id string)([]byte,error){
 unlock,e:=u.lock(ctx);if e!=nil{return nil,e};defer unlock()
 r,e:=u.owned(ctx,id,"media.read");if e!=nil{return nil,e}
 if r.View.State!="STORED"||r.Admission.Visibility!="PRIVATE"||caseRestricted(r.Cases){return nil,denied()}
 if _,e=u.verify(ctx,r);e!=nil{return nil,e}
 b,_,e:=u.Provider.ReadStored(ctx,placement(r));if e!=nil{return nil,unavailable()}
 if uint64(len(b))!=r.View.Size{return nil,unavailable()}
 if _,e=u.owned(ctx,id,"media.read");e!=nil{return nil,e}
 if _,e=u.verify(ctx,r);e!=nil{return nil,e};return b,nil
}
var _ api.ScopedUploads=(*ScopedVideoUploads)(nil)


// Explicit owner retirement request. Immediate withdrawal from this private
// delivery endpoint is distinct from physical deletion. The existing provider
// checks canonical release; if release has not occurred the durable pending
// record remains, and reconciliation can retry without cancelling capacity.
func(u *ScopedVideoUploads) Retire(ctx context.Context,id string)(api.UploadView,error){
 var zero api.UploadView
 unlock,e:=u.lock(ctx);if e!=nil{return zero,e};defer unlock()
 r,e:=u.owned(ctx,id,"media.retire");if e!=nil{return zero,e}
 if u.publication!=nil{if e=u.publication.requestDeletion(ctx,&r,pubRevision(r));e!=nil{return zero,e};return r.View,nil}
 if !r.Deletion.RequestedAt.IsZero(){return zero,unavailable()}
 if r.Publication.Job!=([32]byte{})||r.Deletion.Hold||caseRetentionHold(r.Cases){return zero,conflict()}
 if r.View.State=="RETIRED"{return r.View,nil}
 if r.View.State!="STORED"&&r.View.State!="RETIRE_PENDING"&&r.View.State!="ABANDONED"{return zero,conflict()}
 r.View.State="RETIRE_PENDING";if e=u.save(r);e!=nil{return zero,e}
 if u.RetirementRuntime!=nil&&u.Provider.Reader.Backend.VerifyMediaChain(ctx,u.ChainID)==nil{
  if _,e=u.RetirementRuntime.RetireMediaPlacement(ctx,u.Provider.Reader,placement(r));e==nil{
   r.View.State="RETIRED";if e=u.save(r);e!=nil{return zero,e}
  }
 }
 return r.View,nil
}


// RunReconciliation is the trusted owner scheduler entry point. The caller
// controls process lifetime and reporting; it never impersonates a wallet.
func(u *ScopedVideoUploads) RunReconciliation(ctx context.Context,interval time.Duration,report func(error))error{
 if interval<time.Minute||interval>time.Hour||report==nil{return invalid()}
 ticker:=time.NewTicker(interval);defer ticker.Stop()
 for{
  if ctx.Err()!=nil{return ctx.Err()}
  if _,e:=u.Reconcile(ctx,time.Now().UTC());e!=nil{report(e)}
  select{case <-ctx.Done():return ctx.Err();case <-ticker.C:}
 }
}
