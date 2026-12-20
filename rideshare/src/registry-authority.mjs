import {AuthError} from './auth.mjs';
import {keccak256Hex} from '../../wallet/web/core/keccak.js';
import {PROTOCOL_REGISTRY} from './contract-discovery.mjs';
import {providerSignal} from './runtime-provider.mjs';
const fail=()=>{throw new AuthError('REGISTRY_ADMISSION_DENIED',403)};
const hex=x=>typeof x==='string'&&/^0x[0-9a-f]{64}$/.test(x)&&!/^0x0+$/.test(x);
const addr=x=>typeof x==='string'&&/^0x[0-9a-f]{40}$/.test(x)&&!/^0x0+$/.test(x);
const word=x=>x.slice(2).padStart(64,'0');
const num=x=>BigInt(x).toString(16).padStart(64,'0');
const hash=s=>keccak256Hex(new TextEncoder().encode(s));
const callData=(s,...w)=>hash(s).slice(0,10)+w.join('');
const trueWord='0x'+num(1);
const decodeWords=(x,count)=>{if(typeof x!=='string'||!new RegExp('^0x[0-9a-f]{'+(64*count)+'}$').test(x))fail();return x.slice(2).match(/.{64}/g)};
const getAddress=w=>{if(!/^0{24}[0-9a-f]{40}$/.test(w))fail();return '0x'+w.slice(24)};
export function createRegistryAuthority(config,{transport=fetch,timeoutMs=3000}={}){
 let url;try{url=new URL(config?.rpcEndpoint)}catch{fail()}
 if(url.protocol!=='https:'||url.username||url.password||url.hash||!Number.isSafeInteger(config.chainId)||config.chainId<1||
 !['registryCodeHash','serviceId','serviceCodeHash','capabilityRegistryCodeHash','componentId','capabilityId','scopeHash','factoryCodeHash','entryPointCodeHash'].every(k=>hex(config[k]))||
 !['service','capabilityRegistry','principal','factory','entryPoint'].every(k=>addr(config[k]))||
 !Number.isSafeInteger(config.serviceVersion)||config.serviceVersion<1||config.serviceVersion>4294967295)fail();
 const c=Object.freeze({...config});let seq=0;
 async function rpc(method,params=[]){
  const id=++seq,signal=providerSignal(timeoutMs);
  const r=await transport(url.href,{method:'POST',redirect:'error',signal,headers:{'content-type':'application/json',accept:'application/json'},body:JSON.stringify({jsonrpc:'2.0',id,method,params})});
  if(r.status!==200||r.headers.get('content-type')?.split(';')[0].trim()!=='application/json'||!r.body)fail();
  const reader=r.body.getReader(),parts=[];let n=0;
  try{for(;;){const x=await reader.read();if(x.done)break;n+=x.value.byteLength;if(n>262144)fail();parts.push(x.value)}}finally{await reader.cancel().catch(()=>{})}
  const out=JSON.parse(Buffer.concat(parts).toString('utf8'));signal.throwIfAborted();
  if(out?.id!==id||out.jsonrpc!=='2.0'||out.error||!Object.hasOwn(out,'result'))fail();return out.result;
 }
 async function snapshot(work){
  try{
   const chain=await rpc('eth_chainId'),block=await rpc('eth_getBlockByNumber',['latest',false]);
   if(chain!=='0x'+c.chainId.toString(16)||!block||!hex(block.hash)||!/^0x(?:0|[1-9a-f][0-9a-f]*)$/.test(block.number))fail();
   const call=(to,s,...w)=>rpc('eth_call',[{to,data:callData(s,...w)},block.number]);
   const code=async(to,pin)=>{const value=await rpc('eth_getCode',[to,block.number]);if(typeof value!=='string'||!/^0x(?:[a-f0-9]{2})+$/.test(value)||pin&&keccak256Hex(Buffer.from(value.slice(2),'hex'))!==pin)fail()};
   const result=await work(call,code);
   const [current,network]=await Promise.all([rpc('eth_getBlockByNumber',[block.number,false]),rpc('eth_chainId')]);
   if(current?.number!==block.number||current?.hash!==block.hash||network!==chain)fail();
   return result;
  }catch{fail()}
 }
 async function admission(call,code){
  await Promise.all([code(PROTOCOL_REGISTRY,c.registryCodeHash),code(c.service,c.serviceCodeHash),code(c.capabilityRegistry,c.capabilityRegistryCodeHash)]);
  const capabilityComponent=hash('420/APP/CAPABILITY_REGISTRY');
  const [service,active,authorized,capAddress,capActive,capHash]=await Promise.all([
   call(PROTOCOL_REGISTRY,'getService(bytes32)',word(c.serviceId)),
   call(PROTOCOL_REGISTRY,'resolveActive(bytes32)',word(c.serviceId)),
   call(c.capabilityRegistry,'isAuthorized(address,bytes32,bytes32,bytes32,uint256)',word(c.principal),word(c.componentId),word(c.capabilityId),word(c.scopeHash),num(0)),
   call(PROTOCOL_REGISTRY,'resolve(bytes32)',word(capabilityComponent)),call(PROTOCOL_REGISTRY,'isActive(bytes32)',word(capabilityComponent)),call(PROTOCOL_REGISTRY,'runtimeCodeHash(bytes32)',word(capabilityComponent))]);
  const w=decodeWords(service,6),a=decodeWords(active,2);
  if(getAddress(decodeWords(capAddress,1)[0])!==c.capabilityRegistry||capActive!==trueWord||capHash!==c.capabilityRegistryCodeHash||getAddress(w[0])!==c.service||'0x'+w[1]!==c.serviceCodeHash||BigInt('0x'+w[3])!==BigInt(c.serviceVersion)||BigInt('0x'+w[5])!==1n||
    getAddress(a[0])!==c.service||BigInt('0x'+a[1])!==BigInt(c.serviceVersion)||authorized!==trueWord)fail();
 }
 return Object.freeze({require:()=>snapshot(admission),async ready(){try{await snapshot(admission);return true}catch{return false}},
  async wallet({payer,controller,authorizationEpoch,factoryOwner,recoveryAuthority,salt}){
   if(![payer,controller,factoryOwner].every(addr)||typeof recoveryAuthority!=='string'||!/^0x[0-9a-f]{40}$/.test(recoveryAuthority)||
    typeof salt!=='string'||!/^0x[0-9a-f]{64}$/.test(salt)||!Number.isSafeInteger(authorizationEpoch)||authorizationEpoch<0)fail();
   return snapshot(async(call,code)=>{
    await admission(call,code);
    await Promise.all([code(c.factory,c.factoryCodeHash),code(c.entryPoint,c.entryPointCodeHash),code(payer)]);
    const [predicted,owner,epoch,cap,entry,factoryCap,factoryEntry]=await Promise.all([
      call(c.factory,'getAddress(address,address,bytes32)',word(factoryOwner),word(recoveryAuthority),word(salt)),
      call(payer,'owner()'),call(payer,'authorizationEpoch()'),call(payer,'capabilityRegistry()'),call(payer,'entryPoint()'),call(c.factory,'capabilityRegistry()'),call(c.factory,'entryPoint()')]);
    if(getAddress(decodeWords(predicted,1)[0])!==payer||getAddress(decodeWords(owner,1)[0])!==controller||BigInt('0x'+decodeWords(epoch,1)[0])!==BigInt(authorizationEpoch)||
     [cap,factoryCap].some(x=>getAddress(decodeWords(x,1)[0])!==c.capabilityRegistry)||[entry,factoryEntry].some(x=>getAddress(decodeWords(x,1)[0])!==c.entryPoint))fail();
    return true;
   });
  }});
}
