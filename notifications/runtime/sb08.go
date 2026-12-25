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

var ErrShutterBudNotice=errors.New("ShutterBud notification unavailable")
var sbNoticeUUID=regexp.MustCompile("^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$")
type ShutterBudNoticeRequest struct{EventID string `json:"eventId"`;Channel string `json:"channel"`}
type ShutterBudNoticeApproval struct{Request ShutterBudNoticeRequest `json:"request"`;Approved bool `json:"approved"`;Recipient string `json:"recipient,omitempty"`}
type ShutterBudNoticeReceipt struct{Request ShutterBudNoticeRequest `json:"request"`;Status string `json:"status"`;Signature []byte `json:"signature"`}
type ShutterBudNoticeConfig struct{
 Credential,SourceURL,SourceCredential,ProviderURL,ProviderCredential,MailURL,MailCredential string
 SigningSeed,ProviderReceiptKey,MailReceiptKey []byte
}
type sbNoticeProviderRequest struct{EventID string `json:"eventId"`;Key string `json:"idempotencyKey"`;Recipient string `json:"recipient"`;Channel string `json:"channel"`;Template string `json:"template"`}
type sbNoticeProviderReceipt struct{Key string `json:"idempotencyKey"`;Status string `json:"status"`;Signature []byte `json:"signature"`}
func(q ShutterBudNoticeRequest)Valid()bool{return sbNoticeUUID.MatchString(q.EventID)&&(q.Channel=="email"||q.Channel=="push")}
func sbNoticeSecret(v string)bool{return len(v)>=32&&len(v)<=4096&&regexp.MustCompile("^[!-~]+$").MatchString(v)}
func sbNoticeURL(v string)bool{u,e:=url.Parse(v);return e==nil&&u.Scheme=="https"&&u.Hostname()!=""&&u.User==nil&&u.RawQuery==""&&!u.ForceQuery&&u.Fragment==""&&u.Path!=""}
func sbNoticeClient(client *http.Client)*http.Client{var c http.Client;if client!=nil{c=*client};c.Timeout=4*time.Second;c.CheckRedirect=func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse};return &c}
func sbNoticePost(ctx context.Context,c *http.Client,endpoint,secret string,in,out any,key string)error{
 b,e:=json.Marshal(in);if e!=nil{return ErrShutterBudNotice};r,e:=http.NewRequestWithContext(ctx,"POST",endpoint,bytes.NewReader(b));if e!=nil{return ErrShutterBudNotice}
 r.Header.Set("Content-Type","application/json");r.Header.Set("Authorization","Bearer "+secret);if key!=""{r.Header.Set("Idempotency-Key",key)}
 resp,e:=c.Do(r);if e!=nil{return ErrShutterBudNotice};defer resp.Body.Close()
 if resp.StatusCode!=200||resp.TLS==nil{return ErrShutterBudNotice};raw,e:=io.ReadAll(io.LimitReader(resp.Body,8193));if e!=nil||len(raw)>8192||doobrDecode(raw,out)!=nil{return ErrShutterBudNotice};return nil
}
func sbNoticeSigned(v any,status string)[]byte{raw,_:=json.Marshal(v);return append(raw,[]byte("\n"+status)...)}
func NewShutterBudNoticeHandler(cfg ShutterBudNoticeConfig,client *http.Client)(http.Handler,error){
 return NewShutterBudNoticeHandlerWithDevices(cfg,client,nil)
}
// If a separately provisioned ShutterBud native device authority is available,
// use it for push only. Legacy email and external push behavior remain unchanged.
func NewShutterBudNoticeHandlerWithDevices(cfg ShutterBudNoticeConfig,client *http.Client,devices *ShutterBudDevices)(http.Handler,error){
 if !sbNoticeURL(cfg.SourceURL)||!sbNoticeURL(cfg.ProviderURL)||!sbNoticeURL(cfg.MailURL)||len(cfg.SigningSeed)!=32||len(cfg.ProviderReceiptKey)!=32||len(cfg.MailReceiptKey)!=32{return nil,ErrShutterBudNotice}
 seen:=map[string]bool{};for _,s:=range []string{cfg.Credential,cfg.SourceCredential,cfg.ProviderCredential,cfg.MailCredential}{if !sbNoticeSecret(s)||seen[s]{return nil,ErrShutterBudNotice};seen[s]=true}
 key:=ed25519.NewKeyFromSeed(cfg.SigningSeed);if bytes.Equal(key.Public().(ed25519.PublicKey),cfg.ProviderReceiptKey)||bytes.Equal(key.Public().(ed25519.PublicKey),cfg.MailReceiptKey)||bytes.Equal(cfg.MailReceiptKey,cfg.ProviderReceiptKey){return nil,ErrShutterBudNotice}
 c:=sbNoticeClient(client)
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store")
 if r.Method!="POST"||r.Header.Get("Origin")!=""||r.Header.Get("Cookie")!=""||len(r.Header.Values("Authorization"))!=1||subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")),[]byte("Bearer "+cfg.Credential))!=1{w.WriteHeader(403);return}
 if r.Header.Get("Content-Type")!="application/json"||r.URL.RawQuery!=""{w.WriteHeader(400);return}
 raw,e:=io.ReadAll(io.LimitReader(r.Body,2049));var q ShutterBudNoticeRequest
 if e!=nil||len(raw)>2048||doobrDecode(raw,&q)!=nil||!q.Valid(){w.WriteHeader(400);return}
 var a ShutterBudNoticeApproval
 if sbNoticePost(r.Context(),c,cfg.SourceURL,cfg.SourceCredential,q,&a,"")!=nil||a.Request!=q||a.Approved&&!sbNoticeUUID.MatchString(a.Recipient)||!a.Approved&&a.Recipient!=""{w.WriteHeader(503);return}
 status:="suppressed"
 if a.Approved&&q.Channel=="push"&&devices!=nil{
  status,e=devices.Deliver(r.Context(),a.Recipient,q.EventID)
  if e!=nil{w.WriteHeader(503);return}
 }else if a.Approved{
  // The established Notifications deterministic key binds the event,
  // channel and private recipient. Only the approved provider resolves
  // the actual email or push endpoint; no content or author is forwarded.
  k,e:=delivery.DeterministicKey("shutterbud:"+q.Channel,q.EventID,"420notifications",a.Recipient);if e!=nil{w.WriteHeader(503);return}
  hash:=sha256.Sum256([]byte(k));id:=hex.EncodeToString(hash[:])
  p:=sbNoticeProviderRequest{q.EventID,id,a.Recipient,q.Channel,"private_update"}
  endpoint,secret,key:=cfg.ProviderURL,cfg.ProviderCredential,cfg.ProviderReceiptKey
  if q.Channel=="email"{endpoint,secret,key=cfg.MailURL,cfg.MailCredential,cfg.MailReceiptKey}
  var receipt sbNoticeProviderReceipt
  if sbNoticePost(r.Context(),c,endpoint,secret,p,&receipt,id)!=nil||receipt.Key!=id||(receipt.Status!="delivered"&&receipt.Status!="suppressed")||!ed25519.Verify(key,sbNoticeSigned(p,receipt.Status),receipt.Signature){w.WriteHeader(503);return}
  status=receipt.Status
 }
 writeJSON(w,200,ShutterBudNoticeReceipt{q,status,ed25519.Sign(key,sbNoticeSigned(q,status))})
 }),nil
}
type ShutterBudNoticeClient struct{endpoint,credential string;key ed25519.PublicKey;client *http.Client}
func NewShutterBudNoticeClient(endpoint,credential string,key []byte,client *http.Client)(*ShutterBudNoticeClient,error){
 if !sbNoticeURL(endpoint)||!sbNoticeSecret(credential)||len(key)!=32{return nil,ErrShutterBudNotice}
 return &ShutterBudNoticeClient{endpoint,credential,append(ed25519.PublicKey(nil),key...),sbNoticeClient(client)},nil
}
func(c *ShutterBudNoticeClient)Deliver(ctx context.Context,q ShutterBudNoticeRequest)(string,error){
 if c==nil||!q.Valid(){return "",ErrShutterBudNotice};var out ShutterBudNoticeReceipt
 if sbNoticePost(ctx,c.client,c.endpoint,c.credential,q,&out,"")!=nil||out.Request!=q||(out.Status!="delivered"&&out.Status!="suppressed")||!ed25519.Verify(c.key,sbNoticeSigned(q,out.Status),out.Signature){return "",ErrShutterBudNotice}
 return out.Status,nil
}
