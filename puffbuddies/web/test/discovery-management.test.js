import test from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import {createApiClient} from "../api-client.js";
test("recommendations and preferences use bounded same-origin server requests",async()=>{
 const calls=[];
 const api=createApiClient({apiBase:"/api/puffbuddies/v1",fetchImpl:async(url,opts)=>{calls.push({url,opts});return {ok:true,status:200,json:async()=>({items:[],status:"EXHAUSTED"})}}});
 await api.discoveryPreferences();await api.saveDiscoveryPreferences({discoveryModes:["BUDDY"],distanceBand:"LOCAL"});
 await api.discoveryPage();await api.discoveryPage("opaque");
 assert.deepEqual(calls.map(x=>x.url),["/api/puffbuddies/v1/discovery/preferences","/api/puffbuddies/v1/discovery/preferences","/api/puffbuddies/v1/discovery/page","/api/puffbuddies/v1/discovery/page"]);
 assert.deepEqual(JSON.parse(calls[2].opts.body),{});
 assert.deepEqual(JSON.parse(calls[3].opts.body),{cursor:"opaque"});
 for(const c of calls){assert.equal(c.opts.credentials,"same-origin");assert.equal(c.opts.cache,"no-store")}
});
test("discovery controls expose preferences, refresh, continuation and empty status",()=>{
 const html=fs.readFileSync(new URL("../index.html",import.meta.url),"utf8");
 for(const key of ["discovery-preferences-form","load-discovery-preferences","refresh-discovery","next-discovery","discovery-status","peer-preview"])assert.ok(html.includes('id="'+key+'"'),key);
 const app=fs.readFileSync(new URL("../app.js",import.meta.url),"utf8");
 for(const key of ["REFRESH_REQUIRED","EXHAUSTED","discoveryRequest","clearDiscoveryView","populateDiscoveryPreferences"])assert.ok(app.includes(key),key);
});
