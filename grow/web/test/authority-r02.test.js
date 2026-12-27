import test from "node:test";
import assert from "node:assert/strict";
import {fetchPrivate,validateSession} from "../workspace.js";
import {validateAppSession} from "../420id-client.mjs";
import {loadPlaces,normalize} from "../app.js";

const origin="https://grow.example";
const session={version:"grow-private-v1",authenticated:true,tenantId:"t",subjectId:"u",sections:["plants","inventory"],actions:["plants.create","inventory.adjust"],csrf:"a".repeat(64),expiresAt:new Date(Date.now()+60000).toISOString()};
test("private browser boundary rejects authority-bearing paths, fields and actions before transport",async()=>{
 const calls=[];
 const fetcher=async(url,opts)=>{
  calls.push({url,opts});
  if(url.endsWith("/v1/private/session"))return {ok:true,headers:{get:()=>"application/json"},text:async()=>JSON.stringify(session)};
  return {ok:true,status:204,headers:{get:()=>null}};
 };
 const api=await fetchPrivate({enabled:true,privateApiBaseUrl:origin+"/"},origin,fetcher);
 for(const [path,data] of [
  ["/v1/private/action/plants",{operation:"claim"}],
  ["/v1/private/action/inventory",{operation:"settle"}],
  ["/v1/private/action/plants",{operation:"create",wallet:"0x123"}],
  ["/v1/private/action/plants",{operation:"create",visibility:"PUBLIC"}],
  ["/v1/private/action/plants",{operation:"create",signature:"x"}],
  ["/v1/private/action/plants",{operation:"create",owner:"x"}],
  ["/v1/private/action/inventory",{operation:"adjust",settlement:{amount:2}}],
  ["/v1/registry/publish",{operation:"create"}],
  ["/v1/private/action/plants/../inventory",{operation:"adjust"}],
 ])await assert.rejects(api.post(path,data),/Private action denied/);
 for(const path of ["/v1/places","/v1/registry","/v1/private/dashboard/plants/../inventory","/v1/private/dashboard/advice"])await assert.rejects(api.request(path),/Private read denied/);
 assert.equal(calls.length,1);
 assert.deepEqual(await api.post("/v1/private/action/plants",{operation:"create",label:"seed"}),{success:true});
 assert.equal(calls.length,2);
 assert.equal(calls[1].opts.method,"POST");
 assert.throws(()=>validateSession({...session,actions:["inventory.settle"]}));
});
test("420ID display does not convey Grow financial or API authority",()=>{
 const display={authenticated:true,app:"420grow",subject:"aaaaaaaa-1111-4111-8111-111111111111",financialAuthority:false,permissions:[]};
 assert.deepEqual(validateAppSession(display,"420grow"),{authenticated:true,app:"420grow",subject:display.subject});
 for(const change of [{financialAuthority:true},{permissions:["PAY"]},{permissions:["PUBLISH_PUBLIC"]},{app:"420wallet"}])assert.throws(()=>validateAppSession({...display,...change},"420grow"));
});
test("public discovery does not carry private credentials or promote registry ownership",async()=>{
 const data={version:"v1",data:{empty:false,items:[{id:"public",name:"Farm",source:"registry",registryRecordId:"ref",category:"FARM",kind:"area",region:"SK",owner:"private",verified:true,settlement:"private"}]}};
 const cards=normalize(data);
 assert.equal(cards[0].registryRecordId,"ref");
 for(const k of ["owner","verified","settlement"])assert.equal(Object.hasOwn(cards[0],k),false);
 const calls=[];
 const request={enabled:true,locationBaseUrl:origin+"/"};
 const page={version:"v1",data:{empty:false,total:1,revision:"a".repeat(64),items:[{id:"public",name:"Farm",source:"registry",registryRecordId:"ref",category:"FARM",kind:"area",region:"SK"}]}};
 const fetchPage=payload=>async(url,opts)=>{
  calls.push({url,opts});return {ok:true,headers:new Map([["content-type","application/json"]]),text:async()=>JSON.stringify(payload)};
 };
 const current=await loadPlaces(request,origin,fetchPage(page));
 assert.equal(current[0].registryRecordId,"ref");
 for(const k of ["owner","verified","settlement"])assert.equal(Object.hasOwn(current[0],k),false);
 const url=new URL(calls[0].url);
 assert.equal(url.origin+url.pathname,origin+"/v1/places/page");
 assert.equal(url.searchParams.get("offset"),"0");
 assert.equal(url.searchParams.get("category"),"FARM,BUSINESS");
 await assert.rejects(loadPlaces(request,origin,fetchPage({...page,data:{...page.data,items:data.data.items}})),/Invalid public item/);
 assert.equal(calls[0].opts.method,"GET");
 assert.equal(calls[0].opts.credentials,"omit");
 assert.equal(calls[0].opts.redirect,"error");
 assert.equal(calls[0].opts.body,undefined);
});
