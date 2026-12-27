import test from "node:test";
import assert from "node:assert/strict";
import {validateSession,fetchPrivate} from "../workspace.js";
const origin="https://private.example";
const session={version:"grow-private-v1",authenticated:true,tenantId:"tenant",subjectId:"operator",sections:["harvests","inventory"],actions:["harvests.record","harvests.plan","harvests.export","inventory.create","inventory.adjust","inventory.transfer","inventory.export"],csrf:"a".repeat(64),expiresAt:new Date(Date.now()+60000).toISOString()};
test("stock and harvest workflows permit only private scoped endpoints and fields",async()=>{
 const calls=[];
 const api=await fetchPrivate({enabled:true,privateApiBaseUrl:origin+"/"},origin,async(url,opts)=>{
  calls.push({url,opts});
  if(url.endsWith("/session"))return {ok:true,headers:{get:()=>"application/json"},text:async()=>JSON.stringify(session)};
  if(opts.method==="GET")return {ok:true,headers:{get:()=>"application/json"},text:async()=>JSON.stringify({items:[]})};
  return {ok:true,status:204,headers:{get:()=>null}};
 });
 await api.post("/v1/private/action/harvests",{operation:"record",sourceId:"p",amount:100});
 await api.post("/v1/private/action/inventory",{operation:"transfer",sourceId:"a",destinationId:"b",amount:10});
 await api.post("/v1/private/action/inventory",{operation:"adjust",kind:"ADJUST_IN",parentId:"debit",amount:1});
 await api.request("/v1/private/dashboard/harvests?kind=analytics");
 await api.request("/v1/private/dashboard/inventory?lotId=l");
 await assert.rejects(api.post("/v1/private/action/harvests",{operation:"record",balance:999}));
 await assert.rejects(api.post("/v1/private/action/inventory",{operation:"mint"}));
 await assert.rejects(api.request("/v1/private/dashboard/inventory/../harvests?kind=analytics"));
 assert.throws(()=>validateSession({...session,actions:["inventory.mint"]}));
 assert.equal(calls.length,6);
});
