package smokesignals

import (
 "bytes"
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "strings"
 "time"

 mediaapi "github.com/420integrated/420-integrated/media/api"
 mediasecurity "github.com/420integrated/420-integrated/media/security"
 media "github.com/420integrated/420-integrated/media/storage"
 sdk "github.com/420integrated/420-integrated/sdk/storage420"
 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
)

// CanonicalMediaDriver is an internal deployment composition boundary. The
// production implementation is the concrete Media CanonicalVideo adapter;
// only trusted operator code may provide a resolver. No client chooses a
// placement, provider endpoint, Rights binding or transaction authority.
type CanonicalMediaDriver interface {
 Prepare(context.Context,media.Asset,string)(media.Asset,sdk.UploadPlan,error)
 Upload(context.Context,media.Asset,sdk.UploadPlan,io.Reader)(media.Asset,error)
 Confirm(context.Context,media.Asset)(media.Asset,error)
 Read(context.Context,media.Asset)([]byte,error)
 ReadPublicProjection(context.Context,media.Asset)([]byte,error)
 Retire(context.Context,media.Asset)(media.Asset,error)
}
type CanonicalMediaTarget struct {
 Draft media.Asset
 Identity string
 Driver CanonicalMediaDriver
}
type CanonicalMediaResolver func(context.Context,string,string,string,uint64)(CanonicalMediaTarget,error)
type CanonicalMediaConfig struct {
 Verifier mediasecurity.SessionVerifier
 ChainID uint64
 Network string
 Resolve CanonicalMediaResolver
}

// NewCanonicalMediaTarget binds the approved whole-object placement and
// Rights binding. Hash only public canonical identifiers, never credentials.
func NewCanonicalMediaTarget(v media.CanonicalVideo,mime string) (CanonicalMediaTarget,error){
 if mime!="video/webm"&&mime!="video/mp4"{return CanonicalMediaTarget{},ErrSignalInput}
 encoded,e:=json.Marshal(struct{Placement any;Binding any}{v.Placement,v.Binding});if e!=nil{return CanonicalMediaTarget{},e}
 return CanonicalMediaTarget{Draft:media.Asset{ID:v.AssetID,OwnerRef:v.Placement.Consumer,MimeType:mime,Object:sdk.ObjectRef(v.Placement.Object),Visibility:media.VisibilityPublic,ProvenanceRef:"0x"+v.Placement.Object.ShardRoot,State:media.StateDraft,Revision:1},Identity:digestBytes(encoded),Driver:v},nil
}

// NewWithCanonicalMedia is explicit startup composition, not a request-time
// setting. The normal restricted-acceptance constructor remains wallet-free.
func NewWithCanonicalMedia(db *sql.DB,auth *gateway.Gateway,c CanonicalMediaConfig)(*Handler,error){
 if c.Verifier==nil||c.Resolve==nil||c.ChainID==0||c.Network==""||strings.TrimSpace(c.Network)!=c.Network{return nil,ErrInvalid}
 h,e:=New(db,auth);if e!=nil{return nil,e};h.canonical=&c;return h,nil
}

type canonicalJournal struct{
 Publication,Subject,Identity string
 Asset media.Asset
 Plan sdk.UploadPlan
 Withdrawn bool
}
const canonicalColumns="publication_id::text,subject,target_hash,asset,plan,withdrawn"
func scanCanonical(row scanner)(canonicalJournal,error){
 var j canonicalJournal;var a,p []byte
 if e:=row.Scan(&j.Publication,&j.Subject,&j.Identity,&a,&p,&j.Withdrawn);e!=nil{return j,e}
 if json.Unmarshal(a,&j.Asset)!=nil||json.Unmarshal(p,&j.Plan)!=nil{return j,ErrInvalid};return j,nil
}
func canonicalMediaReady(ctx context.Context,db *sql.DB)error{
 var ok bool
 e:=db.QueryRowContext(ctx,`SELECT has_table_privilege(current_user,'smoke_signals.canonical_media','SELECT') AND has_table_privilege(current_user,'smoke_signals.canonical_media','INSERT') AND NOT has_table_privilege(current_user,'smoke_signals.canonical_media','DELETE') AND NOT has_table_privilege(current_user,'smoke_signals.canonical_media','TRUNCATE') AND has_column_privilege(current_user,'smoke_signals.canonical_media','asset','UPDATE') AND has_column_privilege(current_user,'smoke_signals.canonical_media','stage','UPDATE') AND has_column_privilege(current_user,'smoke_signals.canonical_media','withdrawn','UPDATE') AND NOT has_column_privilege(current_user,'smoke_signals.canonical_media','upload_id','UPDATE') AND NOT has_column_privilege(current_user,'smoke_signals.canonical_media','publication_id','UPDATE') AND NOT has_column_privilege(current_user,'smoke_signals.canonical_media','subject','UPDATE') AND NOT has_column_privilege(current_user,'smoke_signals.canonical_media','target_hash','UPDATE') AND NOT has_column_privilege(current_user,'smoke_signals.canonical_media','plan','UPDATE')`).Scan(&ok)
 if e!=nil{return e};if !ok{return ErrSignalForbidden};return nil
}
func targetMatches(t CanonicalMediaTarget,j canonicalJournal)bool{
 a:=t.Draft;b:=j.Asset
 return t.Driver!=nil&&t.Identity==j.Identity&&a.State==media.StateDraft&&a.Revision==1&&a.ID==b.ID&&a.OwnerRef==b.OwnerRef&&a.MimeType==b.MimeType&&a.Object==b.Object&&a.Visibility==media.VisibilityPublic&&b.Visibility==media.VisibilityPublic&&a.ProvenanceRef==b.ProvenanceRef&&a.DerivativeOf==b.DerivativeOf
}
func sameCanonicalAsset(a,b media.Asset)bool{
 return a.ID==b.ID&&a.OwnerRef==b.OwnerRef&&a.MimeType==b.MimeType&&a.Object==b.Object&&a.Visibility==b.Visibility&&a.ProvenanceRef==b.ProvenanceRef&&a.DerivativeOf==b.DerivativeOf
}
func(h *Handler) target(ctx context.Context,j canonicalJournal)(CanonicalMediaTarget,error){
 if h.canonical==nil{return CanonicalMediaTarget{},ErrInvalid}
 t,e:=h.canonical.Resolve(ctx,j.Subject,j.Asset.ID,j.Asset.Object.ShardRoot,j.Asset.Object.SizeBytes)
 if e!=nil{return t,e};if !targetMatches(t,j){return t,ErrSignalConflict};return t,nil
}

// The application persists PREPARED before a provider write, then retains
// exactly the same upload plan across disconnects, process/database restarts
// and ambiguous provider results. App deletion only withdraws presentation.
func(h *Handler) canonicalOperation(ctx context.Context,actor,id,action string)(media.Asset,[]byte,error){
 var empty media.Asset
 if h.canonical==nil||!uuidRE.MatchString(id)||!subjectRE.MatchString(actor){return empty,nil,ErrSignalForbidden}
 claims,ok:=mediaapi.AuthenticatedActor(ctx);if !ok||claims.Actor!=actor{return empty,nil,ErrSignalForbidden}
 capability:="media.upload";switch action{case "prepare","ingest","confirm":case "read":capability="media.read";case "retire":capability="media.retire";default:return empty,nil,ErrSignalInput}
 if !claims.Capabilities[capability]||!claims.Capabilities["media.smoke-signals"]||claims.ChainID!=h.canonical.ChainID||claims.Network!=h.canonical.Network||!claims.ExpiresAt.After(time.Now()){return empty,nil,ErrSignalForbidden}
 tx,e:=h.db.BeginTx(ctx,nil);if e!=nil{return empty,nil,e};defer tx.Rollback()
 status,e:=lockAuthor(ctx,tx,actor);if e!=nil{return empty,nil,e}
 j,e:=scanCanonical(tx.QueryRowContext(ctx,"SELECT "+canonicalColumns+" FROM smoke_signals.canonical_media WHERE upload_id=$1 AND subject=$2 FOR UPDATE",id,actor))
 if errors.Is(e,sql.ErrNoRows)&&action=="prepare"{
  if status!="active"{return empty,nil,ErrSignalForbidden}
  var pub,mime,sha string;var body []byte
  e=tx.QueryRowContext(ctx,`SELECT p.id::text,u.mime,u.content_sha,u.content FROM smoke_signals.rich_uploads u JOIN smoke_signals.publications p ON p.id=u.publication_id WHERE u.id=$1 AND p.author=$2 AND p.state='draft' AND p.audience='public' AND u.mime='video/mp4' AND u.content IS NOT NULL FOR UPDATE OF p,u`,id,actor).Scan(&pub,&mime,&sha,&body)
  if e!=nil{return empty,nil,e};if digestBytes(body)!=sha||len(body)==0{return empty,nil,ErrSignalConflict}
  if isWebM(body){mime="video/webm"}
  t,e:=h.canonical.Resolve(ctx,actor,id,sha,uint64(len(body)));if e!=nil{return empty,nil,e}
  a:=t.Draft
  if t.Driver==nil||len(t.Identity)!=64||a.ID!=id||!strings.EqualFold(a.OwnerRef,claims.Wallet)||a.Object.ShardRoot!=sha||a.Object.SizeBytes!=uint64(len(body))||a.Object.ShardIndex!=0||a.Visibility!=media.VisibilityPublic||a.MimeType!=mime||a.ProvenanceRef!="0x"+sha||a.State!=media.StateDraft||a.Revision!=1{return empty,nil,ErrSignalConflict}
  prepared,plan,e:=t.Driver.Prepare(ctx,a,"ss07:"+id);if e!=nil{return empty,nil,e}
  if !sameCanonicalAsset(a,prepared)||prepared.State!=media.StatePrepared||prepared.Revision!=2||plan.Version!=sdk.APIVersion||plan.Object!=a.Object||plan.IdempotencyKey!="ss07:"+id||plan.UploadID==""||prepared.UploadID!=plan.UploadID||prepared.ProviderID!=plan.ProviderID||prepared.NodeID!=plan.NodeID||prepared.ServiceID!=plan.ServiceID||plan.ProviderID==""||plan.NodeID==""||plan.ServiceID==""||plan.Preconditions.CommitmentID!=a.Object.CommitmentID||plan.Preconditions.AgreementID==""||plan.Preconditions.CapacityReservationID==""||plan.Endpoint!=""{return empty,nil,ErrSignalConflict}
  aa,e:=json.Marshal(prepared);if e!=nil{return empty,nil,e};pp,e:=json.Marshal(plan);if e!=nil{return empty,nil,e}
  if _,e=tx.ExecContext(ctx,"INSERT INTO smoke_signals.canonical_media(upload_id,publication_id,subject,target_hash,asset,plan,stage) VALUES($1,$2,$3,$4,$5,$6,'PREPARED')",id,pub,actor,t.Identity,string(aa),string(pp));e!=nil{return empty,nil,e}
  return prepared,nil,tx.Commit()
 }
 if e!=nil{return empty,nil,e}
 if !strings.EqualFold(j.Asset.OwnerRef,claims.Wallet){return empty,nil,ErrSignalForbidden}
 if action=="retire"{
  if !j.Withdrawn{return empty,nil,ErrSignalConflict}
  if j.Asset.State==media.StateDeleted{return j.Asset,nil,tx.Commit()}
 }else{
  if status!="active"||j.Withdrawn{return empty,nil,ErrSignalForbidden}
  var state,audience string
  e=tx.QueryRowContext(ctx,"SELECT state,audience FROM smoke_signals.publications WHERE id=$1 AND author=$2 FOR UPDATE",j.Publication,actor).Scan(&state,&audience);if e!=nil{return empty,nil,e}
  if action!="read"&&(state!="draft"||audience!="public"){return empty,nil,ErrSignalConflict}
  if action=="read"&&state=="deleted"{return empty,nil,ErrSignalForbidden}
 }
 t,e:=h.target(ctx,j);if e!=nil{return empty,nil,e}
 a:=j.Asset;var next media.Asset
 switch action{
 case "prepare":return a,nil,tx.Commit()
 case "ingest":
  if a.State==media.StateUploaded||a.State==media.StateReady{return a,nil,tx.Commit()};if a.State!=media.StatePrepared{return empty,nil,ErrSignalConflict}
  var body []byte;var sha string
  e=tx.QueryRowContext(ctx,"SELECT content,content_sha FROM smoke_signals.rich_uploads WHERE id=$1 AND publication_id=$2 FOR UPDATE",id,j.Publication).Scan(&body,&sha)
  if e!=nil{return empty,nil,e};if digestBytes(body)!=sha||sha!=a.Object.ShardRoot||uint64(len(body))!=a.Object.SizeBytes{return empty,nil,ErrSignalConflict}
  next,e=t.Driver.Upload(ctx,a,j.Plan,bytes.NewReader(body))
  if e==nil&&next.State!=media.StateUploaded{return empty,nil,ErrSignalConflict}
 case "confirm":
  if a.State==media.StateReady{return a,nil,tx.Commit()};if a.State!=media.StateUploaded{return empty,nil,ErrSignalConflict}
  next,e=t.Driver.Confirm(ctx,a);if e==nil&&next.State!=media.StateReady{return empty,nil,ErrSignalConflict}
 case "read":
  if a.State!=media.StateReady{return empty,nil,ErrSignalConflict}
  body,e:=t.Driver.Read(ctx,a);if e!=nil{return empty,nil,e};if digestBytes(body)!=a.Object.ShardRoot||uint64(len(body))!=a.Object.SizeBytes{return empty,nil,ErrSignalConflict}
  if e=tx.Commit();e!=nil{return empty,nil,e};return a,body,nil
 case "retire":
  next,e=t.Driver.Retire(ctx,a);if e==nil&&next.State!=media.StateDeleted{return empty,nil,ErrSignalConflict}
 }
 if e!=nil{return empty,nil,e}
 if !sameCanonicalAsset(a,next)||next.Revision!=a.Revision+1||next.UploadID!=a.UploadID||next.ProviderID!=a.ProviderID||next.NodeID!=a.NodeID||next.ServiceID!=a.ServiceID{return empty,nil,ErrSignalConflict}
 aa,e:=json.Marshal(next);if e!=nil{return empty,nil,e}
 if _,e=tx.ExecContext(ctx,"UPDATE smoke_signals.canonical_media SET asset=$2,stage=$3 WHERE upload_id=$1",id,string(aa),string(next.State));e!=nil{return empty,nil,e}
 return next,nil,tx.Commit()
}

func(h *Handler) serveCanonicalMedia(w http.ResponseWriter,r *http.Request,path string){
 if h.canonical==nil{deny(w,503);return}
 p:=strings.Split(path,"/");if len(p)!=3||!uuidRE.MatchString(p[1])||r.URL.RawQuery!=""||r.ContentLength!=0{deny(w,400);return}
 action:=p[2];capability:="media.upload"
 switch action{case "prepare","ingest","confirm":if r.Method!="POST"{deny(w,405);return}
 case "read":capability="media.read";if r.Method!="GET"&&r.Method!="HEAD"{deny(w,405);return}
 case "retire":capability="media.retire";if r.Method!="POST"{deny(w,405);return}
 default:deny(w,404);return}
 ctx,e:=h.BindCanonicalMediaActor(r,h.canonical.Verifier,h.canonical.ChainID,h.canonical.Network,capability);if e!=nil{deny(w,403);return}
 claims,_:=mediaapi.AuthenticatedActor(ctx)
 a,body,e:=h.canonicalOperation(ctx,claims.Actor,p[1],action);if e!=nil{signalError(w,e);return}
 if action=="read"{w.Header().Set("Content-Type",a.MimeType);w.Header().Set("Cross-Origin-Resource-Policy","same-origin");w.Header().Set("Content-Disposition","inline");http.ServeContent(w,r,"media",time.Time{},bytes.NewReader(body));return}
 reply(w,200,map[string]any{"state":a.State,"revision":a.Revision})
}

// Never fall back to locally staged bytes for a canonical attachment.
// A public delivery uses a current app audience check and the live canonical
// Rights/Storage read. Draft/withdrawn/private content is not projected here.
func(h *Handler) canonicalProjection(w http.ResponseWriter,r *http.Request,viewer,id,action string)(bool,error){
 ctx:=r.Context()
 var exists bool
 if e:=h.db.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM smoke_signals.canonical_media WHERE upload_id=$1)",id).Scan(&exists);e!=nil{return true,e}
 if !exists{return false,nil}
 if h.canonical==nil{return true,ErrInvalid}
 query:="SELECT j."+strings.ReplaceAll(canonicalColumns,",",",j.")+" FROM smoke_signals.canonical_media j JOIN smoke_signals.rich_uploads u ON u.id=j.upload_id JOIN smoke_signals.publications p ON p.id=j.publication_id WHERE j.upload_id=$1 AND j.stage='READY' AND NOT j.withdrawn AND p.state='published' AND p.audience='public' AND "+richVisible
 j,e:=scanCanonical(h.db.QueryRowContext(ctx,query,id,viewer));if e!=nil{return true,e}
 t,e:=h.target(ctx,j);if e!=nil{return true,e}
 body,e:=t.Driver.ReadPublicProjection(ctx,j.Asset);if e!=nil{return true,e}
 if digestBytes(body)!=j.Asset.Object.ShardRoot||uint64(len(body))!=j.Asset.Object.SizeBytes{return true,ErrSignalConflict}
 current,e:=scanCanonical(h.db.QueryRowContext(ctx,query,id,viewer));if e!=nil{return true,e};if current.Identity!=j.Identity||current.Asset!=j.Asset{return true,ErrSignalConflict}
 mime:=j.Asset.MimeType
 if action=="thumbnail"{
  var sha string
  e=h.db.QueryRowContext(ctx,"SELECT u.thumbnail,u.thumbnail_sha FROM smoke_signals.rich_uploads u JOIN smoke_signals.canonical_media j ON j.upload_id=u.id JOIN smoke_signals.publications p ON p.id=j.publication_id WHERE j.upload_id=$1 AND j.stage='READY' AND NOT j.withdrawn AND p.state='published' AND p.audience='public' AND "+richVisible,id,viewer).Scan(&body,&sha);if e!=nil{return true,e};if digestBytes(body)!=sha{return true,ErrSignalConflict};mime="image/png"
 }
 w.Header().Set("Content-Type",mime);w.Header().Set("Cross-Origin-Resource-Policy","same-origin");w.Header().Set("Content-Disposition","inline")
 http.ServeContent(w,r,"media",time.Time{},bytes.NewReader(body));return true,nil
}
