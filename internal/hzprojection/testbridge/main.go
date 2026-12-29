// Disposable Anvil qualification bridge: uses real Indexer ingestion, API and
// the same PostgreSQL receiver and consumer handlers as production commands.
package main
import(
 "context"
 "encoding/base64"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "net"
 "net/http"
 "os"
 "path/filepath"
 "time"
 "github.com/420integrated/420-integrated/indexer/api"
 "github.com/420integrated/420-integrated/indexer/ingest"
 "github.com/420integrated/420-integrated/indexer/rpc"
 "github.com/420integrated/420-integrated/indexer/store"
 "github.com/420integrated/420-integrated/internal/hzprojection"
)
func main(){
 if os.Getenv("HZ_NATIVE_QUALIFICATION")!="isolated-anvil-only"{panic("qualification only")}
 ctx:=context.Background()
 c,e:=hzprojection.ConfigFromEnv("public",31337,os.Getenv);if e!=nil{panic(e)}
 key,e:=hex.DecodeString(os.Getenv("HZ_PROJECTION_STORAGE_KEY"));if e!=nil{panic(e)}
 dsn:=os.Getenv("HZ_TEST_DATABASE_URL")
 public,e:=hzprojection.Open(ctx,dsn,c,key);if e!=nil{panic(e)};defer public.Close()
 nc:=c;nc.Role="notifications";ns,e:=hzprojection.Open(ctx,dsn,nc,key);if e!=nil{panic(e)};defer ns.Close()
 dir,e:=os.MkdirTemp("","hz-r15-index-");if e!=nil{panic(e)};defer os.RemoveAll(dir)
 st,e:=store.NewFileStore(filepath.Join(dir,"index.json"));if e!=nil{panic(e)}
 client:=rpc.NewClient("http://127.0.0.1:8545",10*time.Second)
 engine:=ingest.New(31337,"v1",client,st)
 if e=engine.CatchUp(ctx);e!=nil{panic(e)}
 backend:=api.NewStoreBackend(st,nil)
 l,e:=net.Listen("tcp","127.0.0.1:0");if e!=nil{panic(e)}
 origin:="http://"+l.Addr().String()
 genesis,ok,e:=backend.Block(0);if e!=nil||!ok{panic("genesis unavailable")}
 v:=hzprojection.HTTPCheckpoint(origin,31337,genesis.Hash)
 source:=func(role string)func(context.Context)(hzprojection.Envelope,error){return func(ctx context.Context)(hzprojection.Envelope,error){
  var b hzprojection.Envelope
  req,e:=http.NewRequestWithContext(ctx,"GET",os.Getenv("HZ_R15_SOURCE_ORIGIN")+"/internal/420hz/projection/"+role,nil);if e!=nil{return b,e};req.Header.Set("Authorization","Bearer "+c.ReadCredential)
  res,e:=http.DefaultClient.Do(req);if e!=nil{return b,e};defer res.Body.Close();if res.StatusCode!=200{return b,fmt.Errorf("source %d",res.StatusCode)};e=json.NewDecoder(res.Body).Decode(&b);return b,e
 }}
 mux:=http.NewServeMux()
 mux.Handle("/",api.NewServer(backend).Handler())
 mux.Handle("/v1/420hz/",hzprojection.IndexerHandler(c,source("public"),v))
 mux.Handle("/test/public/",http.StripPrefix("/test/public",public.Handler(v,source("public"))))
 mux.Handle("/test/notifications/",http.StripPrefix("/test/notifications",ns.Handler(v,source("notifications"))))
 mux.HandleFunc("POST /test/catchup",func(w http.ResponseWriter,r *http.Request){if e:=engine.CatchUp(r.Context());e!=nil{http.Error(w,e.Error(),503);return};w.WriteHeader(204)})
 mux.HandleFunc("GET /test/receipts",func(w http.ResponseWriter,r *http.Request){p,e:=public.Current(r.Context());if e!=nil{http.Error(w,e.Error(),503);return};n,e:=ns.Current(r.Context());if e!=nil{http.Error(w,e.Error(),503);return};pb,_:=base64.RawURLEncoding.DecodeString(p.Payload);nb,_:=base64.RawURLEncoding.DecodeString(n.Payload);json.NewEncoder(w).Encode([]json.RawMessage{pb,nb})})
 fmt.Println(origin)
 if e=http.Serve(l,mux);e!=nil{panic(e)}
}
