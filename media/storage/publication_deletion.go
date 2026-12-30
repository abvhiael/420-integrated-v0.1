package storage

import(
 "context"
 "encoding/hex"
 "errors"
 "os"
 "path/filepath"
 "strings"
 "time"
 "github.com/420integrated/420-integrated/media/api"
)

// Durable withdrawal precedes all destructive work. The receipt is retained
// as a tombstone, preventing re-admission of the same canonical placement.
type deletionRecord struct {
 RequestedAt, UpdatedAt, RetainUntil time.Time
 RequestVersion uint64
 Hold bool
 HoldRevision uint64
 Holds []retentionEvent
 OriginalRetired, DerivativesRetired, LocalArtifactsRemoved bool
}
type retentionEvent struct {Revision uint64; Hold bool; Actor, Reason string; At time.Time}
const deletionGrace = 24*time.Hour
func deletionView(r scopedRecord,now time.Time)api.DeletionView{
 d:=r.Deletion;state:="NOT_REQUESTED"
 hold:=d.Hold||caseRestricted(r.Cases)
 if !d.RequestedAt.IsZero(){state="PENDING_CANONICAL_RETIREMENT";if hold{state="LEGAL_OR_CASE_HOLD"}else if now.Before(d.RetainUntil){state="RETENTION_PENDING"}else if d.OriginalRetired&&d.DerivativesRetired&&d.LocalArtifactsRemoved{state="RETIRED"}}
 return api.DeletionView{AssetID:r.View.AssetID,OwnerRef:r.Wallet,State:state,RequestedAt:d.RequestedAt,UpdatedAt:d.UpdatedAt,RetainUntil:d.RetainUntil,LegalHold:hold,OriginalRetired:d.OriginalRetired,DerivativesRetired:d.DerivativesRetired,LocalArtifactsRemoved:d.LocalArtifactsRemoved,ImmutableRecordsRetained:true}
}
func(v *VideoPublication) DeletionStatus(ctx context.Context,id string)(api.DeletionView,error){
 unlock,e:=v.uploads.lock(ctx);if e!=nil{return api.DeletionView{},e};defer unlock()
 r,e:=v.find(id);if e!=nil{return api.DeletionView{},e};if !owner(ctx,r,"media.retire"){return api.DeletionView{},denied()}
 return deletionView(r,v.now()),nil
}
func(v *VideoPublication) DeletePublication(ctx context.Context,id string,in api.DeletionCommand)(api.DeletionView,error){
 unlock,e:=v.uploads.lock(ctx);if e!=nil{return api.DeletionView{},e};defer unlock()
 r,e:=v.find(id);if e!=nil{return api.DeletionView{},e};if !owner(ctx,r,"media.retire"){return api.DeletionView{},denied()}
 if e=v.requestDeletion(ctx,&r,in.Version);e!=nil{return api.DeletionView{},e}
 return deletionView(r,v.now()),nil
}
func(v *VideoPublication) requestDeletion(ctx context.Context,r *scopedRecord,version uint64)error{
 d:=&r.Deletion
 if !d.RequestedAt.IsZero(){if version!=d.RequestVersion&&version!=pubRevision(*r){return conflict()};return nil}
 if version!=pubRevision(*r)||version==^uint64(0){return conflict()}
 if r.View.State=="RETIRED"{return conflict()}
 if ctx.Err()!=nil{return ctx.Err()}
 now:=v.now().UTC();d.RequestedAt=now;d.UpdatedAt=now;d.RetainUntil=now.Add(deletionGrace);d.RequestVersion=version
 r.Publication.Revision=version+1;r.Publication.Published=false;r.Publication.Withdrawn=true;r.Publication.UpdatedAt=now
 r.View.State="RETIRE_PENDING"
 return v.uploads.save(*r)
}
// Moderator admission is independent of a user's deletion entitlement.
// Every hold/release is revisioned, durable and reasoned. A hold never
// republishes bytes. An active moderation restriction also blocks erasure.
func(v *VideoPublication) SetRetentionHold(ctx context.Context,id string,in api.RetentionCommand)(api.DeletionView,error){
 var zero api.DeletionView
 w,e:=v.caseActor(ctx,"media.moderate");if e!=nil||!v.moderatorAllowed(ctx,w){return zero,denied()}
 if len(in.Reason)<1||len(in.Reason)>500||strings.TrimSpace(in.Reason)!=in.Reason{return zero,invalid()}
 unlock,e:=v.uploads.lock(ctx);if e!=nil{return zero,e};defer unlock()
 r,e:=v.find(id);if e!=nil{return zero,e};d:=&r.Deletion
 if r.Wallet==w||d.OriginalRetired||d.DerivativesRetired||len(d.Holds)>=64||in.ExpectedRevision!=d.HoldRevision||in.Hold==d.Hold{return zero,conflict()}
 if !v.moderatorAllowed(ctx,w){return zero,denied()}
 d.HoldRevision++;d.Hold=in.Hold;d.UpdatedAt=v.now().UTC();d.Holds=append(d.Holds,retentionEvent{d.HoldRevision,in.Hold,w,in.Reason,d.UpdatedAt})
 if e=v.uploads.save(r);e!=nil{return zero,e};return deletionView(r,v.now()),nil
}
// Enumerate every known processing journal for this upload, not merely the
// job attached to publication. The upload lock prevents new source reads;
// individual job locks prevent racing an already executing worker.
func(v *VideoPublication) deletionJobs(r scopedRecord)([]derivativeJournal,func(),error){
 p:=v.processing;if p==nil{return nil,func(){},unavailable()}
 files,e:=os.ReadDir(p.root);if e!=nil||len(files)>16384{return nil,func(){},unavailable()}
 var jobs []derivativeJournal;var locks []func()
 release:=func(){for i:=len(locks)-1;i>=0;i--{locks[i]()}}
 for _,f:=range files{
  name:=f.Name();if !strings.HasPrefix(name,"job-")||!strings.HasSuffix(name,".json"){continue}
  key:=strings.TrimSuffix(strings.TrimPrefix(name,"job-"),".json");if !scopedID.MatchString(key){release();return nil,func(){},unavailable()}
  id:=word(key);unlock,e:=p.lock(id);if e!=nil{release();return nil,func(){},unavailable()}
  j,e:=p.load(id);if e!=nil{unlock();release();return nil,func(){},unavailable()}
  if j.InputRef!=word(r.View.ID){unlock();continue}
  locks=append(locks,unlock)
  if !strings.EqualFold(j.Requester,r.Wallet)||j.Set.SourceSHA256!=r.Admission.Digest||len(j.Placements)>3||len(j.Set.Items)>3{release();return nil,func(){},unavailable()}
  jobs=append(jobs,j)
 }
 if r.Publication.Job!=([32]byte{}){found:=false;for _,j:=range jobs{if j.JobID==r.Publication.Job{found=true}};if !found{release();return nil,func(){},unavailable()}}
 return jobs,release,nil
}
func removeLocalDerivative(root string,j derivativeJournal)error{
 dir:=j.Set.Directory
 if dir==""||filepath.Dir(dir)!=root||!strings.HasPrefix(filepath.Base(dir),"derivatives-"){return unavailable()}
 // Only the three fixed outputs of the verified codec are eligible.
 if st,e:=os.Lstat(dir);errors.Is(e,os.ErrNotExist){return nil}else if e!=nil||!st.IsDir()||st.Mode().Perm()&0077!=0{return unavailable()}
 names:=map[string]bool{"thumbnail.jpg":true,"poster.jpg":true,"preview.mp4":true}
 files,e:=os.ReadDir(dir);if e!=nil{return e}
 for _,f:=range files{if !names[f.Name()]||!f.Type().IsRegular(){return unavailable()}}
 for _,f:=range files{if e=os.Remove(filepath.Join(dir,f.Name()));e!=nil&&!errors.Is(e,os.ErrNotExist){return e}}
 if e=syncDir(dir);e!=nil{return e};if e=os.Remove(dir);e!=nil&&!errors.Is(e,os.ErrNotExist){return e};return syncDir(root)
}
func(v *VideoPublication) reconcileDeletion(ctx context.Context,r *scopedRecord,now time.Time)error{
 d:=&r.Deletion;u:=v.uploads
 if d.RequestedAt.IsZero()||d.Hold||caseRestricted(r.Cases)||now.Before(d.RetainUntil)||r.View.State=="RETIRED"{return nil}
 jobs,release,e:=v.deletionJobs(*r);if e!=nil{return e};defer release()
 if u.RetirementRuntime==nil{return nil}
 // The canonical provider verifies completed agreements, released capacity
 // and exact placement before physical erasure. An absent shard is replay-safe.
 if !d.OriginalRetired{
  if _,e=u.RetirementRuntime.RetireMediaPlacement(ctx,u.Provider.Reader,placement(*r));e!=nil{return nil}
  d.OriginalRetired=true;d.UpdatedAt=now;if e=u.save(*r);e!=nil{return e}
 }
 if !d.DerivativesRetired{
  for _,j:=range jobs{for _,p:=range j.Placements{if !strings.EqualFold(p.Placement.Consumer,r.Wallet){return unavailable()};if _,e=u.RetirementRuntime.RetireMediaPlacement(ctx,u.Provider.Reader,p.Placement);e!=nil{return nil}}}
  d.DerivativesRetired=true;d.UpdatedAt=now;if e=u.save(*r);e!=nil{return e}
 }
 if !d.LocalArtifactsRemoved{
  if e=os.Remove(u.path(r.View.ID,".part"));e!=nil&&!errors.Is(e,os.ErrNotExist){return e}
  for _,j:=range jobs{if e=removeLocalDerivative(v.processing.root,j);e!=nil{return e}}
  if e=syncDir(u.Root);e!=nil{return e};d.LocalArtifactsRemoved=true
 }
 r.View.State="RETIRED";d.UpdatedAt=now;return u.save(*r)
}
func(v *VideoPublication) ExportPublication(ctx context.Context,id string)(api.PublicationExport,error){
 var zero api.PublicationExport
 unlock,e:=v.uploads.lock(ctx);if e!=nil{return zero,e};defer unlock()
 r,e:=v.find(id);if e!=nil{return zero,e};if !owner(ctx,r,"media.upload"){return zero,denied()}
 jobs,release,e:=v.deletionJobs(r);if e!=nil{return zero,e};defer release()
 // Export owner-recorded canonical references, not credentials, filesystem
 // paths, complaint text, third-party identity data or provider tokens.
 out:=api.PublicationExport{Schema:"420/media/publication-export/v1",ChainID:r.Chain,Network:r.Network,Publication:v.view(ctx,r),Upload:r.View,Provenance:r.Admission,Derivatives:[]api.ExportDerivative{},Deletion:deletionView(r,v.now())}
 hexword:=func(b [32]byte)string{return "0x"+hex.EncodeToString(b[:])}
 for _,j:=range jobs{for _,p:=range j.Placements{out.Derivatives=append(out.Derivatives,api.ExportDerivative{JobID:hexword(j.JobID),Kind:p.Kind,SHA256:p.Placement.Object.ShardRoot,ObjectID:p.Placement.Object.ObjectID,ManifestID:p.Placement.Object.ManifestID,CommitmentID:p.Placement.Object.CommitmentID,RightsSubject:hexword(p.Rights.SubjectID),RightID:hexword(p.Rights.RightID),LicenseID:hexword(p.Rights.LicenseID),EvidenceSHA256:j.Set.EvidenceSHA256,ResultRef:hexword(j.OutputRef)})}}
 return out,nil
}
var _ api.PublicationDeletion=(*VideoPublication)(nil)
