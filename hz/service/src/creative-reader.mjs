import {safeFetch420,boundedText420} from "./outbound.mjs";
import {readFile} from "node:fs/promises";
import {createPresentationReader420} from "./presentation-reader.mjs";
import {createCreativePublicationReader420} from "./creative-publication-reader.mjs";
import {createCanonicalChartSource420} from "./chart-source.mjs";
import {keccak256,registryOptions,createRegistry420} from "./registry.mjs";
const plan=JSON.parse(await readFile(new URL("../../../contracts/config/creative-deployment-v1.json",import.meta.url),"utf8"));
const hex=(s,n)=>typeof s==="string"&&new RegExp("^0x[0-9a-f]{"+n+"}$").test(s)&&!/^0x0+$/.test(s);
const reject=()=>{throw Error("CREATIVE_AUTHORITY_UNVERIFIED")};
const word=n=>BigInt(n).toString(16).padStart(64,"0");
const hash=s=>keccak256(Buffer.from(s));
const selector=s=>hash(s).slice(0,10);
const addressWord=a=>{if(!hex(a,40))reject();return a.slice(2).padStart(64,"0")};
const numberWord=(v,allowZero=false)=>{if(typeof v!=="string"||!/^(0|[1-9][0-9]{0,77})$/.test(v))reject();const n=BigInt(v);if(n>=2n**256n||(!allowZero&&n===0n))reject();return word(n)};
const boolean=v=>{if(v==="0x"+word(1))return true;if(v==="0x"+word(0))return false;reject()};
export function readCreativeConfig(config,env){
 const rpc=registryOptions(config,env);
 let v;try{v=JSON.parse(env.HZ_CREATIVE_BINDINGS_JSON)}catch{reject()}
 if(!v||!hex(v.serviceId,64)||v.serviceId===config.serviceId||!hex(v.descriptorHash,64)||!hex(v.interfaceCommitment,64)||!hex(v.manifestHash,64)||v.releaseVersion!==plan.releaseVersion||!v.modules||Object.keys(v.modules).length!==plan.modules.length)reject();
 const modules={};
 for(const m of plan.modules){
  const b=v.modules[m.field];
  if(!b||b.version!==m.version||!hex(b.address,40)||!hex(b.codeHash,64))reject();
  modules[m.field]=Object.freeze({key:hash(m.moduleKeyPreimage),version:b.version,address:b.address,codeHash:b.codeHash});
 }
 if(new Set(Object.values(modules).map(m=>m.address)).size!==plan.modules.length)reject();
 return Object.freeze({rpc,serviceId:v.serviceId,descriptorHash:v.descriptorHash,interfaceCommitment:v.interfaceCommitment,manifestHash:v.manifestHash,version:v.releaseVersion,modules:Object.freeze(modules)});
}
export function createCreativeReader420(config,options,{fetcher=safeFetch420}={}){
 const creativeConfig={...config,serviceId:options.serviceId,commitment:options.interfaceCommitment};
 const registry=createRegistry420(creativeConfig,{...options.rpc,serviceRef:options.modules.protocol.address,descriptorHash:options.descriptorHash},{fetcher});
 const request={id:options.serviceId,commitment:options.interfaceCommitment,version:options.version,registry:config.registry,chainId:config.chainId,networkId:config.networkId};
 let serial=0,last=null,pending=null;
 async function rpc(method,params){
  const id=++serial,res=await fetcher(options.rpc.url,{method:"POST",redirect:"error",headers:{"Content-Type":"application/json"},body:JSON.stringify({jsonrpc:"2.0",id,method,params}),signal:AbortSignal.timeout(3500)});
  if(!res.ok)reject();const raw=await boundedText420(res,4194304);
  let r;try{r=JSON.parse(raw)}catch{reject()}
  if(r.jsonrpc!=="2.0"||r.id!==id||r.error||!Object.hasOwn(r,"result"))reject();return r.result;
 }
 const call=(to,signature,args,block)=>rpc("eth_call",[{to,data:selector(signature)+args},block]);
 async function verify(){
  const resolved=await registry.resolve(request);
  if(resolved.manifestHash!==options.manifestHash||resolved.runtimeCodeHash!==options.modules.protocol.codeHash||!hex(resolved.sourceCheckpoint,64))reject();
  if(last?.sourceCheckpoint===resolved.sourceCheckpoint)return last;
  const block=Object.freeze({blockHash:resolved.sourceCheckpoint,requireCanonical:true}),modules=Object.values(options.modules);
  for(let i=0;i<modules.length;i+=5)await Promise.all(modules.slice(i,i+5).map(async m=>{
   const args=m.key.slice(2)+word(m.version);
   const [active,recorded,code]=await Promise.all([call(resolved.ref,"resolveActiveModule(bytes32,uint32,bytes32)",args+options.manifestHash.slice(2),block),call(resolved.ref,"moduleRuntimeCodeHash(bytes32,uint32)",args,block),rpc("eth_getCode",[m.address,block])]);
   if(active!=="0x"+addressWord(m.address)||recorded!==m.codeHash||typeof code!=="string"||!/^0x(?:[0-9a-f]{2})+$/.test(code)||keccak256(Buffer.from(code.slice(2),"hex"))!==m.codeHash)reject();
  }));
  last=Object.freeze({block,sourceCheckpoint:resolved.sourceCheckpoint});return last;
 }
 function snapshot(){if(!pending)pending=verify().finally(()=>{pending=null});return pending}
 const evidence=(s,authorized)=>Object.freeze({authorized,serviceId:options.serviceId,manifestHash:options.manifestHash,sourceCheckpoint:s.sourceCheckpoint,chainId:config.chainId,networkId:config.networkId,finality:"FINALIZED"});
 async function creator(s,id,account){
  const a=numberWord(id),p=options.modules.profiles.address;
  const [active,allowed]=await Promise.all([call(p,"isActive(uint256)",a,s.block),call(p,"isAuthorized(uint256,address)",a+addressWord(account),s.block)]);
  return boolean(active)&&boolean(allowed);
 }
 async function session(s,id){
  if(!hex(id,64))reject();
  const raw=await call(options.modules.playback.address,"sessions(bytes32)",id.slice(2),s.block);
  if(typeof raw!=="string"||!/^0x[0-9a-f]{640}$/.test(raw))reject();
  const [attestor,listener,release,recording,resolution,opened,duration,qualified,epoch,closed]=raw.slice(2).match(/.{64}/g);
  if(!/^0{24}[0-9a-f]{40}$/.test(attestor)||![word(0),word(1)].includes(closed))reject();
  return Object.freeze({id,exists:!/^0+$/.test(attestor),attestor:"0x"+attestor.slice(24),listener:"0x"+listener,release:BigInt("0x"+release).toString(),recording:BigInt("0x"+recording).toString(),resolution:"0x"+resolution,openedAt:BigInt("0x"+opened).toString(),durationMs:BigInt("0x"+duration).toString(),qualifiedMs:BigInt("0x"+qualified).toString(),epoch:BigInt("0x"+epoch).toString(),closed:closed===word(1)});
 }
 const quantity=x=>{if(typeof x!=="string"||!/^0x(?:0|[1-9a-f][0-9a-f]*)$/.test(x))reject();return BigInt(x)};
 async function attestorAllowed(s,attestor){return boolean(await call(options.modules.playback.address,"attestors(address)",addressWord(attestor),s.block))}
 async function preparePlaybackAttestation({operation,id,attestor,listener,release,recording,observedMs}){
  if(!hex(id,64)||!hex(attestor,40)||!["open","close","terminate"].includes(operation))reject();
  const s=await snapshot(),before=await session(s,id);
  if(!await attestorAllowed(s,attestor))reject();
  let calldata,resolution=null;
  if(operation==="open"){
   if(before.exists||!hex(listener,64))reject();
   const args=numberWord(release)+numberWord(recording),raw=await call(options.modules.resolver.address,"resolvePublished(uint256,uint256)",args,s.block);
   if(typeof raw!=="string"||!/^0x[0-9a-f]{640}$/.test(raw)||raw.slice(2,66)!==numberWord(recording)||!["1","2"].includes(BigInt("0x"+raw.slice(-64)).toString()))reject();
   resolution=keccak256(Buffer.from(raw.slice(2),"hex"));
   if(await call(options.modules.playback.address,"activeListenerSession(bytes32)",listener.slice(2),s.block)!=="0x"+word(0))reject();
   calldata=selector("openSession(bytes32,bytes32,uint256,uint256)")+id.slice(2)+listener.slice(2)+args;
  }else{
   if(!before.exists||before.closed||before.attestor!==attestor)reject();
   if(operation==="close"){
    if(!Number.isSafeInteger(observedMs)||observedMs<=0||BigInt(observedMs)>BigInt(before.durationMs))reject();
    calldata=selector("closeSession(bytes32,uint64)")+id.slice(2)+word(observedMs);
   }else calldata=selector("terminateSession(bytes32)")+id.slice(2);
  }
  const target=options.modules.playback.address;
  const intentKey=hash(JSON.stringify(["420hz-playback-attestation-v1",config.chainId,config.networkId,config.serviceId,attestor,target,calldata]));
  return Object.freeze({operation,id,attestor,target,calldata,value:"0x0",chainId:config.chainId,networkId:config.networkId,sourceCheckpoint:s.sourceCheckpoint,intentKey,listener:operation==="open"?listener:before.listener,release:operation==="open"?release:before.release,recording:operation==="open"?recording:before.recording,resolution:operation==="open"?resolution:before.resolution,observedMs:operation==="close"?observedMs:null});
 }
 async function confirmPlaybackAttestation(intent,txHash){
  if(!hex(txHash,64)||intent?.target!==options.modules.playback.address||intent.chainId!==config.chainId||intent.networkId!==config.networkId||!hex(intent.attestor,40)||!hex(intent.id,64)||!["open","close","terminate"].includes(intent.operation))reject();
  const s=await snapshot(),[receipt,tx,tip]=await Promise.all([rpc("eth_getTransactionReceipt",[txHash]),rpc("eth_getTransactionByHash",[txHash]),rpc("eth_getBlockByHash",[s.sourceCheckpoint,false])]);
  if(!receipt||!tx||tip?.hash!==s.sourceCheckpoint||receipt.status!=="0x1"||receipt.transactionHash!==txHash||tx.hash!==txHash||tx.from!==intent.attestor||receipt.from!==intent.attestor||tx.to!==intent.target||receipt.to!==intent.target||tx.input!==intent.calldata||tx.value!=="0x0"||tx.blockHash!==receipt.blockHash||tx.blockNumber!==receipt.blockNumber||!hex(receipt.blockHash,64)||quantity(receipt.blockNumber)>quantity(tip.number))reject();
  const block=await rpc("eth_getBlockByNumber",[receipt.blockNumber,false]);
  if(block?.hash!==receipt.blockHash||block.number!==receipt.blockNumber)reject();
  const after=await session(s,intent.id);
  if(!after.exists||after.attestor!==intent.attestor||after.listener!==intent.listener||after.release!==intent.release||after.recording!==intent.recording||after.resolution!==intent.resolution)reject();
  if(intent.operation==="open"){
   if(after.closed||after.qualifiedMs!=="0"||await call(intent.target,"activeListenerSession(bytes32)",intent.listener.slice(2),s.block)!==intent.id)reject();
  }else if(!after.closed||after.qualifiedMs!==(intent.operation==="close"?String(intent.observedMs):"0")||await call(intent.target,"activeListenerSession(bytes32)",intent.listener.slice(2),s.block)!=="0x"+word(0))reject();
  return Object.freeze({transactionHash:txHash,sourceCheckpoint:s.sourceCheckpoint,finality:"FINALIZED",sessionId:intent.id,operation:intent.operation});
 }
 return Object.freeze({
  publication:createCreativePublicationReader420({config,modules:options.modules,rpc,snapshot}),
  presentation:createPresentationReader420({modules:options.modules,rpc,snapshot}),
  chartSource:opts=>createCanonicalChartSource420({...opts,config,modules:options.modules,rpc,snapshot}),
  async verifyPlaybackAttestor(attestor){const s=await snapshot();return await attestorAllowed(s,attestor)},
  preparePlaybackAttestation,confirmPlaybackAttestation,
  async verifyDeployment(){const s=await snapshot();return Object.freeze({serviceId:options.serviceId,manifestHash:options.manifestHash,sourceCheckpoint:s.sourceCheckpoint,moduleCount:Object.keys(options.modules).length,finality:"FINALIZED"})},
  async publishedPlayback({releaseId,recordingId}){
   const s=await snapshot(),raw=await call(options.modules.resolver.address,"resolvePublished(uint256,uint256)",numberWord(releaseId)+numberWord(recordingId),s.block);
   if(typeof raw!=="string"||!/^0x[0-9a-f]{640}$/.test(raw))reject();
   const [id,revision,sourceId,manifest,master,provider,locator,integrity,duration,state]=raw.slice(2).match(/.{64}/g);
   const ms=BigInt("0x"+duration),n=BigInt("0x"+state);
   if(id!==numberWord(recordingId)||BigInt("0x"+revision)===0n||BigInt("0x"+sourceId)===0n||ms<=0n||ms>9007199254740991n||![1n,2n].includes(n)||[manifest,master,provider,locator,integrity].some(x=>/^0+$/.test(x)))reject();
   return Object.freeze({releaseId,recordingId,revision:BigInt("0x"+revision).toString(),sourceId:BigInt("0x"+sourceId).toString(),manifestHash:"0x"+manifest,masterContentHash:"0x"+master,providerKey:"0x"+provider,locatorHash:"0x"+locator,integrityHash:"0x"+integrity,durationMs:Number(ms),state:n===1n?"ACTIVE":"DEGRADED",sourceCheckpoint:s.sourceCheckpoint});
  },
  async creatorAuthorization({creatorId,account}){const s=await snapshot();return evidence(s,await creator(s,creatorId,account))},
  async scopedConsent({consentId,subjectCreatorId,granteeCreatorId,account,purpose,scopeCommitment}){
   const purposes={REFERENCE_AUDIO:0,VOICE_PERSONA:1,AI_TRANSFORMATION:2};
   if(!Object.hasOwn(purposes,purpose)||!hex(scopeCommitment,64))reject();
   const args=numberWord(consentId)+numberWord(subjectCreatorId)+numberWord(granteeCreatorId)+word(purposes[purpose])+scopeCommitment.slice(2),s=await snapshot();
   const [actor,allowed]=await Promise.all([creator(s,granteeCreatorId,account),call(options.modules.authorization.address,"hasScopedConsent(uint256,uint256,uint256,uint8,bytes32)",args,s.block)]);
   return evidence(s,actor&&boolean(allowed));
  },
  async recordingDistribution({recordingId,creatorId,account,licenseId="0"}){
   const args=numberWord(recordingId)+numberWord(creatorId)+numberWord(licenseId,true),s=await snapshot();
   const [actor,allowed]=await Promise.all([creator(s,creatorId,account),call(options.modules.recordings.address,"canDistribute(uint256,uint256,uint256)",args,s.block)]);
   return evidence(s,actor&&boolean(allowed));
  }
 });
}
