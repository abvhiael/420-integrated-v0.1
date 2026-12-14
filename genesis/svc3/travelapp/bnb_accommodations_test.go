package travelapp

import (
 "fmt"
 "crypto/ed25519"
 "encoding/base64"
 "encoding/json"
 "time"
 "net/http"
 "net/http/httptest"
 "os"
 "strings"
 "testing"
)

func TestBnBAccommodationConsumerFailsClosedAndRendersOnlyPublicFields(t *testing.T) {
 upstream:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.URL.Path!="/v1/bnb/travel/authorized"||r.URL.Query().Get("place_id")!="place_1"{t.Errorf("unexpected upstream route: %s",r.URL.String())}
  fmt.Fprint(w,`{"version":"bnb-travel-authorized/v1","nonbinding":true,"transaction_enabled":false,"place_id":"place_1","listings":[{"property_id":"aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa","title":"Public & safe","public_region":"SK","capacity":2,"publication_revision":1,"map_marker":null}]}`)
 }))
 defer upstream.Close()
 t.Setenv("TRAVEL_BNB_PUBLIC_URL",upstream.URL)
 // Testing uses a deliberately untrusted self-signed server. Production uses normal TLS.
 // The route must reject this endpoint rather than bypass TLS verification.
 req:=httptest.NewRequest("GET","/travel/accommodations?place_id=place_1",nil)
 w:=httptest.NewRecorder()
 withBnBAccommodations(http.NotFoundHandler()).ServeHTTP(w,req)
 if w.Code!=503 {t.Fatalf("TLS verification was bypassed: %d",w.Code)}
}
func TestBnBAccommodationInvalidPlaceRejectedBeforeUpstream(t *testing.T){
 t.Setenv("TRAVEL_BNB_PUBLIC_URL","https://bnb.example")
 for _,id:=range []string{"../private","%2F",strings.Repeat("x",129)} {
  response:=httptest.NewRecorder()
  withBnBAccommodations(http.NotFoundHandler()).ServeHTTP(response,httptest.NewRequest("GET","/travel/accommodations?place_id="+id,nil))
  if response.Code!=400 {t.Fatalf("bad place %q: %d",id,response.Code)}
 }
}
func TestBnBWebsiteHandoffNoImplicitBooking(t *testing.T){
 t.Setenv("TRAVEL_BNB_WEB_URL","https://stays.example")
 approveBnBFixture(t,"https://bnb.example","https://stays.example")
 h:=withBnBAccommodations(http.NotFoundHandler())
 for _,method:=range []string{"POST","PUT"}{
  w:=httptest.NewRecorder()
  h.ServeHTTP(w,httptest.NewRequest(method,"/travel/accommodations/handoff?property_id=aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",nil))
  if w.Code!=405 {t.Fatalf("%s unexpectedly accepted",method)}
 }
 w:=httptest.NewRecorder()
 h.ServeHTTP(w,httptest.NewRequest("GET","/travel/accommodations/handoff?property_id=aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",nil))
 if w.Code!=http.StatusSeeOther || w.Header().Get("Location")!="https://stays.example/?property_id=aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa" {t.Fatalf("unsafe handoff: %d %s",w.Code,w.Header().Get("Location"))}
 t.Setenv("TRAVEL_BNB_WEB_URL","http://stays.example")
 w=httptest.NewRecorder()
 h.ServeHTTP(w,httptest.NewRequest("GET","/travel/accommodations/handoff?property_id=aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",nil))
 if w.Code!=503 {t.Fatalf("non-TLS handoff accepted: %d",w.Code)}
 _=os.ErrNotExist
}

func TestBnBConsumerCoarseMarkerAndInvalidPrecision(t *testing.T){
 var key ed25519.PrivateKey
 var manifest string
 marker:=`{"latitude":52.5,"longitude":-106.5,"precision":"coarse_1_degree_grid"}`
 upstream:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  body:=fmt.Sprintf(`{"version":"bnb-travel-authorized/v1","nonbinding":true,"transaction_enabled":false,"place_id":"place_1","listings":[{"property_id":"aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa","title":"Public stay","public_region":"SK","capacity":2,"publication_revision":1,"map_marker":%s}]}`,marker)
  signBnBFixture(w,r,body,key,manifest)
 }))
 defer upstream.Close()
 key,manifest=approveBnBFixture(t,upstream.URL,"https://stays.example")
 previous:=http.DefaultTransport
 http.DefaultTransport=upstream.Client().Transport
 defer func(){http.DefaultTransport=previous}()
 t.Setenv("TRAVEL_BNB_PUBLIC_URL",upstream.URL)
 handler:=withBnBAccommodations(http.NotFoundHandler())
 w:=httptest.NewRecorder()
 handler.ServeHTTP(w,httptest.NewRequest("GET","/travel/accommodations?place_id=place_1",nil))
 if w.Code!=200||!strings.Contains(w.Body.String(),"Approximate map")||!strings.Contains(w.Body.String(),"Public stay"){t.Fatalf("coarse map not rendered: %d %s",w.Code,w.Body.String())}
 marker=`{"latitude":52.55555,"longitude":-106.5,"precision":"exact"}`
 w=httptest.NewRecorder()
 handler.ServeHTTP(w,httptest.NewRequest("GET","/travel/accommodations?place_id=place_1",nil))
 if w.Code!=502{t.Fatalf("exact location leaked: %d",w.Code)}
}

func approveBnBFixture(t *testing.T, origin,web string)(ed25519.PrivateKey,string){
 t.Helper()
 rootPub,rootPriv,_:=ed25519.GenerateKey(nil)
 pub,priv,_:=ed25519.GenerateKey(nil)
 now:=time.Now().Unix()
 m:=map[string]interface{}{"schema":"bnb-discovery-manifest/v1","service":"420BnB","environment":"fixture","origin":origin,"web_origin":web,"registry_revision":1,"chain_id":420,"genesis_hash":strings.Repeat("a",64),"key_id":"fixture","public_key":base64.StdEncoding.EncodeToString(pub),"revoked":false,"expires_at":now+300,"checkpoint":map[string]interface{}{"height":1,"hash":strings.Repeat("b",64),"finality":"finalized","expires_at":now+300}}
 raw,_:=json.Marshal(m)
 t.Setenv("TRAVEL_BNB_DISCOVERY_MANIFEST",base64.StdEncoding.EncodeToString(raw))
 t.Setenv("TRAVEL_BNB_DISCOVERY_APPROVAL_KEY",base64.StdEncoding.EncodeToString(rootPub))
 t.Setenv("TRAVEL_BNB_DISCOVERY_MANIFEST_SIGNATURE",base64.StdEncoding.EncodeToString(ed25519.Sign(rootPriv,raw)))
 t.Setenv("TRAVEL_BNB_DISCOVERY_ENVIRONMENT","fixture")
 t.Setenv("TRAVEL_BNB_DISCOVERY_REGISTRY_REVISION","1")
 t.Setenv("TRAVEL_BNB_DISCOVERY_CHAIN_ID","420")
 t.Setenv("TRAVEL_BNB_DISCOVERY_GENESIS_HASH",strings.Repeat("a",64))
 t.Setenv("TRAVEL_BNB_DISCOVERY_CHECKPOINT_HASH",strings.Repeat("b",64))
 t.Setenv("TRAVEL_BNB_DISCOVERY_CHECKPOINT_HEIGHT","1")
 t.Setenv("TRAVEL_BNB_DISCOVERY_REVOKED_KEYS","")
 return priv,bnbHash(raw)
}
func signBnBFixture(w http.ResponseWriter,r *http.Request,body string,key ed25519.PrivateKey,manifest string){
 now:=time.Now().Unix()
 raw,_:=json.Marshal(map[string]interface{}{"schema":"bnb-discovery-response/v1","manifest_sha256":manifest,"key_id":"fixture","nonce":r.Header.Get("X-Discovery-Nonce"),"query":"travel:place_1:20","issued_at":now,"expires_at":now+30,"payload_sha256":bnbHash([]byte(body))})
 w.Header().Set("X-Discovery-Claims",base64.StdEncoding.EncodeToString(raw))
 w.Header().Set("X-Discovery-Signature",base64.StdEncoding.EncodeToString(ed25519.Sign(key,raw)))
 fmt.Fprint(w,body)
}

func TestBnBManifestPinsAndKeyRevocation(t *testing.T){
 approveBnBFixture(t,"https://bnb.example","https://stays.example")
 if _,_,err:=bnbApprovedManifest();err!=nil{t.Fatal(err)}
 t.Setenv("TRAVEL_BNB_DISCOVERY_REVOKED_KEYS","fixture")
 if _,_,err:=bnbApprovedManifest();err==nil{t.Fatal("revoked key accepted")}
 t.Setenv("TRAVEL_BNB_DISCOVERY_REVOKED_KEYS","")
 t.Setenv("TRAVEL_BNB_DISCOVERY_REGISTRY_REVISION","2")
 if _,_,err:=bnbApprovedManifest();err==nil{t.Fatal("old manifest accepted")}
 t.Setenv("TRAVEL_BNB_DISCOVERY_REGISTRY_REVISION","1")
 t.Setenv("TRAVEL_BNB_DISCOVERY_CHECKPOINT_HASH",strings.Repeat("c",64))
 if _,_,err:=bnbApprovedManifest();err==nil{t.Fatal("revoked checkpoint accepted")}
}
func TestBnBResponseTamperingAndReplay(t *testing.T){
 key,hash:=approveBnBFixture(t,"https://bnb.example","https://stays.example")
 manifest,_,err:=bnbApprovedManifest();if err!=nil{t.Fatal(err)}
 r:=httptest.NewRequest("GET","/",nil);r.Header.Set("X-Discovery-Nonce",strings.Repeat("d",64))
 w:=httptest.NewRecorder();signBnBFixture(w,r,"{}",key,hash)
 if !bnbVerifyResponse(manifest,hash,strings.Repeat("d",64),"travel:place_1:20",[]byte("{}"),w.Header()){t.Fatal("valid signature rejected")}
 if bnbVerifyResponse(manifest,hash,strings.Repeat("e",64),"travel:place_1:20",[]byte("{}"),w.Header()){t.Fatal("replay accepted")}
 if bnbVerifyResponse(manifest,hash,strings.Repeat("d",64),"travel:place_1:20",[]byte("{\"bad\":true}"),w.Header()){t.Fatal("tampered body accepted")}
}
