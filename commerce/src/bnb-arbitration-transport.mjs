import {createSign,randomUUID,timingSafeEqual} from 'node:crypto';
import {requireThat} from './security.mjs';

// The separately deployed authority owns this key. Never configure it in BnB.
export function arbitrationSigner({issuer,audience,key,keyId,releaseClaims,serviceSubject}){
 requireThat(issuer&&audience&&key&&keyId&&releaseClaims&&serviceSubject,'missing_signer_configuration',503);
 return {issue(purpose,claims){
  requireThat(['case-intent','case-observation'].includes(purpose),'invalid_purpose');
  const now=Math.floor(Date.now()/1000);
  const payload={...claims,...releaseClaims,iss:issuer,aud:audience,sub:purpose==='case-intent'?claims.claimant_subject:serviceSubject,iat:now,nbf:now,exp:now+120,jti:randomUUID(),purpose};
  const encode=x=>Buffer.from(JSON.stringify(x)).toString('base64url');
  const body=encode({alg:'RS256',typ:'JWT',kid:keyId})+'.'+encode(payload);
  return body+'.'+createSign('RSA-SHA256').update(body).end().sign(key).toString('base64url');
 }};
}
export function identityWalletClient({url,credential}){
 const base=new URL(url);
 requireThat(base.protocol==='https:'&&!base.username&&!base.password&&!base.search&&!base.hash&&typeof credential==='function','invalid_identity_transport',503);
 return {async walletFor(subject,blockHash){
  const token=await credential();
  requireThat(typeof token==='string'&&token.length>0,'identity_credential_missing',503);
  const response=await fetch(new URL('/v1/internal/arbitration/wallet',base),{method:'POST',redirect:'error',signal:AbortSignal.timeout(5000),headers:{authorization:'Bearer '+token,'content-type':'application/json'},body:JSON.stringify({subject,blockHash})});
  requireThat(response.ok,'identity_unavailable',503);
  const reader=response.body.getReader();let size=0;const chunks=[];
  try{for(;;){const {done,value}=await reader.read();if(done)break;size+=value.length;requireThat(size<=16384,'identity_response_too_large',503);chunks.push(value);}}finally{await reader.cancel();}
  return JSON.parse(Buffer.concat(chunks).toString('utf8'));
 }};
}
// Only the independently authenticated booking integration may request proofs.
export function arbitrationHandler(authority,credential){
 requireThat(typeof credential==='string'&&credential.length>=32,'missing_service_credential',503);
 const expected=Buffer.from('Bearer '+credential);
 return async(req,res)=>{
  const reply=(status,data)=>{res.writeHead(status,{'content-type':'application/json','cache-control':'no-store'});res.end(JSON.stringify(data));};
  try{
   const actual=Buffer.from(req.headers.authorization??'');
   if(actual.length!==expected.length||!timingSafeEqual(actual,expected))return reply(401,{error:'unauthorized'});
   if(req.method!=='POST'||!['/v1/internal/bnb/arbitration/intent','/v1/internal/bnb/arbitration/observation'].includes(req.url))return reply(404,{error:'not_found'});
   const chunks=[];let size=0;
   for await(const chunk of req){size+=chunk.length;if(size>16384)return reply(413,{error:'body_too_large'});chunks.push(chunk);}
   const body=JSON.parse(Buffer.concat(chunks).toString('utf8'));
   const token=await (req.url.endsWith('/intent')?authority.prepare(body):authority.observe(body));
   return reply(200,{token});
  }catch(error){return reply(error.status===403?403:503,{error:'authority_unavailable_or_denied'});}
 };
}
