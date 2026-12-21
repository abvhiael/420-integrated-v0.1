package main

import (
 "context"
 "crypto/tls"
 "crypto/x509"
 "encoding/json"
 "errors"
 "log"
 "net/http"
 "os"
 "os/signal"
 "strings"
 "syscall"
 "time"

 "github.com/420integrated/420-integrated/reputation/bnbbridge"
)

func read(name string)([]byte,error){
 path:=os.Getenv(name)
 if path==""{return nil,errors.New("missing "+name)}
 return os.ReadFile(path)
}
func credential(name string)func(context.Context)(string,error){
 return func(ctx context.Context)(string,error){
  if err:=ctx.Err();err!=nil{return "",err}
  b,err:=read(name);return strings.TrimSpace(string(b)),err
 }
}
func run()error{
 raw,err:=read("REPUTATION_CONFIG_FILE");if err!=nil{return err}
 var cfg bnbbridge.RuntimeConfig
 if err=json.Unmarshal(raw,&cfg);err!=nil{return err}
 roots,err:=x509.SystemCertPool();if err!=nil{return err}
 if os.Getenv("REPUTATION_CA_FILE")!=""{
  pem,e:=read("REPUTATION_CA_FILE");if e!=nil{return e}
  if !roots.AppendCertsFromPEM(pem){return errors.New("invalid CA")}
 }
 transport:=http.DefaultTransport.(*http.Transport).Clone()
 transport.TLSClientConfig=&tls.Config{MinVersion:tls.VersionTLS12,RootCAs:roots}
 client:=&http.Client{Transport:transport,Timeout:15*time.Second}
 runtime,err:=bnbbridge.OpenRuntime(cfg,client,bnbbridge.Credentials{Identity:credential("REPUTATION_IDENTITY_TOKEN_FILE"),Trust:credential("REPUTATION_TRUST_TOKEN_FILE"),Reputation:credential("REPUTATION_PROOF_TOKEN_FILE"),Liftd:credential("REPUTATION_LIFTD_CALLBACK_TOKEN_FILE"),LiftdIdentity:credential("REPUTATION_LIFTD_IDENTITY_TOKEN_FILE")});if err!=nil{return err}
 token,err:=credential("REPUTATION_SERVICE_TOKEN_FILE")(context.Background());if err!=nil{return err}
 handler,err:=bnbbridge.OperationalHandler(runtime,token);if err!=nil{return err}
 if cfg.LiftdURL!=""{
  liftdToken,e:=credential("REPUTATION_LIFTD_SERVICE_TOKEN_FILE")(context.Background());if e!=nil||liftdToken==token{return errors.New("distinct LIFTd owner credential required")}
  seed,e:=read("REPUTATION_LIFTD_SIGNING_SEED_FILE");if e!=nil{return e}
  h,e:=bnbbridge.LiftdHandler(runtime,liftdToken,seed);if e!=nil{return e};mux:=http.NewServeMux();mux.Handle("/v1/internal/liftd/",h);mux.Handle("/",handler);handler=mux
 }
 cert,key:=os.Getenv("REPUTATION_TLS_CERT_FILE"),os.Getenv("REPUTATION_TLS_KEY_FILE")
 if cert==""||key==""{return errors.New("TLS credentials required")}
 address:=os.Getenv("REPUTATION_LISTEN");if address==""{address=":8443"}
 server:=&http.Server{Addr:address,Handler:handler,ReadHeaderTimeout:5*time.Second,ReadTimeout:15*time.Second,WriteTimeout:55*time.Second,IdleTimeout:30*time.Second,MaxHeaderBytes:16384,TLSConfig:&tls.Config{MinVersion:tls.VersionTLS12}}
 ctx,stop:=signal.NotifyContext(context.Background(),syscall.SIGINT,syscall.SIGTERM);defer stop()
 go func(){<-ctx.Done();c,cancel:=context.WithTimeout(context.Background(),10*time.Second);defer cancel();_ = server.Shutdown(c)}()
 err=server.ListenAndServeTLS(cert,key)
 if errors.Is(err,http.ErrServerClosed){return nil};return err
}
func main(){if err:=run();err!=nil{log.Fatal(err)}}
