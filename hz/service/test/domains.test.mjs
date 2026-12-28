import test from "node:test";
import assert from "node:assert/strict";
import {composeProductionDomains420,authorizationDigest,bindProductionDomains} from "../src/domains.mjs";
import {GenerationJobManager420,GenerationJobStore420} from "../../generate/src/jobs.js";
import {ProjectWorkspace420,DeterministicPrivateStorage420} from "../../generate/src/project-workspace.js";
import {CommunityStore420} from "../../generate/src/community.js";
import {Charts420} from "../../generate/src/charts.js";
import {routeTable} from "../src/host.mjs";
const config={production:true,chainId:420,networkId:"local",serviceId:"hz"};
const call=(domain,operation,resourceRef,payload={},extra={})=>({domain,operation,resourceRef,payload,actorRef:"alice",idempotencyKey:"idem",...extra});
const actorFor=(input,actorRef="alice")=>({actorRef,authorized:true,audience:"hz",expiresAt:Date.now()+60000,authorizationRef:"wallet-proof",materialDigest:authorizationDigest(input,config),communitySession:{accountRef:actorRef,verified:true,scope:"420hz:community:write",domain:"420hz",expiresAt:Date.now()+60000}});
function fixture(){
 // This is a qualification-only transaction fixture, not a production store.
 const s=new DeterministicPrivateStorage420(),storage={put:s.put.bind(s),get:s.get.bind(s),delete:s.delete.bind(s),has:s.has.bind(s)};
 const workspace=new ProjectWorkspace420({storage});
 const base=new GenerationJobStore420(),store={get:base.get.bind(base),getByClientRequestId:base.getByClientRequestId.bind(base),put:base.put.bind(base),list:base.list.bind(base)};
 const generation=new GenerationJobManager420({store,requireCanonicalResult:true,verifyProviderResult:()=>false,verifyReferenceRights:()=>false});
 const community=new CommunityStore420({source:{creator:id=>({id,status:"ACTIVE",visibility:"PUBLIC"}),recording:id=>({id,status:"ACTIVE",visibility:"PUBLIC"})},production:true,verifySession:({actor})=>actor==="alice"});
 const recording=id=>({id,status:"PUBLISHED",visibility:"PUBLIC",creatorId:"artist"});recording.list=()=>[{id:"r",creatorId:"artist",publishedAt:10,genre:"rock"}];
 const charts=new Charts420({recording,creator:()=>({status:"ACTIVE"}),production:true,qualification:()=>false,verifyCheckpoint:()=>false});
 const tx={workspace,generation,community,charts};
 const records=new Map();
 const runtime={async withTransaction(ctx,work){if(ctx.key&&records.has(ctx.key)){const old=records.get(ctx.key);if(old.digest!==ctx.materialDigest)throw Object.assign(Error("REPLAY_DETECTED"),{status:409});return old.result}const result=await work(tx);if(ctx.key)records.set(ctx.key,{digest:ctx.materialDigest,result});return result}};
 const domains=composeProductionDomains420({config,runtime});
 const run=(i,actor=actorFor(i))=>domains[i.domain][i.operation]({input:i,actor});
 return {domains,run,tx,runtime};
}
test("every host route has concrete production composition and no arbitrary composer override",()=>{
 const f=fixture();for(const [domain,op] of routeTable)assert.equal(typeof f.domains[domain][op],"function");
 assert.throws(()=>bindProductionDomains(config,{composeDomains:()=>({})}),/DEPENDENCY_UNAVAILABLE/);
 const b=bindProductionDomains(config,{domainRuntime:f.runtime,composeDomains:()=>{throw Error("untrusted override")}});
 assert.notEqual(b.composeDomains,undefined);
});
test("workspace real coordinator enforces actor, revision, payload commitment and idempotency",async()=>{
 const f=fixture(),create=call("workspace","create","alice",{title:"album"});
 const a=await f.run(create),p=a.data;assert.equal(p.ownerRef,"alice");assert.equal(p.title,"album");
 assert.equal((await f.run(create)).data.projectId,p.projectId);
 await assert.rejects(f.run({...create,payload:{title:"changed"}}),/REPLAY_DETECTED/);
 const update=call("workspace","update",p.projectId,{title:"new"},{expectedRevision:p.versionHeadId,idempotencyKey:"update"});
 await assert.rejects(f.run({...update,payload:{title:"tampered"}},actorFor(update)),/FORBIDDEN/);
 const changed=await f.run(update);assert.equal(changed.data.title,"new");
 await assert.rejects(f.run({...update,idempotencyKey:"different"}),/STALE_STATE/);
 await assert.rejects(f.run(call("workspace","create","bob",{title:"private"},{idempotencyKey:"b"})),/FORBIDDEN/);
 await assert.rejects(f.run(call("workspace","create","alice",{ownerRef:"bob"},{idempotencyKey:"forged"})),/INVALID_ARGUMENT/);
});
test("production generation job ownership and private proof redaction through real manager",async()=>{
 const f=fixture(),p=(await f.run(call("workspace","create","alice",{title:"album"}))).data;
 const input=call("generation","create",p.projectId,{request:{prompt:"original song"},rightsProof:"private-reference-proof"},{idempotencyKey:"job"});
 const job=(await f.run(input)).data;assert.ok(job.jobId);assert.equal(job.state,"DRAFT");assert.equal(job.rightsProof,undefined);
 const other=call("generation","getStatus",job.jobId,{}, {actorRef:"bob"});
 await assert.rejects(f.run(other,actorFor(other,"bob")),/NOT_FOUND/);
 f.tx.generation=new GenerationJobManager420({requireCanonicalResult:true,verifyProviderResult:()=>false});
 await assert.rejects(f.run(call("generation","getStatus",job.jobId)),/DEPENDENCY_UNAVAILABLE/);
});
test("community follows use actual production verifier; public charts cannot mutate or supply time",async()=>{
 const f=fixture(),i=call("community","follow","artist",{enabled:true});
 assert.equal((await f.run(i)).data.actor,"alice");
 const bad=call("community","follow","artist",{enabled:false},{idempotencyKey:"bad"});
 await assert.rejects(f.run(bad,{...actorFor(bad),communitySession:{accountRef:"bob"}}),/FORBIDDEN/);
 const q=call("charts","discover","catalog",{}, {actorRef:undefined});
 assert.equal((await f.run(q,null)).data[0].id,"r");
 await assert.rejects(f.run({...q,payload:{asOf:1}},null),/INVALID_ARGUMENT/);
});
