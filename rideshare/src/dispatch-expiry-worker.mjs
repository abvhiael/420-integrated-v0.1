import {createHash} from 'node:crypto';
import {AuthError} from './auth.mjs';
import {transitionTrip} from './trip.mjs';
import {checkSchema} from './schema.mjs';
const fail=code=>{throw new AuthError(code,503)};
const actorId='liftd_dispatch_expiry_worker';
const key=(trip,revision)=>'expiry_'+createHash('sha256').update(trip+'\x00'+revision).digest('hex');
// Internal process capability only. No HTTP endpoint, user token, dispatch
// admission, rematching or payment execution. Expire only unarrived leases.
export function createDispatchExpiryWorker({pool,store,dispatch,quote,payment,clock=()=>Math.floor(Date.now()/1000),batchSize=16}){
 if(!pool?.query||!pool?.connect||!store?.execute||!dispatch?.leaseFor||!dispatch?.apply||!Number.isSafeInteger(batchSize)||batchSize<1||batchSize>64)fail('EXPIRY_CONFIGURATION_REQUIRED');
 const now=()=>{const t=clock();if(!Number.isSafeInteger(t)||t<0)fail('CLOCK_UNAVAILABLE');return t};
 let running=false;
 async function sweep(){
  const client=await pool.connect();
  try{
   await client.query('BEGIN');await checkSchema(client);
   await client.query("SET LOCAL lock_timeout='3s'");
   await client.query("SET LOCAL statement_timeout='5s'");
   await client.query("SELECT pg_advisory_xact_lock(hashtextextended('liftd:dispatch:CA:BC:Vancouver',0))");
   const result=await client.query("WITH due AS (SELECT driver_id FROM liftd.driver_availability WHERE online AND expires_at<=$1 ORDER BY expires_at,driver_id LIMIT $2 FOR UPDATE) UPDATE liftd.driver_availability a SET online=false,revision=revision+1 FROM due WHERE a.driver_id=due.driver_id AND a.online AND a.expires_at<=$1 RETURNING a.driver_id",[now(),batchSize]);
   await client.query('COMMIT');return result.rowCount;
  }catch(e){try{await client.query('ROLLBACK')}catch{}throw e}finally{client.release()}
 }
 async function expire(row){
  const tripId=row.trip_id,revision=Number(row.revision),commandId=key(tripId,revision);
  let lease,applied=false;
  const guard=async()=>{if(lease&&Number(lease.expires_at)>now())fail('ASSIGNMENT_NOT_EXPIRED')};
  try{
   await store.execute({actorId,commandId,tripId,action:'expire',request:{action:'expire',expectedRevision:revision},guard,commitGuard:guard,beforeLock:payment?.lock,
    afterWrite:async(client,next)=>{await dispatch.apply(client,next,'expire');if(quote)await quote.apply(client,next,'expire');if(payment)await payment.recordLifecycle(client,next,'expire',now())}},async(trip,client)=>{
     if(trip.state!=='ASSIGNED'||trip.revision!==revision)throw new AuthError('STALE_REVISION',409);
     lease=await dispatch.leaseFor(client,trip,'expire');applied=true;
     return transitionTrip(trip,{action:'expire',expectedRevision:revision},{subject:actorId,role:'dispatcher'},{now:now(),paused:true,assignmentExpiresAt:Number(lease.expires_at)});
    });
   return applied;
  }catch(e){if(['STALE_REVISION','ASSIGNMENT_NOT_EXPIRED','TERMINAL_TRIP'].includes(e.code))return false;throw e}
 }
 return Object.freeze({async runOnce(){
  if(running)return {busy:true,expired:0,offline:0};
  running=true;
  try{
   const offline=await sweep();
   const due=(await pool.query("SELECT t.trip_id,t.revision FROM liftd.trips t JOIN liftd.assignment_leases l USING(trip_id) WHERE t.state='ASSIGNED' AND l.state IN ('PENDING','ACCEPTED') AND l.expires_at<=$1 ORDER BY l.expires_at,t.trip_id LIMIT $2",[now(),batchSize])).rows;
   let expired=0,failed=0;
   for(const row of due){try{if(await expire(row))expired++}catch{failed++}}
   if(failed)fail('DISPATCH_EXPIRY_INCOMPLETE');
   return Object.freeze({busy:false,offline,expired});
  }finally{running=false}
 }});
}
