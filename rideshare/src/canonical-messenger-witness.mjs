import {AuthError} from './auth.mjs';
import {providerSignal} from './runtime-provider.mjs';
import {PROTOCOL_REGISTRY} from './contract-discovery.mjs';
import {keccak256Hex} from '../../wallet/web/core/keccak.js';
import {canonical} from './canonical.mjs';
const fail=()=>{throw new AuthError('CANONICAL_MESSENGER_WITNESS_REQUIRED',403)};
const addr=x=>typeof x==='string'&&/^0x[0-9a-f]{40}$/.test(x)&&!/^0x0+$/.test(x);
const hex=x=>typeof x==='string'&&/^0x[0-9a-f]{64}$/.test(x)&&!/^0x0+$/.test(x);
const word=x=>x.slice(2).padStart(64,'0');
const num=x=>BigInt(x).toString(16).padStart(64,'0');
const hash=x=>keccak256Hex(new TextEncoder().encode(x));
const sig=(s,...w)=>hash(s).slice(0,10)+w.join('');
const one='0x'+num(1);
const words=(x,n)=>{if(typeof x!=='string'||!new RegExp('^0x[0-9a-f]{'+n*64+'}$').test(x))fail();return x.slice(2).match(/.{64}/g)};
const asAddress=x=>{if(!/^0{24}[0-9a-f]{40}$/.test(x))fail();return '0x'+x.slice(24)};
export const messengerEnvelopeHash=e=>hash(canonical(e));
const graph={router:{endpoints:'endpoints',blocks:'blocks',conversations:'conversations'},endpoints:{authorization:'authorization'},blocks:{authorization:'authorization'},conversations:{authorization:'authorization',endpoints:'endpoints',blocks:'blocks'},envelopes:{authorization:'authorization',conversations:'conversations',blocks:'blocks'},receipts:{authorization:'authorization',conversations:'conversations',envelopes:'envelopes'},authorization:{capabilityRegistry:'capabilities'}};
/** Read-only verification of the actual Registry-resolved canonical graph.
 * No LIFTd or transport-service key may sign a Messenger transaction. */
export function createCanonicalMessengerWitness(config,{transport=fetch,timeoutMs=3000}={}){
 let url;try{url=new URL(config?.rpcEndpoint)}catch{fail()}
 if(url.protocol!=='https:'||url.username||url.password||url.hash||!Number.isSafeInteger(config.chainId)||config.chainId<1||!hex(config.registryCodeHash))fail();
 const pins=Object.freeze(Object.fromEntries([...Object.keys(graph),'capabilities'].map(k=>{const p=config.contracts?.[k];if(!addr(p?.address)||!hex(p.codeHash))fail();return [k,Object.freeze({...p})]})));
 if(new Set(Object.values(pins).map(p=>p.address)).size!==Object.keys(pins).length)fail();
 let id=0;
 async function rpc(method,params=[]){
  const seq=++id,signal=providerSignal(timeoutMs),r=await transport(url.href,{method:'POST',redirect:'error',signal,headers:{'content-type':'application/json',accept:'application/json'},body:JSON.stringify({jsonrpc:'2.0',id:seq,method,params})});
  if(r.status!==200||r.headers.get('content-type')?.split(';')[0].trim()!=='application/json'||!r.body)fail();
  const reader=r.body.getReader(),parts=[];let n=0;
  try{for(;;){const x=await reader.read();if(x.done)break;n+=x.value.length;if(n>1048576)fail();parts.push(x.value)}}finally{await reader.cancel().catch(()=>{})}
  const p=JSON.parse(Buffer.concat(parts).toString('utf8'));signal.throwIfAborted();if(p.jsonrpc!=='2.0'||p.id!==seq||p.error||!Object.hasOwn(p,'result'))fail();return p.result;
 }
 async function snapshot(work,tag='latest'){
  try{
   const chain='0x'+config.chainId.toString(16);
   if(await rpc('eth_chainId')!==chain)fail();
   const b=await rpc('eth_getBlockByNumber',[tag,false]);if(!b||!hex(b.hash)||!/^0x(?:0|[1-9a-f][0-9a-f]*)$/.test(b.number))fail();
   const call=(to,s,...w)=>rpc('eth_call',[{to,data:sig(s,...w)},b.number]);
   const code=async(to,h)=>{const x=await rpc('eth_getCode',[to,b.number]);if(!/^0x(?:[0-9a-f]{2})+$/.test(x)||keccak256Hex(Buffer.from(x.slice(2),'hex'))!==h)fail()};
   await code(PROTOCOL_REGISTRY,config.registryCodeHash);
   await Promise.all(Object.values(pins).map(p=>code(p.address,p.codeHash)));
   const key=word(hash('420/service/messenger/v1'));
   const [service,resolved]=await Promise.all([call(PROTOCOL_REGISTRY,'getService(bytes32)',key),call(PROTOCOL_REGISTRY,'resolveActive(bytes32)',key)]);
   const s=words(service,6),a=words(resolved,2);
   if(asAddress(s[0])!==pins.router.address||'0x'+s[1]!==pins.router.codeHash||BigInt('0x'+s[3])!==1n||BigInt('0x'+s[5])!==1n||asAddress(a[0])!==pins.router.address||BigInt('0x'+a[1])!==1n)fail();
   const cap=word(hash('420/APP/CAPABILITY_REGISTRY'));
   const [ca,active,ch]=await Promise.all([call(PROTOCOL_REGISTRY,'resolve(bytes32)',cap),call(PROTOCOL_REGISTRY,'isActive(bytes32)',cap),call(PROTOCOL_REGISTRY,'runtimeCodeHash(bytes32)',cap)]);
   if(asAddress(words(ca,1)[0])!==pins.capabilities.address||active!==one||ch!==pins.capabilities.codeHash)fail();
   for(const [name,edges] of Object.entries(graph))for(const [method,target] of Object.entries(edges)){
    if(asAddress(words(await call(pins[name].address,method+'()'),1)[0])!==pins[target].address)fail();
   }
   const result=await work(call);
   const end=await rpc('eth_getBlockByNumber',[b.number,false]);if(end?.hash!==b.hash||end.number!==b.number||await rpc('eth_chainId')!==chain)fail();
   return result;
  }catch{fail()}
 }
 async function membership(call,g){
  if(![g.subjectWallet,g.recipientWallet].every(addr)||g.subjectWallet===g.recipientWallet||![g.conversationId,g.contextHash].every(hex))fail();
  const c=pins.conversations.address,r=pins.router.address;
  const [id,peer,reverse,canRequest,canSend,canReceive]=await Promise.all([
   call(c,'canonicalId(address,address,bytes32)',word(g.subjectWallet),word(g.recipientWallet),word(g.contextHash)),
   call(c,'peerOf(bytes32,address)',word(g.conversationId),word(g.subjectWallet)),call(c,'peerOf(bytes32,address)',word(g.conversationId),word(g.recipientWallet)),
   call(r,'canRequest(address,address)',word(g.subjectWallet),word(g.recipientWallet)),
   call(r,'canSend(bytes32,address)',word(g.conversationId),word(g.subjectWallet)),call(r,'canSend(bytes32,address)',word(g.conversationId),word(g.recipientWallet))]);
  if(id!==g.conversationId||asAddress(words(peer,1)[0])!==g.recipientWallet||asAddress(words(reverse,1)[0])!==g.subjectWallet||[canRequest,canSend,canReceive].some(x=>x!==one))fail();
 }
 async function envelope(call,g,m,delivered){
  if(![m.messageId,m.storageRefHash,m.envelopeHash].every(hex)||!Number.isSafeInteger(m.sequence)||m.sequence<1||
   ![g.subjectWallet,g.recipientWallet].includes(m.senderWallet))fail();
  const id=word(m.messageId),e=words(await call(pins.envelopes.address,'envelope(bytes32)',id),7);
  if('0x'+e[0]!==g.conversationId||asAddress(e[1])!==m.senderWallet||BigInt('0x'+e[2])!==BigInt(m.sequence)||'0x'+e[3]!==m.envelopeHash||'0x'+e[4]!==m.storageRefHash||BigInt('0x'+e[5])<=0n||'0x'+e[6]!==one)fail();
  const derived=await call(pins.envelopes.address,'canonicalId(bytes32,address,uint64,bytes32)',word(g.conversationId),word(m.senderWallet),num(m.sequence),word(m.envelopeHash));
  if(derived!==m.messageId)fail();
  if(delivered&&BigInt('0x'+words(await call(pins.receipts.address,'receipt(bytes32)',id),2)[0])===0n)fail();
 }
 return Object.freeze({async ready(){try{await snapshot(async()=>true);return true}catch{return false}},
  conversationId:g=>snapshot(call=>call(pins.conversations.address,'canonicalId(address,address,bytes32)',word(g.subjectWallet),word(g.recipientWallet),word(g.contextHash))),
  messageId:(g,sequence,envelopeHash)=>snapshot(call=>call(pins.envelopes.address,'canonicalId(bytes32,address,uint64,bytes32)',word(g.conversationId),word(g.subjectWallet),num(sequence),word(envelopeHash))),
  membership:g=>snapshot(call=>membership(call,g)),
  async messages(g,items){await snapshot(async call=>{await membership(call,g);for(const m of items)await envelope(call,g,m,m.status==='DELIVERED')},'finalized');await snapshot(call=>membership(call,g))},
  async envelopeIntent(g,{sequence,envelopeHash,storageRefHash}){await snapshot(call=>membership(call,g));if(!Number.isSafeInteger(sequence)||sequence<1||!hex(envelopeHash)||!hex(storageRefHash))fail();
   return Object.freeze({target:pins.envelopes.address,value:'0',calldata:sig('commit(address,bytes32,uint64,bytes32,bytes32)',word(g.subjectWallet),word(g.conversationId),num(sequence),word(envelopeHash),word(storageRefHash)),controller:g.subjectWallet})},
  async nextSequence(g){return snapshot(async call=>{await membership(call,g);const n=BigInt('0x'+words(await call(pins.envelopes.address,'lastSequence(bytes32,address)',word(g.conversationId),word(g.subjectWallet)),1)[0]);if(n>=BigInt(Number.MAX_SAFE_INTEGER))fail();return Number(n)+1})},
  async committed(g,sequence){return snapshot(async call=>{await membership(call,g);return call(pins.envelopes.address,'committedId(bytes32,address,uint64)',word(g.conversationId),word(g.subjectWallet),num(sequence))},'finalized')}
 });
}
