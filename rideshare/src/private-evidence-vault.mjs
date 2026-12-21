import {randomBytes,createPublicKey,verify} from 'node:crypto';
import {AuthError,record} from './auth.mjs';
import {canonical} from './canonical.mjs';
export const evidenceKinds=Object.freeze(['licence','insurance','registration','inspection','background_check']);
const id=x=>typeof x==='string'&&/^[A-Za-z0-9_-]{1,128}$/.test(x);
const fail=(code,status=403)=>{throw new AuthError(code,status)};
const digest=x=>typeof x==='string'&&/^[a-f0-9]{64}$/.test(x);
const media=new Set(['application/pdf','image/jpeg','image/png']);
export const MAX_EVIDENCE_BYTES=10*1024*1024;
export function validateUpload(input){
 record(input,['driverId','vehicleId','kind','expiresAt','expectedRevision','commandId','sha256','size','mediaType']);
 if(![input.driverId,input.vehicleId,input.commandId].every(id)||!evidenceKinds.includes(input.kind)||
 !Number.isSafeInteger(input.expiresAt)||!Number.isSafeInteger(input.expectedRevision)||input.expectedRevision<0||
 !digest(input.sha256)||!Number.isSafeInteger(input.size)||input.size<1||input.size>MAX_EVIDENCE_BYTES||!media.has(input.mediaType))fail('INVALID_DOCUMENT_UPLOAD',400);
 return Object.freeze({...input});
}
export function documentBinding(row,d){return {driverId:row.driverId,accountId:row.accountId,vehicleId:row.vehicleId,kind:d.kind,expiresAt:d.expiresAt}}
/** Independent managed vault: no applicant bytes, keys or object paths enter LIFTd. TLS/service authentication is supplied by the configured provider client. */
export function createPrivateEvidenceVault({call,endpoint,publicKey,clock=()=>Math.floor(Date.now()/1000)}){
 const base=new URL(endpoint),signer=publicKey?createPublicKey(publicKey):null;if(signer&&signer.asymmetricKeyType!=='ed25519')fail('VAULT_UNAVAILABLE',503);
 if(base.protocol!=='https:'||typeof call!=='function')fail('VAULT_UNAVAILABLE',503);
 async function request(operation,binding,extra={}){
  const nonce=randomBytes(24).toString('base64url');
  let p;try{p=await call({operation,nonce,binding,...extra})}catch{fail('PRIVATE_RECEIPT_UNAVAILABLE',503)}
  if(signer){if(!p?.payload||typeof p.signature!=='string'||!verify(null,Buffer.from(canonical(p.payload)),signer,Buffer.from(p.signature,'base64')))fail('INVALID_VAULT_PROOF');p=p.payload}
  if(!p||p.operation!==operation||p.nonce!==nonce||canonical(p.binding)!==canonical(binding))fail('INVALID_VAULT_PROOF');
  return p;
 }
 function grant(p,binding){
  let url;try{url=new URL(p.url)}catch{fail('INVALID_VAULT_GRANT')}
  if(url.protocol!=='https:'||url.origin!==base.origin||url.pathname===base.pathname||url.username||url.password||url.search||url.hash||
   typeof p.capability!=='string'||!/^[A-Za-z0-9_-]{32,512}$/.test(p.capability)||!Number.isSafeInteger(p.validUntil)||p.validUntil<=clock()||p.validUntil>clock()+300||p.validUntil>binding.sessionExpiresAt||p.validUntil>binding.expiresAt||
   p.singleUse!==true||p.encrypted!==true)fail('INVALID_VAULT_GRANT');
  return Object.freeze({url:url.href,capability:p.capability,validUntil:p.validUntil});
 }
 return Object.freeze({
  async prepareUpload(binding){
   const p=await request('prepare_upload',binding);
   if(p.completed===true){
    if(p.encrypted!==true||!id(p.privateRef)||p.sha256!==binding.sha256||p.size!==binding.size||p.mediaType!==binding.mediaType||binding.expiresAt<=clock()||binding.sessionExpiresAt<=clock())fail('INVALID_PRIVATE_RECEIPT');
    return Object.freeze({completed:true,privateRef:p.privateRef});
   }
   return grant(p,binding);
  },
  async verifyReceipt(privateRef,binding){
   if(!id(privateRef))return false;
   const p=await request('verify_receipt',binding,{privateRef});
   return p.privateRef===privateRef&&p.verified===true&&p.encrypted===true&&p.state==='ACTIVE'&&digest(p.sha256)&&Number.isSafeInteger(p.size)&&p.size>0&&p.size<=MAX_EVIDENCE_BYTES&&media.has(p.mediaType)&&binding.expiresAt>clock();
  },
  async prepareReview(binding,privateRef){return grant(await request('prepare_review',binding,{privateRef}),binding)}
 });
}
