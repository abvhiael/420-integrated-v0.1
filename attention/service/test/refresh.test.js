import test from 'node:test';
import assert from 'node:assert/strict';
import {once} from 'node:events';
import {setTimeout as delay} from 'node:timers/promises';
import {Interface} from 'ethers';
import {AttentionIndexerSource420} from '../core/indexer-source.js';
import {AttentionProjectionService420} from '../core/service.js';
import {createAttentionHttpServer420,routeAttentionHttp420} from '../core/http.js';

const hash=n=>'0x'+n.toString(16).padStart(64,'0');
const address=n=>'0x'+n.toString(16).padStart(40,'0');
const config={chainId:'420',contracts:{consentRegistry:address(1),campaignRegistry:address(0x43b)},projection:{pageLimit:50,maxPageLimit:200}};
const account=address(2);
const policyHash=hash(20);
const consent=new Interface(['event GlobalConsentSet(address indexed account,bool enabled,uint64 revision,bytes32 policyHash)']);
const prepare='/v1/attention/prepare/set-global-consent';
const input={account,enabled:true,policyHash};
function fixture(){
  const state={height:0,blockHash:hash(10),rpcHash:null,available:true,logs:[]};
  const fetchImpl=async(url,options)=>{
    if(!state.available)return Response.json({}, {status:503});
    if(options.body){
      const {method,params}=JSON.parse(options.body);
      const number='0x'+state.height.toString(16);
      const result=method==='eth_chainId'?'0x1a4':method==='eth_blockNumber'?number:
        method==='eth_getBlockByNumber'?{number,hash:state.rpcHash??state.blockHash,timestamp:'0x100'}:null;
      assert.ok(result, JSON.stringify({method,params}));
      return Response.json({result});
    }
    const endpoint=new URL(url);
    const data=endpoint.pathname==='/v1/status'?
      {chainId:'420',indexedHead:String(state.height),indexedHeadHash:state.blockHash}:
      {items:state.logs.filter(log=>log.address===endpoint.searchParams.get('address')),nextCursor:null};
    return Response.json({apiVersion:'v1',data});
  };
  const source=new AttentionIndexerSource420({chainId:'420',indexerBaseUrl:'https://indexer.example',rpcUrl:'https://rpc.example',contracts:config.contracts,fetchImpl,maxRetries:0});
  return {state,source};
}
async function until(read,accept){
  for(let i=0;i<100;i++){
    const value=await read();
    if(accept(value))return value;
    await delay(10);
  }
  assert.fail('Attention refresh did not reach expected state');
}
test('running HTTP service refreshes events, removes orphaned state and recovers from upstream failure',async t=>{
  const {state,source}=fixture();
  const service=new AttentionProjectionService420({config,source,refreshMs:10});
  t.after(service.startRefreshing());
  const server=createAttentionHttpServer420(service).listen(0,'127.0.0.1');
  t.after(()=>new Promise(resolve=>server.close(resolve)));
  await once(server,'listening');
  const base='http://127.0.0.1:'+server.address().port;
  const get=path=>fetch(base+path).then(r=>r.json());
  const accountPath='/v1/attention/accounts/'+account;
  const initial=await until(()=>get('/ready'),r=>r.ready);
  assert.equal(initial.checkpoint.blockHash,hash(10));
  assert.equal(initial.checkpoint.blockTimestamp,'256');
  assert.equal((await get(accountPath)).source.blockHash,hash(10));

  state.height=1;
  state.blockHash=hash(11);
  state.logs=[{...consent.encodeEventLog('GlobalConsentSet',[account,true,1,policyHash]),
    chainId:'420',address:config.contracts.consentRegistry,blockNumber:'1',blockHash:hash(11),
    transactionHash:hash(30),transactionIndex:0,logIndex:0}];
  const included=await until(()=>get(accountPath),r=>r.consent?.global.enabled);
  assert.equal(included.source.blockHash,hash(11));

  state.blockHash=hash(12);
  state.rpcHash=hash(13);
  state.logs=[];
  await until(()=>get('/ready'),r=>r.reason==='upstream_unverified');
  const refused=await fetch(base+prepare,{method:'POST',body:JSON.stringify(input)});
  assert.equal(refused.status,503);
  assert.equal((await refused.json()).canonical,undefined);

  state.rpcHash=null;
  const replacement=await until(()=>get(accountPath),r=>r.source?.blockHash===hash(12));
  assert.equal(replacement.consent.global.enabled,false);
  state.available=false;
  await until(()=>get('/ready'),r=>r.reason==='upstream_unverified');
  state.available=true;
  await until(()=>get('/ready'),r=>r.ready);
});

test('an unverified or expired checkpoint cannot prepare a transaction',async()=>{
  const {source}=fixture();
  let now=0;
  const service=new AttentionProjectionService420({config,source,clock:()=>now,maxAgeMs:100});
  assert.equal((await routeAttentionHttp420(service,'POST',prepare,input)).status,503);
  await service.rebuild();
  assert.equal((await routeAttentionHttp420(service,'POST',prepare,input)).status,200);
  now=100;
  const expired=await routeAttentionHttp420(service,'POST',prepare,input);
  assert.equal(expired.status,503);
  assert.equal(expired.body.error.code,'checkpoint_stale');
  assert.equal(expired.body.canonical,undefined);
});

test('historical enrichment uses the event block hash and requires canonicality',async()=>{
  const source=new AttentionIndexerSource420({chainId:'420',indexerBaseUrl:'https://indexer.example',rpcUrl:'https://rpc.example',contracts:config.contracts,maxRetries:0,
    fetchImpl:async(_url,options)=>{
      const {method,params}=JSON.parse(options.body);
      assert.equal(method,'eth_call');
      assert.deepEqual(params[1],{blockHash:hash(10),requireCanonical:true});
      return Response.json({error:{code:-32000,message:'block is not canonical'}});
    }});
  await assert.rejects(source.enrich({eventName:'CampaignCreated',blockHash:hash(10),fields:{campaignId:hash(2)}}),/RPC request failed/);
});
