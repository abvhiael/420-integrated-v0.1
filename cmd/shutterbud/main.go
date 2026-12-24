package main
import(
 "context"
 "database/sql"
 "encoding/base64"
 "log"
 "net"
 "net/http"
 "net/url"
 "os"
 "os/signal"
 "syscall"
 "time"
 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
 sb "github.com/420integrated/420-integrated/services/shutterbud"
 _ "github.com/lib/pq"
)
func required(k string)string{v:=os.Getenv(k);if v==""{log.Fatal("missing "+k)};return v}
func database(k string)*sql.DB{
 raw:=required(k);u,e:=url.Parse(raw);if e!=nil||u.User==nil||u.Hostname()==""||u.Path!="/shutterbud"||(u.Scheme!="postgres"&&u.Scheme!="postgresql")||u.Fragment!=""||u.Query().Get("sslmode")!="verify-full"{log.Fatal("unsafe dedicated database configuration")}
 for k,v:=range u.Query(){if len(v)!=1||(k!="sslmode"&&k!="sslrootcert"&&k!="connect_timeout"&&k!="application_name"){log.Fatal("unsafe database option")}}
 db,e:=sql.Open("postgres",raw);if e!=nil{log.Fatal("database unavailable")};db.SetMaxOpenConns(12);db.SetMaxIdleConns(4);db.SetConnMaxLifetime(10*time.Minute);return db
}
func secret(k string)[]byte{b,e:=base64.RawURLEncoding.Strict().DecodeString(required(k));if e!=nil||len(b)!=32{log.Fatal("invalid "+k)};return b}
func main(){
 ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer stop()
 preflight,cancel:=context.WithTimeout(ctx,30*time.Second);defer cancel()
 if len(os.Args)==2&&os.Args[1]=="migrate"{db:=database("SB_MIGRATION_DATABASE_URL");defer db.Close();if sb.Migrate(preflight,db)!=nil{log.Fatal("migration failed")};return}
 if len(os.Args)!=1||required("SB_MODE")!="restricted-acceptance"||required("SB_ORIGIN")!=sb.Origin||required("SB_TLS_TERMINATION")!="trusted-loopback-proxy"{log.Fatal("explicit restricted account activation required")}
 if sb.VideoToolsReady()!=nil{log.Fatal("required isolated video decoder tools unavailable")}
 db:=database("SB_DATABASE_URL");defer db.Close()
 g,e:=gateway.New(gateway.Config{AppID:sb.AppID,DB:db,ClientSecret:secret("SB_CLIENT_SECRET"),SessionKey:secret("SB_SESSION_KEY"),TrustedTLSProxy:true});if e!=nil{log.Fatal("gateway configuration rejected")}
 h,e:=sb.New(preflight,db,g);if e!=nil{log.Fatal("unsafe account schema/grants")}
 cancel();listener,e:=net.Listen("tcp","127.0.0.1:10000");if e!=nil{log.Fatal("listener failed")}
 server:=&http.Server{Handler:h,ReadHeaderTimeout:5*time.Second,ReadTimeout:12*time.Second,WriteTimeout:45*time.Second,IdleTimeout:30*time.Second,MaxHeaderBytes:16384}
 go func(){tick:=time.NewTicker(time.Minute);defer tick.Stop();for{c,done:=context.WithTimeout(ctx,10*time.Second);if sb.RunDue(c,db)!=nil{log.Print("publication scheduler unavailable")};if sb.RunVisualRetention(c,db)!=nil{log.Print("visual retention unavailable")};_ =g.Purge(c);done();select{case <-ctx.Done():return;case <-tick.C:}}}()
 go func(){<-ctx.Done();c,done:=context.WithTimeout(context.Background(),10*time.Second);defer done();_ =server.Shutdown(c)}()
 if e=server.Serve(listener);e!=nil&&e!=http.ErrServerClosed{log.Fatal("listener failed")}
}
