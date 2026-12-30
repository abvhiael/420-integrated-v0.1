package runtime

import (
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "regexp"
 "sort"
 "strconv"
 "strings"
 "sync"
 "syscall"
 "time"

 mediasecurity "github.com/420integrated/420-integrated/media/security"
 "github.com/420integrated/420-integrated/notifications/subscriptions"
)

const creatorSubscriptionMax=4096
const creatorSubscriptionOwnerMax=64
const creatorSubscriptionDiskMax=4<<20
const creatorSubscriptionCapability="notifications.doobtube"
var creatorWallet=regexp.MustCompile("^0x[0-9a-f]{40}$")
var creatorSubscriptionID=regexp.MustCompile("^dt-sub-[0-9a-f]{64}$")
var creatorAssetID=regexp.MustCompile("^dt-[0-9a-f]{64}$")
var errCreatorSubscriptions=errors.New("Notifications creator subscription unavailable")
type CreatorSubscription struct{
 ID string `json:"id"`
 UserRef string `json:"user_ref"`
 CreatorRef string `json:"creator_ref"`
 Revision uint64 `json:"revision"`
 Active bool `json:"active"`
 ConsentAt time.Time `json:"consent_at"`
 UpdatedAt time.Time `json:"updated_at"`
 Channel string `json:"channel"`
 PromotionalConsent bool `json:"promotional_consent"`
 DeliveryStatus string `json:"delivery_status"`
}
type CreatorNotice struct{
 ID string `json:"id"`
 AssetID string `json:"asset_id"`
 CreatorRef string `json:"creator_ref"`
 Version uint64 `json:"version"`
 UpdatedAt time.Time `json:"updated_at"`
}
type CreatorNoticePage struct{
 Items []CreatorNotice `json:"items"`
 More bool `json:"more"`
 DeliveryStatus string `json:"delivery_status"`
}
// A reader must independently verify current canonical public Media state.
// A delivery status reports a pull-feed observation, never push receipt or
// confirmation of viewing by a remote device.
type CreatorNoticeReader interface{
 Notices(context.Context,string,time.Time)(CreatorNoticePage,error)
}
type creatorSubscriptionDisk struct{
 Chain uint64
 Network string
 Records map[string]CreatorSubscription
}
type CreatorSubscriptions struct{
 mu sync.Mutex
 lock *os.File
 root string
 chain uint64
 network string
 sessions mediasecurity.SessionVerifier
 source CreatorNoticeReader
 disk creatorSubscriptionDisk
 failed bool
 now func()time.Time
}
func validCreatorWallet(w string)bool{return creatorWallet.MatchString(w)&&w!="0x"+strings.Repeat("0",40)}
func creatorID(chain uint64,network,user,creator string)string{
 // The whole normalized wallet and creator, network, chain and channel
 // participate in the identity; no truncated prefixes or delimiter ambiguity.
 raw,_:=json.Marshal([]any{"420/NOTIFICATIONS/DOOBTUBE/SUBSCRIPTION/V1",chain,network,user,creator,"in_app"})
 sum:=sha256.Sum256(raw);return "dt-sub-"+hex.EncodeToString(sum[:])
}
func (v CreatorSubscription) validate(chain uint64,network string)bool{
 model:=subscriptions.Subscription{ID:v.ID,Filters:subscriptions.Filters{Topics:[]string{"creator:"+v.CreatorRef}},Channels:[]subscriptions.Channel{subscriptions.ChannelInApp},MinimumSeverity:subscriptions.SeverityInfo,Active:true,OperationalConsent:true,PromotionalConsent:false}
 return validCreatorWallet(v.UserRef)&&validCreatorWallet(v.CreatorRef)&&v.ID==creatorID(chain,network,v.UserRef,v.CreatorRef)&&v.Revision>0&&!v.ConsentAt.IsZero()&&!v.UpdatedAt.Before(v.ConsentAt)&&v.Channel=="in_app"&&!v.PromotionalConsent&&v.DeliveryStatus==creatorDeliveryState(v.Active)&&model.Validate()==nil
}
func creatorDeliveryState(active bool)string{if active{return "not_checked"};return "cancelled"}
func OpenCreatorSubscriptions(root string,chain uint64,network string,sessions mediasecurity.SessionVerifier,source CreatorNoticeReader)(*CreatorSubscriptions,error){
 if !filepath.IsAbs(root)||filepath.Clean(root)!=root||chain==0||!regexp.MustCompile("^[A-Za-z0-9._:-]{1,128}$").MatchString(network)||sessions==nil||source==nil{return nil,errCreatorSubscriptions}
 st,e:=os.Lstat(root);resolved,re:=filepath.EvalSymlinks(root)
 if e!=nil||re!=nil||resolved!=root||!st.IsDir()||st.Mode().Perm()&0077!=0{return nil,errCreatorSubscriptions}
 lock,e:=os.OpenFile(filepath.Join(root,".doobtube-subscriptions.lock"),os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW,0600);if e!=nil{return nil,errCreatorSubscriptions}
 ls,e:=lock.Stat();if e!=nil||!ls.Mode().IsRegular()||ls.Mode().Perm()&0077!=0||syscall.Flock(int(lock.Fd()),syscall.LOCK_EX|syscall.LOCK_NB)!=nil{lock.Close();return nil,errCreatorSubscriptions}
 s:=&CreatorSubscriptions{lock:lock,root:root,chain:chain,network:network,sessions:sessions,source:source,now:time.Now,disk:creatorSubscriptionDisk{Chain:chain,Network:network,Records:map[string]CreatorSubscription{}}}
 path:=filepath.Join(root,"doobtube-subscriptions.json")
 if st,e=os.Lstat(path);e==nil{
  if !st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()<1||st.Size()>creatorSubscriptionDiskMax{s.Close();return nil,errCreatorSubscriptions}
  raw,e:=os.ReadFile(path);if e!=nil||doobrDecode(raw,&s.disk)!=nil||s.disk.Chain!=chain||s.disk.Network!=network||s.disk.Records==nil||len(s.disk.Records)>creatorSubscriptionMax{s.Close();return nil,errCreatorSubscriptions}
  counts:=map[string]int{}
  for id,v:=range s.disk.Records{counts[v.UserRef]++;if id!=v.ID||!v.validate(chain,network)||counts[v.UserRef]>creatorSubscriptionOwnerMax{s.Close();return nil,errCreatorSubscriptions}}
 }else if !os.IsNotExist(e){s.Close();return nil,errCreatorSubscriptions}
 if e=s.save(s.disk);e!=nil{s.Close();return nil,e};return s,nil
}
func(s *CreatorSubscriptions) Close()error{s.mu.Lock();defer s.mu.Unlock();if s.lock==nil{return nil};f:=s.lock;s.lock=nil;return f.Close()}
func(s *CreatorSubscriptions) save(next creatorSubscriptionDisk)error{
 raw,e:=json.Marshal(next);if e!=nil||len(raw)>creatorSubscriptionDiskMax{return errCreatorSubscriptions}
 f,e:=os.CreateTemp(s.root,".creator-consent-");if e!=nil{return errCreatorSubscriptions};defer os.Remove(f.Name())
 if _,e=f.Write(raw);e!=nil{f.Close();return errCreatorSubscriptions}
 if e=f.Sync();e!=nil{f.Close();return errCreatorSubscriptions};if e=f.Close();e!=nil{return errCreatorSubscriptions}
 if e=os.Rename(f.Name(),filepath.Join(s.root,"doobtube-subscriptions.json"));e!=nil{return errCreatorSubscriptions}
 d,e:=os.Open(s.root);if e!=nil{return errCreatorSubscriptions};defer d.Close();return d.Sync()
}
func(s *CreatorSubscriptions) put(v CreatorSubscription)error{
 next:=creatorSubscriptionDisk{Chain:s.chain,Network:s.network,Records:make(map[string]CreatorSubscription,len(s.disk.Records)+1)}
 for k,r:=range s.disk.Records{next.Records[k]=r};next.Records[v.ID]=v
 if e:=s.save(next);e!=nil{s.failed=true;return e};s.disk=next;return nil
}
func(s *CreatorSubscriptions) actor(r *http.Request)(mediasecurity.SessionClaims,error){
 var none mediasecurity.SessionClaims
 h:=r.Header.Values("Authorization")
 if len(h)!=1||!strings.HasPrefix(h[0],"Bearer ")||r.Header.Get("Origin")!=""||r.Header.Get("Cookie")!=""{return none,mediasecurity.ErrSessionRequired}
 c,e:=mediasecurity.RequireSession(r.Context(),s.sessions,strings.TrimPrefix(h[0],"Bearer "),s.chain,s.network,creatorSubscriptionCapability,s.now().UTC())
 if e!=nil||c.Actor!=c.Wallet||!validCreatorWallet(c.Wallet){return none,mediasecurity.ErrSessionRequired};return c,nil
}
func(s *CreatorSubscriptions) reply(w http.ResponseWriter,status int,data any){
 writeJSON(w,status,map[string]any{"version":"v1","data":data})
}
func(s *CreatorSubscriptions) failure(w http.ResponseWriter,status int,code string){
 writeJSON(w,status,map[string]any{"version":"v1","error":map[string]string{"code":code,"message":"creator subscription request not confirmed"}})
}
func(s *CreatorSubscriptions) ServeHTTP(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","private, no-store")
 w.Header().Set("X-Content-Type-Options","nosniff")
 if r.Method=="GET"&&r.URL.Path=="/v1/doobtube/capabilities"&&r.URL.RawQuery==""{
  s.mu.Lock();ready:=s.lock!=nil&&!s.failed;s.mu.Unlock()
  if !ready{s.failure(w,503,"UNAVAILABLE");return}
  s.reply(w,200,map[string]any{"service_id":"420/service/notifications/v1","api_version":"v1","chain_id":s.chain,"network":s.network,"creator_subscriptions":true,"in_app_pull":true,"external_delivery":false});return
 }
 c,e:=s.actor(r);if e!=nil{s.failure(w,401,"UNAUTHORIZED");return}
 id:=r.PathValue("id")
 if id!=""&&!creatorSubscriptionID.MatchString(id){s.failure(w,400,"INVALID_REQUEST");return}
 s.mu.Lock()
 if s.lock==nil||s.failed{s.mu.Unlock();s.failure(w,503,"UNAVAILABLE");return}
 if r.Method=="GET"&&r.URL.Path=="/v1/doobtube/subscriptions"&&r.URL.RawQuery==""{
  items:=[]CreatorSubscription{};for _,v:=range s.disk.Records{if v.UserRef==c.Wallet{items=append(items,v)}}
  s.mu.Unlock();sort.Slice(items,func(i,j int)bool{return items[i].ID<items[j].ID});s.reply(w,200,map[string]any{"items":items,"next_cursor":""});return
 }
 if r.Method=="GET"&&strings.HasSuffix(r.URL.Path,"/notices")&&id!=""&&r.URL.RawQuery==""{
  v,ok:=s.disk.Records[id];s.mu.Unlock()
  if !ok||v.UserRef!=c.Wallet{s.failure(w,404,"NOT_FOUND");return}
  if !v.Active{s.failure(w,409,"CONSENT_CANCELLED");return}
  ctx,cancel:=context.WithTimeout(r.Context(),8*time.Second);defer cancel()
  p,e:=s.source.Notices(ctx,v.CreatorRef,v.ConsentAt)
  if e!=nil||ctx.Err()!=nil{s.failure(w,503,"DELIVERY_UNAVAILABLE");return}
  if len(p.Items)>24{s.failure(w,503,"DELIVERY_UNAVAILABLE");return}
  if p.Items==nil{p.Items=[]CreatorNotice{}}
  seen:=map[string]bool{}
  for i,n:=range p.Items{
   if n.CreatorRef!=v.CreatorRef||!creatorAssetID.MatchString(n.AssetID)||n.Version==0||n.UpdatedAt.Before(v.ConsentAt)||seen[n.AssetID]{s.failure(w,503,"DELIVERY_UNAVAILABLE");return}
   seen[n.AssetID]=true
   raw,_:=json.Marshal([]any{"420/NOTIFICATIONS/DOOBTUBE/NOTICE/V1",id,v.Revision,n.AssetID,n.Version});h:=sha256.Sum256(raw);p.Items[i].ID="dt-notice-"+hex.EncodeToString(h[:])
  }
  // Check both consent revision and session again after the remote read.
  fresh,e:=s.actor(r)
  s.mu.Lock();current,ok:=s.disk.Records[id];ready:=s.lock!=nil&&!s.failed;s.mu.Unlock()
  if e!=nil||fresh.SessionID!=c.SessionID||fresh.Wallet!=c.Wallet||!ready||!ok||!current.Active||current.Revision!=v.Revision{s.failure(w,409,"CONSENT_CHANGED");return}
  p.DeliveryStatus="no_new_updates";if len(p.Items)>0{p.DeliveryStatus="available_in_app"}
  s.reply(w,200,p);return
 }
 defer s.mu.Unlock()
 if r.Method=="POST"&&r.URL.Path=="/v1/doobtube/subscriptions"&&r.URL.RawQuery==""{
  if r.Header.Get("Content-Type")!="application/json"{s.failure(w,400,"INVALID_REQUEST");return}
  raw,e:=io.ReadAll(io.LimitReader(r.Body,4097))
  var in struct{CreatorRef string `json:"creator_ref"`;Consent bool `json:"consent"`;ExpectedRevision uint64 `json:"expected_revision"`}
  if e!=nil||len(raw)>4096||doobrDecode(raw,&in)!=nil||!in.Consent||!validCreatorWallet(in.CreatorRef){s.failure(w,400,"INVALID_REQUEST");return}
  id=creatorID(s.chain,s.network,c.Wallet,in.CreatorRef);v,exists:=s.disk.Records[id]
  if exists&&v.Active{
   if in.ExpectedRevision!=v.Revision&&in.ExpectedRevision!=v.Revision-1{s.failure(w,409,"REVISION_CONFLICT");return}
   s.reply(w,200,v);return
  }
  if exists&&in.ExpectedRevision!=v.Revision||!exists&&in.ExpectedRevision!=0||v.Revision==^uint64(0){s.failure(w,409,"REVISION_CONFLICT");return}
  if !exists{n:=0;for _,x:=range s.disk.Records{if x.UserRef==c.Wallet{n++}};if len(s.disk.Records)>=creatorSubscriptionMax||n>=creatorSubscriptionOwnerMax{s.failure(w,429,"CAPACITY");return}}
  now:=s.now().UTC()
  v=CreatorSubscription{ID:id,UserRef:c.Wallet,CreatorRef:in.CreatorRef,Revision:v.Revision+1,Active:true,ConsentAt:now,UpdatedAt:now,Channel:"in_app",DeliveryStatus:"not_checked"}
  if !v.validate(s.chain,s.network)||s.put(v)!=nil{s.failure(w,503,"UNAVAILABLE");return}
  s.reply(w,200,v);return
 }
 if r.Method=="DELETE"&&id!=""{
  q:=r.URL.Query();rev,e:=strconv.ParseUint(q.Get("revision"),10,64)
  if e!=nil||rev==0||len(q)!=1||len(q["revision"])!=1||r.ContentLength!=0{s.failure(w,400,"INVALID_REQUEST");return}
  v,ok:=s.disk.Records[id];if !ok||v.UserRef!=c.Wallet{s.failure(w,404,"NOT_FOUND");return}
  if !v.Active&&(v.Revision==rev||v.Revision==rev+1){s.reply(w,200,v);return}
  if rev!=v.Revision||rev==^uint64(0){s.failure(w,409,"REVISION_CONFLICT");return}
  v.Active=false;v.Revision++;v.UpdatedAt=s.now().UTC();v.DeliveryStatus="cancelled"
  if s.put(v)!=nil{s.failure(w,503,"UNAVAILABLE");return};s.reply(w,200,v);return
 }
 s.failure(w,400,"INVALID_REQUEST")
}
