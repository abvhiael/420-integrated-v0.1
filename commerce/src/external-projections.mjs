import {hash,requireThat} from './security.mjs';
export function approvedOrigin(value,environment){
 const url=new URL(value);
 requireThat((url.protocol==='https:'||environment==='local'&&url.protocol==='http:'&&url.hostname==='127.0.0.1')&&!url.username&&!url.password&&url.pathname==='/'&&!url.search&&!url.hash,'unapproved_projection_origin',503);
 return url;
}
export async function boundedJson(fetcher,url,maxBytes=256*1024,timeout=3000){
 const response=await fetcher(url,{redirect:'error',signal:AbortSignal.timeout(timeout),headers:{Accept:'application/json'}});
 requireThat(response.ok&&response.body,'external_projection_unavailable',503);
 const reader=response.body.getReader();let size=0;const chunks=[];
 try{for(;;){const {done,value}=await reader.read();if(done)break;size+=value.byteLength;requireThat(size<=maxBytes,'external_projection_resource_limit',503);chunks.push(Buffer.from(value));}}
 finally{await reader.cancel().catch(()=>{});reader.releaseLock();}
 return JSON.parse(Buffer.concat(chunks).toString('utf8'));
}
const word=value=>typeof value==='string'&&/^0x[0-9a-f]{64}$/.test(value);
export class ExternalProjections {
 constructor(projection,config,{fetcher=fetch}={}){
  this.projection=projection;this.chainId=projection.chainId;this.fetcher=fetcher;this.bindings={};
  for(const [name,version] of [['search','420-search-http-v1'],['analytics','v1']]){
   const b=config.externalProjections?.[name];if(!b)continue;
   requireThat(b.verified===true&&b.chainId===this.chainId&&b.apiVersion===version,'unapproved_external_projection',503);
   this.bindings[name]=approvedOrigin(b.origin,config.environment);
  }
 }
 status(name){return {status:this.bindings[name]?'DEGRADED_LOCAL_FALLBACK':'NOT_CONFIGURED',authority:name==='search'?'420Search public discovery only':'420Analytics public network metrics only',authoritative:false};}
 validBlock(height,hashValue,finalized=true){
  if(!Number.isSafeInteger(height)||height<0||!word(hashValue))return false;
  const h=this.projection.db.get('SELECT hash,finalized FROM projection_blocks WHERE height=?',height);
  return h?.hash===hashValue&&(!finalized||h.finalized===1)&&this.projection.health().state!=='halted';
 }
 async search(query,products){
  const fallback=this.status('search');if(!this.bindings.search||!query||this.projection.health().state!=='ready')return {...fallback,matchedListingIds:[]};
  try{
   const url=new URL('/v1/search',this.bindings.search);url.searchParams.set('q',query);url.searchParams.set('limit','100');
   const result=await boundedJson(this.fetcher,url);
   const s=result.snapshot;requireThat(Array.isArray(result.results)&&result.results.length<=100&&s?.chainId.toString()===this.chainId&&s.finalityMode==='finalized'&&Number.isSafeInteger(s.finalizedHeight)&&s.finalizedHeight>=s.indexedHeight&&this.validBlock(s.indexedHeight,s.indexedBlockHash),'external_search_snapshot',503);
   const allowed=new Set(products.flatMap(p=>[p.listing?p.canonical_listing_id:null,...(p.variants??[]).map(v=>v.listingId)].filter(Boolean)));
   const matches=[];
   for(const r of result.results){
    if(r.domain!=='market_listing')continue;
    const p=r.provenance,id=r.sourceKey;requireThat(r.schema==='420-search-result-v1'&&word(id)&&p?.source==='420Market:public'&&p.chainId.toString()===this.chainId&&p.finality==='finalized'&&r.ranking?.canonical===false&&r.sponsorship?.canonical===false&&r.id==='srch_'+hash('420-search-result-v1|market_listing|420Market:public|'+id)&&this.validBlock(p.blockNumber,p.blockHash),'external_search_provenance',503);
    const local=this.projection.db.get('SELECT block_hash,block_number,finalized FROM catalogue_projection WHERE listing_id=?',id);
    if(allowed.has(id)&&local?.block_hash===p.blockHash&&local.block_number===p.blockNumber&&local.finalized===1&&!matches.includes(id))matches.push(id);
   }
   return {status:'VERIFIED_PUBLIC_HINTS',authority:fallback.authority,authoritative:false,matchedListingIds:matches};
  }catch{return {...fallback,matchedListingIds:[]};}
 }
 async analytics(){
  const fallback=this.status('analytics');if(!this.bindings.analytics||this.projection.health().state!=='ready')return fallback;
  try{
   // The actual Analytics API exposes network metrics, not private Commerce
   // merchant accounting. Never send store IDs, buyer IDs or financial data.
   const url=new URL('/v1/metrics',this.bindings.analytics);url.searchParams.set('metricId','network.indexed_height');url.searchParams.set('limit','1');
   const result=await boundedJson(this.fetcher,url),m=result.items?.[0],p=m?.provenance;
   requireThat(Array.isArray(result.items)&&result.items.length===1&&m.schemaVersion==='420-analytics-metric-v1'&&m.id==='network.indexed_height'&&m.privacyClass==='public'&&m.canonical===false&&m.class==='network'&&m.value===String(p.indexedHeight)&&p.chainId.toString()===this.chainId&&p.finalityMode==='finalized'&&p.finalizedHeight>=p.indexedHeight&&this.validBlock(p.indexedHeight,p.indexedHeadHash),'external_analytics_provenance',503);
   return {status:'VERIFIED_PUBLIC_NETWORK_CONTEXT',authority:fallback.authority,authoritative:false,indexedHeight:p.indexedHeight,indexedBlockHash:p.indexedHeadHash};
  }catch{return fallback;}
 }
}
