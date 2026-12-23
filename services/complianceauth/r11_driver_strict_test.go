//go:build compliance_strict_postgres

package complianceauth

import (
 "context"
 "database/sql"
 "net/url"
 "os"
 "testing"
 "time"
)

func TestR11StrictGoAuthentication(t *testing.T){
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second);defer cancel()
 raw:=os.Getenv("COMPLIANCE_POSTGRES_TEST_DSN");if raw==""||!R11StrictPostgres{t.Fatal("strict PostgreSQL fixture required")}
 u,e:=url.Parse(raw);if e!=nil{t.Fatal(e)}
 for _,strict:=range []bool{false,true}{
  v:=*u;if strict{q:=v.Query();q.Set("channel_binding","require");q.Set("require_auth","scram-sha-256");v.RawQuery=q.Encode()}
  db,e:=OpenR11PostgresSQL(v.String());if e!=nil{t.Fatal("strict connection unavailable",e)};var ok bool
  var ts time.Time
  e=db.QueryRowContext(ctx,"SELECT ssl AND NOT pg_is_in_recovery(), TIMESTAMPTZ '2026-12-23 12:34:56.123456+00' FROM pg_stat_ssl WHERE pid=pg_backend_pid()").Scan(&ok,&ts);db.Close();if e!=nil||!ok||ts!=time.Date(2026,12,23,12,34,56,123456000,time.UTC){t.Fatal("strict authenticated TLS or canonical timestamp not established",e)}
 }
 deny:=func(label string,v url.URL){t.Helper();db,e:=OpenR11PostgresSQL(v.String());if e==nil{defer db.Close();e=db.PingContext(ctx)};if e==nil{t.Fatalf("%s accepted",label)}}
 for _,pair:=range [][2]string{{"channel_binding","disable"},{"channel_binding","prefer"},{"require_auth","none"},{"sslmode","disable"},{"sslrootcert","/missing-r11-ca"}}{v:=*u;q:=v.Query();q.Set(pair[0],pair[1]);v.RawQuery=q.Encode();deny(pair[0]+"="+pair[1],v)}
 v:=*u;v.User=url.UserPassword(u.User.Username(),"invalid-r11-password");deny("invalid password",v)
 // The dedicated fixture role is admitted by a hostssl trust rule. The
 // server really accepts it with legacy lib/pq, but strict Go MUST reject it.
 v=*u;v.User=url.UserPassword("r11_trust_probe","unused-probe-password")
 legacy,e:=sql.Open("postgres",v.String());if e!=nil{t.Fatal(e)};if e=legacy.PingContext(ctx);e!=nil{legacy.Close();t.Fatal("trust negative control unavailable",e)};legacy.Close()
 deny("certificate-valid server skipping SCRAM",v)
 t.Log("PASS: strict Go TLS/SCRAM-PLUS, explicit and automatic strict profiles, weak authentication and password/CA downgrade rejected; trust control accepted only by legacy driver")
}
