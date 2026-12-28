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

// Use the existing v1 DeveloperUploadPlan / receipt format and qualified
// Resource HTTP private retrieval reader. Upload/placement approval and
// application-deletion authority remain operator-controlled, not synthesized
// from a local SHA-256 or a browser-selected provider URL.
const hexId=v=>typeof v==="string"&&/^0x[0-9a-f]{64}$/.test(v)&&!/^0x0+$/.test(v);
const sameObject=(a,b)=>a&&b&&["object_id","manifest_id","shard_index","shard_root","size_bytes","commitment_id"].every(k=>a[k]===b[k]);
function verifyObject(o,expected){
 if(!o||![o.object_id,o.manifest_id,o.commitment_id].every(hexId)||o.shard_index!==0||o.shard_root!==expected.integrity?.slice(7)||o.size_bytes!==expected.bytes||o.size_bytes<1||o.size_bytes>33554432)fail();
}
export function createResourceStorageTransport420({port,reader,authority,clock=Date.now}){
 const prepare=need(port,"preparePrivateArtifact"),ingest=need(port,"ingestPrivateArtifact"),issue=need(port,"issuePrivateRead"),remove=need(port,"requestApplicationDeletion");
 const retrieve=need(reader,"retrieve"),verifyPlan=need(authority,"verifyPrivateUploadPlan"),verifyGrant=need(authority,"verifyPrivateReadGrant"),verifyReceipt=need(authority,"verifyPrivateArtifactReceipt");
 const verifyScope=(r,e)=>r&&r.accountRef===e.accountRef&&r.projectId===e.projectId&&r.visibility==="PRIVATE"&&r.indexable===false&&r.chainId===e.chainId&&r.networkId===e.networkId&&r.serviceId===e.serviceId&&r.resourceRef===e.resourceRef&&r.resourceCommitment===e.resourceCommitment&&(!e.storageRef||r.storageRef===e.storageRef);
 async function getArtifact(expected){
  const grant=await issue(expected),r=grant?.receipt,o=grant?.object,a=grant?.access;
  if(!verifyScope(r,expected)||!sameObject(r.object,o)||r.integrity!==expected.integrity||r.bytes!==expected.bytes||a?.mode!=="private"||a.capability!=="read"||!token(a.subject)||!token(a.session_id)||!Number.isSafeInteger(grant.expiresAt)||grant.expiresAt<=clock()||grant.expiresAt>clock()+900000)fail();
  verifyObject(o,expected);
  if(await verifyGrant({grant,expected})!==true||await verifyReceipt({receipt:r,expected,action:"GET"})!==true)fail();
  const content=await retrieve({object:o,access:a},expected.bytes);
  if(!Buffer.isBuffer(content)||content.length!==expected.bytes||digest(content)!==expected.integrity||grant.expiresAt<=clock()||await verifyGrant({grant,expected})!==true)fail();
  return {receipt:r,content};
 }
 return Object.freeze({
  async putPrivateArtifact(input){
   const {content,...expected}=input;
   if(!Buffer.isBuffer(content)||content.length!==expected.bytes||digest(content)!==expected.integrity)fail();
   const approved=await prepare(expected),p=approved?.plan,r=approved?.receipt;
   if(!verifyScope(r,expected)||!token(r.storageRef)||!p||p.version!=="v1"||!token(p.upload_id)||p.idempotency_key!==expected.idempotencyKey||!p.preconditions||!hexId(p.preconditions.agreement_id)||!hexId(p.preconditions.capacity_reservation_id)||p.preconditions.commitment_id!==p.object?.commitment_id||!token(p.provider_id)||!token(p.node_id)||!token(p.service_id)||p.endpoint||!sameObject(r.object,p.object))fail();
   verifyObject(p.object,expected);
   if(await verifyPlan({plan:p,receipt:r,expected})!==true)fail();
   const put=await ingest({plan:p,expected,content});
   const receipt=put?.receipt,transfer=put?.transfer;
   if(!verifyScope(receipt,{...expected,storageRef:r.storageRef})||!sameObject(receipt.object,p.object)||receipt.integrity!==expected.integrity||receipt.bytes!==expected.bytes||!transfer||transfer.version!=="v1"||transfer.upload_id!==p.upload_id||transfer.provider_id!==p.provider_id||transfer.node_id!==p.node_id||transfer.service_id!==p.service_id||transfer.size_bytes!==expected.bytes||transfer.shard_root!==p.object.shard_root||!sameObject(transfer.object,p.object)||await verifyReceipt({receipt,expected,action:"PUT"})!==true)fail();
   const readback=await getArtifact({...expected,storageRef:r.storageRef});
   if(!readback.content.equals(content))fail();return receipt;
  },
  getArtifact,
  async requestApplicationDeletion(expected){
   const r=await remove(expected);if(!verifyScope(r,expected)||r.tombstoned!==true||r.servingRevoked!==true||await verifyReceipt({receipt:r,expected,action:"DELETE"})!==true)fail();return r;
  }
 });
}

export function bindResourcePrivateStorage420(config,bindings,readers){
 if(!config.production)return bindings;
 const authority=bindings.resourceStorageAuthority;
 const transport=createResourceStorageTransport420({port:bindings.resourceStoragePort,reader:readers?.storage,authority});
 const storage=createResourcePrivateStorage420({config,transport,authority});
 const deps=bindings.domainDependencies,ready=need(deps,"checkReady");
 return Object.freeze({...bindings,domainDependencies:Object.freeze({...deps,privateStorage:storage,checkReady:async c=>await ready(c)===true&&await storage.checkReady()})});
}
