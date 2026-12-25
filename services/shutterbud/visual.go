package shutterbud

import (
 "bytes"
 "context"
 "crypto/sha256"
 "database/sql"
 "errors"
 "fmt"
 "io"
 "net/http"
 "strconv"
 "strings"
 "time"
)
const visualPrefix="/api/v1/visual/"
const visualQuota=100*1024*1024
var decoderSlots=make(chan struct{},2)
type visualCommand struct {
 Action string `json:"action"`
 ID string `json:"id,omitempty"`
 Visual string `json:"visual,omitempty"`
 Highlight string `json:"highlight,omitempty"`
 Kind string `json:"kind,omitempty"`
 Audience string `json:"audience,omitempty"`
 Caption string `json:"caption,omitempty"`
 Title string `json:"title,omitempty"`
 Slot int `json:"slot,omitempty"`
 Position int `json:"position,omitempty"`
 MIME string `json:"mime,omitempty"`
 Total int `json:"total,omitempty"`
 SHA256 string `json:"sha256,omitempty"`
 Alt string `json:"alt,omitempty"`
 Captions string `json:"captions,omitempty"`
}
func visualReady(ctx context.Context,db *sql.DB)error{
 for _,table:=range []string{"visuals","visual_frames","visual_uploads","visual_views","highlights","highlight_items"}{
  var ok bool;e:=db.QueryRowContext(ctx,"SELECT has_table_privilege(current_user,$1,'SELECT') AND has_table_privilege(current_user,$1,'INSERT') AND NOT has_table_privilege(current_user,$1,'TRUNCATE')","shutterbud."+table).Scan(&ok);if e!=nil{return e};if !ok{return ErrInvalid}
 }
 var ok bool;e:=db.QueryRowContext(ctx,`SELECT NOT has_column_privilege(current_user,'shutterbud.visuals','owner','UPDATE')
 AND NOT has_column_privilege(current_user,'shutterbud.visuals','id','UPDATE')
 AND NOT has_column_privilege(current_user,'shutterbud.visuals','audience','UPDATE')
 AND NOT has_column_privilege(current_user,'shutterbud.visual_uploads','visual_id','UPDATE')
 AND NOT has_column_privilege(current_user,'shutterbud.visual_uploads','digest','UPDATE')
 AND NOT has_table_privilege(current_user,'shutterbud.visuals','DELETE')
 AND has_function_privilege(current_user,'shutterbud.visual_live(uuid,text)','EXECUTE')
 AND has_function_privilege(current_user,'shutterbud.highlight_access(uuid,uuid,text)','EXECUTE')`).Scan(&ok);if e!=nil{return e};if !ok{return ErrInvalid};return nil
}
func digestVisual(b []byte)string{return fmt.Sprintf("%x",sha256.Sum256(b))}
func visualOwner(ctx context.Context,tx *sql.Tx,actor,id string)(kind,state string,e error){
 e=tx.QueryRowContext(ctx,"SELECT kind,state FROM shutterbud.visuals WHERE id=$1 AND owner=$2 AND state<>'deleted'",id,actor).Scan(&kind,&state);if errors.Is(e,sql.ErrNoRows){e=errMissing};return
}
func visualExec(ctx context.Context,tx *sql.Tx,q string,args ...any)error{return execPub(ctx,tx,q,args...)}
func validVisual(c visualCommand)bool{
 for _,id:=range []string{c.ID,c.Visual,c.Highlight}{if id!=""&&!subjectRE.MatchString(id){return false}}
 if !textOK(c.Caption,2200,true)||!textOK(c.Title,80,false)||!textOK(c.Alt,300,false)||!textOK(c.Captions,6000,true){return false}
 switch c.Action{
 case "create":return c.ID!=""&&(c.Kind=="reel"||c.Kind=="exposure")&&audienceOK(c.Audience)
 case "upload":return c.ID!=""&&c.Visual!=""&&c.Slot>=1&&c.Slot<=10&&c.Total>0&&c.Total<=maxVisualVideo&&len(c.SHA256)==64&&strings.Trim(c.SHA256,"0123456789abcdef")==""&&strings.TrimSpace(c.Alt)!=""&&((c.MIME=="video/webm"&&c.Captions!="")||((c.MIME=="image/png"||c.MIME=="image/jpeg")&&c.Total<=maxImage&&c.Captions==""))
 case "publish","delete","view":return c.Visual!=""
 case "cancel-upload":return c.ID!=""
 case "create-highlight":return c.ID!=""&&strings.TrimSpace(c.Title)!=""&&audienceOK(c.Audience)
 case "add-highlight":return c.Highlight!=""&&c.Visual!=""&&c.Position>=1&&c.Position<=30
 case "remove-highlight":return c.Highlight!=""&&c.Visual!=""
 case "delete-highlight":return c.Highlight!=""
 default:return false
 }
}
func visualCommandApply(ctx context.Context,db *sql.DB,actor string,c visualCommand,config *CanonicalMediaConfig)error{
 if !validVisual(c){return ErrInvalid}
 tx,e:=socialTx(ctx,db);if e!=nil{return e};defer tx.Rollback()
 if e=active(ctx,tx,actor);e!=nil{return e}
 switch c.Action{
 case "create":
  if e=boundedCount(ctx,tx,"SELECT count(*) FROM shutterbud.visuals WHERE owner=$1 AND state IN ('draft','published','expired')",actor,500);e!=nil{return e}
  e=visualExec(ctx,tx,"INSERT INTO shutterbud.visuals(id,owner,kind,audience,caption) VALUES($1,$2,$3,$4,$5) ON CONFLICT(id) DO NOTHING",c.ID,actor,c.Kind,c.Audience,c.Caption)
  if e==nil{var same bool;e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM shutterbud.visuals WHERE id=$1 AND owner=$2 AND kind=$3 AND audience=$4 AND caption=$5 AND state='draft')",c.ID,actor,c.Kind,c.Audience,c.Caption).Scan(&same);if e==nil&&!same{return errConflict}}
 case "upload":
  kind,state,err:=visualOwner(ctx,tx,actor,c.Visual);if err!=nil{return err};if state!="draft"{return errConflict};if kind=="reel"&&(c.Slot!=1||c.MIME!="video/webm"){return ErrInvalid}
  var same bool;e=tx.QueryRowContext(ctx,`SELECT visual_id=$2 AND slot=$3 AND mime=$4 AND total=$5 AND digest=$6 AND alt=$7 AND captions=$8 FROM shutterbud.visual_uploads WHERE id=$1`,c.ID,c.Visual,c.Slot,c.MIME,c.Total,c.SHA256,c.Alt,c.Captions).Scan(&same)
  if e==nil{if !same{return errConflict};return tx.Commit()};if !errors.Is(e,sql.ErrNoRows){return e}
  var used int64;e=tx.QueryRowContext(ctx,`SELECT COALESCE((SELECT sum(u.total) FROM shutterbud.visual_uploads u JOIN shutterbud.visuals v ON v.id=u.visual_id WHERE v.owner=$1 AND u.state='pending'),0)+COALESCE((SELECT sum(octet_length(f.content)+COALESCE(octet_length(f.preview),0)) FROM shutterbud.visual_frames f JOIN shutterbud.visuals v ON v.id=f.visual_id WHERE v.owner=$1),0)`,actor).Scan(&used);if e!=nil{return e};if used+int64(c.Total)>visualQuota{return errDenied}
  e=visualExec(ctx,tx,"INSERT INTO shutterbud.visual_uploads(id,visual_id,slot,mime,total,digest,alt,captions) VALUES($1,$2,$3,$4,$5,$6,$7,$8)",c.ID,c.Visual,c.Slot,c.MIME,c.Total,c.SHA256,c.Alt,c.Captions)
 case "cancel-upload":
  // Only a draft owner may remove a pending or completed upload and its frame.
  var vid string;var slot int;e=tx.QueryRowContext(ctx,"SELECT u.visual_id::text,u.slot FROM shutterbud.visual_uploads u JOIN shutterbud.visuals v ON v.id=u.visual_id WHERE u.id=$1 AND v.owner=$2 AND v.state='draft' AND (u.state='complete' OR u.updated_at>clock_timestamp()-interval '24 hours')",c.ID,actor).Scan(&vid,&slot);if errors.Is(e,sql.ErrNoRows){return errMissing};if e!=nil{return e}
  if e=visualExec(ctx,tx,"DELETE FROM shutterbud.visual_frames WHERE visual_id=$1 AND slot=$2",vid,slot);e!=nil{return e}
  e=visualExec(ctx,tx,"DELETE FROM shutterbud.visual_uploads WHERE id=$1",c.ID)
 case "publish":
  kind,state,err:=visualOwner(ctx,tx,actor,c.Visual);if err!=nil{return err};if state=="published"{return tx.Commit()};if state!="draft"{return errConflict}
  var count,highest,pending int;e=tx.QueryRowContext(ctx,"SELECT count(*),COALESCE(max(slot),0),(SELECT count(*) FROM shutterbud.visual_uploads WHERE visual_id=$1 AND state='pending') FROM shutterbud.visual_frames WHERE visual_id=$1",c.Visual).Scan(&count,&highest,&pending);if e!=nil{return e};if count==0||count!=highest||pending!=0||kind=="reel"&&count!=1{return ErrInvalid}
  if e=requireCanonicalFrames(ctx,tx,"visual",c.Visual,config);e!=nil{return e}
  e=visualExec(ctx,tx,`WITH stamp AS (SELECT clock_timestamp() AS now) UPDATE shutterbud.visuals SET state='published',published_at=stamp.now,expires_at=CASE WHEN kind='exposure' THEN stamp.now+interval '24 hours' ELSE NULL END FROM stamp WHERE id=$1`,c.Visual)
 case "delete":
  if _,_,e=visualOwner(ctx,tx,actor,c.Visual);e!=nil{return e};e=deleteVisual(ctx,tx,c.Visual)
 case "view":
  // Receipt is explicit and unique; highlights never generate expired live views.
  var allowed bool;e=tx.QueryRowContext(ctx,"SELECT shutterbud.visual_live($1,$2)",c.Visual,actor).Scan(&allowed);if e!=nil{return e};if !allowed{return errMissing}
  e=visualExec(ctx,tx,"INSERT INTO shutterbud.visual_views(visual_id,viewer) SELECT id,$2 FROM shutterbud.visuals WHERE id=$1 AND kind='exposure' AND owner<>$2 AND shutterbud.visual_live(id,$2) ON CONFLICT DO NOTHING",c.Visual,actor)
 case "create-highlight":
  if e=boundedCount(ctx,tx,"SELECT count(*) FROM shutterbud.highlights WHERE owner=$1",actor,100);e!=nil{return e}
  e=visualExec(ctx,tx,"INSERT INTO shutterbud.highlights(id,owner,title,audience) VALUES($1,$2,$3,$4) ON CONFLICT(id) DO NOTHING",c.ID,actor,c.Title,c.Audience)
  if e==nil{var same bool;e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM shutterbud.highlights WHERE id=$1 AND owner=$2 AND title=$3 AND audience=$4)",c.ID,actor,c.Title,c.Audience).Scan(&same);if e==nil&&!same{return errConflict}}
 case "add-highlight":
  // Retention must be explicitly selected while the exposure is still live.
  var allowed bool;e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM shutterbud.highlights h JOIN shutterbud.visuals v ON v.owner=h.owner WHERE h.id=$1 AND v.id=$2 AND h.owner=$3 AND v.kind='exposure' AND v.state='published' AND clock_timestamp()<v.expires_at)",c.Highlight,c.Visual,actor).Scan(&allowed);if e!=nil{return e};if !allowed{return errMissing}
  e=visualExec(ctx,tx,"INSERT INTO shutterbud.highlight_items(highlight_id,visual_id,position) VALUES($1,$2,$3) ON CONFLICT(highlight_id,visual_id) DO NOTHING",c.Highlight,c.Visual,c.Position)
 case "remove-highlight":
  e=changedPub(ctx,tx,"DELETE FROM shutterbud.highlight_items i USING shutterbud.highlights h WHERE i.highlight_id=h.id AND h.id=$1 AND i.visual_id=$2 AND h.owner=$3",c.Highlight,c.Visual,actor)
 case "delete-highlight":
  e=changedPub(ctx,tx,"DELETE FROM shutterbud.highlights WHERE id=$1 AND owner=$2",c.Highlight,actor)
 }
 if e!=nil{return e};return tx.Commit()
}
func deleteVisual(ctx context.Context,tx *sql.Tx,id string)error{
 for _,q:=range []string{"DELETE FROM shutterbud.highlight_items WHERE visual_id=$1","DELETE FROM shutterbud.visual_views WHERE visual_id=$1","DELETE FROM shutterbud.visual_uploads WHERE visual_id=$1","DELETE FROM shutterbud.visual_frames WHERE visual_id=$1","UPDATE shutterbud.visuals SET state='deleted',caption='',published_at=NULL,expires_at=NULL WHERE id=$1"}{if e:=visualExec(ctx,tx,q,id);e!=nil{return e}};return nil
}
func visualLifecycle(ctx context.Context,tx *sql.Tx,actor,action string)error{
 if action!="delete"{return nil}
 rows,e:=tx.QueryContext(ctx,"SELECT id::text FROM shutterbud.visuals WHERE owner=$1 AND state<>'deleted'",actor);if e!=nil{return e};ids:=[]string{};for rows.Next(){var id string;if e=rows.Scan(&id);e!=nil{rows.Close();return e};ids=append(ids,id)};e=rows.Err();rows.Close();if e!=nil{return e}
 for _,id:=range ids{if e=deleteVisual(ctx,tx,id);e!=nil{return e}}
 if e=visualExec(ctx,tx,"DELETE FROM shutterbud.visual_views WHERE viewer=$1",actor);e!=nil{return e}
 return visualExec(ctx,tx,"DELETE FROM shutterbud.highlights WHERE owner=$1",actor)
}
func RunVisualRetention(ctx context.Context,db *sql.DB)error{
 tx,e:=socialTx(ctx,db);if e!=nil{return e};defer tx.Rollback()
 // Logical expiration is enforced synchronously by visual_live; physical purge is bounded and restart-safe.
 for _,q:=range []string{
 "UPDATE shutterbud.visuals SET state='expired' WHERE id IN (SELECT id FROM shutterbud.visuals WHERE kind='exposure' AND state='published' AND expires_at<=clock_timestamp() ORDER BY expires_at,id LIMIT 100)",
 "DELETE FROM shutterbud.visual_views WHERE visual_id IN (SELECT DISTINCT s.visual_id FROM shutterbud.visual_views s JOIN shutterbud.visuals v ON v.id=s.visual_id WHERE v.state='expired' ORDER BY s.visual_id LIMIT 100)",
 "DELETE FROM shutterbud.visual_uploads WHERE id IN (SELECT id FROM shutterbud.visual_uploads WHERE state='pending' AND updated_at<=clock_timestamp()-interval '24 hours' ORDER BY updated_at,id LIMIT 100)",
 }{if e=visualExec(ctx,tx,q);e!=nil{return e}}
 rows,e:=tx.QueryContext(ctx,`SELECT v.id::text FROM shutterbud.visuals v WHERE (v.state='draft' AND v.created_at<=clock_timestamp()-interval '24 hours' AND NOT EXISTS(SELECT 1 FROM shutterbud.visual_uploads u WHERE u.visual_id=v.id AND u.updated_at>clock_timestamp()-interval '24 hours'))
 OR (v.state='expired' AND NOT EXISTS(SELECT 1 FROM shutterbud.highlight_items i WHERE i.visual_id=v.id)) ORDER BY v.created_at,v.id LIMIT 100`);if e!=nil{return e}
 ids:=[]string{};for rows.Next(){var id string;if e=rows.Scan(&id);e!=nil{rows.Close();return e};ids=append(ids,id)};e=rows.Err();rows.Close();if e!=nil{return e}
 for _,id:=range ids{if e=deleteVisual(ctx,tx,id);e!=nil{return e}}
 return tx.Commit()
}
type uploadState struct{ID string `json:"id"`; Visual string `json:"visual"`; Slot int `json:"slot"`; MIME string `json:"mime"`; Total int `json:"total"`; Digest string `json:"sha256"`; Alt string `json:"alt"`; Captions string `json:"captions"`; Received int `json:"received"`; State string `json:"state"`; kind,visualState string}
const uploadProjection="u.id::text,u.visual_id::text,u.slot,u.mime,u.total,u.digest,u.alt,u.captions,u.received,u.state,v.kind,v.state"
func scanUpload(s interface{Scan(...any)error})(uploadState,error){var u uploadState;e:=s.Scan(&u.ID,&u.Visual,&u.Slot,&u.MIME,&u.Total,&u.Digest,&u.Alt,&u.Captions,&u.Received,&u.State,&u.kind,&u.visualState);if errors.Is(e,sql.ErrNoRows){e=errMissing};return u,e}
const uploadJoin=" FROM shutterbud.visual_uploads u JOIN shutterbud.visuals v ON v.id=u.visual_id WHERE u.id=$1 AND v.owner=$2 AND v.state='draft' AND (u.state='complete' OR u.updated_at>clock_timestamp()-interval '24 hours')"
func loadUpload(ctx context.Context,db interface{QueryRowContext(context.Context,string,...any)*sql.Row},id,actor string)(uploadState,error){return scanUpload(db.QueryRowContext(ctx,"SELECT "+uploadProjection+uploadJoin,id,actor))}
func (h *Handler) putVisualChunk(w http.ResponseWriter,r *http.Request,ctx context.Context,actor,id string){
 if len(r.Header.Values("Upload-Offset"))!=1||len(r.Header.Values("Content-Type"))!=1||len(r.Header.Values("Content-Encoding"))!=0{deny(w,400);return}
 off,e:=strconv.Atoi(r.Header.Get("Upload-Offset"));if e!=nil||off<0||strconv.Itoa(off)!=r.Header.Get("Upload-Offset")||r.Header.Get("Content-Type")!="application/octet-stream"||r.Header.Get("Content-Encoding")!=""{deny(w,400);return}
 b,e:=io.ReadAll(io.LimitReader(r.Body,visualChunk+1));if e!=nil||len(b)==0||len(b)>visualChunk{deny(w,400);return}
 tx,e:=socialTx(ctx,h.db);if e!=nil{dbError(w,e);return};defer tx.Rollback()
 if e=active(ctx,tx,actor);e!=nil{pubError(w,e);return}
 u,e:=loadUpload(ctx,tx,id,actor);if e!=nil{pubError(w,e);return};if u.State!="pending"||off>u.Received||off>u.Total||len(b)>u.Total-off{deny(w,409);return}
 if off<u.Received{
  if len(b)>u.Received-off{deny(w,409);return}
  var same bool;e=tx.QueryRowContext(ctx,"SELECT substring(data FROM $2 FOR $3)=$4 FROM shutterbud.visual_uploads WHERE id=$1",id,off+1,len(b),b).Scan(&same);if e!=nil{dbError(w,e);return};if !same{deny(w,409);return}
 }else{if e=visualExec(ctx,tx,"UPDATE shutterbud.visual_uploads SET data=data||$2,received=received+$3,updated_at=clock_timestamp() WHERE id=$1",id,b,len(b));e!=nil{dbError(w,e);return};u.Received+=len(b)}
 if e=tx.Commit();e!=nil{dbError(w,e);return};reply(w,200,u)
}
func (h *Handler) finishVisual(w http.ResponseWriter,r *http.Request,ctx context.Context,actor,id string){
 if r.ContentLength!=0{deny(w,400);return}
 // Snapshot completed bytes, release the transaction before expensive decoding.
 if e:=active(ctx,h.db,actor);e!=nil{pubError(w,e);return}
 u,e:=loadUpload(ctx,h.db,id,actor);if e!=nil{pubError(w,e);return};if u.State=="complete"{reply(w,200,u);return};if u.Received!=u.Total{deny(w,409);return}
 var data []byte;e=h.db.QueryRowContext(ctx,"SELECT u.data"+uploadJoin,id,actor).Scan(&data);if e!=nil{dbError(w,e);return}
 if len(data)!=u.Total||digestVisual(data)!=u.Digest{deny(w,400);return}
 select{case decoderSlots<-struct{}{}:defer func(){<-decoderSlots}();default:deny(w,503);return}
 required,e:=canonicalRequired(ctx,h.db);if e!=nil{dbError(w,e);return};if required{if h.canonical==nil{deny(w,503);return};if e=h.canonical.scan(ctx,data);e!=nil{pubError(w,e);return}}
 normalized,e:=normalizeVisual(ctx,u.MIME,data,u.kind,u.Captions);if e!=nil{pubError(w,e);return}
 tx,e:=socialTx(ctx,h.db);if e!=nil{dbError(w,e);return};defer tx.Rollback()
 if e=active(ctx,tx,actor);e!=nil{pubError(w,e);return}
 latest,e:=loadUpload(ctx,tx,id,actor);if e!=nil{pubError(w,e);return};if latest.State=="complete"{reply(w,200,latest);return}
 if latest!=u{deny(w,409);return}
 var used int64;e=tx.QueryRowContext(ctx,`SELECT COALESCE((SELECT sum(u.total) FROM shutterbud.visual_uploads u JOIN shutterbud.visuals v ON v.id=u.visual_id WHERE v.owner=$1 AND u.state='pending' AND u.id<>$2),0)+COALESCE((SELECT sum(octet_length(f.content)+COALESCE(octet_length(f.preview),0)) FROM shutterbud.visual_frames f JOIN shutterbud.visuals v ON v.id=f.visual_id WHERE v.owner=$1),0)`,actor,id).Scan(&used);if e!=nil{dbError(w,e);return};if used+int64(len(normalized.content)+len(normalized.preview))>visualQuota{deny(w,403);return}
 var preview any
 if len(normalized.preview)>0{preview=normalized.preview}
 if e=visualExec(ctx,tx,"INSERT INTO shutterbud.visual_frames(visual_id,slot,mime,content,alt,captions,duration_ms,preview,original_sha256,normalized_sha256) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)",u.Visual,u.Slot,normalized.mime,normalized.content,u.Alt,u.Captions,normalized.duration,preview,digestVisual(data),digestVisual(normalized.content));e!=nil{dbError(w,e);return}
 if e=visualExec(ctx,tx,"UPDATE shutterbud.visual_uploads SET state='complete',data=''::bytea,updated_at=clock_timestamp() WHERE id=$1",id);e!=nil{dbError(w,e);return}
 if e=tx.Commit();e!=nil{dbError(w,e);return};u.State="complete";reply(w,200,u)
}
func (h *Handler) serveVisualAsset(w http.ResponseWriter,r *http.Request,ctx context.Context,actor,id,highlight string,slot int,kind string){
 if slot<1||slot>10{deny(w,404);return}
 if r.Method!="GET"&&r.Method!="HEAD"{deny(w,405);return}
 if e:=active(ctx,h.db,actor);e!=nil{pubError(w,e);return}
 q:="shutterbud.safety_visible('visual',v.id::text,$3) AND (shutterbud.visual_live(v.id,$3) OR (v.owner=$3 AND v.state='draft'))";args:=[]any{id,slot,actor}
 if highlight!=""{q="shutterbud.highlight_access($4,v.id,$3)";args=append(args,highlight)}
 if kind!="captions"&&h.canonicalFrame(w,r,ctx,actor,"visual",id,highlight,slot,kind){return}
 if kind=="low"{deny(w,404);return}
 var data []byte;var mime string
 field:="f.content,f.mime"
 if kind=="preview"{field="COALESCE(f.preview,CASE WHEN f.mime='image/png' THEN f.content END),'image/png'"}else if kind=="captions"{field="convert_to(f.captions,'UTF8'),'text/vtt'"}
 e:=h.db.QueryRowContext(ctx,"SELECT "+field+" FROM shutterbud.visual_frames f JOIN shutterbud.visuals v ON v.id=f.visual_id WHERE v.id=$1 AND f.slot=$2 AND ("+q+")",args...).Scan(&data,&mime)
 if e!=nil{dbError(w,e);return};if len(data)==0{deny(w,404);return}
 if kind=="mobile"{
  if mime!="video/webm"{deny(w,404);return}
  converted,e:=mobileVideo(ctx,data);if e!=nil{pubError(w,e);return}
  current,e:=h.auth.Current(ctx,r);if e!=nil||current!=actor{deny(w,401);return}
  var still []byte;var stillMIME string
  e=h.db.QueryRowContext(ctx,"SELECT "+field+" FROM shutterbud.visual_frames f JOIN shutterbud.visuals v ON v.id=f.visual_id WHERE v.id=$1 AND f.slot=$2 AND ("+q+")",args...).Scan(&still,&stillMIME)
  if e!=nil||stillMIME!=mime||digestVisual(still)!=digestVisual(data){deny(w,404);return}
  data=converted;mime="video/mp4"
 }
 w.Header().Set("Content-Type",mime);http.ServeContent(w,r,"",time.Time{},bytes.NewReader(data))
}
