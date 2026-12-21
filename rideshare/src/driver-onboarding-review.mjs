import {samePrincipal,AuthError,record} from './auth.mjs';
import {documentBinding} from './private-evidence-vault.mjs';
const id=x=>typeof x==='string'&&/^[A-Za-z0-9_-]{1,128}$/.test(x);
const fail=(code,status=403)=>{throw new AuthError(code,status);};
const outcomes=new Set(['REMEDIATION_REQUIRED','REJECTED','APPROVED','REVOKED']);
const reasons=new Set(['licence_missing','insurance_missing','registration_missing','inspection_missing','background_check_missing','document_expired','document_invalid','transport_authority_pending','safety_review']);
export function createDriverOnboardingReviewService({authenticator,store,verifyIndependentDecision,verifyPrivateReceipt,preparePrivateReview,clock=()=>Math.floor(Date.now()/1000)}){
 if(!authenticator?.authorize||!store?.read||!store?.writeCAS||typeof verifyIndependentDecision!=='function')fail('REVIEW_AUTHORITY_UNAVAILABLE',503);
 const scopeFor=driverId=>({action:'onboarding.review',resource:'account:'+driverId});
 async function load(token,driverId){
  if(!id(driverId))fail('INVALID_REVIEW',400);
  const actor=await authenticator.authorize(token,scopeFor(driverId));
  if(actor?.role!=='operator'||!id(actor.subject)||!id(actor.accountId)||actor.subject===driverId||!Number.isSafeInteger(actor.expiresAt)||actor.expiresAt<=clock())fail('REVIEW_SCOPE_DENIED');
  const current=await store.read(driverId);
  if(!current)fail('ONBOARDING_NOT_FOUND',404);
  if(current.accountId===actor.accountId)fail('REVIEW_SCOPE_DENIED');
  return {actor,current};
 }
 async function recheck(token,driverId,actor){const fresh=await authenticator.authorize(token,scopeFor(driverId));if(!samePrincipal(fresh,actor)||fresh.expiresAt<=clock())fail('REVIEW_SCOPE_DENIED')}
 async function documentStatus(row,d){
  if(d.expiresAt<=clock())return 'EXPIRED';
  if(typeof verifyPrivateReceipt!=='function')return 'UNVERIFIED';
  try{return await verifyPrivateReceipt(d.privateRef,documentBinding(row,d))===true?'SUBMITTED':'UNVERIFIED'}catch(e){if(e instanceof AuthError&&e.status===403)return 'UNVERIFIED';fail('PRIVATE_RECEIPT_UNAVAILABLE',503)}
 }
 return Object.freeze({
 async read(token,driverId){
  const {actor,current}=await load(token,driverId);
  const documents=await Promise.all(current.documents.map(async d=>({kind:d.kind,expiresAt:d.expiresAt,status:await documentStatus(current,d)})));
  await recheck(token,driverId,actor);
  const latest=await store.read(driverId);if(latest?.revision!==current.revision)fail('STALE_REVISION',409);
  return {driverId,vehicleId:current.vehicleId,revision:current.revision,status:current.status==='APPROVED'&&(!documents.length||documents.some(d=>d.status!=='SUBMITTED'))?'REMEDIATION_REQUIRED':current.status,documents,remediation:current.remediation??[]};
 },
 async prepareEvidence(token,input){
  record(input,['driverId','expectedRevision','kind']);
  const {actor,current}=await load(token,input.driverId);
  if(current.revision!==input.expectedRevision)fail('STALE_REVISION',409);
  const d=current.documents.find(x=>x.kind===input.kind);
  if(!d||await documentStatus(current,d)!=='SUBMITTED')fail('INVALID_PRIVATE_RECEIPT');
  if(typeof preparePrivateReview!=='function')fail('PRIVATE_REVIEW_UNAVAILABLE',503);
  const grant=await preparePrivateReview({...documentBinding(current,d),revision:current.revision,reviewerId:actor.subject,reviewerAccountId:actor.accountId,sessionId:actor.sessionId??null,sessionExpiresAt:actor.expiresAt},d.privateRef);
  await recheck(token,input.driverId,actor);
  if((await store.read(input.driverId))?.revision!==current.revision)fail('STALE_REVISION',409);
  return grant;
 },
 async decide(token,input){
  record(input,['driverId','commandId','expectedRevision','attestation']);
  if(!id(input.driverId)||!id(input.commandId)||!Number.isSafeInteger(input.expectedRevision)||input.expectedRevision<1||typeof input.attestation!=='string'||input.attestation.length>32768)fail('INVALID_REVIEW',400);
  const {actor,current}=await load(token,input.driverId);
  if(current.revision!==input.expectedRevision)fail('STALE_REVISION',409);
  const binding={driverId:input.driverId,vehicleId:current.vehicleId,revision:current.revision,accountId:current.accountId,reviewerId:actor.subject,reviewerAccountId:actor.accountId};
  let proof;try{proof=await verifyIndependentDecision(input.attestation,binding);}
  catch{fail('REVIEW_PROOF_UNAVAILABLE',503);}
  if(!proof||!outcomes.has(proof.status)||proof.driverId!==input.driverId||proof.vehicleId!==current.vehicleId||proof.revision!==current.revision||proof.accountId!==current.accountId||proof.reviewerId!==actor.subject||proof.reviewerAccountId!==actor.accountId||
     !Array.isArray(proof.remediation)||proof.remediation.length>10||proof.remediation.some(x=>!reasons.has(x))||!id(proof.authorityRef)||!Number.isSafeInteger(proof.expiresAt)||proof.expiresAt<=clock())
     fail('INVALID_REVIEW_PROOF');
  const approve=async()=>{
   if(proof.status!=='APPROVED')return;
   if(proof.remediation.length||!current.documents.length||!['REVIEW_REQUIRED','REMEDIATION_REQUIRED'].includes(current.status))fail('INVALID_REVIEW_PROOF');
   if((await Promise.all(current.documents.map(d=>documentStatus(current,d)))).some(x=>x!=='SUBMITTED'))fail('INVALID_PRIVATE_RECEIPT');
  };
  await approve();
  const next={...current,revision:current.revision+1,status:proof.status,remediation:[...proof.remediation],lastReview:{reviewerId:actor.subject,reviewerAccountId:actor.accountId,authorityRef:proof.authorityRef,reviewedRevision:current.revision,reviewedAt:clock()}};
  const guard=async()=>{await recheck(token,input.driverId,actor);await approve();await recheck(token,input.driverId,actor);if(proof.expiresAt<=clock())fail('REVIEW_SCOPE_DENIED');};
  await guard();const ok=await store.writeCAS(input.driverId,input.expectedRevision,input.commandId,next,guard);
  if(!ok)fail('STALE_OR_DUPLICATE',409);
  return Object.freeze({driverId:input.driverId,revision:next.revision,status:next.status,remediation:next.remediation});
 }});
}
