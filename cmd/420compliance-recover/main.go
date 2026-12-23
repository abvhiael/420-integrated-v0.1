// Offline recovery control-plane entry point. Not part of the public API.
package main
import (
 "context"
 "crypto/ed25519"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "os"
 "strings"
 "time"

 c "github.com/420integrated/420-integrated/services/complianceauth"
)
type config struct{
 TargetDSNFile,AuthorityDSNFile,EncryptionKeysFile,ChallengesFile string
 BackupFile,BackupSHA256,PublicationScope,RuntimeRole,Issuer string
 IssuerPublicKey []byte
 Scope c.C064AuthorScope
 CheckpointGeneration uint64
}
type keys struct{Active string;Material map[string][]byte}
func private(path string,limit int64)([]byte,error){
 f,e:=os.Open(path);if e!=nil{return nil,e};defer f.Close()
 s,e:=f.Stat();if e!=nil||!s.Mode().IsRegular()||s.Mode().Perm()&0077!=0||s.Size()<1||s.Size()>limit{return nil,errors.New("private input required")}
 return io.ReadAll(io.LimitReader(f,limit+1))
}
func run(path string)error{
 if !c.R11StrictPostgres{return errors.New("strict PostgreSQL build required")}
 raw,e:=private(path,64<<10);if e!=nil{return e};var v config
 if json.Unmarshal(raw,&v)!=nil||len(v.IssuerPublicKey)!=ed25519.PublicKeySize{return errors.New("invalid recovery configuration")}
 t,e:=private(v.TargetDSNFile,8192);if e!=nil{return e};a,e:=private(v.AuthorityDSNFile,8192);if e!=nil{return e}
 td,ad:=strings.TrimSpace(string(t)),strings.TrimSpace(string(a));if c.ValidProductionDSN(td)!=nil||c.ValidProductionDSN(ad)!=nil{return errors.New("invalid recovery connection")}
 ctx,cancel:=context.WithTimeout(context.Background(),10*time.Minute);defer cancel()
 target,e:=c.OpenR11PostgresSQL(td);if e!=nil{return e};defer target.Close();authority,e:=c.OpenR11PostgresSQL(ad);if e!=nil{return e};defer authority.Close()
 var x,y string
 if target.QueryRowContext(ctx,"SELECT system_identifier::text FROM pg_control_system()").Scan(&x)!=nil||authority.QueryRowContext(ctx,"SELECT system_identifier::text FROM pg_control_system()").Scan(&y)!=nil||x==""||y==""||x==y{return errors.New("independent recovery primary required")}
 if len(os.Args)==3&&os.Args[2]=="target-digest"{d,e:=c.R11TargetDigest(ctx,target);if e!=nil{return e};fmt.Println(d);return nil}
 kb,e:=private(v.EncryptionKeysFile,64<<10);if e!=nil{return e};var k keys
 if json.Unmarshal(kb,&k)!=nil{return errors.New("invalid key inventory")}
 cipher,e:=c.NewC071Cipher(k.Active,k.Material);if e!=nil{return e}
 cb,e:=private(v.ChallengesFile,32<<20);if e!=nil{return e};var ch []c.R11Challenge
 if json.Unmarshal(cb,&ch)!=nil{return errors.New("invalid challenge inventory")}
 pubs:=map[string]ed25519.PublicKey{v.Issuer:ed25519.PublicKey(v.IssuerPublicKey)}
 ext:=&c.C076ExternalPostgres{DB:authority,IssuerKeys:pubs};w:=&c.C076AuthenticatedAuthority{Backend:ext,Witnesses:ext,TrustedIssuers:pubs}
 platform:=&c.R11PostgresRecovery{DB:target,DSN:td,BackupFile:v.BackupFile,RuntimeRole:v.RuntimeRole,Scope:v.Scope,PublicationScope:v.PublicationScope,Cipher:cipher,Challenges:ch}
 if e=c.C076Restore(ctx,c.C076RestorePlan{Scope:v.PublicationScope,BackupSHA256:v.BackupSHA256,CheckpointGeneration:v.CheckpointGeneration},w,platform,time.Now().UTC());e!=nil{return e}
 fmt.Println("RECOVERY_RELEASE_COMMITTED: independent generation gate still required");return nil
}
func main(){if len(os.Args)<2||len(os.Args)>3||len(os.Args)==3&&os.Args[2]!="target-digest"{fmt.Fprintln(os.Stderr,"usage: 420compliance-recover private-config.json [target-digest]");os.Exit(2)};if run(os.Args[1])!=nil{fmt.Fprintln(os.Stderr,"recovery refused; retain isolation and inspect approved operator evidence");os.Exit(1)}}
