import test from "node:test";
import assert from "node:assert/strict";
import {normalizePage,parsePublicJSON,loadPage} from "../app.js";
const config={enabled:true,locationBaseUrl:"https://grow.example/"},origin="https://grow.example";
const q={category:"FARM,BUSINESS",query:"",limit:1,offset:0,revision:""};
const farm={id:"farm-1",name:"Farm",category:"FARM",source:"420Location",registryRecordId:"registry-ref",kind:"area",region:"SK"};
const page={version:"v1",data:{items:[farm],empty:false,total:2,nextOffset:1,revision:"a".repeat(64)}};
test("strict paged projection, provenance and area precision",()=>{
 const v=normalizePage(page,q);
 assert.equal(v.items[0].registryRecordId,"registry-ref");assert.equal(v.items[0].latitude,null);assert.equal(v.items[0].verified,undefined);
 for(const mutate of [
  p=>p.data.items[0].latitude=52,p=>p.data.items[0].latitude=null,p=>p.data.items[0].visibility="PRIVATE",
  p=>p.data.items[0].address="private street",p=>p.data.items[0].owner="secret",p=>p.data.items[0].verified=true,
  p=>p.data.items[0].source="",p=>p.data.items[0].category="VENUE",p=>p.data.items[0].registryRecordId=12,
  p=>p.data.total=10001,p=>p.data.nextOffset=2,p=>delete p.data.nextOffset,p=>p.data.empty=true,p=>p.data.revision="bad",
  p=>p.data.items[0].region="",p=>p.data.items[0].name="x".repeat(513),p=>p.data.items[0].source="a\u0000b",
 ]){let copy=structuredClone(page);mutate(copy);assert.throws(()=>normalizePage(copy,q));}
 assert.throws(()=>normalizePage(page,{...q,revision:"b".repeat(64)}));
});
test("duplicate JSON keys, nesting, trailing bytes rejected",()=>{
 for(const raw of ['{"version":"v1","version":"v2"}','{"x":{"a":1,"a":2}}','{} {}','['.repeat(18)+'0'+']'.repeat(18)])assert.throws(()=>parsePublicJSON(raw));
 assert.deepEqual(parsePublicJSON(JSON.stringify(page)),page);
});
test("fresh page request is credential-free, bound and no-store",async()=>{
 let request;
 const response=await loadPage(config,origin,{...q,offset:1,revision:page.data.revision},async(url,options)=>{
  request={url,options};return {ok:true,status:200,headers:new Map([["content-type","application/json"]]),text:async()=>JSON.stringify({version:"v1",data:{items:[{...farm,id:"farm-2"}],empty:false,total:2,revision:page.data.revision}})};
 });
 assert.equal(response.items[0].id,"farm-2");assert.equal(request.options.credentials,"omit");assert.equal(request.options.redirect,"error");assert.equal(request.options.cache,"no-store");
 assert.equal(new URL(request.url).searchParams.get("revision"),page.data.revision);
 await assert.rejects(loadPage(config,origin,{...q,offset:1},async()=>{throw Error("must not fetch")}));
 await assert.rejects(loadPage(config,origin,q,async()=>({ok:false,status:409})),e=>e.changed===true);
 await assert.rejects(loadPage(config,origin,q,async()=>({ok:false,status:503})));
});
