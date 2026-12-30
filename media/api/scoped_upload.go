package api

import (
 "context"
 "net/http"
 "regexp"
 "strings"
 "time"
)

const UploadChunkBytes = 48 << 10
const UploadMaxBytes = 16 << 20

// References identify an EXISTING canonical placement. They confer no
// authority until the Media owner verifies them against Storage/Resource.
type UploadAdmission struct {
 ObjectID string `json:"object_id"`
 ManifestID string `json:"manifest_id"`
 AgreementID string `json:"agreement_id"`
 ReservationID string `json:"capacity_reservation_id"`
 CommitmentID string `json:"commitment_id"`
 NodeID string `json:"node_id"`
 Digest string `json:"sha256"`
 Size uint64 `json:"size_bytes"`
 Mime string `json:"mime_type"`
 Visibility string `json:"visibility"`
 RightsSubject string `json:"rights_subject_id"`
 RightID string `json:"right_id"`
}
type UploadChunk struct {
 Offset uint64 `json:"offset"`
 Data []byte `json:"data"`
 SHA256 string `json:"sha256"`
}
type UploadView struct {
 ID string `json:"upload_id"`
 AssetID string `json:"asset_id"`
 Offset uint64 `json:"offset"`
 Size uint64 `json:"size_bytes"`
 State string `json:"state"`
 ExpiresAt time.Time `json:"expires_at"`
 ChunkBytes int `json:"chunk_bytes"`
}
// Every implementation must revalidate the verified wallet and canonical
// placement; no provider token or privileged URL is returned to the client.
type ScopedUploads interface {
 Admit(context.Context,UploadAdmission)(UploadView,error)
 Status(context.Context,string)(UploadView,error)
 Append(context.Context,string,UploadChunk)(UploadView,error)
 Finish(context.Context,string)(UploadView,error)
 Abandon(context.Context,string)(UploadView,error)
 ReadPrivate(context.Context,string)([]byte,error)
 Retire(context.Context,string)(UploadView,error)
}
var uploadIDPattern=regexp.MustCompile("^[0-9a-f]{64}$")
func (s *Server) ConfigureScopedUploads(u ScopedUploads)error{
 if s.Security==nil||u==nil{return codedSecurityError{code:CodeUnavailable,err:errProjectionUnavailable}}
 s.scopedUploads=u;return nil
}
func (s *Server) handleScopedUpload(w http.ResponseWriter,r *http.Request){
 if s.scopedUploads==nil||s.Security==nil{s.fail(w,503,CodeUnavailable,"scoped Media upload unavailable");return}
 if _,ok:=AuthenticatedActor(r.Context());!ok{s.fail(w,401,CodeUnauthorized,"verified wallet required");return}
 if r.URL.RawQuery!=""{s.fail(w,400,CodeInvalidRequest,"unexpected query");return}
 var v UploadView;var err error
 if r.URL.Path=="/v1/uploads/admit"&&r.Method=="POST"{
  var in UploadAdmission
  body,e:=readBody(r);if e!=nil||decodeStrict(body,&in)!=nil{s.fail(w,400,CodeInvalidRequest,"invalid admission");return}
  v,err=s.scopedUploads.Admit(r.Context(),in)
 }else{
  id:=r.PathValue("id")
  if !uploadIDPattern.MatchString(id){s.fail(w,400,CodeInvalidRequest,"invalid upload ID");return}
  switch {
  case r.Method=="GET"&&strings.HasSuffix(r.URL.Path,"/content"):
   data,e:=s.scopedUploads.ReadPrivate(r.Context(),id);if e!=nil{s.backendError(w,e);return};if len(data)==0||len(data)>UploadMaxBytes{s.fail(w,503,CodeUnavailable,"private media exceeds delivery bound");return}
   w.Header().Set("Content-Type","application/octet-stream");w.Header().Set("Content-Disposition","attachment");w.WriteHeader(200);_,_=w.Write(data);return
  case r.Method=="GET":v,err=s.scopedUploads.Status(r.Context(),id)
  case r.Method=="POST"&&strings.HasSuffix(r.URL.Path,"/chunk"):
   body,e:=readBody(r);var in UploadChunk
   if e!=nil||decodeStrict(body,&in)!=nil||len(in.Data)==0||len(in.Data)>UploadChunkBytes{s.fail(w,400,CodeInvalidRequest,"invalid bounded chunk");return}
   v,err=s.scopedUploads.Append(r.Context(),id,in)
  case r.Method=="POST":
   body,e:=readBody(r);var empty struct{}
   if e!=nil||decodeStrict(body,&empty)!=nil{s.fail(w,400,CodeInvalidRequest,"empty object required");return}
   if strings.HasSuffix(r.URL.Path,"/finish"){v,err=s.scopedUploads.Finish(r.Context(),id)}else if strings.HasSuffix(r.URL.Path,"/retire"){v,err=s.scopedUploads.Retire(r.Context(),id)}else{v,err=s.scopedUploads.Abandon(r.Context(),id)}
  default:s.fail(w,404,CodeNotFound,"unknown upload operation");return
  }
 }
 if err!=nil{s.backendError(w,err);return}
 s.write(w,200,v)
}
