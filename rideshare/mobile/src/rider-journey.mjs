// Mobile client orchestration. The existing LIFTd web policies are reused verbatim;
// signed backend services remain authoritative for Location, quote, consent, trips and safety.
import {entry,previewInput,routeDescriptor,validateSuggestions} from '../../web/pickup-policy.mjs';
import {validateQuote,consentRequest} from '../../web/quote-policy.mjs';
import {validateTrip,tripPresentation} from '../../web/trip-experience-policy.mjs';
import {checkRiderPreferences} from '../../web/preference-policy.mjs';
const id=x=>typeof x==='string'&&/^[A-Za-z0-9_-]{1,128}$/.test(x);
const disabled=()=>{throw Error('RIDER_SERVICE_UNAVAILABLE');};
export function createRiderJourney({session,api,clock=()=>Math.floor(Date.now()/1000),commandId,recovery=null}){
 if(!session||typeof session.withFreshRole!=='function'||!api||typeof clock!=='function'||typeof commandId!=='function')throw Error('INVALID_RIDER_CONFIGURATION');
 let pickup=null,destination=null,route=null,quote=null,trip=null,preferences=null,generation=0,pending=null;
 const fresh=async(action)=>{const op=generation;return session.withFreshRole('rider',async verified=>{
  if(!verified||!id(verified.subject)||!id(verified.accountId)||!id(verified.sessionId))throw Error('INVALID_SESSION');
  const result=await action(Object.freeze({status:'authenticated',roles:['rider'],subject:verified.subject,accountId:verified.accountId}));if(op!==generation){pickup=null;destination=null;route=null;quote=null;trip=null;preferences=null;throw Error('STALE_OPERATION')}return result;
 });};
 const resetDownstream=()=>{generation++;route=null;quote=null;trip=null;pending=null;};
 const command=()=>{const k=commandId();if(!id(k))throw Error('SECURE_COMMAND_ID_REQUIRED');return k;};
 return Object.freeze({
  state:()=>Object.freeze({pickup,destination,route,quote,trip,preferences,pendingTripId:pending?.tripId??null,live:false}),
  setPickup:value=>{pickup=entry(value);resetDownstream();return pickup;},
  setDestination:value=>{destination=entry(value);resetDownstream();return destination;},
  async lookup(query){if(typeof query!=='string'||query.trim().length<3||query.length>200)throw Error('INVALID_ADDRESS');return fresh(async s=>validateSuggestions(await api.lookup(s,query.trim())));},
  async savedTrip(){if(!recovery)return null;return fresh(async s=>{const v=await recovery.read();return v?.subject===s.subject&&id(v.tripId)?v.tripId:null})},
  async recoverTrip(idValue){if(!id(idValue))throw Error('INVALID_TRIP');return fresh(async s=>{const value=validateTrip(await api.readTrip(s,idValue),s);if(value.id!==idValue)throw Error('TRIP_ACK_MISMATCH');trip=value;pending=null;if(recovery)await recovery.write({subject:s.subject,tripId:value.id});return value;});},
  async preferences(value){checkRiderPreferences({...preferences,...value});const next=value;return fresh(async s=>{if(typeof api.savePreferences!=='function')disabled();const saved=await api.savePreferences(s,next);preferences=checkRiderPreferences(saved);return preferences;});},
  async prepareRoute(){const input=previewInput(pickup,destination);if(input.kind!=='ready')return input;return fresh(async s=>{if(typeof api.prepareRoute!=='function')disabled();const out=routeDescriptor(await api.prepareRoute(s,input.routePayload,command()));route=out;quote=null;trip=null;return out;});},
  async requestQuote(){if(!route)throw Error('ROUTE_REQUIRED');return fresh(async s=>{if(typeof api.issueQuote!=='function')disabled();const q=validateQuote(await api.issueQuote(s,route,command()),clock());if(q.riderId!==s.subject||q.accountId!==s.accountId||q.routeRef!==route.routeRef)throw Error('QUOTE_SCOPE_DENIED');quote=q;return q;});},
  async consentAndRequest(){if(!quote||!route)throw Error('QUOTE_REQUIRED');return fresh(async s=>{if(pending&&pending.quoteId!==quote.quoteId)throw Error('RECONCILIATION_REQUIRED');if(!pending){const saved=recovery?await recovery.read():null;if(saved?.subject===s.subject&&saved.pending===true)throw Error('RECONCILIATION_REQUIRED');pending={quoteId:quote.quoteId,consentId:command(),tripId:command()};}if(recovery)await recovery.write({subject:s.subject,tripId:pending.tripId,pending:true});const request=consentRequest(quote,s,pending.consentId,clock());if(typeof api.consent!=='function'||typeof api.requestTrip!=='function')disabled();await api.consent(s,quote,request);const tripId=pending.tripId;const result=validateTrip(await api.requestTrip(s,{id:tripId,riderId:s.subject,quoteId:quote.quoteId,routeRef:route.routeRef,commandId:tripId}),s);if(result.id!==tripId)throw Error('TRIP_ACK_MISMATCH');trip=result;pending=null;if(recovery)await recovery.write({subject:s.subject,tripId:result.id});return result;});},
  async refreshTrip(){if(!trip)throw Error('TRIP_REQUIRED');return fresh(async s=>{if(typeof api.readTrip!=='function')disabled();trip=validateTrip(await api.readTrip(s,trip.id),s,trip);return trip;});},
  async cancelTrip(){if(!trip||!tripPresentation(trip).canCancel)throw Error('CANCELLATION_NOT_PERMITTED');return fresh(async s=>{if(typeof api.cancelTrip!=='function')disabled();trip=validateTrip(await api.cancelTrip(s,trip.id,command(),trip.revision),s,trip);return trip;});},
  async reportSafety(details){if(!trip||!tripPresentation(trip).canReport||!['medical','collision','threat','vehicle','other'].includes(details))throw Error('SAFETY_REPORT_INVALID');return fresh(async s=>{if(typeof api.reportSafety!=='function')disabled();return api.reportSafety(s,{tripId:trip.id,details:details.trim(),commandId:command()});});},
  reset:()=>{pickup=null;destination=null;resetDownstream();preferences=null;}
 });
}
