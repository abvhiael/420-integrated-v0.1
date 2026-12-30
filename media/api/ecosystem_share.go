package api
import (
 "net/http"
 "strings"
 "github.com/420integrated/420-integrated/internal/ecosystemshare"
)
// DoobTube references canonical Media assets, not a stale feed projection.
// Return no owner, playback credential, storage reference or private metadata.
func(s *Server) handleEcosystemShare(w http.ResponseWriter,r *http.Request){
 id:=ecosystemshare.ReadID(r,"/v1/ecosystem-shares/");if id==""{http.NotFound(w,r);return}
 if publicationID.MatchString(id){
  if s.videoPublications==nil||s.Security==nil{http.NotFound(w,r);return}
  v,e:=s.videoPublications.View(r.Context(),id)
  if e!=nil||v.ID!=id||v.Status!="PUBLISHED"||v.Visibility!="PUBLIC"||!strings.HasPrefix(v.MimeType,"video/"){http.NotFound(w,r);return}
  ecosystemshare.Write(w,ecosystemshare.Projection{App:"doobtube",ID:id,Kind:"video",Title:"DoobTube video",Summary:"Public video from 420Media",Path:"/#/watch/"+id,Public:true,Shareable:true});return
 }
 asset,e:=s.Backend.GetAsset(r.Context(),id)
 if e!=nil||asset.ID!=id||asset.Visibility!="PUBLIC"||asset.State!="READY"||!strings.HasPrefix(asset.MimeType,"video/"){http.NotFound(w,r);return}
 ecosystemshare.Write(w,ecosystemshare.Projection{App:"doobtube",ID:id,Kind:"video",Title:"DoobTube video",Summary:"Public video from 420Media",Path:"/#/watch/"+id,Public:true,Shareable:true})
}
