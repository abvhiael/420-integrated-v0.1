// Package authgateway binds optional 420ID account sessions and independent
// wallet-control proofs to DoobTube's limited application authority.
package authgateway

import (
 "bytes"
 "context"
 "crypto/hmac"
 "crypto/rand"
 "crypto/sha256"
 "crypto/tls"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net/http"
 "net/http/httputil"
 "net/url"
 "regexp"
 "strings"
 "sync"
 "time"

 account "github.com/420integrated/420-integrated/services/420id"
 appgateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
 mediasecurity "github.com/420integrated/420-integrated/media/security"
)

const Origin="https://doobtube.420integrated.org"
const Host="doobtube.420integrated.org"
const SessionCookie="__Host-doobtube_session"
const FlowCookie="__Host-doobtube_flow"
const MaxBody=128<<10
const maxRecords=4096
var addressPattern=regexp.MustCompile("^0x[0-9a-f]{40}$")
var subjectPattern=regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$")
var tokenPattern=regexp.MustCompile("^[A-Za-z0-9_-]{43}$")
var segment=regexp.MustCompile("^[A-Za-z0-9._:-]{1,160}$")

type accountSource interface {
 Current(context.Context,*http.Request)(string,error)
 ServeHTTP(http.ResponseWriter,*http.Request)
}
type contractVerifier interface {
 VerifyContractSignature(context.Context,int64,string,string,string)(bool,error)
}
type proofVerifier func(context.Context,string,string,string,string)(bool,error)
type flow struct {
 subject,central, wallet,kind,message string
 expires time.Time
 inFlight bool
}
type session struct {
 id,subject,central,wallet,kind,message,signature,mediaToken string
 expires time.Time
}
type Config struct {
 Account *appgateway.Gateway
 ChainID int64
 Network string
 BackendURL string
 AssertionKey []byte
 ContractVerifier contractVerifier
 IdentityReader account.IdentityNamesReader
 TrustedTLSProxy bool
 ModeratorWallets []string
}
type Gateway struct {
 account accountSource
 chain int64
 network string
 key []byte
 proxy *httputil.ReverseProxy
 trustedProxy bool
 verifyProof proofVerifier
 identityReader account.IdentityNamesReader
 moderators *mediasecurity.ModeratorAllowlist
 now func()time.Time
 mu sync.Mutex
 flows map[[32]byte]flow
 sessions map[[32]byte]session
 media map[[32]byte][32]byte
}
func New(c Config)(*Gateway,error){
 if c.Account==nil||c.Account.App.ID!="doobtube"||c.Account.App.Origin!=Origin{return nil,errors.New("wrong app gateway")}
 g,e:=newGateway(c,c.Account)
 if e!=nil{return nil,e}
 g.verifyProof=func(ctx context.Context,kind,wallet,message,sig string)(bool,error){
  if kind=="eoa"{return account.VerifyApplicationWalletProof(message,wallet,sig),nil}
  if kind=="contract"&&c.ContractVerifier!=nil{return c.ContractVerifier.VerifyContractSignature(ctx,c.ChainID,wallet,message,sig)}
  return false,nil
 }
 return g,nil
}
func newGateway(c Config,source accountSource)(*Gateway,error){
 u,e:=url.Parse(c.BackendURL)
 if e!=nil||u.Scheme!="http"||(u.Hostname()!="127.0.0.1"&&u.Hostname()!="::1")||u.Port()==""||u.Path!=""||u.RawQuery!=""||u.Fragment!=""||u.User!=nil||len(c.AssertionKey)!=32||c.ChainID<=0||!regexp.MustCompile("^[a-zA-Z0-9_-]{1,32}$").MatchString(c.Network)||source==nil{return nil,errors.New("unsafe DoobTube gateway configuration")}
 mods,e:=mediasecurity.NewModeratorAllowlist(c.ModeratorWallets);if e!=nil{return nil,errors.New("invalid moderator configuration")}
 proxy:=httputil.NewSingleHostReverseProxy(u)
 original:=proxy.Director
 proxy.Director=func(r *http.Request){original(r);r.Host=u.Host;for _,k:=range []string{"Cookie","Authorization","Origin","Referer","X-Forwarded-Proto","X-Forwarded-Host","X-Forwarded-For","Forwarded"}{r.Header.Del(k)}}
 proxy.Transport=&http.Transport{Proxy:nil,ResponseHeaderTimeout:15*time.Second,MaxIdleConns:16,MaxConnsPerHost:16,DisableCompression:true}
 proxy.ModifyResponse=func(r *http.Response)error{r.Header.Del("Set-Cookie");r.Header.Del("Access-Control-Allow-Origin");r.Header.Set("Cache-Control","no-store");return nil}
 proxy.ErrorHandler=func(w http.ResponseWriter,r *http.Request,e error){reply(w,503,map[string]any{"error":"backend unavailable"})}
 return &Gateway{account:source,chain:c.ChainID,network:c.Network,key:append([]byte(nil),c.AssertionKey...),proxy:proxy,trustedProxy:c.TrustedTLSProxy,identityReader:c.IdentityReader,moderators:mods,now:time.Now,flows:map[[32]byte]flow{},sessions:map[[32]byte]session{},media:map[[32]byte][32]byte{}},nil
}
func digest(s string)[32]byte{return sha256.Sum256([]byte(s))}
func random() (string,error){b:=make([]byte,32);_,e:=rand.Read(b);return base64.RawURLEncoding.EncodeToString(b),e}
func cookie(r *http.Request,name string)string{v:="";n:=0;for _,c:=range r.Cookies(){if c.Name==name{v=c.Value;n++}};if n!=1||!tokenPattern.MatchString(v){return ""};return v}
func setCookie(w http.ResponseWriter,name,value string,age int){http.SetCookie(w,&http.Cookie{Name:name,Value:value,Path:"/",Secure:true,HttpOnly:true,SameSite:http.SameSiteStrictMode,MaxAge:age})}
func reply(w http.ResponseWriter,status int,v any){w.Header().Set("Content-Type","application/json");w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff");w.WriteHeader(status);_ =json.NewEncoder(w).Encode(v)}
func fail(w http.ResponseWriter,status int){reply(w,status,map[string]string{"error":http.StatusText(status)})}
func (g *Gateway) secure(r *http.Request)bool{return r.Host==Host&&(r.TLS!=nil||g.trustedProxy&&len(r.Header.Values("X-Forwarded-Proto"))==1&&r.Header.Get("X-Forwarded-Proto")=="https")&&r.URL.RawPath==""&&!r.URL.ForceQuery}
// Accept omitted Fetch Metadata for compatible clients, but never ambiguous or
// non-same-origin metadata for an authority-bearing request.
func privateRead(r *http.Request)bool{
 site:=r.Header.Values("Sec-Fetch-Site")
 origins:=r.Header.Values("Origin")
 return (len(site)==0||len(site)==1&&site[0]=="same-origin")&&(len(origins)==0||len(origins)==1&&origins[0]==Origin)
}
func sameOrigin(r *http.Request)bool{return len(r.Header.Values("Origin"))==1&&privateRead(r)}
// A central login callback changes the local wallet context only after the
// central gateway confirms a new browser session. Failed callbacks are inert.
type accountCallbackWriter struct{http.ResponseWriter; onSuccess func(); written bool}
func (w *accountCallbackWriter) WriteHeader(code int){
 if w.written{return};w.written=true
 if code==http.StatusSeeOther{
  for _,c:=range (&http.Response{Header:w.Header()}).Cookies(){
   if c.Name==appgateway.CookieSession&&tokenPattern.MatchString(c.Value)&&c.MaxAge>0{w.onSuccess();break}
  }
 }
 w.ResponseWriter.WriteHeader(code)
}
func (w *accountCallbackWriter) Write(b []byte)(int,error){if !w.written{w.WriteHeader(http.StatusOK)};return w.ResponseWriter.Write(b)}
func (g *Gateway) identity(r *http.Request)(string,string,error){
 central:=cookie(r,appgateway.CookieSession)
 if central==""{return "","",nil}
 subject,e:=g.account.Current(r.Context(),r)
 if errors.Is(e,appgateway.ErrNotAuthenticated){return "","",nil}
 if e!=nil||!subjectPattern.MatchString(subject){return "","",errors.New("account verification unavailable")}
 return subject,central,nil
}
func (g *Gateway) purgeLocked(now time.Time){for k,v:=range g.flows{if !now.Before(v.expires){delete(g.flows,k)}};for k,v:=range g.sessions{if !now.Before(v.expires){delete(g.media,digest(v.mediaToken));delete(g.sessions,k)}}}
func (g *Gateway) revoke(raw string){g.mu.Lock();defer g.mu.Unlock();k:=digest(raw);if s,ok:=g.sessions[k];ok{delete(g.media,digest(s.mediaToken));delete(g.sessions,k)}}
func (g *Gateway) clearBrowser(w http.ResponseWriter,r *http.Request){g.revoke(cookie(r,SessionCookie));g.mu.Lock();delete(g.flows,digest(cookie(r,FlowCookie)));g.mu.Unlock();setCookie(w,SessionCookie,"",-1);setCookie(w,FlowCookie,"",-1)}
func (g *Gateway) validWallet(ctx context.Context,s session)bool{
 if s.kind!="contract"{return true}
 ok,e:=g.verifyProof(ctx,s.kind,s.wallet,s.message,s.signature);return e==nil&&ok
}
func (g *Gateway) browserSession(r *http.Request,subject,central string)(session,bool){
 raw:=cookie(r,SessionCookie);k:=digest(raw)
 g.mu.Lock();g.purgeLocked(g.now());s,ok:=g.sessions[k];g.mu.Unlock()
 if !ok||s.subject!=subject||s.central!=central||!g.validWallet(r.Context(),s){g.revoke(raw);return session{},false}
 g.mu.Lock();defer g.mu.Unlock();current,ok:=g.sessions[k];return current,ok&&current.id==s.id&&g.now().Before(current.expires)
}
func decodeBody(r *http.Request,dst any)error{
 if r.Header.Get("Content-Type")!="application/json"||r.Header.Get("Content-Encoding")!=""{return errors.New("invalid body")}
 raw,e:=io.ReadAll(io.LimitReader(r.Body,MaxBody+1));if e!=nil||len(raw)>MaxBody{return errors.New("invalid body")}
 // Reject duplicate keys at the top level before strict typed decoding.
 d:=json.NewDecoder(bytes.NewReader(raw));start,e:=d.Token();if e!=nil||start!=json.Delim('{'){return errors.New("invalid body")}
 keys:=map[string]bool{};for d.More(){key,e:=d.Token();k,ok:=key.(string);if e!=nil||!ok||keys[k]{return errors.New("duplicate field")};keys[k]=true;var v json.RawMessage;if d.Decode(&v)!=nil{return errors.New("invalid body")}}
 if end,e:=d.Token();e!=nil||end!=json.Delim('}'){return errors.New("invalid body")}
 if d.Decode(new(any))!=io.EOF{return errors.New("invalid body")}
 decoder:=json.NewDecoder(bytes.NewReader(raw));decoder.DisallowUnknownFields();return decoder.Decode(dst)
}
func (g *Gateway) begin(w http.ResponseWriter,r *http.Request,subject,central string){
 var q struct{Wallet string;Kind string;ChainID int64}
 if decodeBody(r,&q)!=nil||!addressPattern.MatchString(q.Wallet)||q.Wallet=="0x"+strings.Repeat("0",40)||(q.Kind!="eoa"&&q.Kind!="contract")||q.ChainID!=g.chain{fail(w,400);return}
 raw,e:=random();if e!=nil{fail(w,503);return}
 expiry:=g.now().Add(2*time.Minute)
 msg:=fmt.Sprintf("DoobTube application session\nOrigin: %s\nApplication: doobtube\nAccount: %s\nChain ID: %d\nNetwork: %s\nWallet: %s\nKind: %s\nNonce: %s\nExpires (Unix): %d\nPurpose: prove control for DoobTube application API access only. No transaction, spending, contract execution or financial authority.",Origin,subject,g.chain,g.network,q.Wallet,q.Kind,raw,expiry.Unix())
 g.revoke(cookie(r,SessionCookie));setCookie(w,SessionCookie,"",-1)
 g.mu.Lock();g.purgeLocked(g.now());delete(g.flows,digest(cookie(r,FlowCookie)));if len(g.flows)>=maxRecords{g.mu.Unlock();fail(w,429);return};g.flows[digest(raw)]=flow{subject,central,q.Wallet,q.Kind,msg,expiry,false};g.mu.Unlock()
 setCookie(w,FlowCookie,raw,120);reply(w,200,map[string]any{"message":msg,"expiresAt":expiry.Unix()})
}
func (g *Gateway) complete(w http.ResponseWriter,r *http.Request,subject,central string){
 var q struct{Signature string}
 if decodeBody(r,&q)!=nil||len(q.Signature)<132||len(q.Signature)>4098{fail(w,400);return}
 key:=digest(cookie(r,FlowCookie))
 g.mu.Lock();g.purgeLocked(g.now());f,ok:=g.flows[key];if !ok||f.inFlight||f.subject!=subject||f.central!=central||!g.now().Before(f.expires){g.mu.Unlock();fail(w,401);return};f.inFlight=true;g.flows[key]=f;g.mu.Unlock()
 defer func(){g.mu.Lock();delete(g.flows,key);g.mu.Unlock()}();setCookie(w,FlowCookie,"",-1)
 valid,e:=g.verifyProof(r.Context(),f.kind,f.wallet,f.message,q.Signature);if e!=nil{fail(w,503);return};if !valid{fail(w,403);return}
 // Recheck the account and expiry after the potentially remote signature verification.
 sub,cc,e:=g.identity(r);if e!=nil||sub!=subject||cc!=central||!g.now().Before(f.expires){fail(w,401);return}
 raw,e:=random();if e!=nil{fail(w,503);return};media,e:=random();if e!=nil{fail(w,503);return};id,e:=random();if e!=nil{fail(w,503);return}
 g.revoke(cookie(r,SessionCookie))
 s:=session{id,subject,central,f.wallet,f.kind,f.message,q.Signature,media,g.now().Add(15*time.Minute)}
 g.mu.Lock();g.purgeLocked(g.now());current,ok:=g.flows[key];if !ok||!current.inFlight||current.message!=f.message{g.mu.Unlock();fail(w,401);return};delete(g.flows,key);if len(g.sessions)>=maxRecords{g.mu.Unlock();fail(w,429);return};g.sessions[digest(raw)]=s;g.media[digest(media)]=digest(raw);g.mu.Unlock()
 setCookie(w,SessionCookie,raw,900);g.status(w,subject,s,true)
}
func (g *Gateway) status(w http.ResponseWriter,subject string,s session,ok bool){data:=map[string]any{"account":subject,"wallet":nil,"walletVerified":false,"chainId":g.chain,"network":g.network,"financialAuthority":false};if ok{data["wallet"]=s.wallet;data["walletVerified"]=true;data["expiresAt"]=s.expires.Unix();data["moderator"]=g.moderators.Contains(s.wallet)};reply(w,200,data)}
func (g *Gateway) Verify(ctx context.Context,token string)(mediasecurity.SessionClaims,error){
 if !tokenPattern.MatchString(token){return mediasecurity.SessionClaims{},mediasecurity.ErrSessionRequired}
 g.mu.Lock();g.purgeLocked(g.now());k,ok:=g.media[digest(token)];s,exists:=g.sessions[k];g.mu.Unlock()
 if !ok||!exists||!g.validWallet(ctx,s){return mediasecurity.SessionClaims{},mediasecurity.ErrSessionRequired}
 if s.central!=""{
  request,_:=http.NewRequestWithContext(ctx,"GET",Origin+"/420id-api/auth/session",nil)
  // This synthetic request is internal to the same trusted gateway. Current
  // still checks the stored central session and re-introspects its token.
  request.TLS=&tls.ConnectionState{};request.AddCookie(&http.Cookie{Name:appgateway.CookieSession,Value:s.central})
  subject,e:=g.account.Current(ctx,request);if e!=nil||subject!=s.subject{return mediasecurity.SessionClaims{},mediasecurity.ErrSessionRequired}
 }
 g.mu.Lock();defer g.mu.Unlock();current,ok:=g.sessions[k];if !ok||current.id!=s.id||!g.now().Before(s.expires){return mediasecurity.SessionClaims{},mediasecurity.ErrSessionRequired}
 out:=mediasecurity.SessionClaims{SessionID:s.id,Actor:s.wallet,Wallet:s.wallet,ChainID:uint64(g.chain),Network:g.network,ExpiresAt:s.expires,Capabilities:map[string]bool{"media.upload":true,"media.retire":true,"media.playback":true,"media.livestream":true,"media.notifications":true,"notifications.doobtube":true,"media.sign":true,"media.report":true,"media.appeal":true}};if g.moderators.Contains(s.wallet){out.Capabilities["media.moderate"]=true};return out,nil
}
func validSegment(s string)bool{return segment.MatchString(s)&&s!="."&&s!=".."}
var dt10Publication=regexp.MustCompile("^/native/media/v1/publications/dt-[0-9a-f]{64}(/locator)?$")
var dt10Playback=regexp.MustCompile("^/native/media/v1/playback/dt-[0-9a-f]{64}/[A-Za-z0-9_-]{1,512}\\.[A-Za-z0-9_-]{43}$")
func optionalMediaRoute(method,path string)bool{return (method=="GET"||method=="HEAD")&&(dt10Publication.MatchString(path)||dt10Playback.MatchString(path))}
var dt11Broadcast=regexp.MustCompile("^/native/media/v1/broadcasts(/[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12})?$")
var dt11BroadcastMutation=regexp.MustCompile("^/native/media/v1/broadcasts/[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}/(grant|clip|stop)$")
var dt12Subscription=regexp.MustCompile("^/native/media/v1/creator-subscriptions/dt-sub-[0-9a-f]{64}$")
var dt12Notices=regexp.MustCompile("^/native/media/v1/creator-subscriptions/dt-sub-[0-9a-f]{64}/notices$")
var dt13Review=regexp.MustCompile("^/native/media/v1/moderation/cases/dt-[0-9a-f]{64}/review$")
func moderatorRoute(method,path string)bool{return method=="GET"&&path=="/native/media/v1/moderation/queue"||(method=="GET"||method=="POST")&&dt13Review.MatchString(path)}
var dt13CaseRoute=regexp.MustCompile("^/native/media/v1/moderation/cases/dt-[0-9a-f]{64}$")
var dt14DeletionRoute=regexp.MustCompile("^/native/media/v1/publications/dt-[0-9a-f]{64}/(deletion|export|hold)$")
func mediaRoute(method,path string)bool{
 if dt14DeletionRoute.MatchString(path)&&(method=="GET"||method=="POST"&&!strings.HasSuffix(path,"/export")){return true}
 if moderatorRoute(method,path){return true}
 if (method=="GET"||method=="POST")&&dt13CaseRoute.MatchString(path){return true}
 if (method=="GET"||method=="POST")&&path=="/native/media/v1/creator-subscriptions"||method=="DELETE"&&dt12Subscription.MatchString(path)||method=="GET"&&dt12Notices.MatchString(path){return true}
 if method=="GET"&&path=="/native/media/v1/library"{return true}
 if method=="GET"&&dt11Broadcast.MatchString(path)||method=="POST"&&(path=="/native/media/v1/broadcasts"||dt11BroadcastMutation.MatchString(path)){return true}
 if optionalMediaRoute(method,path)||method=="POST"&&dt10Publication.MatchString(path)&&!strings.HasSuffix(path,"/locator"){return true}
 switch{case method=="POST"&&(path=="/native/media/v1/uploads/admit"||path=="/native/media/v1/livestreams"||path=="/native/media/v1/notifications/subscriptions"||path=="/native/media/v1/signing/intents"||path=="/native/media/v1/moderation/reports"):return true}
 parts:=strings.Split(strings.TrimPrefix(path,"/native/media/v1/"),"/")
 if !strings.HasPrefix(path,"/native/media/v1/"){return false}
 if len(parts)==2&&parts[0]=="uploads"&&regexp.MustCompile("^[0-9a-f]{64}$").MatchString(parts[1])&&method=="GET"{return true}
 if len(parts)==3&&parts[0]=="uploads"&&regexp.MustCompile("^[0-9a-f]{64}$").MatchString(parts[1])&&method=="POST"&&(parts[2]=="chunk"||parts[2]=="finish"||parts[2]=="abandon"){return true}
 if len(parts)==3&&parts[0]=="livestreams"&&validSegment(parts[1])&&method=="POST"&&(parts[2]=="start"||parts[2]=="stop"){return true}
 if len(parts)==2&&parts[0]=="livestreams"&&validSegment(parts[1])&&method=="GET"{return true}
 if len(parts)==3&&parts[0]=="notifications"&&parts[1]=="subscriptions"&&validSegment(parts[2])&&method=="DELETE"{return true}
 return len(parts)==4&&parts[0]=="moderation"&&parts[1]=="decisions"&&validSegment(parts[2])&&parts[3]=="appeals"&&method=="POST"
}
type assertion struct{
 Method string `json:"method"`
 Target string `json:"target"`
 BodyHash string `json:"body_hash"`
 Key string `json:"key"`
 Subject string `json:"subject"`
 Wallet string `json:"wallet"`
 Token string `json:"token"`
 Chain int64 `json:"chain"`
 Network string `json:"network"`
 Expires int64 `json:"expires"`
 Nonce string `json:"nonce"`
}
func (g *Gateway) forward(w http.ResponseWriter,r *http.Request,subject string,s session,verified bool){
 r.Header.Del("X-DoobTube-Assertion")
 prefs:=r.URL.Path=="/v1/preferences"&&(r.Method=="GET"||r.Method=="PUT")
 media:=mediaRoute(r.Method,r.URL.Path)
 if prefs||media{
  read:=r.Method=="GET"||r.Method=="HEAD"
  if !privateRead(r)||(!read&&!sameOrigin(r)){fail(w,403);return}
  if optionalMediaRoute(r.Method,r.URL.Path)&&!verified{g.proxy.ServeHTTP(w,r);return}
  if media&&!verified||prefs&&subject==""&&!verified{fail(w,401);return}
  if (moderatorRoute(r.Method,r.URL.Path)||dt14DeletionRoute.MatchString(r.URL.Path)&&strings.HasSuffix(r.URL.Path,"/hold"))&&!g.moderators.Contains(s.wallet){fail(w,403);return}
  body,e:=io.ReadAll(io.LimitReader(r.Body,MaxBody+1));if e!=nil||len(body)>MaxBody{fail(w,400);return}
  if r.Method!="GET"&&r.Method!="HEAD"&&r.Method!="DELETE"&&(r.Header.Get("Content-Type")!="application/json"||r.Header.Get("Content-Encoding")!=""){fail(w,400);return}
  r.Body=io.NopCloser(bytes.NewReader(body));r.ContentLength=int64(len(body))
  nonce,e:=random();if e!=nil{fail(w,503);return};sum:=sha256.Sum256(body)
  a:=assertion{Method:r.Method,Target:r.URL.RequestURI(),BodyHash:hex.EncodeToString(sum[:]),Key:r.Header.Get("Idempotency-Key"),Subject:subject,Chain:g.chain,Network:g.network,Expires:g.now().Add(10*time.Second).Unix(),Nonce:nonce}
  if verified{a.Wallet=s.wallet;if media{a.Token=s.mediaToken}}
  payload,_:=json.Marshal(a);mac:=hmac.New(sha256.New,g.key);mac.Write([]byte("420/DOOBTUBE/EDGE/V1\x00"));mac.Write(payload)
  r.Header.Set("X-DoobTube-Assertion",base64.RawURLEncoding.EncodeToString(payload)+"."+hex.EncodeToString(mac.Sum(nil)))
 }else if r.Method!="GET"&&r.Method!="HEAD"{fail(w,404);return}
 g.proxy.ServeHTTP(w,r)
}
func (g *Gateway) ServeHTTP(w http.ResponseWriter,r *http.Request){
 if !g.secure(r){fail(w,403);return}
 // Never expose internal introspection or assertion material on the public edge.
 r.Header.Del("X-DoobTube-Assertion")
 if strings.HasPrefix(r.URL.Path,appgateway.APIPath){
  if r.URL.Path==appgateway.APIPath+"auth/logout"{if r.Method!="POST"||!sameOrigin(r){fail(w,403);return};g.clearBrowser(w,r)}
  if r.Method=="GET"&&r.URL.Path==appgateway.APIPath+"auth/callback"{
   g.account.ServeHTTP(&accountCallbackWriter{ResponseWriter:w,onSuccess:func(){g.clearBrowser(w,r)}},r);return
  }
  g.account.ServeHTTP(w,r);return
 }
 auth:=strings.HasPrefix(r.URL.Path,"/doobtube-auth/")
 protected:=auth||r.URL.Path=="/v1/preferences"||mediaRoute(r.Method,r.URL.Path)
 if !protected{g.forward(w,r,"",session{},false);return}
 if !privateRead(r)||r.Method!="GET"&&r.Method!="HEAD"&&!sameOrigin(r){fail(w,403);return}
 subject,central,e:=g.identity(r);if e!=nil{fail(w,503);return}
 if auth{
  if r.Method=="GET"&&r.URL.Path=="/doobtube-auth/profile"{g.profile(w,r,subject,central);return}
  if r.URL.RawQuery!=""{fail(w,400);return}
  switch{case r.Method=="POST"&&r.URL.Path=="/doobtube-auth/challenge":g.begin(w,r,subject,central)
  case r.Method=="POST"&&r.URL.Path=="/doobtube-auth/verify":g.complete(w,r,subject,central)
  case r.Method=="POST"&&r.URL.Path=="/doobtube-auth/logout":g.clearBrowser(w,r);reply(w,200,map[string]bool{"signedOut":true})
  case r.Method=="GET"&&r.URL.Path=="/doobtube-auth/session":s,ok:=g.browserSession(r,subject,central);g.status(w,subject,s,ok)
  default:fail(w,404)};return
 }
 s,ok:=g.browserSession(r,subject,central);g.forward(w,r,subject,s,ok)
}

// Optional presentation only. The selected profile is verified by the
// existing code-hash-pinned canonical Identity reader, never by 420ID login.
func (g *Gateway) profile(w http.ResponseWriter,r *http.Request,subject,central string){
 if g.identityReader==nil{fail(w,503);return}
 s,ok:=g.browserSession(r,subject,central);if !ok{fail(w,401);return}
 values,e:=url.ParseQuery(r.URL.RawQuery);if e!=nil||len(values)!=1||len(values["profile_id"])!=1{fail(w,400);return}
 id:=values.Get("profile_id");hash:=regexp.MustCompile("^0x[0-9a-f]{64}$")
 if !hash.MatchString(id)||id=="0x"+strings.Repeat("0",64){fail(w,400);return}
 result,e:=g.identityReader.Verify(r.Context(),g.chain,s.wallet,id,"")
 if e!=nil||result.IdentityProfileID!=id||result.WalletAddress!=s.wallet||result.ChainID!=g.chain||!result.IdentityActive||!hash.MatchString(result.FinalizedBlockHash)||result.FinalizedBlockHash=="0x"+strings.Repeat("0",64)||result.VerifiedAt.IsZero(){fail(w,503);return}
 sub,cc,e:=g.identity(r);if e!=nil||sub!=subject||cc!=central{fail(w,401);return}
 current,ok:=g.browserSession(r,sub,cc);if !ok||current.id!=s.id{fail(w,401);return}
 reply(w,200,map[string]any{"profileId":id,"wallet":s.wallet,"chainId":g.chain,"finalizedBlockHash":result.FinalizedBlockHash,"displayOnly":true})
}
