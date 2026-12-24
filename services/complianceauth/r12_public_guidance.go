package complianceauth
import("context";"net/http";"time")
type r12BrowserGuidanceRecord struct{
 Region string `json:"region"`
 Topic string `json:"topic"`
 CoverageStatus string `json:"coverage_status"`
 Message string `json:"message"`
 PolicyDigest string `json:"policy_digest,omitempty"`
 PolicyVersion string `json:"policy_version,omitempty"`
 LastReviewDate string `json:"last_review_date,omitempty"`
 EffectiveFrom *time.Time `json:"effective_from,omitempty"`
 EffectiveUntil *time.Time `json:"effective_until,omitempty"`
 ReviewedReference string `json:"reviewed_reference,omitempty"`
 LegalAuthorization bool `json:"legal_authorization"`
}
func r12BrowserGuidance(w http.ResponseWriter,q *http.Request,backend C051Backend){
 source,ok:=backend.(interface{currentReviewedTravel(context.Context,string)(TravelPublicGuidance,error)})
 if q.Method!="GET"{c051Fail(w,405);return}
 args:=q.URL.Query();region:=args.Get("region")
 if len(args)!=1||len(args["region"])!=1||!c051Scope(region){c051Fail(w,400);return}
 if !ok{c051Fail(w,503);return}
 v,e:=source.currentReviewedTravel(q.Context(),region);if e!=nil{c051Fail(w,503);return}
 out:=r12BrowserGuidanceRecord{Region:region,Topic:"TRANSPORT",CoverageStatus:"UNKNOWN",Message:"No current reviewed publication confirmed"}
 if v.CoverageStatus=="REVIEWED"&&v.Region==region&&!v.LegalAuthorization&&!v.EffectiveFrom.IsZero()&&time.Now().Before(v.EffectiveUntil){
  out.CoverageStatus=v.CoverageStatus;out.Message=v.Summary;out.PolicyDigest=v.PolicyDigest;out.PolicyVersion=v.PolicyVersion;out.LastReviewDate=v.LastReviewedAt;out.EffectiveFrom=&v.EffectiveFrom;out.EffectiveUntil=&v.EffectiveUntil;out.ReviewedReference=v.DeepLink
 }
 c051JSON(w,200,out)
}
