import {validatePcmWave420} from "../../generate/src/media-safety.js";
// Durable, monotonic publication journal. Every native transaction is signed
// separately and its exact bytes are persisted before submission. A missing
// receipt is never permission to register the same asset a second time.
import {createHash} from "node:crypto";
import {digest420,canonicalJson420} from "../../generate/src/schema.js";
import {provenanceFromSucceededJob420,finalizeGenerationProvenance420} from "../../generate/src/provenance.js";
import {PUBLICATION_STAGES_420} from "../../generate/src/register-publish.js";
import {word420 as W,hash420 as K,hashWord420 as H,addressWord420 as A,isHash420,isAddress420,verifySignedPublication420} from "./creative-publication-reader.mjs";
const fail=(status=503,code="CREATIVE_PUBLICATION_UNVERIFIED")=>{throw Object.assign(Error(code),{status,code})};
const need=(o,k)=>{if(typeof o?.[k]!=="function")fail();return o[k].bind(o)};
const clone=structuredClone,zero="0x"+"0".repeat(64),hash=v=>"0x"+digest420(v);
const commitment=v=>{if(typeof v!=="string"||!(/^(?:0x|sha256:)?[0-9a-f]{64}$/.test(v)))fail(400,"INVALID_ARGUMENT");const h="0x"+v.replace(/^(0x|sha256:)/,"");if(h===zero)fail(400,"INVALID_ARGUMENT");return h};
const id=v=>{if(typeof v!=="string"||!/^[1-9][0-9]{0,76}$/.test(v))fail(400,"INVALID_ARGUMENT");W(v);return v};
const u32=v=>{if(!Number.isSafeInteger(v)||v<1||v>0xffffffff)fail(400,"INVALID_ARGUMENT");return v};
const exact=(x,keys)=>x&&typeof x==="object"&&!Array.isArray(x)&&Object.keys(x).every(k=>keys.includes(k));
const array=(v,max)=>{if(!Array.isArray(v)||!v.length||v.length>max)fail(400,"INVALID_ARGUMENT");return v};
const profileRef=v=>v==="SELF"?v:id(v);
function credits(v){return array(v,32).map(c=>{if(!exact(c,["profileRef","roleSchemaVersion","roleCode"]))fail(400,"INVALID_ARGUMENT");return {profileRef:profileRef(c.profileRef),roleSchemaVersion:u32(c.roleSchemaVersion??1),roleCode:u32(c.roleCode)}})}
function splits(v){const out=array(v,64).map(c=>{if(!exact(c,["profileRef","bps"])||!Number.isInteger(c.bps)||c.bps<1||c.bps>10000)fail(400,"INVALID_ARGUMENT");return {profileRef:profileRef(c.profileRef),bps:c.bps}});if(new Set(out.map(x=>x.profileRef)).size!==out.length||out.reduce((a,b)=>a+b.bps,0)!==10000||!out.some(x=>x.profileRef==="SELF"))fail(400,"INVALID_ARGUMENT");return out}
function metadata(m){
 if(!exact(m,["existingCreatorId","creatorMetadataHash","compositionHash","workMetadataHash","recordingMetadataHash","artworkHash","title","recordingClass","workCredits","workRightsSplit","recordingCredits","recordingRightsSplit","royaltyScheduleVersion","declarationCommitment"])||m.recordingClass!==undefined&&m.recordingClass!=="ORIGINAL"||typeof m.title!=="string"||!m.title.trim()||m.title.length>256)fail(400,"INVALID_ARGUMENT");
 const n={title:m.title.trim(),existingCreatorId:m.existingCreatorId==null?null:id(m.existingCreatorId),creatorMetadataHash:commitment(m.creatorMetadataHash),compositionHash:commitment(m.compositionHash),workMetadataHash:commitment(m.workMetadataHash),recordingMetadataHash:commitment(m.recordingMetadataHash),artworkHash:commitment(m.artworkHash),royaltyScheduleVersion:u32(m.royaltyScheduleVersion),declarationCommitment:commitment(m.declarationCommitment),workCredits:credits(m.workCredits),workRightsSplit:splits(m.workRightsSplit),recordingCredits:credits(m.recordingCredits),recordingRightsSplit:splits(m.recordingRightsSplit)};
 for(const list of [n.workCredits,n.recordingCredits])if(new Set(list.map(x=>digest420(x))).size!==list.length)fail(400,"INVALID_ARGUMENT");return n;
}
const rawId=t=>{const x=BigInt(t);if(x<=0n)fail();return x.toString()};
const assetKey=(t,i)=>K(Buffer.from(W(t)+W(i),"hex"));
const evt=(signature,topics,data)=>({signature,topics,data});
const spec=(key,module,signature,args,event,actorRef,stage=null,ref=null)=>({key,module,signature,args,event,actorRef,stage,ref});
const sourceHash=b=>"0x"+createHash("sha256").update(b).digest("hex");
const same=(a,b)=>digest420(a)===digest420(b);
const arrWords=a=>W(a.length)+a.map(W).join("");
function splitArgs(type,asset,holders){
 const a=arrWords(holders.map(x=>x.profileId)),b=arrWords(holders.map(x=>x.bps));
 return W(type)+W(asset)+W(128)+W(128+a.length/2)+a+b;
}
function splitHash(type,asset,holders){
 const a=arrWords(holders.map(x=>x.profileId)),b=arrWords(holders.map(x=>x.bps));
 return K(Buffer.from(H(assetKey(type,asset))+W(128)+W(128+a.length/2)+W(1)+a+b,"hex"));
}
function result(a){return {requestId:a.requestId,status:a.status,refs:clone(a.refs),completedStages:[...a.completedStages],pendingStage:a.pending?.intent.key??null,error:a.error??null}}
function addStage(a,s){if(s&&!a.completedStages.includes(s)){if(PUBLICATION_STAGES_420[a.completedStages.length]!==s)fail();a.completedStages.push(s)}}
function creditRef(s){return s.key+":credit"}
function fillRefs(a,s,receipt){
 const r=s.ref;if(r){const value=r.kind==="hash"?receipt.topics[r.topic]:rawId(receipt.topics[r.topic]);if(!value||r.kind==="hash"&&!isHash420(value))fail();a.refs[r.name]=value}
 if(s.key.endsWith(":split:finalize"))a.refs[s.key.startsWith("work")?"workRightsVersion":"recordingRightsVersion"]=rawId("0x"+receipt.data[0]);
 if(s.key==="release:publish")a.refs.publishedAt=Number(BigInt("0x"+receipt.data[0]))*1000;
 addStage(a,s.stage);
}
function validatePlan(p,a,config){
 const o=p?.object;if(!p||p.requestId!==a.requestId||p.actorRef!==a.actorRef||p.projectId!==a.projectId||p.masterHash!==a.masterHash||p.bytes!==a.bytes||p.chainId!==config.chainId||p.networkId!==config.networkId||p.visibility!=="PUBLIC"||!o||!isHash420(o.object_id)||!isHash420(o.manifest_id)||!isHash420(o.commitment_id)||o.shard_index!==0||o.shard_root!==a.masterHash.slice(2)||o.size_bytes!==a.bytes||p.locatorHash!==hash(o)||!isHash420(p.providerKey)||p.providerKey===zero||!isHash420(p.technicalMetadataHash)||p.technicalMetadataHash===zero||!Number.isSafeInteger(p.durationMs)||p.durationMs!==a.durationMs)fail();
}
function mediaCommitment(p,a){return hash({schemaVersion:1,recordingMaster:a.masterHash,bytes:a.bytes,durationMs:a.durationMs,technicalMetadataHash:p.technicalMetadataHash,locatorHash:p.locatorHash,providerKey:p.providerKey,provenanceCommitment:a.provenanceCommitment})}
function pubMetadata(a){if(!isHash420(a.publicDocument?.integrity))fail();return a.publicDocument.integrity}
function normalizedHolders(a,list){const out=list.map(h=>({profileId:h.profileRef==="SELF"?a.refs.creatorId:h.profileRef,bps:h.bps}));if(new Set(out.map(x=>x.profileId)).size!==out.length)fail(400,"INVALID_ARGUMENT");return out}
async function next(a,reader){
 const done=new Set(a.steps.map(s=>s.key)),r=a.refs,m=a.metadata,actor=a.actorRef;
 if(!done.has("profile")){
  if(m.existingCreatorId){const p=await reader.profile(m.existingCreatorId);if(p.account!==actor)fail(403,"FORBIDDEN");r.creatorId=m.existingCreatorId;a.steps.push({key:"profile",existing:true});addStage(a,"PROFILE_READY");return null}
  return spec("profile","profiles","createProfile(uint8,bytes32)",W(1)+H(m.creatorMetadataHash),evt("CreatorProfileCreated(uint256,address,bytes32)",[null,A(actor)],[H(m.creatorMetadataHash)]),actor,"PROFILE_READY",{name:"creatorId",topic:0});
 }
 if(!r.creatorId||!isAddress420(actor)||(await reader.profile(r.creatorId)).account!==actor)fail(403,"FORBIDDEN");
 const rightsSteps=async(prefix,type,asset,creditsList,holdersList)=>{
  for(const [i,c] of creditsList.entries()){
   const profile=c.profileRef==="SELF"?r.creatorId:c.profileRef,holder=await reader.profile(profile),key=prefix+":credit:"+i,credit=r[creditRef({key})];
   if(!done.has(key))return spec(key,"contributors","proposeCredit(uint8,uint256,uint256,uint32,uint32)",W(type)+W(asset)+W(profile)+W(c.roleSchemaVersion)+W(c.roleCode),evt("CreditProposed(bytes32,uint8,uint256,uint256,uint32,uint32)",[null,W(type),W(asset)],[W(profile),W(c.roleSchemaVersion),W(c.roleCode)]),actor,null,{name:creditRef({key}),topic:0,kind:"hash"});
   if(!done.has(key+":accept"))return spec(key+":accept","contributors","acceptCredit(bytes32)",H(credit),evt("CreditAccepted(bytes32,uint256)",[H(credit),W(profile)],[]),holder.account);
  }
  const holders=normalizedHolders(a,holdersList),ak=assetKey(type,asset),sh=splitHash(type,asset,holders);
  if(!done.has(prefix+":split"))return spec(prefix+":split","rights","proposeInitialSplit(uint8,uint256,uint256[],uint16[])",splitArgs(type,asset,holders),evt("SplitProposed(bytes32,bytes32,uint32)",[H(ak),H(sh)],[W(1)]),actor);
  for(const [i,h] of holders.entries()){
   const key=prefix+":split:accept:"+i,holder=await reader.profile(h.profileId);
   if(!done.has(key))return spec(key,"rights","acceptInitialShare(uint8,uint256)",W(type)+W(asset),evt("RightsShareAccepted(bytes32,bytes32,uint256,uint16)",[H(ak),H(sh),W(h.profileId)],[W(h.bps)]),holder.account);
  }
  if(!done.has(prefix+":split:finalize"))return spec(prefix+":split:finalize","rights","finalizeInitialSplit(uint8,uint256)",W(type)+W(asset),evt("SplitFinalized(bytes32,bytes32,uint32)",[H(ak),H(sh)],[W(1)]),actor,prefix==="work"?"WORK_RIGHTS_FINALIZED":"RECORDING_RIGHTS_FINALIZED");
  return null;
 };
 if(!done.has("work"))return spec("work","works","registerWork(uint256,uint256,bytes32,bytes32,bytes32,uint8,uint8)",W(r.creatorId)+W(0)+H(m.compositionHash)+H(m.workMetadataHash)+H(a.provenanceCommitment)+W(0)+W(0),evt("WorkRegistered(uint256,uint256,uint32,uint256)",[null,null],[W(1),W(r.creatorId)]),actor,"WORK_REGISTERED",{name:"workId",topic:0});
 const ws=await rightsSteps("work",1,r.workId,m.workCredits,m.workRightsSplit);if(ws)return ws;
 if(!done.has("work:activate"))return spec("work:activate","works","activateWork(uint256)",W(r.workId),evt("WorkActivated(uint256)",[W(r.workId)],[]),actor,"WORK_ACTIVE");
 if(!done.has("recording"))return spec("recording","recordings","registerRecording((uint256,uint256,uint256,uint256,uint8,bytes32,bytes32,bytes32,bytes32,bytes32,uint8,uint8,uint32,uint32))",W(r.creatorId)+W(r.workId)+W(0)+W(0)+W(0)+H(a.masterHash)+H(m.recordingMetadataHash)+H(a.provenanceCommitment)+H(a.mediaManifestHash)+H(zero)+W(0)+W(0)+W(m.royaltyScheduleVersion)+W(0),evt("RecordingRegistered(uint256,uint256,uint8,uint256)",[null,W(r.workId)],[W(0),W(r.creatorId)]),actor,"RECORDING_REGISTERED",{name:"recordingId",topic:0});
 const rs=await rightsSteps("recording",2,r.recordingId,m.recordingCredits,m.recordingRightsSplit);if(rs)return rs;
 if(!done.has("recording:activate"))return spec("recording:activate","recordings","activateRecording(uint256,uint256)",W(r.recordingId)+W(0),evt("RecordingActivated(uint256,uint32,uint32)",[W(r.recordingId)],[W(m.royaltyScheduleVersion),W(0)]),actor,"RECORDING_ACTIVE");
 if(!a.placement)return null;
 const p=a.mediaPlan;
 if(!done.has("media"))return spec("media","manifests","publishMediaManifest(uint256,bytes32,bytes32,bytes32,bytes32,bytes32,uint64)",W(r.recordingId)+H(a.mediaManifestHash)+H(a.masterHash)+H(p.technicalMetadataHash)+H(p.locatorHash)+H(a.provenanceCommitment)+W(a.durationMs),evt("MediaManifestPublished(uint256,uint256,uint64,bytes32,bytes32,bytes32,bytes32,bytes32,uint64)",[W(r.recordingId),W(r.creatorId),W(1)],[H(a.mediaManifestHash),H(a.masterHash),H(p.technicalMetadataHash),H(p.locatorHash),H(a.provenanceCommitment),W(a.durationMs)]),actor);
 if(!done.has("source"))return spec("source","sources","addSource(uint256,bytes32,bytes32,bytes32,bytes32,uint32)",W(r.recordingId)+H(p.providerKey)+H(p.locatorHash)+H(a.masterHash)+H(a.masterHash)+W(0),evt("StorageSourceAdded(uint256,uint64,bytes32,bytes32,bytes32,bytes32,uint32)",[W(r.recordingId),null,H(p.providerKey)],[H(p.locatorHash),H(a.masterHash),H(a.masterHash),W(0)]),actor,"MEDIA_PUBLISHED",{name:"storageSourceId",topic:1});
 if(!a.publishedProvenance){
  a.publishedProvenance=finalizeGenerationProvenance420(a.provenance,{creatorProfileId:r.creatorId,workId:r.workId,recordingId:r.recordingId,creativeProvenanceCommitment:a.provenanceCommitment,authorizationManifestCommitment:"authorization:none",publishedAt:Math.max(a.createdAt,a.provenance.createdAt)});
  r.publishedProvenanceCommitment=a.publishedProvenance.publication.publishedProvenanceCommitment;r.mediaManifestHash=a.mediaManifestHash;r.storageSourceIds=[r.storageSourceId];addStage(a,"PROVENANCE_FINALIZED");return null;
 }
 if(!a.publicDocument)return null;
 if(!done.has("release"))return spec("release","catalog","createRelease(uint256,uint8,bytes32,bytes32)",W(r.creatorId)+W(0)+H(pubMetadata(a))+H(m.artworkHash),evt("ReleaseCreated(uint256,uint256,uint8,bytes32,bytes32,uint64)",[null,W(r.creatorId)],[W(0),H(pubMetadata(a)),H(m.artworkHash),null]),actor,null,{name:"releaseId",topic:0});
 if(!done.has("release:track"))return spec("release:track","catalog","addTrack(uint256,uint256)",W(r.releaseId)+W(r.recordingId),evt("ReleaseTrackAdded(uint256,uint256,uint256)",[W(r.releaseId),W(r.recordingId)],[W(0)]),actor,"RELEASE_DRAFT");
 if(!done.has("release:publish"))return spec("release:publish","catalog","publishRelease(uint256)",W(r.releaseId),evt("ReleasePublished(uint256,uint64)",[W(r.releaseId)],[null]),actor,"RELEASE_PUBLISHED");
 return null;
}
async function verifyState(a,reader,{published=false}={}){
 const r=a.refs,m=a.metadata,p=a.mediaPlan;
 const check=(w,values)=>{if(values.some(([i,v])=>w[i]!==v))fail(409,"CREATIVE_STATE_CHANGED")};
 if((await reader.profile(r.creatorId)).account!==a.actorRef)fail(403,"FORBIDDEN");
 const w=await reader.view("works","work(uint256)",W(r.workId)),rec=await reader.view("recordings","recording(uint256)",W(r.recordingId));
 check(w,[[0,W(r.workId)],[1,W(0)],[2,W(1)],[3,H(m.compositionHash)],[4,H(m.workMetadataHash)],[5,H(a.provenanceCommitment)],[8,W(0)],[9,W(0)],[10,W(1)],[12,W(r.creatorId)]]);
 check(rec,[[0,W(r.workId)],[1,W(0)],[2,W(0)],[3,H(a.masterHash)],[4,H(m.recordingMetadataHash)],[5,H(a.provenanceCommitment)],[6,H(a.mediaManifestHash)],[7,H(zero)],[10,W(0)],[11,W(0)],[12,W(0)],[13,W(1)],[14,W(m.royaltyScheduleVersion)],[15,W(0)],[16,W(r.creatorId)]]);
 for(const [prefix,t,asset,cs,hs] of [["work",1,r.workId,m.workCredits,m.workRightsSplit],["recording",2,r.recordingId,m.recordingCredits,m.recordingRightsSplit]]){
  const k=H(assetKey(t,asset)),holders=normalizedHolders(a,hs),split=H(splitHash(t,asset,holders));
  check(await reader.view("rights","splitState(bytes32)",k),[[0,split],[1,W(1)],[2,W(1)],[3,W(3)],[4,W(holders.length)]]);
  for(const h of holders)check(await reader.view("rights","currentShare(bytes32,uint256)",k+W(h.profileId)),[[0,W(h.bps)]]);
  for(const [i,c] of cs.entries()){const profile=c.profileRef==="SELF"?r.creatorId:c.profileRef;check(await reader.view("contributors","credit(bytes32)",H(r[creditRef({key:prefix+":credit:"+i})])),[[0,W(t)],[1,W(asset)],[2,W(profile)],[3,W(c.roleSchemaVersion)],[4,W(c.roleCode)],[5,W(1)]]);}
 }
 if(!a.completedStages.includes("MEDIA_PUBLISHED"))return;
 check(await reader.view("manifests","current(uint256)",W(r.recordingId)),[[0,H(a.mediaManifestHash)],[1,H(a.masterHash)],[2,H(p.technicalMetadataHash)],[3,H(p.locatorHash)],[4,H(a.provenanceCommitment)],[5,W(a.durationMs)],[6,W(1)]]);
 check(await reader.view("sources","source(uint256,uint64)",W(r.recordingId)+W(r.storageSourceId)),[[0,H(p.providerKey)],[1,H(p.locatorHash)],[2,H(a.masterHash)],[3,H(a.masterHash)],[6,W(0)],[7,W(1)]]);
 if(r.releaseId){
  check(await reader.view("catalog","release(uint256)",W(r.releaseId)),[[0,W(r.creatorId)],[1,H(pubMetadata(a))],[2,H(m.artworkHash)],[6,W(0)],[7,W(published?1:0)]]);
  check(await reader.view("catalog","trackCount(uint256)",W(r.releaseId)),[[0,W(1)]]);
  check(await reader.view("catalog","trackAt(uint256,uint256)",W(r.releaseId)+W(0)),[[0,W(r.recordingId)]]);
 }
 if(published)check(await reader.view("resolver","resolvePublished(uint256,uint256)",W(r.releaseId)+W(r.recordingId)),[[0,W(r.recordingId)],[1,W(1)],[2,W(r.storageSourceId)],[3,H(a.mediaManifestHash)],[4,H(a.masterHash)],[5,H(p.providerKey)],[6,H(p.locatorHash)],[7,H(a.masterHash)],[8,W(a.durationMs)],[9,W(1)]]);
}
export function createCanonicalPublication420({config,reader,wallet,media,mediaAuthority,storage,clock=Date.now}){
 const sign=need(wallet,"signPublicationTransaction"),prepareMedia=need(media,"preparePublicMaster"),place=need(media,"placePublicMaster"),putDocument=need(media,"commitPublicDocument"),verifyPlan=need(mediaAuthority,"verifyPublicationPlan"),verifyPlacement=need(mediaAuthority,"verifyPublicationPlacement"),verifyDocument=need(mediaAuthority,"verifyPublicationDocument"),retrieve=need(storage,"retrieve");
 need(reader,"intent");need(reader,"confirm");need(reader,"broadcast");need(reader,"view");need(reader,"profile");
 const bound=()=>({chainId:config.chainId,networkId:config.networkId,audience:config.serviceId});
 async function advance({attempts,ctx,project,take,job,metadata:input,loadMaster,verifyRights}){
  if(project.status!=="ACTIVE"||project.ownerRef!==ctx.actorRef||project.selectedTakeId!==take.takeId||!take.saved||take.status!=="COMPLETE"||job?.state!=="SUCCEEDED"||job.actor!==ctx.actorRef||job.projectId!==project.projectId||job.jobId!==take.jobId||job.requestDigest!==take.requestDigest||job.privateRevoked||job.executionEvidence?.finality!=="FINALIZED"||job.executionEvidence?.verificationVerdict!=="PASS"||job.request?.referenceAudio||job.request?.syntheticVoiceClaim)fail(409,"PUBLICATION_PRECONDITION");
  const m=metadata(input),key="hzpublish:"+digest420([ctx.actorRef,project.projectId,take.takeId]),md=digest420(m),mix=take.artifacts.filter(x=>x.kind==="MIX");
  if(mix.length!==1||!Number.isSafeInteger(mix[0].bytes)||mix[0].bytes<1||mix[0].bytes>33554432)fail(400,"INVALID_ARGUMENT");
  const masterHash=commitment(mix[0].integrity),durationMs=Number(job.outputManifest?.durationSec??job.request?.durationSec)*1000;
  if(!Number.isSafeInteger(durationMs)||durationMs<=0||!job.outputManifest?.artifacts?.some(x=>x.kind==="MIX"&&x.integrity===mix[0].integrity))fail();
  for(const prior of attempts.values())if(prior.requestKey===ctx.key&&prior.requestId!==key)fail(409,"REPLAY_DETECTED");
  let a=attempts.get(key);
  if(a&&(a.metadataDigest!==md||a.masterHash!==masterHash||a.jobId!==job.jobId||a.actorRef!==ctx.actorRef||a.projectRevision!==ctx.expectedRevision))fail(409,"REPLAY_DETECTED");
  if(!a){
   const body=await loadMaster(take.artifacts.indexOf(mix[0]));
   if(!Buffer.isBuffer(body)||body.length!==mix[0].bytes||sourceHash(body)!==masterHash)fail();
   try{if(validatePcmWave420(body).durationMs!==durationMs)fail(400,"INVALID_ARGUMENT")}catch{fail(400,"INVALID_ARGUMENT")}
   const provenance=provenanceFromSucceededJob420(job,{creatorAccountRef:ctx.actorRef,aiDisclosureClass:"AI_GENERATED",declarationCommitment:m.declarationCommitment});
   if(!provenance.artifactCommitments.includes(mix[0].integrity)||!isAddress420(ctx.actorRef)||!verifyRights({creator:{ownerRef:ctx.actorRef},recording:{recordingClass:"ORIGINAL"},provenance,action:"PUBLISH"}))fail(403,"FORBIDDEN");
   a={requestId:key,requestKey:ctx.key,materialDigest:ctx.materialDigest,actorRef:ctx.actorRef,projectId:project.projectId,projectRevision:ctx.expectedRevision,takeId:take.takeId,jobId:job.jobId,metadata:m,metadataDigest:md,provenance,provenanceCommitment:hash(provenance),masterHash,bytes:mix[0].bytes,durationMs,createdAt:clock(),status:"RUNNING",refs:{},steps:[],completedStages:[],pending:null};
   attempts.set(key,a);return result(a);
  }
  if(a.status==="PUBLISHED"||a.status==="REVERTED"||a.status==="REVOKED")return result(a);
  if(verifyRights({creator:{ownerRef:a.actorRef},recording:{recordingClass:"ORIGINAL"},provenance:a.provenance,action:"PUBLISH"})!==true)fail(403,"FORBIDDEN");
  if(!a.mediaPlan){
   const p=await prepareMedia({...bound(),requestId:key,actorRef:a.actorRef,projectId:a.projectId,masterHash:a.masterHash,bytes:a.bytes,durationMs:a.durationMs});
   validatePlan(p,a,config);if(await verifyPlan({plan:p,requestId:key,actorRef:a.actorRef})!==true)fail();
   a.mediaPlan=clone(p);a.mediaManifestHash=mediaCommitment(p,a);return result(a);
  }
  if(a.pending){
   const pending=a.pending;if(verifySignedPublication420(pending.raw,pending.intent)!==pending.txHash)fail();
   let observed=await reader.confirm(pending.intent,pending.txHash);
   if(!observed){await reader.broadcast(pending.intent,pending.raw,pending.txHash);observed=await reader.confirm(pending.intent,pending.txHash)}
   if(!observed)return result(a);
   return observe(a,observed);
  }
  if(a.completedStages.includes("RECORDING_ACTIVE")&&!a.placement){
   await verifyState(a,reader);const body=await loadMaster(take.artifacts.indexOf(mix[0]));
   if(!Buffer.isBuffer(body)||body.length!==a.bytes||sourceHash(body)!==a.masterHash)fail();
   try{if(validatePcmWave420(body).durationMs!==a.durationMs)fail()}catch{fail()}
   const placed=await place({plan:a.mediaPlan,content:body,requestId:key,actorRef:a.actorRef});
   if(await verifyPlacement({plan:a.mediaPlan,placement:placed,requestId:key,actorRef:a.actorRef})!==true||placed?.locatorHash!==a.mediaPlan.locatorHash||placed.masterHash!==a.masterHash||placed.requestId!==key)fail();
   const readback=await retrieve({object:a.mediaPlan.object,access:{mode:"public"}},a.bytes);
   if(!Buffer.isBuffer(readback)||!readback.equals(body))fail();
   a.placement=clone(placed);return result(a);
  }
  if(a.publishedProvenance&&!a.publicDocument){
   const doc={schemaVersion:1,title:a.metadata.title,creatorId:a.refs.creatorId,workId:a.refs.workId,recordingId:a.refs.recordingId,workRightsVersion:a.refs.workRightsVersion,recordingRightsVersion:a.refs.recordingRightsVersion,artworkHash:a.metadata.artworkHash,media:{manifestHash:a.mediaManifestHash,masterHash:a.masterHash,providerKey:a.mediaPlan.providerKey,locatorHash:a.mediaPlan.locatorHash,object:a.mediaPlan.object,durationMs:a.durationMs,technicalMetadataHash:a.mediaPlan.technicalMetadataHash},provenance:a.publishedProvenance};
   const content=Buffer.from(canonicalJson420(doc)),integrity=sourceHash(content);
   const receipt=await putDocument({...bound(),requestId:key,actorRef:a.actorRef,kind:"CREATIVE_RELEASE_PROVENANCE",integrity,content});
   const o=receipt?.object;
   if(receipt?.requestId!==key||receipt.integrity!==integrity||receipt.actorRef!==a.actorRef||receipt.visibility!=="PUBLIC"||!o||!isHash420(o.object_id)||!isHash420(o.manifest_id)||!isHash420(o.commitment_id)||o.shard_index!==0||o.shard_root!==integrity.slice(2)||o.size_bytes!==content.length||await verifyDocument({receipt,integrity,requestId:key,actorRef:a.actorRef})!==true)fail();
   const readback=await retrieve({object:o,access:{mode:"public"}},content.length);if(!Buffer.isBuffer(readback)||!readback.equals(content))fail();
   a.publicDocument=clone(receipt);a.refs.releaseMetadataHash=integrity;return result(a);
  }
  const s=await next(a,reader);if(!s)return result(a);
  if(s.key==="release:publish")await verifyState(a,reader);
  const intent=await reader.intent({...s,requestId:key,intentKey:hash([key,s.key]),projectId:a.projectId,materialDigest:ctx.materialDigest,requestActor:a.actorRef});
  // Operator-controlled Wallet signs exact account call only after the
  // controlling participant approves this individual transaction.
  const signed=await sign(intent,{authorizationRef:ctx.authorizationRef});if(signed===null)return result(a);
  const txHash=verifySignedPublication420(signed.rawTransaction,intent);
  if(signed.txHash!==txHash||signed.intentKey!==intent.intentKey)fail();
  a.pending={intent,raw:signed.rawTransaction,txHash};return result(a);
 }
 async function observe(a,receipt){
  const s=a.pending?.intent;if(!s||receipt.txHash!==a.pending.txHash||receipt.finality!=="FINALIZED"||!isHash420(receipt.sourceCheckpoint))fail();
  if(receipt.status==="REVERTED"){a.status="REVERTED";a.error={code:"FINALIZED_TRANSACTION_REVERTED",stage:s.key};a.steps.push({key:s.key,receipt});a.pending=null;return result(a)}
  if(receipt.status!=="APPLIED")fail();
  fillRefs(a,s,receipt);a.steps.push({key:s.key,receipt});a.pending=null;
  if(s.key==="release:publish"){await verifyState(a,reader,{published:true});a.status="PUBLISHED";a.completedAt=clock()}
  return result(a);
 }
 async function recover(a){
  if(a?.status!=="RUNNING"||!a.pending)return false;
  if(verifySignedPublication420(a.pending.raw,a.pending.intent)!==a.pending.txHash)fail();
  const receipt=await reader.confirm(a.pending.intent,a.pending.txHash);if(!receipt)return false;
  await observe(a,receipt);return true;
 }
 function status(attempts,actorRef,projectId,takeId){const a=attempts.get("hzpublish:"+digest420([actorRef,projectId,takeId]));return a?{...result(a),metadata:clone(a.metadata),projectRevision:a.projectRevision}:null}
 return Object.freeze({advance,recover,status,async checkReady(){return await reader.ready()===true&&await need(mediaAuthority,"checkReady")()===true&&await need(wallet,"checkReady")()===true}});
}
export function bindCanonicalPublication420(config,bindings,readers,creative){
 if(!config.production)return bindings;
 const publication=createCanonicalPublication420({config,reader:creative.publication,wallet:bindings.creativePublicationWallet,media:bindings.creativePublicationMedia,mediaAuthority:bindings.creativePublicationMediaAuthority,storage:readers.storage});
 const deps=bindings.domainDependencies,ready=need(deps,"checkReady");
 return Object.freeze({...bindings,domainDependencies:Object.freeze({...deps,canonicalPublication:publication,checkReady:async c=>await ready(c)===true&&await publication.checkReady()===true})});
}
