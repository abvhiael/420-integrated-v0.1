package shutterbud

import (
 "context"
 "crypto/sha256"
 "database/sql"
 "encoding/json"
 "errors"
 "fmt"
 "net/http"
 "regexp"
 "strconv"
 "strings"
 "time"

 "github.com/lib/pq"
)
var errConflict=errors.New("publication conflict")
var tagRE=regexp.MustCompile("^[a-z0-9_]{1,40}$")
var countryRE=regexp.MustCompile("^[A-Z]{2}$")
var regionRE=regexp.MustCompile("^[\\p{L}\\p{M} .'-]{1,80}$")
const pubPrefix="/api/v1/publishing/"
type pubCommand struct {
 ID string `json:"commandId"`
 Action string `json:"action"`
 Post string `json:"post,omitempty"`
 Object string `json:"object,omitempty"`
 Handle string `json:"handle,omitempty"`
 Parent string `json:"parent,omitempty"`
 Revision int64 `json:"revision,omitempty"`
 Slot int `json:"slot,omitempty"`
 Position int `json:"position,omitempty"`
 Caption string `json:"caption,omitempty"`
 Hashtags []string `json:"hashtags,omitempty"`
 Mentions []string `json:"mentions,omitempty"`
 Audience string `json:"audience,omitempty"`
 Country string `json:"country,omitempty"`
 Region string `json:"region,omitempty"`
 LocationConsent bool `json:"locationConsent,omitempty"`
 ScheduledAt string `json:"scheduledAt,omitempty"`
 Alt string `json:"alt,omitempty"`
 Title string `json:"title,omitempty"`
 Kind string `json:"kind,omitempty"`
 Body string `json:"body,omitempty"`
}
func audienceOK(a string)bool{return a=="private"||a=="followers"||a=="public"}
func validList(v []string,max int,pattern *regexp.Regexp)bool{
 if len(v)>max{return false};seen:=map[string]bool{}
 for _,s:=range v{if !pattern.MatchString(s)||seen[s]{return false};seen[s]=true};return true
}
func validatePub(c pubCommand)error{
 if !subjectRE.MatchString(c.ID){return ErrInvalid}
 for _,s:=range []string{c.Post,c.Object,c.Parent}{if s!=""&&!subjectRE.MatchString(s){return ErrInvalid}}
 if c.Handle!=""&&!handleRE.MatchString(c.Handle){return ErrInvalid}
 if c.Revision<0||c.Slot<0||c.Slot>10||c.Position<0||c.Position>100{return ErrInvalid}
 if !textOK(c.Caption,2200,true)||!textOK(c.Alt,300,false)||!textOK(c.Body,1000,true)||!textOK(c.Title,80,false)||!validList(c.Hashtags,20,tagRE)||!validList(c.Mentions,10,handleRE){return ErrInvalid}
 if c.Audience!=""&&!audienceOK(c.Audience){return ErrInvalid}
 if c.Country!=""||c.Region!=""||c.LocationConsent{if !c.LocationConsent||!countryRE.MatchString(c.Country)||!regionRE.MatchString(c.Region)||strings.TrimSpace(c.Region)==""{return ErrInvalid}}
 // Only accepted fields for each operation. Zero/empty values have no effect.
 allowed:=map[string][]string{
 "create":{"audience","caption","hashtags","mentions","country","region","locationConsent"},
 "edit":{"post","revision","audience","caption","hashtags","mentions","country","region","locationConsent"},
 "alt":{"post","revision","slot","alt"},"remove-image":{"post","revision","slot"},
 "publish":{"post","revision"},"schedule":{"post","revision","scheduledAt"},"unschedule":{"post","revision"},"delete":{"post","revision"},
 "invite":{"post","revision","handle"},"collaborate-caption":{"post","revision","caption"},"accept-invite":{"post"},"decline-invite":{"post"},"remove-collaborator":{"post","revision","handle"},
 "like":{"post"},"unlike":{"post"},"comment":{"post","parent","body"},"delete-comment":{"post","object"},
 "create-gallery":{"title","kind","audience"},"delete-gallery":{"object"},"gallery-add":{"post","object","position"},"gallery-remove":{"post","object"},
 "create-collection":{"title"},"delete-collection":{"object"},"save":{"post"},"unsave":{"post"},"collect":{"post","object"},"uncollect":{"post","object"},
 }
 fields,ok:=allowed[c.Action];if !ok{return ErrInvalid};b,_:=json.Marshal(c);var raw map[string]json.RawMessage;if json.Unmarshal(b,&raw)!=nil{return ErrInvalid}
 for k:=range raw{if k=="action"||k=="commandId"{continue};found:=false;for _,f:=range fields{if f==k{found=true}};if !found{return ErrInvalid}}
 for _,f:=range fields{switch f{case "post":if c.Post==""{return ErrInvalid};case "object":if c.Object==""{return ErrInvalid};case "revision":if c.Revision<1{return ErrInvalid};case "slot":if c.Slot<1{return ErrInvalid};case "position":if c.Position<1{return ErrInvalid};case "handle":if c.Handle==""{return ErrInvalid};case "title":if strings.TrimSpace(c.Title)==""{return ErrInvalid};case "kind":if c.Kind!="film-roll"&&c.Kind!="contact-sheet"{return ErrInvalid};case "audience":if !audienceOK(c.Audience){return ErrInvalid};case "scheduledAt":if c.ScheduledAt==""{return ErrInvalid};case "alt":if strings.TrimSpace(c.Alt)==""{return ErrInvalid};case "body":if strings.TrimSpace(c.Body)==""{return ErrInvalid}}}
 return nil
}
func publishingReady(ctx context.Context,db *sql.DB)error{
 for _,table:=range []string{"posts","publication_commands","post_images","collaborators","post_likes","post_comments","galleries","gallery_posts","collections","post_saves","collection_posts"}{
  var ok bool;e:=db.QueryRowContext(ctx,"SELECT has_table_privilege(current_user,$1,'SELECT') AND has_table_privilege(current_user,$1,'INSERT') AND NOT has_table_privilege(current_user,$1,'TRUNCATE')","shutterbud."+table).Scan(&ok);if e!=nil{return e};if !ok{return ErrInvalid}
 }
 var ok bool;e:=db.QueryRowContext(ctx,`SELECT NOT has_column_privilege(current_user,'shutterbud.posts','owner','UPDATE')
 AND NOT has_column_privilege(current_user,'shutterbud.posts','id','UPDATE')
 AND NOT has_table_privilege(current_user,'shutterbud.posts','DELETE')
 AND NOT has_table_privilege(current_user,'shutterbud.publication_commands','UPDATE')
 AND NOT has_table_privilege(current_user,'shutterbud.publication_commands','DELETE')
 AND NOT has_column_privilege(current_user,'shutterbud.post_images','post_id','UPDATE')
 AND NOT has_column_privilege(current_user,'shutterbud.collaborators','actor','UPDATE')
 AND has_column_privilege(current_user,'shutterbud.posts','revision','UPDATE')
 AND has_column_privilege(current_user,'shutterbud.posts','schedule_attempts','UPDATE')
 AND has_column_privilege(current_user,'shutterbud.posts','schedule_retry_at','UPDATE')
 AND has_function_privilege(current_user,'shutterbud.post_visible(uuid,text)','EXECUTE') AND has_function_privilege(current_user,'shutterbud.gallery_visible(uuid,text)','EXECUTE')`).Scan(&ok);if e!=nil{return e};if !ok{return ErrInvalid};return nil
}
type postState struct{Owner,State string;Revision int64}
func getPost(ctx context.Context,tx *sql.Tx,id string)(postState,error){
 var p postState;e:=tx.QueryRowContext(ctx,"SELECT owner,state,revision FROM shutterbud.posts WHERE id=$1 AND state<>'deleted'",id).Scan(&p.Owner,&p.State,&p.Revision);if errors.Is(e,sql.ErrNoRows){return p,errMissing};return p,e
}
func ownerPost(ctx context.Context,tx *sql.Tx,actor,id string,revision int64)(postState,error){
 p,e:=getPost(ctx,tx,id);if e!=nil{return p,e};if p.Owner!=actor{return p,errMissing};if p.Revision!=revision{return p,errConflict};return p,nil
}
func publicationAccess(ctx context.Context,tx *sql.Tx,actor,id string,interaction bool)error{
 var ok bool
 q:="SELECT shutterbud.post_visible($1,$2)"
 if interaction{q="SELECT COALESCE((SELECT p.state='published' AND shutterbud.post_visible(p.id,$2) AND shutterbud.can_interact($2,p.owner) FROM shutterbud.posts p WHERE p.id=$1),false)"}
 e:=tx.QueryRowContext(ctx,q,id,actor).Scan(&ok);if e!=nil{return e};if !ok{return errMissing};return nil
}
func completeImages(ctx context.Context,tx *sql.Tx,id string,config *CanonicalMediaConfig)error{
 var n,high int;var valid bool
 e:=tx.QueryRowContext(ctx,"SELECT count(*),COALESCE(max(slot),0),COALESCE(bool_and(length(trim(alt))>0),false) FROM shutterbud.post_images WHERE post_id=$1",id).Scan(&n,&high,&valid);if e!=nil{return e};if n==0||n!=high||!valid{return ErrInvalid};return requireCanonicalFrames(ctx,tx,"post",id,config)
}
func execPub(ctx context.Context,tx *sql.Tx,q string,args ...any)error{_,e:=tx.ExecContext(ctx,q,args...);return e}
func boundedCount(ctx context.Context,tx *sql.Tx,q string,key string,limit int,extra ...any)error{args:=append([]any{key},extra...);var n int;if e:=tx.QueryRowContext(ctx,q,args...).Scan(&n);e!=nil{return e};if n>=limit{return errDenied};return nil}
func changedPub(ctx context.Context,tx *sql.Tx,q string,args ...any)error{r,e:=tx.ExecContext(ctx,q,args...);if e!=nil{return e};n,e:=r.RowsAffected();if e!=nil{return e};if n!=1{return errMissing};return nil}
func bump(ctx context.Context,tx *sql.Tx,id string)error{return execPub(ctx,tx,"UPDATE shutterbud.posts SET revision=revision+1 WHERE id=$1",id)}
func metadata(ctx context.Context,tx *sql.Tx,c pubCommand,id string)error{
 tags,mentions:=c.Hashtags,c.Mentions;if tags==nil{tags=[]string{}};if mentions==nil{mentions=[]string{}}
 return execPub(ctx,tx,"UPDATE shutterbud.posts SET audience=$2,caption=$3,hashtags=$4,mentions=$5,location_country=$6,location_region=$7,revision=revision+1 WHERE id=$1",id,c.Audience,c.Caption,pq.Array(tags),pq.Array(mentions),c.Country,c.Region)
}
func deletePost(ctx context.Context,tx *sql.Tx,id string)error{
 for _,q:=range []string{"DELETE FROM shutterbud.post_images WHERE post_id=$1","DELETE FROM shutterbud.collaborators WHERE post_id=$1","DELETE FROM shutterbud.post_likes WHERE post_id=$1","DELETE FROM shutterbud.post_comments WHERE post_id=$1","DELETE FROM shutterbud.gallery_posts WHERE post_id=$1","DELETE FROM shutterbud.post_saves WHERE post_id=$1","DELETE FROM shutterbud.collection_posts WHERE post_id=$1","UPDATE shutterbud.posts SET state='deleted',audience='private',caption='',hashtags='{}',mentions='{}',location_country='',location_region='',scheduled_at=NULL,published_at=NULL,revision=revision+1 WHERE id=$1"}{if e:=execPub(ctx,tx,q,id);e!=nil{return e}};return nil
}
func publicationLifecycle(ctx context.Context,tx *sql.Tx,actor,action string)error{
 if action=="deactivate"{return execPub(ctx,tx,"UPDATE shutterbud.posts SET state='draft',scheduled_at=NULL,revision=revision+1 WHERE owner=$1 AND state='scheduled'",actor)}
 if action!="delete"{return nil}
 rows,e:=tx.QueryContext(ctx,"SELECT id::text FROM shutterbud.posts WHERE owner=$1 AND state<>'deleted'",actor);if e!=nil{return e};ids:=[]string{};for rows.Next(){var id string;if e=rows.Scan(&id);e!=nil{rows.Close();return e};ids=append(ids,id)};e=rows.Err();rows.Close();if e!=nil{return e}
 for _,id:=range ids{if e=deletePost(ctx,tx,id);e!=nil{return e}}
 if e=execPub(ctx,tx,"UPDATE shutterbud.posts SET revision=revision+1 WHERE id IN (SELECT post_id FROM shutterbud.collaborators WHERE actor=$1)",actor);e!=nil{return e}
 for _,q:=range []string{"DELETE FROM shutterbud.collaborators WHERE actor=$1","DELETE FROM shutterbud.post_likes WHERE actor=$1","DELETE FROM shutterbud.post_comments WHERE actor=$1","DELETE FROM shutterbud.post_saves WHERE owner=$1","DELETE FROM shutterbud.galleries WHERE owner=$1","DELETE FROM shutterbud.collections WHERE owner=$1"}{if e=execPub(ctx,tx,q,actor);e!=nil{return e}};return nil
}
func applyPublication(ctx context.Context,db *sql.DB,actor string,c pubCommand,config *CanonicalMediaConfig)error{
 if e:=validatePub(c);e!=nil{return e}
 tx,e:=socialTx(ctx,db);if e!=nil{return e};defer tx.Rollback()
 if e=active(ctx,tx,actor);e!=nil{return e}
 raw,_:=json.Marshal(c);digest:=fmt.Sprintf("%x",sha256.Sum256(raw))
 var old string;e=tx.QueryRowContext(ctx,"SELECT digest FROM shutterbud.publication_commands WHERE actor=$1 AND id=$2",actor,c.ID).Scan(&old)
 if e==nil{if old!=digest{return errConflict};return tx.Commit()};if !errors.Is(e,sql.ErrNoRows){return e}
 // Per-actor bounded write rate; ledger remains durable for replay protection.
 var recent int;if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM shutterbud.publication_commands WHERE actor=$1 AND created_at>clock_timestamp()-interval '1 minute'",actor).Scan(&recent);e!=nil{return e};if recent>=120{return errDenied}
 if e=execPub(ctx,tx,"INSERT INTO shutterbud.publication_commands(actor,id,digest) VALUES($1,$2,$3)",actor,c.ID,digest);e!=nil{return e}
 switch c.Action{
 case "create":
  var n int;if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM shutterbud.posts WHERE owner=$1 AND state<>'deleted'",actor).Scan(&n);e!=nil{return e};if n>=500{return errDenied}
  if e=execPub(ctx,tx,"INSERT INTO shutterbud.posts(id,owner) VALUES($1,$2)",c.ID,actor);e==nil{e=metadata(ctx,tx,c,c.ID)}
 case "edit","alt","remove-image","publish","schedule","unschedule","delete","invite","remove-collaborator":
  p,err:=ownerPost(ctx,tx,actor,c.Post,c.Revision);if err!=nil{return err}
  switch c.Action{
  case "edit":if p.State=="scheduled"{return errConflict};e=metadata(ctx,tx,c,c.Post)
  case "alt","remove-image":
   if p.State=="scheduled"||(c.Action=="remove-image"&&p.State!="draft"){return errConflict}
   if c.Action=="alt"{e=changedPub(ctx,tx,"UPDATE shutterbud.post_images SET alt=$3 WHERE post_id=$1 AND slot=$2",c.Post,c.Slot,c.Alt)}else{e=changedPub(ctx,tx,"DELETE FROM shutterbud.post_images WHERE post_id=$1 AND slot=$2",c.Post,c.Slot)}
   if e==nil{e=bump(ctx,tx,c.Post)}
  case "publish","schedule":
   if p.State!="draft"{return errConflict};if e=completeImages(ctx,tx,c.Post,config);e!=nil{return e};var pending bool;if e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM shutterbud.collaborators WHERE post_id=$1 AND state='pending')",c.Post).Scan(&pending);e!=nil{return e};if pending{return errConflict}
   if c.Action=="publish"{e=execPub(ctx,tx,"UPDATE shutterbud.posts SET state='published',published_at=clock_timestamp(),revision=revision+1 WHERE id=$1",c.Post)}else{
    at,err:=time.Parse(time.RFC3339,c.ScheduledAt);if err!=nil||!at.After(time.Now())||at.After(time.Now().Add(90*24*time.Hour)){return ErrInvalid}
    e=execPub(ctx,tx,"UPDATE shutterbud.posts SET state='scheduled',scheduled_at=$2,revision=revision+1 WHERE id=$1",c.Post,at)
   }
  case "unschedule":if p.State!="scheduled"{return errConflict};e=execPub(ctx,tx,"UPDATE shutterbud.posts SET state='draft',scheduled_at=NULL,revision=revision+1 WHERE id=$1",c.Post)
  case "delete":e=deletePost(ctx,tx,c.Post)
  case "invite","remove-collaborator":
   var target string;e=tx.QueryRowContext(ctx,"SELECT subject FROM shutterbud.profiles WHERE handle=$1 AND status<>'deleted'",c.Handle).Scan(&target);if errors.Is(e,sql.ErrNoRows){return errMissing};if e!=nil{return e};if target==actor{return ErrInvalid}
   if c.Action=="invite"{
    if p.State!="draft"{return errConflict};var ok bool;if e=tx.QueryRowContext(ctx,"SELECT shutterbud.can_interact($1,$2) AND shutterbud.can_interact($2,$1)",actor,target).Scan(&ok);e!=nil{return e};if !ok{return errMissing}
    var n int;if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM shutterbud.collaborators WHERE post_id=$1",c.Post).Scan(&n);e!=nil{return e};if n>=5{return errDenied}
    e=execPub(ctx,tx,"INSERT INTO shutterbud.collaborators(post_id,actor,state) VALUES($1,$2,'pending') ON CONFLICT DO NOTHING",c.Post,target)
   }else{e=execPub(ctx,tx,"DELETE FROM shutterbud.collaborators WHERE post_id=$1 AND actor=$2",c.Post,target)}
   if e==nil{e=bump(ctx,tx,c.Post)}
  }
 case "collaborate-caption":
  p,err:=getPost(ctx,tx,c.Post);if err!=nil{return err};var ok bool;if e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM shutterbud.collaborators WHERE post_id=$1 AND actor=$2 AND state='accepted') AND shutterbud.can_interact($2,$3) AND shutterbud.can_interact($3,$2)",c.Post,actor,p.Owner).Scan(&ok);e!=nil{return e};if !ok{return errMissing};if p.State!="draft"||p.Revision!=c.Revision{return errConflict}
  e=execPub(ctx,tx,"UPDATE shutterbud.posts SET caption=$2,revision=revision+1 WHERE id=$1",c.Post,c.Caption)
 case "accept-invite","decline-invite":
  p,err:=getPost(ctx,tx,c.Post);if err!=nil{return err}
  if c.Action=="accept-invite"{
   var invited bool;if e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM shutterbud.collaborators WHERE post_id=$1 AND actor=$2 AND state='pending')",c.Post,actor).Scan(&invited);e!=nil{return e};if !invited{return errMissing};if p.State!="draft"{return errConflict};var ok bool;if e=tx.QueryRowContext(ctx,"SELECT shutterbud.can_interact($1,$2) AND shutterbud.can_interact($2,$1)",actor,p.Owner).Scan(&ok);e!=nil{return e};if !ok{return errMissing}
   e=changedPub(ctx,tx,"UPDATE shutterbud.collaborators SET state='accepted' WHERE post_id=$1 AND actor=$2 AND state='pending'",c.Post,actor)
  }else{e=changedPub(ctx,tx,"DELETE FROM shutterbud.collaborators WHERE post_id=$1 AND actor=$2",c.Post,actor)}
  if e==nil{e=bump(ctx,tx,c.Post)}
 case "like","comment","save","collect":
  if e=publicationAccess(ctx,tx,actor,c.Post,true);e!=nil{return e}
  switch c.Action{
  case "like":e=execPub(ctx,tx,"INSERT INTO shutterbud.post_likes(post_id,actor) VALUES($1,$2) ON CONFLICT DO NOTHING",c.Post,actor)
  case "save":if e=boundedCount(ctx,tx,"SELECT count(*) FROM shutterbud.post_saves WHERE owner=$1",actor,500);e!=nil{return e};e=execPub(ctx,tx,"INSERT INTO shutterbud.post_saves(owner,post_id) VALUES($1,$2) ON CONFLICT DO NOTHING",actor,c.Post)
  case "collect":if e=boundedCount(ctx,tx,"SELECT count(*) FROM shutterbud.collection_posts x JOIN shutterbud.collections c ON c.id=x.collection_id WHERE x.collection_id=$1 AND c.owner=$2",c.Object,100,actor);e!=nil{return e};e=changedPub(ctx,tx,"INSERT INTO shutterbud.collection_posts(collection_id,post_id) SELECT id,$2 FROM shutterbud.collections WHERE id=$1 AND owner=$3 ON CONFLICT DO NOTHING",c.Object,c.Post,actor)
  case "comment":
   if e=boundedCount(ctx,tx,"SELECT count(*) FROM shutterbud.post_comments WHERE actor=$1 AND created_at>clock_timestamp()-interval '1 minute'",actor,10);e!=nil{return e};var repeat bool;if e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM shutterbud.post_comments WHERE actor=$1 AND post_id=$2 AND body=$3 AND created_at>clock_timestamp()-interval '5 minutes')",actor,c.Post,c.Body).Scan(&repeat);e!=nil{return e};if repeat{return errConflict}
   var parent any
   if c.Parent!=""{var ok bool;e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM shutterbud.post_comments WHERE id=$1 AND post_id=$2 AND parent_id IS NULL AND shutterbud.safety_visible('comment',id::text,$3) AND shutterbud.can_interact($3,actor))",c.Parent,c.Post,actor).Scan(&ok);if e!=nil{return e};if !ok{return errMissing};parent=c.Parent}
   var n int;if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM shutterbud.post_comments WHERE post_id=$1",c.Post).Scan(&n);e!=nil{return e};if n>=500{return errDenied}
   e=execPub(ctx,tx,"INSERT INTO shutterbud.post_comments(id,post_id,actor,parent_id,body) VALUES($1,$2,$3,$4,$5)",c.ID,c.Post,actor,parent,c.Body)
  }
 case "unlike":e=execPub(ctx,tx,"DELETE FROM shutterbud.post_likes WHERE post_id=$1 AND actor=$2",c.Post,actor)
 case "unsave":e=execPub(ctx,tx,"DELETE FROM shutterbud.post_saves WHERE post_id=$1 AND owner=$2",c.Post,actor)
 case "uncollect":e=execPub(ctx,tx,"DELETE FROM shutterbud.collection_posts x USING shutterbud.collections c WHERE x.collection_id=c.id AND c.id=$1 AND x.post_id=$2 AND c.owner=$3",c.Object,c.Post,actor)
 case "delete-comment":e=changedPub(ctx,tx,"DELETE FROM shutterbud.post_comments c USING shutterbud.posts p WHERE c.post_id=p.id AND c.id=$1 AND p.id=$2 AND (c.actor=$3 OR p.owner=$3)",c.Object,c.Post,actor)
 case "create-gallery":if e=boundedCount(ctx,tx,"SELECT count(*) FROM shutterbud.galleries WHERE owner=$1",actor,100);e!=nil{return e};e=execPub(ctx,tx,"INSERT INTO shutterbud.galleries(id,owner,kind,title,audience) VALUES($1,$2,$3,$4,$5)",c.ID,actor,c.Kind,c.Title,c.Audience)
 case "delete-gallery":e=changedPub(ctx,tx,"DELETE FROM shutterbud.galleries WHERE id=$1 AND owner=$2",c.Object,actor)
 case "gallery-add":e=changedPub(ctx,tx,"INSERT INTO shutterbud.gallery_posts(gallery_id,post_id,position) SELECT g.id,p.id,$3 FROM shutterbud.galleries g,shutterbud.posts p WHERE g.id=$1 AND p.id=$2 AND g.owner=$4 AND p.owner=$4 AND p.state='published'",c.Object,c.Post,c.Position,actor)
 case "gallery-remove":e=changedPub(ctx,tx,"DELETE FROM shutterbud.gallery_posts x USING shutterbud.galleries g WHERE x.gallery_id=g.id AND g.id=$1 AND x.post_id=$2 AND g.owner=$3",c.Object,c.Post,actor)
 case "create-collection":if e=boundedCount(ctx,tx,"SELECT count(*) FROM shutterbud.collections WHERE owner=$1",actor,100);e!=nil{return e};e=execPub(ctx,tx,"INSERT INTO shutterbud.collections(id,owner,title) VALUES($1,$2,$3)",c.ID,actor,c.Title)
 case "delete-collection":e=changedPub(ctx,tx,"DELETE FROM shutterbud.collections WHERE id=$1 AND owner=$2",c.Object,actor)
 default:return ErrInvalid
 }
 if e!=nil{return e};return tx.Commit()
}
// RunDue is a bounded, transactional local scheduler. A restarted process resumes due rows.
func RunDue(ctx context.Context,db *sql.DB)error{return runDue(ctx,db,nil)}
func(h *Handler) RunDue(ctx context.Context)error{return runDue(ctx,h.db,h.canonical)}
// One transaction per due item, with a savepoint for recoverable failures.
// A broken rendition/provider cannot roll back or starve the entire batch.
// The same privacy/mutation barrier and completeImages canonical verification
// remain mandatory before publication.
func runDue(ctx context.Context,db *sql.DB,config *CanonicalMediaConfig)error{
 var failures error
 for i:=0;i<20;i++{
  found,e:=runDueOne(ctx,db,config)
  if e!=nil{failures=errors.Join(failures,e)}
  if !found||ctx.Err()!=nil{break}
 }
 return failures
}
func runDueOne(ctx context.Context,db *sql.DB,config *CanonicalMediaConfig)(bool,error){
 tx,e:=socialTx(ctx,db);if e!=nil{return false,e};defer tx.Rollback()
 var id string
 e=tx.QueryRowContext(ctx,`SELECT p.id::text FROM shutterbud.posts p JOIN shutterbud.profiles a ON a.subject=p.owner AND a.status='active'
 WHERE p.state='scheduled' AND GREATEST(p.scheduled_at,COALESCE(p.schedule_retry_at,p.scheduled_at))<=clock_timestamp()
 ORDER BY GREATEST(p.scheduled_at,COALESCE(p.schedule_retry_at,p.scheduled_at)),p.id LIMIT 1`).Scan(&id)
 if errors.Is(e,sql.ErrNoRows){return false,nil};if e!=nil{return false,e}
 if e=execPub(ctx,tx,"SAVEPOINT due_publication");e!=nil{return false,e}
 if e=completeImages(ctx,tx,id,config);e!=nil{
  cause:=e
  if e=execPub(ctx,tx,"ROLLBACK TO SAVEPOINT due_publication");e!=nil{return false,errors.Join(cause,e)}
  if e=execPub(ctx,tx,`UPDATE shutterbud.posts SET schedule_attempts=LEAST(schedule_attempts+1,10),
 schedule_retry_at=clock_timestamp()+make_interval(secs=>LEAST(3600,30*(1<<schedule_attempts))) WHERE id=$1 AND state='scheduled'`,id);e!=nil{return false,errors.Join(cause,e)}
  if e=tx.Commit();e!=nil{return false,errors.Join(cause,e)}
  return true,cause
 }
 if e=execPub(ctx,tx,"UPDATE shutterbud.posts SET state='published',published_at=clock_timestamp(),scheduled_at=NULL,revision=revision+1 WHERE id=$1",id);e!=nil{return false,e}
 return true,tx.Commit()
}
func pubError(w http.ResponseWriter,e error){if errors.Is(e,errConflict){deny(w,409);return};socialError(w,e)}
func (h *Handler) postImage(w http.ResponseWriter,r *http.Request,ctx context.Context,actor,id string,slot int){
 if slot<1||slot>10{deny(w,404);return}
 if r.Method=="GET"||r.Method=="HEAD"{
  if h.canonicalFrame(w,r,ctx,actor,"post",id,"",slot,"main"){return}
  var data []byte;e:=h.db.QueryRowContext(ctx,"SELECT i.content FROM shutterbud.post_images i WHERE i.post_id=$1 AND i.slot=$2 AND shutterbud.post_visible(i.post_id,$3)",id,slot,actor).Scan(&data)
  if e!=nil{dbError(w,e);return};w.Header().Set("Content-Type","image/png");w.WriteHeader(200);if r.Method=="GET"{_,_=w.Write(data)};return
 }
 if r.Method!="PUT"{deny(w,405);return}
 revision,e:=strconv.ParseInt(r.Header.Get("If-Match"),10,64);if e!=nil||revision<1{deny(w,400);return}
 if e=h.scanIncoming(ctx,r);e!=nil{pubError(w,e);return}
 var original string;data,e:=normalizeOriginalImage(r,&original);if e!=nil{deny(w,400);return}
 tx,e:=socialTx(ctx,h.db);if e!=nil{dbError(w,e);return};defer tx.Rollback()
 if e=active(ctx,tx,actor);e!=nil{pubError(w,e);return}
 p,e:=getPost(ctx,tx,id);if e!=nil{pubError(w,e);return};if p.Owner!=actor{deny(w,404);return};if p.State!="draft"{deny(w,409);return}
 var same bool
 e=tx.QueryRowContext(ctx,"SELECT content=$3 AND COALESCE(original_sha256=$4,true) FROM shutterbud.post_images WHERE post_id=$1 AND slot=$2",id,slot,data,original).Scan(&same)
 if e==nil{if !same{deny(w,409);return};if e=tx.Commit();e!=nil{dbError(w,e);return};reply(w,200,map[string]bool{"updated":true});return}
 if !errors.Is(e,sql.ErrNoRows){dbError(w,e);return};if p.Revision!=revision{deny(w,409);return}
 var used int64;if e=tx.QueryRowContext(ctx,"SELECT COALESCE(sum(octet_length(i.content)),0) FROM shutterbud.post_images i JOIN shutterbud.posts p ON p.id=i.post_id WHERE p.owner=$1",actor).Scan(&used);e!=nil{dbError(w,e);return};if used+int64(len(data))>104857600{deny(w,403);return}
 if e=execPub(ctx,tx,"INSERT INTO shutterbud.post_images(post_id,slot,content,original_sha256,normalized_sha256) VALUES($1,$2,$3,$4,$5)",id,slot,data,original,digestVisual(data));e!=nil{dbError(w,e);return}
 if e=bump(ctx,tx,id);e!=nil{dbError(w,e);return};if e=tx.Commit();e!=nil{dbError(w,e);return};reply(w,200,map[string]bool{"updated":true})
}
