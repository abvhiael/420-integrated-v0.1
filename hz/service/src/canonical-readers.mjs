import {safeFetch420,boundedText420} from "./outbound.mjs";
import {createHash} from "node:crypto";
import {createRegistry420,registryOptions,keccak256} from "./registry.mjs";
import {digest420} from "../../generate/src/schema.js";
const fail=(code="DEPENDENCY_MISMATCH")=>{throw Object.assign(Error(code),{code,status:503})};
const hex=(s,n)=>typeof s==="string"&&new RegExp("^0x[0-9a-f]{"+n+"}$").test(s)&&!/^0x0+$/.test(s);
const hash64=s=>typeof s==="string"&&/^[0-9a-f]{64}$/.test(s);
const word=n=>BigInt(n).toString(16).padStart(64,"0");
const address=a=>{if(!hex(a,40))fail("INVALID_ARGUMENT");return a.slice(2).padStart(64,"0")};
const hash=a=>{if(!hex(a,64))fail("INVALID_ARGUMENT");return a.slice(2)};
const decode=(v,n)=>{if(typeof v!=="string"||!new RegExp("^0x[0-9a-f]{"+64*n+"}$").test(v))fail();return v.slice(2).match(/.{64}/g)};
const bool=v=>{if(v===word(1))return true;if(v===word(0))return false;fail()};
const token=s=>typeof s==="string"&&/^[A-Za-z0-9._:-]{1,128}$/.test(s);
const header=s=>typeof s==="string"&&/^[\x21-\x7e]{1,2048}$/.test(s);
export function httpsOrigin(value){let u;try{u=new URL(value)}catch{fail("INVALID_CONFIG")}if(u.protocol!=="https:"||u.username||u.password||u.search||u.hash||u.pathname!=="/")fail("INVALID_CONFIG");return u.origin}
async function bytes(res,max){
 if(!res.ok||!res.body)fail("DEPENDENCY_UNAVAILABLE");
 const reader=res.body.getReader(),chunks=[];let length=0;
 try{for(;;){const {done,value}=await reader.read();if(done)break;length+=value.byteLength;if(length>max){await reader.cancel();fail("CAPACITY_EXCEEDED")}chunks.push(Buffer.from(value))}}finally{reader.releaseLock()}
 return Buffer.concat(chunks,length);
}
async function json(res,max=262144){const b=await bytes(res,max);try{return JSON.parse(b.toString("utf8"))}catch{fail()}}
export function createResourceReader420(origin,{fetcher=safeFetch420}={}){
 const root=httpsOrigin(origin);
 return Object.freeze({async retrieve({object:o,access:a},limit=33554432){
  if(!o||!a||!["public","private"].includes(a.mode)||!token(o.object_id)||!token(o.manifest_id)||!token(o.commitment_id)||!Number.isInteger(o.shard_index)||o.shard_index<0||o.shard_index>0xffffffff||!hash64(o.shard_root)||!Number.isSafeInteger(o.size_bytes)||o.size_bytes<=0||o.size_bytes>limit||limit>33554432)fail("INVALID_ARGUMENT");
  const headers={"X-420-Access-Mode":a.mode};
  if(a.mode==="private"){if(!header(a.subject)||!header(a.session_id)||!header(a.capability))fail("FORBIDDEN");Object.assign(headers,{"X-420-Subject":a.subject,"X-420-Session-ID":a.session_id,"X-420-Capability":a.capability})}
  else if(a.subject||a.session_id||a.capability)fail("INVALID_ARGUMENT");
  const u=new URL("/v1/resources/retrieve",root);
  for(const k of ["object_id","manifest_id","shard_index","shard_root","size_bytes","commitment_id"])u.searchParams.set(k,String(o[k]));
  const res=await fetcher(u.href,{method:"GET",redirect:"error",cache:"no-store",headers,signal:AbortSignal.timeout(10000)});
  const payload=await bytes(res,o.size_bytes);
  if(payload.length!==o.size_bytes||createHash("sha256").update(payload).digest("hex")!==o.shard_root)fail("INTEGRITY_MISMATCH");
  return payload;
 }});
}
export function createComputeReader420(origin,chainId,{fetcher=safeFetch420}={}){
 const root=httpsOrigin(origin);
 const observed=async(kind,id,field)=>{
  if(!hex(id,64))fail("INVALID_ARGUMENT");
  const body=await json(await fetcher(root+"/v1/compute/"+kind+"/"+id,{method:"GET",redirect:"error",cache:"no-store",signal:AbortSignal.timeout(3500)})),d=body?.data;
  if(body?.apiVersion!=="v1"||d?.schemaVersion!=="420-compute-api-v1"||d.chainId!==String(chainId)||d[field]!==id||d.authoritative!==false||!["pending","safe","finalized"].includes(d.finality))fail();
  return Object.freeze({...d,authoritative:false});
 };
 return Object.freeze({job:id=>observed("jobs",id,"jobId"),worker:id=>observed("workers",id,"workerId"),verification:id=>observed("verifications",id,"jobId"),async prepareSubmission(input){
  if(input?.chainId!==String(chainId)||!token(input.operationId)||!hex(input.requestId,64)||!input.request||typeof input.request!=="object")fail("INVALID_ARGUMENT");
  const res=await fetcher(root+"/v1/compute/jobs",{method:"POST",redirect:"error",headers:{"Content-Type":"application/json"},body:JSON.stringify(input),signal:AbortSignal.timeout(3500)});
  const body=await json(res),d=body?.data;
  if(res.status!==202||body?.apiVersion!=="v1"||d?.schemaVersion!=="420-compute-api-v1"||d.apiVersion!=="v1"||d.status!=="READY_FOR_WALLET_AUTHORIZATION"||d.chainId!==String(chainId)||d.operationId!==input.operationId||d.requestId!==input.requestId||d.canonicalState!==false||d.secretMaterialManaged!==false||!d.intent)fail();
  return Object.freeze(d);
 }});
}
export function walletMessage420(config,proof,materialDigest){
 if(!hash64(materialDigest)||!hex(proof?.account,40)||!hex(proof?.initialOwner,40)||!hex(proof?.recoveryAuthority,40)||!hex(proof?.salt,64)||!Number.isSafeInteger(proof.epoch)||proof.epoch<1||!Number.isSafeInteger(proof.expiresAt))fail("INVALID_ARGUMENT");
 return "0x"+digest420(["420hz-owner-authorization-v1",config.chainId,config.networkId,config.serviceId,proof.account,proof.initialOwner,proof.recoveryAuthority,proof.salt,proof.epoch,proof.expiresAt,materialDigest]);
}
export function createCanonicalReaders420(config,env,options={}){
 return createCanonicalReadAdapters420(config,registryOptions(config,env),{storage:env.HZ_RESOURCE_API_ORIGIN,compute:env.HZ_COMPUTE_API_ORIGIN},options);
}
// Explicit verified Registry options, analogous to createCreativeReader420.
// The production entry point always obtains these from registryOptions.
export function createCanonicalReadAdapters420(config,options,origins,{fetcher=safeFetch420,clock=Date.now}={}){
 const registry=createRegistry420(config,options,{fetcher});
 const storage=createResourceReader420(origins.storage,{fetcher});
 const compute=createComputeReader420(origins.compute,config.chainId,{fetcher});
 let serial=0;
 async function rpc(method,params){
  const id=++serial,b=await json(await fetcher(options.url,{method:"POST",redirect:"error",headers:{"Content-Type":"application/json"},body:JSON.stringify({jsonrpc:"2.0",id,method,params}),signal:AbortSignal.timeout(3500)}),4194304);
  if(b?.jsonrpc!=="2.0"||b.id!==id||b.error||!Object.hasOwn(b,"result"))fail();return b.result;
 }
 async function anchor(role){const d=config.dependencies[role];if(!d)fail();const r=await registry.resolve({...d,registry:config.registry,chainId:config.chainId,networkId:config.networkId});return {...r,block:{blockHash:r.sourceCheckpoint,requireCanonical:true}}}
 const call=(to,sig,args,block)=>rpc("eth_call",[{to,data:keccak256(Buffer.from(sig)).slice(0,10)+args},block]);
 // Revocation must not be accepted solely because a previous finalized snapshot
 // was valid. Require the same canonical contract at a recent latest checkpoint.
 async function current(anchor){
  const tip=await rpc("eth_getBlockByNumber",["latest",false]);
  if(!hex(tip?.hash,64)||typeof tip.number!=="string"||!/^0x[1-9a-f][0-9a-f]*$/.test(tip.number)||typeof tip.timestamp!=="string"||!/^0x[0-9a-f]+$/.test(tip.timestamp))fail();
  const at=Number(BigInt(tip.timestamp))*1000,now=clock();
  if(!Number.isSafeInteger(at)||at>now+30000||now-at>120000)fail("STALE_AUTHORITY");
  const block={blockHash:tip.hash,requireCanonical:true};
  const [code,registryCode,finalized,service,profile,approved]=await Promise.all([
   rpc("eth_getCode",[anchor.ref,block]),rpc("eth_getCode",[config.registry,block]),rpc("eth_getBlockByHash",[anchor.sourceCheckpoint,false]),
   call(config.registry,"getService(bytes32)",keccak256(Buffer.from(anchor.id)).slice(2),block),
   call(config.registry,"getRegistrationProfile(bytes32,uint32)",keccak256(Buffer.from(anchor.id)).slice(2)+word(anchor.version),block),
   call(config.registry,"isGenesisCanonicalServiceId(bytes32)",keccak256(Buffer.from(anchor.id)).slice(2),block)
  ]);
  if(typeof code!=="string"||!/^0x(?:[0-9a-f]{2})+$/.test(code)||keccak256(Buffer.from(code.slice(2),"hex"))!==anchor.runtimeCodeHash||typeof registryCode!=="string"||!/^0x(?:[0-9a-f]{2})+$/.test(registryCode)||keccak256(Buffer.from(registryCode.slice(2),"hex"))!==options.registryCodeHash)fail();
  const [location,codeHash,,version,activated,active]=decode(service,6),registration=decode(profile,4);
  if(location!==address(anchor.ref)||"0x"+codeHash!==anchor.runtimeCodeHash||version!==word(anchor.version)||BigInt("0x"+activated)===0n||active!==word(1)||"0x"+registration[3]!==anchor.commitment||!bool(decode(approved,1)[0]))fail();
  if(finalized?.hash!==anchor.sourceCheckpoint||typeof finalized.number!=="string"||!/^0x[0-9a-f]+$/.test(finalized.number)||BigInt(tip.number)<BigInt(finalized.number))fail();
  return block;
 }
 // Only the actual factory-derived account and its ECDSA-owner ERC-1271 path.
 // No delegated capability, passkey, custody or transaction authority is inferred.
 async function verifyOwnerAuthorization(proof,materialDigest){
  const message=walletMessage420(config,proof,materialDigest),now=clock();
  if(proof.expiresAt<=now||proof.expiresAt>now+300000||typeof proof.signature!=="string"||!/^0x[0-9a-f]{130}$/.test(proof.signature))return null;
  const f=await anchor("smartAccounts"),latest=await current(f);
  const args=message.slice(2)+word(64)+word(65)+proof.signature.slice(2).padEnd(192,"0");
  const validate=async block=>{
   const [predicted,code,epoch,signature]=await Promise.all([call(f.ref,"getAddress(address,address,bytes32)",address(proof.initialOwner)+address(proof.recoveryAuthority)+hash(proof.salt),block),rpc("eth_getCode",[proof.account,block]),call(proof.account,"authorizationEpoch()","",block),call(proof.account,"isValidSignature(bytes32,bytes)",args,block)]);
   return decode(predicted,1)[0]===address(proof.account)&&typeof code==="string"&&/^0x(?:[0-9a-f]{2})+$/.test(code)&&decode(epoch,1)[0]===word(proof.epoch)&&decode(signature,1)[0]==="1626ba7e"+"0".repeat(56);
  };
  if(!(await Promise.all([validate(f.block),latest.blockHash===f.block.blockHash?true:validate(latest)])).every(Boolean)||proof.expiresAt<=clock())return null;
  return Object.freeze({actorRef:proof.account,authorized:true,audience:config.serviceId,authorizationRef:"hzwallet:"+message.slice(2),expiresAt:proof.expiresAt,materialDigest,sourceCheckpoint:f.sourceCheckpoint});
 }
 // Credential predicate only, not unique-person or ballot-nullifier eligibility.
 async function credentialPredicate({account,profileId,credentialId,credentialType,minimumTrust}){
  if(!Number.isInteger(minimumTrust)||minimumTrust<1||minimumTrust>4)fail("INVALID_ARGUMENT");
  const p=hash(profileId),c=hash(credentialId),t=hash(credentialType),actor=address(account),a=await anchor("identity");
  const latest=await current(a);
  const validate=async block=>{
   const [profile,credential,valid,trust]=await Promise.all([call(a.ref,"profiles(bytes32)",p,block),call(a.ref,"credentials(bytes32)",c,block),call(a.ref,"credentialValid(bytes32)",c,block),call(a.ref,"credentialMeetsTrust(bytes32,uint8)",c+word(minimumTrust),block)]);
   const pr=decode(profile,7),cr=decode(credential,8);
   return pr[0]===actor&&bool(pr[6])&&cr[1]===p&&cr[2]===t&&bool(decode(valid,1)[0])&&bool(decode(trust,1)[0]);
  };
  return Object.freeze({predicateSatisfied:await validate(a.block)&&(latest.blockHash===a.block.blockHash||await validate(latest)),sourceCheckpoint:a.sourceCheckpoint,finality:"FINALIZED",revocationCheckpoint:latest.blockHash});
 }
 return Object.freeze({wallet:Object.freeze({verifyOwnerAuthorization}),identity:Object.freeze({credentialPredicate}),compute,storage});
}
