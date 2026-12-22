// Package doobrpresence consumes only the signed coarse public DOOBr projection.
// It is not part of the Genesis on-chain search inventory or a booking gateway.
package doobrpresence

import (
 "bytes"
 "context"
 "crypto/ed25519"
 "crypto/sha256"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "net/url"
 "os"
 "regexp"
 "strings"
 "time"

 "github.com/420integrated/420-integrated/genesis/svc2/sdk"
 "github.com/420integrated/420-integrated/location/model"
 "github.com/420integrated/420-integrated/location/uikit"
)

const Region="ca-bc-vancouver"
const Handoff="https://doobr.420integrated.org/coverage"
const Schema="doobr-public-presence/v2"
var ErrUnavailable=errors.New("current public DOOBr discovery unavailable")
var id=regexp.MustCompile("^[A-Za-z0-9_-]{1,128}$")
var digest=regexp.MustCompile("^[0-9a-f]{64}$")

// Alphabetical JSON field order is intentional: the producer signs canonical
// sorted JSON. Exact re-encoding rejects duplicate/unknown fields and type
// ambiguity, as well as additional private or authority-bearing fields.
type Projection struct {
 BookingEnabled bool `json:"booking_enabled"`
 CheckoutEnabled bool `json:"checkout_enabled"`
 ExpiresAt int64 `json:"expires_at"`
 HandoffURL string `json:"handoff_url"`
 IssuedAt int64 `json:"issued_at"`
 KeyID string `json:"key_id"`
 LegalEligibility string `json:"legal_eligibility"`
 LocationPlaceID string `json:"location_place_id"`
 PolicyDigest string `json:"policy_digest"`
 RegionID string `json:"region_id"`
 Schema string `json:"schema"`
 State string `json:"state"`
}
type Envelope struct { Payload string `json:"payload"`; Signature string `json:"signature"` }
func decode(raw []byte,v any)error{
 d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
 if d.Decode(v)!=nil{return ErrUnavailable}
 var extra any;if d.Decode(&extra)!=io.EOF{return ErrUnavailable};return nil
}
func Verify(raw []byte,key ed25519.PublicKey,place string,at time.Time)(Projection,error){
 var p Projection
 var e Envelope
 if len(raw)>4096||len(key)!=ed25519.PublicKeySize||!id.MatchString(place)||at.IsZero()||decode(raw,&e)!=nil{return p,ErrUnavailable}
 // Strict envelope members, including duplicate rejection, independent of
 // whitespace and field ordering in the outer HTTP response.
 var members map[string]json.RawMessage
 if json.Unmarshal(raw,&members)!=nil||len(members)!=2{return p,ErrUnavailable}
 d:=json.NewDecoder(bytes.NewReader(raw));_,_ = d.Token();n:=0
 for d.More(){_,err:=d.Token();if err!=nil{return p,ErrUnavailable};var v json.RawMessage;if d.Decode(&v)!=nil{return p,ErrUnavailable};n++}
 if n!=2{return p,ErrUnavailable}
 payload,err:=base64.RawURLEncoding.Strict().DecodeString(e.Payload);if err!=nil||len(payload)>2048||base64.RawURLEncoding.EncodeToString(payload)!=e.Payload{return p,ErrUnavailable}
 sig,err:=base64.RawURLEncoding.Strict().DecodeString(e.Signature);if err!=nil||base64.RawURLEncoding.EncodeToString(sig)!=e.Signature||!ed25519.Verify(key,payload,sig){return p,ErrUnavailable}
 if decode(payload,&p)!=nil{return Projection{},ErrUnavailable}
 canonical,err:=json.Marshal(p);if err!=nil||!bytes.Equal(canonical,payload){return Projection{},ErrUnavailable}
 sum:=sha256.Sum256(key)
 if p.Schema!=Schema||p.RegionID!=Region||p.LocationPlaceID!=place||p.KeyID!=hex.EncodeToString(sum[:])||
  !digest.MatchString(p.PolicyDigest)||p.HandoffURL!=Handoff||p.LegalEligibility!="UNVERIFIED"||p.BookingEnabled||p.CheckoutEnabled||
  (p.State!="AVAILABLE"&&p.State!="UNKNOWN")||p.IssuedAt<=0||p.ExpiresAt<=p.IssuedAt||p.ExpiresAt-p.IssuedAt>30||
  at.Unix()<p.IssuedAt||at.Unix()>=p.ExpiresAt{return Projection{},ErrUnavailable}
 return p,nil
}
type Places interface{Places(context.Context)(uikit.View,error)}
type Reader struct{ endpoint,place,keyFile,keyHash string; http *http.Client; locations Places; clock func()time.Time }
func endpoint(s string)bool{
 u,e:=url.Parse(s)
 return e==nil&&u!=nil&&u.Scheme=="https"&&u.Hostname()!=""&&u.User==nil&&u.RawQuery==""&&!u.ForceQuery&&u.Fragment==""&&u.RawPath==""&&u.Opaque==""&&(u.Path==""||u.Path=="/")&&!strings.Contains(s,"\\")
}
func New(base,place,keyFile,keyHash string,client *http.Client,locations Places,clock func()time.Time)(*Reader,error){
 if !endpoint(base)||!id.MatchString(place)||keyFile==""||!digest.MatchString(keyHash)||locations==nil||clock==nil||client==nil{return nil,ErrUnavailable}
 // Copy the transport configuration; always block redirects.
 c:=*client;c.Timeout=4*time.Second;c.CheckRedirect=func(*http.Request,[]*http.Request)error{return ErrUnavailable}
 return &Reader{strings.TrimRight(base,"/")+"/v2/public/regions/"+Region+"/presence",place,keyFile,keyHash,&c,locations,clock},nil
}
func FromEnv(getenv func(string)string)(*Reader,error){
 base,loc,place,key,hash:=getenv("DOOBR_PUBLIC_DISCOVERY_URL"),getenv("DOOBR_LOCATION_PUBLIC_URL"),getenv("DOOBR_LOCATION_PLACE_ID"),getenv("DOOBR_DISCOVERY_KEY_FILE"),getenv("DOOBR_DISCOVERY_KEY_SHA256")
 if base==""&&loc==""&&place==""&&key==""&&hash==""{return nil,nil}
 if !endpoint(loc){return nil,ErrUnavailable}
 client:=&http.Client{Timeout:4*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return ErrUnavailable}}
 return New(base,place,key,hash,client,sdk.Client{BaseURL:loc,HTTP:client},time.Now)
}
func(r *Reader)Read(ctx context.Context)(Projection,error){
 if r==nil||ctx==nil||ctx.Err()!=nil{return Projection{},ErrUnavailable}
 // Read current public Location view on every request, never use raw
 // canonical/private places and never promote approximate areas to pins.
 places,err:=r.locations.Places(ctx);if err!=nil||len(places.Items)>uikit.MaxMapItems{return Projection{},ErrUnavailable}
 found:=0
 for _,p:=range places.Items{
  if p.ID!=r.place{continue}
  if p.Kind!=uikit.KindArea||p.Category!=model.CategoryServiceProvider||p.Country!="CA"||p.Region!="BC"||p.City!="Vancouver"||p.Latitude!=nil||p.Longitude!=nil{return Projection{},ErrUnavailable}
  found++
 }
 if found!=1{return Projection{},ErrUnavailable}
 req,err:=http.NewRequestWithContext(ctx,http.MethodGet,r.endpoint,nil);if err!=nil{return Projection{},ErrUnavailable}
 req.Header.Set("Accept","application/json");req.Header.Set("Cache-Control","no-store")
 response,err:=r.http.Do(req);if err!=nil{return Projection{},ErrUnavailable};defer response.Body.Close()
 if response.StatusCode!=200||!strings.HasPrefix(response.Header.Get("Content-Type"),"application/json"){return Projection{},ErrUnavailable}
 raw,err:=io.ReadAll(io.LimitReader(response.Body,4097));if err!=nil||len(raw)>4096{return Projection{},ErrUnavailable}
 f,err:=os.Open(r.keyFile);if err!=nil{return Projection{},ErrUnavailable};defer f.Close()
 key,err:=io.ReadAll(io.LimitReader(f,33));sum:=sha256.Sum256(key)
 if err!=nil||len(key)!=32||hex.EncodeToString(sum[:])!=r.keyHash{return Projection{},ErrUnavailable}
 return Verify(raw,ed25519.PublicKey(key),r.place,r.clock())
}
// Area is a presentation-only map entry. No private fields from the Location
// feed are copied, and the approved region identifier is the only map key.
func Area(p Projection)uikit.Item{
 return uikit.Item{ID:Region,Name:"DOOBr regional presence",Category:model.CategoryServiceProvider,Source:"DOOBr public informational projection",Kind:uikit.KindArea,City:"Vancouver",Region:"BC",Country:"CA"}
}
