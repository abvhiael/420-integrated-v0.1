import pg from "pg";
import {createCipheriv,createDecipheriv,randomBytes,randomUUID} from "node:crypto";
import {serialize,deserialize} from "node:v8";
import {readFile} from "node:fs/promises";
import {digest420} from "../../generate/src/schema.js";
import {ProjectWorkspace420,DeterministicPrivateStorage420} from "../../generate/src/project-workspace.js";
import {RegisterPublishCoordinator420,DeterministicCreativeKernel420,PUBLICATION_STAGES_420} from "../../generate/src/register-publish.js";
import {AwardsDomain420} from "../../generate/src/awards.js";

const version=1, maxBytes=32*1024*1024;
const hex64=s=>typeof s==="string"&&/^[0-9a-f]{64}$/.test(s);
const token=s=>typeof s==="string"&&/^[A-Za-z0-9._:-]{1,128}$/.test(s);
const fail=(status,code)=>{throw Object.assign(Error(code),{status,code})};
const fn=(o,k)=>{if(typeof o?.[k]!=="function")fail(503,"DEPENDENCY_UNAVAILABLE");return o[k].bind(o)};
const clone=v=>structuredClone(v);
const effects=new Set(["generation:quote","generation:submit","generation:cancel","publication:publish"]);
const fields=Object.freeze({
 workspace:["projects","deletedProjectIds","exports"],
 publication:["attempts"],
 community:["follows","favorites","playlists","shares","blocks","mutes","reports","preferences","sequence"],
 charts:["events","history"],
 awards:["nominationKeys","voteKeys","accepted","audit"],
 awardDomain:["programs","seasons","categories","policies","nominations","ballots","votes","results","badges"]
});
const setFields=new Set(["deletedProjectIds","blocks","mutes"]);
function emptyState(){
 const s={schemaVersion:version,jobs:new Map()};
 for(const [domain,names] of Object.entries(fields))s[domain]=Object.fromEntries(names.map(n=>[n,n==="sequence"?0:n==="audit"?[]:setFields.has(n)?new Set():new Map()]));
 return s;
}
function validateState(s){
 if(s?.schemaVersion!==version||!(s.jobs instanceof Map))fail(503,"INTEGRITY_MISMATCH");
 for(const [d,names] of Object.entries(fields))for(const n of names){
  const v=s[d]?.[n],ok=n==="sequence"?Number.isSafeInteger(v)&&v>=0:n==="audit"?Array.isArray(v):setFields.has(n)?v instanceof Set:v instanceof Map;
  if(!ok)fail(503,"INTEGRITY_MISMATCH");
 }
 return s;
}
function hydrate(obj,section,names){for(const n of names)obj[n]=section[n];return obj}
function capture(obj,names){return Object.fromEntries(names.map(n=>[n,obj[n]]))}
export function runtimeNamespace(config){
 if(!Number.isSafeInteger(config.chainId)||config.chainId<1||!token(config.networkId)||!token(config.serviceId))fail(503,"INVALID_CONFIG");
 return digest420(["420hz-runtime-v1",config.chainId,config.networkId,config.serviceId]);
}
export function postgresOptions(env){
 let u;try{u=new URL(env.HZ_DATABASE_URL)}catch{fail(503,"INVALID_CONFIG")}
 if(!["postgres:","postgresql:"].includes(u.protocol)||!u.hostname||!u.username||!u.password||!u.pathname.slice(1)||u.hash||u.search)fail(503,"INVALID_CONFIG");
 if(!hex64(env.HZ_STATE_KEY)||/^0+$/.test(env.HZ_STATE_KEY))fail(503,"INVALID_CONFIG");
 return {connectionString:u.href,key:Buffer.from(env.HZ_STATE_KEY,"hex")};
}
export function createRuntimePool(options){
 const pool=new pg.Pool({connectionString:options.connectionString,ssl:{rejectUnauthorized:true},max:4,connectionTimeoutMillis:3500,idleTimeoutMillis:30000,application_name:"420hz-runtime"});
 pool.on("error",()=>{}); // next probe fails closed; do not log credentials
 return pool;
}
function codec(key,namespace){
 if(!Buffer.isBuffer(key)||key.length!==32||key.every(x=>x===0))fail(503,"INVALID_CONFIG");
 const secret=Buffer.from(key);
 const aad=(kind,id)=>Buffer.from(JSON.stringify([version,namespace,kind,id]));
 return {
  seal(v,kind,id){
   const bytes=serialize(v);if(bytes.length>maxBytes)fail(503,"CAPACITY_EXCEEDED");
   const iv=randomBytes(12),c=createCipheriv("aes-256-gcm",secret,iv);c.setAAD(aad(kind,id));
   const encrypted=Buffer.concat([c.update(bytes),c.final()]);
   return Buffer.concat([iv,c.getAuthTag(),encrypted]);
  },
  open(bytes,kind,id){
   if(!Buffer.isBuffer(bytes)||bytes.length<29||bytes.length>maxBytes+28)fail(503,"INTEGRITY_MISMATCH");
   try{const d=createDecipheriv("aes-256-gcm",secret,bytes.subarray(0,12));d.setAAD(aad(kind,id));d.setAuthTag(bytes.subarray(12,28));return deserialize(Buffer.concat([d.update(bytes.subarray(28)),d.final()]))}
   catch{fail(503,"INTEGRITY_MISMATCH")}
  }
 };
}
async function transaction(pool,work){
 const c=await pool.connect();let discard=false;
 try{
  await c.query("BEGIN");
  await c.query("SET LOCAL lock_timeout='3000ms'; SET LOCAL statement_timeout='10000ms'; SET LOCAL idle_in_transaction_session_timeout='30000ms'");
  const result=await work(c);
  await c.query("COMMIT");return result;
 }catch(e){try{await c.query("ROLLBACK")}catch{discard=true}throw e}
 finally{c.release(discard)}
}
async function schemaVersion(c){
 const x=await c.query("SELECT version FROM hz_runtime_schema WHERE singleton=true");
 if(x.rowCount!==1||x.rows[0].version!==version)fail(503,"DEPENDENCY_MISMATCH");
}
export async function migrateRuntime420({pool,config,key}){
 const ns=runtimeNamespace(config),crypt=codec(key,ns),sql=await readFile(new URL("../sql/001-runtime.sql",import.meta.url),"utf8");
 await transaction(pool,async c=>{
  await c.query("SELECT pg_advisory_xact_lock(420,6007)");
  await c.query(sql);await schemaVersion(c);
  await c.query("INSERT INTO hz_runtime_state(namespace,revision,payload) VALUES($1,0,$2) ON CONFLICT DO NOTHING",[ns,crypt.seal(emptyState(),"state","0")]);
  const row=(await c.query("SELECT revision,payload FROM hz_runtime_state WHERE namespace=$1 FOR UPDATE",[ns])).rows[0];
  validateState(crypt.open(row.payload,"state",String(row.revision)));
 });
}
function coordinatorStore(jobs){
 return Object.freeze({
  get:id=>jobs.has(id)?clone(jobs.get(id)):null,
  getByClientRequestId:id=>{const j=[...jobs.values()].find(v=>v.clientRequestId===id);return j?clone(j):null},
  put:j=>{if(!token(j?.jobId)||!token(j.clientRequestId))fail(503,"INTEGRITY_MISMATCH");const existing=[...jobs.values()].find(x=>x.clientRequestId===j.clientRequestId&&x.jobId!==j.jobId);if(existing)fail(409,"REPLAY_DETECTED");jobs.set(j.jobId,clone(j));return clone(j)},
  list:()=>[...jobs.values()].map(clone)
 });
}
function makeDomains(state,ctx,surfaces,deps){
 const storage=deps.privateStorage;
 if(!storage||storage instanceof DeterministicPrivateStorage420||!["get","put","delete","has"].every(k=>typeof storage[k]==="function"))fail(503,"DEPENDENCY_UNAVAILABLE");
 if(!deps.creativeKernel||deps.creativeKernel instanceof DeterministicCreativeKernel420)fail(503,"DEPENDENCY_UNAVAILABLE");
 const workspace=hydrate(new ProjectWorkspace420({storage}),state.workspace,fields.workspace);
 const generation=surfaces.createJobManager({store:coordinatorStore(state.jobs)});
 const publication=hydrate(new RegisterPublishCoordinator420({kernel:deps.creativeKernel,production:true,verifyCreativeRights:surfaces.security.verifyCreative}),state.publication,fields.publication);
 const community=hydrate(surfaces.createCommunity(),state.community,fields.community);
 const charts=hydrate(surfaces.createCharts(),state.charts,fields.charts);
 const awards=hydrate(surfaces.createAwards(),state.awards,fields.awards);
 const awardDomain=hydrate(new AwardsDomain420({authority:fn(awards.domain,"authority")}),state.awardDomain,fields.awardDomain);awards.domain=awardDomain;
 const tx=Object.freeze({workspace,generation,publication,community,charts,awards,
  resolveGenerationProvider:req=>fn(deps,"resolveGenerationProvider")(req,ctx),
  preparePublication:req=>fn(deps,"preparePublication")(req,ctx),
  resolveChartCheckpoint:req=>fn(deps,"resolveChartCheckpoint")(req,ctx)});
 return {tx,snapshot:()=>({schemaVersion:version,jobs:state.jobs,...Object.fromEntries(Object.entries(fields).map(([d,names])=>[d,capture(d==="awardDomain"?awardDomain:tx[d],names)]))})};
}
export function createPostgresDomainRuntime420({pool,config,key,dependencies}){
 if(!pool||typeof pool.connect!=="function")fail(503,"DEPENDENCY_UNAVAILABLE");
 const ns=runtimeNamespace(config),crypt=codec(key,ns);
 const ready=fn(dependencies,"checkReady");
 if(!dependencies.privateStorage||dependencies.privateStorage instanceof DeterministicPrivateStorage420||!dependencies.creativeKernel||dependencies.creativeKernel instanceof DeterministicCreativeKernel420)fail(503,"DEPENDENCY_UNAVAILABLE");
 for(const k of ["get","put","delete","has"])fn(dependencies.privateStorage,k);
 for(const k of ["selectOrCreateProfile","registerWork","proposeCredits","finalizeSplit","activateWork","registerRecording","activateRecording","publishMedia","createRelease","addTrack","publishRelease"])fn(dependencies.creativeKernel,k);
 for(const k of ["resolveGenerationProvider","preparePublication","resolveChartCheckpoint"])fn(dependencies,k);
 const scope=ctx=>digest420([ns,ctx.domain==="publication"?"workspace":ctx.domain,ctx.resourceRef]);
 const receiptAAD=(ctx)=>ctx.key+":"+ctx.materialDigest;
 function validateContext(ctx){
  if(!ctx||!token(ctx.domain)||!token(ctx.operation)||!token(ctx.resourceRef)||!hex64(ctx.materialDigest)||typeof ctx.mutation!=="boolean")fail(400,"INVALID_ARGUMENT");
  if(ctx.mutation&&(!token(ctx.actorRef)||!token(ctx.authorizationRef)||!hex64(ctx.key)))fail(403,"FORBIDDEN");
  if(!ctx.mutation&&ctx.key!==null)fail(400,"INVALID_ARGUMENT");
 }
 function externalOwner(state,ctx){
  if(ctx.domain==="generation"){
   const j=state.jobs.get(ctx.resourceRef);
   if(!j||j.actor!==ctx.actorRef)fail(404,"NOT_FOUND");
   return j;
  }
  const p=state.workspace.projects.get(ctx.resourceRef);
  if(!p||p.ownerRef!==ctx.actorRef||p.status==="DELETED")fail(404,"NOT_FOUND");
  return p;
 }
 function externalPreflight(record,ctx){
  if(ctx.material&&digest420(ctx.material)!==ctx.materialDigest)fail(400,"INVALID_ARGUMENT");
  if(ctx.domain==="generation"){
   const states={quote:["DRAFT","QUOTED"],submit:["QUOTED","SUBMITTED","RUNNING","SUCCEEDED"],cancel:["DRAFT","QUOTED","SUBMITTED","RUNNING","SUCCEEDED","FAILED","CANCELLED"]};
   if(!states[ctx.operation]?.includes(record.state))fail(409,"STALE_STATE");
  }else{
   const take=record.takes.get(record.selectedTakeId);
   if(record.status!=="ACTIVE"||!token(ctx.expectedRevision)||record.versionHeadId!==ctx.expectedRevision||!take||take.status!=="COMPLETE"||!take.saved)fail(409,"STALE_STATE");
  }
 }
 async function lockedState(c){
  await schemaVersion(c);
  const r=await c.query("SELECT revision,payload FROM hz_runtime_state WHERE namespace=$1 FOR UPDATE",[ns]);
  if(r.rowCount!==1)fail(503,"DEPENDENCY_UNAVAILABLE");
  return r.rows[0];
 }
 async function prior(c,ctx){
  if(!ctx.mutation)return null;
  const r=await c.query("SELECT material_digest,resource_scope,state,owner,response FROM hz_runtime_receipt WHERE namespace=$1 AND request_key=$2",[ns,ctx.key]);
  const x=r.rows[0];if(!x)return null;
  if(x.material_digest!==ctx.materialDigest||x.resource_scope!==scope(ctx))fail(409,"REPLAY_DETECTED");
  return x;
 }
 async function fence(c,ctx){
  const r=await c.query("SELECT request_key FROM hz_runtime_receipt WHERE namespace=$1 AND resource_scope=$2 AND state='IN_DOUBT'",[ns,scope(ctx)]);
  if(r.rowCount)fail(409,"RECONCILIATION_REQUIRED");
 }
 async function save(c,row,after){
  const revision=String(BigInt(row.revision)+1n);
  const payload=crypt.seal(validateState(after),"state",revision);
  const r=await c.query("UPDATE hz_runtime_state SET revision=$2,payload=$3,updated_at=now() WHERE namespace=$1 AND revision=$4",[ns,revision,payload,row.revision]);
  if(r.rowCount!==1)fail(409,"STALE_STATE");
 }
 async function complete(c,ctx,owner,result){
  const response=crypt.seal(result,"receipt",receiptAAD(ctx));
  if(owner){
   const r=await c.query("UPDATE hz_runtime_receipt SET state='DONE',owner=NULL,response=$3,updated_at=now() WHERE namespace=$1 AND request_key=$2 AND state='IN_DOUBT' AND owner=$4",[ns,ctx.key,response,owner]);
   if(r.rowCount!==1)fail(409,"RECONCILIATION_REQUIRED");
  }else await c.query("INSERT INTO hz_runtime_receipt(namespace,request_key,material_digest,resource_scope,state,response) VALUES($1,$2,$3,$4,'DONE',$5)",[ns,ctx.key,ctx.materialDigest,scope(ctx),response]);
 }
 function decodeReceipt(x,ctx){if(x.state!=="DONE")fail(409,"RECONCILIATION_REQUIRED");return crypt.open(x.response,"receipt",receiptAAD(ctx))}
 async function recoverEffects({limit=8}={}){
  if(!Number.isInteger(limit)||limit<1||limit>32)fail(400,"INVALID_ARGUMENT");
  const observe=fn(dependencies,"observeExternalEffect"),verify=fn(dependencies,"verifyExternalEffect");
  const candidates=await transaction(pool,async c=>(await c.query("SELECT r.request_key,r.material_digest,r.resource_scope,r.owner,e.context FROM hz_runtime_receipt r JOIN hz_runtime_effect e USING(namespace,request_key) WHERE r.namespace=$1 AND r.state='IN_DOUBT' AND r.updated_at < now()-interval '60 seconds' ORDER BY r.updated_at,r.request_key LIMIT $2",[ns,limit])).rows);
  const report={resolved:0,pending:0};
  for(const candidate of candidates){
   const ctx=crypt.open(candidate.context,"effect",candidate.request_key+":"+candidate.material_digest);
   validateContext(ctx);
   if(ctx.key!==candidate.request_key||ctx.materialDigest!==candidate.material_digest||scope(ctx)!==candidate.resource_scope||!effects.has(ctx.domain+":"+ctx.operation)||!ctx.material||digest420(ctx.material)!==ctx.materialDigest){report.pending++;continue}
   const receipt=await observe(Object.freeze(clone(ctx)));
   // NOT_APPLIED means terminal canonical exclusion, not a missing projection.
   // APPLIED must include a positively verified canonical outcome. No effect is
   // replayed by this worker, including after process death.
   if(!receipt||receipt.finality!=="FINALIZED"||!token(receipt.proofRef)||receipt.requestKey!==ctx.key||receipt.materialDigest!==ctx.materialDigest||receipt.actorRef!==ctx.actorRef||receipt.resourceRef!==ctx.resourceRef||receipt.domain!==ctx.domain||receipt.operation!==ctx.operation||!["NOT_APPLIED","APPLIED"].includes(receipt.disposition)||await verify(Object.freeze(clone(ctx)),clone(receipt))!==true){report.pending++;continue}
   const resolved=await transaction(pool,async c=>{
    const row=await lockedState(c),current=await prior(c,ctx);
    if(!current||current.state!=="IN_DOUBT"||current.owner!==candidate.owner)return false;
    const state=validateState(crypt.open(row.payload,"state",String(row.revision))),old=externalOwner(state,ctx);
    let result;
    if(receipt.disposition==="NOT_APPLIED"){
     result={status:"FAILED",data:{code:"RECONCILED_NOT_APPLIED",proofRef:receipt.proofRef},source:"420hz:"+ctx.domain,sourceVersion:"1"};
    }else if(ctx.domain==="generation"){
     const next=receipt.job,allowed={quote:["QUOTED"],submit:["SUBMITTED","RUNNING"],cancel:["CANCELLED"]};
     if(!next||next.jobId!==old.jobId||next.requestDigest!==old.requestDigest||!allowed[ctx.operation]?.includes(next.state))fail(503,"INTEGRITY_MISMATCH");
     const patched={...old,state:next.state,updatedAt:Date.now(),lastError:null};
     if(ctx.operation==="quote"){
      const q=next.quote,p=next.provider;
      if(!q||!p||q.requestDigest!==old.requestDigest||q.clientRequestId!==old.clientRequestId||q.providerId!==p.providerId||q.providerRevision!==p.providerRevision||q.modelId!==p.modelId||q.modelVersion!==p.modelVersion||q.modelId!==ctx.material.payload.modelId||q.modelVersion!==ctx.material.payload.modelVersion||!token(q.quoteId)||!Number.isSafeInteger(q.expiresAt)||!Number.isSafeInteger(q.issuedAt)||q.expiresAt<=q.issuedAt)fail(503,"INTEGRITY_MISMATCH");
      patched.quote=clone(q);patched.provider=clone(p);
     }else if(ctx.operation==="submit"){
      if(!old.quote||!old.provider||!token(next.providerJobRef)||next.quoteId!==old.quote.quoteId||digest420(next.provider)!==digest420(old.provider))fail(503,"INTEGRITY_MISMATCH");
      patched.providerJobRef=next.providerJobRef;patched.submitAttempts=old.submitAttempts+1;
     }else if(old.providerJobRef&&next.providerJobRef!==old.providerJobRef)fail(503,"INTEGRITY_MISMATCH");
     state.jobs.set(old.jobId,patched);await save(c,row,state);
     result={status:["SUBMITTED","RUNNING"].includes(patched.state)?"PENDING":"OK",data:{jobId:patched.jobId,state:patched.state,requestDigest:patched.requestDigest,createdAt:patched.createdAt,updatedAt:patched.updatedAt,deadlineAt:patched.deadlineAt,provider:patched.provider,quote:patched.quote,outputManifest:patched.outputManifest,lastError:null},source:"420hz:generation",sourceVersion:"1"};
    }else{
     // All publication stages must be proven; partial stage receipts cannot
     // become a completed attempt or authorize another external registration.
     const a=receipt.attempt,take=old.takes.get(old.selectedTakeId);
     if(!take||take.takeId!==ctx.material.payload.takeId||old.versionHeadId!==ctx.expectedRevision||!a||a.status!=="PUBLISHED"||!/^hzpublish:[0-9a-f]{64}$/.test(a.requestId)||digest420(a.completedStages)!==digest420(PUBLICATION_STAGES_420)||!a.refs||!["creatorId","workId","recordingId","releaseId","mediaManifestHash","publishedProvenanceCommitment"].every(k=>token(a.refs[k]))||!a.publishedProvenance||a.publishedProvenance.creatorAccountRef!==ctx.actorRef||a.publishedProvenance.publication?.publishedProvenanceCommitment!==a.refs.publishedProvenanceCommitment)fail(503,"INTEGRITY_MISMATCH");
     const existing=state.publication.attempts.get(a.requestId);
     if(existing?.status==="PUBLISHED"&&digest420(existing.refs)!==digest420(a.refs))fail(503,"INTEGRITY_MISMATCH");
     state.publication.attempts.set(a.requestId,clone(a));await save(c,row,state);
     result={status:"OK",data:{requestId:a.requestId,status:a.status,refs:a.refs,completedStages:a.completedStages},source:"420hz:publication",sourceVersion:"1"};
    }
    await complete(c,ctx,current.owner,result);await c.query("DELETE FROM hz_runtime_effect WHERE namespace=$1 AND request_key=$2",[ns,ctx.key]);return true;
   });
   if(resolved)report.resolved++;else report.pending++;
  }
  return report;
 }
 async function pollGeneration({surfaces,limit=8}={}){
  if(!surfaces||!Number.isInteger(limit)||limit<1||limit>32)fail(400,"INVALID_ARGUMENT");
  const jobs=await transaction(pool,async c=>{const row=await lockedState(c),state=validateState(crypt.open(row.payload,"state",String(row.revision)));return [...state.jobs.values()].filter(j=>["SUBMITTED","RUNNING"].includes(j.state)).map(j=>j.jobId).slice(0,limit)});
  let processed=0;
  for(const id of jobs)await transaction(pool,async c=>{
   const row=await lockedState(c),state=validateState(crypt.open(row.payload,"state",String(row.revision))),job=state.jobs.get(id);
   if(!job||!["SUBMITTED","RUNNING"].includes(job.state))return;
   const ctx={domain:"generation",operation:"poll",resourceRef:id,actorRef:job.actor};
   const blocked=await c.query("SELECT 1 FROM hz_runtime_receipt WHERE namespace=$1 AND resource_scope=$2 AND state='IN_DOUBT'",[ns,scope(ctx)]);if(blocked.rowCount)return;
   const d=makeDomains(state,ctx,surfaces,dependencies),provider=await d.tx.resolveGenerationProvider({job:clone(job),operation:"poll"});
   await d.tx.generation.poll(id,provider);await save(c,row,d.snapshot());processed++;
  });
  return processed;
 }
 return Object.freeze({
  recoverEffects,pollGeneration,
  async checkReady(c){
   if(runtimeNamespace(c)!==ns)return false;
   try{await transaction(pool,async db=>{await schemaVersion(db);await db.query("SELECT request_key FROM hz_runtime_effect WHERE namespace=$1 LIMIT 0",[ns]);const r=await db.query("SELECT revision,payload FROM hz_runtime_state WHERE namespace=$1",[ns]);if(r.rowCount!==1)fail(503,"DEPENDENCY_UNAVAILABLE");validateState(crypt.open(r.rows[0].payload,"state",String(r.rows[0].revision)))});return await ready(c)===true}catch{return false}
  },
  async withTransaction(ctx,work,{surfaces}={}){
   validateContext(ctx);if(typeof work!=="function"||!surfaces)fail(503,"DEPENDENCY_UNAVAILABLE");
   let owner=null;
   const external=ctx.mutation&&effects.has(ctx.domain+":"+ctx.operation);
   if(external){
    const claim=await transaction(pool,async c=>{
     const row=await lockedState(c),state=validateState(crypt.open(row.payload,"state",String(row.revision)));
     const record=externalOwner(state,ctx);
     const existing=await prior(c,ctx);if(existing)return {replayed:true,result:decodeReceipt(existing,ctx)};
     externalPreflight(record,ctx);
     await fence(c,ctx);const id=randomUUID();
     await c.query("INSERT INTO hz_runtime_receipt(namespace,request_key,material_digest,resource_scope,state,owner) VALUES($1,$2,$3,$4,'IN_DOUBT',$5)",[ns,ctx.key,ctx.materialDigest,scope(ctx),id]);
     await c.query("INSERT INTO hz_runtime_effect(namespace,request_key,context) VALUES($1,$2,$3)",[ns,ctx.key,crypt.seal(ctx,"effect",receiptAAD(ctx))]);
     return {owner:id};
    });
    if(claim.replayed)return claim.result;
    owner=claim.owner;
   }
   return transaction(pool,async c=>{
    const row=await lockedState(c),existing=await prior(c,ctx);
    if(owner){if(existing?.state!=="IN_DOUBT"||existing.owner!==owner)fail(409,"RECONCILIATION_REQUIRED")}
    else{if(existing)return decodeReceipt(existing,ctx);await fence(c,ctx)}
    const state=validateState(crypt.open(row.payload,"state",String(row.revision)));
    const domain=makeDomains(state,ctx,surfaces,dependencies);
    const result=await work(domain.tx);
    if(!result||!["OK","ACCEPTED","PENDING","PARTIAL","REJECTED","FAILED"].includes(result.status)||result.source!=="420hz:"+ctx.domain||result.sourceVersion!=="1")fail(503,"DEPENDENCY_MISMATCH");
    if(ctx.mutation){
     await save(c,row,domain.snapshot());
     // A failed/partial external response is not proof that the side effect did
     // not happen. Keep its durable fence until canonical reconciliation.
     if(!owner||["OK","ACCEPTED","PENDING"].includes(result.status)){await complete(c,ctx,owner,result);if(owner)await c.query("DELETE FROM hz_runtime_effect WHERE namespace=$1 AND request_key=$2",[ns,ctx.key]);}
    }
    return result;
   });
  }
 });
}
export function bindPostgresRuntime420(config,bindings,env){
 if(!config.production)return bindings;
 const deps=bindings.domainDependencies;
 if(!deps)fail(503,"DEPENDENCY_UNAVAILABLE");
 fn(deps,"observeExternalEffect");fn(deps,"verifyExternalEffect");
 const options=postgresOptions(env),pool=createRuntimePool(options),close=fn(bindings,"close");
 let runtime;try{runtime=createPostgresDomainRuntime420({pool,config,key:options.key,dependencies:deps})}catch(e){void pool.end();throw e}
 return Object.freeze({...bindings,domainRuntime:runtime,workers:Object.freeze({...bindings.workers,generationReconcile:async ({surfaces})=>{await runtime.recoverEffects();await runtime.pollGeneration({surfaces})}}),close:async()=>{try{await close()}finally{await pool.end()}}});
}
