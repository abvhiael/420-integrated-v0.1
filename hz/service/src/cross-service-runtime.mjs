import {safeFetch420,boundedText420} from "./outbound.mjs";
// Source-side durable cross-service replacement journal. All canonical writes
// remain in their original domains; consumers have no authority to settle or vote.
import {createHash,createPrivateKey,sign,timingSafeEqual} from "node:crypto";
import {digest420,canonicalJson420} from "../../generate/src/schema.js";
import {createIndexerProjectionReader420} from "./indexer-projection-reader.mjs";
import {registryOptions} from "./registry.mjs";
const fail=()=>{throw Object.assign(Error("CROSS_SERVICE_UNAVAILABLE"),{status:503,code:"DEPENDENCY_UNAVAILABLE"})};
const requireThat=x=>{if(!x)fail()};
const ref=x=>typeof x==="string"&&/^[A-Za-z0-9._:-]{1,128}$/.test(x);
const hash=x=>typeof x==="string"&&/^[0-9a-f]{64}$/.test(x);
const ethHash=x=>typeof x==="string"&&/^0x[0-9a-f]{64}$/.test(x);
const decimal=x=>typeof x==="string"&&/^[1-9][0-9]{0,77}$/.test(x);
const sorted=a=>a.sort((x,y)=>x.id<y.id?-1:x.id>y.id?1:0);
const safeTime=x=>Number.isSafeInteger(x)&&x>=0;
const idFor=(kind,id,...rest)=>digest420(["420hz-event-v1",kind,id,...rest]);
const clone=x=>structuredClone(x);
const roles=["public","notifications"];
function privateFacts(state,now){
 const a=[];
 const add=(type,objectId,account,at,revision="1",relatedId=null)=>{
  requireThat(ref(objectId)&&ref(account)&&safeTime(at)&&(relatedId===null||ref(relatedId)));
  a.push({id:idFor(type,objectId,revision,account),type,objectId,account,at,relatedId});
 };
 for(const j of state.jobs.values()){
  const p=state.workspace.projects.get(j.projectId);
  if(j.privateRevoked||!p||p.ownerRef!==j.actor||p.status==="DELETED"||p.status==="ARCHIVED"&&p.archiveExpiresAt<=now)continue;
  if(["SUCCEEDED","FAILED","CANCELLED"].includes(j.state))add(j.state==="SUCCEEDED"?"GENERATION_COMPLETED":j.state==="CANCELLED"?"GENERATION_CANCELLED":"GENERATION_FAILED",j.jobId,j.actor,j.updatedAt,j.state,j.projectId);
 }
 for(const p of state.workspace.projects.values()){
  if(p.status==="DELETED"||p.status==="ARCHIVED"&&p.archiveExpiresAt<=now)continue;
  for(const t of p.takes.values())if(t.status==="COMPLETE")add("PROJECT_READY_FOR_REVIEW",p.projectId,p.ownerRef,t.createdAt,t.takeId,t.jobId);
 }
 for(const n of state.awardDomain.nominations.values()){
  if(!["SUBMITTED","ACCEPTED"].includes(n.state))continue;
  add("NOMINATION_RECEIVED",n.id,n.nominatorRef,n.submittedAt,"1",n.targetId);
  if(n.state==="ACCEPTED")add("NOMINATION_ACCEPTED",n.id,n.nominatorRef,n.submittedAt,"1",n.targetId);
 }
 return sorted(a);
}
export function recordCrossServiceFacts420(state,now=Date.now()){
 const records=state.crossService.facts,live=new Set();
 for(const fact of privateFacts(state,now)){
  live.add(fact.id);const old=records.get(fact.id);
  if(old?.active){
   // Financial reconciliation can update a terminal job's updatedAt. It must
   // never change the original lifecycle event or produce another delivery.
   requireThat(digest420({...old.fact,at:0})===digest420({...fact,at:0}));
  }else records.set(fact.id,{active:true,fact});
 }
 for(const [id,old] of records)if(old.active&&!live.has(id))records.set(id,{active:false});
 requireThat(records.size<=100000);
}
export function buildCrossServiceSnapshot420({config,state,batch,community,confirmedPrizes=new Set(),now=Date.now()}){
 requireThat(ethHash(batch.checkpoint)&&safeTime(batch.height)&&safeTime(batch.asOf)&&Array.isArray(batch.catalog)&&Array.isArray(batch.records)&&Array.isArray(batch.events));
 const catalog=[],keys=new Set(),recordings=new Map(),artists=new Set();
 for(const x of batch.catalog){
  requireThat([x.releaseId,x.recordingId,x.creatorId,x.publisherId].every(decimal)&&Number.isSafeInteger(x.position)&&x.position>=0&&safeTime(x.publishedAt)&&ethHash(x.recordingMetadataHash)&&ethHash(x.releaseMetadataHash)&&ethHash(x.source?.transactionHash)&&ethHash(x.source?.blockHash)&&safeTime(x.source.height)&&x.source.height<=batch.height&&/^(0|[1-9][0-9]*)$/.test(x.source.logIndex));
  const id=idFor("RELEASE_TRACK",x.releaseId,x.recordingId);requireThat(!keys.has(id));keys.add(id);artists.add(x.creatorId);artists.add(x.publisherId);
  const item={id,kind:"RELEASE_TRACK",releaseId:x.releaseId,recordingId:x.recordingId,creatorId:x.creatorId,publisherId:x.publisherId,position:x.position,publishedAt:x.publishedAt,recordingMetadataHash:x.recordingMetadataHash,releaseMetadataHash:x.releaseMetadataHash,disclosure:["HUMAN","AI_ASSISTED","AI_GENERATED","AI_DERIVATIVE"].includes(x.disclosure)?x.disclosure:null,source:{transactionHash:x.source.transactionHash,blockHash:x.source.blockHash,height:x.source.height,logIndex:x.source.logIndex,address:x.source.address}};
  for(const k of ["recordingTitle","artistName","releaseTitle"])if(typeof x[k]==="string"&&x[k].length>0&&x[k].length<=256)item[k]=x[k];
  catalog.push(item);if(!recordings.has(x.recordingId))recordings.set(x.recordingId,item);
 }
 const search=catalog.map(({source,...x})=>x),explorer=catalog.map(x=>({id:x.id,kind:x.kind,releaseId:x.releaseId,recordingId:x.recordingId,creatorId:x.creatorId,source:x.source}));
 const currentTarget=(type,id)=>type==="RECORDING"?recordings.has(id):type==="CREATOR_PROFILE"&&artists.has(id);
 const results=new Map();
 for(const r of state.awardDomain.results.values()){
  const category=state.awardDomain.categories.get(r.categoryId);
  if(r.state!=="FINALIZED"||!category||!ref(r.id)||!ref(r.categoryId)||!hash(r.resultCommitment)||!r.winnerTargetIds.every(x=>currentTarget(category.targetType,x)))continue;
  // Do not modify the immutable result to conceal a withdrawn winner.
  const item={id:r.id,kind:"AWARD_RESULT",categoryId:r.categoryId,seasonId:r.seasonId,ballotId:r.ballotId,resultCommitment:r.resultCommitment,winnerTargetIds:[...r.winnerTargetIds],targetType:category.targetType,finalizedAt:r.finalizedAt};
  results.set(r.id,item);search.push(item);explorer.push(item);
 }
 const prizes=[];
 for(const r of state.prizes.records.values()){
  if(!results.has(r.resultId)||!["SETTLED","ZERO_PRIZE","NO_WINNER"].includes(r.status))continue;
  if(r.status==="SETTLED"&&r.totalMinor>0&&!confirmedPrizes.has(r.id))continue;
  prizes.push({id:r.id,kind:"PRIZE",resultId:r.resultId,resultCommitment:r.resultCommitment,sourceKind:r.sourceKind,currency:r.currency,totalMinor:r.totalMinor,settledMinor:r.settledMinor,status:r.status});
 }
 const activities=[];
 for(const x of community?.activity??[]){
  if(!ref(x.sourceId)||!Number.isSafeInteger(x.sourceRevision)||x.recordingId&&!recordings.has(x.recordingId)||x.creatorId&&!artists.has(x.creatorId))continue;
  // Follow identity is a private account pair. Publish only the public
  // activity aggregate and explicitly public share/playlist identifiers.
  if(x.type==="SHARE"||x.type==="PLAYLIST")activities.push({id:x.sourceId,kind:x.type,revision:x.sourceRevision,...(x.recordingId?{recordingId:x.recordingId}:{})});
 }
 const qualified=new Set();
 for(const e of batch.events){
  requireThat(e.checkpoint===batch.checkpoint&&e.public===true&&e.signal==="QUALIFIED_PLAY"&&recordings.has(e.recordingId)&&!qualified.has(e.id));qualified.add(e.id);
 }
 const charts=[...state.charts.events.entries()].filter(([k,v])=>k.startsWith("canonical-chart-snapshot:")&&state.charts.events.get("canonical-chart-input:"+v.inputCommitment)?.checkpoint===batch.checkpoint).map(([,v])=>({id:v.snapshotId,kind:"CHART",family:v.family,window:v.window,windowEnd:v.windowEnd,resultCommitment:v.resultCommitment}));
 const analytics={catalog:{releases:new Set(catalog.map(x=>x.releaseId)).size,recordings:recordings.size,creators:artists.size},playback:{qualifiedPlays:qualified.size},community:{publicActivities:activities.length},awards:{finalizedResults:results.size,prizes:prizes.length}};
 const notifications=sorted([...state.crossService.facts.values()].filter(x=>x.active).map(x=>clone(x.fact)));
 return {schemaVersion:1,chainId:config.chainId,networkId:config.networkId,serviceId:config.serviceId,checkpoint:{height:batch.height,hash:batch.checkpoint,asOf:batch.asOf},canonicalAuthority:false,views:{public:{catalog:sorted(catalog),search:sorted(search),analytics,explorer:sorted([...explorer,...charts,...prizes]),activities:sorted(activities)},notifications},builtAt:now};
}
export function stageCrossServiceSnapshot420(state,snapshot,runtimeRevision){
 const s=state.crossService,previous=s.snapshots.get("current"),material={...snapshot};delete material.builtAt;
 const commitment=digest420(material);
 if(previous?.commitment===commitment){const refreshed={...previous,builtAt:snapshot.builtAt,runtimeRevision};s.snapshots.set("current",refreshed);return refreshed}
 const sequence=(BigInt(previous?.sequence??"0")+1n).toString(),next={...clone(snapshot),sequence,commitment,runtimeRevision};
 s.snapshots.set("current",next);
 next.roleVersions={};
 for(const role of roles){
  const roleCommitment=digest420([role,snapshot.chainId,snapshot.networkId,snapshot.serviceId,snapshot.checkpoint,snapshot.views[role]]);
  const old=previous?.roleVersions?.[role];
  const v={sequence:old?.commitment===roleCommitment?old.sequence:(BigInt(old?.sequence??"0")+1n).toString(),commitment:roleCommitment};
  next.roleVersions[role]=v;
  if(old?.commitment!==roleCommitment)s.deliveries.set(role,{...v,status:"PENDING"});
 }
 return next;
}
export function signCrossServiceView420(snapshot,role,privateKey,now=Date.now()){
 requireThat(roles.includes(role)&&snapshot&&safeTime(now));
 const body={schemaVersion:1,role,chainId:snapshot.chainId,networkId:snapshot.networkId,serviceId:snapshot.serviceId,checkpoint:snapshot.checkpoint,sequence:snapshot.roleVersions[role].sequence,snapshotCommitment:snapshot.roleVersions[role].commitment,canonicalAuthority:false,issuedAt:now,expiresAt:now+60000,data:snapshot.views[role]};
 const payload=Buffer.from(canonicalJson420(body));
 requireThat(payload.length<=8*1024*1024);
 return {payload:payload.toString("base64url"),signature:sign(null,payload,privateKey).toString("base64url")};
}
export function readCrossServiceConfig420(config,env){
 const rpc=registryOptions(config,env),indexer=createIndexerProjectionReader420({origin:env.HZ_INDEXER_ORIGIN,chainId:config.chainId,genesisHash:rpc.genesisHash});
 let privateKey,sinks;try{privateKey=createPrivateKey(env.HZ_PROJECTION_SIGNING_KEY_PEM);sinks=JSON.parse(env.HZ_PROJECTION_SINKS_JSON)}catch{fail()}
 requireThat(privateKey.asymmetricKeyType==="ed25519"&&sinks&&Object.keys(sinks).length===roles.length);
 for(const role of roles){
  const s=sinks[role];let u;try{u=new URL(s?.origin)}catch{fail()}
  requireThat(u.protocol==="https:"&&u.origin===s.origin&&!u.username&&!u.password&&typeof s.credential==="string"&&/^[A-Za-z0-9_-]{43,128}$/.test(s.credential));
 }
 requireThat(sinks.public.credential!==sinks.notifications.credential);
 const sourceCredential=env.HZ_PROJECTION_READ_CREDENTIAL;
 requireThat(typeof sourceCredential==="string"&&/^[A-Za-z0-9_-]{43,128}$/.test(sourceCredential)&&roles.every(r=>sinks[r].credential!==sourceCredential));
 const notificationCredential=env.HZ_NOTIFICATION_SOURCE_READ_CREDENTIAL,inboxCredential=sinks.notifications.readCredential;
 requireThat([sourceCredential,notificationCredential,inboxCredential,...roles.map(r=>sinks[r].credential)].every(s=>typeof s==="string"&&/^[A-Za-z0-9_-]{43,128}$/.test(s))&&new Set([sourceCredential,notificationCredential,inboxCredential,...roles.map(r=>sinks[r].credential)]).size===5);
 const authorized=(role,header)=>roles.includes(role)&&typeof header==="string"&&timingSafeEqual(createHash("sha256").update(header).digest(),createHash("sha256").update("Bearer "+(role==="public"?sourceCredential:notificationCredential)).digest());
 async function readInbox(account){
  requireThat(ref(account));
  const url=sinks.notifications.origin+"/internal/420hz/projection/inbox?account="+encodeURIComponent(account);
  const res=await safeFetch420(url,{headers:{Authorization:"Bearer "+inboxCredential},redirect:"error",signal:AbortSignal.timeout(10000)});
  if(!res.ok)fail();const raw=await boundedText420(res,8*1024*1024);
  const body=JSON.parse(raw);requireThat(body?.role==="notifications"&&Array.isArray(body.data)&&body.data.every(n=>n.account===account));return body;
 }
 async function deliver(snapshot,role){
  const body=signCrossServiceView420(snapshot,role,privateKey),target=sinks[role];
  const res=await safeFetch420(target.origin+"/internal/420hz/projection",{method:"POST",headers:{"Content-Type":"application/json",Authorization:"Bearer "+target.credential},body:JSON.stringify(body),redirect:"error",signal:AbortSignal.timeout(10000)});
  if(!res.ok)fail();const raw=await boundedText420(res,4096);
  const ack=JSON.parse(raw);
  requireThat(ack.role===role&&ack.sequence===snapshot.roleVersions[role].sequence&&ack.snapshotCommitment===snapshot.roleVersions[role].commitment&&ack.accepted===true);
  return ack;
 }
 // Revalidate the exact previously qualified native receipt checkpoint using
 // the current canonical RPC and independent Indexer before projecting it.
 let serial=0;
 async function rpcRead(method,params){
  const id=++serial,res=await safeFetch420(rpc.url,{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({jsonrpc:"2.0",id,method,params}),redirect:"error",signal:AbortSignal.timeout(5000)});
  requireThat(res.ok);const raw=await boundedText420(res,8*1024*1024);const x=JSON.parse(raw);requireThat(x.id===id&&!x.error&&Object.hasOwn(x,"result"));return x.result;
 }
 async function verifyPrizeReceipt(receipt){
  requireThat(ethHash(receipt?.transactionHash)&&ethHash(receipt.sourceCheckpoint));
  const [claimed,tip,tx]=await Promise.all([rpcRead("eth_getBlockByHash",[receipt.sourceCheckpoint,false]),rpcRead("eth_getBlockByNumber",["finalized",false]),rpcRead("eth_getTransactionReceipt",[receipt.transactionHash])]);
  if(!claimed||!tx)return false;
  const [canonical,txBlock]=await Promise.all([rpcRead("eth_getBlockByNumber",[claimed.number,false]),rpcRead("eth_getBlockByNumber",[tx.blockNumber,false])]);
  if(canonical?.hash!==receipt.sourceCheckpoint||txBlock?.hash!==tx.blockHash||tx.status!=="0x1"||BigInt(tx.blockNumber)>BigInt(claimed.number)||BigInt(claimed.number)>BigInt(tip.number))return false;
  return indexer.verifyPrizeReceipt(receipt);
 }
 return Object.freeze({indexer,privateKey,authorized,deliver,verifyPrizeReceipt,readInbox});
}
