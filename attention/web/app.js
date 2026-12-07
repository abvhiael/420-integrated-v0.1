import {validateAttentionRuntimeConfig,attentionRuntimeReadiness} from './core/config.js';
import {AttentionService420,normalizeCampaign} from './core/service.js';
import {createAttentionIntent} from './core/intent.js';
import {AttentionWallet420,executionGate,submitReviewedAttentionTransaction,waitForAttentionTransaction} from './core/wallet.js';

const state={config:null,service:null,wallet:null,campaigns:[],campaignCursor:null,campaignLoading:false,selected:null,accountProjection:null,reward:null,review:null};
const $=s=>document.querySelector(s);
const setText=(s,v)=>{const n=$(s);if(n)n.textContent=String(v??'');};
function status(message,error=false){setText('#status',message);$('#status')?.setAttribute('data-state',error?'error':'ready');}
function busy(value){for(const b of document.querySelectorAll('button'))b.disabled=value||b.dataset.locked==='true';if(!value)refreshActionLocks();}
function format420(raw){try{return BigInt(raw).toString()+' wei';}catch{return String(raw??'—');}}
function short(v){const s=String(v||'');return s.length>18?s.slice(0,10)+'…'+s.slice(-6):s;}
function refreshRuntime(){if(!state.config)return;const r=attentionRuntimeReadiness(state.config,{walletChainId:state.wallet?.chainId});setText('#runtime-state',r.ready?'Canonical runtime resolved':'Execution locked · '+r.missing.join(', '));}
function refreshWallet(){setText('#wallet-state',state.wallet?.account?short(state.wallet.account):'Not connected');refreshRuntime();}
function feature(name){return state.config?.features?.[name]===true;}
function refreshActionLocks(){
  const connected=!!state.wallet?.account;
  for(const f of ['#global-consent-form button','#campaign-consent-form button']){const b=$(f);if(b){b.dataset.locked=String(!(connected&&feature('consentManagement')));b.disabled=b.dataset.locked==='true';}}
  const claim=$('#review-claim');if(claim){const ready=connected&&feature('rewardClaims')&&state.reward?.state==='RESERVED';claim.dataset.locked=String(!ready);claim.disabled=!ready;}
  for(const el of document.querySelectorAll('#sponsor-panel button')){const ready=connected&&feature('sponsorCampaignManagement');el.dataset.locked=String(!ready);el.disabled=!ready;}
  const refund=$('#review-refund');
  refund.dataset.locked=String(!canRefund());
  refund.disabled=refund.dataset.locked==='true';
  $('#submit-review').disabled=!state.review;
  $('#connect-wallet').disabled=!feature('walletConnection');
}
function canRefund(){
  const campaign=state.selected;
  return feature('sponsorCampaignManagement')&&campaign?.sponsor===state.wallet?.account&&
    campaign?.refundable>0n&&campaign.campaignId.toLowerCase()===$('#sponsor-campaign-id').value.trim().toLowerCase();
}
function campaignButton(c){
  const b=document.createElement('button');b.type='button';b.className='campaign-card';
  const title=document.createElement('strong');title.textContent=short(c.campaignId);
  const stateEl=document.createElement('span');stateEl.textContent=c.lifecycle;
  const sponsor=document.createElement('small');sponsor.textContent='Sponsor '+short(c.sponsor);
  const economics=document.createElement('small');economics.textContent='Reward '+c.rewardPerUnit+' wei · cap '+c.maxRewardPerAccount+' wei';
  b.append(title,stateEl,sponsor,economics);b.addEventListener('click',()=>openCampaign(c.campaignId));return b;
}
function renderCampaigns(){const list=$('#campaign-list');list.replaceChildren(...state.campaigns.map(campaignButton));$('#campaign-empty').hidden=state.campaigns.length>0;}
function renderCampaign(c){
  state.selected=c;$('#campaign-detail').hidden=false;
  const pairs=[['#campaign-id',c.campaignId],['#campaign-state',c.lifecycle],['#campaign-sponsor',c.sponsor],['#campaign-verifier',c.verifier],['#campaign-budget',format420(c.declaredBudget)],['#campaign-funded',format420(c.funded)],['#campaign-funding-remaining',format420(c.remainingFunding)],['#campaign-rate',format420(c.rewardPerUnit)],['#campaign-cap',format420(c.maxRewardPerAccount)],['#campaign-reserved',format420(c.reserved)],['#campaign-paid',format420(c.paid)],['#campaign-refunded',format420(c.refunded)],['#campaign-refundable',format420(c.refundable)],['#campaign-window',c.startsAt+' → '+c.endsAt],['#campaign-checkpoint-time',c.blockTimestamp??'Unavailable'],['#campaign-metadata',c.metadataHash],['#campaign-policy',c.audiencePolicyHash]];
  for(const [s,v] of pairs)setText(s,v);
  $('#campaign-consent-form [name="campaignId"]').value=c.campaignId;$('#sponsor-campaign-id').value=c.campaignId;
}
async function loadCampaigns({append=false}={}){
  if(!state.service||state.campaignLoading||(append&&!state.campaignCursor))return;
  const more=$('#load-more-campaigns');
  state.campaignLoading=true;
  busy(true);
  status('Loading campaigns…');
  try{
    const cursor=append?state.campaignCursor:undefined;
    const page=await state.service.campaigns({cursor});
    if(!Array.isArray(page.items)||(page.nextCursor!==null&&
      (typeof page.nextCursor!=='string'||!page.nextCursor||page.nextCursor===cursor))){
      throw new Error('Invalid campaign page');
    }
    const items=page.items.map(item=>normalizeCampaign(item,page.source));
    state.campaigns=append?[...state.campaigns,...items]:items;
    state.campaignCursor=page.nextCursor;
    renderCampaigns();
    status(state.campaigns.length?'Campaigns loaded.':'No campaigns are currently published.');
  }catch(error){
    if(error.code==='campaign_cursor_stale')state.campaignCursor=null;
    status(error.message||String(error),true);
  }finally{
    state.campaignLoading=false;
    more.hidden=!state.campaignCursor;
    busy(false);
  }
}
async function openCampaign(id){
  if(!state.service)return;busy(true);status('Loading campaign…');
  try{const p=await state.service.campaign(id);renderCampaign(normalizeCampaign(p.campaign,p.source));status('Campaign canonical projection loaded.');}
  catch(e){status(e.message||String(e),true);}finally{busy(false);}
}
async function loadAccount(){
  if(!state.service||!state.wallet?.account)return;
  try{const p=await state.service.account(state.wallet.account);state.accountProjection=p;setText('#consent-state',p.consent?.summary||'Consent projection loaded.');}
  catch(e){setText('#consent-state','Account projection unavailable: '+(e.message||String(e)));}
}
function clearReview(){
  state.review=null;
  $('#transaction-review').hidden=true;
  $('#submit-review').disabled=true;
}
async function connect(){
  if(!globalThis.ethereum)return status('Injected EIP-1193 Wallet unavailable.',true);
  busy(true);
  clearReview();
  state.wallet?.dispose();
  state.wallet=null;
  try{
    const wallet=new AttentionWallet420(globalThis.ethereum);
    await wallet.connect(state.config.network.chainId);
    wallet.installInvalidation(reason=>{
      wallet.dispose();
      state.wallet=null;
      state.accountProjection=null;
      clearReview();
      refreshWallet();
      setText('#consent-state','Wallet authority changed: '+reason+'. Reconnect before any action.');
      refreshActionLocks();
    });
    state.wallet=wallet;
    refreshWallet();
    await loadAccount();
    if(state.wallet===wallet)status('Wallet connected. Review every prepared transaction before signing.');
  }catch(e){state.wallet=null;refreshWallet();status(e.message||String(e),true);}finally{busy(false);}
}
function showReview(review,intent,wallet){
  const gate=executionGate({config:state.config,wallet,review,intent});
  if(!gate.ok)throw new Error(gate.reason);
  state.review={review,intent,wallet};
  $('#transaction-review').hidden=false;
  setText('#review-kind',intent.kind);
  setText('#review-summary','Review '+intent.kind.replaceAll('-',' '));
  setText('#review-target',intent.transaction.to);
  setText('#review-value',format420(intent.transaction.value));
  $('#review-refund-label').hidden=intent.refundAmount===undefined;
  $('#review-refund-value').hidden=intent.refundAmount===undefined;
  setText('#review-refund-value',intent.refundAmount===undefined?'':format420(intent.refundAmount));
  setText('#review-data',intent.transaction.data);
  setText('#review-block',review.source.blockHash);
  setText('#review-gate','Ready for Wallet simulation and review.');
}
async function prepare(kind,payload){
  const wallet=state.wallet;
  if(!state.service||!wallet?.account)return status('Connect Wallet and resolve canonical runtime first.',true);
  busy(true);
  clearReview();
  try{
    const intent=createAttentionIntent({config:state.config,wallet,kind,payload});
    const {refundAmount,...request}=payload;
    const review=await state.service.prepare(kind,{...request,account:intent.account});
    if(state.wallet!==wallet)throw new Error('WALLET_AUTHORITY_CHANGED');
    showReview(review,intent,wallet);
    status('Transaction matched to your selected action for explicit Wallet review.');
  }catch(e){status(e.message||String(e),true);}finally{busy(false);}
}
function formObject(form){return Object.fromEntries(new FormData(form).entries());}
async function submitReview(){
  if(!state.review)return;
  const {review,intent,wallet}=state.review;
  clearReview();
  busy(true);
  try{
    const txHash=await submitReviewedAttentionTransaction({wallet,config:state.config,review,intent,onState:s=>setText('#tx-state',s.state)});setText('#tx-hash',txHash);
    const final=await waitForAttentionTransaction(wallet.provider,txHash,{...state.config.transactions,onState:s=>setText('#tx-state',s.state+(s.confirmations!=null?' · '+s.confirmations+' confirmations':''))});
    if(final.state!=='CONFIRMED')throw new Error('transaction '+final.state.toLowerCase());
    status('Transaction confirmed. Refresh canonical state before any retry.');await loadAccount();if(state.selected)await openCampaign(state.selected.campaignId);
  }catch(e){status(e.message||String(e),true);}finally{busy(false);}
}
async function lookupProof(){if(!state.service)return;busy(true);try{const p=await state.service.proof($('#proof-id').value.trim());setText('#proof-state',JSON.stringify(p.proof??p,null,2));status('Proof projection loaded.');}catch(e){status(e.message||String(e),true);}finally{busy(false);}}
async function lookupReward(){if(!state.service)return;busy(true);try{const p=await state.service.reward($('#reward-id').value.trim());state.reward=p.reward??p;setText('#reward-state',JSON.stringify(state.reward,null,2));status('Reward projection loaded.');}catch(e){state.reward=null;status(e.message||String(e),true);}finally{busy(false);}}
async function boot(){
  try{
    const r=await fetch('./runtime-config.json',{cache:'no-store',credentials:'same-origin'});if(!r.ok)throw new Error('runtime configuration unavailable');state.config=validateAttentionRuntimeConfig(await r.json());refreshRuntime();refreshActionLocks();
    if(!state.config.api.baseUrl)return status('Attention runtime is intentionally unresolved. Read and mutation workflows remain fail-closed until ATTENTION-AUDIT-7/8 materialization.');
    state.service=new AttentionService420({baseUrl:state.config.api.baseUrl,expectedSchema:state.config.api.projectionSchema});const rt=await state.service.runtime();
    if(state.config.network.chainId&&String(rt.chainId).toLowerCase()!==state.config.network.chainId.toLowerCase())throw new Error('Attention service chain mismatch');
    state.config={...state.config,network:{...state.config.network,chainId:state.config.network.chainId||rt.chainId}};refreshRuntime();refreshActionLocks();await loadCampaigns();
  }catch(e){status(e.message||String(e),true);}
}
$('#connect-wallet')?.addEventListener('click',connect);
$('#refresh-campaigns')?.addEventListener('click',()=>loadCampaigns());
$('#load-more-campaigns')?.addEventListener('click',()=>loadCampaigns({append:true}));
$('#global-consent-form')?.addEventListener('submit',e=>{e.preventDefault();const v=formObject(e.currentTarget);prepare('set-global-consent',{enabled:v.enabled==='true',policyHash:v.policyHash});});
$('#campaign-consent-form')?.addEventListener('submit',e=>{e.preventDefault();const v=formObject(e.currentTarget);prepare('set-campaign-consent',{campaignId:v.campaignId,enabled:v.enabled==='true',policyHash:v.policyHash});});
$('#lookup-proof')?.addEventListener('click',lookupProof);
$('#lookup-reward')?.addEventListener('click',lookupReward);
$('#review-claim')?.addEventListener('click',()=>prepare('claim-reward',{rewardId:$('#reward-id').value.trim()}));
$('#create-campaign-form')?.addEventListener('submit',e=>{e.preventDefault();prepare('create-campaign',formObject(e.currentTarget));});
$('#review-fund')?.addEventListener('click',()=>prepare('fund-campaign',{campaignId:$('#sponsor-campaign-id').value.trim(),amount:$('#funding-amount').value.trim()}));
for(const b of document.querySelectorAll('[data-lifecycle]'))b.addEventListener('click',()=>prepare(b.dataset.lifecycle,{campaignId:$('#sponsor-campaign-id').value.trim()}));
$('#sponsor-campaign-id')?.addEventListener('input',refreshActionLocks);
$('#review-refund')?.addEventListener('click',()=>{
  if(canRefund())prepare('claim-unused',{campaignId:state.selected.campaignId,refundAmount:state.selected.refundable.toString()});
});
$('#submit-review')?.addEventListener('click',submitReview);
$('#close-review')?.addEventListener('click',clearReview);
boot();
