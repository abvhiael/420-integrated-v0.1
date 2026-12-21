import test from 'node:test';
import assert from 'node:assert/strict';
import {randomBytes,createHash} from 'node:crypto';
import {createDatabasePool,migrate} from '../../src/postgres-store.mjs';
import {createMobileSso} from '../../src/mobile-sso.mjs';
import {createMobileSessionHandler} from '../../src/mobile-session.mjs';
import {ownerTokenDigest} from '../../src/identity-owner.mjs';
import {AuthError} from '../../src/auth.mjs';
const tok=()=>randomBytes(32).toString('base64url'),sha=v=>createHash('sha256').update(v).digest('base64url');
const origin='https://liftd-testnet.420integrated.org',prefix='/v1/rideshare/mobile/',redirectUri=origin+prefix+'callback';
assert.ok(process.env.LIFTD_DATABASE_URL);
test('actual PostgreSQL mobile SSO state and canonical 420ID confidential exchange, PKCE, one-time callback and revoke',async()=>{
 const pool=createDatabasePool({connectionString:process.env.LIFTD_DATABASE_URL});
 try{
  await migrate(pool);let now=1000,exchanged=0,revoked=0;const secret=tok(),bearer=tok(),code=tok(),verifier=tok();
  const handle=createMobileSso({secret,origin,redirectUri,pool,clock:()=>now,transport:async(url,o)=>{
   assert.equal(o.headers.authorization,'Basic '+Buffer.from('liftd:'+secret).toString('base64'));assert.equal(o.redirect,'error');const v=JSON.parse(o.body);
   if(url.endsWith('/token')){exchanged++;assert.deepEqual(v,{code,codeVerifier:verifier,redirectUri});return Response.json({accessToken:bearer,tokenType:'Bearer',session:{subject:{app:'liftd',sub:'rider1'},method:'sso'}})}
   assert.ok(url.endsWith('/revoke'));assert.deepEqual(v,{token:bearer});revoked++;return Response.json({revoked:true});
  }});
  const post=(p,b,token)=>handle(new Request(origin+prefix+p,{method:'POST',headers:{'content-type':'application/json',...(token?{authorization:'Bearer '+token}:{})},body:JSON.stringify(b)}));
  const start=await (await post('start',{challenge:sha(verifier)})).json();const auth=new URL(start.authorizationUrl);assert.equal(auth.origin,'https://auth.420integrated.org');assert.equal(auth.searchParams.get('redirect_uri'),redirectUri);assert.equal(auth.searchParams.get('code_challenge'),sha(verifier));assert.equal(auth.searchParams.get('state'),start.state);
  await assert.rejects(post('exchange',{state:start.state,code,verifier}));assert.equal(exchanged,0);
  const callback=state=>handle(new Request(redirectUri+'?code='+code+'&state='+state));
  await assert.rejects(callback(tok()));const cb=await callback(start.state);assert.equal(cb.status,303);assert.equal(cb.headers.get('location'),'liftd-preview://callback?code='+code+'&state='+start.state);assert.ok(!cb.headers.get('location').includes(bearer));await assert.rejects(callback(start.state));
  await assert.rejects(post('exchange',{state:start.state,code,verifier:tok()}));assert.equal(exchanged,0);
  const claims=await (await post('exchange',{state:start.state,code,verifier})).json();assert.deepEqual(claims,{accessToken:bearer});assert.equal(exchanged,1);await assert.rejects(post('exchange',{state:start.state,code,verifier}));assert.equal(exchanged,1);
  await post('revoke',{},bearer);assert.equal(revoked,1);
  const expiry=await (await post('start',{challenge:sha(verifier)})).json();now+=301;await assert.rejects(callback(expiry.state));
  assert.equal((await pool.query('SELECT count(*)::int AS n FROM liftd.mobile_signins WHERE state_hash=$1',[sha(start.state)])).rows[0].n,0);
 }finally{await pool.end()}
});
test('mobile session projection binds real owner lookup and fresh independent account grant, denies role escalation and revocation',async()=>{
 const token=tok(),identity={subject:'rider1',accountId:'rider1',sessionId:'session1',deviceId:'device1',recoveryEpoch:0,tokenDigest:ownerTokenDigest(token),expiresAt:1200};let calls=0,deny=false,changed=false;
 const handler=createMobileSessionHandler({clock:()=>1000,ownerIdentity:{lookup:async d=>{assert.equal(d,identity.tokenDigest);return identity}},authenticator:{authorize:async(t,permission)=>{assert.equal(t,token);calls++;if(deny)throw new AuthError('SESSION_REVOKED',401);return {...identity,...permission,role:'rider',...(changed&&calls%2===0?{recoveryEpoch:1}:{})}}}});
 const send=role=>handler(new Request(origin+prefix+'session',{method:'POST',headers:{authorization:'Bearer '+token,'content-type':'application/json'},body:JSON.stringify({role,nonce:'test_nonce'})}));
 assert.deepEqual(await (await send('rider')).json(),{active:true,role:'rider',subject:'rider1',accountId:'rider1',sessionId:'session1',deviceId:'device1',recoveryEpoch:0,expiresAt:1030,nonce:'test_nonce'});assert.equal(calls,2);await assert.rejects(send('driver'));changed=true;await assert.rejects(send('rider'));changed=false;deny=true;await assert.rejects(send('rider'));
});
