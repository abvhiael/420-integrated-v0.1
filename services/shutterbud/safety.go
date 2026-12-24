package shutterbud
import(
 "context"
 "database/sql"
 "encoding/json"
 "net/http"
 "strings"
)
const safetyPath="/api/v1/safety"
type safetyCommand struct{Action,ID,Kind,Target,Reason,Detail,Decision,CanonicalID string;Revision int64;Sensitive bool}
func safetyKind(k string)bool{return drEnum(k,"account","post","visual","live","comment")}
func safetyReady(ctx context.Context,db *sql.DB)error{
 for _,t:=range []string{"safety_authority","safety_adults","safety_identity","safety_cases","safety_restrictions","safety_disputes","safety_audit"}{
  var r,i,u,d,tr bool;e:=db.QueryRowContext(ctx,"SELECT has_table_privilege(current_user,$1,'SELECT'),has_table_privilege(current_user,$1,'INSERT'),has_table_privilege(current_user,$1,'UPDATE'),has_table_privilege(current_user,$1,'DELETE'),has_table_privilege(current_user,$1,'TRUNCATE')","shutterbud."+t).Scan(&r,&i,&u,&d,&tr)
  independent:=drEnum(t,"safety_authority","safety_adults","safety_identity")
  if e!=nil{return e};if !r||tr||d||u||i==independent{return ErrInvalid}
  if independent{var writable bool;if e=db.QueryRowContext(ctx,"SELECT has_any_column_privilege(current_user,$1,'UPDATE,INSERT')","shutterbud."+t).Scan(&writable);e!=nil{return e};if writable{return ErrInvalid}}
 }
 for t,cols:=range map[string][]string{"safety_cases":{"id","reporter","subject","kind","target","reason","created_at"},"safety_restrictions":{"kind","target"},"safety_disputes":{"case_id","canonical_id","linked_at"},"safety_audit":{"id","case_id","actor","action","revision","at"}}{for _,c:=range cols{var ok bool;if e:=db.QueryRowContext(ctx,"SELECT has_column_privilege(current_user,$1,$2,'UPDATE')","shutterbud."+t,c).Scan(&ok);e!=nil{return e};if ok{return ErrInvalid}}};return nil
}
type safetyCase struct{ID,Reporter,Subject,Kind,Target,Reason,State,Reviewer string;Revision int64}
func safetyGet(ctx context.Context,db canonicalDB,id string)(safetyCase,error){
 var c safetyCase;e:=db.QueryRowContext(ctx,"SELECT id::text,reporter,subject,kind,target,reason,state,COALESCE(reviewer,''),revision FROM shutterbud.safety_cases WHERE id=$1",id).Scan(&c.ID,&c.Reporter,&c.Subject,&c.Kind,&c.Target,&c.Reason,&c.State,&c.Reviewer,&c.Revision);return c,e
}
func safetyAuthority(ctx context.Context,db canonicalDB,a,k string)bool{var ok bool;return db.QueryRowContext(ctx,"SELECT shutterbud.safety_scope($1,$2)",a,k).Scan(&ok)==nil&&ok}
func safetyTarget(ctx context.Context,db canonicalDB,kind,target,actor string,ownerOnly bool)(string,string,error){
 var subject,id string;var q string
 switch kind{
 case "account":if !handleRE.MatchString(target){return "","",ErrInvalid};q="SELECT subject,subject FROM shutterbud.profiles WHERE handle=$1 AND status='active' AND shutterbud.can_view(subject,$2)"
 case "post":q="SELECT owner,id::text FROM shutterbud.posts WHERE id=$1 AND state='published' AND shutterbud.post_visible(id,$2)"
 case "visual":q="SELECT owner,id::text FROM shutterbud.visuals WHERE id=$1 AND shutterbud.visual_live(id,$2)"
 case "live":q="SELECT host,id::text FROM shutterbud.live_rooms WHERE id=$1 AND shutterbud.live_visible(id,$2)"
 case "comment":q="SELECT c.actor,c.id::text FROM shutterbud.post_comments c JOIN shutterbud.posts p ON p.id=c.post_id WHERE c.id=$1 AND p.state='published' AND shutterbud.post_visible(p.id,$2) AND NOT shutterbud.blocked(c.actor,$2) AND NOT shutterbud.blocked(c.actor,p.owner) AND NOT shutterbud.safety_hidden('account',c.actor) AND shutterbud.safety_visible('comment',c.id::text,$2) AND (c.parent_id IS NULL OR shutterbud.safety_visible('comment',c.parent_id::text,$2))"
 default:return "","",ErrInvalid
 }
 if kind!="account"&&!subjectRE.MatchString(target){return "","",ErrInvalid}
 if ownerOnly{switch kind{case "post":q="SELECT owner,id::text FROM shutterbud.posts WHERE id=$1 AND owner=$2 AND state<>'deleted'";case "visual":q="SELECT owner,id::text FROM shutterbud.visuals WHERE id=$1 AND owner=$2 AND state<>'deleted'";case "live":q="SELECT host,id::text FROM shutterbud.live_rooms WHERE id=$1 AND host=$2";case "account","comment":return "","",ErrInvalid}}
 e:=db.QueryRowContext(ctx,q,target,actor).Scan(&subject,&id);return subject,id,e
}
func safetyAudit(ctx context.Context,tx *sql.Tx,id,actor,action string,rev int64)error{return execPub(ctx,tx,"INSERT INTO shutterbud.safety_audit(case_id,actor,action,revision) VALUES($1,$2,$3,$4)",id,actor,action,rev)}
func(h *Handler) safetyWrite(ctx context.Context,actor string,in safetyCommand)error{
 if !subjectRE.MatchString(in.ID){return ErrInvalid}
 tx,e:=socialTx(ctx,h.db);if e!=nil{return e};defer tx.Rollback()
 if e=active(ctx,tx,actor);e!=nil{return e}
 if in.Action=="report"{
  if !safetyKind(in.Kind)||!drEnum(in.Reason,"harassment","spam","impersonation","copyright","unsafe","age","advertising","other")||!textOK(in.Detail,1000,true){return ErrInvalid}
  var hidden bool;if e=tx.QueryRowContext(ctx,"SELECT shutterbud.safety_hidden('account',$1)",actor).Scan(&hidden);e!=nil||hidden{return errDenied}
  if e=boundedCount(ctx,tx,"SELECT count(*) FROM shutterbud.safety_cases WHERE reporter=$1 AND created_at>clock_timestamp()-interval '24 hours'",actor,20);e!=nil{return e}
  subject,target,e:=safetyTarget(ctx,tx,in.Kind,in.Target,actor,false);if e!=nil{return e};if subject==actor{return ErrInvalid}
  if e=execPub(ctx,tx,"INSERT INTO shutterbud.safety_cases(id,reporter,subject,kind,target,reason,detail) VALUES($1,$2,$3,$4,$5,$6,$7)",in.ID,actor,subject,in.Kind,target,in.Reason,in.Detail);e!=nil{return e}
  if e=safetyAudit(ctx,tx,in.ID,actor,"report",1);e!=nil{return e};return tx.Commit()
 }
 c,e:=safetyGet(ctx,tx,in.ID);if e!=nil{return e};if c.Subject!=actor&&!safetyAuthority(ctx,tx,actor,c.Kind){return errDenied};if c.Revision!=in.Revision{return errConflict}
 if in.Action=="appeal"{
  if c.Subject!=actor||c.State!="hidden"||!studioText(in.Detail,1000,false){return errDenied}
  if e=changedPub(ctx,tx,"UPDATE shutterbud.safety_cases SET state='appealed',appeal=$2,revision=revision+1,updated_at=clock_timestamp() WHERE id=$1 AND updated_at>clock_timestamp()-interval '30 days'",c.ID,in.Detail);e!=nil{return e}
 }else{
  if !safetyAuthority(ctx,tx,actor,c.Kind)||actor==c.Subject||actor==c.Reporter||!studioText(in.Decision,500,false){return errDenied}
  next:=""
  switch in.Action{
  case "hide":if c.State!="open"{return errConflict};next="hidden"
  case "dismiss":if c.State!="open"{return errConflict};next="dismissed"
  case "uphold","restore":if c.State!="appealed"||c.Reviewer==actor{return errDenied};if in.Action=="uphold"{next="upheld"}else{next="restored"}
  default:return ErrInvalid
  }
  if e=execPub(ctx,tx,"UPDATE shutterbud.safety_cases SET state=$2,reviewer=$3,decision=$4,revision=revision+1,updated_at=clock_timestamp() WHERE id=$1",c.ID,next,actor,in.Decision);e!=nil{return e}
  if in.Action=="hide"{
   if e=execPub(ctx,tx,"INSERT INTO shutterbud.safety_restrictions(kind,target,hidden) VALUES($1,$2,true) ON CONFLICT(kind,target) DO UPDATE SET hidden=true,revision=shutterbud.safety_restrictions.revision+1",c.Kind,c.Target);e!=nil{return e}
   if c.Reason=="age"&&c.Kind!="account"{if e=execPub(ctx,tx,"UPDATE shutterbud.safety_restrictions SET sensitive=true WHERE kind=$1 AND target=$2",c.Kind,c.Target);e!=nil{return e}}
   if c.Kind=="account"{
    if e=execPub(ctx,tx,"UPDATE shutterbud.sponsored_opt_in SET enabled=false,revision=revision+1 WHERE subject=$1",c.Subject);e!=nil{return e}
    if e=execPub(ctx,tx,"UPDATE shutterbud.sponsored_observations SET cancelled=true WHERE subject=$1 AND NOT cancelled",c.Subject);e!=nil{return e}
   }
  }
  if in.Action=="restore"{if e=execPub(ctx,tx,"UPDATE shutterbud.safety_restrictions SET hidden=EXISTS(SELECT 1 FROM shutterbud.safety_cases WHERE kind=$1 AND target=$2 AND state IN ('hidden','appealed','upheld')),revision=revision+1 WHERE kind=$1 AND target=$2",c.Kind,c.Target);e!=nil{return e}}
 }
 if e=safetyAudit(ctx,tx,c.ID,actor,in.Action,c.Revision+1);e!=nil{return e};return tx.Commit()
}
func(h *Handler) safetyLabel(ctx context.Context,actor string,in safetyCommand)error{
 if !drEnum(in.Kind,"post","visual","live")||!subjectRE.MatchString(in.Target)||!in.Sensitive{return ErrInvalid}
 tx,e:=socialTx(ctx,h.db);if e!=nil{return e};defer tx.Rollback();if e=active(ctx,tx,actor);e!=nil{return e}
 if _,_,e=safetyTarget(ctx,tx,in.Kind,in.Target,actor,true);e!=nil{return e};var hidden bool;if e=tx.QueryRowContext(ctx,"SELECT shutterbud.safety_hidden('account',$1)",actor).Scan(&hidden);e!=nil||hidden{return errDenied}
 // A creator may add an age restriction but cannot remove a moderation label.
 if e=execPub(ctx,tx,"INSERT INTO shutterbud.safety_restrictions(kind,target,sensitive) VALUES($1,$2,true) ON CONFLICT(kind,target) DO UPDATE SET sensitive=true,revision=shutterbud.safety_restrictions.revision+1",in.Kind,in.Target);e!=nil{return e};return tx.Commit()
}
const safetyCasesSQL="SELECT COALESCE(jsonb_agg(v ORDER BY updated DESC),'[]'::jsonb) FROM(SELECT updated_at updated,jsonb_build_object('id',id,'kind',kind,'reason',reason,'state',state,'revision',revision,'decision',CASE WHEN subject=$1 THEN decision ELSE '' END,'owned',subject=$1,'reported',reporter=$1,'target',CASE WHEN subject=$1 THEN target ELSE '' END,'formalDispute',EXISTS(SELECT 1 FROM shutterbud.safety_disputes d WHERE d.case_id=id)) v FROM shutterbud.safety_cases WHERE subject=$1 OR reporter=$1 ORDER BY updated_at DESC LIMIT 100) x"
const safetyQueueSQL="SELECT COALESCE(jsonb_agg(v ORDER BY created),'[]'::jsonb) FROM(SELECT created_at created,jsonb_build_object('id',id,'kind',kind,'target',target,'reason',reason,'state',state,'detail',detail,'appeal',appeal,'decision',decision,'revision',revision,'canResolve',COALESCE(reviewer,'')<>$1,'duplicateDisplayName',CASE WHEN reason='impersonation' THEN EXISTS(SELECT 1 FROM shutterbud.profiles a JOIN shutterbud.profiles b ON lower(trim(a.display_name))=lower(trim(b.display_name)) AND a.subject<>b.subject WHERE a.subject=safety_cases.subject AND b.status='active' AND length(trim(a.display_name))>0) ELSE false END) v FROM shutterbud.safety_cases WHERE state IN ('open','appealed') AND subject<>$1 AND reporter<>$1 AND shutterbud.safety_scope($1,kind) ORDER BY created_at LIMIT 100) x"
func(h *Handler) serveSafety(w http.ResponseWriter,r *http.Request,ctx context.Context,actor string){
 if r.URL.RawQuery!=""{deny(w,400);return};if e:=active(ctx,h.db,actor);e!=nil{pubError(w,e);return}
 path:=strings.TrimPrefix(r.URL.Path,safetyPath)
 switch{
 case path==""&&r.Method=="GET":
  cases,e:=readJSON(ctx,h.db,safetyCasesSQL,actor);if e!=nil{dbError(w,e);return};var entries []map[string]any;if json.Unmarshal(cases,&entries)!=nil{deny(w,503);return};for _,entry:=range entries{if id,ok:=entry["id"].(string);ok{entry["originObject"]=safetyObject(id)}}
  var scope string;var adult bool;e=h.db.QueryRowContext(ctx,"SELECT COALESCE((SELECT scope FROM shutterbud.safety_authority WHERE subject=$1 AND enabled AND expires_at>clock_timestamp() AND NOT shutterbud.safety_hidden('account',subject)),''),EXISTS(SELECT 1 FROM shutterbud.safety_adults WHERE subject=$1 AND NOT revoked AND approved_until>clock_timestamp())",actor).Scan(&scope,&adult);if e!=nil{dbError(w,e);return}
  reply(w,200,map[string]any{"cases":entries,"scope":scope,"adultVerified":adult,"canonicalAvailable":h.safety!=nil});return
 case strings.HasPrefix(path,"/evidence/")&&r.Method=="GET":
  id:=strings.TrimPrefix(path,"/evidence/");if !subjectRE.MatchString(id){deny(w,400);return};c,e:=safetyGet(ctx,h.db,id);if e!=nil{dbError(w,e);return};if !safetyAuthority(ctx,h.db,actor,c.Kind)||actor==c.Subject||actor==c.Reporter||!drEnum(c.State,"open","appealed"){deny(w,404);return};var q string;switch c.Kind{case "post":q="SELECT jsonb_build_object('caption',caption,'state',state,'sponsorship',sponsorship) FROM shutterbud.posts WHERE id=$1 AND state<>'deleted'";case "visual":q="SELECT jsonb_build_object('caption',caption,'state',state,'sponsorship',sponsorship) FROM shutterbud.visuals WHERE id=$1 AND state<>'deleted'";case "live":q="SELECT jsonb_build_object('title',title,'state',state) FROM shutterbud.live_rooms WHERE id=$1";case "account":q="SELECT jsonb_build_object('handle',handle,'displayName',display_name,'bio',bio) FROM shutterbud.profiles WHERE subject=$1 AND status<>'deleted'";case "comment":q="SELECT jsonb_build_object('body',body) FROM shutterbud.post_comments WHERE id=$1";default:deny(w,404);return};data,e:=readJSON(ctx,h.db,q,c.Target);if e!=nil{dbError(w,e);return};if !safetyAuthority(ctx,h.db,actor,c.Kind){deny(w,404);return};reply(w,200,data);return
 case path=="/queue"&&r.Method=="GET":
  if !safetyAuthority(ctx,h.db,actor,"post")&&!safetyAuthority(ctx,h.db,actor,"account"){deny(w,403);return}
  data,e:=readJSON(ctx,h.db,safetyQueueSQL,actor);if e!=nil{dbError(w,e);return};reply(w,200,data);return
 case path=="/commands"&&r.Method=="POST":
  var in safetyCommand;if !strict(w,r,&in){deny(w,400);return};var e error
  switch in.Action{case "label-sensitive":e=h.safetyLabel(ctx,actor,in);case "link-dispute":e=h.safetyLink(ctx,actor,in);default:e=h.safetyWrite(ctx,actor,in)}
  if e!=nil{pubError(w,e);return};reply(w,200,map[string]bool{"updated":true});return
 case strings.HasPrefix(path,"/trust/")&&r.Method=="GET":
  h.serveSafetyTrust(w,ctx,actor,strings.TrimPrefix(path,"/trust/"));return
 case strings.HasPrefix(path,"/dispute/")&&r.Method=="GET":
  h.serveSafetyDispute(w,ctx,actor,strings.TrimPrefix(path,"/dispute/"));return
 default:deny(w,405)
 }
}
func safetyLifecycle(ctx context.Context,tx *sql.Tx,actor string)error{
 // Remove user-provided evidence/appeal text, not the minimal durable decision.
 if e:=execPub(ctx,tx,"UPDATE shutterbud.safety_cases SET detail=CASE WHEN reporter=$1 THEN '' ELSE detail END,appeal=CASE WHEN subject=$1 THEN '' ELSE appeal END WHERE reporter=$1 OR subject=$1",actor);e!=nil{return e};return execPub(ctx,tx,"SELECT shutterbud.safety_delete_private($1)",actor)
}
func(h *Handler) PurgeSafety(ctx context.Context)error{
 // Minimize narrative retention after resolution or after the evidence window.
 // Durable tombstones retain only scoped IDs, reasons and decisions for accountability.
 _,e:=h.db.ExecContext(ctx,"UPDATE shutterbud.safety_cases SET detail='',appeal='',decision='' WHERE id IN(SELECT id FROM shutterbud.safety_cases WHERE updated_at<clock_timestamp()-interval '180 days' AND (detail<>'' OR appeal<>'' OR decision<>'') LIMIT 500)")
 if e!=nil{return e};_,e=h.db.ExecContext(ctx,"SELECT shutterbud.safety_prune()");return e
}
