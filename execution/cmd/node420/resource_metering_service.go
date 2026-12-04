package main

import (
 "context"
 "encoding/json"
 "flag"
 "io"
 "log/slog"
 "net/http"
 "os"
 "strings"
 "time"

 storage "github.com/420integrated/420-integrated/execution/storage"
)

var (
 resourceMeteringEnabled=flag.Bool("resource-metering",false,"enable read-only canonical resource metering reconciliation")
 resourceMeteringFile=flag.String("resource-metering.observations","","operator-owned local JSON usage observation file")
 resourceMeteringProvider=flag.String("resource-metering.provider-id","","canonical provider ID")
 resourceMeteringNode=flag.String("resource-metering.node-id","","canonical node ID")
 resourceMeteringServiceID=flag.String("resource-metering.service-id","","local metered service identity")
 resourceMeteringCapability=flag.String("resource-metering.capability","","store, cache or relay")
 resourceMeteringChain=flag.String("resource-metering.chain-id","","canonical chain ID in hex")
 resourceMeteringSessions=flag.String("resource-metering.sessions","","canonical session registry")
 resourceMeteringOffers=flag.String("resource-metering.offers","","canonical offer registry")
 resourceMeteringNodes=flag.String("resource-metering.nodes","","canonical node registry")
 resourceMeteringReceipts=flag.String("resource-metering.receipts","","canonical receipt registry")
 resourceMeteringInterval=flag.Duration("resource-metering.interval",time.Minute,"usage reconciliation interval")
)

type nodeResourceMeteringService struct {
 reader storage.RPCResourceMeteringReader
 runtime *storage.ResourceNetworkRuntime
 file string
 interval time.Duration
}

func readResourceMeteringObservations(path string)([]storage.ResourceMeteringObservation,error){
 info,err:=os.Lstat(path)
 if err!=nil||!info.Mode().IsRegular()||info.Mode().Perm()&0077!=0||info.Size()>1<<20{return nil,storage.ErrResourceAccounting}
 f,err:=os.Open(path);if err!=nil{return nil,err};defer f.Close()
 opened,err:=f.Stat();if err!=nil||!os.SameFile(info,opened)||opened.Mode().Perm()&0077!=0{return nil,storage.ErrResourceAccounting}
 decoder:=json.NewDecoder(io.LimitReader(f,(1<<20)+1));decoder.DisallowUnknownFields()
 var observations []storage.ResourceMeteringObservation
 if decoder.Decode(&observations)!=nil||decoder.Decode(new(interface{}))!=io.EOF||len(observations)==0||len(observations)>256{return nil,storage.ErrResourceAccounting}
 return observations,nil
}

func newNodeResourceMeteringService(rpc string)(serviceRunner,error){
 if *resourceMeteringFile==""||*resourceMeteringInterval<=0||*resourceMeteringChain==""||storage.ValidateResourceHTTPOrigin(rpc,"")!=nil{return nil,storage.ErrResourceAccounting}
 for _,v:=range []string{*resourceMeteringSessions,*resourceMeteringOffers,*resourceMeteringNodes,*resourceMeteringReceipts}{
  if len(v)!=42||!strings.HasPrefix(v,"0x"){return nil,storage.ErrResourceAccounting}
 }
 cap:=storage.ResourceCapability(*resourceMeteringCapability)
 if cap!=storage.ResourceCapabilityStore&&cap!=storage.ResourceCapabilityCache&&cap!=storage.ResourceCapabilityRelay{return nil,storage.ErrResourceAccounting}
 runtime,err:=storage.NewResourceNetworkRuntime(*resourceMeteringProvider,*resourceMeteringNode);if err!=nil{return nil,err}
 if err=runtime.Register(storage.ResourceServiceDescriptor{ProviderID:*resourceMeteringProvider,NodeID:*resourceMeteringNode,ServiceID:*resourceMeteringServiceID,Capabilities:[]storage.ResourceCapability{cap}});err!=nil{return nil,err}
 if err=runtime.Transition(*resourceMeteringServiceID,storage.ResourceServiceStarting);err!=nil{return nil,err}
 if err=runtime.Transition(*resourceMeteringServiceID,storage.ResourceServiceRunning);err!=nil{return nil,err}
 if _,err=readResourceMeteringObservations(*resourceMeteringFile);err!=nil{return nil,err}
 return &nodeResourceMeteringService{reader:storage.RPCResourceMeteringReader{Backend:storage.RPCBackend{URL:rpc,Client:&http.Client{Timeout:10*time.Second}},ChainID:*resourceMeteringChain,Sessions:*resourceMeteringSessions,Offers:*resourceMeteringOffers,Nodes:*resourceMeteringNodes,Receipts:*resourceMeteringReceipts},runtime:runtime,file:*resourceMeteringFile,interval:*resourceMeteringInterval},nil
}

func(s *nodeResourceMeteringService) reconcile(ctx context.Context)error{
 observations,err:=readResourceMeteringObservations(s.file);if err!=nil{return err}
 for _,observation:=range observations{
  check,cancel:=context.WithTimeout(ctx,30*time.Second)
  _,err=s.reader.Reconcile(check,s.runtime,observation);cancel()
  if err!=nil{return storage.ErrResourceAccounting}
 }
 return nil
}

func(s *nodeResourceMeteringService) Run(ctx context.Context)error{
 ticker:=time.NewTicker(s.interval);defer ticker.Stop()
 for{
  if ctx.Err()!=nil{return nil}
  if err:=s.reconcile(ctx);err!=nil{slog.Warn("resource metering reconciliation failed")}else{slog.Info("resource metering reconciliation verified")}
  select{case <-ctx.Done():return nil;case <-ticker.C:}
 }
}
