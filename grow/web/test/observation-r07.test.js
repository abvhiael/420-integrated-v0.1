import test from "node:test";
import assert from "node:assert/strict";
import {validateSession,fetchPrivate} from "../workspace.js";
const origin="https://private.example";
const session={version:"grow-private-v1",authenticated:true,tenantId:"tenant",subjectId:"operator",sections:["environment","equipment"],actions:["environment.register","environment.revoke","environment.record"],csrf:"a".repeat(64),expiresAt:new Date(Date.now()+60000).toISOString()};
test("sensor workflows remain scoped and never expose device control or signing keys",async()=>{
 const calls=[];
 const api=await fetchPrivate({enabled:true,privateApiBaseUrl:origin+"/"},origin,async(url,opts)=>{
  calls.push({url,opts});
  if(url.endsWith("/session"))return {ok:true,headers:{get:()=>"application/json"},text:async()=>JSON.stringify(session)};
  if(opts.method==="GET")return {ok:true,headers:{get:()=>"application/json"},text:async()=>JSON.stringify({items:[]})};
  return {ok:true,status:204,headers:{get:()=>null}};
 });
 await api.post("/v1/private/action/environment",{operation:"register",publicKey:"a".repeat(64),label:"sensor",intervalSeconds:10});
 assert.equal(calls[1].opts.headers["X-CSRF-Token"],session.csrf);
 await assert.rejects(api.post("/v1/private/action/environment",{operation:"register",privateKey:"secret"}));
 await assert.rejects(api.post("/v1/private/action/equipment",{operation:"dispatch"}));
 await assert.rejects(api.post("/v1/private/telemetry/ingest",{operation:"record"}));
 await api.request("/v1/private/dashboard/equipment?deviceId=d");
 await api.request("/v1/private/dashboard/environment?kind=temperature");
 await assert.rejects(api.request("/v1/private/dashboard/environment/../equipment?deviceId=d"));
 assert.throws(()=>validateSession({...session,actions:["equipment.control"]}));
 assert.equal(calls.length,4);
});
