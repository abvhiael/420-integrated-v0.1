package service
import (
 "net/http"
 "github.com/420integrated/420-integrated/events/model"
 "github.com/420integrated/420-integrated/internal/ecosystemshare"
)
// Mount on the canonical Events service, never a secondary event index.
func(s *Service) EcosystemShareHandler() http.Handler{
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Cache-Control","no-store")
  id:=ecosystemshare.ReadID(r,"/v1/ecosystem-shares/");if id==""{http.NotFound(w,r);return}
  if s.Ready(r.Context())!=nil{http.Error(w,"Unavailable",503);return}
  v,e:=s.Get(r.Context(),id);if e!=nil||v.ID!=id||v.Validate()!=nil||v.Visibility!=model.VisibilityPublic||(v.Status!=model.StatusScheduled&&v.Status!=model.StatusLive)||!v.EndAt.After(s.now()){http.NotFound(w,r);return}
  ecosystemshare.Write(w,ecosystemshare.Projection{App:"events",ID:id,Kind:"event",Title:v.Title,Summary:v.StartAt.UTC().Format("2006-01-02 15:04 UTC")+" – "+v.EndAt.UTC().Format("2006-01-02 15:04 UTC"),Path:"/events/"+id,Public:true,Shareable:true})
 })
}
