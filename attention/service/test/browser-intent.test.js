import test from 'node:test';
import assert from 'node:assert/strict';
import {prepareAttentionTransaction420} from '../core/transaction-review.js';
import {createAttentionIntent} from '../../web/core/intent.js';

const address=n=>'0x'+n.toString(16).padStart(40,'0');
const hash=n=>'0x'+n.toString(16).padStart(64,'0');

test('browser intent matches the service ABI for every supported Attention action',()=>{
  const wallet={account:address(1),chainId:'0x1a4'};
  const contracts={attentionTreasury:address(0x421),campaignRegistry:address(0x43b),
    consentRegistry:address(0x1002),rewardRegistry:address(0x1004)};
  const config={network:{chainId:wallet.chainId},registry:Object.fromEntries(
    Object.entries(contracts).map(([name,value])=>[name+'Address',value])
  )};
  const campaignId=hash(2),policyHash=hash(3);
  const actions={
    'set-global-consent':{enabled:false,policyHash},
    'set-campaign-consent':{campaignId,enabled:true,policyHash},
    'create-campaign':{metadataHash:hash(4),audiencePolicyHash:hash(5),verifier:address(6),
      declaredBudget:'18446744073709551616',rewardPerUnit:'8',maxRewardPerAccount:'9',startsAt:'10',endsAt:'11'},
    'fund-campaign':{campaignId,amount:'1000000000000000000'},
    'claim-reward':{rewardId:hash(7)},
    'activate-campaign':{campaignId},
    'pause-campaign':{campaignId},
    'close-campaign':{campaignId},
    'cancel-campaign':{campaignId}
  };
  for(const [kind,payload] of Object.entries(actions)){
    const intent=createAttentionIntent({wallet,config,kind,payload});
    const review=prepareAttentionTransaction420({contracts},kind,{...payload,account:wallet.account},{});
    assert.deepEqual(intent.transaction,review.transaction,kind);
  }
});
