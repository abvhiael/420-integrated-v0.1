import test from 'node:test';import assert from 'node:assert/strict';import {WalletIdentity,normalizeAccount,normalizeChain,validateHistoryEndpoint,parseHistory,loadHistory} from '../src/wallet.js';
const A='0x'+'a'.repeat(40),B='0x'+'b'.repeat(40),H='0x'+'c'.repeat(64);
const tick=()=>new Promise(resolve=>setImmediate(resolve));
function provider(){const listeners={};const calls=[];let accounts=[A],chain='0x1';return {calls,listeners,setAccounts(v){accounts=v},setChain(v){chain=v},on(e,f){listeners[e]=f},removeListener(e){delete listeners[e]},emit(e){listeners[e]?.()},async request({method}){calls.push(method);if(method==='eth_accounts'||method==='eth_requestAccounts')return accounts;if(method==='eth_chainId')return chain;throw Error('unexpected RPC')}};}
test('address chain and same-origin endpoint fail closed',()=>{assert.equal(normalizeAccount(A),A);assert.equal(normalizeAccount('bad'),null);assert.equal(normalizeChain('0xaa'),170);assert.equal(normalizeChain('170'),null);for(const v of ['https://bad.test','//bad.test','/ok?q=1','/ok#x','/ok\\bad','/ok\n'])assert.equal(validateHistoryEndpoint(v),null);assert.equal(validateHistoryEndpoint('/api/player-history'),'/api/player-history');});
test('wallet connects only on explicit call, listens to account/chain changes and disposes',async()=>{const p=provider(),states=[];const w=new WalletIdentity(p,x=>states.push(x));await w.refresh();assert(!p.calls.includes('eth_requestAccounts'));assert.equal(w.account,A);assert.equal(w.chainId,1);await w.connect();assert(p.calls.includes('eth_requestAccounts'));p.setAccounts([B]);p.emit('accountsChanged');await tick();assert.equal(w.account,B);p.setChain('0xaa');p.emit('chainChanged');await tick();assert.equal(w.chainId,170);p.emit('disconnect');assert.equal(w.account,null);w.dispose();assert(!p.listeners.accountsChanged&&!p.listeners.chainChanged);});
test('stale wallet response cannot restore disconnected identity',async()=>{let resolve;const p={on(){},request:({method})=>method==='eth_accounts'?new Promise(r=>resolve=r):Promise.resolve('0x1')};const w=new WalletIdentity(p);const task=w.refresh();w.disconnectListener();resolve([A]);await task;assert.equal(w.account,null);});
const historyItem = {
 account:A, chainId:1, gameId:'dice', hash:H, status:'confirmed', timestamp:42,
 event:'accepted', wagerId:H, gameVersionId:H, emitter:A, logIndex:0,
 blockNumber:'4', blockHash:H, genesisHash:H, checkpoint:{number:'5',hash:H},
};
test('history rejects bad scope, invalid provenance, duplicates and mixed checkpoints',()=>{
 assert.equal(parseHistory([historyItem],A,1,'dice').length,1);
 for(const variant of [{account:B},{chainId:2},{gameId:'keno'},{hash:'evil'},{status:'paid'},{timestamp:'42'},{blockNumber:'6'},{checkpoint:null}]) {
  assert.throws(()=>parseHistory([{...historyItem,...variant}],A,1,'dice'));
 }
 assert.throws(()=>parseHistory([historyItem,historyItem],A,1,'dice'),/duplicate/);
 assert.throws(()=>parseHistory([historyItem,{...historyItem,logIndex:1,checkpoint:{number:'6',hash:H}}],A,1,'dice'),/Mixed/);
 assert.throws(()=>parseHistory([historyItem,{...historyItem,logIndex:1,genesisHash:'0x'+'d'.repeat(64)}],A,1,'dice'),/Mixed/);
 assert.throws(()=>parseHistory(new Array(101).fill(historyItem),A,1,'dice'));
});
test('history request is read-only and account/chain scoped; invalid endpoint makes no request',async()=>{const calls=[];const fetcher=async(url,opts)=>{calls.push({url,opts});return {ok:true,json:async()=>[historyItem]};};assert.deepEqual(await loadHistory('https://evil.test',A,1,'dice',fetcher),[]);assert.equal(calls.length,0);const data=await loadHistory('/api/player-history',A,1,'dice',fetcher);assert.equal(data.length,1);assert.match(calls[0].url,/account=0x/);assert.match(calls[0].url,/gameId=dice/);assert.equal(calls[0].opts.method,'GET');assert.equal(calls[0].opts.credentials,'omit');});
