import {createPrivateKey,createPublicKey,sign,verify,createHash,timingSafeEqual} from 'node:crypto';
import {createServer} from 'node:http';
import {AuthError,record} from './auth.mjs';
import {canonical} from './canonical.mjs';
import {digest} from './privacy-erasure.mjs';
import {assertPrivacyGovernance,assertRetentionPolicy,verifyErasureReceipts} from './privacy-operations-controls.mjs';
import {createDatabasePool} from './postgres-store.mjs';
import {createIdentityOwner} from './identity-owner.mjs';
import {createProviderClient,runInRequest} from './runtime-provider.mjs';
const fail=(code='PRIVACY_AUTHORITY_DENIED',status=403)=>{throw new AuthError(code,status)};
const id=x=>typeof x==='string'&&/^[A-Za-z0-9_-]{1,128}$/.test(x);
const sha=x=>typeof x==='string'&&/^[a-f0-9]{64}$/.test(x);
const num=x=>Number.isSafeInteger(x)&&x>=0;
const hash=x=>createHash('sha256').update(x).digest();
const pub=x=>x?.type==='public'?x:createPublicKey(x);
const keyId=x=>pub(x).export({type:'spki',format:'der'}).toString('hex');
export function createIndependentPrivacyAuthority({pool,privateKey,identity,policy,processors,alert,approvedRelease,requiredProviders,providerKeys,legalKey,privacyKey,clock=()=>Math.floor(Date.now()/1000)}){
 const key=createPrivateKey(privateKey),legal=pub(legalKey),privacy=pub(privacyKey);
 if(!pool?.connect||!identity?.verify||typeof policy!=='function'||typeof alert!=='function'||!Array.isArray(requiredProviders)||!processors||!providerKeys||key.asymmetricKeyType!=='ed25519'||legal.asymmetricKeyType!=='ed25519'||privacy.asymmetricKeyType!=='ed25519')fail('PRIVACY_CONFIGURATION_REQUIRED',503);
 const pins=[keyId(createPublicKey(key)),keyId(legal),keyId(privacy),...requiredProviders.map(p=>keyId(providerKeys[p.providerId]))];
 if(new Set(pins).size!==pins.length||new Set(requiredProviders.map(p=>p.providerId)).size!==requiredProviders.length||requiredProviders.some(p=>!id(p.providerId)||typeof processors[p.providerId]!=='function')||['backup','replica','provider'].some(k=>!requiredProviders.some(p=>p.kind===k)))fail('PRIVACY_INVENTORY_INVALID');
 const now=()=>{const n=clock();if(!num(n))fail();return n};
 function approval(v,binding){
  record(v,['payload','legalSignature','privacySignature']);const p=v.payload;
  record(p,['bindingHash','legalApprover','privacyApprover','policyDigest','approvalDigest','issuedAt','expiresAt','approved']);
  const bytes=Buffer.from(canonical(p));
  if(p.bindingHash!==digest(binding)||p.approved!==true||!id(p.legalApprover)||!id(p.privacyApprover)||p.legalApprover===p.privacyApprover||!sha(p.policyDigest)||!sha(p.approvalDigest)||!num(p.issuedAt)||p.issuedAt>now()||!num(p.expiresAt)||p.expiresAt<=now()||p.expiresAt-p.issuedAt>900||!verify(null,bytes,legal,Buffer.from(v.legalSignature,'base64'))||!verify(null,bytes,privacy,Buffer.from(v.privacySignature,'base64')))fail('PRIVACY_INDEPENDENT_APPROVAL_REQUIRED');
  return p
 }
 const baseCheck=b=>{if(canonical(b.release)!==canonical(approvedRelease))fail('PRIVACY_RELEASE_MISMATCH')};
 async function governance(){
  const v=await policy({operation:'governance',binding:{release:approvedRelease}});record(v,['governance','policy','approval']);
  const p=assertRetentionPolicy(v.policy,now());assertPrivacyGovernance(v.governance);
  const proof=approval(v.approval,{release:approvedRelease,policy:v.policy,governance:v.governance,inventory:requiredProviders});
  if(proof.policyDigest!==p.digest||proof.legalApprover!==v.policy.legalApprover||proof.privacyApprover!==v.policy.privacyApprover||requiredProviders.some(x=>!v.governance.providers.some(y=>y.providerId===x.providerId)))fail('PRIVACY_GOVERNANCE_MISMATCH');
  return {governance:v.governance,policy:v.policy,inventoryDigest:digest(requiredProviders)}
 }
 const tx=async fn=>{const c=await pool.connect();try{await c.query('BEGIN');await c.query("SET LOCAL lock_timeout='3s'");const v=await fn(c);await c.query('COMMIT');return v}catch(e){await c.query('ROLLBACK').catch(()=>{});throw e}finally{c.release()}};
 const rowFor=(c,ref)=>c.query('SELECT * FROM liftd_privacy_owner.tombstones WHERE route_ref=$1',[ref]).then(x=>x.rows[0]);
 async function perform(op,b){
  baseCheck(b);
  if(op==='governance'){record(b,['release']);return governance()}
  if(op==='authorize'){
   const {principal,release,...binding}=b;
   if(!principal||!id(principal.subject)||!id(principal.accountId)||!sha(principal.tokenDigest)||!id(binding.tripId)||!id(binding.requestId)||!id(binding.subjectRef)||!num(binding.revision)||!['read','fulfill','hold','deny'].includes(binding.action)||[principal.subject,principal.accountId].includes(binding.subjectRef))fail();
   const first=await identity.verify(principal);const v=await policy({operation:'authorize',binding:b});record(v,['allowed','bindingHash','expiresAt']);const fresh=await identity.verify(principal);
   if(v.allowed!==true||v.bindingHash!==digest(b)||!num(v.expiresAt)||v.expiresAt<=now())fail('PRIVACY_OPERATOR_DENIED');
   return {allowed:true,bindingHash:digest({principal,...binding}),expiresAt:Math.min(v.expiresAt,first.expiresAt,fresh.expiresAt)}
  }
  if(op==='hold'){const {release,...binding}=b;if(!binding.principal||!sha(binding.principal.tokenDigest)||!id(binding.tripId)||!id(binding.holdId)||!['place','release'].includes(binding.action)||!num(binding.reviewDue))fail();await identity.verify(binding.principal);const v=approval(await policy({operation:'hold',binding:b}),b);await identity.verify(binding.principal);return {...v,bindingHash:digest(binding)}}
  if(op==='status'){record(b,['release','routeRef','bindingHash']);if(!id(b.routeRef)||!sha(b.bindingHash))fail();const row=await rowFor(pool,b.routeRef);if(row&&row.binding_hash!==b.bindingHash)fail('PRIVACY_TOMBSTONE_CONFLICT');return {routeRef:b.routeRef,bindingHash:b.bindingHash,erased:!!row}}
  if(op==='tombstone'){
   record(b,['release','bindingHash','routeRef','subjectRef','requestRef','restoring']);if(!sha(b.bindingHash)||![b.routeRef,b.subjectRef,b.requestRef].every(id)||typeof b.restoring!=='boolean')fail();
   return tx(async c=>{await c.query('SELECT pg_advisory_xact_lock(hashtextextended($1,0))',['privacy:'+b.routeRef]);let row=await rowFor(c,b.routeRef);
    if(row){if(row.binding_hash!==b.bindingHash||row.subject_ref!==b.subjectRef)fail('PRIVACY_TOMBSTONE_CONFLICT')}
    else{const p=await policy({operation:'authorize_tombstone',binding:b});record(p,['allowed','bindingHash','expiresAt']);if(p.allowed!==true||p.bindingHash!==digest(b)||!num(p.expiresAt)||p.expiresAt<=now())fail('PRIVACY_ERASURE_DENIED');row=(await c.query('INSERT INTO liftd_privacy_owner.tombstones(route_ref,binding_hash,subject_ref,receipt_id,recorded_at) VALUES($1,$2,$3,$4,$5) RETURNING *',[b.routeRef,b.bindingHash,b.subjectRef,'tomb_'+b.bindingHash,now()])).rows[0]}
    return {routeRef:row.route_ref,bindingHash:row.binding_hash,receiptId:row.receipt_id}
   })
  }
  if(op==='erasure'){
   record(b,['release','routeRef','bindingHash','subjectRef','requestRef']);const row=await rowFor(pool,b.routeRef);if(!row||row.binding_hash!==b.bindingHash||row.subject_ref!==b.subjectRef||b.requestRef!=='erase_'+b.bindingHash)fail();
   // Processors must implement idempotency against this permanent scoped request key.
   const receipts=await Promise.all(requiredProviders.map(p=>processors[p.providerId]({operation:'erase_location',binding:b,providerId:p.providerId,kind:p.kind,idempotencyKey:digest({provider:p.providerId,request:b.requestRef})})));
   verifyErasureReceipts({subjectRef:b.subjectRef,requestRef:b.requestRef,receipts,requiredProviders,providerKeys,now:now()});
   if(receipts.some(x=>x.digest!==b.bindingHash)||new Set(receipts.map(x=>x.receiptId)).size!==receipts.length)fail('PRIVACY_ERASURE_BINDING_INVALID');
   return {receipts}
  }
  if(op==='alert'){
   record(b,['release','alertId','code','count']);if(!sha(b.alertId)||!['PRIVACY_SWEEP_FAILURE','PRIVACY_REQUEST_OVERDUE','PRIVACY_ERASURE_PENDING'].includes(b.code)||!num(b.count)||b.count<1||b.count>1000000)fail();
   return tx(async c=>{await c.query('SELECT pg_advisory_xact_lock(hashtextextended($1,0))',['privacy:alert:'+b.alertId]);const row=(await c.query('SELECT * FROM liftd_privacy_owner.alerts WHERE alert_id=$1',[b.alertId])).rows[0];if(row){if(row.binding_hash!==digest(b))fail('PRIVACY_ALERT_CONFLICT');return row.receipt}const v=await alert({operation:'alert',binding:b,idempotencyKey:b.alertId});record(v,['alertId','receiptId','accepted']);if(v.alertId!==b.alertId||!id(v.receiptId)||v.accepted!==true)fail('PRIVACY_ALERT_UNCONFIRMED');await c.query('INSERT INTO liftd_privacy_owner.alerts VALUES($1,$2,$3)',[b.alertId,digest(b),v]);return v})
  }fail()
 }
 return Object.freeze({async handle(q){record(q,['schema','operation','nonce','binding']);if(q.schema!=='liftd-privacy/v1'||typeof q.nonce!=='string'||!/^[A-Za-z0-9_-]{32}$/.test(q.nonce))fail();const result=await perform(q.operation,q.binding);const t=now(),payload=Buffer.from(JSON.stringify({schema:'liftd-privacy-receipt/v1',operation:q.operation,nonce:q.nonce,bindingHash:digest(q.binding),issuedAt:t,expiresAt:t+30,result}));return {payload:payload.toString('base64url'),signature:sign(null,payload,key).toString('base64url')}},ready:async()=>{try{await governance();return true}catch{return false}}})
}
export async function servePrivacyAuthority({owner,credential,port=8086,ready=owner.ready}){
 if(!owner?.handle||typeof credential!=='string'||!/^[A-Za-z0-9_-]{43}$/.test(credential))fail('PRIVACY_CONFIGURATION_REQUIRED',503);
 const server=createServer({maxHeaderSize:8192},async(req,res)=>{
  const controller=new AbortController(),timer=setTimeout(()=>controller.abort(),15000);
  const send=(status,value)=>{if(res.destroyed||res.headersSent)return;res.writeHead(status,{'content-type':'application/json','cache-control':'no-store','connection':'close','x-content-type-options':'nosniff'});res.end(JSON.stringify(value))};
  try{await runInRequest(controller.signal,async()=>{
   if(req.headers.origin||req.headers.cookie||!timingSafeEqual(hash(req.headers.authorization??''),hash('Bearer '+credential)))return send(403,{error:'DENIED'});
   if(req.method==='GET'&&req.url==='/internal/ready'){const ok=await ready();return send(ok?200:503,{ready:ok})}
   if(req.method!=='POST'||req.url!=='/v1/liftd/privacy/execute'||req.headers['content-type']!=='application/json')return send(404,{error:'NOT_FOUND'});
   let n=0;const chunks=[];for await(const part of req){n+=part.length;if(n>65536)return send(413,{error:'TOO_LARGE'});chunks.push(part);controller.signal.throwIfAborted()}
   const result=await owner.handle(JSON.parse(new TextDecoder('utf-8',{fatal:true}).decode(Buffer.concat(chunks))));controller.signal.throwIfAborted();return send(200,result)
  })}catch(e){send(e instanceof AuthError?e.status:503,{error:'PRIVACY_AUTHORITY_UNAVAILABLE'})}finally{clearTimeout(timer)}
 });
 server.requestTimeout=15000;server.headersTimeout=5000;server.maxConnections=16;server.maxRequestsPerSocket=1;
 await new Promise((resolve,reject)=>{server.once('error',reject);server.listen(port,'127.0.0.1',()=>{server.off('error',reject);resolve()})});return {address:server.address(),stop:()=>new Promise(resolve=>server.close(resolve))}
}
export async function startPrivacyAuthority(config,{transport=fetch,port=8086}={}){
 const u=new URL(config.databaseUrl);if(!['postgres:','postgresql:'].includes(u.protocol)||u.searchParams.get('sslmode')!=='verify-full'||[...u.searchParams.keys()].some(k=>k!=='sslmode')||!u.password||!/^liftd_privacy_[a-z0-9_]+$/.test(u.username))fail('PRIVACY_CONFIGURATION_REQUIRED',503);
 u.searchParams.delete('sslmode');const pool=createDatabasePool({connectionString:u.href,ssl:{rejectUnauthorized:true,...(config.databaseCa?{ca:config.databaseCa}:{})},enableChannelBinding:true,statement_timeout:10000,idle_in_transaction_session_timeout:15000});
 try{
  const cfg=[config.policy,config.alert,...Object.values(config.processors)];if(new Set(cfg.map(x=>new URL(x.endpoint).origin)).size!==cfg.length||new Set([config.credential,...cfg.map(x=>x.credential)]).size!==cfg.length+1)fail('SEPARATE_AUTHORITY_REQUIRED');
  const provider=p=>createProviderClient(p,{media:'application/json',transport,timeoutMs:config.timeoutMs});
  const identity=createIdentityOwner(config.identity,{transport,timeoutMs:config.timeoutMs}),policy=provider(config.policy),alert=provider(config.alert),processors=Object.fromEntries(Object.entries(config.processors).map(([k,v])=>[k,provider(v).call]));
  const owner=createIndependentPrivacyAuthority({...config,pool,identity,policy:policy.call,alert:alert.call,processors});
  const ready=async()=>{try{const p=(await pool.query("SELECT current_user AS role,rolsuper,rolcreatedb,rolcreaterole,has_schema_privilege(current_user,'liftd_privacy_owner','CREATE') AS can_create,has_table_privilege(current_user,'liftd_privacy_owner.tombstones','UPDATE,DELETE,TRUNCATE') AS can_mutate FROM pg_roles WHERE rolname=current_user")).rows[0];return !!p&&p.role===u.username&&!p.rolsuper&&!p.rolcreatedb&&!p.rolcreaterole&&!p.can_create&&!p.can_mutate&&await identity.ready()&&await policy.ready()&&await alert.ready()&&await owner.ready()}catch{return false}};
  if(!await ready())fail('PRIVACY_AUTHORITY_NOT_READY',503);const service=await servePrivacyAuthority({owner,credential:config.credential,port,ready});return {async stop(){await service.stop();await pool.end()}}
 }catch(e){await pool.end();throw e}
}
