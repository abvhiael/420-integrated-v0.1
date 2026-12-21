import {AuthError} from './auth.mjs';
import {PROTOCOL_REGISTRY} from './contract-discovery.mjs';
import {providerSignal} from './runtime-provider.mjs';
import {keccak256Hex} from '../../wallet/web/core/keccak.js';
const fail=()=>{throw new AuthError('CANONICAL_ARBITRATION_WITNESS_REQUIRED',403)};
const hash=s=>keccak256Hex(new TextEncoder().encode(s));
const hex=x=>typeof x==='string'&&/^0x[0-9a-f]{64}$/.test(x)&&!/^0x0+$/.test(x);
const addr=x=>typeof x==='string'&&/^0x[0-9a-f]{40}$/.test(x)&&!/^0x0+$/.test(x);
const word=x=>x.slice(2).padStart(64,'0'),num=x=>BigInt(x).toString(16).padStart(64,'0');
const selector=(s,...w)=>hash(s).slice(0,10)+w.join('');
const words=(x,n)=>{if(typeof x!=='string'||!new RegExp('^0x[0-9a-f]{'+n*64+'}$').test(x))fail();return x.slice(2).match(/.{64}/g)};
const a=(w,zero=false)=>{if(!/^0{24}[a-f0-9]{40}$/.test(w)||!zero&&!addr('0x'+w.slice(24)))fail();return '0x'+w.slice(24)};
const h=w=>'0x'+w;
const integer=w=>{const n=BigInt('0x'+w);if(n>BigInt(Number.MAX_SAFE_INTEGER))fail();return Number(n)};
const qty=x=>{if(typeof x!=='string'||!/^0x(?:0|[1-9a-f][0-9a-f]*)$/.test(x)||BigInt(x)>BigInt(Number.MAX_SAFE_INTEGER))fail();return Number(BigInt(x))};
const names=['router','policies','cases','rulings'],zero='0'.repeat(64);
export function createCanonicalArbitrationWitness(config,{transport=fetch,timeoutMs=3000}={}){
 let url;try{url=new URL(config?.rpcEndpoint)}catch{fail()}
 if(url.protocol!=='https:'||url.username||url.password||url.hash||!Number.isSafeInteger(config.chainId)||config.chainId<1||!hex(config.registryCodeHash)||!hex(config.domainId)||!hex(config.originComponentId))fail();
 const pins=Object.freeze(Object.fromEntries(names.map(k=>{const p=config.contracts?.[k];if(!addr(p?.address)||!hex(p.codeHash))fail();return [k,Object.freeze({...p})]})));
 if(new Set(names.map(k=>pins[k].address)).size!==4)fail();
 const chain='0x'+config.chainId.toString(16),domain=word(config.domainId),origin=word(config.originComponentId);let seq=0;
 async function rpc(method,params=[]){
  const id=++seq,signal=providerSignal(timeoutMs),res=await transport(url.href,{method:'POST',redirect:'error',signal,headers:{'content-type':'application/json',accept:'application/json'},body:JSON.stringify({jsonrpc:'2.0',id,method,params})});
  if(res.status!==200||res.headers.get('content-type')?.split(';')[0].trim()!=='application/json'||!res.body)fail();
  const reader=res.body.getReader(),parts=[];let size=0;try{for(;;){const p=await reader.read();if(p.done)break;size+=p.value.length;if(size>1048576)fail();parts.push(p.value)}}finally{await reader.cancel().catch(()=>{})}
  const result=JSON.parse(new TextDecoder('utf8',{fatal:true}).decode(Buffer.concat(parts)));signal.throwIfAborted();if(result.id!==id||result.jsonrpc!=='2.0'||result.error||!Object.hasOwn(result,'result'))fail();return result.result;
 }
 async function snapshot(work,tag='finalized',previous=null){
  try{
   if(await rpc('eth_chainId')!==chain)fail();
   const block=await rpc('eth_getBlockByNumber',[tag,false]);if(!block||!hex(block.hash))fail();
   const number=qty(block.number),timestamp=qty(block.timestamp),call=(to,s,...w)=>rpc('eth_call',[{to,data:selector(s,...w)},block.number]);
   if(previous){if(previous.blockNumber>number)fail();const before=await rpc('eth_getBlockByNumber',['0x'+previous.blockNumber.toString(16),false]);if(before?.hash!==previous.blockHash)fail()}
   const code=async(to,pin)=>{const c=await rpc('eth_getCode',[to,block.number]);if(typeof c!=='string'||!/^0x(?:[0-9a-f]{2})+$/.test(c)||pin&&keccak256Hex(Buffer.from(c.slice(2),'hex'))!==pin)fail()};
   await code(PROTOCOL_REGISTRY,config.registryCodeHash);await Promise.all(names.map(k=>code(pins[k].address,pins[k].codeHash)));
   const key=word(hash('420/service/arbitration/v1')),component=word(hash('420/component/arbitration/v1'));
   const [s,active,ca,caActive,caHash,originActive]=await Promise.all([call(PROTOCOL_REGISTRY,'getService(bytes32)',key),call(PROTOCOL_REGISTRY,'resolveActive(bytes32)',key),call(PROTOCOL_REGISTRY,'resolve(bytes32)',component),call(PROTOCOL_REGISTRY,'isActive(bytes32)',component),call(PROTOCOL_REGISTRY,'runtimeCodeHash(bytes32)',component),call(PROTOCOL_REGISTRY,'isActive(bytes32)',origin)]);
   const sw=words(s,6),aw=words(active,2);
   if(a(sw[0])!==pins.router.address||h(sw[1])!==pins.router.codeHash||integer(sw[3])!==1||integer(sw[5])!==1||a(aw[0])!==pins.router.address||integer(aw[1])!==1||a(words(ca,1)[0])!==pins.router.address||caActive!=='0x'+num(1)||caHash!==pins.router.codeHash||originActive!=='0x'+num(1))fail();
   for(const [from,method,to] of [['router','policies','policies'],['router','cases','cases'],['router','rulings','rulings'],['cases','policies','policies'],['cases','rulingRegistry','rulings'],['rulings','cases','cases']])if(a(words(await call(pins[from].address,method+'()'),1)[0])!==pins[to].address)fail();
   const result=await work({blockNumber:number,blockHash:block.hash,timestamp,call,code});
   const end=await rpc('eth_getBlockByNumber',[block.number,false]);if(end?.hash!==block.hash||end.number!==block.number||await rpc('eth_chainId')!==chain)fail();return result;
  }catch{fail()}
 }
 const check=b=>{if(!addr(b.claimantWallet)||!addr(b.respondentWallet)||b.claimantWallet===b.respondentWallet||!['originObjectId','claimHash','remedyHash'].every(k=>hex(b[k]))||b.domainId!==config.domainId||b.originComponentId!==config.originComponentId)fail()};
 async function policy({call},b){
  const p=words(await call(pins.policies.address,'getPolicy(bytes32)',domain),7);
  const resolver=a(p[0]),appealResolver=a(p[1],true),max=integer(p[4]);
  if(integer(p[2])<1||integer(p[3])<1||max>3||max>0&&!addr(appealResolver)||p[5]!==num(1)||p[6]!==num(1)||[b.claimantWallet,b.respondentWallet].includes(resolver)||max>0&&[b.claimantWallet,b.respondentWallet,resolver].includes(appealResolver))fail();
 }
 async function observeAt(ctx,b,caseId){
  check(b);if(!hex(caseId))fail();
  const w=words(await ctx.call(pins.cases.address,'getCase(bytes32)',word(caseId)),18);
  if(a(w[0])!==b.claimantWallet||a(w[1])!==b.respondentWallet||w[2]!==domain||w[3]!==origin||h(w[4])!==b.originObjectId||h(w[5])!==b.claimHash||h(w[6])!==b.remedyHash||w[17]!==num(1))fail();
  const resolver=a(w[7]),appealResolver=a(w[8],true),evidenceWindow=integer(w[9]),appealWindow=integer(w[10]),openedAt=integer(w[11]),evidenceDeadline=integer(w[12]),appealDeadline=integer(w[13]),maxAppeals=integer(w[14]),round=integer(w[15]),state=['NONE','OPEN','RULED','FINALIZED'][integer(w[16])];
  if(!state||state==='NONE'||openedAt<1||openedAt>ctx.timestamp||evidenceWindow<1||appealWindow<1||evidenceDeadline<openedAt+evidenceWindow||maxAppeals>3||round>maxAppeals||[b.claimantWallet,b.respondentWallet].includes(resolver)||maxAppeals>0&&(!addr(appealResolver)||[b.claimantWallet,b.respondentWallet,resolver].includes(appealResolver)))fail();
  const history=[];
  for(let i=0;i<=round;i++){
   if(i===round&&state==='OPEN')break;
   const v=words(await ctx.call(pins.rulings.address,'getRuling(bytes32,uint8)',word(caseId),num(i)),7),ruledAt=integer(v[5]),outcomeCode=integer(v[0]);
   if(outcomeCode<1||outcomeCode>4294967295||!hex(h(v[1]))||!hex(h(v[2]))||a(v[4])!==(i===0?resolver:appealResolver)||v[6]!==num(1)||ruledAt<openedAt||ruledAt>ctx.timestamp||history.length&&ruledAt<=history.at(-1).ruledAt)fail();
   history.push({round:i,outcomeCode,rulingHash:h(v[1]),remedyCommitment:h(v[2]),panelCommitment:h(v[3]),resolver:a(v[4]),ruledAt});
  }
  if(state==='OPEN'&&appealDeadline!==0||state!=='OPEN'&&appealDeadline!==history.at(-1).ruledAt+appealWindow||state==='FINALIZED'&&ctx.timestamp<=appealDeadline)fail();
  return Object.freeze({caseId,chainId:config.chainId,blockNumber:ctx.blockNumber,blockHash:ctx.blockHash,timestamp:ctx.timestamp,state,round,maxAppeals,openedAt,evidenceWindow,appealWindow,evidenceDeadline,appealDeadline,resolver,appealResolver,history,financialAuthority:false});
 }
 const descriptor=(from,calldata)=>Object.freeze({chainId:config.chainId,target:pins.cases.address,from,value:'0',calldata,requiresWalletAuthorization:true,financialAuthority:false});
 return Object.freeze({chainId:config.chainId,domainId:config.domainId,originComponentId:config.originComponentId,
  async ready(){try{return await snapshot(async()=>true,'latest')}catch{return false}},
  async prepare(b){check(b);await snapshot(async ctx=>{await policy(ctx,b);await ctx.code(b.claimantWallet);await ctx.code(b.respondentWallet)},'latest');return descriptor(b.claimantWallet,selector('openCase(bytes32,address,bytes32,bytes32,bytes32,bytes32)',domain,word(b.respondentWallet),origin,word(b.originObjectId),word(b.claimHash),word(b.remedyHash)))},
  async observe(b,caseId,previous){return snapshot(ctx=>observeAt(ctx,b,caseId),'finalized',previous)},
  async evidence(b,caseId,from,evidence){if(!hex(evidence)||![b.claimantWallet,b.respondentWallet].includes(from))fail();await snapshot(async ctx=>{const v=await observeAt(ctx,b,caseId);if(v.state!=='OPEN'||ctx.timestamp>v.evidenceDeadline||await ctx.call(pins.cases.address,'evidenceCommitted(bytes32,uint8,bytes32)',word(caseId),num(v.round),word(evidence))!=='0x'+zero)fail()},'latest');return descriptor(from,selector('submitEvidence(bytes32,bytes32)',word(caseId),word(evidence)))},
  async appeal(b,caseId,from){if(![b.claimantWallet,b.respondentWallet].includes(from))fail();await snapshot(async ctx=>{const v=await observeAt(ctx,b,caseId);if(v.state!=='RULED'||v.round>=v.maxAppeals||ctx.timestamp>v.appealDeadline)fail()},'latest');return descriptor(from,selector('appeal(bytes32)',word(caseId)))}
 });
}
