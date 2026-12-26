import test from "node:test";
import assert from "node:assert/strict";
import {validateSession,validatePage,fetchPrivate} from "../workspace.js";
const origin="https://private.example";
const base={enabled:true,privateApiBaseUrl:origin+"/"};
const owner={version:"grow-private-v1",authenticated:true,tenantId:"tenant-a",subjectId:"owner",sections:["plants","genetics","lineage","plant_history","cultivation"],actions:["plants.create","plants.transition","plants.clone","plants.link","genetics.register","cultivation.record"],csrf:"a".repeat(64),expiresAt:new Date(Date.now()+60000).toISOString()};
test("new private actions remain strictly scoped and actor cannot be supplied by client",async()=>{
 const calls=[];
 const api=await fetchPrivate(base,origin,async(url,opts)=>{
  calls.push({url,opts});
  if(url.endsWith("/session"))return {ok:true,headers:{get:()=>"application/json"},text:async()=>JSON.stringify(owner)};
  if(opts.method==="GET")return {ok:true,headers:{get:()=>"application/json"},text:async()=>JSON.stringify({version:"grow-private-v1",tenantId:"tenant-a",section:"lineage",items:[]})};
  return {ok:true,status:204,headers:{get:()=>null}};
 });
 assert.equal(validateSession(owner).actions.length,6);
 await api.post("/v1/private/action/plants",{operation:"clone",facilityId:"f",zoneId:"z",parentId:"p",label:"record",requestId:"r"});
 assert.equal(calls[1].opts.headers["X-CSRF-Token"],owner.csrf);
 await assert.rejects(api.post("/v1/private/action/plants",{operation:"clone",actor:"forged"}));
 await assert.rejects(api.post("/v1/private/action/genetics",{operation:"delete"}));
 await api.request("/v1/private/dashboard/lineage?plantId=p");
 await assert.rejects(api.request("/v1/private/dashboard/plants?plantId=p"));
 assert.equal(calls.length,3);
});
test("provenance notes are bounded and cross tenant history rejected",()=>{
 const s=validateSession(owner), item={id:"record",title:"Observed",summary:"Recorded UTC",detail:"<img src=x>",tenantId:"tenant-a"};
 const good={version:"grow-private-v1",tenantId:"tenant-a",section:"cultivation",items:[item]};
 assert.equal(validatePage(good,"cultivation",s)[0].detail,item.detail);
 assert.throws(()=>validatePage({...good,items:[{...item,tenantId:"other"}]},"cultivation",s));
 assert.throws(()=>validatePage({...good,items:[{...item,detail:"x".repeat(2001)}]},"cultivation",s));
});
