import test from 'node:test';
import assert from 'node:assert/strict';
import {AttentionWallet420,executionGate,submitReviewedAttentionTransaction} from '../core/wallet.js';
import {createAttentionIntent} from '../core/intent.js';

const address=n=>'0x'+n.toString(16).padStart(40,'0');
const hash=n=>'0x'+n.toString(16).padStart(64,'0');
const account=address(0xaa),chainId='0x1a4';
const config={network:{chainId},registry:{attentionTreasuryAddress:address(0x421),
  campaignRegistryAddress:address(0x43b),consentRegistryAddress:address(0x1002),rewardRegistryAddress:address(0x1004)}};

class Provider {
  handlers=new Map();
  calls=[];
  account=account;
  chainId=chainId;
  duringEstimate=()=>{};
  async request(req){
    this.calls.push(req);
    switch(req.method){
      case 'eth_accounts':
      case 'eth_requestAccounts': return [this.account];
      case 'eth_chainId': return this.chainId;
      case 'eth_estimateGas': this.duringEstimate();return '0x5208';
      case 'eth_sendTransaction': return hash(1);
      default: throw Error(req.method);
    }
  }
  on(event,fn){this.handlers.set(event,fn);}
  removeListener(event){this.handlers.delete(event);}
}

async function setup(kind='claim-reward',payload={rewardId:hash(31)}){
  const provider=new Provider(),wallet=new AttentionWallet420(provider);
  await wallet.connect(chainId);
  const intent=createAttentionIntent({wallet,config,kind,payload:{...payload,account:address(0xbb)}});
  const review={kind,canonical:true,source:{chainId,blockHash:hash(7)},transaction:{...intent.transaction}};
  return {provider,wallet,config,intent,review};
}

test('account, chain and disconnect events invalidate Wallet authority',async()=>{
  for(const event of ['accountsChanged','chainChanged','disconnect']){
    const {provider,wallet}=await setup();
    let reason;
    wallet.installInvalidation(value=>{reason=value;});
    provider.handlers.get(event)();
    assert.equal(reason,event);
    assert.equal(wallet.account,null);
    assert.equal(wallet.chainId,null);
  }
});

test('execution gate rejects wrong chain and missing canonical provenance',async()=>{
  const args=await setup();
  assert.equal(executionGate({...args,wallet:{account,chainId:'0x2'}}).reason,'WRONG_NETWORK');
  assert.equal(executionGate({...args,review:{...args.review,source:{chainId:'0x2',blockHash:hash(7)}}}).reason,'REVIEW_CHAIN_MISMATCH');
  assert.equal(executionGate({...args,review:{...args.review,source:{chainId,blockHash:'0x0'}}}).reason,'CANONICAL_REVIEW_REQUIRED');
});

test('altered action, target, selector, arguments, account and native value never reach Wallet submission',async()=>{
  const mutations=[
    review=>{review.kind='cancel-campaign';},
    review=>{review.transaction.to=config.registry.campaignRegistryAddress;},
    review=>{review.transaction.data='0xc4d252f5'+review.transaction.data.slice(10);},
    review=>{review.transaction.data=review.transaction.data.slice(0,10)+hash(32).slice(2)+review.transaction.data.slice(74);},
    review=>{review.transaction.data=review.transaction.data.slice(0,74)+hash(0xbb).slice(2);},
    review=>{review.transaction.data+='00';},
    review=>{review.transaction.value='0x1';}
  ];
  for(const mutate of mutations){
    const args=await setup();
    mutate(args.review);
    await assert.rejects(submitReviewedAttentionTransaction(args),/UNEXPECTED_TRANSACTION_TARGET|ATTENTION_REVIEW_MISMATCH/);
    assert.equal(args.provider.calls.some(x=>['eth_estimateGas','eth_sendTransaction'].includes(x.method)),false);
  }
  const funded=await setup('fund-campaign',{campaignId:hash(31),amount:'25'});
  funded.review.transaction.value='0x1a';
  await assert.rejects(submitReviewedAttentionTransaction(funded),/ATTENTION_REVIEW_MISMATCH/);
  assert.equal(funded.provider.calls.some(x=>x.method==='eth_sendTransaction'),false);
});

test('provider changes during simulation prevent submission even without an event',async()=>{
  for(const [key,value] of [['account',address(0xbb)],['chainId','0x2']]){
    const args=await setup();
    args.provider.duringEstimate=()=>{args.provider[key]=value;};
    await assert.rejects(submitReviewedAttentionTransaction(args),/WALLET_AUTHORITY_CHANGED/);
    assert.equal(args.provider.calls.some(x=>x.method==='eth_sendTransaction'),false);
  }
});

test('review is rechecked after simulation',async()=>{
  const args=await setup();
  args.provider.duringEstimate=()=>{args.review.transaction.data='0x1234';};
  await assert.rejects(submitReviewedAttentionTransaction(args),/ATTENTION_REVIEW_MISMATCH/);
  assert.equal(args.provider.calls.some(x=>x.method==='eth_sendTransaction'),false);
});

test('valid claim submits exactly the locally encoded call from the connected account',async()=>{
  const args=await setup();
  const expectedData='0x96c144f0'+hash(31).slice(2)+hash(0xaa).slice(2);
  assert.equal(await submitReviewedAttentionTransaction(args),hash(1));
  const send=args.provider.calls.find(x=>x.method==='eth_sendTransaction');
  assert.deepEqual(send.params[0],{from:account,to:config.registry.rewardRegistryAddress,data:expectedData,value:'0x0',chainId,gas:'0x5208'});
});

test('refund review rejects altered campaign, payout quote, target and transaction value',async()=>{
  const payload={campaignId:hash(31),refundAmount:'65'};
  for(const mutate of [
    r=>{r.refundAmount='66';},
    r=>{r.transaction.data='0xf4dab2f5'+hash(32).slice(2);},
    r=>{r.transaction.to=config.registry.campaignRegistryAddress;},
    r=>{r.transaction.value='0x41';}
  ]){
    const args=await setup('claim-unused',payload);
    args.review.refundAmount='65';
    mutate(args.review);
    await assert.rejects(submitReviewedAttentionTransaction(args),/ATTENTION_REVIEW_MISMATCH|UNEXPECTED_TRANSACTION_TARGET/);
    assert.equal(args.provider.calls.some(c=>c.method==='eth_sendTransaction'),false);
  }
  const args=await setup('claim-unused',payload);
  args.review.refundAmount='65';
  await submitReviewedAttentionTransaction(args);
  const send=args.provider.calls.find(c=>c.method==='eth_sendTransaction');
  assert.deepEqual(send.params[0],{from:account,to:config.registry.attentionTreasuryAddress,
    data:'0xf4dab2f5'+hash(31).slice(2),value:'0x0',chainId,gas:'0x5208'});
});
