package shutterbud

import (
 "context"
 "database/sql"
 "encoding/json"
 "net/http"
 "net/url"
 "strconv"
 "strings"
)
func readJSON(ctx context.Context,db *sql.DB,q string,args ...any)(json.RawMessage,error){
 var b []byte;e:=db.QueryRowContext(ctx,q,args...).Scan(&b);return json.RawMessage(b),e
}
const postView=`jsonb_build_object('id',p.id,'owner',a.handle,'state',p.state,'audience',p.audience,'caption',p.caption,'sponsorship',p.sponsorship,
 'hashtags',p.hashtags,'mentions',p.mentions,'country',p.location_country,'region',p.location_region,'revision',p.revision,
 'scheduledAt',p.scheduled_at,'publishedAt',p.published_at,
 'owned',p.owner=$1,'collaboration',COALESCE((SELECT c.state FROM shutterbud.collaborators c WHERE c.post_id=p.id AND c.actor=$1),''),
 'images',COALESCE((SELECT jsonb_agg(jsonb_build_object('slot',i.slot,'alt',i.alt) ORDER BY i.slot) FROM shutterbud.post_images i WHERE i.post_id=p.id),'[]'::jsonb),
 'collaborators',COALESCE((SELECT jsonb_agg(jsonb_build_object('handle',v.handle,'state',c.state) ORDER BY v.handle)
 FROM shutterbud.collaborators c JOIN shutterbud.profiles v ON v.subject=c.actor WHERE c.post_id=p.id AND v.status='active' AND
 NOT shutterbud.blocked(p.owner,v.subject) AND NOT shutterbud.blocked(v.subject,$1)
 AND (p.owner=$1 OR (c.state='accepted' AND shutterbud.can_view(v.subject,$1) AND shutterbud.can_interact(v.subject,p.owner) AND shutterbud.can_interact(p.owner,v.subject)))),'[]'::jsonb),
 'likes',(SELECT count(*) FROM shutterbud.post_likes l JOIN shutterbud.profiles v ON v.subject=l.actor AND v.status='active' WHERE l.post_id=p.id AND NOT shutterbud.blocked(l.actor,$1) AND NOT shutterbud.blocked(l.actor,p.owner)),
 'liked',EXISTS(SELECT 1 FROM shutterbud.post_likes l WHERE l.post_id=p.id AND l.actor=$1),
 'saved',EXISTS(SELECT 1 FROM shutterbud.post_saves s WHERE s.post_id=p.id AND s.owner=$1))`
const postJoin=" FROM shutterbud.posts p JOIN shutterbud.profiles a ON a.subject=p.owner "
const commentsView=`COALESCE((SELECT jsonb_agg(jsonb_build_object('id',c.id,'handle',v.handle,'parent',c.parent_id,'body',c.body,'owned',c.actor=$1,'createdAt',c.created_at) ORDER BY c.created_at,c.id)
 FROM shutterbud.post_comments c JOIN shutterbud.profiles v ON v.subject=c.actor AND v.status='active'
 WHERE c.post_id=p.id AND shutterbud.safety_visible('comment',c.id::text,$1) AND NOT shutterbud.safety_hidden('account',c.actor) AND NOT shutterbud.blocked(c.actor,$1) AND NOT shutterbud.blocked(c.actor,p.owner)
 AND (c.parent_id IS NULL OR EXISTS(SELECT 1 FROM shutterbud.post_comments root JOIN shutterbud.profiles rv ON rv.subject=root.actor AND rv.status='active' WHERE root.id=c.parent_id AND shutterbud.safety_visible('comment',root.id::text,$1) AND NOT shutterbud.safety_hidden('account',root.actor) AND NOT shutterbud.blocked(root.actor,$1) AND NOT shutterbud.blocked(root.actor,p.owner)))),'[]'::jsonb)`
// The existing position uniqueness constraint gives a stable keyset while
// visibility is evaluated on every request. Never aggregate a whole gallery
// into every gallery card. One extra authorized row determines continuation.
const galleryPageSize=25
const galleryBase=`jsonb_build_object('id',g.id,'owner',a.handle,'owned',g.owner=$1,'kind',g.kind,'title',g.title,'audience',g.audience)`
func galleryPageView(after string)string{
 return galleryBase+`|| (SELECT jsonb_build_object('posts',COALESCE(jsonb_agg(jsonb_build_object('id',post_id,'position',position) ORDER BY position) FILTER(WHERE n<=25),'[]'::jsonb),'nextPosition',CASE WHEN count(*)>25 THEN COALESCE(max(position) FILTER(WHERE n<=25),0) ELSE 0 END) FROM (SELECT x.post_id,x.position,row_number() OVER(ORDER BY x.position) n FROM shutterbud.gallery_posts x JOIN shutterbud.posts p ON p.id=x.post_id WHERE x.gallery_id=g.id AND x.position>`+after+` AND p.state='published' AND shutterbud.post_visible(p.id,$1) ORDER BY x.position LIMIT 26) visible)`
}
var galleryView=galleryPageView("0")
func galleryAfter(r *http.Request)(int,bool){
 q,e:=url.ParseQuery(r.URL.RawQuery);if e!=nil{return 0,false};if len(q)==0{return 0,true}
 if len(q)!=1||len(q["afterPosition"])!=1{return 0,false}
 raw:=q.Get("afterPosition");n,e:=strconv.Atoi(raw);return n,e==nil&&n>=1&&n<=100&&strconv.Itoa(n)==raw
}
const collectionView=`jsonb_build_object('id',c.id,'title',c.title,'posts',COALESCE((SELECT jsonb_agg(x.post_id ORDER BY x.post_id) FROM shutterbud.collection_posts x WHERE x.collection_id=c.id AND shutterbud.post_visible(x.post_id,$1)),'[]'::jsonb))`
func pageAfter(r *http.Request)(string,bool){
 q,e:=url.ParseQuery(r.URL.RawQuery);if e!=nil{return "",false};if len(q)==0{return "00000000-0000-0000-0000-000000000000",true}
 if len(q)!=1||len(q["after"])!=1||!subjectRE.MatchString(q.Get("after")){return "",false};return q.Get("after"),true
}
func (h *Handler) servePublishing(w http.ResponseWriter,r *http.Request,ctx context.Context,actor string)bool{
 if !strings.HasPrefix(r.URL.Path,pubPrefix){return false}
 route:=strings.TrimPrefix(r.URL.Path,pubPrefix);parts:=strings.Split(route,"/")
 if route=="commands"{
  if r.URL.RawQuery!=""{deny(w,400);return true};if r.Method!="POST"{deny(w,405);return true}
  var c pubCommand;if !strict(w,r,&c){deny(w,400);return true}
  if e:=applyPublication(ctx,h.db,actor,c,h.canonical);e!=nil{pubError(w,e);return true}
  reply(w,200,map[string]any{"updated":true,"commandId":c.ID});return true
 }
 if len(parts)==4&&parts[0]=="posts"&&subjectRE.MatchString(parts[1])&&(parts[2]=="image"||parts[2]=="preview"){
  if r.URL.RawQuery!=""{deny(w,400);return true};slot,e:=strconv.Atoi(parts[3]);if e!=nil||strconv.Itoa(slot)!=parts[3]{deny(w,404);return true}
  if parts[2]=="preview"{if r.Method!="GET"&&r.Method!="HEAD"{deny(w,405);return true};if h.canonicalFrame(w,r,ctx,actor,"post",parts[1],"",slot,"preview"){return true}}
  h.postImage(w,r,ctx,actor,parts[1],slot);return true
 }
 if r.Method!="GET"{deny(w,405);return true}
 if e:=active(ctx,h.db,actor);e!=nil{pubError(w,e);return true}
 var query string;args:=[]any{actor}
 if len(parts)==1{
  after,ok:=pageAfter(r);if !ok{deny(w,400);return true};args=append(args,after)
  switch route{
  case "posts","saves":
   cond:="shutterbud.post_visible(p.id,$1)"
   if route=="posts"{cond+=" AND (p.audience<>'private' OR p.owner=$1 OR EXISTS(SELECT 1 FROM shutterbud.collaborators x WHERE x.post_id=p.id AND x.actor=$1)) AND NOT EXISTS(SELECT 1 FROM shutterbud.controls m WHERE m.actor=$1 AND m.target=p.owner AND m.kind='mute')"}else{cond+=" AND EXISTS(SELECT 1 FROM shutterbud.post_saves s WHERE s.owner=$1 AND s.post_id=p.id)"}
   query="SELECT COALESCE(jsonb_agg(v ORDER BY id),'[]'::jsonb) FROM (SELECT p.id,"+postView+" AS v"+postJoin+" WHERE "+cond+" AND p.id>$2::uuid ORDER BY p.id LIMIT 50) page"
  case "galleries":
   query="SELECT COALESCE(jsonb_agg(v ORDER BY id),'[]'::jsonb) FROM (SELECT g.id,"+galleryView+" AS v FROM shutterbud.galleries g JOIN shutterbud.profiles a ON a.subject=g.owner WHERE shutterbud.gallery_visible(g.id,$1) AND g.id>$2::uuid ORDER BY g.id LIMIT 50) page"
  case "collections":
   query="SELECT COALESCE(jsonb_agg(v ORDER BY id),'[]'::jsonb) FROM (SELECT c.id,"+collectionView+" AS v FROM shutterbud.collections c WHERE c.owner=$1 AND c.id>$2::uuid ORDER BY c.id LIMIT 50) page"
  case "invitations":
   query=`SELECT COALESCE(jsonb_agg(v ORDER BY id),'[]'::jsonb) FROM (SELECT p.id,jsonb_build_object('id',p.id,'owner',a.handle,'state',c.state) AS v
 FROM shutterbud.collaborators c JOIN shutterbud.posts p ON p.id=c.post_id JOIN shutterbud.profiles a ON a.subject=p.owner
 WHERE c.actor=$1 AND shutterbud.post_visible(p.id,$1) AND p.id>$2::uuid ORDER BY p.id LIMIT 50) page`
  default:deny(w,404);return true
  }
 }else if len(parts)==2&&subjectRE.MatchString(parts[1])&&(r.URL.RawQuery==""||parts[0]=="galleries"){
  args=append(args,parts[1])
  switch parts[0]{
  case "posts":query="SELECT "+postView+"||jsonb_build_object('comments',"+commentsView+")"+postJoin+"WHERE p.id=$2 AND shutterbud.post_visible(p.id,$1)"
  case "galleries":after,ok:=galleryAfter(r);if !ok{deny(w,400);return true};args=append(args,after);query="SELECT "+galleryPageView("$3")+" FROM shutterbud.galleries g JOIN shutterbud.profiles a ON a.subject=g.owner WHERE g.id=$2 AND shutterbud.gallery_visible(g.id,$1)"
  case "collections":query="SELECT "+collectionView+" FROM shutterbud.collections c WHERE c.id=$2 AND c.owner=$1"
  default:deny(w,404);return true
  }
 }else{deny(w,404);return true}
 data,e:=readJSON(ctx,h.db,query,args...);if e!=nil{dbError(w,e);return true};reply(w,200,data);return true
}
