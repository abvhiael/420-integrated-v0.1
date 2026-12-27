import test from "node:test";
import assert from "node:assert/strict";
import {buildGenerationProvenance420} from "../src/provenance.js";
import {buildGenerationRequest420} from "../src/schema.js";
import {createProductionSecurity420} from "../src/production-security.js";
import {RegisterPublishCoordinator420} from "../src/register-publish.js";
import {GenerationProvider420} from "../src/provider.js";
const request={prompt:"a song",referenceAudio:{path:"AUTHORIZED_STORAGE_REF",storageRef:"storage:reference",authorizationRef:"consent:1",sourceRecordingId:"recording:1"}};
test("reference purpose and source must be bound",()=>{
 assert.throws(()=>buildGenerationRequest420({...request,referenceAudio:{...request.referenceAudio,purpose:"TRAINING"}}),/training authorization/);
 assert.throws(()=>buildGenerationRequest420({...request,referenceAudio:{...request.referenceAudio,sourceRecordingId:null}}),/sourceRecordingId/);
});
test("production reference requires actor, proof and a live canonical grant",async()=>{
 let allowed=true,calls=[];
 const s=createProductionSecurity420({wallet:{verifySession:()=>true},creative:{verifyAuthorization:x=>{calls.push(x);return allowed&&x.actor==="alice"&&x.resource==="recording:1"&&x.storageRef==="storage:reference"&&x.authorizationRef==="consent:1"&&x.proof==="grant";}},provider:{verifyResult:()=>true},identity:{verifyEligibility:()=>true},replayStore:{consumeOnce:()=>true},rateStore:{consumeQuota:()=>true}});
 const mgr=s.createJobManager();
 assert.throws(()=>mgr.create(request),/actor-bound reference consent/);
 const job=mgr.create(request,{actor:"alice",rightsProof:"grant"});
 assert.throws(()=>mgr.create(request,{actor:"bob",rightsProof:"grant"}),/different material/);
 const provider=new GenerationProvider420();
 await mgr.quote(job.jobId,provider,{modelId:"mock:music",modelVersion:"1.0.0"});
 allowed=false;
 await assert.rejects(mgr.submit(job.jobId,provider),/reference consent/);
 assert.equal(calls.at(-1).action,"SUBMIT");
 assert.equal(calls.at(-1).requestDigest,job.requestDigest);
});
test("production cannot use deterministic kernel even with verifier",()=>{
 assert.throws(()=>new RegisterPublishCoordinator420({production:true,verifyCreativeRights:()=>true}),/canonical Creative kernel required/);
});
