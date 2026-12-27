import test from "node:test";
import assert from "node:assert/strict";
import {validateSession,validatePaged,privatePageQuery,fetchPrivate} from "../workspace.js";
const origin="https://private.example",facility="aaaaaaaa-3333-4333-8333-333333333333",zone="aaaaaaaa-4444-4444-8444-444444444444";
const session={version:"grow-private-v1",authenticated:true,tenantId:"tenant",subjectId:"operator",role:"TECHNICIAN",facilityId:facility,zoneId:zone,sections:["plants","plant_history","environment","advice","notifications"],actions:["plants.create","advice.consent","advice.withdraw","advice.submit","notifications.opt_in","notifications.opt_out","notifications.queue"],csrf:"a".repeat(64),expiresAt:new Date(Date.now()+60000).toISOString()};
test("paged response metadata, chart readings and identity scopes are validated",()=>{
 const active=validateSession(session);
 assert.equal(active.facilityId,facility);
 assert.equal(active.zoneId,zone);
 const record={id:"record",title:"Temperature",summary:"22 C",tenantId:"tenant",measurement:{value:22,unit:"C",at:"2026-12-26T01:00:00Z"}};
 const payload={version:"grow-private-v1",tenantId:"tenant",section:"environment",items:[record],page:{size:1,mode:"history",next:"token_1"}};
 assert.equal(validatePaged(payload,"environment",active).items[0].measurement.value,22);
 for(const malformed of [{...payload,page:null},{...payload,page:{...payload.page,size:101}},{...payload,page:{...payload.page,size:2}},{...payload,page:{...payload.page,next:"<script>"}},{...payload,items:[{...record,tenantId:"other"}]},{...payload,items:[{...record,measurement:{...record.measurement,value:Infinity}}]}])assert.throws(()=>validatePaged(malformed,"environment",active));
 assert.throws(()=>validateSession({...session,facilityId:"",zoneId:zone}));
});
test("server-backed filtering preserves literal text, cursors and permitted query keys",()=>{
 const q=new URLSearchParams(privatePageQuery("plants","?search=a%25b&state=FLOWERING","abc_123"));
 assert.equal(q.get("pageSize"),"50");assert.equal(q.get("search"),"a%b");assert.equal(q.get("after"),"abc_123");
 assert.throws(()=>privatePageQuery("plants","?wallet=forged"));
 assert.throws(()=>privatePageQuery("plants","?search=a&search=b"));
 assert.throws(()=>privatePageQuery("plants","?lotId=wrong"));
});
test("only approved local AI and notification operations can be transported",async()=>{
 const calls=[];
 const api=await fetchPrivate({enabled:true,privateApiBaseUrl:origin+"/"},origin,async(url,opts)=>{
  calls.push({url,opts});
  if(url.endsWith("/session"))return {ok:true,headers:{get:()=>"application/json"},text:async()=>JSON.stringify(session)};
  if(opts.method==="GET")return {ok:true,headers:{get:()=>"application/json"},text:async()=>JSON.stringify({items:[]})};
  return {ok:true,status:204,headers:{get:()=>null}};
 });
 await api.post("/v1/private/action/advice",{operation:"consent",facilityId:facility,zoneId:zone});
 await api.post("/v1/private/action/advice",{operation:"submit",kind:"PLANT",sourceId:"p",parentId:"c"});
 await api.post("/v1/private/action/notifications",{operation:"opt_out",facilityId:facility,zoneId:zone});
 await api.request("/v1/private/dashboard/plants?pageSize=50&search=literal");
 await assert.rejects(api.post("/v1/private/action/advice",{operation:"execute"}));
 await assert.rejects(api.post("/v1/private/action/advice",{operation:"submit",prompt:"unapproved payload"}));
 await assert.rejects(api.post("/v1/private/action/notifications",{operation:"dispatch"}));
 await assert.rejects(api.request("/v1/private/dashboard/plants?pageSize=50&visibility=public"));
 assert.equal(calls.length,5);
});
