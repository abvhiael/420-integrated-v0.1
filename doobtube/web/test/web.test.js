import test from 'node:test';import assert from 'node:assert/strict';
import {validateRuntimeConfig,readiness,IDS,validateMediaAuthority} from '../core/config.js';
import {connectWallet,validNetwork} from '../core/wallet.js';
import {parseRoute,href,canonicalWatchPath,shareReference,creatorNoticeItems,DOOBTUBE_ORIGIN} from '../core/routes.js';
import {createHash} from 'node:crypto';
import {DoobTubeService,MediaService,safeMediaURL} from '../core/service.js';
import {idempotencyKey,rememberRetry,retryState,resetAuthorityState} from '../core/state.js';

function config(){return {schema:'doobtube-web-runtime-v1',site:{name:'DoobTube',productionOrigin:null},network:{chainId:null,network:null},services:{doobtube:{baseUrl:null},media:{serviceId:IDS.media,baseUrl:null},search:{serviceId:IDS.search,baseUrl:null},notifications:{serviceId:IDS.notifications,baseUrl:null}},features:{feed:true,search:true,playback:true,library:true,upload:true,livestreaming:true,subscriptions:true,moderation:true,preferences:true,delete:false,export:false},execution:{status:'DISABLED_UNTIL_CANONICAL_RUNTIME_RESOLVED',requireWalletChainMatch:true,requireHTTPS:true}};}

test('runtime config is fail-closed and canonical service IDs are exact',()=>{
 const c=validateRuntimeConfig(config());assert.equal(readiness(c).ready,false);assert.deepEqual(readiness(c).missing,['chainId','network','doobtubeApi','mediaApi']);
 assert.throws(()=>validateRuntimeConfig({...c,site:{...c.site,productionOrigin:'https://doobtube.example'}}),/production origin/);
 assert.throws(()=>validateRuntimeConfig({...c,services:{...c.services,media:{serviceId:'wrong',baseUrl:null}}}),/service id/);
});

test('wallet connection blocks wrong network without blocking anonymous routes',async()=>{
 const eth={async request({method}){if(method==='eth_requestAccounts')return ['0x1111111111111111111111111111111111111111'];if(method==='eth_chainId')return '0x1a4';}};
 const w=await connectWallet(eth,420);assert.equal(validNetwork(w,420),true);await assert.rejects(()=>connectWallet(eth,421),/WRONG_NETWORK/);
 assert.equal(parseRoute('#/home').name,'home');assert.equal(parseRoute('#/watch/asset-1').param,'asset-1');
});

test('canonical route set includes all V1 user surfaces',()=>{
 for(const name of ['home','search','watch','creator','library','upload','live','subscriptions','moderation','data','status'])assert.equal(parseRoute(href(name,'x')).name,name);
 assert.equal(parseRoute('#/unknown').name,'home');
});

test('safe playback rejects script/credential URLs',()=>{
 assert.equal(safeMediaURL('javascript:alert(1)','https://doobtube.example'),null);
 assert.equal(safeMediaURL('https://user:pass@cdn.example/x','https://doobtube.example'),null);
 assert.equal(safeMediaURL('https://cdn.example/video.mp4','https://doobtube.example'),'https://cdn.example/video.mp4');
});

test('fixture browser flow composes DoobTube feed and exact Media API routes',async()=>{
 const calls=[];
 const fetchImpl=async(url,options={})=>{
   calls.push({url,options});let data={};
   if(url.includes('/v1/feed?'))data={items:[{media_asset_id:'asset-1',title:'Public video',creator_ref:'creator-1'}],next_cursor:''};
   else if(url.endsWith('/v1/compatibility'))data={service_id:IDS.media,api_version:'v1',compatibility_major:1,chain_id:420,network:'testnet'};
   else if(url.endsWith('/v1/capabilities'))data={service_id:IDS.media,api_version:'v1',compatibility_major:1};
   else if(url.includes('/v1/assets/asset-1'))data={id:'asset-1',status:'READY',visibility:'PUBLIC',playback_url:'https://cdn.example/asset-1.mp4',owner_ref:'creator-1'};
   else if(url.includes('/v1/search?'))data={items:[{id:'asset-1',title:'Public video'}],next_cursor:''};
   else if(url.endsWith('/v1/notifications/subscriptions'))data={id:'sub-1',promotional_opt_in:false};
   else if(url.endsWith('/v1/moderation/reports'))data={id:'report-1',target_id:'asset-1'};
   else if(url.includes('/v1/moderation/decisions/decision-1/appeals'))data={id:'appeal-1',decision_id:'decision-1'};
   return new Response(JSON.stringify({version:'v1',data}),{headers:{'content-type':'application/json'}});
 };
 const dt=new DoobTubeService({baseUrl:'https://doobtube.example',fetchImpl});const media=new MediaService({baseUrl:'https://media.example',fetchImpl});
 assert.equal((await dt.feed()).items[0].media_asset_id,'asset-1');
 assert.equal((await media.asset('asset-1')).status,'READY');
 assert.equal((await media.search('public')).items.length,1);
 await media.subscribe({id:'s',user_ref:'0x1111111111111111111111111111111111111111',topic:'creator:c',channel:'in_app',minimum_severity:0,minimum_finality:'FINALIZED',promotional_opt_in:false},'sub-key');
 await media.report({id:'r',reporter_ref:'0x1111111111111111111111111111111111111111',target_kind:'MediaAsset',target_id:'asset-1',reason:'abuse',evidence_ref:''},'report-key');
 await media.appeal('decision-1',{id:'a',appellant_ref:'0x1111111111111111111111111111111111111111',reason:'review'},'appeal-key');
 assert.ok(calls.some(x=>x.url.endsWith('/v1/notifications/subscriptions')&&x.options.method==='POST'));
 assert.ok(calls.some(x=>x.url.endsWith('/v1/moderation/reports')&&x.options.method==='POST'));
 assert.ok(calls.some(x=>x.url.includes('/v1/moderation/decisions/decision-1/appeals')));
});

test('upload transport and mutation idempotency remain safe',async()=>{
 let method='';const media=new MediaService({baseUrl:'https://media.example',fetchImpl:async(_u,o={})=>{method=o.method;return new Response(JSON.stringify({version:'v1',data:{}}),{headers:{'content-type':'application/json'}});}});
 await assert.rejects(()=>media.uploadBytes('http://evil.example/upload',new Blob(['x'],{type:'video/mp4'})),/retired/);
 await assert.rejects(()=>media.uploadBytes('https://storage.example/upload',new Blob(['x'],{type:'video/mp4'})),/retired/);assert.equal(method,'');
});

test('retry state is memory-only and resets on authority invalidation',()=>{
 resetAuthorityState();const key=idempotencyKey('upload');rememberRetry('upload',key,{asset:'a'});assert.equal(retryState('upload').key,key);resetAuthorityState();assert.equal(retryState('upload'),null);
});

test('wallet chain validation rejects malformed, zero, unsafe and rounded chain identifiers',async()=>{
 const account='0x1111111111111111111111111111111111111111';
 const eth={async request({method}){return method==='eth_requestAccounts'?[account]:'0x20000000000001';}};
 await assert.rejects(()=>connectWallet(eth,9007199254740992),/WRONG_NETWORK/);
 for(const chainId of ['bad','0x0','0x','-0x1',undefined,'0x20000000000001'])assert.equal(validNetwork({account,chainId},420),false);
 assert.equal(validNetwork({account,chainId:'0x1a4'},'420'),false);
 assert.equal(validNetwork({account:'0x'+'0'.repeat(40),chainId:'0x1a4'},420),false);
 assert.equal(validNetwork({account,chainId:'0x1a4'},420),true);
});

test('Media authority handshake rejects foreign chain, network and incompatible API',()=>{
 const network={chainId:420,network:'testnet'};
 const compat={service_id:IDS.media,api_version:'v1',compatibility_major:1,minimum_client_major:1,chain_id:420,network:'testnet'};
 const caps={service_id:IDS.media,api_version:'v1',compatibility_major:1,canonical:false};
 assert.equal(validateMediaAuthority(compat,caps,network),true);
 for(const changed of [{chain_id:421},{chain_id:'420'},{network:'mainnet'},{minimum_client_major:2},{api_version:'v2'},{compatibility_major:2},{service_id:IDS.search}])assert.throws(()=>validateMediaAuthority({...compat,...changed},caps,network),/Media/);
 for(const changed of [{service_id:IDS.search},{api_version:'v2'},{compatibility_major:2}])assert.throws(()=>validateMediaAuthority(compat,{...caps,...changed},network),/Media/);
 assert.throws(()=>validateMediaAuthority(compat,caps,{chainId:null,network:'testnet'}),/unresolved/);
});

test('DT-R15 canonical share links are root-relative, current and privacy bounded',()=>{
 const id='dt-'+'a'.repeat(64),v={id,status:'PUBLISHED',visibility:'PUBLIC',mime_type:'video/mp4'};
 assert.equal(canonicalWatchPath(id),'/#/watch/'+id);
 assert.equal(shareReference(v,id,DOOBTUBE_ORIGIN),DOOBTUBE_ORIGIN+'/#/watch/'+id);
 assert.equal(parseRoute(new URL(shareReference(v,id,DOOBTUBE_ORIGIN)).hash).param,id);
 assert.equal(shareReference({...v,visibility:'UNLISTED'},id,DOOBTUBE_ORIGIN),DOOBTUBE_ORIGIN+'/#/watch/'+id);
 for(const x of [{...v,visibility:'PRIVATE'},{...v,status:'UNAVAILABLE'},{...v,mime_type:'image/jpeg'},{...v,id:'dt-'+'b'.repeat(64)}])assert.throws(()=>shareReference(x,id,DOOBTUBE_ORIGIN),/not shareable/);
 assert.throws(()=>shareReference(v,id,'https://other.example'),/unavailable/);
 for(const bad of ['legacy-asset','../private','dt-'+'A'.repeat(64),id+'/extra'])assert.throws(()=>canonicalWatchPath(bad),/Invalid/);
 assert.equal(parseRoute('#/watch/%ZZ').name,'home');
 assert.equal(parseRoute('#/watch/'+id+'/extra').name,'home');
});
test('DT-R15 notice references bind wallet, creator, asset and consent revision',async()=>{
 const wallet='0x'+'a'.repeat(40),creator='0x'+'b'.repeat(40),asset='dt-'+'c'.repeat(64),sid='dt-sub-'+'d'.repeat(64);
 const consent={id:sid,user_ref:wallet,creator_ref:creator,active:true,revision:2,channel:'in_app',promotional_consent:false};
 const n={id:'dt-notice-'+createHash('sha256').update(JSON.stringify(['420/NOTIFICATIONS/DOOBTUBE/NOTICE/V1',sid,2,asset,7])).digest('hex'),asset_id:asset,creator_ref:creator,version:7,updated_at:'2026-12-30T00:00:00Z'};
 const page={items:[n],more:false,delivery_status:'available_in_app'};
 const items=await creatorNoticeItems(page,consent,wallet);assert.deepEqual(items,[{id:asset,owner_ref:creator,title:'Creator video update',status:'PUBLIC'}]);
 for(const bad of [{...n,asset_id:'dt-'+'e'.repeat(64)},{...n,creator_ref:wallet},{...n,version:8},{...n,url:'https://other.example'},{...n,updated_at:'bad'}])await assert.rejects(()=>creatorNoticeItems({...page,items:[bad]},consent,wallet),/Notice/);
 await assert.rejects(()=>creatorNoticeItems({...page,items:[n,n]},consent,wallet),/Notice/);
 for(const changed of [{...consent,revision:3},{...consent,active:false},{...consent,promotional_consent:true}])await assert.rejects(()=>creatorNoticeItems(page,changed,wallet),/Notice/);
 await assert.rejects(()=>creatorNoticeItems(page,consent,creator),/Notice/);
});
