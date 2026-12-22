package travelapp

import(
 "context"
 "crypto/ed25519"
 "crypto/rand"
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

 "github.com/420integrated/420-integrated/location/doobrpresence"
 "github.com/420integrated/420-integrated/location/model"
 "github.com/420integrated/420-integrated/location/uikit"
 "github.com/420integrated/420-integrated/search/discovery"
)
type rm08Places struct{place string}
func(p rm08Places)Places(context.Context)(uikit.View,error){
 return uikit.View{Items:[]uikit.Item{{ID:p.place,Kind:uikit.KindArea,Category:model.CategoryServiceProvider,Country:"CA",Region:"BC",City:"Vancouver"}}},nil
}
func TestRM08ActualDeploymentAndSignedUnknownInvalidation(t *testing.T){
 pub,priv,e:=ed25519.GenerateKey(rand.Reader);if e!=nil{t.Fatal(e)}
 at:=time.Now().UTC().Truncate(time.Second)
 sum:=sha256.Sum256(pub)
 keyFile:=filepath.Join(t.TempDir(),"public.key")
 if os.WriteFile(keyFile,pub,0600)!=nil{t.Fatal("key file")}
 state:="AVAILABLE"
 endpoint:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.URL.Path!="/v2/public/regions/"+doobrpresence.Region+"/presence"{w.WriteHeader(404);return}
  p:=doobrpresence.Projection{ExpiresAt:at.Add(15*time.Second).Unix(),HandoffURL:doobrpresence.Handoff,IssuedAt:at.Unix(),
   KeyID:hex.EncodeToString(sum[:]),LegalEligibility:"UNVERIFIED",LocationPlaceID:"vancouver-public-area",
   PolicyDigest:strings.Repeat("a",64),RegionID:doobrpresence.Region,Schema:doobrpresence.Schema,State:state}
  raw,_:=json.Marshal(p)
  w.Header().Set("Content-Type","application/json")
  _=json.NewEncoder(w).Encode(doobrpresence.Envelope{Payload:base64.RawURLEncoding.EncodeToString(raw),Signature:base64.RawURLEncoding.EncodeToString(ed25519.Sign(priv,raw))})
 }));defer endpoint.Close()
 reader,e:=doobrpresence.New(endpoint.URL,"vancouver-public-area",keyFile,hex.EncodeToString(sum[:]),endpoint.Client(),rm08Places{"vancouver-public-area"},func()time.Time{return at})
 if e!=nil{t.Fatal(e)}
 h,e:=NewPublicDeploymentHandler(PublicDeploymentConfig{DOOBrRegional:reader})
 if e!=nil{t.Fatal(e)}
 index:=discovery.NewDOOBrIndex(reader)
 call:=func(h http.Handler,path string)*httptest.ResponseRecorder{w:=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest("GET",path,nil));return w}
 travelPath:="/travel/doobr/coverage";searchPath:="/v1/discovery/doobr/"+doobrpresence.Region
 if w:=call(h,travelPath);w.Code!=200||!strings.Contains(w.Body.String(),`"state":"AVAILABLE"`){t.Fatalf("%d %s",w.Code,w.Body)}
 if w:=call(index,searchPath);w.Code!=200||!strings.Contains(w.Body.String(),"420-search-result-v1"){t.Fatal("missing index")}
 state="UNKNOWN"
 if w:=call(h,travelPath);w.Code!=200||!strings.Contains(w.Body.String(),`"state":"UNKNOWN"`)||!strings.Contains(w.Body.String(),`"items":[]`){t.Fatalf("stale map %d %s",w.Code,w.Body)}
 if w:=call(index,searchPath);w.Code!=200||!strings.Contains(w.Body.String(),`"results":[]`){t.Fatalf("stale index %d %s",w.Code,w.Body)}
 if call(h,"/readyz").Code!=503{t.Fatal("regional source bypassed ordinary readiness")}
 denied,e:=NewPublicDeploymentHandler(PublicDeploymentConfig{})
 if e!=nil||call(denied,travelPath).Code!=503{t.Fatal("missing regional configuration not denied")}
}
