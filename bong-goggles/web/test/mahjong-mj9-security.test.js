import test from 'node:test';
import assert from 'node:assert/strict';
import {acceptsMahjongRevision} from '../core/mahjong-network.js';
import {mjRequest} from '../core/mahjong-social.js';

test('MJ9 authoritative revision guard rejects delayed, foreign and malformed projections',()=>{
 const current={id:'table-a',revision:12};
 assert.equal(acceptsMahjongRevision(null,current,'table-a'),true);
 for(const revision of [0,-1,11,12.5,NaN,Infinity,2**53,'13',null,undefined]){
  assert.equal(acceptsMahjongRevision(current,{id:'table-a',revision},'table-a'),false);
 }
 assert.equal(acceptsMahjongRevision(current,{id:'table-b',revision:99},'table-a'),false);
 assert.equal(acceptsMahjongRevision(current,null,'table-a'),false);
 for(const revision of [12,13,Number.MAX_SAFE_INTEGER])assert.equal(acceptsMahjongRevision(current,{id:'table-a',revision},'table-a'),true);
});

test('MJ9 social reads propagate cancellation without weakening same-origin credentials',async()=>{
 const abort=new AbortController();let seen;
 const w={fetch:(url,opts)=>{seen={url,opts};return new Promise((resolve,reject)=>{opts.signal.addEventListener('abort',()=>reject(opts.signal.reason),{once:true});});}};
 const pending=mjRequest(w,'/v1/mahjong-matches/table-a/history',undefined,abort.signal);
 abort.abort();await assert.rejects(pending,{name:'AbortError'});
 assert.equal(seen.url,'/social-api/v1/mahjong-matches/table-a/history');
 assert.equal(seen.opts.credentials,'same-origin');assert.equal(seen.opts.cache,'no-store');assert.equal(seen.opts.signal,abort.signal);
});

test('MJ9 authorization errors remain failures and mutations preserve canonical request body',async()=>{
 for(const status of [401,403,404,409,429,503]){
  await assert.rejects(mjRequest({fetch:async()=>({ok:false,status})},'/v1/mahjong-matches/table-a/history'),e=>e.status===status);
 }
 const body={requestId:'test-command',body:'hello'};
 const value=await mjRequest({fetch:async(url,opts)=>{assert.equal(url,'/social-api/v1/classic-rooms/room-a/chat');assert.equal(opts.credentials,'same-origin');assert.equal(opts.method,'POST');assert.equal(opts.headers['Content-Type'],'application/json');assert.deepEqual(JSON.parse(opts.body),body);return {ok:true,json:async()=>({accepted:true})};}},'/v1/classic-rooms/room-a/chat',body);
 assert.deepEqual(value,{accepted:true});
});
