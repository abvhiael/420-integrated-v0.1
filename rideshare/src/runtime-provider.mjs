import {AsyncLocalStorage} from 'node:async_hooks';
import {createHash,createPublicKey} from 'node:crypto';
import {AuthError} from './auth.mjs';
import {canonical} from './canonical.mjs';

const requestContext=new AsyncLocalStorage();
export const runInRequest=(signal,work)=>requestContext.run(signal,work);
export function providerSignal(timeoutMs){const timer=AbortSignal.timeout(timeoutMs),parent=requestContext.getStore();return parent?AbortSignal.any([parent,timer]):timer;}
const fail=()=>{throw new AuthError('PROVIDER_UNAVAILABLE',503)};
const sha=value=>createHash('sha256').update(value).digest('hex');
export function authorityDigest(root){
 if(root?.audience!=='liftd-api'||typeof root.issuer!=='string'||!root.issuer||!root.keys||!Object.keys(root.keys).length)fail();
 const keys=Object.create(null);
 for(const [kid,pem] of Object.entries(root.keys)){
  if(!/^[A-Za-z0-9_-]{1,128}$/.test(kid)||typeof pem!=='string')fail();
  const key=createPublicKey(pem);
  if(key.asymmetricKeyType!=='rsa'||key.asymmetricKeyDetails.modulusLength<2048)fail();
  keys[kid]=sha(key.export({type:'spki',format:'der'}));
 }
 return sha(canonical({issuer:root.issuer,audience:root.audience,keys}));
}
export function locationKeyDigest(keys){
 if(!keys||!Object.keys(keys).length)fail();
 const digests=Object.create(null);
 for(const [id,encoded] of Object.entries(keys)){
  if(!/^[A-Za-z0-9_-]{1,128}$/.test(id)||typeof encoded!=='string')fail();
  const raw=Buffer.from(encoded,'base64');
  if(raw.length!==32||raw.toString('base64')!==encoded)fail();
  digests[id]=sha(raw);
 }
 return sha(canonical(digests));
}
function endpoint(raw){
 let u;try{u=new URL(raw)}catch{fail()}
 if(u.protocol!=='https:'||u.username||u.password||u.search||u.hash||u.pathname==='/'||!u.hostname||u.hostname==='localhost')fail();
 return u;
}
async function bounded(response,media,maxBytes){
 if(response.status!==200||response.headers.get('content-type')?.split(';')[0].trim()!==media||!response.body)fail();
 const reader=response.body.getReader();const chunks=[];let size=0;
 try{for(;;){const {done,value}=await reader.read();if(done)break;size+=value.byteLength;if(size>maxBytes)fail();chunks.push(value)}}
 finally{await reader.cancel().catch(()=>{})}
 const text=new TextDecoder('utf-8',{fatal:true}).decode(Buffer.concat(chunks));
 return media==='application/json'?JSON.parse(text):text;
}
/** The provider URL, credential and media type are selected only by managed configuration. */
export function createProviderClient(config,{media='application/jwt',transport=fetch,timeoutMs=3000}={}){
 const url=endpoint(config?.endpoint),health=endpoint(config?.healthEndpoint);
 if(url.origin!==health.origin||typeof config.credential!=='string'||!config.credential||config.credential.length>4096||/[\r\n]/.test(config.credential)||
  !Number.isSafeInteger(timeoutMs)||timeoutMs<1||timeoutMs>10000||typeof transport!=='function'||!['application/jwt','application/json'].includes(media))fail();
 const credential=config.credential;
 async function request(target,method,accept,payload){
  const controller=AbortSignal.timeout(timeoutMs),parent=requestContext.getStore();
  const signal=parent?AbortSignal.any([parent,controller]):controller;
  try{
   signal.throwIfAborted();
   const body=payload===undefined?undefined:JSON.stringify(payload);
   if(body!==undefined&&Buffer.byteLength(body)>65536)fail();
   const response=await transport(target.href,{method,redirect:'error',signal,headers:{accept,authorization:'Bearer '+credential,...(body===undefined?{}:{'content-type':'application/json'})},body});
   const value=await bounded(response,accept,accept==='application/jwt'?32768:65536);
   signal.throwIfAborted();return value;
  }catch{fail()}
 }
 return Object.freeze({
  call:payload=>request(url,'POST',media,payload),
  async ready(){try{return (await request(health,'GET','application/json'))?.ready===true}catch{return false}},
  healthIdentity:health.href,
 });
}
