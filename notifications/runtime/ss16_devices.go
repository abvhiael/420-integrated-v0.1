package runtime

import (
 "bytes"
 "context"
 "crypto/aes"
 "crypto/cipher"
 "crypto/ed25519"
 "crypto/rand"
 "crypto/sha256"
 "crypto/subtle"
 "encoding/hex"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "regexp"
 "strings"
 "sync"
 "time"
)

type SmokeDeviceRequest struct{
 Operation string `json:"operation"`
 Recipient string `json:"recipient"`
 SessionDigest string `json:"sessionDigest"`
 Platform string `json:"platform"`
 Installation string `json:"installation"`
 Token string `json:"token"`
}
type SmokeDeviceBinding struct{
 Recipient string `json:"recipient"`
 SessionDigest string `json:"sessionDigest"`
}
type SmokeDeviceApproval struct{
 Binding SmokeDeviceBinding `json:"binding"`
 Active bool `json:"active"`
}
type SmokeDeviceReceipt struct{
 RequestDigest string `json:"requestDigest"`
 Status string `json:"status"`
 Signature []byte `json:"signature"`
}
var ssDigest=regexp.MustCompile("^[0-9a-f]{64}$")
var ssFCM=regexp.MustCompile("^[A-Za-z0-9_:-]+$")
var ssAPNS=regexp.MustCompile("^[0-9a-f]{32,256}$")
func(q SmokeDeviceRequest)Valid()bool{
 if (q.Operation!="register"&&q.Operation!="unregister")||!smokeUUID.MatchString(q.Recipient)||!smokeUUID.MatchString(q.Installation)||!ssDigest.MatchString(q.SessionDigest){return false}
 return q.Platform=="android"&&len(q.Token)>=20&&len(q.Token)<=2048&&ssFCM.MatchString(q.Token)||q.Platform=="ios"&&len(q.Token)%2==0&&ssAPNS.MatchString(q.Token)
}
func deviceDigest(q SmokeDeviceRequest)string{raw,_:=json.Marshal(q);d:=sha256.Sum256(raw);return hex.EncodeToString(d[:])}
func deviceReceiptBytes(digest,status string)[]byte{return []byte("420/smoke-device/v1\n"+digest+"\n"+status)}
type SmokeDeviceClient struct{endpoint,credential string;key ed25519.PublicKey;client *http.Client}
func NewSmokeDeviceClient(endpoint,credential string,key []byte,client *http.Client)(*SmokeDeviceClient,error){
 if !smokeURL(endpoint)||!smokeSecret(credential)||len(key)!=32{return nil,ErrSmokeNotice}
 return &SmokeDeviceClient{endpoint,credential,append(ed25519.PublicKey(nil),key...),smokeClient(client)},nil
}
func(c *SmokeDeviceClient)Change(ctx context.Context,q SmokeDeviceRequest)(string,error){
 if c==nil||!q.Valid(){return "",ErrSmokeNotice};var out SmokeDeviceReceipt
 want:="registered";if q.Operation=="unregister"{want="unregistered"}
 if smokePost(ctx,c.client,c.endpoint,c.credential,q,&out,"")!=nil||out.RequestDigest!=deviceDigest(q)||out.Status!=want||!ed25519.Verify(c.key,deviceReceiptBytes(out.RequestDigest,out.Status),out.Signature){return "",ErrSmokeNotice};return out.Status,nil
}
type SmokeDeviceConfig struct{
 Credential,SourceURL,SourceCredential,StorePath string
 StoreKey,SigningSeed []byte
 FCMProject,FCMTokenFile,APNsTokenFile string
 APNsSandbox bool
}
type smokeDevice struct{Request SmokeDeviceRequest;Expires int64}
type smokeDeviceDisk struct{Devices map[string]smokeDevice;Receipts map[string]int64}
type SmokeDevices struct{
 cfg SmokeDeviceConfig
 client *http.Client
 key ed25519.PrivateKey
 aead cipher.AEAD
 mu sync.Mutex
 disk smokeDeviceDisk
 lock *os.File
}
func openPrivate(path string,max int64)([]byte,error){
 st,e:=os.Lstat(path);if e!=nil{return nil,e};if !st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()>max{return nil,ErrSmokeNotice}
 f,e:=os.Open(path);if e!=nil{return nil,e};defer f.Close();return io.ReadAll(io.LimitReader(f,max+1))
}
func OpenSmokeDevices(cfg SmokeDeviceConfig,client *http.Client)(*SmokeDevices,error){
 if !smokeSecret(cfg.Credential)||!smokeSecret(cfg.SourceCredential)||cfg.Credential==cfg.SourceCredential||!smokeURL(cfg.SourceURL)||!filepath.IsAbs(cfg.StorePath)||len(cfg.StoreKey)!=32||len(cfg.SigningSeed)!=32||bytes.Equal(cfg.StoreKey,cfg.SigningSeed){return nil,ErrSmokeNotice}
 if (cfg.FCMProject=="")!=(cfg.FCMTokenFile=="")||cfg.FCMProject!=""&&(!regexp.MustCompile("^[a-z0-9-]{4,64}$").MatchString(cfg.FCMProject)||!filepath.IsAbs(cfg.FCMTokenFile))||cfg.APNsTokenFile!=""&&!filepath.IsAbs(cfg.APNsTokenFile)||cfg.FCMProject==""&&cfg.APNsTokenFile==""{return nil,ErrSmokeNotice}
 dir,e:=os.Lstat(filepath.Dir(cfg.StorePath));if e!=nil||!dir.IsDir()||dir.Mode().Perm()&0077!=0{return nil,ErrSmokeNotice}
 block,e:=aes.NewCipher(cfg.StoreKey);if e!=nil{return nil,e};aead,e:=cipher.NewGCM(block);if e!=nil{return nil,e}
 lock,e:=os.OpenFile(cfg.StorePath+".lock",os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);if e!=nil{return nil,ErrSmokeNotice}
 s:=&SmokeDevices{cfg:cfg,client:smokeClient(client),key:ed25519.NewKeyFromSeed(cfg.SigningSeed),aead:aead,lock:lock,disk:smokeDeviceDisk{Devices:map[string]smokeDevice{},Receipts:map[string]int64{}}}
 raw,e:=openPrivate(cfg.StorePath,16*1024*1024)
 if errors.Is(e,os.ErrNotExist){if e=s.persist(s.disk);e!=nil{_ =s.Close();return nil,e};return s,nil}
 if e!=nil||len(raw)<aead.NonceSize()+aead.Overhead(){_ =s.Close();return nil,ErrSmokeNotice}
 plain,e:=aead.Open(nil,raw[:aead.NonceSize()],raw[aead.NonceSize():],[]byte("420/smoke-devices/v1"));if e!=nil||json.Unmarshal(plain,&s.disk)!=nil||s.disk.Devices==nil||s.disk.Receipts==nil||len(s.disk.Devices)>5000||len(s.disk.Receipts)>50000{_ =s.Close();return nil,ErrSmokeNotice}
 for id,v:=range s.disk.Devices{if id!=v.Request.Installation||!v.Request.Valid()||v.Request.Operation!="register"{_ =s.Close();return nil,ErrSmokeNotice}}
 for id:=range s.disk.Receipts{if !ssDigest.MatchString(id){_ =s.Close();return nil,ErrSmokeNotice}}
 return s,nil
}
func(s *SmokeDevices) Close()error{s.mu.Lock();defer s.mu.Unlock();if s.lock==nil{return nil};e:=s.lock.Close();s.lock=nil;other:=os.Remove(s.cfg.StorePath+".lock");if e!=nil{return e};return other}
func(s *SmokeDevices) persist(next smokeDeviceDisk)error{
 raw,e:=json.Marshal(next);if e!=nil||len(raw)>15*1024*1024{return ErrSmokeNotice}
 nonce:=make([]byte,s.aead.NonceSize());if _,e=rand.Read(nonce);e!=nil{return e}
 sealed:=s.aead.Seal(nonce,nonce,raw,[]byte("420/smoke-devices/v1"))
 f,e:=os.CreateTemp(filepath.Dir(s.cfg.StorePath),".smoke-devices-");if e!=nil{return e};name:=f.Name();defer os.Remove(name)
 if _,e=f.Write(sealed);e!=nil{f.Close();return e};if e=f.Sync();e!=nil{f.Close();return e};if e=f.Close();e!=nil{return e}
 if e=os.Rename(name,s.cfg.StorePath);e!=nil{return e};dir,e:=os.Open(filepath.Dir(s.cfg.StorePath));if e!=nil{return e};defer dir.Close();if e=dir.Sync();e!=nil{return e};snapshot:=smokeDeviceDisk{Devices:map[string]smokeDevice{},Receipts:map[string]int64{}};for k,v:=range next.Devices{snapshot.Devices[k]=v};for k,v:=range next.Receipts{snapshot.Receipts[k]=v};s.disk=snapshot;return nil
}
func(s *SmokeDevices) next(now int64)smokeDeviceDisk{
 out:=smokeDeviceDisk{Devices:map[string]smokeDevice{},Receipts:map[string]int64{}}
 for k,v:=range s.disk.Devices{if v.Expires>now{out.Devices[k]=v}}
 for k,v:=range s.disk.Receipts{if v>now{out.Receipts[k]=v}};return out
}
func(s *SmokeDevices) approved(ctx context.Context,b SmokeDeviceBinding)(bool,error){
 var v SmokeDeviceApproval
 if smokePost(ctx,s.client,s.cfg.SourceURL,s.cfg.SourceCredential,b,&v,"")!=nil||v.Binding!=b{return false,ErrSmokeNotice};return v.Active,nil
}
func(s *SmokeDevices) ServeHTTP(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","no-store")
 if r.Method!="POST"||r.Header.Get("Origin")!=""||r.Header.Get("Cookie")!=""||len(r.Header.Values("Authorization"))!=1||subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")),[]byte("Bearer "+s.cfg.Credential))!=1{w.WriteHeader(403);return}
 if r.Header.Get("Content-Type")!="application/json"||r.URL.RawQuery!=""{w.WriteHeader(400);return}
 raw,e:=io.ReadAll(io.LimitReader(r.Body,4097));var q SmokeDeviceRequest
 if e!=nil||len(raw)>4096||doobrDecode(raw,&q)!=nil||!q.Valid(){w.WriteHeader(400);return}
 s.mu.Lock();defer s.mu.Unlock()
 if s.lock==nil{w.WriteHeader(503);return};now:=time.Now().Unix();next:=s.next(now);status:="unregistered"
 old,found:=next.Devices[q.Installation]
 if found&&old.Request.Recipient!=q.Recipient{w.WriteHeader(403);return}
 if q.Operation=="register"{
  if q.Platform=="android"&&s.cfg.FCMProject==""||q.Platform=="ios"&&s.cfg.APNsTokenFile==""{w.WriteHeader(503);return}
  ok,e:=s.approved(r.Context(),SmokeDeviceBinding{q.Recipient,q.SessionDigest});if e!=nil{w.WriteHeader(503);return};if !ok{w.WriteHeader(403);return}
  count:=0;for id,v:=range next.Devices{if id==q.Installation{continue};if v.Request.Token==q.Token&&v.Request.Platform==q.Platform{w.WriteHeader(409);return};if v.Request.Recipient==q.Recipient{count++}}
  if count>=4||!found&&len(next.Devices)>=5000{w.WriteHeader(429);return}
  next.Devices[q.Installation]=smokeDevice{q,now+86400};status="registered"
 }else if found{
  // Current owner and exact token/platform only; revocation can still be
  // requested after permission withdrawal, without any positive consent.
  if old.Request.Platform!=q.Platform||old.Request.Token!=q.Token{w.WriteHeader(403);return};delete(next.Devices,q.Installation)
 }
 if e=s.persist(next);e!=nil{w.WriteHeader(503);return};digest:=deviceDigest(q)
 writeJSON(w,200,SmokeDeviceReceipt{digest,status,ed25519.Sign(s.key,deviceReceiptBytes(digest,status))})
}
func(s *SmokeDevices) send(ctx context.Context,v smokeDevice,event string)error{
 q:=v.Request;var endpoint,credential string;var data any
 if q.Platform=="android"{
  raw,e:=openPrivate(s.cfg.FCMTokenFile,4096);if e!=nil{return ErrSmokeNotice};credential=strings.TrimSpace(string(raw));endpoint="https://fcm.googleapis.com/v1/projects/"+s.cfg.FCMProject+"/messages:send"
  data=map[string]any{"message":map[string]any{"token":q.Token,"data":map[string]string{"event":"private_update"},"android":map[string]any{"priority":"normal","ttl":"60s","collapse_key":"smokesignals-updates"}}}
 }else{
  raw,e:=openPrivate(s.cfg.APNsTokenFile,4096);if e!=nil{return ErrSmokeNotice};credential=strings.TrimSpace(string(raw));host:="api.push.apple.com";if s.cfg.APNsSandbox{host="api.sandbox.push.apple.com"};endpoint="https://"+host+"/3/device/"+q.Token
  data=map[string]any{"aps":map[string]any{"alert":map[string]string{"title":"SmokeSignals","body":"Open to check for updates"}},"event":"private_update"}
 }
 if !smokeSecret(credential){return ErrSmokeNotice}
 raw,_:=json.Marshal(data);req,e:=http.NewRequestWithContext(ctx,"POST",endpoint,bytes.NewReader(raw));if e!=nil{return ErrSmokeNotice}
 req.Header.Set("Authorization","Bearer "+credential);req.Header.Set("Content-Type","application/json")
 if q.Platform=="ios"{req.Header.Set("apns-topic","org.integrated420.smokesignals");req.Header.Set("apns-push-type","alert");req.Header.Set("apns-priority","10");req.Header.Set("apns-collapse-id","smokesignals-updates");req.Header.Set("apns-expiration","0")}
 res,e:=s.client.Do(req);if e!=nil{return ErrSmokeNotice};defer res.Body.Close();if res.StatusCode!=200||res.TLS==nil{return ErrSmokeNotice}
 if q.Platform=="ios"{if res.Header.Get("apns-id")==""{return ErrSmokeNotice};return nil}
 var receipt struct{Name string};b,e:=io.ReadAll(io.LimitReader(res.Body,8193));if e!=nil||len(b)>8192||json.Unmarshal(b,&receipt)!=nil||!strings.HasPrefix(receipt.Name,"projects/"+s.cfg.FCMProject+"/messages/")||len(receipt.Name)<=len("projects/"+s.cfg.FCMProject+"/messages/"){return ErrSmokeNotice};return nil
}
// Deliver is invoked only after the existing SS-08 notice source approval.
// A fresh 420ID session/consent check is made per device. A durable accepted
// receipt prevents repeated provider calls for known successful deliveries;
// an ambiguous transport failure may still cause a generic collapsed hint.
func(s *SmokeDevices) Deliver(ctx context.Context,recipient,event string)(string,error){
 if !smokeUUID.MatchString(recipient)||!smokeUUID.MatchString(event){return "",ErrSmokeNotice}
 s.mu.Lock();defer s.mu.Unlock();if s.lock==nil{return "",ErrSmokeNotice}
 now:=time.Now().Unix();next:=s.next(now);delivered:=false
 for id,v:=range next.Devices{
  if v.Request.Recipient!=recipient{continue}
  d:=sha256.Sum256([]byte(event+"\n"+id));key:=hex.EncodeToString(d[:]);if next.Receipts[key]>now{delivered=true;continue}
  active,e:=s.approved(ctx,SmokeDeviceBinding{recipient,v.Request.SessionDigest});if e!=nil{return "",e};if !active{delete(next.Devices,id);if e=s.persist(next);e!=nil{return "",e};continue}
  if len(next.Receipts)>=50000{return "",ErrSmokeNotice}
  if e=s.send(ctx,v,event);e!=nil{return "",e};next.Receipts[key]=now+86400;if e=s.persist(next);e!=nil{return "",e};delivered=true
 }
 if delivered{return "delivered",nil};return "suppressed",nil
}
