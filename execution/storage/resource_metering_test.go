package storage

import (
 "context"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
)

func TestResource8A9Metering(t *testing.T) {
 id:=func(v byte)(w [32]byte){w[31]=v;return}
 addr:=func(v byte)string{return meteringAddress(id(v))}
 sid,rid,usage,provider,node,offer:=id(1),id(2),id(3),id(4),id(5),id(6)
 consumer:=addr(7);sessions,offers,nodes,receipts:=addr(8),addr(9),addr(10),addr(11)
 service:=keccak256([]byte("420/RESOURCE/SERVICE/CACHE/V1"))
 block:=wordHex(id(12))
 runtime,e:=NewResourceNetworkRuntime(wordHex(provider),wordHex(node));if e!=nil{t.Fatal(e)}
 if e=runtime.Register(ResourceServiceDescriptor{ProviderID:wordHex(provider),NodeID:wordHex(node),ServiceID:"cache",Capabilities:[]ResourceCapability{ResourceCapabilityCache}});e!=nil{t.Fatal(e)}
 for _,s:=range []ResourceServiceState{ResourceServiceStarting,ResourceServiceRunning}{if e=runtime.Transition("cache",s);e!=nil{t.Fatal(e)}}
 words:=func(ws ...[32]byte)string{out:="0x";for _,w:=range ws{out+=wordHex(w)[2:]};return out}
 responses:=map[string]string{
 calldata("receiptRegistry()"):words(id(11)),calldata("sessions()"):words(id(8)),calldata("offers()"):words(id(9)),calldata("nodes()"):words(id(10)),
 calldata("getSession(bytes32)",sid):words(offer,id(7),id(20),id(100),id(1),id(99),id(2),id(1)),
 calldata("getOffer(bytes32)",offer):words(node,service,id(2),id(20),id(13),id(99),id(1),id(1)),
 calldata("getNode(bytes32)",node):words(provider,service,id(14),id(15),id(16),id(1),id(2),id(1)),
 calldata("getMetering(bytes32)",sid):words(id(2),id(13),id(5),usage,id(5),id(10),id(1),id(0)),
 calldata("acknowledgedReceipt(bytes32)",sid):words(rid),
 calldata("getReceipt(bytes32)",rid):words(sid,node,id(5),usage,id(50),id(1)),
 calldata("canonicalReceiptId(bytes32,uint128,bytes32)",sid,id(5),usage):words(rid),
 }
 server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 var q struct{Method string;Params []json.RawMessage}
 if json.NewDecoder(r.Body).Decode(&q)!=nil{http.Error(w,"bad",400);return}
 var result interface{}
 switch q.Method{
 case "eth_chainId":result="0x1"
 case "eth_getBlockByNumber":result=map[string]string{"number":"0x10","hash":block}
 case "eth_call":
 var call map[string]string;var tag string
 _=json.Unmarshal(q.Params[0],&call);_=json.Unmarshal(q.Params[1],&tag)
 if tag!="0x10"{t.Error("unpinned call")}
 result=responses[call["data"]]
 default:t.Error(q.Method)
 }
 _=json.NewEncoder(w).Encode(map[string]interface{}{"jsonrpc":"2.0","id":1,"result":result})
 }));defer server.Close()
 reader:=RPCResourceMeteringReader{Backend:RPCBackend{URL:server.URL,Client:server.Client()},ChainID:"0x1",Sessions:sessions,Offers:offers,Nodes:nodes,Receipts:receipts}
 obs:=ResourceMeteringObservation{ServiceID:"cache",Capability:ResourceCapabilityCache,SessionID:wordHex(sid),ReceiptID:wordHex(rid),Consumer:consumer,Units:"5",UsageHash:wordHex(usage)}
 evidence,e:=reader.Reconcile(context.Background(),runtime,obs)
 if e!=nil||!evidence.Finalized||evidence.Amount420!="10"{t.Fatal(evidence,e)}
 for _,change:=range []func(*ResourceMeteringObservation){func(o *ResourceMeteringObservation){o.Units="6"},func(o *ResourceMeteringObservation){o.Consumer=addr(99)},func(o *ResourceMeteringObservation){o.UsageHash=wordHex(id(99))},func(o *ResourceMeteringObservation){o.ReceiptID=wordHex(id(99))}}{
 bad:=obs;change(&bad);if _,e:=reader.Reconcile(context.Background(),runtime,bad);e==nil{t.Fatal("accepted divergent usage")}
 }
 responses[calldata("getMetering(bytes32)",sid)]=strings.Replace(responses[calldata("getMetering(bytes32)",sid)],wordHex(id(10))[2:],wordHex(id(11))[2:],1)
 if _,e:=reader.Reconcile(context.Background(),runtime,obs);e==nil{t.Fatal("accepted divergent final amount")}
}
