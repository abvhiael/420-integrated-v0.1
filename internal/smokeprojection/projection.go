// Package smokeprojection defines the scoped SS-15 public discovery and
// coarse aggregate read contracts. Neither projection is an authority for rewards.
package smokeprojection

import(
 "context"
 "crypto/sha256"
 "crypto/subtle"
 "crypto/tls"
 "crypto/x509"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "net/url"
 "regexp"
 "strings"
 "sync"
 "time"
 "unicode/utf8"
)
const Origin="https://smokesignals.420integrated.org"
const SourcePath="/api/v1/internal/ecosystem/"
const ScopeSearch="search"
const ScopeAnalytics="analytics"
var ErrUnavailable=errors.New("qualified SmokeSignals projection unavailable")
var UUID=regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$")
var token=regexp.MustCompile("^[A-Za-z0-9_-]{43,128}$")
func ValidCredential(v string)bool{return token.MatchString(v)}
func Authorized(r *http.Request,secret string)bool{
 if !ValidCredential(secret)||len(r.Header.Values("Authorization"))!=1{return false}
 v:=r.Header.Get("Authorization");if !strings.HasPrefix(v,"Bearer ")||!ValidCredential(v[7:]){return false}
 a,b:=sha256.Sum256([]byte(v[7:])),sha256.Sum256([]byte(secret));return subtle.ConstantTimeCompare(a[:],b[:])==1
}
func ValidQuery(q string)bool{return utf8.ValidString(q)&&len(q)>=2&&len(q)<=100&&strings.TrimSpace(q)==q&&!strings.ContainsAny(q,"\r\n\t\x00")}
type Hit struct{ID string `json:"id"`; Excerpt string `json:"excerpt"`; Path string `json:"path"`}
type Search struct{Source string `json:"source"`; CanonicalAuthority bool `json:"canonicalAuthority"`; Items []Hit `json:"items"`}
type Aggregate struct{Source string `json:"source"`; CanonicalAuthority bool `json:"canonicalAuthority"`; Day string `json:"day"`; Publications *int `json:"publications,omitempty"`; Authors *int `json:"authors,omitempty"`}
type Client struct{origin,scope,credential string;http *http.Client}
func New(origin,scope,credential string,roots *x509.CertPool)(*Client,error){
 u,e:=url.Parse(origin);if e!=nil||u.Scheme!="https"||u.Hostname()==""||u.User!=nil||u.Path!=""||u.RawPath!=""||u.RawQuery!=""||u.ForceQuery||u.Fragment!=""||u.String()!=origin||!ValidCredential(credential)||(scope!=ScopeSearch&&scope!=ScopeAnalytics){return nil,ErrUnavailable}
 tr:=http.DefaultTransport.(*http.Transport).Clone();tr.Proxy=nil;tr.TLSClientConfig=&tls.Config{RootCAs:roots,MinVersion:tls.VersionTLS12}
 return &Client{origin,scope,credential,&http.Client{Transport:tr,Timeout:4*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}},nil
}
func(c *Client) get(ctx context.Context,query string,out any)error{
 r,e:=http.NewRequestWithContext(ctx,"GET",c.origin+SourcePath+c.scope+query,nil);if e!=nil{return ErrUnavailable}
 r.Header.Set("Authorization","Bearer "+c.credential);r.Header.Set("Accept","application/json")
 resp,e:=c.http.Do(r);if e!=nil{return ErrUnavailable};defer resp.Body.Close()
 if resp.StatusCode!=200||resp.TLS==nil||!strings.HasPrefix(resp.Header.Get("Content-Type"),"application/json"){return ErrUnavailable}
 raw,e:=io.ReadAll(io.LimitReader(resp.Body,32769));if e!=nil||len(raw)>32768{return ErrUnavailable}
 d:=json.NewDecoder(strings.NewReader(string(raw)));d.DisallowUnknownFields();if d.Decode(out)!=nil||d.Decode(new(any))!=io.EOF{return ErrUnavailable};return nil
}
func(c *Client) Search(ctx context.Context,q string)(Search,error){
 var v Search;if c==nil||c.scope!=ScopeSearch||!ValidQuery(q){return v,ErrUnavailable}
 if e:=c.get(ctx,"?q="+url.QueryEscape(q),&v);e!=nil{return v,e}
 if v.Source!="SmokeSignals"||v.CanonicalAuthority||v.Items==nil||len(v.Items)>20{return Search{},ErrUnavailable}
 seen:=map[string]bool{};for _,h:=range v.Items{if !UUID.MatchString(h.ID)||seen[h.ID]||h.Path!="/signals.html#/signal/"+h.ID||!utf8.ValidString(h.Excerpt)||utf8.RuneCountInString(h.Excerpt)>240||strings.TrimSpace(h.Excerpt)==""{return Search{},ErrUnavailable};seen[h.ID]=true}
 return v,nil
}
func(c *Client) Aggregate(ctx context.Context)(Aggregate,error){
 var v Aggregate;if c==nil||c.scope!=ScopeAnalytics{return v,ErrUnavailable};if e:=c.get(ctx,"",&v);e!=nil{return v,e}
 day,e:=time.Parse("2006-01-02",v.Day);today:=time.Now().UTC().Truncate(24*time.Hour)
 if e!=nil||day.Before(today.Add(-48*time.Hour))||!day.Before(today)||v.Source!="SmokeSignals"||v.CanonicalAuthority||(v.Authors==nil)!=(v.Publications==nil){return Aggregate{},ErrUnavailable}
 if v.Authors!=nil&&(*v.Authors<5||*v.Authors%5!=0||*v.Publications<*v.Authors||*v.Publications%5!=0){return Aggregate{},ErrUnavailable};return v,nil
}
// Public service wrappers expose only the bounded projection. Source credentials
// are never passed to the browser, other services or arbitrary URL destinations.
func(c *Client) Handler()http.Handler{
 var mu sync.Mutex;var started time.Time;used:=0;slots:=make(chan struct{},4)
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff")
  if r.Method!="GET"||r.URL.RawPath!=""||r.URL.ForceQuery{http.Error(w,"Invalid request",400);return}
  if c==nil{http.Error(w,"Source unavailable",503);return}
  mu.Lock();now:=time.Now();if started.IsZero()||now.Sub(started)>=time.Minute{started=now;used=0};used++;allowed:=used<=120;mu.Unlock();if !allowed{w.Header().Set("Retry-After","60");http.Error(w,"Rate limit",429);return}
  select{case slots<-struct{}{}:defer func(){<-slots}();default:http.Error(w,"Source busy",503);return}
  var out any;var e error
  switch c.scope{
  case ScopeSearch:
   q,x:=url.ParseQuery(r.URL.RawQuery);if x!=nil||len(q)!=1||len(q["q"])!=1||!ValidQuery(q.Get("q")){http.Error(w,"Invalid query",400);return};out,e=c.Search(r.Context(),q.Get("q"))
  case ScopeAnalytics:
   if r.URL.RawQuery!=""{http.Error(w,"Invalid query",400);return};out,e=c.Aggregate(r.Context())
  default:e=ErrUnavailable
  }
  if e!=nil{http.Error(w,"Source unavailable",503);return};w.Header().Set("Content-Type","application/json");_ =json.NewEncoder(w).Encode(out)
 })
}
