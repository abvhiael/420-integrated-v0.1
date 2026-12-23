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
 "path/filepath"
 "strings"
 "time"
 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
 ss "github.com/420integrated/420-integrated/services/smoke-signals"
 "github.com/420integrated/420-integrated/internal/smokesafety"
 _ "github.com/lib/pq"
)
func require(k string)string{v:=os.Getenv(k);if v==""{log.Fatal("missing "+k)};return v}
func db(name string)*sql.DB{
 raw:=require(name);u,e:=url.Parse(raw)
 if e!=nil||u.User==nil||u.Hostname()==""||u.Fragment!=""||(u.Scheme!="postgres"&&u.Scheme!="postgresql")||u.Query().Get("sslmode")!="verify-full"||len(u.Query()["sslmode"])!=1{log.Fatal("unsafe database configuration")}
 for k,v:=range u.Query(){if len(v)!=1||(k!="sslmode"&&k!="sslrootcert"&&k!="connect_timeout"&&k!="application_name"){log.Fatal("unsafe database option")}}
 d,e:=sql.Open("postgres",raw);if e!=nil{log.Fatal("database open failed")};d.SetMaxOpenConns(12);d.SetMaxIdleConns(4);d.SetConnMaxLifetime(10*time.Minute);return d
}
// Optional advertising configuration must never take ordinary social access down.
func sponsoredConfig(ctx context.Context,h *ss.Handler,d *sql.DB,path string)*sql.DB{
 st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()>65536{return nil}
 raw,e:=os.ReadFile(path);var cfg ss.SponsoredConfig;if e!=nil||json.Unmarshal(raw,&cfg)!=nil{return nil}
 dsn:=os.Getenv("SS_SPONSORED_IDENTITY_DATABASE_URL");u,e:=url.Parse(dsn)
 if e!=nil||u.User==nil||u.Hostname()==""||u.Fragment!=""||(u.Scheme!="postgres"&&u.Scheme!="postgresql")||u.Query().Get("sslmode")!="verify-full"||len(u.Query()["sslmode"])!=1{return nil}
 for k,v:=range u.Query(){if len(v)!=1||(k!="sslmode"&&k!="sslrootcert"&&k!="connect_timeout"&&k!="application_name"){return nil}}
 identity,e:=sql.Open("postgres",dsn);if e!=nil{return nil};identity.SetMaxOpenConns(4);identity.SetMaxIdleConns(2)
 cfg.Identity=identity;if ss.SponsoredReady(ctx,d)!=nil||h.ConfigureSponsored(cfg)!=nil{identity.Close();return nil};return identity
}
func commerceConfig(ctx context.Context,h *ss.Handler,d *sql.DB,path string)*sql.DB{
 st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()>65536{return nil}
 raw,e:=os.ReadFile(path);var cfg ss.CommerceConfig;if e!=nil||json.Unmarshal(raw,&cfg)!=nil{return nil}
 dsn:=os.Getenv("SS_COMMERCE_IDENTITY_DATABASE_URL");u,e:=url.Parse(dsn)
 if e!=nil||u.User==nil||u.Hostname()==""||u.Fragment!=""||(u.Scheme!="postgres"&&u.Scheme!="postgresql")||u.Query().Get("sslmode")!="verify-full"||len(u.Query()["sslmode"])!=1{return nil}
 for k,v:=range u.Query(){if len(v)!=1||(k!="sslmode"&&k!="sslrootcert"&&k!="connect_timeout"&&k!="application_name"){return nil}}
 identity,e:=sql.Open("postgres",dsn);if e!=nil{return nil};identity.SetMaxOpenConns(4);identity.SetMaxIdleConns(2)
 cfg.Identity=identity;if ss.StudioReady(ctx,d)!=nil||h.ConfigureCommerce(cfg)!=nil{identity.Close();return nil};return identity
}
func secret(k string)[]byte{v,e:=base64.RawURLEncoding.Strict().DecodeString(require(k));if e!=nil||len(v)!=32{log.Fatal("invalid "+k)};return v}
func main(){
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second);defer cancel()
 if len(os.Args)==2&&os.Args[1]=="migrate"{d:=db("SS_OPERATOR_DATABASE_URL");defer d.Close();if gateway.Migrate(ctx,d)!=nil||ss.Migrate(ctx,d)!=nil{log.Fatal("migration failed")};return}
 if len(os.Args)==2&&os.Args[1]=="purge-safety-evidence"{d:=db("SS_OPERATOR_DATABASE_URL");defer d.Close();if _,e:=ss.PurgeSafetyEvidence(ctx,d);e!=nil{log.Fatal("safety retention purge failed")};return}
 if len(os.Args)==3&&os.Args[1]=="suspend"{d:=db("SS_OPERATOR_DATABASE_URL");defer d.Close();if ss.Suspend(ctx,d,os.Args[2])!=nil{log.Fatal("suspension failed")};return}
 if len(os.Args)!=1||require("SS_MODE")!="restricted-acceptance"||require("SS_ORIGIN")!=ss.Origin{log.Fatal("explicit app activation required")}
 d:=db("SS_DATABASE_URL");defer d.Close()
 g,e:=gateway.New(gateway.Config{AppID:ss.AppID,DB:d,ClientSecret:secret("SS_CLIENT_SECRET"),SessionKey:secret("SS_SESSION_KEY"),TrustedTLSProxy:true})
 if e!=nil||g.Ready(ctx)!=nil||ss.Ready(ctx,d)!=nil||ss.PublishingReady(ctx,d)!=nil||ss.SocialReady(ctx,d)!=nil||ss.FeedReady(ctx,d)!=nil||ss.RichReady(ctx,d)!=nil||ss.NotificationsReady(ctx,d)!=nil||ss.MessengerReady(ctx,d)!=nil||ss.RewardsReady(ctx,d)!=nil||ss.StudioReady(ctx,d)!=nil||ss.CommunitiesReady(ctx,d)!=nil||ss.SafetyReady(ctx,d)!=nil||ss.MediaToolsReady()!=nil{log.Fatal("unsafe schema or gateway configuration")}
 h,e:=ss.New(d,g);if e!=nil{log.Fatal("profile handler configuration failed")}
 if a,b:=os.Getenv("SS_SEARCH_PROJECTION_CREDENTIAL"),os.Getenv("SS_ANALYTICS_PROJECTION_CREDENTIAL");a!=""||b!=""{if h.ConfigureEcosystemProjection(ss.EcosystemProjectionConfig{SearchCredential:a,AnalyticsCredential:b})!=nil{log.Print("ecosystem projection disabled: invalid scoped credentials")}}
 if path:=os.Getenv("SS_ECOSYSTEM_REGISTRY_CONFIG");path!=""{st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()>65536{log.Print("ecosystem registry disabled: invalid config")}else{raw,e:=os.ReadFile(path);var cfg ss.EcosystemRegistryConfig;if e!=nil||json.Unmarshal(raw,&cfg)!=nil||h.ConfigureEcosystemRegistry(cfg)!=nil{log.Print("ecosystem registry disabled: invalid binding")}}}
 if path:=os.Getenv("SS_SAFETY_AUTHORITY_CONFIG");path!=""{st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()>65536{log.Fatal("unsafe safety authority config")};raw,e:=os.ReadFile(path);var cfg smokesafety.Config;if e!=nil||json.Unmarshal(raw,&cfg)!=nil{log.Fatal("invalid safety authority config")};identity:=db("SS_SAFETY_IDENTITY_DATABASE_URL");defer identity.Close();cfg.IdentityDB=identity;authority,e:=smokesafety.New(cfg,nil);if e!=nil||authority.Ready(ctx)!=nil||h.ConfigureSafetyAuthority(authority)!=nil{log.Fatal("invalid safety authority binding")}}
 if path:=os.Getenv("SS_COMMUNITY_SOURCES_CONFIG");path!=""{raw,e:=os.ReadFile(path);var sources map[string]ss.CommunitySource;if e!=nil||json.Unmarshal(raw,&sources)!=nil||h.ConfigureCommunitySources(sources)!=nil{log.Fatal("community source configuration rejected")}}
 if path:=os.Getenv("SS_COMMERCE_CONFIG");path!=""{
  if identity:=commerceConfig(ctx,h,d,path);identity!=nil{defer identity.Close()}else{log.Print("commerce configuration rejected; paid features disabled")}
 }
 if path:=os.Getenv("SS_SPONSORED_CONFIG");path!=""{
  if identity:=sponsoredConfig(ctx,h,d,path);identity!=nil{defer identity.Close()}else{log.Print("sponsored configuration rejected; advertising disabled")}
 }
 if path:=os.Getenv("SS_REWARDS_CONFIG");path!=""{
  st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()>65536{log.Fatal("unsafe reward config")}
  raw,e:=os.ReadFile(path);if e!=nil{log.Fatal("reward config unavailable")};var cfg ss.RewardConfig
  if json.Unmarshal(raw,&cfg)!=nil||h.ConfigureRewards(cfg)!=nil{log.Fatal("reward configuration rejected")}
 }
 if path:=os.Getenv("SS_MESSENGER_CONFIG");path!=""{
  st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()>65536{log.Fatal("unsafe Messenger config")}
  raw,e:=os.ReadFile(path);if e!=nil{log.Fatal("Messenger config unavailable")};var cfg ss.MessengerConfig
  if json.Unmarshal(raw,&cfg)!=nil||h.ConfigureMessenger(cfg)!=nil{log.Fatal("Messenger configuration rejected")}
 }
 if path:=os.Getenv("SS_MOBILE_PUSH_CONFIG");path!=""{
  st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()>65536{log.Fatal("unsafe mobile push config")}
  raw,e:=os.ReadFile(path);if e!=nil{log.Fatal("mobile push config unavailable")};var cfg ss.MobilePushConfig
  if json.Unmarshal(raw,&cfg)!=nil||h.ConfigureMobilePush(cfg)!=nil{log.Fatal("mobile push configuration rejected")}
 }
 if path:=os.Getenv("SS_NOTICE_CONFIG");path!=""{
  st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()>65536{log.Fatal("unsafe notification config")}
  raw,e:=os.ReadFile(path);if e!=nil{log.Fatal("notification config unavailable")};var cfg ss.NoticeDeliveryConfig
  if json.Unmarshal(raw,&cfg)!=nil||h.ConfigureNoticeDelivery(cfg)!=nil{log.Fatal("notification configuration rejected")}
  go func(){for range time.NewTicker(10*time.Second).C{c,done:=context.WithTimeout(context.Background(),20*time.Second);if err:=h.RunNoticeDelivery(c);err!=nil{log.Print("notification delivery unavailable")};done();c,done=context.WithTimeout(context.Background(),50*time.Second);if err:=h.RunRewardNoticeDelivery(c);err!=nil{log.Print("reward notification delivery unavailable")};done()}}()
 }
 dist:=require("SS_DIST");for _,name:=range []string{"account.html","signals.html","social.html"}{if f,e:=os.Stat(filepath.Join(dist,name));e!=nil||!f.Mode().IsRegular(){log.Fatal("qualified publication missing")}}
 fs:=http.FileServer(http.Dir(dist))
 handler:=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  // Listener is loopback only. Trusted local reverse proxy must set HTTPS and preserve exact host.
  if r.Host!="smokesignals.420integrated.org"||len(r.Header.Values("X-Forwarded-Proto"))!=1||r.Header.Get("X-Forwarded-Proto")!="https"{http.Error(w,"Forbidden",403);return}
  if strings.HasPrefix(r.URL.Path,"/api/")||strings.HasPrefix(r.URL.Path,gateway.APIPath){h.ServeHTTP(w,r);return}
  if r.Method!="GET"&&r.Method!="HEAD"{http.Error(w,"Method Not Allowed",405);return}
  if r.URL.Path!="/"&&(strings.HasSuffix(r.URL.Path,"/")||strings.Contains(r.URL.Path,"..")||r.URL.RawPath!=""){http.NotFound(w,r);return}
  w.Header().Set("Content-Security-Policy","default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; media-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
  w.Header().Set("X-Content-Type-Options","nosniff");w.Header().Set("Referrer-Policy","no-referrer");w.Header().Set("X-Robots-Tag","noindex,nofollow");w.Header().Set("Cache-Control","no-store");fs.ServeHTTP(w,r)
 })
 l,e:=net.Listen("tcp","127.0.0.1:10000");if e!=nil{log.Fatal("listener failed")}
 go func(){for range time.NewTicker(time.Minute).C{c,done:=context.WithTimeout(context.Background(),6*time.Second);_ =g.Purge(c);_ =ss.PurgeRichUploads(c,d);_ =ss.PurgeSponsored(c,d);done()}}()
 go func(){for {c,done:=context.WithTimeout(context.Background(),15*time.Second);if _,err:=ss.RunScheduled(c,d,50);err!=nil{log.Print("publication scheduler unavailable")};done();time.Sleep(10*time.Second)}}()
 server:=&http.Server{Handler:handler,ReadHeaderTimeout:5*time.Second,ReadTimeout:15*time.Second,WriteTimeout:60*time.Second,MaxHeaderBytes:16384}
 log.Fatal(server.Serve(l))
}
