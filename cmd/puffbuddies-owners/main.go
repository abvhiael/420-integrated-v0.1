// Run the three isolated confidential PB-R03 upstream owner bindings.
// Operator supplies the approved issuer keys and canonical chain/release pins.
package main

import (
 "crypto/ed25519"
 "crypto/tls"
 "encoding/base64"
 "log"
 "net"
 "net/http"
 "os"
 "strconv"
 "time"

 account "github.com/420integrated/420-integrated/services/420id"
 "github.com/420integrated/420-integrated/notifications/subscriptions"
 "github.com/420integrated/420-integrated/puffbuddies/ownerhttp"
)
func required(key string)string{v:=os.Getenv(key);if v==""{log.Fatal("missing configuration: ",key)};return v}
func positive(key string,bits int)uint64{v,e:=strconv.ParseUint(required(key),10,bits);if e!=nil||v==0{log.Fatal("invalid configuration: ",key)};return v}
func key(name string)[]byte{v,e:=base64.RawURLEncoding.Strict().DecodeString(required(name));if e!=nil||len(v)!=32{log.Fatal("invalid 32-byte key: ",name)};return v}
func main(){
 chain:=int64(positive("PB_OWNER_CHAIN_ID",63))
 bind:=required("PB_OWNER_BIND")
 host,port,e:=net.SplitHostPort(bind)
 ip:=net.ParseIP(host)
 p,pe:=strconv.ParseUint(port,10,16)
 if e!=nil||ip==nil||(!ip.IsLoopback()&&!ip.IsPrivate())||pe!=nil||p==0{log.Fatal("private literal bind required")}
 var contract account.ContractSignatureVerifier
 if rpc:=os.Getenv("PB_OWNER_WALLET_RPC");rpc!=""{
  v,e:=account.NewWallet1271RPC(rpc,chain,nil);if e!=nil{log.Fatal("invalid finalized Wallet RPC")};contract=v
 }
 wallet,e:=account.NewPBWalletOwner(chain,key("PB_OWNER_WALLET_SUBJECT_KEY"),contract,time.Now);if e!=nil{log.Fatal("Wallet configuration denied")}
 idKey:=key("PB_OWNER_IDENTITY_PUBLIC_KEY")
 notifKey:=key("PB_OWNER_NOTIFICATIONS_PUBLIC_KEY")
 if string(idKey)==string(notifKey){log.Fatal("independent issuer keys required")}
 identity,e:=account.NewPBIdentityOwner(required("PB_OWNER_IDENTITY_ISSUER"),required("PB_OWNER_IDENTITY_POLICY"),ed25519.PublicKey(idKey),required("PB_OWNER_IDENTITY_STATE_DIR"),time.Now)
 if e!=nil{log.Fatal("Identity owner state/configuration unavailable")};defer identity.Close()
 notifications,e:=subscriptions.NewPBSubscriptionOwner(required("PB_OWNER_NOTIFICATIONS_ISSUER"),ed25519.PublicKey(notifKey),required("PB_OWNER_NOTIFICATIONS_STATE_DIR"),time.Now)
 if e!=nil{log.Fatal("Notifications owner state/configuration unavailable")};defer notifications.Close()
 cfg:=ownerhttp.Config{ChainID:chain,Revisions:map[string]uint32{},ReadCredentials:map[string]string{},ControlCredentials:map[string]string{},
 Wallet:wallet,Identity:identity,Notifications:notifications,Clock:time.Now,NotificationEventCredential:os.Getenv("PB_OWNER_NOTIFICATIONS_EVENT_KEY")}
 for name,prefix:=range map[string]string{"420Wallet":"WALLET","420Identity":"IDENTITY","420Notifications":"NOTIFICATIONS"}{
  env:="PB_OWNER_"+prefix+"_"
  cfg.Revisions[name]=uint32(positive(env+"REVISION",32));cfg.ReadCredentials[name]=required(env+"READ_KEY");cfg.ControlCredentials[name]=required(env+"CONTROL_KEY")
 }
 h,e:=ownerhttp.New(cfg);if e!=nil{log.Fatal("owner configuration denied")}
 server:=&http.Server{Addr:bind,Handler:h,ReadHeaderTimeout:3*time.Second,ReadTimeout:5*time.Second,WriteTimeout:8*time.Second,
 IdleTimeout:10*time.Second,MaxHeaderBytes:8192,TLSConfig:&tls.Config{MinVersion:tls.VersionTLS12}}
 log.Fatal(server.ListenAndServeTLS(required("PB_OWNER_TLS_CERT"),required("PB_OWNER_TLS_KEY")))
}
