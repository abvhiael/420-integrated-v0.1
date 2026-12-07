import test from 'node:test';import assert from 'node:assert/strict';import {AttentionProjectionService420} from '../core/service.js';import {routeAttentionHttp420} from '../core/http.js';
const h=n=>'0x'+n.toString(16).padStart(64,'0'),a=n=>'0x'+n.toString(16).padStart(40,'0');
const config={chainId:'420',contracts:{attentionTreasury:a(0x421),campaignRegistry:a(0x43b),consentRegistry:a(1002),proofRegistry:a(1003),rewardRegistry:a(1004),attentionRouter:a(1001)},projection:{pageLimit:50,maxPageLimit:200}};
const event={chainId:'420',blockNumber:'1',blockHash:h(1),transactionHash:h(2),transactionIndex:0,logIndex:0,contractAddress:a(0x43b),eventName:'CampaignCreated',fields:{campaignId:h(11),sponsor:a(2),verifier:a(3),metadataHash:h(4),audiencePolicyHash:h(5),declaredBudget:'100',rewardPerUnit:'2',maxRewardPerAccount:'20',startsAt:'10',endsAt:'100'}};
test('read API carries canonical-source provenance while remaining non-authoritative',async()=>{const s=new AttentionProjectionService420({config,source:{rebuildSnapshot:async()=>({checkpoint:{chainId:config.chainId,blockNumber:event.blockNumber,blockHash:event.blockHash},events:[event]})}});await s.rebuild();const r=await routeAttentionHttp420(s,'GET','/v1/attention/campaigns?limit=10');assert.equal(r.status,200);assert.equal(r.body.schema,'420-attention-projection-v1');assert.equal(r.body.canonical,true);assert.equal(r.body.authoritative,false);assert.equal(r.body.source.blockHash,h(1));assert.equal(r.body.items.length,1);});
test('transaction preparation is bounded to canonical Attention targets',async()=>{const s=new AttentionProjectionService420({config,source:{rebuildSnapshot:async()=>({checkpoint:{chainId:config.chainId,blockNumber:event.blockNumber,blockHash:event.blockHash},events:[event]})}});await s.rebuild();const r=await routeAttentionHttp420(s,'POST','/v1/attention/prepare/fund-campaign',{account:a(2),campaignId:h(11),amount:'25'});assert.equal(r.status,200);assert.equal(r.body.transaction.to,a(0x421));assert.equal(r.body.transaction.value,'0x19');assert.equal(r.body.canonical,true);assert.equal(r.body.authoritative,false);});
test('unknown mutation and invalid page limit fail closed',async()=>{const s=new AttentionProjectionService420({config,source:{rebuildSnapshot:async()=>({checkpoint:{chainId:config.chainId,blockNumber:event.blockNumber,blockHash:event.blockHash},events:[event]})}});await s.rebuild();assert.equal((await routeAttentionHttp420(s,'POST','/v1/attention/prepare/give-admin',{account:a(2)})).status,400);assert.equal((await routeAttentionHttp420(s,'GET','/v1/attention/campaigns?limit=0')).status,400);});

test('campaign cursors survive unrelated checkpoints and reject changed projections',async()=>{
  let events=[event,{...event,logIndex:1,fields:{...event.fields,campaignId:h(12)}}];
  let checkpoint={chainId:config.chainId,blockNumber:'1',blockHash:h(1)};
  const service=new AttentionProjectionService420({config,source:{rebuildSnapshot:async()=>({events,checkpoint})}});
  const request=cursor=>routeAttentionHttp420(service,'GET',
    '/v1/attention/campaigns?limit=1'+(cursor===undefined?'':'&cursor='+encodeURIComponent(cursor)));
  await service.rebuild();
  const first=await request();
  assert.deepEqual(first.body.items.map(c=>c.campaignId),[h(11)]);
  assert.ok(first.body.nextCursor);
  assert.equal((await request('invalid')).status,400);
  checkpoint={...checkpoint,blockNumber:'2',blockHash:h(2)};
  await service.rebuild();
  const second=await request(first.body.nextCursor);
  assert.deepEqual(second.body.items.map(c=>c.campaignId),[h(12)]);
  assert.equal(second.body.nextCursor,null);
  events=events.slice(1);
  await service.rebuild();
  const stale=await request(first.body.nextCursor);
  assert.equal(stale.status,409);
  assert.equal(stale.body.error.code,'campaign_cursor_stale');
});

test('unused funds review is limited to the sponsor and settled campaign balance',async()=>{
  const campaignId=h(11),account=a(2);
  const recorded=(eventName,logIndex,fields)=>({...event,eventName,logIndex,fields:{campaignId,...fields}});
  const funded=recorded('CampaignFunded',1,{amount:'100'});
  const reserved=recorded('RewardReserved',2,{amount:'35'});
  const closed=recorded('CampaignClosed',3,{});
  const paid=recorded('RewardReleased',4,{amount:'35'});
  const refunded=recorded('CampaignRefunded',5,{amount:'65'});
  let events;
  const checkpoint={chainId:config.chainId,blockNumber:event.blockNumber,blockHash:event.blockHash};
  const service=new AttentionProjectionService420({config,source:{rebuildSnapshot:async()=>({events,checkpoint})}});
  const review=payload=>routeAttentionHttp420(service,'POST','/v1/attention/prepare/claim-unused',{account,campaignId,...payload});
  for(const state of [[event,funded],[event,funded,reserved,closed],[event,closed],[event,funded,reserved,closed,paid,refunded]]){
    events=state;
    await service.rebuild();
    assert.equal((await review()).status,400);
  }
  for(const end of [closed,recorded('CampaignCancelled',3,{})]){
    events=[event,funded,reserved,end,paid];
    await service.rebuild();
    const result=await review({refundAmount:'999'});
    assert.equal(result.status,200);
    assert.equal(result.body.refundAmount,'65');
    assert.deepEqual(result.body.transaction,{to:a(0x421),data:'0xf4dab2f5'+campaignId.slice(2),value:'0x0'});
    assert.equal((await review({account:a(3)})).status,400);
    assert.equal((await review({campaignId:h(999)})).status,400);
  }
});
