package runtime

import (
 "bytes"
 "context"
 "crypto/ed25519"
 "crypto/sha256"
 "crypto/subtle"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "net/url"
 "os"
 "path/filepath"
 "sync"
 "regexp"
 "time"
)

type LiftdNoticeConfig struct {
 Credential string
 SigningSeed []byte
 ConsentURL, ConsentCredential string
 DirectoryURL, DirectoryCredential string
 ProviderURL, ProviderCredential string
 ProviderReceiptKey []byte
 ReceiptDirectory string
}
type liftdEvent struct { Type string `json:"type"`; TripID string `json:"tripId"`; State string `json:"state"`; Revision int64 `json:"revision"` }
type liftdPayload struct { CommandID string `json:"commandId"`; Recipient string `json:"recipient"`; AccountID string `json:"accountId"`; ConsentRevision int64 `json:"consentRevision"`; Channel string `json:"channel"`; Event liftdEvent `json:"event"` }
type liftdRequest struct { Schema string `json:"schema"`; Operation string `json:"operation"`; Nonce string `json:"nonce"`; Payload liftdPayload `json:"payload"` }
var liftdID=regexp.MustCompile("^[A-Za-z0-9_-]{1,128}$")
var liftdHex=regexp.MustCompile("^[a-f0-9]{64}$")
func liftdHash(b []byte)string{h:=sha256.Sum256(b);return hex.EncodeToString(h[:])}
func liftdDecode(raw []byte,v any)error{d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields();if e:=d.Decode(v);e!=nil{return e};var extra any;if d.Decode(&extra)!=io.EOF{return errors.New("trailing JSON")};return nil}
func liftdSecret(a,b string)bool{return subtle.ConstantTimeCompare([]byte(liftdHash([]byte(a))),[]byte(liftdHash([]byte(b))))==1}
func NewLiftdNoticeHandler(cfg LiftdNoticeConfig,client *http.Client)(http.Handler,error){
 if len(cfg.SigningSeed)!=32||len(cfg.ProviderReceiptKey)!=32{return nil,errors.New("invalid owner keys")}
 creds:=[]string{cfg.Credential,cfg.ConsentCredential,cfg.DirectoryCredential,cfg.ProviderCredential};seen:=map[string]bool{}
 for _,s:=range creds{if len(s)<32||len(s)>4096||seen[s]{return nil,errors.New("invalid owner credentials")};seen[s]=true}
 for _,s:=range []string{cfg.ConsentURL,cfg.DirectoryURL,cfg.ProviderURL}{u,e:=url.Parse(s);if e!=nil||u.Scheme!="https"||u.Hostname()==""||u.User!=nil||u.RawQuery!=""||u.Fragment!=""{return nil,errors.New("invalid owner endpoint")}}
 if client==nil{client=&http.Client{Timeout:5*time.Second}};cc:=*client;cc.CheckRedirect=func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}
 if !filepath.IsAbs(cfg.ReceiptDirectory){return nil,errors.New("absolute receipt directory required")}
 if e:=os.MkdirAll(cfg.ReceiptDirectory,0700);e!=nil{return nil,e};st,e:=os.Lstat(cfg.ReceiptDirectory);if e!=nil||!st.IsDir()||st.Mode().Perm()&0077!=0{return nil,errors.New("unsafe receipt directory")}
 var mu sync.Mutex
 type stored struct {Binding string; Status string; DeliveryID string}
 readReceipt:=func(key string)(stored,bool,error){var v stored;path:=filepath.Join(cfg.ReceiptDirectory,key+".json");st,e:=os.Lstat(path);if os.IsNotExist(e){return v,false,nil};if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()>4096{return v,false,errors.New("invalid receipt")};b,e:=os.ReadFile(path);if e!=nil||liftdDecode(b,&v)!=nil||!liftdHex.MatchString(v.Binding)||!liftdID.MatchString(v.DeliveryID)||!map[string]bool{"delivered":true,"permanent_failure":true}[v.Status]{return v,false,errors.New("invalid receipt")};return v,true,nil}
 saveReceipt:=func(key string,v stored)error{b,e:=json.Marshal(v);if e!=nil{return e};f,e:=os.CreateTemp(cfg.ReceiptDirectory,"receipt-");if e!=nil{return e};defer os.Remove(f.Name());if _,e=f.Write(b);e!=nil{f.Close();return e};if e=f.Sync();e!=nil{f.Close();return e};if e=f.Close();e!=nil{return e};if e=os.Rename(f.Name(),filepath.Join(cfg.ReceiptDirectory,key+".json"));e!=nil{return e};d,e:=os.Open(cfg.ReceiptDirectory);if e!=nil{return e};defer d.Close();return d.Sync()}
 private:=ed25519.NewKeyFromSeed(cfg.SigningSeed);if bytes.Equal(private.Public().(ed25519.PublicKey),cfg.ProviderReceiptKey){return nil,errors.New("separate provider key required")}
 call:=func(ctx context.Context,endpoint,credential string,p any,id string)([]byte,http.Header,error){
  b,e:=json.Marshal(p);if e!=nil{return nil,nil,e};r,e:=http.NewRequestWithContext(ctx,"POST",endpoint,bytes.NewReader(b));if e!=nil{return nil,nil,e}
  r.Header.Set("Authorization","Bearer "+credential);r.Header.Set("Content-Type","application/json");if id!=""{r.Header.Set("Idempotency-Key",id)}
  resp,e:=cc.Do(r);if e!=nil{return nil,nil,e};defer resp.Body.Close();raw,e:=io.ReadAll(io.LimitReader(resp.Body,8193));if e!=nil||len(raw)>8192||resp.StatusCode!=200{return nil,nil,errors.New("owner unavailable")};return raw,resp.Header,nil
 }
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Cache-Control","no-store");deny:=func(){writeJSON(w,503,map[string]string{"error":"notification_unavailable"})}
  if r.Header.Get("Origin")!=""||r.Header.Get("Cookie")!=""||!liftdSecret(r.Header.Get("Authorization"),"Bearer "+cfg.Credential){writeJSON(w,403,map[string]string{"error":"denied"});return}
  if r.Method=="GET"{writeJSON(w,200,map[string]bool{"ready":true});return}
  if r.Method!="POST"||r.Header.Get("Content-Type")!="application/json"{writeJSON(w,400,map[string]string{"error":"invalid_request"});return}
  raw,e:=io.ReadAll(io.LimitReader(r.Body,8193));var q liftdRequest
  if e!=nil||len(raw)>8192||liftdDecode(raw,&q)!=nil||q.Schema!="liftd-communication/v1"||q.Operation!="notify"||!liftdID.MatchString(q.Nonce){deny();return}
  p:=q.Payload;states:=map[string]bool{"REQUESTED":true,"ASSIGNED":true,"ARRIVED":true,"IN_PROGRESS":true,"COMPLETED":true,"CANCELLED":true}
  if !liftdHex.MatchString(p.CommandID)||!liftdID.MatchString(p.Recipient)||p.Recipient!=p.AccountID||p.ConsentRevision<1||(p.Channel!="email"&&p.Channel!="sms")||p.Event.Type!="liftd.trip.status"||!liftdID.MatchString(p.Event.TripID)||p.Event.Revision<0||!states[p.Event.State]{deny();return}
  // Check current authoritative consent and exact outbox identity, never trust event data alone.
  canonical:=map[string]any{"commandId":p.CommandID,"recipient":p.Recipient,"accountId":p.AccountID,"consentRevision":p.ConsentRevision,"channel":p.Channel,"event":map[string]any{"type":p.Event.Type,"tripId":p.Event.TripID,"state":p.Event.State,"revision":p.Event.Revision}}
  cb,_:=json.Marshal(canonical);binding:=liftdHash(cb)
  if !mu.TryLock(){deny();return};defer mu.Unlock()
  prior,found,e:=readReceipt(p.CommandID);if e!=nil||found&&prior.Binding!=binding{deny();return}
  check:=func()(bool,error){b,_,e:=call(r.Context(),cfg.ConsentURL,cfg.ConsentCredential,canonical,"");var v struct{Approved bool `json:"approved"`; Binding string `json:"binding"`};if e!=nil||liftdDecode(b,&v)!=nil||v.Binding!=liftdHash(cb){return false,errors.New("invalid consent proof")};return v.Approved,nil}
  status,delivery:="suppressed",p.CommandID
  approved,e:=check();if e!=nil{deny();return}
  if approved&&found{status,delivery=prior.Status,prior.DeliveryID}else if approved{
   b,_,e:=call(r.Context(),cfg.DirectoryURL,cfg.DirectoryCredential,map[string]any{"accountId":p.AccountID,"channel":p.Channel,"consentRevision":p.ConsentRevision},"")
   var d struct{AccountID string `json:"accountId"`; Channel string `json:"channel"`; ConsentRevision int64 `json:"consentRevision"`; Destination string `json:"destination"`; Active bool `json:"active"`}
   if e!=nil||liftdDecode(b,&d)!=nil||d.AccountID!=p.AccountID||d.Channel!=p.Channel||d.ConsentRevision!=p.ConsentRevision{deny();return}
   if d.Active{
    if d.Destination==""||len(d.Destination)>320{deny();return}
    approved,e=check();if e!=nil{deny();return}
    if approved{
     // No trip, route, participant, message or payment content leaves the owner.
     b,h,e:=call(r.Context(),cfg.ProviderURL,cfg.ProviderCredential,map[string]string{"commandId":p.CommandID,"destination":d.Destination,"channel":p.Channel,"template":"private_update"},p.CommandID)
     var a struct{CommandID string `json:"commandId"`; DeliveryID string `json:"deliveryId"`; Status string `json:"status"`}
     sig,se:=base64.RawURLEncoding.DecodeString(h.Get("X-Delivery-Signature"))
     if e!=nil||se!=nil||!ed25519.Verify(ed25519.PublicKey(cfg.ProviderReceiptKey),b,sig)||liftdDecode(b,&a)!=nil||a.CommandID!=p.CommandID||!liftdID.MatchString(a.DeliveryID)||!map[string]bool{"pending":true,"delivered":true,"permanent_failure":true}[a.Status]{deny();return}
     status,delivery=a.Status,a.DeliveryID
     if status!="pending"{if e=saveReceipt(p.CommandID,stored{binding,status,delivery});e!=nil{deny();return}}
    }
   }
  }
  now:=time.Now().Unix();proof,_:=json.Marshal(map[string]any{"schema":"liftd-communication-receipt/v1","owner":"420Notifications","operation":q.Operation,"nonce":q.Nonce,"requestDigest":liftdHash(raw),"issuedAt":now,"expiresAt":now+30,"result":map[string]any{"commandId":p.CommandID,"recipient":p.Recipient,"consentRevision":p.ConsentRevision,"status":status,"deliveryId":delivery}})
  writeJSON(w,200,map[string]string{"payload":base64.RawURLEncoding.EncodeToString(proof),"signature":base64.RawURLEncoding.EncodeToString(ed25519.Sign(private,proof))})
 }),nil
}
