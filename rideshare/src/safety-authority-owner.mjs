import {createPrivateKey,createHash,sign,timingSafeEqual} from 'node:crypto';
import {createServer} from 'node:http';
import {AuthError,record} from './auth.mjs';
import {canonical} from './canonical.mjs';
import {createIdentityOwner} from './identity-owner.mjs';
import {createProviderClient,runInRequest} from './runtime-provider.mjs';
import {createDatabasePool} from './postgres-store.mjs';
import {validateDutyCoverage} from './operational-safety.mjs';
import {safetyDigest} from './safety-owner.mjs';
const fail=(code='SAFETY_AUTHORITY_DENIED',status=403)=>{throw new AuthError(code,status)};
const id=x=>typeof x==='string'&&/^[A-Za-z0-9_-]{1,128}$/.test(x);
const sha=x=>typeof x==='string'&&/^[a-f0-9]{64}$/.test(x);
const int=x=>Number.isSafeInteger(x)&&x>=0;
const hash=x=>createHash('sha256').update(x).digest();
const actions=new Set(['safety.resolve','safety.read','safety.ack','safety.pause','safety.restore','safety.drill','safety.read_incident_evidence','operator.monitor','support.read','support.evidence','support.escalate','support.decide','support.close','fraud.hold','fraud.clear','fraud.release','fraud.close']);
const dual=new Set(['safety.resolve','safety.pause','safety.restore','safety.drill','safety.read_incident_evidence','fraud.clear','fraud.release','fraud.close']);
const ops=new Set(['authorize','roster','worker_authorize','deliver','audit','worker_alert','drill','verify_restore']);
function releaseBinding(x){record(x,['environment','releaseSha','configDigest']);if(!['testnet','production'].includes(x.environment)||!/^[a-f0-9]{40}$/.test(x.releaseSha)||!sha(x.configDigest))fail();return x}
export function createIndependentSafetyAuthority({pool,privateKey,identity,policy,delivery,recovery,approvedRelease,clock=()=>Math.floor(Date.now()/1000)}){
 const key=createPrivateKey(privateKey);if(key.asymmetricKeyType!=='ed25519'||!pool?.connect||!identity?.verify||[policy,delivery,recovery].some(x=>typeof x!=='function'))fail('SAFETY_CONFIGURATION_REQUIRED',503);
 releaseBinding(approvedRelease);
 const now=()=>{const n=clock();if(!int(n))fail();return n};
 const checkRelease=b=>{if(canonical(releaseBinding(b.release))!==canonical(approvedRelease))fail('SAFETY_RELEASE_MISMATCH')};
 async function authorized(b){
  record(b,['actor','accountId','sessionId','deviceId','recoveryEpoch','tokenDigest','action','scope','commandHash','approvalRef','release']);
  if(![b.actor,b.accountId,b.sessionId,b.deviceId,b.scope].every(id)||!int(b.recoveryEpoch)||!sha(b.tokenDigest)||!sha(b.commandHash)||!actions.has(b.action)||b.approvalRef!==null&&!id(b.approvalRef))fail();
  const actor={subject:b.actor,accountId:b.accountId,sessionId:b.sessionId,deviceId:b.deviceId,recoveryEpoch:b.recoveryEpoch,tokenDigest:b.tokenDigest};
  const current=await identity.verify(actor),p=await policy({operation:'authorize',binding:b});
  record(p,['allowed','actor','accountId','action','scope','commandHash','revoked','expiresAt','approvalId','approver','approverAccountId','approverRevoked','approverSession']);
  if(p.allowed!==true||p.revoked!==false||p.actor!==b.actor||p.accountId!==b.accountId||p.action!==b.action||p.scope!==b.scope||p.commandHash!==b.commandHash||!int(p.expiresAt)||p.expiresAt<=now())fail();
  let expiresAt=Math.min(p.expiresAt,current.expiresAt,now()+900);
  if(dual.has(b.action)){
   if(!id(p.approvalId)||!id(p.approver)||!id(p.approverAccountId)||p.approverRevoked!==false||[b.actor,b.accountId].includes(p.approver)||[b.actor,b.accountId].includes(p.approverAccountId)||!p.approverSession||p.approverSession.subject!==p.approver||p.approverSession.accountId!==p.approverAccountId)fail('SAFETY_SECOND_APPROVER_REQUIRED');
   const second=await identity.verify(p.approverSession);expiresAt=Math.min(expiresAt,second.expiresAt);
  }
  const fresh=await identity.verify(actor);expiresAt=Math.min(expiresAt,fresh.expiresAt);if(expiresAt<=now())fail();
  const {approverSession,...result}=p;return {...result,expiresAt};
 }
 async function effect(operation,b,key,work){
  if(!sha(key))fail();
  const c=await pool.connect(),bindingHash=safetyDigest(b);
  try{
   await c.query('BEGIN');await c.query("SET LOCAL lock_timeout='3s'");await c.query('SELECT pg_advisory_xact_lock(hashtextextended($1,0))',['liftd:safety-owner:'+operation+':'+key]);
   const row=(await c.query('SELECT binding_hash,result FROM liftd_safety_owner.receipts WHERE operation=$1 AND effect_key=$2',[operation,key])).rows[0];
   if(row){if(row.binding_hash!==bindingHash)fail('SAFETY_EFFECT_CONFLICT',409);await c.query('COMMIT');return row.result}
   const result=await work();await c.query('INSERT INTO liftd_safety_owner.receipts(operation,effect_key,binding_hash,binding,result,recorded_at) VALUES($1,$2,$3,$4,$5,$6)',[operation,key,bindingHash,b,result,now()]);await c.query('COMMIT');return result;
  }catch(e){await c.query('ROLLBACK').catch(()=>{});throw e}finally{c.release()}
 }
 async function recoveryPermission(operation,b){const p=await policy({operation:'authorize_recovery',binding:{operation,...b}});record(p,['approved','bindingHash','expiresAt','actorSession','approverSession']);if(p.approved!==true||p.bindingHash!==safetyDigest({operation,...b})||!int(p.expiresAt)||p.expiresAt<=now()||p.expiresAt>now()+900||!p.actorSession||!p.approverSession||p.actorSession.subject===p.approverSession.subject||p.actorSession.accountId===p.approverSession.accountId)fail('SAFE_RECOVERY_UNAUTHORIZED');const [actor,approver]=await Promise.all([identity.verify(p.actorSession),identity.verify(p.approverSession)]);if(Math.min(actor.expiresAt,approver.expiresAt,p.expiresAt)<=now())fail('SAFE_RECOVERY_UNAUTHORIZED')}
 async function perform(operation,b){
  checkRelease(b);
  if(operation==='authorize')return authorized(b);
  if(operation==='roster'){record(b,['release']);const v=await policy({operation,binding:b});record(v,['primary','backup','supervisor','coverageStart','coverageEnd']);validateDutyCoverage(v,now());return v}
  if(operation==='worker_authorize'){record(b,['release','kind','caseId']);if(!['incident','support'].includes(b.kind)||!id(b.caseId))fail();const v=await policy({operation,binding:b});record(v,['subject','action','subjectId','expiresAt','revoked']);if(!id(v.subject)||v.action!=='safety.escalate'||v.subjectId!==b.caseId||v.revoked!==false||!int(v.expiresAt)||v.expiresAt<=now()||v.expiresAt>now()+300)fail();return v}
  if(operation==='audit'){record(b,['release','eventId','event']);if(!sha(b.eventId)||safetyDigest(b.event)!==b.eventId||Buffer.byteLength(canonical(b.event))>4096||!['SAFE-INCIDENT','SAFE-SUPPORT','SAFE-ESCALATION','SAFE-OPERATOR','SAFE-DRILL'].includes(b.event?.gate))fail();
   return effect(operation,b,b.eventId,async()=>({eventId:b.eventId,receiptId:'audit_'+b.eventId,accepted:true}));}
  if(operation==='deliver'){
   record(b,['release','kind','caseId','target','stage','severity','deliveryKey']);if(!['incident','support'].includes(b.kind)||!id(b.caseId)||!id(b.target)||![0,1,2].includes(b.stage)||!['critical','high','routine'].includes(b.severity)||b.deliveryKey!==safetyDigest({kind:b.kind,caseId:b.caseId,target:b.target,stage:b.stage}))fail();
   await perform('worker_authorize',{release:b.release,kind:b.kind,caseId:b.caseId});
   const roster=await perform('roster',{release:b.release});if([roster.primary,roster.backup,roster.supervisor][b.stage]!==b.target)fail('SAFETY_DUTY_CHANGED');
   return effect(operation,b,b.deliveryKey,async()=>{const v=await delivery({operation,binding:b,idempotencyKey:b.deliveryKey});record(v,['deliveryKey','receiptId','target','delivered']);if(v.deliveryKey!==b.deliveryKey||v.target!==b.target||!id(v.receiptId)||v.delivered!==true)fail('SAFE_DELIVERY_UNCONFIRMED',503);return v});
  }
  if(operation==='worker_alert'){
   record(b,['release','worker','event','count','key']);if(!['dispatch','notifications','reputation','safety'].includes(b.worker)||!['worker_failed','delivery_failure','ack_overdue'].includes(b.event)||!int(b.count)||b.count<1||!sha(b.key))fail();
   // The key binds the incident type and time window. Count can change; send
   // only the first aggregate observation in that window (no case or PII).
   const normalized={release:b.release,worker:b.worker,event:b.event,key:b.key};
   return effect(operation,normalized,b.key,async()=>{const v=await delivery({operation,binding:b,idempotencyKey:b.key});record(v,['key','receiptId','accepted']);if(v.key!==b.key||!id(v.receiptId)||v.accepted!==true)fail('SAFETY_ALERT_UNCONFIRMED',503);return v});
  }
  if(operation==='drill'){
   record(b,['release','incidentId','commandId','approvalId','expectedGeneration','plan']);
   if(b.release.environment!=='testnet'||![b.incidentId,b.commandId,b.approvalId].every(id)||!int(b.expectedGeneration)||b.plan?.environment!=='isolated_testnet'||b.plan.livePassengers!==false||b.plan.emergencyServicesContact!==false||b.plan.releaseId!==b.release.releaseSha)fail('SAFE_DRILL_UNAUTHORIZED');
   await recoveryPermission(operation,b);
   return effect(operation,b,safetyDigest({release:b.release,incidentId:b.incidentId,commandId:b.commandId}),async()=>{const v=await recovery({operation,binding:b});if(v?.executed!==true||v.isolated!==true||!id(v.drillReceiptId))fail('SAFE_DRILL_UNVERIFIED',503);return v})
  }
  if(operation==='verify_restore'){if(!id(b.incidentId)||!id(b.approvalId)||!int(b.generation??b.expectedGeneration))fail();await recoveryPermission(operation,b);const v=await recovery({operation,binding:b});record(v,['dataIntact','holdsIntact','imageVerified','criticalOpenFindings','releaseSha','configDigest','generation','evidenceDigest']);if(v.dataIntact!==true||v.holdsIntact!==true||v.imageVerified!==true||v.criticalOpenFindings!==0||v.releaseSha!==b.release.releaseSha||v.configDigest!==b.release.configDigest||v.generation!==(b.generation??b.expectedGeneration)||!sha(v.evidenceDigest))fail('SAFE_RECOVERY_UNVERIFIED',503);return v}
  fail();
 }
 return Object.freeze({async handle(q){record(q,['schema','operation','nonce','binding']);if(q.schema!=='liftd-safety/v1'||!ops.has(q.operation)||typeof q.nonce!=='string'||!/^[A-Za-z0-9_-]{32}$/.test(q.nonce))fail();const result=await perform(q.operation,q.binding),t=now(),payload=Buffer.from(JSON.stringify({schema:'liftd-safety-receipt/v1',owner:'LIFTdSafetyAuthority',operation:q.operation,nonce:q.nonce,bindingHash:safetyDigest(q.binding),issuedAt:t,expiresAt:t+30,result}));return {payload:payload.toString('base64url'),signature:sign(null,payload,key).toString('base64url')}}})
}
export async function serveSafetyAuthority({owner,credential,ready=async()=>true,port=8085,host='127.0.0.1'}){
 if(host!=='127.0.0.1'||!owner?.handle||typeof credential!=='string'||!/^[A-Za-z0-9_-]{43}$/.test(credential))fail('SAFETY_CONFIGURATION_REQUIRED',503);
 const server=createServer({maxHeaderSize:8192},async(req,res)=>{
  const abort=new AbortController(),timer=setTimeout(()=>abort.abort(),15000);req.once('aborted',()=>abort.abort());
  const send=(status,value)=>{if(res.destroyed||res.headersSent)return;res.writeHead(status,{'content-type':'application/json','cache-control':'no-store','connection':'close','x-content-type-options':'nosniff'});res.end(JSON.stringify(value))};
  try{await runInRequest(abort.signal,async()=>{
   if(req.headers.origin||req.headers.cookie||!timingSafeEqual(hash(req.headers.authorization??''),hash('Bearer '+credential)))return send(403,{error:'DENIED'});
   if(req.url==='/internal/ready'&&req.method==='GET'){const ok=await ready();return send(ok?200:503,{ready:ok})}
   if(req.url!=='/v1/liftd/safety/execute'||req.method!=='POST'||req.headers['content-type']!=='application/json')return send(404,{error:'NOT_FOUND'});
   let size=0;const chunks=[];for await(const part of req){size+=part.length;if(size>65536)return send(413,{error:'TOO_LARGE'});chunks.push(part);abort.signal.throwIfAborted()}
   const result=await owner.handle(JSON.parse(Buffer.concat(chunks).toString('utf8')));abort.signal.throwIfAborted();return send(200,result)
  })}catch(e){send(e instanceof AuthError?e.status:503,{error:'SAFETY_AUTHORITY_UNAVAILABLE'})}finally{clearTimeout(timer)}
 });
 server.requestTimeout=15000;server.headersTimeout=5000;server.maxConnections=16;server.maxRequestsPerSocket=1;
 await new Promise((resolve,reject)=>{server.once('error',reject);server.listen(port,host,()=>{server.off('error',reject);resolve()})});return {address:server.address(),stop:()=>new Promise(resolve=>server.close(resolve))};
}
export async function startSafetyAuthority(config,{transport=fetch,port=8085}={}){
 const u=new URL(config.databaseUrl);if(!['postgres:','postgresql:'].includes(u.protocol)||u.searchParams.get('sslmode')!=='verify-full'||[...u.searchParams.keys()].some(k=>k!=='sslmode')||!u.password)fail('SAFETY_CONFIGURATION_REQUIRED',503);
 u.searchParams.delete('sslmode');const pool=createDatabasePool({connectionString:u.href,ssl:{rejectUnauthorized:true,...(config.databaseCa?{ca:config.databaseCa}:{})},enableChannelBinding:true,statement_timeout:10000,idle_in_transaction_session_timeout:15000});
 try{
  const providers=[config.policy,config.delivery,config.recovery];
  if(new Set(providers.map(x=>new URL(x.endpoint).origin)).size!==3||new Set([config.credential,...providers.map(x=>x.credential)]).size!==4)fail('SEPARATE_AUTHORITY_REQUIRED',503);
  const [policy,delivery,recovery]=providers.map(p=>createProviderClient(p,{media:'application/json',transport,timeoutMs:config.timeoutMs}));
  const identity=createIdentityOwner(config.identity,{transport,timeoutMs:config.timeoutMs});
  const owner=createIndependentSafetyAuthority({pool,privateKey:config.privateKey,identity,policy:policy.call,delivery:delivery.call,recovery:recovery.call,approvedRelease:config.approvedRelease});
  const ready=async()=>{try{const p=(await pool.query("SELECT current_user AS role,rolsuper,rolcreatedb,rolcreaterole,has_schema_privilege(current_user,'liftd_safety_owner','CREATE') AS can_create,has_table_privilege(current_user,'liftd_safety_owner.receipts','UPDATE,DELETE,TRUNCATE') AS can_mutate FROM pg_roles WHERE rolname=current_user")).rows[0];return !!p&&/^liftd_safety_[a-z0-9_]+$/.test(p.role)&&!p.rolsuper&&!p.rolcreatedb&&!p.rolcreaterole&&!p.can_create&&!p.can_mutate&&await identity.ready()&&await policy.ready()&&await delivery.ready()&&await recovery.ready()}catch{return false}};
  if(!await ready())fail('SAFETY_AUTHORITY_NOT_READY',503);const server=await serveSafetyAuthority({owner,credential:config.credential,ready,port});return {async stop(){await server.stop();await pool.end()}}
 }catch(e){await pool.end();throw e}
}
