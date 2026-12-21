import test from 'node:test';
import assert from 'node:assert/strict';
import {randomBytes,createPrivateKey,createPublicKey} from 'node:crypto';
import {mkdtemp,writeFile,readFile,rm} from 'node:fs/promises';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {createServer} from 'node:https';
import {createServer as tcpServer} from 'node:net';
import {spawn} from 'node:child_process';
import {once} from 'node:events';
import {setTimeout as sleep} from 'node:timers/promises';
import {createDatabasePool,migrate} from '../../src/postgres-store.mjs';
import {createReviewService} from '../../src/reviews.mjs';
import {createReputationOwner,createReputationCallback,createReputationOutbox} from '../../src/reputation-owner.mjs';
assert.ok(process.env.LIFTD_DATABASE_URL&&process.env.R10_REPUTATION_BIN&&process.env.R10_CERT&&process.env.R10_KEY);
const call=async(url,credential,body)=>{const res=await fetch(url,{method:'POST',headers:{authorization:'Bearer '+credential,'content-type':'application/json'},body:JSON.stringify(body)});if(!res.ok)throw Error('owner '+res.status+' '+await res.text());return res.json()};
const listen=async srv=>{srv.listen(0,'127.0.0.1');await once(srv,'listening');return srv.address().port};
const close=async srv=>{srv.closeAllConnections?.();await new Promise(r=>srv.close(r))};
test('actual 420Reputation HTTPS runtime + PostgreSQL: completed trip, independent moderation, duplicate prevention, interrupted acknowledgment, restart and downstream correction',async()=>{
 const pool=createDatabasePool({connectionString:process.env.LIFTD_DATABASE_URL}),dir=await mkdtemp(join(tmpdir(),'r10-rep-'));
 let server,child;let clock=1000,allow=true,lose=true;
 const stop=async()=>{if(child&&child.exitCode===null){child.kill('SIGTERM');await once(child,'exit')}child=null};
 try{
  await migrate(pool);
  const tripId='r10_rep_trip',rider='r10_rider',driver='r10_driver',op='r10_operator',id='r10_review';
  const state=(s,rev)=>({id:tripId,revision:rev,state:s,riderId:rider,driverId:rev?driver:null,vehicleId:rev?'r10_vehicle':null,routeRef:'r10_route'});
  await pool.query('INSERT INTO liftd.trips(trip_id,revision,snapshot) VALUES($1,0,$2)',[tripId,state('REQUESTED',0)]);
  const auth={authorize:async(token,{action,resource})=>{assert.equal(resource,'trip:'+tripId);const role=token==='self'?'operator':token;const subject=token==='rider'||token==='self'?rider:token==='driver'?driver:op;return{role,subject,accountId:subject+'_account',sessionId:'session',deviceId:'device',recoveryEpoch:0,expiresAt:1000000,action,resource}}};
  const token=randomBytes(32).toString('base64url'),serviceToken=randomBytes(32).toString('base64url'),policyToken=randomBytes(32).toString('base64url'),identityToken=randomBytes(32).toString('base64url');
  const callback=createReputationCallback({pool,credential:token});
  server=createServer({cert:await readFile(process.env.R10_CERT),key:await readFile(process.env.R10_KEY)},async(req,res)=>{
   try{let raw='';for await(const chunk of req)raw+=chunk;const path=req.url,p=JSON.parse(raw||'{}');
    if(path.startsWith('/v1/rideshare/internal/reputation/')){const reply=await callback(new Request('https://fixture'+path,{method:req.method,headers:req.headers,body:raw}));res.writeHead(reply.status,{'Content-Type':'application/json'});res.end(await reply.text());return}
    const credential=req.headers.authorization, isProfile=path.endsWith('/liftd-profile');
    if(credential!=='Bearer '+(isProfile?identityToken:policyToken)){res.writeHead(403);res.end();return}
    let result;
    if(isProfile)result={app:'liftd',subject:p.subject,profile:{type:'PROFILE',id:p.subject},active:true,verified:true};
    else if(path.endsWith('/subject'))result={subject:p,active:true,verified:true};
    else if(path.endsWith('/moderator'))result={allowed:allow&&[op,'r10_canonical_moderator'].includes(p.actor.id??p.actor.ID)};
    else if(path.endsWith('/conflict'))result={allowed:false};
    else {res.writeHead(404);res.end();return}
    res.writeHead(200,{'Content-Type':'application/json'});res.end(JSON.stringify(result));
   }catch(e){res.writeHead(500);res.end(String(e))}
  });
  const callbackURL='https://127.0.0.1:'+await listen(server),probe=tcpServer(),port=await listen(probe);await close(probe);
  const seed=randomBytes(32),key=createPrivateKey({key:Buffer.concat([Buffer.from('302e020100300506032b657004220420','hex'),seed]),format:'der',type:'pkcs8'}),publicKey=createPublicKey(key).export({format:'pem',type:'spki'});
  const cfg={BnBURL:callbackURL,IdentityURL:callbackURL,TrustURL:callbackURL,ProofURL:callbackURL,LiftdURL:callbackURL,LiftdIdentityURL:callbackURL,StorePath:join(dir,'canonical.json'),Moderator:{Type:'PROFILE',ID:'r10_canonical_moderator'},HourlyLimit:10,DailyLimit:20};
  const env={...process.env,REPUTATION_CA_FILE:process.env.R10_CERT,REPUTATION_TLS_CERT_FILE:process.env.R10_CERT,REPUTATION_TLS_KEY_FILE:process.env.R10_KEY,REPUTATION_LISTEN:'127.0.0.1:'+port};
  for(const [name,value] of Object.entries({REPUTATION_CONFIG_FILE:JSON.stringify(cfg),REPUTATION_IDENTITY_TOKEN_FILE:policyToken,REPUTATION_TRUST_TOKEN_FILE:policyToken,REPUTATION_PROOF_TOKEN_FILE:policyToken,REPUTATION_SERVICE_TOKEN_FILE:randomBytes(32).toString('base64url'),REPUTATION_LIFTD_CALLBACK_TOKEN_FILE:token,REPUTATION_LIFTD_IDENTITY_TOKEN_FILE:identityToken,REPUTATION_LIFTD_SERVICE_TOKEN_FILE:serviceToken,REPUTATION_LIFTD_SIGNING_SEED_FILE:seed})){env[name]=join(dir,name);await writeFile(env[name],value,{mode:0o600})}
  const url='https://127.0.0.1:'+port+'/v1/internal/liftd/';
  async function start(){let logs='';child=spawn(process.env.R10_REPUTATION_BIN,[],{env,stdio:['ignore','pipe','pipe']});child.stderr.on('data',b=>logs+=b);for(let i=0;i<100;i++){if(child.exitCode!==null)throw Error(logs);try{if((await fetch(url+'ready',{headers:{authorization:'Bearer '+serviceToken}})).ok)return}catch{}await sleep(100)}throw Error('owner readiness '+logs)}
  await start();
  const owner=createReputationOwner({publicKey,moderateCall:p=>call(url+'moderator',serviceToken,p),call:async p=>{const a=await call(url+'reconcile',serviceToken,p);if(lose){lose=false;throw Error('ack interrupted')}return a}});
  const outbox=createReputationOutbox({pool,owner,clock:()=>clock}),reviews=createReviewService({pool,authenticator:auth,reputationOutbox:outbox,verifyModerator:owner.verifyModerator,clock:()=>clock});
  const input={tripId,commandId:'review_open',rating:5};
  await assert.rejects(()=>reviews.submit('rider',id,input),{code:'REVIEW_TRIP_UNQUALIFIED'});
  for(const [s,n] of [['ASSIGNED',1],['ARRIVED',2],['IN_PROGRESS',3],['COMPLETED',4]])await pool.query('UPDATE liftd.trips SET snapshot=$1,revision=$2 WHERE trip_id=$3',[state(s,n),n,tripId]);
  await pool.query('INSERT INTO liftd.trip_financial_timing(trip_id,requested_at,assigned_at,ended_at) VALUES($1,100,200,900)',[tripId]);
  const pending=await reviews.submit('rider',id,input);assert.equal(pending.moderation,'PENDING');assert.deepEqual(await reviews.submit('rider',id,input),pending);
  await assert.rejects(()=>reviews.submit('rider','r10_duplicate',{...input,commandId:'duplicate'}));
  await assert.rejects(()=>reviews.approve('self',id,{commandId:'self',expectedRevision:0}),{code:'REVIEW_MODERATION_DENIED'});
  allow=false;await assert.rejects(()=>reviews.approve('operator',id,{commandId:'denied',expectedRevision:0}),{code:'REVIEW_MODERATION_DENIED'});allow=true;
  await reviews.approve('operator',id,{commandId:'approved',expectedRevision:0});
  const count=async()=> (await reviews.reputation('rider',tripId,'driver',driver)).approvedCount;
  assert.equal(await count(),0);
  await outbox.runOnce();assert.equal(await count(),0);
  await stop();await start();clock+=60;await outbox.runOnce();assert.equal(await count(),1);
  let a=(await pool.query('SELECT receipt FROM liftd.reputation_outbox WHERE review_id=$1 AND source_revision=1',[id])).rows[0].receipt;assert.equal(a.canonicalRevision,1);assert.equal(a.status,'ACTIVE');
  await reviews.hide('operator',id,{commandId:'hidden',expectedRevision:1});assert.equal(await count(),0);await outbox.runOnce();
  a=(await pool.query('SELECT receipt FROM liftd.reputation_outbox WHERE review_id=$1 AND source_revision=2',[id])).rows[0].receipt;assert.equal(a.canonicalRevision,2);assert.equal(a.status,'HIDDEN');
  await stop();await start();clock+=301;await outbox.runOnce();assert.equal(await count(),0);
  a=(await pool.query('SELECT receipt FROM liftd.reputation_outbox WHERE review_id=$1 AND source_revision=2',[id])).rows[0].receipt;assert.equal(a.canonicalRevision,2);
  assert.equal((await callback(new Request(callbackURL+'/v1/rideshare/internal/reputation/snapshot',{method:'POST',headers:{authorization:'Bearer wrong','content-type':'application/json'},body:JSON.stringify({reviewId:id,sourceRevision:2})}))).status,403);
 }finally{await stop();if(server)await close(server);await pool.end();await rm(dir,{recursive:true,force:true})}
});
