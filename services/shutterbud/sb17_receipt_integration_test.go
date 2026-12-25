//go:build sb17_registry

package shutterbud

import (
 "context"
 "crypto/x509"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "net/http/httputil"
 "net/url"
 "os"
 "path/filepath"
 "strings"
 "sync/atomic"
 "testing"
 "time"

 explorerapi "github.com/420integrated/420-integrated/explorer/api"
 "github.com/420integrated/420-integrated/explorer/indexerclient"
 explorerservice "github.com/420integrated/420-integrated/explorer/service"
 indexerapi "github.com/420integrated/420-integrated/indexer/api"
 "github.com/420integrated/420-integrated/indexer/model"
 indexerrpc "github.com/420integrated/420-integrated/indexer/rpc"
 "github.com/420integrated/420-integrated/indexer/store"
)

func TestSB17ActualFinalizedReceiptProjection(t *testing.T) {
 ctx:=context.Background()
 raw,e:=os.ReadFile(os.Getenv("SB17_DEPLOYMENT"));if e!=nil{t.Fatal(e)}
 var fixture struct{EcosystemRegistryConfig;RegistrationTx string}
 if e=json.Unmarshal(raw,&fixture);e!=nil||!rewardHash.MatchString(fixture.RegistrationTx){t.Fatal("registration fixture",e)}
 rpc:=os.Getenv("SB17_ANVIL_RPC")
 if rpc!="http://127.0.0.1:8545"||fixture.ChainID!="0x7a69"{t.Fatal("disposable chain required")}
 u,_:=url.Parse(rpc)
 rpcTLS:=httptest.NewTLSServer(httputil.NewSingleHostReverseProxy(u));defer rpcTLS.Close()
 roots:=x509.NewCertPool();roots.AddCert(rpcTLS.Certificate())
 cfg:=fixture.EcosystemRegistryConfig;cfg.RPC=rpcTLS.URL
 cfg.AppStoreOrigin="https://appstore.example"
 h:=&Handler{}
 if e=h.ConfigureEcosystemRegistryWithRoots(cfg,roots);e!=nil{t.Fatal(e)}
 c:=h.ecosystemRegistry
 finalized,e:=c.snapshot(ctx);if e!=nil{t.Fatal(e)}
 var receipt struct{BlockNumber string}
 if e=c.chain.rpc(ctx,"eth_getTransactionReceipt",[]any{fixture.RegistrationTx},&receipt);e!=nil{t.Fatal(e)}
 n:=rewardUint(receipt.BlockNumber)
 if !n.IsUint64()||n.Cmp(rewardUint(finalized.Number))>0{t.Fatal("receipt is not finalized")}
 bundle,e:=indexerrpc.NewClient(rpc,time.Second*10).BundleByNumber(ctx,31337,n.Uint64(),model.FinalityFinalized,"sb17-receipt-v1");if e!=nil{t.Fatal(e)}
 path:=filepath.Join(t.TempDir(),"indexer.json")
 db,e:=store.NewFileStore(path);if e!=nil{t.Fatal(e)}
 if e=db.PutBundle(bundle.Block,bundle.Transactions,bundle.Receipts,bundle.Logs);e!=nil{t.Fatal(e)}
 reopened,e:=store.NewFileStore(path);if e!=nil{t.Fatal(e)}
 var down atomic.Bool
 var actualIndexer atomic.Value;actualIndexer.Store(http.Handler(indexerapi.NewServer(indexerapi.NewStoreBackend(reopened,nil)).Handler()))
 indexed:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){if down.Load(){http.Error(w,"unavailable",503);return};actualIndexer.Load().(http.Handler).ServeHTTP(w,r)}));defer indexed.Close()
 client,e:=indexerclient.NewWithHTTPClient(indexed.URL,indexed.Client());if e!=nil{t.Fatal(e)}
 svc,e:=explorerservice.New(client,31337,time.Minute);if e!=nil{t.Fatal(e)}
 api,e:=explorerapi.NewServer(svc);if e!=nil{t.Fatal(e)}
 explored:=httptest.NewTLSServer(api.Handler());defer explored.Close()
 roots.AddCert(indexed.Certificate());roots.AddCert(explored.Certificate())
 cfg.IndexerOrigin=indexed.URL;cfg.ExplorerOrigin=explored.URL
 h=&Handler{};if e=h.ConfigureEcosystemRegistryWithRoots(cfg,roots);e!=nil{t.Fatal(e)}
 c=h.ecosystemRegistry
 verify:=func(want bool){t.Helper();v,e:=c.verifyTransaction(ctx,finalized,fixture.RegistrationTx);if e!=nil||!v.CanonicalReceipt||v.IndexerVerified!=want||v.ExplorerVerified!=want{t.Fatalf("actual receipt projection want=%v got=%+v err=%v",want,v,e)}}
 verify(true)
 down.Store(true);verify(false)
 down.Store(false);verify(true)
 // Discard the derived index, not the canonical chain. Rebuild its bounded
 // fixture history from canonical RPC, then compare the projected receipt.
 rebuilt,e:=store.NewFileStore(filepath.Join(t.TempDir(),"rebuilt.json"));if e!=nil{t.Fatal(e)}
 actualIndexer.Store(http.Handler(indexerapi.NewServer(indexerapi.NewStoreBackend(rebuilt,nil)).Handler()))
 verify(false)
 top:=rewardUint(finalized.Number);if !top.IsUint64()||top.Uint64()>256{t.Fatal("fixture rebuild bound")}
 for height:=uint64(0);height<=top.Uint64();height++{
  b,e:=indexerrpc.NewClient(rpc,10*time.Second).BundleByNumber(ctx,31337,height,model.FinalityFinalized,"sb20-rebuild-v1");if e!=nil{t.Fatal("rebuild",height,e)}
  if e=rebuilt.PutBundle(b.Block,b.Transactions,b.Receipts,b.Logs);e!=nil{t.Fatal("persist rebuild",height,e)}
 }
 verify(true)
 t.Logf("SB20 canonical projection rebuilt from %d finalized blocks",top.Uint64()+1)
 if v,e:=c.verifyTransaction(ctx,finalized,"0x"+strings.Repeat("f",64));e==nil||v.CanonicalReceipt{t.Fatal("fabricated receipt accepted")}
 t.Log("actual finalized receipt, persisted Indexer, Explorer TLS, outage isolation and recovery verified")
}
