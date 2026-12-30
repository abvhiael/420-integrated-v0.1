package main

import (
 "context"
 "encoding/json"
 "os"
 "path/filepath"
 "testing"
 "time"

 provider "github.com/420integrated/420-integrated/execution/storage"
)

func TestDT09OwnerProcessingInputs(t *testing.T){
 root:=t.TempDir()
 path:=filepath.Join(root,"config.json")
 if err:=os.WriteFile(path,[]byte("{}"),0644);err!=nil{t.Fatal(err)}
 var c processingConfig
 if err:=readProcessingFile(path,&c);err==nil{t.Fatal("public config accepted")}
 if err:=os.Chmod(path,0600);err!=nil{t.Fatal(err)}
 if err:=readProcessingFile(path,&c);err!=nil{t.Fatal(err)}
 if _,err:=composeProcessing(c);err==nil{t.Fatal("missing dependencies accepted")}
 if err:=processing([]string{"commit","-config",path});err==nil{t.Fatal("missing job accepted")}
 if err:=os.WriteFile(path,[]byte("{\"unknown\":1}"),0600);err!=nil{t.Fatal(err)}
 if err:=readProcessingFile(path,&c);err==nil{t.Fatal("unknown config accepted")}
 source:=filepath.Join(root,"source")
 if err:=os.WriteFile(source,[]byte("local fixture"),0600);err!=nil{t.Fatal(err)}
 f,err:=processingOpen(root)(context.Background(),source);if err!=nil{t.Fatal(err)};f.Close()
 outside:=filepath.Join(t.TempDir(),"outside")
 if err:=os.WriteFile(outside,[]byte("other fixture"),0600);err!=nil{t.Fatal(err)}
 if _,err:=processingOpen(root)(context.Background(),outside);err==nil{t.Fatal("outside root admitted")}
 link:=filepath.Join(root,"link")
 if err:=os.Symlink(outside,link);err!=nil{t.Fatal(err)}
 if _,err:=processingOpen(root)(context.Background(),link);err==nil{t.Fatal("symlink admitted")}
 discovery:=filepath.Join(root,"discovery.json")
 snap:=discoverySnapshot{ObservedAt:time.Now().Add(-2*time.Minute),Endpoints:[]provider.ResourceEndpoint{{Capability:provider.ResourceCapabilityStore,State:provider.ResourceServiceRunning}}}
 save:=func(){b,_:=json.Marshal(snap);if err:=os.WriteFile(discovery,b,0600);err!=nil{t.Fatal(err)}}
 save()
 d:=processingDiscovery{discovery}
 req:=provider.ResourceDiscoveryRequest{Capabilities:[]provider.ResourceCapability{provider.ResourceCapabilityStore}}
 if _,err=d.DiscoverResources(context.Background(),req);err==nil{t.Fatal("stale discovery accepted")}
 snap.ObservedAt=time.Now();save()
 out,err:=d.DiscoverResources(context.Background(),req);if err!=nil||len(out)!=1{t.Fatal("current snapshot rejected",err)}
}
