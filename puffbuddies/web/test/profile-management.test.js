import test from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import {createApiClient} from "../api-client.js";
test("private photo, preview and visibility use same-origin authorized requests",async()=>{
 const calls=[];
 const api=createApiClient({apiBase:"/api/puffbuddies/v1",fetchImpl:async(url,opts)=>{calls.push({url,opts});return {ok:true,status:200,json:async()=>({authorityGeneration:1})}}});
 await api.preview(undefined,"MATCHED");await api.readMedia("pb-profile","media-object");await api.manageMedia(["media-object"]);await api.fieldVisibility("media_refs","MATCHED");
 assert.deepEqual(calls.map(x=>x.url),["/api/puffbuddies/v1/profile/preview","/api/puffbuddies/v1/profile/media/read","/api/puffbuddies/v1/profile/media","/api/puffbuddies/v1/profile/visibility"]);
 for(const c of calls){assert.equal(c.opts.credentials,"same-origin");assert.equal(c.opts.cache,"no-store");assert.ok(c.opts.headers["Idempotency-Key"]);assert.equal(c.opts.headers.Authorization,undefined)}
 assert.deepEqual(JSON.parse(calls[0].opts.body),{audience:"MATCHED"});
});
test("profile editor includes complete management controls and no identity or exact location fields",()=>{
 const html=fs.readFileSync(new URL("../index.html",import.meta.url),"utf8");
 for(const key of ["prompt2","prompt3","pronouns","relationshipIntent","lifestyle","interests","discoveryModes","use_status","methods","contexts","boundaries","partner_compatibility"])assert.ok(html.includes('name="'+key+'"'),key);
 for(const key of ["profile-photo-list","activate-profile","preview-profile","field-visibility-form","peer-preview"])assert.ok(html.includes('id="'+key+'"'),key);
 for(const key of ["dateOfBirth","walletAddress","exactAddress","latitude","longitude"])assert.ok(!html.includes('name="'+key+'"'),key);
});
