export function createDriverOnboardingApi(sessionProvider,{origin=globalThis.location?.origin,fetchImpl=fetch}={}){
 if(!sessionProvider||typeof sessionProvider.getAccessToken!=='function'||typeof fetchImpl!=='function'||!origin)return null;
 const id=x=>typeof x==='string'&&/^[A-Za-z0-9_-]{1,128}$/.test(x);
 async function request(driverId,body,tail=''){
  if(!id(driverId))throw Error('Invalid driver');
  const token=await sessionProvider.getAccessToken();
  if(typeof token!=='string'||!/^(?:[A-Za-z0-9_-]{43}|[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+)$/.test(token))throw Error('Invalid session');
  const url=new URL('/v1/rideshare/drivers/'+driverId+'/onboarding'+tail,origin);
  if(url.origin!==origin)throw Error('Invalid origin');
  const r=await fetchImpl(url,{method:body?'POST':'GET',credentials:'omit',cache:'no-store',redirect:'error',headers:{authorization:'Bearer '+token,...(body?{'content-type':'application/json'}:{})},...(body?{body:JSON.stringify(body)}:{})});
  if(!r.ok)throw Error('Onboarding request unavailable');return r.json();
 }
 async function upload(driverId,metadata,file){
  if(!file||!['application/pdf','image/jpeg','image/png'].includes(file.type)||file.size<1||file.size>10*1024*1024)throw Error('Invalid file');
  const sha256=Array.from(new Uint8Array(await globalThis.crypto.subtle.digest('SHA-256',await file.arrayBuffer())),b=>b.toString(16).padStart(2,'0')).join('');
  const grant=await request(driverId,{...metadata,driverId,sha256,size:file.size,mediaType:file.type},'/upload');
  if(grant.completed===true&&id(grant.privateRef))return grant.privateRef;
  const url=new URL(grant.url);
  if(url.protocol!=='https:'||url.username||url.password||url.search||url.hash||!/^[A-Za-z0-9_-]{32,512}$/.test(grant.capability)||grant.validUntil<=Date.now()/1000)throw Error('Invalid upload grant');
  const result=await fetchImpl(url,{method:'POST',credentials:'omit',cache:'no-store',redirect:'error',referrerPolicy:'no-referrer',headers:{authorization:'Bearer '+grant.capability,'content-type':file.type},body:file});
  if(!result.ok)throw Error('Private upload unavailable');
  const receipt=await result.json();if(!id(receipt.privateRef))throw Error('Invalid receipt');
  return receipt.privateRef;
 }
 return Object.freeze({read:d=>request(d),submit:(d,body)=>request(d,body),upload});
}
