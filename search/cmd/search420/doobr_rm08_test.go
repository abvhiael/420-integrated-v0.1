package main
import(
 "net/http/httptest"
 "testing"
)
func TestRM08SearchRegionalRouteDefaultDenied(t *testing.T){
 for _,k:=range []string{"DOOBR_PUBLIC_DISCOVERY_URL","DOOBR_LOCATION_PUBLIC_URL","DOOBR_LOCATION_PLACE_ID","DOOBR_DISCOVERY_KEY_FILE","DOOBR_DISCOVERY_KEY_SHA256"}{t.Setenv(k,"")}
 cfg,e:=loadConfig(func(k string)string{if k=="SEARCH_INDEXER_URL"{return "http://localhost:8080"};return ""});if e!=nil{t.Fatal(e)}
 server,e:=newHTTPServer(cfg);if e!=nil{t.Fatal(e)}
 w:=httptest.NewRecorder();server.Handler.ServeHTTP(w,httptest.NewRequest("GET","/v1/discovery/doobr/ca-bc-vancouver",nil))
 if w.Code!=503||w.Header().Get("Cache-Control")!="no-store"{t.Fatalf("%d %s",w.Code,w.Body)}
}
