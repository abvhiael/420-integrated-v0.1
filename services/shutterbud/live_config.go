package shutterbud
import(
 "context"
 "crypto/sha256"
 "encoding/hex"
 "math/big"
 "net/http"
 "regexp"
 "strconv"
 "strings"
 "time"
 media "github.com/420integrated/420-integrated/media/livestream"
 security "github.com/420integrated/420-integrated/media/security"
)
type LiveConfig struct{
 RPC,ChainID,Network,GenesisHash,Registry,RegistrySHA256,ApprovalManifest,ScorePolicy,IssuerEndpoint,IssuerCredential,MediaRoot,ScanDB string
 MaxAudience,MaxRooms int
 HTTP *http.Client `json:"-"`
 chain RewardConfig
 verifier security.SessionVerifier
 spool *media.SegmentSpool
 scanner CanonicalMediaConfig
}
var liveDigest=regexp.MustCompile("^[0-9a-f]{64}$")
func(h *Handler) ConfigureLive(c LiveConfig)error{
 if h==nil||h.live!=nil||!rewardEndpoint(c.RPC)||!rewardAddress.MatchString(c.Registry)||c.Registry=="0x"+strings.Repeat("0",40)||!liveDigest.MatchString(c.RegistrySHA256)||!rewardHash.MatchString(c.GenesisHash)||!rewardHash.MatchString(c.ApprovalManifest)||!rewardHash.MatchString(c.ScorePolicy)||!rewardQuantity.MatchString(c.ChainID)||strings.TrimSpace(c.Network)!=c.Network||c.Network==""||c.MaxAudience<1||c.MaxAudience>100||c.MaxRooms<1||c.MaxRooms>8{return ErrInvalid}
 if n,e:=strconv.ParseUint(c.ChainID[2:],16,64);e!=nil||n==0{return ErrInvalid}
 var client http.Client;if c.HTTP!=nil{client=*c.HTTP};client.Timeout=5*time.Second;client.Jar=nil;client.CheckRedirect=func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}
 c.chain=RewardConfig{RPC:c.RPC,ChainID:c.ChainID,GenesisHash:c.GenesisHash,client:&client}
 var e error;c.verifier,e=security.NewShutterBudMediaSessionVerifier(c.IssuerEndpoint,c.IssuerCredential,&client);if e!=nil{return e}
 c.spool,e=media.NewSegmentSpool(c.MediaRoot);if e!=nil{return e}
 c.scanner=CanonicalMediaConfig{ScanDB:c.ScanDB};if !strings.HasPrefix(c.ScanDB,"/")||c.scanner.scannerReady()!=nil||VideoToolsReady()!=nil{return ErrInvalid}
 h.live=&c;return nil
}
// Verify actual registry code, chain, genesis and current stream controller.
// Latest state is used so retirement/offline revokes the data plane promptly.
func(c *LiveConfig) canonical(ctx context.Context,ref,wallet string,live bool)error{
 if !rewardHash.MatchString(ref)||!rewardAddress.MatchString(wallet){return errDenied}
 var chain,code string;if c.chain.rpc(ctx,"eth_chainId",[]any{},&chain)!=nil||chain!=c.ChainID{return errDenied}
 genesis,e:=c.chain.block(ctx,"0x0");if e!=nil||genesis.Hash!=c.GenesisHash{return errDenied}
 var b rewardBlock;var latest struct{Number,Hash,Timestamp string};if c.chain.rpc(ctx,"eth_getBlockByNumber",[]any{"latest",false},&latest)!=nil||!rewardQuantity.MatchString(latest.Number)||!rewardHash.MatchString(latest.Hash)||!rewardQuantity.MatchString(latest.Timestamp){return errDenied};b=rewardBlock{Number:latest.Number,Hash:latest.Hash};stamp:=rewardUint(latest.Timestamp);if !stamp.IsInt64()||stamp.Int64()<time.Now().Unix()-300||stamp.Int64()>time.Now().Unix()+60{return errDenied}
 if c.chain.rpc(ctx,"eth_getCode",[]any{c.Registry,map[string]any{"blockHash":b.Hash,"requireCanonical":true}},&code)!=nil||len(code)<4||!strings.HasPrefix(code,"0x"){return errDenied}
 bytes,e:=hex.DecodeString(code[2:]);if e!=nil{return errDenied};sum:=sha256.Sum256(bytes);if hex.EncodeToString(sum[:])!=c.RegistrySHA256{return errDenied}
 words,e:=c.chain.words(ctx,b,c.Registry,rewardSelector("streams(bytes32)"),ref);if e!=nil||len(words)!=8||rewardAddr(words[0])!=wallet||rewardUint(words[7]).Cmp(big.NewInt(1))!=0{return errDenied}
 state:=rewardUint(words[6]);if live&&state.Cmp(big.NewInt(2))!=0||!live&&(state.Sign()==0||state.Cmp(big.NewInt(4))>=0){return errDenied}
 current,e:=c.chain.block(ctx,b.Number);if e!=nil||current.Hash!=b.Hash{return errDenied};return nil
}
func(c *LiveConfig) publisher(ctx context.Context,token,actor,ref,wallet string)(string,error){
 n,_:=strconv.ParseUint(c.ChainID[2:],16,64)
 claim,e:=security.RequireSession(ctx,c.verifier,token,n,c.Network,"media.livestream",time.Now());if e!=nil||claim.Actor!=actor||!claim.Capabilities["media.shutterbud"]{return "",errDenied}
 verified:=strings.ToLower(claim.Wallet);if !rewardAddress.MatchString(verified)||verified=="0x"+strings.Repeat("0",40)||wallet!=""&&wallet!=verified{return "",errDenied}
 if e=c.canonical(ctx,ref,verified,true);e!=nil{return "",e};return verified,nil
}
