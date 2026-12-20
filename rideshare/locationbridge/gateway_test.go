package locationbridge

import(
 "context"
 "crypto"
 "crypto/rand"
 "crypto/rsa"
 "crypto/sha256"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"

 "github.com/420integrated/420-integrated/location/geo"
 "github.com/420integrated/420-integrated/location/providers"
 "github.com/420integrated/420-integrated/location/providers/osm"
)
func testBoundary(t *testing.T)*Boundary{
 t.Helper()
 // Synthetic Vancouver-region fixture; not an approved real municipal boundary.
 raw:=[]byte("{\"ref\":\"fixture_vancouver\",\"revision\":7,\"municipality\":[{\"latitude\":49.20,\"longitude\":-123.25},{\"latitude\":49.20,\"longitude\":-123.02},{\"latitude\":49.33,\"longitude\":-123.02},{\"latitude\":49.33,\"longitude\":-123.25}],\"exclusions\":[[{\"latitude\":49.25,\"longitude\":-123.16},{\"latitude\":49.25,\"longitude\":-123.14},{\"latitude\":49.26,\"longitude\":-123.14},{\"latitude\":49.26,\"longitude\":-123.16}]]}")
 hash:=sha256.Sum256(raw);b,e:=NewBoundary(raw,hex.EncodeToString(hash[:]));if e!=nil{t.Fatal(e)}
 if _,e=NewBoundary(raw,strings.Repeat("0",64));e==nil{t.Fatal("boundary hash mismatch accepted")}
 return b
}
func TestR05BoundaryEntireRouteAndExclusion(t *testing.T){
 b:=testBoundary(t);ctx:=context.Background()
 cases:=[]struct{points []geo.RoutePoint;ok bool}{
 {[]geo.RoutePoint{{Latitude:49.28,Longitude:-123.12},{Latitude:49.29,Longitude:-123.13}},true},
 {[]geo.RoutePoint{{Latitude:49.28,Longitude:-123.12},{Latitude:49.19,Longitude:-123.12}},false},
 {[]geo.RoutePoint{{Latitude:49.28,Longitude:-123.12},{Latitude:49.34,Longitude:-123.12},{Latitude:49.29,Longitude:-123.13}},false},
 {[]geo.RoutePoint{{Latitude:49.255,Longitude:-123.18},{Latitude:49.255,Longitude:-123.12}},false},
 {[]geo.RoutePoint{{Latitude:49.25,Longitude:-123.18},{Latitude:49.25,Longitude:-123.12}},false},
 }
 for _,c:=range cases{_,e:=b.Resolve(ctx,geo.Route{Points:c.points,DistanceMeters:100});if (e==nil)!=c.ok{t.Fatal("scope mismatch",c)}}
}
func TestR05ActualCanonicalOSMGateway(t *testing.T){
 b:=testBoundary(t);key,e:=rsa.GenerateKey(rand.Reader,2048);if e!=nil{t.Fatal(e)}
 outage:=false;geometry:="[[ -123.120739,49.282731],[-123.13,49.29]]";duration:=500
 upstream:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if outage{w.WriteHeader(503);return}
  w.Header().Set("Content-Type","application/json")
  if r.URL.Path=="/search"{w.Write([]byte("[{\"name\":\"Pickup fixture\",\"display_name\":\"Pickup fixture Vancouver\",\"lat\":\"49.282731\",\"lon\":\"-123.120739\",\"osm_type\":\"node\",\"osm_id\":1,\"address\":{\"city\":\"Vancouver\",\"state\":\"British Columbia\",\"country\":\"Canada\"}}]"));return}
  raw,_:=json.Marshal(map[string]any{"code":"Ok","routes":[]any{map[string]any{"distance":1800,"duration":duration,"geometry":map[string]any{"type":"LineString","coordinates":json.RawMessage(geometry)}}}})
  w.Write(raw)
 }));defer upstream.Close()
 p,e:=osm.New(osm.Config{NominatimBaseURL:upstream.URL,OSRMBaseURL:upstream.URL,TileBaseURL:upstream.URL,NominatimMinInterval:-1});if e!=nil{t.Fatal(e)}
 adapter,e:=providers.NewAdapter(p);if e!=nil{t.Fatal(e)}
 credential:=strings.Repeat("x",43);g,e:=NewGateway(adapter,b,key,"location-fixture","v1",credential,make([]byte,32));if e!=nil{t.Fatal(e)}
 call:=func(input any,auth string)(int,map[string]any){
  data,_:=json.Marshal(input);req:=httptest.NewRequest("POST","/v1/liftd/location",strings.NewReader(string(data)));req.Header.Set("Content-Type","application/json");req.Header.Set("Authorization",auth)
  w:=httptest.NewRecorder();g.ServeHTTP(w,req);if w.Header().Get("Cache-Control")!="no-store"{t.Fatal("cache enabled")}
  if w.Code!=200{return w.Code,nil};parts:=strings.Split(w.Body.String(),".");if len(parts)!=3{t.Fatal("invalid jwt")}
  sum:=sha256.Sum256([]byte(parts[0]+"."+parts[1]));sig,_:=base64.RawURLEncoding.DecodeString(parts[2]);if rsa.VerifyPKCS1v15(&key.PublicKey,crypto.SHA256,sum[:],sig)!=nil{t.Fatal("bad signature")}
  body,_:=base64.RawURLEncoding.DecodeString(parts[1]);var claims map[string]any;if json.Unmarshal(body,&claims)!=nil{t.Fatal("invalid claims")};return w.Code,claims
 }
 req:=requestFixture();req.PointsDigest=pointDigest(req);auth:="Bearer "+credential
 if status,_:=call(req,"Bearer wrong");status!=403{t.Fatal("credential denial failed")}
 status,route:=call(req,auth);if status!=200||route["revision"]!=float64(7)||route["provider"]!="openstreetmap"||route["points"]!=nil{t.Fatal("bad route proof",status,route)}
 if route["sub"]!=req.RiderID||route["pointsDigest"]!=req.PointsDigest||route["nonce"]!=req.Nonce{t.Fatal("binding mismatch")}
 duration=700;req.Nonce="new_nonce";status,next:=call(req,auth);if status!=200||next["provenanceRef"]!=route["provenanceRef"]||next["durationSeconds"]!=float64(700){t.Fatal("traffic update changed route identity")}
 status,nav:=call(map[string]any{"operation":"navigation","request":req},auth);if status!=200||nav["purpose"]!="liftd_location_navigation"||nav["provenanceRef"]!=route["provenanceRef"]||len(nav["points"].([]any))<2{t.Fatal("navigation binding failed")}
 query:="Pickup fixture";hash:=sha256.Sum256([]byte(query));status,places:=call(map[string]any{"operation":"lookup","request":LookupRequest{Nonce:"lookup_nonce",RiderID:req.RiderID,Query:query,QueryDigest:hex.EncodeToString(hash[:])}},auth);if status!=200||len(places["results"].([]any))!=1{t.Fatal("lookup failed",status,places)}
 geometry="[[ -123.120739,49.282731],[-123.14,49.28],[-123.13,49.29]]";status,changed:=call(req,auth);if status!=200||changed["provenanceRef"]==route["provenanceRef"]{t.Fatal("geometry change not detected")}
 geometry="[[ -123.120739,49.282731],[-123.12,49.34],[-123.13,49.29]]";if status,_=call(req,auth);status==200{t.Fatal("outside geometry accepted")}
 outage=true;if status,_=call(req,auth);status==200{t.Fatal("provider outage accepted")}
 req.PointsDigest=strings.Repeat("a",64);if status,_=call(req,auth);status==200{t.Fatal("forged point digest accepted")}
}
