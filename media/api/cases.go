package api

import (
 "context"
 "net/http"
 "regexp"
 "strings"
 "time"
)

// Media owner is the authority for case events; browser clients cannot
// assign moderator privileges, mutate old events, or issue a takedown.
type CaseCommand struct {
 ID string `json:"id"`
 Action string `json:"action"`
 CaseID string `json:"case_id,omitempty"`
 ExpectedRevision uint64 `json:"expected_revision"`
 Category string `json:"category,omitempty"`
 Reason string `json:"reason"`
 EvidenceSHA256 string `json:"evidence_sha256,omitempty"`
 RightID string `json:"right_id,omitempty"`
}
type CaseEvent struct {
 ID string `json:"id"`
 CaseID string `json:"case_id"`
 Action string `json:"action"`
 Category string `json:"category,omitempty"`
 Actor string `json:"actor,omitempty"`
 Reason string `json:"reason,omitempty"`
 EvidenceSHA256 string `json:"evidence_sha256,omitempty"`
 RightID string `json:"right_id,omitempty"`
 Revision uint64 `json:"revision"`
 CreatedAt time.Time `json:"created_at"`
 Previous string `json:"previous,omitempty"`
 Digest string `json:"digest,omitempty"`
}
type CaseHistory struct {
 AssetID string `json:"asset_id"`
 Revision uint64 `json:"revision"`
 Restricted bool `json:"restricted"`
 Events []CaseEvent `json:"events"`
}
type CaseSummary struct{AssetID string `json:"asset_id"`;Revision uint64 `json:"revision"`;Restricted bool `json:"restricted"`}
type PublicationCases interface {
 CaseQueue(context.Context,string,int)(Page[CaseSummary],error)
 Cases(context.Context,string,bool)(CaseHistory,error)
 ApplyCase(context.Context,string,CaseCommand)(CaseHistory,error)
}
var caseID=regexp.MustCompile("^[A-Za-z0-9_-]{1,80}$")
func(s *Server) handleCases(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","private, no-store")
 if s.Security==nil{ s.fail(w,503,CodeUnavailable,"case service unavailable");return }
 c,ok:=AuthenticatedActor(r.Context());if !ok{ s.fail(w,401,CodeUnauthorized,"verified session required");return }
 v,ok:=s.videoPublications.(PublicationCases);if !ok{ s.fail(w,503,CodeUnavailable,"case service unavailable");return }
 id:=r.PathValue("asset");if !publicationID.MatchString(id)||r.URL.RawQuery!=""{s.fail(w,400,CodeInvalidRequest,"invalid case target");return}
 moderator:=strings.HasSuffix(r.URL.Path,"/review")
 if r.Method=="GET"{out,e:=v.Cases(r.Context(),id,moderator);if e!=nil{s.backendError(w,e);return};s.write(w,200,out);return}
 var in CaseCommand;raw,e:=readBody(r);if e!=nil||decodeStrict(raw,&in)!=nil||!caseID.MatchString(in.ID){s.fail(w,400,CodeInvalidRequest,"invalid case command");return}
 if moderator {if in.Action=="REPORT"||in.Action=="APPEAL"{s.fail(w,400,CodeInvalidRequest,"review decision required");return};if !c.Capabilities["media.moderate"]{s.fail(w,403,CodeForbidden,"moderator authorization required");return}
 }else if in.Action!="REPORT"&&in.Action!="APPEAL"{s.fail(w,403,CodeForbidden,"case action unavailable");return}
 // Durable command IDs and revision checks live in the same owner record as
 // the decisions. No cached idempotency result can bypass current authority.
 out,e:=v.ApplyCase(r.Context(),id,in);if e!=nil{s.backendError(w,e);return};s.write(w,200,out)
}

func(s *Server) handleCaseQueue(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","private, no-store")
 c,ok:=AuthenticatedActor(r.Context());if !ok||!c.Capabilities["media.moderate"]{s.fail(w,401,CodeUnauthorized,"verified moderator required");return}
 v,ok:=s.videoPublications.(PublicationCases);if !ok{s.fail(w,503,CodeUnavailable,"case service unavailable");return}
 cursor,limit,ok:=s.pageQuery(w,r);if !ok{return};if limit>24{limit=24}
 p,e:=v.CaseQueue(r.Context(),cursor,limit);if e!=nil{s.backendError(w,e);return};s.write(w,200,p)
}
// This policy configures the minimum age for restricted content. No age
// assurance is currently adopted, so AGE_RESTRICT always denies delivery.
func(s *Server) handleCasePolicy(w http.ResponseWriter,r *http.Request){
 if s.Security==nil{s.fail(w,503,CodeUnavailable,"policy unavailable");return}
 age:=s.Security.MinimumContentAge;if age==0{age=19}
 if age<18||age>21{s.fail(w,503,CodeUnavailable,"invalid content policy");return}
 s.write(w,200,map[string]any{"minimum_restricted_age":age,"age_assurance":false,"restricted_delivery":false,"categories":[]string{"CONTENT","AGE","SAFETY","RIGHTS"},"evidence":"SHA256_REFERENCE_ONLY"})
}
