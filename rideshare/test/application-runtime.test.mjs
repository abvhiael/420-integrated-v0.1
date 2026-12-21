import test from 'node:test';
import assert from 'node:assert/strict';
import {request as httpRequest} from 'node:http';
import {createApplicationRuntime} from '../src/application-runtime.mjs';
import {createProviderClient,runInRequest} from '../src/runtime-provider.mjs';
const config=({rate=100,concurrent=4,timeout=400,bytes=256}={})=>({environment:'testnet',publicOrigin:'https://liftd.example/',
 databaseUrl:'postgres://liftd_runtime:private-secret@db.example/liftd?sslmode=verify-full',databaseRole:'liftd_runtime',
 tlsMode:'trusted-terminator',secretProvider:'managed',identityKeyDigest:'a'.repeat(64),sessionKeyDigest:'b'.repeat(64),
 locationKeyDigest:'c'.repeat(64),releaseSha:'d'.repeat(40),enableDispatch:false,enablePayments:false,enablePassengerTraffic:false,
 limits:{requestBytes:bytes,timeoutMs:timeout},application:{ratePerMinute:rate,maxConcurrent:concurrent}});
const auth={authorization:'Bearer a.b.c'};
const json=value=>new Response(JSON.stringify(value),{headers:{'content-type':'application/json'}});
async function using(config,application,work){
 const runtime=createApplicationRuntime({config,application,port:0});const addr=await runtime.start();
 try{await work('http://127.0.0.1:'+addr.port)}finally{await runtime.stop()}
}
test('isolated ingress never trusts Host, forwards only approved headers, and rejects foreign origins and anonymous requests',async()=>{
 let calls=0,ready=false;
 await using(config(),{ready:async()=>({ready}),handle:async req=>{calls++;assert.equal(new URL(req.url).origin,'https://liftd.example');assert.equal(req.headers.get('x-forwarded-for'),null);return json({body:await req.text()})}},async root=>{
  assert.equal((await fetch(root+'/internal/live')).status,200);
  assert.equal((await fetch(root+'/internal/ready')).status,503);ready=true;
  assert.equal((await fetch(root+'/internal/ready')).status,200);
  assert.equal((await fetch(root+'/v1/rideshare/trips/x')).status,401);
  assert.equal((await fetch(root+'/v1/rideshare/trips/x',{headers:{...auth,origin:'https://foreign.example'}})).status,403);
  const pre=await fetch(root+'/v1/rideshare/trips/x',{method:'OPTIONS',headers:{origin:'https://liftd.example','access-control-request-method':'GET'}});
  assert.equal(pre.status,204);assert.equal(pre.headers.get('access-control-allow-origin'),'https://liftd.example');
  const res=await fetch(root+'/v1/rideshare/trips/x',{method:'POST',headers:{...auth,origin:'https://liftd.example','x-forwarded-for':'forged','content-type':'application/json'},body:'{}'});
  assert.equal(res.status,200);assert.deepEqual(await res.json(),{body:'{}'});assert.equal(calls,1);
  assert.equal((await fetch(root+'/elsewhere',{headers:auth})).status,404);
 });
 assert.throws(()=>createApplicationRuntime({config:config(),application:{handle(){},ready(){}},host:'0.0.0.0'}),/DEPLOY_BIND_DENIED/);
});
test('declared and streamed bodies are bounded before any handler executes',async()=>{
 let calls=0;
 await using(config({bytes:32}),{ready:async()=>({ready:true}),handle:async()=>{calls++;return json({ok:true})}},async root=>{
  assert.equal((await fetch(root+'/v1/rideshare/trips/x',{method:'POST',headers:auth,body:'x'.repeat(33)})).status,413);
  const status=await new Promise((resolve,reject)=>{
   const req=httpRequest(root+'/v1/rideshare/trips/x',{method:'POST',headers:{...auth,'transfer-encoding':'chunked'}},res=>{res.resume();resolve(res.statusCode)});
   req.on('error',reject);req.write('x'.repeat(20));req.end('x'.repeat(20));
  });
  assert.equal(status,413);assert.equal(calls,0);
 });
});
test('deadline returns 504 and retains concurrency reservation until actual work settles',async()=>{
 let release,started;
 const began=new Promise(r=>{started=r});
 await using(config({timeout:150,concurrent:1}),{ready:async()=>({ready:true}),handle:async()=>{started();await new Promise(r=>{release=r});return json({ok:true})}},async root=>{
  try{
   const pending=fetch(root+'/v1/rideshare/trips/x',{headers:auth});
   await began;
   assert.equal((await fetch(root+'/v1/rideshare/trips/x',{headers:auth})).status,429);
   assert.equal((await pending).status,504);
   assert.equal((await fetch(root+'/v1/rideshare/trips/x',{headers:auth})).status,429);
  }finally{release?.()}
 });
});
test('global rate limit cannot be bypassed with a forged forwarding header',async()=>{
 await using(config({rate:1}),{ready:async()=>({ready:true}),handle:async()=>json({ok:true})},async root=>{
  assert.equal((await fetch(root+'/v1/rideshare/trips/x',{headers:auth})).status,200);
  assert.equal((await fetch(root+'/v1/rideshare/trips/x',{headers:{...auth,'x-forwarded-for':'different'}})).status,429);
  assert.equal((await fetch(root+'/internal/live')).status,200);
 });
});
const remote={endpoint:'https://authority.example/proof',healthEndpoint:'https://authority.example/ready',credential:'fixture-service'};
test('provider transport pins endpoint, credential and media; rejects oversized and malformed replies',async()=>{
 const seen=[];
 const client=createProviderClient(remote,{transport:async(url,opts)=>{seen.push([url,opts]);return url.endsWith('/ready')?json({ready:true}):new Response('a.b.c',{headers:{'content-type':'application/jwt'}})}});
 assert.equal(await client.call({nonce:'n'}),'a.b.c');assert.equal(await client.ready(),true);
 assert.equal(seen[0][0],remote.endpoint);assert.equal(seen[0][1].redirect,'error');assert.equal(seen[0][1].headers.authorization,'Bearer fixture-service');
 assert.throws(()=>createProviderClient({...remote,endpoint:'http://authority.example/proof'}));
 assert.throws(()=>createProviderClient({...remote,healthEndpoint:'https://different.example/ready'}));
 const oversized=createProviderClient(remote,{transport:async()=>new Response('x'.repeat(32769),{headers:{'content-type':'application/jwt'}})});
 await assert.rejects(()=>oversized.call({}),/PROVIDER_UNAVAILABLE/);
 const bad=createProviderClient(remote,{transport:async()=>json({approved:true})});
 await assert.rejects(()=>bad.call({}),/PROVIDER_UNAVAILABLE/);
 const outage=createProviderClient(remote,{transport:async()=>{throw Error('secret')}});
 await assert.rejects(()=>outage.call({}),e=>e.code==='PROVIDER_UNAVAILABLE'&&!e.message.includes('secret'));assert.equal(await outage.ready(),false);
});
test('request deadline is propagated to configured authority transport',async()=>{
 const c=new AbortController();
 const client=createProviderClient(remote,{transport:async(_url,{signal})=>new Promise((resolve,reject)=>{if(signal.aborted)return reject(signal.reason);signal.addEventListener('abort',()=>reject(signal.reason),{once:true})})});
 const pending=runInRequest(c.signal,()=>client.call({}));c.abort();
 await assert.rejects(()=>pending,/PROVIDER_UNAVAILABLE/);
});

test('dispatch expiry scheduling runs before readiness, never overlaps and drains on stop',async()=>{
 let calls=0,inflight=0,max=0,release;
 const runtime=createApplicationRuntime({config:config(),port:0,dispatchIntervalMs:20,application:{ready:async()=>({ready:true}),handle:async()=>json({}),runDispatchExpiry:async()=>{
  calls++;inflight++;max=Math.max(max,inflight);
  if(calls===2)await new Promise(r=>{release=r});
  inflight--;return {busy:false,offline:0,expired:0};
 }}});
 const address=await runtime.start();assert.equal(calls,1);
 try{for(let i=0;i<100&&!release;i++)await new Promise(r=>setTimeout(r,5));assert.ok(release);assert.equal(max,1);
  assert.equal((await fetch('http://127.0.0.1:'+address.port+'/internal/ready')).status,200);
  const stopping=runtime.stop();release();await stopping;assert.equal(max,1);assert.equal(inflight,0);
 }finally{release?.();await runtime.stop()}
});

test('420Travel cross-origin handoff is read-only and internal owner callbacks reject browser access',async()=>{
 const c=config();c.application.communications={travelOrigin:'https://travel.420integrated.org'};
 let paths=[];await using(c,{ready:async()=>({ready:true}),handle:async req=>{paths.push(new URL(req.url).pathname);return json({ok:true})}},async root=>{
 const headers={...auth,origin:'https://travel.420integrated.org'},path='/v1/rideshare/trips/trip1/travel-handoff/receipt1';
 const p=await fetch(root+path,{method:'OPTIONS',headers:{origin:headers.origin,'access-control-request-method':'GET'}});assert.equal(p.status,204);assert.equal(p.headers.get('access-control-allow-methods'),'GET');
 assert.equal((await fetch(root+path,{headers})).status,200);
 for(const [path,method] of [['/v1/rideshare/trips','POST'],['/v1/rideshare/trips/trip1/messages','GET'],['/v1/rideshare/trips/trip1/travel-handoff','POST'],['/v1/rideshare/trips/trip1/payments','GET']])assert.equal((await fetch(root+path,{method,headers})).status,403);
 assert.equal((await fetch(root+'/v1/rideshare/internal/communications/membership',{method:'POST',headers:{...auth,origin:'https://liftd.example'}})).status,403);
 assert.equal(paths.length,1);
 });
});
