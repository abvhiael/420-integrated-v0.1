import test from 'node:test';
import assert from 'node:assert/strict';
import {createHash,generateKeyPairSync,randomBytes} from 'node:crypto';
import {readFileSync} from 'node:fs';
import {createDatabasePool,createPostgresTripStore,migrate} from '../../src/postgres-store.mjs';
import {createIndependentSafetyAuthority,serveSafetyAuthority} from '../../src/safety-authority-owner.mjs';
import {createSafetyOwner,safetyDigest} from '../../src/safety-owner.mjs';
import {createOperationalSafetyService} from '../../src/operational-safety-service.mjs';
import {createSafetyService} from '../../src/safety.mjs';
import {createSupportCaseService} from '../../src/support-cases.mjs';
import {createFraudService,enforceFraudHold} from '../../src/fraud.mjs';
import {createReviewService} from '../../src/reviews.mjs';
import {createReputationCallback,createReputationOutbox} from '../../src/reputation-owner.mjs';
import {createTrip,transitionTrip} from '../../src/trip.mjs';
import {assertSafetyRiskAllowed} from '../../src/safety-control.mjs';
import {AuthError} from '../../src/auth.mjs';
import {paymentFixture} from './payment-fixture.mjs';
import {generateRoots} from './dispatch-fixture.mjs';
assert.ok(process.env.LIFTD_DATABASE_URL&&process.env.R11_SAFETY_DATABASE_URL,'Two actual isolated PostgreSQL databases required');
const sha=s=>createHash('sha256').update(s).digest('hex');
const release={environment:'testnet',releaseSha:'a'.repeat(40),configDigest:'b'.repeat(64)};
const dual=new Set(['safety.resolve','safety.pause','safety.restore','safety.drill','safety.read_incident_evidence','fraud.clear','fraud.release','fraud.close']);
const token=s=>'fixture.'+s+'.sig';
const setup=async()=>{
 const pool=createDatabasePool({connectionString:process.env.LIFTD_DATABASE_URL}),independent=createDatabasePool({connectionString:process.env.R11_SAFETY_DATABASE_URL});
 await migrate(pool);
 await independent.query(readFileSync(new URL('../../safety-authority/schema.sql',import.meta.url),'utf8'));
 const k=generateKeyPairSync('ed25519'),privateKey=k.privateKey.export({type:'pkcs8',format:'pem'}),publicKey=k.publicKey.export({type:'spki',format:'pem'}),credential=randomBytes(32).toString('base64url');
 const controls={now:1000,deny:false,selfApprove:false,staffed:true,deliveryDown:false,loseDelivery:true,recoveryOK:true,recoveryAuthorized:true,revoked:new Set(),providerDeliveries:[],alerts:[],drills:0};
 const clock=()=>controls.now;
 const session=subject=>({subject,accountId:subject+'_account',sessionId:'session_'+subject,deviceId:'device_'+subject,recoveryEpoch:0,tokenDigest:sha(token(subject)),expiresAt:clock()+600});
 const identity={verify:async p=>{const s=session(p.subject);if(controls.revoked.has(p.subject)||['subject','accountId','sessionId','deviceId','recoveryEpoch','tokenDigest'].some(k=>p[k]!==s[k]))throw new AuthError('SESSION_REVOKED',401);return s}};
 const operators=['primary','backup','supervisor','operator','holder','reviewer','approver'];
 const auth={authorize:async(t,{action,resource})=>{const subject=t.split('.')[1];if(!t.startsWith('fixture.')||!subject||controls.revoked.has(subject)||!resource.startsWith('trip:'))throw new AuthError('SESSION_REVOKED',401);const role=operators.includes(subject)?'operator':subject.startsWith('driver')?'driver':'rider';return {...session(subject),role,action,resource}}};
 const policy=async({operation,binding:b})=>{
  if(operation==='roster')return {primary:'primary',backup:controls.staffed?'backup':'primary',supervisor:'supervisor',coverageStart:0,coverageEnd:1000000};
  if(operation==='worker_authorize')return {subject:'safety_worker',action:'safety.escalate',subjectId:b.caseId,expiresAt:clock()+120,revoked:false};
  if(operation==='authorize_recovery')return {approved:controls.recoveryAuthorized,bindingHash:safetyDigest(b),expiresAt:clock()+60,actorSession:session('operator'),approverSession:session('approver')};
  assert.equal(operation,'authorize');const second=controls.selfApprove?b.actor:'approver';
  return {allowed:!controls.deny&&operators.includes(b.actor),actor:b.actor,accountId:b.accountId,action:b.action,scope:b.scope,commandHash:b.commandHash,revoked:false,expiresAt:clock()+60,approvalId:dual.has(b.action)?'approval_'+b.commandHash:null,approver:dual.has(b.action)?second:null,approverAccountId:dual.has(b.action)?second+'_account':null,approverRevoked:false,...(dual.has(b.action)?{approverSession:session(second)}:{})};
 };
 const delivered=new Map();
 const delivery=async({operation,binding:b,idempotencyKey})=>{
  if(controls.deliveryDown)throw new Error('provider unavailable');
  if(delivered.has(idempotencyKey))return delivered.get(idempotencyKey);
  if(operation==='deliver'){controls.providerDeliveries.push(b);const v={deliveryKey:b.deliveryKey,target:b.target,receiptId:'delivery_'+b.deliveryKey,delivered:true};delivered.set(idempotencyKey,v);return v}
  assert.equal(operation,'worker_alert');controls.alerts.push(b);const v={key:b.key,receiptId:'alert_'+b.key,accepted:true};delivered.set(idempotencyKey,v);return v
 };
 const recovery=async({operation,binding:b})=>{if(operation==='drill'){controls.drills++;assert.equal(b.plan.livePassengers,false);assert.equal(b.plan.emergencyServicesContact,false);return {executed:true,isolated:true,drillReceiptId:'drill_receipt'}};assert.equal(operation,'verify_restore');return {dataIntact:controls.recoveryOK,holdsIntact:true,imageVerified:true,criticalOpenFindings:0,releaseSha:release.releaseSha,configDigest:release.configDigest,generation:b.generation??b.expectedGeneration,evidenceDigest:'c'.repeat(64)}};
 const build=()=>createIndependentSafetyAuthority({pool:independent,privateKey,identity,policy,delivery,recovery,approvedRelease:release,clock});
 let server=await serveSafetyAuthority({owner:build(),credential,port:0});
 const rawCall=async q=>{const res=await fetch('http://127.0.0.1:'+server.address.port+'/v1/liftd/safety/execute',{method:'POST',headers:{authorization:'Bearer '+credential,'content-type':'application/json'},body:JSON.stringify(q)});if(!res.ok)throw new AuthError('SAFETY_OWNER_DENIED',res.status);return res.json()};
 const owner=createSafetyOwner({publicKey,clock,call:async q=>{const v=await rawCall(q);if(q.operation==='deliver'&&controls.loseDelivery){controls.loseDelivery=false;throw new Error('lost acknowledgment after independent commit')}return v}});
 const evidenceKeys={v1:Buffer.alloc(32,11).toString('base64')};
 const makeOps=()=>createOperationalSafetyService({pool,authenticator:auth,owner,release,evidenceKeys,activeEvidenceKey:'v1',clock});
 let ops=makeOps();const store=createPostgresTripStore(pool);
 const safety=createSafetyService({pool,store,authenticator:auth,clock,onIncident:ops.onIncident,verifyOperator:ops.verifyOperator});
 const support=createSupportCaseService({pool,authenticator:auth,clock,onCase:ops.onCase,verifyOperator:ops.verifyOperator});
 const wrapped=ops.wrap(safety,support);
 let serial=0;const cmd=()=> 'r11_cmd_'+ ++serial;
 async function activeTrip(id,rider='rider_r11',driver='driver_r11'){
  const routeRef=id+'_route',r={subject:rider,role:'rider'},d={subject:driver,role:'driver'},o={subject:'operator',role:'dispatcher'};let t=createTrip({id,routeRef},r);
  await store.execute({actorId:rider,commandId:cmd(),tripId:id,action:'create',request:{id},guard:async()=>{}},async()=>t);
  for(const [action,who,extra] of [['assign',o,{driverId:driver,vehicleId:id+'_vehicle'}],['arrive',d,{}],['start',d,{}]]){const command={action,expectedRevision:t.revision,...extra};t=await store.execute({actorId:who.subject,commandId:cmd(),tripId:id,action,request:command,guard:async()=>{}},async old=>transitionTrip(old,command,who,{now:clock(),paused:false,admission:{tripId:id,driverId:driver,vehicleId:extra.vehicleId??old.vehicleId,routeRef,expiresAt:clock()+600,allowed:true}}))}
  return t
 }
 const restart=async()=>{await server.stop();server=await serveSafetyAuthority({owner:build(),credential,port:0});ops=makeOps();return ops};
 return {pool,independent,controls,clock,owner,auth,store,safety:wrapped.safety,support:wrapped.support,ops,cmd,activeTrip,restart,close:async()=>{await server.stop();await Promise.all([pool.end(),independent.end()])}}
};
test('R11 actual independent safety HTTP owner and PostgreSQL: five SAFE gates, duty escalation, acknowledgment, protected evidence, stop and restoration',async()=>{
 const f=await setup();const {pool,independent,controls,clock,cmd,safety,support}=f;let {ops}=f;
 try{
  const t=await f.activeTrip('r11_active'),tripId=t.id,other=await f.activeTrip('r11_foreign','rider_other','driver_other');
  controls.staffed=false;
  const report=await safety.report(token('rider_r11'),tripId,{commandId:'report1',category:'collision'}),inc=report.incidentId;
  assert.deepEqual(await safety.report(token('rider_r11'),tripId,{commandId:'report1',category:'collision'}),report);
  await assert.rejects(()=>safety.report(token('rider_other'),tripId,{commandId:'foreign_report',category:'collision'}));
  const c=await support.open(token('rider_r11'),'r11_support',{tripId,category:'lost_property',commandId:'support1'});assert.equal(c.status,'OPEN');
  assert.equal((await pool.query('SELECT count(*)::int AS n FROM liftd.safety_duty_queue WHERE trip_id=$1',[tripId])).rows[0].n,2);
  await assert.rejects(()=>ops.routeOnce());assert.equal(controls.providerDeliveries.length,0);
  controls.staffed=true;controls.deliveryDown=true;await assert.rejects(()=>ops.routeOnce());assert.equal(controls.providerDeliveries.length,0);
  controls.deliveryDown=false;controls.now+=4;await assert.rejects(()=>ops.routeOnce());assert.equal(controls.providerDeliveries.length,2);
  assert.equal((await pool.query('SELECT acknowledged_at FROM liftd.safety_duty_queue WHERE case_id=$1',[inc])).rows[0].acknowledged_at,null);
  ops=await f.restart();controls.now+=8;await ops.routeOnce();assert.equal(controls.providerDeliveries.length,2);
  assert.equal((await pool.query('SELECT count(*)::int AS n FROM liftd.safety_delivery_receipts WHERE case_id=$1',[inc])).rows[0].n,1);
  await assert.rejects(()=>ops.acknowledge(token('operator'),'incident',inc,{commandId:cmd()}));
  controls.now=1121;await ops.routeOnce();assert.ok(controls.providerDeliveries.some(x=>x.caseId===inc&&x.target==='backup'));
  controls.now=1241;await ops.routeOnce();assert.ok(controls.providerDeliveries.some(x=>x.caseId===inc&&x.target==='supervisor'));assert.ok(controls.alerts.some(x=>x.event==='ack_overdue'));
  const late=await ops.acknowledge(token('backup'),'incident',inc,{commandId:'ack_late'});assert.equal(late.state,'LATE_ACKNOWLEDGMENT');
  assert.deepEqual(await ops.acknowledge(token('backup'),'incident',inc,{commandId:'ack_late'}),late);
  await ops.acknowledge(token('supervisor'),'support','r11_support',{commandId:'ack_support'});
  const deliveries=controls.providerDeliveries.length;controls.now+=121;await ops.routeOnce();assert.equal(controls.providerDeliveries.length,deliveries);
  const evidence={evidenceId:'e1',text:'Private incident witness account, no external disclosure.'};
  const protectedEvidence=await ops.evidenceWrite(token('rider_r11'),tripId,inc,evidence);
  assert.deepEqual(await ops.evidenceWrite(token('rider_r11'),tripId,inc,evidence),protectedEvidence);
  await assert.rejects(()=>ops.evidenceWrite(token('rider_r11'),tripId,inc,{...evidence,text:'altered'}));
  await assert.rejects(()=>ops.evidenceWrite(token('rider_other'),other.id,inc,evidence));
  const row=(await pool.query('SELECT * FROM liftd.incident_evidence WHERE incident_id=$1',[inc])).rows[0];assert.notEqual(row.ciphertext.toString(),evidence.text);assert.equal(row.digest,sha(evidence.text));
  await assert.rejects(()=>pool.query('DELETE FROM liftd.incident_evidence WHERE incident_id=$1',[inc]),e=>e.code==='23514');
  const read={commandId:'evidence_read',evidenceId:'e1',approvalRef:'independent_read'};
  controls.selfApprove=true;await assert.rejects(()=>ops.evidenceRead(token('operator'),tripId,inc,read));controls.selfApprove=false;
  controls.revoked.add('approver');await assert.rejects(()=>ops.evidenceRead(token('operator'),tripId,inc,read));controls.revoked.delete('approver');
  assert.equal((await ops.evidenceRead(token('operator'),tripId,inc,read)).text,evidence.text);
  await assert.rejects(()=>ops.evidenceRead(token('operator'),tripId,inc,read),{code:'EVIDENCE_ACCESS_REPLAY'});
  const pause={commandId:'stop1',action:'pause',expectedGeneration:0,approvalRef:'pause_approved'};
  controls.deny=true;await assert.rejects(()=>ops.emergency(token('operator'),tripId,inc,pause));controls.deny=false;
  assert.equal((await ops.control()).state,'PAUSED');
  const stopped=await ops.emergency(token('operator'),tripId,inc,pause);assert.equal(stopped.state,'SUSPENDED');assert.equal(stopped.publicTrafficEnabled,false);
  assert.deepEqual(await ops.emergency(token('operator'),tripId,inc,pause),stopped);
  await assert.rejects(()=>assertSafetyRiskAllowed(pool),{code:'SERVICE_SUSPENDED'});
  const drill={commandId:'drill1',action:'drill',expectedGeneration:1,approvalRef:'drill_approved'};
  controls.recoveryAuthorized=false;await assert.rejects(()=>ops.emergency(token('operator'),tripId,inc,drill));assert.equal((await ops.control()).state,'SUSPENDED');controls.recoveryAuthorized=true;
  const done=await ops.emergency(token('operator'),tripId,inc,drill);assert.equal(done.remainsPaused,true);assert.equal(done.state,'SUSPENDED');assert.equal(controls.drills,1);
  const restore={commandId:'restore1',action:'restore',expectedGeneration:2,approvalRef:'restore_approved'};
  await assert.rejects(()=>ops.emergency(token('operator'),tripId,inc,restore),{code:'SAFETY_WORKERS_UNHEALTHY'});
  await assert.rejects(()=>ops.trackWorker('dispatch',async()=>{throw Error('fault')}));
  assert.ok(controls.alerts.some(x=>x.worker==='dispatch'&&x.event==='worker_failed'));
  for(const w of ['dispatch','notifications','reputation','safety'])await ops.trackWorker(w,async()=>({busy:false}));
  controls.recoveryOK=false;await assert.rejects(()=>ops.emergency(token('operator'),tripId,inc,restore));controls.recoveryOK=true;
  const resumed=await ops.emergency(token('operator'),tripId,inc,restore);assert.equal(resumed.state,'RESTORED_PAUSED');assert.equal(resumed.publicTrafficEnabled,false);await assertSafetyRiskAllowed(pool);
  const monitor=await ops.monitor(token('operator'),tripId);assert.equal(monitor.control.state,'RESTORED_PAUSED');assert.equal(monitor.cases.length,2);assert.ok(monitor.workers.every(x=>x.healthy));
  assert.equal((await safety.resolve(token('operator'),tripId,{commandId:cmd(),incidentId:inc,expectedRevision:t.revision,resolution:'safe_exit'})).state,'CANCELLED');
  for(let i=0;i<10;i++)await ops.flushAudit(20);
  assert.equal((await pool.query('SELECT count(*)::int AS n FROM liftd.safety_audit_queue WHERE receipt_id IS NULL')).rows[0].n,0);
  const audits=(await independent.query("SELECT binding FROM liftd_safety_owner.receipts WHERE operation='audit'")).rows.map(x=>x.binding.event);assert.ok(['SAFE-INCIDENT','SAFE-SUPPORT','SAFE-ESCALATION','SAFE-OPERATOR','SAFE-DRILL'].every(g=>audits.some(a=>a.gate===g)));
  assert.ok(!JSON.stringify(audits).includes(evidence.text));assert.ok(!JSON.stringify((await pool.query('SELECT result FROM liftd.safety_operations')).rows).includes(evidence.text));
  await assert.rejects(()=>independent.query("DELETE FROM liftd_safety_owner.receipts WHERE operation='audit'"),e=>e.code==='23514');
 }finally{await f.close()}
});
test('R11 actual PostgreSQL fraud holds: independent operator, appeal deadline, dispatch/payment/review and downstream publication',async()=>{
 // Fresh app and owner tables are shared only with this file; the owner schema
 // already exists from the preceding serial test and is cleared by CI per file.
 const pool=createDatabasePool({connectionString:process.env.LIFTD_DATABASE_URL});let now=100;
 try{
  const pairs=[...generateRoots(),...generateRoots()],controls={now,quotes:true,pay:true,encryptionKey:Buffer.alloc(32,12).toString('base64')},app=paymentFixture(pool,pairs,controls),tripId='r11_fraud_trip',driver='driver_fraud';
  await app.create(tripId);await app.online(driver,'vehicle_'+driver);
  const auth={authorize:async(t,{action,resource})=>{const subject=t,role=subject==='rider_fare'?'rider':subject===driver?'driver':'operator';return {subject,accountId:subject+'_account',role,action,resource,sessionId:'session_'+subject,deviceId:'device_'+subject,recoveryEpoch:0,expiresAt:999999}}};
  // Independent signed owner tests above exercise the real proof consumer; this
  // targeted consumer test controls approval decisions to exercise all hold paths.
  let allowed=true;
  const verifyOperator=async(p,action,scope,command,excluded,second)=>{if(!allowed||excluded.includes(p.subject)||excluded.includes(p.accountId))throw new AuthError('SAFETY_OPERATOR_DENIED',403);return {approvalId:second?'approval_'+safetyDigest({actor:p.subject,action,scope,command}):null,approver:second?'independent_approver':null}};
  const fraud=createFraudService({pool,authenticator:auth,verifyOperator,clock:()=>controls.now}),caseId='r11_fraud_case';
  const report=await fraud.report('rider_fare',caseId,{tripId,commandId:'report_fraud',category:'economic_replay',evidenceDigest:'a'.repeat(64)});assert.equal(report.status,'OPEN');
  allowed=false;await assert.rejects(()=>fraud.hold('holder',caseId,{commandId:'hold_denied',expectedRevision:0,holdSeconds:60}));allowed=true;
  const held=await fraud.hold('holder',caseId,{commandId:'hold1',expectedRevision:0,holdSeconds:60});assert.equal(held.holdUntil,160);
  await assert.rejects(()=>app.prepareIntent(tripId),{code:'FRAUD_REVIEW_HOLD'});
  await assert.rejects(()=>app.transition('operator','operator_pay',tripId,'match',0),{code:'FRAUD_REVIEW_HOLD'});
  await assert.rejects(()=>fraud.release('holder',caseId,{commandId:'self_release',expectedRevision:1}),{code:'SAFETY_OPERATOR_DENIED'});
  const released=await fraud.release('reviewer',caseId,{commandId:'release1',expectedRevision:1});assert.equal(released.status,'CLEARED');
  const i=await app.prepareIntent(tripId);await app.authorize(tripId,i);await app.transition('operator','operator_pay',tripId,'match',0);
  const c2='r11_fraud_assigned';await fraud.report('rider_fare',c2,{tripId,commandId:'report2',category:'fabricated_trip',evidenceDigest:'b'.repeat(64)});
  await fraud.hold('holder',c2,{commandId:'hold2',expectedRevision:0,holdSeconds:60});
  await assert.rejects(()=>app.driverOfferService.respondOffer(app.token('driver',driver,tripId),driver,tripId,{tripId,offerId:tripId,expectedRevision:1,decision:'accept',commandId:app.cid()}),{code:'FRAUD_REVIEW_HOLD'});
  await assert.rejects(()=>app.transition('driver',driver,tripId,'arrive',1),{code:'FRAUD_REVIEW_HOLD'});
  await fraud.appeal(driver,c2,{commandId:'appeal2',expectedRevision:1});
  await assert.rejects(()=>fraud.close('reviewer',c2,{commandId:'premature_close',expectedRevision:2}),{code:'FRAUD_TRANSITION_DENIED'});
  controls.now=110;const renewed=await fraud.hold('reviewer',c2,{commandId:'renew2',expectedRevision:2,holdSeconds:300});assert.equal(renewed.holdUntil,160);
  await fraud.release('holder',c2,{commandId:'release2',expectedRevision:3});
  await app.transition('driver',driver,tripId,'arrive',1);
  const c3='r11_fraud_start';await fraud.report('rider_fare',c3,{tripId,commandId:'report3',category:'account_misuse',evidenceDigest:'c'.repeat(64)});
  await fraud.hold('holder',c3,{commandId:'hold3',expectedRevision:0,holdSeconds:60});
  await assert.rejects(()=>app.transition('driver',driver,tripId,'start',2),{code:'FRAUD_REVIEW_HOLD'});
  await fraud.appeal(driver,c3,{commandId:'appeal3',expectedRevision:1});controls.now=170;await enforceFraudHold(pool,tripId,170);
  await assert.rejects(()=>fraud.hold('reviewer',c3,{commandId:'late_extend',expectedRevision:2,holdSeconds:300}),{code:'FRAUD_HOLD_EXPIRED'});
  await app.transition('driver',driver,tripId,'start',2);controls.now=200;await app.transition('driver',driver,tripId,'complete',3);
  const reviews=createReviewService({pool,authenticator:auth,clock:()=>controls.now});
  const c4='r11_fraud_review';await fraud.report('rider_fare',c4,{tripId,commandId:'report4',category:'coordinated_reviews',evidenceDigest:'d'.repeat(64)});await fraud.hold('holder',c4,{commandId:'hold4',expectedRevision:0,holdSeconds:60});
  await assert.rejects(()=>reviews.submit('rider_fare','r11_review',{tripId,commandId:'review1',rating:5}),{code:'FRAUD_REVIEW_HOLD'});
  await fraud.release('reviewer',c4,{commandId:'release4',expectedRevision:1});await reviews.submit('rider_fare','r11_review',{tripId,commandId:'review1',rating:5});await reviews.approve('reviewer','r11_review',{commandId:'review_approve',expectedRevision:0});
  const c5='r11_fraud_downstream';await fraud.report('rider_fare',c5,{tripId,commandId:'report5',category:'coordinated_reviews',evidenceDigest:'e'.repeat(64)});await fraud.hold('holder',c5,{commandId:'hold5',expectedRevision:0,holdSeconds:60});
  const credential='a'.repeat(43),callback=createReputationCallback({pool,credential,clock:()=>controls.now}),request=()=>new Request('https://liftd.example/v1/rideshare/internal/reputation/snapshot',{method:'POST',headers:{authorization:'Bearer '+credential,'content-type':'application/json'},body:JSON.stringify({reviewId:'r11_review',sourceRevision:1})});
  assert.equal((await callback(request())).status,403);
  let calls=0;const outbox=createReputationOutbox({pool,clock:()=>controls.now,owner:{sync:async()=>{calls++;throw Error('should not publish held review')}}});await outbox.enqueue(pool,{review_id:'r11_review',revision:1});await outbox.runOnce();assert.equal(calls,0);
  await fraud.release('reviewer',c5,{commandId:'release5',expectedRevision:1});assert.equal((await callback(request())).status,200);
  assert.equal((await reviews.reputation('rider_fare',tripId,'driver',driver)).approvedCount,1);
 }finally{await pool.end()}
});
