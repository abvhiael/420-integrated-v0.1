//go:build comp_r02_recovery

package compr02_test

import (
 "bytes"
 "context"
 "crypto/ed25519"
 "crypto/rand"
 "database/sql"
 "encoding/json"
 "fmt"
 "net/url"
 "os"
 "os/exec"
 "testing"
 "time"

 c "github.com/420integrated/420-integrated/services/complianceauth"
)

// A disposable logical backup/restore is not physical WAL PITR or independent
// operational infrastructure. The authority DB is not included in this backup.
func TestCOMP_R02LogicalRestoreRejectsRevocation(t *testing.T){
 dsn:=os.Getenv("COMPLIANCE_POSTGRES_TEST_DSN")
 container:=os.Getenv("PG_SERVICE")
 if dsn==""||container==""{t.Fatal("mandatory isolated PostgreSQL fixture absent")}
 ctx,cancel:=context.WithTimeout(context.Background(),90*time.Second);defer cancel()
 authDB,e:=sql.Open("postgres",dsn);if e!=nil{t.Fatal(e)};defer authDB.Close()
 if _,e=authDB.ExecContext(ctx,c.C076ExternalAuthoritySQL);e!=nil{t.Fatal(e)}
 suffix:=fmt.Sprintf("%d",time.Now().UnixNano())
 app,restored:="r02_app_"+suffix,"r02_restore_"+suffix
 for _,db:=range []string{app,restored}{
  if _,e=authDB.ExecContext(ctx,"CREATE DATABASE "+db);e!=nil{t.Fatal(e)}
  defer authDB.Exec("DROP DATABASE "+db+" WITH (FORCE)")
 }
 connect:=func(db string)*c.PostgreSQLPublicationStore{
  u,e:=url.Parse(dsn);if e!=nil{t.Fatal(e)};u.Path="/"+db
  s,e:=c.OpenPostgreSQLPublicationStore(u.String());if e!=nil{t.Fatal(e)};t.Cleanup(func(){s.DB.Close()});return s
 }
 live:=connect(app);if e=live.Migrate(ctx);e!=nil{t.Fatal(e)}
 scope:="r02-"+suffix
 defer func(){
  authDB.Exec("DELETE FROM public.c076_release_permits WHERE scope=$1",scope)
  authDB.Exec("DELETE FROM public.c076_deletion_journal WHERE scope=$1",scope)
  authDB.Exec("DELETE FROM public.c076_authority WHERE scope=$1",scope)
 }()
 pub,priv,e:=ed25519.GenerateKey(rand.Reader);if e!=nil{t.Fatal(e)}
 makeSigned:=func(g uint64,f c.PublicationFence,count uint64,digest string)c.C076SignedCheckpoint{
  v:=c.C076SignedCheckpoint{Checkpoint:c.C076Checkpoint{Scope:scope,Generation:g,Fence:f,PrivacyReceiptsCount:count,PrivacyReceiptsDigest:digest},Issuer:"fixture"}
  b,e:=json.Marshal(v);if e!=nil{t.Fatal(e)};v.Signature=ed25519.Sign(priv,b);return v
 }
 f1:=c.PublicationFence{Scope:scope,Sequence:1,RevocationEpoch:1,PolicyDigest:c.Digest([]byte("before revocation")),DependencyDigest:c.Digest([]byte("dependencies")),ExpiresAt:time.Now().UTC().Truncate(time.Second).Add(time.Hour)}
 if ok,e:=live.Bootstrap(ctx,f1);e!=nil||!ok{t.Fatal("bootstrap",e)}
 first:=makeSigned(1,f1,0,c.Digest(nil));raw,_:=json.Marshal(first)
 if _,e=authDB.ExecContext(ctx,"INSERT INTO public.c076_authority(scope,generation,sequence,revocation_epoch,receipt_count,signed_checkpoint) VALUES($1,1,1,1,0,$2)",scope,raw);e!=nil{t.Fatal(e)}
 adapter:=&c.C076ExternalPostgres{DB:authDB,IssuerKeys:map[string]ed25519.PublicKey{"fixture":pub}}
 authority:=&c.C076AuthenticatedAuthority{Backend:adapter,Witnesses:adapter,TrustedIssuers:adapter.IssuerKeys}
 if e=adapter.WithCurrent(ctx,first.Checkpoint,func(context.Context)error{return nil});e!=nil{t.Fatal(e)}
 if allowed,e:=adapter.CanServe(ctx,scope,2);e!=nil||!allowed{t.Fatal("positive initial permit",e)}
 dump,e:=exec.CommandContext(ctx,"docker","exec",container,"pg_dump","-U","compliance_test","-Fc","-d",app).Output()
 if e!=nil||len(dump)==0{t.Fatal("pg_dump failed",e)}
 t.Logf("logical backup digest=%s bytes=%d",c.Digest(dump),len(dump))
 f2:=f1;f2.Sequence=2;f2.RevocationEpoch=2;f2.PolicyDigest=c.Digest([]byte("after revocation"))
 if ok,e:=live.CompareAndSwap(ctx,scope,f1,f2);e!=nil||!ok{t.Fatal("live fence advance",e)}
 second:=makeSigned(2,f2,1,c.Digest([]byte("JOB:deleted-fixture\x00")))
 if e=adapter.AdvanceSignedCheckpoint(ctx,first,second,[]c.C076Deletion{{Kind:"JOB",Ref:"deleted-fixture"}});e!=nil{t.Fatal(e)}
 cmd:=exec.CommandContext(ctx,"docker","exec","-i",container,"pg_restore","-U","compliance_test","--exit-on-error","-d",restored)
 cmd.Stdin=bytes.NewReader(dump);if output,e:=cmd.CombinedOutput();e!=nil{t.Fatalf("pg_restore: %v %s",e,output)}
 oldDB:=connect(restored)
 old,e:=oldDB.Load(ctx,scope);if e!=nil{t.Fatal(e)};old.ExpiresAt=old.ExpiresAt.UTC()
 if old!=f1{t.Fatal("fixture did not actually restore the stale publication")}
 if e=c.VerifyC076Restore(ctx,authority,c.C076RestoredState{Fence:old,Generation:1,PrivacyReceiptsDigest:first.Checkpoint.PrivacyReceiptsDigest},time.Now().UTC());e==nil{t.Fatal("stale backup accepted")}
 if allowed,e:=adapter.CanServe(ctx,scope,2);e==nil||allowed{t.Fatal("old release generation served")}
 w,e:=authority.RecoverWitness(ctx,scope);if e!=nil||w.Checkpoint!=second.Checkpoint||len(w.Deletions)!=1||w.Deletions[0].Ref!="deleted-fixture"{t.Fatal("non-restored deletion witness missing",e)}
 if e=adapter.WithCurrent(ctx,first.Checkpoint,func(context.Context)error{t.Fatal("stale release callback executed");return nil});e==nil{t.Fatal("stale release accepted")}
 if e=adapter.WithCurrent(ctx,second.Checkpoint,func(context.Context)error{return nil});e!=nil{t.Fatal(e)}
 if allowed,e:=adapter.CanServe(ctx,scope,3);e!=nil||!allowed{t.Fatal("new permit unavailable",e)}
 t.Log("actual logical restore rejected stale fence, retained external tombstone, and invalidated old permit; physical PITR and independent operational acceptance not established")
}
