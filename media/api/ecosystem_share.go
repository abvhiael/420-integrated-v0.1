package api

import (
 "net/http"
 "strings"

 "github.com/420integrated/420-integrated/internal/ecosystemshare"
)

// A DoobTube share is a reference to the currently published, navigable
// canonical publication. Legacy Media assets lack a qualified DoobTube watch
// route and must not be advertised as playable DoobTube references.
func(s *Server) handleEcosystemShare(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store")
 id:=ecosystemshare.ReadID(r,"/v1/ecosystem-shares/")
 if !publicationID.MatchString(id)||s.videoPublications==nil||s.Security==nil{http.NotFound(w,r);return}
 v,e:=s.videoPublications.View(r.Context(),id)
 if e!=nil||v.ID!=id||v.Status!="PUBLISHED"||v.Visibility!="PUBLIC"||!strings.HasPrefix(v.MimeType,"video/"){http.NotFound(w,r);return}
 ecosystemshare.Write(w,ecosystemshare.Projection{App:"doobtube",ID:id,Kind:"video",Title:"DoobTube video",Summary:"Public video from 420Media",Path:"/#/watch/"+id,Public:true,Shareable:true})
}
