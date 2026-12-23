package smokesignals
import("context";"database/sql";"time")
type AbuseCandidate struct{Publication string;DistinctActors,Engagements,CohortPublications int; WindowMinutes int}
// A burst is a review signal, not an automatic finding of coordination.
func(h *Handler) safetyAbuse(ctx context.Context,actor string)([]AbuseCandidate,error){
 tx,e:=h.db.BeginTx(ctx,&sql.TxOptions{ReadOnly:true});if e!=nil{return nil,e};defer tx.Rollback()
 role,e:=safetyRole(ctx,tx,actor);if e!=nil||role!="moderator"{return nil,ErrSignalForbidden}
 rows,e:=tx.QueryContext(ctx,`WITH recent AS (SELECT publication_id,actor,kind FROM smoke_signals.engagement WHERE created_at>statement_timestamp()-interval '5 minutes' AND kind IN ('like','repost') ORDER BY created_at DESC,publication_id,actor,kind LIMIT 5000), cohorts AS (SELECT publication_id,count(DISTINCT actor) AS actors,count(*) AS engagements,array_agg(DISTINCT actor ORDER BY actor) AS cohort FROM recent GROUP BY publication_id HAVING count(DISTINCT actor)>=5), flagged AS (SELECT publication_id,actors,engagements,count(*) OVER(PARTITION BY cohort) AS repeated FROM cohorts) SELECT publication_id::text,actors,engagements,repeated FROM flagged ORDER BY repeated DESC,engagements DESC,publication_id LIMIT 50`);if e!=nil{return nil,e};defer rows.Close()
 out:=[]AbuseCandidate{};for rows.Next(){v:=AbuseCandidate{WindowMinutes:5};if e=rows.Scan(&v.Publication,&v.DistinctActors,&v.Engagements,&v.CohortPublications);e!=nil{return nil,e};out=append(out,v)};return out,rows.Err()
}
type SafetyExport struct{Profile Profile; Publications []Signal; Cases []SafetyCase; ExportedAt time.Time; PublicationLimit int}
func(h *Handler) safetyExport(ctx context.Context,actor string)(SafetyExport,error){
 var out SafetyExport
 p,e:=scan(h.db.QueryRowContext(ctx,"SELECT "+projection+" FROM smoke_signals.profiles WHERE subject=$1 AND status<>'deleted'",actor));if e!=nil{return out,e};out.Profile=p
 // Explicit owner export includes own content, not reports filed by others,
 // moderator evidence, private messages, central identity or wallet data.
 rows,e:=h.db.QueryContext(ctx,"SELECT "+signalColumns+signalFrom+" WHERE p.author=$1 AND p.state<>'deleted' ORDER BY p.updated_at DESC,p.id LIMIT 100",actor);if e!=nil{return out,e}
 out.Publications=[]Signal{};for rows.Next(){v,e:=readSignal(rows,actor);if e!=nil{rows.Close();return out,e};out.Publications=append(out.Publications,v.Signal)};e=rows.Err();rows.Close();if e!=nil{return out,e}
 rows,e=h.db.QueryContext(ctx,`SELECT id::text,target_kind,CASE WHEN target_kind='account' THEN '' ELSE target_id END,reason,state,decision,appeal_result,created_at FROM smoke_signals.safety_cases WHERE reporter=$1 ORDER BY created_at DESC LIMIT 100`,actor);if e!=nil{return out,e};defer rows.Close()
 out.Cases=[]SafetyCase{};for rows.Next(){var v SafetyCase;if e=rows.Scan(&v.ID,&v.Kind,&v.Target,&v.Reason,&v.State,&v.Decision,&v.Result,&v.CreatedAt);e!=nil{return out,e};out.Cases=append(out.Cases,v)}
 out.PublicationLimit=100;out.ExportedAt=time.Now().UTC();return out,rows.Err()
}
// Operator-only purge: closed evidence expires after 90 days. Case and
// audit metadata retained; unresolved and appealed cases are never purged.
func PurgeSafetyEvidence(ctx context.Context,operator *sql.DB)(int64,error){
 r,e:=operator.ExecContext(ctx,`UPDATE smoke_signals.safety_evidence e SET body='' FROM smoke_signals.safety_cases c WHERE e.case_id=c.id AND e.body<>'' AND c.state IN ('decided','resolved') AND c.changed_at<clock_timestamp()-interval '90 days' AND NOT EXISTS(SELECT 1 FROM smoke_signals.safety_legal_hold h WHERE h.case_id=c.id AND h.expires_at>clock_timestamp())`);if e!=nil{return 0,e};return r.RowsAffected()
}
func SafetyReady(ctx context.Context,db *sql.DB)error{
 updates:=map[string]map[string]bool{"safety_cases":{"state":true,"assigned":true,"decision_by":true,"decision":true,"appeal_by":true,"appeal_result":true,"changed_at":true},"safety_actions":{"lifted":true}}
 for _,name:=range []string{"safety_staff","safety_adults","safety_ad_policy","safety_legal_hold","safety_cases","safety_evidence","safety_actions","safety_audit"}{
  table:="smoke_signals."+name;var read,ins,del,trunc bool
  e:=db.QueryRowContext(ctx,"SELECT has_table_privilege(current_user,$1,'SELECT'),has_any_column_privilege(current_user,$1,'INSERT'),has_table_privilege(current_user,$1,'DELETE'),has_table_privilege(current_user,$1,'TRUNCATE')",table).Scan(&read,&ins,&del,&trunc)
  if e!=nil{return e};if !read||del||trunc||ins!=(name=="safety_cases"||name=="safety_evidence"||name=="safety_actions"||name=="safety_audit"){return ErrSignalForbidden}
  rows,e:=db.QueryContext(ctx,"SELECT column_name,has_column_privilege(current_user,$1,column_name,'UPDATE') FROM information_schema.columns WHERE table_schema='smoke_signals' AND table_name=$2",table,name);if e!=nil{return e};n:=0
  for rows.Next(){var col string;var allowed bool;if e=rows.Scan(&col,&allowed);e!=nil{rows.Close();return e};if allowed!=updates[name][col]{rows.Close();return ErrSignalForbidden};n++}
  e=rows.Err();rows.Close();if e!=nil{return e};if n==0{return ErrSignalForbidden}
 };return nil
}

type SafetyMetric struct{State string; Count int}
func(h *Handler) safetyMetrics(ctx context.Context,actor string)([]SafetyMetric,error){
 tx,e:=h.db.BeginTx(ctx,&sql.TxOptions{ReadOnly:true});if e!=nil{return nil,e};defer tx.Rollback()
 role,e:=safetyRole(ctx,tx,actor);if e!=nil||role==""{return nil,ErrSignalForbidden}
 rows,e:=tx.QueryContext(ctx,"SELECT state,count(*) FROM smoke_signals.safety_cases GROUP BY state HAVING count(*)>=5 ORDER BY state");if e!=nil{return nil,e};defer rows.Close()
 out:=[]SafetyMetric{};for rows.Next(){var v SafetyMetric;if e=rows.Scan(&v.State,&v.Count);e!=nil{return nil,e};out=append(out,v)};return out,rows.Err()
}
