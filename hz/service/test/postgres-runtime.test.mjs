import test from "node:test";
import assert from "node:assert/strict";
import pg from "pg";
import {randomBytes,randomUUID} from "node:crypto";
import {createPostgresDomainRuntime420,migrateRuntime420,runtimeNamespace,postgresOptions} from "../src/postgres-runtime.mjs";
import {composeProductionDomains420,authorizationDigest,authorizationMaterial,bindProductionDomains} from "../src/domains.mjs";
import {createProductionSurfaces420} from "../../generate/src/production-surfaces.js";
import {AwardsDomain420} from "../../generate/src/awards.js";
import {digest420} from "../../generate/src/schema.js";
import {createHost420} from "../src/host.mjs";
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
async function fixture({initialize=true}={}){
 const config={production:true,chainId:420,networkId:"qualification",serviceId:"hz:"+randomUUID()},key=randomBytes(32),dependencies=deps(),s=surfaces();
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
