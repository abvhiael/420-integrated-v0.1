import {createHash,randomBytes,timingSafeEqual} from 'node:crypto';
import {AuthError,record} from './auth.mjs';
import {providerSignal} from './runtime-provider.mjs';
const authOrigin='https://auth.420integrated.org';
const token=x=>typeof x==='string'&&/^[A-Za-z0-9_-]{43}$/.test(x)&&Buffer.from(x,'base64url').toString('base64url')===x;
const digest=x=>createHash('sha256').update(x).digest('base64url');
const fail=()=>{throw new AuthError('MOBILE_SIGN_IN_DENIED',403)};
const json=(v,status=200)=>Response.json(v,{status,headers:{'cache-control':'no-store','x-content-type-options':'nosniff','referrer-policy':'no-referrer'}});
export function createMobileSso({secret,origin,redirectUri,pool,transport=fetch,clock=()=>Math.floor(Date.now()/1000)}){
 const callback=new URL(redirectUri);
 if(!token(secret)||callback.origin!==origin||callback.protocol!=='https:'||!callback.hostname.endsWith('.420integrated.org')||callback.pathname!=='/v1/rideshare/mobile/callback'||callback.search||callback.hash||callback.username||callback.password||!pool?.connect)fail();
 const base=new URL('/sso/authorize',authOrigin),credential='Basic '+Buffer.from('liftd:'+secret).toString('base64');
 async function provider(path,body){const r=await transport(authOrigin+path,{method:'POST',redirect:'error',signal:providerSignal(5000),headers:{authorization:credential,'content-type':'application/json',accept:'application/json'},body:JSON.stringify(body)});if(!r.ok||r.headers.get('content-type')?.split(';')[0]!=='application/json'||!r.body)fail();const reader=r.body.getReader(),chunks=[];let size=0;try{for(;;){const v=await reader.read();if(v.done)break;size+=v.value.length;if(size>8192)fail();chunks.push(v.value)}}finally{await reader.cancel().catch(()=>{})}return JSON.parse(new TextDecoder('utf8',{fatal:true}).decode(Buffer.concat(chunks)))}
 async function tx(fn){const c=await pool.connect();try{await c.query('BEGIN');const v=await fn(c);await c.query('COMMIT');return v}catch(e){await c.query('ROLLBACK').catch(()=>{});throw e}finally{c.release()}}
 return async request=>{
  const url=new URL(request.url),path=url.pathname;
  if(url.origin!==origin||request.headers.has('cookie')||request.headers.has('origin'))fail();
  if(path.endsWith('/callback')){
   if(request.method!=='GET'||[...url.searchParams.keys()].length!==2||url.searchParams.getAll('state').length!==1||url.searchParams.getAll('code').length!==1)fail();
   const state=url.searchParams.get('state'),code=url.searchParams.get('code');if(!token(state)||!token(code))fail();
   const changed=await pool.query('UPDATE liftd.mobile_signins SET code_hash=$2 WHERE state_hash=$1 AND expires_at>$3 AND code_hash IS NULL',[digest(state),digest(code),clock()]);if(changed.rowCount!==1)fail();
   // No bearer, identity, or secret appears in browser redirect. PKCE remains required.
   return new Response(null,{status:303,headers:{location:'liftd-preview://callback?code='+code+'&state='+state,'cache-control':'no-store','referrer-policy':'no-referrer'}});
  }
  if(request.method!=='POST'||url.search||request.headers.get('content-type')!=='application/json')fail();
  const raw=await request.text();if(Buffer.byteLength(raw)>2048)fail();const b=JSON.parse(raw);
  if(path.endsWith('/start')){
   record(b,['challenge']);if(!token(b.challenge))fail();
   const state=randomBytes(32).toString('base64url');
   await tx(async c=>{await c.query('DELETE FROM liftd.mobile_signins WHERE expires_at<=$1',[clock()]);await c.query('INSERT INTO liftd.mobile_signins(state_hash,challenge,expires_at) VALUES($1,$2,$3)',[digest(state),b.challenge,clock()+300])});
   const target=new URL(base);for(const [k,v] of Object.entries({app:'liftd',redirect_uri:redirectUri,state,code_challenge:b.challenge,code_challenge_method:'S256'}))target.searchParams.set(k,v);
   return json({authorizationUrl:target.href,state});
  }
  if(path.endsWith('/exchange')){
   record(b,['state','code','verifier']);if(!token(b.state)||!token(b.code)||typeof b.verifier!=='string'||!/^[A-Za-z0-9._~-]{43,128}$/.test(b.verifier))fail();
   // Consume the state atomically before confidential exchange. An interrupted exchange requires a new login.
   const row=await tx(async c=>{const v=(await c.query('SELECT * FROM liftd.mobile_signins WHERE state_hash=$1 FOR UPDATE',[digest(b.state)])).rows[0];if(!v||Number(v.expires_at)<=clock()||v.code_hash!==digest(b.code)||!timingSafeEqual(Buffer.from(v.challenge),Buffer.from(digest(b.verifier))))fail();await c.query('DELETE FROM liftd.mobile_signins WHERE state_hash=$1',[digest(b.state)]);return v});
   if(!row)fail();const result=await provider('/v1/sso/token',{code:b.code,codeVerifier:b.verifier,redirectUri});if(!token(result.accessToken)||result.tokenType!=='Bearer'||result.session?.subject?.app!=='liftd'||result.session?.method!=='sso')fail();
   return json({accessToken:result.accessToken});
  }
  if(path.endsWith('/revoke')){
   record(b,[]);const bearer=request.headers.get('authorization')??'';if(!bearer.startsWith('Bearer ')||!token(bearer.slice(7)))fail();
   const result=await provider('/v1/sso/revoke',{token:bearer.slice(7)});if(result.revoked!==true)fail();return json({revoked:true});
  }
  fail()
 }
}
