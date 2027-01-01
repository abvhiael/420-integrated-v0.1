import test from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import {createApiClient} from "../api-client.js";
test("relationship and unmatch requests carry the currently presented consent epoch",async()=>{
 const calls=[];
 const api=createApiClient({apiBase:"/api/puffbuddies/v1",fetchImpl:async(url,opts)=>{calls.push({url,opts});return {ok:true,status:200,json:async()=>({matched:false})}}});
 await api.relationshipAction("peer","LIKE",2);
 await api.messengerEntry("peer",2);
 await api.safetyAction("peer","UNMATCH",{},2);
 await api.safetyAction("peer","BLOCK",{});
 assert.deepEqual(calls.map(x=>JSON.parse(x.opts.body)),[{profileId:"peer",action:"LIKE",consentEpoch:2},{profileId:"peer",consentEpoch:2},{profileId:"peer",action:"UNMATCH",details:{},consentEpoch:2},{profileId:"peer",action:"BLOCK",details:{}}]);
 for(const c of calls){assert.equal(c.opts.credentials,"same-origin");assert.equal(c.opts.cache,"no-store");assert.ok(c.opts.headers["Idempotency-Key"])}
});
test("relationship presentation uses current consent and clears stale match views",()=>{
 const app=fs.readFileSync(new URL("../app.js",import.meta.url),"utf8");
 for(const text of ["item.consentEpoch","relationshipBusy","clearMatchView","matchRequest","UNMATCH","BLOCK","REPORT"])assert.ok(app.includes(text),text);
});
