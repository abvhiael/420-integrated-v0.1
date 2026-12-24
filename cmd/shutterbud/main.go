package main
import(
 "context"
 "database/sql"
 "encoding/base64"
 "encoding/json"
 "log"
 "net"
 "net/http"
 "net/url"
 "os"
 "os/signal"
 "syscall"
 "strconv"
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
 if os.Getenv("SB_COMMUNICATION_MODE")=="approved"{if e=h.ConfigureCommunication(sb.CommunicationConfig{SearchOrigin:required("SB_SEARCH_ORIGIN"),NoticeURL:required("SB_NOTICE_URL"),NoticeCredential:required("SB_NOTICE_CREDENTIAL"),SourceCredential:required("SB_NOTICE_SOURCE_CREDENTIAL"),NoticeReceiptKey:secret("SB_NOTICE_RECEIPT_KEY")});e!=nil{log.Fatal("communication configuration rejected")}}
 if os.Getenv("SB_MESSENGER_MODE")=="approved"{var chain uint64;var err error;chain,err=strconv.ParseUint(required("SB_MESSENGER_CHAIN_ID"),10,64);if err!=nil{log.Fatal("invalid Messenger chain")};if e=h.ConfigureMessenger(sb.MessengerConfig{Origin:required("SB_MESSENGER_ORIGIN"),ManifestSHA256:required("SB_MESSENGER_MANIFEST_SHA256"),KeyID:required("SB_MESSENGER_KEY_ID"),DeviceProofKey:required("SB_MESSENGER_DEVICE_PROOF_KEY"),SourceCredential:required("SB_MESSENGER_SOURCE_CREDENTIAL"),ChainID:chain,ReceiptKey:secret("SB_MESSENGER_RECEIPT_KEY"),IngressKey:secret("SB_MESSENGER_INGRESS_KEY")});e!=nil{log.Fatal("Messenger configuration rejected")}}
 // Restricted executable may project previously earned canonical rewards
 // only with an explicit operator-owned configuration. New source review
 // requires canonical Media composition, never the restricted fallback.
 if path:=os.Getenv("SB_REWARD_PROJECTION_CONFIG");path!=""{
  st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()>65536{log.Fatal("unsafe reward configuration")}
  raw,e:=os.ReadFile(path);var c sb.RewardConfig;if e!=nil||json.Unmarshal(raw,&c)!=nil||h.ConfigureRewards(c)!=nil{log.Fatal("reward configuration rejected")}
 }
 if path:=os.Getenv("SB_SPONSORED_CONFIG");path!=""{
  st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()>90*1024*1024{log.Fatal("unsafe sponsored configuration")}
  raw,e:=os.ReadFile(path);var c sb.SponsoredConfig;if e!=nil||json.Unmarshal(raw,&c)!=nil{log.Fatal("invalid sponsored configuration")}
  rawDSN:=required("SB_SPONSORED_IDENTITY_READONLY_DSN");u,e:=url.Parse(rawDSN);if e!=nil||u.User==nil||u.Hostname()==""||u.Path!="/account420"||(u.Scheme!="postgres"&&u.Scheme!="postgresql")||u.Fragment!=""||u.Query().Get("sslmode")!="verify-full"{log.Fatal("unsafe identity reader configuration")}
  for k,v:=range u.Query(){if len(v)!=1||(k!="sslmode"&&k!="sslrootcert"&&k!="connect_timeout"&&k!="application_name"){log.Fatal("unsafe identity database option")}}
  reader,e:=sql.Open("postgres",rawDSN);if e!=nil{log.Fatal("identity reader unavailable")};defer reader.Close();reader.SetMaxOpenConns(4);c.Identity=reader
  if h.ConfigureSponsored(c)!=nil{log.Fatal("sponsored configuration rejected")}
 }
 if path:=os.Getenv("SB_COMMERCE_CONFIG");path!=""{
  st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()>65536{log.Fatal("unsafe commerce configuration")}
  raw,e:=os.ReadFile(path);var c sb.CommerceConfig;if e!=nil||json.Unmarshal(raw,&c)!=nil{log.Fatal("invalid commerce configuration")}
  dsn:=required("SB_COMMERCE_IDENTITY_READONLY_DSN");u,e:=url.Parse(dsn);if e!=nil||u.User==nil||u.Hostname()==""||u.Path!="/account420"||(u.Scheme!="postgres"&&u.Scheme!="postgresql")||u.Fragment!=""||u.Query().Get("sslmode")!="verify-full"{log.Fatal("unsafe commerce identity reader configuration")}
  for k,v:=range u.Query(){if len(v)!=1||(k!="sslmode"&&k!="sslrootcert"&&k!="connect_timeout"&&k!="application_name"){log.Fatal("unsafe identity database option")}}
  reader,e:=sql.Open("postgres",dsn);if e!=nil{log.Fatal("commerce identity reader unavailable")};defer reader.Close();reader.SetMaxOpenConns(4);c.Identity=reader
  if h.ConfigureCommerce(c)!=nil{log.Fatal("commerce configuration rejected")}
 }
 if os.Getenv("SB_LIVE_MODE")=="approved"{path:=required("SB_LIVE_CONFIG");st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()>65536{log.Fatal("unsafe live configuration")};raw,e:=os.ReadFile(path);var c sb.LiveConfig;if e!=nil||json.Unmarshal(raw,&c)!=nil||h.ConfigureLive(c)!=nil{log.Fatal("live configuration rejected")}}
 if path:=os.Getenv("SB_SAFETY_CONFIG");path!=""{st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()>65536{log.Fatal("unsafe safety configuration")};raw,e:=os.ReadFile(path);var c sb.SafetyConfig;if e!=nil||json.Unmarshal(raw,&c)!=nil||h.ConfigureSafety(c)!=nil{log.Fatal("safety configuration rejected")}}
 if path:=os.Getenv("SB_ECOSYSTEM_REGISTRY_CONFIG");path!=""{st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()>65536{log.Fatal("unsafe ecosystem configuration")};raw,e:=os.ReadFile(path);var c sb.EcosystemRegistryConfig;if e!=nil||json.Unmarshal(raw,&c)!=nil||h.ConfigureEcosystemRegistry(c)!=nil{log.Fatal("ecosystem configuration rejected")}}
 cancel();listener,e:=net.Listen("tcp","127.0.0.1:10000");if e!=nil{log.Fatal("listener failed")}
 server:=&http.Server{Handler:h,ReadHeaderTimeout:5*time.Second,ReadTimeout:12*time.Second,WriteTimeout:45*time.Second,IdleTimeout:30*time.Second,MaxHeaderBytes:16384}
 go func(){tick:=time.NewTicker(time.Minute);defer tick.Stop();for{c,done:=context.WithTimeout(ctx,10*time.Second);if h.RunDue(c)!=nil{log.Print("publication scheduler unavailable")};if sb.RunVisualRetention(c,db)!=nil{log.Print("visual retention unavailable")};if h.RunLiveRetention(c)!=nil{log.Print("live retention unavailable")};if h.PurgeSafety(c)!=nil{log.Print("safety retention unavailable")};if h.PurgeExperience(c)!=nil{log.Print("experience retention unavailable")};if sb.PurgeSponsored(c,db)!=nil{log.Print("sponsored retention unavailable")};_ =g.Purge(c);done();if os.Getenv("SB_COMMUNICATION_MODE")=="approved"{n,finish:=context.WithTimeout(ctx,20*time.Second);if h.RunNoticeDelivery(n)!=nil{log.Print("notice delivery unavailable")};finish()};select{case <-ctx.Done():return;case <-tick.C:}}}()
 go func(){<-ctx.Done();c,done:=context.WithTimeout(context.Background(),10*time.Second);defer done();_ =server.Shutdown(c)}()
 if e=server.Serve(listener);e!=nil&&e!=http.ErrServerClosed{log.Fatal("listener failed")}
}
