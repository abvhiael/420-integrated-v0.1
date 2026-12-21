import {createHash,randomBytes,timingSafeEqual} from 'node:crypto';
import {AuthError,record,createAuthorityVerifier,validateSessionGrants} from './auth.mjs';
import {canonical} from './canonical.mjs';
import {digest} from './communication-proof.mjs';
import {allowedNotification} from './trip-communications.mjs';
const fail=()=>{throw new AuthError('COMMUNICATION_SCOPE_DENIED',403)};
const id=x=>typeof x==='string'&&/^[A-Za-z0-9_-]{1,128}$/.test(x);
const integer=x=>Number.isSafeInteger(x)&&x>=0;
const active=new Set(['ASSIGNED','ARRIVED','IN_PROGRESS']);
export const membershipFields=['tripId','tripRevision','subject','recipient','accountId','action','sessionId','deviceId','recoveryEpoch','tokenDigest','expiresAt','contextHash'];
export function membershipScope(g){record(g,membershipFields);if(![g.tripId,g.subject,g.recipient,g.accountId,g.sessionId,g.deviceId].every(id)||g.subject!==g.accountId||g.subject===g.recipient||!integer(g.tripRevision)||g.tripRevision<1||!integer(g.recoveryEpoch)||!integer(g.expiresAt)||!['trip.message.read','trip.message.send'].includes(g.action)||!/^[a-f0-9]{64}$/.test(g.tokenDigest)||!/^0x[a-f0-9]{64}$/.test(g.contextHash))fail();return g}
export function createMembershipAuthority({identityOwner,registry,resolveSession,sessionTrust,store,clock=()=>Math.floor(Date.now()/1000)}){
 const verify=createAuthorityVerifier(sessionTrust,{purpose:'liftd_session_status',fields:['sessionId','deviceId','accountId','recoveryEpoch','nonce','tokenDigest','active','deviceActive','tokenActive','grants']});
 return async input=>{const g=membershipScope(input),q={subject:g.subject,accountId:g.accountId,sessionId:g.sessionId,deviceId:g.deviceId,recoveryEpoch:g.recoveryEpoch,tokenDigest:g.tokenDigest};
  const before=clock();if(g.expiresAt<=before)fail();await identityOwner.verify(q);
  const nonce=randomBytes(24).toString('base64url'),signed=await resolveSession({...q,nonce});await registry.require();const owner=await identityOwner.verify(q);
  const trip=await store.get(g.tripId),now=clock(),p=verify(signed,now);
  if(!trip||!active.has(trip.state)||trip.revision!==g.tripRevision||now<before||p.sub!==g.subject||p.nonce!==nonce||!['accountId','sessionId','deviceId','recoveryEpoch','tokenDigest'].every(k=>p[k]===g[k])||p.active!==true||p.deviceActive!==true||p.tokenActive!==true)fail();
  const role=trip.riderId===g.subject&&trip.driverId===g.recipient?'rider':trip.driverId===g.subject&&trip.riderId===g.recipient?'driver':null;
  const grants=validateSessionGrants(p.grants).filter(x=>!x.revoked&&x.role===role&&x.resource==='trip:'+g.tripId&&x.actions.includes(g.action)&&x.expiresAt>now);
  if(!role||grants.length!==1)fail();const expiresAt=Math.min(g.expiresAt,owner.expiresAt,p.exp,grants[0].expiresAt);if(expiresAt<=now)fail();
  return {approved:true,binding:digest(canonical(g)),expiresAt};
 };
}
export function createNotificationConsentAuthority(pool){return async p=>{record(p,['commandId','recipient','accountId','consentRevision','channel','event']);record(p.event,['type','tripId','state','revision']);
 const r=(await pool.query('SELECT o.*,p.revision AS current_consent,p.preferences,t.snapshot FROM liftd.communication_outbox o JOIN liftd.rider_preferences p ON p.account_id=o.account_id JOIN liftd.trips t ON t.trip_id=o.trip_id WHERE o.delivery_key=$1',[p.commandId])).rows[0];
 const approved=!!r&&r.status==='pending'&&r.recipient===p.recipient&&r.account_id===p.accountId&&Number(r.consent_revision)===p.consentRevision&&Number(r.current_consent)===p.consentRevision&&r.channel===p.channel&&allowedNotification(r.preferences)===p.channel&&p.event.type==='liftd.trip.status'&&r.trip_id===p.event.tripId&&Number(r.trip_revision)===p.event.revision&&r.state===p.event.state&&r.snapshot?.riderId===p.recipient&&r.snapshot?.revision===p.event.revision&&r.snapshot?.state===p.event.state;
 return {approved,binding:digest(canonical(p))};
}}
export function createCommunicationCallback({membership,consent,membershipCredential,consentCredential}){
 const hash=s=>createHash('sha256').update(s).digest();
 if(![membershipCredential,consentCredential].every(s=>typeof s==='string'&&/^[A-Za-z0-9_-]{43}$/.test(s))||membershipCredential===consentCredential)throw new AuthError('COMMUNICATION_CONFIGURATION_REQUIRED',503);
 return async request=>{try{const u=new URL(request.url),path=u.pathname,health=path==='/v1/rideshare/internal/communications/membership-ready',entry=path==='/v1/rideshare/internal/communications/membership'||health?[membership,membershipCredential]:path==='/v1/rideshare/internal/communications/notification-consent'?[consent,consentCredential]:null;
 if(u.search||u.hash)fail();
 if(!entry||request.method!==(health?'GET':'POST')||request.headers.has('origin')||request.headers.has('cookie')||!health&&request.headers.get('content-type')!=='application/json'||!timingSafeEqual(hash(request.headers.get('authorization')??''),hash('Bearer '+entry[1])))fail();
 if(health)return Response.json({ready:true},{headers:{'cache-control':'no-store'}});
 const raw=await request.text();if(Buffer.byteLength(raw)>8192)fail();return Response.json(await entry[0](JSON.parse(raw)),{headers:{'cache-control':'no-store'}});
 }catch(e){return Response.json({error:'COMMUNICATION_SCOPE_DENIED'},{status:e instanceof AuthError?e.status:503,headers:{'cache-control':'no-store'}})}};
}
