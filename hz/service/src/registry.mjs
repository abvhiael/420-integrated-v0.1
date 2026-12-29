import {safeFetch420,boundedText420} from "./outbound.mjs";
import {dependencyIds} from "./config.mjs";
import {readFile} from "node:fs/promises";
const predeploy=JSON.parse(await readFile(new URL("../../../contracts/config/predeploy/ProtocolRegistry-predeploy-state.json",import.meta.url),"utf8"));
export const canonicalRegistryAnchor=Object.freeze({address:predeploy.address,codeHash:predeploy.runtimeCodeHash});
const RC=[0x1n,0x8082n,0x800000000000808an,0x8000000080008000n,0x808bn,0x80000001n,0x8000000080008081n,0x8000000000008009n,0x8an,0x88n,0x80008009n,0x8000000an,0x8000808bn,0x800000000000008bn,0x8000000000008089n,0x8000000000008003n,0x8000000000008002n,0x8000000000000080n,0x800an,0x800000008000000an,0x8000000080008081n,0x8000000000008080n,0x80000001n,0x8000000080008008n];
const ROT=[[0,36,3,41,18],[1,44,10,45,2],[62,6,43,15,61],[28,55,25,21,56],[27,20,39,8,14]];
const mask=(1n<<64n)-1n;
const rot=(v,n)=>((v<<BigInt(n))|(v>>BigInt(64-n)))&mask;
export function keccak256(bytes){
 const input=Buffer.alloc(Math.ceil((bytes.length+1)/136)*136);Buffer.from(bytes).copy(input);input[bytes.length]=1;input[input.length-1]|=128;
 const a=Array(25).fill(0n);
 for(let off=0;off<input.length;off+=136){
  for(let i=0;i<17;i++)a[i]^=input.readBigUInt64LE(off+8*i);
  for(const rc of RC){
   const c=Array.from({length:5},(_,x)=>a[x]^a[x+5]^a[x+10]^a[x+15]^a[x+20]),b=Array(25).fill(0n);
   for(let x=0;x<5;x++)for(let y=0;y<5;y++){a[x+5*y]^=c[(x+4)%5]^rot(c[(x+1)%5],1);b[y+5*((2*x+3*y)%5)]=rot(a[x+5*y],ROT[x][y]);}
   for(let x=0;x<5;x++)for(let y=0;y<5;y++)a[x+5*y]=b[x+5*y]^((~b[(x+1)%5+5*y])&b[(x+2)%5+5*y]);
   a[0]^=rc;
  }
 }
 const out=Buffer.alloc(32);for(let i=0;i<4;i++)out.writeBigUInt64LE(a[i],8*i);return "0x"+out.toString("hex");
}
const hashText=s=>keccak256(Buffer.from(s,"utf8"));
const selector=s=>hashText(s).slice(0,10);
const roleIds=Object.freeze(Object.fromEntries(Object.values(dependencyIds).map(id=>[id,hashText(id)])));
const fail=()=>{throw Error("REGISTRY_AUTHORITY_UNVERIFIED")};
const hex=(s,n)=>typeof s==="string"&&new RegExp("^0x[0-9a-f]{"+n+"}$").test(s)&&!/^0x0+$/.test(s);
const word=n=>BigInt(n).toString(16).padStart(64,"0");
function words(s,n){if(typeof s!=="string"||!new RegExp("^0x[0-9a-f]{"+64*n+"}$").test(s))fail();return s.slice(2).match(/.{64}/g)}
const quantity=s=>{if(typeof s!=="string"||!/^0x(?:0|[1-9a-f][0-9a-f]*)$/.test(s))fail();return BigInt(s)};
export function registryOptions(config,env){
 let u;try{u=new URL(env.HZ_RPC_URL)}catch{fail()}
 if(u.protocol!=="https:"||u.username||u.password||u.hash||u.search)fail();
 const genesisHash=env.HZ_GENESIS_HASH,registryCodeHash=env.HZ_REGISTRY_CODE_HASH,serviceRef=env.HZ_SERVICE_REF,descriptorHash=env.HZ_SERVICE_DESCRIPTOR_HASH;
 if(config.registry!==canonicalRegistryAnchor.address||registryCodeHash!==canonicalRegistryAnchor.codeHash||!hex(descriptorHash,64))fail();
 if(!hex(genesisHash,64)||!hex(registryCodeHash,64)||!hex(serviceRef,40))fail();
 if(Object.values(config.dependencies).some(b=>!hex(b.ref,40)||b.version>0xffffffff))fail();
 if(config.dependencies.protocolRegistry.ref!==config.registry)fail();
 return Object.freeze({url:u.href,genesisHash,registryCodeHash,serviceRef,descriptorHash});
}
// Operator-qualified RPC is a trust boundary, not a trustless light client.
export function createRegistry420(config,options,{fetcher=safeFetch420}={}){
 let seq=0,snapshotPending=null;
 async function rpc(method,params){
  const id=++seq;
  const res=await fetcher(options.url,{method:"POST",redirect:"error",headers:{"Content-Type":"application/json"},body:JSON.stringify({jsonrpc:"2.0",id,method,params}),signal:AbortSignal.timeout(3500)});
  if(!res.ok)fail();
  const raw=await boundedText420(res,4*1024*1024);
  let obj;try{obj=JSON.parse(raw)}catch{fail()}
  if(obj?.jsonrpc!=="2.0"||obj.id!==id||obj.error||!Object.hasOwn(obj,"result"))fail();
  return obj.result;
 }
 async function codeHash(addr,block){
  const code=await rpc("eth_getCode",[addr,block]);
  if(typeof code!=="string"||!/^0x(?:[0-9a-f]{2})+$/.test(code))fail();
  return keccak256(Buffer.from(code.slice(2),"hex"));
 }
 async function snapshot(){
  if(!snapshotPending)snapshotPending=(async()=>{
   const [chain,genesis,tip]=await Promise.all([rpc("eth_chainId",[]),rpc("eth_getBlockByNumber",["0x0",false]),rpc("eth_getBlockByNumber",["finalized",false])]);
   if(quantity(chain)!==BigInt(config.chainId)||genesis?.number!=="0x0"||genesis?.hash!==options.genesisHash||!hex(tip?.hash,64)||quantity(tip?.number)===0n)fail();
   const block={blockHash:tip.hash,requireCanonical:true};
   if(await codeHash(config.registry,block)!==options.registryCodeHash)fail();
   return block;
  })().finally(()=>{snapshotPending=null});
  return snapshotPending;
 }
 const call=(signature,args,block)=>rpc("eth_call",[{to:config.registry,data:selector(signature)+args},block]);
 return Object.freeze({async resolve(request){
  if(request.registry!==config.registry||request.chainId!==config.chainId||request.networkId!==config.networkId)fail();
  const self=request.id===config.serviceId;
  const canonicalId=self?config.serviceId:roleIds[request.id];
  const expected=self?{ref:options.serviceRef,version:1,commitment:config.commitment}:Object.values(config.dependencies).find(b=>b.id===request.id);
  if(!canonicalId||!expected||request.version!==expected.version||request.commitment!==expected.commitment||(!self&&request.ref!==expected.ref))fail();
  const block=await snapshot(),arg=canonicalId.slice(2);
  const [service,profile,approved]=await Promise.all([
   call("getService(bytes32)",arg,block),
   call("getRegistrationProfile(bytes32,uint32)",arg+word(expected.version),block),
   call(self?"approvedServiceIds(bytes32)":"isGenesisCanonicalServiceId(bytes32)",arg,block)
  ]);
  const [addr,registeredCode,metadata,version,activated,active]=words(service,6);
  const [type,manifest,root,iface]=words(profile,4);
  if(words(approved,1)[0]!==word(1)||!/^0{24}[0-9a-f]{40}$/.test(addr)||"0x"+addr.slice(24)!==expected.ref||!hex("0x"+registeredCode,64)||BigInt("0x"+version)!==BigInt(expected.version)||BigInt("0x"+activated)===0n||active!==word(1)||BigInt("0x"+type)<1n||BigInt("0x"+type)>6n||!hex("0x"+manifest,64)||"0x"+iface!==expected.commitment)fail();
  if(self){
   const [genesisId,descriptor]=await Promise.all([call("isGenesisCanonicalServiceId(bytes32)",arg,block),call("serviceDescriptorHash(bytes32)",arg,block)]);
   if(words(genesisId,1)[0]!==word(0)||"0x"+words(descriptor,1)[0]!==options.descriptorHash)fail();
  }
  if(await codeHash(expected.ref,block)!=="0x"+registeredCode)fail();
  return Object.freeze({id:request.id,ref:expected.ref,commitment:expected.commitment,version:expected.version,active:true,chainId:config.chainId,networkId:config.networkId,sourceCheckpoint:block.blockHash,manifestHash:"0x"+manifest,runtimeCodeHash:"0x"+registeredCode});
 }});
}
export function bindProductionRegistry(config,bindings,env){
 if(!config.production)return bindings;
 return Object.freeze({...bindings,registry:createRegistry420(config,registryOptions(config,env))});
}
