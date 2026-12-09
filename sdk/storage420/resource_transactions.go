package storage420

import (
 "encoding/hex"
 "fmt"
 "math/big"
 "strings"
)

// ResourceTransaction is unsigned. Resolve the target from the trusted deployment
// and simulate from the actual authority or consumer before signing.
type ResourceTransaction struct { ChainID, From, To, Data, Value string }

func resourceTx(chain *big.Int, from,to,sig string, args ...string)(ResourceTransaction,error){
 if _,e:=sessionUint(chain,256,true);e!=nil{return ResourceTransaction{},e}
 if !nonzero(from,20)||!nonzero(to,20){return ResourceTransaction{},fmt.Errorf("invalid transaction address")}
 return ResourceTransaction{"0x"+chain.Text(16),from,to,calldata(sig,args...),"0x0"},nil
}
func resourceWord(v string,n int)(string,error){
 if !nonzero(v,n){return "",fmt.Errorf("invalid nonzero identifier")}
 return wordArg(v,n)
}
func resourceDomainHash(domain string, words ...string)(string,error){
 head:=uintArg(uint64(32*(len(words)+1)))+strings.Join(words,"")+uintArg(uint64(len(domain)))
 tail:=make([]byte,((len(domain)+31)/32)*32);copy(tail,domain)
 b,e:=hex.DecodeString(head);if e!=nil{return "",e};return resourceHash(append(b,tail...)),nil
}

// ResourceGrantRequest uses base-unit integers. A replacement uses a fresh ID;
// the registry atomically revokes the previous grant for the same scope.
type ResourceGrantRequest struct {
 ID, Principal, Action string
 ScopeIDs []string
 PerCallLimit, PeriodLimit *big.Int
 PeriodSeconds, ValidFrom, ValidUntil uint64
}
func BuildResourceGrant(chain *big.Int, authority,registry string, g ResourceGrantRequest)(ResourceTransaction,error){
 id,e:=resourceWord(g.ID,32);if e!=nil{return ResourceTransaction{},e}
 p,e:=resourceWord(g.Principal,20);if e!=nil{return ResourceTransaction{},e}
 ids,e:=DeriveResourceGrant(g.Action,g.ScopeIDs...);if e!=nil{return ResourceTransaction{},e}
 per,e:=sessionUint(g.PerCallLimit,256,false);if e!=nil{return ResourceTransaction{},e}
 period,e:=sessionUint(g.PeriodLimit,256,false);if e!=nil{return ResourceTransaction{},e}
 if (g.PeriodLimit.Sign()==0)!=(g.PeriodSeconds==0)||g.ValidUntil!=0&&g.ValidUntil<=g.ValidFrom||ids.ScopeKind=="session"&&g.PeriodSeconds!=0{return ResourceTransaction{},fmt.Errorf("invalid grant limits or window")}
 return resourceTx(chain,authority,registry,"createGrant(bytes32,address,bytes32,bytes32,bytes32,uint256,uint256,uint64,uint64,uint64)",id,p,ids.ComponentID[2:],ids.CapabilityID[2:],ids.ScopeHash[2:],per,period,uintArg(g.PeriodSeconds),uintArg(g.ValidFrom),uintArg(g.ValidUntil))
}
func BuildResourceGrantRevoke(chain *big.Int,authority,registry,id string)(ResourceTransaction,error){
 w,e:=resourceWord(id,32);if e!=nil{return ResourceTransaction{},e};return resourceTx(chain,authority,registry,"revokeGrant(bytes32)",w)
}
func BuildResourceGrantConsume(chain *big.Int,authority,registry,id string,amount *big.Int)(ResourceTransaction,error){
 w,e:=resourceWord(id,32);if e!=nil{return ResourceTransaction{},e};a,e:=sessionUint(amount,256,false);if e!=nil{return ResourceTransaction{},e};return resourceTx(chain,authority,registry,"consume(bytes32,uint256)",w,a)
}
func BuildResourceActiveGrantQuery(chain *big.Int,caller,registry,principal,action string,scopeIDs ...string)(ResourceTransaction,error){
 p,e:=resourceWord(principal,20);if e!=nil{return ResourceTransaction{},e};g,e:=DeriveResourceGrant(action,scopeIDs...);if e!=nil{return ResourceTransaction{},e}
 return resourceTx(chain,caller,registry,"activeGrantId(address,bytes32,bytes32,bytes32)",p,g.ComponentID[2:],g.CapabilityID[2:],g.ScopeHash[2:])
}

// ResourceMaxSpend multiplies two uint128 base-unit values exactly.
func ResourceMaxSpend(units,price *big.Int)(*big.Int,error){
 if _,e:=sessionUint(units,128,true);e!=nil{return nil,e};if _,e:=sessionUint(price,128,false);e!=nil{return nil,e}
 return new(big.Int).Mul(units,price),nil
}
func CanonicalResourceOfferID(provider,node,service string,price,units *big.Int,terms string,expiry uint64)(string,error){
 valid:=false;for _,n:=range []string{"RELAY","STORE","CACHE","GATEWAY"}{v,_:=ResourceIdentifier("ResourceIds420.SERVICE_"+n);if same(service,v){valid=true}}
 if !valid{return "",fmt.Errorf("unknown service")}
 p,e:=resourceWord(provider,32);if e!=nil{return "",e};n,e:=resourceWord(node,32);if e!=nil{return "",e};s,_:=wordArg(service,32)
 u,e:=sessionUint(units,128,true);if e!=nil{return "",e};v,e:=sessionUint(price,128,false);if e!=nil{return "",e};t,e:=resourceWord(terms,32);if e!=nil{return "",e}
 b,e:=hex.DecodeString(resourceHash([]byte("420/RESOURCE/OFFER/IDENTITY/V1"))[2:]+p+n+s+v+u+t+uintArg(expiry));if e!=nil{return "",e};return resourceHash(b),nil
}
func BuildResourceOfferPublish(chain *big.Int,caller,registry,provider,node,service string,price,units *big.Int,terms string,expiry uint64)(ResourceTransaction,error){
 id,e:=CanonicalResourceOfferID(provider,node,service,price,units,terms,expiry);if e!=nil{return ResourceTransaction{},e}
 p,_:=sessionUint(price,128,false);u,_:=sessionUint(units,128,true)
 return resourceTx(chain,caller,registry,"publishOffer(bytes32,bytes32,uint128,uint128,bytes32,uint64)",id[2:],node[2:],p,u,terms[2:],uintArg(expiry))
}
func CanonicalResourceReceiptID(chain *big.Int,registry,session string,units *big.Int,usage string)(string,error){
 c,e:=sessionUint(chain,256,true);if e!=nil{return "",e};r,e:=resourceWord(registry,20);if e!=nil{return "",e};s,e:=resourceWord(session,32);if e!=nil{return "",e};u,e:=sessionUint(units,128,true);if e!=nil{return "",e};h,e:=resourceWord(usage,32);if e!=nil{return "",e}
 return resourceDomainHash("420/RESOURCE/RECEIPT/V1",c,r,s,u,h)
}
func BuildResourceReceiptSubmit(chain *big.Int,caller,registry,session string,units *big.Int,usage string)(ResourceTransaction,error){
 id,e:=CanonicalResourceReceiptID(chain,registry,session,units,usage);if e!=nil{return ResourceTransaction{},e};u,_:=sessionUint(units,128,true)
 return resourceTx(chain,caller,registry,"submitReceipt(bytes32,bytes32,uint128,bytes32)",id[2:],session[2:],u,usage[2:])
}
func BuildResourceSessionClose(chain *big.Int,caller,registry,session string)(ResourceTransaction,error){
 s,e:=resourceWord(session,32);if e!=nil{return ResourceTransaction{},e};return resourceTx(chain,caller,registry,"closeSession(bytes32)",s)
}
func BuildResourceSessionCancel(chain *big.Int,caller,registry,session string)(ResourceTransaction,error){
 s,e:=resourceWord(session,32);if e!=nil{return ResourceTransaction{},e};return resourceTx(chain,caller,registry,"cancelSession(bytes32)",s)
}
// MarkSettled is a lifecycle marker, not evidence of payment or collateral discharge.
func BuildResourceSessionMarkSettled(chain *big.Int,caller,registry,session string,amount *big.Int)(ResourceTransaction,error){
 s,e:=resourceWord(session,32);if e!=nil{return ResourceTransaction{},e};a,e:=sessionUint(amount,256,false);if e!=nil{return ResourceTransaction{},e};return resourceTx(chain,caller,registry,"markSettled(bytes32,uint256)",s,a)
}

 // BuildStorageReserveWindows constructs exact native-value funding for a
 // contiguous batch. total and windows must be read from the pinned settlement.
 func BuildStorageReserveWindows(chain *big.Int,consumer,registry,settlement string,total *big.Int,windows,from,count uint32)(ResourceTransaction,error){
  id,e:=resourceWord(settlement,32);if e!=nil{return ResourceTransaction{},e}
  if _,e=sessionUint(total,256,true);e!=nil{return ResourceTransaction{},e}
  if windows==0||windows>4096||count==0||uint64(from)+uint64(count)>uint64(windows)||total.Cmp(new(big.Int).SetUint64(uint64(windows)))<0{return ResourceTransaction{},fmt.Errorf("invalid storage funding range")}
  base,remainder:=new(big.Int),new(big.Int);base.QuoRem(total,new(big.Int).SetUint64(uint64(windows)),remainder)
  amount:=new(big.Int).Mul(base,new(big.Int).SetUint64(uint64(count)))
  if from+count==windows{amount.Add(amount,remainder)}
  tx,e:=resourceTx(chain,consumer,registry,"reserveWindows(bytes32,uint32,uint32)",id,uintArg(uint64(from)),uintArg(uint64(count)));if e!=nil{return ResourceTransaction{},e}
  tx.Value="0x"+amount.Text(16);return tx,nil
 }
