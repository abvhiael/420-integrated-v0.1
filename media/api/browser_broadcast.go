package api

import (
 "bytes"
 "context"
 "net/http"
 "regexp"
 "strconv"
 "strings"
 "time"
)

const BroadcastClipMax=48<<10
type BroadcastView struct {
 ID string `json:"id"`
 Controller string `json:"controller"`
 StreamRef string `json:"stream_ref"`
 Status string `json:"status"`
 Protocol string `json:"protocol"`
 Title string `json:"title"`
 Sequence uint64 `json:"sequence"`
 ExpiresAt time.Time `json:"expires_at"`
 UpdatedAt time.Time `json:"updated_at"`
}
type BroadcastCreate struct {
 ID string `json:"id"`
 StreamRef string `json:"stream_ref"`
 Title string `json:"title"`
 Duration uint32 `json:"duration_seconds"`
}
type BroadcastGrant struct {
 Session BroadcastView `json:"session"`
 Credential string `json:"credential"`
 ExpiresAt time.Time `json:"expires_at"`
}
type BroadcastClip struct {
 Sequence uint64 `json:"sequence"`
 Credential string `json:"credential"`
 Data []byte `json:"data"`
}
type BrowserBroadcasts interface {
 Create(context.Context,BroadcastCreate)(BroadcastView,error)
 Get(context.Context,string)(BroadcastView,error)
 Mine(context.Context)(Page[BroadcastView],error)
 Grant(context.Context,string)(BroadcastGrant,error)
 Stop(context.Context,string)(BroadcastView,error)
 Ingest(context.Context,string,BroadcastClip)(BroadcastView,error)
 Public(context.Context)(Page[BroadcastView],error)
 Read(context.Context,string,uint64)([]byte,error)
}
var broadcastID=regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$")
func(s *Server) ConfigureBrowserBroadcasts(b BrowserBroadcasts)error{
 if s==nil||s.Security==nil||s.Security.Sessions==nil||b==nil{return codedSecurityError{code:CodeUnavailable,err:errProjectionUnavailable}}
 s.browserBroadcasts=b;return nil
}
func(s *Server) handleBroadcast(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Cache-Control","private, no-store, max-age=0")
 w.Header().Set("Referrer-Policy","no-referrer")
 if s.Security==nil||s.browserBroadcasts==nil{s.fail(w,503,CodeUnavailable,"broadcast unavailable");return}
 if r.URL.RawQuery!=""{s.fail(w,400,CodeInvalidRequest,"unexpected query");return}
 b:=s.browserBroadcasts;ctx:=r.Context();p:=r.URL.Path
 if p=="/v1/broadcast-viewers"&&r.Method=="GET"{v,e:=b.Public(ctx);if e!=nil{s.backendError(w,e);return};s.write(w,200,v);return}
 id:=r.PathValue("id")
 if strings.HasPrefix(p,"/v1/broadcast-viewers/"){
  seq,e:=strconv.ParseUint(r.PathValue("seq"),10,64);if e!=nil||seq==0||!broadcastID.MatchString(id){s.fail(w,400,CodeInvalidRequest,"invalid clip");return}
  if len(r.Header.Values("Range"))>1||strings.Contains(r.Header.Get("Range"),","){w.WriteHeader(416);return}
  raw,e:=b.Read(ctx,id,seq);if e!=nil{s.backendError(w,e);return}
  if len(raw)==0||len(raw)>256<<10{s.fail(w,503,CodeUnavailable,"clip unavailable");return}
  w.Header().Set("Content-Type","video/mp4");http.ServeContent(w,r,"",time.Time{},bytes.NewReader(raw));return
 }
 if _,ok:=AuthenticatedActor(ctx);!ok{s.fail(w,401,CodeUnauthorized,"verified wallet required");return}
 var v any;var err error
 switch{
 case p=="/v1/broadcasts"&&r.Method=="POST":
  var in BroadcastCreate;raw,e:=readBody(r);if e!=nil||decodeStrict(raw,&in)!=nil{s.fail(w,400,CodeInvalidRequest,"invalid broadcast");return}
  v,err=b.Create(ctx,in)
 case p=="/v1/broadcasts"&&r.Method=="GET":v,err=b.Mine(ctx)
 case !broadcastID.MatchString(id):s.fail(w,400,CodeInvalidRequest,"invalid session ID");return
 case r.Method=="GET":v,err=b.Get(ctx,id)
 case strings.HasSuffix(p,"/clip"):
  var in BroadcastClip;raw,e:=readBody(r);if e!=nil||decodeStrict(raw,&in)!=nil||len(in.Data)==0||len(in.Data)>BroadcastClipMax{s.fail(w,400,CodeInvalidRequest,"invalid clip");return};v,err=b.Ingest(ctx,id,in)
 default:
  raw,e:=readBody(r);var empty struct{};if e!=nil||decodeStrict(raw,&empty)!=nil{s.fail(w,400,CodeInvalidRequest,"empty object required");return}
  if strings.HasSuffix(p,"/stop"){v,err=b.Stop(ctx,id)}else{v,err=b.Grant(ctx,id)}
 }
 if err!=nil{s.backendError(w,err);return};s.write(w,200,v)
}
