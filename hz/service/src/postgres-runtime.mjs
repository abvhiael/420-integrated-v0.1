import pg from "pg";
import {createAdmission420} from "./admission.mjs";
import {recordCrossServiceFacts420,buildCrossServiceSnapshot420,stageCrossServiceSnapshot420,signCrossServiceView420} from "./cross-service-runtime.mjs";
import {canonicalChartView420} from "../../generate/src/charts.js";
import {createCipheriv,createDecipheriv,randomBytes,randomUUID,createHash,createHmac,timingSafeEqual} from "node:crypto";
import {serialize,deserialize} from "node:v8";
import {isDeepStrictEqual} from "node:util";
import {readFile} from "node:fs/promises";
import {digest420} from "../../generate/src/schema.js";
import {ProjectWorkspace420,DeterministicPrivateStorage420} from "../../generate/src/project-workspace.js";
import {RegisterPublishCoordinator420,DeterministicCreativeKernel420,PUBLICATION_STAGES_420} from "../../generate/src/register-publish.js";
import {AwardsDomain420} from "../../generate/src/awards.js";
import {AwardPrizes420} from "../../generate/src/award-prizes.js";
import {createAwardLifecycle420} from "./award-lifecycle.mjs";
import {ComputeMarketGenerationProvider420} from "../../generate/src/compute-adapter.js";
import {CanonicalComputeGenerationProvider420,financialClosed420} from "./compute-execution.mjs";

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
 awardDomain:["programs","seasons","categories","policies","nominations","ballots","votes","results","badges"],
 prizes:["schedules","records","keys","reserve"],
 compute:["quotes","bindings"],
 crossService:["facts","snapshots","deliveries"]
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
// Header commits the exact ordered record sets; individual records are encrypted
// independently. Keeping the namespace lock preserves existing cross-domain
// invariants while eliminating the aggregate encrypted-state size ceiling.
const collections=["jobs",...Object.entries(fields).flatMap(([d,names])=>names.map(n=>d+"."+n))];
const recordTable="hz_runtime_record",projectionTable="hz_runtime_projection";
const tableFor=collection=>collection==="charts.history"?projectionTable:recordTable;
const sha256=bytes=>createHash("sha256").update(bytes).digest("hex");
function indexKey(key,namespace,collection,value){
 if(typeof value!=="string"||value.length>16384)fail(503,"INTEGRITY_MISMATCH");
 return createHmac("sha256",key).update(JSON.stringify(["hz-r07-index-v2",namespace,collection,value])).digest("hex");
}
function collectionValue(state,collection){if(collection==="jobs")return state.jobs;const [d,n]=collection.split(".");return state[d][n]}
function entriesFor(state,collection){
 const v=collectionValue(state,collection);
 if(v instanceof Map)return [...v.entries()];
 if(v instanceof Set)return [...v].map(x=>[x,true]);
 if(Array.isArray(v))return v.map((x,i)=>[String(i),x]);
 return [["value",v]];
}
function roots(rows){
 const order=(a,b)=>a.collection<b.collection?-1:a.collection>b.collection?1:a.record_key<b.record_key?-1:a.record_key>b.record_key?1:0;
 const root=table=>{const h=createHash("sha256");const rs=rows.filter(x=>tableFor(x.collection)===table).sort(order);for(const x of rs)h.update(JSON.stringify([x.collection,x.record_key,String(x.position),x.uniqueness_key??null,sha256(x.payload)])+"\n");return {count:rs.length,digest:h.digest("hex")}};
 return {layout:2,canonical:root(recordTable),projection:root(projectionTable)};
}
async function selectRecords(c,ns){
 const a=await c.query("SELECT collection,record_key,position,payload,uniqueness_key FROM hz_runtime_record WHERE namespace=$1 ORDER BY collection,position,record_key",[ns]);
 const b=await c.query("SELECT collection,record_key,position,payload,uniqueness_key FROM hz_runtime_projection WHERE namespace=$1 ORDER BY collection,position,record_key",[ns]);
 return [...a.rows,...b.rows];
}
function unpackRows(rows,crypt,key,ns,meta){
 if(meta?.layout!==2||JSON.stringify(roots(rows))!==JSON.stringify(meta))fail(503,"INTEGRITY_MISMATCH");
 const state=emptyState(),positions=new Map();
 for(const row of [...rows].sort((a,b)=>a.collection.localeCompare(b.collection)||Number(BigInt(a.position)-BigInt(b.position)))){
  const collection=row.collection;
  if(!collections.includes(collection)||BigInt(row.position)!==BigInt(positions.get(collection)??0))fail(503,"INTEGRITY_MISMATCH");
  positions.set(collection,(positions.get(collection)??0)+1);
  const entry=crypt.open(row.payload,"record-v2",collection+":"+row.record_key);
  if(!Array.isArray(entry)||entry.length!==2||indexKey(key,ns,collection,entry[0])!==row.record_key)fail(503,"INTEGRITY_MISMATCH");
  const [id,value]=entry,v=collectionValue(state,collection);
  const unique=collection==="jobs"?indexKey(key,ns,"jobs.clientRequestId",value?.clientRequestId):null;
  if(unique!==(row.uniqueness_key??null)||collection==="jobs"&&value.jobId!==id)fail(503,"INTEGRITY_MISMATCH");
  if(v instanceof Map){if(v.has(id))fail(503,"INTEGRITY_MISMATCH");v.set(id,value)}
  else if(v instanceof Set){if(value!==true||v.has(id))fail(503,"INTEGRITY_MISMATCH");v.add(id)}
  else if(Array.isArray(v)){if(id!==String(v.length))fail(503,"INTEGRITY_MISMATCH");v.push(value)}
  else{if(id!=="value"||positions.get(collection)!==1)fail(503,"INTEGRITY_MISMATCH");const [d,n]=collection.split(".");state[d][n]=value}
  row.entry=deserialize(serialize(entry));
 }
 if(positions.get("community.sequence")!==1)fail(503,"INTEGRITY_MISMATCH");
 return validateState(state);
}
async function loadNormalized(c,row,crypt,key,ns){
 const meta=crypt.open(row.payload,"state",String(row.revision));
 if(meta?.layout!==2)fail(503,"MIGRATION_REQUIRED");
 const records=await selectRecords(c,ns);
 return {...row,records,state:unpackRows(records,crypt,key,ns,meta)};
}
// V8 serialization is not canonical for equal values. Compare the actual
// persisted value graph, retaining object/Map/Set order and alias relationships.
function sameRecordValue(a,b,left=new WeakMap(),right=new WeakMap()){
 if(Object.is(a,b))return true;
 if(a===null||b===null||typeof a!=="object"||typeof b!=="object"||Object.getPrototypeOf(a)!==Object.getPrototypeOf(b))return false;
 if(left.has(a)||right.has(b))return left.get(a)===b&&right.get(b)===a;
 left.set(a,b);right.set(b,a);
 if(a instanceof Map||a instanceof Set){
  if(a.size!==b.size)return false;
  const bi=b[Symbol.iterator]();
  for(const v of a)if(!sameRecordValue(v,bi.next().value,left,right))return false;
  return true;
 }
 if(Array.isArray(a)||Object.getPrototypeOf(a)===Object.prototype||Object.getPrototypeOf(a)===null){
  if(Array.isArray(a)&&a.length!==b.length)return false;
  const ak=Object.keys(a),bk=Object.keys(b);
  return ak.length===bk.length&&ak.every((k,i)=>k===bk[i]&&sameRecordValue(a[k],b[k],left,right));
 }
 return isDeepStrictEqual(a,b);
}
function materializeRecords(state,previous,crypt,key,ns){
 validateState(state);
 const old=new Map(previous.map(x=>[x.collection+":"+x.record_key,x])),rows=[],changed=[];
 for(const collection of collections){
  let position=0;
  for(const entry of entriesFor(state,collection)){
   const record_key=indexKey(key,ns,collection,entry[0]),k=collection+":"+record_key,before=old.get(k);
   const uniqueness_key=collection==="jobs"?indexKey(key,ns,"jobs.clientRequestId",entry[1]?.clientRequestId):null;
   if(collection==="jobs"&&entry[1].jobId!==entry[0])fail(503,"INTEGRITY_MISMATCH");
   const same=before&&sameRecordValue(before.entry,entry);
   const row={collection,record_key,position:String(position++),payload:same?before.payload:crypt.seal(entry,"record-v2",k),uniqueness_key,entry};
   rows.push(row);if(!same||String(before.position)!==row.position||before.uniqueness_key!==uniqueness_key)changed.push(row);old.delete(k);
  }
 }
 return {rows,changed,deleted:[...old.values()]};
}
async function applyRecords(c,ns,changed,deleted){
 for(const table of [recordTable,projectionTable]){
  const remove=deleted.filter(x=>tableFor(x.collection)===table);
  for(let i=0;i<remove.length;i+=200){const a=remove.slice(i,i+200);await c.query("DELETE FROM "+table+" r USING unnest($2::text[],$3::text[]) d(collection,record_key) WHERE r.namespace=$1 AND r.collection=d.collection AND r.record_key=d.record_key",[ns,a.map(x=>x.collection),a.map(x=>x.record_key)])}
  const updates=changed.filter(x=>tableFor(x.collection)===table);
  for(let i=0;i<updates.length;i+=100){const a=updates.slice(i,i+100);await c.query("INSERT INTO "+table+"(namespace,collection,record_key,position,payload,uniqueness_key) SELECT $1,u.* FROM unnest($2::text[],$3::text[],$4::bigint[],$5::bytea[],$6::text[]) u(collection,record_key,position,payload,uniqueness_key) ON CONFLICT(namespace,collection,record_key) DO UPDATE SET position=excluded.position,payload=excluded.payload,uniqueness_key=excluded.uniqueness_key",[ns,a.map(x=>x.collection),a.map(x=>x.record_key),a.map(x=>x.position),a.map(x=>x.payload),a.map(x=>x.uniqueness_key)])}
 }
}
async function persistRecords(c,row,after,crypt,key,ns){
 const revision=String(BigInt(row.revision)+1n),m=materializeRecords(after,row.records,crypt,key,ns);
 await applyRecords(c,ns,m.changed,m.deleted);
 const payload=crypt.seal(roots(m.rows),"state",revision);
 const r=await c.query("UPDATE hz_runtime_state SET revision=$2,payload=$3,updated_at=now() WHERE namespace=$1 AND revision=$4",[ns,revision,payload,row.revision]);
 if(r.rowCount!==1)fail(409,"STALE_STATE");
}

async function schemaVersion(c){
 const x=await c.query("SELECT version FROM hz_runtime_schema WHERE singleton=true");
 if(x.rowCount!==1||x.rows[0].version!==version)fail(503,"DEPENDENCY_MISMATCH");
}
export async function migrateRuntime420({pool,config,key}){
 const ns=runtimeNamespace(config),crypt=codec(key,ns),sql=await readFile(new URL("../sql/001-runtime.sql",import.meta.url),"utf8"),normalized=await readFile(new URL("../sql/002-normalized-runtime.sql",import.meta.url),"utf8");
 await transaction(pool,async c=>{
  await c.query("SELECT pg_advisory_xact_lock(420,6007)");
  await c.query(sql);await c.query(normalized);await c.query(await readFile(new URL("../sql/003-cross-service.sql",import.meta.url),"utf8"));await c.query(await readFile(new URL("../sql/004-admission.sql",import.meta.url),"utf8"));await schemaVersion(c);
  await c.query("INSERT INTO hz_runtime_state(namespace,revision,payload) VALUES($1,0,$2) ON CONFLICT DO NOTHING",[ns,crypt.seal(emptyState(),"state","0")]);
  const row=(await c.query("SELECT revision,payload FROM hz_runtime_state WHERE namespace=$1 FOR UPDATE",[ns])).rows[0];
  const legacy=crypt.open(row.payload,"state",String(row.revision));
  if(legacy?.layout===2){await loadNormalized(c,row,crypt,key,ns);return}
  // Only the two newly introduced collections may be absent in v1.
  legacy.prizes??=emptyState().prizes;legacy.compute??=emptyState().compute;legacy.crossService??=emptyState().crossService;
  validateState(legacy);if((await selectRecords(c,ns)).length)fail(503,"INTEGRITY_MISMATCH");
  await persistRecords(c,{...row,records:[]},legacy,crypt,key,ns);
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
function makeDomains(state,ctx,surfaces,deps,awardClock=Date.now){
 const storage=deps.privateStorage;
 if(!storage||storage instanceof DeterministicPrivateStorage420||!["get","put","delete","has"].every(k=>typeof storage[k]==="function"))fail(503,"DEPENDENCY_UNAVAILABLE");
 if(!deps.canonicalPublication&&(!deps.creativeKernel||deps.creativeKernel instanceof DeterministicCreativeKernel420))fail(503,"DEPENDENCY_UNAVAILABLE");
 const workspace=hydrate(new ProjectWorkspace420({storage}),state.workspace,fields.workspace);
 const generation=surfaces.createJobManager({store:coordinatorStore(state.jobs)});
 const publication=deps.canonicalPublication?{attempts:state.publication.attempts}:hydrate(new RegisterPublishCoordinator420({kernel:deps.creativeKernel,production:true,verifyCreativeRights:surfaces.security.verifyCreative}),state.publication,fields.publication);
 const community=hydrate(surfaces.createCommunity(),state.community,fields.community);
 const charts=hydrate(surfaces.createCharts(),state.charts,fields.charts);
 const awards=hydrate(surfaces.createAwards(),state.awards,fields.awards);
 const awardDomain=hydrate(new AwardsDomain420({authority:deps.awardAuthority?(actor=>actor==="admin"):fn(awards.domain,"authority")}),state.awardDomain,fields.awardDomain);awards.domain=awardDomain;
 // Hydrate prize schedules/plans/outcomes through the real prize domain;
 // settlement authority remains a separate external-effect boundary (HZ-R14).
 let prizes=null;
 if(deps.prizeAuthorities||deps.awardAuthority){
  const a=deps.awardAuthority?{authorize:(actor)=>actor==="admin",source:()=>null,compliance:()=>({eligible:false})}:deps.prizeAuthorities;
  prizes=hydrate(new AwardPrizes420({domain:awardDomain,authorize:fn(a,"authorize"),source:fn(a,"source"),compliance:fn(a,"compliance"),pay:()=>fail(503,"EXTERNAL_SETTLEMENT_REQUIRES_QUALIFIED_AUTHORITY")}),state.prizes,fields.prizes);
 }
 const providers=new Map();
 async function resolveGenerationProvider(req){
  const supplied=await fn(deps,"resolveGenerationProvider")(req,ctx);
  if(deps.canonicalCompute===true&&!(supplied instanceof CanonicalComputeGenerationProvider420))fail(503,"DEPENDENCY_MISMATCH");
  if(!(supplied instanceof ComputeMarketGenerationProvider420))return supplied;
  const prefix=JSON.stringify([supplied.chainId,supplied.computeGraphHash,supplied.adapterRevision])+":";
  if(providers.has(prefix))return providers.get(prefix);
  // An isolated adapter instance; never expose or mutate process-local provider maps.
  const provider=Object.assign(Object.create(Object.getPrototypeOf(supplied)),supplied);
  for(const field of ["quotes","bindings"])provider[field]=new Map([...state.compute[field]].filter(([k])=>k.startsWith(prefix)).map(([k,v])=>[k.slice(prefix.length),clone(v)]));
  provider.cachedDescriptor=null;providers.set(prefix,provider);return provider;
 }
 const prizeSurface=prizes?Object.freeze({schedule:prizes.schedule.bind(prizes),plan:prizes.plan.bind(prizes),publicAccounting:prizes.publicAccounting.bind(prizes)}):null;
 const awardLifecycle=deps.awardAuthority?createAwardLifecycle420({awards,prizes,authority:deps.awardAuthority,clock:awardClock,request:ctx}):null;
 const tx=Object.freeze({workspace,generation,publication,community,charts,awards,prizes:prizeSurface,awardLifecycle,
  resolveGenerationProvider,
  loadGenerationArtifact:async(job,item)=>{
   if(job.actor!==ctx.actorRef||job.projectId!==ctx.resourceRef||job.state!=="SUCCEEDED")fail(403,"FORBIDDEN");
   const binding=[...state.compute.bindings.values()].find(b=>b.providerJobRef===job.providerJobRef&&b.expected?.actor===job.actor);
   if(!binding)fail(503,"DEPENDENCY_UNAVAILABLE");
   return fn(deps,"loadGenerationArtifact")(job,item,binding.expected);
  },
  ...(deps.canonicalPublication?{canonicalPublish:async({project,take,metadata})=>deps.canonicalPublication.advance({attempts:publication.attempts,ctx,project,take,metadata,job:state.jobs.get(take.jobId),verifyRights:surfaces.security.verifyCreative,loadMaster:async index=>Buffer.from((await workspace.readArtifact(project.projectId,ctx.actorRef,take.takeId,index)).contentBase64,"base64")}),publicationStatus:({projectId,takeId})=>deps.canonicalPublication.status(publication.attempts,ctx.actorRef,projectId,takeId)}:{}),
  preparePublication:req=>fn(deps,"preparePublication")(req,ctx),
  resolveChartCheckpoint:req=>fn(deps,"resolveChartCheckpoint")(req,ctx),
  ...(deps.canonicalChartSource?{canonicalChartRead:async(op,request)=>{
   const batch=await deps.canonicalChartSource.load({checkpoint:request.checkpoint??null,delivery:id=>charts.events.get("canonical-delivery:"+id)??null});
   const view=canonicalChartView420(batch,{history:charts.history});
   if(op==="discover")return {data:view.discover(request.filters),sourceCheckpoint:batch.checkpoint};
   const result=view.snapshot(request);
   const key="canonical-chart-input:"+batch.inputCommitment,prior=charts.events.get(key);
   if(prior&&JSON.stringify(prior)!==JSON.stringify(batch))fail(503,"INTEGRITY_MISMATCH");
   if(!prior)charts.events.set(key,structuredClone(batch));
   const factKey="canonical-chart-snapshot:"+result.snapshotId,definition={inputCommitment:batch.inputCommitment,family:result.family,window:result.window,windowEnd:result.windowEnd,resultCommitment:result.resultCommitment,supersedes:result.supersedes,snapshotId:result.snapshotId,supersedesSnapshotId:result.supersedesSnapshotId};
   const old=charts.events.get(factKey);
   if(old&&!isDeepStrictEqual(old,definition))fail(503,"INTEGRITY_MISMATCH");if(!old)charts.events.set(factKey,definition);
   return {data:result,sourceCheckpoint:batch.checkpoint};
  }}:{})});
 return {tx,snapshot:()=>{
  for(const [prefix,provider] of providers)for(const field of ["quotes","bindings"]){
   for(const k of [...state.compute[field].keys()])if(k.startsWith(prefix))state.compute[field].delete(k);
   for(const [k,v] of provider[field])state.compute[field].set(prefix+k,clone(v));
  }
  return {schemaVersion:version,jobs:state.jobs,...Object.fromEntries(Object.entries(fields).map(([d,names])=>[d,d==="crossService"?state.crossService:d==="compute"?state.compute:d==="prizes"?(prizes?capture(prizes,names):state.prizes):capture(d==="awardDomain"?awardDomain:tx[d],names)]))};
 }};
}
export function createPostgresDomainRuntime420({pool,config,key,dependencies,awardClock=Date.now}){
 if(!pool||typeof pool.connect!=="function")fail(503,"DEPENDENCY_UNAVAILABLE");
 const ns=runtimeNamespace(config),crypt=codec(key,ns);
 const ready=fn(dependencies,"checkReady");
 if(!dependencies.privateStorage||dependencies.privateStorage instanceof DeterministicPrivateStorage420||!dependencies.canonicalPublication&&(!dependencies.creativeKernel||dependencies.creativeKernel instanceof DeterministicCreativeKernel420))fail(503,"DEPENDENCY_UNAVAILABLE");
 for(const k of ["get","put","delete","has"])fn(dependencies.privateStorage,k);
 if(dependencies.canonicalPublication){for(const k of ["advance","recover","status","checkReady"])fn(dependencies.canonicalPublication,k)}else{for(const k of ["selectOrCreateProfile","registerWork","proposeCredits","finalizeSplit","activateWork","registerRecording","activateRecording","publishMedia","createRelease","addTrack","publishRelease"])fn(dependencies.creativeKernel,k);fn(dependencies,"preparePublication")}
 for(const k of ["resolveGenerationProvider","resolveChartCheckpoint"])fn(dependencies,k);
 if(dependencies.canonicalChartSource)fn(dependencies.canonicalChartSource,"load");
 const scope=ctx=>digest420([ns,ctx.domain==="publication"?"workspace":ctx.domain,ctx.resourceRef]);
 const receiptAAD=(ctx)=>ctx.key+":"+ctx.materialDigest;
 function validateContext(ctx){
  if(!ctx||!token(ctx.domain)||!token(ctx.operation)||!token(ctx.resourceRef)||!hex64(ctx.materialDigest)||typeof ctx.mutation!=="boolean")fail(400,"INVALID_ARGUMENT");
  if(ctx.mutation&&(!token(ctx.actorRef)||!token(ctx.authorizationRef)||!hex64(ctx.key)))fail(403,"FORBIDDEN");
  if(!ctx.mutation&&ctx.key!==null)fail(400,"INVALID_ARGUMENT");
 }
 function externalOwner(state,ctx,{reconcile=false}={}){
  if(ctx.domain==="generation"){
   const j=state.jobs.get(ctx.resourceRef);
   if(!j||j.actor!==ctx.actorRef)fail(404,"NOT_FOUND");
   if(j.projectId&&!reconcile){const project=state.workspace.projects.get(j.projectId);if(!project||project.ownerRef!==ctx.actorRef||project.status==="DELETED"||project.status==="ARCHIVED"&&project.archiveExpiresAt<=Date.now())fail(404,"NOT_FOUND");if(ctx.operation!=="cancel"&&project.status!=="ACTIVE")fail(409,"STALE_STATE");}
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
  return loadNormalized(c,r.rows[0],crypt,key,ns);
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
 async function redactRevoked(c,state,projectId,actorRef){
  const jobIds=[];
  for(const a of state.publication.attempts.values())if(a.projectId===projectId&&a.actorRef===actorRef&&a.status==="RUNNING"){a.revoked=true;if(!a.pending)a.status="REVOKED"}
  for(const j of state.jobs.values())if(j.projectId===projectId&&j.actor===actorRef){
   jobIds.push(j.jobId);j.privateRevoked=true;j.request={mode:j.request?.mode??"VOCAL"};j.rightsProof=null;j.outputManifest=null;
  }
  const accountScope=scope({domain:"workspace",resourceRef:actorRef}),scopes=[accountScope,scope({domain:"workspace",resourceRef:projectId}),scope({domain:"generation",resourceRef:projectId}),...jobIds.map(resourceRef=>scope({domain:"generation",resourceRef}))];
  const rows=(await c.query("SELECT request_key,material_digest,resource_scope,response FROM hz_runtime_receipt WHERE namespace=$1 AND state='DONE' AND resource_scope=ANY($2::text[])",[ns,scopes])).rows;
  for(const r of rows){
   const aad=r.request_key+":"+r.material_digest,prior=crypt.open(r.response,"receipt",aad);
   if(r.resource_scope===accountScope&&prior.data?.projectId!==projectId||prior.data?.tombstoned===true)continue;
   const safe={status:"REJECTED",source:prior.source,sourceVersion:prior.sourceVersion,data:{projectId,revoked:true}};
   await c.query("UPDATE hz_runtime_receipt SET response=$3,updated_at=now() WHERE namespace=$1 AND request_key=$2",[ns,r.request_key,crypt.seal(safe,"receipt",aad)]);
  }
 }
 async function save(c,row,after){
  if(dependencies.crossServiceProjection)recordCrossServiceFacts420(after);
  await persistRecords(c,row,after,crypt,key,ns);
 }
 async function complete(c,ctx,owner,result){
  const response=crypt.seal(result,"receipt",receiptAAD(ctx));
  if(owner){
   const r=await c.query("UPDATE hz_runtime_receipt SET state='DONE',owner=NULL,response=$3,updated_at=now() WHERE namespace=$1 AND request_key=$2 AND state='IN_DOUBT' AND owner=$4",[ns,ctx.key,response,owner]);
   if(r.rowCount!==1)fail(409,"RECONCILIATION_REQUIRED");
  }else await c.query("INSERT INTO hz_runtime_receipt(namespace,request_key,material_digest,resource_scope,state,response) VALUES($1,$2,$3,$4,'DONE',$5)",[ns,ctx.key,ctx.materialDigest,scope(ctx),response]);
 }
 function decodeReceipt(x,ctx,state){
  if(x.state!=="DONE")fail(409,"RECONCILIATION_REQUIRED");
  const result=crypt.open(x.response,"receipt",receiptAAD(ctx));
  const id=ctx.domain==="generation"?(state.jobs.get(ctx.resourceRef)?.projectId??result.data?.projectId):(ctx.domain==="workspace"||ctx.domain==="publication")?(result.data?.projectId??ctx.resourceRef):null;
  const project=id?state.workspace.projects.get(id):null;
  if(id&&(state.workspace.deletedProjectIds.has(id)||project?.status==="ARCHIVED"&&project.archiveExpiresAt<=Date.now())&&!(ctx.domain==="workspace"&&ctx.operation==="delete"))fail(404,"NOT_FOUND");
  if(ctx.domain==="workspace"&&ctx.operation==="export"&&result.data?.expiresAt<=Date.now())fail(404,"NOT_FOUND");
  return result;
 }
 async function recoverEffects({limit=8}={}){
  if(!Number.isInteger(limit)||limit<1||limit>32)fail(400,"INVALID_ARGUMENT");
  const observe=fn(dependencies,"observeExternalEffect"),verify=fn(dependencies,"verifyExternalEffect");
  const candidates=await transaction(pool,async c=>(await c.query("SELECT r.request_key,r.material_digest,r.resource_scope,r.owner,e.context FROM hz_runtime_receipt r JOIN hz_runtime_effect e USING(namespace,request_key) WHERE r.namespace=$1 AND r.state='IN_DOUBT' AND r.updated_at < now()-interval '60 seconds' ORDER BY r.updated_at,r.request_key LIMIT $2",[ns,limit])).rows);
  const report={resolved:0,pending:0};
  for(const candidate of candidates){
   const ctx=crypt.open(candidate.context,"effect",candidate.request_key+":"+candidate.material_digest);
   validateContext(ctx);
   if(ctx.key!==candidate.request_key||ctx.materialDigest!==candidate.material_digest||scope(ctx)!==candidate.resource_scope||!effects.has(ctx.domain+":"+ctx.operation)||!ctx.material||digest420(ctx.material)!==ctx.materialDigest){report.pending++;continue}
   const canonicalCompute=dependencies.canonicalCompute===true&&ctx.domain==="generation"&&["submit","cancel"].includes(ctx.operation);
   const receipt=canonicalCompute?await transaction(pool,async c=>{const row=await lockedState(c);return fn(dependencies,"recoverComputeEffect")(clone(ctx),row.state)}):await observe(Object.freeze(clone(ctx)));
   // NOT_APPLIED means terminal canonical exclusion, not a missing projection.
   // APPLIED must include a positively verified canonical outcome. No effect is
   // replayed by this worker, including after process death.
   if(!receipt||receipt.finality!=="FINALIZED"||!token(receipt.proofRef)||receipt.requestKey!==ctx.key||receipt.materialDigest!==ctx.materialDigest||receipt.actorRef!==ctx.actorRef||receipt.resourceRef!==ctx.resourceRef||receipt.domain!==ctx.domain||receipt.operation!==ctx.operation||!["NOT_APPLIED","APPLIED"].includes(receipt.disposition)||!canonicalCompute&&await verify(Object.freeze(clone(ctx)),clone(receipt))!==true){report.pending++;continue}
   const resolved=await transaction(pool,async c=>{
    const row=await lockedState(c),current=await prior(c,ctx);
    if(!current||current.state!=="IN_DOUBT"||current.owner!==candidate.owner)return false;
    const state=row.state,old=externalOwner(state,ctx,{reconcile:true});
    let result;
    if(receipt.disposition==="NOT_APPLIED"){
     result={status:"FAILED",data:{code:"RECONCILED_NOT_APPLIED",proofRef:receipt.proofRef},source:"420hz:"+ctx.domain,sourceVersion:"1"};
    }else if(ctx.domain==="generation"){
     const next=receipt.job,allowed={quote:["QUOTED"],submit:canonicalCompute?["SUBMITTED","RUNNING","FAILED","CANCELLED"]:["SUBMITTED","RUNNING"],cancel:canonicalCompute?["CANCELLED","FAILED"]:["CANCELLED"]};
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
     if(canonicalCompute){const cb=receipt.computeBinding;if(!cb||typeof cb.key!=="string"||!cb.key.endsWith(":"+next.providerJobRef)||cb.value?.providerJobRef!==next.providerJobRef||cb.value.expected?.actor!==ctx.actorRef||cb.value.expected?.requestDigest!==old.requestDigest)fail(503,"INTEGRITY_MISMATCH");state.compute.bindings.set(cb.key,clone(cb.value));patched.executionEvidence=clone(cb.value.evidence);}
     state.jobs.set(old.jobId,patched);await save(c,row,state);
     result={status:["SUBMITTED","RUNNING"].includes(patched.state)?"PENDING":"OK",data:{jobId:patched.jobId,projectId:patched.projectId??null,providerJobRef:patched.providerJobRef??null,state:patched.state,requestDigest:patched.requestDigest,createdAt:patched.createdAt,updatedAt:patched.updatedAt,deadlineAt:patched.deadlineAt,provider:patched.provider,quote:patched.quote,outputManifest:patched.outputManifest,executionEvidence:patched.executionEvidence??null,lastError:null},source:"420hz:generation",sourceVersion:"1"};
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
  const jobs=await transaction(pool,async c=>{const row=await lockedState(c),state=row.state;return [...state.jobs.values()].filter(j=>["SUBMITTED","RUNNING"].includes(j.state)||dependencies.canonicalCompute===true&&j.providerJobRef&&!financialClosed420(j.executionEvidence)&&[...state.compute.bindings.values()].some(b=>b.providerJobRef===j.providerJobRef&&b.expected)).map(j=>j.jobId).slice(0,limit)});
  let processed=0;
  for(const id of jobs)await transaction(pool,async c=>{
   const row=await lockedState(c),state=row.state,job=state.jobs.get(id);
   if(!job||!["SUBMITTED","RUNNING"].includes(job.state)&&!(dependencies.canonicalCompute===true&&job.providerJobRef&&!financialClosed420(job.executionEvidence)))return;
   const ctx={domain:"generation",operation:"poll",resourceRef:id,actorRef:job.actor};
   const blocked=await c.query("SELECT 1 FROM hz_runtime_receipt WHERE namespace=$1 AND resource_scope=$2 AND state='IN_DOUBT'",[ns,scope(ctx)]);if(blocked.rowCount)return;
   const d=makeDomains(state,ctx,surfaces,dependencies),provider=await d.tx.resolveGenerationProvider({job:clone(job),operation:"poll"});
   if(provider instanceof CanonicalComputeGenerationProvider420){state.jobs.set(id,await provider.reconcileJob(job,d.tx.generation));}else await d.tx.generation.poll(id,provider);
   await save(c,row,d.snapshot());processed++;
  });
  return processed;
 }
 return Object.freeze({
  recoverEffects,pollGeneration,
  async recordQualifiedDelivery(record){
   const hex=(x,n)=>typeof x==="string"&&new RegExp("^0x[0-9a-f]{"+n+"}$").test(x)&&!/^0x0+$/.test(x);
   if(!dependencies.canonicalChartSource||!record||!hex(record.sessionId,64)||!hex(record.listener,64)||!/^([1-9][0-9]{0,77})$/.test(record.release)||!/^([1-9][0-9]{0,77})$/.test(record.recording)||!/^([1-9][0-9]{0,77})$/.test(record.revision)||!Number.isSafeInteger(record.durationMs)||record.durationMs<=0||!hex(record.sourceRef,64)||!hex64(record.sha256)||!Number.isSafeInteger(record.deliveredBytes)||record.deliveredBytes<=0||record.deliveredBytes!==record.totalBytes||record.totalBytes>33554432)fail(503,"INTEGRITY_MISMATCH");
   const value={sessionId:record.sessionId,listener:record.listener,release:record.release,recording:record.recording,revision:record.revision,durationMs:record.durationMs,sourceRef:record.sourceRef,sha256:record.sha256,deliveredBytes:record.deliveredBytes,totalBytes:record.totalBytes};
   return transaction(pool,async c=>{const row=await lockedState(c),k="canonical-delivery:"+record.sessionId,old=row.state.charts.events.get(k);if(old){if(!isDeepStrictEqual(old,value))fail(409,"CONFLICT");return false}row.state.charts.events.set(k,value);await save(c,row,row.state);return true});
  },
  async reconcileCrossService({surfaces}){
   const dep=dependencies.crossServiceProjection;if(!dep||!dependencies.canonicalChartSource)fail(503,"DEPENDENCY_UNAVAILABLE");
   const seed=await transaction(pool,async c=>{const row=await lockedState(c);return {revision:String(row.revision),delivery:new Map([...row.state.charts.events].filter(([k])=>k.startsWith("canonical-delivery:"))),prizes:clone([...row.state.prizes.records.values()])}});
   const batch=await dependencies.canonicalChartSource.load({delivery:id=>seed.delivery.get("canonical-delivery:"+id)??null,indexed:dep.indexer.batch()});
   const confirmedPrizes=new Set();
   for(const prize of seed.prizes){
    if(prize.status!=="SETTLED"||!(prize.totalMinor>0))continue;
    const outcomes=prize.outcomes??[];let total=0,valid=outcomes.length>0;
    for(const outcome of outcomes){if(!Number.isSafeInteger(outcome.amountMinor)||outcome.amountMinor<0||outcome.status!=="SETTLED"){valid=false;break}if(outcome.amountMinor>0&&(!outcome.nativeReceipt||!await dep.verifyPrizeReceipt(outcome.nativeReceipt))){valid=false;break}total+=outcome.amountMinor}
    if(valid&&total===prize.totalMinor&&total===prize.settledMinor)confirmedPrizes.add(prize.id);
   }
   const snapshot=await transaction(pool,async c=>{
    const row=await lockedState(c);if(String(row.revision)!==seed.revision)fail(409,"STALE_STATE");
    recordCrossServiceFacts420(row.state);
    const community=hydrate(surfaces.createCommunity(),row.state.community,fields.community).projection(null);
    const snap=buildCrossServiceSnapshot420({config,state:row.state,batch,community,confirmedPrizes});
    const next=stageCrossServiceSnapshot420(row.state,snap,String(BigInt(row.revision)+1n));
    await persistRecords(c,row,row.state,crypt,key,ns);return clone(next);
   });
   for(const role of ["public","notifications"]){
    const pending=await transaction(pool,async c=>{const row=await lockedState(c),cur=row.state.crossService.snapshots.get("current"),d=row.state.crossService.deliveries.get(role);if(!cur||cur.commitment!==snapshot.commitment||cur.runtimeRevision!==String(row.revision))fail(409,"STALE_STATE");return d?.status!=="DELIVERED"||Date.now()-(d.deliveredAt??0)>=30000});
    if(!pending)continue;
    await dep.deliver(snapshot,role);
    await transaction(pool,async c=>{const row=await lockedState(c),cur=row.state.crossService.snapshots.get("current"),d=row.state.crossService.deliveries.get(role);if(!cur||cur.commitment!==snapshot.commitment||cur.runtimeRevision!==String(row.revision)||!d)fail(409,"STALE_STATE");d.status="DELIVERED";d.deliveredAt=Date.now();cur.runtimeRevision=String(BigInt(row.revision)+1n);await persistRecords(c,row,row.state,crypt,key,ns)});
   }
   return snapshot.sequence;
  },
  async notificationInbox(account){
   const dep=dependencies.crossServiceProjection;if(!dep)return [];
   const response=await dep.readInbox(account);
   return transaction(pool,async c=>{
    const row=await lockedState(c),s=row.state.crossService.snapshots.get("current"),v=s?.roleVersions?.notifications;
    if(!v||s.runtimeRevision!==String(row.revision)||Date.now()-s.builtAt>120000||response.sequence!==v.sequence||response.snapshotCommitment!==v.commitment)fail(503,"STALE_STATE");
    const expected=s.views.notifications.filter(x=>x.account===account);
    if(digest420(expected)!==digest420(response.data))fail(503,"DEPENDENCY_MISMATCH");
    return expected.map(({account:_,...n})=>n);
   });
  },
  async readPublicPresentation(){
   const dep=dependencies.crossServiceProjection;if(!dep)fail(503,"DEPENDENCY_UNAVAILABLE");
   const read=()=>transaction(pool,async c=>{const row=await lockedState(c),s=row.state.crossService.snapshots.get("current");if(!s||s.runtimeRevision!==String(row.revision)||Date.now()-s.builtAt>120000)fail(503,"STALE_STATE");return {checkpoint:clone(s.checkpoint),commitment:s.roleVersions.public.commitment,catalog:clone(s.views.public.catalog)}});
   const before=await read();await dep.indexer.checkpoint(before.checkpoint);const after=await read();if(before.commitment!==after.commitment)fail(409,"STALE_STATE");return after;
  },
  async readCrossService(role,header){
   const dep=dependencies.crossServiceProjection;if(!dep?.authorized(role,header))fail(403,"FORBIDDEN");
   const read=()=>transaction(pool,async c=>{const row=await lockedState(c),s=row.state.crossService.snapshots.get("current");if(!s||s.runtimeRevision!==String(row.revision)||Date.now()-s.builtAt>120000)fail(503,"STALE_STATE");return clone(s)});
   const s=await read();await dep.indexer.checkpoint(s.checkpoint);const current=await read();if(current.commitment!==s.commitment)fail(503,"STALE_STATE");
   return signCrossServiceView420(current,role,dep.privateKey);
  },
  async withCommunityProjection(surfaces,work){return transaction(pool,async c=>{const row=await lockedState(c),community=hydrate(surfaces.createCommunity(),row.state.community,fields.community);let active=true;try{return await work(Object.freeze({read:viewer=>{if(!active)fail(503,"STALE_STATE");return community.projection(viewer)},allow:req=>active&&community.projectionAllowed(req)}))}finally{active=false}})},
  async recoverPublications({limit=8}={}){
   if(!dependencies.canonicalPublication)return 0;
   if(!Number.isInteger(limit)||limit<1||limit>32)fail(400,"INVALID_ARGUMENT");
   const ids=await transaction(pool,async c=>{const row=await lockedState(c);return [...row.state.publication.attempts.values()].filter(a=>a.status==="RUNNING"&&a.pending).map(a=>a.requestId).slice(0,limit)});
   let count=0;for(const id of ids)try{await transaction(pool,async c=>{const row=await lockedState(c),a=row.state.publication.attempts.get(id);if(a&&await dependencies.canonicalPublication.recover(a)){if(a.revoked&&a.status==="RUNNING")a.status="REVOKED";await save(c,row,row.state);count++}})}catch{/* no new transaction or fabricated outcome */}return count;
  },
  async recoverWorkspace({surfaces,limit=4}={}){
   const pending=await transaction(pool,async c=>{const row=await lockedState(c);return [...row.state.workspace.projects.values()].map(p=>p.pendingStorage?.context).filter(Boolean).slice(0,limit)});
   let recovered=0;
   for(const ctx of pending)try{
    await transaction(pool,async c=>{
     const row=await lockedState(c),p=row.state.workspace.projects.get(ctx.resourceRef);
     if(!p||p.status==="DELETED"||p.pendingStorage?.key!==ctx.key)return;
     const d=makeDomains(row.state,ctx,surfaces,dependencies),w=d.tx.workspace;
     const data=ctx.operation==="ingest"?await w.ingestGeneration(p.projectId,p.ownerRef,row.state.jobs.get(ctx.material.payload.jobId),d.tx.loadGenerationArtifact):await w.exportPrivate(p.projectId,p.ownerRef,ctx.material.idempotencyKey);
     delete p.pendingStorage;await save(c,row,d.snapshot());
     await complete(c,ctx,null,{status:"OK",data,source:"420hz:workspace",sourceVersion:"1"});recovered++;
    });
   }catch{/* retain the durable claim for bounded retry */}
   return recovered;
  },
  async sweepPrivate({surfaces}){return transaction(pool,async c=>{const row=await lockedState(c),d=makeDomains(row.state,{domain:"workspace",operation:"retention"},surfaces,dependencies);if(d.tx.workspace.storage.canonicalPrivateStorage!==true)fail(503,"DEPENDENCY_UNAVAILABLE");const priorProjects=[...row.state.workspace.projects.values()].filter(p=>p.status!=="DELETED").map(p=>({id:p.projectId,owner:p.ownerRef}));const n=await d.tx.workspace.sweepPrivate();const snapshot=d.snapshot();for(const x of priorProjects)if(snapshot.workspace.deletedProjectIds.has(x.id))await redactRevoked(c,snapshot,x.id,x.owner);await save(c,row,snapshot);return n})},
  async rebuildChartProjections(){return transaction(pool,async c=>{const row=await lockedState(c),history=new Map([...row.state.charts.history].filter(([k])=>!k.startsWith('["2",')));for(const [k,def] of row.state.charts.events){if(!k.startsWith("canonical-chart-snapshot:"))continue;const batch=row.state.charts.events.get("canonical-chart-input:"+def.inputCommitment);if(!batch)fail(503,"INTEGRITY_MISMATCH");const snap=canonicalChartView420(batch,{history}).snapshot({family:def.family,window:def.window,windowEnd:def.windowEnd});if(snap.resultCommitment!==def.resultCommitment||snap.supersedes!==def.supersedes||snap.snapshotId!==def.snapshotId||snap.supersedesSnapshotId!==def.supersedesSnapshotId||k!=="canonical-chart-snapshot:"+snap.snapshotId)fail(503,"INTEGRITY_MISMATCH")}row.state.charts.history=history;await save(c,row,row.state);return history.size})},
  async resetChartProjections(){return transaction(pool,async c=>{const row=await lockedState(c);const removed=row.state.charts.history.size;row.state.charts.history.clear();await save(c,row,row.state);return removed})},
  async checkReady(c){
   if(runtimeNamespace(c)!==ns)return false;
   try{await transaction(pool,async db=>{await schemaVersion(db);await db.query("SELECT request_key FROM hz_runtime_effect WHERE namespace=$1 LIMIT 0",[ns]);await lockedState(db)});return await ready(c)===true}catch{return false}
  },
  async withTransaction(ctx,work,{surfaces}={}){
   validateContext(ctx);if(typeof work!=="function"||!surfaces)fail(503,"DEPENDENCY_UNAVAILABLE");
   let owner=null;
   if(dependencies.canonicalPublication&&ctx.domain==="publication"&&ctx.operation==="publish"){
    return transaction(pool,async c=>{
     const row=await lockedState(c),state=row.state,p=externalOwner(state,ctx),priorReceipt=await prior(c,ctx);
     if(priorReceipt)return decodeReceipt(priorReceipt,ctx,state);
     externalPreflight(p,ctx);await fence(c,ctx);
     if(p.pendingStorage||p.selectedTakeId!==ctx.material?.payload?.takeId)fail(409,"RECONCILIATION_REQUIRED");
     const domain=makeDomains(state,ctx,surfaces,dependencies),result=await work(domain.tx);
     if(result.source!=="420hz:publication"||result.sourceVersion!=="1"||!["OK","PENDING","FAILED"].includes(result.status))fail(503,"DEPENDENCY_MISMATCH");
     await save(c,row,domain.snapshot());
     if(result.status==="OK"||result.status==="FAILED")await complete(c,ctx,null,result);
     return result;
    });
   }
   const storageEffect=ctx.mutation&&ctx.domain==="workspace"&&["ingest","export"].includes(ctx.operation);
   if(storageEffect){
    const priorResult=await transaction(pool,async c=>{
     const row=await lockedState(c),project=row.state.workspace.projects.get(ctx.resourceRef);
     const existing=await prior(c,ctx);if(existing)return decodeReceipt(existing,ctx,row.state);
     if(!project||project.ownerRef!==ctx.actorRef||project.status==="DELETED")fail(404,"NOT_FOUND");
     if(dependencies.canonicalPublication&&[...row.state.publication.attempts.values()].some(a=>a.projectId===ctx.resourceRef&&a.status==="RUNNING"))fail(409,"RECONCILIATION_REQUIRED");
     if(project.versionHeadId!==ctx.expectedRevision)fail(409,"STALE_STATE");
     const payload=ctx.material?.payload;
     if(ctx.operation==="ingest"){
      const j=row.state.jobs.get(payload?.jobId);
      if(!j||j.actor!==ctx.actorRef||j.projectId!==project.projectId||!["SUCCEEDED","FAILED","CANCELLED"].includes(j.state)||project.status!=="ACTIVE"||Object.keys(payload).length!==1)fail(400,"INVALID_ARGUMENT");
     }else if(!payload||Object.keys(payload).length)fail(400,"INVALID_ARGUMENT");
     if(project.status==="ARCHIVED"&&project.archiveExpiresAt<=Date.now())fail(404,"NOT_FOUND");
     if(project.pendingStorage){
      if(project.pendingStorage.key!==ctx.key||project.pendingStorage.materialDigest!==ctx.materialDigest)fail(409,"RECONCILIATION_REQUIRED");
      return null;
     }
     const intentKeys=ctx.operation==="export"?["hzexport:"+digest420([project.projectId,ctx.actorRef,ctx.material.idempotencyKey])]:(()=>{
      const job=row.state.jobs.get(payload.jobId);
      if(job.state!=="SUCCEEDED")return [];
      const takeId="hztake:"+digest420({projectId:project.projectId,jobId:job.jobId,requestDigest:job.requestDigest,status:"COMPLETE"});
      return (job.outputManifest?.artifacts??[]).map((_,i)=>"hzartifact:"+digest420([takeId,i]));
     })();
     project.pendingStorage={key:ctx.key,materialDigest:ctx.materialDigest,createdAt:Date.now(),context:ctx,intentKeys};
     await save(c,row,row.state);return null;
    });
    if(priorResult)return priorResult;
   }
   const external=ctx.mutation&&effects.has(ctx.domain+":"+ctx.operation)&&!(dependencies.canonicalCompute===true&&ctx.domain==="generation"&&ctx.operation==="quote");
   if(external){
    const claim=await transaction(pool,async c=>{
     const row=await lockedState(c),state=row.state;
     const record=externalOwner(state,ctx);
     const existing=await prior(c,ctx);if(existing)return {replayed:true,result:decodeReceipt(existing,ctx,state)};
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
    else{if(existing){const result=decodeReceipt(existing,ctx,row.state);if(ctx.domain==="community"){
      const community=hydrate(surfaces.createCommunity(),row.state.community,fields.community);
      try{
       if(["createPlaylist","updatePlaylist","addItem","removeItem","reorderPlaylist"].includes(ctx.operation))result.data=community.readPlaylist(result.data.id,{viewer:ctx.actorRef});
       else if(ctx.operation==="share")community.readShare(result.data.id,ctx.actorRef);
       else if(["report","appeal"].includes(ctx.operation))result.data=community.readCase(ctx.resourceRef,ctx.actorRef);
       else if(ctx.operation==="moderate")result.data=community.reviewCase(ctx.resourceRef,ctx.actorRef);
      }catch{fail(404,"NOT_FOUND")}
     }return result}await fence(c,ctx)}
    const state=row.state;
    const project=state.workspace.projects.get(ctx.resourceRef);
    if(dependencies.canonicalPublication&&ctx.mutation&&ctx.domain==="workspace"&&ctx.operation!=="delete"&&[...state.publication.attempts.values()].some(a=>a.projectId===ctx.resourceRef&&a.status==="RUNNING"))fail(409,"RECONCILIATION_REQUIRED");
    if(ctx.mutation&&ctx.domain==="workspace"&&ctx.operation!=="delete"&&project?.pendingStorage&&project.pendingStorage.key!==ctx.key)fail(409,"RECONCILIATION_REQUIRED");
    const domain=makeDomains(state,ctx,surfaces,dependencies,awardClock);
    const result=await work(domain.tx);
    if(!result||!["OK","ACCEPTED","PENDING","PARTIAL","REJECTED","FAILED"].includes(result.status)||result.source!=="420hz:"+ctx.domain||result.sourceVersion!=="1")fail(503,"DEPENDENCY_MISMATCH");
    if(!ctx.mutation&&ctx.domain==="charts"&&ctx.operation==="snapshot"&&dependencies.canonicalChartSource){await save(c,row,domain.snapshot())}
    if(ctx.mutation){
     if(storageEffect){const project=domain.tx.workspace.projects.get(ctx.resourceRef);if(project)delete project.pendingStorage;}
     const snapshot=domain.snapshot();if(ctx.domain==="workspace"&&ctx.operation==="delete")await redactRevoked(c,snapshot,ctx.resourceRef,ctx.actorRef);
     await save(c,row,snapshot);
     // A failed/partial external response is not proof that the side effect did
     // not happen. Keep its durable fence until canonical reconciliation.
     if(!owner||["OK","ACCEPTED","PENDING"].includes(result.status)){await complete(c,ctx,owner,result);if(owner)await c.query("DELETE FROM hz_runtime_effect WHERE namespace=$1 AND request_key=$2",[ns,ctx.key]);}
    }
    return result;
   });
  }
 });
}

// Exact encrypted namespace backup. The MAC authenticates the complete snapshot
// including receipts/fences; restore refuses to overwrite any existing state.
const backupMagic=Buffer.from("HZR07B2\0"),backupLimit=512*1024*1024;
const backupMac=(key,bytes)=>createHmac("sha256",key).update("420hz-backup-v2\0").update(bytes).digest();
export async function backupRuntime420({pool,config,key}){
 const ns=runtimeNamespace(config),crypt=codec(key,ns);
 return transaction(pool,async c=>{
  await schemaVersion(c);
  const r=await c.query("SELECT revision,payload,updated_at FROM hz_runtime_state WHERE namespace=$1 FOR UPDATE",[ns]);if(r.rowCount!==1)fail(503,"DEPENDENCY_UNAVAILABLE");
  const row=await loadNormalized(c,r.rows[0],crypt,key,ns);
  const records=row.records.map(({entry,...x})=>x);
  const receipts=(await c.query("SELECT request_key,material_digest,resource_scope,state,owner,response,created_at,updated_at FROM hz_runtime_receipt WHERE namespace=$1 ORDER BY request_key",[ns])).rows;
  const effects=(await c.query("SELECT request_key,context FROM hz_runtime_effect WHERE namespace=$1 ORDER BY request_key",[ns])).rows;
  const bytes=serialize({layout:2,namespace:ns,header:r.rows[0],records,receipts,effects});
  if(bytes.length>backupLimit)fail(503,"CAPACITY_EXCEEDED");return Buffer.concat([backupMagic,backupMac(key,bytes),bytes]);
 });
}
export async function restoreRuntime420({pool,config,key,backup,expectedSha256,minimumRevision}){
 const ns=runtimeNamespace(config),crypt=codec(key,ns);
 if(!Buffer.isBuffer(backup)||backup.length<=40||backup.length>backupLimit+40||!backup.subarray(0,8).equals(backupMagic)||!timingSafeEqual(backup.subarray(8,40),backupMac(key,backup.subarray(40))))fail(503,"INTEGRITY_MISMATCH");
 if(expectedSha256!==undefined&&(!hex64(expectedSha256)||sha256(backup)!==expectedSha256))fail(409,"RESTORE_CHECKPOINT_MISMATCH");
 let b;try{b=deserialize(backup.subarray(40))}catch{fail(503,"INTEGRITY_MISMATCH")}
 if(b?.layout!==2||b.namespace!==ns||!b.header||!Array.isArray(b.records)||!Array.isArray(b.receipts)||!Array.isArray(b.effects))fail(503,"INTEGRITY_MISMATCH");
 if(minimumRevision!==undefined&&(!/^(0|[1-9][0-9]{0,18})$/.test(minimumRevision)||BigInt(b.header.revision)<BigInt(minimumRevision)))fail(409,"RESTORE_CHECKPOINT_MISMATCH");
 unpackRows(b.records,crypt,key,ns,crypt.open(b.header.payload,"state",String(b.header.revision)));
 const receipts=new Map();
 for(const r of b.receipts){
  if(!hex64(r.request_key)||!hex64(r.material_digest)||!hex64(r.resource_scope)||receipts.has(r.request_key))fail(503,"INTEGRITY_MISMATCH");
  if(r.state==="DONE")crypt.open(r.response,"receipt",r.request_key+":"+r.material_digest);
  else if(r.state!=="IN_DOUBT"||!r.owner||r.response!==null)fail(503,"INTEGRITY_MISMATCH");
  receipts.set(r.request_key,r);
 }
 for(const e of b.effects){const r=receipts.get(e.request_key);if(r?.state!=="IN_DOUBT")fail(503,"INTEGRITY_MISMATCH");const ctx=crypt.open(e.context,"effect",r.request_key+":"+r.material_digest);if(ctx.key!==r.request_key||ctx.materialDigest!==r.material_digest)fail(503,"INTEGRITY_MISMATCH")}
 const sql=await readFile(new URL("../sql/001-runtime.sql",import.meta.url),"utf8"),v2=await readFile(new URL("../sql/002-normalized-runtime.sql",import.meta.url),"utf8");
 return transaction(pool,async c=>{
  await c.query("SELECT pg_advisory_xact_lock(420,6007)");await c.query(sql);await c.query(v2);await c.query(await readFile(new URL("../sql/003-cross-service.sql",import.meta.url),"utf8"));await c.query(await readFile(new URL("../sql/004-admission.sql",import.meta.url),"utf8"));await schemaVersion(c);
  const inserted=await c.query("INSERT INTO hz_runtime_state(namespace,revision,payload,updated_at) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING",[ns,b.header.revision,b.header.payload,b.header.updated_at]);
  if(inserted.rowCount!==1)fail(409,"RESTORE_TARGET_EXISTS");
  await applyRecords(c,ns,b.records,[]);
  for(const r of b.receipts)await c.query("INSERT INTO hz_runtime_receipt(namespace,request_key,material_digest,resource_scope,state,owner,response,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)",[ns,r.request_key,r.material_digest,r.resource_scope,r.state,r.owner,r.response,r.created_at,r.updated_at]);
  for(const e of b.effects)await c.query("INSERT INTO hz_runtime_effect(namespace,request_key,context) VALUES($1,$2,$3)",[ns,e.request_key,e.context]);
  await loadNormalized(c,b.header,crypt,key,ns);return {namespace:ns,revision:String(b.header.revision),records:b.records.length,receipts:b.receipts.length,effects:b.effects.length};
 });
}

export function bindPostgresRuntime420(config,bindings,env){
 if(!config.production)return bindings;
 const deps=bindings.domainDependencies;
 if(!deps)fail(503,"DEPENDENCY_UNAVAILABLE");
 fn(deps,"observeExternalEffect");fn(deps,"verifyExternalEffect");
 const options=postgresOptions(env),pool=createRuntimePool(options),close=fn(bindings,"close");
 let runtime;try{runtime=createPostgresDomainRuntime420({pool,config,key:options.key,dependencies:deps})}catch(e){void pool.end();throw e}
 const admission=createAdmission420({pool,namespace:runtimeNamespace(config),key:options.key});
 const priorCheck=fn(bindings,"checkDependencies");
 return Object.freeze({...bindings,admission,checkDependencies:async c=>await admission.ready()&&await priorCheck(c)===true,domainRuntime:runtime,...(deps.crossServiceProjection?{crossServiceRead:(role,header)=>runtime.readCrossService(role,header)}:{}),...(deps.canonicalChartSource?{playback:Object.freeze({...bindings.playback,recordQualifiedDelivery:record=>runtime.recordQualifiedDelivery(record)})}:{}),workers:Object.freeze({...bindings.workers,projectionReconcile:async context=>deps.crossServiceProjection?runtime.reconcileCrossService(context):runtime.withCommunityProjection(context.surfaces,policy=>fn(bindings.workers,"projectionReconcile")({...context,communityProjection:policy, surfaces:Object.freeze({...context.surfaces,createCrossService:()=>context.surfaces.createCrossService({communityProjection:policy.allow})})})),generationReconcile:async ({surfaces})=>{await runtime.recoverEffects();await runtime.recoverPublications();await runtime.pollGeneration({surfaces})},retentionSweep:async ({surfaces})=>{await runtime.recoverWorkspace({surfaces});await runtime.sweepPrivate({surfaces})}}),close:async()=>{try{await close()}finally{await pool.end()}}});
}
