import test from "node:test";
import assert from "node:assert/strict";
import {readConfig,dependencyIds} from "../src/config.mjs";
import {createHost420,routeTable} from "../src/host.mjs";
const hex=n=>"0x"+"a".repeat(n);
const env={HZ_ENV:"production",PORT:"8080",HZ_CHAIN_ID:"420",HZ_NETWORK_ID:"local-qualification",HZ_REGISTRY_ADDRESS:hex(40),HZ_SERVICE_ID:hex(64),HZ_INTERFACE_COMMITMENT:hex(64),HZ_BINDINGS_MODULE:"/opt/qualified/bindings.mjs",HZ_BINDINGS_SHA256:"a".repeat(64),HZ_DEPENDENCIES_JSON:JSON.stringify(Object.fromEntries(Object.entries(dependencyIds).map(([k,id])=>[k,{id,ref:k,version:1,commitment:hex(64)}])))};
const cfg=()=>({...readConfig(env),host:"127.0.0.1",port:0});
const yes=()=>true;
function fixture(config){
 const state={active:true,healthy:true,closed:0,calls:0,workers:0};
 const authorities={wallet:{verifySession:yes,verifyCommunitySession:yes},creative:{verifyAuthorization:yes},provider:{verifyResult:yes},identity:{verifyEligibility:yes},replayStore:{consumeOnce:yes},rateStore:{consumeQuota:yes},communitySource:{},chartRecording:()=>null,chartCreator:()=>null,awardDomain:{},awardSource:()=>null,awardAuthorize:yes,abuse:{verifyAction:yes},playback:{verifyQualifiedPlay:yes},checkpoint:{verifyFinalized:yes},crossService:{verifySource:yes,authorizePrivate:yes},moderation:{allowCommunityEvent:yes}};
 const domains={};for(const [d,o] of routeTable){domains[d]??={};domains[d][o]=async ({actor})=>{state.calls++;return {status:"OK",source:"local-test",sourceVersion:"1",data:{actor:actor?.actorRef??null}}}};
 const bindings={mode:config.mode,authorities,registry:{resolve:async x=>({...x,ref:x.ref??"hz",active:state.active})},checkDependencies:async()=>state.healthy,authenticate:async ({token,audience})=>token==="good"?{actorRef:"alice",authorized:true,audience,expiresAt:Date.now()+10000}:null,composeDomains:async()=>domains,playback:{authenticate:async()=>null,resolvePublished:yes,loadSource:yes,openAttestation:yes,closeAttestation:yes,terminateAttestation:yes},workers:Object.fromEntries(["generationReconcile","playbackReconcile","projectionReconcile","retentionSweep"].map(k=>[k,async()=>{state.workers++}])),close:async()=>{state.closed++}};
 return {bindings,state,domains};
}
test("environment schema requires all production fields and rejects placeholders, fixtures and cross-mode exposure",()=>{
 assert.equal(readConfig(env).production,true);
 for(const k of Object.keys(env)){const e={...env};delete e[k];assert.throws(()=>readConfig(e),/INVALID_CONFIG/,k)}
 for(const e of [{HZ_SERVICE_ID:"420/service/hz/v1"},{HZ_SERVICE_ID:"0x"+"0".repeat(64)},{HZ_BINDINGS_MODULE:"/app/test/fixture.mjs"},{HZ_ENV:"development",NODE_ENV:"production"},{HZ_ENV:"development",HZ_HOST:"0.0.0.0"},{HZ_DEPENDENCIES_JSON:"{}"},{PORT:"65536"}])assert.throws(()=>readConfig({...env,...e}),/INVALID_CONFIG/);
});
test("startup rejects mismatched or inactive registry, unavailable dependencies, missing routes and missing workers",async()=>{
 for(const change of [f=>{f.state.active=false},f=>{f.state.healthy=false},f=>{delete f.domains.generation.submit},f=>{delete f.bindings.workers.retentionSweep},f=>{f.bindings.mode="development"}]){
  const c=cfg(),f=fixture(c);change(f);await assert.rejects(createHost420(c,f.bindings));
 }
});
test("actual HTTP listener, exact routes, actor binding, network rejection, health degradation, workers and shutdown",async()=>{
 const c=cfg(),f=fixture(c),host=await createHost420(c,f.bindings,{workerIntervalMs:100});const address=await host.start();const root="http://127.0.0.1:"+address.port;
 const payload={schemaVersion:1,requestId:"req-1",domain:"generation",operation:"submit",resourceRef:"job-1",actorRef:"alice",idempotencyKey:"idem-1",chainId:420,networkId:"local-qualification",payload:{}};
 const req=(p=payload,authorization="Bearer good",path="/v1/generation/submit")=>fetch(root+path,{method:"POST",headers:{"content-type":"application/json",...(authorization?{authorization}:{})},body:JSON.stringify(p)});
 try{
  assert.equal((await fetch(root+"/healthz")).status,200);assert.equal((await fetch(root+"/readyz")).status,200);
  assert.equal((await req(payload,null)).status,401);assert.equal((await req(payload,"Bearer bad")).status,403);
  assert.equal((await req({...payload,actorRef:"mallory"})).status,403);assert.equal((await req({...payload,chainId:421})).status,400);
  assert.equal((await req({...payload,idempotencyKey:null})).status,400);assert.equal(f.state.calls,0);
  const ok=await req();assert.equal(ok.status,200);assert.equal((await ok.json()).data.actor,"alice");
  const pub={schemaVersion:1,requestId:"pub",domain:"charts",operation:"discover",resourceRef:"catalog",payload:{}};
  assert.equal((await req(pub,null,"/v1/charts/discover")).status,200);
  assert.equal((await req({...pub,actorRef:"alice"},null,"/v1/charts/discover")).status,403);
  assert.equal((await fetch(root+"/not-registered")).status,404);
  assert.equal((await fetch(root+"/playback/1/1",{method:"POST"})).status,401);
  await new Promise(r=>setTimeout(r,250));assert.ok(f.state.workers>=4);
  f.state.active=false;assert.equal((await fetch(root+"/healthz")).status,200);assert.equal((await fetch(root+"/readyz")).status,503);assert.equal((await req()).status,503);
  f.state.active=true;assert.equal((await fetch(root+"/readyz")).status,200);
 }finally{await host.stop()}
 assert.equal(f.state.closed,1);
});
