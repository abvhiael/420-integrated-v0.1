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
 if(requestAuthority)pool=requestAuthority.pool;
 const tripStore=createPostgresTripStore(pool);
 const routingAdapter=createLocationRoutingAdapter({authority:trust.location,resolveRoute:call('location'),clock});
 const privateStore=createPrivateLocationStore(pool,{keys:Object.fromEntries(Object.entries(a.locationKeys).map(([k,v])=>[k,Buffer.from(v,'base64')])),activeKey:a.activeLocationKey,retentionSeconds:a.locationRetentionSeconds,verifyRoute:routingAdapter.resolve,clock});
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
 const safety=createSafetyService({pool,store:tripStore,authenticator,paymentService:payment,clock});
 const preferenceStore=createPostgresRiderPreferenceStore(pool);
 const preferences=createRiderPreferenceService({authorize:authenticator.authorize,store:preferenceStore});
 const onboardingStore=createPostgresDriverOnboardingStore(pool);
 const vault=createPrivateEvidenceVault({call:call('vault'),endpoint:a.providers.vault.endpoint,clock});
 const onboarding=createDriverOnboardingService({authenticator,store:onboardingStore,clock,verifyPrivateReceipt:vault.verifyReceipt,preparePrivateUpload:vault.prepareUpload});
 const onboardingReview=createDriverOnboardingReviewService({authenticator,store:onboardingStore,clock,verifyPrivateReceipt:vault.verifyReceipt,preparePrivateReview:vault.prepareReview,verifyIndependentDecision:async(attestation,binding)=>{
  const proof=await call('review')({attestation,binding});
  if(!proof||Object.entries(binding).some(([k,v])=>proof[k]!==v))fail();
  return proof;
 }});
 const offers=createDriverOfferService({pool,authenticator,tripService:trip,eligibilityAdapter,verifyAvailability,clock,isPaused});
 const consentGuard=createIdentityConsentGuard({authenticator,preferences,clock});
 const communication=createTripCommunicationService({authenticator,store:tripStore,messenger:{authorizeTrip:call('messengerGrant'),read:call('messengerRead'),send:call('messengerSend')},
  notifications:{publish:async request=>{const receipt=await call('notifications')(request);if(receipt?.commandId!==request.commandId||receipt?.accepted!==true)throw new AuthError('NOTIFICATION_UNAVAILABLE',503);return receipt}},
  preferencesFor:(_subject,accountId)=>preferenceStore.read(accountId),consentGuard,clock});
 const monitors=createOperatorMonitors({pool,tripStore,eligibilityAdapter,clock});
 const operator=createOperatorConsoleService({authenticator,tripStore,dispatchMonitor:monitors.dispatch,eligibilityMonitor:monitors.eligibility,safetyService:safety,audit:createPostgresOperatorAudit(pool),clock});
 const travel=createTravelHandoffService({authenticator,tripStore,consentStore:createPostgresTravelConsentStore(pool,{clock}),clock});
 const support=createSupportCaseService({pool,authenticator,clock});
 const review=createReviewService({pool,authenticator,clock});
 const fraud=createFraudService({pool,authenticator,clock});
 const economic=createEconomicReconciliationService({pool,authenticator,clock});
 const privacy=createPrivacyService({pool,authenticator,clock});
 const services=Object.freeze({trip,location,dispatch,quote,payment,safety,preferences,onboarding,onboardingReview,offers,communication,operator,travel,support,review,fraud,economic,privacy});
 const actual=createHttpHandler(...HANDLER_DEPENDENCIES.map(n=>services[n]));
 async function handleProtected(request){
  const path=new URL(request.url).pathname;
  // No trip creation or financial write path may be enabled through the isolated composition.
  // Read-only payment projections and safe existing trip recovery remain subject to canonical auth.
  if(request.method!=='GET'&&(path==='/v1/rideshare/trips'||/^\/v1\/rideshare\/trips\/[^/]+\/payments(?:\/|$)/.test(path))){
   if(!bearerPattern.test(request.headers.get('authorization')??''))return reply(401,'BEARER_REQUIRED');
   return reply(403,'EXTERNAL_ADMISSION_REQUIRED');
  }
  return actual(request);
 }
 async function handle(request){
  if(!requestAuthority)return handleProtected(request);
  try{return await requestAuthority.run(async()=>{
   const response=await handleProtected(request);
   if(response.ok)await requestAuthority.verify(true);
   return response;
  })}catch(e){return reply(e instanceof AuthError?e.status:503,e instanceof AuthError?e.code:'AUTHORITY_UNAVAILABLE')}
 }
 async function ready(){
  try{
   const db=await assessReadiness(pool,{minimumMigrations:17});
   if(db.ready!==true||db.role!==deployment.role)return {ready:false};
   // All configured credentials are checked; do not expose endpoint names or credentials in public status.
   const result=await Promise.all([...Object.values(clients).map(c=>c.ready()),...(ownerIdentity?[ownerIdentity.ready(),registry.ready()]:[]),...(financialOwner?[financialOwner.ready()]:[])]);
   return Object.freeze({ready:result.every(Boolean)});
  }catch{return {ready:false}}
 }
 return Object.freeze({handle,ready,runDispatchExpiry:expiryWorker.runOnce,dependencyNames:HANDLER_DEPENDENCIES,attestation:deployment});
}
