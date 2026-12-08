import {keccak256, randomBytes32} from './abi.js';

const utf8=new TextEncoder();
const unhex=value=>Uint8Array.from(value.match(/../g),part=>parseInt(part,16));
const hex=value=>Array.from(new Uint8Array(value),byte=>byte.toString(16).padStart(2,'0')).join('');
const b64=value=>btoa(String.fromCharCode(...new Uint8Array(value)));
const unb64=value=>Uint8Array.from(atob(value),char=>char.charCodeAt(0));
const curve={name:'ECDH',namedCurve:'P-256'};
export const MAX_PRIVATE_BYTES=32768;

export function privateScope420(chainId,account,jobId,inputCommitment){
  return [BigInt(chainId).toString(),account.toLowerCase(),jobId.toLowerCase(),inputCommitment.toLowerCase()];
}

export function privateFrame420(bytes){
  if(bytes.length>MAX_PRIVATE_BYTES)throw Error('private payload too large');
  const frame=new Uint8Array(32+bytes.length);
  crypto.getRandomValues(frame.subarray(0,32));
  frame.set(bytes,32);
  return frame;
}

export async function privateKeys420(privateKey,peer,scope){
  if(!/^04[0-9a-f]{128}$/.test(peer))throw Error('invalid delivery public key');
  const publicKey=await crypto.subtle.importKey('raw',unhex(peer),curve,false,[]);
  const shared=await crypto.subtle.deriveBits({name:'ECDH',public:publicKey},privateKey,256);
  try{
    const root=await crypto.subtle.importKey('raw',shared,'HKDF',false,['deriveKey','deriveBits']);
    const params=purpose=>({name:'HKDF',hash:'SHA-256',salt:utf8.encode(JSON.stringify(scope)),info:utf8.encode('420AI/private/v1/'+purpose)});
    const key=purpose=>crypto.subtle.deriveKey(params(purpose),root,{name:'AES-GCM',length:256},false,['encrypt','decrypt']);
    const [input,result,proof]=await Promise.all([key('input'),key('result'),crypto.subtle.deriveBits(params('retrieval'),root,256)]);
    return {input,result,proof:hex(proof)};
  }finally{new Uint8Array(shared).fill(0);}
}

export async function sealPrivate420(key,scope,purpose,frame){
  const nonce=crypto.getRandomValues(new Uint8Array(12));
  const ciphertext=await crypto.subtle.encrypt({name:'AES-GCM',iv:nonce,additionalData:utf8.encode(JSON.stringify([purpose,...scope]))},key,frame);
  return {nonce:hex(nonce),ciphertext:b64(ciphertext)};
}

export async function openPrivate420(key,scope,purpose,envelope){
  if(!/^[0-9a-f]{24}$/.test(envelope?.nonce)||typeof envelope.ciphertext!=='string'||envelope.ciphertext.length>44000)
    throw Error('invalid encrypted payload');
  return new Uint8Array(await crypto.subtle.decrypt({name:'AES-GCM',iv:unhex(envelope.nonce),
    additionalData:utf8.encode(JSON.stringify([purpose,...scope]))},key,unb64(envelope.ciphertext)));
}

export function preparePrivateInput420(text){
  return privateFrame420(utf8.encode(text));
}

export async function preparePrivateDelivery420({providerPublicKey,scope,frame}){
  const pair=await crypto.subtle.generateKey(curve,false,['deriveBits']);
  const keys=await privateKeys420(pair.privateKey,providerPublicKey,scope);
  return {keys,envelope:{...await sealPrivate420(keys.input,scope,'input',frame),
    clientPublicKey:hex(await crypto.subtle.exportKey('raw',pair.publicKey))}};
}

export async function privateRequest420(fetchImpl,body){
  const response=await fetchImpl('/v1/private-execution',{method:'POST',redirect:'error',cache:'no-store',
    headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});
  if(!response.ok)throw Error('private execution request unavailable');
  return response.json();
}

export async function retrievePrivateResult420(fetchImpl,{scope,keys}){
  const reply=await privateRequest420(fetchImpl,{action:'retrieve',requestId:scope[2],proof:keys.proof});
  const frame=await openPrivate420(keys.result,scope,'result',reply.envelope);
  try{
    if(frame.length<32||keccak256(frame)!==reply.resultCommitment)throw Error('private result commitment mismatch');
    return new TextDecoder('utf-8',{fatal:true}).decode(frame.subarray(32));
  }finally{frame.fill(0);}
}
