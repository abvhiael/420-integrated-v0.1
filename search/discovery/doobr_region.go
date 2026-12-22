package discovery

import (
 "context"
 "encoding/json"
 "net/http"
 "sync"
 "time"

 "github.com/420integrated/420-integrated/location/doobrpresence"
 "github.com/420integrated/420-integrated/search/architecture"
 searchresult "github.com/420integrated/420-integrated/search/result"
)

// DOOBrIndex is a rebuildable off-chain discovery index, kept separate from
// Genesis public-on-chain result admission and pagination. Every query
// refreshes its single approved regional entry; no stale fallback.
type DOOBrIndex struct{mu sync.Mutex; source *doobrpresence.Reader; entry *searchresult.Result}
func NewDOOBrIndex(source *doobrpresence.Reader)*DOOBrIndex{return &DOOBrIndex{source:source}}
func(i *DOOBrIndex) Read(ctx context.Context)([]searchresult.Result,int64,error){
 i.mu.Lock();defer i.mu.Unlock()
 i.entry=nil
 p,err:=i.source.Read(ctx);if err!=nil{return nil,0,err}
 if p.State!="AVAILABLE"{return []searchresult.Result{},p.ExpiresAt,nil}
 r,err:=searchresult.New(architecture.ResultDomain("doobr_region"),doobrpresence.Region,architecture.SearchModeDiscovery,
  searchresult.Provenance{Source:architecture.SourceBoundary("DOOBr:public"),Authority:"DOOBr signed regional presence and current 420Location public area",Finality:searchresult.FinalityUnknown,IndexedAt:time.Unix(p.IssuedAt,0).UTC()},
  searchresult.Presentation{Title:"DOOBr regional presence — Vancouver",Category:"regional_presence",Snippet:"Informational only; legal delivery eligibility is unverified.",CanonicalURL:doobrpresence.Handoff})
 if err!=nil{return nil,0,err};i.entry=&r
 return []searchresult.Result{r},p.ExpiresAt,nil
}
func(i *DOOBrIndex) ServeHTTP(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff");w.Header().Set("Content-Type","application/json")
 if r.Method!="GET"{w.Header().Set("Allow","GET");w.WriteHeader(405);return}
 if r.URL.Path!="/v1/discovery/doobr/"+doobrpresence.Region||r.URL.RawQuery!=""{w.WriteHeader(404);return}
 items,expiry,err:=i.Read(r.Context());if err!=nil{w.WriteHeader(503);_ = json.NewEncoder(w).Encode(map[string]any{"results":[]searchresult.Result{}});return}
 _ = json.NewEncoder(w).Encode(map[string]any{"schema":"doobr-search-region/v1","region_id":doobrpresence.Region,"expires_at":expiry,"results":items})
}
