// Concrete application route wiring. The runtime transaction driver is the
// persistence and canonical-adapter boundary; no in-memory defaults are used.
import {digest420} from "../../generate/src/schema.js";
import {GenerationJobManager420,GenerationJobStore420} from "../../generate/src/jobs.js";
import {ProjectWorkspace420,DeterministicPrivateStorage420} from "../../generate/src/project-workspace.js";
import {RegisterPublishCoordinator420} from "../../generate/src/register-publish.js";
import {CommunityStore420} from "../../generate/src/community.js";
import {Charts420} from "../../generate/src/charts.js";
import {AwardVoting420} from "../../generate/src/award-voting.js";
const fail=(status,code)=>{throw Object.assign(Error(code),{status,code})};
const requireFn=(x,k)=>{if(typeof x?.[k]!=="function")fail(503,"DEPENDENCY_UNAVAILABLE");return x[k].bind(x)};
const token=x=>typeof x==="string"&&/^[A-Za-z0-9._:-]{1,128}$/.test(x);
const fields=(p,allowed,required=[])=>{
 if(!p||typeof p!=="object"||Array.isArray(p)||Object.keys(p).some(k=>!allowed.includes(k))||required.some(k=>!Object.hasOwn(p,k)))fail(400,"INVALID_ARGUMENT");
 return p;
};
const boolean=v=>{if(typeof v!=="boolean")fail(400,"INVALID_ARGUMENT");return v};
const ref=v=>{if(!token(v))fail(400,"INVALID_ARGUMENT");return v};
const accountResource=(r,a)=>{if(r!==a)fail(403,"FORBIDDEN")};
const ownedJob=(g,id,actor,t)=>{const job=g.get(id);if(!job||job.actor!==actor)fail(404,"NOT_FOUND");if(job.projectId&&t)workspace(t).getProject(job.projectId,actor);return job};
const jobView=j=>({jobId:j.jobId,projectId:j.projectId??null,providerJobRef:j.providerJobRef??null,state:j.state,requestDigest:j.requestDigest,createdAt:j.createdAt,updatedAt:j.updatedAt,deadlineAt:j.deadlineAt,provider:j.provider,quote:j.quote,outputManifest:j.outputManifest,executionEvidence:j.executionEvidence??null,lastError:j.lastError?{code:j.lastError.code,retryable:j.lastError.retryable}:null});
const jobStatus=j=>["SUBMITTED","RUNNING"].includes(j.state)?"PENDING":j.state==="FAILED"?"FAILED":"OK";
const jobResult=j=>({status:jobStatus(j),data:jobView(j)});
const ensure=(obj,Class,production=false)=>{
 if(!(obj instanceof Class)||(production&&obj.production!==true))fail(503,"DEPENDENCY_UNAVAILABLE");
 return obj;
};
const generation=tx=>{const g=ensure(tx.generation,GenerationJobManager420);if(!g.requireCanonicalResult||g.store instanceof GenerationJobStore420)fail(503,"DEPENDENCY_UNAVAILABLE");return g};
const workspace=tx=>{const w=ensure(tx.workspace,ProjectWorkspace420);if(w.storage instanceof DeterministicPrivateStorage420)fail(503,"DEPENDENCY_UNAVAILABLE");return w};
// Only canonical authentication adapters may issue these actor/session receipts.
// No caller payload can override the authenticated account, role or operation.
export function authorizationMaterial(input,config){
 return {domain:input.domain,operation:input.operation,resourceRef:input.resourceRef,payload:input.payload,idempotencyKey:input.idempotencyKey??null,expectedRevision:input.expectedRevision??null,sourceCheckpoint:input.sourceCheckpoint??null,capabilityRef:input.capabilityRef??null,deadline:input.deadline??null,chainId:config.chainId,networkId:config.networkId,audience:config.serviceId};
}
export function authorizationDigest(input,config){return digest420(authorizationMaterial(input,config))}
function actorFor(input,actor,config,publicRead){
 if(publicRead&&!actor){if(input.actorRef!==undefined)fail(403,"FORBIDDEN");return null}
 if(!actor||!token(actor.actorRef)||actor.authorized!==true||actor.audience!==config.serviceId||!token(actor.authorizationRef)||actor.materialDigest!==authorizationDigest(input,config)||!Number.isSafeInteger(actor.expiresAt)||actor.expiresAt<=Date.now()||(input.actorRef!==undefined&&input.actorRef!==actor.actorRef))fail(403,"FORBIDDEN");
 return actor.actorRef;
}
function communitySession(actor,a){
 const s=actor.communitySession;
 if(!s||s.accountRef!==a||s.verified!==true||s.scope!=="420hz:community:write"||s.expiresAt<=Date.now())fail(403,"FORBIDDEN");
 return s;
}
function awardContext(actor,a){
 const c=actor.awardContext;
 if(!c||c.account!==a)fail(403,"FORBIDDEN");
 return c;
}
const revised=(t,i,a)=>{const w=workspace(t),p=w.getProject(i.resourceRef,a);if(!token(i.expectedRevision)||p.versionHeadId!==i.expectedRevision)fail(409,"STALE_STATE");return w};
const community=t=>ensure(t.community,CommunityStore420,true);
const playlistResult=(c,p,a)=>{try{return c.readPlaylist(p.id,{viewer:a})}catch{return {id:p.id,revision:p.revision,unavailable:true}}};
const revision=i=>{if(typeof i.expectedRevision!=="string"||!/^\d{1,12}$/.test(i.expectedRevision)||Number(i.expectedRevision)<1)fail(400,"INVALID_ARGUMENT");return Number(i.expectedRevision)};
const communityRevision=(store,s,i,cleanup=false)=>{if(store.owned(s,i.resourceRef,{cleanup}).revision!==revision(i))fail(409,"STALE_STATE")};
const awardError=e=>{
 if(e.status)throw e;
 const map={VOTE_REPLAY:[409,"VOTE_REPLAY"],DUPLICATE_NOMINATION:[409,"DUPLICATE_NOMINATION"],NOMINATION_CAP:[409,"NOMINATION_CAP"],NOMINATION_ABUSE:[403,"NOMINATION_ABUSE"],VOTE_CLOSED:[409,"VOTE_CLOSED"],IDENTITY_INVALID:[403,"IDENTITY_INVALID"],JURY_INVALID:[403,"JURY_INVALID"],VOTE_ABUSE:[403,"VOTE_ABUSE"],SOURCE_NOT_ELIGIBLE:[403,"SOURCE_NOT_ELIGIBLE"],SELF_NOMINATION:[403,"SELF_NOMINATION"],CURATOR_REQUIRED:[403,"CURATOR_REQUIRED"],THRESHOLD_NOT_MET:[403,"THRESHOLD_NOT_MET"],ELIGIBILITY_INVALID:[403,"ELIGIBILITY_INVALID"],INVALID_CHOICE:[400,"INVALID_CHOICE"],VOTING_CLOSED:[409,"VOTING_CLOSED"],NOMINATIONS_CLOSED:[409,"NOMINATIONS_CLOSED"],NOT_FOUND:[404,"NOT_FOUND"]};
 if(Object.hasOwn(map,e.message))fail(...map[e.message]);throw e;
};
const communityError=e=>{if(e.status)throw e;const code=e.message;const map={UNAUTHORIZED:[403,"FORBIDDEN"],SESSION_UNVERIFIED:[403,"FORBIDDEN"],FORBIDDEN:[403,"FORBIDDEN"],NOT_FOUND:[404,"NOT_FOUND"],SOURCE_UNAVAILABLE:[404,"NOT_FOUND"],STALE_REVISION:[409,"STALE_STATE"],PLAYLIST_EXISTS:[409,"CONFLICT"],DUPLICATE_RECORDING:[409,"CONFLICT"],IDEMPOTENCY_CONFLICT:[409,"REPLAY_DETECTED"],QUOTA_EXCEEDED:[429,"RATE_LIMITED"]};if(map[code])fail(...map[code]);if(/^(INVALID_|SELF_)/.test(code))fail(400,"INVALID_ARGUMENT");throw e};
const registry=Object.freeze({
 generation:Object.freeze({
  getStatus:{run:(t,i,a)=>{fields(i.payload,[]);return jobResult(ownedJob(generation(t),i.resourceRef,a,t))}},
  create:{mutation:true,run:(t,i,a)=>{
   const p=fields(i.payload,["request","rightsProof","timeoutMs"],["request"]);
   const project=workspace(t).getProject(i.resourceRef,a);
   if(project.status!=="ACTIVE")fail(409,"STALE_STATE");
   return jobResult(generation(t).create({...p.request,workspaceIntent:digest420([a,i.resourceRef,i.idempotencyKey])},{actor:a,projectId:i.resourceRef,rightsProof:p.rightsProof,timeoutMs:p.timeoutMs}));
  }},
  models:{run:async(t,i,a)=>{fields(i.payload,[]);workspace(t).getProject(i.resourceRef,a);return {data:await (await requireFn(t,"resolveGenerationProvider")({operation:"discover"})).descriptor()}}},
  quote:{mutation:true,run:async(t,i,a)=>{
   const p=fields(i.payload,["modelId","modelVersion"],["modelId","modelVersion"]),g=generation(t);
   const j=ownedJob(g,i.resourceRef,a,t);if(j.projectId&&workspace(t).getProject(j.projectId,a).status!=="ACTIVE")fail(409,"STALE_STATE");const provider=await requireFn(t,"resolveGenerationProvider")({job:j,operation:"quote",modelId:ref(p.modelId),modelVersion:ref(p.modelVersion)});
   return jobResult(await g.quote(j.jobId,provider,p));
  }},
  submit:{mutation:true,run:async(t,i,a)=>{fields(i.payload,[]);const g=generation(t),j=ownedJob(g,i.resourceRef,a,t);return jobResult(await g.submit(j.jobId,await requireFn(t,"resolveGenerationProvider")({job:j,operation:"submit"})))}},
  cancel:{mutation:true,run:async(t,i,a)=>{fields(i.payload,[]);const g=generation(t),j=ownedJob(g,i.resourceRef,a,t);return jobResult(await g.cancel(j.jobId,await requireFn(t,"resolveGenerationProvider")({job:j,operation:"cancel"})))}}
 }),
 workspace:Object.freeze({
  list:{run:(t,i,a)=>{fields(i.payload,[]);accountResource(i.resourceRef,a);return {data:workspace(t).listProjects(a)}}},
  get:{run:(t,i,a)=>{fields(i.payload,[]);return {data:workspace(t).getProject(i.resourceRef,a)}}},
  create:{mutation:true,run:(t,i,a)=>{accountResource(i.resourceRef,a);const p=fields(i.payload,["title","promptDraft","lyricsDraft","metadataDraft"]);return {data:workspace(t).createProject({...p,ownerRef:a})}}},
  update:{mutation:true,run:(t,i,a)=>{const w=workspace(t),p=fields(i.payload,["title","promptDraft","lyricsDraft","metadataDraft"]);if(!token(i.expectedRevision)||w.getProject(i.resourceRef,a).versionHeadId!==i.expectedRevision)fail(409,"STALE_STATE");return {data:w.updateDraft(i.resourceRef,a,p)}}},
  jobs:{run:(t,i,a)=>{fields(i.payload,[]);workspace(t).getProject(i.resourceRef,a);return {data:generation(t).store.list().filter(j=>j.actor===a&&j.projectId===i.resourceRef).map(jobView)}}},
  ingest:{mutation:true,run:async(t,i,a)=>{const p=fields(i.payload,["jobId"],["jobId"]),w=revised(t,i,a),j=ownedJob(generation(t),ref(p.jobId),a,t);return {data:await w.ingestGeneration(i.resourceRef,a,j,requireFn(t,"loadGenerationArtifact"))}}},
  select:{mutation:true,run:(t,i,a)=>{const p=fields(i.payload,["takeId"],["takeId"]);return {data:revised(t,i,a).selectTake(i.resourceRef,a,ref(p.takeId))}}},
  favorite:{mutation:true,run:(t,i,a)=>{const p=fields(i.payload,["takeId","enabled"],["takeId","enabled"]);return {data:revised(t,i,a).favoriteTake(i.resourceRef,a,ref(p.takeId),boolean(p.enabled))}}},
  save:{mutation:true,run:(t,i,a)=>{const p=fields(i.payload,["takeId"],["takeId"]);return {data:revised(t,i,a).saveTake(i.resourceRef,a,ref(p.takeId))}}},
  restoreVersion:{mutation:true,run:(t,i,a)=>{const p=fields(i.payload,["versionId"],["versionId"]);return {data:revised(t,i,a).restoreVersion(i.resourceRef,a,ref(p.versionId))}}},
  artifact:{run:async(t,i,a)=>{const p=fields(i.payload,["takeId","index"],["takeId","index"]);if(!Number.isInteger(p.index)||p.index<0||p.index>=32)fail(400,"INVALID_ARGUMENT");return {data:await workspace(t).readArtifact(i.resourceRef,a,ref(p.takeId),p.index)}}},
  export:{mutation:true,run:async(t,i,a)=>{fields(i.payload,[]);return {data:await revised(t,i,a).exportPrivate(i.resourceRef,a,i.idempotencyKey)}}},
  readExport:{run:async(t,i,a)=>{const p=fields(i.payload,["exportId"],["exportId"]);return {data:await workspace(t).readPrivateExport(i.resourceRef,a,ref(p.exportId))}}},
  archive:{mutation:true,run:(t,i,a)=>{fields(i.payload,[]);return {data:revised(t,i,a).archive(i.resourceRef,a)}}},
  restore:{mutation:true,run:(t,i,a)=>{fields(i.payload,[]);return {data:revised(t,i,a).restore(i.resourceRef,a)}}},
  delete:{mutation:true,run:async(t,i,a)=>{fields(i.payload,[]);return {data:await revised(t,i,a).deletePrivate(i.resourceRef,a)}}}
 }),
 publication:Object.freeze({
  status:{run:(t,i,a)=>{const p=fields(i.payload,["takeId"],["takeId"]);workspace(t).getProject(i.resourceRef,a);return {data:typeof t.publicationStatus==="function"?t.publicationStatus({projectId:i.resourceRef,takeId:ref(p.takeId)}):null}}},
  publish:{mutation:true,run:async(t,i,a)=>{
   const p=fields(i.payload,["takeId","publication"],["takeId","publication"]),project=workspace(t).getProject(i.resourceRef,a);
   if(!token(i.expectedRevision)||project.versionHeadId!==i.expectedRevision)fail(409,"STALE_STATE");
   const take=project.takes.find(x=>x.takeId===p.takeId);
   if(!take||project.selectedTakeId!==take.takeId||take.status!=="COMPLETE"||!take.saved)fail(409,"STALE_STATE");
   if(typeof t.canonicalPublish==="function"){const result=await t.canonicalPublish({project,take,metadata:p.publication});return {status:result.status==="PUBLISHED"?"OK":result.status==="REVERTED"||result.status==="REVOKED"?"FAILED":"PENDING",data:result}}
   const request=await requireFn(t,"preparePublication")({actorRef:a,project,take,metadata:p.publication});
   if(!request||request.creator?.ownerRef!==a||request.generationProvenance?.creatorAccountRef!==a||digest420(request.selectedTake)!==digest420(take))fail(403,"FORBIDDEN");
   const result=await ensure(t.publication,RegisterPublishCoordinator420,true).publish(request);
   return {status:result.status==="PUBLISHED"?"OK":result.status==="FAILED"?"FAILED":"PENDING",data:{requestId:result.requestId,status:result.status,refs:result.refs,completedStages:result.completedStages}};
  }}
 }),
 community:Object.freeze({
  readPlaylist:{publicRead:true,run:(t,i,a)=>{const p=fields(i.payload,["viaDirectLink"]);return {data:community(t).readPlaylist(i.resourceRef,{viewer:a,viaDirectLink:p.viaDirectLink===undefined?false:boolean(p.viaDirectLink)})}}},
  discover:{publicRead:true,run:(t,i,a)=>{fields(i.payload,[]);if(i.resourceRef!=="catalog")fail(400,"INVALID_ARGUMENT");return {data:community(t).discovery(a)}}},
  activity:{publicRead:true,run:(t,i,a)=>{fields(i.payload,[]);if(i.resourceRef!=="catalog")fail(400,"INVALID_ARGUMENT");return {data:community(t).activity(a)}}},
  readShare:{publicRead:true,run:(t,i,a)=>{fields(i.payload,[]);return {data:community(t).readShare(i.resourceRef,a)}}},
  accountState:{run:(t,i,a)=>{fields(i.payload,[]);accountResource(i.resourceRef,a);return {data:community(t).accountState(a)}}},
  notifications:{run:(t,i,a)=>{fields(i.payload,[]);accountResource(i.resourceRef,a);return {data:community(t).notifications(a)}}},
  readReport:{run:(t,i,a)=>{fields(i.payload,[]);return {data:community(t).readCase(i.resourceRef,a)}}},
  reviewReport:{run:(t,i,a)=>{fields(i.payload,[]);return {data:community(t).reviewCase(i.resourceRef,a)}}},
  follow:{mutation:true,run:(t,i,a,actor)=>{const p=fields(i.payload,["enabled"],["enabled"]);return {data:community(t).follow(communitySession(actor,a),i.resourceRef,boolean(p.enabled))}}},
  favorite:{mutation:true,run:(t,i,a,actor)=>{const p=fields(i.payload,["enabled"],["enabled"]);return {data:community(t).favorite(communitySession(actor,a),i.resourceRef,boolean(p.enabled))}}},
  createPlaylist:{mutation:true,run:(t,i,a,actor)=>{accountResource(i.resourceRef,a);const p=fields(i.payload,["title","visibility","id"],["title","visibility","id"]);return {data:community(t).createPlaylist(communitySession(actor,a),{title:p.title,visibility:p.visibility,id:ref(p.id)})}}},
  updatePlaylist:{mutation:true,run:(t,i,a,actor)=>{const p=fields(i.payload,["title","visibility"]);const c=community(t);return {data:playlistResult(c,c.updatePlaylist(communitySession(actor,a),i.resourceRef,revision(i),p),a)}}},
  addItem:{mutation:true,run:(t,i,a,actor)=>{const p=fields(i.payload,["recordingId","itemId"],["recordingId","itemId"]),s=communitySession(actor,a),c=community(t);communityRevision(c,s,i);return {data:playlistResult(c,c.addItem(s,i.resourceRef,ref(p.recordingId),ref(p.itemId)),a)}}},
  removeItem:{mutation:true,run:(t,i,a,actor)=>{const p=fields(i.payload,["itemId"],["itemId"]),s=communitySession(actor,a),c=community(t);communityRevision(c,s,i,true);return {data:playlistResult(c,c.removeItem(s,i.resourceRef,ref(p.itemId)),a)}}},
  reorderPlaylist:{mutation:true,run:(t,i,a,actor)=>{const p=fields(i.payload,["itemIds"],["itemIds"]);const c=community(t);return {data:playlistResult(c,c.reorder(communitySession(actor,a),i.resourceRef,revision(i),p.itemIds),a)}}},
  deletePlaylist:{mutation:true,run:(t,i,a,actor)=>{fields(i.payload,[]);const s=communitySession(actor,a),c=community(t);communityRevision(c,s,i,true);return {data:c.deletePlaylist(s,i.resourceRef)}}},
  share:{mutation:true,run:(t,i,a,actor)=>{const p=fields(i.payload,["shareId"],["shareId"]);return {data:community(t).share(communitySession(actor,a),i.resourceRef,ref(p.shareId))}}},
  setPreferences:{mutation:true,run:(t,i,a,actor)=>{accountResource(i.resourceRef,a);const p=fields(i.payload,["follows","favorites","playlists"],["follows","favorites","playlists"]);return {data:community(t).preference(communitySession(actor,a),p)}}},
  block:{mutation:true,run:(t,i,a,actor)=>{const p=fields(i.payload,["enabled"],["enabled"]);return {data:community(t).block(communitySession(actor,a),i.resourceRef,boolean(p.enabled))}}},
  mute:{mutation:true,run:(t,i,a,actor)=>{const p=fields(i.payload,["enabled"],["enabled"]);return {data:community(t).mute(communitySession(actor,a),i.resourceRef,boolean(p.enabled))}}},
  report:{mutation:true,run:(t,i,a,actor)=>{const p=fields(i.payload,["targetType","targetId","reason"],["targetType","targetId","reason"]);return {data:community(t).report(communitySession(actor,a),{...p,id:i.resourceRef})}}},
  moderate:{mutation:true,run:(t,i,a,actor)=>{const p=fields(i.payload,["action","reason","appealId"],["action","reason"]);return {data:community(t).decision(communitySession(actor,a),i.resourceRef,{...p,version:revision(i)})}}},
  appeal:{mutation:true,run:(t,i,a,actor)=>{const p=fields(i.payload,["decisionId","reason"],["decisionId","reason"]);return {data:community(t).appeal(communitySession(actor,a),i.resourceRef,{...p,version:revision(i)})}}}
 }),
 charts:Object.freeze({
  discover:{publicRead:true,run:async(t,i)=>{const p=fields(i.payload,["genre","mood","disclosure","category","newOnly"]);if(Object.entries(p).some(([k,v])=>k==="newOnly"?typeof v!=="boolean":!token(v)))fail(400,"INVALID_ARGUMENT");if(t.canonicalChartRead)return t.canonicalChartRead("discover",{filters:p,checkpoint:i.sourceCheckpoint});return {data:ensure(t.charts,Charts420,true).discover({...p,asOf:Date.now()})}}},
  snapshot:{publicRead:true,run:async(t,i)=>{
   const p=fields(i.payload,["family","window","windowEnd"],["family","window"]);
   if(!["TOP_RECORDINGS","TRENDING_RECORDINGS","NEW_RECORDINGS","TOP_ARTISTS","COMMUNITY_FAVORITES"].includes(p.family)||!["DAILY","WEEKLY","MONTHLY","ALL_TIME"].includes(p.window)||p.windowEnd!==undefined&&(!Number.isSafeInteger(p.windowEnd)||p.windowEnd<0))fail(400,"INVALID_ARGUMENT");
   if(t.canonicalChartRead){try{return await t.canonicalChartRead("snapshot",{...p,checkpoint:i.sourceCheckpoint})}catch(e){if(e.message==="INVALID_SNAPSHOT")fail(400,"INVALID_ARGUMENT");throw e}}
   if(p.windowEnd===undefined)fail(400,"INVALID_ARGUMENT");
   const checkpoint=await requireFn(t,"resolveChartCheckpoint")({resourceRef:i.resourceRef,sourceCheckpoint:i.sourceCheckpoint});
   if(!checkpoint||checkpoint.final!==true||checkpoint.ready!==true||checkpoint.stale!==false||!token(checkpoint.ref)||checkpoint.ref!==i.sourceCheckpoint)fail(409,"STALE_STATE");
   const results=ensure(t.charts,Charts420,true).historyFor({...p,checkpoint:checkpoint.ref});
   return {status:results.length?"OK":"PENDING",data:results.at(-1)??null,sourceCheckpoint:checkpoint.ref};
  }}
 }),
 awards:Object.freeze({
  nominate:{mutation:true,run:async(t,i,a,actor)=>{const p=fields(i.payload,["targetId"],["targetId"]);if(t.awardLifecycle)return {data:await t.awardLifecycle.nominate(awardContext(actor,a),{id:"hznom:"+digest420([a,i.resourceRef,i.idempotencyKey]),categoryId:i.resourceRef,targetId:ref(p.targetId)})};return {data:ensure(t.awards,AwardVoting420,true).nominate(awardContext(actor,a),{id:"hznom:"+digest420([a,i.resourceRef,i.idempotencyKey]),categoryId:i.resourceRef,targetId:ref(p.targetId),at:Date.now()})}}},
  vote:{mutation:true,run:async(t,i,a,actor)=>{const p=fields(i.payload,["targetId","proof"],["targetId"]);if(t.awardLifecycle)return {data:await t.awardLifecycle.vote(awardContext(actor,a),{id:"hzvote:"+digest420([a,i.resourceRef,i.idempotencyKey]),ballotId:i.resourceRef,targetId:ref(p.targetId),proof:p.proof})};return {data:ensure(t.awards,AwardVoting420,true).vote(awardContext(actor,a),{id:"hzvote:"+digest420([a,i.resourceRef,i.idempotencyKey]),ballotId:i.resourceRef,targetId:ref(p.targetId),proof:p.proof,at:Date.now()})}}},
  manage:{mutation:true,run:async(t,i,a,actor)=>{const p=fields(i.payload,["command","arguments"],["command","arguments"]);return {data:await requireFn(t.awardLifecycle,"manage")(awardContext(actor,a),{command:ref(p.command),resourceRef:i.resourceRef,args:p.arguments})}}},
  read:{publicRead:true,run:async(t,i)=>{const p=fields(i.payload,["kind"],["kind"]);return {data:await requireFn(t.awardLifecycle,"read")(ref(p.kind),i.resourceRef)}}},
  settlePrize:{mutation:true,run:async(t,i,a,actor)=>{fields(i.payload,[]);return {data:await requireFn(t.awardLifecycle,"settle")(awardContext(actor,a),i.resourceRef)}}}
 })
});
// Reject structurally invalid effect requests before a durable external claim.
function validateEffectInput(domain,operation,input){
 if(domain==="generation"&&operation==="quote"){
  const p=fields(input.payload,["modelId","modelVersion"],["modelId","modelVersion"]);ref(p.modelId);ref(p.modelVersion);
 }else if(domain==="generation"&&["submit","cancel"].includes(operation))fields(input.payload,[]);
 else if(domain==="publication"&&operation==="publish"){
  const p=fields(input.payload,["takeId","publication"],["takeId","publication"]);ref(p.takeId);
  if(!p.publication||typeof p.publication!=="object"||Array.isArray(p.publication)||!token(input.expectedRevision))fail(400,"INVALID_ARGUMENT");
 }
}
export function composeProductionDomains420({config,runtime,surfaces,assertActor}){
 const transact=requireFn(runtime,"withTransaction");
 const result={};
 for(const [domain,ops] of Object.entries(registry)){
  const out={};
  for(const [operation,spec] of Object.entries(ops))out[operation]=async({input,actor})=>{
   if(input.domain!==domain||input.operation!==operation||!token(input.resourceRef))fail(400,"INVALID_ARGUMENT");
   const a=actorFor(input,actor,config,spec.publicRead===true);
   if(spec.mutation&&!token(input.idempotencyKey))fail(400,"INVALID_ARGUMENT");
   validateEffectInput(domain,operation,input);
   const materialDigest=authorizationDigest(input,config);
   if(actor&&assertActor)await assertActor(actor,{domain,operation,materialDigest});
   const key=spec.mutation?digest420([config.chainId,config.networkId,a,domain,operation,input.resourceRef,input.idempotencyKey]):null;
   // Driver must atomically bind idempotency and revisions, supply durable domain
   // objects, enforce resource isolation, and commit the result or roll back.
   const response=await transact(Object.freeze({domain,operation,resourceRef:input.resourceRef,actorRef:a,authorizationRef:actor?.authorizationRef??null,mutation:spec.mutation===true,key,materialDigest,expectedRevision:input.expectedRevision??null,material:authorizationMaterial(input,config)}),async tx=>{
    if(actor&&actor.expiresAt<=Date.now())fail(403,"FORBIDDEN");
    if(actor&&assertActor)await assertActor(actor,{domain,operation,materialDigest});
    if(input.deadline!==undefined&&(!Number.isSafeInteger(input.deadline)||input.deadline<=Date.now()))fail(400,"EXPIRED");
    let data;try{data=await spec.run(tx,input,a,actor)}catch(e){if(domain==="community")communityError(e);if(domain==="awards")awardError(e);throw e}
    return {status:data.status??"OK",data:data.data,source:"420hz:"+domain,sourceVersion:"1",...(data.sourceCheckpoint?{sourceCheckpoint:data.sourceCheckpoint}:{})};
   },{surfaces});
   if(!response||response.source!=="420hz:"+domain||response.sourceVersion!=="1")fail(503,"DEPENDENCY_MISMATCH");
   if(domain==="community"&&operation==="notifications"&&typeof runtime.notificationInbox==="function"){
    const lifecycle=await runtime.notificationInbox(a);
    return {...response,data:[...response.data,...lifecycle]};
   }
   return response;
  };
  result[domain]=Object.freeze(out);
 }
 return Object.freeze(result);
}
export function bindProductionDomains(config,bindings){
 if(!config.production)return bindings;
 requireFn(bindings.domainRuntime,"withTransaction");
 const ready=requireFn(bindings.domainRuntime,"checkReady"),check=requireFn(bindings,"checkDependencies");
 return Object.freeze({...bindings,checkDependencies:async c=>await check(c)===true&&await ready(c)===true,composeDomains:async({surfaces})=>{if(!surfaces)fail(503,"DEPENDENCY_UNAVAILABLE");return composeProductionDomains420({config,runtime:bindings.domainRuntime,surfaces,assertActor:bindings.assertActor})}});
}
