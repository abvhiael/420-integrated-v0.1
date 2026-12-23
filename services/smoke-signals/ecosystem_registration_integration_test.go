//go:build ss15_registry

package smokesignals

import (
 "context"
 "crypto/x509"
 "encoding/json"
 "net/http/httptest"
 "net/http/httputil"
 "net/url"
 "os"
 "os/exec"
 "strings"
 "testing"
)
func TestSS15UnsignedRegistrationProposal(t *testing.T){
 ctx:=context.Background()
 raw,e:=os.ReadFile(os.Getenv("SS15_DEPLOYMENT"));if e!=nil{t.Fatal(e)}
 var fixture struct{EcosystemRegistryConfig;Operator,RegistrationTx string}
 if e=json.Unmarshal(raw,&fixture);e!=nil||fixture.RegistrationTx!=""||fixture.ChainID!="0x7a69"{t.Fatal("unregistered disposable descriptor required",e)}
 rpc:=os.Getenv("SS15_ANVIL_RPC");if rpc!="http://127.0.0.1:8545"{t.Fatal("disposable RPC required")}
 u,_:=url.Parse(rpc);tlsRPC:=httptest.NewTLSServer(httputil.NewSingleHostReverseProxy(u));defer tlsRPC.Close()
 roots:=x509.NewCertPool();roots.AddCert(tlsRPC.Certificate());cfg:=fixture.EcosystemRegistryConfig;cfg.RPC=tlsRPC.URL;cfg.AppStoreOrigin="https://appstore.example"
 configure:=func(cfg EcosystemRegistryConfig)*Handler{t.Helper();h:=&Handler{};if e:=h.ConfigureEcosystemRegistryWithRoots(cfg,roots);e!=nil{t.Fatal(e)};return h}
 h:=configure(cfg);pin:=cfg.Application
 proposal,e:=h.PrepareEcosystemRegistration(ctx,pin.ManifestHash)
 if e!=nil||proposal.ServiceID!=SmokeSignalsServiceID||proposal.Version!=1||proposal.To!=cfg.Registry||proposal.ApproveData==""||proposal.PublishData==""||proposal.RequiredAuthority!="ProtocolRegistry governance"{t.Fatal("unsigned proposal",proposal,e)}
 cast:=func(args ...string)string{t.Helper();if args[0]!="calldata"{args=append(args,"--rpc-url",rpc)};out,e:=exec.Command("cast",args...).CombinedOutput();if e!=nil{t.Fatalf("fixture chain command: %v %s",e,out)};return strings.TrimSpace(string(out))}
 if got:=cast("calldata","approveServiceId(bytes32,bytes32)",pin.ServiceID,pin.ManifestHash);got!=proposal.ApproveData{t.Fatal("approval calldata mismatch")}
 if got:=cast("calldata","publishRegisteredService(bytes32,address,bytes32,uint32,bool,uint8,bytes32,bytes32,bytes32)",pin.ServiceID,pin.Implementation,pin.MetadataHash,"1","true","2",pin.ManifestHash,pin.DependencyRoot,pin.InterfaceHash);got!=proposal.PublishData{t.Fatal("publication calldata mismatch")}
 // The proposal builder cannot mutate the Registry; only the authorized
 // disposable governance account executes the explicitly supplied calldata.
 c:=h.ecosystemRegistry;b,e:=c.snapshot(ctx);if e!=nil{t.Fatal(e)}
 if v,e:=c.chain.one(ctx,b,c.Registry,registrySelector("currentVersion(bytes32)"),pin.ServiceID);e!=nil||v!=commerceZero{t.Fatal("unexpected registration mutation",e)}
 cast("send","--unlocked","--from",fixture.Operator,c.Registry,proposal.ApproveData);cast("rpc","anvil_mine","0x45","0x0")
 if _,e=h.PrepareEcosystemRegistration(ctx,"0x"+strings.Repeat("c",64));e==nil{t.Fatal("different approved descriptor accepted")}
 next,e:=h.PrepareEcosystemRegistration(ctx,pin.ManifestHash);if e!=nil||next.ApproveData!=""||next.PublishData!=proposal.PublishData{t.Fatal("approved proposal",next,e)}
 cast("send","--unlocked","--from",fixture.Operator,c.Registry,next.PublishData);cast("rpc","anvil_mine","0x45","0x0")
 b,e=c.snapshot(ctx);if e!=nil{t.Fatal(e)};v,e:=c.resolve(ctx,b,pin);if e!=nil||v.Version!=1||!v.Active{t.Fatal("canonical publication",v,e)}
 if _,e=h.PrepareEcosystemRegistration(ctx,pin.ManifestHash);e==nil{t.Fatal("published version replay accepted")}
 cfg.Application.Version=2;bad:=cfg;bad.Application.CodeHash="0x"+strings.Repeat("a",64)
 if _,e=configure(bad).PrepareEcosystemRegistration(ctx,pin.ManifestHash);e==nil{t.Fatal("wrong EVM runtime hash accepted")}
 if p,e:=configure(cfg).PrepareEcosystemRegistration(ctx,pin.ManifestHash);e!=nil||p.Version!=2||p.ApproveData!=""{t.Fatal("next version",p,e)}
}
