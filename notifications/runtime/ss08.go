package runtime

import(
 "bytes"
 "context"
 "crypto/ed25519"
 "crypto/sha256"
 "crypto/subtle"
 "encoding/hex"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "net/url"
 "regexp"
 "time"
 "github.com/420integrated/420-integrated/notifications/delivery"
)

var ErrSmokeNotice=errors.New("SmokeSignals notification unavailable")
var smokeUUID=regexp.MustCompile("^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$")
type SmokeNoticeRequest struct{EventID string `json:"eventId"`;Channel string `json:"channel"`}
type SmokeNoticeApproval struct{Request SmokeNoticeRequest `json:"request"`;Approved bool `json:"approved"`;Recipient string `json:"recipient,omitempty"`}
type SmokeNoticeReceipt struct{Request SmokeNoticeRequest `json:"request"`;Status string `json:"status"`;Signature []byte `json:"signature"`}
type SmokeNoticeConfig struct{
 Credential,SourceURL,SourceCredential,ProviderURL,ProviderCredential string
 SigningSeed,ProviderReceiptKey []byte
}
type smokeProviderRequest struct{Key string `json:"idempotencyKey"`;Recipient string `json:"recipient"`;Channel string `json:"channel"`;Template string `json:"template"`}
type smokeProviderReceipt struct{Key string `json:"idempotencyKey"`;Status string `json:"status"`;Signature []byte `json:"signature"`}
func(q SmokeNoticeRequest)Valid()bool{return smokeUUID.MatchString(q.EventID)&&(q.Channel=="email"||q.Channel=="push")}
func smokeSecret(v string)bool{return len(v)>=32&&len(v)<=4096&&regexp.MustCompile("^[!-~]+$").MatchString(v)}
func smokeURL(v string)bool{u,e:=url.Parse(v);return e==nil&&u.Scheme=="https"&&u.Hostname()!=""&&u.User==nil&&u.RawQuery==""&&!u.ForceQuery&&u.Fragment==""&&u.Path!=""}
func smokeClient(client *http.Client)*http.Client{var c http.Client;if client!=nil{c=*client};c.Timeout=4*time.Second;c.CheckRedirect=func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse};return &c}
func smokePost(ctx context.Context,c *http.Client,endpoint,secret string,in,out any,key string)error{
 b,e:=json.Marshal(in);if e!=nil{return ErrSmokeNotice};r,e:=http.NewRequestWithContext(ctx,"POST",endpoint,bytes.NewReader(b));if e!=nil{return ErrSmokeNotice}
 r.Header.Set("Content-Type","application/json");r.Header.Set("Authorization","Bearer "+secret);if key!=""{r.Header.Set("Idempotency-Key",key)}
 resp,e:=c.Do(r);if e!=nil{return ErrSmokeNotice};defer resp.Body.Close()
 if resp.StatusCode!=200||resp.TLS==nil{return ErrSmokeNotice};raw,e:=io.ReadAll(io.LimitReader(resp.Body,8193));if e!=nil||len(raw)>8192||doobrDecode(raw,out)!=nil{return ErrSmokeNotice};return nil
}
func smokeSigned(v any,status string)[]byte{raw,_:=json.Marshal(v);return append(raw,[]byte("\n"+status)...)}
func NewSmokeNoticeHandler(cfg SmokeNoticeConfig,client *http.Client)(http.Handler,error){return NewSmokeNoticeHandlerWithDevices(cfg,client,nil)}
func NewSmokeNoticeHandlerWithDevices(cfg SmokeNoticeConfig,client *http.Client,devices *SmokeDevices)(http.Handler,error){
 if !smokeURL(cfg.SourceURL)||!smokeURL(cfg.ProviderURL)||len(cfg.SigningSeed)!=32||len(cfg.ProviderReceiptKey)!=32{return nil,ErrSmokeNotice}
 seen:=map[string]bool{};for _,s:=range []string{cfg.Credential,cfg.SourceCredential,cfg.ProviderCredential}{if !smokeSecret(s)||seen[s]{return nil,ErrSmokeNotice};seen[s]=true}
 key:=ed25519.NewKeyFromSeed(cfg.SigningSeed);if bytes.Equal(key.Public().(ed25519.PublicKey),cfg.ProviderReceiptKey){return nil,ErrSmokeNotice}
 c:=smokeClient(client)
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store")
 if r.Method!="POST"||r.Header.Get("Origin")!=""||r.Header.Get("Cookie")!=""||len(r.Header.Values("Authorization"))!=1||subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")),[]byte("Bearer "+cfg.Credential))!=1{w.WriteHeader(403);return}
 if r.Header.Get("Content-Type")!="application/json"||r.URL.RawQuery!=""{w.WriteHeader(400);return}
 raw,e:=io.ReadAll(io.LimitReader(r.Body,2049));var q SmokeNoticeRequest
 if e!=nil||len(raw)>2048||doobrDecode(raw,&q)!=nil||!q.Valid(){w.WriteHeader(400);return}
 var a SmokeNoticeApproval
 if smokePost(r.Context(),c,cfg.SourceURL,cfg.SourceCredential,q,&a,"")!=nil||a.Request!=q||a.Approved&&!smokeUUID.MatchString(a.Recipient)||!a.Approved&&a.Recipient!=""{w.WriteHeader(503);return}
 status:="suppressed"
 if a.Approved&&q.Channel=="push"&&devices!=nil{var e error;status,e=devices.Deliver(r.Context(),a.Recipient,q.EventID);if e!=nil{w.WriteHeader(503);return}}else if a.Approved{
  // The established Notifications deterministic key binds the event,
  // channel and private recipient. Only the approved provider resolves
  // the actual email or push endpoint; no content or author is forwarded.
  k,e:=delivery.DeterministicKey("smoke-signals:"+q.Channel,q.EventID,"420notifications",a.Recipient);if e!=nil{w.WriteHeader(503);return}
  hash:=sha256.Sum256([]byte(k));id:=hex.EncodeToString(hash[:])
  p:=smokeProviderRequest{id,a.Recipient,q.Channel,"private_update"}
  var receipt smokeProviderReceipt
  if smokePost(r.Context(),c,cfg.ProviderURL,cfg.ProviderCredential,p,&receipt,id)!=nil||receipt.Key!=id||receipt.Status!="delivered"||!ed25519.Verify(cfg.ProviderReceiptKey,smokeSigned(p,receipt.Status),receipt.Signature){w.WriteHeader(503);return}
  status="delivered"
 }
 writeJSON(w,200,SmokeNoticeReceipt{q,status,ed25519.Sign(key,smokeSigned(q,status))})
 }),nil
}
type SmokeNoticeClient struct{endpoint,credential string;key ed25519.PublicKey;client *http.Client}
func NewSmokeNoticeClient(endpoint,credential string,key []byte,client *http.Client)(*SmokeNoticeClient,error){
 if !smokeURL(endpoint)||!smokeSecret(credential)||len(key)!=32{return nil,ErrSmokeNotice}
 return &SmokeNoticeClient{endpoint,credential,append(ed25519.PublicKey(nil),key...),smokeClient(client)},nil
}
func(c *SmokeNoticeClient)Deliver(ctx context.Context,q SmokeNoticeRequest)(string,error){
 if c==nil||!q.Valid(){return "",ErrSmokeNotice};var out SmokeNoticeReceipt
 if smokePost(ctx,c.client,c.endpoint,c.credential,q,&out,"")!=nil||out.Request!=q||(out.Status!="delivered"&&out.Status!="suppressed")||!ed25519.Verify(c.key,smokeSigned(q,out.Status),out.Signature){return "",ErrSmokeNotice}
 return out.Status,nil
}
