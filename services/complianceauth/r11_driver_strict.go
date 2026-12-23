//go:build compliance_strict_postgres

package complianceauth

import (
 "context"
 "database/sql"
 "time"
 "net/url"
 "strings"

 "github.com/jackc/pgx/v5"
 "github.com/jackc/pgx/v5/stdlib"
 "github.com/jackc/pgx/v5/pgtype"
)

const R11StrictPostgres = true

// Every newly opened connection must complete certificate-verified TLS and
// SCRAM-SHA-256-PLUS. No legacy-driver, trust, cleartext, MD5 or TLS fallback.
func OpenR11PostgresSQL(dsn string)(*sql.DB,error){
 if ValidProductionDSN(dsn)!=nil{return nil,ErrPublicationStale}
 u,e:=url.Parse(dsn);if e!=nil||u.Path==""||u.Path=="/"||strings.ContainsAny(u.Path,"\x00\r\n")||strings.ContainsAny(u.User.Username(),"\x00\r\n"){return nil,ErrPublicationStale}
 q:=u.Query()
 q.Set("channel_binding","require");q.Set("require_auth","scram-sha-256");q.Set("target_session_attrs","read-write")
 u.RawQuery=q.Encode()
 c,e:=pgx.ParseConfig(u.String())
 if e!=nil||c.Config.ChannelBinding!="require"||c.Config.RequireAuth!="scram-sha-256"||c.Config.TLSConfig==nil||c.Config.TLSConfig.InsecureSkipVerify||len(c.Config.Fallbacks)!=0||c.Config.Host!=u.Hostname()||c.Config.User!=u.User.Username()||c.Config.Database!=strings.TrimPrefix(u.Path,"/"){return nil,ErrPublicationStale}
 // Do not permit PGOPTIONS or service-file settings to change session policy.
 for k:=range c.Config.RuntimeParams{if k!="application_name"{return nil,ErrPublicationStale}}
 // Signed policy fences and receipts compare canonical UTC instants. Keep
 // the same representation on every pooled connection, including reconnects.
 return stdlib.OpenDB(*c,stdlib.OptionAfterConnect(func(_ context.Context,conn *pgx.Conn)error{
  conn.TypeMap().RegisterType(&pgtype.Type{Name:"timestamptz",OID:pgtype.TimestamptzOID,Codec:&pgtype.TimestamptzCodec{ScanLocation:time.UTC}})
  return nil
 })),nil
}
