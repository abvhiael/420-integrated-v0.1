package smokesignals

import(
 "context"
 "crypto/sha256"
 "crypto/tls"
 "crypto/x509"
 "encoding/hex"
 "encoding/json"
 "io"
 "net/http"
 "net/url"
 "regexp"
 "strings"
 "time"
)

const SmokeSignalsServiceID="0xbaa55560f546f2fb83b8d92bd9df630a75fce2fe341168e37035fe2cf9846005"
const arbitrationServiceID="0x3c925caa77f1fdd3fe292edc38e20abca108462e3ca9511bd358efbe10eaf126"
const payServiceID="0x8022a5ff6f504ce53f03289567dc832e338cbb1860789511320c33ede2265ecf"
const payPaymentComponent="0x981d7a5a1f7e2ff23e51aacb28e2009060c7aa65481c3b20be2398ec6577c4e4"
const ss15ZeroAddress="0x0000000000000000000000000000000000000000"
type RegistryReleasePin struct{ServiceID,Implementation,CodeHash,CodeSHA256,MetadataHash,ManifestHash,DependencyRoot,InterfaceHash string;Version uint32;ComponentType uint8}
type EcosystemRegistryConfig struct{
 RPC,ChainID,GenesisHash,Registry,RegistryCodeSHA256,AppStoreOrigin string
 IndexerOrigin,ExplorerOrigin string
 Application RegistryReleasePin
 // Explicit approved extension or Genesis IDs; never infer an address from a name.
 Services map[string]RegistryReleasePin
 ArbitrationCaseRegistry,ArbitrationCaseCodeSHA256,PayDisputeDomain string
 chain *RewardConfig
}
type EcosystemRelease struct{
 ServiceID,Implementation,CodeHash,MetadataHash,ManifestHash,DependencyRoot,InterfaceHash string
 Version uint32
 ComponentType uint8
 FinalizedBlock,FinalizedHash string
 Active bool
 AppStoreURL string `json:",omitempty"`
}
var ecosystemDigest=regexp.MustCompile("^[0-9a-f]{64}$")
var ecosystemNames=map[string]bool{"identity":true,"wallet":true,"pay":true,"attention":true,"shared-rewards":true,"messenger":true,"notifications":true,"media":true,"search":true,"reputation":true,"trust":true,"arbitration":true,"registry":true,"indexer":true,"explorer":true,"analytics":true,"appstore":true}
var ecosystemCanonicalIDs=map[string]string{
 "identity":"0xd7eef8ac3acb1e2441621b252cd3c2f9b0126544c62f616d15ef5e35c91c306d","wallet":"0x2a018c7d44d4feee60ef33e9ba98d01546cf82b2e26ca996785d16612cae42f8","pay":payServiceID,"attention":"0x3bc87e417fb5aa878a9368737057521eefb3d62cef55eac10c8c98fd604d6bb0","messenger":"0x393e53be6a08b539bec80ccf09d0592625e4341b031c6d14daa845bfbe01d7d9","notifications":"0xd007d2e537386b70c9e1e2ed1ab14e90a7e8fb3612337a6158ca6bb23df3973f","search":"0x3578be284ef6ce213f91a612abba3d4bc1b6d0760b29840ce5c82b49f20f30e1","trust":"0x9b1bbe64065b3d27a0a5ecabbd67952bf6e1ee57563b4baa0a18ae9a432dfb3d","arbitration":arbitrationServiceID,"registry":"0xd8c1d5c8180635b7a34b548933a4c07b9db9d0cf39d4e3369f010450bcd7ae73","explorer":"0x8ae5fa1b98d427bbdfa29703f43cce1f0007d4b19109b85ce3c361861e241fd8","analytics":"0xaee9ad4572025bba3a92d0e05a62b5787fd63b54363e57339a99000486e2ea1b","appstore":"0x96e84ca683666d187aecbfaf212205eeb044003547aad46367f5d3d645cf2398",
}
func validReleasePin(p RegistryReleasePin)bool{
 if !rewardAddress.MatchString(p.Implementation)||p.Implementation==ss15ZeroAddress||!ecosystemDigest.MatchString(p.CodeSHA256)||p.Version==0||p.ComponentType<1||p.ComponentType>6{return false}
 for _,v:=range []string{p.ServiceID,p.CodeHash,p.MetadataHash,p.ManifestHash,p.DependencyRoot,p.InterfaceHash}{if !rewardHash.MatchString(v)||v==commerceZero{return false}};return true
}
func ecosystemOrigin(s string)bool{u,e:=url.Parse(s);return e==nil&&u.Scheme=="https"&&u.Hostname()!=""&&u.User==nil&&u.Path==""&&u.RawPath==""&&u.RawQuery==""&&!u.ForceQuery&&u.Fragment==""&&u.String()==s}
func(h *Handler) ConfigureEcosystemRegistry(c EcosystemRegistryConfig)error{return h.ConfigureEcosystemRegistryWithRoots(c,nil)}
func(h *Handler) ConfigureEcosystemRegistryWithRoots(c EcosystemRegistryConfig,roots *x509.CertPool)error{
 if h==nil||h.ecosystemRegistry!=nil||!rewardEndpoint(c.RPC)||!rewardQuantity.MatchString(c.ChainID)||c.ChainID=="0x0"||!rewardHash.MatchString(c.GenesisHash)||!rewardAddress.MatchString(c.Registry)||c.Registry==ss15ZeroAddress||!ecosystemDigest.MatchString(c.RegistryCodeSHA256)||!ecosystemOrigin(c.AppStoreOrigin)||!validReleasePin(c.Application)||c.Application.ServiceID!=SmokeSignalsServiceID||c.Application.ComponentType!=2||len(c.Services)>17{return ErrInvalid}
 // On the actual 420 network use only the canonical ProtocolRegistry address.
 if c.ChainID=="0x1a4"&&c.Registry!="0x0000000000000000000000000000000000000434"{return ErrInvalid}
 if (c.IndexerOrigin!=""||c.ExplorerOrigin!="")&&(!ecosystemOrigin(c.IndexerOrigin)||!ecosystemOrigin(c.ExplorerOrigin)){return ErrInvalid}
 copied:=map[string]RegistryReleasePin{};seen:=map[string]bool{SmokeSignalsServiceID:true}
 for name,p:=range c.Services{if !ecosystemNames[name]||!validReleasePin(p)||seen[p.ServiceID]{return ErrInvalid};if fixed,ok:=ecosystemCanonicalIDs[name];ok&&p.ServiceID!=fixed{return ErrInvalid};seen[p.ServiceID]=true;copied[name]=p};c.Services=copied
 if c.ArbitrationCaseRegistry!=""||c.PayDisputeDomain!=""||c.ArbitrationCaseCodeSHA256!=""{if c.Services["arbitration"].ServiceID==""||c.Services["pay"].ServiceID==""||!rewardAddress.MatchString(c.ArbitrationCaseRegistry)||c.ArbitrationCaseRegistry==ss15ZeroAddress||!ecosystemDigest.MatchString(c.ArbitrationCaseCodeSHA256)||!rewardHash.MatchString(c.PayDisputeDomain)||c.PayDisputeDomain==commerceZero{return ErrInvalid}}
 tr:=http.DefaultTransport.(*http.Transport).Clone();tr.Proxy=nil;tr.TLSClientConfig=&tls.Config{RootCAs:roots,MinVersion:tls.VersionTLS12}
 c.chain=&RewardConfig{RPC:c.RPC,ChainID:c.ChainID,GenesisHash:c.GenesisHash,client:&http.Client{Transport:tr,Timeout:5*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}}
 h.ecosystemRegistry=&c;return nil
}
func(c *EcosystemRegistryConfig) code(ctx context.Context,b rewardBlock,a,digest string)error{
 var raw string;if e:=c.chain.rpc(ctx,"eth_getCode",[]any{a,map[string]any{"blockHash":b.Hash,"requireCanonical":true}},&raw);e!=nil||!strings.HasPrefix(raw,"0x")||len(raw)<4||len(raw)>131074{return ErrInvalid}
 bytes,e:=hex.DecodeString(raw[2:]);if e!=nil{return ErrInvalid};sum:=sha256.Sum256(bytes);if hex.EncodeToString(sum[:])!=digest{return ErrInvalid};return nil
}
func(c *EcosystemRegistryConfig) snapshot(ctx context.Context)(rewardBlock,error){
 var chain string;if e:=c.chain.rpc(ctx,"eth_chainId",[]any{},&chain);e!=nil||chain!=c.ChainID{return rewardBlock{},ErrInvalid}
 g,e:=c.chain.block(ctx,"0x0");if e!=nil||g.Hash!=c.GenesisHash{return rewardBlock{},ErrInvalid}
 b,e:=c.chain.block(ctx,"finalized");if e!=nil{return b,e};if e=c.code(ctx,b,c.Registry,c.RegistryCodeSHA256);e!=nil{return b,e};return b,nil
}
func(c *EcosystemRegistryConfig) resolve(ctx context.Context,b rewardBlock,p RegistryReleasePin)(EcosystemRelease,error){
 var out EcosystemRelease
 w,e:=c.chain.words(ctx,b,c.Registry,"da47d856",p.ServiceID)
 if e!=nil||len(w)!=6||rewardAddr(w[0])!=p.Implementation||w[1]!=p.CodeHash||w[2]!=p.MetadataHash||w[3]!=commerceInt(int64(p.Version))||w[4]==commerceZero||w[5]!=commerceInt(1){return out,ErrInvalid}
 profile,e:=c.chain.words(ctx,b,c.Registry,"de8825ce",p.ServiceID,commerceInt(int64(p.Version)))
 if e!=nil||len(profile)!=4||profile[0]!=commerceInt(int64(p.ComponentType))||profile[1]!=p.ManifestHash||profile[2]!=p.DependencyRoot||profile[3]!=p.InterfaceHash{return out,ErrInvalid}
 if e=c.code(ctx,b,p.Implementation,p.CodeSHA256);e!=nil{return out,e}
 if p.ServiceID==SmokeSignalsServiceID{
  a,e:=c.chain.one(ctx,b,c.Registry,"3cc0fa62",p.ServiceID);if e!=nil||a!=commerceInt(1){return out,ErrInvalid}
  for _,v:=range []struct{selector,want string}{{"da20ec6a",SmokeSignalsServiceID},{"337f3f32",p.ManifestHash},{"67a32810","0x37e31b47939efbfee0894cc9e01cb1dd4310a7a6d053aa698aa7a45060f34fe4"}}{w,e:=c.chain.one(ctx,b,p.Implementation,v.selector);if e!=nil||w!=v.want{return out,ErrInvalid}}
 }
 if e=c.chain.unchanged(ctx,b);e!=nil{return out,e}
 return EcosystemRelease{ServiceID:p.ServiceID,Implementation:p.Implementation,CodeHash:p.CodeHash,MetadataHash:p.MetadataHash,ManifestHash:p.ManifestHash,DependencyRoot:p.DependencyRoot,InterfaceHash:p.InterfaceHash,Version:p.Version,ComponentType:p.ComponentType,FinalizedBlock:b.Number,FinalizedHash:b.Hash,Active:true},nil
}
// AppStore is an independently checked non-authoritative projection. A stale or
// unavailable catalogue cannot make the application or direct social access fail.
func(c *EcosystemRegistryConfig) catalogue(ctx context.Context,v EcosystemRelease)bool{
 r,e:=http.NewRequestWithContext(ctx,"GET",c.AppStoreOrigin+"/v1/apps/"+v.ServiceID,nil);if e!=nil{return false};r.Header.Set("Accept","application/json")
 res,e:=c.chain.client.Do(r);if e!=nil{return false};defer res.Body.Close();if res.StatusCode!=200||res.TLS==nil||!strings.HasPrefix(res.Header.Get("Content-Type"),"application/json"){return false}
 raw,e:=io.ReadAll(io.LimitReader(res.Body,65537));if e!=nil||len(raw)>65536{return false}
 var d struct{Application struct{State string;Listing struct{Canonical struct{ServiceID,Implementation,CodeHash,MetadataHash,ManifestHash,DependencyRoot,InterfaceHash string;Version uint32;ComponentType uint8;Active bool}}}}
 if json.Unmarshal(raw,&d)!=nil||d.Application.State!="active"{return false};p:=d.Application.Listing.Canonical
 return p.Active&&p.ServiceID==v.ServiceID&&p.Version==v.Version&&p.Implementation==v.Implementation&&p.CodeHash==v.CodeHash&&p.MetadataHash==v.MetadataHash&&p.ManifestHash==v.ManifestHash&&p.DependencyRoot==v.DependencyRoot&&p.InterfaceHash==v.InterfaceHash&&p.ComponentType==v.ComponentType
}
func(h *Handler) serveEcosystem(w http.ResponseWriter,r *http.Request,path string){
 if path=="ecosystem/transaction"{h.serveEcosystemTransaction(w,r);return}
 if path=="ecosystem/dispute"{h.serveEcosystemDispute(w,r);return}
 if r.Method!="GET"||r.URL.RawQuery!=""{deny(w,400);return};c:=h.ecosystemRegistry;if c==nil{deny(w,503);return}
 ctx,cancel:=context.WithTimeout(r.Context(),10*time.Second);defer cancel()
 p:=c.Application;if path!="ecosystem"{name:=strings.TrimPrefix(path,"ecosystem/services/");if name==path||!ecosystemNames[name]{deny(w,404);return};p=c.Services[name];if p.ServiceID==""{deny(w,503);return}}
 b,e:=c.snapshot(ctx);if e!=nil{deny(w,503);return};v,e:=c.resolve(ctx,b,p);if e!=nil{deny(w,503);return}
 if path=="ecosystem"&&c.catalogue(ctx,v){if c.chain.unchanged(ctx,b)==nil{v.AppStoreURL=c.AppStoreOrigin+"/#/app/"+v.ServiceID}}
 reply(w,200,v)
}
