import test from 'node:test';
import assert from 'node:assert/strict';
import {createSdk420,createWalletSdk420} from '../../../packages/420-sdk/dist/index.js';
import {keccak256Hex} from '../../../wallet/web/core/keccak.js';
import {PROTOCOL_REGISTRY,PAY_ROUTER_COMPONENT,REPLAY_COMPONENT} from '../../src/contract-discovery.mjs';
import {derivePaymentId,directSettlementCall,digest,prepareWalletPayment} from '../../src/payment-protocol.mjs';
const a=n=>'0x'+n.toString(16).padStart(40,'0'),h=n=>'0x'+n.toString(16).padStart(64,'0');
function setup(patch={}){
 const entries=['SmartAccountFactory420','CapabilityRegistry420','PaymentRouter420'].map((name,i)=>({name,address:a(421+i),verified:true}));
 entries.push({name:'ProtocolRegistry',address:PROTOCOL_REGISTRY,verified:true});
 const contracts={chainId:420n,chainIdDecimal:'420',get:name=>entries.find(e=>e.name===name),list:()=>entries};
 const network={chainId:420n,chainIdDecimal:'420',rpc:{http:['http://127.0.0.1:8545']},service:()=>null};
 const code='0x6000',codeHash=keccak256Hex(Buffer.from('6000','hex'));
 const replay=a(424),word=n=>h(n),padAddress=x=>'0x'+x.slice(2).padStart(64,'0');
 const sel=s=>keccak256Hex(new TextEncoder().encode(s)).slice(0,10);
 const block={number:'0x1',hash:h(33)};
 const controls={};
 const transport={request:async(_endpoint,{method,params})=>{
  if(method==='eth_chainId')return controls.rpcChain??'0x1a4';
  if(method==='eth_getBlockByNumber')return params[0]==='latest'?block:{...block,hash:controls.reorg?h(34):block.hash};
  if(method==='eth_getCode')return controls.code??code;
  if(method==='eth_call'){
   const {to,data}=params[0],signature=data.slice(0,10),component='0x'+data.slice(10);
   if(to===PROTOCOL_REGISTRY){
    if(signature===sel('resolve(bytes32)'))return padAddress(component===PAY_ROUTER_COMPONENT?(controls.router??a(423)):component===REPLAY_COMPONENT?replay:a(0));
    if(signature===sel('isActive(bytes32)'))return word(controls.inactive?0:1);
    if(signature===sel('runtimeCodeHash(bytes32)'))return codeHash;
   }
   if(signature===sel('consumedPaymentAuthorization(bytes32)')||signature===sel('isConsumed(bytes32)'))return word(controls.replayed?1:0);
  }
  throw Error('unexpected RPC');
 }};
 const sdk=createSdk420({network,contracts,transport});let prepared=0,sent=0;
 const provider={request:async method=>method==='eth_chainId'?(patch.chain??'0x1a4'):[patch.controller??a(1)]};
 const adapter={discoverSmartAccount:async()=>({controller:a(1),smartAccount:patch.account??a(500),deployed:true,factoryAddress:a(421),capabilityRegistry:a(422)}),prepareSessionUserOperation:async(_,account,key,request)=>{prepared++;return{account,key,request};},sendPreparedSessionUserOperation:async()=>{sent++;},confirmSessionUserOperation:async()=>{sent++;}};
 const wallet=createWalletSdk420({sdk,provider,adapter});const intent={invoiceId:h(1),payQuoteId:h(2),payerNonce:'0',payer:a(500),controller:a(1),merchant:a(5),asset:a(6),amountUnits:'1000',tipUnits:'0',target:a(423),value:'0',chainId:420,expiresAt:130};intent.paymentId=derivePaymentId(intent);intent.calldata=directSettlementCall(intent);
 return{wallet,intent,controls,entries,counts:()=>({prepared,sent})};
}
test('real canonical Wallet SDK prepares only exact hash-bound smart-account Pay request and never sends',async()=>{
 const x=setup();const result=await prepareWalletPayment({...x,sessionKey:a(2),consent:true,expectedIntentHash:digest(x.intent),clock:()=>100});
 assert.equal(result.account.smartAccount,x.intent.payer);assert.equal(result.request.target,x.intent.target);assert.equal(result.request.data,x.intent.calldata);assert.equal(result.request.value,'0');assert.deepEqual(x.counts(),{prepared:1,sent:0});
});
test('canonical SDK consumer rejects wrong chain/controller/account, implicit consent, expired or changed call',async()=>{
 for(const patch of [{chain:'0x1a5'},{controller:a(3)},{account:a(4)}]){const x=setup(patch);await assert.rejects(()=>prepareWalletPayment({...x,sessionKey:a(2),consent:true,expectedIntentHash:digest(x.intent),clock:()=>100}));assert.equal(x.counts().sent,0);}
 const x=setup();for(const options of [{consent:false},{expectedIntentHash:'bad'},{clock:()=>130},{intent:{...x.intent,calldata:'0xdeadbeef'}}])await assert.rejects(()=>prepareWalletPayment({...x,sessionKey:a(2),consent:true,expectedIntentHash:digest(x.intent),clock:()=>100,...options}));
});

test('PT-02 refuses chain/account switching during wallet preparation and elapsed consent',async()=>{
 const x=setup();let connects=0;
 const moved={
  sdk:x.wallet.sdk,
  connect:async()=>{const result=await x.wallet.connect();return ++connects===2?{...result,chainId:421n}:result},
  discoverSmartAccount:()=>x.wallet.discoverSmartAccount(),
  prepareSession:(...args)=>x.wallet.prepareSession(...args)
 };
 await assert.rejects(()=>prepareWalletPayment({wallet:moved,intent:x.intent,sessionKey:a(2),consent:true,expectedIntentHash:digest(x.intent),clock:()=>100}),{code:'INVALID_PAY_BINDING'});
 assert.equal(x.counts().sent,0);
 const y=setup();let now=100;
 const slow={
  sdk:y.wallet.sdk,
  connect:()=>y.wallet.connect(),
  discoverSmartAccount:()=>y.wallet.discoverSmartAccount(),
  prepareSession:async(...args)=>{const result=await y.wallet.prepareSession(...args);now=131;return result}
 };
 await assert.rejects(()=>prepareWalletPayment({wallet:slow,intent:y.intent,sessionKey:a(2),consent:true,expectedIntentHash:digest(y.intent),clock:()=>now}),{code:'INVALID_PAY_BINDING'});
 assert.equal(y.counts().sent,0);
});

test('canonical Registry discovery rejects inactive, substituted, wrong-chain, code-hash, replay and reorganized responses',async()=>{
 for(const patch of [{inactive:true},{router:a(99)},{rpcChain:'0x1a5'},{code:'0x6001'},{replayed:true},{reorg:true}]){
  const x=setup();Object.assign(x.controls,patch);
  await assert.rejects(()=>prepareWalletPayment({...x,sessionKey:a(2),consent:true,expectedIntentHash:digest(x.intent),clock:()=>100}));
  assert.deepEqual(x.counts(),{prepared:0,sent:0});
 }
});
test('post-preparation trust downgrade and mutation of hash-bound intent are rejected',async()=>{
 for(const alter of [x=>{x.entries.find(e=>e.name==='PaymentRouter420').verified=false},x=>{x.intent.value='1'}]){
  const x=setup(),wallet={...x.wallet,prepareSession:async(...args)=>{const result=await x.wallet.prepareSession(...args);alter(x);return result}};
  await assert.rejects(()=>prepareWalletPayment({...x,wallet,sessionKey:a(2),consent:true,expectedIntentHash:digest(x.intent),clock:()=>100}));
  assert.equal(x.counts().sent,0);
 }
});
test('wallet refuses zero-value or over-tip settlement even with a matching caller hash',async()=>{
 for(const patch of [{amountUnits:'0'},{tipUnits:'1001'},{value:'1'}]){
  const x=setup();Object.assign(x.intent,patch);x.intent.paymentId=derivePaymentId(x.intent);x.intent.calldata=directSettlementCall(x.intent);
  await assert.rejects(()=>prepareWalletPayment({...x,sessionKey:a(2),consent:true,expectedIntentHash:digest(x.intent),clock:()=>100}));
  assert.deepEqual(x.counts(),{prepared:0,sent:0});
 }
});
