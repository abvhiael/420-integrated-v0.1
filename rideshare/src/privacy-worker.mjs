import {AuthError} from './auth.mjs';
import {digest,lockPrivacy,routeBinding,eraseLocation,eraseExpiredLocations} from './privacy-erasure.mjs';
import {privacyOperationalEvent} from './privacy-operations-controls.mjs';
import {checkSchema} from './schema.mjs';
const fail=(code='PRIVACY_WORKER_UNAVAILABLE')=>{throw new AuthError(code,503)};
const num=n=>Number.isSafeInteger(n)&&n>=0;
export function createPrivacyWorker({pool,owner,clock=()=>Math.floor(Date.now()/1000),intervalSeconds=60,emit=()=>{}}){
 if(!pool?.connect||!owner?.ready||!num(intervalSeconds)||intervalSeconds<10||intervalSeconds>3600||typeof emit!=='function')fail();
 const now=()=>{const n=clock();if(!num(n))fail();return n};
 const tx=async fn=>{const c=await pool.connect();try{await c.query('BEGIN');await c.query("SET LOCAL lock_timeout='3s'");await c.query("SET LOCAL statement_timeout='10s'");const v=await fn(c);await c.query('COMMIT');return v}catch(e){await c.query('ROLLBACK').catch(()=>{});throw e}finally{c.release()}};
 const alert=async(c,code,count)=>{if(count>0)await c.query('INSERT INTO liftd.privacy_alerts(alert_id,code,count,next_attempt) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING',[digest({code,window:Math.floor(now()/intervalSeconds)}),code,Math.min(1000000,count),now()])};
 async function processJobs(c){
  await lockPrivacy(c);
  const rows=(await c.query('SELECT j.*,t.binding_hash FROM liftd.privacy_erasure_jobs j JOIN liftd.privacy_tombstones t USING(route_ref) JOIN liftd.private_locations l USING(route_ref) WHERE NOT liftd.privacy_is_protected(l.trip_id) AND j.receipt IS NULL AND j.next_attempt<=$1 ORDER BY j.next_attempt,j.route_ref LIMIT 2 FOR UPDATE OF j SKIP LOCKED',[now()])).rows;
  let pending=0;
  for(const r of rows){try{const v=await owner.erasure({routeRef:r.route_ref,bindingHash:r.binding_hash,subjectRef:r.subject_ref,requestRef:r.request_ref});if(!v.allErased)throw Error('HELD');await c.query('UPDATE liftd.privacy_erasure_jobs SET receipt=$2,attempts=attempts+1 WHERE route_ref=$1',[r.route_ref,v])}catch{pending++;await c.query('UPDATE liftd.privacy_erasure_jobs SET attempts=attempts+1,next_attempt=$2 WHERE route_ref=$1',[r.route_ref,now()+Math.min(3600,2**Math.min(12,Number(r.attempts)+1))])}}
  if(pending)await alert(c,'PRIVACY_ERASURE_PENDING',pending);
  // A managed deletion remains pending until every primary location and every declared processor has a verified receipt.
  const reqs=(await c.query("SELECT p.* FROM liftd.privacy_requests p WHERE p.status='PENDING_ERASURE' AND EXISTS(SELECT 1 FROM liftd.privacy_request_routes x WHERE x.request_id=p.request_id) AND NOT EXISTS(SELECT 1 FROM liftd.privacy_request_routes x JOIN liftd.privacy_erasure_jobs j USING(route_ref) WHERE x.request_id=p.request_id AND j.receipt IS NULL) AND NOT liftd.privacy_is_protected(p.trip_id) FOR UPDATE")).rows;
  for(const p of reqs){const outcome=digest({requestId:p.request_id,action:'verified_erasure',revision:Number(p.revision)+1});await c.query("UPDATE liftd.privacy_requests SET status='FULFILLED',revision=revision+1,resolved_at=$2,reason='completed',outcome_digest=$3 WHERE request_id=$1",[p.request_id,now(),outcome]);await c.query("INSERT INTO liftd.privacy_events(request_id,revision,action,actor_id,event_digest,recorded_at) VALUES($1,$2,'fulfill','privacy_worker',$3,$4)",[p.request_id,Number(p.revision)+1,outcome,now()])}
  return pending;
 }
 async function flushAlerts(){return tx(async c=>{const rows=(await c.query('SELECT * FROM liftd.privacy_alerts WHERE receipt_id IS NULL AND next_attempt<=$1 ORDER BY next_attempt LIMIT 10 FOR UPDATE SKIP LOCKED',[now()])).rows;let failed=0;for(const a of rows){try{const r=await owner.alert({alertId:a.alert_id,code:a.code,count:a.count});await c.query('UPDATE liftd.privacy_alerts SET receipt_id=$2 WHERE alert_id=$1',[a.alert_id,r.receiptId])}catch{failed++;await c.query('UPDATE liftd.privacy_alerts SET attempts=attempts+1,next_attempt=$2 WHERE alert_id=$1',[a.alert_id,now()+Math.min(3600,2**Math.min(12,Number(a.attempts)+1))])}}return failed})}
 async function runOnce(){
  let result;const start=now();
  try{result=await tx(async c=>{
    if(!(await c.query("SELECT pg_try_advisory_xact_lock(hashtextextended('liftd:privacy-worker',0)) AS acquired")).rows[0].acquired)return {busy:true};
    await checkSchema(c);const state=(await c.query('SELECT * FROM liftd.privacy_worker WHERE singleton FOR UPDATE')).rows[0];if(Number(state.next_run)>start){if(state.failures>0)return {idle:true,failed:true};return {idle:true}}
    if(!await owner.ready())fail('PRIVACY_GOVERNANCE_UNAVAILABLE');
    const expiredLocations=await eraseExpiredLocations(c,{now:start,owner,limit:2});
    const overdueRequests=(await c.query("SELECT count(*)::int AS n FROM liftd.privacy_requests WHERE status IN ('OPEN','BLOCKED_HOLD','PENDING_ERASURE') AND due_at<=$1",[start])).rows[0].n;
    await alert(c,'PRIVACY_REQUEST_OVERDUE',overdueRequests);const pending=await processJobs(c);
    await c.query('UPDATE liftd.privacy_worker SET next_run=$1,last_success=$2,failures=0 WHERE singleton',[start+intervalSeconds,start]);
    return {expiredLocations,overdueRequests,pending};
  })}catch{let persisted=false;try{await tx(async c=>{await c.query('UPDATE liftd.privacy_worker SET failures=failures+1,next_run=$1 WHERE singleton',[start+intervalSeconds]);await alert(c,'PRIVACY_SWEEP_FAILURE',1)});persisted=true}catch{}if(persisted)await flushAlerts().catch(()=>{});else await owner.alert({alertId:digest({code:'PRIVACY_SWEEP_FAILURE',window:Math.floor(start/intervalSeconds)}),code:'PRIVACY_SWEEP_FAILURE',count:1}).catch(()=>{});emit(privacyOperationalEvent({kind:'sweep',status:'failed',count:1,durationMs:0}));fail('PRIVACY_SWEEP_FAILED')}
  const failed=await flushAlerts();if(!result.busy&&!result.idle)emit(privacyOperationalEvent({kind:'sweep',status:result.pending||result.overdueRequests?'blocked':'passed',count:result.expiredLocations,durationMs:Math.min(3600000,Math.max(0,(now()-start)*1000))}));
  if(failed||result.failed)fail('PRIVACY_ALERT_UNAVAILABLE');return result;
 }
 // Run before serving on an isolated restored database; never trust the restored worker checkpoint.
 async function reconcileRestore(){
  if(!await owner.ready())fail('PRIVACY_GOVERNANCE_UNAVAILABLE');
  let cursor='',count=0;
  for(;;){const rows=(await pool.query('SELECT route_ref FROM liftd.private_locations WHERE route_ref>$1 ORDER BY route_ref LIMIT 100',[cursor])).rows;if(!rows.length)break;
   for(const x of rows){await tx(async c=>{await lockPrivacy(c);const row=(await c.query('SELECT * FROM liftd.private_locations WHERE route_ref=$1 FOR UPDATE',[x.route_ref])).rows[0];const b={routeRef:row.route_ref,bindingHash:digest(routeBinding(row))};const v=await owner.status(b);
    if(v.erased&&!row.tombstoned){await eraseLocation(c,row,{owner,now:now(),requestRef:'restore_'+b.bindingHash,restoring:true});count++}
    else if(row.tombstoned){const recorded=(await c.query('SELECT owner_receipt FROM liftd.privacy_tombstones WHERE route_ref=$1',[row.route_ref])).rows[0];if(recorded?.owner_receipt&&!v.erased)fail('PRIVACY_INDEPENDENT_JOURNAL_LOST');await eraseLocation(c,row,{owner,now:now(),requestRef:'historical_'+b.bindingHash,restoring:true})}
   });cursor=x.route_ref}
  }return {reconciled:true,tombstonesRestored:count};
 }
 return Object.freeze({runOnce,reconcileRestore});
}
