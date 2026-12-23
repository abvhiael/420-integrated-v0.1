package complianceauth

import (
 "bytes"
 "context"
 "crypto/sha256"
 "database/sql"
 "encoding/hex"
 "encoding/json"
 "io"
 "net/url"
 "os"
 "os/exec"
 "sort"
 "strconv"
 "strings"
 "time"

 "github.com/lib/pq"
)

func r11DeletionDigest(ds []C076Deletion)string{
 h:=sha256.New();for _,d:=range ds{h.Write([]byte(d.Kind+":"+d.Ref));h.Write([]byte{0})};return hex.EncodeToString(h.Sum(nil))
}
type R11Challenge struct{ ChallengeDigest,RequestDigest,Kind string; CreatedAt time.Time }
func R11ChallengeCommitment(in []R11Challenge)(string,error){
 if len(in)>100000{return "",ErrC076UnsafeRestore};v:=append([]R11Challenge{},in...)
 sort.Slice(v,func(i,j int)bool{return v[i].ChallengeDigest<v[j].ChallengeDigest})
 for i:=range v{
  x:=&v[i];x.CreatedAt=x.CreatedAt.UTC()
  if !digestValid(x.ChallengeDigest)||!digestValid(x.RequestDigest)||(x.Kind!="DOOBR"&&x.Kind!="REGIONAL")||x.CreatedAt.IsZero()||!x.CreatedAt.Equal(x.CreatedAt.Truncate(time.Microsecond))||i>0&&x.ChallengeDigest==v[i-1].ChallengeDigest{return "",ErrC076UnsafeRestore}
 }
 raw,e:=json.Marshal(v);if e!=nil{return "",ErrC076UnsafeRestore};return Digest(raw),nil
}
// R11TargetDigest commits the actual database identity, not DNS aliases.
// Call using the privileged target connection before authorizing restoration.
func R11TargetDigest(ctx context.Context,db *sql.DB)(string,error){
 if db==nil||ctx==nil||ctx.Err()!=nil{return "",ErrC076UnsafeRestore}
 var cluster,name,oid string
 if db.QueryRowContext(ctx,`SELECT system_identifier::text,current_database(),oid::text FROM pg_control_system(),pg_database WHERE datname=current_database() AND NOT pg_is_in_recovery()`).Scan(&cluster,&name,&oid)!=nil||cluster==""||name==""||oid==""{return "",ErrC076UnsafeRestore}
 return Digest([]byte("420Compliance/recovery-target/v1\x00"+cluster+"\x00"+name+"\x00"+oid)),nil
}
func r11LocalDeletions(ctx context.Context,db r11Queryer,scope string)(map[C076Deletion]bool,error){
 rows,e:=db.QueryContext(ctx,`SELECT kind,ref FROM public.compliance_privacy_receipts WHERE scope=$1 UNION SELECT kind,ref FROM public.compliance_recovery_tombstones WHERE scope=$1`,scope);if e!=nil{return nil,ErrC076UnsafeRestore};defer rows.Close()
 result:=map[C076Deletion]bool{}
 for rows.Next(){var d C076Deletion;if rows.Scan(&d.Kind,&d.Ref)!=nil||!c075Ref(C075Ref{Kind:d.Kind,ID:d.Ref},false)||len(result)>=100000{return nil,ErrC076UnsafeRestore};result[d]=true}
 if rows.Err()!=nil{return nil,ErrC076UnsafeRestore};return result,nil
}
func r11MatchDeletions(local map[C076Deletion]bool,w C076Witness)bool{
 if len(local)!=len(w.Deletions)||uint64(len(local))!=w.Checkpoint.PrivacyReceiptsCount||r11DeletionDigest(w.Deletions)!=w.Checkpoint.PrivacyReceiptsDigest{return false}
 for _,d:=range w.Deletions{if !local[d]{return false};delete(local,d)}
 return len(local)==0
}
func r11CheckServing(ctx context.Context,db *sql.DB,authority *C076ExternalPostgres,cp C076Checkpoint,g uint64)error{
 if db==nil||authority==nil||g!=cp.Generation+1{return ErrC076UnsafeRestore}
 f,err:=(&PostgreSQLPublicationStore{DB:db}).Load(ctx,cp.Scope);if err!=nil||!r03SameFence(f,cp.Fence)||!ValidPublicationFence(f,time.Now().UTC()){return ErrC076UnsafeRestore}
 var target,digest string;var generation,count uint64
 e:=db.QueryRowContext(ctx,`SELECT target_digest,generation,challenge_digest,challenge_count FROM public.compliance_recovery_state WHERE scope=$1`,cp.Scope).Scan(&target,&generation,&digest,&count)
 if cp.RecoveryTarget==""{
  if e!=sql.ErrNoRows{return ErrC076UnsafeRestore}
 }else{
  actual,err:=R11TargetDigest(ctx,db)
  if e!=nil||err!=nil||actual!=cp.RecoveryTarget||target!=actual||generation<2||generation>g||digest!=cp.ChallengeDigest||count!=cp.ChallengeCount{return ErrC076UnsafeRestore}
 }
 witness,e:=authority.ReadWitness(ctx,cp.Scope)
 if e!=nil||witness.Checkpoint!=cp{return ErrC076UnsafeRestore}
 local,e:=r11LocalDeletions(ctx,db,cp.Scope)
 if e!=nil||!r11MatchDeletions(local,witness){return ErrC076UnsafeRestore}
 return nil
}

// R11PostgresRecovery is a privileged, one-shot platform for a dedicated,
// precreated EMPTY recovery database. It never overwrites an existing database.
// Only a separately provisioned, unprivileged runtime login is admitted after
// the witness authorizes release. The external generation gate remains mandatory.
type R11PostgresRecovery struct{
 DB *sql.DB
 DSN,BackupFile,RuntimeRole string
 Scope C064AuthorScope
 PublicationScope string
 Cipher *C071Cipher
 Challenges []R11Challenge
 checkpoint C076Checkpoint
 target string
 restored,quiesced, released bool
 replayed []C076Deletion
}
func(p *R11PostgresRecovery)Quiesce(ctx context.Context,scope string)error{
 if p==nil||p.DB==nil||p.quiesced||ctx==nil||ctx.Err()!=nil||scope!=p.PublicationScope||!c051Scope(scope)||!c051Scope(p.Scope.Tenant)||!c051Scope(p.Scope.Domain)||!c051Scope(p.Scope.Jurisdiction)||!c064ID.MatchString(p.RuntimeRole)||p.Cipher==nil||ValidProductionDSN(p.DSN)!=nil{return ErrC076UnsafeRestore}
 u,e:=url.Parse(p.DSN);if e!=nil||!strings.HasPrefix(strings.TrimPrefix(u.Path,"/"),"compliance_recovery_"){return ErrC076UnsafeRestore}
 var name string;var safe,empty bool
 if p.DB.QueryRowContext(ctx,`SELECT current_database(),(SELECT ssl FROM pg_stat_ssl WHERE pid=pg_backend_pid()) AND NOT pg_is_in_recovery() AND (SELECT rolsuper FROM pg_roles WHERE rolname=current_user),
 NOT EXISTS(SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname NOT IN ('pg_catalog','information_schema') AND n.nspname NOT LIKE 'pg_%' AND c.relkind IN ('r','p','v','m','S','f'))`).Scan(&name,&safe,&empty)!=nil||!safe||!empty||"/"+name!=u.Path{return ErrC076UnsafeRestore}
 p.DB.SetMaxOpenConns(1);p.DB.SetMaxIdleConns(1)
 var n int
 if p.DB.QueryRowContext(ctx,`SELECT count(*) FROM pg_stat_activity WHERE datname=current_database() AND pid<>pg_backend_pid()`).Scan(&n)!=nil||n!=0{return ErrC076UnsafeRestore}
 if _,e=p.DB.ExecContext(ctx,"REVOKE CONNECT,TEMPORARY ON DATABASE "+pq.QuoteIdentifier(name)+" FROM PUBLIC");e!=nil{return ErrC076UnsafeRestore}
 // A newly-created DB can have explicit grants; deny if ANY other non-owner
 // role was already admitted, rather than silently revoking unrelated access.
 if p.DB.QueryRowContext(ctx,`SELECT count(*) FROM pg_roles WHERE rolcanlogin AND NOT rolsuper AND rolname<>current_user AND has_database_privilege(rolname,current_database(),'CONNECT')`).Scan(&n)!=nil||n!=0{return ErrC076UnsafeRestore}
 target,e:=R11TargetDigest(ctx,p.DB);if e!=nil{return e}
 other,e:=OpenR11PostgresSQL(p.DSN);if e!=nil{return ErrC076UnsafeRestore};actual,e:=R11TargetDigest(ctx,other);other.Close()
 if e!=nil||actual!=target{return ErrC076UnsafeRestore}
 p.target=target;p.quiesced=true;return nil
}
func(p *R11PostgresRecovery)BindRecoveryCheckpoint(ctx context.Context,cp C076Checkpoint)error{
 if p==nil||!p.quiesced||p.restored||ctx.Err()!=nil||cp.Scope!=p.PublicationScope||cp.RecoveryTarget!=p.target||!digestValid(cp.BackupSHA256)||!digestValid(cp.ChallengeDigest)||cp.Generation>=9223372036854775806||uint64(len(p.Challenges))!=cp.ChallengeCount{return ErrC076UnsafeRestore}
 h,e:=R11ChallengeCommitment(p.Challenges);if e!=nil||h!=cp.ChallengeDigest{return ErrC076UnsafeRestore}
 p.checkpoint=cp;return nil
}
// Native tools must use verified TLS and require SCRAM channel binding;
// never pass a secret DSN as a command-line argument or inherit PG settings.
func r11NativeEnv(dsn string)([]string,error){
 if ValidProductionDSN(dsn)!=nil{return nil,ErrC076UnsafeRestore}
 u,e:=url.Parse(dsn);if e!=nil||u.Path==""||u.Path=="/"{return nil,ErrC076UnsafeRestore}
 password,_:=u.User.Password();port:=u.Port();if port==""{port="5432"}
 env:=[]string{"PATH="+os.Getenv("PATH"),"LANG=C","PGHOST="+u.Hostname(),"PGPORT="+port,"PGDATABASE="+strings.TrimPrefix(u.Path,"/"),"PGUSER="+u.User.Username(),"PGPASSWORD="+password,"PGSSLMODE=verify-full","PGSSLROOTCERT="+u.Query().Get("sslrootcert"),"PGCONNECT_TIMEOUT="+u.Query().Get("connect_timeout"),"PGCHANNELBINDING=require","PGTARGETSESSIONATTRS=read-write"}
 if cert:=u.Query().Get("sslcert");cert!=""{env=append(env,"PGSSLCERT="+cert,"PGSSLKEY="+u.Query().Get("sslkey"))};return env,nil
}
func(p *R11PostgresRecovery)RestoreVerifiedBackup(ctx context.Context,plan C076RestorePlan)error{
 if p==nil||!p.quiesced||p.restored||ctx.Err()!=nil||plan.Scope!=p.PublicationScope||p.checkpoint.Generation!=plan.CheckpointGeneration||!digestValid(plan.BackupSHA256)||plan.BackupSHA256!=p.checkpoint.BackupSHA256{return ErrC076UnsafeRestore}
 f,e:=os.Open(p.BackupFile);if e!=nil{return ErrC076UnsafeRestore};defer f.Close()
 st,e:=f.Stat();if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()<5||st.Size()>256<<20{return ErrC076UnsafeRestore}
 data,e:=io.ReadAll(io.LimitReader(f,(256<<20)+1));if e!=nil||int64(len(data))!=st.Size()||Digest(data)!=plan.BackupSHA256||!bytes.HasPrefix(data,[]byte("PGDMP")){return ErrC076UnsafeRestore}
 env,e:=r11NativeEnv(p.DSN);if e!=nil{return e}
 cmd:=exec.CommandContext(ctx,"pg_restore","--no-owner","--no-privileges","--single-transaction","--exit-on-error","--dbname="+strings.TrimPrefix(mustR11URL(p.DSN).Path,"/"))
 cmd.Env=env;cmd.Stdin=bytes.NewReader(data);cmd.Stdout=io.Discard;cmd.Stderr=io.Discard
 if e=cmd.Run();e!=nil{return ErrC076UnsafeRestore}
 if MigrateC071Database(ctx,p.DB,p.Cipher)!=nil||r11VerifyMigrationPrefix(ctx,p.DB,true)!=nil{return ErrC076UnsafeRestore}
 // pg_restore --no-privileges leaves function default grants in place.
 // The recovery DB is isolated and dedicated; restore no historical ACL.
 for _,stmt:=range []string{"REVOKE ALL ON ALL TABLES IN SCHEMA public FROM PUBLIC","REVOKE ALL ON ALL SEQUENCES IN SCHEMA public FROM PUBLIC","REVOKE ALL ON ALL FUNCTIONS IN SCHEMA public FROM PUBLIC","REVOKE CREATE ON SCHEMA public FROM PUBLIC"}{if _,e=p.DB.ExecContext(ctx,stmt);e!=nil{return ErrC076UnsafeRestore}}
 var valid bool
 if p.DB.QueryRowContext(ctx,`SELECT EXISTS(SELECT 1 FROM public.compliance_database_bindings WHERE tenant=$1 AND domain=$2 AND jurisdiction=$3 AND publication_scope=$4) AND NOT EXISTS(SELECT 1 FROM public.compliance_database_bindings WHERE publication_scope=$4 AND (tenant,domain,jurisdiction)<>($1,$2,$3))`,p.Scope.Tenant,p.Scope.Domain,p.Scope.Jurisdiction,p.PublicationScope).Scan(&valid)!=nil||!valid{return ErrC076UnsafeRestore}
 if BindC071RuntimeRole(ctx,p.DB,p.RuntimeRole,p.Scope,p.PublicationScope)!=nil{return ErrC076UnsafeRestore}
 if _,e=p.DB.ExecContext(ctx,"GRANT EXECUTE ON FUNCTION pg_catalog.pg_control_system() TO "+pq.QuoteIdentifier(p.RuntimeRole));e!=nil{return ErrC076UnsafeRestore}
 // Reconstruct exact independently committed hash-only reservations. A
 // backup containing an unknown or inconsistent reservation is refused.
 if e=p.replayChallenges(ctx);e!=nil{return e}
 p.restored=true;return nil
}
func mustR11URL(raw string)*url.URL{u,_:=url.Parse(raw);return u}
func(p *R11PostgresRecovery)replayChallenges(ctx context.Context)error{
 tx,e:=p.DB.BeginTx(ctx,nil);if e!=nil{return ErrC076UnsafeRestore};defer tx.Rollback()
 rows,e:=tx.QueryContext(ctx,`SELECT challenge_digest,request_digest,kind,created_at FROM public.compliance_receipt_challenges WHERE scope=$1`,p.PublicationScope);if e!=nil{return ErrC076UnsafeRestore}
 expected:=map[string]R11Challenge{};for _,x:=range p.Challenges{x.CreatedAt=x.CreatedAt.UTC();expected[x.ChallengeDigest]=x}
 for rows.Next(){var x R11Challenge;if rows.Scan(&x.ChallengeDigest,&x.RequestDigest,&x.Kind,&x.CreatedAt)!=nil{rows.Close();return ErrC076UnsafeRestore};x.CreatedAt=x.CreatedAt.UTC();if x!=expected[x.ChallengeDigest]{rows.Close();return ErrC076UnsafeRestore};delete(expected,x.ChallengeDigest)}
 e=rows.Err();rows.Close();if e!=nil{return ErrC076UnsafeRestore}
 for _,x:=range expected{if _,e=tx.ExecContext(ctx,`INSERT INTO public.compliance_receipt_challenges(scope,challenge_digest,request_digest,kind,created_at) VALUES($1,$2,$3,$4,$5)`,p.PublicationScope,x.ChallengeDigest,x.RequestDigest,x.Kind,x.CreatedAt);e!=nil{return ErrC076UnsafeRestore}}
 if tx.Commit()!=nil{return ErrC076UnsafeRestore};return nil
}
func(p *R11PostgresRecovery)ReplayDeletion(ctx context.Context,scope string,d C076Deletion)error{
 if p==nil||!p.restored||p.released||ctx.Err()!=nil||scope!=p.PublicationScope||!c075Ref(C075Ref{Kind:d.Kind,ID:d.Ref},false)||len(p.replayed)>=100000{return ErrC076UnsafeRestore}
 for _,x:=range p.replayed{if x==d{return ErrC076UnsafeRestore}}
 tx,e:=p.DB.BeginTx(ctx,&sql.TxOptions{Isolation:sql.LevelSerializable});if e!=nil{return ErrC076UnsafeRestore};defer tx.Rollback()
 // Only the signed independent witness authorizes replay; no fabricated
 // original purge receipt. Recompute storage accounting from removed rows.
 var n,b int64
 del:=func(table,where string,args ...any)error{
  var rows,bytes int64
  q:="WITH removed AS (DELETE FROM public."+table+" WHERE "+where+" RETURNING *) SELECT count(*),coalesce(sum(octet_length(to_jsonb(removed)::text)),0) FROM removed"
  if tx.QueryRowContext(ctx,q,args...).Scan(&rows,&bytes)!=nil{return ErrC076UnsafeRestore};n+=rows;b+=bytes;return nil
 }
 where:="tenant=$1 AND domain=$2 AND jurisdiction=$3 AND draft_id=$4"
 args:=[]any{p.Scope.Tenant,p.Scope.Domain,p.Scope.Jurisdiction,d.Ref}
 switch d.Kind{
 case "DRAFT":
  for _,t:=range []string{"compliance_review_versions","compliance_review_heads","compliance_author_versions","compliance_author_heads"}{if del(t,where,args...)!=nil{return ErrC076UnsafeRestore}}
 case "AUDIT":
  if id,err:=strconv.ParseInt(d.Ref,10,64);err!=nil||id<1{return ErrC076UnsafeRestore}
  if del("compliance_auditor_access","tenant=$1 AND domain=$2 AND jurisdiction=$3 AND id::text=$4",args...)!=nil{return ErrC076UnsafeRestore}
 case "JOB":
  if del("compliance_durable_jobs","scope=$1 AND id=$2",scope,d.Ref)!=nil{return ErrC076UnsafeRestore}
 }
 if n>0{
  result,e:=tx.ExecContext(ctx,`UPDATE public.compliance_storage_usage SET stored_bytes=stored_bytes-$1,stored_rows=stored_rows-$2 WHERE tenant=$3 AND domain=$4 AND jurisdiction=$5`,b,n,p.Scope.Tenant,p.Scope.Domain,p.Scope.Jurisdiction);if e!=nil{return ErrC076UnsafeRestore};affected,e:=result.RowsAffected();if e!=nil||affected!=1{return ErrC076UnsafeRestore}
 }
 if _,e=tx.ExecContext(ctx,`INSERT INTO public.compliance_recovery_tombstones(scope,kind,ref) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`,scope,d.Kind,d.Ref);e!=nil{return ErrC076UnsafeRestore}
 if _,e=tx.ExecContext(ctx,`DELETE FROM public.compliance_privacy_terminal WHERE scope=$1 AND kind=$2 AND ref=$3`,scope,d.Kind,d.Ref);e!=nil{return ErrC076UnsafeRestore}
 if tx.Commit()!=nil{return ErrC076UnsafeRestore};p.replayed=append(p.replayed,d);return nil
}
func(p *R11PostgresRecovery)RestoreCurrentFence(ctx context.Context,f PublicationFence)error{
 if p==nil||!p.restored||p.released||!r03SameFence(f,p.checkpoint.Fence)||!ValidPublicationFence(f,time.Now().UTC()){return ErrC076UnsafeRestore}
 tx,e:=p.DB.BeginTx(ctx,nil);if e!=nil{return ErrC076UnsafeRestore};defer tx.Rollback()
 var old PublicationFence
 if tx.QueryRowContext(ctx,`SELECT scope,sequence,revocation_epoch,policy_digest,dependency_digest,expires_at FROM public.compliance_publication_fences WHERE scope=$1 FOR UPDATE`,f.Scope).Scan(&old.Scope,&old.Sequence,&old.RevocationEpoch,&old.PolicyDigest,&old.DependencyDigest,&old.ExpiresAt)!=nil||old.Sequence>f.Sequence||old.RevocationEpoch>f.RevocationEpoch||old.Sequence==f.Sequence&&!r03SameFence(old,f){return ErrC076UnsafeRestore}
 if _,e=tx.ExecContext(ctx,`UPDATE public.compliance_publication_fences SET sequence=$2,revocation_epoch=$3,policy_digest=$4,dependency_digest=$5,expires_at=$6 WHERE scope=$1`,f.Scope,f.Sequence,f.RevocationEpoch,f.PolicyDigest,f.DependencyDigest,f.ExpiresAt);e!=nil||tx.Commit()!=nil{return ErrC076UnsafeRestore};return nil
}
func(p *R11PostgresRecovery)FenceOldLeasesAndSessions(ctx context.Context,scope string,g uint64)error{
 if p==nil||!p.restored||p.released||scope!=p.PublicationScope||g!=p.checkpoint.Generation+1{return ErrC076UnsafeRestore}
 tx,e:=p.DB.BeginTx(ctx,nil);if e!=nil{return ErrC076UnsafeRestore};defer tx.Rollback()
 // Never blindly re-execute backup-era pending side effects. Preserve
 // payloads for independently reviewed requeue/reconciliation; terminal
 // records and acknowledged outbox records are retained.
 for _,stmt:=range []string{
  "UPDATE public.compliance_job_leaders SET expires_at=clock_timestamp(),token=token+1 WHERE scope=$1",
  "UPDATE public.compliance_durable_jobs SET state='DEAD',owner='',lease_until='-infinity',token=token+1 WHERE scope=$1 AND state IN ('QUEUED','LEASED')",
  "UPDATE public.compliance_impact_outbox SET dead_letter=TRUE,owner='',lease_until='-infinity',token=token+1 WHERE scope=$1 AND NOT acknowledged",
 }{if _,e=tx.ExecContext(ctx,stmt,scope);e!=nil{return ErrC076UnsafeRestore}}
 if _,e=tx.ExecContext(ctx,`INSERT INTO public.compliance_recovery_state(scope,generation,target_digest,challenge_digest,challenge_count) VALUES($1,$2,$3,$4,$5) ON CONFLICT(scope) DO UPDATE SET generation=EXCLUDED.generation,target_digest=EXCLUDED.target_digest,challenge_digest=EXCLUDED.challenge_digest,challenge_count=EXCLUDED.challenge_count WHERE compliance_recovery_state.generation<EXCLUDED.generation`,scope,g,p.target,p.checkpoint.ChallengeDigest,p.checkpoint.ChallengeCount);e!=nil{return ErrC076UnsafeRestore}
 if tx.Commit()!=nil{return ErrC076UnsafeRestore};return nil
}
func(p *R11PostgresRecovery)Snapshot(ctx context.Context,scope string)(C076RestoredState,error){
 var result C076RestoredState
 if p==nil||!p.restored||scope!=p.PublicationScope{return result,ErrC076UnsafeRestore}
 if p.DB.QueryRowContext(ctx,`SELECT scope,sequence,revocation_epoch,policy_digest,dependency_digest,expires_at FROM public.compliance_publication_fences WHERE scope=$1`,scope).Scan(&result.Fence.Scope,&result.Fence.Sequence,&result.Fence.RevocationEpoch,&result.Fence.PolicyDigest,&result.Fence.DependencyDigest,&result.Fence.ExpiresAt)!=nil{return result,ErrC076UnsafeRestore}
 result.Fence.ExpiresAt=result.Fence.ExpiresAt.UTC()
 var target,digest string;var count uint64
 if p.DB.QueryRowContext(ctx,`SELECT generation,target_digest,challenge_digest,challenge_count FROM public.compliance_recovery_state WHERE scope=$1`,scope).Scan(&result.Generation,&target,&digest,&count)!=nil||target!=p.target||digest!=p.checkpoint.ChallengeDigest||count!=p.checkpoint.ChallengeCount{return result,ErrC076UnsafeRestore}
 local,e:=r11LocalDeletions(ctx,p.DB,scope)
 if e!=nil||!r11MatchDeletions(local,C076Witness{Checkpoint:p.checkpoint,Deletions:p.replayed}){return result,ErrC076UnsafeRestore}
 result.PrivacyReceiptsCount=uint64(len(p.replayed));result.PrivacyReceiptsDigest=r11DeletionDigest(p.replayed)
 return result,nil
}
func(p *R11PostgresRecovery)Release(ctx context.Context,scope string,g uint64)error{
 if p==nil||p.released||ctx.Err()!=nil||scope!=p.PublicationScope||g!=p.checkpoint.Generation+1{return ErrC076UnsafeRestore}
 state,e:=p.Snapshot(ctx,scope);if e!=nil||state.Generation!=g||!r03SameFence(state.Fence,p.checkpoint.Fence){return ErrC076UnsafeRestore}
 var name string;var sessions int
 if p.DB.QueryRowContext(ctx,`SELECT current_database(),(SELECT count(*) FROM pg_stat_activity WHERE datname=current_database() AND pid<>pg_backend_pid())`).Scan(&name,&sessions)!=nil||sessions!=0{return ErrC076UnsafeRestore}
 if _,e=p.DB.ExecContext(ctx,"GRANT CONNECT ON DATABASE "+pq.QuoteIdentifier(name)+" TO "+pq.QuoteIdentifier(p.RuntimeRole));e!=nil{return ErrC076UnsafeRestore}
 p.released=true;return nil
}
// An independent release transaction can fail after its local callback.
// Best-effort revoke local CONNECT using a fresh, bounded context. The
// independent permit is still required even if the target is unreachable.
func(p *R11PostgresRecovery)AbortRecovery(){
 if p==nil||!p.quiesced||!p.released{return}
 ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel()
 var name string
 if p.DB.QueryRowContext(ctx,"SELECT current_database()").Scan(&name)==nil{
  _,_=p.DB.ExecContext(ctx,"REVOKE CONNECT ON DATABASE "+pq.QuoteIdentifier(name)+" FROM "+pq.QuoteIdentifier(p.RuntimeRole))
  _,_=p.DB.ExecContext(ctx,"SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname=current_database() AND usename=$1 AND pid<>pg_backend_pid()",p.RuntimeRole)
 }
 p.released=false
}
var _ C076RecoveryPlatform=(*R11PostgresRecovery)(nil)
