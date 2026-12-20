import test from 'node:test';
import assert from 'node:assert/strict';
import {generateKeyPairSync,randomBytes} from 'node:crypto';
import {readFileSync} from 'node:fs';
import {createDatabasePool,migrate,createPostgresTripStore} from '../../src/postgres-store.mjs';
import {createTrip} from '../../src/trip.mjs';
import {createSessionGrantAuthority} from '../../src/session-grant-authority.mjs';
import {createRequestAuthority} from '../../src/request-authority.mjs';
import {createAuthenticator,AuthError} from '../../src/auth.mjs';
import {createIdentityOwner,ownerTokenDigest} from '../../src/identity-owner.mjs';
import {createRiderPreferenceService} from '../../src/rider-preferences.mjs';
import {createPostgresRiderPreferenceStore} from '../../src/postgres-rider-preferences.mjs';
import {authorityDigest} from '../../src/runtime-provider.mjs';
assert.ok(process.env.LIFTD_DATABASE_URL);
const db=createDatabasePool({connectionString:process.env.LIFTD_DATABASE_URL});
test('real independent restricted grant store and durable transaction rollback on session revocation',async()=>{
 let pool;try{
 assert.equal((await db.query('SELECT current_database() AS name')).rows[0].name,'liftd_qualification');
 await migrate(db);
 await db.query(readFileSync(new URL('../../authority/schema.sql',import.meta.url),'utf8'));
 await db.query("CREATE ROLE liftd_authority_r04 LOGIN PASSWORD 'r04_fixture' NOSUPERUSER NOCREATEDB NOCREATEROLE");
 await db.query('GRANT USAGE ON SCHEMA liftd_authority TO liftd_authority_r04');
 await db.query('GRANT SELECT ON liftd_authority.session_grants TO liftd_authority_r04');
 const url=new URL(process.env.LIFTD_DATABASE_URL);url.username='liftd_authority_r04';url.password='r04_fixture';
 pool=createDatabasePool({connectionString:url.href});
 const token=randomBytes(32).toString('base64url'),subject='12345678-1234-4234-8234-123456789012',sessionId='12345678-1234-4234-8234-123456789013',deviceId='a'.repeat(64),tokenDigest=ownerTokenDigest(token),now=()=>Math.floor(Date.now()/1000);
 let active=true,admitted=true;
 const identityOwner=createIdentityOwner({secret:randomBytes(32).toString('base64url')},{transport:async(_,opts)=>{
  const found=JSON.parse(opts.body).tokenDigest===tokenDigest&&active;
  return new Response(JSON.stringify(found?{active:true,app:'liftd',subject,sessionId,sourceBinding:deviceId,recoveryEpoch:1,expiresAt:now()+300}:{active:false}),{headers:{'content-type':'application/json'}});
 }});
 const registry={require:async()=>{if(!admitted)throw new AuthError('REGISTRY_ADMISSION_DENIED',403)},ready:async()=>admitted};
 const keys=generateKeyPairSync('rsa',{modulusLength:2048}),identityKeys=generateKeyPairSync('rsa',{modulusLength:2048});
 const trust={issuer:'https://independent-session.example/',audience:'liftd-api',keys:{v1:keys.publicKey.export({type:'spki',format:'pem'})}};
 const identity={issuer:'https://identity.example/',audience:'liftd-api',keys:{v1:identityKeys.publicKey.export({type:'spki',format:'pem'})}};
 const signer=createSessionGrantAuthority({config:{issuer:trust.issuer,kid:'v1',privateKey:keys.privateKey.export({type:'pkcs8',format:'pem'}),publicKeyDigest:authorityDigest(trust)},pool,identityOwner,registry});
 assert.equal(await signer.ready(),true);
 const raw=createAuthenticator({identity,sessionAuthority:trust,ownerIdentity:identityOwner,requireAdmission:registry.require,resolveSession:signer.status});
 const scope={action:'account.preferences',resource:'account:'+subject};
 await assert.rejects(()=>raw.authorize(token,scope),e=>e.code==='PERMISSION_DENIED');
 const grants=[{role:'rider',actions:['account.preferences'],resource:scope.resource,expiresAt:now()+200,revoked:false},
 {role:'rider',actions:['trip.create'],resource:'account:'+subject,expiresAt:now()+200,revoked:false}];
 await db.query("INSERT INTO liftd_authority.session_grants(subject,account_id,session_id,source_binding,recovery_epoch,token_digest,grants,approval_ref,expires_at) VALUES($1,$1,$2,$3,1,$4,$5,'r04_independent_fixture',clock_timestamp()+interval '2 minutes')",[subject,sessionId,deviceId,tokenDigest,JSON.stringify(grants)]);
 assert.equal((await raw.authorize(token,scope)).role,'rider');
 await assert.rejects(()=>pool.query("UPDATE liftd_authority.session_grants SET grants='[]'"),e=>e.code==='42501');
 const boundary=createRequestAuthority(raw,db),preferences=createRiderPreferenceService({authorize:boundary.authenticator.authorize,store:createPostgresRiderPreferenceStore(boundary.pool)});
 await boundary.run(()=>preferences.update(token,subject,{expectedRevision:0,preferences:{largeText:true}}));
 assert.equal((await db.query('SELECT revision FROM liftd.rider_preferences WHERE account_id=$1',[subject])).rows[0].revision,'1');
 await assert.rejects(()=>boundary.run(async()=>{
  await boundary.authenticator.authorize(token,scope);
  const client=await boundary.pool.connect();
  try{await client.query('BEGIN');await client.query("UPDATE liftd.rider_preferences SET revision=2 WHERE account_id=$1",[subject]);active=false;await client.query('COMMIT')}
  catch(e){await client.query('ROLLBACK');throw e}finally{client.release()}
 }));
 assert.equal((await db.query('SELECT revision FROM liftd.rider_preferences WHERE account_id=$1',[subject])).rows[0].revision,'1');
 active=true;
 const tripStore=createPostgresTripStore(boundary.pool);
 await assert.rejects(()=>boundary.run(async()=>{
  const permission={action:'trip.create',resource:'account:'+subject};const p=await boundary.authenticator.authorize(token,permission);
  await tripStore.execute({actorId:subject,commandId:'r04_command',tripId:'r04_rollback',action:'create',request:{},guard:async()=>{await boundary.authenticator.authorize(token,permission)},afterWrite:async()=>{active=false}},
   async()=>createTrip({id:'r04_rollback',routeRef:'r04_route'},{subject:p.subject,role:p.role}));
 }));
 assert.equal((await db.query("SELECT count(*)::int AS n FROM liftd.trips WHERE trip_id='r04_rollback'")).rows[0].n,0);
 assert.equal((await db.query("SELECT count(*)::int AS n FROM liftd.commands WHERE command_id='r04_command'")).rows[0].n,0);
 active=true;admitted=false;await assert.rejects(()=>raw.authorize(token,scope));admitted=true;
 await db.query('UPDATE liftd_authority.session_grants SET revoked_at=clock_timestamp() WHERE subject=$1',[subject]);
 await assert.rejects(()=>raw.authorize(token,scope),e=>e.code==='PERMISSION_DENIED');
 }finally{await pool?.end();await db.end()}
});
