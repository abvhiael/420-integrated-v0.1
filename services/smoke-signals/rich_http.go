package smokesignals
import("bytes";"io";"net/http";"strconv";"strings";"time")
type voteInput struct{Choice *int `json:"choice"`}
func(h *Handler) serveRich(w http.ResponseWriter,r *http.Request,path string){
 ctx:=r.Context();viewer,e:=h.viewer(r);if e!=nil{deny(w,503);return}
 p:=strings.Split(path,"/");if len(p)<2||len(p)>4{deny(w,404);return}
 // Binary access is always reauthorized; no bearer URLs, external hosts,
 // static file paths or public storage bucket.
 if len(p)==4&&p[1]=="uploads"&&uuidRE.MatchString(p[2]){
 id,action:=p[2],p[3]
 if action=="content"||action=="thumbnail"{
 if r.Method!="GET"&&r.Method!="HEAD"{deny(w,405);return};if r.URL.RawQuery!=""{deny(w,400);return}
 handled,err:=h.canonicalProjection(w,r,viewer,id,action)
 if err!=nil{signalError(w,err);return};if handled{return}
 field:="content";shaField:="content_sha";if action=="thumbnail"{field="thumbnail";shaField="thumbnail_sha"}
 var body []byte;var mime,sha string
 e=h.db.QueryRowContext(ctx,"SELECT u."+field+",u.mime,u."+shaField+" FROM smoke_signals.rich_uploads u JOIN smoke_signals.publications p ON p.id=u.publication_id WHERE u.id=$1 AND u.content IS NOT NULL AND NOT EXISTS(SELECT 1 FROM smoke_signals.canonical_media j WHERE j.upload_id=u.id) AND "+richVisible,id,viewer).Scan(&body,&mime,&sha)
 if e!=nil{signalError(w,e);return}
 if digestBytes(body)!=sha{deny(w,503);return}
 if action=="thumbnail"||mime=="image/jpeg"{mime="image/png"}else if mime=="video/mp4"&&isWebM(body){mime="video/webm"}
 w.Header().Set("Content-Type",mime);w.Header().Set("Cross-Origin-Resource-Policy","same-origin");w.Header().Set("Content-Disposition","inline");http.ServeContent(w,r,"media",time.Time{},bytes.NewReader(body));return
 }
 if viewer==""{deny(w,401);return}
 switch action{
 case "chunk":
 if r.Method!="PUT"||r.Header.Get("Content-Type")!="application/octet-stream"||r.Header.Get("Content-Encoding")!=""{deny(w,400);return}
 q:=r.URL.Query();if len(q)!=1||len(q["offset"])!=1{deny(w,400);return};offset,err:=strconv.Atoi(q.Get("offset"));if err!=nil{deny(w,400);return}
 chunk,err:=io.ReadAll(io.LimitReader(r.Body,MaxRichChunk+1));if err!=nil||len(chunk)>MaxRichChunk{deny(w,400);return}
 n,e:=h.uploadChunk(ctx,viewer,id,offset,chunk);if e!=nil{signalError(w,e);return};reply(w,200,map[string]int{"offset":n});return
 case "finish":if r.Method!="POST"||r.URL.RawQuery!=""||r.ContentLength!=0{deny(w,400);return};e=h.finishUpload(ctx,viewer,id)
 case "remove":if r.Method!="DELETE"||r.URL.RawQuery!=""||r.ContentLength!=0{deny(w,400);return};e=h.removeUpload(ctx,viewer,id)
 default:deny(w,404);return
 };if e!=nil{signalError(w,e);return};reply(w,200,map[string]bool{"applied":true});return
 }
 if !uuidRE.MatchString(p[1])||r.URL.RawQuery!=""{deny(w,404);return};id:=p[1]
 if len(p)==2&&r.Method=="GET"{v,e:=h.richView(ctx,viewer,id);if e!=nil{signalError(w,e);return};reply(w,200,v);return}
 if viewer==""{deny(w,401);return}
 if len(p)==2&&r.Method=="PUT"{
 var c RichInput;if !strictRich(r,&c){deny(w,400);return};e=h.setRich(ctx,viewer,id,c)
 }else if len(p)==3&&p[2]=="uploads"&&r.Method=="POST"{
 var v UploadInput;if !strict(r,&v){deny(w,400);return};e=h.startUpload(ctx,viewer,id,v)
 }else if len(p)==3&&p[2]=="vote"&&r.Method=="POST"{
 var v voteInput;if !strict(r,&v)||v.Choice==nil{deny(w,400);return};e=h.vote(ctx,viewer,id,*v.Choice)
 }else{deny(w,405);return}
 if e!=nil{signalError(w,e);return};reply(w,200,map[string]bool{"applied":true})
}
