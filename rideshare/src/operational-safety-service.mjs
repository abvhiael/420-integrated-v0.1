import {randomBytes,createCipheriv,createDecipheriv,createHash} from 'node:crypto';
import {AuthError,record,samePrincipal,bearerPattern} from './auth.mjs';
import {canonical} from './canonical.mjs';
import {checkSchema} from './schema.mjs';
import {createSafeGateCoordinator} from './safe-gates-execution.mjs';
import {validateDutyCoverage,assessEscalation,authorizeEmergencyOperation} from './operational-safety.mjs';
import {operatorBinding,requireSafetyDecision,safetyDigest} from './safety-owner.mjs';
const id=x=>typeof x==='string'&&/^[A-Za-z0-9_-]{1,128}$/.test(x);
const int=x=>Number.isSafeInteger(x)&&x>=0;
const sha=x=>typeof x==='string'&&/^[a-f0-9]{64}$/.test(x);
const fail=(code='SAFETY_OPERATIONS_UNAVAILABLE',status=503)=>{throw new AuthError(code,status)};
const kinds=new Set(['incident','support']);
const hashBytes=b=>createHash('sha256').update(b).digest('hex');
const riskWorkers=['dispatch','notifications','reputation','safety'];
const deny=async()=>fail('SAFE_ADAPTER_UNAVAILABLE');
export function createOperationalSafetyService({pool,authenticator,owner,release,evidenceKeys,activeEvidenceKey,clock=()=>Math.floor(Date.now()/1000),ackLimitSeconds=120,workerFreshSeconds=120}){
 if(!pool?.connect||!authenticator?.authorize||!owner?.request||!['production','testnet'].includes(release?.environment)||!/^[a-f0-9]{40}$/.test(release.releaseSha)||!sha(release.configDigest)||!Number.isSafeInteger(ackLimitSeconds)||ackLimitSeconds<30||ackLimitSeconds>3600||!Number.isSafeInteger(workerFreshSeconds)||workerFreshSeconds<30||workerFreshSeconds>300)fail();
 const keys=new Map(Object.entries(evidenceKeys??{}).map(([k,v])=>{if(!id(k)||typeof v!=='string')fail();const b=Buffer.from(v,'base64');if(b.length!==32||b.toString('base64')!==v)fail();return [k,b]}));
 if(!keys.has(activeEvidenceKey))fail();
 const now=()=>{const n=clock();if(!int(n))fail('CLOCK_UNAVAILABLE');return n};
 const tx=async fn=>{const c=await pool.connect();try{await c.query('BEGIN');await c.query("SET LOCAL lock_timeout='3s'");await c.query("SET LOCAL statement_timeout='10s'");await checkSchema(c);const out=await fn(c);await c.query('COMMIT');return out}catch(e){await c.query('ROLLBACK').catch(()=>{});if(e instanceof AuthError)throw e;if(e?.code==='23505')fail('SAFETY_COMMAND_CONFLICT',409);if(typeof e?.code==='string'&&/^SAFE(?:TY)?_[A-Z_]+$/.test(e.code))fail(e.code,403);fail()}finally{c.release()}};
 const control=async c=>{const row=(await c.query('SELECT * FROM liftd.safety_control WHERE singleton=true')).rows[0];if(!row||!int(Number(row.generation))||!['PAUSED','SUSPENDED','RESTORED_PAUSED'].includes(row.state))fail();return {state:row.state,generation:Number(row.generation),changedAt:Number(row.changed_at),publicTrafficEnabled:false}};
 const permit=async(token,tripId,action,prior)=>{if(!id(tripId))fail('INVALID_TRIP',400);const p=await authenticator.authorize(token,{action,resource:'trip:'+tripId});if(!p||!id(p.subject)||!id(p.accountId)||!int(p.expiresAt)||p.expiresAt<=now()||prior&&!samePrincipal(p,prior))fail('SAFETY_SCOPE_DENIED',403);return p};
 const trip=async(c,tripId)=>{const row=(await c.query('SELECT snapshot FROM liftd.trips WHERE trip_id=$1',[tripId])).rows[0]?.snapshot;if(!row||row.id!==tripId)fail('TRIP_UNAVAILABLE',404);return row};
 const excluded=t=>[t.riderId,t.driverId].filter(id);
 const verifyOperator=(p,action,scope,command,exclude=[],second=false)=>requireSafetyDecision(owner,operatorBinding(p,action,scope,command,release),{clock:now,expiresAt:p.expiresAt,second,excluded:exclude.filter(id)});
 const audit=async(c,event)=>{const eventId=safetyDigest(event);await c.query('INSERT INTO liftd.safety_audit_queue(event_id,event,next_attempt) VALUES($1,$2,$3) ON CONFLICT DO NOTHING',[eventId,event,now()]);return eventId};
 const enqueue=async(c,kind,source)=>{
  const caseId=kind==='incident'?source.incidentId:source.caseId,severity=kind==='incident'?(['medical','collision','threat'].includes(source.category)?'critical':'high'):source.category==='incident'?'high':'routine';
  await c.query('INSERT INTO liftd.safety_duty_queue(kind,case_id,trip_id,created_at,severity,next_attempt) VALUES($1,$2,$3,$4,$5,$4) ON CONFLICT DO NOTHING',[kind,caseId,source.tripId,source.createdAt,severity]);
  await audit(c,{gate:kind==='incident'?'SAFE-INCIDENT':'SAFE-SUPPORT',action:'accepted',kind,caseId,tripId:source.tripId,at:source.createdAt});
 };
 async function roster(){const p=await owner.request('roster',{release});record(p,['primary','backup','supervisor','coverageStart','coverageEnd']);return {...p,...validateDutyCoverage(p,now())}}
 const projection=row=>({kind:row.kind,caseId:row.case_id,tripId:row.trip_id,severity:row.severity,createdAt:Number(row.created_at),ownerAssigned:!!row.owner_id,acknowledgedAt:row.acknowledged_at===null?null:Number(row.acknowledged_at),state:row.acknowledged_at===null?'PENDING':'ACKNOWLEDGED'});
 const queueRow=async(c,kind,caseId,lock=false)=>{if(!kinds.has(kind)||!id(caseId))fail('INVALID_CASE',400);const row=(await c.query('SELECT * FROM liftd.safety_duty_queue WHERE kind=$1 AND case_id=$2'+(lock?' FOR UPDATE':''),[kind,caseId])).rows[0];if(!row)fail('SAFETY_CASE_UNAVAILABLE',404);return row};
 const freshDecision=async(p,action,tripId,command,t,first,second)=>{const v=await verifyOperator(p,action,tripId,command,excluded(t),second);if(first&&(v.approvalId!==first.approvalId||v.approver!==first.approver||v.approverAccountId!==first.approverAccountId))fail('SAFETY_APPROVAL_CHANGED',403);return v};
 const consume=async(c,p,action,command,approval,result)=>{await c.query('INSERT INTO liftd.safety_operations(command_id,actor_id,binding_hash,approval_id,action,result,recorded_at) VALUES($1,$2,$3,$4,$5,$6,$7)',['safe_'+safetyDigest({actor:p.subject,commandId:command.commandId}),p.subject,safetyDigest({action,command}),approval?.approvalId??null,action,result,now()]);return result};
 const prior=async(c,p,action,command)=>{const row=(await c.query('SELECT * FROM liftd.safety_operations WHERE command_id=$1',['safe_'+safetyDigest({actor:p.subject,commandId:command.commandId})])).rows[0];if(row&&(row.actor_id!==p.subject||row.action!==action||row.binding_hash!==safetyDigest({action,command})))fail('SAFETY_COMMAND_CONFLICT',409);return row?.result};
 const guardIdempotency=async(c,p,command)=>c.query('SELECT pg_advisory_xact_lock(hashtextextended($1,0))',['liftd:safety-operation:'+p.subject+':'+command.commandId]);
 const auditAdapter={append:entry=>audit(pool,entry)};
 const defaultAdapters={safety:{report:deny,read:deny},support:{open:deny,read:deny},identity:{verify:deny,verifySecondApprover:deny},escalation:{deliver:deny,receipt:deny},audit:auditAdapter,recovery:{pause:deny,drill:deny,verifyRestore:deny},roster:{current:roster},clock:now};
 function gate(overrides){return createSafeGateCoordinator({...defaultAdapters,...overrides})}
 function wrap(safety,support){
  const identity={verify:async({token,action,subjectId})=>{const p=await permit(token,subjectId,action);return {...p,subjectId}},verifySecondApprover:deny};
  return {safety:Object.freeze({...safety,async report(token,tripId,input){
    record(input,['commandId','category']);let result;
    await gate({identity,safety:{...safety,report:async(...args)=>{result=await safety.report(...args);return result}}}).incident({token,tripId,...input});return result;
   }}),support:Object.freeze({...support,async open(token,caseId,input){
    record(input,['tripId','category','commandId']);let result;
    await gate({identity,support:{...support,open:async(t,tripId,b)=>{result=await support.open(t,caseId,{tripId,...b});return result}}}).supportCase({token,tripId:input.tripId,category:input.category,request:{commandId:input.commandId}});return result;
   }})};
 }
 async function deliver(row,duty){
  if(row.acknowledged_at!==null)return;
  const decision=assessEscalation({...duty,createdAt:Number(row.created_at),acknowledgedAt:null,acknowledgedBy:null,ackLimitSeconds},now()),target=decision.route;
  if(!id(target))fail('SAFETY_DUTY_UNSTAFFED');
  const stage=target===duty.primary?0:target===duty.backup?1:2;
  const deliveryKey=safetyDigest({kind:row.kind,caseId:row.case_id,target,stage});
  const binding={release,kind:row.kind,caseId:row.case_id,target,stage,severity:row.severity,deliveryKey};
  let receipt=(await pool.query('SELECT * FROM liftd.safety_delivery_receipts WHERE delivery_key=$1',[deliveryKey])).rows[0];
  let gateAudit=null;
  if(!receipt){
   const worker=await owner.request('worker_authorize',{release,kind:row.kind,caseId:row.case_id});
   if(worker.revoked!==false||!id(worker.subject)||worker.action!=='safety.escalate'||worker.subjectId!==row.case_id||!int(worker.expiresAt)||worker.expiresAt<=now()||worker.expiresAt>now()+300)fail('SAFETY_WORKER_DENIED',403);
   const result=await gate({identity:{verify:async()=>worker,verifySecondApprover:deny},roster:{current:async()=>duty},audit:{append:async entry=>{gateAudit=entry}},escalation:{receipt:deny,deliver:async q=>{
    if(q.caseId!==row.case_id||q.target!==target)fail('SAFETY_DUTY_CHANGED');
    const v=await owner.request('deliver',binding);record(v,['deliveryKey','receiptId','target','delivered']);
    if(v.deliveryKey!==deliveryKey||v.target!==target||!id(v.receiptId)||v.delivered!==true)fail('SAFE_DELIVERY_UNCONFIRMED');return v
   }}}).routeEscalation({token:'internal_worker',caseId:row.case_id,createdAt:Number(row.created_at),ackLimitSeconds});
   if(!id(result.receiptId)||!gateAudit)fail('SAFE_DELIVERY_UNCONFIRMED');receipt={receipt_id:result.receiptId};
  }
  return tx(async c=>{
   const current=await queueRow(c,row.kind,row.case_id,true);if(current.acknowledged_at!==null||current.lease_id!==row.lease_id)return;
   await c.query('INSERT INTO liftd.safety_delivery_receipts(kind,case_id,delivery_key,target,receipt_id,delivered_at) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(delivery_key) DO NOTHING',[row.kind,row.case_id,deliveryKey,target,receipt.receipt_id,now()]);
   await c.query('UPDATE liftd.safety_duty_queue SET owner_id=$3,next_attempt=$4,lease_id=NULL,lease_until=NULL,attempts=0 WHERE kind=$1 AND case_id=$2',[row.kind,row.case_id,target,stage<2?Math.max(now()+1,Number(row.created_at)+(stage+1)*ackLimitSeconds):now()+ackLimitSeconds]);
   if(gateAudit)await audit(c,gateAudit);
   await audit(c,{gate:'SAFE-ESCALATION',action:'delivery',kind:row.kind,caseId:row.case_id,deliveryKey,receiptId:receipt.receipt_id,target,stage});
  });
 }
 async function claim(){return tx(async c=>{const row=(await c.query("SELECT * FROM liftd.safety_duty_queue WHERE acknowledged_at IS NULL AND next_attempt<=$1 AND (lease_until IS NULL OR lease_until<=$1) ORDER BY CASE severity WHEN 'critical' THEN 0 WHEN 'high' THEN 1 ELSE 2 END,next_attempt,case_id LIMIT 1 FOR UPDATE SKIP LOCKED",[now()])).rows[0];if(!row)return null;const lease=randomBytes(24).toString('base64url');await c.query('UPDATE liftd.safety_duty_queue SET lease_id=$3,lease_until=$4 WHERE kind=$1 AND case_id=$2',[row.kind,row.case_id,lease,now()+60]);return {...row,lease_id:lease}})}
 async function routeOnce(limit=10){if(!int(limit)||limit<1||limit>25)fail();const duty=await roster();let processed=0,failed=0;
  for(let i=0;i<limit;i++){const row=await claim();if(!row)break;try{await deliver(row,duty)}catch{failed++;await pool.query('UPDATE liftd.safety_duty_queue SET lease_id=NULL,lease_until=NULL,attempts=attempts+1,next_attempt=$4 WHERE kind=$1 AND case_id=$2 AND lease_id=$3',[row.kind,row.case_id,row.lease_id,now()+Math.min(ackLimitSeconds,2**Math.min(10,Number(row.attempts)+1))])}processed++}
  // A provider receipt never counts as human acknowledgment.
  const overdue=(await pool.query('SELECT count(*)::int AS n FROM liftd.safety_duty_queue WHERE acknowledged_at IS NULL AND created_at<=$1',[now()-2*ackLimitSeconds])).rows[0].n;
  if(overdue>0||failed)await sendAlert({release,worker:'safety',event:failed?'delivery_failure':'ack_overdue',count:failed||overdue,key:safetyDigest({worker:'safety',window:Math.floor(now()/ackLimitSeconds),event:failed?'delivery_failure':'ack_overdue'})});
  if(failed)fail('SAFETY_ESCALATION_INCOMPLETE');return {processed,overdue};
 }
 async function flushAudit(limit=10){const rows=(await pool.query('SELECT * FROM liftd.safety_audit_queue WHERE receipt_id IS NULL AND next_attempt<=$1 ORDER BY next_attempt,event_id LIMIT $2',[now(),limit])).rows;
  for(const row of rows){try{const p=await owner.request('audit',{release,eventId:row.event_id,event:row.event});record(p,['eventId','receiptId','accepted']);if(p.eventId!==row.event_id||!id(p.receiptId)||p.accepted!==true)fail();await pool.query('UPDATE liftd.safety_audit_queue SET receipt_id=$2 WHERE event_id=$1 AND receipt_id IS NULL',[row.event_id,p.receiptId])}catch{await pool.query('UPDATE liftd.safety_audit_queue SET attempts=attempts+1,next_attempt=$2 WHERE event_id=$1 AND receipt_id IS NULL',[row.event_id,now()+Math.min(3600,2**Math.min(12,Number(row.attempts)+1))]);fail('SAFETY_AUDIT_UNAVAILABLE')}}
 }
 async function sendAlert(binding){const v=await owner.request('worker_alert',binding);record(v,['key','receiptId','accepted']);if(v.key!==binding.key||!id(v.receiptId)||v.accepted!==true)fail('SAFETY_ALERT_UNCONFIRMED');return v}
 async function trackWorker(worker,work){
  if(!riskWorkers.includes(worker))fail();
  try{const value=await work();if(value?.busy||value?.failed>0)fail('WORKER_INCOMPLETE');await pool.query("INSERT INTO liftd.safety_worker_status(worker,healthy,failures,observed_at,generation) VALUES($1,true,0,$2,0) ON CONFLICT(worker) DO UPDATE SET healthy=true,observed_at=$2,failures=0",[worker,now()]);return value}
  catch(e){let generation=null;try{const q=await pool.query("INSERT INTO liftd.safety_worker_status(worker,healthy,failures,observed_at,generation) VALUES($1,false,1,$2,1) ON CONFLICT(worker) DO UPDATE SET healthy=false,failures=liftd.safety_worker_status.failures+1,observed_at=$2,generation=liftd.safety_worker_status.generation+CASE WHEN liftd.safety_worker_status.healthy THEN 1 ELSE 0 END RETURNING generation",[worker,now()]);generation=Number(q.rows[0].generation)}catch{}
   // Independent alert path remains usable if application PostgreSQL is down.
   try{const key=safetyDigest({worker,generation,window:Math.floor(now()/60)});await sendAlert({release,worker,event:'worker_failed',key,count:1})}catch{}
   fail('SAFETY_WORKER_INCOMPLETE');
  }
 }
 async function acknowledge(token,kind,caseId,input){record(input,['commandId']);if(!id(input.commandId))fail('INVALID_REQUEST',400);
  return tx(async c=>{const row=await queueRow(c,kind,caseId,true),action=kind==='incident'?'safety.read':'support.read',p=await permit(token,row.trip_id,action),t=await trip(c,row.trip_id),cmd={kind,caseId,...input};
   const proof=await freshDecision(p,'safety.ack',row.trip_id,cmd,t,null,false);await guardIdempotency(c,p,cmd);const old=await prior(c,p,'safety.ack',cmd);if(old)return old;
   if(row.acknowledged_at!==null)fail('SAFETY_ALREADY_ACKNOWLEDGED',409);
   const duty=await roster();if(![duty.primary,duty.backup,duty.supervisor].includes(p.subject)||!(await c.query('SELECT 1 FROM liftd.safety_delivery_receipts WHERE kind=$1 AND case_id=$2 AND target=$3',[kind,caseId,p.subject])).rowCount)fail('SAFETY_ACK_DENIED',403);
   const at=now();assessEscalation({...duty,createdAt:Number(row.created_at),acknowledgedAt:at,acknowledgedBy:p.subject,ackLimitSeconds},at);
   await permit(token,row.trip_id,action,p);await freshDecision(p,'safety.ack',row.trip_id,cmd,t,proof,false);
   await c.query('UPDATE liftd.safety_duty_queue SET owner_id=$3,acknowledged_by=$3,acknowledged_at=$4,lease_id=NULL,lease_until=NULL WHERE kind=$1 AND case_id=$2',[kind,caseId,p.subject,at]);
   await audit(c,{gate:'SAFE-ESCALATION',action:'acknowledged',kind,caseId,actor:p.subject,at});
   return consume(c,p,'safety.ack',cmd,null,{kind,caseId,acknowledgedAt:at,state:at-Number(row.created_at)<=ackLimitSeconds?'ACKNOWLEDGED':'LATE_ACKNOWLEDGMENT'});
  })
 }
 async function monitor(token,tripId){const p=await permit(token,tripId,'operator.monitor'),t=await trip(pool,tripId);await verifyOperator(p,'operator.monitor',tripId,{tripId},excluded(t));
  const [state,rows,workers]=await Promise.all([control(pool),pool.query('SELECT * FROM liftd.safety_duty_queue WHERE trip_id=$1 ORDER BY created_at LIMIT 100',[tripId]),pool.query('SELECT worker,healthy,failures,observed_at FROM liftd.safety_worker_status ORDER BY worker')]);
  await permit(token,tripId,'operator.monitor',p);return {tripId,control:state,cases:rows.rows.map(projection),workers:workers.rows.map(w=>({worker:w.worker,healthy:w.healthy&&now()-Number(w.observed_at)<=workerFreshSeconds,failures:w.failures}))}
 }
 async function emergency(token,tripId,incidentId,input){
  record(input,['commandId','action','expectedGeneration','approvalRef']);if(!id(input.commandId)||!id(input.approvalRef)||!int(input.expectedGeneration)||!['pause','restore','drill'].includes(input.action))fail('INVALID_REQUEST',400);
  const cmd={tripId,incidentId,...input},permission='safety.resolve',p=await permit(token,tripId,permission),t=await trip(pool,tripId),row=await queueRow(pool,'incident',incidentId);
  if(row.trip_id!==tripId)fail('SAFETY_SCOPE_DENIED',403);
  const action='safety.'+input.action;
  const proof=await freshDecision(p,action,tripId,cmd,t,null,true);
  const identity={verify:async()=>({...p,role:'emergency_operator',action:input.action==='drill'?'safety.drill':'safety.emergency',subjectId:incidentId,revoked:false,expiresAt:proof.expiresAt}),verifySecondApprover:async()=>({subject:proof.approver,expiresAt:proof.expiresAt,revoked:false})};
  let pausedResult;
  async function pause(){pausedResult=await tx(async c=>{await guardIdempotency(c,p,cmd);const old=await prior(c,p,action,cmd);if(old)return old;await c.query("SELECT pg_advisory_xact_lock(hashtextextended('liftd:safety-control',0))");const state=await control(c);if(state.generation!==input.expectedGeneration)fail('SAFETY_STALE_GENERATION',409);await permit(token,tripId,permission,p);await freshDecision(p,action,tripId,cmd,t,proof,true);await c.query("UPDATE liftd.safety_control SET state='SUSPENDED',generation=generation+1,changed_at=$1 WHERE singleton=true",[now()]);const result=await control(c);await audit(c,{gate:'SAFE-OPERATOR',action,incidentId,actor:p.subject,approver:proof.approver,generation:result.generation});return consume(c,p,action,cmd,proof,result)});return pausedResult}
  if(input.action==='pause'){await gate({identity,recovery:{pause,drill:deny,verifyRestore:deny}}).emergencyAction({token,approvalToken:input.approvalRef,incidentId,action:'pause'});return pausedResult}
  if(input.action==='drill'){
   if(release.environment!=='testnet')fail('SAFE_DRILL_UNAUTHORIZED',403);
   const plan={environment:'isolated_testnet',livePassengers:false,emergencyServicesContact:false,releaseId:release.releaseSha};
   const binding={release,incidentId,commandId:input.commandId,approvalId:proof.approvalId,expectedGeneration:input.expectedGeneration+1,plan};
   const result=await gate({identity,recovery:{pause,drill:async()=>{const state=await control(pool);if(state.state!=='SUSPENDED'||state.generation!==binding.expectedGeneration)fail('SAFE_DRILL_UNAUTHORIZED',403);const r=await owner.request('drill',binding);if(r.executed!==true||r.isolated!==true||!id(r.drillReceiptId))fail('SAFE_DRILL_UNVERIFIED');return r},verifyRestore:async()=>{const state=await control(pool);if(state.state!=='SUSPENDED'||state.generation!==binding.expectedGeneration)fail('SAFE_DRILL_UNVERIFIED');const r=await owner.request('verify_restore',binding);if(r.dataIntact!==true||r.holdsIntact!==true||r.imageVerified!==true||r.criticalOpenFindings!==0||r.releaseSha!==release.releaseSha||r.configDigest!==release.configDigest||r.generation!==state.generation||!sha(r.evidenceDigest))fail('SAFE_RECOVERY_UNVERIFIED');return r}}}).runDrill({token,approvalToken:input.approvalRef,drillId:incidentId,plan});return {...result,...await control(pool)};
  }
  return tx(async c=>{await guardIdempotency(c,p,cmd);const old=await prior(c,p,action,cmd);if(old)return old;await c.query("SELECT pg_advisory_xact_lock(hashtextextended('liftd:safety-control',0))");const state=await control(c);if(state.state!=='SUSPENDED'||state.generation!==input.expectedGeneration)fail('SAFETY_STALE_GENERATION',409);
   const coverage=await roster(),r=await owner.request('verify_restore',{release,incidentId,generation:state.generation,approvalId:proof.approvalId});
   if(r.dataIntact!==true||r.holdsIntact!==true||r.imageVerified!==true||r.criticalOpenFindings!==0||r.releaseSha!==release.releaseSha||r.configDigest!==release.configDigest||r.generation!==state.generation||!sha(r.evidenceDigest)||coverage.coverageEnd<=now())fail('SAFE_RECOVERY_UNVERIFIED');
   if((await c.query("SELECT 1 FROM liftd.safety_duty_queue WHERE severity='critical' AND acknowledged_at IS NULL LIMIT 1")).rowCount)fail('SAFETY_CRITICAL_UNACKNOWLEDGED',409);
   const workers=(await c.query('SELECT * FROM liftd.safety_worker_status')).rows;
   if(riskWorkers.some(name=>!workers.some(w=>w.worker===name&&w.healthy===true&&now()-Number(w.observed_at)<=workerFreshSeconds&&Number(w.observed_at)<=now())))fail('SAFETY_WORKERS_UNHEALTHY',409);
   await permit(token,tripId,permission,p);await freshDecision(p,action,tripId,cmd,t,proof,true);
   await c.query("UPDATE liftd.safety_control SET state='RESTORED_PAUSED',generation=generation+1,changed_at=$1 WHERE singleton=true",[now()]);
   const result=await control(c);await audit(c,{gate:'SAFE-DRILL',action:'controlled_restore',incidentId,actor:p.subject,approver:proof.approver,evidenceDigest:r.evidenceDigest,generation:result.generation});return consume(c,p,action,cmd,proof,result)
  })
 }
 const evidenceBinding=(incidentId,evidenceId,actor,keyId,digest)=>Buffer.from(canonical({incidentId,evidenceId,actor,keyId,digest}));
 async function evidenceWrite(token,tripId,incidentId,input){record(input,['evidenceId','text']);if(!id(input.evidenceId)||typeof input.text!=='string'||!input.text||Buffer.byteLength(input.text)>4096)fail('INVALID_EVIDENCE',400);
  return tx(async c=>{const row=await queueRow(c,'incident',incidentId),t=await trip(c,tripId),p=await permit(token,tripId,'safety.report');
   if(row.trip_id!==tripId||!(p.role==='rider'&&p.subject===t.riderId||p.role==='driver'&&p.subject===t.driverId))fail('SAFETY_SCOPE_DENIED',403);
   const digest=hashBytes(Buffer.from(input.text)),iv=randomBytes(12),cipher=createCipheriv('aes-256-gcm',keys.get(activeEvidenceKey),iv);cipher.setAAD(evidenceBinding(incidentId,input.evidenceId,p.subject,activeEvidenceKey,digest));const ciphertext=Buffer.concat([cipher.update(input.text,'utf8'),cipher.final()]);
   const prior=(await c.query('SELECT actor_id,digest FROM liftd.incident_evidence WHERE incident_id=$1 AND evidence_id=$2',[incidentId,input.evidenceId])).rows[0];if(prior){if(prior.actor_id!==p.subject||prior.digest!==digest)fail('EVIDENCE_CONFLICT',409);return {evidenceId:input.evidenceId,digest,protected:true}}
   await permit(token,tripId,'safety.report',p);await c.query('INSERT INTO liftd.incident_evidence(incident_id,evidence_id,actor_id,digest,key_id,iv,ciphertext,tag,created_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)',[incidentId,input.evidenceId,p.subject,digest,activeEvidenceKey,iv,ciphertext,cipher.getAuthTag(),now()]);
   await audit(c,{gate:'SAFE-INCIDENT',action:'evidence_protected',incidentId,evidenceId:input.evidenceId,digest});return {evidenceId:input.evidenceId,digest,protected:true}
  })
 }
 async function evidenceRead(token,tripId,incidentId,input){record(input,['commandId','evidenceId','approvalRef']);if(![input.commandId,input.evidenceId,input.approvalRef].every(id))fail('INVALID_EVIDENCE',400);
  const cmd={tripId,incidentId,...input};return tx(async c=>{const row=await queueRow(c,'incident',incidentId),t=await trip(c,tripId),p=await permit(token,tripId,'safety.read');if(row.trip_id!==tripId)fail('SAFETY_SCOPE_DENIED',403);const proof=await freshDecision(p,'safety.read_incident_evidence',tripId,cmd,t,null,true);
   await guardIdempotency(c,p,cmd);if(await prior(c,p,'safety.read_incident_evidence',cmd))fail('EVIDENCE_ACCESS_REPLAY',409);
   const e=(await c.query('SELECT * FROM liftd.incident_evidence WHERE incident_id=$1 AND evidence_id=$2',[incidentId,input.evidenceId])).rows[0];if(!e||!keys.has(e.key_id))fail('EVIDENCE_UNAVAILABLE',404);
   authorizeEmergencyOperation({actor:p.subject,approver:proof.approver,role:'emergency_operator',action:'read_incident_evidence',expiresAt:proof.expiresAt,revoked:false,incidentId},now());
   const decipher=createDecipheriv('aes-256-gcm',keys.get(e.key_id),e.iv);decipher.setAAD(evidenceBinding(incidentId,e.evidence_id,e.actor_id,e.key_id,e.digest));decipher.setAuthTag(e.tag);const bytes=Buffer.concat([decipher.update(e.ciphertext),decipher.final()]);if(hashBytes(bytes)!==e.digest)fail('EVIDENCE_INTEGRITY_FAILED');
   await permit(token,tripId,'safety.read',p);await freshDecision(p,'safety.read_incident_evidence',tripId,cmd,t,proof,true);
   await audit(c,{gate:'SAFE-OPERATOR',action:'evidence_access',incidentId,evidenceId:e.evidence_id,actor:p.subject,approver:proof.approver,digest:e.digest});
   await consume(c,p,'safety.read_incident_evidence',cmd,proof,{evidenceId:e.evidence_id,digest:e.digest});
   return {evidenceId:e.evidence_id,digest:e.digest,text:new TextDecoder('utf8',{fatal:true}).decode(bytes)}
  })
 }
 async function handle(request){
  const reply=(status,v)=>Response.json(v,{status,headers:{'cache-control':'no-store','x-content-type-options':'nosniff'}});
  try{const url=new URL(request.url),auth=request.headers.get('authorization')??'';if(url.search||url.hash||!bearerPattern.test(auth))fail('BEARER_REQUIRED',401);const token=auth.slice(7),m=/^\/v1\/rideshare\/operations\/trips\/([A-Za-z0-9_-]{1,128})(?:\/(incident|support)\/([A-Za-z0-9_-]{1,128})\/(ack|emergency|evidence|evidenceRead))?$/.exec(url.pathname);if(!m)fail('NOT_FOUND',404);
   if(!m[2]&&request.method==='GET')return reply(200,await monitor(token,m[1]));
   if(!m[2]||request.method!=='POST'||request.headers.get('content-type')!=='application/json')fail('METHOD_NOT_ALLOWED',405);
   const raw=await request.text();if(Buffer.byteLength(raw)>8192)fail('REQUEST_TOO_LARGE',413);const body=JSON.parse(raw);
   if(m[4]==='ack'){const row=await queueRow(pool,m[2],m[3]);if(row.trip_id!==m[1])fail('SAFETY_SCOPE_DENIED',403);return reply(200,await acknowledge(token,m[2],m[3],body))}
   if(m[2]!=='incident')fail('NOT_FOUND',404);
   return reply(200,await ({emergency,evidence:evidenceWrite,evidenceRead}[m[4]])(token,m[1],m[3],body))
  }catch(e){return reply(e instanceof AuthError?e.status:503,{error:e instanceof AuthError?e.code:'SAFETY_OPERATIONS_UNAVAILABLE'})}
 }
 return Object.freeze({wrap,verifyOperator,onIncident:(c,v)=>enqueue(c,'incident',v),onCase:(c,v)=>enqueue(c,'support',v),routeOnce,flushAudit,trackWorker,monitor,acknowledge,emergency,evidenceWrite,evidenceRead,handle,control:()=>control(pool),async ready(){try{await roster();await control(pool);return true}catch{return false}}});
}
