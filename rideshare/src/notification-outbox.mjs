import {randomBytes} from 'node:crypto';
import {AuthError} from './auth.mjs';
import {allowedNotification,safeTripUpdate} from './trip-communications.mjs';
import {canonical} from './canonical.mjs';
import {digest,communicationRequest,createCommunicationProofVerifier} from './communication-proof.mjs';
const fail=()=>{throw new AuthError('NOTIFICATION_UNAVAILABLE',503)};
const id=x=>typeof x==='string'&&/^[A-Za-z0-9_-]{1,128}$/.test(x);
const states=new Set(['pending','delivered','suppressed','permanent_failure']);
export function createCanonicalNotificationProvider({call,publicKey,clock=()=>Math.floor(Date.now()/1000)}){
 const verify=createCommunicationProofVerifier(publicKey,'420Notifications',clock);
 if(typeof call!=='function')fail();
 return Object.freeze({async publish(payload){
  const req=communicationRequest('notify',payload),receipt=verify(await call(req),req);
  if(receipt.commandId!==payload.commandId||receipt.recipient!==payload.recipient||receipt.consentRevision!==payload.consentRevision||
   !states.has(receipt.status)||!id(receipt.deliveryId))fail();
  return Object.freeze({status:receipt.status,deliveryId:receipt.deliveryId});
 }});
}
/** Durable source outbox. Only the canonical rider account's opt-in is used.
 * The independent Notifications owner resolves the private destination and rechecks consent. */
export function createNotificationOutbox({pool,provider,clock=()=>Math.floor(Date.now()/1000)}){
 if(!pool?.connect||!pool?.query||typeof provider?.publish!=='function')fail();
 const now=()=>{const n=clock();if(!Number.isSafeInteger(n)||n<0)fail();return n};
 const tx=async work=>{const db=await pool.connect();try{await db.query('BEGIN');await db.query("SET LOCAL lock_timeout='3s'");const r=await work(db);await db.query('COMMIT');return r}catch(e){try{await db.query('ROLLBACK')}catch{}throw e}finally{db.release()}};
 async function enqueue(db,trip){
  const event=safeTripUpdate(trip);if(!id(trip.riderId))fail();
  // R04 canonical Identity accountId equals subject. No driver's consent is inferred.
  const p=(await db.query('SELECT revision,preferences FROM liftd.rider_preferences WHERE account_id=$1',[trip.riderId])).rows[0];
  const channel=allowedNotification(p?.preferences);if(!channel)return false;
  const key=digest(canonical({domain:'liftd-notification/v1',tripId:trip.id,revision:trip.revision,recipient:trip.riderId}));
  await db.query(`INSERT INTO liftd.communication_outbox(delivery_key,trip_id,trip_revision,recipient,account_id,consent_revision,channel,state,next_attempt)
    VALUES($1,$2,$3,$4,$4,$5,$6,$7,$8) ON CONFLICT(trip_id,trip_revision,recipient) DO NOTHING`,[key,event.tripId,event.revision,trip.riderId,p.revision,channel,event.state,now()]);
  return true;
 }
 async function claim(){
  return tx(async db=>{
   const t=now(),lease=randomBytes(24).toString('base64url');
   const row=(await db.query(`SELECT * FROM liftd.communication_outbox WHERE status='pending' AND next_attempt<=$1 AND (lease_until IS NULL OR lease_until<=$1)
      ORDER BY next_attempt,delivery_key LIMIT 1 FOR UPDATE SKIP LOCKED`,[t])).rows[0];
   if(!row)return null;
   await db.query('UPDATE liftd.communication_outbox SET lease_id=$2,lease_until=$3 WHERE delivery_key=$1',[row.delivery_key,lease,t+60]);
   return {...row,lease_id:lease};
  });
 }
 async function current(row){
  const p=(await pool.query('SELECT revision,preferences FROM liftd.rider_preferences WHERE account_id=$1',[row.account_id])).rows[0];
  const trip=(await pool.query('SELECT snapshot FROM liftd.trips WHERE trip_id=$1',[row.trip_id])).rows[0]?.snapshot;
  return p&&Number(p.revision)===Number(row.consent_revision)&&allowedNotification(p.preferences)===row.channel&&trip&&trip.riderId===row.recipient&&trip.revision===Number(row.trip_revision)&&trip.state===row.state;
 }
 async function finish(row,status,receipt=null){
  const attempts=Number(row.attempts)+1,terminal=status==='permanent_failure'?'failed':status==='pending'&&attempts>=8?'failed':status;
  await pool.query(`UPDATE liftd.communication_outbox SET status=$3,attempts=$4,next_attempt=$5,receipt_id=COALESCE($6,receipt_id),lease_id=NULL,lease_until=NULL
    WHERE delivery_key=$1 AND lease_id=$2 AND status='pending'`,[row.delivery_key,row.lease_id,terminal,attempts,now()+Math.min(3600,2**attempts),receipt]);
 }
 return Object.freeze({enqueue,async runOnce(limit=10){
  if(!Number.isSafeInteger(limit)||limit<1||limit>25)fail();
  let processed=0,failed=0;for(let i=0;i<limit;i++){
   const row=await claim();if(!row)break;
   try{
    if(!await current(row)){await finish(row,'suppressed');processed++;continue}
    const payload={commandId:row.delivery_key,recipient:row.recipient,accountId:row.account_id,consentRevision:Number(row.consent_revision),channel:row.channel,
     event:{type:'liftd.trip.status',tripId:row.trip_id,state:row.state,revision:Number(row.trip_revision)}};
    const result=await provider.publish(payload);
    if(!states.has(result?.status)||!id(result.deliveryId))fail();
    await finish(row,result.status,result.deliveryId);if(result.status==='permanent_failure')failed++;
   }catch{failed++;await finish(row,'pending')}
   processed++;
  }
  return {processed,failed};
 }});
}
