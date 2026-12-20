package locationbridge

import (
 "context"
 "crypto"
 "crypto/hmac"
 "crypto/rand"
 "crypto/rsa"
 "crypto/sha256"
 "crypto/subtle"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "errors"
 "io"
 "math"
 "net/http"
 "regexp"
 "strings"
 "time"

 "github.com/420integrated/420-integrated/location/geo"
 "github.com/420integrated/420-integrated/location/providers"
)

var opaque = regexp.MustCompile("^[A-Za-z0-9_-]{1,128}$")
var digestPattern = regexp.MustCompile("^[0-9a-f]{64}$")
var denied=errors.New("location authority denied")
type Point struct { Latitude float64 `json:"latitude"`; Longitude float64 `json:"longitude"` }
type Boundary struct {
 Ref string `json:"ref"`
 Revision uint64 `json:"revision"`
 Municipality []Point `json:"municipality"`
 Exclusions [][]Point `json:"exclusions"`
}
// Boundary geometry is supplied by the independently approved deployment
// authority. No approximate bounding box is accepted as municipal authority.
func NewBoundary(raw []byte, expectedDigest string)(*Boundary,error){
 h:=sha256.Sum256(raw);if hex.EncodeToString(h[:])!=expectedDigest{return nil,denied}
 var b Boundary;if strict(raw,&b)!=nil||!opaque.MatchString(b.Ref)||b.Revision==0||b.Revision>9007199254740991||len(b.Exclusions)==0||len(b.Exclusions)>100{return nil,denied}
 rings:=append([][]Point{b.Municipality},b.Exclusions...)
 for _,ring:=range rings{
  if len(ring)<3||len(ring)>10000{return nil,denied}
  for i,p:=range ring{if !validEndpoint(Endpoint{p.Latitude,p.Longitude,"exact"})||p==ring[(i+1)%len(ring)]{return nil,denied}}
  // Reject zero-area and self-intersecting rings, including nonadjacent touches.
  area:=0.0;for i,p:=range ring{q:=ring[(i+1)%len(ring)];area+=p.Longitude*q.Latitude-q.Longitude*p.Latitude;for j:=i+2;j<len(ring);j++{if i==0&&j==len(ring)-1{continue};if intersects(p,q,ring[j],ring[(j+1)%len(ring)]){return nil,denied}}}
  if math.Abs(area)<1e-12{return nil,denied}
 }
 return &b,nil
}
func cross(a,b,c Point)float64{return (b.Longitude-a.Longitude)*(c.Latitude-a.Latitude)-(b.Latitude-a.Latitude)*(c.Longitude-a.Longitude)}
func on(a,b,p Point)bool{return math.Abs(cross(a,b,p))<1e-12&&p.Latitude>=math.Min(a.Latitude,b.Latitude)-1e-12&&p.Latitude<=math.Max(a.Latitude,b.Latitude)+1e-12&&p.Longitude>=math.Min(a.Longitude,b.Longitude)-1e-12&&p.Longitude<=math.Max(a.Longitude,b.Longitude)+1e-12}
func intersects(a,b,c,d Point)bool{
 x,y,z,w:=cross(a,b,c),cross(a,b,d),cross(c,d,a),cross(c,d,b)
 return on(a,b,c)||on(a,b,d)||on(c,d,a)||on(c,d,b)||((x>0)!=(y>0)&&(z>0)!=(w>0))
}
func inside(p Point,ring []Point)bool{
 in:=false;for i,a:=range ring{b:=ring[(i+1)%len(ring)];if on(a,b,p){return false};if (a.Latitude>p.Latitude)!=(b.Latitude>p.Latitude)&&p.Longitude<(b.Longitude-a.Longitude)*(p.Latitude-a.Latitude)/(b.Latitude-a.Latitude)+a.Longitude{in=!in}}
 return in
}
func (b *Boundary) allows(p Point)bool{
 if !inside(p,b.Municipality){return false};for _,ring:=range b.Exclusions{if inside(p,ring){return false};for i,a:=range ring{if on(a,ring[(i+1)%len(ring)],p){return false}}};return true
}
func (b *Boundary) Resolve(ctx context.Context,r geo.Route)(Scope,error){
 if r.Validate()!=nil||len(r.Points)>20000{return Scope{},denied}
 rings:=append([][]Point{b.Municipality},b.Exclusions...)
 for i,p:=range r.Points{
  if ctx.Err()!=nil{return Scope{},denied}
  q:=Point{p.Latitude,p.Longitude};if !b.allows(q){return Scope{},denied}
  if i>0{a:=Point{r.Points[i-1].Latitude,r.Points[i-1].Longitude};for _,ring:=range rings{for j,c:=range ring{if intersects(a,q,c,ring[(j+1)%len(ring)]){return Scope{},denied}}}}
 }
 return Scope{Ref:b.Ref,Revision:b.Revision,Country:"CA",Region:"BC",Municipality:"Vancouver"},nil
}
func strict(raw []byte,out any)error{
 d:=json.NewDecoder(strings.NewReader(string(raw)));d.DisallowUnknownFields()
 if e:=d.Decode(out);e!=nil{return e};if d.Decode(new(any))!=io.EOF{return denied};return nil
}
type Gateway struct{adapter *providers.Adapter; boundary *Boundary; key *rsa.PrivateKey; issuer,kid,credential string; provenanceKey []byte; now func()time.Time; health func(context.Context)error}
func NewGateway(adapter *providers.Adapter,b *Boundary,key *rsa.PrivateKey,issuer,kid,credential string,provenanceKey []byte,health ...func(context.Context)error)(*Gateway,error){
 if adapter==nil||b==nil||key==nil||key.N.BitLen()<2048||key.Validate()!=nil||issuer==""||!opaque.MatchString(kid)||len(credential)<32||len(provenanceKey)!=32{return nil,denied}
 var probe func(context.Context)error;if len(health)>1{return nil,denied};if len(health)==1{probe=health[0]}
 return &Gateway{adapter:adapter,boundary:b,key:key,issuer:issuer,kid:kid,credential:credential,provenanceKey:append([]byte(nil),provenanceKey...),now:time.Now,health:probe},nil
}
func (g *Gateway) jwt(subject,purpose string,payload any)(string,error){
 data,e:=json.Marshal(payload);if e!=nil{return "",denied};var claims map[string]any;if json.Unmarshal(data,&claims)!=nil{return "",denied}
 now:=g.now().Unix();nonce:=make([]byte,24);if _,e=rand.Read(nonce);e!=nil{return "",denied}
 for k,v:=range map[string]any{"iss":g.issuer,"aud":"liftd-api","sub":subject,"purpose":purpose,"iat":now,"nbf":now,"exp":now+25,"jti":base64.RawURLEncoding.EncodeToString(nonce)}{claims[k]=v}
 hdr,_:=json.Marshal(map[string]string{"alg":"RS256","typ":"JWT","kid":g.kid});body,e:=json.Marshal(claims);if e!=nil{return "",denied}
 unsigned:=base64.RawURLEncoding.EncodeToString(hdr)+"."+base64.RawURLEncoding.EncodeToString(body);sum:=sha256.Sum256([]byte(unsigned))
 sig,e:=rsa.SignPKCS1v15(rand.Reader,g.key,crypto.SHA256,sum[:]);if e!=nil{return "",denied}
 token:=unsigned+"."+base64.RawURLEncoding.EncodeToString(sig);if len(token)>32768{return "",denied};return token,nil
}
func pointDigest(r Request)string{
 data,_:=json.Marshal(map[string]any{"pickup":map[string]any{"latitude":r.Origin.Latitude,"longitude":r.Origin.Longitude,"precision":r.Origin.Precision},"dropoff":map[string]any{"latitude":r.Destination.Latitude,"longitude":r.Destination.Longitude,"precision":r.Destination.Precision},"passengerCount":r.PassengerCount});h:=sha256.Sum256(data);return hex.EncodeToString(h[:])
}
func (g *Gateway) route(ctx context.Context,r Request,navigation bool)(string,error){
 if !opaque.MatchString(r.Nonce)||!opaque.MatchString(r.RouteRef)||!opaque.MatchString(r.RiderID)||!digestPattern.MatchString(r.PointsDigest)||r.PassengerCount<1||r.PassengerCount>32||!validEndpoint(r.Origin)||!validEndpoint(r.Destination)||pointDigest(r)!=r.PointsDigest{return "",denied}
 if !g.boundary.allows(Point{r.Origin.Latitude,r.Origin.Longitude})||!g.boundary.allows(Point{r.Destination.Latitude,r.Destination.Longitude}){return "",denied}
 before:=g.now()
 route,p,e:=g.adapter.Route(ctx,providers.RouteRequest{Origin:geo.RoutePoint{Latitude:r.Origin.Latitude,Longitude:r.Origin.Longitude},Destination:geo.RoutePoint{Latitude:r.Destination.Latitude,Longitude:r.Destination.Longitude}})
 if e!=nil||!opaque.MatchString(p.Provider)||p.Provider!=g.adapter.ProviderName()||route.Provider!=p.Provider||p.RetrievedAt.Before(before.Add(-30*time.Second))||p.RetrievedAt.After(g.now())||route.DistanceMeters<=0||route.DistanceMeters>100000000||route.DurationSeconds==0||route.DurationSeconds>604800{return "",denied}
 // A router may snap to a nearby road. Reject large endpoint substitution.
 closeTo:=func(a Endpoint,b geo.RoutePoint)bool{return math.Hypot((a.Latitude-b.Latitude)*111320,(a.Longitude-b.Longitude)*111320*math.Cos(a.Latitude*math.Pi/180))<=150}
 if !closeTo(r.Origin,route.Points[0])||!closeTo(r.Destination,route.Points[len(route.Points)-1]){return "",denied}
 // Include original endpoints and their snap segments in scope checks.
 scoped:=route;scoped.Points=append([]geo.RoutePoint{{Latitude:r.Origin.Latitude,Longitude:r.Origin.Longitude}},route.Points...);scoped.Points=append(scoped.Points,geo.RoutePoint{Latitude:r.Destination.Latitude,Longitude:r.Destination.Longitude})
 scope,e:=g.boundary.Resolve(ctx,scoped);if e!=nil{return "",denied}
 stable,_:=json.Marshal([]any{r.RouteRef,r.PointsDigest,scope.Ref,scope.Revision,p.Provider,route.Points})
 mac:=hmac.New(sha256.New,g.provenanceKey);mac.Write(stable);ref:=hex.EncodeToString(mac.Sum(nil))
 projection:=Projection{Nonce:r.Nonce,RouteRef:r.RouteRef,PointsDigest:r.PointsDigest,Provider:p.Provider,ProvenanceRef:ref,Revision:scope.Revision,DistanceMeters:uint64(math.Ceil(route.DistanceMeters)),DurationSeconds:route.DurationSeconds,Country:"CA",Region:"BC",Municipality:"Vancouver",Service:"liftd-passenger",Available:true}
 if !navigation{return g.jwt(r.RiderID,"liftd_location_route",projection)}
 if len(scoped.Points)>500{return "",denied}
 points:=make([]Point,len(scoped.Points));for i,v:=range scoped.Points{points[i]=Point{v.Latitude,v.Longitude}}
 return g.jwt(r.RiderID,"liftd_location_navigation",struct{Projection;Points []Point `json:"points"`}{projection,points})
}
type LookupRequest struct{Nonce string `json:"nonce"`; RiderID string `json:"riderId"`; Query string `json:"query"`; QueryDigest string `json:"queryDigest"`}
type Candidate struct{Label string `json:"label"`; Latitude float64 `json:"latitude"`; Longitude float64 `json:"longitude"`; Precision string `json:"precision"`; Source string `json:"source"`}
func (g *Gateway) lookup(ctx context.Context,r LookupRequest)(string,error){
 sum:=sha256.Sum256([]byte(r.Query));if !opaque.MatchString(r.Nonce)||!opaque.MatchString(r.RiderID)||len(r.Query)<3||len(r.Query)>200||strings.ContainsAny(r.Query,"\r\n\x00")||hex.EncodeToString(sum[:])!=r.QueryDigest{return "",denied}
 candidates,e:=g.adapter.Geocode(ctx,providers.AddressQuery{Address:r.Query,City:"Vancouver",Region:"British Columbia",Country:"Canada"})
 if e!=nil{var pe *providers.ProviderError;if !errors.As(e,&pe)||pe.Kind!=providers.ErrorNoResult{return "",denied}}
 if len(candidates)>10{return "",denied};out:=[]Candidate{}
 for _,c:=range candidates{
  if !g.boundary.allows(Point{c.Latitude,c.Longitude})||c.Provenance.Provider!=g.adapter.ProviderName()||c.Provenance.RetrievedAt.Before(g.now().Add(-30*time.Second))||c.Provenance.RetrievedAt.After(g.now()){continue}
  label:=strings.TrimSpace(c.Address);if label==""{label=strings.TrimSpace(c.Name)}
  if len(label)<3||len(label)>200||strings.ContainsAny(label,"\r\n\x00"){continue}
  out=append(out,Candidate{label,c.Latitude,c.Longitude,"exact","place"})
 }
 return g.jwt(r.RiderID,"liftd_location_lookup",map[string]any{"nonce":r.Nonce,"queryDigest":r.QueryDigest,"results":out})
}
func (g *Gateway) ServeHTTP(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff")
 if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")),[]byte("Bearer "+g.credential))!=1||r.Header.Get("Origin")!=""||r.Header.Get("Cookie")!=""{w.WriteHeader(403);return}
 if r.Method=="GET"&&r.URL.Path=="/internal/ready"{if g.adapter.Ready(r.Context())!=nil||g.health==nil||g.health(r.Context())!=nil{w.WriteHeader(503);return};w.Header().Set("Content-Type","application/json");io.WriteString(w,"{\"ready\":true}");return}
 if r.Method!="POST"||r.URL.Path!="/v1/liftd/location"||r.URL.RawQuery!=""||r.Header.Get("Content-Type")!="application/json"{w.WriteHeader(404);return}
 raw,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,8192));if e!=nil{w.WriteHeader(413);return}
 var envelope struct{Operation string `json:"operation"`; Request json.RawMessage `json:"request"`}
 // Legacy route request remains the exact existing signed-provider contract.
 var token string
 if strict(raw,&envelope)==nil&&envelope.Operation!=""{
  switch envelope.Operation{case "lookup":var req LookupRequest;if strict(envelope.Request,&req)==nil{token,e=g.lookup(r.Context(),req)}else{e=denied}
  case "navigation":var req Request;if strict(envelope.Request,&req)==nil{token,e=g.route(r.Context(),req,true)}else{e=denied}
  default:e=denied}
 }else{var req Request;if strict(raw,&req)==nil{token,e=g.route(r.Context(),req,false)}else{e=denied}}
 if e!=nil||token==""||r.Context().Err()!=nil{w.WriteHeader(503);return}
 w.Header().Set("Content-Type","application/jwt");io.WriteString(w,token)
}
