import test,{before,after,afterEach} from 'node:test';
import assert from 'node:assert/strict';
import {spawn} from 'node:child_process';
import {mkdtempSync,writeFileSync,rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {createDatabasePool,migrate} from '../../src/postgres-store.mjs';
import {fixture,generateRoots} from './dispatch-fixture.mjs';
import {createDispatchExpiryWorker} from '../../src/dispatch-expiry-worker.mjs';
assert.ok(process.env.LIFTD_DATABASE_URL,'Real PostgreSQL mandatory');
const owner=createDatabasePool({connectionString:process.env.LIFTD_DATABASE_URL}),pairs=generateRoots(),controls={now:100,encryptionKey:Buffer.alloc(32,7).toString('base64')};
let pool,app,url;const temporary=mkdtempSync(join(tmpdir(),'liftd-dispatch-'));
const match=(trip,key)=>app.transition('operator','operator_dispatch',trip,'match',0,key);
const cancel=async trip=>{const t=await app.tripStore.get(trip);return app.transition('rider','rider_dispatch',trip,'cancel',t.revision);};
before(async()=>{
  assert.equal((await owner.query('SELECT current_database() AS name')).rows[0].name,'liftd_qualification');await migrate(owner);
  await owner.query("CREATE ROLE liftd_dispatch_runtime LOGIN PASSWORD 'dispatch_fixture' NOSUPERUSER NOCREATEDB NOCREATEROLE");
  await owner.query('GRANT USAGE ON SCHEMA liftd TO liftd_dispatch_runtime');
  await owner.query('GRANT SELECT ON ALL TABLES IN SCHEMA liftd TO liftd_dispatch_runtime');
  await owner.query('GRANT INSERT,UPDATE ON liftd.trips,liftd.private_locations,liftd.driver_availability,liftd.assignment_leases TO liftd_dispatch_runtime');
  await owner.query('GRANT INSERT ON liftd.events,liftd.commands,liftd.availability_commands TO liftd_dispatch_runtime');
  const connection=new URL(process.env.LIFTD_DATABASE_URL);connection.username='liftd_dispatch_runtime';connection.password='dispatch_fixture';url=connection.href;
  pool=createDatabasePool({connectionString:url});app=fixture(pool,pairs,controls);
});
afterEach(async()=>{
  controls.now=100;controls.paused=false;controls.revokedDrivers=[];controls.revokedSessions=[];controls.suspendedDrivers=[];controls.capacities={};controls.outage=undefined;controls.afterTransport=undefined;
  for(const t of (await pool.query("SELECT snapshot FROM liftd.trips WHERE trip_id LIKE 'dispatch_%' AND state IN ('ASSIGNED','ARRIVED','IN_PROGRESS')")).rows.map(r=>r.snapshot)) {
    if(t.state==='IN_PROGRESS')await app.transition('driver',t.driverId,t.id,'complete',t.revision);else await cancel(t.id);
  }
  for(const row of (await pool.query('SELECT driver_id,vehicle_id FROM liftd.driver_availability WHERE online')).rows)await app.online(row.driver_id,row.vehicle_id,false);
});
after(async()=>{rmSync(temporary,{recursive:true,force:true});await pool?.end();await owner.end();});
test('authenticated availability is own-account, CAS/idempotent, bounded and protected over HTTP',async()=>{
  const input={driverId:'driver_a',vehicleId:'vehicle_a',online:true,expectedRevision:0,commandId:app.cid()},token=app.token('driver','driver_a');
  const first=await app.dispatchAdapter.setAvailability(token,input);assert.equal(first.expiresAt,220);
  assert.deepEqual(await app.dispatchAdapter.setAvailability(token,input),first);
  await assert.rejects(()=>app.dispatchAdapter.setAvailability(token,{...input,online:false}),e=>e.code==='IDEMPOTENCY_CONFLICT');
  await assert.rejects(()=>app.dispatchAdapter.setAvailability(app.token('driver','driver_other'),{...input,commandId:app.cid()}),e=>e.code==='PERMISSION_DENIED');
  await assert.rejects(()=>app.dispatchAdapter.setAvailability(app.token('rider','rider_dispatch'),{...input,commandId:app.cid()}));
  const response=await app.handler(new Request('https://liftd.example/v1/rideshare/availability',{method:'POST',headers:{authorization:`Bearer ${token}`,'content-type':'application/json'},body:JSON.stringify({...input,commandId:app.cid(),expectedRevision:1,online:false})}));
  assert.equal(response.status,200);assert.equal(response.headers.get('cache-control'),'no-store');
  assert.equal((await response.json()).online,false);
});
test('matching is deterministic and uses independently verified capacity, transport and driver session',async()=>{
  controls.capacities={vehicle_a:1};controls.revokedDrivers=['driver_b'];
  for(const d of ['a','b','c','d'])await app.online(`driver_${d}`,`vehicle_${d}`);
  controls.revokedSessions=['driver_c'];
  await app.create('dispatch_rank',2);await match('dispatch_rank');
  assert.equal((await app.tripStore.get('dispatch_rank')).driverId,'driver_d');
  await assert.rejects(()=>app.service.transition(app.token('operator','operator_dispatch','dispatch_rank'),'dispatch_rank',{action:'assign',expectedRevision:1,driverId:'driver_b',vehicleId:'vehicle_b',commandId:app.cid()}),e=>e.code==='SERVER_MATCH_REQUIRED');
});
test('two independent processes racing for one available driver commit exactly one assignment',async()=>{
  await app.online('driver_race','vehicle_race');await app.create('dispatch_race_a');await app.create('dispatch_race_b');
  const path=join(temporary,'worker.json');writeFileSync(path,JSON.stringify({url,pairs,controls}),{mode:0o600});
  const worker=trip=>new Promise((resolve,reject)=>{
    const child=spawn(process.execPath,['rideshare/test/postgres/dispatch-worker.mjs',path,trip,app.cid()],{stdio:['ignore','pipe','pipe']});let output='',error='';
    child.stdout.on('data',v=>output+=v);child.stderr.on('data',v=>error+=v);child.on('error',reject);child.on('close',code=>code?reject(Error(error)):resolve(JSON.parse(output)));
  });
  const results=await Promise.all([worker('dispatch_race_a'),worker('dispatch_race_b')]);
  assert.equal(results.filter(r=>r.ok).length,1);assert.equal(results.find(r=>!r.ok).code,'NO_ELIGIBLE_DRIVER');
  assert.equal((await pool.query("SELECT count(*)::int n FROM liftd.assignment_leases WHERE trip_id IN ('dispatch_race_a','dispatch_race_b')")).rows[0].n,1);
  assert.equal((await app.tripStore.history('dispatch_race_a')).length+(await app.tripStore.history('dispatch_race_b')).length,3);
});
test('simultaneous same-command dispatch retries persist one lease/event and stale revisions fail',async()=>{
  await app.online('driver_retry','vehicle_retry');await app.create('dispatch_retry');const key=app.cid();
  const results=await Promise.all(Array.from({length:6},()=>match('dispatch_retry',key)));assert.ok(results.every(r=>r.revision===1));
  assert.equal((await app.tripStore.history('dispatch_retry')).length,2);
  await assert.rejects(()=>match('dispatch_retry'),e=>['INVALID_TRANSITION','STALE_REVISION'].includes(e.code));
  await assert.rejects(()=>app.service.transition(app.token('operator','operator_dispatch','dispatch_retry'),'dispatch_retry',{action:'match',expectedRevision:1,commandId:key}),e=>e.code==='IDEMPOTENCY_CONFLICT');
});
test('expired assignment cannot arrive; operator expiry works while paused and releases capacity atomically',async()=>{
  await app.online('driver_expiry','vehicle_expiry');await app.create('dispatch_expiry');const key=app.cid();await match('dispatch_expiry',key);
  await assert.rejects(()=>app.transition('operator','operator_dispatch','dispatch_expiry','expire',1),e=>e.code==='ASSIGNMENT_NOT_EXPIRED');
  controls.now=130;
  await assert.rejects(()=>app.transition('driver','driver_expiry','dispatch_expiry','arrive',1),e=>e.code==='ASSIGNMENT_EXPIRED');
  controls.paused=true;
  await app.transition('operator','operator_dispatch','dispatch_expiry','expire',1);
  assert.equal((await app.tripStore.get('dispatch_expiry')).state,'CANCELLED');
  assert.equal((await pool.query("SELECT state FROM liftd.assignment_leases WHERE trip_id='dispatch_expiry'")).rows[0].state,'CLOSED');
  controls.paused=false;await match('dispatch_expiry',key);assert.equal((await app.tripStore.get('dispatch_expiry')).state,'CANCELLED');
  await app.create('dispatch_released');await match('dispatch_released');
  assert.equal((await app.tripStore.get('dispatch_released')).driverId,'driver_expiry');
});
test('arrival accepts before timeout; offline preserves assigned trip and later start/completion remain valid',async()=>{
  await app.online('driver_accepted','vehicle_accepted');await app.create('dispatch_accepted');await match('dispatch_accepted');
  await app.online('driver_accepted','vehicle_accepted',false);
  controls.now=129;await app.transition('driver','driver_accepted','dispatch_accepted','arrive',1);
  controls.now=160;
  await assert.rejects(()=>app.transition('operator','operator_dispatch','dispatch_accepted','expire',2),e=>e.code==='ASSIGNMENT_NOT_EXPIRED');
  await app.transition('driver','driver_accepted','dispatch_accepted','start',2);controls.paused=true;
  await app.transition('driver','driver_accepted','dispatch_accepted','complete',3);
  assert.equal((await pool.query("SELECT state FROM liftd.assignment_leases WHERE trip_id='dispatch_accepted'")).rows[0].state,'CLOSED');
});
test('capacity and transport are rechecked after dispatch; revocation blocks arrival/start but preserves cancellation',async()=>{
  await app.online('driver_capacity','vehicle_capacity');await app.create('dispatch_capacity',3);await match('dispatch_capacity');
  controls.capacities={vehicle_capacity:2};
  await assert.rejects(()=>app.transition('driver','driver_capacity','dispatch_capacity','arrive',1),e=>e.code==='VEHICLE_INELIGIBLE');
  controls.capacities={};await app.transition('driver','driver_capacity','dispatch_capacity','arrive',1);
  controls.revokedDrivers=['driver_capacity'];
  await assert.rejects(()=>app.transition('driver','driver_capacity','dispatch_capacity','start',2),e=>e.code==='TRANSPORT_INELIGIBLE');
  controls.paused=true;await cancel('dispatch_capacity');
});
test('event insertion failure rolls back lease/trip/command; unchanged command can retry',async()=>{
  await app.online('driver_rollback','vehicle_rollback');await app.create('dispatch_rollback');const key=app.cid();
  await owner.query("ALTER TABLE liftd.events ADD CONSTRAINT dispatch_test_failure CHECK(trip_id<>'dispatch_rollback' OR action<>'assign')");
  try{await assert.rejects(()=>match('dispatch_rollback',key));}finally{await owner.query('ALTER TABLE liftd.events DROP CONSTRAINT dispatch_test_failure');}
  assert.equal((await app.tripStore.get('dispatch_rollback')).state,'REQUESTED');
  assert.equal((await pool.query("SELECT count(*)::int n FROM liftd.assignment_leases WHERE trip_id='dispatch_rollback'")).rows[0].n,0);
  assert.equal((await app.tripStore.history('dispatch_rollback')).length,1);await match('dispatch_rollback',key);
});
test('stale presence, missing authorities and pause deny matching without state writes',async()=>{
  await app.online('driver_stale','vehicle_stale');await app.create('dispatch_stale');controls.now=220;
  await assert.rejects(()=>match('dispatch_stale'),e=>e.code==='NO_ELIGIBLE_DRIVER');
  controls.now=100;controls.outage=3;
  await assert.rejects(()=>match('dispatch_stale'),e=>e.code==='REGISTRY_AUTHORITY_UNAVAILABLE');
  controls.outage=undefined;controls.paused=true;
  await assert.rejects(()=>match('dispatch_stale'),e=>e.code==='SERVICE_PAUSED');
  await app.online('driver_stale','vehicle_stale',false);
  await assert.rejects(()=>app.online('driver_stale','vehicle_stale',true),e=>e.code==='SERVICE_PAUSED');
  assert.equal((await app.tripStore.history('dispatch_stale')).length,1);
});
test('availability races have one CAS winner; busy vehicle changes and direct ledger/lease tampering fail',async()=>{
  const first=await app.online('driver_guard','vehicle_guard');const token=app.token('driver','driver_guard');
  const results=await Promise.allSettled([true,false].map(online=>app.dispatchAdapter.setAvailability(token,{driverId:'driver_guard',vehicleId:'vehicle_guard',expectedRevision:first.revision,online,commandId:app.cid()})));
  assert.equal(results.filter(r=>r.status==='fulfilled').length,1);assert.equal(results.find(r=>r.status==='rejected').reason.code,'STALE_REVISION');
  await app.online('driver_guard','vehicle_guard');await app.create('dispatch_guard');await match('dispatch_guard');
  await assert.rejects(()=>app.online('driver_guard','vehicle_other'),e=>e.code==='DRIVER_BUSY');
  await assert.rejects(()=>owner.query("UPDATE liftd.assignment_leases SET expires_at=9999 WHERE trip_id='dispatch_guard'"),e=>e.code==='23514');
  await assert.rejects(()=>owner.query("DELETE FROM liftd.assignment_leases WHERE trip_id='dispatch_guard'"),e=>e.code==='23514');
  await assert.rejects(()=>owner.query("UPDATE liftd.availability_commands SET result='{}' WHERE driver_id='driver_guard'"),e=>e.code==='23514');
  await assert.rejects(()=>owner.query("UPDATE liftd.driver_availability SET account_id='other',revision=revision+1 WHERE driver_id='driver_guard'"),e=>e.code==='23514');
  await cancel('dispatch_guard');
  await assert.rejects(()=>owner.query("UPDATE liftd.assignment_leases SET state='PENDING' WHERE trip_id='dispatch_guard'"),e=>e.code==='23514');
});

 test('driver-session revocation during eligibility lookup is denied again immediately before commit',async()=>{
  await app.online('driver_late','vehicle_late');await app.create('dispatch_late');
  controls.afterTransport=()=>{controls.revokedSessions=['driver_late'];};
  await assert.rejects(()=>match('dispatch_late'),e=>e.code==='DRIVER_SESSION_REVOKED');
  assert.equal((await app.tripStore.get('dispatch_late')).state,'REQUESTED');
  assert.equal((await app.tripStore.history('dispatch_late')).length,1);
  assert.equal((await pool.query("SELECT count(*)::int n FROM liftd.assignment_leases WHERE trip_id='dispatch_late'")).rows[0].n,0);
 });
 test('different available drivers sharing a vehicle cannot reserve it for concurrent trips',async()=>{
  await app.online('driver_shared_a','vehicle_shared');await app.online('driver_shared_b','vehicle_shared');
  await app.create('dispatch_shared_a');await app.create('dispatch_shared_b');
  const results=await Promise.allSettled([match('dispatch_shared_a'),match('dispatch_shared_b')]);
  assert.equal(results.filter(r=>r.status==='fulfilled').length,1);
  assert.equal(results.find(r=>r.status==='rejected').reason.code,'NO_ELIGIBLE_DRIVER');
  assert.equal((await pool.query("SELECT count(*)::int n FROM liftd.trips WHERE vehicle_id='vehicle_shared' AND state='ASSIGNED'")).rows[0].n,1);
 });

 test('availability writes verify the current migration ledger and reject checksum tampering',async()=>{
  const ledger=(await owner.query('SELECT version,checksum FROM liftd.migrations ORDER BY version')).rows;
  await owner.query("UPDATE liftd.migrations SET checksum=repeat('0',64)");
  try{await assert.rejects(()=>app.online('driver_schema','vehicle_schema'),e=>e.code==='MIGRATION_CHECKSUM_MISMATCH');}
  finally{for(const row of ledger)await owner.query('UPDATE liftd.migrations SET checksum=$1 WHERE version=$2',[row.checksum,row.version]);}
  assert.equal((await pool.query("SELECT count(*)::int n FROM liftd.driver_availability WHERE driver_id='driver_schema'")).rows[0].n,0);
 });

test('start requires explicit true pickup attestation on the actual protected transition; revision and command bind the confirmation',async()=>{
  await app.online('driver_pickup','vehicle_pickup');await app.create('dispatch_pickup');await match('dispatch_pickup');
  await app.transition('driver','driver_pickup','dispatch_pickup','arrive',1);
  const token=app.token('driver','driver_pickup','dispatch_pickup'),key=app.cid();
  const call=body=>app.handler(new Request('https://liftd.example/v1/rideshare/trips/dispatch_pickup/transitions',{method:'POST',headers:{authorization:'Bearer '+token,'content-type':'application/json'},body:JSON.stringify(body)}));
  for(const patch of [{},{pickupConfirmed:false},{pickupConfirmed:'true'}]){
    const response=await call({action:'start',expectedRevision:2,commandId:key,...patch});assert.equal(response.status,403);assert.equal((await response.json()).error,'PICKUP_CONFIRMATION_REQUIRED');
  }
  assert.equal((await app.tripStore.get('dispatch_pickup')).state,'ARRIVED');
  const body={action:'start',expectedRevision:2,commandId:key,pickupConfirmed:true};
  assert.equal((await call(body)).status,200);assert.equal((await call(body)).status,200);
  const history=await app.tripStore.history('dispatch_pickup');assert.equal(history.length,4);assert.equal(history.at(-1).action,'start');assert.equal(history.at(-1).actor_id,'driver_pickup');
  assert.equal((await call({...body,commandId:app.cid(),expectedRevision:1})).status,409);
  await assert.rejects(()=>cancel('dispatch_pickup'),e=>e.code==='ACTIVE_TRIP_REQUIRES_SAFETY_RESOLUTION');
});
test('expiry worker restarts from durable leases, closes unarrived assignments once and leaves arrived or active trips intact',async()=>{
  await app.online('driver_worker_a','vehicle_worker_a');await app.create('dispatch_worker_pending');await match('dispatch_worker_pending');
  await app.online('driver_worker_b','vehicle_worker_b');await app.create('dispatch_worker_arrived');await match('dispatch_worker_arrived');
  await app.transition('driver','driver_worker_b','dispatch_worker_arrived','arrive',1);
  await app.online('driver_worker_c','vehicle_worker_c');await app.create('dispatch_worker_active');await match('dispatch_worker_active');
  await app.transition('driver','driver_worker_c','dispatch_worker_active','arrive',1);await app.transition('driver','driver_worker_c','dispatch_worker_active','start',2);
  const worker=()=>createDispatchExpiryWorker({pool,store:app.tripStore,dispatch:app.dispatchAdapter,clock:app.clock});
  controls.now=130;controls.paused=true;
  const parallel=await Promise.all([worker().runOnce(),worker().runOnce()]);
  assert.equal(parallel.reduce((a,b)=>a+b.expired,0),1);
  assert.equal((await app.tripStore.get('dispatch_worker_pending')).state,'CANCELLED');
  assert.equal((await app.tripStore.get('dispatch_worker_arrived')).state,'ARRIVED');
  assert.equal((await app.tripStore.get('dispatch_worker_active')).state,'IN_PROGRESS');
  assert.equal((await app.tripStore.history('dispatch_worker_pending')).at(-1).action,'expire');
  assert.equal((await app.tripStore.history('dispatch_worker_pending')).length,3);
  const lease=(await pool.query("SELECT state FROM liftd.assignment_leases WHERE trip_id='dispatch_worker_pending'")).rows[0];assert.equal(lease.state,'CLOSED');
  controls.now=220;const swept=await worker().runOnce();assert.equal(swept.offline,3);
  assert.deepEqual(await worker().runOnce(),{busy:false,offline:0,expired:0});
  assert.equal((await pool.query("SELECT count(*)::int n FROM liftd.driver_availability WHERE online")).rows[0].n,0);
});
test('concurrent assignment and rider cancellation serialize to a single revision, without abandoned lease or implicit rematch',async()=>{
 await app.online('driver_cancel_race','vehicle_cancel_race');await app.create('dispatch_cancel_race');
 const outcomes=await Promise.allSettled([match('dispatch_cancel_race'),app.transition('rider','rider_dispatch','dispatch_cancel_race','cancel',0)]);
 assert.equal(outcomes.filter(x=>x.status==='fulfilled').length,1);
 const snapshot=await app.tripStore.get('dispatch_cancel_race'),rows=(await pool.query("SELECT state FROM liftd.assignment_leases WHERE trip_id='dispatch_cancel_race'")).rows;
 assert.equal(snapshot.revision,1);assert.equal((await app.tripStore.history(snapshot.id)).length,2);
 if(snapshot.state==='ASSIGNED'){assert.equal(rows[0].state,'PENDING');await cancel(snapshot.id)}else{assert.equal(snapshot.state,'CANCELLED');assert.equal(rows.length,0)}
});
test('expiry after a transient write failure preserves lease and event history and retry closes exactly once',async()=>{
 await app.online('driver_worker_retry','vehicle_worker_retry');await app.create('dispatch_worker_retry');await match('dispatch_worker_retry');controls.now=130;
 await owner.query("ALTER TABLE liftd.events ADD CONSTRAINT r06_expiry_failure CHECK(trip_id<>'dispatch_worker_retry' OR action<>'expire')");
 const run=()=>createDispatchExpiryWorker({pool,store:app.tripStore,dispatch:app.dispatchAdapter,clock:app.clock}).runOnce();
 try{await assert.rejects(run,e=>e.code==='DISPATCH_EXPIRY_INCOMPLETE')}finally{await owner.query('ALTER TABLE liftd.events DROP CONSTRAINT r06_expiry_failure')}
 assert.equal((await app.tripStore.get('dispatch_worker_retry')).state,'ASSIGNED');assert.equal((await app.tripStore.history('dispatch_worker_retry')).length,2);
 assert.equal((await pool.query("SELECT state FROM liftd.assignment_leases WHERE trip_id='dispatch_worker_retry'")).rows[0].state,'PENDING');
 assert.equal((await run()).expired,1);assert.equal((await run()).expired,0);
});
