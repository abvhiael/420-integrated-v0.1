import {createHash,createPublicKey,randomBytes,verify,timingSafeEqual} from 'node:crypto';
import {enforceFraudHold} from './fraud.mjs';
import {AuthError,record} from './auth.mjs';
import {canonical} from './canonical.mjs';
const fail=(code='REPUTATION_AUTHORITY_UNAVAILABLE',status=503)=>{throw new AuthError(code,status)};
const id=x=>typeof x==='string'&&/^[A-Za-z0-9_-]{1,128}$/.test(x);
const hash=x=>createHash('sha256').update(typeof x==='string'?x:JSON.stringify(x)).digest('hex');
const secret=x=>createHash('sha256').update(x).digest();
const b64=(x,max)=>{if(typeof x!=='string'||x.length>max||!/^[A-Za-z0-9_-]+$/.test(x))fail();const b=Buffer.from(x,'base64url');if(b.toString('base64url')!==x)fail();return b};
const statuses=new Set(['ACTIVE','HIDDEN','REMOVED','ABSENT']);
export function createReputationOwner({call,moderateCall,publicKey,clock=()=>Math.floor(Date.now()/1000)}){
 const key=createPublicKey(publicKey);if(key.asymmetricKeyType!=='ed25519'||typeof call!=='function')fail();
 async function requestProof(fn,request){
  const wire=await fn(request);record(wire,['payload','signature']);
  const bytes=b64(wire.payload,16000),signature=b64(wire.signature,86);
  if(signature.length!==64||!verify(null,bytes,key,signature))fail();
  let p;try{p=JSON.parse(new TextDecoder('utf-8',{fatal:true}).decode(bytes))}catch{fail()}
  record(p,['schema','owner','nonce','requestDigest','issuedAt','expiresAt','result']);
  const now=clock();if(p.schema!=='liftd-reputation-receipt/v1'||p.owner!=='420Reputation'||p.nonce!==request.nonce||p.requestDigest!==hash(request)||!Number.isSafeInteger(p.issuedAt)||!Number.isSafeInteger(p.expiresAt)||p.issuedAt>now||p.expiresAt<=now||p.expiresAt-p.issuedAt>30)fail();
  return p.result;
 }
 return Object.freeze({async sync(reviewId,sourceRevision){
  const request={schema:'liftd-reputation/v1',operation:'reconcile',nonce:randomBytes(24).toString('base64url'),reviewId,sourceRevision};
  const a=await requestProof(call,request);record(a,['reviewId','sourceRevision','canonicalId','canonicalRevision','status','bindingHash']);
  if(a.reviewId!==reviewId||a.sourceRevision!==sourceRevision||a.canonicalId!=='liftd:'+reviewId||!Number.isSafeInteger(a.canonicalRevision)||a.canonicalRevision<0||!statuses.has(a.status)||typeof a.bindingHash!=='string'||!/^[a-f0-9]{64}$/.test(a.bindingHash)||((a.status==='ABSENT')!==(a.canonicalRevision===0)))fail();
  return Object.freeze(a);
 },async verifyModerator({actor,review,action}){
  if(typeof moderateCall!=='function')fail();
  const request={schema:'liftd-reputation/v1',operation:'moderate',nonce:randomBytes(24).toString('base64url'),reviewId:review.review_id,sourceRevision:Number(review.revision),moderatorId:actor.subject,action};
  const a=await requestProof(moderateCall,request);record(a,['reviewId','sourceRevision','moderatorId','action','allowed']);
  return a.reviewId===request.reviewId&&a.sourceRevision===request.sourceRevision&&a.moderatorId===request.moderatorId&&a.action===action&&a.allowed===true;
 }});
}
export async function reputationSnapshot(db,reviewId){
 const row=(await db.query(`SELECT r.*,t.snapshot,t.revision AS trip_revision,timing.ended_at FROM liftd.trip_reviews r JOIN liftd.trips t ON t.trip_id=r.trip_id LEFT JOIN liftd.trip_financial_timing timing ON timing.trip_id=r.trip_id WHERE r.review_id=$1`,[reviewId])).rows[0];
 if(!row||row.snapshot?.state!=='COMPLETED'||row.snapshot.id!==row.trip_id||row.snapshot.revision!==Number(row.trip_revision)||row.author_id!==row.snapshot[row.author_role+'Id']||row.subject_id!==row.snapshot[row.subject_role+'Id']||row.author_id===row.subject_id||row.ended_at===null||!Number.isSafeInteger(Number(row.ended_at))||Number(row.ended_at)<=0)fail('REPUTATION_EVIDENCE_UNQUALIFIED',403);
 // Each direction has its own unique verified interaction; the trip and roles come from durable state.
 const binding={reviewId:row.review_id,tripId:row.trip_id,tripRevision:Number(row.trip_revision),authorId:row.author_id,authorRole:row.author_role,subjectId:row.subject_id,subjectRole:row.subject_role,rating:Number(row.rating),moderation:row.moderation,sourceRevision:Number(row.revision),occurredAt:Number(row.ended_at),evidenceRef:'liftd:'+row.trip_id+':'+row.author_role};
 return {...binding,bindingHash:hash(canonical(binding))};
}
export function createReputationCallback({pool,credential,clock=()=>Math.floor(Date.now()/1000)}){
 if(typeof credential!=='string'||!/^[A-Za-z0-9_-]{43}$/.test(credential))fail();
 return async request=>{const reply=(status,v)=>Response.json(v,{status,headers:{'cache-control':'no-store'}});
 try{
  const url=new URL(request.url);
  if(url.search||url.hash||request.headers.has('origin')||request.headers.has('cookie')||!timingSafeEqual(secret(request.headers.get('authorization')??''),secret('Bearer '+credential)))fail('REPUTATION_SCOPE_DENIED',403);
  if(url.pathname==='/v1/rideshare/internal/reputation/ready'&&request.method==='GET')return reply(200,{ready:true});
  if(url.pathname!=='/v1/rideshare/internal/reputation/snapshot'||request.method!=='POST'||request.headers.get('content-type')!=='application/json')fail('REPUTATION_SCOPE_DENIED',403);
  const raw=await request.text();if(Buffer.byteLength(raw)>2048)fail();const p=JSON.parse(raw);record(p,['reviewId','sourceRevision']);
  if(!id(p.reviewId)||!Number.isSafeInteger(p.sourceRevision)||p.sourceRevision<0)fail('REPUTATION_SCOPE_DENIED',403);
  const value=await reputationSnapshot(pool,p.reviewId);if(value.moderation==='APPROVED')await enforceFraudHold(pool,value.tripId,clock());if(value.sourceRevision!==p.sourceRevision)fail('REPUTATION_REVISION_CHANGED',409);
  return reply(200,value);
 }catch(e){return reply(e instanceof AuthError?e.status:503,{error:'REPUTATION_SNAPSHOT_DENIED'})}};
}
export function createReputationOutbox({pool,owner,clock=()=>Math.floor(Date.now()/1000)}){
 if(!pool?.connect||!owner?.sync)fail();
 const tx=async fn=>{const c=await pool.connect();try{await c.query('BEGIN');await c.query("SET LOCAL lock_timeout='3s'");const v=await fn(c);await c.query('COMMIT');return v}catch(e){await c.query('ROLLBACK').catch(()=>{});throw e}finally{c.release()}};
 async function enqueue(c,row){
  await c.query("INSERT INTO liftd.reputation_outbox(review_id,source_revision,next_attempt) VALUES($1,$2,$3) ON CONFLICT DO NOTHING",[row.review_id,row.revision,clock()]);
 }
 async function claim(){return tx(async c=>{
  const row=(await c.query("SELECT * FROM liftd.reputation_outbox WHERE (status='pending' OR status='acknowledged' AND receipt->>'status' IN ('ACTIVE','HIDDEN')) AND next_attempt<=$1 AND (lease_until IS NULL OR lease_until<=$1) ORDER BY next_attempt,review_id,source_revision LIMIT 1 FOR UPDATE SKIP LOCKED",[clock()])).rows[0];if(!row)return null;
  const lease=randomBytes(24).toString('base64url');await c.query('UPDATE liftd.reputation_outbox SET lease_id=$3,lease_until=$4 WHERE review_id=$1 AND source_revision=$2',[row.review_id,row.source_revision,lease,clock()+60]);return {...row,lease_id:lease};
 })}
 async function finish(row,status,receipt=null){await pool.query('UPDATE liftd.reputation_outbox SET status=$4,receipt=$5,last_canonical_revision=GREATEST(last_canonical_revision,COALESCE(($5::jsonb->>\'canonicalRevision\')::integer,0)),attempts=attempts+1,next_attempt=$6,lease_id=NULL,lease_until=NULL WHERE review_id=$1 AND source_revision=$2 AND lease_id=$3 AND status IN (\'pending\',\'acknowledged\')',[row.review_id,row.source_revision,row.lease_id,status,receipt,clock()+(status==='acknowledged'?300:Math.min(3600,2**Math.min(12,Number(row.attempts)+1)))])}
 return Object.freeze({enqueue,async runOnce(limit=10){if(!Number.isInteger(limit)||limit<1||limit>25)fail();let processed=0,failed=0;
  for(let i=0;i<limit;i++){const row=await claim();if(!row)break;try{
   const snap=await reputationSnapshot(pool,row.review_id);
   if(snap.sourceRevision!==row.source_revision){await finish(row,'superseded');processed++;continue}
   if(snap.moderation==='APPROVED')await enforceFraudHold(pool,snap.tripId,clock());
   const a=await owner.sync(row.review_id,row.source_revision),fresh=await reputationSnapshot(pool,row.review_id);
   if(fresh.moderation==='APPROVED')await enforceFraudHold(pool,fresh.tripId,clock());
   if(fresh.sourceRevision!==row.source_revision){await finish(row,'superseded');processed++;continue}
   if(a.canonicalRevision<row.last_canonical_revision)fail();
   if(a.bindingHash!==snap.bindingHash||a.status==='ACTIVE'&&snap.moderation!=='APPROVED'||a.status==='ABSENT'&&snap.moderation==='APPROVED')fail();
   await finish(row,'acknowledged',a);
  }catch(e){if(e?.code!=='FRAUD_REVIEW_HOLD')failed++;await finish(row,'pending')}processed++}return {processed,failed}
 }});
}
