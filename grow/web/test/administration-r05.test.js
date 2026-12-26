import test from "node:test";
import assert from "node:assert/strict";
import {validateSession, validatePage, fetchPrivate} from "../workspace.js";
const origin="https://private.example";
const base={enabled:true,privateApiBaseUrl:origin+"/"};
const owner={version:"grow-private-v1",authenticated:true,tenantId:"tenant-a",subjectId:"owner",sections:["administration","facilities"],actions:["administration.invite","administration.delegate","administration.activate","administration.suspend","administration.revoke","administration.rename_tenant","facilities.create","facilities.rename"],csrf:"a".repeat(64),expiresAt:new Date(Date.now()+60000).toISOString()};
test("owner administrative actions and hierarchy are explicitly allowlisted",()=>{
 assert.equal(validateSession(owner).actions.length,8);
 assert.throws(()=>validateSession({...owner,sections:["facilities"]}));
 assert.throws(()=>validateSession({...owner,actions:[...owner.actions,"administration.enroll_certificate"]}));
 assert.throws(()=>validateSession({...owner,actions:[...owner.actions,"administration.bootstrap"]}));
});
test("administrative mutations use verified session and reject client tenant overrides",async()=>{
 const requests=[];
 const client=await fetchPrivate(base,origin,async(url,opts)=>{
  requests.push({url,opts});
  if(url.endsWith("/session"))return {ok:true,headers:{get:()=>"application/json"},text:async()=>JSON.stringify(owner)};
  return {ok:true,status:204,headers:{get:()=>null}};
 });
 const requestId="aaaaaaaa-0000-4000-8000-000000000001";
 assert.equal((await client.post("/v1/private/action/administration",{operation:"invite",subjectId:"new-member",role:"TECHNICIAN",facilityId:"facility-a",requestId})).success,true);
 assert.equal(requests[1].opts.headers["X-CSRF-Token"],owner.csrf);
 assert.equal(requests[1].opts.cache,"no-store");
 await assert.rejects(client.post("/v1/private/action/administration",{operation:"invite",subjectId:"x",role:"OWNER",tenantId:"foreign",requestId}));
 await assert.rejects(client.post("/v1/private/action/administration",{operation:"enroll_certificate",subjectId:"x",requestId}));
 assert.equal(requests.length,2);
});
test("administrative projection denies cross-tenant records",()=>{
 const good={version:"grow-private-v1",tenantId:"tenant-a",section:"administration",items:[{id:"member:new",title:"new",summary:"Role: TECHNICIAN | Revision: 1",state:"SUSPENDED",tenantId:"tenant-a"}]};
 assert.equal(validatePage(good,"administration",validateSession(owner))[0].state,"SUSPENDED");
 assert.throws(()=>validatePage({...good,items:[{...good.items[0],tenantId:"foreign"}]},"administration",validateSession(owner)));
 const manager={...owner,sections:["facilities"],actions:["facilities.create","facilities.rename"]};
 assert.throws(()=>validatePage(good,"administration",validateSession(manager)));
});
