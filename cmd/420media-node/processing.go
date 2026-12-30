package main

import (
 "context"
 "encoding/hex"
 "encoding/json"
 "errors"
 "flag"
 "io"
 "net/http"
 "net/url"
 "os"
 "os/signal"
 "path/filepath"
 "strings"
 "syscall"
 "time"

 provider "github.com/420integrated/420-integrated/execution/storage"
 "github.com/420integrated/420-integrated/media/authority"
 "github.com/420integrated/420-integrated/media/node/ethadapter"
 "github.com/420integrated/420-integrated/media/node/mediaprocessor"
 "github.com/420integrated/420-integrated/media/node/operator"
 "github.com/420integrated/420-integrated/media/security"
 "github.com/420integrated/420-integrated/media/storage"
)

var processingErr = errors.New("invalid or unavailable owner processing configuration")
const processingFileLimit = 128 << 10

// All paths and canonical identities originate in the Media owner's private
// configuration. The executable does not accept browser-supplied endpoints,
// credentials, placement plans or arbitrary paths to media.
type processingConfig struct {
 Operator operator.FileConfig
 ChainID uint64
 Network,UploadRoot string
 Codec mediaprocessor.IsolatedConfig
 ScannerSocket,ScannerID string
 ComputeAdapter,ComputeRouter,ComputeGraph string
 StorageContracts provider.RPCStorageContracts
 RightsAssets,RightsClaims,RightsRouter string
 RightsSubjectSelector,RightsClaimSelector,RightsEffectiveSelector,RightsCanUseSelector string
 ProviderOrigin,ProviderService,ProviderReadEnv,ProviderWriteEnv string
 DiscoveryFile string
}

type discoverySnapshot struct {
 ObservedAt time.Time
 Endpoints []provider.ResourceEndpoint
}
type processingDiscovery struct{ path string }

// The snapshot is supplied by the existing owner-controlled operational
// resource discovery service. It is routing evidence only: the actual
// provider validates current canonical placement and exact readback.
func (d processingDiscovery) DiscoverResources(ctx context.Context,req provider.ResourceDiscoveryRequest)([]provider.ResourceEndpoint,error){
 if ctx.Err()!=nil{return nil,ctx.Err()}
 var s discoverySnapshot
 if err:=readProcessingFile(d.path,&s);err!=nil{return nil,err}
 now:=time.Now()
 if s.ObservedAt.After(now)||now.Sub(s.ObservedAt)>time.Minute||len(s.Endpoints)==0||len(s.Endpoints)>64{return nil,processingErr}
 var out []provider.ResourceEndpoint
 for _,e:=range s.Endpoints{
  if e.State!=provider.ResourceServiceRunning{continue}
  for _,c:=range req.Capabilities{if e.Capability==c{out=append(out,e);break}}
 }
 return out,ctx.Err()
}

func readProcessingFile(path string,out any)error{
 if !filepath.IsAbs(path)||filepath.Clean(path)!=path{return processingErr}
 parent,err:=filepath.EvalSymlinks(filepath.Dir(path))
 if err!=nil||parent!=filepath.Dir(path){return processingErr}
 st,err:=os.Lstat(path)
 if err!=nil||!st.Mode().IsRegular()||st.Size()<=0||st.Size()>processingFileLimit||st.Mode().Perm()&0077!=0{return processingErr}
 f,err:=os.Open(path);if err!=nil{return processingErr};defer f.Close()
 opened,err:=f.Stat();if err!=nil||!os.SameFile(st,opened){return processingErr}
 d:=json.NewDecoder(io.LimitReader(f,processingFileLimit+1));d.DisallowUnknownFields()
 if err=d.Decode(out);err!=nil{return processingErr}
 var extra any;if d.Decode(&extra)!=io.EOF{return processingErr}
 return nil
}

func processingWord(raw string)([32]byte,error){
 var out [32]byte
 if len(raw)!=66||!strings.HasPrefix(raw,"0x"){return out,processingErr}
 b,err:=hex.DecodeString(raw[2:]);if err!=nil{return out,processingErr}
 copy(out[:],b);if out==([32]byte{}){return out,processingErr};return out,nil
}
func processingRPCURL(raw string)bool{
 u,err:=url.Parse(raw);if err!=nil||u.Host==""||u.User!=nil||u.Fragment!=""{return false}
 return u.Scheme=="https"||u.Scheme=="http"&&(u.Hostname()=="127.0.0.1"||u.Hostname()=="::1")
}
func processingOpen(root string)security.SourceOpener{
 return func(ctx context.Context,path string)(io.ReadCloser,error){
  if ctx.Err()!=nil{return nil,ctx.Err()}
  if !filepath.IsAbs(path)||filepath.Clean(path)!=path{return nil,processingErr}
  rel,err:=filepath.Rel(root,path);if err!=nil||rel=="."||rel==".."||strings.HasPrefix(rel,".."+string(os.PathSeparator)){return nil,processingErr}
  resolved,err:=filepath.EvalSymlinks(path);if err!=nil||resolved!=path{return nil,processingErr}
  st,err:=os.Lstat(path);if err!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0{return nil,processingErr}
  if stat,ok:=st.Sys().(*syscall.Stat_t);!ok||stat.Nlink!=1{return nil,processingErr}
  f,err:=os.Open(path);if err!=nil{return nil,processingErr}
  opened,err:=f.Stat();if err!=nil||!os.SameFile(st,opened){_ = f.Close();return nil,processingErr}
  return f,nil
 }
}

func composeProcessing(c processingConfig)(*storage.CanonicalDerivativeRuntime,error){
 cfg,err:=c.Operator.Runtime();if err!=nil||!processingRPCURL(cfg.RPCURL)||c.ChainID==0||c.Network==""{return nil,processingErr}
 if c.Codec.MaxInputBytes>16<<20||c.Codec.MaxOutputBytes>16<<20{return nil,processingErr}
 graph,err:=processingWord(c.ComputeGraph);if err!=nil{return nil,err}
 client:=&http.Client{Timeout:30*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 rpc,err:=ethadapter.NewHTTPRPC(cfg.RPCURL,client);if err!=nil{return nil,err}
 signer,err:=ethadapter.NewHTTPSigner(cfg.SignerURL,cfg.SignerTokenEnv,client);if err!=nil{return nil,err}
 cursor,err:=ethadapter.NewFileCursor(cfg.CursorPath);if err!=nil{return nil,err}
 abi:=ethadapter.ABIConfig{
  JobsSelector:[4]byte{0x38,0xed,0x7c,0xfc},
  AcceptSelector:[4]byte{0xb1,0xac,0x28,0x06},
  MarkRunningSelector:[4]byte{0x31,0x83,0x53,0xe3},
  CommitResultSelector:[4]byte{0xdc,0x2a,0xf2,0x9b},
  JobCreatedTopic:"0xb5143db0b4af8350d49341f15d5e20f39f2f7106e2dabc4e4ddea482938775a0",
 }
 backend,err:=ethadapter.NewRPCBackend(rpc,signer,cursor,cfg.MarketAddress,cfg.Node.OperatorID,abi,cfg.StartBlock);if err!=nil{return nil,err}
 chain,err:=ethadapter.New(backend);if err!=nil{return nil,err}
 funding,err:=ethadapter.NewComputeFunding(rpc,signer,c.ChainID,c.ComputeAdapter,cfg.MarketAddress,c.ComputeRouter,graph);if err!=nil{return nil,err}
 rights,err:=authority.NewEthereumRightsReader(rpc,c.RightsAssets,c.RightsClaims,c.RightsRouter,c.RightsSubjectSelector,c.RightsClaimSelector,c.RightsEffectiveSelector,c.RightsCanUseSelector);if err!=nil{return nil,err}
 read,write:=os.Getenv(c.ProviderReadEnv),os.Getenv(c.ProviderWriteEnv)
 if read==""||write==""||read==write||!filepath.IsAbs(c.DiscoveryFile){return nil,processingErr}
 p:=provider.MediaProvider{Reader:provider.RPCStorageReader{Backend:provider.RPCBackend{URL:cfg.RPCURL,Client:client},Contracts:c.StorageContracts,StartBlock:cfg.StartBlock},Discovery:processingDiscovery{c.DiscoveryFile},Origin:c.ProviderOrigin,ServiceID:c.ProviderService,ReadToken:read,WriteToken:write,Client:client}
 uploads,err:=storage.NewScopedVideoUploads(c.UploadRoot,c.ChainID,c.Network,p,authority.Guard{Rights:rights},nil);if err!=nil{return nil,err}
 bound:=c.Codec.MaxInputBytes;if c.Codec.MaxOutputBytes>bound{bound=c.Codec.MaxOutputBytes}
 scanner,err:=security.NewClamdScanner(c.ScannerSocket,c.ScannerID,processingOpen(c.Codec.Root),bound,30*time.Second);if err!=nil{return nil,err}
 return storage.NewCanonicalDerivativeRuntime(uploads,chain,cfg.Node.OperatorID,c.Codec,scanner,funding)
}

// Explicit two-stage dispatch: first generate private evidence, then accept
// owner-supplied, already-authorized placements for the exact derivative
// digests. A duplicate commit invocation reconciles the durable intent.
func processing(args []string)error{
 if len(args)==0{return processingErr}
 mode:=args[0]
 f:=flag.NewFlagSet("processing "+mode,flag.ContinueOnError)
 config:=f.String("config","","private owner config")
 job:=f.String("job","","canonical running Media job")
 plan:=f.String("placements","","private owner placement plan")
 if err:=f.Parse(args[1:]);err!=nil||f.NArg()!=0{return processingErr}
 if mode!="generate"&&mode!="commit"{return processingErr}
 if mode=="generate"&&*plan!=""||mode=="commit"&&*plan==""{return processingErr}
 id,err:=processingWord(*job);if err!=nil{return err}
 var cfg processingConfig
 if err=readProcessingFile(*config,&cfg);err!=nil{return err}
 var placements []storage.DerivativePlacement
 if mode=="commit"{if err=readProcessingFile(*plan,&placements);err!=nil||len(placements)!=3{return processingErr}}
 rt,err:=composeProcessing(cfg);if err!=nil{return err}
 ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer stop()
 ctx,cancel:=context.WithTimeout(ctx,10*time.Minute);defer cancel()
 out:=json.NewEncoder(os.Stdout)
 if mode=="generate"{
  result,err:=rt.Generate(ctx,id);if err!=nil{return err}
  // Do not disclose host paths in portable receipts.
  result.Directory="";for i:=range result.Items{result.Items[i].Path=""}
  return out.Encode(result)
 }
 result,err:=rt.CommitConfirmed(ctx,id,placements);if err!=nil{return err}
 return out.Encode(result)
}
