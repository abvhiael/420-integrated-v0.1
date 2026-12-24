package shutterbud

import (
 "context"
 "database/sql"
 "encoding/json"
 "io"
 "net/http"
 "net/url"
 "strings"
 "time"
 searchapi "github.com/420integrated/420-integrated/search/httpapi"
 "github.com/420integrated/420-integrated/search/privacy"
 "github.com/420integrated/420-integrated/search/architecture"
 searchresult "github.com/420integrated/420-integrated/search/result"
)
const communityPath="/api/v1/communities"
type communityCommand struct{
 Action, Community, Collection, Post, Handle, Title, Description, Access, Kind, StartsAt, EndsAt, Hash string
 Consent bool
}
func communityKind(s string)bool{switch s{case "grow-roll","strain-gallery","artist-showcase","challenge","film-roll","event","joint-project","featured-creators":return true};return false}
func communityReady(ctx context.Context,db *sql.DB)error{
 for _,t:=range []string{"communities","community_members","community_collections","community_entries","community_rsvps","community_activity","community_audit"}{
  var ok bool;e:=db.QueryRowContext(ctx,"SELECT has_table_privilege(current_user,$1,'SELECT') AND has_table_privilege(current_user,$1,'INSERT') AND NOT has_table_privilege(current_user,$1,'TRUNCATE')","shutterbud."+t).Scan(&ok);if e!=nil{return e};if !ok{return ErrInvalid}
 }
 for table,cols:=range map[string][]string{"communities":{"id","owner","access"},"community_members":{"community","subject"},"community_collections":{"id","community","author","kind","starts_at","ends_at"},"community_entries":{"community","collection","post","author","restricted"},"community_activity":{"community","hash","author"},"community_audit":{"id","actor","action","object","community"}}{
  for _,col:=range cols{var allowed bool;if e:=db.QueryRowContext(ctx,"SELECT has_column_privilege(current_user,$1,$2,'UPDATE')","shutterbud."+table,col).Scan(&allowed);e!=nil{return e};if allowed{return ErrInvalid}}
 };return nil
}
func communityRole(ctx context.Context,tx *sql.Tx,id,actor string)(string,error){var role string;e:=tx.QueryRowContext(ctx,"SELECT shutterbud.community_role($1,$2)",id,actor).Scan(&role);return role,e}
func communityMod(role string)bool{return role=="owner"||role=="moderator"}
func communityPublicActivity(v *searchresult.Result,hash string)bool{
 return v!=nil&&v.Validate()==nil&&!v.Sponsorship.Sponsored&&v.Domain==architecture.DomainTransaction&&v.Provenance.TransactionHash==hash&&v.Provenance.Finality==searchresult.FinalityFinalized&&privacy.AdmitGenesis(privacy.Candidate{Source:v.Provenance.Source,Domain:v.Domain,Classification:privacy.ClassPublicOnChain,Public:true})==nil
}
func(h *Handler) resolveCommunityActivity(ctx context.Context,hash string)error{
 if !rewardHash.MatchString(hash){return ErrInvalid};if h.communication==nil{return errDenied}
 // Only a deliberately selected public finalized transaction hash leaves the app.
 // The query carries no actor, community, cookies, private metadata or reward state.
 q:=url.Values{"q":{hash}};req,e:=http.NewRequestWithContext(ctx,"GET",h.communication.SearchOrigin+"/v1/resolve?"+q.Encode(),nil);if e!=nil{return e}
 res,e:=h.communication.HTTP.Do(req);if e!=nil{return e};defer res.Body.Close()
 var out searchapi.ResolveResponse;d:=json.NewDecoder(io.LimitReader(res.Body,262145))
 if res.StatusCode!=200||res.TLS==nil||d.Decode(&out)!=nil||d.Decode(new(any))!=io.EOF||!communityPublicActivity(out.Result,hash){return errDenied};return nil
}
func(h *Handler) communityWrite(ctx context.Context,actor string,c communityCommand)error{
 if !subjectRE.MatchString(c.Community)||!textOK(c.Title,80,false)||!textOK(c.Description,1000,true){return ErrInvalid}
 for _,id:=range []string{c.Collection,c.Post}{if id!=""&&!subjectRE.MatchString(id){return ErrInvalid}}
 if c.Handle!=""&&!handleRE.MatchString(c.Handle){return ErrInvalid}
 if c.Action=="share-activity"{if !c.Consent{return ErrInvalid};var role string;if e:=h.db.QueryRowContext(ctx,"SELECT shutterbud.community_role($1,$2)",c.Community,actor).Scan(&role);e!=nil{return e};if role==""{return errDenied};if e:=h.resolveCommunityActivity(ctx,c.Hash);e!=nil{return e}}
 tx,e:=socialTx(ctx,h.db);if e!=nil{return e};defer tx.Rollback()
 if e=active(ctx,tx,actor);e!=nil{return e}
 if e=boundedCount(ctx,tx,"SELECT count(*) FROM shutterbud.community_audit WHERE actor=$1 AND created_at>clock_timestamp()-interval '1 minute'",actor,120);e!=nil{return e}
 role,e:=communityRole(ctx,tx,c.Community,actor);if e!=nil{return e}
 mod:=communityMod(role)
 var access,owner,state string
 if c.Action!="create"{if e=tx.QueryRowContext(ctx,"SELECT access,owner,state FROM shutterbud.communities WHERE id=$1",c.Community).Scan(&access,&owner,&state);e!=nil{return e}}
 object:=c.Collection;if object==""{object=c.Post};if object==""{object=c.Handle};if object==""{object=c.Hash}
 switch c.Action{
 case "create":
  if strings.TrimSpace(c.Title)==""||(c.Access!="public"&&c.Access!="restricted"){return ErrInvalid}
  if e=boundedCount(ctx,tx,"SELECT count(*) FROM shutterbud.communities WHERE owner=$1",actor,50);e!=nil{return e}
  if e=execPub(ctx,tx,"INSERT INTO shutterbud.communities(id,owner,title,description,access) VALUES($1,$2,$3,$4,$5)",c.Community,actor,c.Title,c.Description,c.Access);e!=nil{return e}
  e=execPub(ctx,tx,"INSERT INTO shutterbud.community_members(community,subject,role,state) VALUES($1,$2,'owner','active')",c.Community,actor)
 case "join":
  if state!="active"{return errMissing};var ok bool
  if e=tx.QueryRowContext(ctx,"SELECT shutterbud.can_interact($1,$2) AND NOT EXISTS(SELECT 1 FROM shutterbud.community_members WHERE community=$3 AND subject=$1 AND state='banned')",actor,owner,c.Community).Scan(&ok);e!=nil{return e};if !ok{return errDenied}
  if role!=""{return tx.Commit()}
  if e=boundedCount(ctx,tx,"SELECT count(*) FROM shutterbud.community_members WHERE subject=$1 AND state IN ('active','pending')",actor,200);e!=nil{return e}
  var n int;if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM shutterbud.community_members WHERE community=$1",c.Community).Scan(&n);e!=nil{return e};if n>=2000{return errDenied}
  next:="pending";if access=="public"{next="active"}
  e=execPub(ctx,tx,"INSERT INTO shutterbud.community_members(community,subject,role,state) VALUES($1,$2,'member',$3) ON CONFLICT(community,subject) DO UPDATE SET role='member',state=EXCLUDED.state WHERE shutterbud.community_members.state='left'",c.Community,actor,next)
 case "leave":
  if role=="owner"{return errDenied}
  e=changedPub(ctx,tx,"UPDATE shutterbud.community_members SET state='left',role='member' WHERE community=$1 AND subject=$2 AND state IN ('pending','active')",c.Community,actor)
 case "approve","ban","unban","promote","demote":
  if !mod||c.Handle==""{return errDenied}
  var target,tr,ts string
  if e=tx.QueryRowContext(ctx,"SELECT m.subject,m.role,m.state FROM shutterbud.community_members m JOIN shutterbud.profiles p ON p.subject=m.subject WHERE m.community=$1 AND p.handle=$2 AND p.status='active'",c.Community,c.Handle).Scan(&target,&tr,&ts);e!=nil{return e}
  if target==actor||tr=="owner"||(tr=="moderator"&&role!="owner"){return errDenied}
  nr,ns:=tr,ts
  switch c.Action{
  case "approve":if ts!="pending"{return errConflict};ns="active"
  case "ban":if ts!="active"&&ts!="pending"{return errConflict};nr,ns="member","banned"
  case "unban":if ts!="banned"{return errConflict};nr,ns="member","left"
  case "promote":if role!="owner"||tr!="member"||ts!="active"{return errDenied};nr="moderator"
  case "demote":if role!="owner"||tr!="moderator"||ts!="active"{return errDenied};nr="member"
  }
  if ns=="active"{var ok bool;if e=tx.QueryRowContext(ctx,"SELECT shutterbud.can_interact($1,$2)",target,owner).Scan(&ok);e!=nil{return e};if !ok{return errDenied}}
  e=changedPub(ctx,tx,"UPDATE shutterbud.community_members SET role=$3,state=$4 WHERE community=$1 AND subject=$2",c.Community,target,nr,ns)
 case "close":
  if role!="owner"{return errDenied};e=changedPub(ctx,tx,"UPDATE shutterbud.communities SET state='closed' WHERE id=$1 AND state='active'",c.Community)
 case "create-collection":
  if !mod{return errDenied};if c.Collection==""||!communityKind(c.Kind)||strings.TrimSpace(c.Title)==""{return ErrInvalid}
  var start,end any
  if c.Kind=="challenge"||c.Kind=="event"{a,x:=time.Parse(time.RFC3339,c.StartsAt);b,y:=time.Parse(time.RFC3339,c.EndsAt);if x!=nil||y!=nil||!b.After(a)||!b.After(time.Now())||b.Sub(a)>366*24*time.Hour{return ErrInvalid};start,end=a,b
  }else if c.StartsAt!=""||c.EndsAt!=""{return ErrInvalid}
  var n int;if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM shutterbud.community_collections WHERE community=$1",c.Community).Scan(&n);e!=nil{return e};if n>=100{return errDenied}
  e=execPub(ctx,tx,"INSERT INTO shutterbud.community_collections(id,community,author,kind,title,description,starts_at,ends_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8)",c.Collection,c.Community,actor,c.Kind,c.Title,c.Description,start,end)
 case "close-collection":
  if !mod||c.Collection==""{return errDenied};e=changedPub(ctx,tx,"UPDATE shutterbud.community_collections SET state='closed' WHERE id=$1 AND community=$2 AND state='active'",c.Collection,c.Community)
 case "contribute":
  if role==""||c.Collection==""||c.Post==""||!c.Consent{return errDenied}
  var kind string;var open bool
  if e=tx.QueryRowContext(ctx,"SELECT kind,state='active' AND (starts_at IS NULL OR (starts_at<=clock_timestamp() AND ends_at>clock_timestamp())) FROM shutterbud.community_collections WHERE community=$1 AND id=$2",c.Community,c.Collection).Scan(&kind,&open);e!=nil{return e};if !open{return errConflict}
  var postOwner,audience,ps string
  if e=tx.QueryRowContext(ctx,"SELECT owner,audience,state FROM shutterbud.posts WHERE id=$1",c.Post).Scan(&postOwner,&audience,&ps);e!=nil{return e}
  if postOwner!=actor||ps!="published"||(access=="public"&&audience!="public")||(access=="restricted"&&audience!="private"){return errDenied}
  if access=="restricted"{var has bool;if e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM shutterbud.collaborators WHERE post_id=$1)",c.Post).Scan(&has);e!=nil{return e};if has{return errDenied}}
  var n int;if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM shutterbud.community_entries WHERE collection=$1",c.Collection).Scan(&n);e!=nil{return e};if n>=200{return errDenied};if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM shutterbud.community_entries WHERE community=$1",c.Community).Scan(&n);e!=nil{return e};if n>=500{return errDenied}
  // Showcases/featured creators are voluntary submissions; moderators curate
  // the collection and can hide entries, not appropriate another user's work.
  e=execPub(ctx,tx,"INSERT INTO shutterbud.community_entries(community,collection,post,author,restricted) VALUES($1,$2,$3,$4,$5)",c.Community,c.Collection,c.Post,actor,access=="restricted")
 case "hide-entry","restore-entry","withdraw-entry":
  if c.Collection==""||c.Post==""{return ErrInvalid}
  if c.Action=="withdraw-entry"{e=changedPub(ctx,tx,"UPDATE shutterbud.community_entries SET state='withdrawn' WHERE community=$1 AND collection=$2 AND post=$3 AND author=$4 AND state<>'withdrawn'",c.Community,c.Collection,c.Post,actor)
  }else{if !mod{return errDenied};from,to:="visible","hidden";if c.Action=="restore-entry"{from,to=to,from};e=changedPub(ctx,tx,"UPDATE shutterbud.community_entries SET state=$4 WHERE community=$1 AND collection=$2 AND post=$3 AND state=$5",c.Community,c.Collection,c.Post,to,from)}
 case "rsvp","cancel-rsvp":
  if role==""||c.Collection==""{return errDenied}
  var ok bool;if e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM shutterbud.community_collections WHERE id=$1 AND community=$2 AND kind='event' AND state='active' AND ends_at>clock_timestamp())",c.Collection,c.Community).Scan(&ok);e!=nil{return e};if !ok{return errDenied}
  if c.Action=="rsvp"{e=execPub(ctx,tx,"INSERT INTO shutterbud.community_rsvps(collection,subject) VALUES($1,$2) ON CONFLICT DO NOTHING",c.Collection,actor)}else{e=execPub(ctx,tx,"DELETE FROM shutterbud.community_rsvps WHERE collection=$1 AND subject=$2",c.Collection,actor)}
 case "share-activity":
  if role==""||!c.Consent{return errDenied};var n int;if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM shutterbud.community_activity WHERE community=$1",c.Community).Scan(&n);e!=nil{return e};if n>=200{return errDenied}
  e=execPub(ctx,tx,"INSERT INTO shutterbud.community_activity(community,hash,author) VALUES($1,$2,$3)",c.Community,c.Hash,actor)
 case "hide-activity","withdraw-activity":
  if !rewardHash.MatchString(c.Hash){return ErrInvalid}
  if c.Action=="hide-activity"{if !mod{return errDenied};e=changedPub(ctx,tx,"UPDATE shutterbud.community_activity SET state='hidden' WHERE community=$1 AND hash=$2 AND state='visible'",c.Community,c.Hash)
  }else{e=changedPub(ctx,tx,"UPDATE shutterbud.community_activity SET state='withdrawn' WHERE community=$1 AND hash=$2 AND author=$3 AND state<>'withdrawn'",c.Community,c.Hash,actor)}
 default:return ErrInvalid
 }
 if e!=nil{return e};if e=execPub(ctx,tx,"INSERT INTO shutterbud.community_audit(community,actor,action,object) VALUES($1,$2,$3,$4)",c.Community,actor,c.Action,object);e!=nil{return e};return tx.Commit()
}
const communityDirectory=`SELECT COALESCE(jsonb_agg(v ORDER BY title,id),'[]'::jsonb) FROM (
 SELECT g.id,g.title,jsonb_build_object('id',g.id,'title',g.title,'access',g.access,'role',shutterbud.community_role(g.id,$1),'membership',COALESCE(m.state,''),'visible',shutterbud.community_visible(g.id,$1)) v
 FROM shutterbud.communities g JOIN shutterbud.profiles o ON o.subject=g.owner AND o.status='active'
 LEFT JOIN shutterbud.community_members m ON m.community=g.id AND m.subject=$1
 WHERE g.state='active' AND NOT shutterbud.safety_hidden('account',g.owner) AND NOT shutterbud.blocked(g.owner,$1) AND COALESCE(m.state,'')<>'banned'
 ORDER BY g.title,g.id LIMIT 100) x`
const communityDetail=`SELECT jsonb_build_object('id',g.id,'title',g.title,'description',g.description,'access',g.access,'role',shutterbud.community_role(g.id,$1),
 'collections',COALESCE((SELECT jsonb_agg(jsonb_build_object('id',c.id,'kind',c.kind,'title',c.title,'description',c.description,'startsAt',c.starts_at,'endsAt',c.ends_at,'rsvp',EXISTS(SELECT 1 FROM shutterbud.community_rsvps r WHERE r.collection=c.id AND r.subject=$1),
 'entries',COALESCE((SELECT jsonb_agg(jsonb_build_object('id',p.id,'owner',a.handle,'caption',p.caption,'owned',p.owner=$1,'state',e.state,'rewardReview',g.access='public' AND p.audience='public' AND p.sponsorship='' AND p.owner=$1 AND e.state='visible',
 'images',COALESCE((SELECT jsonb_agg(jsonb_build_object('slot',i.slot,'alt',i.alt) ORDER BY i.slot) FROM shutterbud.post_images i WHERE i.post_id=p.id),'[]'::jsonb)) ORDER BY e.created_at,e.post)
 FROM shutterbud.community_entries e JOIN shutterbud.posts p ON p.id=e.post JOIN shutterbud.profiles a ON a.subject=p.owner
 WHERE e.collection=c.id AND e.community=g.id AND p.state='published' AND shutterbud.post_visible(p.id,$1)
 AND shutterbud.community_role(g.id,e.author)<>'' AND ((g.access='public' AND p.audience='public') OR (g.access='restricted' AND p.audience='private'))
 AND e.state='visible'),'[]'::jsonb)) ORDER BY c.title,c.id) FROM shutterbud.community_collections c WHERE c.community=g.id AND c.state='active'),'[]'::jsonb),
 'members',CASE WHEN shutterbud.community_role(g.id,$1) IN ('owner','moderator') THEN COALESCE((SELECT jsonb_agg(jsonb_build_object('handle',p.handle,'role',m.role,'state',m.state) ORDER BY p.handle) FROM shutterbud.community_members m JOIN shutterbud.profiles p ON p.subject=m.subject AND p.status='active' WHERE m.community=g.id),'[]'::jsonb) ELSE '[]'::jsonb END,
 'ownHidden',COALESCE((SELECT jsonb_agg(jsonb_build_object('collection',e.collection,'post',e.post,'state',e.state)) FROM shutterbud.community_entries e WHERE e.community=g.id AND e.author=$1 AND e.state='hidden'),'[]'::jsonb),
 'moderation',CASE WHEN shutterbud.community_role(g.id,$1) IN ('owner','moderator') THEN COALESCE((SELECT jsonb_agg(jsonb_build_object('collection',e.collection,'post',e.post,'state',e.state) ORDER BY e.created_at,e.post) FROM shutterbud.community_entries e WHERE e.community=g.id AND e.state='hidden'),'[]'::jsonb) ELSE '[]'::jsonb END,
 'activity',COALESCE((SELECT jsonb_agg(jsonb_build_object('hash',x.hash,'owned',x.author=$1) ORDER BY x.hash) FROM shutterbud.community_activity x WHERE x.community=g.id AND x.state='visible' AND shutterbud.community_role(g.id,x.author)<>'' AND NOT shutterbud.blocked(x.author,$1)),'[]'::jsonb))
 FROM shutterbud.communities g WHERE g.id=$2 AND shutterbud.community_visible(g.id,$1)`
func(h *Handler) serveCommunity(w http.ResponseWriter,r *http.Request,ctx context.Context,actor string){
 if r.URL.RawQuery!=""{deny(w,400);return};if e:=active(ctx,h.db,actor);e!=nil{pubError(w,e);return}
 path:=strings.TrimPrefix(r.URL.Path,communityPath)
 if path=="/commands"&&r.Method=="POST"{var c communityCommand;if !strict(w,r,&c){deny(w,400);return};if e:=h.communityWrite(ctx,actor,c);e!=nil{pubError(w,e);return};reply(w,200,map[string]bool{"updated":true});return}
 if path=="/reward"&&r.Method=="POST"{var c struct{Community,Post string};if !strict(w,r,&c)||!subjectRE.MatchString(c.Community)||!subjectRE.MatchString(c.Post){deny(w,400);return}
  if h.rewards==nil||h.canonical==nil{deny(w,503);return}
  v,e:=h.prepareCommunityReward(ctx,actor,"post",c.Post,c.Community);if e!=nil{deny(w,403);return};reply(w,200,map[string]any{"source":v.Source,"kind":v.Kind,"status":"review-required"});return
 }
 if r.Method!="GET"{deny(w,405);return}
 var data json.RawMessage;var e error
 if path==""{data,e=readJSON(ctx,h.db,communityDirectory,actor)}else if id:=strings.TrimPrefix(path,"/");subjectRE.MatchString(id){data,e=readJSON(ctx,h.db,communityDetail,actor,id)}else{deny(w,404);return}
 if e!=nil{dbError(w,e);return};reply(w,200,data)
}
func communityLifecycle(ctx context.Context,tx *sql.Tx,actor string)error{
 for _,q:=range []string{"UPDATE shutterbud.communities SET state='closed' WHERE owner=$1","UPDATE shutterbud.community_members SET state='left',role='member' WHERE subject=$1 AND role<>'owner'","UPDATE shutterbud.community_entries SET state='withdrawn' WHERE author=$1","UPDATE shutterbud.community_activity SET state='withdrawn' WHERE author=$1","DELETE FROM shutterbud.community_rsvps WHERE subject=$1"}{if e:=execPub(ctx,tx,q,actor);e!=nil{return e}};return nil
}
