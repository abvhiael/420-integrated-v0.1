package shutterbud

import(
 "context"
 "net/http"
 "os"
 "path/filepath"
 "strconv"
 "strings"
 "time"
)
type darkroomPlacement struct{
 Revision int64 `json:"revision"`
 Target string `json:"target"`
 Kind string `json:"kind"`
 TargetRevision int64 `json:"targetRevision"`
 Slot int `json:"slot"`
 Alt string `json:"alt"`
}
func drPortrait(ctx context.Context,data []byte)bool{
 ctx,cancel:=context.WithTimeout(ctx,5*time.Second);defer cancel();dir,e:=os.MkdirTemp("","sb13-placement-");if e!=nil{return false};defer os.RemoveAll(dir)
 p:=filepath.Join(dir,"clip.webm");if os.WriteFile(p,data,0600)!=nil{return false}
 raw,e:=runDecoder(ctx,"ffprobe","-v","error","-max_alloc","67108864","-protocol_whitelist","file,pipe","-f","matroska","-select_streams","v:0","-show_entries","stream=width,height","-of","csv=p=0",p)
 if e!=nil{return false};v:=strings.Split(strings.TrimSpace(string(raw)),",");if len(v)!=2{return false};w,e1:=strconv.Atoi(v[0]);h,e2:=strconv.Atoi(v[1]);return e1==nil&&e2==nil&&w>0&&h>w&&w<=1080&&h<=1920
}
func(h *Handler) drPlace(w http.ResponseWriter,r *http.Request,ctx context.Context,actor,id string){
 var in darkroomPlacement
 if !strict(w,r,&in)||in.Revision<1||!subjectRE.MatchString(in.Target)||!drEnum(in.Kind,"post","visual")||in.Slot<1||in.Slot>10||!textOK(in.Alt,300,false)||strings.TrimSpace(in.Alt)==""||(in.Kind=="post"&&in.TargetRevision<1)||(in.Kind=="visual"&&in.TargetRevision!=0){deny(w,400);return}
 select{case decoderSlots<-struct{}{}:defer func(){<-decoderSlots}();default:deny(w,503);return}
 var source,sourceHash,norm,caption string;var data,cover []byte;var duration int;var rev int64
 e:=h.db.QueryRowContext(ctx,"SELECT d.source_mime,d.source_sha256,d.rendition_sha256,d.rendition,d.cover,d.duration_ms,d.captions,d.revision"+drOwned+" AND d.id=$2",actor,id).Scan(&source,&sourceHash,&norm,&data,&cover,&duration,&caption,&rev)
 if e!=nil{dbError(w,e);return};if rev!=in.Revision{deny(w,409);return};if norm!=digestVisual(data){deny(w,503);return}
 mime:="image/png";if source=="video/webm"{mime="video/webm";if in.Kind=="post"||duration<1||!validateCaptions(caption,duration){deny(w,400);return}}
 if e=h.drScan(ctx,data);e!=nil{pubError(w,e);return};if len(cover)>0{if e=h.drScan(ctx,cover);e!=nil{pubError(w,e);return}}
 portrait:=false;if mime=="video/webm"&&in.Kind=="visual"{portrait=drPortrait(ctx,data)}
 tx,e:=socialTx(ctx,h.db);if e!=nil{dbError(w,e);return};defer tx.Rollback()
 if e=active(ctx,tx,actor);e!=nil{pubError(w,e);return}
 var current string
 e=tx.QueryRowContext(ctx,"SELECT d.rendition_sha256"+drOwned+" AND d.id=$2 AND d.revision=$3",actor,id,rev).Scan(&current)
 if e!=nil||current!=norm{deny(w,409);return}
 if in.Kind=="post"{
  p,e:=getPost(ctx,tx,in.Target);if e!=nil{pubError(w,e);return};if p.Owner!=actor{deny(w,404);return};if p.State!="draft"||p.Revision!=in.TargetRevision{deny(w,409);return}
  var used int64;if e=tx.QueryRowContext(ctx,"SELECT COALESCE(sum(octet_length(i.content)),0) FROM shutterbud.post_images i JOIN shutterbud.posts p ON p.id=i.post_id WHERE p.owner=$1",actor).Scan(&used);e!=nil{dbError(w,e);return};if used+int64(len(data))>104857600{deny(w,403);return}
  if e=execPub(ctx,tx,"INSERT INTO shutterbud.post_images(post_id,slot,content,alt,original_sha256,normalized_sha256) VALUES($1,$2,$3,$4,$5,$6)",in.Target,in.Slot,data,in.Alt,sourceHash,norm);e!=nil{dbError(w,e);return}
  if e=bump(ctx,tx,in.Target);e!=nil{dbError(w,e);return}
 }else{
  kind,state,e:=visualOwner(ctx,tx,actor,in.Target);if e!=nil{pubError(w,e);return};if state!="draft"{deny(w,409);return};if kind=="reel"&&(mime!="video/webm"||in.Slot!=1||!portrait){deny(w,400);return}
  var used int64;e=tx.QueryRowContext(ctx,"SELECT COALESCE((SELECT sum(u.total) FROM shutterbud.visual_uploads u JOIN shutterbud.visuals v ON v.id=u.visual_id WHERE v.owner=$1 AND u.state='pending'),0)+COALESCE((SELECT sum(octet_length(f.content)+COALESCE(octet_length(f.preview),0)) FROM shutterbud.visual_frames f JOIN shutterbud.visuals v ON v.id=f.visual_id WHERE v.owner=$1),0)",actor).Scan(&used);if e!=nil{dbError(w,e);return};if used+int64(len(data)+len(cover))>visualQuota{deny(w,403);return}
  upload,e:=studioID();if e!=nil{dbError(w,e);return};var coverValue any;if len(cover)>0{coverValue=cover}
  if e=execPub(ctx,tx,"INSERT INTO shutterbud.visual_uploads(id,visual_id,slot,mime,total,digest,alt,captions,received,state) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$5,'complete')",upload,in.Target,in.Slot,mime,len(data),norm,in.Alt,caption);e!=nil{dbError(w,e);return}
  if e=execPub(ctx,tx,"INSERT INTO shutterbud.visual_frames(visual_id,slot,mime,content,alt,captions,duration_ms,preview,original_sha256,normalized_sha256) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)",in.Target,in.Slot,mime,data,in.Alt,caption,duration,coverValue,sourceHash,norm);e!=nil{dbError(w,e);return}
 }
 if e=tx.Commit();e!=nil{dbError(w,e);return}
 reply(w,200,map[string]any{"placed":true,"target":in.Target,"slot":in.Slot,"sourceSha256":sourceHash,"renditionSha256":norm})
}
