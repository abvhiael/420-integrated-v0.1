package complianceauth

import (
 "bytes"
 "context"
 "crypto/ed25519"
 "crypto/rand"
 "database/sql"
 "encoding/json"
 "net/url"
 "os"
 "os/exec"
 "path/filepath"
 "strconv"
 "strings"
 "sync"
 "sync/atomic"
 "testing"
 "time"

 "github.com/lib/pq"
)

func TestR11MigrationLedgerAndPrivilegeDrift(t *testing.T){
 if e:=r11WriteMigrationInventory();e!=nil{t.Fatal("migration source inventory",e)}
 f:=c072Setup(t);ctx:=f.ctx;db:=f.admin
 if r11VerifyMigrationPrefix(ctx,db,true)!=nil{t.Fatal("complete migration ledger")}
 for _,item:=range []struct{name,query,repair string}{
  {"missing-middle","DELETE FROM compliance_schema_migrations WHERE version=5","INSERT INTO compliance_schema_migrations(version,checksum) VALUES(5,'"+Digest([]byte(c071HardeningSQL))+"')"},
  {"negative","INSERT INTO compliance_schema_migrations(version,checksum) VALUES(-1,repeat('0',64))","DELETE FROM compliance_schema_migrations WHERE version=-1"},
  {"future","INSERT INTO compliance_schema_migrations(version,checksum) VALUES(12,repeat('0',64))","DELETE FROM compliance_schema_migrations WHERE version=12"},
  {"tampered","UPDATE compliance_schema_migrations SET checksum=repeat('0',64) WHERE version=10","UPDATE compliance_schema_migrations SET checksum='"+Digest([]byte(r06ChallengeSQL))+"' WHERE version=10"},
 }{t.Run(item.name,func(t *testing.T){
  if _,e:=db.ExecContext(ctx,item.query);e!=nil{t.Fatal(e)}
  if MigrateC071Database(ctx,db,c071TestCipher(t))==nil||c071RuntimeBinding(ctx,f.a.Durable.DB,f.scope,f.initial.Scope)==nil{t.Fatal("divergent ledger accepted")}
  if _,e:=db.ExecContext(ctx,item.repair);e!=nil{t.Fatal(e)}
  if MigrateC071Database(ctx,db,c071TestCipher(t))!=nil{t.Fatal("valid ledger unavailable after exact repair")}
 })}
 var role string;if f.a.Durable.DB.QueryRowContext(ctx,"SELECT current_user").Scan(&role)!=nil{t.Fatal("role")}
 q:=pq.QuoteIdentifier(role)
 for _,table:=range []string{"compliance_recovery_state","compliance_recovery_tombstones","compliance_storage_usage"}{
  t.Run(table,func(t *testing.T){
   if _,e:=db.ExecContext(ctx,"GRANT INSERT ON public."+table+" TO "+q);e!=nil{t.Fatal(e)}
   if c071RuntimeBinding(ctx,f.a.Durable.DB,f.scope,f.initial.Scope)==nil{t.Fatal("privilege drift accepted")}
   if _,e:=db.ExecContext(ctx,"REVOKE INSERT ON public."+table+" FROM "+q);e!=nil{t.Fatal(e)}
  })
 }
 if c071RuntimeBinding(ctx,f.a.Durable.DB,f.scope,f.initial.Scope)!=nil{t.Fatal("valid restricted role denied")}
 for _,stmt:=range []string{"DELETE FROM compliance_recovery_tombstones","UPDATE compliance_recovery_state SET generation=9","INSERT INTO compliance_recovery_tombstones VALUES('bad','JOB','bad')"}{if _,e:=f.a.Durable.DB.ExecContext(ctx,stmt);e==nil{t.Fatal("runtime recovery mutation accepted")}}
 // Role membership is unsafe even with NOINHERIT: SET ROLE would escape.
 group:="r11_group_"+strconv.FormatInt(time.Now().UnixNano(),10)
 if _,e:=db.ExecContext(ctx,"CREATE ROLE "+pq.QuoteIdentifier(group)+" NOLOGIN");e!=nil{t.Fatal(e)}
 defer db.Exec("DROP ROLE "+pq.QuoteIdentifier(group))
 if _,e:=db.ExecContext(ctx,"GRANT "+pq.QuoteIdentifier(group)+" TO "+q);e!=nil{t.Fatal(e)}
 if c071RuntimeBinding(ctx,f.a.Durable.DB,f.scope,f.initial.Scope)==nil{t.Fatal("SET ROLE escape accepted")}
 if _,e:=db.ExecContext(ctx,"REVOKE "+pq.QuoteIdentifier(group)+" FROM "+q);e!=nil{t.Fatal(e)}
}
func r11SourceDSN(t *testing.T,db *sql.DB)string{
 t.Helper();var name string;if db.QueryRow("SELECT current_database()").Scan(&name)!=nil{t.Fatal("fixture database")}
 u,e:=url.Parse(os.Getenv("COMPLIANCE_POSTGRES_TEST_DSN"));if e!=nil{t.Fatal(e)};u.Path="/"+name;return u.String()
}
func r11ReadChallenges(t *testing.T,db *sql.DB,scope string)[]R11Challenge{
 t.Helper();rows,e:=db.Query("SELECT challenge_digest,request_digest,kind,created_at FROM compliance_receipt_challenges WHERE scope=$1 ORDER BY challenge_digest",scope);if e!=nil{t.Fatal(e)};defer rows.Close()
 var out []R11Challenge
 for rows.Next(){var c R11Challenge;if e=rows.Scan(&c.ChallengeDigest,&c.RequestDigest,&c.Kind,&c.CreatedAt);e!=nil{t.Fatal(e)};c.CreatedAt=c.CreatedAt.UTC();out=append(out,c)};if e=rows.Err();e!=nil{t.Fatal(e)};return out
}
func r11NativeDump(t *testing.T,ctx context.Context,dsn string)[]byte{
 t.Helper();env,e:=r11NativeEnv(dsn);if e!=nil{t.Fatal(e)}
 cmd:=exec.CommandContext(ctx,"pg_dump","--format=custom","--no-owner","--no-privileges");cmd.Env=env
 data,e:=cmd.Output();if e!=nil||!bytes.HasPrefix(data,[]byte("PGDMP")){t.Fatal("mandatory native SCRAM-bound pg_dump failed",e)}
 return data
}
func TestR11PostgreSQLRestoreAndFences(t *testing.T){
 f:=c075Setup(t);base:=f.base;ctx:=base.ctx;s:=base.a.Durable;scope:=base.initial.Scope
 f.draft(t,"erase-draft");f.draft(t,"retain-draft")
 old:=time.Now().UTC().Truncate(time.Microsecond).Add(-72*time.Hour)
 audit:=C067AuditAccess{Scope:base.scope,Actor:"auditor-a",CaseID:"case-a",EvidenceID:"evidence-a",Purpose:"LEGAL_AUDIT",Result:"EXPORTED_REDACTED",Time:old}
 if e:=(C067PostgreSQLAccessLog{DB:s.DB,Cipher:s.Cipher}).AppendDurable(ctx,audit);e!=nil{t.Fatal(e)}
 var auditID string;if base.admin.QueryRowContext(ctx,"SELECT id::text FROM compliance_auditor_access WHERE tenant=$1",base.scope.Tenant).Scan(&auditID)!=nil{t.Fatal("audit id")}
 leader,e:=s.AcquireLeader(ctx,"COLLECTION","old-worker",time.Minute);if e!=nil{t.Fatal(e)}
 if e=s.Enqueue(ctx,"erase-job","COLLECTION",map[string]string{"source":"old-private-fixture"},old,3);e!=nil{t.Fatal(e)}
 j,e:=s.Claim(ctx,leader,"COLLECTION",time.Minute);if e!=nil||j.ID!="erase-job"{t.Fatal("job claim",e)}
 if e=s.FinishJob(ctx,leader,j,true);e!=nil{t.Fatal(e)}
 if e=s.Enqueue(ctx,"pending-job","COLLECTION",map[string]string{"source":"pending"},old,3);e!=nil{t.Fatal(e)}
 stale,e:=s.Claim(ctx,leader,"COLLECTION",time.Minute);if e!=nil||stale.ID!="pending-job"{t.Fatal("pending claim",e)}
 challenge1:=Digest([]byte("before backup"));challenge2:=Digest([]byte("after backup"))
 if e=s.ReserveChallenge(ctx,base.scope.Tenant,"DOOBR",challenge1,Digest([]byte("request 1")));e!=nil{t.Fatal(e)}
 dump:=r11NativeDump(t,ctx,r11SourceDSN(t,base.admin))
 backup:=filepath.Join(t.TempDir(),"backup.dump");if e=os.WriteFile(backup,dump,0600);e!=nil{t.Fatal(e)}
 if bytes.Contains(dump,[]byte("old-private-fixture")){t.Fatal("plaintext durable payload in archive")}
 if e=s.ReserveChallenge(ctx,base.scope.Tenant,"REGIONAL",challenge2,Digest([]byte("request 2")));e!=nil{t.Fatal(e)}
 challenges:=r11ReadChallenges(t,base.admin,scope);commitment,e:=R11ChallengeCommitment(challenges);if e!=nil||len(challenges)!=2{t.Fatal("challenge commitment",e)}
 deletions:=[]C076Deletion{{Kind:"DRAFT",Ref:"erase-draft"},{Kind:"AUDIT",Ref:auditID},{Kind:"JOB",Ref:"erase-job"}}
 for _,d:=range deletions{f.policy(t,d.Kind,1,false)}
 f.closeDraft(t,"erase-draft");f.ageDraft(t,"erase-draft")
 if _,e=base.admin.ExecContext(ctx,"UPDATE compliance_privacy_terminal SET closed_at=$1 WHERE scope=$2",old,scope);e!=nil{t.Fatal(e)}
 for _,d:=range deletions{ref:=C075Ref{Kind:d.Kind,ID:d.Ref};if n,e:=f.stores["purge"].Purge(ctx,f.grant("purge",ref,"",0),ref);e!=nil||n==0{t.Fatal("actual source deletion",d.Kind,e)}}
 current:=base.initial;current.Sequence++;current.RevocationEpoch++;current.PolicyDigest=Digest([]byte("reviewed-after-revocation"));current.ExpiresAt=time.Now().UTC().Truncate(time.Microsecond).Add(time.Hour)
 if _,e=base.admin.ExecContext(ctx,"UPDATE compliance_publication_fences SET sequence=$2,revocation_epoch=$3,policy_digest=$4,expires_at=$5 WHERE scope=$1",scope,current.Sequence,current.RevocationEpoch,current.PolicyDigest,current.ExpiresAt);e!=nil{t.Fatal(e)}
 root,e:=OpenPostgreSQLPublicationStore(os.Getenv("COMPLIANCE_POSTGRES_TEST_DSN"));if e!=nil{t.Fatal(e)};defer root.DB.Close()
 suffix:=strconv.FormatInt(time.Now().UnixNano(),10);role:="r11_runtime_"+suffix
 if _,e=root.DB.ExecContext(ctx,"CREATE ROLE "+pq.QuoteIdentifier(role)+" LOGIN NOINHERIT NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE PASSWORD 'r11-isolated-test-only'");e!=nil{t.Fatal(e)}
 defer root.DB.Exec("DROP ROLE IF EXISTS "+pq.QuoteIdentifier(role))
 makeTarget:=func(label string)(*sql.DB,string,string){
  name:="compliance_recovery_"+label+"_"+suffix
  if _,e=root.DB.ExecContext(ctx,"CREATE DATABASE "+pq.QuoteIdentifier(name));e!=nil{t.Fatal(e)}
  u,_:=url.Parse(os.Getenv("COMPLIANCE_POSTGRES_TEST_DSN"));u.Path="/"+name
  db,e:=OpenR11PostgresSQL(u.String());if e!=nil{t.Fatal(e)}
  t.Cleanup(func(){root2,_:=OpenPostgreSQLPublicationStore(os.Getenv("COMPLIANCE_POSTGRES_TEST_DSN"));if root2!=nil{db.Close();root2.DB.Exec("DROP DATABASE "+pq.QuoteIdentifier(name)+" WITH (FORCE)");root2.DB.Exec("DROP ROLE IF EXISTS "+pq.QuoteIdentifier(role));root2.DB.Close()}})
  return db,u.String(),name
 }
 target,td,_:=makeTarget("accepted");targetID,e:=R11TargetDigest(ctx,target);if e!=nil{t.Fatal(e)}
 recoveryDSN:=os.Getenv("COMP_R03_RECOVERY_POSTGRES_DSN");if recoveryDSN==""{t.Fatal("separate recovery primary required")}
 extDB,e:=OpenR11PostgresSQL(recoveryDSN);if e!=nil{t.Fatal(e)};defer extDB.Close()
 var appID,extID string
 if base.admin.QueryRowContext(ctx,"SELECT system_identifier::text FROM pg_control_system()").Scan(&appID)!=nil||extDB.QueryRowContext(ctx,"SELECT system_identifier::text FROM pg_control_system()").Scan(&extID)!=nil||appID==extID{t.Fatal("recovery failure domain not independent")}
 if _,e=extDB.ExecContext(ctx,C076ExternalAuthoritySQL);e!=nil{t.Fatal(e)}
 defer func(){extDB.Exec("DELETE FROM c076_release_permits WHERE scope=$1",scope);extDB.Exec("DELETE FROM c076_deletion_journal WHERE scope=$1",scope);extDB.Exec("DELETE FROM c076_authority WHERE scope=$1",scope)}()
 pub,key,_:=ed25519.GenerateKey(rand.Reader)
 sign:=func(cp C076Checkpoint)C076SignedCheckpoint{v:=C076SignedCheckpoint{Checkpoint:cp,Issuer:"recovery-fixture"};v.Signature=ed25519.Sign(key,c076SignedBytes(v));return v}
 first:=sign(C076Checkpoint{Scope:scope,Generation:1,Fence:base.initial,PrivacyReceiptsDigest:Digest(nil)})
 raw,_:=json.Marshal(first);if _,e=extDB.ExecContext(ctx,"INSERT INTO c076_authority(scope,generation,sequence,revocation_epoch,receipt_count,signed_checkpoint) VALUES($1,1,1,1,0,$2)",scope,string(raw));e!=nil{t.Fatal(e)}
 ext:=&C076ExternalPostgres{DB:extDB,IssuerKeys:map[string]ed25519.PublicKey{"recovery-fixture":pub}}
 if e=ext.WithCurrent(ctx,first.Checkpoint,func(context.Context)error{return nil});e!=nil{t.Fatal(e)}
 cp:=C076Checkpoint{Scope:scope,Generation:2,Fence:current,PrivacyReceiptsDigest:r11DeletionDigest(deletions),PrivacyReceiptsCount:3,RecoveryTarget:targetID,BackupSHA256:Digest(dump),ChallengeDigest:commitment,ChallengeCount:2}
 second:=sign(cp)
 if e=ext.AdvanceSignedCheckpoint(ctx,first,second,deletions);e!=nil{t.Fatal(e)}
 if ok,_:=ext.CanServe(ctx,scope,2);ok{t.Fatal("old generation revived")}
 auth:=&C076AuthenticatedAuthority{Backend:ext,Witnesses:ext,TrustedIssuers:ext.IssuerKeys}
 plan:=C076RestorePlan{Scope:scope,BackupSHA256:Digest(dump),CheckpointGeneration:2}
 // Negative restore target and tampered reservation commitment must refuse
 // before loading any archive or issuing an independent permit.
 wrong,wd,_:=makeTarget("wrong")
 rejected:=&R11PostgresRecovery{DB:wrong,DSN:wd,BackupFile:backup,RuntimeRole:role,Scope:base.scope,PublicationScope:scope,Cipher:s.Cipher,Challenges:challenges}
 if C076Restore(ctx,plan,auth,rejected,time.Now().UTC())==nil{t.Fatal("wrong target accepted")}
 if ok,_:=ext.CanServe(ctx,scope,3);ok{t.Fatal("failed recovery permitted")}
 rejectedBackup:=&R11PostgresRecovery{DB:target,DSN:td,BackupFile:backup,RuntimeRole:role,Scope:base.scope,PublicationScope:scope,Cipher:s.Cipher,Challenges:challenges}
 alteredPlan:=plan;alteredPlan.BackupSHA256=Digest([]byte("not independently approved"))
 if C076Restore(ctx,alteredPlan,auth,rejectedBackup,time.Now().UTC())==nil{t.Fatal("unsigned backup selection accepted")}
 if ok,_:=ext.CanServe(ctx,scope,3);ok{t.Fatal("altered backup released")}
 platform:=&R11PostgresRecovery{DB:target,DSN:td,BackupFile:backup,RuntimeRole:role,Scope:base.scope,PublicationScope:scope,Cipher:s.Cipher,Challenges:challenges}
 if e=C076Restore(ctx,plan,auth,platform,time.Now().UTC());e!=nil{t.Fatal("actual isolated restore/tombstone replay failed",e)}
 if ok,e:=ext.CanServe(ctx,scope,3);e!=nil||!ok{t.Fatal("independent restored release",e)}
 u,_:=url.Parse(td);u.User=url.UserPassword(role,"r11-isolated-test-only")
 rt,e:=OpenC072ProductionRuntime(ctx,u.String(),base.scope,scope,s.Cipher,base.authority);if e!=nil{t.Fatal("restricted restored runtime",e)};defer rt.Close()
 rt2,e:=OpenC072ProductionRuntime(ctx,u.String(),base.scope,scope,s.Cipher,base.authority);if e!=nil{t.Fatal("second restored runtime",e)};defer rt2.Close()
 guard:=func(ctx context.Context)error{if ok,e:=ext.CanServe(ctx,scope,3);e!=nil||!ok{return ErrC076UnsafeRestore};return r11CheckServing(ctx,rt.Store.DB,ext,cp,3)}
 rt.Durable.recoveryGuard=guard;rt2.Durable.recoveryGuard=guard
 if e=guard(ctx);e!=nil{t.Fatal("target-bound current serving check",e)}
 if e=r11CheckServing(ctx,base.admin,ext,cp,3);e==nil{t.Fatal("old database supplied new generation")}
 if v,e:=rt.Durable.Load(ctx,scope);e!=nil||!r03SameFence(v,current){t.Fatal("revoked policy revived",e)}
 var n int
 for _,q:=range []string{"SELECT count(*) FROM compliance_author_versions WHERE draft_id='erase-draft'","SELECT count(*) FROM compliance_review_versions WHERE draft_id='erase-draft'","SELECT count(*) FROM compliance_auditor_access WHERE id::text='"+auditID+"'","SELECT count(*) FROM compliance_durable_jobs WHERE id='erase-job'"}{if target.QueryRowContext(ctx,q).Scan(&n)!=nil||n!=0{t.Fatal("deleted object restored",q)}}
 if target.QueryRowContext(ctx,"SELECT count(*) FROM compliance_recovery_tombstones WHERE scope=$1",scope).Scan(&n)!=nil||n!=3{t.Fatal("recovered tombstone count")}
 if target.QueryRowContext(ctx,"SELECT count(*) FROM compliance_privacy_receipts WHERE scope=$1",scope).Scan(&n)!=nil||n!=0{t.Fatal("fabricated historical purge receipt")}
 if _,e=(C064PostgreSQLDrafts{DB:rt.Store.DB,Cipher:s.Cipher}).Load(ctx,base.scope,"retain-draft","author-owner",1);e!=nil{t.Fatal("nondeleted encrypted draft lost",e)}
 for _,c:=range []string{challenge1,challenge2}{if rt.Durable.ReserveChallenge(ctx,base.scope.Tenant,"DOOBR",c,Digest(nil))==nil{t.Fatal("restored challenge replay")}}
 if rt.Durable.Enqueue(ctx,"erase-job","COLLECTION",map[string]string{"source":"revived"},old,3)==nil{t.Fatal("tombstoned job reused")}
 if rt.Durable.FinishJob(ctx,leader,stale,true)==nil{t.Fatal("old generation lease committed")}
 var state string;if target.QueryRowContext(ctx,"SELECT state FROM compliance_durable_jobs WHERE id='pending-job'").Scan(&state)!=nil||state!="DEAD"{t.Fatal("unreconciled pending side effect resumed")}
 // Advance the independent generation without modifying the restored DB.
 // Every instance must deny even if it retained a previously valid fence.
 thirdCP:=cp;thirdCP.Generation=3;thirdCP.Fence.Sequence++;thirdCP.Fence.RevocationEpoch++;thirdCP.Fence.PolicyDigest=Digest([]byte("further withdrawal"))
 invalidCP:=thirdCP;invalidCP.BackupSHA256=Digest([]byte("changed restore anchor"));if ext.AdvanceSignedCheckpoint(ctx,second,sign(invalidCP),nil)==nil{t.Fatal("same-target anchor substitution")}
 third:=sign(thirdCP);if e=ext.AdvanceSignedCheckpoint(ctx,second,third,nil);e!=nil{t.Fatal(e)}
 var wg sync.WaitGroup;var accepted atomic.Int32
 for i:=0;i<12;i++{wg.Add(1);go func(i int){defer wg.Done();r:=rt;if i%2==1{r=rt2};if r.Durable.ReserveChallenge(ctx,base.scope.Tenant,"DOOBR",Digest([]byte(strconv.Itoa(i))),Digest(nil))==nil{accepted.Add(1)}}(i)};wg.Wait()
 if accepted.Load()!=0{t.Fatal("superseded instance wrote after checkpoint advance")}
 // A legitimately reviewed subsequent publication on the same restored
 // target must not require another disaster restore. It needs the exact
 // newer fence and a newly committed independent serving permit.
 if e=ext.WithCurrent(ctx,thirdCP,func(context.Context)error{return nil});e!=nil{t.Fatal(e)}
 if e=r11CheckServing(ctx,rt.Store.DB,ext,thirdCP,4);e==nil{t.Fatal("new permit admitted stale local publication")}
 if _,e=target.ExecContext(ctx,"UPDATE compliance_publication_fences SET sequence=$2,revocation_epoch=$3,policy_digest=$4 WHERE scope=$1",scope,thirdCP.Fence.Sequence,thirdCP.Fence.RevocationEpoch,thirdCP.Fence.PolicyDigest);e!=nil{t.Fatal(e)}
 if ok,e:=ext.CanServe(ctx,scope,4);e!=nil||!ok{t.Fatal("new independently released generation",e)}
 if e=r11CheckServing(ctx,rt.Store.DB,ext,thirdCP,4);e!=nil{t.Fatal("legitimate subsequent generation denied",e)}
 if e=guard(ctx);e==nil{t.Fatal("old generation revived after new release")}
 outage,e:=OpenR11PostgresSQL(recoveryDSN);if e!=nil{t.Fatal(e)};outage.Close();ext.DB=outage
 if ok,e:=ext.CanServe(ctx,scope,4);e==nil||ok{t.Fatal("permissive recovery outage")}
 if e=r11CheckServing(ctx,rt.Store.DB,ext,thirdCP,4);e==nil{t.Fatal("permissive witness outage")}
 t.Log("PASS: native TLS/SCRAM-bound backup, separate recovery primary, actual source privacy purge, isolated restore, 3 tombstones, exact challenge replay, encrypted retained evidence, stale leases, 12 concurrent stale generation denials, outage denial")
}
func TestR11NativeAuthenticationProfile(t *testing.T){
 dsn:=os.Getenv("COMPLIANCE_POSTGRES_TEST_DSN");if dsn==""{t.Fatal("PostgreSQL required")}
 ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second);defer cancel()
 env,e:=r11NativeEnv(dsn);if e!=nil{t.Fatal(e)}
 if !strings.Contains(strings.Join(env,"\n"),"PGCHANNELBINDING=require"){t.Fatal("native channel binding not mandatory")}
 cmd:=exec.CommandContext(ctx,"psql","--no-psqlrc","--no-password","--tuples-only","--no-align","--command","SELECT ssl AND NOT pg_is_in_recovery() FROM pg_stat_ssl WHERE pid=pg_backend_pid()");cmd.Env=env
 b,e:=cmd.Output();if e!=nil||strings.TrimSpace(string(b))!="t"{t.Fatal("native SCRAM+TLS profile",e)}
 u,_:=url.Parse(dsn);q:=u.Query();q.Set("sslrootcert","/nonexistent-r11-ca");u.RawQuery=q.Encode();if _,e=r11NativeEnv(u.String());e==nil{t.Fatal("missing CA accepted")}
 q=u.Query();q.Set("sslmode","disable");u.RawQuery=q.Encode();if _,e=r11NativeEnv(u.String());e==nil{t.Fatal("insecure native DSN")}
 // Existing Go lib/pq cannot consume channel_binding. Deny unsupported DSNs
 // instead of removing the operator's explicitly requested requirement.
 u,_=url.Parse(dsn);q=u.Query();q.Set("channel_binding","require");u.RawQuery=q.Encode();if (ValidProductionDSN(u.String())==nil)!=R11StrictPostgres{t.Fatal("channel binding driver selection mismatch")}
}
