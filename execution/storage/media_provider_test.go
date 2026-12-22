package storage

import (
 "bytes"
 "context"
 "encoding/hex"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "time"
)

type mediaTestDiscovery struct { endpoint ResourceEndpoint }
func (d mediaTestDiscovery) DiscoverResources(context.Context,ResourceDiscoveryRequest)([]ResourceEndpoint,error){return []ResourceEndpoint{d.endpoint},nil}

// The contract responses here are explicit ABI fixtures, not a deployed
// blockchain. The provider is the actual TLS HTTP transport and FileStore.
func TestSS07CanonicalProviderTransport(t *testing.T){
 ctx:=context.Background()
 payload:=[]byte("SS07 canonical media fixture")
 root,_:=bytes32Arg(DeveloperShardRoot(payload))
 aid,rid,cid,oid,mid,nid,provider,scheme,mhash:=wordWithByte(1),wordWithByte(2),wordWithByte(3),wordWithByte(4),wordWithByte(5),wordWithByte(6),wordWithByte(7),wordWithByte(8),wordWithByte(9)
 owner:=wordWithByte(10)
 now:=time.Now().UTC();start:=uint64(now.Add(-time.Hour).Unix());end:=uint64(now.Add(time.Hour).Unix());size:=uint64(len(payload))
 in:=MediaPlacement{Consumer:"0x"+hex.EncodeToString(owner[12:]),NodeID:wordHex(nid),Object:DeveloperObjectRef{ObjectID:wordHex(oid),ManifestID:wordHex(mid),ShardRoot:hex.EncodeToString(root[:]),SizeBytes:size,CommitmentID:wordHex(cid)},Preconditions:DeveloperUploadPreconditions{AgreementID:wordHex(aid),CapacityReservationID:wordHex(rid),CommitmentID:wordHex(cid)}}
 a:=make([][32]byte,18);a[0]=owner;a[2]=oid;a[3]=root;a[4]=mhash;a[7]=scheme;a[8]=cid;a[9]=rid;a[10]=uintWord(size);a[11]=uintWord(start);a[12]=uintWord(end);a[13]=uintWord(60);a[14]=uintWord(1);a[15]=uintWord(1);a[16]=uintWord(2);a[17]=uintWord(1)
 m:=make([][32]byte,13);m[0]=owner;m[1]=oid;m[2]=root;m[3]=mhash;m[6]=uintWord(size);m[8]=uintWord(1);m[9]=uintWord(1);m[10]=uintWord(1);m[11]=uintWord(1);m[12]=uintWord(1)
 p:=[][32]byte{mid,aid,cid,nid,root,uintWord(size),uintWord(0),uintWord(1)}
 c:=make([][32]byte,10);c[0]=provider;c[1]=nid;c[2]=scheme;c[3]=root;c[6]=uintWord(size);c[7]=uintWord(start);c[8]=uintWord(end);c[9]=uintWord(1)
 r:=[][32]byte{nid,aid,uintWord(size),uintWord(end),uintWord(1),uintWord(1)}
 retired:=false;sealed:=true;changedBlock:=false;blockReads:=0
 rpc:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,req *http.Request){
 var call struct{Method string;Params []json.RawMessage}
 if err:=json.NewDecoder(req.Body).Decode(&call);err!=nil{t.Error(err);http.Error(w,"bad",400);return}
 var result any
 switch call.Method{
 case "eth_blockNumber":result="0x10"
 case "eth_getBlockByNumber":blockReads++;hash:=wordHex(wordWithByte(99));if changedBlock&&blockReads%2==0{hash=wordHex(wordWithByte(98))};result=map[string]string{"number":"0x10","hash":hash}
 case "eth_call":
 var x map[string]string;var tag string;_ =json.Unmarshal(call.Params[0],&x);_ =json.Unmarshal(call.Params[1],&tag)
 if tag!="0x10"{t.Error("unpinned block");http.Error(w,"bad",400);return}
 data:=x["data"];if len(data)<10{http.Error(w,"bad",400);return}
 selector:=data[:10]
 matches:=func(sig string)bool{return selector==calldata(sig)[:10]}
 flag:=uintWord(1);if retired{flag=uintWord(0)}
 switch{
 case matches("getAgreement(bytes32)"):if retired{a[16]=uintWord(3)}else{a[16]=uintWord(2)};result=encodeWords(a)
 case matches("canonicalManifestId(address,bytes32,bytes32)"):result=encodeWords([][32]byte{mid})
 case matches("getManifest(bytes32)"):if sealed{m[11]=uintWord(1)}else{m[11]=uintWord(0)};result=encodeWords(m)
 case matches("placementAt(bytes32,uint32)"):result=encodeWords(p)
 case matches("getCommitment(bytes32)"):result=encodeWords(c)
 case matches("getReservation(bytes32)"):r[4]=flag;result=encodeWords(r)
 case matches("isEffective(bytes32)"),matches("isLive(bytes32)"),matches("isReservationActive(bytes32)"):result=encodeWords([][32]byte{flag})
 case matches("collateralReleased(bytes32)"):result=encodeWords([][32]byte{uintWord(1)})
 default:t.Errorf("unknown selector %s",selector);http.Error(w,"bad",400);return
 }
 default:http.Error(w,"bad",400);return
 }
 w.Header().Set("Content-Type","application/json");_ =json.NewEncoder(w).Encode(map[string]any{"jsonrpc":"2.0","id":1,"result":result})
 }));defer rpc.Close()
 reader:=RPCStorageReader{Backend:RPCBackend{URL:rpc.URL,Client:rpc.Client()},Contracts:testContracts()}
 evidence,e:=reader.VerifyMediaPlacement(ctx,in,false);if e!=nil{t.Fatal(e)}
 projection:=&StorageProjection{snapshots:map[string]AssignmentSnapshot{in.Preconditions.AgreementID:{Assignment:evidence.Assignment}}}
 store,e:=OpenFileStore(t.TempDir());if e!=nil{t.Fatal(e)}
 runtime,e:=NewRuntime(in.NodeID,1024,store,projection,nil);if e!=nil{t.Fatal(e)}
 service:=&Service{cfg:ServiceConfig{NodeID:in.NodeID,ReadAuthToken:"read-fixture",WriteAuthToken:"write-fixture"},projection:projection,runtime:runtime,status:ServiceStatus{Ready:true}}
 server:=httptest.NewTLSServer(NewTransportHandler(service));defer server.Close()
 adapter:=MediaProvider{Reader:reader,Origin:server.URL,ServiceID:"store-fixture",ReadToken:"read-fixture",WriteToken:"write-fixture",Client:server.Client(),Discovery:mediaTestDiscovery{ResourceEndpoint{ProviderID:wordHex(provider),NodeID:in.NodeID,ServiceID:"store-fixture",Capability:ResourceCapabilityStore,State:ResourceServiceRunning,Endpoint:server.URL}}}
 plan,e:=adapter.Prepare(ctx,in,"media-fixture");if e!=nil{t.Fatal(e)}
 bad:=in;bad.Consumer="0x"+strings.Repeat("1",40);if _,e=adapter.Prepare(ctx,bad,"media-fixture");e==nil{t.Fatal("foreign consumer")}
 forged:=plan;forged.ServiceID="forged";if _,e=adapter.Ingest(ctx,in,forged,bytes.NewReader(payload));e==nil{t.Fatal("forged plan")}
 if _,e=adapter.Ingest(ctx,in,plan,bytes.NewReader([]byte("bad payload")));e==nil{t.Fatal("invalid bytes")}
 if runtime.Capacity().UsedBytes!=0{t.Fatal("unexpected provider mutation")}
 for i:=0;i<2;i++{receipt,e:=adapter.Ingest(ctx,in,plan,bytes.NewReader(payload));if e!=nil||receipt.UploadID!=plan.UploadID||receipt.SizeBytes!=size{t.Fatal("ingest",receipt,e)}}
 if runtime.Capacity().UsedBytes!=size{t.Fatal("duplicate capacity consumption")}
 if _,e=adapter.VerifyStored(ctx,in);e!=nil{t.Fatal("readback",e)}
 body,readEvidence,e:=adapter.ReadStored(ctx,in);if e!=nil||!bytes.Equal(body,payload)||readEvidence.ObjectSize!=size{t.Fatal("verified retrieval",e)}
 if _,e=runtime.RetireMediaPlacement(ctx,reader,in);e==nil{t.Fatal("early retirement")}
 sealed=false;if _,e=adapter.VerifyStored(ctx,in);e==nil{t.Fatal("unsealed manifest")};sealed=true
 changedBlock=true;blockReads=0;if _,e=reader.VerifyMediaPlacement(ctx,in,false);e==nil{t.Fatal("reorganized block")};changedBlock=false
 retired=true
 if _,e=adapter.VerifyStored(ctx,in);e==nil{t.Fatal("retired read authorization")}
 if body,_,e:=adapter.ReadStored(ctx,in);e==nil||body!=nil{t.Fatal("retired bytes escaped")}
 for i:=0;i<2;i++{if _,e=runtime.RetireMediaPlacement(ctx,reader,in);e!=nil{t.Fatal("retirement",e)}}
 if runtime.Capacity().UsedBytes!=0{t.Fatal("capacity not reconciled")}
 if _,_,e=runtime.Retrieve(ctx,in.Object.CommitmentID,0,0);e==nil{t.Fatal("retired payload retained")}
}
