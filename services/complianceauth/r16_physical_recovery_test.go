package complianceauth

import (
 "context"
 "crypto/ed25519"
 "crypto/rand"
 "encoding/json"
 "net/url"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
 "time"
)

// Test only a disposable cluster, using the same strict native TLS/SCRAM
// connection profile as R11. Never release the physical clone: it predates
// a revocation witnessed in a distinct independently held database.
func TestR16PhysicalRestoreFence(t *testing.T) {
 f:=c072Setup(t)
 ctx,cancel:=context.WithTimeout(context.Background(),4*time.Minute);defer cancel()
 out:=os.Getenv("COMP_R16_OUT");if !filepath.IsAbs(out){t.Fatal("absolute disposable evidence path required")}
 dir:=t.TempDir();target:=filepath.Join(dir,"target");walDir:=filepath.Join(dir,"wal")
 if e:=os.Mkdir(walDir,0700);e!=nil{t.Fatal(e)}
 toolDir:="/usr/lib/postgresql/16/bin"
 run:=func(name string,env []string,args ...string)string{
  t.Helper()
  cmd:=exec.CommandContext(ctx,filepath.Join(toolDir,name),args...);cmd.Env=env
  b,e:=cmd.CombinedOutput();if e!=nil{t.Fatalf("%s failed: %v: %s",name,e,b)}
  return strings.TrimSpace(string(b))
 }
 native,e:=r11NativeEnv(os.Getenv("COMPLIANCE_POSTGRES_TEST_DSN"));if e!=nil{t.Fatal(e)}
 var replicationEnv []string
 for _,v:=range native{if !strings.HasPrefix(v,"PGTARGETSESSIONATTRS="){replicationEnv=append(replicationEnv,v)}}
 var db,role,appID,extID string
 if f.admin.QueryRowContext(ctx,"SELECT current_database(), system_identifier::text FROM pg_control_system()").Scan(&db,&appID)!=nil||f.a.Store.DB.QueryRowContext(ctx,"SELECT current_user").Scan(&role)!=nil{t.Fatal("source identity")}
 extDB,e:=OpenR11PostgresSQL(os.Getenv("COMP_R03_RECOVERY_POSTGRES_DSN"));if e!=nil{t.Fatal(e)};defer extDB.Close()
 if extDB.QueryRowContext(ctx,"SELECT system_identifier::text FROM pg_control_system()").Scan(&extID)!=nil||appID==extID{t.Fatal("independent recovery domain required")}
 if _,e=extDB.ExecContext(ctx,C076ExternalAuthoritySQL);e!=nil{t.Fatal(e)}
 pub,key,_:=ed25519.GenerateKey(rand.Reader)
 sign:=func(g uint64,p PublicationFence)C076SignedCheckpoint{v:=C076SignedCheckpoint{Checkpoint:C076Checkpoint{Scope:p.Scope,Generation:g,Fence:p,PrivacyReceiptsDigest:Digest(nil)},Issuer:"r16-witness"};v.Signature=ed25519.Sign(key,c076SignedBytes(v));return v}
 first:=sign(1,f.initial);b,_:=json.Marshal(first)
 if _,e=extDB.ExecContext(ctx,"INSERT INTO c076_authority(scope,generation,sequence,revocation_epoch,receipt_count,signed_checkpoint) VALUES($1,1,1,1,0,$2)",f.initial.Scope,string(b));e!=nil{t.Fatal(e)}
 ext:=&C076ExternalPostgres{DB:extDB,IssuerKeys:map[string]ed25519.PublicKey{"r16-witness":pub}}
 if e=ext.WithCurrent(ctx,first.Checkpoint,func(context.Context)error{return nil});e!=nil{t.Fatal(e)}
 if e=r11CheckServing(ctx,f.admin,ext,first.Checkpoint,2);e!=nil{t.Fatal("initial guard",e)}
 if _,e=f.admin.ExecContext(ctx,"CREATE TABLE r16_pitr_fixture(id text PRIMARY KEY); INSERT INTO r16_pitr_fixture VALUES ('before-backup')");e!=nil{t.Fatal(e)}
 started:=time.Now()
 run("pg_basebackup",replicationEnv,"--checkpoint=fast","--wal-method=stream","--no-password","--pgdata="+target)
 verify:=run("pg_verifybackup",os.Environ(),target)
 manifest,e:=os.ReadFile(filepath.Join(target,"backup_manifest"));if e!=nil{t.Fatal(e)}
 walLog,e:=os.Create(filepath.Join(out,"wal-receiver.log"));if e!=nil{t.Fatal(e)};defer walLog.Close()
 receiver:=exec.CommandContext(ctx,filepath.Join(toolDir,"pg_receivewal"),"--synchronous","--no-loop","--no-password","--directory="+walDir)
 receiver.Env=append(replicationEnv,"PGAPPNAME=comp-r16-wal");receiver.Stdout=walLog;receiver.Stderr=walLog
 if e=receiver.Start();e!=nil{t.Fatal(e)}
 defer func(){receiver.Process.Signal(os.Interrupt);receiver.Wait()}()
 var streaming bool
 for i:=0;i<20;i++{if f.admin.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM pg_stat_replication WHERE application_name='comp-r16-wal' AND state='streaming')").Scan(&streaming)==nil&&streaming{break};time.Sleep(time.Second)}
 if !streaming{t.Fatal("WAL receiver did not connect")}
 if _,e=f.admin.ExecContext(ctx,"INSERT INTO r16_pitr_fixture VALUES ('after-backup-before-target')");e!=nil{t.Fatal(e)}
 before,after:=Digest([]byte("r16-before")),Digest([]byte("r16-after"))
 if e=f.a.Durable.ReserveChallenge(ctx,f.scope.Tenant,"DOOBR",before,Digest([]byte("before")));e!=nil{t.Fatal(e)}
 tx,e:=f.admin.BeginTx(ctx,nil);if e!=nil{t.Fatal(e)};defer tx.Rollback()
 if _,e=tx.ExecContext(ctx,"INSERT INTO r16_pitr_fixture VALUES ('uncommitted')");e!=nil{t.Fatal(e)}
 var segment string
 if e=f.admin.QueryRowContext(ctx,"SELECT pg_walfile_name(pg_create_restore_point('r16_before_revocation'))").Scan(&segment);e!=nil{t.Fatal(e)}
 if e=tx.Rollback();e!=nil{t.Fatal(e)}
 if _,e=f.admin.ExecContext(ctx,"INSERT INTO r16_pitr_fixture VALUES ('after-target')");e!=nil{t.Fatal(e)}
 if e=f.a.Durable.ReserveChallenge(ctx,f.scope.Tenant,"DOOBR",after,Digest([]byte("after")));e!=nil{t.Fatal(e)}
 current:=f.initial;current.Sequence++;current.RevocationEpoch++;current.PolicyDigest=Digest([]byte("r16-revocation"))
 if _,e=f.admin.ExecContext(ctx,"UPDATE compliance_publication_fences SET sequence=$2,revocation_epoch=$3,policy_digest=$4 WHERE scope=$1",current.Scope,current.Sequence,current.RevocationEpoch,current.PolicyDigest);e!=nil{t.Fatal(e)}
 next:=sign(2,current)
 if e=ext.AdvanceSignedCheckpoint(ctx,first,next,nil);e!=nil{t.Fatal(e)}
 if e=ext.WithCurrent(ctx,next.Checkpoint,func(context.Context)error{return nil});e!=nil{t.Fatal(e)}
 if e=r11CheckServing(ctx,f.admin,ext,next.Checkpoint,3);e!=nil{t.Fatal("current primary guard",e)}
 if _,e=f.admin.ExecContext(ctx,"SELECT pg_switch_wal()");e!=nil{t.Fatal(e)}
 var segmentBytes []byte
 for i:=0;i<30;i++{segmentBytes,e=os.ReadFile(filepath.Join(walDir,segment));if e==nil&&len(segmentBytes)>0{break};time.Sleep(time.Second)}
 if e!=nil||len(segmentBytes)==0{t.Fatal("completed WAL segment absent",e)}
 // Only the temporary test clone receives these recovery settings.
 conf,e:=os.OpenFile(filepath.Join(target,"postgresql.auto.conf"),os.O_APPEND|os.O_WRONLY,0600);if e!=nil{t.Fatal(e)}
 _,e=conf.WriteString("\nrestore_command = 'cp "+walDir+"/%f %p'\nrecovery_target_name = 'r16_before_revocation'\nrecovery_target_action = 'promote'\n");conf.Close();if e!=nil{t.Fatal(e)}
 if e=os.WriteFile(filepath.Join(target,"recovery.signal"),nil,0600);e!=nil{t.Fatal(e)}
 if e=os.WriteFile(filepath.Join(target,"pg_hba.conf"),[]byte("hostssl all all 127.0.0.1/32 scram-sha-256\nhostssl all all ::1/128 scram-sha-256\n"),0600);e!=nil{t.Fatal(e)}
 log:=filepath.Join(out,"physical-postgres.log")
 run("pg_ctl",os.Environ(),"-D",target,"-l",log,"-o","-p 5544 -h 127.0.0.1 -k "+dir+" -c archive_mode=off","-w","-t","45","start")
 defer exec.Command(filepath.Join(toolDir,"pg_ctl"),"-D",target,"-m","immediate","-w","stop").Run()
 u,e:=url.Parse(os.Getenv("COMPLIANCE_POSTGRES_TEST_DSN"));if e!=nil{t.Fatal(e)}
 u.Host="127.0.0.1:5544";u.Path="/"+db
 restored,e:=OpenR11PostgresSQL(u.String());if e!=nil{t.Fatal(e)};defer restored.Close()
 var promoted bool
 for i:=0;i<30;i++{if restored.QueryRowContext(ctx,"SELECT NOT pg_is_in_recovery()").Scan(&promoted)==nil&&promoted{break};time.Sleep(time.Second)}
 if !promoted{t.Fatal("target did not promote")}
 var cloneID string
 if restored.QueryRowContext(ctx,"SELECT system_identifier::text FROM pg_control_system()").Scan(&cloneID)!=nil||cloneID!=appID{t.Fatal("physical clone identity")}
 old,e:=(&PostgreSQLPublicationStore{DB:restored}).Load(ctx,current.Scope);if e!=nil||!r03SameFence(old,f.initial){t.Fatal("pre-revocation fence not restored",e)}
 var present,absent int
 if restored.QueryRowContext(ctx,"SELECT count(*) FROM r16_pitr_fixture WHERE id IN ('before-backup','after-backup-before-target')").Scan(&present)!=nil||present!=2{t.Fatal("WAL target state not recovered")}
 if restored.QueryRowContext(ctx,"SELECT count(*) FROM r16_pitr_fixture WHERE id IN ('after-target','uncommitted')").Scan(&absent)!=nil||absent!=0{t.Fatal("future or uncommitted state recovered")}
 if e=r11CheckServing(ctx,restored,ext,next.Checkpoint,3);e==nil{t.Fatal("stale physical clone accepted current generation")}
 if e=r11CheckServing(ctx,restored,ext,first.Checkpoint,2);e==nil{t.Fatal("superseded witness accepted")}
 u.User=url.UserPassword(role,"c072-disposable-fixture")
 rt,e:=OpenC072ProductionRuntime(ctx,u.String(),f.scope,current.Scope,f.a.Durable.Cipher,f.authority);if e!=nil{t.Fatal(e)};defer rt.Close()
 rt.Durable.recoveryGuard=func(c context.Context)error{return r11CheckServing(c,rt.Store.DB,ext,next.Checkpoint,3)}
 if rt.Durable.ReserveChallenge(ctx,f.scope.Tenant,"DOOBR",after,Digest(nil))==nil||rt.Durable.ReserveChallenge(ctx,f.scope.Tenant,"DOOBR",before,Digest(nil))==nil{t.Fatal("stale clone admitted write or replay")}
 report:=map[string]any{"backup_verified":true,"pg_verifybackup":verify,"backup_manifest_sha256":Digest(manifest),"wal_segment":segment,"wal_sha256":Digest(segmentBytes),"restore_point":"r16_before_revocation","promoted":true,"stale_serving_denied":true,"stale_write_denied":true,"uncommitted_absent":true,"after_target_absent":true,"source_system_identifier":appID,"physical_clone_identifier":cloneID,"independent_system_identifier":extID,"restored_fence":old,"current_fence":current,"elapsed_seconds":time.Since(started).Seconds(),"scope":"disposable physical base backup and streamed WAL, target deliberately not authorized; no operational RPO/RTO or independent live archive claim"}
 b,_=json.MarshalIndent(report,"","  ");if e=os.WriteFile(filepath.Join(out,"physical-recovery.json"),b,0600);e!=nil{t.Fatal(e)}
 t.Log("COMP_R16_PHYSICAL_PASS: verified base backup, named WAL restore point, exact committed state, future/uncommitted rollback, stale independent fence and writes denied")
}
