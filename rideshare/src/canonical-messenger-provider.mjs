import {createCipheriv,createDecipheriv,createHmac,hkdfSync} from 'node:crypto';
import {AuthError,record} from './auth.mjs';
import {canonical} from './canonical.mjs';
import {communicationRequest,createCommunicationProofVerifier} from './communication-proof.mjs';
import {messengerEnvelopeHash} from './canonical-messenger-witness.mjs';
const fail=()=>{throw new AuthError('MESSENGER_AUTHORITY_UNAVAILABLE',503)};
const id=x=>typeof x==='string'&&/^[A-Za-z0-9_-]{1,128}$/.test(x);
const hash=x=>typeof x==='string'&&/^0x[0-9a-f]{64}$/.test(x);
const safe=x=>typeof x==='string'&&x.length>0&&x.length<=1000&&!/[\u0000-\u001f\u007f]/.test(x);
const b64=(x,max)=>{if(typeof x!=='string'||x.length>max||!/^[A-Za-z0-9_-]+$/.test(x))fail();const b=Buffer.from(x,'base64url');if(b.toString('base64url')!==x)fail();return b};
const key=x=>{if(typeof x!=='string')fail();const b=Buffer.from(x,'base64');if(b.length!==32||b.toString('base64')!==x)fail();return b};
export function createMessengerCipher({keys,activeKey,contextKey}){
 const map=new Map(Object.entries(keys??{}).map(([k,v])=>{if(!id(k))fail();return [k,key(v)]})),ctx=key(contextKey);
 if(!map.has(activeKey)||[...map.values()].some(k=>k.equals(ctx)))fail();
 const contextHash=(tripId,a,b)=>'0x'+createHmac('sha256',ctx).update(canonical({domain:'420Messenger/LIFTd/v1',tripId,participants:[a,b].sort()})).digest('hex');
 const binding=(g,sender,recipient,commandId)=>({version:1,tripId:g.tripId,conversationId:g.conversationId,sender,recipient,commandId});
 return Object.freeze({contextHash,
  seal(g,commandId,text){
   if(!id(commandId)||!safe(text))fail();
   const b=binding(g,g.subject,g.recipient,commandId),k=map.get(activeKey);
   // Separate derived nonce key; identical retries produce the identical ciphertext.
   // Distinct text or bound command context derives a distinct nonce.
   const nonceKey=Buffer.from(hkdfSync('sha256',k,Buffer.alloc(0),Buffer.from('LIFTd Messenger nonce v1'),32));
   const iv=createHmac('sha256',nonceKey).update(canonical({...b,text})).digest().subarray(0,12);
   const cipher=createCipheriv('aes-256-gcm',k,iv);cipher.setAAD(Buffer.from(canonical(b)));
   const encrypted=Buffer.concat([cipher.update(text,'utf8'),cipher.final()]);
   return Object.freeze({...b,keyId:activeKey,iv:iv.toString('base64url'),ciphertext:encrypted.toString('base64url'),tag:cipher.getAuthTag().toString('base64url')});
  },
  open(g,e){
   record(e,['version','tripId','conversationId','sender','recipient','commandId','keyId','iv','ciphertext','tag']);
   if(e.version!==1||e.tripId!==g.tripId||e.conversationId!==g.conversationId||!id(e.commandId)||
    !((e.sender===g.subject&&e.recipient===g.recipient)||(e.sender===g.recipient&&e.recipient===g.subject))||!map.has(e.keyId))fail();
   try{const iv=b64(e.iv,16),tag=b64(e.tag,22),ciphertext=b64(e.ciphertext,6000);
    if(iv.length!==12||tag.length!==16||ciphertext.length>4000)fail();
    const decipher=createDecipheriv('aes-256-gcm',map.get(e.keyId),iv);decipher.setAAD(Buffer.from(canonical(binding(g,e.sender,e.recipient,e.commandId))));decipher.setAuthTag(tag);
    const text=new TextDecoder('utf8',{fatal:true}).decode(Buffer.concat([decipher.update(ciphertext),decipher.final()]));if(!safe(text))fail();return text;
   }catch{fail()}
  }
 });
}
/** All remote replies are signed and nonce/request-bound. No plaintext leaves the
 * LIFTd service for Messenger storage. Canonical Wallet/chain authority remains external. */
export function createCanonicalMessengerProvider({grantCall,readCall,sendCall,publicKey,cipher,witness,clock=()=>Math.floor(Date.now()/1000)}){
 if([grantCall,readCall,sendCall,cipher?.seal,cipher?.open,witness?.membership,witness?.messages].some(x=>typeof x!=='function'))fail();
 const verify=createCommunicationProofVerifier(publicKey,'420Messenger',clock);
 const call=async(fn,op,payload)=>{const request=communicationRequest(op,payload);return verify(await fn(request),request)};
 const requireGrant=g=>{if(!g||!id(g.tripId)||!id(g.subject)||!id(g.recipient)||!id(g.accountId)||g.subject===g.recipient||!hash(g.conversationId)||!hash(g.contextHash)||
  !Number.isSafeInteger(g.tripRevision)||g.tripRevision<1||!Number.isSafeInteger(g.expiresAt)||g.expiresAt<=clock()||
  typeof g.capability!=='string'||!/^[A-Za-z0-9_-]{43,512}$/.test(g.capability))fail();return g};
 function message(g,m){
  record(m,['messageId','sequence','senderWallet','envelopeHash','storageRefHash','envelope','status']);
  if(!m.envelope||m.envelopeHash!==messengerEnvelopeHash(m.envelope)||m.senderWallet!==(m.envelope.sender===g.subject?g.subjectWallet:g.recipientWallet)||
   !['ACCEPTED','DELIVERED'].includes(m.status))fail();
  const text=cipher.open(g,m.envelope);return {id:m.messageId,tripId:g.tripId,sender:m.envelope.sender,text};
 }
 return Object.freeze({
  async authorizeTrip(input){
   const contextHash=cipher.contextHash(input.tripId,input.subject,input.recipient);
   const g=requireGrant(await call(grantCall,'grant',{...input,contextHash}));
   if(g.contextHash!==contextHash||['tripId','tripRevision','subject','recipient','accountId','action','sessionId','deviceId','recoveryEpoch','tokenDigest'].some(k=>g[k]!==input[k])||g.expiresAt>input.expiresAt)fail();
   await witness.membership(g);return Object.freeze(g);
  },
  async send({grant,tripId,commandId,sender,text}){
   const g=requireGrant(grant);if(g.action!=='trip.message.send'||tripId!==g.tripId||sender!==g.subject)fail();
   await witness.membership(g);
   const envelope=cipher.seal(g,commandId,text),result=await call(sendCall,'send',{grant:g,commandId,envelope});
   if(result.envelopeHash!==messengerEnvelopeHash(envelope)||result.senderWallet!==g.subjectWallet||canonical(result.envelope)!==canonical(envelope))fail();
   message(g,result);await witness.messages(g,[result]);return {tripId,messageId:result.messageId,status:result.status};
  },
  async read({grant,tripId,cursor,limit=25}){
   const g=requireGrant(grant);if(g.action!=='trip.message.read'||tripId!==g.tripId)fail();
   await witness.membership(g);
   const result=await call(readCall,'read',{grant:g,cursor:cursor??null,limit:Math.min(limit,5)});
   record(result,['messages','nextCursor']);
   if(!Array.isArray(result.messages)||result.messages.length>5||result.nextCursor!==null&&!id(result.nextCursor))fail();
   const rows=result.messages.map(m=>message(g,m));
   if(new Set(rows.map(m=>m.id)).size!==rows.length)fail();
   await witness.messages(g,result.messages);return {messages:rows,nextCursor:result.nextCursor};
  }
 });
}
