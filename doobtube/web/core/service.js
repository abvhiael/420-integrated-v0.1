function baseURL(value,label){
  if(!value)throw Error(label+' URL unresolved');
  const u=new URL(value,globalThis.location?.href);
  const loop=['localhost','127.0.0.1','::1'].includes(u.hostname);
  if(u.protocol!=='https:'&&!(loop&&u.protocol==='http:'))throw Error(label+' requires HTTPS');
  if(u.username||u.password||u.hash)throw Error(label+' URL credentials/fragments forbidden');
  return u.toString().replace(/\/$/,'');
}
function bounded(value,max=512){const s=String(value??'').trim();if(s.length>max)throw Error('input too long');return s;}
async function json(response,label){
  const text=await response.text();
  if(text.length>2*1024*1024)throw Error(label+' response too large');
  let body;try{body=JSON.parse(text);}catch{throw Error('invalid '+label+' JSON');}
  if(!response.ok){const e=Error(body?.error?.message||label+' '+response.status);e.code=body?.error?.code||'UNAVAILABLE';e.status=response.status;throw e;}
  if(body?.version&&body.version!=='v1')throw Error(label+' API version mismatch');
  return Object.prototype.hasOwnProperty.call(body||{},'data')?body.data:body;
}
function idem(key){key=bounded(key,128);if(!key)throw Error('idempotency key required');return {'content-type':'application/json','Idempotency-Key':key};}
class Client{
  constructor(url,label,fetchImpl=(...args)=>globalThis.fetch(...args),auth=null){this.base=baseURL(url,label);this.label=label;this.fetch=fetchImpl;this.auth=auth;if(auth&&new URL(this.base).origin!==globalThis.location?.origin)throw Error('Authenticated services must use same origin');}
  async req(path,options={}){const auth=this.auth,epoch=auth?.epoch;const privateCall=options.method&&options.method!=='GET'||path==='/v1/preferences'||path.startsWith('/v1/livestreams/')||path.startsWith('/v1/uploads/')||path.startsWith('/v1/publications/')||path==='/v1/broadcasts'||path.startsWith('/v1/broadcasts/')||path.startsWith('/v1/library?')||path.startsWith('/v1/creator-subscriptions')||path.startsWith('/v1/moderation/');const response=await json(await this.fetch(this.base+path,{...options,cache:'no-store',credentials:auth?'same-origin':'omit',redirect:'error',headers:{accept:'application/json',...(options.headers||{})}}),this.label);if(auth&&privateCall&&epoch!==auth.epoch)throw Error('Authority changed during request');return response;}
}
export class DoobTubeService extends Client{
  constructor(args={}){super(args.baseUrl,'DoobTube',args.fetchImpl,args.auth);}
  feed({cursor='',limit=24}={}){const q=new URLSearchParams({limit:String(limit)});if(cursor)q.set('cursor',bounded(cursor));return this.req('/v1/feed?'+q);}
  preferences(){return this.req('/v1/preferences');}
  savePreferences(payload,key){return this.req('/v1/preferences',{method:'PUT',headers:idem(key),body:JSON.stringify(payload)});}
}
export class MediaService extends Client{
  constructor(args={}){super(args.baseUrl,'420Media',args.fetchImpl,args.auth);}
  capabilities(){return this.req('/v1/capabilities');}
  compatibility(){return this.req('/v1/compatibility');}
  assets({cursor='',limit=24}={}){const q=new URLSearchParams({limit:String(limit)});if(cursor)q.set('cursor',bounded(cursor));return this.req('/v1/assets?'+q);}
  library({cursor='',limit=24}={}){const q=new URLSearchParams({limit:String(limit)});if(cursor)q.set('cursor',bounded(cursor));return this.req('/v1/library?'+q);}
  creator(ref,{cursor='',limit=24}={}){if(!/^[A-Za-z0-9._:-]{1,160}$/.test(ref)||['.','..'].includes(ref))throw Error('Invalid creator reference');const q=new URLSearchParams({limit:String(limit)});if(cursor)q.set('cursor',bounded(cursor));return this.req('/v1/creators/'+encodeURIComponent(ref)+'?'+q);}
  asset(id){id=bounded(id);if(!id)throw Error('asset id required');return this.req('/v1/assets/'+encodeURIComponent(id));}
  deletion(id,version,key){if(!/^dt-[0-9a-f]{64}$/.test(id))throw Error('Invalid publication identity');return this.req('/v1/publications/'+id+'/deletion',version===undefined?{}:{method:'POST',headers:idem(key),body:JSON.stringify({version})});}
  exportPublication(id){if(!/^dt-[0-9a-f]{64}$/.test(id))throw Error('Invalid publication identity');return this.req('/v1/publications/'+id+'/export');}
  publication(id){if(!/^dt-[0-9a-f]{64}$/.test(id))throw Error('Invalid publication identity');return this.req('/v1/publications/'+id);}
  playbackLocator(id){if(!/^dt-[0-9a-f]{64}$/.test(id))throw Error('Invalid publication identity');return this.req('/v1/publications/'+id+'/locator');}
  changePublication(id,payload,key){if(!/^dt-[0-9a-f]{64}$/.test(id))throw Error('Invalid publication identity');return this.req('/v1/publications/'+id,{method:'POST',headers:idem(key),body:JSON.stringify(payload)});}
  search(query,{cursor='',limit=24}={}){const q=new URLSearchParams({q:bounded(query,160),limit:String(limit)});if(cursor)q.set('cursor',bounded(cursor,4096));return this.req('/v1/search?'+q);}
  admitUpload(payload,key){return this.req('/v1/uploads/admit',{method:'POST',headers:idem(key),body:JSON.stringify(payload)});}
  uploadStatus(id){return this.req('/v1/uploads/'+encodeURIComponent(bounded(id,64)));}
  appendUpload(id,payload,key){return this.req('/v1/uploads/'+encodeURIComponent(bounded(id,64))+'/chunk',{method:'POST',headers:idem(key),body:JSON.stringify(payload)});}
  finishUpload(id,key){return this.req('/v1/uploads/'+encodeURIComponent(bounded(id,64))+'/finish',{method:'POST',headers:idem(key),body:'{}'});}
  abandonUpload(id,key){return this.req('/v1/uploads/'+encodeURIComponent(bounded(id,64))+'/abandon',{method:'POST',headers:idem(key),body:'{}'});}
  prepareUpload(payload,key){return this.req('/v1/uploads/prepare',{method:'POST',headers:idem(key),body:JSON.stringify(payload)});}
  async uploadBytes(){throw Error('Direct browser provider transport retired; use scoped Media uploads');}
  broadcasts(){return this.req('/v1/broadcasts');}
  publicBroadcasts(){return this.req('/v1/broadcast-viewers');}
  createBroadcast(payload,key){return this.req('/v1/broadcasts',{method:'POST',headers:idem(key),body:JSON.stringify(payload)});}
  broadcast(id){if(!/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/.test(id))throw Error('Invalid broadcast ID');return this.req('/v1/broadcasts/'+id);}
  broadcastAction(id,action,payload,key){if(!/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/.test(id)||!['grant','clip','stop'].includes(action))throw Error('Invalid broadcast action');return this.req('/v1/broadcasts/'+id+'/'+action,{method:'POST',headers:idem(key),body:JSON.stringify(payload)});}
  createLive(payload,key){return this.req('/v1/livestreams',{method:'POST',headers:idem(key),body:JSON.stringify(payload)});}
  live(id,controller){return this.req('/v1/livestreams/'+encodeURIComponent(bounded(id))+'?controller='+encodeURIComponent(bounded(controller)));}
  liveAction(id,action,payload,key){if(!['start','stop'].includes(action))throw Error('invalid live action');return this.req('/v1/livestreams/'+encodeURIComponent(bounded(id))+'/'+action,{method:'POST',headers:idem(key),body:JSON.stringify(payload)});}
  creatorSubscriptions(){return this.req('/v1/creator-subscriptions');}
  subscribeChannel(ref,revision,key){if(!/^0x[0-9a-f]{40}$/.test(ref)||!Number.isSafeInteger(revision)||revision<0)throw Error('Invalid creator or revision');return this.req('/v1/creator-subscriptions',{method:'POST',headers:idem(key),body:JSON.stringify({creator_ref:ref,consent:true,expected_revision:revision})});}
  cancelChannel(id,revision,key){if(!/^dt-sub-[0-9a-f]{64}$/.test(id)||!Number.isSafeInteger(revision)||revision<1)throw Error('Invalid subscription or revision');return this.req('/v1/creator-subscriptions/'+id+'?revision='+revision,{method:'DELETE',headers:idem(key)});}
  creatorNotices(id){if(!/^dt-sub-[0-9a-f]{64}$/.test(id))throw Error('Invalid subscription');return this.req('/v1/creator-subscriptions/'+id+'/notices');}
  subscribe(payload,key){return this.req('/v1/notifications/subscriptions',{method:'POST',headers:idem(key),body:JSON.stringify(payload)});}
  unsubscribe(id,userRef,key){return this.req('/v1/notifications/subscriptions/'+encodeURIComponent(bounded(id))+'?user_ref='+encodeURIComponent(bounded(userRef)),{method:'DELETE',headers:idem(key)});}
  moderationQueue(cursor=''){const q=new URLSearchParams({limit:'24'});if(cursor)q.set('cursor',bounded(cursor));return this.req('/v1/moderation/queue?'+q);}
  reviewCase(asset,payload,key){if(!/^dt-[0-9a-f]{64}$/.test(asset))throw Error('Invalid publication');return this.req('/v1/moderation/cases/'+asset+'/review',payload?{method:'POST',headers:idem(key),body:JSON.stringify(payload)}:{});}
  cases(asset){if(!/^dt-[0-9a-f]{64}$/.test(asset))throw Error('Invalid publication identity');return this.req('/v1/moderation/cases/'+asset);}
  caseCommand(asset,payload,key){if(!/^dt-[0-9a-f]{64}$/.test(asset)||!['REPORT','APPEAL'].includes(payload.action))throw Error('Invalid case command');return this.req('/v1/moderation/cases/'+asset,{method:'POST',headers:idem(key),body:JSON.stringify(payload)});}
  report(payload,key){return this.req('/v1/moderation/reports',{method:'POST',headers:idem(key),body:JSON.stringify(payload)});}
  appeal(decisionId,payload,key){return this.req('/v1/moderation/decisions/'+encodeURIComponent(bounded(decisionId))+'/appeals',{method:'POST',headers:idem(key),body:JSON.stringify(payload)});}
}
export function safeMediaURL(value,base=globalThis.location?.href){
  const raw=String(value||'').trim();if(!raw)return null;
  try{const u=new URL(raw,base);const loop=['localhost','127.0.0.1','::1'].includes(u.hostname);
    if(u.username||u.password)return null;
    if(u.protocol==='https:'||u.protocol==='blob:'||(loop&&u.protocol==='http:'))return u.toString();
  }catch{}return null;
}
