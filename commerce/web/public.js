/* global COMMERCE_CONFIG */
import {createCommerceSdk420} from '../../packages/420-sdk/dist/commerce.js';
import {normalizeCart,getPublicProduct,reviewedOrder,receiptLabel,restoreCart,pendingKey} from './public-core.js';
import {WalletSession} from './core/wallet.js';
import {submitReviewedMarketOrder,submitCustomerOrderAction} from './buyer-order.js';
import {payNative420Invoice,reconcileNative420Payment,qualifiedSwapRoute} from './native-pay.js';
const $=id=>document.getElementById(id);
const add=(node,tag,value)=>{const el=document.createElement(tag);el.textContent=String(value??'');node.append(el);return el;};
let sdk=null, wallet=null, lines=[],offset=0,attempts=[],page=[],busy=false,historyOffset=null,cartState=null,storeOffset=0;
const randomId=()=>Array.from(crypto.getRandomValues(new Uint8Array(32)),n=>n.toString(16).padStart(2,'0')).join('');
const chain=COMMERCE_CONFIG?.chainId??'1';
const cartKey=account=>'hsm-r08:cart:'+chain+':'+(account??'anonymous');
const storageRead=key=>{try{return localStorage.getItem(key)}catch{return null}};
const storageWrite=(key,value)=>{if(value===null)localStorage.removeItem(key);else localStorage.setItem(key,value);};
const newCart=()=>({lines:[],clientId:randomId(),prepared:false});
function loadCart(account){cartState=restoreCart(storageRead(cartKey(account)))??newCart();lines=cartState.lines;}
function saveCart(){cartState.lines=lines;storageWrite(cartKey(wallet?.address),JSON.stringify(cartState));}
function active(session){if(!session?.address||session!==wallet)throw Error('Wallet changed');}
function editCart(next){if(busy)throw Error('Wait for current checkout operation');if(cartState.prepared)throw Error('Clear the prepared cart to start a new checkout. Existing orders remain in history.');if(cartState.cartId||cartState.submitted)cartState=newCart();lines=next;saveCart();renderCart();}
loadCart(null);
const origin=location.origin,api=COMMERCE_CONFIG?.apiUrl??origin+'/';
const publicSdk=createCommerceSdk420({baseUrl:api,origin,chainId:chain});sdk=publicSdk;
const message=t=>$('message').textContent=t;
const failure=e=>{$('error').hidden=false;$('error').textContent=e.code??e.message??'Request failed';$('error').focus();};
async function guard(fn){if(busy)return;busy=true;try{if(!navigator.onLine)throw Error('Offline');$('error').hidden=true;await fn();}catch(e){failure(e)}finally{busy=false;$('review').disabled=!wallet||!lines.length||cartState.prepared}}
const setOptions=(id,rows,key,label)=>{const el=document.querySelector('#filters [name="'+id+'"]');if(!el)throw Error('missing_filter_control');for(const row of rows){const option=document.createElement('option');option.value=row[key];option.textContent=String(row[label]);el.append(option)}};
async function stores(append=false){const [s,c]=await Promise.all([publicSdk.storefronts({offset:append?storeOffset:0,limit:20}),append?Promise.resolve({items:[]}):publicSdk.categories()]);if(!append)$('stores').replaceChildren();setOptions('storeId',s.items,'store_id','slug');setOptions('category',c.items,'category_id','slug');storeOffset=s.nextOffset??0;$('stores-more').hidden=s.nextOffset===null;for(const item of s.items){const card=add($('stores'),'article','');add(card,'h3',item.slug);add(card,'p',item.public_description);const button=add(card,'button','View merchant');button.type='button';button.addEventListener('click',()=>guard(async()=>{const merchant=await publicSdk.storefront(item.slug);$('merchant-detail').replaceChildren();add($('merchant-detail'),'h3',merchant.slug);add($('merchant-detail'),'p',merchant.public_description);for(const category of merchant.categories??[]){const menu=add($('merchant-detail'),'button',category.slug);menu.type='button';menu.addEventListener('click',()=>guard(async()=>{document.querySelector('#filters [name=storeId]').value=item.store_id;const select=document.querySelector('#filters [name=category]');if(!Array.from(select.options).some(o=>o.value===category.category_id))setOptions('category',[category],'category_id','slug');select.value=category.category_id;await search()}));}document.querySelector('#filters [name=category]').value='';document.querySelector('#filters [name=storeId]').value=item.store_id;await search()}))}}
const filters=()=>Object.fromEntries(new FormData($('filters')));
async function search(append=false){const f=filters();if(!append)offset=0;const result=await sdk.search({query:f.query,storeId:f.storeId||undefined,category:f.category||undefined,sort:f.sort,offset,limit:20});if(!append){page=[];$('products').replaceChildren()}page.push(...result.items);for(const row of result.items){const p=getPublicProduct(row);if(!p)continue;const card=add($('products'),'article','');add(card,'h3',p.sku);add(card,'p',p.description);add(card,'p',p.price===null?'Price unavailable':p.price+' base units · '+p.asset);add(card,'p',p.canCart?'Canonical reservation required':'Listing unavailable');const detail=add(card,'button','Product details');detail.type='button';detail.addEventListener('click',()=>guard(async()=>{const result=await sdk.product(p.id);const latest=getPublicProduct(result.items[0]);if(!latest)throw Error('Product no longer published');const availability=await publicSdk.availability(p.id).catch(()=>null);message(latest.description+' · '+(latest.price??'Price unavailable')+' · '+(availability?.provenance?.finalized?'Finalized available: '+availability.available+' (not reserved)':'Canonical stock unavailable; retry before checkout'))}));for(const v of row.variants??[]){const variant=add(card,'div','');add(variant,'p',v.sku+' · '+Object.entries(v.options).map(([k,value])=>k+': '+value).join(', ')+' · '+v.listing.unitPrice+' base units');const check=add(variant,'button','Check '+v.sku+' availability');check.type='button';check.addEventListener('click',()=>guard(async()=>{const stock=await publicSdk.availability(p.id,v.variant_id);message('Finalized available: '+stock.available+' (not reserved)')}));const vb=add(variant,'button','Add '+v.sku+' to cart');vb.type='button';vb.addEventListener('click',()=>{try{editCart(normalizeCart(lines,{listingId:v.listingId,revision:v.revision,quantity:Number(lines.find(x=>x.listingId===v.listingId)?.quantity??0)+1,sku:v.sku},p.storeId))}catch(e){failure(e)}});}
const button=add(card,'button','Add to cart');button.type='button';button.disabled=!p.canCart;button.addEventListener('click',()=>{try{editCart(normalizeCart(lines,{listingId:p.listingId,revision:Number(p.revision),quantity:Number(lines.find(x=>x.listingId===p.listingId)?.quantity??0)+1,sku:p.sku},p.storeId))}catch(e){failure(e)}})}
offset=result.nextOffset??offset+result.items.length;$('more').hidden=result.nextOffset===null;$('count').textContent=page.length+' products loaded · '+(result.state==='degraded'?'Indexer degraded; local catalogue only. ':'')+'source is not a live stock guarantee'+(result.externalSearch?' · 420Search: '+result.externalSearch.status:'');message('Results loaded')}
function renderCart(){$('cart').replaceChildren();for(const item of lines){const li=add($('cart'),'li',item.sku+' · '+item.quantity+' · listing '+item.listingId.slice(0,12));const remove=add(li,'button','Remove');remove.type='button';remove.disabled=cartState.prepared;remove.addEventListener('click',()=>{try{editCart(lines.filter(l=>l.listingId!==item.listingId))}catch(e){failure(e)}})}$('review').disabled=!wallet||!lines.length||busy||cartState.prepared;message(lines.length+' cart items (not reserved)'+(cartState.prepared?' · prepared orders in history':''))}
async function connect(){
 const previous=wallet;if(previous)previous.dispose();
 if(!COMMERCE_CONFIG||!window.ethereum)throw Error('Approved Wallet and chain required for checkout');
 const session=new WalletSession(window.ethereum,COMMERCE_CONFIG,{onReset:()=>{if(wallet!==session)return;wallet=null;session.dispose();sdk=publicSdk;attempts=[];historyOffset=null;$('attempts').replaceChildren();$('refresh').disabled=true;$('history-more').hidden=true;$('restore-cart').disabled=true;loadCart(null);renderCart()}});
 wallet=session;await session.connect();active(session);
 const guest=restoreCart(storageRead(cartKey(null)));loadCart(session.address);
 if(!lines.length&&guest?.lines.length){cartState={...newCart(),lines:guest.lines};lines=cartState.lines;saveCart();storageWrite(cartKey(null),null);}
 const signed=createCommerceSdk420({baseUrl:api,origin,chainId:chain,wallet:session.wallet(),host:session.host()});sdk=signed;
 if(cartState.cartId&&!cartState.prepared){try{const recovered=await signed.customerCart(cartState.cartId);active(session);if(recovered.version!==cartState.version)throw Error('Cart changed in another session');cartState.prepared=recovered.prepared;saveCart();}catch(e){active(session);if(e.status===404){cartState={...newCart(),lines};saveCart();}else throw e;}}
 $('restore-cart').disabled=false;renderCart();await history(true);active(session);await refresh();
}
async function history(reset=false){
 const session=wallet,signed=sdk;active(session);
 const result=await signed.customerOrders(reset?0:historyOffset??0,20);active(session);
 if(reset)attempts=[];for(const row of result.items)if(!attempts.includes(row.attemptId))attempts.push(row.attemptId);
 historyOffset=result.nextOffset;$('history-more').hidden=historyOffset===null;$('refresh').disabled=!attempts.length;
}
async function restoreSavedCart(){
 const session=wallet,signed=sdk;active(session);const result=await signed.customerCarts();active(session);
 if(!result.items.length){message('No active saved cart');return;}
 const recovered=result.items[0];if(lines.length&&!window.confirm('Replace the current cart with your latest saved cart? Existing orders are retained.'))return;
 cartState={...newCart(),cartId:recovered.cart_id,version:recovered.version,prepared:recovered.prepared,lines:recovered.lines.map(l=>({...l,storeId:recovered.store_id,sku:l.listingId.slice(0,12)}))};lines=cartState.lines;saveCart();renderCart();
}
async function prepare(){
 const session=wallet,signed=sdk;active(session);if(!lines.length||cartState.prepared)throw Error('Select an unprepared cart');
 const draft=cartState,requested=lines.map(({listingId,revision,quantity})=>({listingId,revision,quantity}));
 // Persist a stable client ID before any network request. Lost responses reuse the same cart and order IDs.
 draft.submitted=true;saveCart();
 const cart=draft.cartId?await signed.customerCart(draft.cartId):await signed.cart({storeId:lines[0].storeId,lines:requested,clientId:draft.clientId});active(session);
 if(draft.cartId&&(cart.version!==draft.version||cart.store_id!==lines[0].storeId||JSON.stringify([...cart.lines].sort((a,b)=>a.listingId.localeCompare(b.listingId)))!==JSON.stringify([...requested].sort((a,b)=>a.listingId.localeCompare(b.listingId)))))throw Error('Cart changed; restore the saved cart before preparing');
 if(cart.prepared){draft.prepared=true;saveCart();renderCart();await history(true);await refresh();return;}
 if(cartState!==draft)throw Error('Cart changed during checkout');draft.cartId=cart.cart_id;draft.version=cart.version;saveCart();
 const result=await signed.prepareCheckout(cart.cart_id,cart.version,draft.clientId);active(session);
 if(cartState!==draft)throw Error('Cart changed during checkout');
 for(const a of result.attempts){reviewedOrder(a,chain);if(!attempts.includes(a.attemptId))attempts.push(a.attemptId);}
 draft.prepared=true;saveCart();renderCart();$('refresh').disabled=false;await refresh();
}
function pending(session,id,action){return pendingKey(chain,session.address,id,action);}
async function sendOnce(session,id,action,send){
 active(session);const key=pending(session,id,action);
 if(storageRead(key)!==null)throw Error('A prior Wallet submission is unresolved. Check its transaction status before retrying.');
 storageWrite(key,JSON.stringify({hash:null}));
 try{
  const result=await send();storageWrite(key,JSON.stringify({hash:result.transactionHash}));active(session);return result;
 }catch(e){if(e?.code===4001||e?.message==='buyer_cancelled')storageWrite(key,null);throw e;}
}
function pendingControl(li,session,id,action){
 const key=pending(session,id,action),raw=storageRead(key);if(raw===null)return false;
 let hash=null;try{hash=JSON.parse(raw).hash}catch{/* malformed journal still locks submission */}
 add(li,'p','Prior '+action+' submission unresolved. '+(hash?'Transaction '+hash:'Check Wallet activity; transaction hash not returned.')+' Do not submit another transaction while pending.');
 const check=add(li,'button','Check pending Wallet submission');check.type='button';check.addEventListener('click',()=>guard(async()=>{
  active(session);
  if(hash){const receipt=await session.provider.request({method:'eth_getTransactionReceipt',params:[hash]});active(session);
   if(receipt?.status==='0x0'){const block=await session.provider.request({method:'eth_getBlockByNumber',params:['finalized',false]});active(session);if(block?.number&&BigInt(receipt.blockNumber)<=BigInt(block.number)){const canonical=await session.provider.request({method:'eth_getBlockByNumber',params:[receipt.blockNumber,false]});active(session);if(canonical?.hash===receipt.blockHash){storageWrite(key,null);await refresh();return;}}}
   message('Transaction not confirmed failed at finality. Refresh order status; no retry authorized.');
  }else if(window.confirm('Only release this lock if Wallet activity confirms no transaction was submitted. Retrying an unresolved transaction can cost fees.')){storageWrite(key,null);await refresh();}
 }));
 return true;
}
async function orderControls(li,session,signed,id,status){
 if(status.state==='ORDER_SIGNATURE_REQUIRED'){
  if(pendingControl(li,session,id,'order'))return;
  const b=add(li,'button','Review and sign Market order');b.type='button';b.addEventListener('click',()=>guard(async()=>{
   active(session);const plan=await signed.resumeCustomerOrder(id);active(session);
   const terms=reviewedOrder(plan,chain);
   if(plan.buyer!==session.address||!window.confirm('MARKET ORDER (not payment)\\nOrder: '+terms.orderId+'\\nListing: '+terms.listingId+'\\nQuantity: '+terms.quantity+'\\nAsset: '+terms.asset+'\\nTotal base units: '+terms.total+'\\nContract: '+terms.target))return;
   const sent=await sendOnce(session,id,'order',()=>submitReviewedMarketOrder(session,plan));b.disabled=true;add(li,'p','Order broadcast '+sent.transactionHash+' · NOT FINALIZED / NOT PAID.');await refresh();
  }));return;
 }
 storageWrite(pending(session,id,'order'),null);
 if(status.state==='MERCHANT_INVOICE_PENDING')add(li,'p','Merchant must publish the exact guarded invoice before payment. Invoice: '+(status.invoiceId??'pending')+'. No payment required yet.');
 if(status.invoiceId)add(li,'p','Invoice '+status.invoiceId+' · '+status.total+' base units · '+status.asset);
 if(status.fulfillmentHash&&!/^0x0{64}$/.test(status.fulfillmentHash))add(li,'p','Fulfilment commitment '+status.fulfillmentHash);
 for(const [action,eligible,label] of [['cancelOrder',['MERCHANT_INVOICE_PENDING','PAYMENT_SIGNATURE_REQUIRED'].includes(status.state),'Review cancellation of unpaid order'],['completeOrder',status.state==='FULFILLED'&&status.paid===true&&status.refundAuthorizedBaseUnits==='0','Review completion of fulfilled order']]){
   if(action==='cancelOrder'&&storageRead(pending(session,id,'payment'))!==null){add(li,'p','Resolve the pending payment before cancelling this order.');continue;}
   if(!eligible){if(['CANCELLED','COMPLETED','REFUNDED'].includes(status.state))storageWrite(pending(session,id,action),null);continue;}
   if(pendingControl(li,session,id,action))continue;
   const b=add(li,'button',label);b.type='button';b.addEventListener('click',()=>guard(async()=>{
     active(session);const plan=await signed.customerOrderAction(id,action);active(session);
     if(!window.confirm('Review '+action+' for '+plan.orderId+' · no payment value · broadcast is not final.'))return;
     const sent=await sendOnce(session,id,action,()=>submitCustomerOrderAction(session,plan));add(li,'p','Broadcast '+sent.transactionHash+' · await finality.');await refresh();
   }));
 }
 if(status.reserved&&['MERCHANT_INVOICE_PENDING','PAYMENT_SIGNATURE_REQUIRED','PAID','FULFILLED'].includes(status.state)){
   const section=add(li,'section','');add(section,'h3','Private delivery details');
   const read=add(section,'button','Load saved delivery');read.type='button';const form=add(section,'form','');
   const field=(label,max)=>{const l=add(form,'label',label),input=document.createElement('input');input.maxLength=max;input.required=true;l.append(input);return input;};
   const address=field('Delivery address',2000),contact=field('Contact',200);add(form,'button','Save encrypted delivery');
   read.addEventListener('click',()=>guard(async()=>{active(session);const result=await signed.delivery(id);active(session);address.value=result.address;contact.value=result.contact;}));
   form.addEventListener('submit',e=>{e.preventDefault();guard(async()=>{active(session);await signed.saveDelivery(id,{address:address.value,contact:contact.value});active(session);address.value='';contact.value='';message('Delivery details saved to protected order storage.');});});
 }
}
const approvePayment=terms=>window.confirm('CANONICAL PAY TRANSACTION\\nAction: '+terms.action+'\\nChain: '+terms.chainId+'\\nPayer: '+terms.payer+'\\nSeller: '+terms.seller+'\\nRecipient: '+terms.recipient+'\\nAmount (native $420 base units): '+terms.amount+'\\nPay target: '+terms.target+'\\nInvoice: '+terms.invoiceId+'\\nPayment ID: '+terms.paymentId+'\\nBroadcast is NOT proof of settlement.');
async function buyerDisputeControls(li,id,status){
 if(!status.orderId||!['PAID','FULFILLED','DISPUTED','REFUND_REPORT_PENDING','REFUNDED','COMPLETED'].includes(status.state))return;
 const current=wallet,signed=sdk;
 const active=()=>{if(!wallet||wallet!==current||!current.address)throw Error('Wallet changed');};
 active();const panel=await signed.buyerDisputeStatus(id);active();
 const d=panel.dispute;
 function field(label){const l=add(li,'label',label),input=document.createElement('input');input.pattern='0x[a-f0-9]{64}';input.required=true;l.append(input);return input;}
 function button(label,fn){const b=add(li,'button',label);b.type='button';b.addEventListener('click',()=>guard(async()=>{active();await fn();}));return b;}
 function value(input){if(!input.checkValidity()||/^0x0{64}$/.test(input.value))throw Error('Valid nonzero commitment required');return input.value;}
 async function send(plan,market=false){active();if(!window.confirm('Review '+plan.intent.method+' for order '+(plan.orderId??status.orderId)+'; no financial transfer. Broadcast is not final.'))return;const r=market?await current.sendMarketDispute(plan):await current.sendArbitrationAction(plan);add(li,'p','Broadcast '+r.transactionHash+' · await finality, then refresh.');}
 if(panel.eligible){const reason=field('Dispute evidence commitment');button('Prepare buyer dispute',async()=>send(await signed.buyerDisputePrepare(id,{disputeHash:value(reason)}),true));}
 if(!d)return;
 add(li,'p',d.state+' · Market dispute '+(d.marketDisputed?'finalized':'not finalized'));
 if(d.arbitrationCase?.ruling)add(li,'p','Ruling '+d.arbitrationCase.ruling.rulingHash+' · '+(d.arbitrationRulingFinalized?'FINALIZED':'NOT FINAL')+' · no financial remedy implied.');
 if(!COMMERCE_CONFIG?.arbitration||!['6','7'].includes(d.marketStatus))return;
 if(d.marketStatus==='6'&&!d.arbitrationCase){
   if(d.requester===current.address){const remedy=field('Requested remedy commitment');button('Prepare independent Arbitration case',async()=>send(await signed.buyerArbitration(id,'prepare',{remedyHash:value(remedy)})));}
   const caseId=field('Finalized Arbitration Case ID');button('Verify and bind case',async()=>{await signed.buyerArbitration(id,'bind',{caseId:value(caseId)});await refresh();});
 }else if(d.marketStatus==='6'&&d.arbitrationCase?.canSubmitEvidence){
   const evidence=field('Evidence commitment');button('Submit Arbitration evidence',async()=>send(await signed.buyerArbitration(id,'evidence',{evidenceHash:value(evidence)})));
 }else if(d.marketStatus==='6'&&d.arbitrationCase?.canAppeal){
   button('Prepare Arbitration appeal',async()=>send(await signed.buyerArbitration(id,'appeal')));
 }
 if(d.marketStatus==='6'&&d.arbitrationCase?.canFinalize)button('Finalize ruling after appeal window',async()=>send(await signed.buyerArbitration(id,'finalize')));
 if(d.arbitrationRulingFinalized){
   if(d.remedy)add(li,'p','Pay remedy '+d.remedy.refundId+' · '+d.remedy.state+' · '+(d.remedy.executed?'Funds returned':'No verified delivery'));
   if(d.marketStatus==='6'||d.remedy){const l=add(li,'label','Ruling-approved refund amount (base units)'),amount=document.createElement('input');amount.pattern='[1-9][0-9]{0,77}';amount.required=true;amount.value=d.remedy?.amount??'';l.append(amount);
     button('Request separately governed refund remedy',async()=>{if(!amount.checkValidity())throw Error('Valid refund amount required');const result=await signed.buyerArbitration(id,'refund',{amount:amount.value});add(li,'p','Pay request '+result.proposal.refundId+' · '+result.proposal.requestState+' · Governance approval required; no funds sent.');});}
 }
}
async function refresh(){
 if(!wallet)throw Error('Wallet required');
 const current=wallet,signed=sdk;
 $('attempts').replaceChildren();
 for(const id of [...attempts]){
   let status;try{status=await signed.checkoutStatus(id);}catch(e){active(current);const li=add($('attempts'),'li','Order '+id+' · status temporarily unavailable');add(li,'p',e.code??'Retry refresh');continue;}
   if(wallet!==current||!current.address)throw Error('Wallet changed');
   const li=add($('attempts'),'li',String(status.orderId??id)+' · '+status.state+' · '+receiptLabel(status));
   if(status.provenance?.finalized) add(li,'p','Canonical finalized source: chain '+status.provenance.chainId+' · block '+status.provenance.blockNumber+' · '+status.provenance.blockHash);
   if(status.paymentId&&status.provenance?.finalized)add(li,'p','Refund authorized: '+status.refundAuthorizedBaseUnits+' · Returned: '+(status.refundedBaseUnits===null?'UNKNOWN':status.refundedBaseUnits)+' base units · '+status.refundDeliveryState);
   if(status.paid===true&&status.provenance?.finalized&&status.paymentId&&status.receiptHash) add(li,'p','Pay payment ID: '+status.paymentId+' · Receipt commitment: '+status.receiptHash+' · Invoice: '+status.invoiceId);
   await orderControls(li,current,signed,id,status);active(current);
   if(status.paymentId&&status.provenance?.finalized)storageWrite(pending(current,id,'payment'),null);
   if(status.paymentAllowed===true&&storageRead(pending(current,id,'cancelOrder'))===null&&!pendingControl(li,current,id,'payment')&&status.asset==='0x0000000000000000000000000000000000000000'&&COMMERCE_CONFIG?.contracts?.PaymentRouter420?.verified){
     const button=add(li,'button','Review and pay native $420 through approved Pay');
     button.type='button';
     button.addEventListener('click',()=>guard(async()=>{
       active(current);const fresh=await signed.checkoutStatus(id);active(current);
       const result=await sendOnce(current,id,'payment',()=>payNative420Invoice(current,fresh,{approve:approvePayment}));
       button.disabled=true;
       add(li,'p','Atomic Pay checkout broadcast '+result.transactionHash+' · NOT FINALIZED / NOT PAID. Refresh after finality.');
     }));
   }
   if(!['PAYMENT_REPORT_PENDING','REFUND_REPORT_PENDING'].includes(status.state))storageWrite(pending(current,id,'reconcile'),null);
   if(status.recoveryIntent&&['PAYMENT_REPORT_PENDING','REFUND_REPORT_PENDING'].includes(status.state)&&!pendingControl(li,current,id,'reconcile')){
     add(li,'p','Canonical Pay checkout found. No second payment is necessary; Market reconciliation is pending.');
     const recover=add(li,'button','Review and reconcile Market payment (no payment value)');
     recover.type='button';
     recover.addEventListener('click',()=>guard(async()=>{
       active(current);const fresh=await signed.checkoutStatus(id);active(current);
       const result=await sendOnce(current,id,'reconcile',()=>reconcileNative420Payment(current,fresh,{approve:approvePayment}));
       recover.disabled=true;
       add(li,'p','Market reconciliation broadcast '+result.transactionHash+' · refresh after finality.');
     }));
   }
   await buyerDisputeControls(li,id,status);
   if(status.admissionStatus==='BLOCKED_BY_ADMISSION')add(li,'p','Payment disabled: current Commerce admission is unavailable or denied. Existing cancellation and remedies remain available.');
   const swap=qualifiedSwapRoute();
   if(!swap.available&&status.paymentAllowed===true)add(li,'p','Swap route unavailable: '+swap.reason);
 }
 message('Chain-backed order/payment status refreshed. Only verified finalized Pay and Market state can show paid.');
}
$('stores-more').addEventListener('click',()=>guard(()=>stores(true)));$('restore-cart').addEventListener('click',()=>guard(restoreSavedCart));$('filters').addEventListener('submit',e=>{e.preventDefault();guard(()=>search())});$('more').addEventListener('click',()=>guard(()=>search(true)));$('clear').addEventListener('click',()=>{if(busy)return;cartState=newCart();lines=cartState.lines;saveCart();renderCart()});$('connect').addEventListener('click',()=>guard(connect));$('review').addEventListener('click',()=>guard(prepare));$('refresh').addEventListener('click',()=>guard(async()=>{await history(true);await refresh()}));$('history-more').addEventListener('click',()=>guard(async()=>{await history();await refresh()}));window.addEventListener('online',()=>message('Network restored. Refresh order history before retrying checkout.'));renderCart();guard(async()=>{await stores();await search()});
