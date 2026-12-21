// No server signing key, delegated broadcast or raw private key. 420 Wallet's
// own origin-scoped provider performs independent review and submission.
const fail=x=>{throw Error(x)};
const addr=x=>typeof x==='string'&&/^0x[0-9a-f]{40}$/.test(x)&&!/^0x0+$/.test(x);
const hash=x=>typeof x==='string'&&/^0x[0-9a-f]{64}$/.test(x)&&!/^0x0+$/.test(x);
const id=x=>typeof x==='string'&&/^[A-Za-z0-9_-]{1,128}$/.test(x);
const num=x=>typeof x==='string'&&/^(0|[1-9][0-9]{0,77})$/.test(x)&&BigInt(x)<1n<<256n;
const canonical=x=>x===null||typeof x!=='object'?JSON.stringify(x):Array.isArray(x)?'['+x.map(canonical).join(',')+']':'{'+Object.keys(x).sort().map(k=>JSON.stringify(k)+':'+canonical(x[k])).join(',')+'}';
const sha=async x=>Array.from(new Uint8Array(await crypto.subtle.digest('SHA-256',new TextEncoder().encode(canonical(x)))),v=>v.toString(16).padStart(2,'0')).join('');
export function find420Wallet(win=globalThis.window){
 let provider=win?.ethereum?.is420Wallet===true?win.ethereum:null;
 if(!win)return null;
 const listener=e=>{if(e.detail?.info?.rdns==='integrated.420.wallet'&&e.detail.provider?.is420Wallet===true)provider=e.detail.provider};
 win.addEventListener('eip6963:announceProvider',listener);win.dispatchEvent(new Event('eip6963:requestProvider'));win.removeEventListener('eip6963:announceProvider',listener);return provider;
}
export async function reviewPreparedPayment(response,tripId,session,now=Math.floor(Date.now()/1000)){
 if(response?.status!=='PREPARED'||!id(response.intentId)||typeof response.intentHash!=='string')fail('PAYMENT_PREPARATION_UNAVAILABLE');
 const {status,intentHash,...i}=response;
 if(i.tripId!==tripId||i.riderId!==session.subject||i.accountId!==session.accountId||!id(i.intentId)||!hash(i.paymentId)||!hash(i.invoiceId)||!hash(i.payQuoteId)||!addr(i.payer)||!addr(i.controller)||!addr(i.target)||!addr(i.merchant)||!addr(i.asset)||!addr(i.conversion?.inputAsset)||!hash(i.conversion.marketId)||i.conversion.inputAsset===i.asset||!num(i.conversion.maxInput)||!num(i.conversionFeeUnits)||BigInt(i.conversionFeeUnits)>BigInt(i.conversion.maxInput)||!Number.isSafeInteger(i.slippageBps)||i.slippageBps<0||i.slippageBps>42||!num(i.amountUnits)||!num(i.tipUnits)||!num(i.payerNonce)||i.payerNonce==='0'||i.conversion.minOutput!==i.amountUnits||i.value!=='0'||!Number.isSafeInteger(i.chainId)||i.chainId<1||i.currency!=='CAD'||!Number.isSafeInteger(i.totalCents)||i.totalCents<=0||!Number.isSafeInteger(i.tipCents)||i.tipCents<0||i.tipCents>i.totalCents||!Number.isSafeInteger(i.expiresAt)||i.expiresAt<=now||!/^0x[0-9a-f]{648}$/.test(i.calldata)||await sha(i)!==intentHash)fail('PAYMENT_BINDING_MISMATCH');
 return Object.freeze({intent:Object.freeze({...i,conversion:Object.freeze({...i.conversion})}),intentHash});
}
export async function sendReviewedPayment({review,authorize,provider,consented,storage=globalThis.localStorage,locks=globalThis.navigator?.locks,clock=()=>Math.floor(Date.now()/1000),isCurrent=()=>true}){
 if(consented!==true||provider?.is420Wallet!==true||typeof provider.request!=='function'||!storage||!locks?.request||typeof authorize!=='function')fail('EXPLICIT_WALLET_APPROVAL_REQUIRED');
 const {intent:i,intentHash}=review,check=async()=>{if(!isCurrent()||clock()>=i.expiresAt||await sha(i)!==intentHash)fail('PAYMENT_EXPIRED_OR_CHANGED')};
 await check();const request=(method,params=[])=>provider.request({method,params});
 const account=async(method)=>{const [chain,accounts]=await Promise.all([request('eth_chainId'),request(method)]);if(chain!=='0x'+i.chainId.toString(16)||!Array.isArray(accounts)||accounts.length!==1||accounts[0]?.toLowerCase()!==i.payer)fail('WALLET_ACCOUNT_OR_NETWORK_CHANGED')};
 const key='liftd.checkout.'+i.chainId+'.'+i.paymentId;
 return locks.request(key,{ifAvailable:true},async lock=>{
  if(!lock)fail('PAYMENT_ALREADY_IN_PROGRESS');
  const prior=storage.getItem(key);if(prior!==null){if(hash(prior))return {submissionHash:prior,duplicate:true};fail('PREVIOUS_WALLET_OUTCOME_UNKNOWN')}
  await account('eth_requestAccounts');await check();
  const proof=await authorize(i.intentId,intentHash);
  if(proof?.status!=='AUTHORIZED'||proof.intentId!==i.intentId||proof.intentHash!==intentHash||await sha(proof.intent)!==intentHash||!Number.isSafeInteger(proof.expiresAt)||proof.expiresAt<=clock())fail('WALLET_CONSENT_NOT_CONFIRMED');
  await account('eth_accounts');await check();if(proof.expiresAt<=clock())fail('PAYMENT_EXPIRED_OR_CHANGED');
  // Before handing off to Wallet, persist only an opaque replay marker. Unknown
  // outcome must be reconciled rather than automatically submitted again.
  storage.setItem(key,'pending');
  try{
   const submissionHash=await request('eth_sendTransaction',[{chainId:'0x'+i.chainId.toString(16),from:i.payer,to:i.target,data:i.calldata,value:'0x0'}]);
   if(!hash(submissionHash))fail('WALLET_OUTCOME_UNKNOWN');
   storage.setItem(key,submissionHash);
   return Object.freeze({submissionHash,duplicate:false});
  }catch{fail('WALLET_OUTCOME_UNKNOWN_RECONCILE_BEFORE_RETRY')}
 });
}
export function mountRiderPayment(container,session,api,tripFor){
 const section=document.createElement('section');section.setAttribute('aria-label','Canonical trip payment');const heading=document.createElement('h3');heading.textContent='Trip payment';
 const tip=document.createElement('input');tip.type='number';tip.min='0';tip.step='1';tip.value='0';tip.setAttribute('aria-label','Optional tip in CAD cents');
 const label=document.createElement('label');label.textContent='Optional tip (CAD cents)';label.append(tip);
 const button=text=>{const b=document.createElement('button');b.type='button';b.textContent=text;return b};
 const prepare=button('Review exact payment'),send=button('Approve and continue in 420 Wallet'),refresh=button('Check authoritative payment status');
 send.disabled=true;const details=document.createElement('pre'),status=document.createElement('p');status.setAttribute('role','status');
 section.append(heading,label,prepare,send,refresh,details,status);container.append(section);
 let active=true,busy=false,review=null,prepareKey=null,consentKey=null,binding=null,generation=0;
 const clear=()=>{generation++;review=null;prepareKey=null;consentKey=null;binding=null;details.textContent='';send.disabled=true};
 const run=async fn=>{if(!active||busy||!api?.payment)return;busy=true;prepare.disabled=true;send.disabled=true;refresh.disabled=true;
  try{await fn()}catch(e){if(active)status.textContent='Payment not confirmed: '+e.message;}finally{busy=false;prepare.disabled=!active;refresh.disabled=!active;send.disabled=!active||!review||Date.now()/1000>=review.intent.expiresAt}};
 tip.addEventListener('input',clear);
 prepare.addEventListener('click',()=>void run(async()=>{
  const trip=tripFor(),value=Number(tip.value);if(!trip||!id(trip.id)||!Number.isSafeInteger(value)||value<0)fail('TRIP_OR_TIP_INVALID');
  const key=trip.id+':'+value;if(binding!==key){clear();binding=key;prepareKey=crypto.randomUUID()}
  const ticket=generation;const result=await api.payment(trip.id,'prepare',{commandId:prepareKey,tipCents:value});
  if(!active||ticket!==generation||tripFor()?.id!==trip.id)fail('TRIP_CHANGED');
  review=await reviewPreparedPayment(result,trip.id,session);const i=review.intent;
  details.textContent='Total CAD cents: '+i.totalCents+'\nTip CAD cents: '+i.tipCents+'\nSettlement asset: '+i.asset+'\nSettlement units: '+i.amountUnits+'\nInput asset: '+i.conversion.inputAsset+'\nMaximum input units: '+i.conversion.maxInput+'\nConversion fee (input units): '+i.conversionFeeUnits+'\nPrice impact (basis points): '+i.slippageBps+'\nMerchant: '+i.merchant+'\nChain: '+i.chainId+'\nInvoice: '+i.invoiceId+'\nExpires: '+new Date(i.expiresAt*1000).toISOString()+'\nWallet shows network fees before approval.';
  status.textContent='Review exact terms before authorizing. Submission alone is not payment confirmation.';
 }));
 send.addEventListener('click',()=>void run(async()=>{
  if(!review)fail('PAYMENT_REVIEW_REQUIRED');const ticket=generation,i=review.intent;consentKey??=crypto.randomUUID();
  const result=await sendReviewedPayment({review,consented:true,provider:find420Wallet(),authorize:(intentId,intentHash)=>api.payment(i.tripId,'consent',{commandId:consentKey,intentId,intentHash}),isCurrent:()=>active&&ticket===generation&&tripFor()?.id===i.tripId});
  if(active){clear();status.textContent='Wallet submission '+result.submissionHash+' — awaiting independent receipt and finality verification.';}
 }));
 refresh.addEventListener('click',()=>void run(async()=>{
  const trip=tripFor();if(!trip)fail('TRIP_REQUIRED');
  let result=await api.payment(trip.id,'read');if(['AUTHORIZED','CAPTURED','RECOVERY_REQUIRED'].includes(result.status)){try{await api.payment(trip.id,'reconcile',{commandId:crypto.randomUUID()});result=await api.payment(trip.id,'read')}catch{}}
  if(active)status.textContent='Authoritative payment state: '+result.status;
 }));
 return Object.freeze({clear,destroy(){active=false;clear();section.remove()}});
}
