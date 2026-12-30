package livestream

import (
 "context"
 "crypto/rand"
 "crypto/sha256"
 "crypto/subtle"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "os"
 "path/filepath"
 "regexp"
 "sort"
 "strconv"
 "strings"
 "sync"
 "syscall"
 "time"
 "unicode/utf8"

 "github.com/420integrated/420-integrated/media/api"
 "github.com/420integrated/420-integrated/media/node/ethadapter"
 "github.com/420integrated/420-integrated/media/node/mediaprocessor"
 "github.com/420integrated/420-integrated/media/security"
)

const broadcastLease=90*time.Second
const broadcastFreshness=15*time.Second
const broadcastInterval=2*time.Second
const broadcastMaxRecords=128
const broadcastMaxActive=4
const broadcastMaxDuration=1800
const broadcastMaxBytes=32<<20
const broadcastStateMax=4<<20
var broadcastWallet=regexp.MustCompile("^0x[0-9a-f]{40}$")
var broadcastWord=regexp.MustCompile("^0x[0-9a-f]{64}$")
type broadcastError struct{code api.ErrorCode}
func(e broadcastError) Error()string{return "broadcast "+string(e.code)}
func(e broadcastError) APIErrorCode()api.ErrorCode{return e.code}
func berr(c api.ErrorCode)error{return broadcastError{c}}
type clipNormalizer interface{NormalizeBroadcastClip(context.Context,[]byte)([]byte,error)}
type broadcastClip struct{Sequence uint64; At time.Time; Digest [32]byte; Data []byte}
type broadcastRecord struct{
 View api.BroadcastView
 Duration uint32
 Created,Started,Lease,LastAttempt time.Time
 Closed bool
 Credential,Session,LastInput [32]byte
 TotalBytes uint64
 Clips []broadcastClip
}
type broadcastState struct{Identity string; Records map[string]broadcastRecord}
type BrowserBroadcastRuntime struct{
 mu sync.Mutex
 lock *os.File
 root,identity,network string
 chain uint64
 authority StreamAuthority
 codec clipNormalizer
 state broadcastState
 busy map[string]bool
 slots chan struct{}
 now func()time.Time
}
// BroadcastConfig belongs to the trusted Media owner, never to a browser.
// The RPC, registry, network and codec image must be admitted by the owner.
type BroadcastConfig struct{
 Root,Registry,StreamsSelector,GenesisHash string
 RegistryCodeHash [32]byte
 Codec mediaprocessor.IsolatedConfig
}
func ConfigureBroadcastRuntime(s *api.Server,c BroadcastConfig,rpc ethadapter.RPC,scanner security.Scanner)(*BrowserBroadcastRuntime,error){
 if s==nil||s.Security==nil||s.Security.Sessions==nil||c.StreamsSelector!="0x7f7bd2df"||!separateBroadcastRoots(c.Root,c.Codec.Root)||c.Codec.MaxInputBytes<api.BroadcastClipMax||c.Codec.MaxOutputBytes<256<<10||c.Codec.MaxOutputBytes>256<<10||c.Codec.MaxMediaSeconds<5{return nil,ErrInvalidRequest}
 auth,e:=NewPinnedStreamAuthority(rpc,c.Registry,c.StreamsSelector,s.Security.ExpectedChainID,c.GenesisHash,c.RegistryCodeHash);if e!=nil{return nil,e}
 codec,e:=mediaprocessor.NewIsolatedExecutor(c.Codec,scanner);if e!=nil{return nil,e}
 identity:=strings.Join([]string{strings.ToLower(c.Registry),strings.ToLower(c.StreamsSelector),strings.ToLower(c.GenesisHash),hex.EncodeToString(c.RegistryCodeHash[:])},":")
 b,e:=openBroadcastRuntime(c.Root,identity,s.Security.ExpectedChainID,s.Security.ExpectedNetwork,auth,codec);if e!=nil{return nil,e}
 if e=s.ConfigureBrowserBroadcasts(b);e!=nil{b.Close();return nil,e};return b,nil
}
func separateBroadcastRoots(a,b string)bool{
 if !filepath.IsAbs(a)||!filepath.IsAbs(b){return false}
 a,b=filepath.Clean(a),filepath.Clean(b)
 return a!=b&&!strings.HasPrefix(a,b+string(os.PathSeparator))&&!strings.HasPrefix(b,a+string(os.PathSeparator))
}
func openBroadcastRuntime(root,identity string,chain uint64,network string,authority StreamAuthority,codec clipNormalizer)(*BrowserBroadcastRuntime,error){
 if !filepath.IsAbs(root)||filepath.Clean(root)!=root||identity==""||chain==0||network==""||authority==nil||codec==nil{return nil,ErrInvalidRequest}
 st,e:=os.Lstat(root);resolved,re:=filepath.EvalSymlinks(root);if e!=nil||re!=nil||resolved!=root||!st.IsDir()||st.Mode().Perm()&0077!=0{return nil,ErrInvalidRequest}
 f,e:=os.OpenFile(filepath.Join(root,".broadcast.lock"),os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW,0600);if e!=nil{return nil,ErrPersistence}
 if e=syscall.Flock(int(f.Fd()),syscall.LOCK_EX|syscall.LOCK_NB);e!=nil{f.Close();return nil,ErrPersistence}
 b:=&BrowserBroadcastRuntime{root:root,lock:f,identity:identity,chain:chain,network:network,authority:authority,codec:codec,now:time.Now,busy:map[string]bool{},slots:make(chan struct{},2)}
 b.identity=identity+":"+network+":"+strconv.FormatUint(chain,10)
 b.state=broadcastState{Identity:b.identity,Records:map[string]broadcastRecord{}}
 path:=filepath.Join(root,"broadcast.json")
 if st,e=os.Lstat(path);e==nil{
  if !st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()>broadcastStateMax||st.Size()==0{b.Close();return nil,ErrPersistence}
  raw,e:=os.ReadFile(path);if e!=nil||json.Unmarshal(raw,&b.state)!=nil||b.state.Identity!=b.identity||b.state.Records==nil||len(b.state.Records)>broadcastMaxRecords{b.Close();return nil,ErrPersistence}
 }else if !os.IsNotExist(e){b.Close();return nil,ErrPersistence}
 // A cold process must obtain fresh grants, not resume serving old bytes.
 // The original hard deadline and sequence survive a restart.
 for id,r:=range b.state.Records{
  if id!=r.View.ID||!segmentID.MatchString(id)||!broadcastWord.MatchString(r.View.StreamRef)||!broadcastWallet.MatchString(r.View.Controller)||r.Duration<30||r.Duration>broadcastMaxDuration||r.TotalBytes>broadcastMaxBytes||len(r.Clips)>2{b.Close();return nil,ErrPersistence}
  r.Credential=[32]byte{};r.Session=[32]byte{};r.Lease=time.Time{};r.Clips=nil
  b.state.Records[id]=r
 }
 if e=b.save();e!=nil{b.Close();return nil,e};return b,nil
}
func(b *BrowserBroadcastRuntime) Close()error{
 b.mu.Lock();defer b.mu.Unlock()
 if len(b.busy)>0{return ErrGatewayState}
 if b.lock==nil{return nil};f:=b.lock;b.lock=nil
 return f.Close()
}
func(b *BrowserBroadcastRuntime) save()error{
 if b.lock==nil{return berr(api.CodeUnavailable)}
 raw,e:=json.Marshal(b.state);if e!=nil||len(raw)>broadcastStateMax{return berr(api.CodeUnavailable)}
 f,e:=os.CreateTemp(b.root,".broadcast-state-");if e!=nil{return berr(api.CodeUnavailable)};defer os.Remove(f.Name())
 if _,e=f.Write(raw);e!=nil{f.Close();return berr(api.CodeUnavailable)}
 if e=f.Sync();e!=nil{f.Close();return berr(api.CodeUnavailable)};if e=f.Close();e!=nil{return berr(api.CodeUnavailable)}
 if e=os.Rename(f.Name(),filepath.Join(b.root,"broadcast.json"));e!=nil{return berr(api.CodeUnavailable)}
 d,e:=os.Open(b.root);if e!=nil{return berr(api.CodeUnavailable)};defer d.Close()
 if e=d.Sync();e!=nil{return berr(api.CodeUnavailable)};return nil
}
// Never report a failed journal update as durable or allow it to authorize
// delivery. An uncertain fsync/rename outcome fences this owner until reopen.
func(b *BrowserBroadcastRuntime) put(r broadcastRecord)error{
 b.state.Records[r.View.ID]=r
 if e:=b.save();e!=nil{if b.lock!=nil{b.lock.Close();b.lock=nil};return e};return nil
}
func(b *BrowserBroadcastRuntime) actor(ctx context.Context)(security.SessionClaims,error){
 c,ok:=api.AuthenticatedActor(ctx);w:=strings.ToLower(c.Wallet)
 if !ok||!c.Capabilities["media.livestream"]||c.ChainID!=b.chain||c.Network!=b.network||c.SessionID==""||!c.ExpiresAt.After(b.now())||!broadcastWallet.MatchString(w)||w=="0x"+strings.Repeat("0",40){return security.SessionClaims{},berr(api.CodeForbidden)}
 c.Wallet=w;return c,nil
}
func(b *BrowserBroadcastRuntime) owned(ctx context.Context,id string)(broadcastRecord,security.SessionClaims,error){
 var z broadcastRecord;c,e:=b.actor(ctx);if e!=nil{return z,c,e}
 if b.lock==nil{return z,c,berr(api.CodeUnavailable)}
 r,ok:=b.state.Records[id];if !ok||r.View.Controller!=c.Wallet{return z,c,berr(api.CodeNotFound)};return r,c,nil
}
func(b *BrowserBroadcastRuntime) canonical(ctx context.Context,r broadcastRecord,live bool)error{
 if ctx.Err()!=nil||b.lock==nil{return berr(api.CodeUnavailable)}
 var id [32]byte;raw,e:=hex.DecodeString(strings.TrimPrefix(r.View.StreamRef,"0x"));if e!=nil||len(raw)!=32{return berr(api.CodeInvalidRequest)};copy(id[:],raw)
 s,e:=b.authority.Snapshot(ctx,id);if e!=nil{return berr(api.CodeUnavailable)}
 if s.Retired||!strings.EqualFold(s.Controller,r.View.Controller)||live&&!s.Live{return berr(api.CodeForbidden)};return nil
}
func(b *BrowserBroadcastRuntime) view(r broadcastRecord)api.BroadcastView{
 v:=r.View;n:=b.now().UTC()
 switch{case r.Closed:v.Status="CLOSED"
 case !r.Started.IsZero()&&!v.ExpiresAt.After(n):v.Status="EXPIRED"
 case r.Started.IsZero():v.Status="CREATED"
 case !r.Lease.After(n):v.Status="INTERRUPTED"
 case len(r.Clips)>0&&r.Clips[len(r.Clips)-1].At.Add(broadcastFreshness).After(n):v.Status="LIVE"
 case r.View.Sequence>0:v.Status="INTERRUPTED"
 default:v.Status="WAITING"}
 return v
}
func(b *BrowserBroadcastRuntime) sweep()error{
 n:=b.now();changed:=false
 for id,r:=range b.state.Records{
  if b.busy[id]{continue}
  v:=b.view(r)
  if (v.Status=="EXPIRED"||v.Status=="CLOSED"||v.Status=="CREATED")&&r.View.UpdatedAt.Add(24*time.Hour).Before(n){delete(b.state.Records,id);changed=true;continue}
  if v.Status=="EXPIRED"||v.Status=="CLOSED"||v.Status=="INTERRUPTED"{
   if len(r.Clips)>0{r.Clips=nil;changed=true}
   if !r.Lease.After(n)||v.Status=="EXPIRED"||v.Status=="CLOSED"{if r.Credential!=([32]byte{}){changed=true};r.Credential=[32]byte{};r.Session=[32]byte{}}
   b.state.Records[id]=r
  }
 }
 if changed{if e:=b.save();e!=nil{b.lock.Close();b.lock=nil;return e}};return nil
}
func(b *BrowserBroadcastRuntime) Create(ctx context.Context,in api.BroadcastCreate)(api.BroadcastView,error){
 b.mu.Lock();defer b.mu.Unlock();var z api.BroadcastView
 c,e:=b.actor(ctx);if e!=nil{return z,e}
 if b.lock==nil{return z,berr(api.CodeUnavailable)}
 title:=strings.TrimSpace(in.Title)
 if !segmentID.MatchString(in.ID)||!broadcastWord.MatchString(in.StreamRef)||in.StreamRef=="0x"+strings.Repeat("0",64)||title==""||len(title)>120||!utf8.ValidString(title)||strings.ContainsAny(title,"\r\n\x00")||in.Duration<30||in.Duration>broadcastMaxDuration{return z,berr(api.CodeInvalidRequest)}
 if e=b.sweep();e!=nil{return z,e}
 if r,ok:=b.state.Records[in.ID];ok{
  if r.View.Controller!=c.Wallet{return z,berr(api.CodeNotFound)}
  if r.View.StreamRef!=in.StreamRef||r.View.Title!=title||r.Duration!=in.Duration{return z,berr(api.CodeConflict)}
  if e=b.canonical(ctx,r,false);e!=nil{return z,e};return b.view(r),nil
 }
 if len(b.state.Records)>=broadcastMaxRecords{return z,berr(api.CodeRateLimited)}
 drafts:=0;for _,r:=range b.state.Records{if r.View.Controller==c.Wallet&&b.view(r).Status=="CREATED"{drafts++}};if drafts>=4{return z,berr(api.CodeRateLimited)}
 n:=b.now().UTC();r:=broadcastRecord{View:api.BroadcastView{ID:in.ID,Controller:c.Wallet,StreamRef:in.StreamRef,Title:title,Protocol:"webm-clip-v1",UpdatedAt:n},Duration:in.Duration,Created:n}
 if e=b.canonical(ctx,r,false);e!=nil{return z,e}
 if e=b.put(r);e!=nil{return z,e};return b.view(r),nil
}
func(b *BrowserBroadcastRuntime) Get(ctx context.Context,id string)(api.BroadcastView,error){
 b.mu.Lock();defer b.mu.Unlock()
 r,_,e:=b.owned(ctx,id);if e!=nil{return api.BroadcastView{},e}
 v:=b.view(r);if e=b.canonical(ctx,r,false);e!=nil{return api.BroadcastView{},e}
 if v.Status=="LIVE"||v.Status=="WAITING"{if e=b.canonical(ctx,r,true);e!=nil{v.Status="UNAVAILABLE"}}
 return v,nil
}
func(b *BrowserBroadcastRuntime) Mine(ctx context.Context)(api.Page[api.BroadcastView],error){
 b.mu.Lock();defer b.mu.Unlock();p:=api.Page[api.BroadcastView]{Items:[]api.BroadcastView{}}
 c,e:=b.actor(ctx);if e!=nil{return p,e};if b.lock==nil{return p,berr(api.CodeUnavailable)}
 for _,r:=range b.state.Records{
  if r.View.Controller!=c.Wallet{continue}
  if e=b.canonical(ctx,r,false);e!=nil{if x,ok:=e.(broadcastError);ok&&x.code==api.CodeForbidden{continue};return p,e}
  v:=b.view(r);if v.Status=="LIVE"||v.Status=="WAITING"{if e=b.canonical(ctx,r,true);e!=nil{v.Status="UNAVAILABLE"}}
  p.Items=append(p.Items,v)
 }
 sort.Slice(p.Items,func(i,j int)bool{return p.Items[i].ID<p.Items[j].ID});return p,nil
}
func(b *BrowserBroadcastRuntime) Grant(ctx context.Context,id string)(api.BroadcastGrant,error){
 b.mu.Lock();defer b.mu.Unlock();var z api.BroadcastGrant
 r,c,e:=b.owned(ctx,id);if e!=nil{return z,e}
 if b.busy[id]{return z,berr(api.CodeConflict)}
 n:=b.now().UTC();v:=b.view(r)
 if r.Closed||v.Status=="EXPIRED"||r.TotalBytes>=broadcastMaxBytes{return z,berr(api.CodeConflict)}
 if e=b.canonical(ctx,r,true);e!=nil{return z,e}
 count:=0
 for k,o:=range b.state.Records{
  if k==id||o.Closed||o.Started.IsZero()||!o.View.ExpiresAt.After(n){continue}
  count++;if o.View.Controller==r.View.Controller||o.View.StreamRef==r.View.StreamRef{return z,berr(api.CodeConflict)}
 }
 if count>=broadcastMaxActive{return z,berr(api.CodeRateLimited)}
 if r.Started.IsZero(){r.Started=n;r.View.ExpiresAt=n.Add(time.Duration(r.Duration)*time.Second)}
 lease:=n.Add(broadcastLease);if r.View.ExpiresAt.Before(lease){lease=r.View.ExpiresAt};if c.ExpiresAt.Before(lease){lease=c.ExpiresAt}
 if !lease.After(n){return z,berr(api.CodeForbidden)}
 var token [32]byte;if _,e=rand.Read(token[:]);e!=nil{return z,berr(api.CodeUnavailable)}
 r.Credential=sha256.Sum256(token[:]);r.Session=sha256.Sum256([]byte(c.SessionID));r.Lease=lease.UTC();r.View.UpdatedAt=n
 if e=b.put(r);e!=nil{return z,e}
 return api.BroadcastGrant{Session:b.view(r),Credential:base64.RawURLEncoding.EncodeToString(token[:]),ExpiresAt:r.Lease},nil
}
func(b *BrowserBroadcastRuntime) Stop(ctx context.Context,id string)(api.BroadcastView,error){
 b.mu.Lock();defer b.mu.Unlock();r,_,e:=b.owned(ctx,id);if e!=nil{return api.BroadcastView{},e}
 // Revocation is safe even if the canonical provider is currently unavailable.
 r.Closed=true;r.Credential=[32]byte{};r.Session=[32]byte{};r.Lease=time.Time{};r.Clips=nil;r.View.UpdatedAt=b.now().UTC()
 if e=b.put(r);e!=nil{return api.BroadcastView{},e};return b.view(r),nil
}
func(b *BrowserBroadcastRuntime) credential(r broadcastRecord,c security.SessionClaims,raw string)bool{
 if len(raw)!=43||r.Closed||!r.Lease.After(b.now())||!r.View.ExpiresAt.After(b.now()){return false}
 token,e:=base64.RawURLEncoding.DecodeString(raw);if e!=nil||len(token)!=32{return false}
 h,s:=sha256.Sum256(token),sha256.Sum256([]byte(c.SessionID))
 return subtle.ConstantTimeCompare(h[:],r.Credential[:])==1&&subtle.ConstantTimeCompare(s[:],r.Session[:])==1
}
func(b *BrowserBroadcastRuntime) Ingest(ctx context.Context,id string,in api.BroadcastClip)(api.BroadcastView,error){
 var z api.BroadcastView
 if in.Sequence==0||in.Sequence>900||len(in.Data)<32||len(in.Data)>api.BroadcastClipMax{return z,berr(api.CodeInvalidRequest)}
 input:=sha256.Sum256(in.Data)
 b.mu.Lock()
 r,c,e:=b.owned(ctx,id)
 if e==nil&&!b.credential(r,c,in.Credential){e=berr(api.CodeForbidden)}
 if e==nil{e=b.canonical(ctx,r,true)}
 if e!=nil{b.mu.Unlock();return z,e}
 if in.Sequence==r.View.Sequence&&input==r.LastInput{v:=b.view(r);b.mu.Unlock();return v,nil}
 if in.Sequence!=r.View.Sequence+1||b.busy[id]||r.TotalBytes+uint64(len(in.Data))>broadcastMaxBytes{b.mu.Unlock();return z,berr(api.CodeConflict)}
 if r.LastAttempt.Add(broadcastInterval).After(b.now()){b.mu.Unlock();return z,berr(api.CodeRateLimited)}
 select{case b.slots<-struct{}{}:default:b.mu.Unlock();return z,berr(api.CodeRateLimited)}
 r.LastAttempt=b.now().UTC();if e=b.put(r);e!=nil{<-b.slots;b.mu.Unlock();return z,e}
 b.busy[id]=true;b.mu.Unlock()
 out,normalizeErr:=b.codec.NormalizeBroadcastClip(ctx,in.Data)
 b.mu.Lock();defer b.mu.Unlock();defer func(){delete(b.busy,id);<-b.slots}()
 if normalizeErr!=nil||ctx.Err()!=nil||len(out)==0||len(out)>256<<10{return z,berr(api.CodeUnavailable)}
 current,c,e:=b.owned(ctx,id);if e!=nil{return z,e}
 if !b.credential(current,c,in.Credential)||current.View.Sequence+1!=in.Sequence{return z,berr(api.CodeConflict)}
 if e=b.canonical(ctx,current,true);e!=nil{return z,e}
 n:=b.now().UTC();current.Clips=append(current.Clips,broadcastClip{Sequence:in.Sequence,At:n,Digest:sha256.Sum256(out),Data:out})
 if len(current.Clips)>2{current.Clips=append([]broadcastClip(nil),current.Clips[len(current.Clips)-2:]...)}
 current.View.Sequence=in.Sequence;current.View.UpdatedAt=n;current.LastInput=input;current.TotalBytes+=uint64(len(in.Data))
 if e=b.put(current);e!=nil{return z,e};return b.view(current),nil
}
func(b *BrowserBroadcastRuntime) Public(ctx context.Context)(api.Page[api.BroadcastView],error){
 b.mu.Lock();defer b.mu.Unlock();p:=api.Page[api.BroadcastView]{Items:[]api.BroadcastView{}}
 if b.lock==nil{return p,berr(api.CodeUnavailable)}
 if e:=b.sweep();e!=nil{return p,e}
 for _,r:=range b.state.Records{v:=b.view(r);if v.Status!="LIVE"{continue};if e:=b.canonical(ctx,r,true);e!=nil{continue};p.Items=append(p.Items,v)}
 sort.Slice(p.Items,func(i,j int)bool{return p.Items[i].ID<p.Items[j].ID});return p,nil
}
func(b *BrowserBroadcastRuntime) Read(ctx context.Context,id string,seq uint64)([]byte,error){
 b.mu.Lock();defer b.mu.Unlock()
 if b.lock==nil{return nil,berr(api.CodeUnavailable)}
 r,ok:=b.state.Records[id];if !ok||b.view(r).Status!="LIVE"{return nil,berr(api.CodeNotFound)}
 if e:=b.canonical(ctx,r,true);e!=nil{return nil,e}
 for _,c:=range r.Clips{if c.Sequence==seq&&c.At.Add(broadcastFreshness).After(b.now())&&len(c.Data)>0&&len(c.Data)<=256<<10&&sha256.Sum256(c.Data)==c.Digest{return append([]byte(nil),c.Data...),nil}}
 return nil,berr(api.CodeNotFound)
}
// RunReconciliation is invoked by the owner service under its lifetime
// context. It purges transient delivery bytes even without active viewers.
func(b *BrowserBroadcastRuntime) RunReconciliation(ctx context.Context)error{
 t:=time.NewTicker(5*time.Second);defer t.Stop()
 for{select{case <-ctx.Done():return ctx.Err();case <-t.C:
  b.mu.Lock();if b.lock==nil{b.mu.Unlock();return ErrPersistence};e:=b.sweep();b.mu.Unlock();if e!=nil{return e}
 }}
}
var _ api.BrowserBroadcasts=(*BrowserBroadcastRuntime)(nil)
