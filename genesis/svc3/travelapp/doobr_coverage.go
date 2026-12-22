package travelapp

import (
 "encoding/json"
 "net/http"

 "github.com/420integrated/420-integrated/location/doobrpresence"
 "github.com/420integrated/420-integrated/location/uikit"
)

// WithDOOBrCoverage adds only the exact informational regional route.
// All other Travel methods retain their original behavior.
func WithDOOBrCoverage(base http.Handler,source *doobrpresence.Reader)http.Handler{
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.URL.Path!="/travel/doobr/coverage"{base.ServeHTTP(w,r);return}
  w.Header().Set("Cache-Control","no-store");w.Header().Set("Referrer-Policy","no-referrer")
  w.Header().Set("X-Content-Type-Options","nosniff");w.Header().Set("Content-Type","application/json")
  if r.Method!="GET"{w.Header().Set("Allow","GET");w.WriteHeader(405);return}
  if r.URL.RawQuery!=""{w.WriteHeader(400);return}
  p,err:=source.Read(r.Context());if err!=nil{w.WriteHeader(503);return}
  items:=[]uikit.Item{};if p.State=="AVAILABLE"{items=append(items,doobrpresence.Area(p))}
  _=json.NewEncoder(w).Encode(map[string]any{"schema":"doobr-travel-coverage/v1","region_id":doobrpresence.Region,
   "state":p.State,"expires_at":p.ExpiresAt,"legal_eligibility":"UNVERIFIED","checkout_enabled":false,"booking_enabled":false,
   "handoff_url":doobrpresence.Handoff,"map":uikit.View{Items:items,Empty:len(items)==0}})
 })
}
