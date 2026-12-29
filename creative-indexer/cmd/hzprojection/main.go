package main
import (
 "context"
 "encoding/hex"
 "log"
 "net/http"
 "os"
 "strconv"
 "time"
 "github.com/420integrated/420-integrated/internal/hzprojection"
)
func main(){
 chain,e:=strconv.ParseUint(os.Getenv("HZ_PROJECTION_CHAIN_ID"),10,64);if e!=nil{log.Fatal("invalid HZ chain configuration")}
 c,e:=hzprojection.ConfigFromEnv("public",chain,os.Getenv);if e!=nil{log.Fatal("invalid HZ projection configuration")}
 key,e:=hex.DecodeString(os.Getenv("HZ_PROJECTION_STORAGE_KEY"));if e!=nil{log.Fatal("invalid storage key")}
 ctx,cancel:=context.WithTimeout(context.Background(),15*time.Second);defer cancel()
 s,e:=hzprojection.Open(ctx,os.Getenv("DATABASE_URL"),c,key);if e!=nil{log.Fatal("projection database unavailable")};defer s.Close()
 source,e:=hzprojection.Fetch(os.Getenv("HZ_PROJECTION_SOURCE_ORIGIN"),"/internal/420hz/projection/public",os.Getenv("HZ_PROJECTION_SOURCE_CREDENTIAL"));if e!=nil{log.Fatal("invalid HZ source configuration")}
 addr:=os.Getenv("HZ_PROJECTION_LISTEN_ADDR");if addr==""{addr=":8435"}
 server:=&http.Server{Addr:addr,Handler:s.Handler(hzprojection.HTTPCheckpoint(os.Getenv("HZ_PROJECTION_INDEXER_ORIGIN"),chain,os.Getenv("HZ_PROJECTION_GENESIS_HASH")),source),ReadHeaderTimeout:5*time.Second,ReadTimeout:15*time.Second,WriteTimeout:30*time.Second}
 log.Fatal(server.ListenAndServe())
}
