import {createHash,createPublicKey,createPrivateKey,randomBytes,sign,verify} from 'node:crypto';
import {AuthError,record} from './auth.mjs';
export const digest=x=>createHash('sha256').update(typeof x==='string'?x:JSON.stringify(x)).digest('hex');
export const communicationNonce=()=>randomBytes(24).toString('base64url');
const fail=()=>{throw new AuthError('COMMUNICATION_OWNER_PROOF_INVALID',503)};
const b64=(x,max)=>{if(typeof x!=='string'||x.length>max||!/^[A-Za-z0-9_-]+$/.test(x))fail();const b=Buffer.from(x,'base64url');if(b.toString('base64url')!==x)fail();return b};
export function createCommunicationProofVerifier(publicKey,owner,clock=()=>Math.floor(Date.now()/1000)){
 let key;try{key=createPublicKey(publicKey)}catch{fail()}
 if(key.asymmetricKeyType!=='ed25519'||!['420Messenger','420Notifications'].includes(owner))fail();
 return (wire,request)=>{
  record(wire,['payload','signature']);const bytes=b64(wire.payload,64000),signature=b64(wire.signature,86);
  if(signature.length!==64||!verify(null,bytes,key,signature))fail();
  let p;try{p=JSON.parse(new TextDecoder('utf8',{fatal:true}).decode(bytes))}catch{fail()}
  record(p,['schema','owner','operation','nonce','requestDigest','issuedAt','expiresAt','result']);
  const now=clock();
  if(p.schema!=='liftd-communication-receipt/v1'||p.owner!==owner||p.operation!==request.operation||p.nonce!==request.nonce||p.requestDigest!==digest(request)||
   !Number.isSafeInteger(p.issuedAt)||!Number.isSafeInteger(p.expiresAt)||p.issuedAt>now||p.expiresAt<=now||p.expiresAt-p.issuedAt>30||!p.result||typeof p.result!=='object'||Array.isArray(p.result))fail();
  return p.result;
 };
}
export function createCommunicationProofSigner(privateKey,owner,clock=()=>Math.floor(Date.now()/1000)){
 let key;try{key=createPrivateKey(privateKey)}catch{fail()}
 if(key.asymmetricKeyType!=='ed25519'||!['420Messenger','420Notifications'].includes(owner))fail();
 return (request,result)=>{const now=clock(),bytes=Buffer.from(JSON.stringify({schema:'liftd-communication-receipt/v1',owner,operation:request.operation,nonce:request.nonce,requestDigest:digest(request),issuedAt:now,expiresAt:now+30,result}));
  return {payload:bytes.toString('base64url'),signature:sign(null,bytes,key).toString('base64url')};};
}
export function communicationRequest(operation,payload){return {schema:'liftd-communication/v1',operation,nonce:communicationNonce(),payload}}
