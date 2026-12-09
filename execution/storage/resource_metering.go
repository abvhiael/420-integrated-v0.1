package storage

import (
 "context"
 "math/big"
 "strings"
)

// ResourceMeteringObservation is locally reproduced cumulative usage, not a
// provider's unverified claim. Units are decimal uint128 base units.
type ResourceMeteringObservation struct {
 ServiceID string
 Capability ResourceCapability
 SessionID, ReceiptID, Consumer, Units, UsageHash string
}

// ResourceMeteringEvidence is derived from canonical session, offer, node and
// receipt contracts at a single finalized block. It does not authorize payment.
type ResourceMeteringEvidence struct {
 Block BlockRef
 ProviderID, NodeID, Consumer, ReceiptID, Units, UsageHash, Amount420 string
 Finalized bool
}

type RPCResourceMeteringReader struct {
 Backend RPCBackend
 ChainID, Sessions, Offers, Nodes, Receipts string
}

func meteringWord(v string) ([32]byte,error) {
 w,e:=bytes32Arg(v); if e!=nil || zeroWord(w) { return w,ErrResourceAccounting }; return w,nil
}
func meteringAddress(w [32]byte) string {
 for _,b:=range w[:12] { if b!=0{return ""} }
 if zeroWord(w){return ""}
 return "0x"+wordHex(w)[26:]
}
func meteringUint(w [32]byte) *big.Int { return new(big.Int).SetBytes(w[:]) }

// Reconcile checks consumer-acknowledged, node-authorized receipts against
// reproduced local usage. The configured RPC and contract identities are a
// trusted deployment boundary; no indexer or caller-supplied receipt is authority.
func (r RPCResourceMeteringReader) Reconcile(ctx context.Context, runtime *ResourceNetworkRuntime, o ResourceMeteringObservation) (ResourceMeteringEvidence,error) {
 fail:=func()(ResourceMeteringEvidence,error){return ResourceMeteringEvidence{},ErrResourceAccounting}
 service,ok:=runtime.serviceForAccounting(o.ServiceID,o.Capability); if !ok || o.Capability==ResourceCapabilityRepair{return fail()}
 if err:=ValidateResourceHTTPOrigin(r.Backend.URL,"");err!=nil{return fail()}
 client,err:=resourceVerifiedClient(r.Backend.Client);if err!=nil{return fail()};r.Backend.Client=client
 for _,a:=range []string{r.Sessions,r.Offers,r.Nodes,r.Receipts,o.Consumer}{if !validHexAddress(a)||strings.EqualFold(a,"0x"+strings.Repeat("0",40)){return fail()}}
 sid,e:=meteringWord(o.SessionID);if e!=nil{return fail()};rid,e:=meteringWord(o.ReceiptID);if e!=nil{return fail()};usage,e:=meteringWord(o.UsageHash);if e!=nil{return fail()}
 units,ok:=new(big.Int).SetString(o.Units,10);if !ok||units.Sign()<=0||units.BitLen()>128||units.String()!=o.Units{return fail()}
 var chain string
 if e:=r.Backend.call(ctx,"eth_chainId",[]interface{}{},&chain);e!=nil||r.ChainID==""||!equalHex(chain,r.ChainID){return fail()}
 var rawBlock struct{Number string;Hash string}
 if e:=r.Backend.call(ctx,"eth_getBlockByNumber",[]interface{}{"finalized",false},&rawBlock);e!=nil{return fail()}
 bn,e:=parseHexUint64(rawBlock.Number);if e!=nil{return fail()};if _,e:=meteringWord(rawBlock.Hash);e!=nil{return fail()}
 tag:=hexUint64(bn)
 call:=func(to,sig string,n int,args ...[32]byte)([][32]byte,error){
  raw,e:=r.Backend.EthCall(ctx,to,calldata(sig,args...),tag);if e!=nil{return nil,e}
  w,e:=abiWords(raw,n);if e!=nil||len(w)!=n{return nil,ErrResourceAccounting};return w,nil
 }
 binding,e:=call(r.Sessions,"receiptRegistry()",1);if e!=nil||!equalHex(meteringAddress(binding[0]),r.Receipts){return fail()}
 for _,v:=range []struct{sig,addr string}{{"sessions()",r.Sessions},{"offers()",r.Offers},{"nodes()",r.Nodes}}{
  w,e:=call(r.Receipts,v.sig,1);if e!=nil||!equalHex(meteringAddress(w[0]),v.addr){return fail()}
 }
 s,e:=call(r.Sessions,"getSession(bytes32)",8,sid);if e!=nil||!wordBool(s[7])||!equalHex(meteringAddress(s[1]),o.Consumer)||units.Cmp(meteringUint(s[2]))>0{return fail()}
 state,ok:=wordUint64(s[6]);if !ok||state<1||state>3{return fail()}
 offer,e:=call(r.Offers,"getOffer(bytes32)",8,s[0]);if e!=nil||!wordBool(offer[7])||offer[1]!=keccak256([]byte("420/RESOURCE/SERVICE/"+strings.ToUpper(string(o.Capability))+"/V1")){return fail()}
 node,e:=call(r.Nodes,"getNode(bytes32)",8,offer[0]);if e!=nil||!wordBool(node[7])||node[1]!=offer[1]||!equalHex(wordHex(node[0]),service.Descriptor.ProviderID)||!equalHex(wordHex(offer[0]),service.Descriptor.NodeID){return fail()}
 m,e:=call(r.Sessions,"getMetering(bytes32)",8,sid);if e!=nil||meteringUint(m[2]).Cmp(units)!=0||m[3]!=usage||m[0]!=offer[2]||m[1]!=offer[4]{return fail()}
 ack,e:=call(r.Sessions,"acknowledgedReceipt(bytes32)",1,sid);if e!=nil||ack[0]!=rid{return fail()}
 receipt,e:=call(r.Receipts,"getReceipt(bytes32)",6,rid);if e!=nil||!wordBool(receipt[5])||receipt[0]!=sid||receipt[1]!=offer[0]||receipt[2]!=m[2]||receipt[3]!=usage{return fail()}
 canonical,e:=call(r.Receipts,"canonicalReceiptId(bytes32,uint128,bytes32)",1,sid,m[2],usage);if e!=nil||canonical[0]!=rid{return fail()}
 amount:=new(big.Int).Mul(units,meteringUint(m[0]));if amount.Cmp(meteringUint(s[3]))>0{return fail()}
 finalized:=wordBool(m[6]);if (state!=1)!=finalized{return fail()}
 if finalized&&(m[4]!=m[2]||meteringUint(m[5]).Cmp(amount)!=0){return fail()}
 after,e:=r.Backend.BlockByNumber(ctx,bn);if e!=nil||after.Number!=bn||!equalHex(after.Hash,rawBlock.Hash)||ctx.Err()!=nil{return fail()}
 if _,ok:=runtime.serviceForAccounting(o.ServiceID,o.Capability);!ok{return fail()}
 return ResourceMeteringEvidence{Block:after,ProviderID:wordHex(node[0]),NodeID:wordHex(offer[0]),Consumer:o.Consumer,ReceiptID:wordHex(rid),Units:units.String(),UsageHash:wordHex(usage),Amount420:amount.String(),Finalized:finalized},nil
}
