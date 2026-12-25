package shutterbud

import (
 "context"
 "net/http"
 "strconv"
 "strings"
)
const visualView=`jsonb_build_object('id',v.id,'owner',a.handle,'owned',v.owner=$1,'kind',v.kind,'audience',v.audience,'state',v.state,'caption',v.caption,'sponsorship',v.sponsorship,
 'publishedAt',v.published_at,'expiresAt',v.expires_at,
 'frames',COALESCE((SELECT jsonb_agg(jsonb_build_object('slot',f.slot,'mime',f.mime,'alt',f.alt,'durationMs',f.duration_ms) ORDER BY f.slot) FROM shutterbud.visual_frames f WHERE f.visual_id=v.id),'[]'::jsonb))`
const visualJoin=" FROM shutterbud.visuals v JOIN shutterbud.profiles a ON a.subject=v.owner "
const highlightView=`jsonb_build_object('id',h.id,'owner',a.handle,'owned',h.owner=$1,'title',h.title,'audience',h.audience,
 'items',COALESCE((SELECT jsonb_agg(jsonb_build_object('id',v.id,'position',i.position,'caption',v.caption,'sponsorship',v.sponsorship,'frames',COALESCE((SELECT jsonb_agg(jsonb_build_object('slot',f.slot,'mime',f.mime,'alt',f.alt,'durationMs',f.duration_ms) ORDER BY f.slot) FROM shutterbud.visual_frames f WHERE f.visual_id=v.id),'[]'::jsonb)) ORDER BY i.position)
 FROM shutterbud.highlight_items i JOIN shutterbud.visuals v ON v.id=i.visual_id WHERE i.highlight_id=h.id AND shutterbud.highlight_access(h.id,v.id,$1)),'[]'::jsonb))`
func (h *Handler)serveVisual(w http.ResponseWriter,r *http.Request,ctx context.Context,actor string)bool{
 if !strings.HasPrefix(r.URL.Path,visualPrefix){return false}
 route:=strings.TrimPrefix(r.URL.Path,visualPrefix);p:=strings.Split(route,"/")
 if route=="commands"{
  if r.Method!="POST"{deny(w,405);return true};if r.URL.RawQuery!=""{deny(w,400);return true}
  var c visualCommand;if !strict(w,r,&c){deny(w,400);return true}
  if e:=visualCommandApply(ctx,h.db,actor,c,h.canonical);e!=nil{pubError(w,e);return true};reply(w,200,map[string]bool{"updated":true});return true
 }
 if len(p)>=2&&p[0]=="uploads"&&subjectRE.MatchString(p[1]){
  if r.URL.RawQuery!=""{deny(w,400);return true}
  if len(p)==2&&r.Method=="PUT"{h.putVisualChunk(w,r,ctx,actor,p[1]);return true}
  if len(p)==3&&p[2]=="finish"&&r.Method=="POST"{h.finishVisual(w,r,ctx,actor,p[1]);return true}
  if len(p)==2&&r.Method=="GET"{if e:=active(ctx,h.db,actor);e!=nil{pubError(w,e);return true};u,e:=loadUpload(ctx,h.db,p[1],actor);if e!=nil{pubError(w,e);return true};reply(w,200,u);return true}
  deny(w,405);return true
 }
 // Direct live/draft asset URLs and separately scoped highlight asset URLs.
 if (len(p)==4&&p[0]=="items"&&subjectRE.MatchString(p[1]))||(len(p)==6&&p[0]=="highlights"&&subjectRE.MatchString(p[1])&&p[2]=="items"&&subjectRE.MatchString(p[3])){
  if r.URL.RawQuery!=""{deny(w,400);return true}
  id,hid:=p[1],"";if len(p)==6{hid,id=p[1],p[3]}
  kind:=p[len(p)-2];slot,e:=strconv.Atoi(p[len(p)-1]);if e!=nil||strconv.Itoa(slot)!=p[len(p)-1]||(kind!="media"&&kind!="preview"&&kind!="captions"&&kind!="low"&&kind!="mobile"){deny(w,404);return true}
  h.serveVisualAsset(w,r,ctx,actor,id,hid,slot,kind);return true
 }
 if r.Method!="GET"{deny(w,405);return true}
 if e:=active(ctx,h.db,actor);e!=nil{pubError(w,e);return true}
 var q string;args:=[]any{actor}
 if len(p)==1{
  after,ok:=pageAfter(r);if !ok{deny(w,400);return true};args=append(args,after)
  switch route{
  case "exposures","reels","drafts":
   cond:="v.owner=$1 AND v.state='draft' AND shutterbud.safety_visible('visual',v.id::text,$1)"
   if route!="drafts"{kind:="exposure";if route=="reels"{kind="reel"};cond="v.kind='"+kind+"' AND shutterbud.visual_live(v.id,$1) AND NOT EXISTS(SELECT 1 FROM shutterbud.controls m WHERE m.actor=$1 AND m.target=v.owner AND m.kind='mute')"}
   q="SELECT COALESCE(jsonb_agg(x ORDER BY id),'[]'::jsonb) FROM (SELECT v.id,"+visualView+" AS x"+visualJoin+"WHERE "+cond+" AND v.id>$2::uuid ORDER BY v.id LIMIT 50) page"
  case "highlights":
   q="SELECT COALESCE(jsonb_agg(x ORDER BY id),'[]'::jsonb) FROM (SELECT h.id,"+highlightView+" AS x FROM shutterbud.highlights h JOIN shutterbud.profiles a ON a.subject=h.owner WHERE shutterbud.visual_audience(h.owner,$1,h.audience) AND h.id>$2::uuid ORDER BY h.id LIMIT 50) page"
  default:deny(w,404);return true
  }
 }else if len(p)>=2&&subjectRE.MatchString(p[1])&&r.URL.RawQuery==""{
  args=append(args,p[1])
  switch{
  case len(p)==2&&p[0]=="items":q="SELECT "+visualView+visualJoin+"WHERE v.id=$2 AND (shutterbud.visual_live(v.id,$1) OR (v.owner=$1 AND v.state='draft' AND shutterbud.safety_visible('visual',v.id::text,$1)))"
  case len(p)==2&&p[0]=="highlights":q="SELECT "+highlightView+" FROM shutterbud.highlights h JOIN shutterbud.profiles a ON a.subject=h.owner WHERE h.id=$2 AND shutterbud.visual_audience(h.owner,$1,h.audience)"
  case len(p)==3&&p[0]=="items"&&p[2]=="uploads":
   q=`SELECT COALESCE((SELECT jsonb_agg(jsonb_build_object('id',u.id,'slot',u.slot,'mime',u.mime,'total',u.total,'sha256',u.digest,'alt',u.alt,'captions',u.captions,'received',u.received,'state',u.state) ORDER BY u.slot) FROM shutterbud.visual_uploads u WHERE u.visual_id=v.id),'[]'::jsonb) FROM shutterbud.visuals v WHERE v.id=$2 AND v.owner=$1 AND v.state='draft'`
  case len(p)==3&&p[0]=="items"&&p[2]=="viewers":
   q=`SELECT COALESCE((SELECT jsonb_agg(x ORDER BY handle) FROM (SELECT a.handle,jsonb_build_object('handle',a.handle,'viewedAt',s.viewed_at) AS x FROM shutterbud.visual_views s JOIN shutterbud.profiles a ON a.subject=s.viewer WHERE s.visual_id=v.id AND a.status='active' AND NOT shutterbud.blocked(v.owner,a.subject) ORDER BY a.handle LIMIT 500) views),'[]'::jsonb) FROM shutterbud.visuals v WHERE v.id=$2 AND v.owner=$1 AND v.kind='exposure' AND shutterbud.visual_live(v.id,$1)`
  default:deny(w,404);return true
  }
 }else{deny(w,404);return true}
 data,e:=readJSON(ctx,h.db,q,args...);if e!=nil{dbError(w,e);return true};reply(w,200,data);return true
}
