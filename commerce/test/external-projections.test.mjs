import test from 'node:test';
import assert from 'node:assert/strict';
import {ExternalProjections,approvedOrigin,boundedJson} from '../src/external-projections.mjs';
import {hash} from '../src/security.mjs';
import {setup,published,listingEvent,header,batch,b32,seller} from './fixtures.mjs';
const config={environment:'local',externalProjections:{search:{verified:true,chainId:'420',apiVersion:'420-search-http-v1',origin:'https://search.example.invalid'},analytics:{verified:true,chainId:'420',apiVersion:'v1',origin:'https://analytics.example.invalid'}}};
async function ready(f){const {product,store}=await published(f),e=listingEvent(f);e.fields.metadataHash=product.metadata_hash;await f.projection.ingest(batch([e]),[header(1,b32(100),b32(99),true)]);return {product,store};}
const searchResult=()=>({results:[{schema:'420-search-result-v1',id:'srch_'+hash('420-search-result-v1|market_listing|420Market:public|'+b32(2)),domain:'market_listing',sourceKey:b32(2),provenance:{source:'420Market:public',chainId:420,blockNumber:1,blockHash:b32(100),finality:'finalized'},ranking:{canonical:false},sponsorship:{canonical:false},presentation:{title:'UNTRUSTED EXTERNAL TEXT',canonicalUrl:'https://evil.invalid'}}],snapshot:{chainId:420,indexedHeight:1,indexedBlockHash:b32(100),finalityMode:'finalized',finalizedHeight:1},nextCursor:null});
const analyticsResult=()=>({items:[{schemaVersion:'420-analytics-metric-v1',id:'network.indexed_height',class:'network',value:'1',privacyClass:'public',canonical:false,provenance:{chainId:420,indexedHeight:1,indexedHeadHash:b32(100),finalizedHeight:1,finalityMode:'finalized'}}]});
test('HSM-R10 approved external readers use real public DTO shapes; no private fields or financial authority',async t=>{
 const f=setup();t.after(()=>f.close());const {store}=await ready(f),requests=[];
 f.service.externalProjections=new ExternalProjections(f.projection,config,{fetcher:async(url,options)=>{requests.push({url,options});return new Response(JSON.stringify(url.hostname==='search.example.invalid'?searchResult():analyticsResult()));}});
 const page=await f.service.publicSearch({query:'A product'});assert.equal(page.externalSearch.status,'VERIFIED_PUBLIC_HINTS');assert.deepEqual(page.externalSearch.matchedListingIds,[b32(2)]);assert.equal(page.items[0].description,'A product');assert.equal(JSON.stringify(page).includes('evil.invalid'),false);
 const integrations=await f.service.merchantIntegrations(seller.address,store.store_id);assert.equal(integrations.analytics.external.status,'VERIFIED_PUBLIC_NETWORK_CONTEXT');assert.equal(integrations.analytics.external.authoritative,false);
 assert.equal(requests.length,2);for(const {url,options} of requests){assert.equal(options.redirect,'error');assert.equal(url.href.includes(store.store_id),false);assert.equal(url.href.includes(seller.address),false);}assert.equal(requests[1].url.searchParams.get('metricId'),'network.indexed_height');
});
test('HSM-R10 invalid, unavailable and unconfigured external projections preserve local catalogue without synthetic success',async t=>{
 const f=setup();t.after(()=>f.close());const {store}=await ready(f);let mode='wrong';
 f.service.externalProjections=new ExternalProjections(f.projection,config,{fetcher:async url=>{if(mode==='offline')throw Error('outage');const data=url.hostname==='search.example.invalid'?searchResult():analyticsResult();if(data.snapshot)data.snapshot.indexedBlockHash=b32(555);else data.items[0].canonical=true;return new Response(JSON.stringify(data));}});
 for(const state of ['wrong','offline']){mode=state;const page=await f.service.publicSearch({query:'PRODUCT'});assert.equal(page.items.length,1);assert.equal(page.externalSearch.status,'DEGRADED_LOCAL_FALLBACK');assert.deepEqual(page.externalSearch.matchedListingIds,[]);assert.equal((await f.service.merchantIntegrations(seller.address,store.store_id)).analytics.external.status,'DEGRADED_LOCAL_FALLBACK');}
 f.service.externalProjections=new ExternalProjections(f.projection,{environment:'local'},{fetcher:()=>{throw Error('must not fetch')}});assert.equal((await f.service.publicSearch({query:'PRODUCT'})).externalSearch.status,'NOT_CONFIGURED');
 assert.throws(()=>new ExternalProjections(f.projection,{...config,externalProjections:{search:{...config.externalProjections.search,verified:false}}}),e=>e.code==='unapproved_external_projection');
 for(const url of ['http://example.invalid','https://user:secret@example.invalid','https://example.invalid/path','https://example.invalid/?q=x'])assert.throws(()=>approvedOrigin(url,'local'));
 await assert.rejects(()=>boundedJson(async()=>new Response('x'.repeat(101)),new URL('https://example.invalid'),100),e=>e.code==='external_projection_resource_limit');
});
