import test from 'node:test';
import assert from 'node:assert/strict';
import {generateKeyPairSync,sign,createHash,randomBytes} from 'node:crypto';
import {readFileSync,writeFileSync,mkdtempSync,rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {execFileSync} from 'node:child_process';
import {createDatabasePool,migrate} from '../../src/postgres-store.mjs';
import {createIndependentPrivacyAuthority,servePrivacyAuthority} from '../../src/privacy-authority-owner.mjs';
import {createPrivacyOwner} from '../../src/privacy-owner.mjs';
import {createPrivacyWorker} from '../../src/privacy-worker.mjs';
import {createPrivacyService,runPrivacyRetentionSweep} from '../../src/privacy-retention.mjs';
import {digest,lockPrivacy,routeBinding} from '../../src/privacy-erasure.mjs';
import {canonical} from '../../src/canonical.mjs';
import {paymentFixture} from './payment-fixture.mjs';
import {generateRoots} from './dispatch-fixture.mjs';
import {setTimeout as sleep} from 'node:timers/promises';
import {AuthError} from '../../src/auth.mjs';
assert.ok(process.env.LIFTD_DATABASE_URL&&process.env.R12_PRIVACY_DATABASE_URL&&process.env.R12_RESTORE_DATABASE_URL);
const pair=()=>generateKeyPairSync('ed25519');
const pem=k=>k.export({type:'spki',format:'pem'});
const priv=k=>k.export({type:'pkcs8',format:'pem'});
const signature=(v,k)=>sign(null,Buffer.from(canonical(v)),k).toString('base64');
const release={environment:'testnet',releaseSha:'a'.repeat(40),configDigest:'b'.repeat(64)};
const requiredProviders=['backup','replica','provider'].map(kind=>({kind,providerId:kind+'_owner'}));
test('R12 actual independent privacy HTTP owner, isolated PostgreSQL, signed erasure, hold concurrency, scheduler recovery and pre-erasure pg_dump restore',async()=>{
 const db=createDatabasePool({connectionString:process.env.LIFTD_DATABASE_URL}),journal=createDatabasePool({connectionString:process.env.R12_PRIVACY_DATABASE_URL}),restored=createDatabasePool({connectionString:process.env.R12_RESTORE_DATABASE_URL});
 const temp=mkdtempSync(join(tmpdir(),'r12-'));let server;
 const container=process.env.R12_PG_CONTAINER_ID;assert.match(container??'',/^[a-f0-9]{12,64}$/);
 try{
  await migrate(db);await journal.query(readFileSync(new URL('../../privacy-authority/schema.sql',import.meta.url),'utf8'));
  const keys=Object.fromEntries(requiredProviders.map(p=>[p.providerId,pair()])),providerKeys=Object.fromEntries(Object.entries(keys).map(([k,v])=>[k,pem(v.publicKey)])),ownerKey=pair(),legal=pair(),privacy=pair();
  let now=1000,deny=false,forged=false,held=true,offline=false,badApproval=false,revoked=false;const alerts=[],metrics=[],seen=new Set();
  const clock=()=>now;
  const approvedPolicy={policyId:'retention_v1',version:'v1',effectiveAt:'1970-01-01T00:00:00Z',digest:'c'.repeat(64),status:'APPROVED',holds:[{code:'incident',reviewerRole:'legal',minSeconds:90}],legalApprover:'counsel',privacyApprover:'privacy_officer',legalApprovalRef:'legal_ref',privacyApprovalRef:'privacy_ref'};
  const governance={controller:'controller',privacyOfficer:'privacy_officer',securityOfficer:'security_officer',providers:requiredProviders.map(p=>({providerId:p.providerId,agreementRef:'agreement',retentionPolicyRef:'retention_v1',incidentEscalationRef:'on_call'})),incidentContacts:[{role:'privacy',contactRef:'on_call',ackWithinSeconds:60}]};
  const approve=b=>{const payload={bindingHash:digest(b),legalApprover:'counsel',privacyApprover:'privacy_officer',policyDigest:approvedPolicy.digest,approvalDigest:digest(b),issuedAt:now,expiresAt:now+60,approved:true};return {payload,legalSignature:signature(payload,legal.privateKey),privacySignature:signature(payload,badApproval?legal.privateKey:privacy.privateKey)}};
  const policy=async({operation,binding})=>{if(offline)throw Error('sensitive provider failure');if(operation==='governance')return {governance,policy:approvedPolicy,approval:approve({release,policy:approvedPolicy,governance,inventory:requiredProviders})};if(operation==='hold')return approve(binding);return {allowed:!deny,bindingHash:digest(binding),expiresAt:now+60}};
  const auth={authorize:async(token,{action,resource})=>{if(revoked)throw new AuthError('SESSION_REVOKED',401);const subject=token,role=token==='operator'?'operator':token==='driver'?'driver':'rider';return {subject,accountId:subject+'_account',role,action,resource,sessionId:'session_'+subject,deviceId:'device_'+subject,recoveryEpoch:0,tokenDigest:createHash('sha256').update(subject).digest('hex'),expiresAt:now+600}}};
  const identity={verify:async p=>{if(revoked)throw new AuthError('SESSION_REVOKED',401);const f=await auth.authorize(p.subject,{action:'privacy.hold',resource:'trip:x'});for(const k of ['subject','accountId','sessionId','deviceId','recoveryEpoch','tokenDigest'])assert.equal(p[k],f[k]);return f}};
  const processors=Object.fromEntries(requiredProviders.map(p=>[p.providerId,async q=>{seen.add(q.idempotencyKey);const b=q.binding,v={kind:p.kind,providerId:p.providerId,receiptId:p.providerId+'_'+b.bindingHash,subjectRef:b.subjectRef,requestRef:b.requestRef,digest:b.bindingHash,verifiedAt:now,disposition:held&&p.kind==='backup'?'HELD':'ERASED',...(held&&p.kind==='backup'?{holdRef:'backup_hold',reviewDueAt:now+100}:{})};return {...v,signature:signature(v,forged&&p.kind==='replica'?legal.privateKey:keys[p.providerId].privateKey)}}]));
  const credential=randomBytes(32).toString('base64url');
  const start=async()=>{const authority=createIndependentPrivacyAuthority({pool:journal,privateKey:priv(ownerKey.privateKey),identity,policy,processors,alert:async q=>{alerts.push(q.binding);return {alertId:q.binding.alertId,receiptId:'alert_'+q.binding.alertId,accepted:true}},approvedRelease:release,requiredProviders,providerKeys,legalKey:pem(legal.publicKey),privacyKey:pem(privacy.publicKey),clock});server=await servePrivacyAuthority({owner:authority,credential,port:0})};
  await start();const call=async q=>{const res=await fetch('http://127.0.0.1:'+server.address.port+'/v1/liftd/privacy/execute',{method:'POST',headers:{authorization:'Bearer '+credential,'content-type':'application/json'},body:JSON.stringify(q)});if(!res.ok)throw new AuthError('PRIVACY_OWNER_DENIED',res.status);return res.json()};
  const owner=createPrivacyOwner({call,publicKey:pem(ownerKey.publicKey),release,requiredProviders,providerKeys,clock});
  const worker=(pool=db)=>createPrivacyWorker({pool,owner,clock,intervalSeconds:10,emit:e=>metrics.push(e)});
  const service=createPrivacyService({pool:db,authenticator:auth,owner,clock});
  async function trip(id,route,expiry){await db.query('INSERT INTO liftd.trips(trip_id,revision,snapshot) VALUES($1,0,$2)',[id,{id,revision:0,state:'REQUESTED',riderId:'rider',driverId:null,vehicleId:null,routeRef:route}]);await db.query('INSERT INTO liftd.private_locations(route_ref,rider_id,account_id,command_id,trip_id,expires_at,sealed,descriptor) VALUES($1,$2,$3,$4,$5,$6,$7,$8)',[route,'rider','rider_account','cmd_'+route,id,expiry,{ciphertext:'private-canary-49.282731'},{routeRef:route}])}
  await trip('trip_clean','route_clean',9000);await trip('trip_hold','route_hold',900);await trip('trip_incident','route_incident',900);
  await db.query("INSERT INTO liftd.safety_incidents(incident_id,trip_id,reporter_id,reporter_role,category,created_at,trip_revision) VALUES('incident','trip_incident','rider','rider','threat',1000,0)");
  badApproval=true;assert.equal(await owner.ready(),false);await assert.rejects(()=>service.legalHold('operator','trip_hold',{holdId:'hold1',action:'place',reviewDue:1200}));badApproval=false;
  assert.equal(await owner.ready(),true);
  await service.legalHold('operator','trip_hold',{holdId:'hold1',action:'place',reviewDue:1200});
  await service.request('rider','req_delete',{tripId:'trip_clean',type:'deletion',commandId:'delete1'});
  await service.request('rider','req_held',{tripId:'trip_hold',type:'deletion',commandId:'delete2'});
  await assert.rejects(()=>service.fulfill('operator','req_held',{commandId:'deny_hold',expectedRevision:0}),{code:'PRIVACY_PROTECTED_RECORD'});
  const backup=join(temp,'before.dump');
  assert.equal((await db.query('SELECT current_database() AS db')).rows[0].db,'liftd_qualification');assert.equal((await restored.query('SELECT current_database() AS db')).rows[0].db,'liftd_restore_qualification');
  writeFileSync(backup,execFileSync('docker',['exec',container,'pg_dump','-U','postgres','-Fc','--no-owner','--no-acl','-d','liftd_qualification'],{maxBuffer:32*1024*1024}));
  deny=true;await assert.rejects(()=>service.fulfill('operator','req_delete',{commandId:'erase1',expectedRevision:0}));deny=false;
  assert.equal((await service.fulfill('operator','req_delete',{commandId:'erase1',expectedRevision:0})).status,'PENDING_ERASURE');
  const local=(await db.query("SELECT * FROM liftd.private_locations WHERE route_ref='route_clean'")).rows[0];assert.equal(local.sealed,null);assert.equal(local.tombstoned,true);assert.equal((await journal.query('SELECT count(*)::int AS n FROM liftd_privacy_owner.tombstones')).rows[0].n,1);
  const c=await db.connect();try{await c.query('BEGIN');await c.query("SELECT pg_advisory_xact_lock(hashtextextended('liftd:privacy-worker',0))");assert.equal((await worker().runOnce()).busy,true);await c.query('COMMIT')}finally{c.release()}
  await worker().runOnce();assert.equal((await service.read('rider','req_delete')).status,'PENDING_ERASURE');
  held=false;forged=true;now+=11;await worker().runOnce();assert.equal((await service.read('rider','req_delete')).status,'PENDING_ERASURE');
  forged=false;now+=11;await server.stop();await start();await worker().runOnce();assert.equal((await service.read('rider','req_delete')).status,'FULFILLED');assert.equal(seen.size,3);
  assert.equal((await db.query("SELECT count(*)::int AS n FROM liftd.private_locations WHERE route_ref IN ('route_hold','route_incident') AND NOT tombstoned")).rows[0].n,2);
  await assert.rejects(()=>db.query("UPDATE liftd.private_locations SET sealed=NULL,tombstoned=true WHERE route_ref='route_incident'"),e=>e.code==='23514');
  await service.request('rider','req_export',{tripId:'trip_clean',type:'export',commandId:'export1'});await service.fulfill('operator','req_export',{commandId:'export2',expectedRevision:0});
  const exported=await service.export('rider','req_export');assert.equal(exported.coordinates,'REDACTED');assert.ok(!JSON.stringify(exported).includes('private-canary'));await assert.rejects(()=>service.export('operator','req_export'));await assert.rejects(()=>service.export('foreign','req_export'));
  revoked=true;await assert.rejects(()=>service.read('rider','req_export'));revoked=false;
  offline=true;now+=11;await assert.rejects(()=>worker().runOnce());offline=false;now+=11;await worker().runOnce();assert.ok(alerts.some(a=>a.code==='PRIVACY_SWEEP_FAILURE'));
  // Restore an actual snapshot taken BEFORE deletion. The independent journal
  // was not included in the dump, and therefore retains the newer tombstone.
  execFileSync('docker',['exec','-i',container,'pg_restore','-U','postgres','--no-owner','--no-acl','--exit-on-error','-d','liftd_restore_qualification'],{input:readFileSync(backup),maxBuffer:32*1024*1024});
  assert.equal((await restored.query("SELECT tombstoned FROM liftd.private_locations WHERE route_ref='route_clean'")).rows[0].tombstoned,false);
  assert.equal((await worker(restored).reconcileRestore()).tombstonesRestored,1);
  assert.equal((await restored.query("SELECT sealed FROM liftd.private_locations WHERE route_ref='route_clean'")).rows[0].sealed,null);
  assert.equal((await restored.query("SELECT count(*)::int AS n FROM liftd.private_locations WHERE route_ref IN ('route_hold','route_incident') AND NOT tombstoned")).rows[0].n,2);
  await trip('trip_race','route_race',9000);await service.request('rider','req_race',{tripId:'trip_race',type:'deletion',commandId:'race1'});
  const writer=await db.connect();try{await writer.query('BEGIN');await writer.query("INSERT INTO liftd.safety_incidents(incident_id,trip_id,reporter_id,reporter_role,category,created_at,trip_revision) VALUES('race_incident','trip_race','rider','rider','threat',$1,0)",[now]);const rejected=assert.rejects(()=>service.fulfill('operator','req_race',{commandId:'race2',expectedRevision:0}),{code:'PRIVACY_PROTECTED_RECORD'});await sleep(30);await writer.query('COMMIT');await rejected}finally{await writer.query('ROLLBACK').catch(()=>{});writer.release()}
  assert.equal((await db.query("SELECT tombstoned FROM liftd.private_locations WHERE route_ref='route_race'")).rows[0].tombstoned,false);
  assert.ok(!JSON.stringify(metrics).includes('private-canary'));assert.ok(!JSON.stringify(alerts).includes('rider'));
  await assert.rejects(()=>journal.query('DELETE FROM liftd_privacy_owner.tombstones'),e=>e.code==='23514');
  await service.legalHold('operator','trip_hold',{holdId:'hold1',action:'release',reviewDue:1200});now=1300;await worker().runOnce();
  assert.equal((await db.query("SELECT tombstoned FROM liftd.private_locations WHERE route_ref='route_hold'")).rows[0].tombstoned,true);
  assert.equal((await db.query("SELECT tombstoned FROM liftd.private_locations WHERE route_ref='route_incident'")).rows[0].tombstoned,false);
 }finally{if(server)await server.stop();await Promise.all([db.end(),journal.end(),restored.end()]);rmSync(temp,{recursive:true,force:true})}
});

test('R12 actual financial intent prevents location erasure and immutable payment data remains unchanged',async()=>{
 const pool=createDatabasePool({connectionString:process.env.LIFTD_DATABASE_URL});try{const controls={now:2000,quotes:true,pay:true,encryptionKey:Buffer.alloc(32,12).toString('base64')},app=paymentFixture(pool,[...generateRoots(),...generateRoots()],controls),tripId='r12_financial_trip';await app.create(tripId);await app.prepareIntent(tripId);const before=(await pool.query('SELECT * FROM liftd.payment_intents WHERE trip_id=$1',[tripId])).rows;assert.equal(before.length,1);await runPrivacyRetentionSweep({pool,clock:()=>10000000});assert.equal((await pool.query('SELECT tombstoned FROM liftd.private_locations WHERE trip_id=$1',[tripId])).rows[0].tombstoned,false);assert.deepEqual((await pool.query('SELECT * FROM liftd.payment_intents WHERE trip_id=$1',[tripId])).rows,before)}finally{await pool.end()}
});
