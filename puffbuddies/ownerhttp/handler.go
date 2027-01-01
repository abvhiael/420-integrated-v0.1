// Package ownerhttp mounts the independent upstream PuffBuddies owner operations.
// All routes are confidential, application-specific, and TLS-only.
package ownerhttp

import (
 "bytes"
 "crypto/sha256"
 "crypto/subtle"
 "encoding/hex"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "regexp"
 "strings"
 "time"

 account "github.com/420integrated/420-integrated/services/420id"
 "github.com/420integrated/420-integrated/notifications/subscriptions"
)
const Schema="puffbuddies-confidential-owner-v1"
const Application="puffbuddies"
var names=[]string{"420Wallet","420Identity","420Notifications"}
var credPattern=regexp.MustCompile(`^[!-~]{32,4096}$`)
var noncePattern=regexp.MustCompile(`^[0-9a-f]{48}$`)
var jsonKeyPattern=regexp.MustCompile(`^[a-z0-9_]{1,96}// Package ownerhttp mounts the independent upstream PuffBuddies owner operations.
// All routes are confidential, application-specific, and TLS-only.
package ownerhttp

import (
 "bytes"
 "crypto/sha256"
 "crypto/subtle"
 "encoding/hex"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "regexp"
 "strings"
 "time"

 account "github.com/420integrated/420-integrated/services/420id"
 "github.com/420integrated/420-integrated/notifications/subscriptions"
)
const Schema="puffbuddies-confidential-owner-v1"
const Application="puffbuddies"
var names=[]string{"420Wallet","420Identity","420Notifications"}
var credPattern=regexp.MustCompile(`^[!-~]{32,4096}$`)
var noncePattern=regexp.MustCompile(`^[0-9a-f]{48}$`)
)
var opaquePattern=regexp.MustCompile(`^[A-Za-z0-9._:-]{1,192}$`)
type Config struct {
 ChainID int64
 Revisions map[string]uint32
 ReadCredentials,ControlCredentials map[string]string
 Wallet *account.PBWalletOwner
 Identity *account.PBIdentityOwner
 Notifications *subscriptions.PBSubscriptionOwner
 Clock func() time.Time
}
type Handler struct {
 config Config
 read,control map[string][32]byte
}
func New(c Config)(*Handler,error){
 if c.ChainID<=0||c.Wallet==nil||c.Identity==nil||c.Notifications==nil||c.Clock==nil||
 len(c.Revisions)!=3||len(c.ReadCredentials)!=3||len(c.ControlCredentials)!=3{return nil,errors.New("all three approved owner bindings required")}
 h:=&Handler{config:c,read:map[string][32]byte{},control:map[string][32]byte{}}
 h.config.Revisions=map[string]uint32{}
 h.config.ReadCredentials=nil;h.config.ControlCredentials=nil
 seen:=map[[32]byte]bool{}
 for _,name:=range names{
  if c.Revisions[name]==0{return nil,errors.New("approved owner revision required")}
  h.config.Revisions[name]=c.Revisions[name]
  for _,entry:=range []struct{key string;target map[string][32]byte}{{c.ReadCredentials[name],h.read},{c.ControlCredentials[name],h.control}}{
   if !credPattern.MatchString(entry.key){return nil,errors.New("independent owner credentials required")}
   d:=sha256.Sum256([]byte(entry.key));if seen[d]{return nil,errors.New("owner credential reuse denied")}
   seen[d]=true;entry.target[name]=d
  }
 }
 return h,nil
}
type Envelope struct {
 Schema string `json:"schema"`
 Application string `json:"application"`
 Service string `json:"service"`
 Revision uint32 `json:"revision"`
 ChainID int64 `json:"chain_id"`
 Operation string `json:"operation"`
 Nonce string `json:"nonce"`
 Requested int64 `json:"requested_at_epoch"`
 Request json.RawMessage `json:"request"`
}
type Response struct {
 Schema string `json:"schema"`
 Application string `json:"application"`
 Service string `json:"service"`
 Revision uint32 `json:"revision"`
 ChainID int64 `json:"chain_id"`
 Operation string `json:"operation"`
 Nonce string `json:"nonce"`
 Observed int64 `json:"observed_at_epoch"`
 Result any `json:"result"`
}
func unique(d *json.Decoder,depth int)error{
 if depth>16{return errors.New("JSON depth")}
 t,e:=d.Token();if e!=nil{return e}
 switch t{
 case json.Delim('{'):
  seen:=map[string]bool{}
  for d.More(){key,e:=d.Token();if e!=nil{return e};s,ok:=key.(string);if !ok||!jsonKeyPattern.MatchString(s)||seen[s]{return errors.New("invalid or duplicate JSON field")};seen[s]=true;if e=unique(d,depth+1);e!=nil{return e}}
  close,e:=d.Token();if e!=nil||close!=json.Delim('}'){return errors.New("invalid object")}
 case json.Delim('['):
  for d.More(){if e=unique(d,depth+1);e!=nil{return e}}
  close,e:=d.Token();if e!=nil||close!=json.Delim(']'){return errors.New("invalid array")}
 case json.Delim('}'),json.Delim(']'):return errors.New("invalid JSON")
 }
 return nil
}
func decode(raw []byte,out any)error{
 if len(raw)==0||len(raw)>16384{return errors.New("request size")}
 trimmed:=bytes.TrimSpace(raw);if len(trimmed)==0||trimmed[0]!='{'{return errors.New("object required")}
 check:=json.NewDecoder(bytes.NewReader(raw));if e:=unique(check,0);e!=nil{return e}
 if _,e:=check.Token();e!=io.EOF{return errors.New("trailing JSON")}
 d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
 if e:=d.Decode(out);e!=nil{return e}
 if e:=d.Decode(new(any));e!=io.EOF{return errors.New("trailing JSON")}
 return nil
}
func reply(w http.ResponseWriter,status int,v any){
 w.Header().Set("Content-Type","application/json")
 w.Header().Set("Cache-Control","no-store")
 w.Header().Set("X-Content-Type-Options","nosniff")
 w.WriteHeader(status);_ =json.NewEncoder(w).Encode(v)
}
func deny(w http.ResponseWriter,status int){reply(w,status,map[string]string{"error":"owner_request_denied"})}
func (h *Handler) ServeHTTP(w http.ResponseWriter,r *http.Request){
 if r.Method!="POST"||r.TLS==nil||r.URL.RawQuery!=""||r.URL.ForceQuery||r.URL.RawPath!=""||
 r.Header.Get("Origin")!=""||r.Header.Get("Cookie")!=""||r.Header.Get("Sec-Fetch-Site")!=""||
 len(r.Header.Values("Content-Type"))!=1||r.Header.Get("Content-Type")!="application/json"||
 r.Header.Get("Content-Encoding")!=""||len(r.Header.Values("Authorization"))!=1{
  deny(w,403);return
 }
 parts:=strings.Split(r.URL.Path,"/")
 var credentials map[string][32]byte
 if len(parts)==3&&parts[0]==""&&parts[1]=="private"{credentials=h.read
 }else if len(parts)==4&&parts[0]==""&&parts[1]=="control"{credentials=h.control
 }else{deny(w,404);return}
 service:=parts[2];expected,ok:=credentials[service]
 auth:=r.Header.Get("Authorization");token:=strings.TrimPrefix(auth,"Bearer ")
 actual:=sha256.Sum256([]byte(token))
 if !ok||token==auth||!credPattern.MatchString(token)||subtle.ConstantTimeCompare(actual[:],expected[:])!=1{deny(w,403);return}
 raw,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,16384))
 if e!=nil{deny(w,400);return}
 if parts[1]=="control"{h.controlRoute(w,r,service,parts[3],raw);return}
 var q Envelope
 now:=h.config.Clock().Unix()
 if decode(raw,&q)!=nil||q.Schema!=Schema||q.Application!=Application||q.Service!=service||
 q.Revision!=h.config.Revisions[service]||q.ChainID!=h.config.ChainID||!noncePattern.MatchString(q.Nonce)||
 q.Requested<now-30||q.Requested>now{deny(w,400);return}
 var result any
 switch service{
 case "420Wallet":
  var in struct{Token string `json:"token"`}
  if q.Operation!="session-introspection"||decode(q.Request,&in)!=nil||!regexp.MustCompile(`^[!-~]{1,4096}// Package ownerhttp mounts the independent upstream PuffBuddies owner operations.
// All routes are confidential, application-specific, and TLS-only.
package ownerhttp

import (
 "bytes"
 "crypto/sha256"
 "crypto/subtle"
 "encoding/hex"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "regexp"
 "strings"
 "time"

 account "github.com/420integrated/420-integrated/services/420id"
 "github.com/420integrated/420-integrated/notifications/subscriptions"
)
const Schema="puffbuddies-confidential-owner-v1"
const Application="puffbuddies"
var names=[]string{"420Wallet","420Identity","420Notifications"}
var credPattern=regexp.MustCompile(`^[!-~]{32,4096}$`)
var noncePattern=regexp.MustCompile(`^[0-9a-f]{48}$`)
var jsonKeyPattern=regexp.MustCompile(`^[a-z0-9_]{1,96}// Package ownerhttp mounts the independent upstream PuffBuddies owner operations.
// All routes are confidential, application-specific, and TLS-only.
package ownerhttp

import (
 "bytes"
 "crypto/sha256"
 "crypto/subtle"
 "encoding/hex"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "regexp"
 "strings"
 "time"

 account "github.com/420integrated/420-integrated/services/420id"
 "github.com/420integrated/420-integrated/notifications/subscriptions"
)
const Schema="puffbuddies-confidential-owner-v1"
const Application="puffbuddies"
var names=[]string{"420Wallet","420Identity","420Notifications"}
var credPattern=regexp.MustCompile(`^[!-~]{32,4096}$`)
var noncePattern=regexp.MustCompile(`^[0-9a-f]{48}$`)
)
var opaquePattern=regexp.MustCompile(`^[A-Za-z0-9._:-]{1,192}$`)
type Config struct {
 ChainID int64
 Revisions map[string]uint32
 ReadCredentials,ControlCredentials map[string]string
 Wallet *account.PBWalletOwner
 Identity *account.PBIdentityOwner
 Notifications *subscriptions.PBSubscriptionOwner
 Clock func() time.Time
}
type Handler struct {
 config Config
 read,control map[string][32]byte
}
func New(c Config)(*Handler,error){
 if c.ChainID<=0||c.Wallet==nil||c.Identity==nil||c.Notifications==nil||c.Clock==nil||
 len(c.Revisions)!=3||len(c.ReadCredentials)!=3||len(c.ControlCredentials)!=3{return nil,errors.New("all three approved owner bindings required")}
 h:=&Handler{config:c,read:map[string][32]byte{},control:map[string][32]byte{}}
 h.config.Revisions=map[string]uint32{}
 h.config.ReadCredentials=nil;h.config.ControlCredentials=nil
 seen:=map[[32]byte]bool{}
 for _,name:=range names{
  if c.Revisions[name]==0{return nil,errors.New("approved owner revision required")}
  h.config.Revisions[name]=c.Revisions[name]
  for _,entry:=range []struct{key string;target map[string][32]byte}{{c.ReadCredentials[name],h.read},{c.ControlCredentials[name],h.control}}{
   if !credPattern.MatchString(entry.key){return nil,errors.New("independent owner credentials required")}
   d:=sha256.Sum256([]byte(entry.key));if seen[d]{return nil,errors.New("owner credential reuse denied")}
   seen[d]=true;entry.target[name]=d
  }
 }
 return h,nil
}
type Envelope struct {
 Schema string `json:"schema"`
 Application string `json:"application"`
 Service string `json:"service"`
 Revision uint32 `json:"revision"`
 ChainID int64 `json:"chain_id"`
 Operation string `json:"operation"`
 Nonce string `json:"nonce"`
 Requested int64 `json:"requested_at_epoch"`
 Request json.RawMessage `json:"request"`
}
type Response struct {
 Schema string `json:"schema"`
 Application string `json:"application"`
 Service string `json:"service"`
 Revision uint32 `json:"revision"`
 ChainID int64 `json:"chain_id"`
 Operation string `json:"operation"`
 Nonce string `json:"nonce"`
 Observed int64 `json:"observed_at_epoch"`
 Result any `json:"result"`
}
func unique(d *json.Decoder,depth int)error{
 if depth>16{return errors.New("JSON depth")}
 t,e:=d.Token();if e!=nil{return e}
 switch t{
 case json.Delim('{'):
  seen:=map[string]bool{}
  for d.More(){key,e:=d.Token();if e!=nil{return e};s,ok:=key.(string);if !ok||!jsonKeyPattern.MatchString(s)||seen[s]{return errors.New("invalid or duplicate JSON field")};seen[s]=true;if e=unique(d,depth+1);e!=nil{return e}}
  close,e:=d.Token();if e!=nil||close!=json.Delim('}'){return errors.New("invalid object")}
 case json.Delim('['):
  for d.More(){if e=unique(d,depth+1);e!=nil{return e}}
  close,e:=d.Token();if e!=nil||close!=json.Delim(']'){return errors.New("invalid array")}
 case json.Delim('}'),json.Delim(']'):return errors.New("invalid JSON")
 }
 return nil
}
func decode(raw []byte,out any)error{
 if len(raw)==0||len(raw)>16384{return errors.New("request size")}
 trimmed:=bytes.TrimSpace(raw);if len(trimmed)==0||trimmed[0]!='{'{return errors.New("object required")}
 check:=json.NewDecoder(bytes.NewReader(raw));if e:=unique(check,0);e!=nil{return e}
 if _,e:=check.Token();e!=io.EOF{return errors.New("trailing JSON")}
 d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
 if e:=d.Decode(out);e!=nil{return e}
 if e:=d.Decode(new(any));e!=io.EOF{return errors.New("trailing JSON")}
 return nil
}
func reply(w http.ResponseWriter,status int,v any){
 w.Header().Set("Content-Type","application/json")
 w.Header().Set("Cache-Control","no-store")
 w.Header().Set("X-Content-Type-Options","nosniff")
 w.WriteHeader(status);_ =json.NewEncoder(w).Encode(v)
}
func deny(w http.ResponseWriter,status int){reply(w,status,map[string]string{"error":"owner_request_denied"})}
func (h *Handler) ServeHTTP(w http.ResponseWriter,r *http.Request){
 if r.Method!="POST"||r.TLS==nil||r.URL.RawQuery!=""||r.URL.ForceQuery||r.URL.RawPath!=""||
 r.Header.Get("Origin")!=""||r.Header.Get("Cookie")!=""||r.Header.Get("Sec-Fetch-Site")!=""||
 len(r.Header.Values("Content-Type"))!=1||r.Header.Get("Content-Type")!="application/json"||
 r.Header.Get("Content-Encoding")!=""||len(r.Header.Values("Authorization"))!=1{
  deny(w,403);return
 }
 parts:=strings.Split(r.URL.Path,"/")
 var credentials map[string][32]byte
 if len(parts)==3&&parts[0]==""&&parts[1]=="private"{credentials=h.read
 }else if len(parts)==4&&parts[0]==""&&parts[1]=="control"{credentials=h.control
 }else{deny(w,404);return}
 service:=parts[2];expected,ok:=credentials[service]
 auth:=r.Header.Get("Authorization");token:=strings.TrimPrefix(auth,"Bearer ")
 actual:=sha256.Sum256([]byte(token))
 if !ok||token==auth||!credPattern.MatchString(token)||subtle.ConstantTimeCompare(actual[:],expected[:])!=1{deny(w,403);return}
 raw,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,16384))
 if e!=nil{deny(w,400);return}
 if parts[1]=="control"{h.controlRoute(w,r,service,parts[3],raw);return}
 var q Envelope
 now:=h.config.Clock().Unix()
 if decode(raw,&q)!=nil||q.Schema!=Schema||q.Application!=Application||q.Service!=service||
 q.Revision!=h.config.Revisions[service]||q.ChainID!=h.config.ChainID||!noncePattern.MatchString(q.Nonce)||
 q.Requested<now-30||q.Requested>now{deny(w,400);return}
 var result any
 switch service{
 case "420Wallet":
  var in struct{Token string `json:"token"`}
  if ).MatchString(in.Token){deny(w,400);return}
  session,err:=h.config.Wallet.Introspect(r.Context(),in.Token)
  if err!=nil{deny(w,503);return}
  d:=sha256.Sum256([]byte(in.Token))
  result=map[string]any{"active":session!=nil,"token_sha256":hex.EncodeToString(d[:]),"session":session}
 case "420Identity":
  var in account.PBEligibilityChallenge
  if q.Operation!="minimum-disclosure-eligibility"||decode(q.Request,&in)!=nil{deny(w,400);return}
  out,err:=h.config.Identity.Verify(in);if err!=nil{deny(w,403);return};result=out
 case "420Notifications":
  var in struct{Recipient string `json:"recipient_ref"`;Subscription string `json:"subscription_id"`}
  if q.Operation!="recipient-subscription"||decode(q.Request,&in)!=nil||
  !opaquePattern.MatchString(in.Recipient)||!opaquePattern.MatchString(in.Subscription)||len(in.Subscription)>160{deny(w,400);return}
  selection,err:=h.config.Notifications.Selection(in.Recipient,in.Subscription)
  if err!=nil{deny(w,503);return}
  result=map[string]any{"recipient_ref":in.Recipient,"subscription_id":in.Subscription,"owned":selection!=nil,"selection":selection}
 default:deny(w,404);return
 }
 reply(w,200,Response{Schema:q.Schema,Application:q.Application,Service:service,Revision:q.Revision,
 ChainID:q.ChainID,Operation:q.Operation,Nonce:q.Nonce,Observed:h.config.Clock().Unix(),Result:result})
}
func (h *Handler) controlRoute(w http.ResponseWriter,r *http.Request,service,operation string,raw []byte){
 switch service+"/"+operation{
 case "420Wallet/begin":
  var in struct{Address string `json:"address"`;Kind string `json:"kind"`}
  if decode(raw,&in)!=nil{deny(w,400);return}
  v,e:=h.config.Wallet.Begin(in.Address,in.Kind);if e!=nil{deny(w,403);return};reply(w,200,v);return
 case "420Wallet/complete":
  var in struct{ID string `json:"challenge_id"`;Signature string `json:"signature"`}
  if decode(raw,&in)!=nil{deny(w,400);return}
  token,e:=h.config.Wallet.Complete(r.Context(),in.ID,in.Signature)
  if e!=nil{deny(w,403);return};reply(w,200,map[string]string{"token":token});return
 case "420Wallet/revoke":
  var in struct{Token string `json:"token"`}
  if decode(raw,&in)!=nil||len(in.Token)!=64{deny(w,400);return}
  h.config.Wallet.Revoke(in.Token)
 case "420Identity/admit":
  var in account.PBSignedEligibility
  if decode(raw,&in)!=nil{deny(w,400);return}
  if e:=h.config.Identity.Admit(in);e!=nil{deny(w,403);return}
 case "420Notifications/admit":
  var in subscriptions.PBSignedConsent
  if decode(raw,&in)!=nil{deny(w,400);return}
  if e:=h.config.Notifications.Admit(in);e!=nil{deny(w,403);return}
 default:deny(w,404);return
 }
 reply(w,200,map[string]bool{"accepted":true})
}
