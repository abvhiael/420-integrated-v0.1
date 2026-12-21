import {samePrincipal,AuthError,record} from './auth.mjs';
import {validateUpload,documentBinding} from './private-evidence-vault.mjs';
const id=x=>typeof x==='string'&&/^[A-Za-z0-9_-]{1,128}$/.test(x);
const deny=(code,status=400)=>{throw new AuthError(code,status);};
const statuses=new Set(['PENDING','REVIEW_REQUIRED','REMEDIATION_REQUIRED','APPROVED','REJECTED','REVOKED']);
const kinds=new Set(['licence','insurance','registration','inspection','background_check']);
export function validateOnboarding(input){
 record(input,['driverId','vehicleId','documents','commandId','expectedRevision']);
 if(!id(input.driverId)||!id(input.vehicleId)||!id(input.commandId)||!Number.isSafeInteger(input.expectedRevision)||input.expectedRevision<0||!Array.isArray(input.documents)||input.documents.length>5)deny('INVALID_ONBOARDING');
 const seen=new Set();
 const documents=input.documents.map(d=>{
  record(d,['kind','privateRef','expiresAt']);
  if(!kinds.has(d.kind)||seen.has(d.kind)||!id(d.privateRef)||!Number.isSafeInteger(d.expiresAt)||d.expiresAt<=0)deny('INVALID_DOCUMENT');
  seen.add(d.kind);
  return Object.freeze({kind:d.kind,privateRef:d.privateRef,expiresAt:d.expiresAt});
 });
 return Object.freeze({driverId:input.driverId,vehicleId:input.vehicleId,commandId:input.commandId,expectedRevision:input.expectedRevision,documents:Object.freeze(documents)});
}
export function createDriverOnboardingService({authenticator,store,verifyPrivateReceipt,preparePrivateUpload,clock=()=>Math.floor(Date.now()/1000)}){
 if(typeof authenticator?.authorize!=='function'||typeof store?.read!=='function'||typeof store?.writeCAS!=='function'||typeof verifyPrivateReceipt!=='function')deny('ONBOARDING_UNAVAILABLE',503);
 const authorize=async(token,driverId)=>{
  if(!id(driverId))deny('INVALID_DRIVER');
  const p=await authenticator.authorize(token,{action:'onboarding.manage',resource:'account:'+driverId});
  if(p?.role!=='driver'||p.subject!==driverId||!id(p.accountId)||!Number.isSafeInteger(p.expiresAt)||p.expiresAt<=clock())deny('ONBOARDING_SCOPE_DENIED',403);
  return p;
 };
 async function checkReceipt(d,row){let verified;try{verified=await verifyPrivateReceipt(d.privateRef,documentBinding(row,d))}catch(e){if(e instanceof AuthError&&e.status===403)return false;deny('PRIVATE_RECEIPT_UNAVAILABLE',503)}return verified===true}
 return Object.freeze({
  async prepareUpload(token,input){
   const data=validateUpload(input),p=await authorize(token,data.driverId);
   if(typeof preparePrivateUpload!=='function')deny('PRIVATE_UPLOAD_UNAVAILABLE',503);
   if(data.expiresAt<=clock())deny('DOCUMENT_EXPIRED');
   const prior=await store.read(data.driverId);
   if(prior&&prior.accountId!==p.accountId)deny('ONBOARDING_SCOPE_DENIED',403);
   if((prior?.revision??0)!==data.expectedRevision)deny('STALE_OR_DUPLICATE',409);
   if(prior&&['APPROVED','REVOKED'].includes(prior.status))deny('EXTERNAL_REVIEW_REQUIRED',403);
   const grant=await preparePrivateUpload({...data,accountId:p.accountId,sessionId:p.sessionId??null,sessionExpiresAt:p.expiresAt});
   if(!samePrincipal(p,await authorize(token,data.driverId))||data.expiresAt<=clock())deny('ONBOARDING_SCOPE_DENIED',403);
   const latest=await store.read(data.driverId);
   if((latest?.revision??0)!==data.expectedRevision||latest&&latest.accountId!==p.accountId)deny('STALE_OR_DUPLICATE',409);
   return grant;
  },
  async read(token,driverId){
   const actor=await authorize(token,driverId);
   const item=await store.read(driverId);
   if(!samePrincipal(actor,await authorize(token,driverId))||item&&item.accountId!==actor.accountId)deny('ONBOARDING_SCOPE_DENIED',403);
   if(!item)return Object.freeze({driverId,revision:0,status:'PENDING',documents:[],remediation:[]});
   if(!statuses.has(item.status))deny('CORRUPT_ONBOARDING',503);
   // Never expose storage keys, privateRef values or document contents to the browser.
   const documents=await Promise.all(item.documents.map(async d=>({kind:d.kind,expiresAt:d.expiresAt,status:d.expiresAt<=clock()?'EXPIRED':await checkReceipt(d,item)?'SUBMITTED':'UNVERIFIED'})));
   if(!samePrincipal(actor,await authorize(token,driverId)))deny('ONBOARDING_SCOPE_DENIED',403);
   const latest=await store.read(driverId);if(latest?.revision!==item.revision||latest.accountId!==actor.accountId)deny('STALE_OR_DUPLICATE',409);
   const status=item.status==='APPROVED'&&(!documents.length||documents.some(d=>d.status!=='SUBMITTED'))?'REMEDIATION_REQUIRED':item.status;
   return Object.freeze({driverId,revision:item.revision,status,vehicleId:item.vehicleId,documents,remediation:item.remediation??[]});
  },
  async submit(token,input){
   const data=validateOnboarding(input);
   const p=await authorize(token,data.driverId);
   if(data.documents.some(d=>d.expiresAt<=clock()))deny('DOCUMENT_EXPIRED');
   if(!data.documents.length)deny('INVALID_DOCUMENT');
   const binding={driverId:data.driverId,accountId:p.accountId,vehicleId:data.vehicleId};
   const verify=async()=>{if(data.documents.some(d=>d.expiresAt<=clock()))deny('DOCUMENT_EXPIRED');
    if((await Promise.all(data.documents.map(d=>checkReceipt(d,binding)))).some(x=>!x))deny('INVALID_PRIVATE_RECEIPT',403)};
   await verify();
   const prior=await store.read(data.driverId);
   if(prior&&prior.accountId!==p.accountId)deny('ONBOARDING_SCOPE_DENIED',403);
   if(prior&&['APPROVED','REVOKED'].includes(prior.status))deny('EXTERNAL_REVIEW_REQUIRED',403);
   const retained=prior?.vehicleId===data.vehicleId?prior.documents.filter(d=>!data.documents.some(x=>x.kind===d.kind)):[];
   const documents=[...retained,...data.documents];
   if(new Set(documents.map(d=>d.privateRef)).size!==documents.length)deny('INVALID_PRIVATE_RECEIPT',403);
   const row={driverId:data.driverId,accountId:p.accountId,vehicleId:data.vehicleId,documents,status:'REVIEW_REQUIRED',remediation:[],revision:data.expectedRevision+1};
   const guard=async()=>{if(!samePrincipal(p,await authorize(token,data.driverId)))deny('ONBOARDING_SCOPE_DENIED',403);await verify();if(!samePrincipal(p,await authorize(token,data.driverId)))deny('ONBOARDING_SCOPE_DENIED',403);};
   await guard();const ok=await store.writeCAS(data.driverId,data.expectedRevision,data.commandId,row,guard);
   if(!ok)deny('STALE_OR_DUPLICATE',409);
   return Object.freeze({driverId:data.driverId,revision:row.revision,status:row.status});
  }
 });
}
