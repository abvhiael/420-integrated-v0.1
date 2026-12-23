package travelapp
import("context";"errors";"net/http";"net/http/httptest";"strings";"testing";"time";"github.com/420integrated/420-integrated/services/complianceauth")
type r10Guidance struct{items []complianceauth.C051Guidance;err error}
func(g *r10Guidance)GetGuidance(context.Context,string)([]complianceauth.C051Guidance,error){return g.items,g.err}
func TestR10TravelGuidance(t *testing.T){
 future:=time.Now().Add(time.Hour);past:=time.Now().Add(-time.Second)
 g:=&r10Guidance{items:[]complianceauth.C051Guidance{{Region:"BC",Message:"Review current local rules before travel",CoverageStatus:"REVIEWED",PolicyVersion:"v1",PolicyDigest:complianceauth.Digest([]byte("policy")),EffectiveUntil:&future}}}
 h:=WithReviewedGuidance(http.NotFoundHandler(),g)
 run:=func(code int,visible bool){t.Helper();w:=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest("GET","/travel/api/v1/guidance?region=BC",nil));if w.Code!=code||strings.Contains(w.Body.String(),"Review current local rules")!=visible||!strings.Contains(w.Body.String(),`"transaction_authorized":false`)||w.Header().Get("Cache-Control")!="no-store"{t.Fatalf("guidance %d %s",w.Code,w.Body.String())}}
 run(200,true);g.items[0].EffectiveUntil=&past;run(200,false);g.items[0].EffectiveUntil=&future;g.items[0].Region="AB";run(200,false);g.items[0].Region="BC";g.err=errors.New("outage");run(503,false)
}
