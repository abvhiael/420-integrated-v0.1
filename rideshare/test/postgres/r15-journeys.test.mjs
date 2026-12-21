import test from 'node:test';
import assert from 'node:assert/strict';
import {generateKeyPairSync,sign,randomBytes,createHash} from 'node:crypto';
import {createDatabasePool,migrate,createPostgresTripStore} from '../../src/postgres-store.mjs';
import {createOperatorTransport} from '../../web/operator-console.mjs';
import {createTrip} from '../../src/trip.mjs';
import {createApplication,SIGNED_PROVIDERS,JSON_PROVIDERS,HANDLER_DEPENDENCIES} from '../../src/application-composition.mjs';
import {createApplicationRuntime} from '../../src/application-runtime.mjs';
import {authorityDigest,locationKeyDigest} from '../../src/runtime-provider.mjs';

assert.ok(process.env.LIFTD_DATABASE_URL,'A real isolated PostgreSQL service is mandatory');
const owner=createDatabasePool({connectionString:process.env.LIFTD_DATABASE_URL});
test('R15 integrated rider and operator HTTP transport, durable restart and admission gates',async()=>{
 let pool,runtime;
 try{
  assert.equal((await owner.query('SELECT current_database() AS name')).rows[0].name,'liftd_qualification');
  await migrate(owner);
  await owner.query("CREATE ROLE liftd_runtime LOGIN PASSWORD 'r02_fixture' NOSUPERUSER NOCREATEDB NOCREATEROLE");
  await owner.query('GRANT USAGE ON SCHEMA liftd TO liftd_runtime');
  await owner.query('GRANT SELECT ON liftd.migrations,liftd.trips,liftd.assignment_leases,liftd.driver_availability TO liftd_runtime');
  await owner.query('GRANT UPDATE ON liftd.driver_availability TO liftd_runtime');
  await owner.query('GRANT SELECT,INSERT,UPDATE ON liftd.rider_preferences TO liftd_runtime');
  await owner.query('GRANT SELECT,INSERT ON liftd.operator_audit TO liftd_runtime');
  const uri=new URL(process.env.LIFTD_DATABASE_URL);uri.username='liftd_runtime';uri.password='r02_fixture';
  pool=createDatabasePool({connectionString:uri.href});
  const snapshot=createTrip({id:'r02_trip',routeRef:'r02_route'},{role:'rider',subject:'r02_rider'});
  await createPostgresTripStore(owner).execute({actorId:'r02_rider',commandId:'r02_seed',tripId:snapshot.id,action:'create',
   request:{id:snapshot.id,routeRef:snapshot.routeRef},guard:async()=>{}},async()=>snapshot);
  const pairs=Array.from({length:6},()=>generateKeyPairSync('rsa',{modulusLength:2048}));
  const roots=pairs.map((p,i)=>({issuer:'https://authority'+i+'.example',audience:'liftd-api',keys:{v1:p.publicKey.export({type:'spki',format:'pem'})}}));
  const trust={identity:roots[0]};
  for(const name of SIGNED_PROVIDERS)trust[name]=roots[2];
  Object.assign(trust,{session:roots[1],driverRegistry:roots[2],vehicleRegistry:roots[3],transport:roots[4],pickup:roots[2],subsidy:roots[3],pay_wallet:roots[5],pay_beneficiary:roots[5]});
  const providers=Object.fromEntries([...SIGNED_PROVIDERS,...JSON_PROVIDERS].map(n=>[n,{endpoint:'https://'+n.toLowerCase()+'.example/proof',healthEndpoint:'https://'+n.toLowerCase()+'.example/ready',credential:'fixture-'+n}]));
  const keyset={v1:randomBytes(32).toString('base64')};
  const pay={chainId:420};let i=1;
  for(const name of ['merchant','asset','payRouter','paymentRegistry','refundManager','settlementRouter','developmentVault','platformController','passThroughController','disbursementRegistry'])pay[name]='0x'+(i++).toString(16).padStart(40,'0');
  const config={environment:'testnet',publicOrigin:'https://liftd.example/',databaseUrl:uri.href+'?sslmode=verify-full',databaseRole:'liftd_runtime',
   tlsMode:'trusted-terminator',secretProvider:'managed',identityKeyDigest:authorityDigest(trust.identity),sessionKeyDigest:authorityDigest(trust.session),locationKeyDigest:locationKeyDigest(keyset),
   releaseSha:'d'.repeat(40),enableDispatch:false,enablePayments:false,enablePassengerTraffic:false,limits:{requestBytes:8192,timeoutMs:4000},
   application:{trust,providers,locationKeys:keyset,activeLocationKey:'v1',locationRetentionSeconds:300,providerTimeoutMs:1000,availabilitySeconds:60,assignmentSeconds:60,quoteSeconds:60,ratePerMinute:100,maxConcurrent:4,pay}};
  let seq=0,revoked=false,outage=false;
  const now=()=>Math.floor(Date.now()/1000);
  const enc=x=>Buffer.from(JSON.stringify(x)).toString('base64url');
  function jwt(index,claims){
   const t=now(),body=enc({alg:'RS256',typ:'JWT',kid:'v1'})+'.'+enc({iss:roots[index].issuer,aud:'liftd-api',iat:t,nbf:t,exp:t+25,jti:'j'+(++seq),...claims});
   return body+'.'+sign('RSA-SHA256',Buffer.from(body),pairs[index].privateKey).toString('base64url');
  }
  const principal={sub:'r02_rider',accountId:'r02_account',sessionId:'r02_session',deviceId:'r02_device',recoveryEpoch:0};
  const token=jwt(0,{...principal,purpose:'liftd_access',exp:now()+300});
  const operator={sub:'r15_operator',accountId:'r15_operator',sessionId:'r15_operator_session',deviceId:'r15_operator_device',recoveryEpoch:0};
  const operatorToken=jwt(0,{...operator,purpose:'liftd_access',exp:now()+300});
  const operatorDigest=createHash('sha256').update(operatorToken).digest('hex');
  const transport=async(url,opts)=>{
   if(url.endsWith('/ready'))return new Response(JSON.stringify({ready:!(outage&&url===providers.location.healthEndpoint)}),{headers:{'content-type':'application/json'}});
   assert.equal(url,providers.session.endpoint);
   assert.equal(opts.headers.authorization,'Bearer fixture-session');
   const r=JSON.parse(opts.body);
   if(r.tokenDigest===operatorDigest)return new Response(jwt(1,{...operator,nonce:r.nonce,tokenDigest:r.tokenDigest,purpose:'liftd_session_status',active:true,deviceActive:true,tokenActive:true,grants:[{role:'operator',actions:['operator.monitor'],resource:'trip:r02_trip',expiresAt:now()+25,revoked:false}]}),{headers:{'content-type':'application/jwt'}});
   return new Response(jwt(1,{...principal,nonce:r.nonce,tokenDigest:r.tokenDigest,purpose:'liftd_session_status',active:!revoked,deviceActive:true,tokenActive:true,
    grants:[{role:'rider',actions:['account.preferences'],resource:'account:r02_account',expiresAt:now()+25,revoked:false},{role:'rider',actions:['trip.read'],resource:'trip:r02_trip',expiresAt:now()+25,revoked:false}]}),
   {headers:{'content-type':'application/jwt'}});
  };
  assert.throws(()=>createApplication({config:{...config,identityKeyDigest:'a'.repeat(64)},pool,transport}));
  assert.throws(()=>createApplication({config:{...config,enablePayments:true},pool,transport}));
  const app=createApplication({config,pool,transport});
  assert.deepEqual(app.dependencyNames,HANDLER_DEPENDENCIES);assert.equal(app.dependencyNames.length,18);
  assert.equal((await app.ready()).ready,true);
  assert.deepEqual(await app.runDispatchExpiry(),{busy:false,offline:0,expired:0});
  runtime=createApplicationRuntime({config,application:app,port:0});const addr=await runtime.start();let root='http://127.0.0.1:'+addr.port;
  const auth={authorization:'Bearer '+token};
  const prefs='/v1/rideshare/riders/r02_account/preferences';
  assert.equal((await fetch(root+prefs)).status,401);
  assert.equal((await fetch(root+'/v1/rideshare/riders/other/preferences',{headers:auth})).status,403);
  const trip=await fetch(root+'/v1/rideshare/trips/r02_trip',{headers:auth});
  assert.equal(trip.status,200);assert.equal((await trip.json()).state,'REQUESTED');
  const update=()=>fetch(root+prefs,{method:'PUT',headers:{...auth,'content-type':'application/json'},body:JSON.stringify({expectedRevision:0,preferences:{largeText:true}})});
  const updates=await Promise.all([update(),update()]);assert.deepEqual(updates.map(x=>x.status).sort(),[200,409]);
  const durable=await fetch(root+prefs,{headers:auth});assert.equal(durable.status,200);assert.equal((await durable.json()).preferences.largeText,true);
  assert.equal((await pool.query("SELECT revision FROM liftd.rider_preferences WHERE account_id='r02_account'")).rows[0].revision,'1');
  assert.equal((await fetch(root+'/v1/rideshare/trips',{method:'POST',headers:{...auth,'content-type':'application/json'},body:'{}'})).status,403);
  assert.equal((await fetch(root+'/v1/rideshare/trips/r02_trip/payments/prepare',{method:'POST',headers:{...auth,'content-type':'application/json'},body:'{}'})).status,403);
  assert.equal((await fetch(root+prefs,{method:'DELETE',headers:auth})).status,200);
  const bridge=(u,o)=>fetch(root+u.pathname+u.search,o);
  const operatorClient=createOperatorTransport({status:'authenticated',subject:'r15_operator',roles:['operator']},{getAccessToken:async()=>operatorToken},{origin:'https://liftd.example',fetchImpl:bridge});
  const monitored=await operatorClient('r02_trip');assert.equal(monitored.trip.state,'REQUESTED');
  await runtime.stop();await pool.end();
  pool=createDatabasePool({connectionString:uri.href});
  runtime=createApplicationRuntime({config,application:createApplication({config,pool,transport}),port:0});
  root='http://127.0.0.1:'+(await runtime.start()).port;
  assert.equal((await operatorClient('r02_trip')).trip.state,'REQUESTED');
  const erased=await fetch(root+prefs,{headers:auth});assert.equal((await erased.json()).preferences.largeText,false);
  revoked=true;assert.equal((await fetch(root+prefs,{headers:auth})).status,403);revoked=false;
  outage=true;assert.equal((await fetch(root+'/internal/ready')).status,503);
  outage=false;assert.equal((await fetch(root+'/internal/ready')).status,200);
  await assert.rejects(()=>pool.query("UPDATE liftd.migrations SET checksum='bad'"),e=>e.code==='42501');
 }finally{await runtime?.stop();await pool?.end();await owner.end()}
});
