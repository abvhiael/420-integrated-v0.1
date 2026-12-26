import test from 'node:test';
import assert from 'node:assert/strict';
import { DatabaseSync } from 'node:sqlite';
import { mkdtempSync,rmSync,readFileSync,readdirSync,statSync,symlinkSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { spawnSync } from 'node:child_process';
import { randomBytes } from 'node:crypto';
import { Database } from '../src/database.mjs';
import { acquireWriter,copySnapshot,rotateDeliveryKey,validateDeliveryKey,purgePrivateData } from '../src/recovery.mjs';
import { encryptDelivery,decryptDelivery } from '../src/security.mjs';
import { setup,checkout,buyer,seller,attacker,listingEvent,batch,header,b32 } from './fixtures.mjs';
import { Projection } from '../src/projection.mjs';
function temporary(t){const dir=mkdtempSync(join(tmpdir(),'hsm-r12-'));t.after(()=>rmSync(dir,{recursive:true,force:true}));return dir;}
const migrations=readdirSync(new URL('../sql/',import.meta.url)).filter(n=>/^0\d\d-.*\.sql$/.test(n)).sort();
test('R12 upgrades each historical schema through all ten migrations without losing persisted stores',t=>{
  const dir=temporary(t);assert.equal(migrations.length,10);
  for(let version=0;version<=10;version++){
    const path=join(dir,'schema-'+version+'.sqlite');
    const legacy=new DatabaseSync(path);legacy.exec('PRAGMA foreign_keys=ON; CREATE TABLE migrations(version INTEGER PRIMARY KEY)');
    for(const name of migrations.slice(0,version))legacy.exec(readFileSync(new URL('../sql/'+name,import.meta.url),'utf8'));
    if(version)legacy.prepare("INSERT INTO stores(store_id,merchant_id,controller_reference,slug,status,created_at,updated_at,version) VALUES(?,?,?,?,'draft',1,1,1)").run('store','merchant','controller','test-store');
    legacy.close();
    for(let reopen=0;reopen<2;reopen++){const db=new Database(path);try{
      assert.deepEqual(db.all('SELECT version FROM migrations ORDER BY version').map(r=>r.version),Array.from({length:10},(_,i)=>i+1));
      assert.equal(db.get('PRAGMA integrity_check').integrity_check,'ok');assert.equal(db.all('PRAGMA foreign_key_check').length,0);
      if(version)assert.equal(db.get('SELECT slug FROM stores').slug,'test-store');
    }finally{db.close();}}
  }
});
test('R12 unknown or gapped migration history fails closed',t=>{
  const dir=temporary(t);
  for(const versions of [[1,3],[11]]){
    const path=join(dir,versions.join('-')+'.sqlite'),raw=new DatabaseSync(path);
    raw.exec('CREATE TABLE migrations(version INTEGER PRIMARY KEY)');for(const v of versions)raw.prepare('INSERT INTO migrations VALUES(?)').run(v);raw.close();
    assert.throws(()=>new Database(path),/migration history|unsupported database schema/);
  }
});
test('R12 same database aliases exclude concurrent service writers and crash releases lock',t=>{
  const dir=temporary(t),file=join(dir,'db.sqlite');const db=new Database(file);db.close();
  const alias=join(dir,'alias.sqlite');symlinkSync(file,alias);
  const lock=acquireWriter(file);
  try{
    assert.throws(()=>acquireWriter(alias),/writer unavailable/);
    const child=spawnSync(process.execPath,['--input-type=module','-e',`import {acquireWriter} from ${JSON.stringify(new URL('../src/recovery.mjs',import.meta.url).href)};acquireWriter(process.argv[1]);`,alias],{timeout:10000});assert.notEqual(child.status,0);assert.match(child.stderr.toString(),/writer unavailable/);
  }finally{lock.release();}
  const child=spawnSync(process.execPath,['--input-type=module','-e',`import {acquireWriter} from ${JSON.stringify(new URL('../src/recovery.mjs',import.meta.url).href)};acquireWriter(process.argv[1]);process.exit(23);`,file],{timeout:10000});
  assert.equal(child.status,23,child.stderr?.toString());acquireWriter(alias).release();
});
test('R12 backup and new-file restore retain committed projection and exclude rolled-back state',async t=>{
  const f=setup();t.after(()=>f.close());await f.projection.ingest(batch([listingEvent(f)]),[header()]);
  const expected=f.db.all('SELECT * FROM projection_outbox');
  assert.throws(()=>f.db.transaction(()=>{f.db.run('DELETE FROM projection_outbox');throw new Error('rollback');}),/rollback/);
  const child=spawnSync(process.execPath,['--input-type=module','-e',`import {Database} from ${JSON.stringify(new URL('../src/database.mjs',import.meta.url).href)};const db=new Database(process.argv[1]);db.db.exec('BEGIN IMMEDIATE');db.run('DELETE FROM projection_outbox');process.exit(23);`,f.file],{timeout:10000});assert.equal(child.status,23,child.stderr?.toString());
  const backup=join(f.dir,'backup.sqlite'),restored=join(f.dir,'restore.sqlite');
  assert.equal((await copySnapshot(f.file,backup)).version,10);assert.equal((await copySnapshot(backup,restored)).version,10);
  await assert.rejects(()=>copySnapshot(f.file,backup),/already exists/);
  assert.equal(statSync(backup).mode&0o777,0o600);assert.equal(statSync(restored).mode&0o777,0o600);
  const db=new Database(restored);try{assert.deepEqual(db.all('SELECT * FROM projection_outbox'),expected);assert.equal(db.get('SELECT cursor FROM projection_checkpoints').cursor,'opaque-cursor');assert.equal(db.get('SELECT COUNT(*) AS n FROM event_inbox').n,1);}finally{db.close();}
});
test('R12 delivery key rotation preserves scope, rolls back on invalid key, and retention redacts data',async t=>{
  const f=setup();t.after(()=>f.close());const {attempt,order}=await checkout(f);f.orders.set(attempt.orderId,order);
  const value={address:'SYNTHETIC PRIVATE STREET',contact:'SYNTHETIC PRIVATE CONTACT'};
  await f.service.putDelivery(buyer.address,attempt.attemptId,value);
  const old=f.service.deliveryKey,next=randomBytes(32),before=f.db.get('SELECT * FROM customer_delivery');
  assert.throws(()=>rotateDeliveryKey(f.db,randomBytes(32),next),/validation failed/);
  assert.deepEqual(f.db.get('SELECT * FROM customer_delivery'),before);
  assert.equal(rotateDeliveryKey(f.db,old,next),1);validateDeliveryKey(f.db,next);
  assert.throws(()=>validateDeliveryKey(f.db,old),/validation failed/);
  f.service.deliveryKey=next;assert.deepEqual(await f.service.readDelivery(buyer.address,attempt.attemptId),value);
  await assert.rejects(()=>f.service.readDelivery(attacker.address,attempt.attemptId),e=>e.code==='forbidden');
  const after=f.db.get('SELECT * FROM customer_delivery');assert.equal(after.purge_after,before.purge_after);
  assert.equal(decryptDelivery(next,after.order_id,after.store_id,Buffer.from(after.encrypted_payload)),JSON.stringify(value));
  assert.equal(Buffer.from(after.encrypted_payload).includes(Buffer.from(value.address)),false);
  assert.equal(JSON.stringify(f.db.all('SELECT * FROM audit_log')).includes(value.address),false);
  f.db.run('INSERT INTO auth_nonces(nonce,wallet,expires_at) VALUES(?,?,?)','expired',buyer.address,f.now());
  f.advance(30*86400000);assert.equal(purgePrivateData(f.db,f.now()),1);
  assert.equal(f.db.get('SELECT COUNT(*) AS n FROM customer_delivery').n,0);assert.equal(f.db.get('SELECT COUNT(*) AS n FROM auth_nonces').n,0);
});
test('R12 outbox replay after reopening retains stable idempotency key and excludes concurrent sends',async t=>{
  const f=setup();t.after(()=>f.close());await f.projection.ingest(batch([listingEvent(f)]),[header()]);
  let key;await assert.rejects(()=>f.projection.deliverOutbox(async m=>{key=m.idempotencyKey;throw new Error('ack lost');}),/ack lost/);
  const reopened=new Database(f.file);t.after(()=>reopened.close());
  const p=new Projection(reopened,f.authority,{chainId:'420',contracts:f.contracts,startHeight:1,startParentHash:b32(99),now:f.now});
  let release;const wait=new Promise(r=>{release=r;});let calls=0;
  const pending=p.deliverOutbox(async m=>{calls++;assert.equal(m.idempotencyKey,key);await wait;});
  try{await assert.rejects(()=>p.deliverOutbox(async()=>{calls++;}),e=>e.code==='outbox_busy');}finally{release();}
  await pending;await p.deliverOutbox(async()=>{calls++;});assert.equal(calls,1);assert.equal(reopened.get('SELECT attempts FROM projection_outbox').attempts,2);
});
