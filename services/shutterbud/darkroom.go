package shutterbud

import (
 "bytes"
 "context"
 "database/sql"
 "encoding/base64"
 "encoding/json"
 "io"
 "net/http"
 "strconv"
 "strings"
 "time"
)

const darkroomQuota=100*1024*1024
const darkroomMaxDrafts=20
const darkroomPath="/api/v1/darkroom"
type DarkroomDraft struct{
 ID string `json:"id"`
 SourceMIME string `json:"sourceMime"`
 SourceSHA256 string `json:"sourceSha256"`
 BaselineSHA256 string `json:"baselineSha256"`
 RenditionSHA256 string `json:"renditionSha256"`
 SourceDuration int `json:"sourceDuration"`
 Duration int `json:"duration"`
 Revision int64 `json:"revision"`
 Recipe DarkroomRecipe `json:"recipe"`
 UpdatedAt time.Time `json:"updatedAt"`
}
const drColumns="d.id::text,d.source_mime,d.source_sha256,d.baseline_sha256,d.rendition_sha256,d.source_duration,d.duration_ms,d.revision,d.recipe,d.updated_at"
const drOwned=" FROM shutterbud.darkroom_drafts d JOIN shutterbud.profiles p ON p.subject=d.owner WHERE d.owner=$1 AND p.status='active'"
func drRead(s interface{Scan(...any)error})(DarkroomDraft,error){
 var d DarkroomDraft;var recipe []byte
 e:=s.Scan(&d.ID,&d.SourceMIME,&d.SourceSHA256,&d.BaselineSHA256,&d.RenditionSHA256,&d.SourceDuration,&d.Duration,&d.Revision,&recipe,&d.UpdatedAt)
 if e!=nil{return d,e};if json.Unmarshal(recipe,&d.Recipe)!=nil||!d.Recipe.valid(d.SourceDuration){return d,ErrInvalid};return d,nil
}
func darkroomReady(ctx context.Context,db *sql.DB)error{
 var ok bool
 e:=db.QueryRowContext(ctx,`SELECT has_table_privilege(current_user,'shutterbud.darkroom_drafts','SELECT') AND has_table_privilege(current_user,'shutterbud.darkroom_drafts','INSERT') AND has_table_privilege(current_user,'shutterbud.darkroom_drafts','DELETE') AND NOT has_table_privilege(current_user,'shutterbud.darkroom_drafts','TRUNCATE')
 AND NOT has_column_privilege(current_user,'shutterbud.darkroom_drafts','id','UPDATE')
 AND NOT has_column_privilege(current_user,'shutterbud.darkroom_drafts','owner','UPDATE')
 AND NOT has_column_privilege(current_user,'shutterbud.darkroom_drafts','source_mime','UPDATE')
 AND NOT has_column_privilege(current_user,'shutterbud.darkroom_drafts','source_bytes','UPDATE')
 AND NOT has_column_privilege(current_user,'shutterbud.darkroom_drafts','source_sha256','UPDATE')
 AND NOT has_column_privilege(current_user,'shutterbud.darkroom_drafts','baseline','UPDATE')
 AND NOT has_column_privilege(current_user,'shutterbud.darkroom_drafts','baseline_sha256','UPDATE')
 AND NOT has_column_privilege(current_user,'shutterbud.darkroom_drafts','source_duration','UPDATE')
 AND NOT has_column_privilege(current_user,'shutterbud.darkroom_drafts','source_captions','UPDATE')
 AND has_column_privilege(current_user,'shutterbud.darkroom_drafts','recipe','UPDATE')
 AND has_column_privilege(current_user,'shutterbud.darkroom_drafts','rendition','UPDATE')
 AND has_column_privilege(current_user,'shutterbud.darkroom_drafts','rendition_sha256','UPDATE')
 AND has_column_privilege(current_user,'shutterbud.darkroom_drafts','cover','UPDATE')
 AND has_column_privilege(current_user,'shutterbud.darkroom_drafts','duration_ms','UPDATE')
 AND has_column_privilege(current_user,'shutterbud.darkroom_drafts','captions','UPDATE')
 AND has_column_privilege(current_user,'shutterbud.darkroom_drafts','revision','UPDATE')
 AND has_column_privilege(current_user,'shutterbud.darkroom_drafts','updated_at','UPDATE')`).Scan(&ok)
 if e!=nil{return e};if !ok{return ErrInvalid};return nil
}
func drUsage(ctx context.Context,tx *sql.Tx,actor,id string)(int,int64,error){
 var n int;var size int64
 e:=tx.QueryRowContext(ctx,"SELECT count(*),COALESCE(sum(octet_length(source_bytes)::bigint+octet_length(baseline)+octet_length(rendition)+COALESCE(octet_length(cover),0)),0) FROM shutterbud.darkroom_drafts WHERE owner=$1 AND id<>$2",actor,id).Scan(&n,&size);return n,size,e
}
func(h *Handler) drScan(ctx context.Context,b []byte)error{
 required,e:=canonicalRequired(ctx,h.db);if e!=nil{return e}
 if h.canonical!=nil{return h.canonical.scan(ctx,b)}
 if required{return errDenied}
 return nil
}
func(h *Handler) drUpload(w http.ResponseWriter,r *http.Request,ctx context.Context,actor,id string){
 mime:=r.Header.Get("Content-Type");if !drEnum(mime,"image/png","image/jpeg","video/webm")||r.Header.Get("Content-Encoding")!=""{deny(w,400);return}
 limit:=maxImage;if mime=="video/webm"{limit=maxVisualVideo}
 if r.ContentLength>int64(limit){deny(w,413);return}
 // Share the existing bounded decoder worker pool across all media entry points.
 select{case decoderSlots<-struct{}{}:defer func(){<-decoderSlots}();default:deny(w,503);return}
 raw,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,int64(limit)));if e!=nil||len(raw)==0{deny(w,400);return}
 encoded:=r.Header.Get("X-Darkroom-Captions");if len(encoded)>8000{deny(w,400);return};capBytes,e:=base64.StdEncoding.DecodeString(encoded);if e!=nil||len(capBytes)>6000{deny(w,400);return};captions:=string(capBytes)
 if mime!="video/webm"&&captions!=""{deny(w,400);return}
 hash:=digestVisual(raw)
 // A retried upload with the same ID and exact bytes is harmless.
 var oldHash,oldMIME,oldCaptions string
 e=h.db.QueryRowContext(ctx,"SELECT d.source_sha256,d.source_mime,d.source_captions"+drOwned+" AND d.id=$2",actor,id).Scan(&oldHash,&oldMIME,&oldCaptions)
 if e==nil{if hash!=oldHash||mime!=oldMIME||captions!=oldCaptions{deny(w,409);return};d,e:=drRead(h.db.QueryRowContext(ctx,"SELECT "+drColumns+drOwned+" AND d.id=$2",actor,id));if e!=nil{pubError(w,e);return};reply(w,200,d);return}
 if e!=sql.ErrNoRows{dbError(w,e);return}
 if e=h.drScan(ctx,raw);e!=nil{pubError(w,e);return}
 var base,cover []byte;duration:=0
 if mime=="video/webm"{
  v,e:=normalizeVisual(ctx,mime,raw,"exposure",captions);if e!=nil||v.duration<1000{deny(w,400);return};base,cover,duration=v.content,v.preview,v.duration
 }else{
  req,_:=http.NewRequest("PUT","/",bytes.NewReader(raw));req.Header.Set("Content-Type",mime)
  base,e=normalizeImage(req);if e!=nil{deny(w,400);return}
 }
 if e=h.drScan(ctx,base);e!=nil{pubError(w,e);return}
 if len(cover)>0{if e=h.drScan(ctx,cover);e!=nil{pubError(w,e);return}}
 recipe:=DarkroomDefault(duration);j,_:=json.Marshal(recipe)
 tx,e:=socialTx(ctx,h.db);if e!=nil{dbError(w,e);return};defer tx.Rollback()
 if e=active(ctx,tx,actor);e!=nil{pubError(w,e);return}
 n,used,e:=drUsage(ctx,tx,actor,id);if e!=nil{dbError(w,e);return};if n>=darkroomMaxDrafts||used+int64(len(raw)+len(base)*2+len(cover))>darkroomQuota{deny(w,403);return}
 var coverValue any;if len(cover)>0{coverValue=cover}
 _,e=tx.ExecContext(ctx,`INSERT INTO shutterbud.darkroom_drafts(id,owner,source_mime,source_bytes,source_sha256,baseline,baseline_sha256,source_duration,source_captions,recipe,rendition,rendition_sha256,cover,duration_ms,captions)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$6,$7,$11,$8,$9)`,id,actor,mime,raw,hash,base,digestVisual(base),duration,captions,string(j),coverValue)
 if e!=nil{dbError(w,e);return};d,e:=drRead(tx.QueryRowContext(ctx,"SELECT "+drColumns+drOwned+" AND d.id=$2",actor,id));if e!=nil{pubError(w,e);return};if e=tx.Commit();e!=nil{dbError(w,e);return};reply(w,200,d)
}
func(h *Handler) drSave(w http.ResponseWriter,r *http.Request,ctx context.Context,actor,id string){
 var in struct{Revision int64 `json:"revision"`; Recipe DarkroomRecipe `json:"recipe"`}
 if !strict(w,r,&in)||in.Revision<1{deny(w,400);return}
 select{case decoderSlots<-struct{}{}:defer func(){<-decoderSlots}();default:deny(w,503);return}
 var duration int;var revision int64;var base []byte;var captions,hash string
 e:=h.db.QueryRowContext(ctx,"SELECT d.source_duration,d.revision,d.baseline,d.source_captions,d.baseline_sha256"+drOwned+" AND d.id=$2",actor,id).Scan(&duration,&revision,&base,&captions,&hash)
 if e!=nil{dbError(w,e);return};if revision!=in.Revision{deny(w,409);return};if !in.Recipe.valid(duration)||digestVisual(base)!=hash{deny(w,400);return}
 var output,cover []byte;actual:=duration
 if duration>0{v,c,e:=darkroomVideo(ctx,base,captions,duration,in.Recipe);if e!=nil{pubError(w,e);return};output,cover,actual,captions=v.content,v.preview,v.duration,c
 }else{output,e=darkroomImage(ctx,base,in.Recipe);if e!=nil{pubError(w,e);return}}
 if e=h.drScan(ctx,output);e!=nil{pubError(w,e);return};if len(cover)>0{if e=h.drScan(ctx,cover);e!=nil{pubError(w,e);return}}
 tx,e:=socialTx(ctx,h.db);if e!=nil{dbError(w,e);return};defer tx.Rollback()
 if e=active(ctx,tx,actor);e!=nil{pubError(w,e);return}
 var sourceSize,baselineSize int
 e=tx.QueryRowContext(ctx,"SELECT octet_length(d.source_bytes),octet_length(d.baseline)"+drOwned+" AND d.id=$2 AND d.revision=$3",actor,id,revision).Scan(&sourceSize,&baselineSize);if e==sql.ErrNoRows{deny(w,409);return};if e!=nil{dbError(w,e);return}
 _,used,e:=drUsage(ctx,tx,actor,id);if e!=nil{dbError(w,e);return};if used+int64(sourceSize+baselineSize+len(output)+len(cover))>darkroomQuota{deny(w,403);return}
 j,_:=json.Marshal(in.Recipe);var coverValue any;if len(cover)>0{coverValue=cover}
 result,e:=tx.ExecContext(ctx,"UPDATE shutterbud.darkroom_drafts SET recipe=$1,rendition=$2,rendition_sha256=$3,cover=$4,duration_ms=$5,captions=$6,revision=revision+1,updated_at=clock_timestamp() WHERE owner=$7 AND id=$8 AND revision=$9",string(j),output,digestVisual(output),coverValue,actual,captions,actor,id,revision)
 if e!=nil{dbError(w,e);return};n,e:=result.RowsAffected();if e!=nil||n!=1{deny(w,409);return}
 d,e:=drRead(tx.QueryRowContext(ctx,"SELECT "+drColumns+drOwned+" AND d.id=$2",actor,id));if e!=nil{pubError(w,e);return};if e=tx.Commit();e!=nil{dbError(w,e);return};reply(w,200,d)
}
func(h *Handler) drAsset(w http.ResponseWriter,r *http.Request,ctx context.Context,actor,id,asset string){
 var field string
 switch asset{case "source":field="d.source_bytes";case "preview","export":field="d.rendition";case "cover":field="d.cover";case "captions":field="convert_to(d.captions,'UTF8')";default:deny(w,404);return}
 var b []byte;var sourceMIME string
 e:=h.db.QueryRowContext(ctx,"SELECT "+field+",d.source_mime"+drOwned+" AND d.id=$2",actor,id).Scan(&b,&sourceMIME)
 if e!=nil{dbError(w,e);return};if len(b)==0{deny(w,404);return}
 mime,ext:="image/png","png";if sourceMIME=="video/webm"{mime,ext="video/webm","webm"}
 if asset=="cover"{mime,ext="image/png","png"};if asset=="captions"{mime,ext="text/vtt; charset=utf-8","vtt"}
 if asset=="source"{mime="application/octet-stream";if sourceMIME=="image/jpeg"{ext="jpg"}}
 if asset=="source"||asset=="export"{w.Header().Set("Content-Disposition","attachment; filename=\"darkroom-"+id+"-"+asset+"."+ext+"\"")}
 w.Header().Set("Content-Type",mime);w.Header().Set("Cross-Origin-Resource-Policy","same-origin")
 http.ServeContent(w,r,"",time.Time{},bytes.NewReader(b))
}
func(h *Handler) serveDarkroom(w http.ResponseWriter,r *http.Request,ctx context.Context,actor string){
 if r.URL.RawQuery!=""{deny(w,400);return};if e:=active(ctx,h.db,actor);e!=nil{pubError(w,e);return}
 if r.URL.Path==darkroomPath{
  if r.Method!="GET"{deny(w,405);return}
  rows,e:=h.db.QueryContext(ctx,"SELECT "+drColumns+drOwned+" ORDER BY d.updated_at DESC,d.id LIMIT 20",actor);if e!=nil{dbError(w,e);return};defer rows.Close()
  out:=[]DarkroomDraft{};for rows.Next(){v,e:=drRead(rows);if e!=nil{pubError(w,e);return};out=append(out,v)};if e=rows.Err();e!=nil{dbError(w,e);return};reply(w,200,out);return
 }
 parts:=strings.Split(strings.TrimPrefix(r.URL.Path,darkroomPath+"/"),"/");if len(parts)<1||len(parts)>2||!subjectRE.MatchString(parts[0]){deny(w,404);return};id:=parts[0]
 if len(parts)==2{
  if parts[1]=="source"&&r.Method=="PUT"{h.drUpload(w,r,ctx,actor,id);return};if parts[1]=="place"&&r.Method=="POST"{h.drPlace(w,r,ctx,actor,id);return}
  if r.Method=="GET"||r.Method=="HEAD"{h.drAsset(w,r,ctx,actor,id,parts[1]);return};deny(w,405);return
 }
 switch r.Method{
 case "GET":d,e:=drRead(h.db.QueryRowContext(ctx,"SELECT "+drColumns+drOwned+" AND d.id=$2",actor,id));if e!=nil{dbError(w,e);return};reply(w,200,d)
 case "PUT":h.drSave(w,r,ctx,actor,id)
 case "DELETE":
  revision,e:=strconv.ParseInt(r.Header.Get("If-Match"),10,64);if e!=nil||revision<1||r.ContentLength!=0{deny(w,400);return}
  tx,e:=socialTx(ctx,h.db);if e!=nil{dbError(w,e);return};defer tx.Rollback();if e=active(ctx,tx,actor);e!=nil{pubError(w,e);return}
  result,e:=tx.ExecContext(ctx,"DELETE FROM shutterbud.darkroom_drafts WHERE owner=$1 AND id=$2 AND revision=$3",actor,id,revision);if e!=nil{dbError(w,e);return};n,e:=result.RowsAffected();if e!=nil||n!=1{deny(w,409);return};if e=tx.Commit();e!=nil{dbError(w,e);return};reply(w,200,map[string]bool{"deleted":true})
 default:deny(w,405)
 }
}
