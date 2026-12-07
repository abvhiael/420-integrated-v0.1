import test from 'node:test';
import assert from 'node:assert/strict';
import {createAttentionIntent} from '../core/intent.js';
import {submitReviewedAttentionTransaction} from '../core/wallet.js';
import {reconcileSponsorReceipt,sponsorReceiptJournal,submitTrackedSponsor} from '../core/sponsor-receipt.js';

const hash=n=>'0x'+n.toString(16).padStart(64,'0');
const address=n=>'0x'+n.toString(16).padStart(40,'0');
const account=address(0xaa),chainId='0x1a4',txHash=hash(40),blockHash=hash(41),checkpointHash=hash(42),campaignId=hash(50);
const registry=address(0x43b),treasury=address(0x421),verifier=address(3);
const config={network:{chainId},registry:{campaignRegistryAddress:registry,attentionTreasuryAddress:treasury}};
const CREATED='0xce24233329f6078d63a65c10c184f6de55308ae0a22415b57d8ceae23c16a1a2';
const FUNDED='0xf5317246b1280f9cdfa4e36ed4cf0d02b1f02180e7ea02f9271cb356eb37469e';
const sponsorWord='0x'+'0'.repeat(24)+account.slice(2);
function action(kind){
  return createAttentionIntent({config,wallet:{account,chainId},kind,payload:kind==='fund-campaign'?
    {campaignId,amount:'10'}:{metadataHash:hash(1),audiencePolicyHash:hash(2),verifier,declaredBudget:'100',
      rewardPerUnit:'1',maxRewardPerAccount:'10',startsAt:'1',endsAt:'99'}});
}

function fixture(kind='create-campaign'){
  const intent=action(kind);
  const position={blockNumber:'0xa',blockHash,transactionIndex:'0x0',transactionHash:txHash};
  const tx={hash:txHash,...position,from:account,to:intent.transaction.to,input:intent.transaction.data,
    value:intent.transaction.value,nonce:'0x3',chainId};
  const receipt={...position,from:account,to:tx.to,status:'0x1',logs:[{
    ...position,address:tx.to,logIndex:'0x1',
    topics:kind==='create-campaign'?[CREATED,campaignId,sponsorWord,hash(3)]:[FUNDED,campaignId,sponsorWord],
    data:hash(kind==='create-campaign'?100:10)
  }]};
  const index={canonical:true,source:{chainId,blockNumber:'11',blockHash:checkpointHash},
    campaign:{campaignId,sponsor:account,funded:kind==='fund-campaign'?'10':'0',reserved:'0',paid:'0',refunded:'0',closed:false}};
  const states=[],methods=[];
  const options={provider:{async request({method,params}) {
    methods.push(method);
    if(method==='eth_chainId')return chainId;
    if(method==='eth_getTransactionReceipt')return receipt;
    if(method==='eth_getTransactionByHash')return tx;
    if(method==='eth_blockNumber')return '0xb';
    if(method==='eth_getBlockByNumber')return {hash:params[0]==='0xa'?blockHash:checkpointHash};
    if(method==='eth_call'){
      assert.deepEqual(params,[{to:treasury,data:'0x87af3ae6'+campaignId.slice(2)},
        {blockHash:checkpointHash,requireCanonical:true}]);
      return '0x'+[0xaa,kind==='fund-campaign'?10:0,0,0,0,0].map(n=>hash(n).slice(2)).join('');
    }
    throw new Error(method);
  }},record:{intent,nonce:tx.nonce,txHash},treasury,onState:event=>states.push(event.state),
  pollIntervalMs:1,timeoutMs:2000,loadCampaign:async id=>{assert.equal(id,campaignId);return index;}};
  return {options,receipt,tx,index,states,methods};
}

test('confirmed creation waits for the Indexer, then opens the exact campaign and checks escrow',async()=>{
  const {options,index,states,methods}=fixture();
  const load=options.loadCampaign;
  options.loadCampaign=async()=>{throw new Error('404');};
  assert.equal((await reconcileSponsorReceipt(options)).state,'INDEXER_PENDING');
  options.loadCampaign=load;
  index.source.blockNumber='9';
  assert.equal((await reconcileSponsorReceipt(options)).state,'INDEXER_PENDING');
  index.source.blockNumber='11';
  const indexed=await reconcileSponsorReceipt(options);
  assert.equal(indexed.state,'INDEXED');
  assert.equal(indexed.campaignId,campaignId);
  assert.equal(indexed.page,index);
  assert.ok(states.includes('INDEXER_PENDING'));
  assert.ok(!methods.includes('eth_sendTransaction'));
  index.campaign.funded='1';
  await assert.rejects(reconcileSponsorReceipt(options),/CAMPAIGN_ACCOUNTING_UNVERIFIED/);
});

test('funding verifies confirmed event amount and exact campaign',async()=>{
  const {options,receipt}=fixture('fund-campaign');
  assert.equal((await reconcileSponsorReceipt(options)).state,'INDEXED');
  receipt.logs[0].topics[1]=hash(61);
  await assert.rejects(reconcileSponsorReceipt(options),/CAMPAIGN_EVENT_UNVERIFIED/);
  receipt.logs[0].topics[1]=campaignId;
  receipt.logs[0].data=hash(11);
  await assert.rejects(reconcileSponsorReceipt(options),/CAMPAIGN_EVENT_UNVERIFIED/);
});

test('wrong transaction, emitter, wallet chain, or orphaned receipt cannot open a campaign',async()=>{
  const {options,tx,receipt}=fixture();
  receipt.logs[0].address=address(999);
  await assert.rejects(reconcileSponsorReceipt(options),/CAMPAIGN_EVENT_UNVERIFIED/);
  tx.nonce='0x4';
  await assert.rejects(reconcileSponsorReceipt(options),/SUBMITTED_TRANSACTION_MISMATCH/);
  const request=options.provider.request;
  options.provider.request=req=>req.method==='eth_chainId'?'0x2':request(req);
  await assert.rejects(reconcileSponsorReceipt(options),/WALLET_AUTHORITY_CHANGED/);
  options.provider.request=req=>req.method==='eth_getBlockByNumber'?{hash:hash(99)}:request(req);
  assert.equal((await reconcileSponsorReceipt(options)).state,'REORGED');
  options.provider.request=request;
  receipt.status='0x0';
  tx.nonce='0x3';
  assert.equal((await reconcileSponsorReceipt(options)).state,'REVERTED');
});

test('chain changes during a receipt read prevent confirmation',async()=>{
  const {options}=fixture();
  const request=options.provider.request;
  let current=true;
  options.isCurrent=()=>current;
  options.provider.request=req=>{
    if(req.method==='eth_getTransactionReceipt')current=false;
    return request(req);
  };
  await assert.rejects(reconcileSponsorReceipt(options),/WALLET_AUTHORITY_CHANGED/);
});

test('Wallet cancellation clears the guard, while timeout or uncertain broadcast preserves it',async()=>{
  const {options}=fixture('fund-campaign');
  const {intent}=options.record;
  const files=new Map();
  const storage={getItem:key=>files.get(key),setItem:(key,value)=>files.set(key,value),removeItem:key=>files.delete(key)};
  const journal=sponsorReceiptJournal(storage,'pending');
  let sends=0;
  let behavior='cancel';
  const wallet={account,chainId,provider:{async request({method,params}){
    if(method==='eth_accounts')return [account];
    if(method==='eth_chainId')return chainId;
    if(method==='eth_estimateGas')return '0x5208';
    if(method==='eth_getTransactionCount')return '0x3';
    if(method==='eth_sendTransaction'){
      sends++;
      assert.equal(params[0].nonce,'0x3');
      assert.equal(journal.read().nonce,'0x3');
      if(behavior==='cancel')throw Object.assign(new Error('rejected'),{code:4001});
      if(behavior==='unknown')throw new Error('network dropped after prompt');
      return txHash;
    }
    throw new Error(method);
  }}};
  const review={kind:intent.kind,canonical:true,source:{chainId,blockHash},transaction:intent.transaction};
  const submit=()=>submitTrackedSponsor({journal,intent,submit:onState=>
    submitReviewedAttentionTransaction({wallet,config,review,intent,trackNonce:true,onState})});

  await assert.rejects(submit(),/rejected/);
  assert.equal(journal.read(),null);
  behavior='ok';
  assert.equal(await submit(),txHash);
  const journalAfterReload=sponsorReceiptJournal(storage,'pending');
  options.record=journalAfterReload.read();
  const request=options.provider.request;
  options.provider.request=req=>req.method==='eth_getTransactionReceipt'?null:request(req);
  options.timeoutMs=15;
  await assert.rejects(reconcileSponsorReceipt(options),{code:'TX_TIMEOUT'});
  assert.equal(journalAfterReload.read().txHash,txHash);
  await assert.rejects(submit(),/SPONSOR_TRANSACTION_PENDING/);
  assert.equal(sends,2);

  journalAfterReload.clear();
  behavior='unknown';
  await assert.rejects(submit(),/network dropped/);
  assert.equal(journalAfterReload.read().txHash,null);
  await assert.rejects(submit(),/SPONSOR_TRANSACTION_PENDING/);
  assert.equal(sends,3);
});

test('a confirmed zero-value Wallet cancellation must consume the exact tracked nonce',async()=>{
  const {options,tx,receipt}=fixture('fund-campaign');
  tx.to=receipt.to=account;
  tx.input='0x';
  tx.value='0x0';
  receipt.logs=[];
  assert.equal((await reconcileSponsorReceipt(options)).state,'CANCELLED');
  tx.nonce='0x4';
  await assert.rejects(reconcileSponsorReceipt(options),/SUBMITTED_TRANSACTION_MISMATCH/);
});
