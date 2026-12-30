import {boundedJSON} from './core/bounded-json.js';
import {validateRuntimeConfig,readiness,feature,IDS,validateMediaAuthority} from './core/config.js';
import {connectWallet,validNetwork,installInvalidation} from './core/wallet.js';
import {parseRoute,href,shareReference,creatorNoticeItems} from './core/routes.js';
import {idempotencyKey,rememberRetry,retryState,clearRetry,resetAuthorityState} from './core/state.js';
import {DoobTubeService,MediaService,safeMediaURL} from './core/service.js';
import {verifiedPlaybackLocator} from './core/playback.js';
import {validateBroadcast,liveClipPath,openCapture,broadcastCapture} from './core/broadcast.js';
import {transferScopedUpload,admissionFromForm} from './core/upload.js';
import {SessionClient,AUTH_ORIGIN} from './core/auth.js';
import {mountAppSession} from './420id-client.mjs';

const $=s=>document.querySelector(s), $$=s=>[...document.querySelectorAll(s)];
const state={uploadBusy:false,dataEpoch:0,dataBusy:false,auth:null,accountPanel:null,session:null,authorityEpoch:0,config:null,dt:null,media:null,wallet:null,compat:null,caps:null,feed:[],feedCursor:'',assets:[],assetCursor:'',selected:null,live:null,disposeWallet:null,playbackEpoch:0,playbackTimer:null,visibilityTimer:null,playbackRecoveries:0};
function text(sel,value){const n=$(sel);if(n)n.textContent=String(value??'—');}
function show(sel,on=true){const n=$(sel);if(n)n.hidden=!on;}
function status(sel,message,kind='pending'){const n=$(sel);if(n){n.textContent=message;n.dataset.state=kind;}}
function setChildren(sel,nodes=[]){const n=$(sel);if(n)n.replaceChildren(...nodes);}
function clearSensitive(){
  stopCapture();pendingLiveCreate=null;liveSessions=[];setChildren('#live-session',[new Option('Select a session','')]);
  clearPlayback('Session changed. Refresh playback to continue.');state.selected=null;
  caseEpoch++;caseSnapshot=null;reviewEpoch++;reviewSnapshot=null;reviewCursor='';setChildren('#case-history',[]);setChildren('#moderator-list',[]);setChildren('#moderator-history',[]);show('#moderator-panel',false);state.session=null;state.authorityEpoch++;state.live=null;state.assets=[];state.assetCursor='';
  libraryEpoch++;preferencesEpoch++;subscriptionsEpoch++;subscriptionItems=[];setChildren('#subscription-list',[]);setChildren('#subscription-notices',[]);savedPreferences={};applyPreferences({});
  resetAuthorityState();setChildren('#library-grid',[]);show('#retry-upload',false);resetLibraryNavigation();resetUploadProgress();resetData(true);clearWatchMetadata();
  if($('#upload-file'))$('#upload-file').value='';
  for(const selector of ['#upload-form','#publication-form','#live-form','#report-form','#appeal-form','#moderator-form'])$(selector)?.reset();
  const publicTarget=parseRoute(location.hash);if(publicTarget.name==='moderation'&&/^dt-[0-9a-f]{64}$/.test(publicTarget.param))$('#case-target').value=publicTarget.param;
  status('#live-state','Wallet authority cleared.');status('#upload-state','Wallet authority cleared.');
  status('#moderation-state','Wallet authority cleared.');
  if($('#identity-profile-id'))$('#identity-profile-id').value='';text('#identity-profile-state','Optional profile cleared.');show('#identity-profile-form',false);
  if($('#pref-autoplay'))$('#pref-autoplay').checked=false;
  if($('#pref-reduced'))$('#pref-reduced').checked=false;
}
function acceptSession(value){
  const old=state.session;
  if(value?.walletVerified&&(!state.wallet||!validNetwork(state.wallet,state.config.network.chainId)||state.wallet.account.toLowerCase()!==value.wallet)){clearSensitive();return;}
  if(!value||old&&(old.account!==value.account||old.wallet!==value.wallet||old.moderator===true&&value.moderator!==true))clearSensitive();
  state.session=value;show('#identity-profile-form',value?.walletVerified===true);if(parseRoute(location.hash).name==='data'&&dataAvailable()&&!old?.walletVerified)status('#data-state','Enter or check a publication ID.');
  renderRuntime();if(value&&(value.account||value.walletVerified)&&state.dt){void loadPreferences();if(parseRoute(location.hash).name==='library')void loadLibrary();if(parseRoute(location.hash).name==='subscriptions')void loadSubscriptions();}
}
function requireWallet(scope){
  if(scope&&!feature(state.config,scope))throw Error('Workflow unavailable until its owning service is qualified.');
  if(!state.auth||!state.session?.walletVerified||state.session.expiresAt<=Date.now()/1000)throw Error('Authenticated Wallet session required.');
  const chain=state.config?.network?.chainId;
  if(!state.wallet)throw Error('Connect Wallet before this action.');
  if(!validNetwork(state.wallet,chain)||state.wallet.account.toLowerCase()!==state.session.wallet)throw Error('WRONG_NETWORK_OR_ACCOUNT');
  return state.wallet;
}
function card(item){
  const a=document.createElement('a');a.className='card';const id=item.media_asset_id||item.id||'';if(/^dt-[0-9a-f]{64}$/.test(id))a.href=href('watch',id);
  const strong=document.createElement('strong');strong.textContent=item.title||item.id||item.media_asset_id||'Untitled video';
  const small=document.createElement('small');small.textContent=(item.creator_ref||item.owner_ref||'Unknown creator')+' · '+(item.status||item.state||'PUBLIC');
  a.append(strong,small);return a;
}
function renderItems(sel,items){setChildren(sel,items.filter(x=>/^dt-[0-9a-f]{64}$/.test(x.media_asset_id||x.id||'')).map(card));}
function route({focus=false}={}){
  const r=parseRoute(location.hash);
  $$('.view').forEach(v=>v.classList.toggle('active',v.dataset.view===r.name));
  $$('[data-route]').forEach(a=>a.setAttribute('aria-current',a.dataset.route===r.name?'page':'false'));
  const heading=document.querySelector('.view.active h2');if(heading){document.title=heading.textContent+' · DoobTube';if(focus){heading.tabIndex=-1;heading.focus();}}
  if(r.name==='watch'&&r.param)loadAsset(r.param);
  else{clearPlayback('Select a video.');state.selected=null;clearWatchMetadata();}
  if(r.name==='creator')renderCreator(r.param);
  if(r.name==='library')loadLibrary();
  if(r.name==='status')renderStatus();
  if(r.name==='data'){resetData();if(/^dt-[0-9a-f]{64}$/.test(r.param))$('#data-id').value=r.param;renderDataControls();}else resetData();
  if(r.name==='moderation'){caseEpoch++;caseSnapshot=null;reviewEpoch++;reviewSnapshot=null;setChildren('#case-history',[]);setChildren('#moderator-history',[]);$('#case-target').value=/^dt-[0-9a-f]{64}$/.test(r.param)?r.param:'';}
  if(r.name==='subscriptions'){void loadPreferences();void loadSubscriptions();}
  if(r.name==='live'){void refreshPublicLive();scheduleLivePoll();if(state.session?.walletVerified)void refreshLive();}
  else{stopCapture();clearLiveViewer();clearTimeout(livePoll);}
}
function renderRuntime(){
  show('#moderator-panel',state.session?.moderator===true&&feature(state.config,'moderation'));
  const ready=state.config?readiness(state.config):{ready:false,missing:['config']};
  text('#runtime-state',ready.ready&&state.media&&state.compat&&state.caps?'Runtime resolved':'Runtime unresolved');
  text('#wallet-state',state.session?.walletVerified?'Wallet verified '+state.session.wallet.slice(0,8)+'…':state.wallet?'Wallet connected; API proof required':'Wallet disconnected');
  $('#connect-wallet').textContent=state.wallet?'Reconnect wallet':'Connect wallet';
  renderDataControls();
}
function renderStatus(){
  const values=[
    ['Runtime',readiness(state.config||{}).ready?'resolved':'fail-closed'],
    ['Wallet',state.wallet?.account||'disconnected'],
    ['Network',state.config?.network?.network||'unresolved'],
    ['Chain',state.config?.network?.chainId||'unresolved'],
    ['Media',state.compat?.service_id||'unresolved'],
    ['Identity','optional / not required for public viewing']
  ];
  setChildren('#status-grid',values.map(([k,v])=>{const d=document.createElement('div');d.className='card';const a=document.createElement('strong');a.textContent=k;const b=document.createElement('small');b.textContent=String(v);d.append(a,b);return d;}));
}
async function boot(){
  try{
    const res=await fetch('./runtime-config.json',{cache:'no-store',credentials:'same-origin',redirect:'error'});
    if(!res.ok)throw Error('DoobTube runtime configuration unavailable');
    state.config=validateRuntimeConfig(await boundedJSON(res,65536,'Runtime configuration'),location.origin);renderRuntime();
    if(state.config.execution?.accountGateway===true&&location.origin===AUTH_ORIGIN){
      state.auth=new SessionClient({expected:state.config.network,onChange:acceptSession});
      state.accountPanel=mountAppSession({root:document.querySelector('[data-420id-app]'),app:'doobtube',enabled:true,onSessionChange:account=>{
        // 420ID display identity never authorizes Wallet operations.
        if(state.session&&(state.session.account||'')!==(account?.subject||'')){clearSensitive();state.auth.invalidate();}
        if(document.visibilityState!=='hidden'&&!state.auth.proving)void state.auth.refresh().catch(()=>{});
      }});
      show('#disconnect-wallet',true);
      await state.auth.refresh().catch(()=>{});
    }
    if(state.config.services.doobtube.baseUrl)state.dt=new DoobTubeService({baseUrl:state.config.services.doobtube.baseUrl,auth:state.auth});
    const r=readiness(state.config);
    if(!r.ready){status('#global-status','Public service unavailable: '+r.missing.join(', ')+' unresolved.','pending');return;}
    state.dt=new DoobTubeService({baseUrl:state.config.services.doobtube.baseUrl,auth:state.auth});
    state.media=new MediaService({baseUrl:state.config.services.media.baseUrl,auth:state.auth});
    [state.compat,state.caps]=await Promise.all([state.media.compatibility(),state.media.capabilities()]);
    validateMediaAuthority(state.compat,state.caps,state.config.network);
    status('#global-status','Runtime resolved. Public viewing is available without Wallet connection.','success');
    if(state.session?.account||state.session?.walletVerified)await loadPreferences();
    await loadFeed();
  }catch(e){status('#global-status',e.message||String(e),'error');state.dt=null;state.media=null;state.compat=null;state.caps=null;}
  finally{if(!state.media){show('#feed-loading',false);show('#feed-empty',false);show('#feed-error',true);text('#feed-error','Public discovery is unavailable until the canonical runtime is resolved.');}renderRuntime();route();}
}
async function connect(){
  try{
    clearSensitive();state.auth?.invalidate();
    state.wallet=await connectWallet(globalThis.ethereum,state.config?.network?.chainId);
    state.disposeWallet?.();
    state.disposeWallet=installInvalidation(globalThis.ethereum,reason=>{state.wallet=null;clearSensitive();state.auth?.invalidate();void state.auth?.logout().catch(()=>{});renderRuntime();status('#global-status','Wallet authority invalidated: '+reason+'. Public viewing remains available.','error');});
    if(state.auth)await state.auth.prove(globalThis.ethereum,state.wallet);
    status('#global-status',state.auth?'Wallet proof verified for application access only.':'Wallet connected; authenticated gateway not configured.','success');
  }catch(e){state.wallet=null;clearSensitive();state.auth?.invalidate();status('#global-status',e.message||String(e),'error');}
  renderRuntime();renderStatus();
}
let feedEpoch=0;
async function loadFeed({append=false}={}){
  const epoch=++feedEpoch;
  if(!state.dt||!state.media||!feature(state.config,'feed')){show('#feed-loading',false);show('#feed-empty',false);show('#feed-error',true);text('#feed-error','Public discovery is unavailable until the canonical runtime is resolved.');return;}
  show('#feed-loading',true);show('#feed-error',false);show('#feed-empty',false);$('#feed-refresh').disabled=true;$('#feed-more').disabled=true;
  try{
    const p=await state.dt.feed({cursor:append?state.feedCursor:'',limit:24});
    if(epoch!==feedEpoch)return;
    if(!Array.isArray(p.items)||p.items.length>24)throw Error('Invalid public feed page');
    const items=p.items.filter(v=>/^dt-[0-9a-f]{64}$/.test(v.media_asset_id||v.id||''));
    state.feed=append?[...state.feed,...items]:items;state.feedCursor=p.next_cursor||'';
    renderPreferredFeed();show('#feed-more',!!state.feedCursor);
  }catch(e){if(epoch!==feedEpoch)return;show('#feed-error',true);text('#feed-error',e.message||String(e));state.feed=[];state.feedCursor='';renderItems('#feed-grid',[]);show('#feed-more',false);show('#feed-empty',false);}
  finally{if(epoch===feedEpoch){show('#feed-loading',false);$('#feed-refresh').disabled=false;$('#feed-more').disabled=false;}}
}
let nativeSearchQuery='',nativeSearchCursor='',nativeSearchItems=[],searchEpoch=0;
async function search(event,append=false){
  event?.preventDefault();const epoch=++searchEpoch;
  if(!append){nativeSearchQuery=$('#search-query').value;nativeSearchCursor='';nativeSearchItems=[];setChildren('#search-results',[]);}
  show('#search-more',false);status('#search-state','Searching qualified public projection…','pending');
  if(!state.media||!feature(state.config,'search'))return status('#search-state','Search unavailable until canonical Media runtime is resolved.','error');
  try{
    const p=await state.media.search(nativeSearchQuery,{limit:24,cursor:nativeSearchCursor});if(epoch!==searchEpoch||parseRoute(location.hash).name!=='search')return;const items=p.items||[];
    nativeSearchItems=append?[...nativeSearchItems,...items]:items;nativeSearchCursor=p.next_cursor||'';
    renderItems('#search-results',nativeSearchItems);show('#search-more',!!nativeSearchCursor);
    status('#search-state',nativeSearchItems.length+' public result(s)'+(nativeSearchCursor?' so far; more projection pages available.':'.'),'success');
  }catch(e){if(epoch!==searchEpoch)return;nativeSearchItems=[];nativeSearchCursor='';renderItems('#search-results',[]);status('#search-state','Search service failure: '+(e.message||String(e)),'error');}
}
async function loadAsset(id,{resume=0,playing=false,recovery=false}={}){
  clearPlayback('Checking publication…');
  const epoch=state.playbackEpoch,authority=state.authorityEpoch;
  if(!recovery)state.playbackRecoveries=0;
  state.selected=null;clearWatchMetadata();
  if(!state.media||!feature(state.config,'playback')||state.caps?.features?.['media.video_publication_v1']!==true)return clearPlayback('Canonical publication service unavailable.');
  try{
    const asset=await state.media.publication(id);
    if(epoch!==state.playbackEpoch||authority!==state.authorityEpoch||parseRoute(location.hash).param!==id)return;
    if(asset.id!==id)throw Error('Publication identity mismatch');
    state.selected=asset;renderAsset(asset);
    if(asset.status!=='PUBLISHED'){text('#playback-state',asset.status);return;}
    const grant=await state.media.playbackLocator(id);
    if(epoch!==state.playbackEpoch||authority!==state.authorityEpoch)return;
    const locator=verifiedPlaybackLocator(grant,asset,location.origin);
    const p=$('#player');p.src=locator.url;$('#caption-file').disabled=false;p.preload=navigator.connection?.saveData?'none':'metadata';
    if(resume>0||playing)p.addEventListener('loadedmetadata',()=>{
      if(epoch!==state.playbackEpoch)return;
      if(Number.isFinite(p.duration)&&resume>0)p.currentTime=Math.min(resume,Math.max(0,p.duration-.05));
      if(playing)void p.play().catch(()=>{});
    },{once:true});
    p.load();if(!recovery&&savedPreferences.autoplay===true)void p.play().catch(()=>{});text('#playback-state','Ready');
    const verifyCurrent=async()=>{if(epoch!==state.playbackEpoch)return;try{const current=await state.media.publication(id);if(epoch!==state.playbackEpoch)return;if(current.id!==id||current.status!=='PUBLISHED'||current.version!==asset.version||current.visibility!==asset.visibility)throw Error('Publication changed');state.visibilityTimer=setTimeout(verifyCurrent,15000);}catch{if(epoch===state.playbackEpoch){state.selected=null;clearPlayback('Publication unavailable or restricted.');clearWatchMetadata();}}};state.visibilityTimer=setTimeout(verifyCurrent,15000);
    // Refresh the authorization before expiry. Any failed renewal clears
    // the element and its buffered bytes rather than retaining a stale URL.
    state.playbackTimer=setTimeout(()=>{
      if(epoch!==state.playbackEpoch)return;
      if(p.paused){clearPlayback('Playback authorization expired. Refresh to continue.');return;}
      void loadAsset(id,{resume:p.currentTime||0,playing:true,recovery:true});
    },Math.max(0,locator.expiry-Date.now()-5000));
  }catch(e){if(epoch===state.playbackEpoch){clearPlayback('Media unavailable: '+(e.message||String(e)));if(!state.selected)clearWatchMetadata();}}
}
function clearPlayback(message){
  clearLocalCaptions();$('#caption-file').disabled=true;state.playbackEpoch++;clearTimeout(state.playbackTimer);clearTimeout(state.visibilityTimer);state.playbackTimer=null;state.visibilityTimer=null;
  const p=$('#player');p.pause();p.removeAttribute('src');p.load();text('#playback-state',message||'Unavailable');
}
function clearWatchMetadata(){
 text('#watch-name','No current video');text('#watch-state','Unavailable');text('#watch-visibility','Not available');text('#watch-provenance','Not available');text('#watch-creator','Creator unavailable');$('#watch-creator').removeAttribute('href');$('#share-media').disabled=true;show('#report-media',false);
}
function renderAsset(asset){
  text('#watch-name',asset.title||asset.id||'Media asset');text('#watch-state',asset.status||'UNKNOWN');
  text('#watch-visibility',asset.visibility||'UNKNOWN');text('#watch-provenance','Verified by Media publication authority');
  const creator=asset.creator_ref||asset.owner_ref||'';text('#watch-creator',creator||'Creator unavailable');if(/^0x[0-9a-f]{40}$/.test(creator))$('#watch-creator').href=href('creator',creator);else $('#watch-creator').removeAttribute('href');
  $('#report-media').href=href('moderation',asset.id||'');show('#report-media',true);$('#share-media').disabled=asset.status!=='PUBLISHED'||!['PUBLIC','UNLISTED'].includes(asset.visibility);
}
async function refreshPublication(){
  try{
    const wallet=requireWallet('upload').account.toLowerCase();const id=$('#publication-id').value.trim();const epoch=state.authorityEpoch;
    $('#publication-version').value='';const item=await state.media.publication(id);if(epoch!==state.authorityEpoch||$('#publication-id').value.trim()!==id)return;
    if(item.id!==id||item.owner_ref!==wallet||!Number.isSafeInteger(item.version)||item.version<1)throw Error('Owner publication unavailable.');
    $('#publication-version').value=String(item.version);
    status('#publication-status',item.status+' · '+item.visibility+' · revision '+item.version);
  }catch(e){status('#publication-status',e.message||String(e),'error');}
}
async function changePublication(event){
  event.preventDefault();
  try{
    const wallet=requireWallet('upload').account.toLowerCase();const epoch=state.authorityEpoch;
    const id=$('#publication-id').value.trim(),version=Number($('#publication-version').value);
    const action=$('#publication-action').value,payload={action,version};
    if(!Number.isSafeInteger(version)||version<1)throw Error('Refresh current publication revision first.');
    if(action==='attach')payload.job_id=$('#publication-job').value.trim();
    if(action==='publish'||action==='visibility')payload.visibility=$('#publication-visibility').value;
    const result=await state.media.changePublication(id,payload,idempotencyKey('publication'));
    if(epoch!==state.authorityEpoch||$('#publication-id').value.trim()!==id)return;
    if(result.id!==id||result.owner_ref!==wallet||!Number.isSafeInteger(result.version)||result.version<=version)throw Error('Publication change not confirmed. Refresh state.');
    $('#publication-version').value=String(result.version);
    status('#publication-status',result.status+' · '+result.visibility+' · revision '+result.version,'success');
  }catch(e){status('#publication-status',e.message||String(e),'error');}
}
async function share(){
  if(!state.selected)return status('#global-status','Select an eligible media item first.','error');
  const id=state.selected.id,epoch=state.authorityEpoch;
  try{const current=await state.media.publication(id);if(epoch!==state.authorityEpoch||state.selected?.id!==id)return;
   const value=shareReference(current,id,location.origin);
   if(!navigator.clipboard?.writeText){status('#global-status','Share reference: '+value,'pending');return;}
   await navigator.clipboard.writeText(value);status('#global-status',current.visibility==='PUBLIC'?'Public DoobTube reference copied.':'Unlisted direct reference copied; not a public ecosystem preview.','success');
  }catch(e){status('#global-status',e.message||String(e),'error');}
}
let creatorEpoch=0,creatorCursor='',creatorItems=[],creatorRef='',libraryEpoch=0,preferencesEpoch=0,savedPreferences={};
async function renderCreator(ref,{append=false}={}){
 const epoch=++creatorEpoch;
 if(!append||creatorRef!==ref){creatorRef=ref;creatorCursor='';creatorItems=[];renderItems('#creator-items',[]);}
 text('#creator-name',ref?'Wallet-controlled channel: '+ref:'Creator reference unavailable');show('#creator-more',false);
 status('#creator-state','Loading canonical creator videos…');
 if(!state.media||!/^0x[0-9a-f]{40}$/.test(ref)){status('#creator-state','Creator unavailable.','error');return;}
 try{
  const p=await state.media.creator(ref,{cursor:append?creatorCursor:'',limit:24});
  if(epoch!==creatorEpoch||parseRoute(location.hash).name!=='creator'||parseRoute(location.hash).param!==ref)return;
  if(p.creator_ref!==ref||!Array.isArray(p.items)||p.items.some(x=>x.owner_ref!==ref))throw Error('Creator response scope mismatch');
  creatorItems=append?[...creatorItems,...p.items]:p.items;creatorCursor=p.next_cursor||'';
  renderItems('#creator-items',creatorItems);show('#creator-more',!!creatorCursor);
  status('#creator-state',creatorItems.length?creatorItems.length+' verified public video(s)'+(creatorCursor?' so far.':'.'):'No public videos found.','success');
 }catch(e){if(epoch!==creatorEpoch)return;creatorItems=[];creatorCursor='';renderItems('#creator-items',[]);status('#creator-state','Creator unavailable; refresh to retry. '+(e.message||String(e)),'error');}
}
let subscriptionsEpoch=0,subscriptionItems=[],subscriptionBusy=false;
function subscriptionGuard(){
 const w=requireWallet('subscriptions');if(!state.media)throw Error('Notifications owner unavailable');return w.account.toLowerCase();
}
function validateSubscription(v,wallet){
 if(!v||v.user_ref!==wallet||!/^dt-sub-[0-9a-f]{64}$/.test(v.id)||!/^0x[0-9a-f]{40}$/.test(v.creator_ref)||!Number.isSafeInteger(v.revision)||v.revision<1||typeof v.active!=='boolean'||v.channel!=='in_app'||v.promotional_consent!==false)throw Error('Invalid Notifications owner response');
 return v;
}
async function ownerSubscriptions(wallet){
 const p=await state.media.creatorSubscriptions();if(!Array.isArray(p.items)||p.items.length>64)throw Error('Invalid subscription list');
 return p.items.map(v=>validateSubscription(v,wallet));
}
async function subscribeCreator(){
 if(subscriptionBusy)return;
 const epoch=state.authorityEpoch;
 try{
  subscriptionBusy=true;const wallet=subscriptionGuard(),ref=parseRoute(location.hash).param;
  if(!/^0x[0-9a-f]{40}$/.test(ref))throw Error('Creator must have a canonical Wallet reference');
  const existing=(await ownerSubscriptions(wallet)).find(x=>x.creator_ref===ref);
  if(epoch!==state.authorityEpoch)throw Error('Wallet authority changed');
  if(!existing?.active)validateSubscription(await state.media.subscribeChannel(ref,existing?.revision||0,idempotencyKey('creator-subscribe')),wallet);
  if(epoch!==state.authorityEpoch)return;
  status('#creator-state','Subscribed to in-app creator updates. No promotional or paid consent.','success');
 }catch(e){if(epoch===state.authorityEpoch)status('#creator-state','Subscription not confirmed. Refresh and retry. '+(e.message||String(e)),'error');}
 finally{subscriptionBusy=false;}
}
async function loadSubscriptions(){
 const ticket=++subscriptionsEpoch,epoch=state.authorityEpoch;
 setChildren('#subscription-list',[]);setChildren('#subscription-notices',[]);subscriptionItems=[];
 status('#subscriptions-state','Loading current Notifications consent…');
 try{
  const wallet=subscriptionGuard(),items=await ownerSubscriptions(wallet);
  if(ticket!==subscriptionsEpoch||epoch!==state.authorityEpoch||parseRoute(location.hash).name!=='subscriptions')return;
  subscriptionItems=items;
  setChildren('#subscription-list',items.map(v=>{
   const row=document.createElement('div');row.className='card';
   const link=document.createElement('a');link.href=href('creator',v.creator_ref);link.textContent=v.creator_ref;
   const info=document.createElement('small');info.textContent=v.active?'In-app consent active · promotional consent off':'Cancelled';
   row.append(link,info);
   const button=document.createElement('button');button.type='button';button.textContent=v.active?'Cancel subscription':'Resubscribe';
   button.onclick=async()=>{
    if(subscriptionBusy)return;const current=state.authorityEpoch;
    try{subscriptionBusy=true;const actor=subscriptionGuard();
     if(v.active)validateSubscription(await state.media.cancelChannel(v.id,v.revision,idempotencyKey('creator-cancel')),actor);
     else validateSubscription(await state.media.subscribeChannel(v.creator_ref,v.revision,idempotencyKey('creator-resubscribe')),actor);
     if(current===state.authorityEpoch)await loadSubscriptions();
    }catch(e){if(current===state.authorityEpoch){setChildren('#subscription-notices',[]);status('#subscriptions-state','Consent change not confirmed. Refresh before retry. '+(e.message||String(e)),'error');}}
    finally{subscriptionBusy=false;}
   };row.append(button);
   if(v.active){const read=document.createElement('button');read.type='button';read.textContent='Check new videos';read.onclick=()=>loadNotices(v);row.append(read);}
   return row;
  }));
  status('#subscriptions-state',items.length?items.filter(v=>v.active).length+' active subscription(s). Select Check new videos for current in-app delivery status.':'No creator subscriptions.','success');
 }catch(e){if(ticket===subscriptionsEpoch&&epoch===state.authorityEpoch)status('#subscriptions-state','Notifications unavailable: '+(e.message||String(e)),'error');}
}
async function loadNotices(v){
 const ticket=++subscriptionsEpoch,epoch=state.authorityEpoch;
 setChildren('#subscription-notices',[]);status('#subscriptions-state','Checking current public Media updates…');
 try{
  const wallet=subscriptionGuard();const p=await state.media.creatorNotices(v.id);
  const items=await creatorNoticeItems(p,v,wallet);
  if(ticket!==subscriptionsEpoch||epoch!==state.authorityEpoch||parseRoute(location.hash).name!=='subscriptions')return;
  if(subscriptionGuard()!==wallet)throw Error('Notice wallet changed');
  renderItems('#subscription-notices',items);
  status('#subscriptions-state',p.delivery_status==='available_in_app'?p.items.length+' current in-app update(s)'+(p.more?'; more on creator channel.':'.'):'No new public updates since consent.','success');
 }catch(e){if(ticket===subscriptionsEpoch&&epoch===state.authorityEpoch){setChildren('#subscription-notices',[]);status('#subscriptions-state','Delivery status unavailable; retry.','error');}}
}
let libraryCursor='',libraryTrail=[];
function resetLibraryNavigation(){libraryCursor='';libraryTrail=[];state.assetCursor='';$('#refresh-library').disabled=false;show('#library-loading',false);show('#library-prev',false);show('#library-more',false);text('#library-page-state','Connect a verified wallet to view your library.');}
async function loadLibrary({append=false,back=false}={}){
 const epoch=++libraryEpoch,authority=state.authorityEpoch;
 const cursor=append?state.assetCursor:back?libraryTrail.at(-1):'';
 if(((append||back)&&cursor===undefined)||(append&&!cursor))return;
 if(!append&&!back){libraryTrail=[];libraryCursor='';}
 state.assets=[];state.assetCursor='';setChildren('#library-grid',[]);
 show('#library-empty',false);show('#library-more',false);show('#library-prev',false);show('#library-error',false);$('#refresh-library').disabled=true;
 try{
  const wallet=requireWallet('library').account.toLowerCase();
  if(!state.media||state.caps?.features?.['media.owner_library_v1']!==true)throw Error('Owner library unavailable');
  show('#library-loading',true);
  const p=await state.media.library({cursor:cursor||'',limit:24});
  if(epoch!==libraryEpoch||authority!==state.authorityEpoch||parseRoute(location.hash).name!=='library')return;
  if(!Array.isArray(p.items)||p.items.length>24||p.items.some(x=>x.owner_ref!==wallet||!/^dt-[0-9a-f]{64}$/.test(x.id))||new Set(p.items.map(x=>x.id)).size!==p.items.length||typeof(p.next_cursor??'')!=='string'||(p.next_cursor||'').length>512||p.next_cursor&&p.next_cursor===cursor)throw Error('Owner library scope mismatch');
  if(append)libraryTrail.push(libraryCursor);else if(back)libraryTrail.pop();libraryCursor=cursor||'';
  state.assets=p.items;state.assetCursor=p.next_cursor||'';
  setChildren('#library-grid',state.assets.map(v=>{
   const d=document.createElement('div');d.className='card';const a=card(v),info=document.createElement('small'),manage=document.createElement('button');
   info.textContent=v.status+' · '+v.visibility+' · revision '+v.version;manage.textContent='Manage publication';manage.type='button';
   manage.onclick=()=>{location.hash=href('upload');$('#publication-id').value=v.id;$('#publication-version').value='';void refreshPublication();};
   d.append(a,info,manage);
   if(state.caps?.features?.['media.publication_deletion_v1']===true){const notice=document.createElement('small');notice.setAttribute('role','status');notice.textContent='Deletion status not checked';const buttons=[['Check deletion status',async()=>state.media.deletion(v.id)],['Export metadata',async()=>state.media.exportPublication(v.id)],['Request deletion',async()=>{if(!confirm('Withdraw this publication immediately and request retirement of its original and derivatives? Immutable chain records and applicable holds remain.'))return null;return state.media.deletion(v.id,v.version,idempotencyKey('publication-delete'));}]];for(const [label,action] of buttons){const button=document.createElement('button');button.type='button';button.textContent=label;button.onclick=async()=>{const epoch=state.authorityEpoch;button.disabled=true;try{requireWallet('library');const result=await action();if(!result||epoch!==state.authorityEpoch||parseRoute(location.hash).name!=='library')return;if(result.schema){downloadMetadata(result,v.id,state.session.wallet);notice.textContent='Metadata exported; no media bytes or secrets.';}else{notice.textContent=deletionText(result,v.id,state.session.wallet);if(label==='Request deletion'){clearPlayback('Publication withdrawn');await loadLibrary();}}}catch(e){if(epoch===state.authorityEpoch)notice.textContent='Request not confirmed: '+(e.message||String(e));}finally{button.disabled=false;}};d.append(button);}d.append(notice);}
   if(v.upload&&/^[0-9a-f]{64}$/.test(v.upload.upload_id)){
    const progress=document.createElement('small');progress.textContent='Upload '+v.upload.state+' · '+v.upload.offset+' / '+v.upload.size_bytes+' bytes';d.append(progress);
    if(v.upload.state==='RECEIVING'){const cancel=document.createElement('button');cancel.type='button';cancel.textContent='Abandon staging';cancel.onclick=async()=>{if(!confirm('Abandon this staged upload?'))return;const epoch=state.authorityEpoch;try{requireWallet('upload');await state.media.abandonUpload(v.upload.upload_id,idempotencyKey('abandon'));if(epoch===state.authorityEpoch)await loadLibrary();}catch(e){if(epoch===state.authorityEpoch){show('#library-error',true);text('#library-error',e.message||String(e));}}};d.append(cancel);}
   }return d;
  }));
  show('#library-empty',state.assets.length===0);show('#library-more',!!state.assetCursor);show('#library-prev',libraryTrail.length>0);text('#library-page-state','Page '+(libraryTrail.length+1)+' · '+state.assets.length+' publications'+(state.assetCursor?' · more available':''));if(append||back)$('#library-page-state').focus();
 }catch(e){if(epoch!==libraryEpoch||authority!==state.authorityEpoch)return;state.assets=[];state.assetCursor='';setChildren('#library-grid',[]);text('#library-page-state','Library unavailable. Refresh to restart from the first page.');show('#library-error',true);text('#library-error',e.message||String(e));}
 finally{if(epoch===libraryEpoch){show('#library-loading',false);$('#refresh-library').disabled=false;}}
}
async function doTransport(retry){
  const epoch=state.authorityEpoch;
  const guard=()=>{if(epoch!==state.authorityEpoch)throw Error('Wallet authority changed');requireWallet('upload');};
  const out=await transferScopedUpload(state.media,retry.payload.payload,retry.payload.file,guard,(v)=>{updateUploadProgress(v);status('#upload-state','Verified staging: '+v.offset+' / '+v.size_bytes+' bytes','pending');});
  guard();updateUploadProgress(out);clearRetry('upload');show('#retry-upload',false);
  $('#publication-id').value=out.asset_id;$('#publication-version').value='';
  status('#upload-state','Canonical Storage custody verified: '+out.asset_id+'. Attach the canonical processing job below.','success');
  void refreshPublication();
}
function setUploadBusy(busy){state.uploadBusy=busy;for(const id of ['#prepare-upload','#retry-upload','#abandon-upload'])$(id).disabled=busy;$('#upload-form').setAttribute('aria-busy',String(busy));}
async function prepareUpload(event){
  event.preventDefault();if(state.uploadBusy)return;const epoch=state.authorityEpoch;setUploadBusy(true);
  try{
    requireWallet('upload');resetUploadProgress();const file=$('#upload-file').files?.[0];const payload=admissionFromForm(new FormData(event.currentTarget),file);
    const retry=rememberRetry('upload',idempotencyKey('upload'),{payload,file});
    show('#retry-upload',true);await doTransport(retry);
  }catch(e){if(epoch===state.authorityEpoch){status('#upload-state','Upload paused safely: '+(e.message||String(e)),'error');show('#retry-upload',!!retryState('upload'));}}
  finally{setUploadBusy(false);}
}
async function retryUpload(){
  if(state.uploadBusy)return;const epoch=state.authorityEpoch;const r=retryState('upload');if(!r)return status('#upload-state','Reselect the same file and canonical placement to recover the durable upload.','error');
  setUploadBusy(true);try{requireWallet('upload');await doTransport(r);}catch(e){if(epoch===state.authorityEpoch)status('#upload-state','Retry paused: '+(e.message||String(e)),'error');}finally{setUploadBusy(false);}
}
async function abandonUpload(){
  if(state.uploadBusy)return;const authority=state.authorityEpoch;const r=retryState('upload');if(!r)return status('#upload-state','No selected upload. Reselect the canonical placement first.','error');
  if(!confirm('Abandon the selected staged upload? Canonical capacity is not cancelled.'))return;
  setUploadBusy(true);try{requireWallet('upload');const epoch=state.authorityEpoch;const v=await state.media.admitUpload(r.payload.payload,idempotencyKey('admit'));
    if(epoch!==state.authorityEpoch)throw Error('Wallet authority changed');
    const out=await state.media.abandonUpload(v.upload_id,idempotencyKey('abandon'));if(epoch!==state.authorityEpoch)throw Error('Wallet authority changed');
    clearRetry('upload');show('#retry-upload',false);resetUploadProgress();status('#upload-state','Staging abandoned ('+out.state+'). Canonical capacity is not cancelled.','success');
  }catch(e){if(authority===state.authorityEpoch)status('#upload-state','Abandon paused: '+(e.message||String(e)),'error');}finally{setUploadBusy(false);}
}
let captureAbort=null,captureStream=null,liveSessions=[],pendingLiveCreate=null,livePoll=null,viewingLive='',viewSequence=0,publicLive=[],publicEpoch=0,liveRefreshEpoch=0,liveBusy=false;
function liveGuard(){
 const w=requireWallet('livestreaming');
 if(!state.media||state.caps?.features?.['media.browser_broadcast_v1']!==true)throw Error('Canonical browser broadcast capability unavailable');
 return w.account.toLowerCase();
}
function stopCapture(){
 captureAbort?.abort();captureAbort=null;
 for(const t of captureStream?.getTracks()||[])t.stop();captureStream=null;
 const p=$('#live-preview');if(p){p.srcObject=null;p.hidden=true;}
}
function showLive(v){
 state.live=v;status('#live-state',v.title+' · '+v.status+' · '+v.sequence+' confirmed clips',v.status==='LIVE'?'success':'pending');
}
async function createLive(event){
 event.preventDefault();
 if(liveBusy)return;
 try{
  const wallet=liveGuard(),epoch=state.authorityEpoch,f=new FormData(event.currentTarget);
  const title=String(f.get('title')).trim(),stream_ref=String(f.get('streamRef')).trim().toLowerCase(),duration_seconds=Number(f.get('maxDuration'));
  const fields={title,stream_ref,duration_seconds};
  if(!pendingLiveCreate||JSON.stringify(fields)!==pendingLiveCreate.fields)pendingLiveCreate={fields:JSON.stringify(fields),payload:{id:crypto.randomUUID(),...fields},key:idempotencyKey('broadcast-create')};
  liveBusy=true;const v=validateBroadcast(await state.media.createBroadcast(pendingLiveCreate.payload,pendingLiveCreate.key),wallet,pendingLiveCreate.payload.id);
  if(epoch!==state.authorityEpoch)throw Error('Wallet authority changed');
  pendingLiveCreate=null;showLive(v);await refreshLive(v.id);
 }catch(e){status('#live-state','Create not confirmed: '+(e.message||String(e)),'error');}
 finally{liveBusy=false;}
}
async function refreshLive(preferred=state.live?.id||$('#live-session').value){
 const ticket=++liveRefreshEpoch;
 try{
  const wallet=liveGuard(),epoch=state.authorityEpoch;
  const page=await state.media.broadcasts();if(epoch!==state.authorityEpoch||ticket!==liveRefreshEpoch)return;
  if(!Array.isArray(page.items)||page.items.length>128)throw Error('Invalid owner session list');
  liveSessions=page.items.map(v=>validateBroadcast(v,wallet));
  setChildren('#live-session',[new Option('Select a session',''),...liveSessions.map(v=>new Option(v.title+' — '+v.status,v.id))]);
  const item=liveSessions.find(v=>v.id===preferred);$('#live-session').value=item?.id||'';
  if(item)showLive(item);else{state.live=null;status('#live-state','Select or create a saved session.');}
 }catch(e){if(ticket===liveRefreshEpoch)status('#live-state','Status unavailable: '+(e.message||String(e)),'error');}
}
async function liveAction(action){
 if(liveBusy)return;
 try{
  const wallet=liveGuard(),id=state.live?.id,epoch=state.authorityEpoch;
  if(!id)throw Error('Create or select a saved session first.');
  const guard=()=>{if(epoch!==state.authorityEpoch||parseRoute(location.hash).name!=='live'||liveGuard()!==wallet||state.live?.id!==id)throw Error('Wallet or session changed');};
  if(action==='stop'){
   stopCapture();liveBusy=true;
   const v=validateBroadcast(await state.media.broadcastAction(id,'stop',{},idempotencyKey('broadcast-stop')),wallet,id);guard();showLive(v);await refreshLive(id);return;
  }
  stopCapture();liveBusy=true;
  const ctl=new AbortController();captureAbort=ctl;const stream=await openCapture($('#live-audio').checked);
  if(ctl.signal.aborted||captureAbort!==ctl){for(const t of stream.getTracks())t.stop();return;}
  try{guard();}catch(e){for(const t of stream.getTracks())t.stop();throw e;}
  captureStream=stream;const preview=$('#live-preview');preview.srcObject=stream;preview.hidden=false;
  // Release the setup lock: the creator can stop while the capture loop runs.
  liveBusy=false;
  void broadcastCapture({client:state.media,id,wallet,stream,signal:ctl.signal,guard,onState:showLive,key:idempotencyKey})
    .catch(e=>{if(!ctl.signal.aborted)status('#live-state','Broadcast interrupted. Reconnect to resume: '+(e.message||String(e)),'error');})
    .finally(()=>{if(captureAbort===ctl)stopCapture();});
 }catch(e){stopCapture();status('#live-state','Broadcast action not confirmed: '+(e.message||String(e)),'error');}
 finally{liveBusy=false;}
}
function clearLiveViewer(){
 publicEpoch++;viewingLive='';viewSequence=0;publicLive=[];
 const p=$('#live-viewer');if(p){p.pause();p.removeAttribute('src');p.load();p.hidden=true;}
 setChildren('#live-view-list',[]);
}
function renderLiveClip(v,force=false){
 const p=$('#live-viewer');
 if(!v||v.status!=='LIVE'){p.pause();p.removeAttribute('src');p.load();p.hidden=true;viewSequence=0;return;}
 if(v.sequence===viewSequence||(!force&&!p.paused&&!p.ended&&p.getAttribute('src')))return;
 if(new URL(state.media.base).origin!==location.origin)throw Error('Untrusted live delivery origin');
 p.hidden=false;p.src=liveClipPath(v);viewSequence=v.sequence;p.load();void p.play().catch(()=>{});
}
async function refreshPublicLive(){
 const ticket=++publicEpoch;
 if(parseRoute(location.hash).name!=='live')return;
 if(!state.media||!feature(state.config,'live_viewing')||state.caps?.features?.['media.browser_broadcast_v1']!==true){clearLiveViewer();text('#live-view-state','Live viewing unavailable until the Media owner is configured.');return;}
 try{
  const page=await state.media.publicBroadcasts();if(ticket!==publicEpoch||parseRoute(location.hash).name!=='live')return;
  if(!Array.isArray(page.items)||page.items.length>4)throw Error('Invalid public broadcast list');
  publicLive=page.items.map(v=>validateBroadcast(v)).filter(v=>v.status==='LIVE'&&v.sequence>0);
  setChildren('#live-view-list',publicLive.map(v=>{
   const b=document.createElement('button');b.type='button';b.className='card';b.textContent=v.title+' · Live';
   b.onclick=()=>{viewingLive=v.id;viewSequence=0;renderLiveClip(v,true);text('#live-view-state','Watching '+v.title);};return b;
  }));
  if(viewingLive){const v=publicLive.find(x=>x.id===viewingLive);if(v)renderLiveClip(v);else{renderLiveClip(null);viewingLive='';text('#live-view-state','Broadcast ended or is temporarily unavailable.');}}
  else text('#live-view-state',publicLive.length?'Select a live broadcast.':'No broadcasts currently live.');
 }catch(e){if(ticket===publicEpoch){clearLiveViewer();text('#live-view-state','Live delivery unavailable.');}}
}
function scheduleLivePoll(){
 clearTimeout(livePoll);livePoll=setTimeout(async()=>{if(parseRoute(location.hash).name==='live'){await refreshPublicLive();scheduleLivePoll();}},2500);
}
function renderPreferredFeed(){const muted=new Set(Array.isArray(savedPreferences.muted_creators)?savedPreferences.muted_creators:[]);const items=state.feed.filter(v=>!muted.has(v.creator_ref||v.owner_ref));renderItems('#feed-grid',items);show('#feed-empty',items.length===0);}
function applyPreferences(p){
 savedPreferences=p;renderPreferredFeed();
 $('#pref-autoplay').checked=p.autoplay===true;$('#pref-reduced').checked=p.reduced_motion===true;
 document.documentElement.classList.toggle('reduce-motion',p.reduced_motion===true);
}
async function loadPreferences(){
 const ticket=++preferencesEpoch,authority=state.authorityEpoch;
 if(!state.dt||!feature(state.config,'preferences')||!state.session?.account&&!state.session?.walletVerified){status('#preferences-state','Sign in or connect a verified Wallet to manage preferences.');return;}
 try{
  const v=await state.dt.preferences();if(ticket!==preferencesEpoch||authority!==state.authorityEpoch)return;
  if(!v.preferences||typeof v.preferences!=='object'||Array.isArray(v.preferences))throw Error('Invalid preferences');
  applyPreferences(v.preferences);status('#preferences-state','Saved preferences loaded.','success');
 }catch(e){if(ticket===preferencesEpoch&&authority===state.authorityEpoch){applyPreferences({});status('#preferences-state','Preferences unavailable; retry.','error');}}
}
async function savePreferences(event){
 event.preventDefault();const ticket=++preferencesEpoch,authority=state.authorityEpoch;
 try{
  if(!feature(state.config,'preferences')||!state.session?.account&&!state.session?.walletVerified||!state.dt)throw Error('Authenticated account or wallet required.');
  const payload={...savedPreferences,autoplay:$('#pref-autoplay').checked,reduced_motion:$('#pref-reduced').checked};
  const v=await state.dt.savePreferences(payload,idempotencyKey('preferences'));
  if(ticket!==preferencesEpoch||authority!==state.authorityEpoch)return;
  applyPreferences(v.preferences);status('#preferences-state','Preferences saved.','success');
 }catch(e){if(ticket===preferencesEpoch)status('#preferences-state',e.message||String(e),'error');}
}
let caseEpoch=0,caseSnapshot=null,reviewEpoch=0,reviewSnapshot=null,reviewCursor='';
function caseTarget(){const id=$('#case-target').value.trim();if(!/^dt-[0-9a-f]{64}$/.test(id))throw Error('Enter the exact publication ID.');return id;}
function renderCases(data,id){
 if(data.asset_id!==id||!Array.isArray(data.events)||!Number.isSafeInteger(data.revision)||typeof data.restricted!=='boolean')throw Error('Case response unavailable');
 caseSnapshot=data;
 setChildren('#case-history',data.events.map(e=>{const d=document.createElement('div');d.className='card';const title=document.createElement('strong'),detail=document.createElement('small');title.textContent=e.action+' · '+e.case_id;detail.textContent=(e.category||'')+' '+(e.reason||'')+' · '+e.created_at;d.append(title,detail);return d;}));
 status('#moderation-state',(data.restricted?'Restricted · ':'')+data.events.length+' case event(s), revision '+data.revision+'.','success');
}
async function refreshCases(){
 const ticket=++caseEpoch,epoch=state.authorityEpoch;caseSnapshot=null;setChildren('#case-history',[]);
 try{requireWallet('moderation');const id=caseTarget();const out=await state.media.cases(id);if(ticket===caseEpoch&&epoch===state.authorityEpoch&&caseTarget()===id&&parseRoute(location.hash).name==='moderation')renderCases(out,id);}
 catch(e){if(ticket===caseEpoch&&epoch===state.authorityEpoch)status('#moderation-state',e.message||String(e),'error');}
}
async function report(event){
 event.preventDefault();const ticket=++caseEpoch,epoch=state.authorityEpoch;
 try{requireWallet('moderation');const id=caseTarget(),f=new FormData(event.currentTarget);
 const payload={id:'report-'+crypto.randomUUID(),action:'REPORT',expected_revision:0,category:String(f.get('category')),reason:String(f.get('reason')).trim(),evidence_sha256:String(f.get('evidenceRef')).trim(),right_id:String(f.get('rightId')).trim()};
 const out=await state.media.caseCommand(id,payload,idempotencyKey('case-report'));
 if(ticket===caseEpoch&&epoch===state.authorityEpoch&&caseTarget()===id){renderCases(out,id);status('#moderation-state','Report recorded. No automatic restriction or transfer. Case '+payload.id,'success');}}
 catch(e){if(ticket===caseEpoch&&epoch===state.authorityEpoch)status('#moderation-state',e.message||String(e),'error');}
}
async function appeal(event){
 event.preventDefault();const ticket=++caseEpoch,epoch=state.authorityEpoch;
 try{requireWallet('moderation');const id=caseTarget(),f=new FormData(event.currentTarget);
 if(!caseSnapshot||caseSnapshot.asset_id!==id)throw Error('Check current case status before appealing.');
 const payload={id:'appeal-'+crypto.randomUUID(),action:'APPEAL',case_id:String(f.get('decisionId')).trim(),expected_revision:caseSnapshot.revision,reason:String(f.get('reason')).trim()};
 const out=await state.media.caseCommand(id,payload,idempotencyKey('case-appeal'));if(ticket===caseEpoch&&epoch===state.authorityEpoch&&caseTarget()===id)renderCases(out,id);}
 catch(e){if(ticket===caseEpoch&&epoch===state.authorityEpoch)status('#moderation-state',e.message||String(e),'error');}
}
function requireModerator(){requireWallet('moderation');if(state.session?.moderator!==true)throw Error('Moderator authorization required');}
async function queueCases(append=false){
 const ticket=++reviewEpoch,epoch=state.authorityEpoch;try{
  requireModerator();if(!append){reviewCursor='';setChildren('#moderator-list',[]);}
  const p=await state.media.moderationQueue(reviewCursor);
  if(ticket!==reviewEpoch||epoch!==state.authorityEpoch||parseRoute(location.hash).name!=='moderation')return;
  const nodes=p.items.map(x=>{const b=document.createElement('button');b.type='button';b.textContent=x.asset_id+(x.restricted?' · restricted':'');b.onclick=()=>{$('#case-target').value=x.asset_id;void reviewCases();};return b;});
  $('#moderator-list').append(...nodes);reviewCursor=p.next_cursor||'';show('#moderator-more',!!reviewCursor);
 }catch(e){if(ticket===reviewEpoch&&epoch===state.authorityEpoch){setChildren('#moderator-list',[]);show('#moderator-more',false);status('#moderation-state',e.message||String(e),'error');}}
}
function renderReview(data,id){if(data.asset_id!==id||!Array.isArray(data.events)||!Number.isSafeInteger(data.revision))throw Error('Invalid review response');reviewSnapshot=data;setChildren('#moderator-history',data.events.map(e=>{const d=document.createElement('div');d.className='card';const title=document.createElement('strong'),detail=document.createElement('small');title.textContent=e.action+' · '+e.case_id;detail.textContent=[e.actor,e.reason,e.evidence_sha256,e.right_id,e.digest].filter(Boolean).join(' · ');d.append(title,detail);return d;}));status('#moderation-state','Review revision '+data.revision+(data.restricted?' · restricted':''),'success');}
async function reviewCases(){
 const ticket=++reviewEpoch,epoch=state.authorityEpoch;reviewSnapshot=null;setChildren('#moderator-history',[]);
 try{requireModerator();const id=caseTarget(),out=await state.media.reviewCase(id);if(ticket===reviewEpoch&&epoch===state.authorityEpoch&&caseTarget()===id)renderReview(out,id);}
 catch(e){if(ticket===reviewEpoch&&epoch===state.authorityEpoch)status('#moderation-state',e.message||String(e),'error');}
}
async function decideCase(event){
 event.preventDefault();const ticket=++reviewEpoch,epoch=state.authorityEpoch;
 try{requireModerator();const id=caseTarget(),f=new FormData(event.currentTarget);if(!reviewSnapshot||reviewSnapshot.asset_id!==id)throw Error('Load current moderator review first.');
 const out=await state.media.reviewCase(id,{id:'decision-'+crypto.randomUUID(),action:String(f.get('action')),case_id:String(f.get('caseId')).trim(),expected_revision:reviewSnapshot.revision,reason:String(f.get('reason')).trim()},idempotencyKey('moderation-decision'));
 if(ticket===reviewEpoch&&epoch===state.authorityEpoch&&caseTarget()===id)renderReview(out,id);
 }catch(e){if(ticket===reviewEpoch&&epoch===state.authorityEpoch){reviewSnapshot=null;setChildren('#moderator-history',[]);status('#moderation-state','Decision not confirmed; reload review. '+(e.message||String(e)),'error');}}
}
$('#moderator-queue').addEventListener('click',()=>queueCases());
$('#moderator-more').addEventListener('click',()=>queueCases(true));
$('#moderator-review').addEventListener('click',reviewCases);
$('#moderator-form').addEventListener('submit',decideCase);
$('#case-refresh').addEventListener('click',refreshCases);
$('#case-target').addEventListener('input',()=>{caseEpoch++;caseSnapshot=null;reviewEpoch++;reviewSnapshot=null;setChildren('#case-history',[]);setChildren('#moderator-history',[]);});
function clearPublicLists(){
 feedEpoch++;searchEpoch++;creatorEpoch++;state.feed=[];state.feedCursor='';nativeSearchItems=[];nativeSearchCursor='';creatorItems=[];creatorCursor='';renderItems('#feed-grid',[]);renderItems('#search-results',[]);renderItems('#creator-items',[]);show('#feed-more',false);show('#search-more',false);show('#creator-more',false);
}
function refreshVisiblePublic(){
 if(document.visibilityState==='hidden'||!state.media)return;
 const r=parseRoute(location.hash);
 if(r.name==='home'){feedEpoch++;state.feed=[];state.feedCursor='';renderItems('#feed-grid',[]);void loadFeed();}
 if(r.name==='search'&&$('#search-query').value.trim())void search(null);
 if(r.name==='creator')void renderCreator(r.param);
}
$('.skip').addEventListener('click',e=>{e.preventDefault();$('#main').focus();});
window.addEventListener('hashchange',()=>{route({focus:true});const r=parseRoute(location.hash);if(r.name==='home'||r.name==='search')refreshVisiblePublic();});
setInterval(refreshVisiblePublic,60000);
document.addEventListener('visibilitychange',()=>{if(document.visibilityState==='hidden'){clearPublicLists();$('#feed-refresh').disabled=false;$('#feed-more').disabled=false;}else{refreshVisiblePublic();const r=parseRoute(location.hash);if(r.name==='watch'&&r.param)void loadAsset(r.param);}});
document.addEventListener('visibilitychange',()=>{if(document.visibilityState==='hidden'){clearSensitive();state.auth?.invalidate();}else if(state.auth){void state.auth.refresh().then(s=>{if(s.walletVerified&&!state.wallet){clearSensitive();state.auth.invalidate();void state.auth.logout().catch(()=>{});}}).catch(()=>{});}});
$('#identity-profile-form').addEventListener('submit',async e=>{e.preventDefault();try{requireWallet();const v=await state.auth.profile($('#identity-profile-id').value.trim().toLowerCase());text('#identity-profile-state','Verified active profile '+v.profileId+' (display only).');}catch{ text('#identity-profile-state','Identity presentation unavailable; wallet-only viewing remains available.');}});
$('#disconnect-wallet').addEventListener('click',()=>{state.wallet=null;clearSensitive();void state.auth?.logout().then(()=>state.auth.refresh()).catch(()=>{});renderRuntime();});
$('#connect-wallet').addEventListener('click',connect);$('#feed-refresh').addEventListener('click',()=>loadFeed());$('#feed-more').addEventListener('click',()=>loadFeed({append:true}));
$('#search-form').addEventListener('submit',e=>search(e));$('#search-more').addEventListener('click',e=>search(e,true));$('#share-media').addEventListener('click',share);$('#creator-subscribe').addEventListener('click',subscribeCreator);
$('#creator-refresh').addEventListener('click',()=>renderCreator(parseRoute(location.hash).param));$('#creator-more').addEventListener('click',()=>renderCreator(parseRoute(location.hash).param,{append:true}));
$('#preferences-refresh').addEventListener('click',loadPreferences);$('#subscriptions-refresh').addEventListener('click',loadSubscriptions);
$('#refresh-library').addEventListener('click',()=>loadLibrary());$('#library-more').addEventListener('click',()=>loadLibrary({append:true}));$('#library-prev').addEventListener('click',()=>loadLibrary({back:true}));
$('#upload-form').addEventListener('submit',prepareUpload);$('#retry-upload').addEventListener('click',retryUpload);$('#abandon-upload').addEventListener('click',abandonUpload);
$('#live-form').addEventListener('submit',createLive);$('#live-refresh').addEventListener('click',()=>refreshLive());$('#live-start').addEventListener('click',()=>liveAction('start'));$('#live-stop').addEventListener('click',()=>liveAction('stop'));
$('#live-session').addEventListener('change',()=>{stopCapture();const item=liveSessions.find(v=>v.id===$('#live-session').value);if(item)showLive(item);else state.live=null;});
$('#live-view-refresh').addEventListener('click',refreshPublicLive);
$('#live-viewer').addEventListener('ended',()=>{const v=publicLive.find(x=>x.id===viewingLive);if(v)renderLiveClip(v,true);});
$('#live-viewer').addEventListener('error',()=>{const p=$('#live-viewer');if(p.getAttribute('src')){p.removeAttribute('src');p.load();text('#live-view-state','Waiting for the next verified clip.');}});
$('#preferences-form').addEventListener('submit',savePreferences);$('#report-form').addEventListener('submit',report);$('#appeal-form').addEventListener('submit',appeal);
$('#publication-form').addEventListener('submit',changePublication);
$('#publication-refresh').addEventListener('click',refreshPublication);
$('#publication-id').addEventListener('input',()=>{$('#publication-version').value='';status('#publication-status','Refresh the current publication revision.');});
$('#playback-refresh').addEventListener('click',()=>{const id=parseRoute(location.hash).param;if(id)void loadAsset(id);});
$('#data-form').addEventListener('submit',e=>{e.preventDefault();void manageData('status');});
$('#data-check').addEventListener('click',e=>{e.preventDefault();void manageData('status');});
$('#data-id').addEventListener('input',()=>{state.dataEpoch++;$('#data-id').removeAttribute('aria-invalid');status('#data-state','Check this publication before requesting deletion.');});
$('#export-data').addEventListener('click',()=>manageData('export'));$('#delete-media').addEventListener('click',()=>manageData('delete'));
$('#caption-file').addEventListener('change',loadLocalCaptions);$('#caption-clear').addEventListener('click',clearLocalCaptions);
$('#player').addEventListener('waiting',()=>{if($('#player').getAttribute('src'))text('#playback-state','Buffering…');});
$('#player').addEventListener('playing',()=>text('#playback-state','Playing'));
$('#player').addEventListener('error',()=>{
  const p=$('#player'),id=state.selected?.id;
  if(!p.getAttribute('src')||!id)return;
  if(state.playbackRecoveries>=2){clearPlayback('Playback unavailable. Refresh to retry.');return;}
  state.playbackRecoveries++;void loadAsset(id,{resume:p.currentTime||0,playing:!p.paused,recovery:true});
});

const captionDefault='Publisher captions are not supplied by the current Media service. You can load a local WebVTT caption file for a playing video; it stays on this device.';
let localCaptionURL=null,captionEpoch=0;
function clearLocalCaptions(){
 captionEpoch++;$('#player')?.querySelectorAll('track').forEach(t=>t.remove());
 if(localCaptionURL){URL.revokeObjectURL(localCaptionURL);localCaptionURL=null;}
 if($('#caption-file'))$('#caption-file').value='';if($('#caption-clear'))$('#caption-clear').disabled=true;
 text('#caption-state',captionDefault);
}
async function loadLocalCaptions(){
 const file=$('#caption-file').files?.[0];clearLocalCaptions();if(!file)return;
 const ticket=captionEpoch,playback=state.playbackEpoch;
 try{
  if(!$('#player').getAttribute('src')||file.size<7||file.size>256*1024||!file.name.toLowerCase().endsWith('.vtt'))throw Error('Select a local WebVTT file of at most 256 KiB for the current video.');
  const raw=await file.text();if(ticket!==captionEpoch||playback!==state.playbackEpoch)return;
  if(!/^(?:\uFEFF)?WEBVTT(?:[ \t][^\r\n]*)?\r?\n/.test(raw))throw Error('Invalid WebVTT header.');
  localCaptionURL=URL.createObjectURL(new Blob([raw],{type:'text/vtt'}));
  const track=document.createElement('track');track.kind='captions';track.label='Local captions';track.src=localCaptionURL;track.default=true;
  track.addEventListener('load',()=>{if(ticket===captionEpoch){track.track.mode='showing';text('#caption-state','Local captions loaded. They have not been verified by the publisher.');}});
  track.addEventListener('error',()=>{if(ticket===captionEpoch){clearLocalCaptions();text('#caption-state','Local captions could not be loaded.');}});
  $('#player').append(track);track.track.mode='showing';$('#caption-clear').disabled=false;text('#caption-state','Loading local captions…');
 }catch(e){if(ticket===captionEpoch)text('#caption-state',e.message||String(e));}
}
function resetUploadProgress(){show('#upload-progress-wrap',false);$('#upload-progress').max=1;$('#upload-progress').value=0;text('#upload-progress-text','');}
function updateUploadProgress(v){
 if(!Number.isSafeInteger(v.offset)||!Number.isSafeInteger(v.size_bytes)||v.size_bytes<=0||v.offset<0||v.offset>v.size_bytes)return;
 show('#upload-progress-wrap',true);$('#upload-progress').max=v.size_bytes;$('#upload-progress').value=v.offset;
 text('#upload-progress-text',Math.floor(v.offset*100/v.size_bytes)+'% · '+v.offset+' / '+v.size_bytes+' bytes confirmed'+(v.state==='STORED'?' · custody confirmed':' · staging/custody pending'));
}
function dataAvailable(){return !!(state.media&&state.session?.walletVerified&&state.caps?.features?.['media.publication_deletion_v1']===true&&feature(state.config,'library'));}
function renderDataControls(){
 const enabled=dataAvailable()&&!state.dataBusy;
 for(const id of ['#data-check','#export-data','#delete-media'])$(id).disabled=!enabled;
}
function resetData(keepRoute=false){
 state.dataEpoch++;const r=parseRoute(location.hash);$('#data-id').removeAttribute('aria-invalid');$('#data-id').value=keepRoute&&r.name==='data'&&/^dt-[0-9a-f]{64}$/.test(r.param)?r.param:'';
 status('#data-state',dataAvailable()?'Enter or check a publication ID.':'Connect a verified wallet and a qualified Media owner to manage data.');renderDataControls();
}
function deletionText(result,id,wallet){
 if(!result||result.asset_id!==id||result.owner_ref!==wallet||result.immutable_records_retained!==true||!['NOT_REQUESTED','RETENTION_PENDING','LEGAL_OR_CASE_HOLD','PENDING_CANONICAL_RETIREMENT','RETIRED'].includes(result.state))throw Error('Invalid owner deletion response');
 return result.state+(result.legal_hold?' · hold active':'')+' · immutable records retained';
}
function downloadMetadata(result,id,wallet){
 if(result?.schema!=='420/media/publication-export/v1'||result.publication?.id!==id||result.publication?.owner_ref!==wallet)throw Error('Invalid owner export response');
 const url=URL.createObjectURL(new Blob([JSON.stringify(result,null,2)],{type:'application/json'}));const link=document.createElement('a');link.href=url;link.download=id+'-metadata.json';link.click();setTimeout(()=>URL.revokeObjectURL(url),1000);
}
async function manageData(action){
 if(state.dataBusy)return;
 const ticket=++state.dataEpoch,authority=state.authorityEpoch,id=$('#data-id').value.trim();
 const current=()=>ticket===state.dataEpoch&&authority===state.authorityEpoch&&parseRoute(location.hash).name==='data'&&$('#data-id').value.trim()===id;
 state.dataBusy=true;renderDataControls();status('#data-state','Checking canonical owner data…');
 try{
  if(!dataAvailable())throw Error('Qualified owner data capability unavailable.');
  const wallet=requireWallet('library').account.toLowerCase();if(!/^dt-[0-9a-f]{64}$/.test(id)){$('#data-id').setAttribute('aria-invalid','true');throw Error('Enter a canonical publication ID.');}$('#data-id').removeAttribute('aria-invalid');
  if(action==='delete'){
   const publication=await state.media.publication(id);if(!current())return;
   if(publication.id!==id||publication.owner_ref!==wallet||!Number.isSafeInteger(publication.version)||publication.version<1)throw Error('Owner publication revision unavailable.');
   if(!confirm('Withdraw this publication immediately and request retirement? Immutable records and applicable holds remain.'))return;
   if(!current())return;
   const result=await state.media.deletion(id,publication.version,idempotencyKey('publication-delete'));if(current())status('#data-state',deletionText(result,id,wallet),'success');
  }else if(action==='export'){
   const result=await state.media.exportPublication(id);if(current()){downloadMetadata(result,id,wallet);status('#data-state','Metadata exported; no media bytes or secrets.','success');}
  }else{
   const result=await state.media.deletion(id);if(current())status('#data-state',deletionText(result,id,wallet),'success');
  }
 }catch(e){if(current())status('#data-state','Request not confirmed: '+(e.message||String(e)),'error');}
 finally{state.dataBusy=false;renderDataControls();}
}

boot();
