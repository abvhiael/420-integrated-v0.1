import {AuthError,record,samePrincipal,bearerPattern} from './auth.mjs';
import {ownerTokenDigest} from './identity-owner.mjs';
const id=x=>typeof x==='string'&&/^[A-Za-z0-9_-]{1,128}$/.test(x);
const fail=(code='MOBILE_SESSION_DENIED',status=403)=>{throw new AuthError(code,status)};
/** No mobile role is minted: obtain an existing fresh account-level grant from R04. */
export function createMobileSessionHandler({ownerIdentity,authenticator,clock=()=>Math.floor(Date.now()/1000)}){
 if(!ownerIdentity?.lookup||!authenticator?.authorize)fail('MOBILE_AUTHORITY_UNAVAILABLE',503);
 return async request=>{
  const auth=request.headers.get('authorization')??'';
  if(request.method!=='POST'||!bearerPattern.test(auth)||request.headers.get('content-type')!=='application/json'||new URL(request.url).search)fail();
  const token=auth.slice(7),raw=await request.text();if(Buffer.byteLength(raw)>1024)fail('INVALID_REQUEST',400);
  const input=JSON.parse(raw);record(input,['nonce','role']);
  if(!id(input.nonce)||!['rider','driver'].includes(input.role))fail('INVALID_REQUEST',400);
  const identity=await ownerIdentity.lookup(ownerTokenDigest(token));if(!identity)fail('SESSION_REVOKED',401);
  const permission={action:input.role==='rider'?'route.prepare':'onboarding.manage',resource:'account:'+identity.subject};
  const principal=await authenticator.authorize(token,permission),fresh=await authenticator.authorize(token,permission);
  if(principal.role!==input.role||!samePrincipal(principal,fresh)||['subject','accountId','sessionId','deviceId','recoveryEpoch','tokenDigest'].some(k=>principal[k]!==identity[k]))fail();
  const expiresAt=Math.min(principal.expiresAt,fresh.expiresAt,clock()+30);if(expiresAt<=clock())fail();
  return Response.json({active:true,role:principal.role,subject:principal.subject,accountId:principal.accountId,sessionId:principal.sessionId,deviceId:principal.deviceId,recoveryEpoch:principal.recoveryEpoch,expiresAt,nonce:input.nonce},{headers:{'cache-control':'no-store','x-content-type-options':'nosniff'}});
 }
}
