import {createHash} from 'node:crypto';
import {AuthError,record} from './auth.mjs';
import {providerSignal} from './runtime-provider.mjs';
const fail=(code='IDENTITY_OWNER_UNAVAILABLE',status=503)=>{throw new AuthError(code,status)};
const hex=x=>typeof x==='string'&&/^[0-9a-f]{64}$/.test(x);
const uuid=x=>typeof x==='string'&&/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/.test(x);
export const IDENTITY_STATUS_ENDPOINT='https://auth.420integrated.org/v1/sso/liftd-status';
export function ownerTokenDigest(token){
 if(typeof token!=='string'||!/^[A-Za-z0-9_-]{43}$/.test(token))fail('INVALID_PROOF',401);
 const b=Buffer.from(token,'base64url');if(b.length!==32||b.toString('base64url')!==token)fail('INVALID_PROOF',401);
 return createHash('sha256').update(b).digest('hex');
}
export function createIdentityOwner({secret},{transport=fetch,timeoutMs=3000,clock=()=>Math.floor(Date.now()/1000)}={}){
 if(typeof secret!=='string'||!/^[A-Za-z0-9_-]{43}$/.test(secret)||Buffer.from(secret,'base64url').toString('base64url')!==secret||
 !Number.isSafeInteger(timeoutMs)||timeoutMs<1||timeoutMs>10000)fail();
 const authorization='Basic '+Buffer.from('liftd:'+secret).toString('base64');
 async function lookup(tokenDigest){
  if(!hex(tokenDigest))fail('INVALID_PROOF',401);
  const before=clock(),signal=providerSignal(timeoutMs);
  try{
   const res=await transport(IDENTITY_STATUS_ENDPOINT,{method:'POST',redirect:'error',signal,headers:{authorization,accept:'application/json','content-type':'application/json'},body:JSON.stringify({tokenDigest})});
   if(res.status!==200||res.headers.get('content-type')?.split(';')[0].trim()!=='application/json'||!res.body)fail();
   const reader=res.body.getReader();let n=0;const chunks=[];
   try{for(;;){const x=await reader.read();if(x.done)break;n+=x.value.byteLength;if(n>8192)fail();chunks.push(x.value)}}finally{await reader.cancel().catch(()=>{})}
   const p=JSON.parse(new TextDecoder('utf-8',{fatal:true}).decode(Buffer.concat(chunks)));signal.throwIfAborted();
   if(p?.active===false){record(p,['active']);return null}
   record(p,['active','app','subject','sessionId','sourceBinding','recoveryEpoch','expiresAt']);
   const now=clock();
   if(p.active!==true||p.app!=='liftd'||!uuid(p.subject)||!uuid(p.sessionId)||!hex(p.sourceBinding)||
    !Number.isSafeInteger(p.recoveryEpoch)||p.recoveryEpoch<0||!Number.isSafeInteger(p.expiresAt)||p.expiresAt<=now||now<before)fail('SESSION_BINDING_MISMATCH',401);
   return Object.freeze({subject:p.subject,accountId:p.subject,sessionId:p.sessionId,deviceId:p.sourceBinding,recoveryEpoch:p.recoveryEpoch,expiresAt:p.expiresAt,tokenDigest});
  }catch(e){if(e instanceof AuthError)throw e;fail()}
 }
 return Object.freeze({lookup,async verify(context){
  const current=await lookup(context.tokenDigest);
  if(!current||!['subject','accountId','sessionId','deviceId','recoveryEpoch','tokenDigest'].every(k=>current[k]===context[k]))fail('SESSION_REVOKED',401);
  return current;
 },async ready(){try{return (await lookup('0'.repeat(64)))===null}catch{return false}}});
}
