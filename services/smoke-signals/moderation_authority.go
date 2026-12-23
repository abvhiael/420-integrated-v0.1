package smokesignals

import("context";"database/sql")
type SafetyAuthorityContext struct{
 IdentityVerified,TrustAvailable,ReputationAvailable bool
 TrustMetricRevision uint32
 TrustActiveSignals,VisibleReviews,VerifiedReviews uint64
 // No universal score, wallet, profile ID, legal identity or settlement permission.
 ContextOnly bool
}
type SafetyAuthorityReader interface{Review(context.Context,string)(SafetyAuthorityContext,error)}
func(h *Handler) ConfigureSafetyAuthority(reader SafetyAuthorityReader)error{
 if h==nil||reader==nil||h.safetyAuthority!=nil{return ErrInvalid};h.safetyAuthority=reader;return nil
}
func safetyCaseContextSubject(ctx context.Context,tx *sql.Tx,actor,id string)(string,error){
 role,e:=safetyRole(ctx,tx,actor);if e!=nil{return "",e}
 var subject string
 e=tx.QueryRowContext(ctx,`SELECT target_subject FROM smoke_signals.safety_cases WHERE id=$1 AND reporter<>$2 AND target_subject<>$2 AND (($3='moderator' AND assigned=$2 AND state IN ('review','decided')) OR ($3='emergency' AND state IN ('open','review')) OR ($3='appeal' AND state='appealed' AND decision_by<>$2 AND COALESCE(assigned,'')<>$2))`,id,actor,role).Scan(&subject)
 if e!=nil{return "",ErrSignalForbidden};return subject,nil
}
func(h *Handler) safetyAuthorityContext(ctx context.Context,actor,id string)(SafetyAuthorityContext,error){
 none:=SafetyAuthorityContext{ContextOnly:true}
 tx,e:=h.db.BeginTx(ctx,&sql.TxOptions{ReadOnly:true});if e!=nil{return none,e}
 subject,e:=safetyCaseContextSubject(ctx,tx,actor,id);_ =tx.Rollback();if e!=nil{return none,e}
 if h.safetyAuthority==nil{return none,nil}
 v,e:=h.safetyAuthority.Review(ctx,subject);if e!=nil{v=none};v.ContextOnly=true
 tx,e=h.db.BeginTx(ctx,nil);if e!=nil{return none,e};defer tx.Rollback()
 if e=socialLock(ctx,tx);e!=nil{return none,e};again,e:=safetyCaseContextSubject(ctx,tx,actor,id);if e!=nil||again!=subject{return none,ErrSignalForbidden}
 if e=recordSafetyAudit(ctx,tx,id,actor,"context-read");e!=nil{return none,e};return v,tx.Commit()
}
