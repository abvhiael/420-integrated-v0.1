import {readFile} from "node:fs/promises";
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
export function createCreativeReader420(config,options,{fetcher=fetch}={}){
 const creativeConfig={...config,serviceId:options.serviceId,commitment:options.interfaceCommitment};
 const registry=createRegistry420(creativeConfig,{...options.rpc,serviceRef:options.modules.protocol.address,descriptorHash:options.descriptorHash},{fetcher});
 const request={id:options.serviceId,commitment:options.interfaceCommitment,version:options.version,registry:config.registry,chainId:config.chainId,networkId:config.networkId};
 let serial=0,last=null,pending=null;
 async function rpc(method,params){
  const id=++serial,res=await fetcher(options.rpc.url,{method:"POST",redirect:"error",headers:{"Content-Type":"application/json"},body:JSON.stringify({jsonrpc:"2.0",id,method,params}),signal:AbortSignal.timeout(3500)});
  if(!res.ok)reject();const raw=await res.text();if(raw.length>4194304)reject();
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
 return Object.freeze({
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
