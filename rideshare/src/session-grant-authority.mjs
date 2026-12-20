import {createPrivateKey,createPublicKey,randomBytes,sign,createHash,timingSafeEqual} from 'node:crypto';
import {AuthError,record,validateSessionGrants} from './auth.mjs';
import {createIdentityOwner} from './identity-owner.mjs';
import {createRegistryAuthority} from './registry-authority.mjs';
import {createDatabasePool} from './postgres-store.mjs';
import {authorityDigest,runInRequest} from './runtime-provider.mjs';
import {createServer} from 'node:http';

const fail=(code='SESSION_AUTHORITY_UNAVAILABLE',status=503)=>{throw new AuthError(code,status)};
const id=x=>typeof x==='string'&&/^[A-Za-z0-9_-]{1,128}$/.test(x);
const digest=x=>typeof x==='string'&&/^[a-f0-9]{64}$/.test(x);
const int=x=>Number.isSafeInteger(x)&&x>=0;
const equalSecret=(a,b)=>typeof a==='string'&&timingSafeEqual(createHash('sha256').update(a).digest(),createHash('sha256').update(b).digest());
const keys=['subject','accountId','sessionId','deviceId','recoveryEpoch','tokenDigest'];
/** Separately operated permission signer. It can only read independently approved
 * grants; it never creates a role, changes Identity or grants Wallet spending. */
export function createSessionGrantAuthority({config,pool,identityOwner,registry,clock=()=>Math.floor(Date.now()/1000)}){
 if(!config||!id(config.kid)||typeof config.issuer!=='string'||!config.issuer||!digest(config.publicKeyDigest)||
 !pool?.connect||!identityOwner?.verify||!registry?.require)fail();
 let privateKey;
 try{privateKey=createPrivateKey(config.privateKey)}catch{fail()}
 if(privateKey.asymmetricKeyType!=='rsa'||privateKey.asymmetricKeyDetails.modulusLength<2048)fail();
 const pem=createPublicKey(privateKey).export({type:'spki',format:'pem'});
 const trust={issuer:config.issuer,audience:'liftd-api',keys:{[config.kid]:pem}};
 if(authorityDigest(trust)!==config.publicKeyDigest)fail();
 // Read-only transactions cannot use FOR SHARE on all Postgres versions.
 // Repeat the read after all external I/O rather than retaining a grant cache.
 async function activeGrants(q){
  const db=await pool.connect();
  try{
   await db.query('BEGIN READ ONLY');
   await db.query("SET LOCAL statement_timeout='3s'");
   const rows=(await db.query('SELECT grants,floor(extract(epoch from expires_at))::bigint AS expires_at FROM liftd_authority.session_grants WHERE subject=$1 AND account_id=$2 AND session_id=$3 AND source_binding=$4 AND recovery_epoch=$5 AND token_digest=$6 AND revoked_at IS NULL AND expires_at>clock_timestamp()',keys.map(k=>q[k]))).rows;
   if(rows.length>1)fail();
   const grants=rows[0]?.grants??[];validateSessionGrants(grants);
   const expiresAt=rows.length?Number(rows[0].expires_at):null;
   if(expiresAt!==null&&!int(expiresAt))fail();
   await db.query('COMMIT');return {grants,expiresAt};
  }catch(e){try{await db.query('ROLLBACK')}catch{}throw e}finally{db.release()}
 }
 async function status(input){
  record(input,['nonce',...keys]);
  if(!id(input.nonce)||input.nonce.length<32||!['subject','accountId','sessionId','deviceId'].every(k=>id(input[k]))||
   input.subject!==input.accountId||!int(input.recoveryEpoch)||!digest(input.tokenDigest))fail('INVALID_SESSION_REQUEST',400);
  const q=Object.freeze({...input}),before=clock();
  if(!int(before))fail();
  await identityOwner.verify(q);await registry.require();
  await activeGrants(q);
  const owner=await identityOwner.verify(q);
  const active=await activeGrants(q);
  const now=clock();if(!int(now)||now<before||owner.expiresAt<=now)fail('SESSION_REVOKED',401);
  const expiry=Math.min(now+30,owner.expiresAt);
  const grants=active.expiresAt!==null&&active.expiresAt>now?active.grants.map(g=>({...g,expiresAt:Math.min(g.expiresAt,active.expiresAt)})):[];
  const body={iss:trust.issuer,aud:trust.audience,sub:q.subject,iat:now,nbf:now,exp:expiry,
   jti:randomBytes(24).toString('base64url'),purpose:'liftd_session_status',
   accountId:q.accountId,sessionId:q.sessionId,deviceId:q.deviceId,recoveryEpoch:q.recoveryEpoch,
   nonce:q.nonce,tokenDigest:q.tokenDigest,active:true,deviceActive:true,tokenActive:true,
   grants:grants.filter(g=>!g.revoked&&g.expiresAt>now).map(g=>({...g,expiresAt:Math.min(g.expiresAt,expiry)}))};
  const b64=x=>Buffer.from(JSON.stringify(x)).toString('base64url');
  const unsigned=b64({alg:'RS256',typ:'JWT',kid:config.kid})+'.'+b64(body);
  return unsigned+'.'+sign('RSA-SHA256',Buffer.from(unsigned),privateKey).toString('base64url');
 }
 async function ready(){
  try{
   const db=await pool.connect();let row;try{
    row=(await db.query("SELECT current_user AS role, rolsuper, rolcreatedb, rolcreaterole, has_table_privilege(current_user,'liftd_authority.session_grants','SELECT') AS can_read, has_table_privilege(current_user,'liftd_authority.session_grants','INSERT,UPDATE,DELETE,TRUNCATE') AS can_write, has_schema_privilege(current_user,'liftd_authority','CREATE') AS can_create FROM pg_roles WHERE rolname=current_user")).rows[0];
   }finally{db.release()}
   return !!row&&/^liftd_authority_[a-z0-9_]+$/.test(row.role)&&!row.rolsuper&&!row.rolcreatedb&&!row.rolcreaterole&&row.can_read===true&&row.can_write===false&&row.can_create===false&&await identityOwner.ready()&&await registry.ready();
  }catch{return false}
 }
 return Object.freeze({status,ready,trust});
}
export async function startSessionGrantAuthority(config,{host='127.0.0.1',port=8081,transport=fetch}={}){
 if(host!=='127.0.0.1'||typeof config?.credential!=='string'||!/^[A-Za-z0-9_-]{43}$/.test(config.credential)||typeof config.databaseUrl!=='string')fail();
 const url=new URL(config.databaseUrl);
 if(!['postgres:','postgresql:'].includes(url.protocol)||!/^liftd_authority_[a-z0-9_]+$/.test(url.username)||!url.password||
 url.searchParams.get('sslmode')!=='verify-full'||[...url.searchParams.keys()].some(k=>k!=='sslmode'))fail();
 url.searchParams.delete('sslmode');
 const pool=createDatabasePool({connectionString:url.href,ssl:{rejectUnauthorized:true,...(config.databaseCa?{ca:config.databaseCa}:{})},enableChannelBinding:true,statement_timeout:3000});
 let server;
 try{
  const authority=createSessionGrantAuthority({config,pool,identityOwner:createIdentityOwner(config.identityOwner,{transport}),registry:createRegistryAuthority(config.registryAuthority,{transport})});
  if(!await authority.ready())fail();
  server=createServer({maxHeaderSize:8192},async(req,res)=>{
   const controller=new AbortController(),timeout=setTimeout(()=>controller.abort(),5000);req.once('aborted',()=>controller.abort());
   const send=(status,data,type='application/json')=>{if(res.headersSent||res.destroyed)return;res.writeHead(status,{'content-type':type,'cache-control':'no-store','connection':'close','x-content-type-options':'nosniff'});res.end(type==='application/json'?JSON.stringify(data):data)};
   try{await runInRequest(controller.signal,async()=>{
    if(!equalSecret(req.headers.authorization,'Bearer '+config.credential)||req.headers.origin||req.headers.cookie)return send(403,{error:'DENIED'});
    if(req.method==='GET'&&req.url==='/internal/ready'){const ready=await authority.ready();return send(ready?200:503,{ready});}
    if(req.method!=='POST'||req.url!=='/v1/liftd/session/status'||req.headers['content-type']!=='application/json')return send(404,{error:'NOT_FOUND'});
    const chunks=[];let size=0;
    for await(const chunk of req){size+=chunk.length;if(size>8192)return send(413,{error:'TOO_LARGE'});chunks.push(chunk);controller.signal.throwIfAborted()}
    const result=await authority.status(JSON.parse(Buffer.concat(chunks).toString('utf8')));controller.signal.throwIfAborted();send(200,result,'application/jwt');
   })}catch(e){send(e instanceof AuthError?e.status:503,{error:'DENIED'})}finally{clearTimeout(timeout)}
  });
  server.requestTimeout=5000;server.headersTimeout=5000;server.maxConnections=32;server.maxRequestsPerSocket=1;
  await new Promise((resolve,reject)=>{server.once('error',reject);server.listen(port,host,()=>{server.off('error',reject);resolve()})});
  return Object.freeze({async stop(){await new Promise(resolve=>server.close(resolve));await pool.end()}});
 }catch(e){server?.close();await pool.end();throw e}
}
