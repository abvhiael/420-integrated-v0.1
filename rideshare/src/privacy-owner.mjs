import {createPublicKey,randomBytes,verify} from 'node:crypto';
import {AuthError,record} from './auth.mjs';
import {digest} from './privacy-erasure.mjs';
import {verifyErasureReceipts,assertPrivacyGovernance,assertRetentionPolicy} from './privacy-operations-controls.mjs';
const fail=(code='PRIVACY_OWNER_UNAVAILABLE',status=503)=>{throw new AuthError(code,status)};
const id=x=>typeof x==='string'&&/^[A-Za-z0-9_-]{1,128}$/.test(x);
const sha=x=>typeof x==='string'&&/^[a-f0-9]{64}$/.test(x);
const integer=x=>Number.isSafeInteger(x)&&x>=0;
const key=x=>x?.type==='public'?x:createPublicKey(x);
export function createPrivacyOwner({call,publicKey,release,requiredProviders,providerKeys,clock=()=>Math.floor(Date.now()/1000)}){
 const pinned=key(publicKey);if(pinned.asymmetricKeyType!=='ed25519'||typeof call!=='function'||!Array.isArray(requiredProviders)||!providerKeys)fail();
 const ids=requiredProviders.map(p=>p.providerId),fingerprints=ids.map(i=>key(providerKeys[i]).export({type:'spki',format:'der'}).toString('hex'));
 if(new Set(ids).size!==ids.length||new Set(fingerprints).size!==ids.length||fingerprints.includes(pinned.export({type:'spki',format:'der'}).toString('hex'))||ids.some(i=>!id(i))||['backup','replica','provider'].some(k=>!requiredProviders.some(p=>p.kind===k)))fail('PRIVACY_INVENTORY_INVALID');
 async function request(operation,binding){
  const q={schema:'liftd-privacy/v1',operation,nonce:randomBytes(24).toString('base64url'),binding:{release,...binding}};
  const w=await call(q);record(w,['payload','signature']);
  if(typeof w.payload!=='string'||w.payload.length>60000||typeof w.signature!=='string'||w.signature.length!==86)fail();
  const p=Buffer.from(w.payload,'base64url'),sig=Buffer.from(w.signature,'base64url');if(p.toString('base64url')!==w.payload||sig.toString('base64url')!==w.signature||!verify(null,p,pinned,sig))fail('PRIVACY_SIGNATURE_INVALID');
  const v=JSON.parse(new TextDecoder('utf-8',{fatal:true}).decode(p));record(v,['schema','operation','nonce','bindingHash','issuedAt','expiresAt','result']);
  const n=clock();if(v.schema!=='liftd-privacy-receipt/v1'||v.operation!==operation||v.nonce!==q.nonce||v.bindingHash!==digest(q.binding)||!integer(v.issuedAt)||!integer(v.expiresAt)||v.issuedAt>n||v.expiresAt<=n||v.expiresAt-v.issuedAt>30||!v.result||typeof v.result!=='object')fail();
  return v.result;
 }
 return Object.freeze({
  async ready(){try{const v=await request('governance',{});assertPrivacyGovernance(v.governance);assertRetentionPolicy(v.policy,clock());return v.inventoryDigest===digest(requiredProviders)}catch{return false}},
  async authorize(p,b){if(p.role!=='operator'||[p.subject,p.accountId].includes(b.subjectRef))fail('PRIVACY_OPERATOR_DENIED',403);const principal={subject:p.subject,accountId:p.accountId,sessionId:p.sessionId,deviceId:p.deviceId,recoveryEpoch:p.recoveryEpoch,tokenDigest:p.tokenDigest};const input={principal,...b};const v=await request('authorize',input);if(v.allowed!==true||v.bindingHash!==digest(input)||!integer(v.expiresAt)||v.expiresAt<=clock()||v.expiresAt>p.expiresAt)fail('PRIVACY_OPERATOR_DENIED',403);return v},
  async tombstone(b){const v=await request('tombstone',b);if(v.routeRef!==b.routeRef||v.bindingHash!==b.bindingHash||!id(v.receiptId))fail('PRIVACY_JOURNAL_UNCONFIRMED');return v},
  async status(b){const v=await request('status',b);if(v.routeRef!==b.routeRef||v.bindingHash!==b.bindingHash||typeof v.erased!=='boolean')fail('PRIVACY_JOURNAL_UNCONFIRMED');return v},
  async erasure(b){const v=await request('erasure',b);const result=verifyErasureReceipts({subjectRef:b.subjectRef,requestRef:b.requestRef,receipts:v.receipts,requiredProviders,providerKeys,now:clock()});if(v.receipts.some(x=>x.digest!==b.bindingHash)||new Set(v.receipts.map(x=>x.receiptId)).size!==v.receipts.length)fail('PRIVACY_ERASURE_BINDING_INVALID');return {...result,providerReceipts:v.receipts}},
  async alert(b){const v=await request('alert',b);if(v.alertId!==b.alertId||v.accepted!==true||!id(v.receiptId))fail('PRIVACY_ALERT_UNCONFIRMED');return v},
  async hold(b){const v=await request('hold',b);if(v.bindingHash!==digest(b)||v.approved!==true||!id(v.legalApprover)||!id(v.privacyApprover)||v.legalApprover===v.privacyApprover||!sha(v.policyDigest)||!sha(v.approvalDigest)||!integer(v.expiresAt)||v.expiresAt<=clock())fail('PRIVACY_HOLD_DENIED',403);return v}
 });
}
