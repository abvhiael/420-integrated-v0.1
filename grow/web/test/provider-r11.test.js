import test from "node:test";
import assert from "node:assert/strict";
import {validateExternalFeatures,validateSession,fetchPrivate,EXTERNAL_DEFERRED} from "../workspace.js";
const origin="https://grow.example",externalFeatures={ai:EXTERNAL_DEFERRED,compute:EXTERNAL_DEFERRED,privateMedia:EXTERNAL_DEFERRED,storage:EXTERNAL_DEFERRED};
const session={version:"grow-private-v1",authenticated:true,tenantId:"tenant",subjectId:"operator",sections:["advice"],actions:["advice.consent","advice.withdraw","advice.submit","advice.review"],csrf:"a".repeat(64),expiresAt:new Date(Date.now()+60000).toISOString(),externalFeatures};
test("external provider activation cannot be inferred or forged",()=>{
 assert.deepEqual(validateExternalFeatures(undefined),externalFeatures);
 assert.deepEqual(validateSession(session).externalFeatures,externalFeatures);
 for(const key of Object.keys(externalFeatures)){
  assert.throws(()=>validateSession({...session,externalFeatures:{...externalFeatures,[key]:"ENABLED"}}));
 }
 assert.throws(()=>validateExternalFeatures(null));
 assert.throws(()=>validateExternalFeatures({...externalFeatures,upload:true}));
 assert.throws(()=>validateSession({...session,actions:[...session.actions,"advice.generate"]}));
});
test("only local consent, reference and human review cross the browser boundary",async()=>{
 let calls=[];
 const api=await fetchPrivate({enabled:true,privateApiBaseUrl:origin+"/"},origin,async(url,opts)=>{
  calls.push({url,opts});
  if(url.endsWith("/session"))return {ok:true,headers:{get:()=>"application/json"},text:async()=>JSON.stringify(session)};
  return {ok:true,status:204,headers:{get:()=>null}};
 });
 await api.post("/v1/private/action/advice",{operation:"submit",kind:"PLANT",sourceId:"plant",parentId:"consent"});
 for(const op of ["generate","record","execute","dispatch","settle","upload","retrieve","publish"])await assert.rejects(api.post("/v1/private/action/advice",{operation:op}));
 for(const key of ["photo","image","exif","metadata","storageKey","providerToken","computeJobId","prompt"])await assert.rejects(api.post("/v1/private/action/advice",{operation:"submit",[key]:"private"}));
 for(const path of ["/v1/private/ai/generate","/v1/private/compute/jobs","/v1/private/media/upload","/v1/private/storage/object"])await assert.rejects(api.request(path));
 assert.equal(calls.length,2);
 assert.equal(calls[1].opts.credentials,"same-origin");
 assert.equal(calls[1].opts.redirect,"error");
});
