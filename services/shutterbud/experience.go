package shutterbud

import (
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "net/http"
 "net/url"
 "regexp"
 "strconv"
 "strings"
 "github.com/lib/pq"
)
const experiencePrefix="/api/v1/experience/"
var feedTag=regexp.MustCompile("^[a-z0-9_]{1,40}$")
type FeedPreferences struct{
 Personalized bool `json:"personalized"`
 Interests []string `json:"interests"`
 Excluded []string `json:"excluded"`
 Hidden []string `json:"hidden"`
 Revision int64 `json:"revision"`
}
func feedPreferences(ctx context.Context,db canonicalDB,actor string)(FeedPreferences,error){
 p:=FeedPreferences{Interests:[]string{},Excluded:[]string{},Hidden:[]string{}}
 e:=db.QueryRowContext(ctx,"SELECT personalized,interests,excluded,hidden::text[],revision FROM shutterbud.feed_preferences WHERE subject=$1",actor).Scan(&p.Personalized,pq.Array(&p.Interests),pq.Array(&p.Excluded),pq.Array(&p.Hidden),&p.Revision)
 if errors.Is(e,sql.ErrNoRows){e=nil};return p,e
}
func normalizeTags(values []string,max int)([]string,bool){
 if len(values)>max{return nil,false};out:=[]string{};seen:=map[string]bool{}
 for _,v:=range values{v=strings.ToLower(strings.TrimPrefix(strings.TrimSpace(v),"#"));if !feedTag.MatchString(v)||seen[v]{return nil,false};seen[v]=true;out=append(out,v)}
 return out,true
}
func updateFeedPreferences(ctx context.Context,db *sql.DB,actor string,p FeedPreferences)error{
 var ok bool;p.Interests,ok=normalizeTags(p.Interests,12);if !ok{return ErrInvalid};p.Excluded,ok=normalizeTags(p.Excluded,30);if !ok||len(p.Hidden)>200||p.Revision<0{return ErrInvalid}
 seen:=map[string]bool{};for _,id:=range p.Hidden{if !subjectRE.MatchString(id)||seen[id]{return ErrInvalid};seen[id]=true}
 if p.Hidden==nil{p.Hidden=[]string{}}
 tx,e:=socialTx(ctx,db);if e!=nil{return e};defer tx.Rollback()
 if e=active(ctx,tx,actor);e!=nil{return e};old,e:=feedPreferences(ctx,tx,actor);if e!=nil{return e};if old.Revision!=p.Revision{return errConflict}
 if e=execPub(ctx,tx,`INSERT INTO shutterbud.feed_preferences(subject,personalized,interests,excluded,hidden) VALUES($1,$2,$3,$4,$5::uuid[])
 ON CONFLICT(subject) DO UPDATE SET personalized=EXCLUDED.personalized,interests=EXCLUDED.interests,excluded=EXCLUDED.excluded,hidden=EXCLUDED.hidden,revision=shutterbud.feed_preferences.revision+1`,actor,p.Personalized,pq.Array(p.Interests),pq.Array(p.Excluded),pq.Array(p.Hidden));e!=nil{return e}
 if e=execPub(ctx,tx,"DELETE FROM shutterbud.feed_snapshots WHERE subject=$1",actor);e!=nil{return e};return tx.Commit()
}
type FeedPage struct{Items []json.RawMessage `json:"items"`;Next string `json:"next,omitempty"`}
const feedCondition=`p.state='published' AND shutterbud.post_visible(p.id,$1) AND (p.audience<>'private' OR p.owner=$1 OR EXISTS(SELECT 1 FROM shutterbud.collaborators x WHERE x.post_id=p.id AND x.actor=$1 AND x.state='accepted'))
 AND NOT EXISTS(SELECT 1 FROM shutterbud.controls m WHERE m.actor=$1 AND m.target=p.owner AND m.kind='mute')
 AND NOT (p.hashtags && $4::text[]) AND NOT (p.id=ANY($5::uuid[]))
 AND ($2<>'following' OR p.owner=$1 OR EXISTS(SELECT 1 FROM shutterbud.follows f WHERE f.actor=$1 AND f.target=p.owner AND f.state='accepted'))
 AND ($2 NOT IN ('discover','viewfinder','tag') OR (p.audience='public' AND a.public AND a.discoverable))
 AND ($2<>'tag' OR $3=ANY(p.hashtags))`
func validFeed(mode,term string)bool{
 switch mode{case "latest","following","discover","viewfinder":return term=="";case "tag":return feedTag.MatchString(term)};return false
}
// Serialize snapshots per account; readers share the existing global privacy
// barrier with each other, while mutations still acquire it exclusively.
// Acquire the account lock first so waiting same-account readers never hold
// the global barrier and block unrelated privacy mutations.
func feedTx(ctx context.Context,db *sql.DB,actor string)(*sql.Tx,error){
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return nil,e}
 if _,e=tx.ExecContext(ctx,"SELECT pg_advisory_xact_lock(420020,hashtext($1))",actor);e!=nil{tx.Rollback();return nil,e}
 if _,e=tx.ExecContext(ctx,"SELECT pg_advisory_xact_lock_shared(420004003)");e!=nil{tx.Rollback();return nil,e}
 return tx,nil
}
func(h *Handler) feed(ctx context.Context,actor,mode,term,cursor string,limit int)(FeedPage,error){
 out:=FeedPage{Items:[]json.RawMessage{}}
 if !validFeed(mode,term)||limit<1||limit>50{return out,ErrInvalid}
 tx,e:=feedTx(ctx,h.db,actor);if e!=nil{return out,e};defer tx.Rollback()
 if e=active(ctx,tx,actor);e!=nil{return out,e}
 p,e:=feedPreferences(ctx,tx,actor);if e!=nil{return out,e}
 var snapshot string;offset:=0
 if cursor==""{
  // At most eight current snapshots per subject; insertion and pagination
  // share the same social mutation barrier. Membership/ranking are frozen,
  // but privacy and filtering are evaluated anew on every returned page.
  if e=execPub(ctx,tx,"DELETE FROM shutterbud.feed_snapshots WHERE subject=$1 AND (expires_at<=clock_timestamp() OR id IN (SELECT id FROM shutterbud.feed_snapshots WHERE subject=$1 ORDER BY expires_at DESC,id DESC OFFSET 7))",actor);e!=nil{return out,e}
  e=tx.QueryRowContext(ctx,`INSERT INTO shutterbud.feed_snapshots(subject,mode,term,preference_revision,ids)
 SELECT $1,$2,$3,$8,ARRAY(SELECT p.id FROM shutterbud.posts p JOIN shutterbud.profiles a ON a.subject=p.owner WHERE `+feedCondition+`
 ORDER BY CASE WHEN $2='discover' AND $6 THEN (CASE WHEN p.hashtags && $7::text[] THEN 4 ELSE 0 END)+(CASE WHEN EXISTS(SELECT 1 FROM shutterbud.follows f WHERE f.actor=$1 AND f.target=p.owner AND f.state='accepted') THEN 2 ELSE 0 END) ELSE 0 END DESC,p.published_at DESC,p.id DESC LIMIT 1000) RETURNING id::text`,actor,mode,term,pq.Array(p.Excluded),pq.Array(p.Hidden),p.Personalized,pq.Array(p.Interests),p.Revision).Scan(&snapshot)
  if e!=nil{return out,e}
 }else{
  parts:=strings.Split(cursor,".");if len(parts)!=2||!subjectRE.MatchString(parts[0]){return out,ErrInvalid};snapshot=parts[0]
  offset,e=strconv.Atoi(parts[1]);if e!=nil||offset<1||offset>1000||strconv.Itoa(offset)!=parts[1]{return out,ErrInvalid}
 }
 var exists bool;e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM shutterbud.feed_snapshots WHERE id=$1 AND subject=$2 AND mode=$3 AND term=$4 AND preference_revision=$5 AND expires_at>clock_timestamp())",snapshot,actor,mode,term,p.Revision).Scan(&exists)
 if e!=nil{return out,e};if !exists{return out,errConflict}
 rows,e:=tx.QueryContext(ctx,`SELECT s.ord,`+postView+` FROM shutterbud.feed_snapshots f CROSS JOIN LATERAL unnest(f.ids) WITH ORDINALITY s(id,ord)
 JOIN shutterbud.posts p ON p.id=s.id JOIN shutterbud.profiles a ON a.subject=p.owner
 WHERE f.id=$6 AND f.subject=$1 AND s.ord>$7 AND `+feedCondition+` ORDER BY s.ord LIMIT $8`,actor,mode,term,pq.Array(p.Excluded),pq.Array(p.Hidden),snapshot,offset,limit+1)
 if e!=nil{return out,e}
 last:=offset
 for rows.Next(){var ord int;var b []byte;if e=rows.Scan(&ord,&b);e!=nil{rows.Close();return out,e};if len(out.Items)==limit{out.Next=snapshot+"."+strconv.Itoa(last);break};out.Items=append(out.Items,json.RawMessage(b));last=ord}
 e=rows.Err();rows.Close();if e!=nil{return out,e};return out,tx.Commit()
}
type NoticePreferences struct{InApp bool `json:"inApp"`;Push bool `json:"push"`;Email bool `json:"email"`}
func(h *Handler) noticePreferences(ctx context.Context,actor string)(NoticePreferences,error){
 p:=NoticePreferences{InApp:true};e:=h.db.QueryRowContext(ctx,"SELECT in_app,push,email FROM shutterbud.notice_preferences WHERE subject=$1",actor).Scan(&p.InApp,&p.Push,&p.Email);if errors.Is(e,sql.ErrNoRows){e=nil};return p,e
}
func experienceLifecycle(ctx context.Context,tx *sql.Tx,actor string)error{
 for _,q:=range []string{"DELETE FROM shutterbud.feed_snapshots WHERE subject=$1","DELETE FROM shutterbud.feed_preferences WHERE subject=$1","DELETE FROM shutterbud.notice_preferences WHERE subject=$1","DELETE FROM shutterbud.notice_events WHERE actor=$1 OR recipient=$1","UPDATE shutterbud.dm_contexts SET state='closed' WHERE requester=$1 OR recipient=$1","UPDATE shutterbud.dm_preferences SET mode='off' WHERE subject=$1"}{if e:=execPub(ctx,tx,q,actor);e!=nil{return e}}
 return nil
}
func(h *Handler) PurgeExperience(ctx context.Context)error{
 tx,e:=socialTx(ctx,h.db);if e!=nil{return e};defer tx.Rollback()
 for _,q:=range []string{"DELETE FROM shutterbud.feed_snapshots WHERE id IN (SELECT id FROM shutterbud.feed_snapshots WHERE expires_at<=clock_timestamp() ORDER BY expires_at LIMIT 500)","DELETE FROM shutterbud.notice_events WHERE id IN (SELECT id FROM shutterbud.notice_events WHERE created_at<clock_timestamp()-interval '30 days' ORDER BY created_at LIMIT 500)"}{if e=execPub(ctx,tx,q);e!=nil{return e}}
 return tx.Commit()
}
func experienceReady(ctx context.Context,db *sql.DB)error{
 for _,table:=range []string{"feed_preferences","feed_snapshots","notice_preferences","notice_events","notice_delivery"}{
  var ok bool;e:=db.QueryRowContext(ctx,"SELECT has_table_privilege(current_user,$1,'SELECT') AND has_table_privilege(current_user,$1,'INSERT') AND NOT has_table_privilege(current_user,$1,'TRUNCATE')","shutterbud."+table).Scan(&ok);if e!=nil{return e};if !ok{return ErrInvalid}
 }
 for table,cols:=range map[string][]string{"feed_snapshots":{"id","subject","ids","expires_at","mode","term","preference_revision"},"feed_preferences":{"subject"},"notice_preferences":{"subject"},"notice_events":{"id","actor","recipient","kind","target","created_at"},"notice_delivery":{"event_id","channel"}}{
  for _,col:=range cols{var allowed bool;e:=db.QueryRowContext(ctx,"SELECT has_column_privilege(current_user,$1,$2,'UPDATE')","shutterbud."+table,col).Scan(&allowed);if e!=nil{return e};if allowed{return ErrInvalid}}
 };return nil
}
func queryFields(r *http.Request,allowed ...string)(url.Values,bool){
 q,e:=url.ParseQuery(r.URL.RawQuery);if e!=nil{return nil,false};for k,v:=range q{found:=false;for _,a:=range allowed{if k==a{found=true}};if !found||len(v)!=1{return nil,false}}
 return q,true
}
func(h *Handler) serveExperience(w http.ResponseWriter,r *http.Request,ctx context.Context,actor string)bool{
 if !strings.HasPrefix(r.URL.Path,experiencePrefix){return false}
 if e:=active(ctx,h.db,actor);e!=nil{pubError(w,e);return true}
 route:=strings.TrimPrefix(r.URL.Path,experiencePrefix)
 switch route{
 case "feed":
  q,ok:=queryFields(r,"mode","term","cursor","limit");if r.Method!="GET"||!ok{deny(w,400);return true}
  mode:=q.Get("mode");if mode==""{mode="latest"};limit:=25;if q.Get("limit")!=""{var e error;limit,e=strconv.Atoi(q.Get("limit"));if e!=nil{deny(w,400);return true}}
  p,e:=h.feed(ctx,actor,mode,strings.ToLower(strings.TrimPrefix(q.Get("term"),"#")),q.Get("cursor"),limit);if e!=nil{pubError(w,e);return true};reply(w,200,p)
 case "preferences":
  if r.URL.RawQuery!=""{deny(w,400);return true}
  if r.Method=="PUT"{var p FeedPreferences;if !strict(w,r,&p){deny(w,400);return true};if e:=updateFeedPreferences(ctx,h.db,actor,p);e!=nil{pubError(w,e);return true}}else if r.Method!="GET"{deny(w,405);return true}
  p,e:=feedPreferences(ctx,h.db,actor);if e!=nil{dbError(w,e);return true};reply(w,200,p)
 case "accounts":
  q,ok:=queryFields(r,"q","after");term:=strings.ToLower(strings.TrimSpace(q.Get("q")));after:=q.Get("after")
  if r.Method!="GET"||!ok||term==""||!textOK(term,30,false)||(after!=""&&!handleRE.MatchString(after)){deny(w,400);return true}
  data,e:=readJSON(ctx,h.db,`SELECT COALESCE(jsonb_agg(v ORDER BY handle),'[]'::jsonb) FROM (SELECT handle,jsonb_build_object('handle',handle,'displayName',display_name) v FROM shutterbud.profiles a WHERE a.status='active' AND a.handle>$3 AND strpos(a.handle,$2)>0 AND (a.subject=$1 OR (a.public AND a.discoverable) OR EXISTS(SELECT 1 FROM shutterbud.follows f WHERE f.actor=$1 AND f.target=a.subject AND f.state='accepted')) AND shutterbud.can_view(a.subject,$1) AND NOT EXISTS(SELECT 1 FROM shutterbud.controls m WHERE m.actor=$1 AND m.target=a.subject AND m.kind='mute') ORDER BY handle LIMIT 50) s`,actor,term,after);if e!=nil{dbError(w,e);return true};reply(w,200,data)
 case "trending":
  if r.Method!="GET"||r.URL.RawQuery!=""{deny(w,400);return true}
  p,e:=feedPreferences(ctx,h.db,actor);if e!=nil{dbError(w,e);return true}
  // Only current public discoverable galleries and public posts qualify;
  // each eligible actor contributes at most one vote per collection.
  data,e:=readJSON(ctx,h.db,`WITH ranked AS (SELECT g.id,g.title,a.handle,count(DISTINCT l.actor) AS votes FROM shutterbud.galleries g JOIN shutterbud.profiles a ON a.subject=g.owner JOIN shutterbud.gallery_posts x ON x.gallery_id=g.id JOIN shutterbud.posts p ON p.id=x.post_id JOIN shutterbud.profiles pa ON pa.subject=p.owner AND pa.status='active' AND pa.public AND pa.discoverable LEFT JOIN shutterbud.post_likes l ON l.post_id=p.id AND l.actor<>p.owner AND NOT shutterbud.blocked(l.actor,$1) AND NOT shutterbud.blocked(l.actor,p.owner) AND NOT EXISTS(SELECT 1 FROM shutterbud.controls m WHERE m.actor=$1 AND m.target=l.actor AND m.kind='mute') AND EXISTS(SELECT 1 FROM shutterbud.profiles v WHERE v.subject=l.actor AND v.status='active' AND v.public) WHERE g.audience='public' AND a.public AND a.discoverable AND a.status='active' AND shutterbud.gallery_visible(g.id,$1) AND p.state='published' AND p.audience='public' AND p.published_at>=clock_timestamp()-interval '7 days' AND shutterbud.post_visible(p.id,$1) AND NOT(p.hashtags && $2::text[]) AND NOT(p.id=ANY($3::uuid[])) AND NOT EXISTS(SELECT 1 FROM shutterbud.controls m WHERE m.actor=$1 AND m.target IN(g.owner,p.owner) AND m.kind='mute') GROUP BY g.id,g.title,a.handle HAVING count(DISTINCT l.actor)>=2 ORDER BY votes DESC,g.id LIMIT 30) SELECT COALESCE(jsonb_agg(jsonb_build_object('id',id,'title',title,'owner',handle) ORDER BY votes DESC,id),'[]'::jsonb) FROM ranked`,actor,pq.Array(p.Excluded),pq.Array(p.Hidden));if e!=nil{dbError(w,e);return true};reply(w,200,data)
 case "notice-preferences":
  if r.URL.RawQuery!=""{deny(w,400);return true}
  if r.Method=="PUT"{var p NoticePreferences;if !strict(w,r,&p){deny(w,400);return true};tx,e:=socialTx(ctx,h.db);if e!=nil{dbError(w,e);return true};defer tx.Rollback();if e=active(ctx,tx,actor);e!=nil{pubError(w,e);return true};if e=execPub(ctx,tx,"INSERT INTO shutterbud.notice_preferences(subject,in_app,push,email) VALUES($1,$2,$3,$4) ON CONFLICT(subject) DO UPDATE SET in_app=EXCLUDED.in_app,push=EXCLUDED.push,email=EXCLUDED.email",actor,p.InApp,p.Push,p.Email);e!=nil{dbError(w,e);return true};if e=tx.Commit();e!=nil{dbError(w,e);return true}}else if r.Method!="GET"{deny(w,405);return true}
  p,e:=h.noticePreferences(ctx,actor);if e!=nil{dbError(w,e);return true};reply(w,200,p)
 case "notices":
  if r.Method!="GET"{deny(w,405);return true};after,ok:=pageAfter(r);if !ok{deny(w,400);return true}
  data,e:=readJSON(ctx,h.db,`SELECT COALESCE(jsonb_agg(v ORDER BY id),'[]'::jsonb) FROM (SELECT n.id,jsonb_build_object('id',n.id,'kind',n.kind,'actor',a.handle,'post',CASE WHEN n.kind='follow' THEN NULL ELSE n.target END,'read',n.read_at IS NOT NULL,'createdAt',n.created_at) v FROM shutterbud.notice_events n JOIN shutterbud.profiles a ON a.subject=n.actor WHERE n.recipient=$1 AND n.id>$2 AND COALESCE((SELECT in_app FROM shutterbud.notice_preferences WHERE subject=$1),true) AND shutterbud.notice_current(n.actor,n.recipient,n.kind,n.target) ORDER BY n.id LIMIT 50) s`,actor,after);if e!=nil{dbError(w,e);return true};reply(w,200,data)
 case "read-notice":
  var q struct{ID string `json:"id"`};if r.Method!="POST"||r.URL.RawQuery!=""||!strict(w,r,&q)||!subjectRE.MatchString(q.ID){deny(w,400);return true}
  result,e:=h.db.ExecContext(ctx,"UPDATE shutterbud.notice_events SET read_at=COALESCE(read_at,clock_timestamp()) WHERE id=$1 AND recipient=$2 AND shutterbud.notice_current(actor,recipient,kind,target)",q.ID,actor);if e!=nil{dbError(w,e);return true};n,e:=result.RowsAffected();if e!=nil||n!=1{deny(w,404);return true};reply(w,200,map[string]bool{"updated":true})
 case "ecosystem-search":h.serveEcosystemSearch(w,r,ctx)
 case "share-check":
  // Share only a reference; the recipient must currently be able to see it.
  var q struct{Post string `json:"post"`;Context string `json:"context"`};if r.Method!="POST"||r.URL.RawQuery!=""||!strict(w,r,&q)||!subjectRE.MatchString(q.Post)||!subjectRE.MatchString(q.Context){deny(w,400);return true}
  var allowed bool;e:=h.db.QueryRowContext(ctx,`SELECT EXISTS(SELECT 1 FROM shutterbud.dm_contexts c JOIN shutterbud.posts p ON p.id=$1 JOIN shutterbud.dm_preferences pref ON pref.subject=c.recipient WHERE c.id=$2 AND c.state='active' AND $3 IN(c.requester,c.recipient) AND p.state='published' AND shutterbud.post_visible(p.id,c.requester) AND shutterbud.post_visible(p.id,c.recipient) AND shutterbud.can_interact(c.requester,c.recipient) AND shutterbud.can_interact(c.recipient,c.requester) AND (pref.mode='public' OR (pref.mode='followers' AND EXISTS(SELECT 1 FROM shutterbud.follows f WHERE f.actor=c.requester AND f.target=c.recipient AND f.state='accepted'))))`,q.Post,q.Context,actor).Scan(&allowed);if e!=nil{dbError(w,e);return true};if !allowed{deny(w,404);return true};reply(w,200,map[string]string{"reference":"/account#post="+q.Post})
 default:deny(w,404)
 }
 return true
}
