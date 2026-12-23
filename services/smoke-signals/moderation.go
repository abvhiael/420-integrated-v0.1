package smokesignals

import (
 "context"
 "crypto/sha256"
 "database/sql"
 _ "embed"
 "encoding/hex"
 "encoding/json"
 "errors"
 "net/http"
 "strings"
 "time"
)
//go:embed moderation.sql
var moderationSchema string
type SafetyCommand struct{Action,Case,Kind,Target,Reason,Statement,Decision string; Hours int}
type SafetyCase struct{ID,Kind,Target,Reason,State,Decision,Result string; CreatedAt time.Time}
type safetyEvidence struct{Kind,Digest,Body string}
func safetyReason(v string)bool{switch v{case "spam","harassment","impersonation","engagement-abuse","copyright","unlawful","age","advertising","other":return true};return false}
func safetyRole(ctx context.Context,tx *sql.Tx,actor string)(string,error){
 var role string
 e:=tx.QueryRowContext(ctx,`SELECT s.role FROM smoke_signals.safety_staff s JOIN smoke_signals.profiles p ON p.subject=s.subject WHERE s.subject=$1 AND s.expires_at>clock_timestamp() AND p.status='active' AND NOT smoke_signals.safety_restricted(s.subject)`,actor).Scan(&role)
 if errors.Is(e,sql.ErrNoRows){return "",nil};return role,e
}
func safetyTarget(ctx context.Context,tx *sql.Tx,actor,kind,id string)(string,string,error){
 var subject,body string;var e error
 switch kind{
 case "publication":
  if !uuidRE.MatchString(id){return "","",ErrSignalInput}
  e=tx.QueryRowContext(ctx,`SELECT author,array_to_json(parts)::text FROM smoke_signals.publications WHERE id=$1 AND smoke_signals.can_view_published(id,$2)`,id,actor).Scan(&subject,&body)
 case "account":
  if !handleRE.MatchString(id){return "","",ErrSignalInput}
  e=tx.QueryRowContext(ctx,`SELECT subject,json_build_object('handle',handle,'displayName',display_name,'bio',bio)::text FROM smoke_signals.profiles WHERE handle=$1 AND smoke_signals.can_view_profile(subject,$2)`,id,actor).Scan(&subject,&body)
 case "community","entry":
  if !uuidRE.MatchString(id){return "","",ErrSignalInput}
  if kind=="community"{e=tx.QueryRowContext(ctx,`SELECT c.owner,json_build_object('name',c.name,'rules',c.rules)::text FROM smoke_signals.communities c JOIN smoke_signals.profiles o ON o.subject=c.owner LEFT JOIN smoke_signals.community_members m ON m.community=c.id AND m.subject=$2 WHERE c.id=$1 AND o.status='active' AND NOT smoke_signals.is_blocked(c.owner,$2) AND COALESCE(m.state,'')<>'banned' AND (c.visibility='public' OR m.state='active') AND smoke_signals.safety_visible('community',c.id::text,$2)`,id,actor).Scan(&subject,&body)
  }else{e=tx.QueryRowContext(ctx,`SELECT p.author,p.body FROM smoke_signals.community_entries p JOIN smoke_signals.communities c ON c.id=p.community JOIN smoke_signals.profiles o ON o.subject=c.owner JOIN smoke_signals.profiles a ON a.subject=p.author LEFT JOIN smoke_signals.community_members m ON m.community=c.id AND m.subject=$2 WHERE p.id=$1 AND NOT p.hidden AND o.status='active' AND a.status='active' AND NOT smoke_signals.is_blocked(p.author,$2) AND NOT smoke_signals.is_blocked(c.owner,$2) AND COALESCE(m.state,'')<>'banned' AND (c.visibility='public' OR m.state='active') AND smoke_signals.safety_visible('community',c.id::text,$2) AND smoke_signals.safety_visible('entry',p.id::text,$2)`,id,actor).Scan(&subject,&body)}
 default:return "","",ErrSignalInput
 }
 if errors.Is(e,sql.ErrNoRows){return "","",ErrSignalForbidden};return subject,body,e
}
func recordSafetyAudit(ctx context.Context,tx *sql.Tx,id,actor,action string)error{
 key,e:=newSignalID();if e!=nil{return e};_,e=tx.ExecContext(ctx,"INSERT INTO smoke_signals.safety_audit(id,case_id,actor,action) VALUES($1,$2,$3,$4)",key,id,actor,action);return e
}
func putSafetyEvidence(ctx context.Context,tx *sql.Tx,id,kind,statement,snapshot string)error{
 raw,e:=json.Marshal(map[string]string{"statement":statement,"snapshot":snapshot});if e!=nil||len(raw)>32768{return ErrSignalInput};sum:=sha256.Sum256(raw)
 _,e=tx.ExecContext(ctx,"INSERT INTO smoke_signals.safety_evidence(case_id,kind,digest,body) VALUES($1,$2,$3,$4)",id,kind,hex.EncodeToString(sum[:]),string(raw));return e
}
func(h *Handler) applySafety(ctx context.Context,actor string,in SafetyCommand)(string,error){
 if !subjectRE.MatchString(actor)||!cleanText(in.Statement,2000,true){return "",ErrSignalInput}
 tx,e:=h.db.BeginTx(ctx,nil);if e!=nil{return "",e};defer tx.Rollback()
 if e=socialLock(ctx,tx);e!=nil{return "",e}
 var status string;if e=tx.QueryRowContext(ctx,"SELECT status FROM smoke_signals.profiles WHERE subject=$1",actor).Scan(&status);e!=nil||status=="deleted"{return "",ErrSignalForbidden}
 role,e:=safetyRole(ctx,tx,actor);if e!=nil{return "",e}
 if in.Action=="report"{
  if status!="active"||in.Case!=""||!safetyReason(in.Reason)||strings.TrimSpace(in.Statement)==""||in.Decision!=""||in.Hours!=0{return "",ErrSignalInput}
  subject,snapshot,e:=safetyTarget(ctx,tx,actor,in.Kind,in.Target);if e!=nil{return "",e};if subject==actor{return "",ErrSignalForbidden}
  target:=in.Target;if in.Kind=="account"{target=subject}
  var count int;if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM smoke_signals.safety_cases WHERE reporter=$1 AND created_at>clock_timestamp()-interval '1 day'",actor).Scan(&count);e!=nil||count>=10{return "",ErrSignalForbidden}
  id,e:=newSignalID();if e!=nil{return "",e}
  _,e=tx.ExecContext(ctx,`INSERT INTO smoke_signals.safety_cases(id,reporter,target_kind,target_id,target_subject,reason) VALUES($1,$2,$3,$4,$5,$6)`,id,actor,in.Kind,target,subject,in.Reason);if e!=nil{return "",e}
  if e=putSafetyEvidence(ctx,tx,id,"report",in.Statement,snapshot);e!=nil{return "",e}
  if e=recordSafetyAudit(ctx,tx,id,actor,"report");e!=nil{return "",e};return id,tx.Commit()
 }
 if !uuidRE.MatchString(in.Case)||in.Kind!=""||in.Target!=""||in.Reason!=""{return "",ErrSignalInput}
 var reporter,targetSubject,kind,target,state,assigned,decider,decision string;var appealOpen bool
 e=tx.QueryRowContext(ctx,`SELECT reporter,target_subject,target_kind,target_id,state,COALESCE(assigned,''),COALESCE(decision_by,''),decision,changed_at>clock_timestamp()-interval '30 days' FROM smoke_signals.safety_cases WHERE id=$1 FOR UPDATE`,in.Case).Scan(&reporter,&targetSubject,&kind,&target,&state,&assigned,&decider,&decision,&appealOpen)
 if errors.Is(e,sql.ErrNoRows){return "",ErrSignalForbidden};if e!=nil{return "",e}
 staff:=actor!=reporter&&actor!=targetSubject
 switch in.Action{
 case "assign":
  if role!="moderator"||!staff||state!="open"||in.Decision!=""||in.Hours!=0{return "",ErrSignalForbidden}
  _,e=tx.ExecContext(ctx,"UPDATE smoke_signals.safety_cases SET assigned=$2,state='review',changed_at=clock_timestamp() WHERE id=$1",in.Case,actor)
 case "decide","emergency":
  emergency:=in.Action=="emergency"
  if !staff||(!emergency&&(role!="moderator"||assigned!=actor||state!="review"))||(emergency&&(role!="emergency"||state!="open"&&state!="review"||in.Decision!="hide"||in.Hours<1||in.Hours>24)){return "",ErrSignalForbidden}
  if strings.TrimSpace(in.Statement)==""{return "",ErrSignalInput}
  if e=putSafetyEvidence(ctx,tx,in.Case,"decision",in.Statement,"");e!=nil{return "",e}
  k,t:=kind,target;var expiry any
  switch in.Decision{
  case "dismiss":if in.Hours!=0{return "",ErrSignalInput}
  case "hide","warn","adult":if kind=="account"||in.Decision=="adult"&&kind!="publication"||in.Decision=="warn"&&kind!="publication"||in.Hours<0||in.Hours>720{return "",ErrSignalInput}
  case "restrict","suspend":k,t="account",targetSubject;if in.Decision=="restrict"&&(in.Hours<1||in.Hours>720)||in.Decision=="suspend"&&in.Hours!=0{return "",ErrSignalInput}
  default:return "",ErrSignalInput
  }
  if in.Decision!="dismiss"{
   if in.Hours>0{var until time.Time;if e=tx.QueryRowContext(ctx,"SELECT clock_timestamp()+make_interval(hours=>$1)",in.Hours).Scan(&until);e!=nil{return "",e};expiry=until}
   _,e=tx.ExecContext(ctx,`INSERT INTO smoke_signals.safety_actions(case_id,kind,target_kind,target_id,expires_at) VALUES($1,$2,$3,$4,$5)`,in.Case,in.Decision,k,t,expiry);if e!=nil{return "",e}
  }
  _,e=tx.ExecContext(ctx,"UPDATE smoke_signals.safety_cases SET state='decided',decision=$2,decision_by=$3,changed_at=clock_timestamp() WHERE id=$1",in.Case,in.Decision,actor)
 case "appeal":
  if state!="decided"||!appealOpen||actor!=targetSubject&&actor!=reporter||in.Hours!=0||in.Decision!=""||strings.TrimSpace(in.Statement)==""{return "",ErrSignalForbidden}
  if e=putSafetyEvidence(ctx,tx,in.Case,"appeal",in.Statement,"");e!=nil{return "",e}
  _,e=tx.ExecContext(ctx,"UPDATE smoke_signals.safety_cases SET state='appealed',appeal_by=$2,changed_at=clock_timestamp() WHERE id=$1",in.Case,actor)
 case "resolve":
  if role!="appeal"||!staff||actor==decider||actor==assigned||state!="appealed"||in.Hours!=0||(in.Decision!="uphold"&&in.Decision!="reverse"){return "",ErrSignalForbidden}
  if strings.TrimSpace(in.Statement)==""{return "",ErrSignalInput}
  if e=putSafetyEvidence(ctx,tx,in.Case,"resolution",in.Statement,"");e!=nil{return "",e}
  if in.Decision=="reverse"{if _,e=tx.ExecContext(ctx,"UPDATE smoke_signals.safety_actions SET lifted=true WHERE case_id=$1",in.Case);e!=nil{return "",e}}
  _,e=tx.ExecContext(ctx,"UPDATE smoke_signals.safety_cases SET state='resolved',appeal_result=$2,changed_at=clock_timestamp() WHERE id=$1",in.Case,in.Decision)
 default:return "",ErrSignalInput
 }
 if e!=nil{return "",e};if e=recordSafetyAudit(ctx,tx,in.Case,actor,in.Action);e!=nil{return "",e};return in.Case,tx.Commit()
}
func(h *Handler) safetyCases(ctx context.Context,actor string)([]SafetyCase,error){
 tx,e:=h.db.BeginTx(ctx,&sql.TxOptions{ReadOnly:true});if e!=nil{return nil,e};defer tx.Rollback()
 var active bool;if e=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM smoke_signals.profiles WHERE subject=$1 AND status<>'deleted')",actor).Scan(&active);e!=nil||!active{return nil,ErrSignalForbidden}
 role,e:=safetyRole(ctx,tx,actor);if e!=nil{return nil,e}
 rows,e:=tx.QueryContext(ctx,`SELECT id::text,target_kind,CASE WHEN target_kind='account' THEN '' ELSE target_id END,reason,state,decision,appeal_result,created_at FROM smoke_signals.safety_cases WHERE reporter=$1 OR target_subject=$1 OR ($2='moderator' AND (state='open' OR assigned=$1)) OR ($2='emergency' AND state IN ('open','review')) OR ($2='appeal' AND state='appealed') ORDER BY created_at DESC LIMIT 100`,actor,role);if e!=nil{return nil,e};defer rows.Close()
 out:=[]SafetyCase{};for rows.Next(){var x SafetyCase;if e=rows.Scan(&x.ID,&x.Kind,&x.Target,&x.Reason,&x.State,&x.Decision,&x.Result,&x.CreatedAt);e!=nil{return nil,e};out=append(out,x)};return out,rows.Err()
}
func(h *Handler) safetyReadEvidence(ctx context.Context,actor,id string)([]safetyEvidence,error){
 tx,e:=h.db.BeginTx(ctx,nil);if e!=nil{return nil,e};defer tx.Rollback();if e=socialLock(ctx,tx);e!=nil{return nil,e}
 role,e:=safetyRole(ctx,tx,actor);if e!=nil{return nil,e}
 var ok bool;e=tx.QueryRowContext(ctx,`SELECT EXISTS(SELECT 1 FROM smoke_signals.safety_cases WHERE id=$1 AND reporter<>$2 AND target_subject<>$2 AND (($3='moderator' AND assigned=$2 AND state IN ('review','decided')) OR ($3='emergency' AND state IN ('open','review')) OR ($3='appeal' AND state='appealed' AND decision_by<>$2 AND COALESCE(assigned,'')<>$2)))`,id,actor,role).Scan(&ok);if e!=nil||!ok{return nil,ErrSignalForbidden}
 rows,e:=tx.QueryContext(ctx,"SELECT kind,digest,body FROM smoke_signals.safety_evidence WHERE case_id=$1 AND body<>'' ORDER BY kind",id);if e!=nil{return nil,e};out:=[]safetyEvidence{}
 for rows.Next(){var x safetyEvidence;if e=rows.Scan(&x.Kind,&x.Digest,&x.Body);e!=nil{rows.Close();return nil,e};sum:=sha256.Sum256([]byte(x.Body));if hex.EncodeToString(sum[:])!=x.Digest{rows.Close();return nil,ErrSignalForbidden};out=append(out,x)}
 e=rows.Err();rows.Close();if e!=nil{return nil,e};if e=recordSafetyAudit(ctx,tx,id,actor,"evidence-read");e!=nil{return nil,e};return out,tx.Commit()
}
func(h *Handler) serveSafety(w http.ResponseWriter,r *http.Request,path string){
 if r.URL.RawQuery!=""{deny(w,400);return}
 ctx,cancel:=context.WithTimeout(r.Context(),8*time.Second);defer cancel()
 actor,e:=h.auth.Current(ctx,r);if e!=nil||!subjectRE.MatchString(actor){deny(w,401);return}
 if r.Method=="GET"&&strings.HasPrefix(path,"safety/context/"){id:=strings.TrimPrefix(path,"safety/context/");if !uuidRE.MatchString(id){deny(w,404);return};v,e:=h.safetyAuthorityContext(ctx,actor,id);if e!=nil{signalError(w,e);return};reply(w,200,v);return}
 if r.Method=="GET"&&path=="safety/export"{v,e:=h.safetyExport(ctx,actor);if e!=nil{signalError(w,e);return};reply(w,200,v);return}
 if r.Method=="GET"&&path=="safety/metrics"{v,e:=h.safetyMetrics(ctx,actor);if e!=nil{signalError(w,e);return};reply(w,200,v);return}
 if r.Method=="GET"&&path=="safety/abuse"{v,e:=h.safetyAbuse(ctx,actor);if e!=nil{signalError(w,e);return};reply(w,200,v);return}
 if r.Method=="GET"&&path=="safety"{v,e:=h.safetyCases(ctx,actor);if e!=nil{signalError(w,e);return};reply(w,200,v);return}
 if r.Method=="GET"&&strings.HasPrefix(path,"safety/evidence/"){id:=strings.TrimPrefix(path,"safety/evidence/");if !uuidRE.MatchString(id){deny(w,404);return};v,e:=h.safetyReadEvidence(ctx,actor,id);if e!=nil{signalError(w,e);return};reply(w,200,v);return}
 if r.Method!="POST"||path!="safety"||r.Header.Get("Origin")!=Origin{deny(w,405);return}
 var in SafetyCommand;if !strict(r,&in){deny(w,400);return};id,e:=h.applySafety(ctx,actor,in);if e!=nil{signalError(w,e);return};reply(w,200,map[string]string{"id":id})
}
