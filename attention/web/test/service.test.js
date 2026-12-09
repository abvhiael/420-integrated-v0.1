import test from 'node:test';import assert from 'node:assert/strict';import {AttentionService420,normalizeCampaign} from '../core/service.js';
const response=(body,status=200)=>({ok:status>=200&&status<300,status,json:async()=>body});
test('projection requires canonical provenance',async()=>{const s=new AttentionService420({baseUrl:'https://api.example',fetchImpl:async()=>response({schema:'420-attention-projection-v1',canonical:false})});await assert.rejects(()=>s.campaigns(),/canonical provenance/);});
test('campaign projection normalizes bounded canonical fields',()=>{const c=normalizeCampaign({campaignId:'0x'+'1'.repeat(64),sponsor:'0x'+'2'.repeat(40),verifier:'0x'+'3'.repeat(40),state:'ACTIVE',declaredBudget:'10',rewardPerUnit:'2',maxRewardPerAccount:'4'});assert.equal(c.declaredBudget,10n);assert.equal(c.state,'ACTIVE');});
test('prepare rejects unsupported actions and untrusted reviews',async()=>{const s=new AttentionService420({baseUrl:'https://api.example',fetchImpl:async()=>response({schema:'420-attention-transaction-review-v1',canonical:false})});await assert.rejects(()=>s.prepare('bogus',{}),/unsupported/);await assert.rejects(()=>s.prepare('claim-reward',{}),/untrusted/);});
test('prepared transaction requires canonical target calldata and source',async()=>{const good={schema:'420-attention-transaction-review-v1',canonical:true,kind:'claim-reward',source:{chainId:'0x1a4',blockHash:'0xabc'},transaction:{to:'0x0000000000000000000000000000000000001004',data:'0x1234',value:'0x0'}};const s=new AttentionService420({baseUrl:'https://api.example',fetchImpl:async()=>response(good)});assert.equal((await s.prepare('claim-reward',{})).canonical,true);good.transaction.to='bad';await assert.rejects(()=>s.prepare('claim-reward',{}),/invalid Attention transaction/);});

test('campaign accounting exposes refundable native 420 only after settlement',()=>{
  const item={campaignId:'campaign',sponsor:'0x'+'1'.repeat(40),verifier:'0x'+'2'.repeat(40),
    state:'CLOSED',closed:true,funded:'100',reserved:'0',paid:'35',refunded:'10'};
  assert.equal(normalizeCampaign(item).refundable,55n);
  assert.equal(normalizeCampaign({...item,state:'CANCELLED'}).refundable,55n);
  for(const patch of [{reserved:'1'},{closed:false},{state:'ACTIVE'},{refunded:'65'},{refunded:'66'}]){
    assert.equal(normalizeCampaign({...item,...patch}).refundable,0n);
  }
});

test('campaign lifecycle derives from verified chain time, settlement and funded spend',()=>{
  const item={campaignId:'campaign',sponsor:'0x'+'1'.repeat(40),verifier:'0x'+'2'.repeat(40),
    state:'ACTIVE',closed:false,declaredBudget:'100',funded:'100',reserved:'0',paid:'0',
    refunded:'0',rewardPerUnit:'10',startsAt:'100',endsAt:'200'};
  const label=(timestamp,patch={})=>normalizeCampaign({...item,...patch},{blockTimestamp:timestamp}).lifecycle;
  assert.equal(label(undefined),'Timing unavailable');
  assert.equal(label('99'),'Scheduled');
  assert.equal(label('100'),'Accepting proofs');
  assert.equal(label('199'),'Accepting proofs');
  assert.equal(label('200'),'Ended');
  assert.equal(label('150',{state:'PAUSED'}),'Paused');
  assert.equal(label('150',{paid:'91'}),'Budget exhausted');
  assert.equal(label('201',{state:'CANCELLED',closed:true,reserved:'1'}),'Settling');
  assert.equal(label('201',{state:'CLOSED',closed:true}),'Closed');
  assert.equal(normalizeCampaign({...item,funded:'90'}).remainingFunding,10n);
  assert.equal(label('18446744073709551614',{startsAt:'18446744073709551614',endsAt:'18446744073709551615'}),'Accepting proofs');
});
