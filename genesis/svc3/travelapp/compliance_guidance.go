package travelapp

import (
 "context"
 "encoding/json"
 "net/http"
 "regexp"
 "time"
 "github.com/420integrated/420-integrated/services/complianceauth"
)
type ReviewedGuidanceReader interface{GetGuidance(context.Context,string)([]complianceauth.C051Guidance,error)}
var guidanceRegion=regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9._/-]{0,127}$")
func WithReviewedGuidance(next http.Handler,reader ReviewedGuidanceReader)http.Handler{
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.URL.Path!="/travel/api/v1/guidance"{next.ServeHTTP(w,r);return}
  w.Header().Set("Cache-Control","no-store");w.Header().Set("Content-Type","application/json; charset=utf-8");w.Header().Set("X-Content-Type-Options","nosniff")
  out:=struct{State string `json:"state"`;Items []complianceauth.C051Guidance `json:"items"`;TransactionAuthorized bool `json:"transaction_authorized"`}{State:"unavailable",Items:[]complianceauth.C051Guidance{}}
  code:=503
  if r.Method!="GET"{code=405;w.Header().Set("Allow","GET")}else if q:=r.URL.Query();len(q)!=1||len(q["region"])!=1||!guidanceRegion.MatchString(q.Get("region")){code=400}else if reader!=nil{
   ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel()
   items,e:=reader.GetGuidance(ctx,q.Get("region"));if e==nil&&ctx.Err()==nil&&len(items)<=1{
    code=200;out.State="unknown"
    for _,item:=range items{if item.Region==q.Get("region")&&item.CoverageStatus=="REVIEWED"&&item.EffectiveUntil!=nil&&time.Now().Before(*item.EffectiveUntil)&&item.PolicyDigest!=""&&item.PolicyVersion!=""{out.Items=append(out.Items,item);out.State="reviewed"}}
   }
  }
  w.WriteHeader(code);_ = json.NewEncoder(w).Encode(out)
 })
}
