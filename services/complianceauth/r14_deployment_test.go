package complianceauth

import (
 "bytes"
 "context"
 "encoding/json"
 "net"
 "net/http"
 "net/http/httptest"
 "net/url"
 "os"
 "path/filepath"
 "strconv"
 "strings"
 "testing"
 "time"
 "github.com/lib/pq"
)

func TestR14HealthProbes(t *testing.T){
 c:=r03PublicConfig(t)
 listener,e:=net.Listen("tcp","127.0.0.1:0");if e!=nil{t.Fatal(e)}
 c.Listen=listener.Addr().String()
 ctx,cancel:=context.WithCancel(context.Background())
 r,e:=OpenR03Runtime(ctx,c);if e!=nil{cancel();listener.Close();t.Fatal(e)}
 done:=make(chan error,1);go func(){done<-r.serve(ctx,listener)}()
 defer func(){cancel();if e:=<-done;e!=nil{t.Fatal(e)}}()
 deadline:=time.Now().Add(3*time.Second)
 for R14Probe(c,"ready","")!=nil{if time.Now().After(deadline){t.Fatal("probe startup")};time.Sleep(20*time.Millisecond)}
 if R14Probe(c,"live","")!=nil||R14Probe(c,"bad","")==nil||R14Probe(c,"ready","/not-a-ca")==nil{t.Fatal("probe mode boundary")}
 bad:=c;bad.Mode="operational";if R14Probe(bad,"ready","")==nil{t.Fatal("public-only readiness elevated")}
 fake:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){w.Write([]byte(`{"Ready":true,"Mode":"public-only","Operational":true}`))}));defer fake.Close()
 u,_:=url.Parse(fake.URL);bad=c;bad.Listen=u.Host
 if R14Probe(bad,"ready","")==nil{t.Fatal("contradictory readiness accepted")}
}
func r14Write(t *testing.T,dir,name string,v any)string{
 t.Helper();p:=filepath.Join(dir,name);var b []byte
 switch x:=v.(type){case []byte:b=x;case string:b=[]byte(x);default:var e error;b,e=json.Marshal(v);if e!=nil{t.Fatal(e)}}
 if e:=os.WriteFile(p,b,0600);e!=nil{t.Fatal(e)};return p
}
func TestR14MaintenanceMigrations(t *testing.T){
 raw:=os.Getenv("COMPLIANCE_POSTGRES_TEST_DSN");if raw==""||!R11StrictPostgres{t.Fatal("strict PostgreSQL required")}
 ctx,cancel:=context.WithTimeout(context.Background(),90*time.Second);defer cancel()
 root,e:=OpenR11PostgresSQL(raw);if e!=nil{t.Fatal(e)};defer root.Close()
 suffix:=strconv.FormatInt(time.Now().UnixNano(),10);database:="r14_"+suffix;role:="r14_runtime_"+suffix
 if _,e=root.ExecContext(ctx,"CREATE DATABASE "+pq.QuoteIdentifier(database));e!=nil{t.Fatal(e)}
 defer func(){root.Exec("DROP DATABASE "+pq.QuoteIdentifier(database)+" WITH (FORCE)");root.Exec("DROP ROLE IF EXISTS "+pq.QuoteIdentifier(role))}()
 if _,e=root.ExecContext(ctx,"CREATE ROLE "+pq.QuoteIdentifier(role)+" LOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE PASSWORD 'r14-disposable-fixture'");e!=nil{t.Fatal(e)}
 u,_:=url.Parse(raw);u.Path="/"+database;dsn:=u.String()
 db,e:=OpenR11PostgresSQL(dsn);if e!=nil{t.Fatal(e)};defer db.Close()
 var cluster string;if e=db.QueryRowContext(ctx,"SELECT system_identifier::text FROM pg_control_system()").Scan(&cluster);e!=nil{t.Fatal(e)}
 dir:=t.TempDir();d,e:=R14InventoryDigest();if e!=nil{t.Fatal(e)}
 cfg:=R14MigrationConfig{DSNFile:r14Write(t,dir,"dsn",dsn),EncryptionKeysFile:r14Write(t,dir,"keys",map[string]any{"Active":"test-key","Material":map[string][]byte{"test-key":bytes.Repeat([]byte{7},32)}}),ExpectedCluster:cluster,ExpectedDatabase:database,RuntimeRole:role,Scope:C064AuthorScope{Tenant:"tenant-a",Domain:"delivery",Jurisdiction:"BC"},PublicationScope:controlScope("production","delivery","BC"),MigrationInventorySHA256:d,MaintenanceApproved:true,Isolated:true}
 path:=filepath.Join(dir,"config.json")
 run:=func(v R14MigrationConfig)error{r14Write(t,dir,"config.json",v);return R14Migrate(ctx,path)}
 for _,change:=range []func(*R14MigrationConfig){func(v *R14MigrationConfig){v.ExpectedCluster="wrong"},func(v *R14MigrationConfig){v.ExpectedDatabase="wrong"},func(v *R14MigrationConfig){v.MaintenanceApproved=false},func(v *R14MigrationConfig){v.Isolated=false},func(v *R14MigrationConfig){v.MigrationInventorySHA256=strings.Repeat("0",64)}}{v:=cfg;change(&v);if run(v)==nil{t.Fatal("unsafe migration accepted")}}
 var absent bool;if db.QueryRow("SELECT to_regclass('public.compliance_schema_migrations') IS NULL").Scan(&absent)!=nil||!absent{t.Fatal("rejected migration mutated database")}
 if e=run(cfg);e!=nil{t.Fatal("fresh migration",e)}
 u.User=url.UserPassword(role,"r14-disposable-fixture");runtime,e:=OpenR11PostgresSQL(u.String());if e!=nil{t.Fatal(e)};defer runtime.Close()
 if c071RuntimeBinding(ctx,runtime,cfg.Scope,cfg.PublicationScope)!=nil{t.Fatal("runtime grant boundary")}
 if run(cfg)==nil{t.Fatal("existing database migrated without backup")}
 dump:=r11NativeDump(t,ctx,dsn);cfg.BackupFile=r14Write(t,dir,"backup.dump",dump);cfg.BackupSHA256=Digest(dump)
 if e=run(cfg);e!=nil{t.Fatal("idempotent migration with backup",e)}
 v:=cfg;v.BackupSHA256=strings.Repeat("0",64);if run(v)==nil{t.Fatal("tampered backup accepted")}
 if e=os.Chmod(cfg.DSNFile,0644);e!=nil{t.Fatal(e)};if run(cfg)==nil{t.Fatal("world readable secret accepted")}
 if r11VerifyMigrationPrefix(ctx,db,true)!=nil{t.Fatal("migration ledger changed")}
 t.Log("COMP_R14_MIGRATION_PASS exact target, inventory, backup, restricted grants and secret permissions")
}
func TestR14Monitoring(t *testing.T){
 f:=c072Setup(t);ctx:=f.ctx;var name string;if f.admin.QueryRow("SELECT current_database()").Scan(&name)!=nil{t.Fatal("fixture")}
 role:="r14_monitor_"+strconv.FormatInt(time.Now().UnixNano(),10)
 if _,e:=f.admin.Exec("CREATE ROLE "+pq.QuoteIdentifier(role)+" LOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE PASSWORD 'r14-monitor-fixture'");e!=nil{t.Fatal(e)}
 // Drop the grant and role before the fixture database cleanup.
 defer func(){f.admin.Exec("DROP OWNED BY "+pq.QuoteIdentifier(role));f.admin.Exec("DROP ROLE "+pq.QuoteIdentifier(role))}()
 if _,e:=f.admin.Exec("GRANT USAGE ON SCHEMA public TO "+pq.QuoteIdentifier(role)+"; GRANT SELECT ON public.compliance_monitoring TO "+pq.QuoteIdentifier(role));e!=nil{t.Fatal(e)}
 u,_:=url.Parse(os.Getenv("COMPLIANCE_POSTGRES_TEST_DSN"));u.Path="/"+name;u.User=url.UserPassword(role,"r14-monitor-fixture")
 dir:=t.TempDir();cfg:=R14MonitorConfig{DSNFile:r14Write(t,dir,"dsn",u.String()),Scope:f.initial.Scope,Limits:map[C077Metric]struct{Warn,Critical float64;MaxAgeSeconds int}{}}
 for _,k:=range c077Metrics{cfg.Limits[k]=struct{Warn,Critical float64;MaxAgeSeconds int}{10,20,60}}
 path:=r14Write(t,dir,"monitor.json",cfg)
 b,e:=R14Monitor(ctx,path);if e!=nil||!bytes.Contains(b,[]byte(`"Overall":"CRITICAL"`)){t.Fatal("missing telemetry not critical",e)}
 store:=C077SQLStore{DB:f.admin};for _,k:=range c077Metrics{if e=store.RecordC077(ctx,C077Observation{Metric:k,Scope:cfg.Scope,ObservedAt:time.Now().UTC(),Value:1,Samples:1});e!=nil{t.Fatal(e)}}
 b,e=R14Monitor(ctx,path);if e!=nil||!bytes.Contains(b,[]byte(`"Overall":"OK"`))||bytes.Contains(b,[]byte(cfg.Scope))||bytes.Contains(b,[]byte("r14-monitor-fixture")){t.Fatal("monitor output",e)}
 if _,e=f.admin.Exec("GRANT INSERT ON public.compliance_monitoring TO "+pq.QuoteIdentifier(role));e!=nil{t.Fatal(e)}
 if _,e=R14Monitor(ctx,path);e==nil{t.Fatal("write-capable monitor accepted")}
 t.Log("COMP_R14_MONITOR_PASS missing telemetry critical, read-only aggregate output")
}
