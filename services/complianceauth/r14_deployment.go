package complianceauth

import (
 "context"
 "crypto/sha256"
 "crypto/tls"
 "crypto/x509"
 "encoding/hex"
 "encoding/json"
 "errors"
 "io"
 "net"
 "net/http"
 "net/url"
 "os"
 "path/filepath"
 "strings"
 "time"
)

var ErrR14Deployment=errors.New("deployment operation refused")

// Probes connect only to the local listener, validate the configured TLS name,
// and never translate a public-only readiness response into operational readiness.
func R14Probe(c R03Config,kind,ca string)error{
 if kind!="live"&&kind!="ready"{return ErrR14Deployment}
 _,port,e:=net.SplitHostPort(c.Listen);if e!=nil{return ErrR14Deployment}
 local:=net.JoinHostPort("127.0.0.1",port)
 endpoint:="http://"+local
 transport:=&http.Transport{DialContext:func(ctx context.Context,_,_ string)(net.Conn,error){return (&net.Dialer{Timeout:2*time.Second}).DialContext(ctx,"tcp",local)}}
 defer transport.CloseIdleConnections()
 if c.TLSCertificate!=""{
  if !filepath.IsAbs(ca){return ErrR14Deployment}
  raw,e:=os.ReadFile(ca);if e!=nil||len(raw)>1<<20{return ErrR14Deployment}
  roots:=x509.NewCertPool();if !roots.AppendCertsFromPEM(raw){return ErrR14Deployment}
  endpoint=c.Origin;if !r03Origin(endpoint){return ErrR14Deployment}
  transport.TLSClientConfig=&tls.Config{RootCAs:roots,MinVersion:tls.VersionTLS13}
 }else if c.Mode!="public-only"||ca!=""{return ErrR14Deployment}
 client:=&http.Client{Transport:transport,Timeout:12*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return ErrR14Deployment}}
 r,e:=client.Get(endpoint+"/health/"+kind);if e!=nil{return ErrR14Deployment};defer r.Body.Close()
 raw,e:=io.ReadAll(io.LimitReader(r.Body,4097));var v struct{Ready bool;Mode string;Operational bool}
 if e!=nil||len(raw)>4096||r.StatusCode!=200||c064JSON(raw,&v)!=nil||!v.Ready||v.Mode!=c.Mode||v.Operational!=(kind=="ready"&&c.Mode=="operational"){return ErrR14Deployment}
 return nil
}

func R14MigrationInventory()([]byte,error){return r11MigrationInventory()}
func r14Private(path string,limit int64)([]byte,error){
 if !filepath.IsAbs(path){return nil,ErrR14Deployment}
 f,e:=os.Open(path);if e!=nil{return nil,ErrR14Deployment};defer f.Close()
 s,e:=f.Stat();if e!=nil||!s.Mode().IsRegular()||s.Mode().Perm()&0077!=0||s.Size()<1||s.Size()>limit{return nil,ErrR14Deployment}
 b,e:=io.ReadAll(io.LimitReader(f,limit+1));if e!=nil||int64(len(b))!=s.Size(){return nil,ErrR14Deployment};return b,nil
}
type R14MigrationConfig struct{
 DSNFile,EncryptionKeysFile,ExpectedCluster,ExpectedDatabase,RuntimeRole,PublicationScope,MigrationInventorySHA256 string
 Scope C064AuthorScope
 MaintenanceApproved,Isolated bool
 BackupFile,BackupSHA256 string
}
func R14Migrate(ctx context.Context,path string)error{
 if !R11StrictPostgres||ctx==nil||ctx.Err()!=nil{return ErrR14Deployment}
 b,e:=r14Private(path,64<<10);var cfg R14MigrationConfig
 if e!=nil||c064JSON(b,&cfg)!=nil||!cfg.MaintenanceApproved||!cfg.Isolated||!c064ID.MatchString(cfg.RuntimeRole)||!c051Scope(cfg.Scope.Tenant)||!c051Scope(cfg.Scope.Domain)||!c051Scope(cfg.Scope.Jurisdiction)||cfg.PublicationScope!=controlScope("production",cfg.Scope.Domain,cfg.Scope.Jurisdiction)||cfg.ExpectedCluster==""||cfg.ExpectedDatabase==""{return ErrR14Deployment}
 inventory,e:=R14MigrationInventory();if e!=nil||Digest(inventory)!=cfg.MigrationInventorySHA256{return ErrR14Deployment}
 raw,e:=r14Private(cfg.DSNFile,8192);if e!=nil{return ErrR14Deployment}
 dsn:=strings.TrimSpace(string(raw));u,e:=url.Parse(dsn);if e!=nil||ValidProductionDSN(dsn)!=nil||strings.TrimPrefix(u.Path,"/")!=cfg.ExpectedDatabase||u.User.Username()==cfg.RuntimeRole{return ErrR14Deployment}
 db,e:=OpenR11PostgresSQL(dsn);if e!=nil{return ErrR14Deployment};defer db.Close()
 var cluster,database string;var primary bool
 if db.QueryRowContext(ctx,"SELECT system_identifier::text,current_database(),NOT pg_is_in_recovery() FROM pg_control_system()").Scan(&cluster,&database,&primary)!=nil||!primary||cluster!=cfg.ExpectedCluster||database!=cfg.ExpectedDatabase{return ErrR14Deployment}
 var exists bool
 if db.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname='public' AND c.relname LIKE 'compliance_%')").Scan(&exists)!=nil{return ErrR14Deployment}
 if exists{
  // Existing data requires an externally approved, privately mounted native
  // backup. This checks bytes, not the independent provenance of the backup.
  backup,e:=r14Private(cfg.BackupFile,256<<20);if e!=nil||len(backup)<5||string(backup[:5])!="PGDMP"||Digest(backup)!=cfg.BackupSHA256{return ErrR14Deployment}
 }
 kb,e:=r14Private(cfg.EncryptionKeysFile,64<<10);var keys struct{Active string;Material map[string][]byte}
 if e!=nil||c064JSON(kb,&keys)!=nil{return ErrR14Deployment}
 cipher,e:=NewC071Cipher(keys.Active,keys.Material);if e!=nil{return ErrR14Deployment}
 if MigrateC071Database(ctx,db,cipher)!=nil||BindC071RuntimeRole(ctx,db,cfg.RuntimeRole,cfg.Scope,cfg.PublicationScope)!=nil{return ErrR14Deployment}
 if _,e=db.ExecContext(ctx,"GRANT EXECUTE ON FUNCTION pg_catalog.pg_control_system() TO "+quoteR14Identifier(cfg.RuntimeRole));e!=nil{return ErrR14Deployment}
 if r11VerifyMigrationPrefix(ctx,db,true)!=nil{return ErrR14Deployment};return nil
}
func quoteR14Identifier(s string)string{return "\""+strings.ReplaceAll(s,"\"","\"\"")+"\""}

// Monitoring is a read-only maintenance operation, isolated from public HTTP.
// No scope, source URL, identity, raw evidence or secret appears in its output.
type R14MonitorConfig struct{
 DSNFile,Scope string
 Limits map[C077Metric]struct{Warn,Critical float64;MaxAgeSeconds int}
}
func R14Monitor(ctx context.Context,path string)([]byte,error){
 if !R11StrictPostgres{return nil,ErrR14Deployment}
 raw,e:=r14Private(path,64<<10);var c R14MonitorConfig
 if e!=nil||c064JSON(raw,&c)!=nil||!c051Scope(c.Scope)||len(c.Limits)!=len(c077Metrics){return nil,ErrR14Deployment}
 limits:=map[C077Metric]C077Threshold{}
 for k,v:=range c.Limits{if !c077Known(k)||!c077Finite(v.Warn)||!c077Finite(v.Critical)||v.Warn<0||v.Critical<=v.Warn||v.MaxAgeSeconds<1||v.MaxAgeSeconds>86400{return nil,ErrR14Deployment};limits[k]=C077Threshold{Warn:v.Warn,Critical:v.Critical,MaxAge:time.Duration(v.MaxAgeSeconds)*time.Second}}
 raw,e=r14Private(c.DSNFile,8192);if e!=nil{return nil,ErrR14Deployment}
 db,e:=OpenR11PostgresSQL(strings.TrimSpace(string(raw)));if e!=nil{return nil,ErrR14Deployment};defer db.Close()
 var safe bool
 if db.QueryRowContext(ctx,"SELECT NOT (rolsuper OR rolbypassrls OR rolcreaterole OR rolcreatedb) AND NOT EXISTS(SELECT 1 FROM pg_auth_members WHERE member=pg_roles.oid) AND NOT has_table_privilege(current_user,'public.compliance_monitoring','INSERT,UPDATE,DELETE,TRUNCATE') FROM pg_roles WHERE rolname=current_user").Scan(&safe)!=nil||!safe{return nil,ErrR14Deployment}
 snap,e:=(C077Monitor{Source:C077SQLStore{DB:db},Limits:limits,Now:time.Now}).EvaluateC077(ctx,c.Scope);if e!=nil{return nil,ErrR14Deployment}
 return json.Marshal(struct{Overall string;Readings []C077Reading}{snap.Overall,snap.Readings})
}
func R14InventoryDigest() (string,error){b,e:=R14MigrationInventory();if e!=nil{return "",e};h:=sha256.Sum256(b);return hex.EncodeToString(h[:]),nil}
