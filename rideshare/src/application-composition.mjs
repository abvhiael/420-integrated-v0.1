import {createMobileSso} from './mobile-sso.mjs';
import {createMobileSessionHandler} from './mobile-session.mjs';
import {createOperationalSafetyService} from './operational-safety-service.mjs';
import {createSafetyOwner} from './safety-owner.mjs';
import {createReputationOwner,createReputationCallback,createReputationOutbox} from './reputation-owner.mjs';
import {createCanonicalArbitrationWitness} from './canonical-arbitration-witness.mjs';
import {createArbitrationService,createArbitrationWalletResolver} from './arbitration-service.mjs';
import {createMembershipAuthority,createNotificationConsentAuthority,createCommunicationCallback} from './communication-membership.mjs';
import {createCanonicalMessengerProvider,createMessengerCipher} from './canonical-messenger-provider.mjs';
import {createCanonicalMessengerWitness} from './canonical-messenger-witness.mjs';
import {createCanonicalNotificationProvider,createNotificationOutbox} from './notification-outbox.mjs';
import {createPrivateEvidenceVault} from './private-evidence-vault.mjs';
import {createCanonicalFinancialOwner} from './canonical-financial-owner.mjs';
import {createDispatchExpiryWorker} from './dispatch-expiry-worker.mjs';
import {createRequestAuthority} from './request-authority.mjs';
import {bearerPattern} from './auth.mjs';
import {createIdentityOwner} from './identity-owner.mjs';
import {createRegistryAuthority} from './registry-authority.mjs';
import {AuthError,createAuthenticator} from './auth.mjs';
import {createHttpHandler} from './http.mjs';
import {validateDeploymentConfig,assessReadiness} from './deployment-security.mjs';
import {createProviderClient,authorityDigest,locationKeyDigest} from './runtime-provider.mjs';
import {createPostgresTripStore} from './postgres-store.mjs';
import {createLocationRoutingAdapter,createPrivateLocationStore,createLocationService} from './location.mjs';
import {createEligibilityAdapter} from './eligibility.mjs';
import {createAvailabilityVerifier,createDispatchAdapter} from './dispatch.mjs';
import {createFareRulesAdapter,createPickupViabilityAdapter} from './fare.mjs';
import {createQuoteService} from './quotes.mjs';
import {createPayAuthority} from './pay-authority.mjs';
import {createPaymentService} from './payments.mjs';
import {createTripService} from './service.mjs';
import {createSafetyService} from './safety.mjs';
import {createPostgresRiderPreferenceStore} from './postgres-rider-preferences.mjs';
import {createRiderPreferenceService} from './rider-preferences.mjs';
import {createPostgresDriverOnboardingStore} from './postgres-driver-onboarding.mjs';
import {createDriverOnboardingService} from './driver-onboarding.mjs';
import {createDriverOnboardingReviewService} from './driver-onboarding-review.mjs';
import {createDriverOfferService} from './driver-offers.mjs';
import {createIdentityConsentGuard} from './identity-consent-guard.mjs';
import {createTripCommunicationService} from './trip-communications.mjs';
import {createOperatorMonitors} from './operator-monitors.mjs';
import {createPostgresOperatorAudit} from './postgres-operator-audit.mjs';
import {createOperatorConsoleService} from './operator-console.mjs';
import {createPostgresTravelConsentStore} from './postgres-travel-consent.mjs';
import {createTravelHandoffService} from './travel-handoff.mjs';
import {createSupportCaseService} from './support-cases.mjs';
import {createReviewService} from './reviews.mjs';
import {createFraudService} from './fraud.mjs';
import {createEconomicReconciliationService} from './economic-reconciliation.mjs';
import {emitPrivacyMetric} from './privacy-telemetry.mjs';
import {createPrivacyOwner} from './privacy-owner.mjs';
import {createPrivacyWorker} from './privacy-worker.mjs';
import {createPrivacyService} from './privacy-retention.mjs';
import {canonical} from './canonical.mjs';

const fail=()=>{throw new AuthError('APPLICATION_CONFIGURATION_REQUIRED',503)};
const payMethods=['prepare','wallet','event','operation','meter','rules','funding','beneficiary'];
export const SIGNED_PROVIDERS=Object.freeze(['session','location','driverRegistry','vehicleRegistry','transport','fareRules','pickup','subsidy',...payMethods.map(x=>'pay_'+x)]);
export const JSON_PROVIDERS=Object.freeze(['vault','review','messengerGrant','messengerRead','messengerSend','notifications']);
export const HANDLER_DEPENDENCIES=Object.freeze(['trip','location','dispatch','quote','payment','safety','preferences','onboarding','onboardingReview','offers','communication','operator','travel','support','review','fraud','economic','privacy']);
const within=(n,min,max)=>Number.isSafeInteger(n)&&n>=min&&n<=max;
function reply(status,error){return new Response(JSON.stringify({error}),{status,headers:{'content-type':'application/json','cache-control':'no-store','x-content-type-options':'nosniff'}})}
/** No injected service implementations, fabricated authority, auto-migration or public admission. */
export function createApplication({config,pool,transport=fetch,clock=()=>Math.floor(Date.now()/1000)}){
 const deployment=validateDeploymentConfig(config);
 const a=config.application;
 if(!a||typeof pool?.query!=='function'||typeof pool?.connect!=='function'||typeof clock!=='function'||
  !within(a.availabilitySeconds,1,300)||!within(a.assignmentSeconds,1,300)||!within(a.quoteSeconds,1,300)||
  !within(a.locationRetentionSeconds,1,2592000)||!within(a.providerTimeoutMs,1,10000)||
  a.providerTimeoutMs>config.limits.timeoutMs||!within(a.ratePerMinute,1,600)||!within(a.maxConcurrent,1,32))fail();
 const trust=a.trust;
 if(!trust||!a.locationKeys||!a.activeLocationKey||
  authorityDigest(trust.identity)!==config.identityKeyDigest||
  authorityDigest(trust.session)!==config.sessionKeyDigest||
  locationKeyDigest(a.locationKeys)!==config.locationKeyDigest)fail();
 for(const name of SIGNED_PROVIDERS)authorityDigest(trust[name]);
 // Each configured authority is independently selected and the existing verifiers enforce their separation rules.
 if(!a.providers||Object.keys(a.providers).some(k=>![...SIGNED_PROVIDERS,...JSON_PROVIDERS].includes(k)))fail();
 if(!a.providers.vault||!a.providers.review||a.providers.vault.endpoint===a.providers.review.endpoint||
  a.providers.vault.credential===a.providers.review.credential)fail();
 const clients=Object.fromEntries([...SIGNED_PROVIDERS,...JSON_PROVIDERS].map(name=>[name,createProviderClient(a.providers[name],{
  media:SIGNED_PROVIDERS.includes(name)?'application/jwt':'application/json',transport,timeoutMs:a.providerTimeoutMs})]));
 const call=name=>clients[name].call;
 const ownerIdentity=a.identityOwner?createIdentityOwner(a.identityOwner,{transport,timeoutMs:a.providerTimeoutMs,clock}):undefined;
 const registry=a.registryAuthority?createRegistryAuthority(a.registryAuthority,{transport,timeoutMs:a.providerTimeoutMs}):undefined;
 if(Boolean(ownerIdentity)!==Boolean(registry))fail();
 if(registry&&a.registryAuthority.chainId!==a.pay.chainId)fail();
 const requireAdmission=registry?.require;
 const resolveSession=call('session');
 const rawAuthenticator=createAuthenticator({identity:trust.identity,sessionAuthority:trust.session,resolveSession,ownerIdentity,requireAdmission,clock});
 const requestAuthority=ownerIdentity?createRequestAuthority(rawAuthenticator,pool):undefined;
 const authenticator=requestAuthority?.authenticator??rawAuthenticator;
 const mobileSso=a.mobileSso&&ownerIdentity&&deployment.environment==='testnet'?createMobileSso({secret:a.identityOwner.secret,origin:deployment.origin,redirectUri:a.mobileSso.redirectUri,pool,transport,clock}):null;
 const mobileSession=ownerIdentity?createMobileSessionHandler({ownerIdentity,authenticator,clock}):null;
 if(requestAuthority)pool=requestAuthority.pool;
 let safetyOps,safetyClient,privacyOwner,privacyWorker,privacyClient;
 if(a.privacyOperations){
  const p=a.privacyOperations;if(!p.vaultPublicKey||p.vaultPublicKey===p.publicKey)fail();const release={environment:deployment.environment,releaseSha:deployment.releaseSha,configDigest:deployment.configDigest};
  if(!ownerIdentity||!registry||[...Object.values(a.providers),a.safetyOperations?.provider].filter(Boolean).some(v=>v.credential===p.provider.credential||new URL(v.endpoint).origin===new URL(p.provider.endpoint).origin)||[a.safetyOperations?.publicKey,a.disputes?.reputation?.publicKey].includes(p.publicKey))fail();
  privacyClient=createProviderClient(p.provider,{media:'application/json',transport,timeoutMs:a.providerTimeoutMs});
  privacyOwner=createPrivacyOwner({call:privacyClient.call,publicKey:p.publicKey,release,requiredProviders:p.requiredProviders,providerKeys:p.providerKeys,clock});
  privacyWorker=createPrivacyWorker({pool,owner:privacyOwner,clock,intervalSeconds:p.intervalSeconds,emit:emitPrivacyMetric});
 }
 if(a.safetyOperations){
  if(!ownerIdentity||!registry||[a.communications?.messenger?.publicKey,a.communications?.notifications?.publicKey,a.disputes?.reputation?.publicKey].includes(a.safetyOperations.publicKey)||Object.values(a.providers).some(p=>p.credential===a.safetyOperations.provider.credential||new URL(p.endpoint).origin===new URL(a.safetyOperations.provider.endpoint).origin))fail();
  safetyClient=createProviderClient(a.safetyOperations.provider,{media:'application/json',transport,timeoutMs:a.providerTimeoutMs});
  const owner=createSafetyOwner({call:safetyClient.call,publicKey:a.safetyOperations.publicKey,clock});
  safetyOps=createOperationalSafetyService({pool,authenticator,owner,release:{environment:deployment.environment,releaseSha:deployment.releaseSha,configDigest:deployment.configDigest},evidenceKeys:a.safetyOperations.evidenceKeys,activeEvidenceKey:a.safetyOperations.activeEvidenceKey,clock});
 }
 // Existing isolated rehearsals may omit the managed communications config;
 // never fall back to unsigned/unencrypted legacy owner calls.
 const unavailable=async()=>{throw new AuthError('COMMUNICATION_OWNER_NOT_ADMITTED',503)};
 let messenger={authorizeTrip:unavailable,read:unavailable,send:unavailable},outbox=null,messengerWitness=null;
 if(a.communications){
  if(!ownerIdentity||!registry||a.communications.messenger.chain.chainId!==a.pay.chainId)fail();
  const m=a.communications.messenger,n=a.communications.notifications;
  const endpoints=['messengerGrant','messengerRead','messengerSend'].map(k=>new URL(a.providers[k].endpoint).origin);
  if(new Set(endpoints).size!==1||endpoints[0]===new URL(a.providers.notifications.endpoint).origin||m.publicKey===n.publicKey)fail();
  messengerWitness=createCanonicalMessengerWitness(m.chain,{transport,timeoutMs:a.providerTimeoutMs});
  messenger=createCanonicalMessengerProvider({grantCall:call('messengerGrant'),readCall:call('messengerRead'),sendCall:call('messengerSend'),publicKey:m.publicKey,
   cipher:createMessengerCipher(m.encryption),witness:messengerWitness,clock});
  outbox=createNotificationOutbox({pool,provider:createCanonicalNotificationProvider({call:call('notifications'),publicKey:n.publicKey,clock}),clock});
 }
 const tripStore=createPostgresTripStore(pool,{onTransition:outbox?.enqueue});
 const callback=a.communications?createCommunicationCallback({membership:createMembershipAuthority({identityOwner:ownerIdentity,registry,resolveSession,sessionTrust:trust.session,store:tripStore,clock}),consent:createNotificationConsentAuthority(pool),membershipCredential:a.communications.messenger.membershipCredential,consentCredential:a.communications.notifications.consentCredential}):null;
 const routingAdapter=createLocationRoutingAdapter({authority:trust.location,resolveRoute:call('location'),clock});
 const privateStore=createPrivateLocationStore(pool,{keys:Object.fromEntries(Object.entries(a.locationKeys).map(([k,v])=>[k,Buffer.from(v,'base64')])),activeKey:a.activeLocationKey,retentionSeconds:a.locationRetentionSeconds,verifyRoute:routingAdapter.resolve,privacyOwner,clock});
 const location=createLocationService({authenticator,tripStore,privateStore,routingAdapter,clock,verifyDriver:(trip,principal)=>eligibilityAdapter.admissionFor(trip,{action:'start',expectedRevision:trip.revision},principal)});
 const eligibilityAdapter=createEligibilityAdapter({driverRegistry:trust.driverRegistry,vehicleRegistry:trust.vehicleRegistry,transportAuthority:trust.transport,
  resolveDriver:call('driverRegistry'),resolveVehicle:call('vehicleRegistry'),resolveTransport:call('transport'),routeScopeFor:location.routeScopeFor,clock});
 const verifyAvailability=createAvailabilityVerifier({sessionAuthority:trust.session,resolveSession,ownerIdentity,requireAdmission,clock});
 // Independent admission is not established in R02; no mutable environment or client flag can enable it.
 const isPaused=()=>true;
 const dispatch=createDispatchAdapter({pool,authenticator,eligibilityAdapter,verifyAvailability,availabilitySeconds:a.availabilitySeconds,assignmentSeconds:a.assignmentSeconds,clock,isPaused});
 const rulesAdapter=createFareRulesAdapter({authority:trust.fareRules,resolveRules:call('fareRules'),clock});
 const viabilityAdapter=createPickupViabilityAdapter({pickupAuthority:trust.pickup,subsidyAuthority:trust.subsidy,resolvePickup:call('pickup'),resolveSubsidy:call('subsidy'),clock});
 const quote=createQuoteService({pool,authenticator,locationService:location,privateStore,rulesAdapter,viabilityAdapter,quoteSeconds:a.quoteSeconds,clock,isPaused});
 const financialOwner=a.canonicalFinancialOwner?createCanonicalFinancialOwner(a.canonicalFinancialOwner,a.pay,{transport,timeoutMs:a.providerTimeoutMs,clock}):undefined;
 const authority=createPayAuthority({config:a.pay,financialOwner,authorities:Object.fromEntries(payMethods.map(x=>[x,trust['pay_'+x]])),resolvers:Object.fromEntries(payMethods.map(x=>[x,call('pay_'+x)])),verifyWalletBinding:registry?.wallet,clock});
 const payment=createPaymentService({pool,authenticator,authority,clock,isPaused});
 const trip=createTripService({authenticator,store:tripStore,eligibilityAdapter,privateLocationStore:privateStore,dispatchAdapter:dispatch,quoteService:quote,paymentService:payment,clock,isPaused});
 const expiryWorker=createDispatchExpiryWorker({pool,store:tripStore,dispatch,quote,payment,clock});
 const safety=createSafetyService({pool,store:tripStore,authenticator,paymentService:payment,onIncident:safetyOps?.onIncident,verifyOperator:safetyOps?.verifyOperator,clock});
 const preferenceStore=createPostgresRiderPreferenceStore(pool);
 const preferences=createRiderPreferenceService({authorize:authenticator.authorize,store:preferenceStore});
 const onboardingStore=createPostgresDriverOnboardingStore(pool);
 const vault=createPrivateEvidenceVault({call:call('vault'),endpoint:a.providers.vault.endpoint,publicKey:a.privacyOperations?.vaultPublicKey,clock});
 const onboarding=createDriverOnboardingService({authenticator,store:onboardingStore,clock,verifyPrivateReceipt:vault.verifyReceipt,preparePrivateUpload:vault.prepareUpload});
 const onboardingReview=createDriverOnboardingReviewService({authenticator,store:onboardingStore,clock,verifyPrivateReceipt:vault.verifyReceipt,preparePrivateReview:vault.prepareReview,verifyIndependentDecision:async(attestation,binding)=>{
  const proof=await call('review')({attestation,binding});
  if(!proof||Object.entries(binding).some(([k,v])=>proof[k]!==v))fail();
  return proof;
 }});
 const offers=createDriverOfferService({pool,authenticator,tripService:trip,eligibilityAdapter,verifyAvailability,clock,isPaused});
 const consentGuard=createIdentityConsentGuard({authenticator,preferences,clock});
 const communication=createTripCommunicationService({authenticator,store:tripStore,messenger,
  notifications:{publish:async request=>{if(!outbox)await unavailable();const current=await tripStore.get(request.event.tripId);if(!current||current.revision!==request.event.revision||current.riderId!==request.recipient)throw new AuthError('EVENT_AUTHORITY_CHANGED',403);return outbox.enqueue(pool,current)}},
  preferencesFor:(_subject,accountId)=>preferenceStore.read(accountId),consentGuard,clock});
 const monitors=createOperatorMonitors({pool,tripStore,eligibilityAdapter,clock});
 const operator=createOperatorConsoleService({authenticator,tripStore,dispatchMonitor:monitors.dispatch,eligibilityMonitor:monitors.eligibility,safetyService:safety,audit:createPostgresOperatorAudit(pool),verifyOperator:safetyOps?.verifyOperator,clock});
 const travel=createTravelHandoffService({authenticator,tripStore,consentStore:createPostgresTravelConsentStore(pool,{clock}),clock});
 let repOutbox,repCallback,repOwner,arbitration,arbWitness;const disputeClients=[];
 if(a.disputes){
  if(!registry||!ownerIdentity||a.disputes.arbitration.chain.chainId!==a.pay.chainId||a.disputes.arbitration.chain.originComponentId!==a.registryAuthority.componentId)fail();
  const rep=a.disputes.reputation,arb=a.disputes.arbitration;
  const origin=x=>new URL(x.endpoint).origin;
  if(origin(rep.provider)!==origin(rep.moderatorProvider)||origin(rep.provider)===origin(arb.walletProvider)||rep.callbackCredential===rep.provider.credential||rep.callbackCredential===rep.moderatorProvider.credential||rep.callbackCredential===arb.walletProvider.credential)fail();
  const provider=cfg=>{const c=createProviderClient(cfg,{media:'application/json',transport,timeoutMs:a.providerTimeoutMs});disputeClients.push(c);return c};
  repOwner=createReputationOwner({call:provider(rep.provider).call,moderateCall:provider(rep.moderatorProvider).call,publicKey:rep.publicKey,clock});
  repOutbox=createReputationOutbox({pool,owner:repOwner,clock});repCallback=createReputationCallback({pool,credential:rep.callbackCredential,clock});
  arbWitness=createCanonicalArbitrationWitness(arb.chain,{transport,timeoutMs:a.providerTimeoutMs});
  arbitration=createArbitrationService({pool,authenticator,witness:arbWitness,resolveWallet:createArbitrationWalletResolver({call:provider(arb.walletProvider).call,chainId:arb.chain.chainId}),clock});
 }
 const support=createSupportCaseService({pool,authenticator,arbitration,onCase:safetyOps?.onCase,verifyOperator:safetyOps?.verifyOperator,clock});
 const review=createReviewService({pool,authenticator,reputationOutbox:repOutbox,verifyModerator:repOwner?.verifyModerator,clock});
 const fraud=createFraudService({pool,authenticator,verifyOperator:safetyOps?.verifyOperator,clock});
 const economic=createEconomicReconciliationService({pool,authenticator,clock});
 const privacy=createPrivacyService({pool,authenticator,owner:privacyOwner,clock});
 const wrapped=safetyOps?safetyOps.wrap(safety,support):{safety,support};
 const services=Object.freeze({trip,location,dispatch,quote,payment,safety:wrapped.safety,preferences,onboarding,onboardingReview,offers,communication,operator,travel,support:wrapped.support,review,fraud,economic,privacy});
 const actual=createHttpHandler(...HANDLER_DEPENDENCIES.map(n=>services[n]));
 async function handleProtected(request){
  const path=new URL(request.url).pathname;
  if(path==='/v1/rideshare/mobile/session')return mobileSession?mobileSession(request):reply(503,'MOBILE_AUTHORITY_UNAVAILABLE');
  if(/^\/v1\/rideshare\/privacy\/legal-holds\/[A-Za-z0-9_-]{1,128}$/.test(path)){try{const auth=request.headers.get('authorization')??'';if(!privacyOwner||request.method!=='POST'||!bearerPattern.test(auth)||request.headers.get('content-type')!=='application/json')return reply(403,'PRIVACY_HOLD_DENIED');const body=await request.json();return Response.json(await privacy.legalHold(auth.slice(7),path.split('/').at(-1),body),{headers:{'cache-control':'no-store','x-content-type-options':'nosniff'}})}catch(e){return reply(e instanceof AuthError?e.status:503,'PRIVACY_HOLD_DENIED')}}
  if(path.startsWith('/v1/rideshare/operations/'))return safetyOps?safetyOps.handle(request):reply(503,'SAFETY_OWNER_NOT_ADMITTED');
  // No trip creation or financial write path may be enabled through the isolated composition.
  // Read-only payment projections and safe existing trip recovery remain subject to canonical auth.
  if(request.method!=='GET'&&(path==='/v1/rideshare/trips'||/^\/v1\/rideshare\/trips\/[^/]+\/payments(?:\/|$)/.test(path))){
   if(!bearerPattern.test(request.headers.get('authorization')??''))return reply(401,'BEARER_REQUIRED');
   return reply(403,'EXTERNAL_ADMISSION_REQUIRED');
  }
  return actual(request);
 }
 async function handle(request){
  if(/^\/v1\/rideshare\/mobile\/(start|callback|exchange|revoke)$/.test(new URL(request.url).pathname)){try{return mobileSso?await mobileSso(request):reply(503,'MOBILE_AUTHORITY_UNAVAILABLE')}catch(e){return reply(e instanceof AuthError?e.status:503,'MOBILE_SIGN_IN_DENIED')}}
  if(new URL(request.url).pathname.startsWith('/v1/rideshare/internal/reputation/'))return repCallback?repCallback(request):reply(503,'REPUTATION_OWNER_NOT_ADMITTED');
  if(new URL(request.url).pathname.startsWith('/v1/rideshare/internal/communications/'))return callback?callback(request):reply(503,'COMMUNICATION_OWNER_NOT_ADMITTED');
  if(!requestAuthority)return handleProtected(request);
  try{return await requestAuthority.run(async()=>{
   const response=await handleProtected(request);
   if(response.ok)await requestAuthority.verify(true);
   return response;
  })}catch(e){return reply(e instanceof AuthError?e.status:503,e instanceof AuthError?e.code:'AUTHORITY_UNAVAILABLE')}
 }
 async function ready(){
  try{
   const db=await assessReadiness(pool,{minimumMigrations:22});
   if(db.ready!==true||db.role!==deployment.role)return {ready:false};
   // All configured credentials are checked; do not expose endpoint names or credentials in public status.
   const result=await Promise.all([...Object.values(clients).map(c=>c.ready()),...(ownerIdentity?[ownerIdentity.ready(),registry.ready()]:[]),...(financialOwner?[financialOwner.ready()]:[]),...(messengerWitness?[messengerWitness.ready()]:[]),...disputeClients.map(c=>c.ready()),...(arbWitness?[arbWitness.ready()]:[]),...(safetyOps?[safetyClient.ready(),safetyOps.ready()]:[]),...(privacyOwner?[privacyClient.ready(),privacyOwner.ready()]:[])]);
   return Object.freeze({ready:result.every(Boolean)});
  }catch{return {ready:false}}
 }
 return Object.freeze({handle,ready,reconcilePrivacyRestore:privacyWorker?.reconcileRestore,runPrivacyRetention:privacyWorker?.runOnce,runDispatchExpiry:async()=>{if(!safetyOps){const result=await expiryWorker.runOnce();if(outbox)await outbox.runOnce();if(repOutbox)await repOutbox.runOnce();return result}const work=[['dispatch',()=>expiryWorker.runOnce()],['notifications',()=>outbox.runOnce()],['reputation',()=>repOutbox.runOnce()],['safety',async()=>{const result=await Promise.allSettled([safetyOps.routeOnce(),safetyOps.flushAudit()]);if(result.some(x=>x.status==='rejected'))throw new AuthError('SAFETY_ESCALATION_INCOMPLETE',503);return {busy:false}}]];const results=await Promise.allSettled(work.map(([name,run])=>safetyOps.trackWorker(name,run)));if(results.some(x=>x.status==='rejected'))throw new AuthError('SAFETY_WORKER_INCOMPLETE',503);return results[0].value},dependencyNames:HANDLER_DEPENDENCIES,attestation:deployment});
}
