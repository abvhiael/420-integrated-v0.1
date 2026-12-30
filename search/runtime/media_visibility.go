package runtime

import(
 "context"
 "encoding/json"
 "io"
 "net/http"
 "net/url"
 "regexp"
 "strings"
 "time"
 "errors"
 searchresult "github.com/420integrated/420-integrated/search/result"
 "github.com/420integrated/420-integrated/search/architecture"
)
var mediaAssetID=regexp.MustCompile("^[A-Za-z0-9._:-]{1,160}$")
var scopedMediaID=regexp.MustCompile("^dt-[0-9a-f]{64}$")
type MediaVisibility struct{origin,network string;chain uint64;client *http.Client}
func NewMediaVisibility(origin,network string,chain uint64,client *http.Client)(*MediaVisibility,error){
 u,e:=url.Parse(origin);if e!=nil||u.Scheme!="https"||u.Hostname()==""||u.User!=nil||u.RawQuery!=""||u.ForceQuery||u.Fragment!=""||(u.Path!=""&&u.Path!="/")||u.RawPath!=""||network==""||chain==0{return nil,errors.New("invalid Media owner configuration")}
 c:=http.Client{Transport:&http.Transport{Proxy:nil,TLSHandshakeTimeout:2*time.Second,ResponseHeaderTimeout:2*time.Second,MaxConnsPerHost:4}};if client!=nil{c=*client};c.Timeout=3*time.Second;c.CheckRedirect=func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}
 return &MediaVisibility{u.Scheme+"://"+u.Host,network,chain,&c},nil
}
func(m *MediaVisibility) get(ctx context.Context,path string,dest any)bool{
 r,e:=http.NewRequestWithContext(ctx,"GET",m.origin+path,nil);if e!=nil{return false};r.Header.Set("Accept","application/json");r.Header.Set("Cache-Control","no-store")
 res,e:=m.client.Do(r);if e!=nil{return false};defer res.Body.Close()
 if res.StatusCode!=200||res.TLS==nil||!strings.HasPrefix(res.Header.Get("Content-Type"),"application/json"){return false}
 b,e:=io.ReadAll(io.LimitReader(res.Body,65537));if e!=nil||len(b)>65536{return false}
 var envelope struct{Version string `json:"version"`;Data json.RawMessage `json:"data"`}
 return json.Unmarshal(b,&envelope)==nil&&envelope.Version=="v1"&&json.Unmarshal(envelope.Data,dest)==nil
}
func mediaCandidate(r searchresult.Result)bool{return r.Presentation.Category=="media_asset"||strings.HasPrefix(strings.ToLower(r.SourceKey),"media:")||strings.HasPrefix(r.Presentation.CanonicalURL,"/media/")}
func(m *MediaVisibility) compatible(ctx context.Context,chain uint64)bool{
 if m==nil||m.chain!=chain{return false}
 var c struct{Service string `json:"service_id"`;Version string `json:"api_version"`;Major uint64 `json:"compatibility_major"`;Chain uint64 `json:"chain_id"`;Network string `json:"network"`}
 return m.get(ctx,"/v1/compatibility",&c)&&c.Service=="420/service/media/v1"&&c.Version=="v1"&&c.Major==1&&c.Chain==chain&&c.Network==m.network
}
func(m *MediaVisibility) current(ctx context.Context,r searchresult.Result)bool{
 if r.Domain!=architecture.DomainAsset||r.Presentation.Category!="media_asset"||r.Provenance.Source!=architecture.SourceIndexer||r.Provenance.ChainID!=m.chain||r.Validate()!=nil{return false}
 id:=strings.TrimPrefix(r.Presentation.CanonicalURL,"/media/");if !mediaAssetID.MatchString(id)||id=="."||id==".."||r.Presentation.CanonicalURL!="/media/"+id||r.SourceKey!="media:"+strings.ToLower(id){return false}
 path,status:="/v1/assets/","READY";if scopedMediaID.MatchString(id){path,status="/v1/publications/","PUBLISHED"}
 var v struct{ID string `json:"id"`;Status string `json:"status"`;Visibility string `json:"visibility"`;Mime string `json:"mime_type"`}
 return m.get(ctx,path+url.PathEscape(id),&v)&&v.ID==id&&v.Status==status&&v.Visibility=="PUBLIC"&&strings.HasPrefix(v.Mime,"video/")
}
// Every search, suggestion and resolve uses the same current owner filter.
// Unconfigured, unavailable or revoked media is omitted, not cached. Other
// result domains retain their established behavior. Bound external lookups.
func filterMediaResults(ctx context.Context,m *MediaVisibility,chain uint64,in []searchresult.Result)[]searchresult.Result{
 out:=make([]searchresult.Result,0,len(in));ctx,cancel:=context.WithTimeout(ctx,6*time.Second);defer cancel()
 checked,ready:=false,false;count:=0
 for _,r:=range in{
  if !mediaCandidate(r){out=append(out,r);continue}
  if !checked{checked=true;ready=m.compatible(ctx,chain)}
  if !ready||count>=64||ctx.Err()!=nil{continue};count++
  if m.current(ctx,r){out=append(out,r)}
 }
 return out
}
