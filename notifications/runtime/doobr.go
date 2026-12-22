package runtime

// DOOBr private, authenticated event dispatch. The canonical Notifications
// owner resolves the current consumer and consent; providers receive only a
// generic template, destination and stable idempotency key.
import (
 "bytes"
 "context"
 "crypto/ed25519"
 "crypto/rand"
 "encoding/hex"
 "encoding/base64"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "net/url"
 "regexp"
 "time"
)

type DOOBrNoticeConfig struct {
 Tenant, Credential string
 SigningSeed []byte
 AuthorityURL, AuthorityCredential string
 ProviderURL, ProviderCredential string
 ProviderReceiptKey []byte
}
type doobrNoticePayload struct {
 OrderID string `json:"order_id"`
 CommandID string `json:"command_id"`
 Revision int64 `json:"revision"`
 State string `json:"state"`
}
type doobrNoticeEvent struct {
 Schema string `json:"schema_version"`
 Tenant string `json:"tenant_id"`
 ID string `json:"event_id"`
 Type string `json:"event_type"`
 Payload doobrNoticePayload `json:"payload"`
}
type doobrNoticeRequest struct {
 Schema string `json:"schema"`
 Nonce string `json:"nonce"`
 Event json.RawMessage `json:"event"`
 ReconcileOnly *bool `json:"reconcile_only"`
}
var doobrUUID=regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$")
var doobrStates=map[string]string{
 "ORDER_APPROVE_ELIGIBILITY":"ELIGIBLE","ORDER_READY_PICKUP":"RETAILER_READY","ORDER_OFFER":"OFFERED",
 "ORDER_ASSIGN":"ASSIGNED","ORDER_PICKUP":"PICKED_UP","ORDER_START_TRANSIT":"IN_TRANSIT",
 "ORDER_START_HANDOFF":"HANDOFF_PENDING","ORDER_DELIVER":"DELIVERED","ORDER_CLOSE":"CLOSED",
 "ORDER_FAIL_DELIVERY":"DELIVERY_FAILED","ORDER_REQUIRE_RETURN":"RETURN_REQUIRED","ORDER_RETURN":"RETURNED",
 "ORDER_RECONCILE":"RECONCILED","ORDER_DISPUTE":"DISPUTED","ORDER_CANCEL":"CANCELLED","ORDER_EXPIRE":"EXPIRED",
}
// Reject duplicate JSON keys as well as unknown fields and trailing content.
func doobrDecode(raw []byte,v any)error{
 d:=json.NewDecoder(bytes.NewReader(raw));d.UseNumber()
 var walk func()error
 walk=func()error{
  t,e:=d.Token();if e!=nil{return e}
  switch t{
  case json.Delim('{'):
   seen:=map[string]bool{}
   for d.More(){k,e:=d.Token();if e!=nil{return e};s,ok:=k.(string);if !ok||seen[s]{return errors.New("duplicate JSON field")};seen[s]=true;if e=walk();e!=nil{return e}}
   _,e=d.Token();return e
  case json.Delim('['):
   for d.More(){if e=walk();e!=nil{return e}};_,e=d.Token();return e
  }
  return nil
 }
 if e:=walk();e!=nil{return e};if _,e:=d.Token();e!=io.EOF{return errors.New("trailing JSON")}
 return liftdDecode(raw,v)
}
func doobrFields(raw []byte,keys ...string)bool{var m map[string]json.RawMessage;if json.Unmarshal(raw,&m)!=nil||len(m)!=len(keys){return false};for _,k:=range keys{if _,ok:=m[k];!ok{return false}};return true}
func NewDOOBrNoticeHandler(cfg DOOBrNoticeConfig,client *http.Client)(http.Handler,error){
 if !doobrUUID.MatchString(cfg.Tenant)||len(cfg.SigningSeed)!=32||len(cfg.ProviderReceiptKey)!=32{return nil,errors.New("invalid DOOBr notice keys or tenant")}
 seen:=map[string]bool{}
 for _,s:=range []string{cfg.Credential,cfg.AuthorityCredential,cfg.ProviderCredential}{
  if len(s)<32||len(s)>4096||seen[s]||!regexp.MustCompile("^[!-~]+$").MatchString(s){return nil,errors.New("invalid distinct service credentials")};seen[s]=true
 }
 for _,s:=range []string{cfg.AuthorityURL,cfg.ProviderURL}{u,e:=url.Parse(s);if e!=nil||u.Scheme!="https"||u.Hostname()==""||u.User!=nil||u.RawQuery!=""||u.Fragment!=""{return nil,errors.New("invalid approved endpoint")}}
 priv:=ed25519.NewKeyFromSeed(cfg.SigningSeed)
 if bytes.Equal(priv.Public().(ed25519.PublicKey),cfg.ProviderReceiptKey){return nil,errors.New("independent provider key required")}
 if client==nil{client=&http.Client{Timeout:3*time.Second}}
 cc:=*client;cc.Timeout=3*time.Second;cc.CheckRedirect=func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}
 call:=func(ctx context.Context,endpoint,cred string,body []byte,key string)([]byte,http.Header,error){
  r,e:=http.NewRequestWithContext(ctx,"POST",endpoint,bytes.NewReader(body));if e!=nil{return nil,nil,e}
  r.Header.Set("Content-Type","application/json");r.Header.Set("Authorization","Bearer "+cred)
  if key!=""{r.Header.Set("Idempotency-Key",key)}
  resp,e:=cc.Do(r);if e!=nil{return nil,nil,e};defer resp.Body.Close()
  b,e:=io.ReadAll(io.LimitReader(resp.Body,8193));if e!=nil||len(b)>8192||resp.StatusCode!=200{return nil,nil,errors.New("owner unavailable")}
  return b,resp.Header,nil
 }
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Cache-Control","no-store")
  deny:=func(){writeJSON(w,503,map[string]string{"error":"notification_unavailable"})}
  if r.Method!="POST"||r.Header.Get("Origin")!=""||r.Header.Get("Cookie")!=""||!liftdSecret(r.Header.Get("Authorization"),"Bearer "+cfg.Credential){writeJSON(w,403,map[string]string{"error":"denied"});return}
  if r.Header.Get("Content-Type")!="application/json"{deny();return}
  raw,e:=io.ReadAll(io.LimitReader(r.Body,8193));var q doobrNoticeRequest;var event doobrNoticeEvent
  if e!=nil||len(raw)>8192||doobrDecode(raw,&q)!=nil||!doobrFields(raw,"schema","nonce","event","reconcile_only")||q.Schema!="doobr-notifications-request/v1"||q.ReconcileOnly==nil||!liftdHex.MatchString(q.Nonce)||doobrDecode(q.Event,&event)!=nil||!doobrFields(q.Event,"schema_version","tenant_id","event_id","event_type","payload"){deny();return}
  var ef map[string]json.RawMessage;_ =json.Unmarshal(q.Event,&ef);if !doobrFields(ef["payload"],"order_id","command_id","revision","state"){deny();return}
  p:=event.Payload
  if event.Schema!="doobr-outbox/v1"||event.Tenant!=cfg.Tenant||!doobrUUID.MatchString(event.ID)||!doobrUUID.MatchString(p.OrderID)||!doobrUUID.MatchString(p.CommandID)||p.Revision<1||doobrStates[event.Type]==""||doobrStates[event.Type]!=p.State{deny();return}
  // Normalize raw event to canonical sorted JSON for the cross-language binding.
  var obj any
  dec:=json.NewDecoder(bytes.NewReader(q.Event));dec.UseNumber();if dec.Decode(&obj)!=nil{deny();return}
  canonical,e:=json.Marshal(obj);if e!=nil{deny();return}
  digest:=liftdHash(canonical);key:=liftdHash([]byte("doobr-notifications/v1:"+event.Tenant+":"+event.ID))
  type approval struct { EventDigest string `json:"event_digest"`; Nonce string `json:"nonce"`; Approved *bool `json:"approved"`; Destination string `json:"destination"`; ExpiresAt int64 `json:"expires_at"` }
  check:=func()(approval,error){
   var a approval
   challenge:=make([]byte,32);if _,e:=rand.Read(challenge);e!=nil{return a,e};nonce:=hex.EncodeToString(challenge)
   body,_:=json.Marshal(map[string]any{"schema":"doobr-notifications-authority/v1","nonce":nonce,"event_digest":digest,"event":json.RawMessage(canonical)})
   b,_,e:=call(r.Context(),cfg.AuthorityURL,cfg.AuthorityCredential,body,"")
   n:=time.Now().Unix()
   if e!=nil||doobrDecode(b,&a)!=nil||!doobrFields(b,"event_digest","nonce","approved","destination","expires_at")||a.Nonce!=nonce||a.EventDigest!=digest||a.ExpiresAt<=n||a.ExpiresAt>n+30||a.Approved==nil||*a.Approved&&(len(a.Destination)<1||len(a.Destination)>320)||!*a.Approved&&a.Destination!=""{return a,errors.New("authority unavailable")}
   return a,nil
  }
  // The provider lookup is authenticated, idempotent and privacy-minimized.
  // A previously delivered effect is reconciled even after consent withdrawal;
  // no new destination resolution or provider send occurs on that path.
  type providerAck struct{ID string `json:"id"`; RequestDigest string `json:"request_digest"`; Status string `json:"status"`; DeliveryID string `json:"delivery_id"`}
  provider:=func(operation,destination string)(providerAck,error){
   var ack providerAck
   data:=map[string]string{"operation":operation,"id":key,"event_digest":digest}
   if operation=="deliver"{data["destination"]=destination;data["template"]="private_update"}
   body,_:=json.Marshal(data)
   b,h,e:=call(r.Context(),cfg.ProviderURL,cfg.ProviderCredential,body,key)
   sig,se:=base64.RawURLEncoding.DecodeString(h.Get("X-Delivery-Signature"))
   if e!=nil||se!=nil||!ed25519.Verify(ed25519.PublicKey(cfg.ProviderReceiptKey),b,sig)||doobrDecode(b,&ack)!=nil||!doobrFields(b,"id","request_digest","status","delivery_id")||ack.ID!=key||ack.RequestDigest!=liftdHash(body){return ack,errors.New("unverified provider receipt")}
   switch ack.Status{
   case "not_found":if operation!="lookup"||ack.DeliveryID!=""{return ack,errors.New("invalid missing receipt")}
   case "delivered","pending","permanent_failure":if !liftdID.MatchString(ack.DeliveryID){return ack,errors.New("invalid delivery reference")}
   default:return ack,errors.New("invalid provider status")
   }
   return ack,nil
  }
  ack,e:=provider("lookup","");if e!=nil{deny();return}
  status,ref:="SUPPRESSED",key
  if ack.Status=="not_found"&&!*q.ReconcileOnly{
   a,e:=check();if e!=nil{deny();return}
   if *a.Approved{
    // Revalidate independent authority immediately before delivery.
    again,e:=check();if e!=nil||*again.Approved&&again.Destination!=a.Destination{deny();return}
    if *again.Approved{ack,e=provider("deliver",again.Destination);if e!=nil{deny();return}}
   }
  }
  switch ack.Status{case "delivered":status="DELIVERED";ref=ack.DeliveryID;case "pending":status="PENDING";ref=ack.DeliveryID;case "permanent_failure":status="PERMANENT_FAILURE";ref=ack.DeliveryID;case "not_found":default:deny();return}
  n:=time.Now().Unix()
  proof,_:=json.Marshal(map[string]any{"schema":"doobr-notifications-receipt/v1","nonce":q.Nonce,"event_digest":digest,"reconcile_only":*q.ReconcileOnly,"status":status,"receipt_ref":ref,"issued_at":n,"expires_at":n+30})
  writeJSON(w,200,map[string]string{"payload":base64.RawURLEncoding.EncodeToString(proof),"signature":base64.RawURLEncoding.EncodeToString(ed25519.Sign(priv,proof))})
 }),nil
}
