import {createHash,createPublicKey,randomBytes,verify} from 'node:crypto';
import {AuthError,record} from './auth.mjs';
import {canonical} from './canonical.mjs';
const deny=(code='SAFETY_OWNER_UNAVAILABLE',status=503)=>{throw new AuthError(code,status)};
const id=x=>typeof x==='string'&&/^[A-Za-z0-9_-]{1,128}$/.test(x);
export const safetyDigest=x=>createHash('sha256').update(canonical(x)).digest('hex');
const b64=(x,max)=>{if(typeof x!=='string'||x.length>max||!/^[A-Za-z0-9_-]+$/.test(x))deny();const b=Buffer.from(x,'base64url');if(b.toString('base64url')!==x)deny();return b};
export function createSafetyOwner({call,publicKey,clock=()=>Math.floor(Date.now()/1000)}){
 let key;try{key=createPublicKey(publicKey)}catch{deny()}
 if(key.asymmetricKeyType!=='ed25519'||typeof call!=='function')deny();
 async function request(operation,binding){
  const q={schema:'liftd-safety/v1',operation,nonce:randomBytes(24).toString('base64url'),binding};
  const wire=await call(q);record(wire,['payload','signature']);
  const bytes=b64(wire.payload,60000),sig=b64(wire.signature,86);if(sig.length!==64||!verify(null,bytes,key,sig))deny();
  let p;try{p=JSON.parse(new TextDecoder('utf8',{fatal:true}).decode(bytes))}catch{deny()}
  record(p,['schema','owner','operation','nonce','bindingHash','issuedAt','expiresAt','result']);
  const now=clock();if(p.schema!=='liftd-safety-receipt/v1'||p.owner!=='LIFTdSafetyAuthority'||p.operation!==operation||p.nonce!==q.nonce||p.bindingHash!==safetyDigest(binding)||!Number.isSafeInteger(p.issuedAt)||!Number.isSafeInteger(p.expiresAt)||p.issuedAt>now||p.expiresAt<=now||p.expiresAt-p.issuedAt>30||!p.result||typeof p.result!=='object'||Array.isArray(p.result))deny();
  return p.result;
 }
 return Object.freeze({request});
}
export function operatorBinding(p,action,scope,command,release){
 if(p?.role!=='operator'||![p.subject,p.accountId,p.sessionId,p.deviceId].every(id)||!Number.isSafeInteger(p.recoveryEpoch)||p.recoveryEpoch<0||!Number.isSafeInteger(p.expiresAt))deny('SAFETY_OPERATOR_DENIED',403);
 return {actor:p.subject,accountId:p.accountId,sessionId:p.sessionId,deviceId:p.deviceId,recoveryEpoch:p.recoveryEpoch,tokenDigest:p.tokenDigest??null,action,scope,commandHash:safetyDigest(command),approvalRef:command.approvalRef??null,release};
}
export async function requireSafetyDecision(owner,binding,{clock,expiresAt,second=false,excluded=[]}){
 const v=await owner.request('authorize',binding),now=clock();
 record(v,['allowed','actor','accountId','action','scope','commandHash','revoked','expiresAt','approvalId','approver','approverAccountId','approverRevoked']);
 if(v.allowed!==true||v.revoked!==false||v.actor!==binding.actor||v.accountId!==binding.accountId||v.action!==binding.action||v.scope!==binding.scope||v.commandHash!==binding.commandHash||!Number.isSafeInteger(v.expiresAt)||v.expiresAt<=now||v.expiresAt>now+900||v.expiresAt>expiresAt||excluded.includes(v.actor)||excluded.includes(v.accountId))deny('SAFETY_OPERATOR_DENIED',403);
 if(second&&(!id(v.approvalId)||!id(v.approver)||!id(v.approverAccountId)||v.approverRevoked!==false||[v.actor,v.accountId,...excluded].includes(v.approver)||[v.actor,v.accountId,...excluded].includes(v.approverAccountId)))deny('SAFETY_SECOND_APPROVER_REQUIRED',403);
 return v;
}
