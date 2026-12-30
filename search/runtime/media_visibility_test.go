package runtime
import("context";"encoding/json";"net/http";"net/http/httptest";"strings";"sync/atomic";"testing";"time";"github.com/420integrated/420-integrated/search/architecture";searchresult "github.com/420integrated/420-integrated/search/result")
func TestDT13MediaVisibility(t *testing.T){
 id:="dt-"+strings.Repeat("a",64);var restricted atomic.Bool
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Content-Type","application/json");var data any
  switch r.URL.Path{case "/v1/compatibility":data=map[string]any{"service_id":"420/service/media/v1","api_version":"v1","compatibility_major":1,"chain_id":420,"network":"testnet"}
  case "/v1/publications/"+id:if restricted.Load(){w.WriteHeader(404);return};data=map[string]any{"id":id,"status":"PUBLISHED","visibility":"PUBLIC","mime_type":"video/mp4"}
  default:w.WriteHeader(404);return}
  json.NewEncoder(w).Encode(map[string]any{"version":"v1","data":data})
 }));defer server.Close()
 v,e:=NewMediaVisibility(server.URL,"testnet",420,server.Client());if e!=nil{t.Fatal(e)}
 result,e:=searchresult.New(architecture.DomainAsset,"media:"+id,architecture.SearchModeDiscovery,searchresult.Provenance{Source:architecture.SourceIndexer,Authority:"Media",ChainID:420,IndexedAt:time.Now()},searchresult.Presentation{Title:"Video",Category:"media_asset",CanonicalURL:"/media/"+id});if e!=nil{t.Fatal(e)}
 other:=searchresult.Result{SourceKey:"not-media"};in:=[]searchresult.Result{result,other}
 if out:=filterMediaResults(context.Background(),nil,420,in);len(out)!=1||out[0].SourceKey!="not-media"{t.Fatal(out)}
 if out:=filterMediaResults(context.Background(),v,420,in);len(out)!=2{t.Fatal(out)}
 restricted.Store(true)
 if out:=filterMediaResults(context.Background(),v,420,in);len(out)!=1||out[0].SourceKey!="not-media"{t.Fatal(out)}
 restricted.Store(false)
 if out:=filterMediaResults(context.Background(),v,421,in);len(out)!=1{t.Fatal(out)}
 server.Close()
 if out:=filterMediaResults(context.Background(),v,420,in);len(out)!=1{t.Fatal(out)}
}
