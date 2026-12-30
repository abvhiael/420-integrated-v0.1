const ROUTES=['home','search','watch','creator','library','upload','live','subscriptions','moderation','data','status'];
export function parseRoute(hash=''){
  const raw=String(hash||'').replace(/^#/,'').replace(/^\//,'');
  let parts;try{parts=raw.split('/').filter(Boolean).map(decodeURIComponent);}catch{return {name:'home',param:''};}
  if(parts[0]==='watch'&&parts.length!==2)return {name:'home',param:''};
  const name=ROUTES.includes(parts[0])?parts[0]:'home';
  return {name,param:parts[1]||''};
}
export function href(name,param=''){return '#/'+name+(param?'/'+encodeURIComponent(param):'');}
export {ROUTES};

const PUBLICATION=/^dt-[0-9a-f]{64}$/;
const WALLET=/^0x[0-9a-f]{40}$/;
const SUBSCRIPTION=/^dt-sub-[0-9a-f]{64}$/;
export const DOOBTUBE_ORIGIN='https://doobtube.420integrated.org';
export function canonicalWatchPath(id){
 if(typeof id!=='string'||!PUBLICATION.test(id))throw Error('Invalid publication reference');
 return '/#/watch/'+id;
}
// Only the approved origin emits a portable ecosystem URL. Nonproduction
// deployments must not advertise an unverified production reference.
export function shareReference(current,id,origin){
 if(origin!==DOOBTUBE_ORIGIN)throw Error('Canonical DoobTube sharing unavailable on this origin.');
 if(current?.id!==id||current.status!=='PUBLISHED'||!['PUBLIC','UNLISTED'].includes(current.visibility)||typeof current.mime_type!=='string'||!current.mime_type.startsWith('video/'))throw Error('Publication is not shareable.');
 return DOOBTUBE_ORIGIN+canonicalWatchPath(id);
}
// Bind an in-app destination to the selected current consent revision and
// verified wallet. No owner data or arbitrary URL from Notifications is used.
export async function creatorNoticeItems(page,subscription,wallet){
 const v=subscription;
 if(!v||!SUBSCRIPTION.test(v.id)||v.user_ref!==wallet||!WALLET.test(wallet)||!WALLET.test(v.creator_ref)||v.active!==true||v.channel!=='in_app'||v.promotional_consent!==false||!Number.isSafeInteger(v.revision)||v.revision<1)throw Error('Notice consent mismatch');
 if(!page||Object.keys(page).sort().join(',')!=='delivery_status,items,more'||!Array.isArray(page.items)||page.items.length>24||typeof page.more!=='boolean'||page.delivery_status!==(page.items.length?'available_in_app':'no_new_updates'))throw Error('Notice scope mismatch');
 const assets=new Set(),out=[];
 for(const n of page.items){
  if(!n||Object.keys(n).sort().join(',')!=='asset_id,creator_ref,id,updated_at,version'||n.creator_ref!==v.creator_ref||!PUBLICATION.test(n.asset_id)||!Number.isSafeInteger(n.version)||n.version<1||typeof n.updated_at!=='string'||!Number.isFinite(Date.parse(n.updated_at))||assets.has(n.asset_id))throw Error('Notice scope mismatch');
  const digest=await globalThis.crypto.subtle.digest('SHA-256',new TextEncoder().encode(JSON.stringify(['420/NOTIFICATIONS/DOOBTUBE/NOTICE/V1',v.id,v.revision,n.asset_id,n.version])));
  const expected='dt-notice-'+Array.from(new Uint8Array(digest),b=>b.toString(16).padStart(2,'0')).join('');
  if(n.id!==expected)throw Error('Notice identity mismatch');
  assets.add(n.asset_id);
  out.push({id:n.asset_id,owner_ref:n.creator_ref,title:'Creator video update',status:'PUBLIC'});
 }
 return out;
}
