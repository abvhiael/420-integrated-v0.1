import {createHash,createHmac,createCipheriv,createDecipheriv,randomBytes,timingSafeEqual,createPrivateKey,sign} from 'node:crypto';
import {createServer} from 'node:http';
import {AuthError,record} from './auth.mjs';
import {canonical} from './canonical.mjs';
import {validateUpload,evidenceKinds,MAX_EVIDENCE_BYTES} from './private-evidence-vault.mjs';
import {createVaultMalwareScanner} from './vault-malware-scanner.mjs';
import {createDatabasePool} from './postgres-store.mjs';

const fail=(code='VAULT_UNAVAILABLE',status=503)=>{throw new AuthError(code,status)};
const id=x=>typeof x==='string'&&/^[A-Za-z0-9_-]{1,128}$/.test(x);
const integer=x=>Number.isSafeInteger(x)&&x>=0;
const opaque=x=>typeof x==='string'&&/^[A-Za-z0-9_-]{43}$/.test(x);
const hash=x=>createHash('sha256').update(x).digest('hex');
const fresh=()=>randomBytes(32).toString('base64url');
const same=(a,b)=>canonical(a)===canonical(b);
const sameSecret=(a,b)=>typeof a==='string'&&timingSafeEqual(Buffer.from(hash(a),'hex'),Buffer.from(hash(b),'hex'));
const media=new Set(['application/pdf','image/jpeg','image/png']);
const identityFields=['driverId','accountId','vehicleId','kind','expiresAt'];
function documentBinding(b){
 const x=Object.fromEntries(identityFields.map(k=>[k,b?.[k]]));
 if(![x.driverId,x.accountId,x.vehicleId].every(id)||!evidenceKinds.includes(x.kind)||!integer(x.expiresAt))fail('INVALID_BINDING',400);
 return x;
}
function exactDocumentBinding(b){record(b,identityFields);return documentBinding(b)}
function origin(value){
 let u;try{u=new URL(value)}catch{fail()}
 if(u.protocol!=='https:'||u.username||u.password||u.pathname!=='/'||u.search||u.hash)fail();
 return u.origin;
}
function key(raw){if(typeof raw!=='string')fail();const k=Buffer.from(raw,'base64');if(k.length!==32||k.toString('base64')!==raw)fail();return k}
function verifySessionBinding(b,now){
 if(!id(b.sessionId)||!integer(b.sessionExpiresAt)||b.sessionExpiresAt<=now)fail('SESSION_EXPIRED',403);
}
function documentFormat(bytes,type){
 if(type==='application/pdf')return bytes.subarray(0,5).equals(Buffer.from('%PDF-'));
 if(type==='image/png')return bytes.subarray(0,8).equals(Buffer.from([137,80,78,71,13,10,26,10]));
 if(type==='image/jpeg')return bytes.length>=4&&bytes[0]===255&&bytes[1]===216&&bytes.at(-2)===255&&bytes.at(-1)===217;
 return false;
}
/** Independently managed owner; LIFTd never holds encryption/capability keys or SQL credentials. */
export function createPrivateEvidenceAuthority({config,pool,scanner,clock=()=>Math.floor(Date.now()/1000)}){
 if(!pool?.connect||!pool?.query||!config||!id(config.activeKey)||!config.keys||typeof clock!=='function')fail();
 const publicOrigin=origin(config.publicOrigin),applicationOrigin=origin(config.applicationOrigin);
 if(publicOrigin===applicationOrigin)fail('INDEPENDENT_VAULT_ORIGIN_REQUIRED');
 const keys=new Map(Object.entries(config.keys).map(([name,k])=>{if(!id(name))fail();return [name,key(k)]}));
 if(!keys.has(config.activeKey))fail();
 const signer=config.proofSigningKey?createPrivateKey(config.proofSigningKey):null;if(signer&&signer.asymmetricKeyType!=='ed25519')fail();
 const capabilityKey=key(config.capabilityKey);
 if([...keys.values()].some(k=>k.equals(capabilityKey)))fail('SEPARATE_VAULT_KEYS_REQUIRED');
 const capability=id=>createHmac('sha256',capabilityKey).update('liftd-evidence:'+id).digest('base64url');
 const now=()=>{const n=clock();if(!integer(n))fail();return n};
 const expires=(b,t)=>Math.min(t+60,b.sessionExpiresAt,b.expiresAt);
 async function transaction(work){
  const db=await pool.connect();
  try{await db.query('BEGIN');await db.query("SET LOCAL lock_timeout='3s'");const result=await work(db);await db.query('COMMIT');return result}
  catch(e){try{await db.query('ROLLBACK')}catch{}throw e}finally{db.release()}
 }
 const aad=row=>Buffer.from(canonical({privateRef:row.private_ref,binding:row.binding,sha256:row.sha256,size:Number(row.size),mediaType:row.media_type,keyId:row.key_id}));
 function seal(ref,binding,bytes,type,digest){
  const row={private_ref:ref,binding,sha256:digest,size:bytes.length,media_type:type,key_id:config.activeKey};
  const iv=randomBytes(12),cipher=createCipheriv('aes-256-gcm',keys.get(row.key_id),iv);cipher.setAAD(aad(row));
  const ciphertext=Buffer.concat([cipher.update(bytes),cipher.final()]);return {...row,iv,tag:cipher.getAuthTag(),ciphertext};
 }
 function open(row){
  const k=keys.get(row.key_id);if(!k)fail('VAULT_KEY_UNAVAILABLE');
  let plain;try{const decipher=createDecipheriv('aes-256-gcm',k,row.iv);decipher.setAAD(aad(row));decipher.setAuthTag(row.tag);plain=Buffer.concat([decipher.update(row.ciphertext),decipher.final()])}catch{fail('VAULT_INTEGRITY_FAILURE')}
  if(plain.length!==Number(row.size)||hash(plain)!==row.sha256||!documentFormat(plain,row.media_type)){plain.fill(0);fail('VAULT_INTEGRITY_FAILURE')}
  return plain;
 }
 async function scan(bytes,type,digest){if(scanner&&await scanner(bytes,type,digest)!==true)fail('VAULT_DOCUMENT_QUARANTINED',403)}
 async function scanExisting(doc){const plain=open(doc);try{await scan(plain,doc.media_type,doc.sha256)}finally{plain.fill(0)}}
 const active=(row,b,t)=>row&&same(row.binding,b)&&row.revoked_at===null&&b.expiresAt>t;
 const audit=(db,operation,ref,b,t)=>db.query('INSERT INTO liftd_evidence.audit(operation,private_ref,binding,occurred_at) VALUES($1,$2,$3,$4)',[operation,ref,JSON.stringify(b),t]);
 const getDoc=async(db,ref,lock=false)=>(await db.query('SELECT * FROM liftd_evidence.documents WHERE private_ref=$1'+(lock?' FOR UPDATE':''),[ref])).rows[0];
 const getGrant=async(db,cap,lock=false)=>{
  if(!opaque(cap))fail('CAPABILITY_DENIED',403);
  const g=(await db.query('SELECT * FROM liftd_evidence.grants WHERE capability_digest=$1'+(lock?' FOR UPDATE':''),[hash(cap)])).rows[0];
  if(!g||g.consumed_at!==null||Number(g.valid_until)<=now())fail('CAPABILITY_DENIED',403);
  return g;
 };
 function grantResponse(g){
  return {url:publicOrigin+'/v1/evidence/'+(g.operation==='upload'?'upload':'review'),capability:capability(g.grant_id),validUntil:Number(g.valid_until),singleUse:true,encrypted:true};
 }
 async function insertGrant(db,operation,b,ref,commandKey,t){
  const grantId=fresh(),validUntil=expires(b,t);
  if(validUntil<=t)fail('SESSION_EXPIRED',403);
  return (await db.query('INSERT INTO liftd_evidence.grants(grant_id,capability_digest,operation,binding,command_key,private_ref,valid_until) VALUES($1,$2,$3,$4,$5,$6,$7) RETURNING *',[grantId,hash(capability(grantId)),operation,JSON.stringify(b),commandKey,ref,validUntil])).rows[0];
 }
 async function prepareUpload(b){
  record(b,['driverId','vehicleId','kind','expiresAt','expectedRevision','commandId','sha256','size','mediaType','accountId','sessionId','sessionExpiresAt']);
  const {accountId,sessionId,sessionExpiresAt,...input}=b;validateUpload(input);documentBinding(b);
  const t=now();verifySessionBinding(b,t);if(b.expiresAt<=t)fail('DOCUMENT_EXPIRED',403);
  const commandKey=hash(canonical({driverId:b.driverId,accountId,commandId:b.commandId}));
  const immutable=x=>{const {sessionExpiresAt,...stable}=x;return stable};
  return transaction(async db=>{
   await db.query('SELECT pg_advisory_xact_lock(hashtextextended($1,0))',['liftd:evidence:'+commandKey]);
   let g=(await db.query('SELECT * FROM liftd_evidence.grants WHERE command_key=$1 FOR UPDATE',[commandKey])).rows[0];
   if(g){
    if(g.operation!=='upload'||!same(immutable(g.binding),immutable(b)))fail('UPLOAD_COMMAND_CONFLICT',409);
    if(g.consumed_at!==null){
     const doc=await getDoc(db,g.private_ref,true);
     if(!active(doc,documentBinding(b),now()))fail('INVALID_PRIVATE_RECEIPT',403);
     await scanExisting(doc);if(!active(doc,doc.binding,now()))fail('INVALID_PRIVATE_RECEIPT',403);
     return {completed:true,encrypted:true,privateRef:doc.private_ref,sha256:doc.sha256,size:Number(doc.size),mediaType:doc.media_type};
    }
    if(Number(g.valid_until)>t&&Number(g.valid_until)<=expires(b,t))return grantResponse(g);
    const grantId=fresh();
    g=(await db.query('UPDATE liftd_evidence.grants SET grant_id=$2,capability_digest=$3,binding=$4,valid_until=$5 WHERE command_key=$1 RETURNING *',[commandKey,grantId,hash(capability(grantId)),JSON.stringify(b),expires(b,t)])).rows[0];
    return grantResponse(g);
   }
   return grantResponse(await insertGrant(db,'upload',b,null,commandKey,t));
  });
 }
 async function verifyReceipt(ref,b){
  const binding=exactDocumentBinding(b),doc=await getDoc(pool,ref);
  if(!active(doc,binding,now()))return {privateRef:ref,verified:false,encrypted:false,state:'INVALID'};
  await scanExisting(doc);if(!active(doc,doc.binding,now()))fail('INVALID_PRIVATE_RECEIPT',403);
  return {privateRef:ref,verified:true,encrypted:true,state:'ACTIVE',sha256:doc.sha256,size:Number(doc.size),mediaType:doc.media_type};
 }
 async function prepareReview(ref,b){
  record(b,[...identityFields,'revision','reviewerId','reviewerAccountId','sessionId','sessionExpiresAt']);
  const binding=documentBinding(b),t=now();verifySessionBinding(b,t);
  if(!id(b.reviewerId)||!id(b.reviewerAccountId)||b.reviewerId===b.driverId||b.reviewerAccountId===b.accountId||!integer(b.revision)||b.revision<1)fail('REVIEW_SCOPE_DENIED',403);
  return transaction(async db=>{
   const doc=await getDoc(db,ref,true);
   if(!active(doc,binding,now()))fail('INVALID_PRIVATE_RECEIPT',403);
   await scanExisting(doc);if(!active(doc,doc.binding,now()))fail('INVALID_PRIVATE_RECEIPT',403);
   return grantResponse(await insertGrant(db,'review',b,ref,null,now()));
  });
 }
 async function proof(input){
  record(input,['operation','nonce','binding','privateRef']);
  if(!id(input.nonce)||input.nonce.length<32||!['prepare_upload','verify_receipt','prepare_review'].includes(input.operation))fail('INVALID_VAULT_REQUEST',400);
  if(input.operation!=='prepare_upload'&&!id(input.privateRef))fail('INVALID_VAULT_REQUEST',400);
  if(input.operation==='prepare_upload'&&input.privateRef!==undefined)fail('INVALID_VAULT_REQUEST',400);
  const result=input.operation==='prepare_upload'?await prepareUpload(input.binding):input.operation==='verify_receipt'?await verifyReceipt(input.privateRef,input.binding):await prepareReview(input.privateRef,input.binding);
  const payload={operation:input.operation,nonce:input.nonce,binding:input.binding,...result};
  return signer?{payload,signature:sign(null,Buffer.from(canonical(payload)),signer).toString('base64')}:payload;
 }
 async function inspectUpload(cap,type){
  const g=await getGrant(pool,cap);
  if(g.operation!=='upload'||type!==g.binding.mediaType)fail('CAPABILITY_DENIED',403);
  return g.binding.size;
 }
 async function upload(cap,bytes,type){
  return transaction(async db=>{
   const g=await getGrant(db,cap,true),b=g.binding;
   if(g.operation!=='upload'||!Buffer.isBuffer(bytes)||type!==b.mediaType||bytes.length!==b.size||hash(bytes)!==b.sha256||!documentFormat(bytes,type))fail('DOCUMENT_INTEGRITY_MISMATCH',400);
   await scan(bytes,type,b.sha256);
   const t=now();if(Number(g.valid_until)<=t||b.expiresAt<=t)fail('CAPABILITY_DENIED',403);
   const ref=fresh(),binding=documentBinding(b),row=seal(ref,binding,bytes,type,b.sha256);
   await db.query('INSERT INTO liftd_evidence.documents(private_ref,binding,sha256,size,media_type,key_id,iv,tag,ciphertext,created_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)',[ref,JSON.stringify(binding),row.sha256,row.size,row.media_type,row.key_id,row.iv,row.tag,row.ciphertext,t]);
   await db.query('UPDATE liftd_evidence.grants SET consumed_at=$2,private_ref=$3 WHERE grant_id=$1',[g.grant_id,t,ref]);
   await audit(db,'UPLOAD',ref,binding,t);
   return {privateRef:ref};
  });
 }
 async function review(cap){
  return transaction(async db=>{
   const g=await getGrant(db,cap,true);
   if(g.operation!=='review')fail('CAPABILITY_DENIED',403);
   const doc=await getDoc(db,g.private_ref,true),t=now();
   if(Number(g.valid_until)<=t||!active(doc,documentBinding(g.binding),t))fail('CAPABILITY_DENIED',403);
   const bytes=open(doc);try{await scan(bytes,doc.media_type,doc.sha256);if(Number(g.valid_until)<=now()||!active(doc,documentBinding(g.binding),now()))fail('CAPABILITY_DENIED',403)}catch(e){bytes.fill(0);throw e}
   await db.query('UPDATE liftd_evidence.grants SET consumed_at=$2 WHERE grant_id=$1',[g.grant_id,t]);
   await audit(db,'REVIEW',doc.private_ref,g.binding,t);
   return {bytes,mediaType:doc.media_type};
  });
 }
 async function revoke(input){
  record(input,['privateRef','binding','commandId']);
  if(!id(input.privateRef)||!id(input.commandId))fail('INVALID_VAULT_REQUEST',400);
  const binding=exactDocumentBinding(input.binding);
  return transaction(async db=>{
   const doc=await getDoc(db,input.privateRef,true);
   if(!doc||!same(doc.binding,binding))fail('INVALID_PRIVATE_RECEIPT',403);
   if(doc.revoked_at!==null)return {revoked:true};
   const t=now();
   await db.query('UPDATE liftd_evidence.documents SET revoked_at=$2 WHERE private_ref=$1',[doc.private_ref,t]);
   await audit(db,'REVOKE',doc.private_ref,{...binding,commandId:input.commandId},t);
   return {revoked:true};
  });
 }
 async function ready(){
  try{
   const role=(await pool.query("SELECT current_user AS role,rolsuper,rolcreatedb,rolcreaterole FROM pg_roles WHERE rolname=current_user")).rows[0];
   if(!role||!/^liftd_evidence_[a-z0-9_]+$/.test(role.role)||role.rolsuper||role.rolcreatedb||role.rolcreaterole)return false;
   const p=(await pool.query("SELECT has_schema_privilege(current_user,'liftd_evidence','USAGE') AS use_schema,has_schema_privilege(current_user,'liftd_evidence','CREATE') AS create_schema,has_table_privilege(current_user,'liftd_evidence.documents','DELETE') AS delete_document,has_table_privilege(current_user,'liftd_evidence.audit','UPDATE') AS update_audit,has_table_privilege(current_user,'liftd_evidence.audit','DELETE') AS delete_audit,has_table_privilege(current_user,'liftd_evidence.documents','TRUNCATE') AS truncate_document,has_table_privilege(current_user,'liftd_evidence.grants','TRUNCATE') AS truncate_grants,has_table_privilege(current_user,'liftd_evidence.audit','TRUNCATE') AS truncate_audit")).rows[0];
   if(!p?.use_schema||p.create_schema||p.delete_document||p.update_audit||p.delete_audit||p.truncate_document||p.truncate_grants||p.truncate_audit)return false;
   const used=(await pool.query('SELECT DISTINCT key_id FROM liftd_evidence.documents')).rows;
   await pool.query('SELECT grant_id FROM liftd_evidence.grants LIMIT 0');
   return used.every(row=>keys.has(row.key_id));
  }catch{return false}
 }
 return Object.freeze({proof,inspectUpload,upload,review,revoke,ready,applicationOrigin,publicOrigin});
}
/** Loopback only. A separately approved TLS terminator exposes the exact public origin. */
export async function servePrivateEvidenceAuthority({authority,config,port=8082,host='127.0.0.1'}){
 if(host!=='127.0.0.1'||!opaque(config.credential)||!opaque(config.adminCredential)||config.credential===config.adminCredential||!await authority.ready())fail();
 let active=0;
 const server=createServer({maxHeaderSize:8192},async(req,res)=>{
  const route=req.url,origin=req.headers.origin,authorization=req.headers.authorization,method=req.method;
  const browser=route==='/v1/evidence/upload'||route==='/v1/evidence/review';
  const cors=browser&&origin===authority.applicationOrigin?{'access-control-allow-origin':origin,'vary':'Origin'}:{};
  const send=(status,data,type='application/json',extra={})=>{
   if(res.headersSent||res.destroyed)return;
   res.writeHead(status,{'content-type':type,'cache-control':'no-store','connection':'close','x-content-type-options':'nosniff','content-security-policy':"default-src 'none'; sandbox",'referrer-policy':'no-referrer',...cors,...extra});
   res.end(type==='application/json'?JSON.stringify(data):data);
  };
  if(active>=4){send(429,{error:'RATE_LIMITED'});return}
  active++;
  const read=async(max)=>{
   const chunks=[];let size=0;
   for await(const chunk of req){size+=chunk.length;if(size>max)fail('REQUEST_TOO_LARGE',413);chunks.push(chunk)}
   return Buffer.concat(chunks);
  };
  try{
   if(req.headers.cookie||req.headers['content-encoding']&&req.headers['content-encoding']!=='identity')fail('REQUEST_DENIED',403);
   if(browser){
    if(origin!==authority.applicationOrigin)fail('ORIGIN_DENIED',403);
    if(method==='OPTIONS'){
     const requested=String(req.headers['access-control-request-headers']??'').toLowerCase().split(',').map(x=>x.trim()).filter(Boolean);
     if(req.headers['access-control-request-method']!==(route.endsWith('/upload')?'POST':'GET')||requested.some(x=>!['authorization','content-type'].includes(x)))fail('ORIGIN_DENIED',403);
     send(200,{},'application/json',{'access-control-allow-methods':'GET, POST','access-control-allow-headers':'authorization, content-type'});return;
    }
    const cap=typeof authorization==='string'&&authorization.startsWith('Bearer ')?authorization.slice(7):'';
    if(route.endsWith('/upload')&&method==='POST'){
     const type=req.headers['content-type'];if(!media.has(type))fail('INVALID_MEDIA_TYPE',400);
     const size=await authority.inspectUpload(cap,type);
     if(req.headers['content-length']!==undefined&&Number(req.headers['content-length'])!==size)fail('DOCUMENT_INTEGRITY_MISMATCH',400);
     const bytes=await read(size);try{send(200,await authority.upload(cap,bytes,type))}finally{bytes.fill(0)}
     return;
    }
    if(route.endsWith('/review')&&method==='GET'){
     const result=await authority.review(cap);res.once('finish',()=>result.bytes.fill(0));res.once('close',()=>result.bytes.fill(0));send(200,result.bytes,result.mediaType,{'content-disposition':'attachment'});return;
    }
    fail('NOT_FOUND',404);
   }
   if(origin)fail('REQUEST_DENIED',403);
   if(route==='/v1/evidence/revoke'&&method==='POST'){
    if(!sameSecret(authorization,'Bearer '+config.adminCredential))fail('REQUEST_DENIED',403);
    if(req.headers['content-type']!=='application/json')fail('INVALID_MEDIA_TYPE',400);
    send(200,await authority.revoke(JSON.parse((await read(8192)).toString('utf8'))));return;
   }
   if(!sameSecret(authorization,'Bearer '+config.credential))fail('REQUEST_DENIED',403);
   if(route==='/internal/ready'&&method==='GET'){const ready=await authority.ready();send(ready?200:503,{ready});return}
   if(route==='/v1/evidence/proof'&&method==='POST'&&req.headers['content-type']==='application/json'){
    send(200,await authority.proof(JSON.parse((await read(8192)).toString('utf8'))));return;
   }
   fail('NOT_FOUND',404);
  }catch(e){send(e instanceof AuthError?e.status:503,{error:'VAULT_REQUEST_DENIED'})}
  finally{active--}
 });
 server.requestTimeout=20000;server.headersTimeout=5000;server.maxConnections=16;server.maxRequestsPerSocket=1;server.setTimeout(25000);
 await new Promise((resolve,reject)=>{server.once('error',reject);server.listen(port,host,()=>{server.off('error',reject);resolve()})});
 return Object.freeze({port:server.address().port,async stop(){await new Promise(resolve=>server.close(resolve))}});
}
export async function startPrivateEvidenceAuthority(config){
 if(typeof config?.databaseUrl!=='string'||!config.proofSigningKey||!config.scanner||config.scanner.credential===config.credential||config.scanner.credential===config.adminCredential||new URL(config.scanner.endpoint).origin===new URL(config.publicOrigin).origin)fail();
 const url=new URL(config.databaseUrl);
 if(!['postgres:','postgresql:'].includes(url.protocol)||!/^liftd_evidence_[a-z0-9_]+$/.test(url.username)||!url.password||url.searchParams.get('sslmode')!=='verify-full'||[...url.searchParams.keys()].some(x=>x!=='sslmode'))fail();
 url.searchParams.delete('sslmode');
 const pool=createDatabasePool({connectionString:url.href,ssl:{rejectUnauthorized:true,...(config.databaseCa?{ca:config.databaseCa}:{})},enableChannelBinding:true,statement_timeout:5000});
 try{
  const service=await servePrivateEvidenceAuthority({authority:createPrivateEvidenceAuthority({config,pool,scanner:createVaultMalwareScanner(config.scanner)}),config});
  return {async stop(){await service.stop();await pool.end()}};
 }catch(e){await pool.end();throw e}
}
