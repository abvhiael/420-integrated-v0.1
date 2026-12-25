import {keccak256,toUtf8Bytes} from 'ethers';
import {hash,requireThat,wallet,bytes32,keys} from './security.mjs';
import {approvedOrigin} from './external-projections.mjs';

const digest=v=>typeof v==='string'&&/^[0-9a-f]{64}$/.test(v)&&!/^0+$/.test(v);
const word=v=>typeof v==='string'&&/^0x[0-9a-f]{64}$/.test(v);
const token=v=>typeof v==='string'&&/^[a-zA-Z0-9._:-]{1,128}$/.test(v);
const zero='0x'+'0'.repeat(40);
const itemClass=name=>keccak256(toUtf8Bytes('420/MARKET/ITEM/'+name+'/V1'));
const supported=Object.freeze({synthetic_ordinary_goods:itemClass('PHYSICAL_GOOD'),synthetic_digital_goods:itemClass('DIGITAL_GOOD'),synthetic_creative_products:itemClass('CREATIVE_PRODUCT')});
export const conditionalCapabilities=()=>Object.fromEntries(['Swap','Rights','Token','Bridge','ResourceProtocol'].map(name=>[name,{status:'DISABLED_UNQUALIFIED',authority:'owning service',executionAuthorized:false}]));
// Strictly approved operator bindings. Tokens come from server-only credentials, never a client body.
function binding(config,name,version,secret){
 const x=config.sharedServices?.[name];if(!x)return null;
 requireThat(x.verified===true&&x.chainId===config.chainId&&x.apiVersion===version,'unapproved_shared_service',503);
 if(secret!==undefined)requireThat(typeof secret==='string'&&secret.length>=32&&secret.length<=4096&&!/\s/.test(secret),'shared_service_credential_unavailable',503);
 return {config:x,origin:approvedOrigin(x.origin,config.environment),secret};
}
async function exchange(fetcher,url,body,secret,method=body===null?'GET':'POST'){
 const headers={Accept:'application/json'};if(body!==null)headers['Content-Type']='application/json';if(secret)headers.Authorization='Bearer '+secret;
 const response=await fetcher(url,{method,headers,body:body===null?undefined:JSON.stringify(body),redirect:'error',signal:AbortSignal.timeout(3500)});
 requireThat(response.ok&&response.body,'shared_service_unavailable',503);
 const reader=response.body.getReader();let size=0;const chunks=[];
 try{for(;;){const {done,value}=await reader.read();if(done)break;size+=value.byteLength;requireThat(size<=256*1024,'shared_service_response_limit',503);chunks.push(Buffer.from(value));}}
 finally{await reader.cancel().catch(()=>{});reader.releaseLock();}
 return JSON.parse(Buffer.concat(chunks).toString('utf8'));
}
export class CommerceAdmission {
 constructor(config,{fetcher=fetch,credential='',now=Date.now}={}){
  this.config=config;this.fetcher=fetcher;this.now=now;this.entries=new Map();
  const p=config.commerceAdmission;
  if(!p)return;
  requireThat(p.schema==='420-commerce-synthetic-admission-v1'&&p.chainId===config.chainId&&p.reviewed===true&&digest(p.policyDigest)&&Array.isArray(p.entries)&&p.entries.length<=1000,'admission_manifest_invalid',503);
  this.policy=p;
  this.remote=binding(config,'compliance','c051-v1',credential);
  // No optional external approval can bypass the explicitly reviewed synthetic allowlist.
  requireThat(typeof p.requireCompliance==='boolean'&&(config.environment==='local'||p.requireCompliance),'compliance_required_for_nonlocal',503);
  if(p.requireCompliance)requireThat(this.remote,'compliance_not_configured',503);
  for(const e of p.entries){
   keys(e,['listingId','merchantId','controller','generation','category','metadataHash','assetRef','policyId','adapterId','reviewDigest','expiresAt']);
   requireThat([e.listingId,e.merchantId,e.metadataHash,e.assetRef,e.policyId,e.adapterId].every(word)&&wallet(e.controller)===e.controller&&/^(0|[1-9][0-9]{0,19})$/.test(e.generation)&&BigInt(e.generation)<2n**64n&&Object.hasOwn(supported,e.category)&&digest(e.reviewDigest)&&Number.isSafeInteger(e.expiresAt)&&!this.entries.has(e.listingId),'admission_entry_invalid',503);
   this.entries.set(e.listingId,Object.freeze({...e}));
  }
 }
 status(){return {authority:'420Commerce reviewed synthetic allowlist; 420Compliance assessment only',status:this.policy?(this.remote?'REVIEWED_SYNTHETIC_WITH_COMPLIANCE':'REVIEWED_SYNTHETIC_ONLY'):'DISABLED_NO_REVIEWED_POLICY',supported:Object.keys(supported),prohibited:['real cannabis or regulated substances','alcohol/tobacco','weapons','financial products','real services and licences','rights/token/bridge/resource transactions','unreviewed or real-world products'],executionAuthorized:false};}
 approved(merchantId,listingId,l){
  const e=this.entries.get(listingId);
  return !!(e&&e.expiresAt>this.now()&&e.merchantId===merchantId&&l&&typeof l.seller==='string'&&l.seller.toLowerCase()===e.controller&&l.itemClass===supported[e.category]&&l.metadataHash===e.metadataHash&&l.assetRef===e.assetRef&&l.policyId===e.policyId&&l.settlementAdapterId===e.adapterId&&typeof l.quoteAsset==='string'&&l.quoteAsset.toLowerCase()===zero);
 }
 async merchantEligible(source,merchantId,merchant){
  requireThat(merchant.active===true&&Number(merchant.status)===1,'commerce_merchant_ineligible',403);
  const controller=wallet(merchant.controller),generation=String(await source.merchantGeneration(merchantId));
  requireThat([...this.entries.values()].some(e=>e.merchantId===merchantId&&e.controller===controller&&e.generation===generation&&e.expiresAt>this.now()),'commerce_merchant_ineligible',403);
 }
 async check(source,merchantId,merchant,listingId,l,operation){
  requireThat(this.approved(merchantId,listingId,l)&&merchant.active===true&&Number(merchant.status)===1&&(operation==='LISTING_PLAN'||l.active===true&&l.policyActive===true&&l.adapterActive===true&&l.reporterActive===true),'commerce_admission_denied',403);
  const e=this.entries.get(listingId),generation=String(await source.merchantGeneration(merchantId));
  requireThat(wallet(merchant.controller)===e.controller&&generation===e.generation,'commerce_merchant_ineligible',403);
  if(this.remote){
   const facts={chainId:this.config.chainId,merchantId,controller:e.controller,generation,listingId,category:e.category,metadataHash:e.metadataHash,assetRef:e.assetRef,policyId:e.policyId,adapterId:e.adapterId,quoteAsset:zero,reviewDigest:e.reviewDigest,blockHash:source.blockHash,blockNumber:source.blockNumber,operation,revision:String(l.revision??0),unitPrice:String(l.unitPrice),quantity:String(l.quantity)};
   const factsDigest=hash(JSON.stringify(facts)),request={tenant_id:'420commerce',operation_ref:factsDigest,stage:'SYNTHETIC_TESTNET',action:operation,policy_digest:this.policy.policyDigest,facts_digest:factsDigest};
   const r=await exchange(this.fetcher,new URL('/api/v1/evaluate',this.remote.origin),request,this.remote.secret);
   requireThat(r.execution_authorized===false&&r.outcome==='ALLOW'&&r.policy_digest===request.policy_digest&&typeof r.reason==='string'&&r.reason.length>0&&r.reason.length<=512,'commerce_compliance_denied',403);
  }
  requireThat(e.expiresAt>this.now(),'commerce_admission_expired',403);
  return {category:e.category,reviewDigest:e.reviewDigest,executionAuthorized:false};
 }
}
export class SharedServices {
 constructor(config,{fetcher=fetch,notificationsCredential=''}={}){
  this.config=config;this.fetcher=fetcher;this.verify=binding(config,'verify','v1');
  this.notifications=binding(config,'notifications','private-delivery-v1',notificationsCredential);
  this.routes=new Map();
  if(this.notifications){
   const routes=this.notifications.config.routes;
   requireThat(Array.isArray(routes)&&routes.length<=1000,'notification_routes_invalid',503);
   for(const r of routes){
    keys(r,['storeId','controller','generation','subject','subscriptionId','recipient','policyVersion']);
    requireThat(digest(r.storeId)&&wallet(r.controller)===r.controller&&/^(0|[1-9][0-9]{0,19})$/.test(r.generation)&&BigInt(r.generation)<2n**64n&&[r.subject,r.subscriptionId,r.recipient,r.policyVersion].every(token)&&!this.routes.has(r.storeId),'notification_route_invalid',503);
    this.routes.set(r.storeId,Object.freeze({...r}));
   }
  }
 }
 route(storeId,controller,generation){const r=this.routes.get(storeId);return r&&r.controller===controller&&r.generation===generation?r:null;}
 async verifyCode(){
  const base={authority:'420Verify contract source evidence only',authorizesMerchantActions:false,authorizesPayout:false};
  if(!this.verify||!this.config.identityNames)return {...base,status:'NOT_CONFIGURED'};
  try{
   const results=[];
   for(const name of ['identity','names']){
    const x=this.config.identityNames[name],address=wallet(x.address),codeHash=bytes32(x.codeHash);
    const r=await exchange(this.fetcher,new URL('/v1/verify/'+this.config.chainId+'/'+address+'/'+codeHash,this.verify.origin),null);
    const i=r.integration,d=r.record?.deployment;
    requireThat(String(d?.chainId)===this.config.chainId&&wallet(d.address)===address&&d.runtimeCodeHash===codeHash&&i?.canonical===false&&i.registryAuthority===false&&i.walletAuthority===false&&i.bindingKey===this.config.chainId+':'+address+':'+codeHash&&i.bindingKey===r.record.bindingKey&&i.recordHash===r.record.recordHash&&/^sha256:[0-9a-f]{64}$/.test(i.recordHash)&&['FULL_MATCH','PARTIAL_MATCH','MISMATCH','UNVERIFIABLE'].includes(i.verificationClass)&&i.verificationClass===r.record.classification?.class,'verify_binding_mismatch',503);
    results.push({component:name,classification:i.verificationClass,recordHash:i.recordHash});
   }
   return {...base,status:'SOURCE_EVIDENCE_AVAILABLE',results};
  }catch{return {...base,status:'UNAVAILABLE'};}
 }
 async enqueue(storeId,controller,generation,event){
  const r=this.route(storeId,controller,generation);requireThat(r,'external_delivery_not_configured',503);
  requireThat(event.finality==='finalized'&&event.chainId===this.config.chainId&&digest(event.id)&&Number.isSafeInteger(event.blockNumber)&&event.blockNumber>=0,'notification_provenance_invalid',403);
  const idempotencyKey=hash(JSON.stringify(['420commerce',storeId,controller,generation,r.subscriptionId,r.recipient,r.policyVersion,event.id]));
  const request={tenant:'420commerce',userId:r.subject,subscriptionId:r.subscriptionId,recipient:r.recipient,idempotencyKey,policyVersion:r.policyVersion,event:{schema:'420commerce-notification-v1',kind:event.eventName,game:'commerce-market',chainId:event.chainId,blockNumber:String(event.blockNumber),eventId:event.id,finality:'finalized'}};
  const receipt=await exchange(this.fetcher,new URL('/v1/deliveries',this.notifications.origin),request,this.notifications.secret);
  requireThat(token(receipt.deliveryId)&&receipt.idempotencyKey===idempotencyKey&&['pending','delivered','cancelled','failed'].includes(receipt.status)&&Number.isSafeInteger(receipt.version)&&receipt.version>=1,'external_delivery_receipt_invalid',503);
  return {deliveryId:receipt.deliveryId,status:receipt.status,version:receipt.version,authoritative:false};
 }
}
