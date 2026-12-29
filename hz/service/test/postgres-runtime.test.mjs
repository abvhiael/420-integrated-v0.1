import test from "node:test";
import assert from "node:assert/strict";
import pg from "pg";
import {randomBytes,randomUUID,createCipheriv,createHash} from "node:crypto";
import {createPostgresDomainRuntime420,migrateRuntime420,runtimeNamespace,postgresOptions,backupRuntime420,restoreRuntime420} from "../src/postgres-runtime.mjs";
import {composeProductionDomains420,authorizationDigest,authorizationMaterial,bindProductionDomains} from "../src/domains.mjs";
import {createProductionSurfaces420} from "../../generate/src/production-surfaces.js";
import {AwardsDomain420} from "../../generate/src/awards.js";
import {digest420} from "../../generate/src/schema.js";
import {createHost420} from "../src/host.mjs";
import {serialize} from "node:v8";
import {localCompute420,owner} from "./local-compute-fixture.mjs";
import {bindComputeDomain420,financialClosed420} from "../src/compute-execution.mjs";
import {ComputeMarketGenerationProvider420,DeterministicDevelopmentComputeClient420} from "../../generate/src/compute-adapter.js";
import {DeterministicMockGenerationProvider420} from "../../generate/src/provider.js";
const url=process.env.HZ_TEST_DATABASE_URL;
if(!url)throw Error("real PostgreSQL qualification database required");
const pool=new pg.Pool({connectionString:url,max:6,connectionTimeoutMillis:3000});
test.after(async()=>{await pool.end()});
const yes=()=>true,denied=()=>{throw Error("canonical effect deliberately unavailable in qualification")};
function deps(){
 const privateStorage={get:denied,put:denied,delete:denied,has:()=>false};
 const creativeKernel=Object.fromEntries(["selectOrCreateProfile","registerWork","proposeCredits","finalizeSplit","activateWork","registerRecording","activateRecording","publishMedia","createRelease","addTrack","publishRelease"].map(k=>[k,denied]));
 return {privateStorage,creativeKernel,checkReady:async()=>true,resolveGenerationProvider:denied,preparePublication:denied,resolveChartCheckpoint:denied};
}
function authorities(){
 return ({wallet:{verifySession:yes,verifyCommunitySession:yes},creative:{verifyAuthorization:yes},provider:{verifyResult:()=>false},identity:{verifyEligibility:()=>({eligible:false})},replayStore:{consumeOnce:yes},rateStore:{consumeQuota:yes},communitySource:{creator:id=>({id,status:"ACTIVE",visibility:"PUBLIC"}),recording:()=>null},chartRecording:()=>null,chartCreator:()=>null,awardDomain:new AwardsDomain420({authority:yes}),awardSource:()=>null,awardAuthorize:yes,abuse:{verifyAction:yes},playback:{verifyQualifiedPlay:yes},checkpoint:{verifyFinalized:yes},crossService:{verifySource:yes,authorizePrivate:yes},moderation:{allowCommunityEvent:yes}});
}
function surfaces(){return createProductionSurfaces420(authorities())}
async function fixture({initialize=true,chainId=420}={}){
 const config={production:true,chainId,networkId:"qualification",serviceId:"hz:"+randomUUID()},key=randomBytes(32),dependencies=deps(),s=surfaces();
 const make=(overrides={})=>createPostgresDomainRuntime420({pool,config,key,dependencies,...overrides});
 if(initialize)await migrateRuntime420({pool,config,key});
 const route=(runtime,i)=>composeProductionDomains420({config,runtime,surfaces:s})[i.domain][i.operation]({input:i,actor:{actorRef:i.actorRef,authorized:true,audience:config.serviceId,authorizationRef:"wallet-proof",expiresAt:Date.now()+60000,materialDigest:authorizationDigest(i,config),communitySession:{accountRef:i.actorRef,verified:true,scope:"420hz:community:write",domain:"420hz",expiresAt:Date.now()+60000}}});
 return {config,key,make,route,s,dependencies,ns:runtimeNamespace(config)};
}
const input=(domain,operation,resourceRef,payload={},more={})=>({domain,operation,resourceRef,payload,actorRef:"alice",idempotencyKey:"idem",...more});
test("migration and exact network namespace are required; wrong key fails closed",async()=>{
 const f=await fixture({initialize:false}),r=f.make();assert.equal(await r.checkReady(f.config),false);
 await migrateRuntime420({pool,config:f.config,key:f.key});await migrateRuntime420({pool,config:f.config,key:f.key});
 assert.equal(await r.checkReady(f.config),true);
 assert.equal(await f.make({key:randomBytes(32)}).checkReady(f.config),false);
 assert.equal(await r.checkReady({...f.config,networkId:"other"}),false);
 assert.throws(()=>postgresOptions({HZ_DATABASE_URL:"postgresql://u:p@host/db?sslmode=disable",HZ_STATE_KEY:f.key.toString("hex")}),/INVALID_CONFIG/);
 assert.throws(()=>postgresOptions({HZ_DATABASE_URL:"postgresql://u:p@host/db",HZ_STATE_KEY:"0".repeat(64)}),/INVALID_CONFIG/);
});
test("actual workspace and generation coordinators persist across independent pools and concurrent requests",async()=>{
 const f=await fixture(),r=f.make(),pool2=new pg.Pool({connectionString:url,max:3}),r2=f.make({pool:pool2});
 try{
  const create=input("workspace","create","alice",{title:"private-unreleased-title",lyricsDraft:"private-lyrics"}),[a,b]=await Promise.all([f.route(r,create),f.route(r2,create)]);
  assert.equal(a.data.projectId,b.data.projectId);
  await assert.rejects(f.route(r2,{...create,payload:{title:"different"}}),/REPLAY_DETECTED/);
  const p=a.data,update=input("workspace","update",p.projectId,{title:"updated"},{expectedRevision:p.versionHeadId,idempotencyKey:"u"});
  const updates=await Promise.allSettled([f.route(r,update),f.route(r2,{...update,idempotencyKey:"other",payload:{title:"competing"}})]);
  assert.equal(updates.filter(x=>x.status==="fulfilled").length,1);assert.equal(updates.filter(x=>x.status==="rejected").length,1);
  assert.match(updates.find(x=>x.status==="rejected").reason.message,/STALE_STATE/);
  const read=input("workspace","get",p.projectId);
  assert.ok(["updated","competing"].includes((await f.route(r2,read)).data.title));
  await assert.rejects(f.route(r2,{...read,actorRef:"bob"}));
  const createJob=input("generation","create",p.projectId,{request:{prompt:"private-generation-prompt"}},{idempotencyKey:"job"});
  const job=(await f.route(r,createJob)).data;assert.equal((await f.route(r2,input("generation","getStatus",job.jobId))).data.jobId,job.jobId);
  const row=(await pool.query("SELECT payload FROM hz_runtime_state WHERE namespace=$1",[f.ns])).rows[0];
  for(const secret of ["private-unreleased-title","private-lyrics","private-generation-prompt"])assert.equal(row.payload.includes(Buffer.from(secret)),false);
  const receipt=(await pool.query("SELECT response FROM hz_runtime_receipt WHERE namespace=$1 AND state='DONE'",[f.ns])).rows;
  assert.ok(receipt.length>=3);for(const x of receipt)assert.equal(x.response.includes(Buffer.from("private-lyrics")),false);
 }finally{await pool2.end()}
});
test("rollback of local mutation does not retain state or idempotency receipt",async()=>{
 const f=await fixture(),r=f.make(),ctx={domain:"workspace",operation:"create",resourceRef:"alice",actorRef:"alice",authorizationRef:"proof",mutation:true,key:digest420("rollback"),materialDigest:digest420("material")};
 await assert.rejects(r.withTransaction(ctx,tx=>{tx.workspace.createProject({ownerRef:"alice",title:"rolled-back"});throw Error("injected rollback")},{surfaces:f.s}),/injected rollback/);
 assert.deepEqual((await f.route(r,input("workspace","list","alice"))).data,[]);
 assert.equal((await pool.query("SELECT count(*)::int AS n FROM hz_runtime_receipt WHERE namespace=$1",[f.ns])).rows[0].n,0);
 const result=await r.withTransaction(ctx,tx=>({status:"OK",source:"420hz:workspace",sourceVersion:"1",data:tx.workspace.createProject({ownerRef:"alice",title:"committed"})}),{surfaces:f.s});
 assert.equal(result.data.title,"committed");
});
test("uncertain external effects are durably fenced before invocation and never replayed",async()=>{
 const f=await fixture(),r=f.make(),p=(await f.route(r,input("workspace","create","alice",{title:"album"}))).data;
 const j1=(await f.route(r,input("generation","create",p.projectId,{request:{prompt:"first"}},{idempotencyKey:"job1"}))).data;
 const j2=(await f.route(r,input("generation","create",p.projectId,{request:{prompt:"second"}},{idempotencyKey:"job2"}))).data;
 const ctx={domain:"generation",operation:"quote",resourceRef:j1.jobId,actorRef:"alice",authorizationRef:"proof",mutation:true,key:digest420("external"),materialDigest:digest420("material")};let calls=0;
 await assert.rejects(r.withTransaction(ctx,async()=>{
  calls++;const row=(await pool.query("SELECT state FROM hz_runtime_receipt WHERE namespace=$1 AND request_key=$2",[f.ns,ctx.key])).rows[0];assert.equal(row.state,"IN_DOUBT");
  throw Error("connection lost after external dispatch");
 },{surfaces:f.s}),/connection lost/);
 const r2=f.make();for(const c of [ctx,{...ctx,key:digest420("new-key")},{...ctx,operation:"getStatus",mutation:false,key:null}])await assert.rejects(r2.withTransaction(c,()=>{calls++;throw Error("must never run")},{surfaces:f.s}),/RECONCILIATION_REQUIRED/);
 assert.equal(calls,1);
 const other={...ctx,resourceRef:j2.jobId,key:digest420("other")};
 const result=await r.withTransaction(other,()=>({status:"PENDING",source:"420hz:generation",sourceVersion:"1",data:{accepted:true}}),{surfaces:f.s});
 assert.equal(result.status,"PENDING");assert.deepEqual(await r2.withTransaction(other,()=>{throw Error("replayed")},{surfaces:f.s}),result);
 assert.equal((await pool.query("SELECT count(*)::int AS n FROM hz_runtime_receipt WHERE namespace=$1 AND state='IN_DOUBT'",[f.ns])).rows[0].n,1);
});
test("tampered encrypted database state is detected and prevents traffic",async()=>{
 const f=await fixture(),r=f.make();
 await pool.query("UPDATE hz_runtime_state SET payload=set_byte(payload,0,(get_byte(payload,0)+1)%256) WHERE namespace=$1",[f.ns]);
 assert.equal(await r.checkReady(f.config),false);
 await assert.rejects(f.route(r,input("workspace","list","alice")),/INTEGRITY_MISMATCH/);
});

test("unauthorized and structurally invalid effects cannot establish a durable fence",async()=>{
 const f=await fixture(),r=f.make(),p=(await f.route(r,input("workspace","create","alice",{title:"album"}))).data;
 const j=(await f.route(r,input("generation","create",p.projectId,{request:{prompt:"private"}},{idempotencyKey:"job"}))).data;
 const q=input("generation","quote",j.jobId,{modelId:"model",modelVersion:"v1"},{actorRef:"bob",idempotencyKey:"foreign"});
 await assert.rejects(f.route(r,q),/NOT_FOUND/);
 await assert.rejects(f.route(r,{...q,actorRef:"alice",payload:{modelId:"model"},idempotencyKey:"malformed"}),/INVALID_ARGUMENT/);
 await assert.rejects(f.route(r,input("generation","submit",j.jobId,{}, {idempotencyKey:"stale"})),/STALE_STATE/);
 const publication=input("publication","publish",p.projectId,{takeId:"take",publication:{}},{actorRef:"bob",expectedRevision:p.versionHeadId,idempotencyKey:"foreign-project"});
 await assert.rejects(f.route(r,publication),/NOT_FOUND/);
 await assert.rejects(f.route(r,{...publication,actorRef:"alice",idempotencyKey:"no-take"}),/STALE_STATE/);
 assert.equal((await pool.query("SELECT count(*)::int AS n FROM hz_runtime_receipt WHERE namespace=$1 AND state='IN_DOUBT'",[f.ns])).rows[0].n,0);
 assert.equal((await f.route(r,input("generation","getStatus",j.jobId))).data.state,"DRAFT");
 const next=await f.route(r,input("workspace","update",p.projectId,{title:"still available"},{expectedRevision:p.versionHeadId,idempotencyKey:"update"}));
 assert.equal(next.data.title,"still available");
});

test("durable recovery after restart requires exact finalized verified evidence and does not dispatch again",async()=>{
 const f=await fixture(),original=f.make(),project=(await f.route(original,input("workspace","create","alice",{title:"album"}))).data;
 const j=(await f.route(original,input("generation","create",project.projectId,{request:{prompt:"private"}},{idempotencyKey:"job"}))).data;
 const i=input("generation","quote",j.jobId,{modelId:"model",modelVersion:"v1"},{idempotencyKey:"recover"});
 const ctx={domain:i.domain,operation:i.operation,resourceRef:i.resourceRef,actorRef:i.actorRef,authorizationRef:"proof",mutation:true,key:digest420([f.config.chainId,f.config.networkId,i.actorRef,i.domain,i.operation,i.resourceRef,i.idempotencyKey]),materialDigest:authorizationDigest(i,f.config),material:authorizationMaterial(i,f.config)};
 let calls=0;
 await assert.rejects(original.withTransaction(ctx,()=>{calls++;throw Error("interrupted")},{surfaces:f.s}),/interrupted/);
 await pool.query("UPDATE hz_runtime_receipt SET updated_at=now()-interval '2 minutes' WHERE namespace=$1 AND request_key=$2",[f.ns,ctx.key]);
 let outcome={requestKey:ctx.key,materialDigest:ctx.materialDigest,actorRef:ctx.actorRef,resourceRef:ctx.resourceRef,domain:ctx.domain,operation:ctx.operation,finality:"PENDING",proofRef:"receipt",disposition:"NOT_APPLIED"},verified=false;
 const recovered=f.make({dependencies:{...f.dependencies,observeExternalEffect:async c=>{assert.equal(c.materialDigest,ctx.materialDigest);return outcome},verifyExternalEffect:async()=>verified}});
 assert.deepEqual(await recovered.recoverEffects(),{resolved:0,pending:1});
 outcome={...outcome,finality:"FINALIZED",actorRef:"bob"};
 assert.deepEqual(await recovered.recoverEffects(),{resolved:0,pending:1});
 outcome={...outcome,actorRef:"alice"};
 assert.deepEqual(await recovered.recoverEffects(),{resolved:0,pending:1});
 verified=true;
 assert.deepEqual(await recovered.recoverEffects(),{resolved:1,pending:0});
 const replay=await recovered.withTransaction(ctx,()=>{calls++;throw Error("must not dispatch")},{surfaces:f.s});
 assert.equal(replay.data.code,"RECONCILED_NOT_APPLIED");
 assert.equal(calls,1);
 assert.equal((await f.route(recovered,input("generation","getStatus",j.jobId))).data.state,"DRAFT");
 assert.equal((await pool.query("SELECT count(*)::int AS n FROM hz_runtime_effect WHERE namespace=$1",[f.ns])).rows[0].n,0);
});

test("actual PostgreSQL host startup, authorization, durable active-job worker and shutdown",async()=>{
 const f=await fixture(),provider=new DeterministicMockGenerationProvider420({modelId:"music",modelVersion:"v1"});
 // Qualification provider boundary: actual job manager and SQL persistence, no
 // assertion of a live Compute payment or provider entitlement.
 let polls=0,workerCalls=0,closed=0,notify;
 const originalPoll=provider.poll.bind(provider);
 provider.poll=async req=>{polls++;return originalPoll(req)};
 const d={...f.dependencies,resolveGenerationProvider:async()=>provider,observeExternalEffect:async()=>null,verifyExternalEffect:async()=>false};
 const runtime=f.make({dependencies:d});
 const cfg={...f.config,mode:"production",port:0,host:"127.0.0.1",registry:"registry",commitment:"commitment",dependencies:{}};
 const binding=bindProductionDomains(cfg,{mode:"production",domainRuntime:runtime,authorities:authorities(),registry:{resolve:async x=>({...x,ref:"hz",active:true})},checkDependencies:async()=>true,authenticate:async req=>req.token==="good"?{actorRef:"alice",authorized:true,audience:cfg.serviceId,authorizationRef:"proof",expiresAt:Date.now()+60000,materialDigest:req.materialDigest}:null,playback:{authenticate:async()=>null,resolvePublished:denied,loadSource:denied,openAttestation:denied,closeAttestation:denied,terminateAttestation:denied},workers:{generationReconcile:async({surfaces})=>{workerCalls++;await runtime.recoverEffects();await runtime.pollGeneration({surfaces});notify?.()},playbackReconcile:async()=>{},projectionReconcile:async()=>{},retentionSweep:async()=>{}},close:async()=>{closed++}});
 const host=await createHost420(cfg,binding,{workerIntervalMs:100}),address=await host.start(),root="http://127.0.0.1:"+address.port;
 const send=async(i,token="good")=>fetch(root+"/v1/"+i.domain+"/"+i.operation,{method:"POST",headers:{"content-type":"application/json",authorization:"Bearer "+token},body:JSON.stringify({schemaVersion:1,requestId:"r",chainId:cfg.chainId,networkId:cfg.networkId,...i})});
 try{
  assert.equal((await fetch(root+"/readyz")).status,200);
  const create=input("workspace","create","alice",{title:"persistent"});
  assert.equal((await send(create,"wrong")).status,403);
  const pr=await send(create);assert.equal(pr.status,200);const project=(await pr.json()).data;
  const jr=await send(input("generation","create",project.projectId,{request:{prompt:"music"}},{idempotencyKey:"job"}));assert.equal(jr.status,200);const j=(await jr.json()).data;
  assert.equal((await send(input("generation","quote",j.jobId,{modelId:"music",modelVersion:"v1"},{idempotencyKey:"quote"}))).status,200);
  const submitted=await send(input("generation","submit",j.jobId,{}, {idempotencyKey:"submit"}));assert.equal(submitted.status,202);
  const stopAt=Date.now()+5000;
  while(!polls&&Date.now()<stopAt)await new Promise(resolve=>setTimeout(resolve,25));
  assert.ok(polls>0);assert.ok(workerCalls>0);
  assert.equal((await f.route(f.make({dependencies:d}),input("workspace","get",project.projectId))).data.title,"persistent");
 }finally{await host.stop()}
 assert.equal(closed,1);assert.equal(host.server.listening,false);
});

function txContext(domain,operation,key,mutation=true){return {domain,operation,resourceRef:"r07-scope",actorRef:"admin",authorizationRef:"fixture-authority",mutation,key:mutation?digest420(key):null,materialDigest:digest420(["r07",domain,operation,key])}}
const response=(domain,data)=>({status:"OK",source:"420hz:"+domain,sourceVersion:"1",data});
test("R07 legacy migration preserves ciphertext-protected state, receipts and namespace boundaries",async()=>{
 const f=await fixture({initialize:false});
 // Construct the exact legacy v1 envelope and schema, rather than exporting a
 // v2 snapshot and pretending it exercises migration.
 const legacy={schemaVersion:1,jobs:new Map(),workspace:{projects:new Map(),deletedProjectIds:new Set(),exports:new Map()},publication:{attempts:new Map()},community:{follows:new Map([["relation",{actor:"alice",id:"creator",enabled:true,revision:1}]]),favorites:new Map(),playlists:new Map(),shares:new Map(),blocks:new Set(["private-block"]),mutes:new Set(),reports:new Map(),preferences:new Map(),sequence:7},charts:{events:new Map([["source-fact",{id:"source-fact"}]]),history:new Map([["history-key",[{revision:1}]]])},awards:{nominationKeys:new Map(),voteKeys:new Map(),accepted:new Map(),audit:[]},awardDomain:Object.fromEntries(["programs","seasons","categories","policies","nominations","ballots","votes","results","badges"].map(k=>[k,new Map()]))};
 const {readFile}=await import("node:fs/promises");
 await pool.query(await readFile(new URL("../sql/001-runtime.sql",import.meta.url),"utf8"));
 const seal=(v,kind,id)=>{const iv=randomBytes(12),c=createCipheriv("aes-256-gcm",f.key,iv);c.setAAD(Buffer.from(JSON.stringify([1,f.ns,kind,id])));const encrypted=Buffer.concat([c.update(serialize(v)),c.final()]);return Buffer.concat([iv,c.getAuthTag(),encrypted])};
 const ctx=txContext("community","fixture","legacy-receipt"),old=response("community",{old:true});
 await pool.query("INSERT INTO hz_runtime_state(namespace,revision,payload) VALUES($1,7,$2)",[f.ns,seal(legacy,"state","7")]);
 await pool.query("INSERT INTO hz_runtime_receipt(namespace,request_key,material_digest,resource_scope,state,response) VALUES($1,$2,$3,$4,'DONE',$5)",[f.ns,ctx.key,ctx.materialDigest,digest420([f.ns,"community",ctx.resourceRef]),seal(old,"receipt",ctx.key+":"+ctx.materialDigest)]);
 assert.equal(await f.make().checkReady(f.config),false);
 await assert.rejects(migrateRuntime420({pool,config:f.config,key:randomBytes(32)}),/INTEGRITY_MISMATCH/);
 await Promise.all([migrateRuntime420({pool,config:f.config,key:f.key}),migrateRuntime420({pool,config:f.config,key:f.key})]);
 assert.equal(await f.make().checkReady(f.config),true);
 assert.equal((await pool.query("SELECT revision FROM hz_runtime_state WHERE namespace=$1",[f.ns])).rows[0].revision,"8");
 assert.deepEqual(await f.make().withTransaction(ctx,()=>{throw Error("receipt replay dispatched")},{surfaces:f.s}),old);
 const read=await f.make().withTransaction(txContext("community","read","read",false),tx=>response("community",{follows:[...tx.community.follows],blocks:[...tx.community.blocks],sequence:tx.community.sequence,events:tx.charts.events.size,history:tx.charts.history.size}),{surfaces:f.s});
 assert.equal(read.data.follows[0][1].actor,"alice");assert.deepEqual(read.data.blocks,["private-block"]);assert.equal(read.data.sequence,7);assert.equal(read.data.events,1);assert.equal(read.data.history,1);
 assert.equal((await pool.query("SELECT count(*)::int n FROM hz_runtime_projection WHERE namespace=$1",[f.ns])).rows[0].n,1);
 assert.equal(await f.make().resetChartProjections(),1);
 const after=await f.make().withTransaction(txContext("community","read","read",false),tx=>response("community",{events:tx.charts.events.size,history:tx.charts.history.size}),{surfaces:f.s});
 assert.deepEqual(after.data,{events:1,history:0});
});
test("R07 record mutations are incremental and missing or substituted rows fail closed",async()=>{
 const f=await fixture(),r=f.make(),create=input("workspace","create","alice",{title:"private-r07"}),project=(await f.route(r,create)).data;
 const get=async()=> (await pool.query("SELECT collection,record_key,payload FROM hz_runtime_record WHERE namespace=$1 ORDER BY collection,record_key",[f.ns])).rows;
 const before=await get();assert.ok(before.some(x=>x.collection==="workspace.projects"));
 const job=(await f.route(r,input("generation","create",project.projectId,{request:{prompt:"private-job"}},{idempotencyKey:"job-r07"}))).data;
 const added=await get();for(const old of before){const row=added.find(x=>x.collection===old.collection&&x.record_key===old.record_key);assert.deepEqual(row.payload,old.payload)}
 assert.ok(added.some(x=>x.collection==="jobs"));
 await f.route(r,input("workspace","update",project.projectId,{title:"changed-r07"},{expectedRevision:project.versionHeadId,idempotencyKey:"changed"}));
 assert.equal((await f.route(f.make(),input("workspace","get",project.projectId))).data.title,"changed-r07");
 const updated=await get(),oldProject=added.find(x=>x.collection==="workspace.projects");
 assert.notDeepEqual(updated.find(x=>x.collection===oldProject.collection&&x.record_key===oldProject.record_key).payload,oldProject.payload);
 for(const old of added.filter(x=>x.collection!=="workspace.projects"))assert.deepEqual(updated.find(x=>x.collection===old.collection&&x.record_key===old.record_key).payload,old.payload);
 const j=added.find(x=>x.collection==="jobs");
 await assert.rejects(pool.query("INSERT INTO hz_runtime_record(namespace,collection,record_key,position,payload,uniqueness_key) SELECT namespace,collection,$2,999,payload,uniqueness_key FROM hz_runtime_record WHERE namespace=$1 AND collection='jobs'",[f.ns,"a".repeat(64)]),e=>e.code==="23505");
 assert.equal((await f.route(f.make(),input("generation","getStatus",job.jobId))).data.jobId,job.jobId);
 await pool.query("DELETE FROM hz_runtime_record WHERE namespace=$1 AND collection='jobs' AND record_key=$2",[f.ns,j.record_key]);
 assert.equal(await f.make().checkReady(f.config),false);
 await assert.rejects(f.route(f.make(),input("workspace","get",project.projectId)),/INTEGRITY_MISMATCH/);
});
test("R07 award lifecycle, concurrent voter replay and prize plans survive fresh pools",async()=>{
 const f=await fixture(),p2=new pg.Pool({connectionString:url,max:3});
 const rule={nominationMode:"OPEN_SUBMISSION",selfNomination:"DISALLOWED",maxNominationsPerNominator:2,voterEligibility:"WALLET_ONE_ACCOUNT_ONE_VOTE",quorumMode:"MIN_VALID_VOTES",quorumValue:1,winnerMode:"PLURALITY",winnerValue:0,tieMode:"CO_WINNERS",allowAbstain:true,releaseStart:0,releaseEnd:100};
 const a=authorities();a.awardDomain=new AwardsDomain420({authority:actor=>actor==="admin"});a.awardSource=(type,id)=>({id,status:type==="RECORDING"?"PUBLISHED":"ACTIVE",visibility:"PUBLIC",owner:"other",disclosure:"HUMAN",publishedAt:5});a.awardAuthorize=({context,action})=>context?.approved===true&&context?.action===action;
 const s=createProductionSurfaces420(a),d={...f.dependencies,prizeAuthorities:{authorize:actor=>actor==="admin",source:()=>({kind:"TREASURY",currency:"420",authorized:true}),compliance:()=>({eligible:true})}};
 const r=f.make({dependencies:d}),r2=f.make({pool:p2,dependencies:d}),act=(account,action)=>({account,action,approved:true});
 const run=(runtime,key,fn,mutation=true)=>runtime.withTransaction(txContext("awards","lifecycle",key,mutation),async tx=>response("awards",await fn(tx)),{surfaces:s});
 try{
  await run(r,"setup",tx=>{const d=tx.awards.domain;d.program("admin",{id:"program",name:"Awards"});d.change("admin","program","program","ACTIVE");d.policy("admin",{id:"policy",version:1,rules:rule});d.season("admin",{id:"season",programId:"program",policyId:"policy",nominationStart:1,nominationEnd:10,votingStart:20,votingEnd:30});d.category("admin",{id:"category",seasonId:"season",policyId:"policy",key:"SONG",targetType:"RECORDING",definitionCommitment:"policycommit"});tx.prizes.schedule("admin",{id:"schedule",seasonId:"season",categoryId:"category",sourceRef:"treasury",currency:"420",amountMinor:101});d.change("admin","category","category","ACTIVE");d.change("admin","season","season","SCHEDULED");d.change("admin","season","season","NOMINATIONS_OPEN");return true});
  await run(r2,"nomination",tx=>{const a=tx.awards;a.nominate(act("alice","nominate"),{id:"n1",categoryId:"category",targetId:"song",at:5});a.accept(act("admin","curate"),"n1");const d=a.domain;d.change("admin","season","season","NOMINATIONS_CLOSED");a.freeze(act("admin","freeze"),{id:"ballot",categoryId:"category"});d.change("admin","season","season","BALLOT_FROZEN");d.change("admin","ballot","ballot","OPEN");d.change("admin","season","season","VOTING_OPEN");return true});
  const votes=await Promise.allSettled([run(r,"vote1",tx=>tx.awards.vote(act("alice","vote"),{id:"v1",ballotId:"ballot",targetId:"song",at:25})),run(r2,"vote2",tx=>tx.awards.vote(act("alice","vote"),{id:"v2",ballotId:"ballot",targetId:"song",at:25}))]);
  assert.equal(votes.filter(x=>x.status==="fulfilled").length,1);assert.match(votes.find(x=>x.status==="rejected").reason.message,/VOTE_REPLAY/);
  await run(r2,"final",tx=>{const d=tx.awards.domain;d.change("admin","ballot","ballot","CLOSED");d.change("admin","season","season","VOTING_CLOSED");const result=tx.awards.finalize(act("admin","finalize"),{resultId:"result",ballotId:"ballot",at:31});assert.deepEqual(result.winnerTargetIds,["song"]);return tx.prizes.plan("admin",{id:"plan",scheduleId:"schedule",resultId:"result",recipients:["song"]})});
  const result=await run(f.make({dependencies:d}),"read",tx=>({votes:tx.awards.domain.votes.size,results:tx.awards.domain.results.size,accounting:tx.prizes.publicAccounting("plan")}),false);
  assert.equal(result.data.votes,1);assert.equal(result.data.results,1);assert.equal(result.data.accounting.totalMinor,101);
  await assert.rejects(run(r2,"forged",tx=>tx.prizes.schedule("attacker",{id:"evil"})),/UNAUTHORIZED/);
 }finally{await p2.end()}
});
test("R07 real Compute adapter quote and accepted binding persist across isolated provider instances",async()=>{
 const f=await fixture();let now=Date.now();const compute=new DeterministicDevelopmentComputeClient420({now:()=>now});
 const instances=[],d={...f.dependencies,resolveGenerationProvider:async()=>{const p=new ComputeMarketGenerationProvider420({computeClient:compute,authorizeIntent:async plan=>"wallet:"+plan.operationId,chainId:"420",computeGraphHash:"dev:compute-graph:v1",maximumPrice:"500",now:()=>now});instances.push(p);return p}};
 const r=f.make({dependencies:d}),project=(await f.route(r,input("workspace","create","alice",{title:"Compute"}))).data;
 const job=(await f.route(r,input("generation","create",project.projectId,{request:{prompt:"music"}},{idempotencyKey:"job-r07"}))).data;
 const quote=await f.route(r,input("generation","quote",job.jobId,{modelId:"mock:music",modelVersion:"1.0.0"},{idempotencyKey:"quote"}));assert.equal(quote.data.state,"QUOTED");
 const p2=new pg.Pool({connectionString:url,max:3});
 try{
  const r2=f.make({pool:p2,dependencies:d});const submitted=await f.route(r2,input("generation","submit",job.jobId,{}, {idempotencyKey:"submit"}));assert.equal(submitted.data.state,"SUBMITTED");
  assert.equal(await r2.pollGeneration({surfaces:f.s}),1);
  assert.ok(instances.length>=3);assert.ok(instances.every(p=>p.quotes.size===0&&p.bindings.size===0));
  const rows=(await pool.query("SELECT collection,count(*)::int n FROM hz_runtime_record WHERE namespace=$1 AND collection LIKE 'compute.%' GROUP BY collection",[f.ns])).rows;
  assert.deepEqual(Object.fromEntries(rows.map(x=>[x.collection,x.n])),{"compute.quotes":1,"compute.bindings":1});
 }finally{await p2.end()}
});
test("R07 authenticated backup restores committed domain state and uncertain effects in a fresh database schema",async()=>{
 const f=await fixture(),r=f.make(),projectInput=input("workspace","create","alice",{title:"backup-private"}),project=(await f.route(r,projectInput)).data;
 const job=(await f.route(r,input("generation","create",project.projectId,{request:{prompt:"private"}},{idempotencyKey:"backup-job"}))).data;
 const material={operation:"quote"},ctx={...txContext("generation","quote","uncertain"),resourceRef:job.jobId,actorRef:"alice",material,materialDigest:digest420(material)};
 await assert.rejects(r.withTransaction(ctx,()=>{throw Error("uncertain")},{surfaces:f.s}),/uncertain/);
 const backup=await backupRuntime420({pool,config:f.config,key:f.key});assert.equal(backup.includes(Buffer.from("backup-private")),false);
 const schema="r07_"+randomUUID().replaceAll("-","");await pool.query("CREATE SCHEMA "+schema);
 const target=new pg.Pool({connectionString:url,options:"-c search_path="+schema,max:2});
 try{
  const bad=Buffer.from(backup);bad[bad.length-1]^=1;
  await assert.rejects(restoreRuntime420({pool:target,config:f.config,key:f.key,backup:bad}),/INTEGRITY_MISMATCH/);
  const expectedSha256=createHash("sha256").update(backup).digest("hex");
  await assert.rejects(restoreRuntime420({pool:target,config:f.config,key:f.key,backup,expectedSha256:"f".repeat(64),minimumRevision:"0"}),/RESTORE_CHECKPOINT_MISMATCH/);
  await assert.rejects(restoreRuntime420({pool:target,config:f.config,key:f.key,backup,expectedSha256,minimumRevision:"999999999999999999"}),/RESTORE_CHECKPOINT_MISMATCH/);
  const restored=await restoreRuntime420({pool:target,config:f.config,key:f.key,backup,expectedSha256,minimumRevision:"0"});assert.equal(restored.effects,1);assert.ok(restored.receipts>=3);
  const r2=f.make({pool:target});assert.equal(await r2.checkReady(f.config),true);
  assert.deepEqual((await f.route(r2,projectInput)).data,project);
  await assert.rejects(r2.withTransaction(ctx,()=>{throw Error("dispatched")},{surfaces:f.s}),/RECONCILIATION_REQUIRED/);
  await assert.rejects(restoreRuntime420({pool:target,config:f.config,key:f.key,backup}),/RESTORE_TARGET_EXISTS/);
  const second=await backupRuntime420({pool:target,config:f.config,key:f.key});assert.equal(second.includes(Buffer.from("backup-private")),false);
 }finally{await target.end();await pool.query("DROP SCHEMA "+schema+" CASCADE")}
});

test("R07 publication journal and nested ordered state survive restart without losing revisions",async()=>{
 const f=await fixture(),r=f.make(),p2=new pg.Pool({connectionString:url,max:3});
 const requestId="hzpublish:"+"a".repeat(64);
 const attempt={requestId,status:"FAILED",completedStages:["PROFILE_READY"],refs:{creatorId:"creator"},error:{code:"PROVIDER_UNAVAILABLE",retryable:true},startedAt:1,updatedAt:2};
 const write=(runtime,key,work)=>runtime.withTransaction(txContext("publication","journal",key),tx=>response("publication",work(tx)),{surfaces:f.s});
 try{
  await write(r,"initial",tx=>{tx.publication.attempts.set(requestId,structuredClone(attempt));tx.community.preferences.set("alice",{ordered:new Map([["first",1],["second",2]])});return true});
  const r2=f.make({pool:p2});
  const read=runtime=>runtime.withTransaction(txContext("publication","read","read",false),tx=>response("publication",{attempt:tx.publication.getAttempt(requestId),order:[...tx.community.preferences.get("alice").ordered.keys()]}),{surfaces:f.s});
  assert.deepEqual((await read(r2)).data,{attempt,order:["first","second"]});
  await write(r2,"revision",tx=>{const a=tx.publication.attempts.get(requestId);a.completedStages.push("WORK_REGISTERED");a.refs.workId="work";a.updatedAt=3;const m=tx.community.preferences.get("alice").ordered;m.delete("first");m.set("first",1);return true});
  const got=(await read(f.make())).data;
  assert.deepEqual(got.attempt.completedStages,["PROFILE_READY","WORK_REGISTERED"]);assert.equal(got.attempt.refs.workId,"work");assert.equal(got.attempt.updatedAt,3);assert.deepEqual(got.order,["second","first"]);
  await assert.rejects(write(r,"rollback",tx=>{tx.publication.attempts.get(requestId).status="PUBLISHED";throw Error("rollback")}),/rollback/);
  assert.equal((await read(r2)).data.attempt.status,"FAILED");
 }finally{await p2.end()}
});

test("R09 PostgreSQL interrupted accepted submission restores canonical binding without duplicate funding across pools",async()=>{
 const f=await fixture(),local=await localCompute420(f.config),p2=new pg.Pool({connectionString:url,max:3});
 const bound=bindComputeDomain420(f.config,{domainDependencies:{...f.dependencies,observeExternalEffect:async()=>null,verifyExternalEffect:async()=>false},checkDependencies:async()=>true},local.client,local.computeGraphHash,"500");
 const resolve=bound.domainDependencies.resolveGenerationProvider,dependencies={...bound.domainDependencies,async resolveGenerationProvider(req,ctx){const p=await resolve(req,ctx);p.authorizeIntent=local.authorize;return p}};
 const make=pool=>f.make({pool,dependencies}),route=(runtime,i)=>f.route(runtime,{...i,actorRef:owner});
 try{
  const r=make(pool),project=(await route(r,input("workspace","create",owner,{title:"qualification"}))).data;
  const job=(await route(r,input("generation","create",project.projectId,{request:{prompt:"durable interrupted compute",durationSec:15,mode:"INSTRUMENTAL"}},{idempotencyKey:"job"}))).data;
  const q=(await route(r,input("generation","quote",job.jobId,{modelId:local.capability.modelId,modelVersion:local.capability.modelVersion},{idempotencyKey:"quote"}))).data;assert.equal(q.state,"QUOTED");
  const submit=input("generation","submit",job.jobId,{}, {idempotencyKey:"submit"});
  local.loseResponse();await assert.rejects(route(r,submit));assert.equal(local.submissions,1);assert.equal(local.money().escrow,420n);
  const restarted=make(p2);await assert.rejects(route(restarted,submit),/RECONCILIATION_REQUIRED/);
  await pool.query("UPDATE hz_runtime_receipt SET updated_at=now()-interval '2 minutes' WHERE namespace=$1 AND state='IN_DOUBT'",[f.ns]);
  local.hide(true);assert.deepEqual(await restarted.recoverEffects(),{resolved:0,pending:1});local.hide(false);
  assert.deepEqual(await restarted.recoverEffects(),{resolved:1,pending:0});assert.equal(local.submissions,1);
  const replay=await route(restarted,submit);assert.equal(replay.data.state,"SUBMITTED");const native=replay.data.executionEvidence.computeJobId;
  assert.equal((await pool.query("SELECT count(*)::int n FROM hz_runtime_record WHERE namespace=$1 AND collection='compute.bindings'",[f.ns])).rows[0].n,1);
  await local.execute(native);await restarted.pollGeneration({surfaces:f.s});local.verify(native,400n);local.settle(native);await restarted.pollGeneration({surfaces:f.s});
  let status=(await route(make(pool),input("generation","getStatus",job.jobId))).data;assert.equal(status.state,"SUCCEEDED");assert.equal(financialClosed420(status.executionEvidence),false);
  local.refund(native);await make(pool).pollGeneration({surfaces:f.s});status=(await route(restarted,input("generation","getStatus",job.jobId))).data;assert.ok(financialClosed420(status.executionEvidence));assert.equal(status.executionEvidence.refundAmount,"20");assert.equal(local.submissions,1);assert.equal(local.money().total,100000n);
 }finally{await p2.end();await local.close()}
});

test("R10 PostgreSQL actual provider bytes, signed Resource receipts, interrupted upload recovery and deletion across pools",async()=>{
 const {resourceFixture420}=await import("./r10-storage-fixture.mjs");
 const f=await fixture(),local=await localCompute420(f.config),p2=new pg.Pool({connectionString:url,max:3});
 const storage=resourceFixture420(local.config,local.dir+"/resource");
 const bound=bindComputeDomain420(f.config,{domainDependencies:{...f.dependencies,observeExternalEffect:async()=>null,verifyExternalEffect:async()=>false},checkDependencies:async()=>true},local.client,local.computeGraphHash,"500");
 const resolve=bound.domainDependencies.resolveGenerationProvider;
 const make=pool=>f.make({pool,dependencies:{...bound.domainDependencies,privateStorage:storage.storage(),async resolveGenerationProvider(req,ctx){const p=await resolve(req,ctx);p.authorizeIntent=local.authorize;return p}}});
 const route=(runtime,i)=>f.route(runtime,{...i,actorRef:owner});
 try{
  const r=make(pool),restarted=make(p2),create=input("workspace","create",owner,{title:"private project",promptDraft:"first prompt",lyricsDraft:"secret lyrics"},{idempotencyKey:"p"});
  const project=(await route(r,create)).data;
  const mk=input("generation","create",project.projectId,{request:{prompt:"private qualification",durationSec:15,mode:"VOCAL",lyrics:"secret lyrics"}},{idempotencyKey:"j1"});
  const j=(await route(r,mk)).data,j2=(await route(r,{...mk,idempotencyKey:"j2"})).data;
  assert.notEqual(j.jobId,j2.jobId);assert.equal(j.projectId,project.projectId);
  const other=(await route(r,{...create,idempotencyKey:"other"})).data;
  await assert.rejects(route(r,input("workspace","ingest",other.projectId,{jobId:j.jobId},{expectedRevision:other.versionHeadId,idempotencyKey:"foreign"})));
  const q=(await route(r,input("generation","quote",j.jobId,{modelId:local.capability.modelId,modelVersion:local.capability.modelVersion},{idempotencyKey:"q"}))).data;assert.equal(q.state,"QUOTED");
  const submitted=(await route(r,input("generation","submit",j.jobId,{}, {idempotencyKey:"s"}))).data;
  await local.execute(submitted.providerJobRef);local.verify(submitted.providerJobRef);local.settle(submitted.providerJobRef);await restarted.pollGeneration({surfaces:f.s});
  const status=(await route(restarted,input("generation","getStatus",j.jobId))).data;assert.equal(status.state,"SUCCEEDED");
  const ingest=input("workspace","ingest",project.projectId,{jobId:j.jobId},{expectedRevision:project.versionHeadId,idempotencyKey:"i"});
  storage.lose();await assert.rejects(route(r,ingest),/interrupted storage response/);assert.equal(storage.puts,1);
  await assert.rejects(route(restarted,input("workspace","update",project.projectId,{promptDraft:"changed"},{expectedRevision:project.versionHeadId,idempotencyKey:"fenced"})),/RECONCILIATION_REQUIRED/);
  assert.equal(await restarted.recoverWorkspace({surfaces:f.s}),1);
  const take=(await route(restarted,ingest)).data;assert.equal(take.artifacts.length,4);assert.equal(storage.puts,4);
  const read=input("workspace","artifact",project.projectId,{takeId:take.takeId,index:0});
  const bytes=Buffer.from((await route(restarted,read)).data.contentBase64,"base64");assert.equal(bytes.toString("ascii",0,4),"RIFF");assert.equal(bytes.length,240044);
  await assert.rejects(f.route(restarted,{...read,actorRef:"bob"}));storage.tamper(true);await assert.rejects(route(restarted,read));storage.tamper(false);storage.deny(true);await assert.rejects(route(restarted,read));storage.deny(false);
  let p=(await route(restarted,input("workspace","get",project.projectId))).data;assert.equal(p.promptDraft,"first prompt");assert.equal(p.lyricsDraft,"secret lyrics");
  const mutate=async(op,payload,id)=>{const result=await route(restarted,input("workspace",op,project.projectId,payload,{expectedRevision:p.versionHeadId,idempotencyKey:id}));p=(await route(restarted,input("workspace","get",project.projectId))).data;return result.data};
  await mutate("select",{takeId:take.takeId},"sel");await mutate("favorite",{takeId:take.takeId,enabled:true},"fav");await mutate("save",{takeId:take.takeId},"save");
  await mutate("update",{promptDraft:"second prompt"},"u");await mutate("restoreVersion",{versionId:project.versionHeadId},"v");assert.equal(p.promptDraft,"first prompt");
  const exp=await mutate("export",{},"exp");const exported=(await route(restarted,input("workspace","readExport",project.projectId,{exportId:exp.exportId}))).data;assert.equal(exported.project.projectId,project.projectId);
  await mutate("archive",{},"a");assert.equal(p.status,"ARCHIVED");await mutate("restore",{},"r");assert.equal(p.status,"ACTIVE");
  const del=input("workspace","delete",project.projectId,{}, {expectedRevision:p.versionHeadId,idempotencyKey:"d"});
  assert.equal((await route(restarted,del)).data.servingRevoked,true);assert.equal(storage.deletes,0);
  await assert.rejects(route(r,read));await assert.rejects(route(r,create),/NOT_FOUND/);await assert.rejects(route(r,mk),/NOT_FOUND/);
  await assert.rejects(route(r,input("generation","getStatus",j.jobId)));
  await restarted.sweepPrivate({surfaces:f.s});assert.equal(storage.deletes,5);assert.equal((await route(r,del)).data.tombstoned,true);
  assert.equal((await route(r,input("workspace","list",owner))).data.some(x=>x.projectId===project.projectId),false);
  const pendingExport=input("workspace","export",other.projectId,{}, {expectedRevision:other.versionHeadId,idempotencyKey:"lost-export"});
  storage.lose();await assert.rejects(route(r,pendingExport),/interrupted storage response/);
  const deleted=await route(restarted,input("workspace","delete",other.projectId,{}, {expectedRevision:other.versionHeadId,idempotencyKey:"pending-delete"}));
  assert.equal(deleted.data.servingRevoked,true);assert.equal(deleted.data.cleanupPending,true);
  assert.equal(await restarted.recoverWorkspace({surfaces:f.s}),0);
  await restarted.sweepPrivate({surfaces:f.s});assert.equal(storage.deletes,6);
  await assert.rejects(route(r,pendingExport),/NOT_FOUND/);
  await assert.rejects(route(r,{...create,idempotencyKey:"other"}),/NOT_FOUND/);
 }finally{await p2.end();await local.close()}
});

test("R11 native Creative publication, independent holder acceptance and PostgreSQL checkpoint recovery", {timeout:180000},async()=>{
 const {nativeCreative420}=await import("./r11-native-creative-fixture.mjs"),{resourceFixture420}=await import("./r10-storage-fixture.mjs");
 const f=await fixture({chainId:31337}),native=await nativeCreative420(f.config),local=await localCompute420(f.config,{actor:native.actorRef}),p2=new pg.Pool({connectionString:url,max:3});
 const owner=native.actorRef,storage=resourceFixture420(local.config,local.dir+"/private");
 const bound=bindComputeDomain420(f.config,{domainDependencies:{...f.dependencies,observeExternalEffect:async()=>null,verifyExternalEffect:async()=>false},checkDependencies:async()=>true},local.client,local.computeGraphHash,"500");
 const resolve=bound.domainDependencies.resolveGenerationProvider;
 const make=pool=>f.make({pool,dependencies:{...bound.domainDependencies,creativeKernel:null,canonicalPublication:native.make(),privateStorage:storage.storage(),async resolveGenerationProvider(req,ctx){const p=await resolve(req,ctx);p.authorizeIntent=local.authorize;return p}}});
 const route=(runtime,i)=>f.route(runtime,{...i,actorRef:owner});
 try{
  const r=make(pool),r2=make(p2),project=(await route(r,input("workspace","create",owner,{title:"private generated recording",lyricsDraft:"private lyrics must never be public"},{idempotencyKey:"project"}))).data;
  const j=(await route(r,input("generation","create",project.projectId,{request:{prompt:"private qualification recording",durationSec:15,mode:"VOCAL",lyrics:"private lyrics must never be public"}},{idempotencyKey:"job"}))).data;
  await route(r,input("generation","quote",j.jobId,{modelId:local.capability.modelId,modelVersion:local.capability.modelVersion},{idempotencyKey:"quote"}));
  const submitted=(await route(r,input("generation","submit",j.jobId,{},{idempotencyKey:"submit"}))).data;
  await local.execute(submitted.providerJobRef);local.verify(submitted.providerJobRef);local.settle(submitted.providerJobRef);await r2.pollGeneration({surfaces:f.s});
  const take=(await route(r2,input("workspace","ingest",project.projectId,{jobId:j.jobId},{idempotencyKey:"ingest",expectedRevision:project.versionHeadId}))).data;
  let p=(await route(r2,input("workspace","get",project.projectId))).data;
  for(const op of ["select","save"]){await route(r2,input("workspace",op,project.projectId,{takeId:take.takeId},{idempotencyKey:op,expectedRevision:p.versionHeadId}));p=(await route(r2,input("workspace","get",project.projectId))).data}
  const H=x=>"0x"+digest420(x),art=take.artifacts.find(x=>x.kind==="ARTWORK"),mix=take.artifacts.find(x=>x.kind==="MIX");
  const publication={title:"Native qualification release",creatorMetadataHash:H("profile"),compositionHash:H("composition"),workMetadataHash:H("work metadata"),recordingMetadataHash:H("recording metadata"),artworkHash:art.integrity,royaltyScheduleVersion:1,declarationCommitment:H("explicit declaration"),workCredits:[{profileRef:"SELF",roleCode:1},{profileRef:"1",roleCode:2}],recordingCredits:[{profileRef:"SELF",roleCode:1},{profileRef:"1",roleCode:2}],workRightsSplit:[{profileRef:"SELF",bps:7000},{profileRef:"1",bps:3000}],recordingRightsSplit:[{profileRef:"SELF",bps:6000},{profileRef:"1",bps:4000}]};
  const command=input("publication","publish",p.projectId,{takeId:take.takeId,publication},{expectedRevision:p.versionHeadId,idempotencyKey:"publish"});
  const status=()=>route(r2,input("publication","status",p.projectId,{takeId:take.takeId}));
  await assert.rejects(f.route(r2,{...command,actorRef:native.otherRef}));
  await assert.rejects(route(r2,{...command,payload:{takeId:take.takeId,publication:{...publication,workRightsSplit:[{profileRef:"SELF",bps:10000,accepted:true}]}}}));
  const begun=await route(r,command);assert.equal(begun.status,"PENDING");assert.equal(native.signed,0);
  await assert.rejects(route(r2,{...command,payload:{takeId:take.takeId,publication:{...publication,title:"substitution"}},idempotencyKey:"new-key"}),/REPLAY_DETECTED/);
  await assert.rejects(route(r2,input("workspace","update",p.projectId,{title:"interference"},{expectedRevision:p.versionHeadId,idempotencyKey:"blocked"})),/RECONCILIATION_REQUIRED/);
  native.deny(true);await assert.rejects(route(r2,command));assert.equal(native.signed,0);native.deny(false);
  let done=null,interrupted=false;
  for(let i=0;i<100;i++){
   const before=(await status()).data;
   if(before.pendingStage==="work"&&!interrupted){native.lose();await assert.rejects(route(r,command),/interrupted response/);const signed=native.signed,submitted=native.submitted;assert.equal((await status()).data.pendingStage,"work");assert.equal(await r2.recoverPublications(),1);assert.equal(native.signed,signed);assert.equal(native.submitted,submitted);interrupted=true;continue}
   const out=await route(i%2?r:r2,command);if(out.data.status==="PUBLISHED"){done=out.data;break}assert.equal(out.status,"PENDING");
  }
  assert.ok(interrupted&&done,"native publication must reach PUBLISHED");assert.deepEqual(done.completedStages,["PROFILE_READY","WORK_REGISTERED","WORK_RIGHTS_FINALIZED","WORK_ACTIVE","RECORDING_REGISTERED","RECORDING_RIGHTS_FINALIZED","RECORDING_ACTIVE","MEDIA_PUBLISHED","PROVENANCE_FINALIZED","RELEASE_DRAFT","RELEASE_PUBLISHED"]);
  const refs=done.refs;assert.equal(refs.creatorId,"2");assert.equal(refs.workId,"1");assert.equal(refs.recordingId,"1");assert.equal(refs.releaseId,"1");assert.equal(refs.workRightsVersion,"1");assert.equal(refs.recordingRightsVersion,"1");assert.equal(native.placements,1);assert.equal(native.docs,1);assert.equal(native.reads,2);
  assert.equal((await native.contracts.works.work(1)).registrantProfileId,2n);
  assert.equal((await native.contracts.recordings.recording(1)).masterHash,"0x"+mix.integrity.replace("sha256:",""));
  assert.equal((await native.contracts.catalog.release(1)).metadataHash,refs.releaseMetadataHash);
  assert.equal((await native.contracts.catalog.release(1)).status,1n);
  assert.equal((await native.contracts.resolver.resolvePublished(1,1)).masterContentHash,"0x"+mix.integrity.replace("sha256:",""));
  const document=await native.readDocument(refs.releaseMetadataHash);assert.equal(document.creatorId,refs.creatorId);assert.equal(document.provenance.publication.recordingId,refs.recordingId);assert.equal(document.media.manifestHash,refs.mediaManifestHash);assert.equal(JSON.stringify(document).includes("private lyrics"),false);assert.equal(JSON.stringify(document).includes("private qualification recording"),false);
  const count=native.submitted;assert.deepEqual((await route(r2,command)).data.refs,refs);assert.deepEqual((await route(r,{...command,idempotencyKey:"new-replay"})).data.refs,refs);assert.equal(native.submitted,count);
  assert.equal((await native.contracts.works.queryFilter(native.contracts.works.filters.WorkRegistered())).length,1);
  assert.equal((await native.contracts.recordings.queryFilter(native.contracts.recordings.filters.RecordingRegistered())).length,1);
  assert.equal((await native.contracts.catalog.queryFilter(native.contracts.catalog.filters.ReleaseCreated())).length,1);
  assert.equal(native.signed,native.submitted);
  console.log("R11 canonical IDs, exact rights versions, public media/provenance bytes and no duplicate registrations after native response loss");
 }finally{await p2.end();await local.close();await native.close()}
});
