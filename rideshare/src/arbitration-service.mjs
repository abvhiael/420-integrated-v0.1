import {createHash,randomBytes} from 'node:crypto';
import {AuthError,record,samePrincipal} from './auth.mjs';
import {canonical} from './canonical.mjs';
import {quoteHash} from './fare.mjs';
import {checkSchema} from './schema.mjs';
const fail=(code='ARBITRATION_SCOPE_DENIED',status=403)=>{throw new AuthError(code,status)};
const id=x=>typeof x==='string'&&/^[A-Za-z0-9_-]{1,128}$/.test(x);
const hex=x=>typeof x==='string'&&/^0x[0-9a-f]{64}$/.test(x)&&!/^0x0+$/.test(x);
const hash=x=>typeof x==='string'&&/^[a-f0-9]{64}$/.test(x);
const addr=x=>typeof x==='string'&&/^0x[0-9a-f]{40}$/.test(x)&&!/^0x0+$/.test(x);
const digest=x=>createHash('sha256').update(canonical(x)).digest('hex');
const eq=(a,b)=>canonical(a)===canonical(b);
const num=x=>Number.isSafeInteger(x)&&x>=0;
export function createArbitrationWalletResolver({call,chainId}){
 if(typeof call!=='function'||!Number.isSafeInteger(chainId)||chainId<1)fail('ARBITRATION_UNAVAILABLE',503);
 return async subject=>{
  if(!id(subject))fail();
  const nonce=randomBytes(24).toString('base64url'),q={app:'liftd',subject,chainId,nonce};
  const p=await call(q);record(p,['app','subject','chainId','nonce','wallet','active']);
  if(p.app!=='liftd'||p.subject!==subject||p.chainId!==chainId||p.nonce!==nonce||p.active!==true||!addr(p.wallet))fail('ARBITRATION_IDENTITY_BINDING_DENIED');
  return p.wallet;
 };
}
const sameRuling=(a,b)=>eq(a,b);
export function validateArbitrationProgress(prior,next){
 if(!next||!hex(next.caseId)||!hex(next.blockHash)||!num(next.blockNumber)||!num(next.timestamp)||!num(next.round)||!num(next.maxAppeals)||next.maxAppeals>3||next.round>next.maxAppeals||!['OPEN','RULED','FINALIZED'].includes(next.state)||next.financialAuthority!==false||!Array.isArray(next.history)||next.history.length!==next.round+(next.state==='OPEN'?0:1))fail('INVALID_ARBITRATION_OBSERVATION');
 if(!prior)return;
 if(prior.caseId!==next.caseId||prior.chainId!==next.chainId||next.blockNumber<prior.blockNumber||next.timestamp<prior.timestamp||next.round<prior.round||next.history.length<prior.history.length||['openedAt','resolver','appealResolver','maxAppeals','evidenceWindow','appealWindow'].some(k=>prior[k]!==next[k])||prior.history.some((r,i)=>!sameRuling(r,next.history[i])))fail('ARBITRATION_OBSERVATION_CONFLICT',409);
 if(next.blockNumber===prior.blockNumber&&!eq(prior,next))fail('ARBITRATION_CHECKPOINT_CONFLICT',409);
 if(prior.state==='FINALIZED'&&(next.state!=='FINALIZED'||next.round!==prior.round||next.evidenceDeadline!==prior.evidenceDeadline||next.appealDeadline!==prior.appealDeadline))fail('ARBITRATION_FINALITY_IMMUTABLE',409);
 if(next.round===prior.round&&(prior.state==='RULED'&&next.state==='OPEN'||prior.evidenceDeadline!==next.evidenceDeadline||prior.state!=='OPEN'&&prior.appealDeadline!==next.appealDeadline))fail('ARBITRATION_ROUND_CONFLICT',409);
}
export function createArbitrationService({pool,authenticator,witness,resolveWallet,clock=()=>Math.floor(Date.now()/1000)}){
 if(!pool?.connect||!authenticator?.authorize||!witness?.prepare||!witness?.observe||typeof resolveWallet!=='function')fail('ARBITRATION_UNAVAILABLE',503);
 const now=()=>{const x=clock();if(!num(x))fail('CLOCK_UNAVAILABLE',503);return x};
 const transact=async fn=>{const c=await pool.connect();try{await c.query('BEGIN');await c.query("SET LOCAL lock_timeout='3s'");await c.query("SET LOCAL statement_timeout='10s'");await checkSchema(c);const v=await fn(c);await c.query('COMMIT');return v}catch(e){await c.query('ROLLBACK').catch(()=>{});if(e instanceof AuthError)throw e;if(e?.code==='23505')fail('ARBITRATION_CASE_REUSED',409);fail('ARBITRATION_UNAVAILABLE',503)}finally{c.release()}};
 async function permit(token,tripId,action,prior){const p=await authenticator.authorize(token,{action,resource:'trip:'+tripId});if(!id(p?.subject)||!id(p.accountId)||!['rider','driver','operator'].includes(p.role)||!num(p.expiresAt)||p.expiresAt<=now()||prior&&!samePrincipal(p,prior))fail();return p}
 async function context(c,token,supportId,action,partiesOnly=false){
  if(!id(supportId))fail('INVALID_CASE',400);
  const row=(await c.query('SELECT * FROM liftd.support_cases WHERE case_id=$1 FOR UPDATE',[supportId])).rows[0];if(!row)fail('CASE_UNAVAILABLE',404);
  const p=await permit(token,row.trip_id,action);
  const trip=(await c.query('SELECT snapshot FROM liftd.trips WHERE trip_id=$1 FOR SHARE',[row.trip_id])).rows[0]?.snapshot;
  if(!trip||!['COMPLETED','CANCELLED'].includes(trip.state)||!id(trip.driverId)||!id(trip.riderId)||trip.driverId===trip.riderId||row.retention_until<=now())fail('ARBITRATION_TRIP_UNQUALIFIED');
  const party=p.role==='rider'&&p.subject===trip.riderId||p.role==='driver'&&p.subject===trip.driverId;
  if(!party&&(partiesOnly||p.role!=='operator'))fail();
  if(p.role==='operator'&&[trip.riderId,trip.driverId,row.opener_id,row.opener_account].some(x=>x===p.subject||x===p.accountId))fail();
  const link=(await c.query('SELECT * FROM liftd.arbitration_links WHERE support_id=$1 FOR UPDATE',[supportId])).rows[0];
  return {row,p,trip,link,guard:()=>permit(token,row.trip_id,action,p)};
 }
 async function fare(c,trip,category){
  const q=(await c.query('SELECT q.payload,q.quote_hash FROM liftd.trip_quotes b JOIN liftd.fare_quotes q USING(quote_id) WHERE b.trip_id=$1',[trip.id])).rows[0];
  if(!q||quoteHash(q.payload)!==q.quote_hash||q.payload.riderId!==trip.riderId||q.payload.routeRef!==trip.routeRef||q.payload.amounts?.currency!=='CAD'||!num(q.payload.amounts.totalCents))fail('ARBITRATION_FARE_BINDING_REQUIRED');
  const intent=(await c.query("SELECT intent_id,intent_hash,payload,payment_id,invoice_id FROM liftd.payment_intents WHERE trip_id=$1 AND status<>'SUPERSEDED'",[trip.id])).rows[0];
  if(category==='fare'&&!intent)fail('ARBITRATION_PAY_BINDING_REQUIRED');
  if(intent&&(!hash(intent.intent_hash)||digest(intent.payload)!==intent.intent_hash||intent.payload.tripId!==trip.id||intent.payload.quoteHash!==q.quote_hash||intent.payload.riderId!==trip.riderId||!hex(intent.payment_id)||!hex(intent.invoice_id)))fail('ARBITRATION_PAY_BINDING_INVALID');
  return {quoteHash:q.quote_hash,quoteId:q.payload.quoteId,currency:'CAD',fareCents:q.payload.amounts.totalCents,payment:intent?{intentId:intent.intent_id,intentHash:intent.intent_hash,paymentId:intent.payment_id,invoiceId:intent.invoice_id}:null};
 }
 async function evidence(c,id,through){const rows=(await c.query("SELECT revision,actor_id,evidence_class,evidence_digest FROM liftd.support_events WHERE case_id=$1 AND action='evidence' AND revision<=$2 ORDER BY revision LIMIT 101",[id,through])).rows;if(rows.length>100||rows.some(r=>!hash(r.evidence_digest)))fail('ARBITRATION_EVIDENCE_LIMIT');return rows.map(r=>({revision:Number(r.revision),actor:r.actor_id,kind:r.evidence_class,digest:r.evidence_digest}))}
 async function wallets(claimant,respondent){const [a,b]=await Promise.all([resolveWallet(claimant),resolveWallet(respondent)]);if(!addr(a)||!addr(b)||a===b)fail('ARBITRATION_IDENTITY_BINDING_DENIED');return {claimantWallet:a,respondentWallet:b}}
 async function bound(c,ctx){
  const {row,trip,link}=ctx;if(!link||link.trip_id!==trip.id||Number(link.chain_id)!==witness.chainId||digest(link.binding)!==link.binding_hash)fail('ARBITRATION_LINK_REQUIRED');
  const b=link.binding;
  if(b.supportId!==row.case_id||b.tripId!==trip.id||b.tripRevision!==trip.revision||b.claimant!==row.opener_id||!((b.claimant===trip.riderId&&b.respondent===trip.driverId)||(b.claimant===trip.driverId&&b.respondent===trip.riderId))||!eq(b.fare,await fare(c,trip,row.category))||!eq(b.evidence,await evidence(c,row.case_id,b.supportRevision))||!eq({claimantWallet:b.claimantWallet,respondentWallet:b.respondentWallet},await wallets(b.claimant,b.respondent)))fail('ARBITRATION_BINDING_CHANGED');
  return b;
 }
 const project=(row,link,observation=link?.observation)=>Object.freeze({supportId:row.case_id,tripId:row.trip_id,revision:Number(row.revision),caseId:link?.case_id??null,chainId:link?Number(link.chain_id):null,state:observation?.state??(link?'PREPARED':'UNLINKED'),round:observation?.round??null,ruling:observation?.state==='OPEN'?null:observation?.history?.at(-1)??null,evidenceDeadline:observation?.evidenceDeadline??null,appealDeadline:observation?.appealDeadline??null,maxAppeals:observation?.maxAppeals??null,finalized:observation?.state==='FINALIZED',financialAuthority:false});
 async function event(c,row,actor,action,status){
  const r=(await c.query('UPDATE liftd.support_cases SET status=$2,revision=revision+1,decision=NULL,appeal_until=NULL WHERE case_id=$1 RETURNING *',[row.case_id,status])).rows[0];
  await c.query('INSERT INTO liftd.support_events(case_id,revision,action,actor_id,recorded_at) VALUES($1,$2,$3,$4,$5)',[r.case_id,r.revision,action,actor,now()]);return r;
 }
 return Object.freeze({
  async prepare(token,supportId,input){
   record(input,['expectedRevision','claimDigest','remedyHash']);if(!num(input.expectedRevision)||!hash(input.claimDigest)||!hex(input.remedyHash))fail('INVALID_ARBITRATION_REQUEST',400);
   return transact(async c=>{
    const ctx=await context(c,token,supportId,'support.open',true),{row,p,trip,link}=ctx;
    if(p.subject!==row.opener_id||p.accountId!==row.opener_account||row.status==='CLOSED')fail();
    if(link){const b=await bound(c,ctx);if(b.claimDigest!==input.claimDigest||b.remedyHash!==input.remedyHash||b.supportRevision!==input.expectedRevision&&row.revision!==input.expectedRevision||link.case_id)fail('ARBITRATION_PREPARE_CONFLICT',409);const intent=await witness.prepare(b);await ctx.guard();return {...project(row,link),intent}}
    if(row.revision!==input.expectedRevision||!['OPEN','ESCALATED'].includes(row.status))fail('CASE_STALE_REVISION',409);
    const claimant=p.subject,respondent=claimant===trip.riderId?trip.driverId:trip.riderId;
    const binding={supportId,tripId:trip.id,tripRevision:trip.revision,supportRevision:row.revision,claimant,respondent,category:row.category,fare:await fare(c,trip,row.category),evidence:await evidence(c,supportId,row.revision),claimDigest:input.claimDigest,remedyHash:input.remedyHash,domainId:witness.domainId,originComponentId:witness.originComponentId,...await wallets(claimant,respondent)};
    binding.originObjectId='0x'+digest({domain:'liftd-dispute/v1',tripId:trip.id,supportId});
    binding.claimHash='0x'+digest(binding);
    const intent=await witness.prepare(binding);await ctx.guard();
    if(!eq({claimantWallet:binding.claimantWallet,respondentWallet:binding.respondentWallet},await wallets(claimant,respondent)))fail('ARBITRATION_BINDING_CHANGED');
    const inserted=(await c.query('INSERT INTO liftd.arbitration_links(support_id,trip_id,binding,binding_hash,chain_id) VALUES($1,$2,$3,$4,$5) RETURNING *',[supportId,trip.id,binding,digest(binding),witness.chainId])).rows[0];
    const fresh=await event(c,row,p.subject,'arbitration_prepare','ESCALATED');return {...project(fresh,inserted),intent};
   })
  },
  async sync(token,supportId,input){
   record(input,['caseId']);if(!hex(input.caseId))fail('INVALID_ARBITRATION_REQUEST',400);
   return transact(async c=>{
    const ctx=await context(c,token,supportId,'support.read'),{row,p,link}=ctx,b=await bound(c,ctx);
    if(link.case_id&&link.case_id!==input.caseId)fail('ARBITRATION_CASE_CONFLICT',409);
    await c.query('SELECT pg_advisory_xact_lock(hashtextextended($1,0))',['liftd:arbitration:'+witness.chainId+':'+input.caseId]);
    const duplicate=(await c.query('SELECT support_id FROM liftd.arbitration_links WHERE case_id=$1',[input.caseId])).rows[0];if(duplicate&&duplicate.support_id!==supportId)fail('ARBITRATION_CASE_REUSED',409);
    const observation=await witness.observe(b,input.caseId,link.observation);if(observation.caseId!==input.caseId||observation.chainId!==witness.chainId)fail('ARBITRATION_BINDING_CHANGED');
    validateArbitrationProgress(link.observation,observation);await bound(c,ctx);await ctx.guard();
    if(link.observation&&eq(link.observation,observation))return project(row,link);
    await c.query('INSERT INTO liftd.arbitration_observations(support_id,block_number,block_hash,observation) VALUES($1,$2,$3,$4)',[supportId,observation.blockNumber,observation.blockHash,observation]);
    const updated=(await c.query('UPDATE liftd.arbitration_links SET case_id=$2,observation=$3 WHERE support_id=$1 RETURNING *',[supportId,input.caseId,observation])).rows[0];
    const status=observation.state==='OPEN'?(observation.round?'APPEALED':'ESCALATED'):'DECIDED';
    const change=!link.observation||link.observation.state!==observation.state||link.observation.round!==observation.round;
    const fresh=change&&row.status!=='CLOSED'?await event(c,row,p.subject,'arbitration_sync',status):row;
    return project(fresh,updated);
   })
  },
  async read(token,supportId){return transact(async c=>{const ctx=await context(c,token,supportId,'support.read');if(ctx.link)await bound(c,ctx);await ctx.guard();return project(ctx.row,ctx.link)})},
  async evidence(token,supportId,input){
   record(input,['expectedRevision','evidenceRevision']);if(!num(input.expectedRevision)||!num(input.evidenceRevision))fail('INVALID_ARBITRATION_REQUEST',400);
   return transact(async c=>{
    const ctx=await context(c,token,supportId,'support.evidence',true),{row,p,link}=ctx,b=await bound(c,ctx);
    if(!link.case_id||row.status==='CLOSED'||row.revision!==input.expectedRevision)fail('CASE_STALE_REVISION',409);
    const ev=(await evidence(c,supportId,row.revision)).find(x=>x.revision===input.evidenceRevision&&x.actor===p.subject);if(!ev)fail('ARBITRATION_EVIDENCE_DENIED');
    const intent=await witness.evidence(b,link.case_id,p.subject===b.claimant?b.claimantWallet:b.respondentWallet,'0x'+ev.digest);await ctx.guard();return {...project(row,link),intent};
   })
  },
  async appeal(token,supportId,input){
   record(input,['expectedRevision']);if(!num(input.expectedRevision))fail('INVALID_ARBITRATION_REQUEST',400);
   return transact(async c=>{const ctx=await context(c,token,supportId,'support.appeal',true),{row,p,link}=ctx,b=await bound(c,ctx);
    if(!link.case_id||row.status==='CLOSED'||row.revision!==input.expectedRevision)fail('CASE_STALE_REVISION',409);
    const intent=await witness.appeal(b,link.case_id,p.subject===b.claimant?b.claimantWallet:b.respondentWallet);await ctx.guard();return {...project(row,link),intent};
   })
  }
 });
}
