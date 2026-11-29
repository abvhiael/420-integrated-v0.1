package storage420

import (
 "encoding/hex"
 "fmt"
 "math/big"
)

// ResourceSessionOpenSignature is the only supported session creation selector.
const ResourceSessionOpenSignature = "openCanonicalSession(bytes32,uint128,uint64,uint256)"
const ResourceSessionLegacySignature = "openSession(bytes32,bytes32,uint128,uint64)"

// ResourceSessionTransaction is unsigned. The caller must verify the deployed
// registry and network, simulate as From, and authorize the exact call.
type ResourceSessionTransaction struct {
 ChainID, From, To, Data, Value, SessionID, Selector string
}

func sessionUint(n *big.Int, bits int, nonZero bool) (string,error) {
 if n==nil || n.Sign()<0 || n.BitLen()>bits || (nonZero && n.Sign()==0) {return "",fmt.Errorf("invalid uint%d",bits)}
 return fmt.Sprintf("%064x",n),nil
}

func CanonicalResourceSessionID(chainID *big.Int, registry, consumer, offer string, nonce *big.Int) (string,error) {
 chain,e:=sessionUint(chainID,256,true);if e!=nil{return "",e}
 n,e:=sessionUint(nonce,256,false);if e!=nil{return "",e}
 if !nonzero(registry,20)||!nonzero(consumer,20)||!nonzero(offer,32){return "",fmt.Errorf("invalid session identity")}
 r,_:=wordArg(registry,20);c,_:=wordArg(consumer,20);o,_:=wordArg(offer,32)
 domain:="420/RESOURCE/SESSION/V1"
 head,e:=hex.DecodeString(uintArg(192)+chain+r+c+o+n+uintArg(uint64(len(domain))));if e!=nil{return "",e}
 tail:=make([]byte,32);copy(tail,domain)
 return resourceHash(append(head,tail...)),nil
}

// BuildResourceSessionOpen never accepts a caller-chosen session ID.
// Consumer is the actual on-chain caller (the Smart Account, not its signer).
// A nonce must be persisted per chain/registry/consumer/offer before signing.
func BuildResourceSessionOpen(chainID *big.Int, registry, consumer, offer string, units *big.Int, expiresAt uint64, nonce *big.Int) (ResourceSessionTransaction,error) {
 id,e:=CanonicalResourceSessionID(chainID,registry,consumer,offer,nonce);if e!=nil{return ResourceSessionTransaction{},e}
 u,e:=sessionUint(units,128,true);if e!=nil{return ResourceSessionTransaction{},e}
 if expiresAt==0{return ResourceSessionTransaction{},fmt.Errorf("zero expiry")}
 n,_:=sessionUint(nonce,256,false)
 o,_:=wordArg(offer,32)
 data:=calldata(ResourceSessionOpenSignature,o,u,uintArg(expiresAt),n)
 return ResourceSessionTransaction{ChainID:"0x"+chainID.Text(16),From:consumer,To:registry,Data:data,Value:"0x0",SessionID:id,Selector:data[:10]},nil
}
