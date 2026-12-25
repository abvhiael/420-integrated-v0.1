package shutterbud

import (
 "bytes"
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "image"
 "image/png"
 "io"
 "net/http"
 "os"
 "os/exec"
 "path/filepath"
 "strconv"
 "strings"
 "time"

 mediaapi "github.com/420integrated/420-integrated/media/api"
 security "github.com/420integrated/420-integrated/media/security"
 media "github.com/420integrated/420-integrated/media/storage"
 sdk "github.com/420integrated/420-integrated/sdk/storage420"
 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
)

const canonicalPrefix="/api/v1/canonical-media/"
const canonicalQuota=128*1024*1024
var canonicalScanners=make(chan struct{},2)
type canonicalDB interface{QueryRowContext(context.Context,string,...any)*sql.Row}
// Resolver is trusted deployment composition, never a request-supplied endpoint
// or object/rights identity. It returns the actual verified Storage adapter.
type CanonicalMediaConfig struct{
 Verifier security.SessionVerifier
 ChainID uint64
 Network string
 ScanDB string
 Resolve func(context.Context,string,string,string,string,uint64)(media.CanonicalShutterBud,error)
}
func NewWithCanonicalMedia(ctx context.Context,db *sql.DB,auth *gateway.Gateway,c CanonicalMediaConfig)(*Handler,error){
 if c.Verifier==nil||c.Resolve==nil||c.ChainID==0||c.Network==""||strings.TrimSpace(c.Network)!=c.Network||!filepath.IsAbs(c.ScanDB){return nil,ErrInvalid}
 if e:=c.scannerReady();e!=nil{return nil,e};if e:=VideoToolsReady();e!=nil{return nil,e}
 return newHandler(ctx,db,auth,&c)
}
func(c CanonicalMediaConfig) scannerReady()error{
 if _,e:=exec.LookPath("clamscan");e!=nil{return security.ErrScannerUnavailable}
 s,e:=os.Stat(c.ScanDB);if e!=nil||!(s.IsDir()||s.Mode().IsRegular()){return security.ErrScannerUnavailable};return nil
}
func(c CanonicalMediaConfig) scan(ctx context.Context,b []byte)error{
 if len(b)<1||len(b)>maxVisualVideo{return ErrInvalid};if e:=c.scannerReady();e!=nil{return e}
 select{case canonicalScanners<-struct{}{}:defer func(){<-canonicalScanners}();default:return security.ErrScannerUnavailable}
 cctx,cancel:=context.WithTimeout(ctx,20*time.Second);defer cancel()
 cmd:=exec.CommandContext(cctx,"clamscan","--database="+c.ScanDB,"--no-summary","--max-filesize=12M","--max-scansize=24M","--alert-exceeds-max=yes","-")
 cmd.Env=[]string{"PATH="+os.Getenv("PATH"),"LANG=C","LC_ALL=C","HOME=/nonexistent"}
 cmd.Stdin=bytes.NewReader(b);cmd.Stdout=io.Discard;cmd.Stderr=io.Discard
 e:=cmd.Run();if e==nil{return nil};var exit *exec.ExitError;if errors.As(e,&exit)&&exit.ExitCode()==1{return ErrInvalid};return security.ErrScannerUnavailable
}
func(h *Handler) scanIncoming(ctx context.Context,r *http.Request)error{
 required,e:=canonicalRequired(ctx,h.db);if e!=nil{return e};if !required{return nil};if h.canonical==nil{return security.ErrScannerUnavailable}
 data,e:=io.ReadAll(io.LimitReader(r.Body,maxImage+1));if e!=nil||len(data)>maxImage{return ErrInvalid}
 if e=h.canonical.scan(ctx,data);e!=nil{return e};r.Body=io.NopCloser(bytes.NewReader(data));return nil
}
// EnableCanonicalMedia is an explicit operator-side transition. Do not switch
// a live restricted database while published/scheduled media is unqualified.
func EnableCanonicalMedia(ctx context.Context,db *sql.DB)error{
 if e:=ownDB(ctx,db);e!=nil{return e};tx,e:=socialTx(ctx,db);if e!=nil{return e};defer tx.Rollback()
 on,e:=canonicalRequired(ctx,tx);if e!=nil{return e};if on{return tx.Commit()}
 var safe bool;e=tx.QueryRowContext(ctx,`SELECT NOT EXISTS(SELECT 1 FROM shutterbud.posts p JOIN shutterbud.post_images f ON f.post_id=p.id WHERE p.state IN ('published','scheduled'))
 AND NOT EXISTS(SELECT 1 FROM shutterbud.visuals v JOIN shutterbud.visual_frames f ON f.visual_id=v.id WHERE v.state IN ('published','expired'))`).Scan(&safe);if e!=nil{return e};if !safe{return errConflict}
 if e=execPub(ctx,tx,"UPDATE shutterbud.canonical_media_policy SET required=true WHERE singleton");e!=nil{return e};return tx.Commit()
}
func canonicalRequired(ctx context.Context,db canonicalDB)(bool,error){
 var required bool;e:=db.QueryRowContext(ctx,"SELECT required FROM shutterbud.canonical_media_policy WHERE singleton").Scan(&required);return required,e
}
func canonicalMediaReady(ctx context.Context,db *sql.DB)error{
 var ok bool;e:=db.QueryRowContext(ctx,`SELECT has_table_privilege(current_user,'shutterbud.canonical_media_policy','SELECT')
 AND NOT has_table_privilege(current_user,'shutterbud.canonical_media_policy','UPDATE')
 AND NOT has_table_privilege(current_user,'shutterbud.canonical_media_policy','INSERT')
 AND NOT has_table_privilege(current_user,'shutterbud.canonical_media_policy','DELETE')
 AND NOT has_table_privilege(current_user,'shutterbud.canonical_media_policy','TRUNCATE')
 AND has_table_privilege(current_user,'shutterbud.canonical_media','SELECT')
 AND has_table_privilege(current_user,'shutterbud.canonical_media','INSERT')
 AND has_column_privilege(current_user,'shutterbud.canonical_media','stage','UPDATE')
 AND has_column_privilege(current_user,'shutterbud.canonical_media','withdrawn','UPDATE')
 AND NOT has_table_privilege(current_user,'shutterbud.canonical_media','DELETE')
 AND NOT has_table_privilege(current_user,'shutterbud.canonical_media','TRUNCATE')
 AND NOT has_column_privilege(current_user,'shutterbud.canonical_media','subject','UPDATE')
 AND NOT has_column_privilege(current_user,'shutterbud.canonical_media','id','UPDATE')
 AND NOT has_column_privilege(current_user,'shutterbud.canonical_media','kind','UPDATE')
 AND NOT has_column_privilege(current_user,'shutterbud.canonical_media','source_id','UPDATE')
 AND NOT has_column_privilege(current_user,'shutterbud.canonical_media','slot','UPDATE')
 AND NOT has_column_privilege(current_user,'shutterbud.canonical_media','rendition','UPDATE')
 AND NOT has_column_privilege(current_user,'shutterbud.canonical_media','sha256','UPDATE')
 AND NOT has_column_privilege(current_user,'shutterbud.canonical_media','source_sha256','UPDATE')
 AND NOT has_column_privilege(current_user,'shutterbud.canonical_media','parent_id','UPDATE')
 AND NOT has_column_privilege(current_user,'shutterbud.canonical_media','size_bytes','UPDATE')
 AND NOT has_column_privilege(current_user,'shutterbud.canonical_media','mime','UPDATE')
 AND NOT has_column_privilege(current_user,'shutterbud.canonical_media','scanner','UPDATE')`).Scan(&ok);if e!=nil{return e};if !ok{return ErrInvalid};return nil
}
func requireCanonicalFrames(ctx context.Context,tx *sql.Tx,kind,id string,config *CanonicalMediaConfig)error{
 required,e:=canonicalRequired(ctx,tx);if e!=nil||!required{return e}
 source:="SELECT slot,'image/png' AS mime FROM shutterbud.post_images WHERE post_id=$1"
 if kind=="visual"{source="SELECT slot,mime FROM shutterbud.visual_frames WHERE visual_id=$1"}
 var ready bool;e=tx.QueryRowContext(ctx,`SELECT NOT EXISTS(SELECT 1 FROM (`+source+`) f CROSS JOIN LATERAL
 (SELECT unnest(CASE WHEN f.mime='video/webm' THEN ARRAY['main','preview','low'] ELSE ARRAY['main','preview'] END) AS rendition) r
 WHERE NOT EXISTS(SELECT 1 FROM shutterbud.canonical_media j WHERE j.kind=$2 AND j.source_id=$1 AND j.slot=f.slot AND j.rendition=r.rendition AND j.stage='READY' AND NOT j.withdrawn))`,id,kind).Scan(&ready);if e!=nil{return e};if !ready||config==nil{return errConflict}
 rows,e:=tx.QueryContext(ctx,"SELECT "+journalCols+" FROM shutterbud.canonical_media WHERE kind=$1 AND source_id=$2 AND NOT withdrawn AND stage='READY' ORDER BY id",kind,id);if e!=nil{return e}
 journals:=[]canonicalJournal{};for rows.Next(){j,e:=readJournal(rows);if e!=nil{rows.Close();return e};journals=append(journals,j)};e=rows.Err();rows.Close();if e!=nil{return e}
 for _,j:=range journals{v,_,_,e:=config.target(ctx,j);if e!=nil{return e};if e=v.VerifyReady(ctx,j.Asset);e!=nil{return e}}
 return nil
}
type rendition struct{kind,mime string;data []byte}
func imageThumbnail(data []byte)([]byte,error){
 im,e:=png.Decode(bytes.NewReader(data));if e!=nil{return nil,ErrInvalid}
 b:=im.Bounds();w,h:=b.Dx(),b.Dy();if w<1||h<1||w>1600||h>1600{return nil,ErrInvalid}
 tw,th:=w,h;if w>=h&&w>320{tw=320;th=h*320/w}else if h>w&&h>320{th=320;tw=w*320/h};if tw<1{tw=1};if th<1{th=1}
 out:=image.NewNRGBA(image.Rect(0,0,tw,th))
 for y:=0;y<th;y++{for x:=0;x<tw;x++{out.Set(x,y,im.At(b.Min.X+x*w/tw,b.Min.Y+y*h/th))}}
 var buf bytes.Buffer;if e=png.Encode(&buf,out);e!=nil||buf.Len()>maxImage{return nil,ErrInvalid};return buf.Bytes(),nil
}
func lowVideo(ctx context.Context,b []byte)([]byte,error){
 ctx,cancel:=context.WithTimeout(ctx,25*time.Second);defer cancel()
 dir,e:=os.MkdirTemp("","sb07-rendition-");if e!=nil{return nil,e};defer os.RemoveAll(dir)
 in,out:=filepath.Join(dir,"source.webm"),filepath.Join(dir,"low.webm")
 if e=os.WriteFile(in,b,0600);e!=nil{return nil,e}
 _,e=runDecoder(ctx,"ffmpeg","-nostdin","-v","error","-xerror","-max_alloc","67108864","-threads","1","-protocol_whitelist","file,pipe","-f","matroska","-i",in,"-map","0:v:0","-map","0:a:0?","-map_metadata","-1","-map_chapters","-1","-t","60","-vf","scale='min(360,iw)':-2","-c:v","libvpx","-threads","2","-deadline","realtime","-cpu-used","6","-b:v","250k","-c:a","libopus","-b:a","32k","-fs",strconv.Itoa(maxVisualVideo),"-f","webm",out)
 if e!=nil{return nil,e};data,e:=os.ReadFile(out);if e!=nil||len(data)<4||len(data)>maxVisualVideo||!bytes.Equal(data[:4],[]byte{0x1a,0x45,0xdf,0xa3}){return nil,ErrInvalid}
 return data,nil
}
func stagedSource(ctx context.Context,db canonicalDB,actor,kind,id string,slot int)(string,[]byte,[]byte,error){
 var mime string;var content,preview []byte
 q:=`SELECT 'image/png',i.content,NULL::bytea FROM shutterbud.post_images i JOIN shutterbud.posts p ON p.id=i.post_id WHERE p.id=$1 AND i.slot=$2 AND p.owner=$3 AND p.state='draft'`
 if kind=="visual"{q=`SELECT f.mime,f.content,f.preview FROM shutterbud.visual_frames f JOIN shutterbud.visuals v ON v.id=f.visual_id WHERE v.id=$1 AND f.slot=$2 AND v.owner=$3 AND v.state='draft'`}
 e:=db.QueryRowContext(ctx,q,id,slot,actor).Scan(&mime,&content,&preview);if errors.Is(e,sql.ErrNoRows){e=errMissing};return mime,content,preview,e
}
func(h *Handler) stageCanonical(ctx context.Context,actor,kind,id string,slot int)error{
 if e:=active(ctx,h.db,actor);e!=nil{return e}
 mime,content,preview,e:=stagedSource(ctx,h.db,actor,kind,id,slot);if e!=nil{return e}
 sourceSHA:=digestVisual(content)
 var existing int
 if e=h.db.QueryRowContext(ctx,"SELECT count(*) FROM shutterbud.canonical_media WHERE subject=$1 AND kind=$2 AND source_id=$3 AND slot=$4 AND NOT withdrawn",actor,kind,id,slot).Scan(&existing);e!=nil{return e}
 if existing>0{return nil}
 select{case decoderSlots<-struct{}{}:defer func(){<-decoderSlots}();default:return security.ErrScannerUnavailable}
 if e=h.canonical.scan(ctx,content);e!=nil{return e}
 items:=[]rendition{{"main",mime,content}}
 if mime=="image/png"{preview,e=imageThumbnail(content);if e!=nil{return e}}else if mime=="video/webm"{low,err:=lowVideo(ctx,content);if err!=nil{return err};items=append(items,rendition{"low","video/webm",low})}else{return ErrInvalid}
 items=append(items,rendition{"preview","image/png",preview})
 for _,v:=range items[1:]{if e=h.canonical.scan(ctx,v.data);e!=nil{return e}}
 tx,e:=socialTx(ctx,h.db);if e!=nil{return e};defer tx.Rollback()
 if e=active(ctx,tx,actor);e!=nil{return e}
 m,b,p,e:=stagedSource(ctx,tx,actor,kind,id,slot);if e!=nil{return e};if m!=mime||!bytes.Equal(b,content)||(mime=="video/webm"&&!bytes.Equal(p,preview)){return errConflict}
 if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM shutterbud.canonical_media WHERE subject=$1 AND kind=$2 AND source_id=$3 AND slot=$4 AND NOT withdrawn",actor,kind,id,slot).Scan(&existing);e!=nil{return e};if existing>0{return tx.Commit()}
 var used int64;e=tx.QueryRowContext(ctx,"SELECT COALESCE(sum(octet_length(staged)),0) FROM shutterbud.canonical_media WHERE subject=$1",actor).Scan(&used);if e!=nil{return e}
 var parent string
 for _,v:=range items{used+=int64(len(v.data));if used>canonicalQuota{return errDenied}
  var row string
  if e=tx.QueryRowContext(ctx,`INSERT INTO shutterbud.canonical_media(subject,kind,source_id,slot,rendition,mime,sha256,size_bytes,source_sha256,scanner,staged,parent_id)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,'clamscan-operator-db',$10,NULLIF($11,'')::uuid) RETURNING id::text`,actor,kind,id,slot,v.kind,v.mime,digestVisual(v.data),len(v.data),sourceSHA,v.data,parent).Scan(&row);e!=nil{return e}
  if v.kind=="main"{parent=row}
 }
 return tx.Commit()
}
type canonicalJournal struct{
 ID,Subject,Kind,Source,Rendition,MIME,SHA,SourceSHA,Stage,Target,Parent string
 Slot int
 Size uint64
 Withdrawn bool
 Asset media.Asset
 Plan sdk.UploadPlan
}
const journalCols="id::text,subject,kind,source_id::text,slot,rendition,mime,sha256,size_bytes,source_sha256,stage,COALESCE(target_hash,''),COALESCE(parent_id::text,''),withdrawn,COALESCE(asset,'{}'::jsonb),COALESCE(plan,'{}'::jsonb)"
func readJournal(s interface{Scan(...any)error})(canonicalJournal,error){
 var j canonicalJournal;var a,p []byte;e:=s.Scan(&j.ID,&j.Subject,&j.Kind,&j.Source,&j.Slot,&j.Rendition,&j.MIME,&j.SHA,&j.Size,&j.SourceSHA,&j.Stage,&j.Target,&j.Parent,&j.Withdrawn,&a,&p);if errors.Is(e,sql.ErrNoRows){e=errMissing};if e!=nil{return j,e}
 if json.Unmarshal(a,&j.Asset)!=nil||json.Unmarshal(p,&j.Plan)!=nil{return j,ErrInvalid};if j.Stage!="STAGED"&&(string(j.Asset.State)!=j.Stage||j.Asset.ID!=j.ID||j.Asset.MimeType!=j.MIME||j.Asset.Object.ShardRoot!=j.SHA||j.Asset.Object.SizeBytes!=j.Size||j.Asset.DerivativeOf!=j.Parent){return j,ErrInvalid};return j,nil
}
func(c *CanonicalMediaConfig) target(ctx context.Context,j canonicalJournal)(media.CanonicalShutterBud,media.Asset,string,error){
 v,e:=c.Resolve(ctx,j.Subject,j.ID,j.MIME,j.SHA,j.Size);if e!=nil{return v,media.Asset{},"",e}
 t:=v.Transport
 if t.AssetID!=j.ID||t.Placement.Object.ShardRoot!=j.SHA||t.Placement.Object.SizeBytes!=j.Size||t.Placement.Object.ShardIndex!=0{return v,media.Asset{},"",errConflict}
 raw,e:=json.Marshal(struct{Placement any;Binding any;MIME string}{t.Placement,t.Binding,j.MIME});if e!=nil{return v,media.Asset{},"",e}
 hash:=digestVisual(raw)
 a:=media.Asset{ID:j.ID,OwnerRef:t.Placement.Consumer,MimeType:j.MIME,Object:sdk.ObjectRef(t.Placement.Object),Visibility:media.VisibilityPrivate,ProvenanceRef:"0x"+j.SHA,DerivativeOf:j.Parent,State:media.StateDraft,Revision:1}
 if j.Target!=""&&(hash!=j.Target||!sameCanonicalIdentity(a,j.Asset)){return v,a,hash,errConflict}
 return v,a,hash,nil
}
func sameCanonicalIdentity(a,b media.Asset)bool{return a.ID==b.ID&&a.OwnerRef==b.OwnerRef&&a.MimeType==b.MimeType&&a.Object==b.Object&&a.Visibility==b.Visibility&&a.ProvenanceRef==b.ProvenanceRef&&a.DerivativeOf==b.DerivativeOf}
func sameCanonicalTransport(a,b media.Asset)bool{return a.UploadID==b.UploadID&&a.ProviderID==b.ProviderID&&a.NodeID==b.NodeID&&a.ServiceID==b.ServiceID}
func(h *Handler) canonicalOperation(ctx context.Context,actor,id,action string)(canonicalJournal,[]byte,error){
 var empty canonicalJournal
 claims,ok:=mediaapi.AuthenticatedActor(ctx);if !ok||claims.Actor!=actor{return empty,nil,errDenied}
 tx,e:=socialTx(ctx,h.db);if e!=nil{return empty,nil,e};defer tx.Rollback()
 j,e:=readJournal(tx.QueryRowContext(ctx,"SELECT "+journalCols+" FROM shutterbud.canonical_media WHERE id=$1 AND subject=$2 FOR UPDATE",id,actor));if e!=nil{return empty,nil,e}
 if action=="retire"{if !j.Withdrawn{return empty,nil,errConflict};if j.Stage=="STAGED"||j.Stage=="DELETED"{if j.Stage=="DELETED"&&!strings.EqualFold(j.Asset.OwnerRef,claims.Wallet){return empty,nil,errDenied};return j,nil,tx.Commit()}}else{
  if e=active(ctx,tx,actor);e!=nil{return empty,nil,e};if j.Withdrawn{return empty,nil,errMissing}
  if action!="read"{_,b,_,err:=stagedSource(ctx,tx,actor,j.Kind,j.Source,j.Slot);if err!=nil{return empty,nil,err};if digestVisual(b)!=j.SourceSHA{return empty,nil,errConflict}}
 }
 v,draft,hash,e:=h.canonical.target(ctx,j);if e!=nil{return empty,nil,e}
 if !strings.EqualFold(draft.OwnerRef,claims.Wallet){return empty,nil,errDenied}
 if action=="prepare"{
  if j.Stage!="STAGED"{return j,nil,tx.Commit()}
  if j.Parent!=""{
   parent,e:=readJournal(tx.QueryRowContext(ctx,"SELECT "+journalCols+" FROM shutterbud.canonical_media WHERE id=$1 AND subject=$2 AND kind=$3 AND source_id=$4 AND slot=$5 AND rendition='main' AND NOT withdrawn AND stage IN ('PREPARED','UPLOADED','READY')",j.Parent,actor,j.Kind,j.Source,j.Slot));if e!=nil{return empty,nil,errConflict}
   if e=media.ValidateDerivative(parent.Asset,draft);e!=nil{return empty,nil,errConflict}
  }
  a,p,e:=v.Prepare(ctx,draft,"sb07:"+j.ID);if e!=nil{return empty,nil,e}
  if !sameCanonicalIdentity(draft,a)||a.State!=media.StatePrepared||a.Revision!=2||p.Version!=sdk.APIVersion||p.IdempotencyKey!="sb07:"+j.ID||p.Object!=a.Object||p.UploadID==""||p.ProviderID==""||p.NodeID==""||p.ServiceID==""||p.Endpoint!=""||p.UploadID!=a.UploadID||p.ProviderID!=a.ProviderID||p.NodeID!=a.NodeID||p.ServiceID!=a.ServiceID||p.Preconditions.CommitmentID!=a.Object.CommitmentID||p.Preconditions.AgreementID==""||p.Preconditions.CapacityReservationID==""{return empty,nil,errConflict}
  aa,e:=json.Marshal(a);if e!=nil{return empty,nil,e};pp,e:=json.Marshal(p);if e!=nil{return empty,nil,e}
  if e=execPub(ctx,tx,"UPDATE shutterbud.canonical_media SET target_hash=$2,asset=$3,plan=$4,commitment=$5,stage='PREPARED' WHERE id=$1",id,hash,string(aa),string(pp),a.Object.CommitmentID);e!=nil{return empty,nil,e}
  j.Asset=a;j.Plan=p;j.Stage=string(a.State);j.Target=hash;return j,nil,tx.Commit()
 }
 a:=j.Asset;var next media.Asset
 switch action{
 case "ingest":
  if j.Stage=="UPLOADED"||j.Stage=="READY"{return j,nil,tx.Commit()};if j.Stage!="PREPARED"{return empty,nil,errConflict}
  var body []byte;e=tx.QueryRowContext(ctx,"SELECT staged FROM shutterbud.canonical_media WHERE id=$1",id).Scan(&body);if e!=nil{return empty,nil,e};if uint64(len(body))!=j.Size||digestVisual(body)!=j.SHA{return empty,nil,errConflict}
  next,e=v.Upload(ctx,a,j.Plan,bytes.NewReader(body));if e==nil&&next.State!=media.StateUploaded{return empty,nil,errConflict}
 case "confirm":
  if j.Stage=="READY"{return j,nil,tx.Commit()};if j.Stage!="UPLOADED"{return empty,nil,errConflict}
  next,e=v.Confirm(ctx,a);if e==nil&&next.State!=media.StateReady{return empty,nil,errConflict}
 case "read":
  if j.Stage!="READY"{return empty,nil,errConflict}
  var allowed bool
  q:="SELECT shutterbud.post_visible($1,$2)"
  if j.Kind=="visual"{q="SELECT shutterbud.visual_live($1,$2) OR EXISTS(SELECT 1 FROM shutterbud.visuals WHERE id=$1 AND owner=$2 AND state='draft' AND shutterbud.safety_visible('visual',id::text,$2))"}
  if e=tx.QueryRowContext(ctx,q,j.Source,actor).Scan(&allowed);e!=nil{return empty,nil,e};if !allowed{return empty,nil,errMissing}
  body,e:=v.Read(ctx,a);if e!=nil{return empty,nil,e};if uint64(len(body))!=j.Size||digestVisual(body)!=j.SHA{return empty,nil,errConflict};if e=tx.Commit();e!=nil{return empty,nil,e};return j,body,nil
 case "retire":
  next,e=v.Retire(ctx,a);if e==nil&&next.State!=media.StateDeleted{return empty,nil,errConflict}
 default:return empty,nil,ErrInvalid
 }
 if e!=nil{return empty,nil,e};if !sameCanonicalIdentity(a,next)||!sameCanonicalTransport(a,next)||next.Revision!=a.Revision+1{return empty,nil,errConflict}
 raw,e:=json.Marshal(next);if e!=nil{return empty,nil,e}
 if e=execPub(ctx,tx,"UPDATE shutterbud.canonical_media SET asset=$2,stage=$3,staged=CASE WHEN $3 IN ('READY','DELETED') THEN NULL ELSE staged END WHERE id=$1",id,string(raw),string(next.State));e!=nil{return empty,nil,e}
 j.Asset=next;j.Stage=string(next.State);return j,nil,tx.Commit()
}
func canonicalErr(w http.ResponseWriter,e error){
 if errors.Is(e,security.ErrSessionRequired)||errors.Is(e,security.ErrSessionScope)||errors.Is(e,security.ErrSessionExpired)||errors.Is(e,media.ErrAccessDenied){deny(w,403);return};if errors.Is(e,media.ErrDependencyMismatch){deny(w,409);return};pubError(w,e)
}
func(h *Handler) serveCanonical(w http.ResponseWriter,r *http.Request,ctx context.Context,actor string)bool{
 if !strings.HasPrefix(r.URL.Path,canonicalPrefix){return false}
 if r.ContentLength!=0{deny(w,400);return true}
 required,e:=canonicalRequired(ctx,h.db);if e!=nil{dbError(w,e);return true}
 path:=strings.TrimPrefix(r.URL.Path,canonicalPrefix)
 if path=="status"&&r.Method=="GET"{
  after,ok:=pageAfter(r);if !ok{deny(w,400);return true}
  if !required{reply(w,200,map[string]any{"required":false,"items":[]any{}});return true}
  rows,e:=readJSON(ctx,h.db,`SELECT COALESCE(jsonb_agg(x ORDER BY id),'[]'::jsonb) FROM (SELECT id,jsonb_build_object('id',id,'kind',kind,'source',source_id,'slot',slot,'rendition',rendition,'parent',parent_id,'mime',mime,'sha256',sha256,'size',size_bytes,'stage',stage,'withdrawn',withdrawn) AS x FROM shutterbud.canonical_media WHERE subject=$1 AND id>$2::uuid ORDER BY id LIMIT 100) j`,actor,after);if e!=nil{dbError(w,e);return true}
  reply(w,200,map[string]any{"required":true,"items":rows});return true
 }
 if r.URL.RawQuery!=""{deny(w,400);return true}
 if !required||h.canonical==nil{deny(w,503);return true}
 p:=strings.Split(path,"/")
 if len(p)==4&&(p[0]=="post"||p[0]=="visual")&&subjectRE.MatchString(p[1])&&p[3]=="stage"{
  if r.Method!="POST"{deny(w,405);return true};slot,e:=strconv.Atoi(p[2]);if e!=nil||slot<1||slot>10||strconv.Itoa(slot)!=p[2]{deny(w,400);return true}
  if e=h.stageCanonical(ctx,actor,p[0],p[1],slot);e!=nil{canonicalErr(w,e);return true};reply(w,200,map[string]bool{"staged":true});return true
 }
 if len(p)!=2||!subjectRE.MatchString(p[0]){deny(w,404);return true}
 action:=p[1];cap:="media.upload"
 switch action{case "prepare","ingest","confirm":if r.Method!="POST"{deny(w,405);return true}
 case "retire":cap="media.retire";if r.Method!="POST"{deny(w,405);return true}
 case "read":cap="media.read";if r.Method!="GET"&&r.Method!="HEAD"{deny(w,405);return true}
 default:deny(w,404);return true}
 v:=r.Header.Values("Authorization");if len(v)!=1||!strings.HasPrefix(v[0],"Bearer ")||strings.ContainsAny(strings.TrimPrefix(v[0],"Bearer ")," \t\r\n,"){deny(w,403);return true}
 ctx,e=mediaapi.BindShutterBudActor(ctx,h.canonical.Verifier,strings.TrimPrefix(v[0],"Bearer "),actor,h.canonical.ChainID,h.canonical.Network,cap,time.Now().UTC());if e!=nil{canonicalErr(w,e);return true}
 j,data,e:=h.canonicalOperation(ctx,actor,p[0],action);if e!=nil{canonicalErr(w,e);return true}
 if action=="read"{w.Header().Set("Content-Type",j.MIME);http.ServeContent(w,r,"",time.Time{},bytes.NewReader(data));return true}
 reply(w,200,map[string]any{"id":j.ID,"stage":j.Stage,"withdrawn":j.Withdrawn});return true
}
func(h *Handler) canonicalFrame(w http.ResponseWriter,r *http.Request,ctx context.Context,actor,kind,id,highlight string,slot int,rendition string)bool{
 required,e:=canonicalRequired(ctx,h.db);if e!=nil{dbError(w,e);return true};if !required{return false}
 if h.canonical==nil{deny(w,503);return true}
 mobile:=kind=="visual"&&rendition=="mobile"
 if rendition=="media"||mobile{rendition="main"}
 // Actual app visibility remains authoritative for delivery, not a caller's
 // claimed wallet, object reference or possession of a canonical identifier.
 q:="SELECT "+journalCols+" FROM shutterbud.canonical_media WHERE kind=$1 AND source_id=$2 AND slot=$3 AND rendition=$4 AND stage='READY' AND NOT withdrawn AND "
 args:=[]any{kind,id,slot,rendition,actor}
 if kind=="post"{q+="shutterbud.post_visible(source_id,$5) AND EXISTS(SELECT 1 FROM shutterbud.posts p WHERE p.id=source_id AND (p.state='published' OR p.owner=$5))"}else if highlight!=""{q+="shutterbud.highlight_access($6,source_id,$5)";args=append(args,highlight)}else{q+="(shutterbud.visual_live(source_id,$5) OR EXISTS(SELECT 1 FROM shutterbud.visuals v WHERE v.id=source_id AND v.owner=$5 AND v.state='draft' AND shutterbud.safety_visible('visual',v.id::text,$5)))"}
 j,e:=readJournal(h.db.QueryRowContext(ctx,q,args...));if e!=nil{canonicalErr(w,e);return true}
 v,_,_,e:=h.canonical.target(ctx,j);if e!=nil{canonicalErr(w,e);return true}
 cookie,e:=r.Cookie(gateway.CookieSession);if e!=nil{deny(w,403);return true}
 auth:=func(c context.Context)(sdk.ReadAccess,error){
  current,e:=h.auth.Current(c,r);if e!=nil||current!=actor{return sdk.ReadAccess{},errDenied}
  now,e:=readJournal(h.db.QueryRowContext(c,q,args...));if e!=nil||now.ID!=j.ID||now.Asset!=j.Asset||now.Target!=j.Target{return sdk.ReadAccess{},errDenied}
  return media.ReadAccess(now.Asset,actor,digestVisual([]byte(cookie.Value)))
 }
 data,e:=v.ReadAppProjection(ctx,j.Asset,auth);if e!=nil{canonicalErr(w,e);return true};if uint64(len(data))!=j.Size||digestVisual(data)!=j.SHA{deny(w,409);return true}
 mime:=j.MIME
 if mobile{
  if mime!="video/webm"{deny(w,404);return true}
  converted,e:=mobileVideo(ctx,data);if e!=nil{pubError(w,e);return true}
  // Revalidate canonical Rights and app visibility after conversion; a revoked
  // or replaced asset cannot escape through the compatibility rendition.
  again,e:=v.ReadAppProjection(ctx,j.Asset,auth);if e!=nil||digestVisual(again)!=j.SHA{deny(w,404);return true}
  data=converted;mime="video/mp4"
 }
 w.Header().Set("Content-Type",mime);w.Header().Set("Cross-Origin-Resource-Policy","same-origin");http.ServeContent(w,r,"",time.Time{},bytes.NewReader(data));return true
}
