// One instance and one isolated PostgreSQL credential per first-party app.
// 420ID remains the sole confidential identity authority. This never
// authorizes wallet, tenant, moderation, payment or reward operations.
package main

import (
 "context"
 "database/sql"
 "encoding/base64"
 "errors"
 "log"
 "net/http"
 "net/url"
 "os"
 "os/signal"
 "strconv"
 "syscall"
 "time"

 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
 doobtube "github.com/420integrated/420-integrated/doobtube/authgateway"
 account "github.com/420integrated/420-integrated/services/420id"
 "net"
 "strings"
 _ "github.com/lib/pq"
)
func required(name string)string{
 value:=os.Getenv(name)
 if value==""{log.Fatal("Required app-gateway setting missing: "+name)}
 return value
}
func postgres(raw string)(*sql.DB,error){
 u,e:=url.Parse(raw)
 if e!=nil||u.Hostname()==""||u.User==nil||
  (u.Scheme!="postgres"&&u.Scheme!="postgresql")||
  u.RawFragment!=""||u.ForceQuery||u.Query().Get("sslmode")!="verify-full"||
  len(u.Query()["sslmode"])!=1{return nil,errors.New("unsafe PostgreSQL connection")}
 for k,v:=range u.Query(){
  if len(v)!=1||(k!="sslmode"&&k!="sslrootcert"&&k!="connect_timeout"&&k!="application_name"){
   return nil,errors.New("unsupported PostgreSQL connection option")
  }
 }
 db,e:=sql.Open("postgres",raw);if e!=nil{return nil,ErrDB}
 db.SetMaxOpenConns(12);db.SetMaxIdleConns(4);db.SetConnMaxLifetime(10*time.Minute)
 ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second);defer cancel()
 if e=db.PingContext(ctx);e!=nil{db.Close();return nil,ErrDB}
 return db,nil
}
var ErrDB=errors.New("database unavailable")
func secret(name string)[]byte{
 raw:=required(name)
 data,e:=base64.RawURLEncoding.Strict().DecodeString(raw)
 if e!=nil||len(data)!=32{log.Fatal(name+" must be a random 32-byte base64url secret")}
 return data
}
func main(){
 if len(os.Args)==2&&os.Args[1]=="migrate"{
  db,e:=postgres(required("APP420_MIGRATION_DATABASE_URL"));if e!=nil{log.Fatal(e)}
  defer db.Close()
  ctx,cancel:=context.WithTimeout(context.Background(),time.Minute);defer cancel()
  if e=gateway.Migrate(ctx,db);e!=nil{log.Fatal("operator migration failed: ",e)}
  log.Print("420ID application gateway schema migrated");return
 }
 if len(os.Args)!=1||os.Getenv("APP420_MODE")!="restricted-acceptance"||
  os.Getenv("APP420_TLS_TERMINATION")!="trusted-proxy"{
  log.Fatal("420ID application gateway not explicitly authorized")
 }
 id:=required("APP420_APP_ID")
 app,e:=gateway.ApprovedApp(id);if e!=nil{log.Fatal("unapproved app ID")}
 if expected:=required("APP420_ORIGIN");expected!=app.Origin{log.Fatal("app origin does not match pinned catalogue")}
 db,e:=postgres(required("APP420_DATABASE_URL"));if e!=nil{log.Fatal(e)};defer db.Close()
 g,e:=gateway.New(gateway.Config{
  AppID:id,DB:db,ClientSecret:secret("APP420_CLIENT_SECRET"),
  SessionKey:secret("APP420_SESSION_KEY"),TrustedTLSProxy:true,
 })
 if e!=nil{log.Fatal("app gateway configuration rejected")}
 ctx,stop:=signal.NotifyContext(context.Background(),syscall.SIGINT,syscall.SIGTERM);defer stop()
 preflight,cancel:=context.WithTimeout(ctx,10*time.Second)
 if e=g.Ready(preflight);e!=nil{cancel();log.Fatal("runtime schema/grants unsafe")}
 cancel()
 port:=os.Getenv("PORT");if port==""{port="10000"}
 number,e:=strconv.Atoi(port);if e!=nil||number<1||number>65535{log.Fatal("invalid server port")}
 var handler http.Handler=g
 addr:=":"+port
 if id=="doobtube"&&os.Getenv("DOOBTUBE_AUTH_EDGE")=="enabled"{
  chain,e:=strconv.ParseInt(required("DOOBTUBE_CHAIN_ID"),10,64);if e!=nil||chain<=0{log.Fatal("invalid DoobTube chain")}
  network:=required("DOOBTUBE_NETWORK")
  var contract *account.Wallet1271RPC
  if rpc:=os.Getenv("DOOBTUBE_WALLET_RPC");rpc!=""{contract,e=account.NewWallet1271RPC(rpc,chain,nil);if e!=nil{log.Fatal("invalid Wallet RPC")}}
  edgeKey:=secret("DOOBTUBE_EDGE_KEY")
  if string(edgeKey)==string(secret("APP420_SESSION_KEY"))||string(edgeKey)==string(secret("APP420_CLIENT_SECRET")){log.Fatal("edge key must be independent")}
  config:=doobtube.Config{Account:g,ChainID:chain,Network:network,BackendURL:required("DOOBTUBE_BACKEND_URL"),AssertionKey:edgeKey,TrustedTLSProxy:true}
  if raw:=os.Getenv("DOOBTUBE_MODERATOR_WALLETS");raw!=""{config.ModeratorWallets=strings.Split(raw,",")}
  if contract!=nil{config.ContractVerifier=contract}
  if os.Getenv("DOOBTUBE_IDENTITY_DISPLAY")=="enabled"{
   reader,e:=account.NewIdentityNamesRPC(required("DOOBTUBE_WALLET_RPC"),chain,required("DOOBTUBE_IDENTITY_ADDRESS"),required("DOOBTUBE_IDENTITY_CODE_HASH"),required("DOOBTUBE_NAMES_ADDRESS"),required("DOOBTUBE_NAMES_CODE_HASH"),nil);if e!=nil{log.Fatal("invalid Identity presentation binding")};config.IdentityReader=reader
  }
  edge,e:=doobtube.New(config);if e!=nil{log.Fatal("DoobTube edge rejected")}
  handler=edge;addr="127.0.0.1:"+port
  introspectionKey:=secret("DOOBTUBE_INTROSPECTION_KEY")
  if string(introspectionKey)==string(secret("APP420_SESSION_KEY"))||string(introspectionKey)==string(secret("APP420_CLIENT_SECRET")){log.Fatal("introspection key must be independent")}
  introspection,e:=edge.IntrospectionHandler(introspectionKey);if e!=nil{log.Fatal("invalid Media introspection configuration")}
  privateAddr:=required("DOOBTUBE_INTROSPECTION_BIND")
  host,privatePort,e:=net.SplitHostPort(privateAddr);if e!=nil||host!="127.0.0.1"||privatePort==port{log.Fatal("introspection must bind separate loopback listener")}
  private:=&http.Server{Addr:privateAddr,Handler:introspection,ReadHeaderTimeout:5*time.Second,ReadTimeout:8*time.Second,WriteTimeout:10*time.Second,MaxHeaderBytes:8*1024}
  cert,key:=required("DOOBTUBE_INTROSPECTION_CERT"),required("DOOBTUBE_INTROSPECTION_TLS_KEY")
  go func(){if e=private.ListenAndServeTLS(cert,key);e!=nil&&!errors.Is(e,http.ErrServerClosed){log.Fatal("Media introspection listener failed")}}()
  go func(){<-ctx.Done();finish,cancel:=context.WithTimeout(context.Background(),8*time.Second);defer cancel();_ =private.Shutdown(finish)}()
 }
 server:=&http.Server{Addr:addr,Handler:handler,ReadHeaderTimeout:5*time.Second,
  ReadTimeout:10*time.Second,WriteTimeout:20*time.Second,IdleTimeout:30*time.Second,
  MaxHeaderBytes:16*1024}
 go func(){
  ticker:=time.NewTicker(time.Minute);defer ticker.Stop()
  for{
   select{
   case <-ctx.Done():return
   case <-ticker.C:
    cleanup,done:=context.WithTimeout(ctx,6*time.Second)
    if g.Purge(cleanup)!=nil{log.Print("app session cleanup unavailable")}
    done()
   }
  }
 }()
 go func(){<-ctx.Done();finish,cancel:=context.WithTimeout(context.Background(),8*time.Second);defer cancel();_ =server.Shutdown(finish)}()
 log.Print("420ID confidential first-party application gateway enabled for ",id)
 if e=server.ListenAndServe();e!=nil&&!errors.Is(e,http.ErrServerClosed){log.Fatal("listener failed")}
}
