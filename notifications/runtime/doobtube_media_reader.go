package runtime

import(
 "context"
 "encoding/json"
 "io"
 "net/http"
 "net/url"
 "sort"
 "strings"
 "time"
)

type DoobTubeMediaReader struct{origin,network string;chain uint64;client *http.Client}
type creatorPublication struct{
 ID string `json:"id"`
 OwnerRef string `json:"owner_ref"`
 Status string `json:"status"`
 Visibility string `json:"visibility"`
 Version uint64 `json:"version"`
 MimeType string `json:"mime_type"`
 UpdatedAt time.Time `json:"updated_at"`
}
// Only an operator-approved HTTPS Media origin may be supplied. No URL from a
// notification request, publication payload or redirect is ever followed.
func NewDoobTubeMediaReader(origin string,chain uint64,network string,client *http.Client)(*DoobTubeMediaReader,error){
 u,e:=url.Parse(origin);if e!=nil||u.Scheme!="https"||u.Hostname()==""||u.User!=nil||u.RawQuery!=""||u.ForceQuery||u.Fragment!=""||(u.Path!=""&&u.Path!="/")||chain==0||network==""{return nil,errCreatorSubscriptions}
 c:=http.Client{Transport:&http.Transport{Proxy:nil,TLSHandshakeTimeout:3*time.Second,MaxConnsPerHost:4,ResponseHeaderTimeout:4*time.Second}};if client!=nil{c=*client};c.Timeout=4*time.Second;c.CheckRedirect=func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}
 return &DoobTubeMediaReader{u.Scheme+"://"+u.Host,network,chain,&c},nil
}
func(m *DoobTubeMediaReader) get(ctx context.Context,path string,dest any)error{
 req,e:=http.NewRequestWithContext(ctx,"GET",m.origin+path,nil);if e!=nil{return errCreatorSubscriptions}
 req.Header.Set("Accept","application/json");req.Header.Set("Cache-Control","no-store")
 res,e:=m.client.Do(req);if e!=nil{return errCreatorSubscriptions};defer res.Body.Close()
 if res.StatusCode!=200||res.TLS==nil||!strings.HasPrefix(res.Header.Get("Content-Type"),"application/json"){return errCreatorSubscriptions}
 raw,e:=io.ReadAll(io.LimitReader(res.Body,128<<10+1));if e!=nil||len(raw)>128<<10{return errCreatorSubscriptions}
 var envelope struct{Version string `json:"version"`;Data json.RawMessage `json:"data"`}
 if json.Unmarshal(raw,&envelope)!=nil||envelope.Version!="v1"||json.Unmarshal(envelope.Data,dest)!=nil{return errCreatorSubscriptions};return nil
}
func(m *DoobTubeMediaReader) Notices(ctx context.Context,creator string,since time.Time)(CreatorNoticePage,error){
 p:=CreatorNoticePage{Items:[]CreatorNotice{}}
 if !validCreatorWallet(creator)||since.IsZero(){return p,errCreatorSubscriptions}
 var compat struct{ServiceID string `json:"service_id"`;APIVersion string `json:"api_version"`;Compatibility uint64 `json:"compatibility_major"`;ChainID uint64 `json:"chain_id"`;Network string `json:"network"`}
 if m.get(ctx,"/v1/compatibility",&compat)!=nil||compat.ServiceID!="420/service/media/v1"||compat.APIVersion!="v1"||compat.Compatibility!=1||compat.ChainID!=m.chain||compat.Network!=m.network{return p,errCreatorSubscriptions}
 valid:=func(v creatorPublication)bool{return creatorAssetID.MatchString(v.ID)&&v.OwnerRef==creator&&v.Status=="PUBLISHED"&&v.Visibility=="PUBLIC"&&v.Version>0&&(v.MimeType=="video/mp4"||v.MimeType=="video/webm")&&!v.UpdatedAt.IsZero()}
 cursor:="";seen:=map[string]bool{};var eligible []creatorPublication
 for i:=0;i<32;i++{
  var page struct{Items []creatorPublication `json:"items"`;NextCursor string `json:"next_cursor"`}
  q:=url.Values{"limit":{"24"}};if cursor!=""{q.Set("cursor",cursor)}
  if m.get(ctx,"/v1/channel-publications/"+creator+"?"+q.Encode(),&page)!=nil||page.Items==nil||len(page.Items)>24{return p,errCreatorSubscriptions}
  for _,v:=range page.Items{if !valid(v)||v.ID<=cursor||seen[v.ID]{return p,errCreatorSubscriptions};seen[v.ID]=true;if !v.UpdatedAt.Before(since){eligible=append(eligible,v)}}
  if page.NextCursor==""{break}
  if i==31||len(page.Items)==0||page.NextCursor!=page.Items[len(page.Items)-1].ID{return p,errCreatorSubscriptions}
  cursor=page.NextCursor
 }
 sort.Slice(eligible,func(i,j int)bool{if !eligible[i].UpdatedAt.Equal(eligible[j].UpdatedAt){return eligible[i].UpdatedAt.After(eligible[j].UpdatedAt)};return eligible[i].ID<eligible[j].ID})
 if len(eligible)>24{p.More=true;eligible=eligible[:24]}
 for _,v:=range eligible{
  var current creatorPublication
  if m.get(ctx,"/v1/publications/"+v.ID,&current)!=nil||!valid(current)||current.ID!=v.ID||current.Version!=v.Version||!current.UpdatedAt.Equal(v.UpdatedAt){return CreatorNoticePage{},errCreatorSubscriptions}
  p.Items=append(p.Items,CreatorNotice{AssetID:v.ID,CreatorRef:creator,Version:v.Version,UpdatedAt:v.UpdatedAt})
 }
 return p,nil
}
