package api

import (
 "bytes"
 "context"
 "net/http"
 "regexp"
 "strings"
 "time"
)

type PublicationView struct {
 ID string `json:"id"`
 Status string `json:"status"`
 Visibility string `json:"visibility"`
 Version uint64 `json:"version"`
 MimeType string `json:"mime_type"`
 OwnerRef string `json:"owner_ref"`
 UpdatedAt time.Time `json:"updated_at"`
}
type PublicationChange struct {
 Action string `json:"action"`
 Version uint64 `json:"version"`
 JobID string `json:"job_id,omitempty"`
 Visibility string `json:"visibility,omitempty"`
}
type PlaybackGrant struct {
 Path string `json:"path"`
 ExpiresAt time.Time `json:"expires_at"`
 Version uint64 `json:"version"`
 MimeType string `json:"mime_type"`
}
type VideoPublications interface {
 List(context.Context,string,int)(Page[PublicationView],error)
 View(context.Context,string)(PublicationView,error)
 Change(context.Context,string,PublicationChange)(PublicationView,error)
 Issue(context.Context,string)(PlaybackGrant,error)
 Read(context.Context,string,string)([]byte,string,error)
}
var publicationID=regexp.MustCompile("^dt-[0-9a-f]{64}$")
var playbackTicket=regexp.MustCompile("^[A-Za-z0-9_-]{1,512}\\.[A-Za-z0-9_-]{43}$")
func(s *Server) ConfigureVideoPublications(v VideoPublications)error{
 if s.Security==nil||v==nil{return codedSecurityError{code:CodeUnavailable,err:errProjectionUnavailable}}
 s.videoPublications=v;return nil
}
func(s *Server) handlePublicationList(w http.ResponseWriter,r *http.Request){
 if s.Security==nil||s.videoPublications==nil{s.fail(w,503,CodeUnavailable,"publication unavailable");return}
 cursor,limit,ok:=s.pageQuery(w,r);if !ok{return}
 if limit>24{limit=24}
 v,e:=s.videoPublications.List(r.Context(),cursor,limit);if e!=nil{s.backendError(w,e);return}
 s.write(w,200,v)
}
func(s *Server) handleVideoPublication(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","private, no-store, max-age=0")
 w.Header().Set("Referrer-Policy","no-referrer")
 if s.Security==nil||s.videoPublications==nil{s.fail(w,503,CodeUnavailable,"publication unavailable");return}
 if r.URL.RawQuery!=""||!publicationID.MatchString(r.PathValue("id")){s.fail(w,400,CodeInvalidRequest,"invalid publication request");return}
 id:=r.PathValue("id")
 if r.Method=="POST"{
  if _,ok:=AuthenticatedActor(r.Context());!ok{s.fail(w,401,CodeUnauthorized,"verified wallet required");return}
  var in PublicationChange;body,e:=readBody(r)
  if e!=nil||decodeStrict(body,&in)!=nil{s.fail(w,400,CodeInvalidRequest,"invalid publication change");return}
  v,e:=s.videoPublications.Change(r.Context(),id,in);if e!=nil{s.backendError(w,e);return};s.write(w,200,v);return
 }
 if strings.HasPrefix(r.URL.Path,"/v1/playback/"){
  ticket:=r.PathValue("ticket");if !playbackTicket.MatchString(ticket){s.fail(w,404,CodeNotFound,"playback unavailable");return}
  // Reject multipart ranges; every response remains bounded by upload policy.
  if len(r.Header.Values("Range"))>1||strings.Contains(r.Header.Get("Range"),","){w.WriteHeader(http.StatusRequestedRangeNotSatisfiable);return}
  data,mime,e:=s.videoPublications.Read(r.Context(),id,ticket);if e!=nil{s.backendError(w,e);return}
  if len(data)==0||len(data)>UploadMaxBytes||(mime!="video/mp4"&&mime!="video/webm"){s.fail(w,503,CodeUnavailable,"playback unavailable");return}
  w.Header().Set("Content-Type",mime)
  w.Header().Set("Content-Disposition","inline")
  // ServeContent performs bounded single-range and HEAD handling. No ETag
  // or Last-Modified is emitted; authorization is checked before every read.
  http.ServeContent(w,r,"",time.Time{},bytes.NewReader(data));return
 }
 if strings.HasSuffix(r.URL.Path,"/locator"){
  v,e:=s.videoPublications.Issue(r.Context(),id);if e!=nil{s.backendError(w,e);return};s.write(w,200,v);return
 }
 v,e:=s.videoPublications.View(r.Context(),id);if e!=nil{s.backendError(w,e);return};s.write(w,200,v)
}

 // OwnerLibrary is an optional owner-only extension, not a public projection.
 type LibraryItem struct { PublicationView; Upload UploadView `json:"upload"` }
 type OwnerLibrary interface{ Library(context.Context,string,int)(Page[LibraryItem],error) }
 func(s *Server) handleOwnerLibrary(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Cache-Control","private, no-store")
  if s.Security==nil{s.fail(w,503,CodeUnavailable,"library unavailable");return}
  if _,ok:=AuthenticatedActor(r.Context());!ok{s.fail(w,401,CodeUnauthorized,"verified wallet required");return}
  v,ok:=s.videoPublications.(OwnerLibrary);if !ok{s.fail(w,503,CodeUnavailable,"library unavailable");return}
  cursor,limit,ok:=s.pageQuery(w,r);if !ok{return};if limit>24{limit=24}
  p,e:=v.Library(r.Context(),cursor,limit);if e!=nil{s.backendError(w,e);return};s.write(w,200,p)
 }

type ChannelPublications interface{ Channel(context.Context,string,string,int)(Page[PublicationView],error) }
var channelWallet=regexp.MustCompile("^0x[0-9a-f]{40}$")
func(s *Server) handleChannelPublications(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store")
 if s.Security==nil{s.fail(w,503,CodeUnavailable,"channel unavailable");return}
 creator:=r.PathValue("creator")
 if !channelWallet.MatchString(creator)||creator=="0x"+strings.Repeat("0",40){s.fail(w,400,CodeInvalidRequest,"invalid creator");return}
 v,ok:=s.videoPublications.(ChannelPublications);if !ok{s.fail(w,503,CodeUnavailable,"channel unavailable");return}
 cursor,limit,ok:=s.pageQuery(w,r);if !ok{return};if limit>24{limit=24}
 p,e:=v.Channel(r.Context(),creator,cursor,limit);if e!=nil{s.backendError(w,e);return};s.write(w,200,p)
}
