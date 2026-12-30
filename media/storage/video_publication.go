package storage

import (
 "context"
 "crypto/hmac"
 "crypto/sha256"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "os"
 "sort"
 "strings"
 "time"

 "github.com/420integrated/420-integrated/media/api"
 medianode "github.com/420integrated/420-integrated/media/node"
)

const playbackLifetime=2*time.Minute
type videoPublicationRecord struct {
 Revision uint64
 Job [32]byte
 Visibility string
 Published bool
 Withdrawn bool
 UpdatedAt time.Time
}
type VideoPublication struct{
 uploads *ScopedVideoUploads
 processing *CanonicalDerivativeRuntime
 key [32]byte
 now func()time.Time
 moderator apiModerator
}
func ConfigureVideoPublication(s *api.Server,u *ScopedVideoUploads,r *CanonicalDerivativeRuntime,key [32]byte)(*VideoPublication,error){
 if s==nil||s.Security==nil||u==nil||r==nil||r.uploads!=u||key==([32]byte{})||s.Security.ExpectedChainID!=u.ChainID||s.Security.ExpectedNetwork!=u.Network{return nil,unavailable()}
 if age:=s.Security.MinimumContentAge;age!=0&&(age<18||age>21){return nil,invalid()}
 if _,ok:=r.chain.(interface{ObserveResult(context.Context,[32]byte,[32]byte)(bool,error)});!ok{return nil,unavailable()}
 v:=&VideoPublication{uploads:u,processing:r,key:key,now:time.Now}
 if s.Security.Moderation!=nil{v.moderator=s.Security.Moderation.Auth}
 if e:=s.ConfigureVideoPublications(v);e!=nil{return nil,e};u.publication=v;return v,nil
}
func pubVisibility(r scopedRecord)string{if r.Publication.Visibility!=""{return r.Publication.Visibility};return r.Admission.Visibility}
func pubRevision(r scopedRecord)uint64{if r.Publication.Revision==0{return 1};return r.Publication.Revision}
func owner(ctx context.Context,r scopedRecord,cap string)bool{
 c,ok:=api.AuthenticatedActor(ctx)
 return ok&&c.SessionID!=""&&c.Capabilities[cap]&&c.ExpiresAt.After(time.Now())&&strings.EqualFold(c.Wallet,r.Wallet)&&c.ChainID==r.Chain&&c.Network==r.Network
}
func(v *VideoPublication) find(id string)(scopedRecord,error){
 if !strings.HasPrefix(id,"dt-")||!scopedID.MatchString(strings.TrimPrefix(id,"dt-")){return scopedRecord{},invalid()}
 es,e:=os.ReadDir(v.uploads.Root);if e!=nil{return scopedRecord{},unavailable()}
 count:=0;var found scopedRecord
 for _,f:=range es{
  if !strings.HasSuffix(f.Name(),".json"){continue};count++;if count>scopedMaxRecords{return scopedRecord{},unavailable()}
  r,e:=v.uploads.load(strings.TrimSuffix(f.Name(),".json"));if e!=nil{return scopedRecord{},e}
  if r.View.AssetID==id{if found.View.ID!=""{return scopedRecord{},conflict()};found=r}
 }
 if found.View.ID==""{return scopedRecord{},scopedError{api.CodeNotFound}}
 return found,nil
}
// Ready is derived from current canonical source, exact processing journal
// and finalized result, plus retrievable output placements. A journal flag
// or a local upload receipt never substitutes for these checks.
func(v *VideoPublication) ready(ctx context.Context,r scopedRecord,readback bool)error{
 if caseRestricted(r.Cases){return denied()}
 if r.View.State!="STORED"||r.Publication.Job==([32]byte{})||r.Publication.Withdrawn{return conflict()}
 u,p:=v.uploads,v.processing
 if _,e:=u.verify(ctx,r);e!=nil{return e}
 if readback{if _,e:=u.Provider.VerifyStored(ctx,placement(r));e!=nil{return unavailable()}}
 unlock,e:=p.lock(r.Publication.Job);if e!=nil{return unavailable()};defer unlock()
 j,e:=p.chain.RefreshJob(ctx,r.Publication.Job);if e!=nil{return unavailable()}
 if j.ID!=r.Publication.Job||j.InputRef!=word(r.View.ID)||!strings.EqualFold(j.Requester,r.Wallet)||j.OperatorID!=p.operator{return denied()}
 if j.Status!=medianode.JobResultCommitted&&j.Status!=medianode.JobVerified&&j.Status!=medianode.JobSettled{return conflict()}
 saved,e:=p.load(j.ID);if e!=nil{return unavailable()}
 if !saved.SubmissionAttempted||saved.OutputRef==([32]byte{})||saved.JobID!=j.ID||saved.InputRef!=j.InputRef||!strings.EqualFold(saved.Requester,j.Requester)||saved.Set.SourceSHA256!=r.Admission.Digest||len(saved.Placements)!=3||len(saved.Set.Items)!=3{return conflict()}
 raw,e:=json.Marshal(struct{Domain string;Job,Input [32]byte;Requester,Source,Evidence string;Placements []DerivativePlacement}{"420/MEDIA/CANONICAL-DERIVATIVES/V1",j.ID,j.InputRef,j.Requester,saved.Set.SourceSHA256,saved.Set.EvidenceSHA256,saved.Placements})
 if e!=nil||sha256.Sum256(raw)!=saved.OutputRef{return conflict()}
 observer:=p.chain.(interface{ObserveResult(context.Context,[32]byte,[32]byte)(bool,error)})
 ok,e:=observer.ObserveResult(ctx,j.ID,saved.OutputRef);if e!=nil||!ok{return unavailable()}
 for i,kind:=range []string{"thumbnail","poster","preview"}{
  d,item:=saved.Placements[i],saved.Set.Items[i]
  if d.Kind!=kind||item.Kind!=kind||d.Placement.Object.ShardRoot!=item.SHA256||d.Placement.Object.SizeBytes!=item.Size||hex.EncodeToString(d.Rights.ProvenanceHash[:])!=item.SHA256{return conflict()}
  if e=p.checkPlacement(ctx,j,d);e!=nil{return e}
  if readback{ev,e:=u.Provider.VerifyStored(ctx,d.Placement);if e!=nil||!wholeDerivative(d,ev){return unavailable()}}
 }
 return ctx.Err()
}
func(v *VideoPublication) view(ctx context.Context,r scopedRecord)api.PublicationView{
 state:="UNAVAILABLE"
 if !r.Publication.Withdrawn&&!caseRestricted(r.Cases){switch r.View.State{
 case "RECEIVING":state="PENDING";if r.View.Offset==0{state="DRAFT"}
 case "INGESTING","STORED_PENDING_CONFIRM":state="PENDING"
 case "STORED":
  state="PROCESSING"
  if !r.Publication.Withdrawn&&v.ready(ctx,r,true)==nil{state="READY";if r.Publication.Published{state="PUBLISHED"}}else if r.Publication.Published||r.Publication.Withdrawn{state="UNAVAILABLE"}
 }}
 return api.PublicationView{ID:r.View.AssetID,Status:state,Visibility:pubVisibility(r),Version:pubRevision(r),MimeType:r.Admission.Mime,OwnerRef:r.Wallet,UpdatedAt:r.Publication.UpdatedAt}
}
func(v *VideoPublication) View(ctx context.Context,id string)(api.PublicationView,error){
 unlock,e:=v.uploads.lock(ctx);if e!=nil{return api.PublicationView{},e};defer unlock()
 r,e:=v.find(id);if e!=nil{return api.PublicationView{},e}
 view:=v.view(ctx,r)
 if !owner(ctx,r,"media.playback")&&(view.Status!="PUBLISHED"||view.Visibility=="PRIVATE"){return api.PublicationView{},scopedError{api.CodeNotFound}}
 return view,nil
}
func(v *VideoPublication) Change(ctx context.Context,id string,in api.PublicationChange)(api.PublicationView,error){
 var zero api.PublicationView
 unlock,e:=v.uploads.lock(ctx);if e!=nil{return zero,e};defer unlock()
 r,e:=v.find(id);if e!=nil{return zero,e}
 if !owner(ctx,r,"media.upload"){return zero,denied()}
 if in.Version!=pubRevision(r)||in.Version==^uint64(0){return zero,conflict()}
 if r.Publication.Withdrawn||r.View.State=="RETIRED"||r.View.State=="RETIRE_PENDING"||r.View.State=="ABANDONED"{return zero,conflict()}
 switch in.Action{
 case "attach":
  if in.Visibility!=""||!scopedWord.MatchString(in.JobID)||word(in.JobID)==([32]byte{})||r.View.State!="STORED"||r.Publication.Job!=([32]byte{}){return zero,conflict()}
  j,e:=v.processing.chain.RefreshJob(ctx,word(in.JobID))
  if e!=nil||j.ID!=word(in.JobID)||j.InputRef!=word(r.View.ID)||!strings.EqualFold(j.Requester,r.Wallet)||j.OperatorID!=v.processing.operator{return zero,denied()}
  if _,e=v.uploads.verify(ctx,r);e!=nil{return zero,e}
  r.Publication.Job=j.ID
 case "publish","visibility":
  if in.JobID!=""||(in.Visibility!="PUBLIC"&&in.Visibility!="PRIVATE"&&in.Visibility!="UNLISTED"){return zero,invalid()}
  if e=v.ready(ctx,r,true);e!=nil{return zero,e}
  if in.Action=="visibility"&&!r.Publication.Published{return zero,conflict()}
  r.Publication.Visibility=in.Visibility;r.Publication.Published=true
 case "withdraw":
  if in.JobID!=""||in.Visibility!=""{return zero,invalid()}
  r.Publication.Published=false;r.Publication.Withdrawn=true
 default:return zero,invalid()
 }
 r.Publication.Revision=in.Version+1
 r.Publication.UpdatedAt=v.now().UTC()
 if e=ctx.Err();e!=nil{return zero,e}
 if e=v.uploads.save(r);e!=nil{return zero,e}
 return v.view(ctx,r),nil
}
type videoGrant struct{ ID string; Version uint64; Expires int64; Session string; CaseRevision uint64 `json:",omitempty"` }
func(v *VideoPublication) sign(b []byte)[]byte{m:=hmac.New(sha256.New,v.key[:]);m.Write([]byte("420/MEDIA/PLAYBACK/V1\x00"));m.Write(b);return m.Sum(nil)}
func(v *VideoPublication) audience(ctx context.Context,r scopedRecord)(string,error){
 if !r.Publication.Published||r.Publication.Withdrawn||r.View.State!="STORED"||caseRestricted(r.Cases){return "",denied()}
 switch pubVisibility(r){
 case "PUBLIC","UNLISTED":return "",nil
 case "PRIVATE":
  if !owner(ctx,r,"media.playback"){return "",denied()}
  c,_:=api.AuthenticatedActor(ctx)
  return hashID("420/MEDIA/SESSION/V1",c.SessionID,c.Wallet,c.ChainID,c.Network),nil
 default:return "",denied()
 }
}
func(v *VideoPublication) Issue(ctx context.Context,id string)(api.PlaybackGrant,error){
 var zero api.PlaybackGrant
 unlock,e:=v.uploads.lock(ctx);if e!=nil{return zero,e};defer unlock()
 r,e:=v.find(id);if e!=nil{return zero,e}
 session,e:=v.audience(ctx,r);if e!=nil{return zero,e}
 if e=v.ready(ctx,r,true);e!=nil{return zero,e}
 expires:=v.now().Add(playbackLifetime)
 if session!=""{c,_:=api.AuthenticatedActor(ctx);if c.ExpiresAt.Before(expires){expires=c.ExpiresAt}}
 grant:=videoGrant{ID:id,Version:pubRevision(r),Expires:expires.Unix(),Session:session,CaseRevision:uint64(len(r.Cases))}
 b,e:=json.Marshal(grant);if e!=nil{return zero,e}
 ticket:=base64.RawURLEncoding.EncodeToString(b)+"."+base64.RawURLEncoding.EncodeToString(v.sign(b))
 return api.PlaybackGrant{Path:"/v1/playback/"+id+"/"+ticket,ExpiresAt:expires.UTC(),Version:grant.Version,MimeType:r.Admission.Mime},nil
}
func(v *VideoPublication) Read(ctx context.Context,id,ticket string)([]byte,string,error){
 var grant videoGrant
 parts:=strings.Split(ticket,".");if len(parts)!=2||len(ticket)>600{return nil,"",denied()}
 b,e:=base64.RawURLEncoding.DecodeString(parts[0]);if e!=nil{return nil,"",denied()}
 sig,e:=base64.RawURLEncoding.DecodeString(parts[1]);if e!=nil||!hmac.Equal(sig,v.sign(b))||json.Unmarshal(b,&grant)!=nil||grant.ID!=id||grant.Expires<=v.now().Unix(){return nil,"",denied()}
 unlock,e:=v.uploads.lock(ctx);if e!=nil{return nil,"",e};defer unlock()
 r,e:=v.find(id);if e!=nil{return nil,"",e}
 session,e:=v.audience(ctx,r);if e!=nil||session!=grant.Session||grant.Version!=pubRevision(r)||grant.CaseRevision!=uint64(len(r.Cases)){return nil,"",denied()}
 if e=v.ready(ctx,r,false);e!=nil{return nil,"",e}
 data,ev,e:=v.uploads.Provider.ReadStored(ctx,placement(r));if e!=nil||uint64(len(data))!=r.View.Size||ev.ObjectRoot!="0x"+r.Admission.Digest{return nil,"",unavailable()}
 if e=v.ready(ctx,r,false);e!=nil{return nil,"",e}
 if _,e=v.audience(ctx,r);e!=nil||grant.Expires<=v.now().Unix()||ctx.Err()!=nil{return nil,"",denied()}
 return data,r.Admission.Mime,nil
}
var _ api.VideoPublications=(*VideoPublication)(nil)

 // List is an owner publication view, not a chain-index projection. Only
 // currently authorized PUBLIC publications can enter its candidate page.
 // Actual bytes are read and checked when an item is opened or a locator issued.
func(v *VideoPublication) List(ctx context.Context,cursor string,limit int)(api.Page[api.PublicationView],error){return v.listPublications(ctx,"",cursor,limit)}
func(v *VideoPublication) Channel(ctx context.Context,creator,cursor string,limit int)(api.Page[api.PublicationView],error){return v.listPublications(ctx,creator,cursor,limit)}
func(v *VideoPublication) listPublications(ctx context.Context,creator,cursor string,limit int)(api.Page[api.PublicationView],error){
 page:=api.Page[api.PublicationView]{Items:[]api.PublicationView{}}
 if limit<1||limit>24||cursor!=""&&(!strings.HasPrefix(cursor,"dt-")||!scopedID.MatchString(strings.TrimPrefix(cursor,"dt-"))){return page,invalid()}
 unlock,e:=v.uploads.lock(ctx);if e!=nil{return page,e};defer unlock()
 es,e:=os.ReadDir(v.uploads.Root);if e!=nil{return page,unavailable()}
 var candidates []scopedRecord
 count:=0
 for _,f:=range es{
  if !strings.HasSuffix(f.Name(),".json"){continue};count++;if count>scopedMaxRecords{return page,unavailable()}
  r,e:=v.uploads.load(strings.TrimSuffix(f.Name(),".json"));if e!=nil{return page,e}
  if creator!=""&&r.Wallet!=creator||r.View.AssetID<=cursor||r.View.State!="STORED"||!r.Publication.Published||r.Publication.Withdrawn||pubVisibility(r)!="PUBLIC"{continue}
  candidates=append(candidates,r)
 }
 sort.Slice(candidates,func(i,j int)bool{return candidates[i].View.AssetID<candidates[j].View.AssetID})
 for _,r:=range candidates{
  if e=ctx.Err();e!=nil{return page,e}
  if e=v.ready(ctx,r,false);e!=nil{
   if x,ok:=e.(scopedError);ok&&(x.code==api.CodeForbidden||x.code==api.CodeConflict){continue}
   return api.Page[api.PublicationView]{},unavailable()
  }
  if len(page.Items)==limit{page.NextCursor=page.Items[len(page.Items)-1].ID;break}
  page.Items=append(page.Items,api.PublicationView{ID:r.View.AssetID,Status:"PUBLISHED",Visibility:"PUBLIC",Version:pubRevision(r),MimeType:r.Admission.Mime,OwnerRef:r.Wallet,UpdatedAt:r.Publication.UpdatedAt})
 }
 return page,nil
}

 // Library enumerates the owner's actual durable upload/publication records,
 // including drafts and private items. A cursor is signed and scoped to the
 // current wallet and network; it is never a public-feed cursor.
 func(v *VideoPublication) Library(ctx context.Context,cursor string,limit int)(api.Page[api.LibraryItem],error){
  page:=api.Page[api.LibraryItem]{Items:[]api.LibraryItem{}}
  c,ok:=api.AuthenticatedActor(ctx)
  if !ok||!c.Capabilities["media.upload"]||c.SessionID==""||!c.ExpiresAt.After(time.Now())||c.ChainID!=v.uploads.ChainID||c.Network!=v.uploads.Network{return page,denied()}
  if limit<1||limit>24{return page,invalid()}
  last:=""
  token:=func(id string)string{
   mac:=hmac.New(sha256.New,v.key[:]);mac.Write([]byte(hashID("420/MEDIA/OWNER-LIBRARY/V1",strings.ToLower(c.Wallet),c.ChainID,c.Network,limit,id)))
   return id+"."+hex.EncodeToString(mac.Sum(nil))
  }
  if cursor!=""{
   parts:=strings.Split(cursor,".");if len(parts)!=2||!strings.HasPrefix(parts[0],"dt-")||!scopedID.MatchString(strings.TrimPrefix(parts[0],"dt-"))||!hmac.Equal([]byte(cursor),[]byte(token(parts[0]))){return page,invalid()};last=parts[0]
  }
  unlock,e:=v.uploads.lock(ctx);if e!=nil{return page,e};defer unlock()
  files,e:=os.ReadDir(v.uploads.Root);if e!=nil{return page,unavailable()}
  var candidates []scopedRecord;count:=0
  for _,f:=range files{
   if !strings.HasSuffix(f.Name(),".json"){continue};count++;if count>scopedMaxRecords{return page,unavailable()}
   rec,e:=v.uploads.load(strings.TrimSuffix(f.Name(),".json"));if e!=nil{return page,e}
   if !owner(ctx,rec,"media.upload")||rec.View.AssetID<=last{continue}
   candidates=append(candidates,rec)
  }
  sort.Slice(candidates,func(i,j int)bool{return candidates[i].View.AssetID<candidates[j].View.AssetID})
  for _,rec:=range candidates{
   if e=ctx.Err();e!=nil{return api.Page[api.LibraryItem]{},e}
   if len(page.Items)==limit{page.NextCursor=token(page.Items[len(page.Items)-1].ID);break}
   page.Items=append(page.Items,api.LibraryItem{PublicationView:v.view(ctx,rec),Upload:rec.View})
  }
  return page,nil
 }
