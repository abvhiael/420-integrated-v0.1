import test from "node:test";
import assert from "node:assert/strict";
import {GenerationJobManager420} from "../../generate/src/jobs.js";
import {financialClosed420} from "../src/compute-execution.mjs";
import {computeRequestKey420} from "../src/compute-authority.mjs";
import {localCompute420,owner} from "./local-compute-fixture.mjs";
const request=(extra={})=>({prompt:"qualification music",durationSec:15,mode:"VOCAL",lyrics:"radio snow motel glow",...extra});
async function quoted(f,manager,r){
 const job=manager.create(r,{actor:owner,rightsProof:r.referenceAudio?"consent":null,timeoutMs:120000});
 const p=f.provider(job,"quote");
 const q=await manager.quote(job.jobId,p,{modelId:f.capability.modelId,modelVersion:f.capability.modelVersion});return {q,p};
}
async function submitted(f,manager,r){
 const {q,p}=await quoted(f,manager,r);p.context={job:q,operation:"submit"};const j=await manager.submit(q.jobId,p);return {j,p};
}
test("R09 canonical graph, committed deployment capability, effective fixed price and advisory capacity",async()=>{
 const f=await localCompute420();try{
  const d=await f.client.discoverMusicGenerationCandidates();assert.equal(d.length,1);assert.equal(d[0].authoritative,false);assert.equal(d[0].quotedPrice,"420");
  f.setTamper("manifest");await assert.rejects(f.client.discoverMusicGenerationCandidates(),e=>e.code==="INTEGRITY_MISMATCH");f.setTamper(null);
  f.setActive(false);assert.deepEqual(await f.client.discoverMusicGenerationCandidates(),[]);f.setActive(true);f.setCapacity(0);assert.deepEqual(await f.client.discoverMusicGenerationCandidates(),[]);f.setCapacity(2);
  const m=new GenerationJobManager420(),{q,p}=await quoted(f,m,request());f.setPrice("421");p.context={job:q,operation:"submit"};await assert.rejects(m.submit(q.jobId,p),e=>e.code==="NO_CAPACITY");assert.equal(f.submissions,0);
 }finally{await f.close()}
});
test("R09 actual provider runtime renders vocal, instrumental, reference audio and supported artifacts with verified commitments",async()=>{
 const f=await localCompute420(),m=new GenerationJobManager420({requireCanonicalResult:true,verifyReferenceRights:r=>r.actor===owner&&r.proof==="consent",verifyProviderResult:()=>false});
 try{
  const a=await submitted(f,m,request({referenceAudio:{path:"AUTHORIZED_STORAGE_REF",storageRef:"local://approved-reference",authorizationRef:"consent",sourceRecordingId:"reference-recording"}}));
  assert.equal(a.j.state,"SUBMITTED");assert.equal(f.money().escrow,420n);await f.execute(a.j.providerJobRef);assert.equal(f.renders,1);
  let got=await a.p.reconcileJob(a.j,m);assert.equal(got.state,"RUNNING");assert.equal(got.outputManifest,null);
  f.verify(a.j.providerJobRef,400n);got=await a.p.reconcileJob(got,m);assert.equal(got.state,"SUCCEEDED");assert.equal(got.executionEvidence.earnedAmount,"400");assert.equal(financialClosed420(got.executionEvidence),false);
  const kinds=got.outputManifest.artifacts.map(x=>x.kind);assert.deepEqual(kinds,["MIX","STEM","LYRICS_TIMING","ARTWORK"]);const mix=f.artifacts.get(got.outputManifest.artifacts[0].storageRef);assert.equal(mix.toString("ascii",0,4),"RIFF");assert.equal(mix.readUInt32LE(40),15*8000*2);assert.ok(mix.subarray(44).some(x=>x!==0));
  f.settle(a.j.providerJobRef);got=await a.p.reconcileJob(got,m);assert.equal(got.executionEvidence.status,"SETTLED");assert.equal(financialClosed420(got.executionEvidence),false);
  f.refund(a.j.providerJobRef);got=await a.p.reconcileJob(got,m);assert.ok(financialClosed420(got.executionEvidence));assert.equal(got.executionEvidence.refundAmount,"20");assert.deepEqual(f.money(),{payer:99600n,escrow:0n,provider:400n,total:100000n});
  const b=await submitted(f,m,request({prompt:"instrumental qualification",mode:"INSTRUMENTAL",lyrics:null}));await f.execute(b.j.providerJobRef);f.verify(b.j.providerJobRef);f.settle(b.j.providerJobRef);
  const instrumental=await b.p.reconcileJob(b.j,m);assert.equal(instrumental.state,"SUCCEEDED");assert.deepEqual(instrumental.outputManifest.artifacts.map(x=>x.kind),["MIX","STEM","ARTWORK"]);
  assert.notDeepEqual(f.artifacts.get(instrumental.outputManifest.artifacts[0].storageRef),mix);assert.equal(f.renders,2);assert.equal(f.money().total,100000n);assert.equal(f.money().escrow,0n);
 }finally{await f.close()}
});
test("R09 exact Wallet authorization, funding proof, cancellation and timeout retain canonical financial authority",async()=>{
 const f=await localCompute420(),m=new GenerationJobManager420();try{
  const {q,p}=await quoted(f,m,request());p.context={job:q,operation:"submit"};p.authorizeIntent=async()=>null;await assert.rejects(m.submit(q.jobId,p),/unbound Compute submission/);assert.equal(f.submissions,0);p.authorizeIntent=f.authorize;
  const j=await m.submit(q.jobId,p);f.setTamper("funding");await assert.rejects(p.execution(j.providerJobRef),e=>e.code==="INTEGRITY_MISMATCH");f.setTamper("payer");await assert.rejects(p.execution(j.providerJobRef),e=>e.code==="INTEGRITY_MISMATCH");f.setTamper(null);
  const cancelled=await m.cancel(j.jobId,p);assert.equal(cancelled.state,"CANCELLED");assert.equal(f.cancellations,1);assert.equal(f.money().escrow,420n);
  f.refund(j.providerJobRef);const done=await p.reconcileJob(cancelled,m);assert.equal(done.state,"CANCELLED");assert.equal(done.executionEvidence.refundAmount,"420");assert.ok(financialClosed420(done.executionEvidence));assert.equal(f.money().payer,100000n);
  const next=await submitted(f,m,request({prompt:"timeout qualification"}));const localDeadline={...next.j,deadlineAt:Date.now()-1};let observed=await next.p.reconcileJob(localDeadline,m);assert.equal(observed.state,"RUNNING");assert.equal(observed.lastError.code,"TIMEOUT");assert.equal(f.money().escrow,420n);
  f.expire(next.j.providerJobRef);observed=await next.p.reconcileJob(observed,m);assert.equal(observed.state,"FAILED");assert.equal(financialClosed420(observed.executionEvidence),false);f.refund(next.j.providerJobRef);
  observed=await next.p.reconcileJob(observed,m);assert.ok(financialClosed420(observed.executionEvidence));assert.equal(f.money().payer,100000n);assert.equal(f.money().total,100000n);
 }finally{await f.close()}
});
test("R09 altered result bytes and canonical binding drift cannot become successful publication or settlement",async()=>{
 const f=await localCompute420(),m=new GenerationJobManager420();try{
  const {j,p}=await submitted(f,m,request());await f.execute(j.providerJobRef);f.verify(j.providerJobRef);f.setTamper("artifact");let got=await p.reconcileJob(j,m);assert.equal(got.state,"FAILED");assert.equal(got.outputManifest,null);assert.equal(got.executionEvidence.resultVerificationPending,true);
  f.setTamper("workerOutput");await assert.rejects(p.reconcileJob(j,m),e=>e.code==="INTEGRITY_MISMATCH");f.setTamper("price");await assert.rejects(p.reconcileJob(j,m),e=>e.code==="INTEGRITY_MISMATCH");f.setTamper(null);got=await p.reconcileJob(j,m);assert.equal(got.state,"SUCCEEDED");assert.equal(got.executionEvidence.settlementRef,null);
 }finally{await f.close()}
});
