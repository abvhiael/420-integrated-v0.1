// Independent Travel consumer. No direct trip database, identity or Genesis transaction access.
import {validateTravelHandoffV1} from './liftd-handoff-v1.mjs';
export function createTravelGroundConnectionConsumer({liftdSdk,clock=()=>Math.floor(Date.now()/1000)}){
 if(typeof liftdSdk?.verify!=='function')throw Error('LIFTD_SDK_REQUIRED');
 return Object.freeze({async preview({tripId,handoffId}){
  const receipt=validateTravelHandoffV1(await liftdSdk.verify(tripId,handoffId));
  if(receipt.tripId!==tripId||receipt.handoffId!==handoffId||receipt.expiresAt<=clock())throw Error('HANDOFF_EXPIRED_OR_MISMATCHED');
  // Travel receives only an optional preview affordance. No booking, transfer,
  // wallet signing, native token movement or Genesis transaction dispatch.
  return Object.freeze({kind:'travel_ground_connection',market:receipt.context.market,
    availability:'not_live',bookingEnabled:false,transactionEnabled:false});
 }});
}

/** Actual Travel browser integration. Supplied only by a verified LIFTd-audience
 * Identity adapter; public discovery never accepts a token, trip or handoff in a URL. */
import {createLiftdTravelSdk} from './liftd-handoff-v1.mjs';
export function mountLiftdGroundConnection(root,{session,origin='https://liftd.420integrated.org/',fetchImpl=fetch}={}){
 if(!root||typeof session?.getLiftdAccessToken!=='function')return ()=>{};
 const sdk=createLiftdTravelSdk({origin,fetchImpl,tokenProvider:()=>session.getLiftdAccessToken()});
 const client=createTravelGroundConnectionConsumer({liftdSdk:sdk});
 const trip=root.querySelector('[name="liftd-trip"]'),handoff=root.querySelector('[name="liftd-handoff"]'),button=root.querySelector('button'),status=root.querySelector('[role="status"]');
 if(!trip||!handoff||!button||!status)return ()=>{};
 let active=true,busy=false;
 root.hidden=false;
 async function review(){if(!active||busy)return;busy=true;button.disabled=true;
  const tripId=trip.value.trim(),handoffId=handoff.value.trim();trip.value='';handoff.value='';
  try{await client.preview({tripId,handoffId});if(active)status.textContent='Verified LIFTd ground-connection preview for Vancouver. Booking and payment are not available.'}
  catch{if(active)status.textContent='LIFTd handoff unavailable, expired or unauthorized.'}
  finally{busy=false;if(active)button.disabled=false}
 }
 button.addEventListener('click',review);
 return ()=>{active=false;trip.value='';handoff.value='';status.textContent='';root.hidden=true;button.removeEventListener('click',review)};
}
if(typeof document!=='undefined'){
 const root=document.querySelector('#liftd-ground-connection');
 const session=globalThis.LIFTdTravelSessionAdapter;
 if(root&&session)mountLiftdGroundConnection(root,{session});
}
