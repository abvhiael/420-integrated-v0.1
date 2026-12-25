//go:build sb17_registry
package shutterbud
import(
 "context"
 "crypto/x509"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "net/http/httputil"
 "net/url"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "sync"
 "testing"
 "github.com/420integrated/420-integrated/appstore/api"
 "github.com/420integrated/420-integrated/appstore/catalog"
 appreg "github.com/420integrated/420-integrated/appstore/registry"
 "github.com/420integrated/420-integrated/indexer/decoder"
 "github.com/420integrated/420-integrated/indexer/model"
)
func TestSB17ActualRegistryAppStoreRecovery(t *testing.T){
 ctx:=context.Background()
 raw,e:=os.ReadFile(os.Getenv("SB17_DEPLOYMENT"));if e!=nil{t.Fatal(e)}
 var fixture struct{EcosystemRegistryConfig;Operator,RegistryRuntimeHash,RegistrationTx string;Topics []string};if e=json.Unmarshal(raw,&fixture);e!=nil||len(fixture.Topics)!=3{t.Fatal(e)}
 rpc:=os.Getenv("SB17_ANVIL_RPC");if rpc!="http://127.0.0.1:8545"||fixture.ChainID!="0x7a69"{t.Fatal("disposable chain required")}
 u,_:=url.Parse(rpc);relay:=httputil.NewSingleHostReverseProxy(u);tlsRPC:=httptest.NewTLSServer(relay);defer tlsRPC.Close()
 var mu sync.RWMutex;var view http.Handler;offline:=false
 catalogue:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){mu.RLock();v,down:=view,offline;mu.RUnlock();if down||v==nil{http.Error(w,"unavailable",503);return};v.ServeHTTP(w,r)}));defer catalogue.Close()
 roots:=x509.NewCertPool();roots.AddCert(tlsRPC.Certificate());roots.AddCert(catalogue.Certificate())
 cfg:=fixture.EcosystemRegistryConfig;cfg.RPC=tlsRPC.URL;cfg.AppStoreOrigin=catalogue.URL
 h:=&Handler{};if e=h.ConfigureEcosystemRegistryWithRoots(cfg,roots);e!=nil{t.Fatal(e)};c:=h.ecosystemRegistry
 // Read the actual finalized contract and decode its real event history into
 // the actual Indexer registry decoder and persisted AppStore catalogue.
 file:=filepath.Join(t.TempDir(),"catalogue.json")
 rebuild:=func() {
  t.Helper();b,e:=c.snapshot(ctx);if e!=nil{t.Fatal(e)}
  var logs []rewardLog;if e=c.chain.rpc(ctx,"eth_getLogs",[]any{map[string]any{"address":c.Registry,"fromBlock":"0x0","toBlock":b.Number,"topics":[]any{fixture.Topics}}},&logs);e!=nil{t.Fatal(e)}
  d:=decoder.NewRegistryABIDecoder(decoder.RegistryTopics{VersionPublished:fixture.Topics[0],ProfilePublished:fixture.Topics[1],Deprecated:fixture.Topics[2]});dc:=decoder.NewCatalog()
  for _,l:=range logs{if e=d.DecodeAndApply(dc,model.LogRecord{ChainID:31337,BlockNumber:rewardUint(l.BlockNumber).Uint64(),BlockHash:l.BlockHash,Address:l.Address,Topics:l.Topics,Data:l.Data,TransactionHash:l.TransactionHash,LogIndex:rewardUint(l.LogIndex).Uint64()});e!=nil{t.Fatal(e)}}
  cp:=model.RegistryCheckpoint{RegistryBinding:model.RegistryBinding{ChainID:31337,GenesisHash:c.GenesisHash,RegistryAddress:c.Registry,RegistryRuntimeHash:fixture.RegistryRuntimeHash,FinalityMode:model.RPCFinalized},FinalizedBlock:rewardUint(b.Number).Uint64(),FinalizedHash:b.Hash}
  snapshot:=appreg.Snapshot{ChainID:31337,RegistryAddress:c.Registry,FinalizedBlock:cp.FinalizedBlock,Checkpoint:cp}
  for _,s:=range dc.Services(){for _,v:=range s.Versions{snapshot.Versions=append(snapshot.Versions,appreg.VersionRecord{ServiceID:v.ServiceID,Version:v.Version,Implementation:v.Implementation,CodeHash:v.CodeHash,MetadataHash:v.MetadataHash,ComponentType:v.ComponentType,ManifestHash:v.ManifestHash,DependencyRoot:v.DependencyRoot,InterfaceHash:v.InterfaceHash,Active:v.Active,BlockNumber:v.ActivatedBlock,BlockHash:v.ActivatedHash})}}
  doc,e:=catalog.RebuildFromSnapshot(snapshot);if e!=nil{t.Fatal(e)};s,e:=catalog.Open(file);if e!=nil||s.Save(doc)!=nil{t.Fatal("catalogue save",e)}
  reopened,e:=catalog.Open(file);if e!=nil{t.Fatal(e)};restored,e:=reopened.Load();if e!=nil{t.Fatal(e)}
  views,e:=api.ComposeApplications(restored,31337,api.CompositionInputs{SchemaVersion:api.CompositionInputsSchemaVersion});if e!=nil{t.Fatal(e)}
  service,e:=api.New(views);if e!=nil{t.Fatal(e)};mu.Lock();view=service.Handler();mu.Unlock()
 }
 rebuild()
 read:=func(h *Handler)(int,EcosystemRelease){t.Helper();w:=httptest.NewRecorder();h.serveRegistry(w,httptest.NewRequest("GET",Origin+"/api/v1/ecosystem",nil),ctx,"","ecosystem");var v EcosystemRelease;_ =json.Unmarshal(w.Body.Bytes(),&v);return w.Code,v}
 status,v:=read(h);if status!=200||v.ServiceID!=shutterBudServiceID||v.Version!=1||v.AppStoreURL!=catalogue.URL+"/#/app/"+shutterBudServiceID{t.Fatal("canonical catalogue",status,v)}
 response:=httptest.NewRecorder();mu.RLock();view.ServeHTTP(response,httptest.NewRequest("GET","https://catalogue.example/v1/apps/search?q=ShutterBud",nil));mu.RUnlock()
 if response.Code!=200||!strings.Contains(response.Body.String(),shutterBudServiceID)||!strings.Contains(response.Body.String(),"ShutterBud"){t.Fatal("discovery",response.Code,response.Body.String())}
 mu.Lock();offline=true;mu.Unlock();status,v=read(h);if status!=200||v.AppStoreURL!=""{t.Fatal("AppStore outage not isolated",status,v)}
 mu.Lock();offline=false;mu.Unlock()
 restart:=&Handler{};if e=restart.ConfigureEcosystemRegistryWithRoots(cfg,roots);e!=nil{t.Fatal(e)};rebuild()
 status,v=read(restart);if status!=200||v.AppStoreURL==""{t.Fatal("restart",status,v)}
 wrong:=cfg;wrong.Application.CodeSHA256=strings.Repeat("a",64);bad:=&Handler{};if e=bad.ConfigureEcosystemRegistryWithRoots(wrong,roots);e!=nil{t.Fatal(e)};if status,_=read(bad);status!=503{t.Fatal("wrong runtime pin",status)}
 cast:=func(args ...string){t.Helper();args=append(args,"--rpc-url",rpc);out,e:=exec.Command("cast",args...).CombinedOutput();if e!=nil{t.Fatalf("fixture chain command: %v %s",e,out)}}
 pin:=cfg.Application
 cast("send","--unlocked","--from",fixture.Operator,c.Registry,"publishRegisteredService(bytes32,address,bytes32,uint32,bool,uint8,bytes32,bytes32,bytes32)",pin.ServiceID,pin.Implementation,pin.MetadataHash,"2","true","2",pin.ManifestHash,pin.DependencyRoot,pin.InterfaceHash)
 cast("rpc","anvil_mine","0x45","0x0")
 if status,_=read(h);status!=503{t.Fatal("stale release accepted",status)}
 rebuild();cfg.Application.Version=2;next:=&Handler{};if e=next.ConfigureEcosystemRegistryWithRoots(cfg,roots);e!=nil{t.Fatal(e)}
 if status,v=read(next);status!=200||v.Version!=2||v.AppStoreURL==""{t.Fatal("new release",status,v)}
 cast("send","--unlocked","--from",fixture.Operator,c.Registry,"deprecateService(bytes32)",shutterBudServiceID)
 cast("rpc","anvil_mine","0x45","0x0");rebuild();if status,_=read(next);status!=503{t.Fatal("inactive release accepted",status)}
}
