// L01 Location is the sole route authority. No third-party geocoder or browser route estimate.
export function createLocationProviders(sessionProvider,{fetchImpl=fetch,origin=globalThis.location?.origin,geolocation=globalThis.navigator?.geolocation,search=null,resolveAddress=null}={}){
 if(!sessionProvider||typeof sessionProvider.getAccessToken!=='function'||!origin||typeof fetchImpl!=='function')return Object.freeze({search,resolveAddress});
 const geolocate=geolocation&&typeof geolocation.getCurrentPosition==='function'?()=>new Promise((resolve,reject)=>{
   geolocation.getCurrentPosition(position=>{
     if(!Number.isFinite(position.coords.latitude)||!Number.isFinite(position.coords.longitude))return reject(Error('invalid position'));
     resolve({label:'Current device location',latitude:position.coords.latitude,longitude:position.coords.longitude,precision:'approximate'});
   },()=>reject(Error('location denied')),{enableHighAccuracy:false,timeout:10000,maximumAge:0});
 }):undefined;
 const send=async (path,payload)=>{
   const session=await sessionProvider.getSession?.();
   if(!session||session.status!=='authenticated'||!session.roles?.includes('rider')||
      typeof session.subject!=='string'||!/^[A-Za-z0-9_-]{1,128}$/.test(session.subject))throw Error('No verified rider');
   const token=await sessionProvider.getAccessToken();
   if(typeof token!=='string'||!/^(?:[A-Za-z0-9_-]{43}|[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+)$/.test(token))throw Error('Session unavailable');
   const url=new URL(path,origin);
   if(url.origin!==origin)throw Error('Origin mismatch');
   if(!payload||Object.hasOwn(payload,'riderId'))throw Error('Invalid location request');
   const response=await fetchImpl(url,{method:'POST',credentials:'omit',cache:'no-store',redirect:'error',
     headers:{'authorization':'Bearer '+token,'content-type':'application/json'},
     body:JSON.stringify({...payload,riderId:session.subject})});
   if(!response.ok)throw Error('Route authority unavailable');
   return response.json();
 };
 const lookup=async text=>send('/v1/rideshare/location/lookup',{query:text});
 const prepareRoute=async payload=>{const commandId=globalThis.crypto?.randomUUID?.();if(!commandId)throw Error('Secure random unavailable');return send('/v1/rideshare/routes',{...payload,commandId})};
 const resolve=async entry=>{const matches=await lookup(entry.label);if(!Array.isArray(matches)||matches.length!==1)throw Error('Select an unambiguous place');return matches[0]};
 return Object.freeze({search:search??lookup,resolveAddress:resolveAddress??resolve,geolocate,prepareRoute});
}
