package travelapp
import (
 "context"
 "crypto/ed25519"
 "crypto/sha256"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "strings"
 "testing"
 "time"

 "github.com/420integrated/420-integrated/genesis/svc2/sdk"
 "github.com/420integrated/420-integrated/location/doobrpresence"
 "github.com/420integrated/420-integrated/location/model"
 "github.com/420integrated/420-integrated/location/uikit"
 "github.com/420integrated/420-integrated/search/discovery"
)
func TestRM08CrossLanguageCurrentLocationSearchTravelAndMaps(t *testing.T){
 var vector struct{Envelope json.RawMessage `json:"envelope"`;PublicKey string `json:"public_key"`;At int64 `json:"at"`;Place string `json:"place"`}
 b,e:=os.ReadFile(os.Getenv("RM08_VECTOR"));if e!=nil||json.Unmarshal(b,&vector)!=nil{t.Fatal("Python vector unavailable",e)}
 key,e:=base64.RawURLEncoding.DecodeString(vector.PublicKey);if e!=nil{t.Fatal(e)}
 at:=time.Unix(vector.At,0).UTC()
 path:=filepath.Join(t.TempDir(),"public.key");if os.WriteFile(path,key,0600)!=nil{t.Fatal("key")}
 hash:=sha256.Sum256(key)
 p,e:=doobrpresence.Verify(vector.Envelope,ed25519.PublicKey(key),vector.Place,at);if e!=nil||p.State!="AVAILABLE"{t.Fatal(p,e)}
 if _,e=doobrpresence.Verify(vector.Envelope,ed25519.PublicKey(key),"wrong",at);e==nil{t.Fatal("wrong location accepted")}
 if _,e=doobrpresence.Verify(vector.Envelope,ed25519.PublicKey(key),vector.Place,time.Unix(p.ExpiresAt,0));e==nil{t.Fatal("expired accepted")}
 duplicate:=append(append([]byte{},vector.Envelope[:len(vector.Envelope)-1]...),[]byte(",\"payload\":\"fake\"}")...)
 if _,e=doobrpresence.Verify(duplicate,ed25519.PublicKey(key),vector.Place,at);e==nil{t.Fatal("duplicate accepted")}
 mode:="ok";locationMode:="ok"
 server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Content-Type","application/json")
  switch r.URL.Path{
  case "/v1/places":
   if locationMode=="outage"{w.WriteHeader(503);return}
   lat,lon:=49.2,-123.1
   place:=model.Place{ID:vector.Place,Name:"PRIVATE-NAME-NEVER-COPIED",Category:model.CategoryServiceProvider,
    Visibility:model.VisibilityPublic,Precision:model.PrecisionApproximate,Source:"PRIVATE-SOURCE",Owner:model.SubjectRef{Type:"operator",ID:"PRIVATE-OWNER"},
    Address:"PRIVATE-ADDRESS",Country:"CA",Region:"BC",City:"Vancouver",PostalRegion:"PRIVATE-POSTAL",Latitude:&lat,Longitude:&lon,
    RegistryRecordID:"PRIVATE-REGISTRY",Version:1,CreatedAt:at,UpdatedAt:at}
   if locationMode=="withdrawn"{place.Visibility=model.VisibilityPrivate}
   if locationMode=="pin"{place.Precision=model.PrecisionExactPublic}
   view,err:=uikit.Build([]model.Place{place});if err!=nil{w.WriteHeader(503);return}
   _=json.NewEncoder(w).Encode(map[string]any{"version":"v1","data":view})
  case "/v2/public/regions/"+doobrpresence.Region+"/presence":
   if mode=="outage"{w.WriteHeader(503);return}
   if mode=="redirect"{http.Redirect(w,r,"/v1/places",302);return}
   if mode=="forged"{_,_=w.Write([]byte(strings.Replace(string(vector.Envelope),"signature","bad",1)));return}
   _,_=w.Write(vector.Envelope)
  default:w.WriteHeader(404)
  }
 }));defer server.Close()
 reader,e:=doobrpresence.New(server.URL,vector.Place,path,hex.EncodeToString(hash[:]),server.Client(),
  sdk.Client{BaseURL:server.URL,HTTP:server.Client()},func()time.Time{return at});if e!=nil{t.Fatal(e)}
 index:=discovery.NewDOOBrIndex(reader);travel:=WithDOOBrCoverage(http.NotFoundHandler(),reader)
 call:=func(handler http.Handler,method,path string)*httptest.ResponseRecorder{w:=httptest.NewRecorder();handler.ServeHTTP(w,httptest.NewRequest(method,path,nil));return w}
 sPath:="/v1/discovery/doobr/"+doobrpresence.Region
 tPath:="/travel/doobr/coverage"
 verify:=func(){
  s,w:=call(index,"GET",sPath),call(travel,"GET",tPath)
  if s.Code!=200||w.Code!=200||!strings.Contains(s.Body.String(),"420-search-result-v1")||!strings.Contains(w.Body.String(),`"kind":"area"`)||!strings.Contains(w.Body.String(),doobrpresence.Handoff){t.Fatalf("search %d %s travel %d %s",s.Code,s.Body,w.Code,w.Body)}
  for _,private:=range []string{"PRIVATE-","latitude","longitude","address","courier_id","order_id","tenant_id","registryRecordId","identity","postalRegion"}{
   if strings.Contains(s.Body.String(),private)||strings.Contains(w.Body.String(),private){t.Fatalf("private value leaked %s",private)}
  }
  if s.Header().Get("Cache-Control")!="no-store"||w.Header().Get("Cache-Control")!="no-store"||!strings.Contains(w.Body.String(),`"checkout_enabled":false`){t.Fatal("unsafe caching or checkout")}
 }
 verify()
 for _,m:=range []string{"outage","forged","redirect"}{mode=m;if call(index,"GET",sPath).Code!=503||call(travel,"GET",tPath).Code!=503{t.Fatal("stale fallback",m)}}
 mode="ok"
 for _,m:=range []string{"withdrawn","pin","outage"}{locationMode=m;if call(index,"GET",sPath).Code!=503||call(travel,"GET",tPath).Code!=503{t.Fatal("invalid Location accepted",m)}}
 locationMode="ok";verify()
 if call(index,"POST",sPath).Code!=405||call(travel,"POST",tPath).Code!=405||call(travel,"GET",tPath+"?order=1").Code!=400||call(index,"GET",sPath+"?latitude=49").Code!=404{t.Fatal("unsafe input")}
 if _,_,e=index.Read(context.Background());e!=nil{t.Fatal(e)}
 at=time.Unix(p.ExpiresAt,0);if call(index,"GET",sPath).Code!=503||call(travel,"GET",tPath).Code!=503{t.Fatal("expired projection reused")}
 at=time.Unix(vector.At,0);if os.WriteFile(path,make([]byte,32),0600)!=nil{t.Fatal("key change")}
 if call(index,"GET",sPath).Code!=503{t.Fatal("unapproved key accepted")}
}
