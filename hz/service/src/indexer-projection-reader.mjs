import {safeFetch420,boundedText420} from "./outbound.mjs";
// 420Indexer independently corroborates finalized Creative RPC reads.
const fail=()=>{throw Object.assign(Error("INDEXER_PROJECTION_MISMATCH"),{status:503,code:"DEPENDENCY_UNAVAILABLE"})};
const hash=x=>typeof x==="string"&&/^0x[0-9a-f]{64}$/.test(x);
const height=x=>Number.isSafeInteger(x)&&x>=0;
export function createIndexerProjectionReader420({origin,chainId,genesisHash,fetcher=null,allowLoopback=false}){
 let u;try{u=new URL(origin)}catch{fail()}
 if((u.protocol!=="https:"&&!(allowLoopback&&u.protocol==="http:"&&u.hostname==="127.0.0.1"))||u.origin!==origin||u.username||u.password||!height(chainId)||chainId===0||!hash(genesisHash))fail();
 fetcher??=allowLoopback&&u.protocol==="http:"?fetch:safeFetch420;
 async function get(path){
  const r=await fetcher(origin+path,{headers:{Accept:"application/json"},redirect:"error",signal:AbortSignal.timeout(5000)});
  if(!r.ok||!r.headers.get("content-type")?.includes("application/json"))fail();
  let n=0,parts=[];for await(const b of r.body){n+=b.length;if(n>8*1024*1024)fail();parts.push(b)}
  return JSON.parse(Buffer.concat(parts).toString("utf8"));
 }
 function blockOK(b,n,h){if(b?.chainId!==chainId||b.number!==n||b.hash!==h||b.finality!=="FINALIZED")fail()}
 async function checkpoint(cp){
  if(!height(cp?.height)||!hash(cp.hash))fail();
  const [status,g,b]=await Promise.all([get("/v1/health"),get("/v1/blocks/0"),get("/v1/blocks/"+cp.height)]);
  if(status?.canonicalAuthority!==false||status.health?.chainId!==chainId||status.health.state!=="HEALTHY"||!height(status.health.finalizedHeight)||status.health.finalizedHeight<cp.height||g?.chainId!==chainId||g.number!==0||g.hash!==genesisHash)fail();
  blockOK(b,cp.height,cp.hash);return true;
 }
 function batch(){
  const blocks=new Map();
  return {checkpoint,async log(l){
   if(!height(l.height)||!hash(l.blockHash)||!hash(l.transactionHash)||!/^(0|[1-9][0-9]*)$/.test(l.index))fail();
   if(!blocks.has(l.height))blocks.set(l.height,Promise.all([get("/v1/blocks/"+l.height),get("/v1/blocks/"+l.height+"/logs")]));
   const [[b,logs],receipt]=await Promise.all([blocks.get(l.height),get("/v1/receipts/"+l.transactionHash)]);
   blockOK(b,l.height,l.blockHash);
   const rc=receipt?.data;if(receipt?.canonicalAuthority!==false||rc?.chainId!==chainId||rc.blockNumber!==l.height||rc.blockHash!==l.blockHash||rc.transactionHash!==l.transactionHash||rc.status!==1||logs?.canonicalAuthority!==false||!Array.isArray(logs.data))fail();
   const matches=logs.data.filter(x=>x.chainId===chainId&&x.blockNumber===l.height&&x.blockHash===l.blockHash&&x.transactionHash===l.transactionHash&&String(x.logIndex)===l.index&&x.address===l.address&&x.data===l.data&&JSON.stringify(x.topics)===JSON.stringify(l.topics));
   if(matches.length!==1)fail();return true;
  }};
 }
 async function verifyPrizeReceipt({transactionHash,sourceCheckpoint}){
  if(!hash(transactionHash)||!hash(sourceCheckpoint))fail();
  const r=await get("/v1/receipts/"+transactionHash),x=r?.data;
  if(r?.canonicalAuthority!==false||x?.chainId!==chainId||x.transactionHash!==transactionHash||x.status!==1||!height(x.blockNumber)||!hash(x.blockHash))fail();
  await checkpoint({height:x.blockNumber,hash:x.blockHash});return true;
 }
 return Object.freeze({checkpoint,batch,verifyPrizeReceipt});
}
