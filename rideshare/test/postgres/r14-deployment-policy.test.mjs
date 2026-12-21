import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {createHash} from 'node:crypto';
import {strictDatabaseOptions} from '../../src/r14-managed-config.mjs';
import {verifyRuntimePolicy} from '../../src/r14-database-policy.mjs';
import {createDatabasePool,createPostgresTripStore} from '../../src/postgres-store.mjs';
import {createDispatchExpiryWorker} from '../../src/dispatch-expiry-worker.mjs';
const env=process.env;
assert.ok(env.R14_FIXTURE_RUNTIME_URL&&env.R14_FIXTURE_MIGRATOR_URL&&env.R14_FIXTURE_CA&&env.R14_FIXTURE_BAD_CA);
const ca=readFileSync(env.R14_FIXTURE_CA,'utf8');
const runtime=createDatabasePool(strictDatabaseOptions(env.R14_FIXTURE_RUNTIME_URL,'liftd_runtime',ca));
const migrator=createDatabasePool(strictDatabaseOptions(env.R14_FIXTURE_MIGRATOR_URL,'liftd_migrator',ca));
const db='liftd_qualification';
test('real TLS, exact grants, denial of migration mutation, actual dispatch expiry and durable fixture',async()=>{
 try{
  assert.deepEqual(await verifyRuntimePolicy(runtime,db),{ready:true,appliedMigrations:22});
  const wrongCa=createDatabasePool(strictDatabaseOptions(env.R14_FIXTURE_RUNTIME_URL,'liftd_runtime',readFileSync(env.R14_FIXTURE_BAD_CA,'utf8')));
  const wrongHost=new URL(env.R14_FIXTURE_RUNTIME_URL);wrongHost.hostname='wronghost.liftd.invalid';
  const wrongName=createDatabasePool(strictDatabaseOptions(wrongHost.href,'liftd_runtime',ca));
  try{await assert.rejects(()=>wrongCa.query('SELECT 1'));await assert.rejects(()=>wrongName.query('SELECT 1'))}finally{await wrongCa.end();await wrongName.end()}
  for(const statement of ['CREATE TABLE liftd.r14_denied(id int)','CREATE TEMP TABLE r14_denied(id int)','TRUNCATE liftd.trips','UPDATE liftd.migrations SET checksum=checksum','DELETE FROM liftd.events','UPDATE liftd.operator_audit SET result=result'])await assert.rejects(()=>runtime.query(statement),e=>e.code==='42501');
  await migrator.query('GRANT TRUNCATE ON liftd.trips TO liftd_runtime');
  try{await assert.rejects(()=>verifyRuntimePolicy(runtime,db),/R14_DATABASE_AUTHORITY_DENIED/)}finally{await migrator.query('REVOKE TRUNCATE ON liftd.trips FROM liftd_runtime')}
  const prior=(await migrator.query('SELECT version,checksum FROM liftd.migrations ORDER BY version LIMIT 1')).rows[0];
  await migrator.query('UPDATE liftd.migrations SET checksum=$2 WHERE version=$1',[prior.version,'0'.repeat(64)]);
  try{await assert.rejects(()=>verifyRuntimePolicy(runtime,db),/MIGRATION_CHECKSUM_MISMATCH/)}finally{await migrator.query('UPDATE liftd.migrations SET checksum=$2 WHERE version=$1',[prior.version,prior.checksum])}
  await runtime.query("INSERT INTO liftd.driver_availability(driver_id,account_id,vehicle_id,online,revision,expires_at,session_context) VALUES('r14_driver','r14_account','r14_vehicle',true,1,1,'{}')");
  const unreachable=()=>{throw Error('unexpected trip expiry')};
  const worker=createDispatchExpiryWorker({pool:runtime,store:createPostgresTripStore(runtime),dispatch:{leaseFor:unreachable,apply:unreachable},clock:()=>100});
  assert.deepEqual(await worker.runOnce(),{busy:false,offline:1,expired:0});
  assert.deepEqual(await worker.runOnce(),{busy:false,offline:0,expired:0});
  const row=(await runtime.query("SELECT online,revision FROM liftd.driver_availability WHERE driver_id='r14_driver'")).rows[0];
  assert.equal(row.online,false);assert.equal(Number(row.revision),2);
  await runtime.query("INSERT INTO liftd.recovery_jobs(job_id,kind,subject_id) VALUES('r14_backup','availability_sweep','r14_driver')");
  const digest=value=>createHash('sha256').update(value).digest('base64url');
  const state=digest('r14-isolated-state'),challenge=digest('r14-isolated-verifier');
  assert.equal(state.length,43);assert.equal(challenge.length,43);
  await assert.rejects(()=>runtime.query('INSERT INTO liftd.mobile_signins(state_hash,challenge,expires_at) VALUES($1,$2,100)',[state,'b'.repeat(64)]),e=>e.code==='23514');
  await runtime.query("INSERT INTO liftd.mobile_signins(state_hash,challenge,expires_at) VALUES($1,$2,100)",[state,challenge]);
  assert.equal((await runtime.query('DELETE FROM liftd.mobile_signins WHERE expires_at=100')).rowCount,1);
  assert.equal((await verifyRuntimePolicy(runtime,db)).ready,true);
 }finally{await runtime.end();await migrator.end()}
});
