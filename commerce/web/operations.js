/* global COMMERCE_CONFIG */
import {createCommerceSdk420} from '../../packages/420-sdk/dist/commerce.js';
import {WalletSession} from './core/wallet.js';
import {submitMerchantRefund} from './merchant-refund.js';
import {reconcileNative420Payment} from './native-pay.js';
import {receiptLabel} from './public-core.js';
import {submitMerchantOrderAction} from './merchant-order.js';
const confirmRefund=terms=>window.confirm('Review canonical Pay action: '+JSON.stringify(terms)+' — broadcast is not finalized delivery.');
const $=id=>document.getElementById(id),add=(node,tag,text)=>{const element=document.createElement(tag);element.textContent=String(text??'');node.append(element);return element;};
let session=null,sdk=null,store=null,busy=false,epoch=0,notificationCursor=null,orderOffset=0,nextOrderOffset=null,orderSnapshot=null;
const status=text=>$('status').textContent=text;
const fail=e=>{$('error').hidden=false;$('error').textContent=e.code??e.message??'Unavailable';$('error').focus();};
const clean=()=>{epoch++;const previous=session;session=null;if(previous)previous.dispose();sdk=null;store=null;orderOffset=0;nextOrderOffset=null;orderSnapshot=null;$('orders-prev').disabled=true;$('orders-next').disabled=true;$('orders').replaceChildren();$('assets').replaceChildren();$('integrations').replaceChildren();$('refunds').replaceChildren();$('disputes').replaceChildren();$('notifications').replaceChildren();notificationCursor=null;$('notifySave').disabled=true;$('notifyMore').disabled=true;$('notifyMore').hidden=true;$('notifyOptIn').checked=false;$('notifyExternal').checked=false;$('notifyExternal').disabled=true;$('notifyDeliveryStatus').textContent='External delivery unavailable.';$('summary').textContent='No merchant selected.';$('analytics').textContent='No verified data.';$('refresh').disabled=true;status('Wallet disconnected; merchant data cleared.');};
async function action(fn){if(busy)return;busy=true;$('error').hidden=true;try{if(!navigator.onLine)throw Error('Offline');await fn();}catch(e){fail(e);}finally{busy=false}}
function refundControls(li,proposal,id,attemptId,request){
 const merchant=proposal?.merchantIntent;
 if(proposal?.governanceIntents&&Object.keys(proposal.governanceIntents).length){
   add(li,'p','Governance handoff — payment-level authorization is not approval of this individual request. Independent Pay governance must verify and execute each applicable action.');
   const details=add(li,'details','');add(details,'summary','Review governance transaction proposals (not submitted)');add(details,'pre',JSON.stringify(proposal.governanceIntents,null,2));
 }
 if(!merchant||!session?.config.contracts.RefundManager420)return;
 const send=async allowanceOnly=>{
   if(!session||!sdk||id!==store)throw Error('Wallet or store changed');
   const fresh=await sdk.merchantRemedy(id,attemptId,'refund',request);
   if(fresh.proposal.refundId!==proposal.refundId)throw Error('Refund request changed');
   const receipt=await submitMerchantRefund(session,fresh.proposal,{approve:confirmRefund,allowanceOnly});
   add(li,'p',receipt.state+' · '+receipt.transactionHash+' · Refresh after finality; no returned funds claimed.');
 };
 if(proposal.settlementAsset!=='0x'+'0'.repeat(40)){
   const allowance=add(li,'button','Review exact token allowance');allowance.type='button';allowance.addEventListener('click',()=>action(()=>send(true)));
 }
 const pay=add(li,'button','Review and fund refund via Wallet');pay.type='button';pay.addEventListener('click',()=>action(()=>send(false)));
}
function merchantControls(li,item,id,current,signed,connected){
 const active=()=>{if(epoch!==current||store!==id||session!==connected||!connected.address)throw Error('Wallet or merchant store changed');};
 const pendingKey=action=>'hsm-r09:merchant:'+connected.config.chainId+':'+connected.address+':'+item.orderId+':'+action;
 const make=(label,actionName,request)=>{
   const key=pendingKey(actionName),raw=localStorage.getItem(key);
   if(raw!==null){
     add(li,'p','Prior '+actionName+' submission unresolved. '+raw+' · Refresh finalized state before retrying.');
     const recover=add(li,'button','Check pending '+actionName);recover.type='button';recover.addEventListener('click',()=>action(async()=>{
       active();let hash;try{hash=JSON.parse(raw).hash;}catch{/* keep unresolved */}
       if(!hash){if(window.confirm('Release only if Wallet activity confirms no transaction was submitted.')){localStorage.removeItem(key);await load();}return;}
       const receipt=await connected.provider.request({method:'eth_getTransactionReceipt',params:[hash]});active();
       if(receipt?.status==='0x0'){const finalized=await connected.provider.request({method:'eth_getBlockByNumber',params:['finalized',false]});active();if(finalized?.number&&BigInt(receipt.blockNumber)<=BigInt(finalized.number)){const block=await connected.provider.request({method:'eth_getBlockByNumber',params:[receipt.blockNumber,false]});active();if(block?.hash===receipt.blockHash){localStorage.removeItem(key);await load();return;}}}
       status('Prior transaction is not confirmed failed at finality.');
     }));return;
   }
   const b=add(li,'button',label);b.type='button';b.addEventListener('click',()=>action(async()=>{
     active();const input=request();const plan=await signed.merchantOrderAction(id,item.attempt_id,input);active();
     if(localStorage.getItem(key)!==null)throw Error('Prior submission unresolved');
     let approved=false;
     try{
       const receipt=await submitMerchantOrderAction(connected,plan,{...item,...input},{approve:terms=>{
         active();if(!window.confirm('Review canonical '+terms.action+': '+JSON.stringify(terms)+' · zero value; broadcast is not final.'))return false;
         localStorage.setItem(key,JSON.stringify({hash:null}));approved=true;return true;
       }});
       localStorage.setItem(key,JSON.stringify({hash:receipt.transactionHash}));active();add(li,'p',receipt.state+' · '+receipt.transactionHash+' · Refresh after finality.');b.disabled=true;
     }catch(e){if(approved&&e?.code===4001)localStorage.removeItem(key);throw e;}
   }));
 };
 const seller=item.seller===connected.address;
 if(item.state!=='MERCHANT_INVOICE_PENDING')localStorage.removeItem(pendingKey('createMerchantInvoice'));
 if(['CANCELLED','PAID','FULFILLED','COMPLETED','DISPUTED','REFUNDED'].includes(item.state))localStorage.removeItem(pendingKey('cancelOrder'));
 if(['FULFILLED','COMPLETED','REFUNDED','DISPUTED'].includes(item.state))localStorage.removeItem(pendingKey('recordFulfillment'));
 if(seller&&item.state==='MERCHANT_INVOICE_PENDING'&&item.asset==='0x'+'0'.repeat(40)&&connected.config.nativePayment?.approved){
   const fields=add(li,'div','');const label=add(fields,'label','Invoice validity (hours)'),hours=document.createElement('input');hours.type='number';hours.min='1';hours.max='168';hours.step='1';hours.value='24';label.append(hours);
   const refundLabel=add(fields,'label','Refund window after expiry (days)'),days=document.createElement('input');days.type='number';days.min='0';days.max='90';days.step='1';days.value='30';refundLabel.append(days);
   make('Review and issue guarded Pay invoice','createMerchantInvoice',()=>{if(!hours.checkValidity()||!days.checkValidity()||hours.value===''||days.value==='')throw Error('Valid invoice and refund windows required');return {action:'createMerchantInvoice',expiresInSeconds:Number(hours.value)*3600,refundWindowSeconds:Number(days.value)*86400};});
 }
 if(seller&&['MERCHANT_INVOICE_PENDING','PAYMENT_SIGNATURE_REQUIRED'].includes(item.state))make('Review cancellation of unpaid order','cancelOrder',()=>({action:'cancelOrder'}));
 if(seller&&item.state==='PAID'&&item.paid===true&&item.refundAuthorizedBaseUnits==='0'){
   const label=add(li,'label','Fulfilment commitment (0x + 64 lowercase hex)'),input=document.createElement('input');input.required=true;input.pattern='0x[a-f0-9]{64}';label.append(input);
   make('Review and record fulfilment','recordFulfillment',()=>{if(!input.checkValidity()||/^0x0{64}$/.test(input.value))throw Error('Valid nonzero fulfilment commitment required');return {action:'recordFulfillment',fulfillmentHash:input.value};});
 }
 if(item.reserved||item.state==='COMPLETED'){
   const detail=add(li,'div',''),b=add(detail,'button','View private delivery details');b.type='button';const result=add(detail,'div','');b.addEventListener('click',()=>action(async()=>{active();const delivery=await signed.merchantOrderDelivery(id,item.attempt_id);active();result.replaceChildren();add(result,'p','Delivery address: '+delivery.address);add(result,'p','Contact: '+delivery.contact);}));
   const hide=add(detail,'button','Hide delivery details');hide.type='button';hide.addEventListener('click',()=>result.replaceChildren());
 }
}
async function load({reusePage=false}={}){
 if(!reusePage){orderOffset=0;orderSnapshot=null;}
 if(!sdk||!store)throw Error('Connect Wallet and select a store');
 const current=epoch,id=store,signed=sdk,connected=session;
 const orders=await signed.merchantOperations(id,orderOffset,25,orderSnapshot??undefined);
 if(epoch!==current||store!==id||session!==connected)throw Error('Wallet changed');
 const [analytics,integrations,refunds,disputes,preferences,notifications]=await Promise.all([signed.merchantAnalytics(id,orderOffset,25,orders.snapshot),signed.merchantIntegrations(id),signed.merchantRefunds(id),signed.merchantDisputes(id),signed.merchantNotificationPreferences(id),signed.merchantNotifications(id)]);
 if(analytics.snapshot!==orders.snapshot)throw Error('Merchant snapshot changed; refresh from first page');
 if(current!==epoch||id!==store||session!==connected)throw Error('Wallet identity changed');orderSnapshot=orders.snapshot;
 $('orders').replaceChildren();$('assets').replaceChildren();$('integrations').replaceChildren();$('refunds').replaceChildren();
 nextOrderOffset=orders.nextOffset;$('orders-prev').disabled=orderOffset===0;$('orders-next').disabled=nextOrderOffset===null;
 $('summary').textContent=orders.totalCount+' order attempts · '+orders.items.length+' shown · offset '+orderOffset+' · chain '+orders.provenance.chainId+' · finalized block '+orders.provenance.blockNumber;
 for(const item of orders.items){
  const li=add($('orders'),'li','Order '+item.orderId+' · '+item.state+' · amount '+item.total+' base units in '+item.asset+' · '+receiptLabel(item));
  merchantControls(li,item,id,current,signed,connected);
  if(item.receiptHash&&item.paymentId)add(li,'p','Final Pay receipt commitment: '+item.receiptHash+' · Payment: '+item.paymentId);
  if(item.paymentId)add(li,'p','Gross including tips: '+item.grossPaidBaseUnits+' · Authorized refund: '+item.refundAuthorizedBaseUnits+' · Delivered refund: '+(item.refundedBaseUnits===null?'UNKNOWN':item.refundedBaseUnits)+' · '+item.refundDeliveryState);
  if(item.recoveryIntent){const recover=add(li,'button','Reconcile Market state (zero value)');recover.type='button';recover.addEventListener('click',()=>action(async()=>{const fresh=await sdk.checkoutStatus(item.attempt_id);const sent=await reconcileNative420Payment(session,fresh,{approve:confirmRefund});add(li,'p',sent.state+' · '+sent.transactionHash); }));}
  if(['PAID','FULFILLED','DISPUTED','COMPLETED','PAYMENT_REPORT_PENDING'].includes(item.state)){
   for(const kind of ['refund','dispute']){
    if(kind==='refund'&&(!item.paymentId||BigInt(item.refundRemainingBaseUnits??'0')===0n))continue;
    if(kind==='dispute'&&!['PAID','FULFILLED'].includes(item.state))continue;
    let inputs;
    if(kind==='refund'){
      const form=add(li,'div','');
      const amountLabel=add(form,'label','Refund amount (asset base units)');
      const amount=document.createElement('input');amount.type='text';amount.required=true;amount.pattern='[1-9][0-9]*';amount.value=String(item.refundRemainingBaseUnits);amountLabel.append(amount);
      const reasonLabel=add(form,'label','Reason commitment (0x + 64 hex)');
      const reason=document.createElement('input');reason.type='text';reason.required=true;reason.pattern='0x[a-f0-9]{64}';reason.placeholder='0x…';reasonLabel.append(reason);
      inputs={amount,reason};
    }
    if(kind==='dispute') {const label=add(li,'label','Dispute evidence commitment (0x + 64 lowercase hex)');const reason=document.createElement('input');reason.type='text';reason.required=true;reason.pattern='0x[a-f0-9]{64}';reason.placeholder='0x…';label.append(reason);inputs={reason};}
    const button=add(li,'button','Prepare '+kind+' handoff');button.type='button';
    button.addEventListener('click',()=>action(async()=>{
     if(inputs&&(!inputs.reason.checkValidity()||(kind==='refund'&&!inputs.amount.checkValidity())))throw Error('Valid dispute or refund commitment required');
     const request=kind==='refund'?{amount:inputs.amount.value,reasonHash:inputs.reason.value}:{disputeHash:inputs.reason.value};
     const result=await sdk.merchantRemedy(id,item.attempt_id,kind,request);
     add(li,'p',result.authority+': '+result.status+' · No transaction executed.');
     if(kind==='refund')refundControls(li,result.proposal,id,item.attempt_id,request);
     if(kind==='dispute'&&result.proposal?.intent){
       const submit=add(li,'button','Submit canonical Market dispute via Wallet');submit.type='button';
       submit.addEventListener('click',()=>action(async()=>{
         if(!session||!sdk||id!==store)throw Error('Wallet or merchant store changed');
         const receipt=await session.sendMarketDispute(result.proposal);
         add(li,'p','Market transaction broadcast: '+receipt.transactionHash+'. Await finalized Market proof; not an Arbitration case or ruling.');
         await load();
       }));
       add(li,'p','Review the dispute evidence commitment, then explicitly submit through your verified Wallet. No transaction executed yet.');
     }
    }));
   }
  }
 }
 for(const dispute of disputes.items){
  const li=add($('disputes'),'li',dispute.orderId+' · '+dispute.state+(dispute.arbitrationCase?' · Case '+dispute.arbitrationCase.caseId:''));
  if(dispute.arbitrationCase?.ruling){
    const ruling=dispute.arbitrationCase.ruling;
    add(li,'p','Ruling commitment: '+ruling.rulingHash+' · '+(ruling.finalized?'FINALIZED':'APPEAL WINDOW / NOT FINAL')+' · Ruling alone does not execute a remedy.');
  }
  if(!COMMERCE_CONFIG?.arbitration){add(li,'p','Arbitration service not approved in deployment manifest. No case or ruling is implied.');continue;}
  if(dispute.marketDisputed&&dispute.marketStatus==='6'&&!dispute.arbitrationCase){
    const remedyLabel=add(li,'label','Requested remedy commitment (0x + 64 lowercase hex)');
    const remedy=document.createElement('input');remedy.pattern='0x[a-f0-9]{64}';remedy.required=true;remedyLabel.append(remedy);
    const prepare=add(li,'button','Prepare independent Arbitration case');prepare.type='button';prepare.disabled=dispute.requester!==session.address;
    prepare.addEventListener('click',()=>action(async()=>{
      if(!remedy.checkValidity())throw Error('Valid requested remedy commitment required');
      const plan=await sdk.arbitrationPrepare(id,dispute.attemptId,{remedyHash:remedy.value});
      const send=add(li,'button','Open case using verified Wallet');send.type='button';
      send.addEventListener('click',()=>action(async()=>{
        const receipt=await session.sendArbitrationAction(plan);
        add(li,'p','Arbitration transaction broadcast: '+receipt.transactionHash+' · Not finalized. Retrieve the finalized CaseOpened case ID before binding.');
      }));
      add(li,'p','Policy checked at finalized block. A separate Wallet confirmation is required to open a case; Commerce cannot adjudicate.');
    }));
    const caseLabel=add(li,'label','Finalized Arbitration Case ID (0x + 64 lowercase hex)');
    const caseInput=document.createElement('input');caseInput.pattern='0x[a-f0-9]{64}';caseInput.required=true;caseLabel.append(caseInput);
    const bind=add(li,'button','Verify and bind finalized Arbitration case');bind.type='button';
    bind.addEventListener('click',()=>action(async()=>{
      if(!caseInput.checkValidity())throw Error('Valid finalized case ID required');
      await sdk.arbitrationBind(id,dispute.attemptId,{caseId:caseInput.value});
      await load();
    }));
  }
  if(dispute.marketStatus==='6'&&dispute.arbitrationCase?.canSubmitEvidence){
    const evidenceLabel=add(li,'label','Evidence commitment (0x + 64 lowercase hex)');
    const evidence=document.createElement('input');evidence.required=true;evidence.pattern='0x[a-f0-9]{64}';evidenceLabel.append(evidence);
    const submit=add(li,'button','Prepare evidence submission');submit.type='button';
    submit.addEventListener('click',()=>action(async()=>{
      if(!evidence.checkValidity())throw Error('Valid evidence commitment required');
      const plan=await sdk.arbitrationEvidence(id,dispute.attemptId,{evidenceHash:evidence.value});
      const send=add(li,'button','Submit evidence with verified Wallet');send.type='button';
      send.addEventListener('click',()=>action(async()=>{
        const receipt=await session.sendArbitrationAction(plan);
        add(li,'p','Evidence broadcast '+receipt.transactionHash+' · finality pending.');
      }));
    }));
  }
  if(dispute.marketStatus==='6'&&dispute.arbitrationCase?.canAppeal){
    const appeal=add(li,'button','Prepare bounded Arbitration appeal');appeal.type='button';
    appeal.addEventListener('click',()=>action(async()=>{
      const plan=await sdk.arbitrationAppeal(id,dispute.attemptId);
      const send=add(li,'button','Submit appeal with verified Wallet');send.type='button';
      send.addEventListener('click',()=>action(async()=>{
        const receipt=await session.sendArbitrationAction(plan);
        add(li,'p','Appeal broadcast '+receipt.transactionHash+' · await canonical round update.');
      }));
    }));
  }
  if(dispute.marketStatus==='6'&&dispute.arbitrationCase?.canFinalize){
    const finalize=add(li,'button','Finalize ruling after appeal window');finalize.type='button';
    finalize.addEventListener('click',()=>action(async()=>{const plan=await sdk.arbitrationFinalize(id,dispute.attemptId);const receipt=await session.sendArbitrationAction(plan);add(li,'p','Finalization broadcast '+receipt.transactionHash+' · await finalized proof.');}));
  }
  if(dispute.arbitrationRulingFinalized){
    if(dispute.remedy)add(li,'p','Pay remedy '+dispute.remedy.refundId+' · '+dispute.remedy.state+' · '+(dispute.remedy.executed?'Funds returned':'No verified delivery'));
    if(dispute.marketStatus==='6'||dispute.remedy){
      const label=add(li,'label','Ruling-approved refund amount (base units)'),amount=document.createElement('input');amount.required=true;amount.pattern='[1-9][0-9]{0,77}';amount.value=dispute.remedy?.amount??'';label.append(amount);
      const request=add(li,'button','Request separately governed refund remedy');request.type='button';request.addEventListener('click',()=>action(async()=>{if(!amount.checkValidity())throw Error('Valid refund amount required');const r=await sdk.arbitrationRefund(id,dispute.attemptId,{amount:amount.value});add(li,'p','Pay request '+r.proposal.refundId+' · '+r.proposal.requestState+' · Independent governance approval required. No funds sent.');}));
    }
  }
 }
 $('notifyOptIn').checked=preferences.enabled===true;$('notifyExternal').checked=preferences.externalEnabled===true;$('notifyExternal').disabled=!(preferences.channels??[]).includes('external');$('notifyDeliveryStatus').textContent='External delivery: '+preferences.externalDelivery;$('notifySave').disabled=false;
 $('notifications').replaceChildren();notificationCursor=notifications.nextCursor;
 for(const n of notifications.items){
  const li=add($('notifications'),'li',n.eventName+' · Order '+n.orderId+' · finalized block '+n.blockNumber+(n.read?' · Read':' · Unread'));
  add(li,'small','Transaction '+n.transactionHash+' · '+n.blockHash+' · noncanonical alert');
  const button=add(li,'button',n.read?'Mark unread':'Mark read');button.type='button';
  button.addEventListener('click',()=>action(async()=>{await sdk.markMerchantNotification(id,n.id,!n.read);await load();}));
  if(preferences.externalEnabled===true){const deliver=add(li,'button','Queue external operational alert');deliver.type='button';deliver.addEventListener('click',()=>action(async()=>{if(epoch!==current||store!==id||session!==connected)throw Error('Wallet changed');const receipt=await signed.deliverMerchantNotification(id,n.id);if(epoch!==current||store!==id||session!==connected)throw Error('Wallet changed');add(li,'p','420Notifications receipt: '+receipt.status+' · provider outcome only, no transaction authority');deliver.disabled=true;}));}
 }
 $('notifyMore').hidden=!notificationCursor;$('notifyMore').disabled=!notificationCursor;
 for(const refund of refunds.items){
   const li=add($('refunds'),'li',refund.refundId+' · '+refund.amount+' base units '+refund.asset+' · '+refund.state);
   add(li,'p',refund.fundsReturned?'FUNDS RETURNED — exact finalized Pay payout verified':'No verified transfer for this request. Payment-level authorized: '+refund.refundAuthorizedBaseUnits+' · Delivered: '+(refund.refundedBaseUnits===null?'UNKNOWN':refund.refundedBaseUnits)+' · Escrow: '+(refund.escrowBaseUnits===null?'UNKNOWN':refund.escrowBaseUnits));
   if(!refund.fundsReturned&&!refund.requestRecordExists&&!refund.arbitrationCaseId){
     const review=add(li,'button','Refresh existing refund handoff');review.type='button';
     review.addEventListener('click',()=>action(async()=>{const request={amount:refund.amount,reasonHash:refund.reasonHash};const result=await sdk.merchantRemedy(id,refund.attemptId,'refund',request);if(result.proposal.refundId!==refund.refundId)throw Error('Refund identity changed');refundControls(li,result.proposal,id,refund.attemptId,request);review.disabled=true;}));
   }
 }
 if(refunds.partial)add($('refunds'),'li','Latest 50 refund requests shown; this is not a complete historical refund ledger.');
 $('analytics').textContent='Finalized merchant analytics page ('+analytics.offset+'–'+(analytics.offset+analytics.totals.orders)+' of '+analytics.totalCount+' checkout attempts; not all-time revenue when partial). '+JSON.stringify(analytics.totals)+' · partial='+analytics.partial;
 for(const [asset,amounts] of Object.entries(analytics.assetAccounting??{}))add($('assets'),'li',asset+' · '+JSON.stringify(amounts));
 for(const [name,value] of Object.entries(integrations))if(value&&typeof value==='object'&&'status' in value)add($('integrations'),'li',name+': '+value.status+' · '+(value.authority??'noncanonical presentation')+(value.externalDelivery?' · external delivery: '+value.externalDelivery:'')+(value.external?' · external: '+value.external.status:''));
 for(const [name,value] of Object.entries(integrations.optionalCapabilities??{}))add($('integrations'),'li',name+': '+value.status);
 $('refresh').disabled=false;status('Verified finalized merchant operations loaded. No settlement, refund or dispute was executed.');
}
$('notifyOptIn').addEventListener('change',()=>{if(!$('notifyOptIn').checked)$('notifyExternal').checked=false;});
$('notifySave').addEventListener('click',()=>action(async()=>{if(!sdk||!store)throw Error('Connect merchant Wallet first');await sdk.setMerchantNotificationPreferences(store,$('notifyOptIn').checked,$('notifyOptIn').checked&&$('notifyExternal').checked&&!$('notifyExternal').disabled);await load();}));
$('notifyMore').addEventListener('click',()=>action(async()=>{if(!sdk||!store||!notificationCursor)throw Error('No older alerts');const current=store,epochBefore=epoch;const result=await sdk.merchantNotifications(store,25,notificationCursor);if(current!==store||epochBefore!==epoch)throw Error('Wallet changed');for(const n of result.items)add($('notifications'),'li',n.eventName+' · Order '+n.orderId+' · finalized block '+n.blockNumber+(n.read?' · Read':' · Unread'));notificationCursor=result.nextCursor;$('notifyMore').hidden=!notificationCursor;$('notifyMore').disabled=!notificationCursor;}));
$('connect').addEventListener('click',()=>action(async()=>{
 if(!COMMERCE_CONFIG||!window.ethereum)throw Error('Approved Wallet and manifest required');
 clean();const connected=new WalletSession(window.ethereum,COMMERCE_CONFIG,{onReset:()=>{if(session===connected)clean()}});session=connected;await connected.connect();if(session!==connected||!connected.address)throw Error('Wallet changed');
 sdk=createCommerceSdk420({baseUrl:COMMERCE_CONFIG.apiUrl,origin:location.origin,chainId:COMMERCE_CONFIG.chainId,wallet:session.wallet(),host:session.host()});
 status('Verified Wallet connected. Enter your authorized store ID.');
}));
$('open').addEventListener('submit',event=>{event.preventDefault();action(async()=>{
 if(!session||!sdk)throw Error('Connect Wallet first');
 store=new FormData($('open')).get('storeId');orderOffset=0;orderSnapshot=null;await load();
});});
$('refresh').addEventListener('click',()=>action(async()=>{orderOffset=0;orderSnapshot=null;await load();}));
$('orders-prev').addEventListener('click',()=>action(async()=>{orderOffset=Math.max(0,orderOffset-25);await load({reusePage:true});}));
$('orders-next').addEventListener('click',()=>action(async()=>{if(nextOrderOffset===null)return;orderOffset=nextOrderOffset;await load({reusePage:true});}));
