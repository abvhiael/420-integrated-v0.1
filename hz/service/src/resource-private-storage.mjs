import {createHash} from "node:crypto";
const fail=()=>{throw Object.assign(Error("PRIVATE_STORAGE_INTEGRITY_OR_AUTHORITY"),{status:503,code:"DEPENDENCY_UNAVAILABLE"})};
const digest=b=>"sha256:"+createHash("sha256").update(b).digest("hex");
const need=(o,k)=>{if(typeof o?.[k]!=="function")fail();return o[k].bind(o)};
const token=x=>typeof x==="string"&&x.length>0&&x.length<=512;
// Resource transport is supplied by the reviewed, hash-pinned operator binding.
// Its receipts must be independently verified by the Resource authority reader.
export function createResourcePrivateStorage420({config,transport,authority}){
 const put=need(transport,"putPrivateArtifact"),get=need(transport,"getArtifact"),del=need(transport,"requestApplicationDeletion"),verify=need(authority,"verifyPrivateArtifactReceipt"),ready=need(authority,"checkReady");
 const dep=config.dependencies?.resourceProtocol;if(!dep)fail();
 const context=x=>{if(!token(x.accountRef)||!token(x.projectId))fail();return {chainId:config.chainId,networkId:config.networkId,serviceId:config.serviceId,resourceRef:dep.ref,resourceCommitment:dep.commitment,accountRef:x.accountRef,projectId:x.projectId,visibility:"PRIVATE",indexable:false}};
 async function checked(receipt,expected,action){
  if(!receipt||receipt.accountRef!==expected.accountRef||receipt.projectId!==expected.projectId||receipt.visibility!=="PRIVATE"||receipt.indexable!==false||receipt.chainId!==expected.chainId||receipt.networkId!==expected.networkId||receipt.serviceId!==expected.serviceId||receipt.resourceRef!==expected.resourceRef||receipt.resourceCommitment!==expected.resourceCommitment||!token(receipt.storageRef)||expected.storageRef&&receipt.storageRef!==expected.storageRef||await verify({receipt,expected,action})!==true)fail();return receipt;
 }
 return Object.freeze({canonicalPrivateStorage:true,
  checkReady:async()=>await ready(dep)===true,
  async put(x){const body=Buffer.from(x.content),expected={...context(x),kind:x.kind,label:x.label??null,integrity:digest(body),bytes:body.length,idempotencyKey:x.idempotencyKey,expiresAt:x.expiresAt??null};if(!token(x.idempotencyKey)||!body.length)fail();const r=await checked(await put({...expected,content:body}),expected,"PUT");if(r.integrity!==expected.integrity||r.bytes!==expected.bytes||r.idempotencyKey!==expected.idempotencyKey||r.kind!==expected.kind||r.expiresAt!==expected.expiresAt)fail();return {storageRef:r.storageRef,integrity:r.integrity,bytes:r.bytes};},
  async get(x){const expected={...context(x),storageRef:x.storageRef,integrity:x.integrity,bytes:x.bytes};const r=await get(expected);await checked(r?.receipt,expected,"GET");if(!Buffer.isBuffer(r.content)||r.content.length!==x.bytes||digest(r.content)!==x.integrity||r.receipt.integrity!==x.integrity||r.receipt.bytes!==x.bytes)fail();return {metadata:r.receipt,content:r.content};},
  async delete(x){const expected={...context(x),storageRef:x.storageRef,idempotencyKey:"delete:"+createHash("sha256").update(x.storageRef).digest("hex")};const r=await checked(await del(expected),expected,"DELETE");if(r.tombstoned!==true||r.servingRevoked!==true)fail();return r;},
  async has(x){try{await this.get(x);return true}catch{return false}}
 });
}
export function bindResourcePrivateStorage420(config,bindings){
 if(!config.production)return bindings;
 const storage=createResourcePrivateStorage420({config,transport:bindings.resourceStorageTransport,authority:bindings.resourceStorageAuthority});
 const deps=bindings.domainDependencies,ready=need(deps,"checkReady");
 return Object.freeze({...bindings,domainDependencies:Object.freeze({...deps,privateStorage:storage,checkReady:async c=>await ready(c)===true&&await storage.checkReady()})});
}
