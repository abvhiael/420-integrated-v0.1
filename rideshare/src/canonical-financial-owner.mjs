import {AuthError} from './auth.mjs';
import {canonical} from './canonical.mjs';
import {address,bytes32,uint,digest,conversionWords,validateIntent,derivePaymentId,convertedInvoiceCall} from './payment-protocol.mjs';
import {describeDevelopmentContribution} from './development-contribution.mjs';
import {PROTOCOL_REGISTRY} from './contract-discovery.mjs';
import {providerSignal} from './runtime-provider.mjs';
import {keccak256Hex} from '../../wallet/web/core/keccak.js';
const deny=()=>{throw new AuthError('CANONICAL_FINANCIAL_WITNESS_REQUIRED',403)};
const hash=s=>keccak256Hex(new TextEncoder().encode(s));
const raw=s=>keccak256Hex(Buffer.from(s,'hex'));
const w=x=>uint(String(x)).toString(16).padStart(64,'0');
const aw=x=>address(x).slice(2).padStart(64,'0');
const bw=x=>bytes32(x).slice(2);
const hex=x=>typeof x==='string'&&/^0x[0-9a-f]{64}$/.test(x);
const zero='0'.repeat(64),trueWord=w(1);
const words=(x,n)=>{if(typeof x!=='string'||!new RegExp('^0x[0-9a-f]{'+64*n+'}$').test(x))deny();return x.slice(2).match(/.{64}/g)};
const a=x=>{if(!/^0{24}[0-9a-f]{40}$/.test(x))deny();return address('0x'+x.slice(24))};
const n=x=>BigInt('0x'+x);
const sig=(s,...args)=>hash(s).slice(0,10)+args.join('');
const transferTopic=hash('Transfer(address,address,uint256)');
const qty=x=>typeof x==='string'&&/^0x(?:0|[1-9a-f][0-9a-f]*)$/.test(x)?BigInt(x):deny();
const cad='434144'+'0'.repeat(58);
const required=['invoiceRegistry','merchantRegistry','quoteSource','assetRegistry','paymentRegistry','payRouter','settlementRouter','settlementAdapter','refundManager','developmentVault','disbursementRegistry','treasuryRouter','budgetRegistry','releaseExecutor'];
const components={invoiceRegistry:'420/APP/420PAY/INVOICE_REGISTRY',merchantRegistry:'420/APP/420PAY/MERCHANT_REGISTRY',quoteSource:'420/APP/420PAY/NATIVE_QUOTE_SOURCE',assetRegistry:'420/APP/CANONICAL_ASSET_REGISTRY',paymentRegistry:'420/APP/420PAY/PAYMENT_REGISTRY',payRouter:'420/APP/420PAY/PAYMENT_ROUTER',settlementRouter:'420/APP/420PAY/SETTLEMENT_ROUTER',settlementAdapter:'420/APP/420PAY/SETTLEMENT_ADAPTER',refundManager:'420/APP/420PAY/REFUND_MANAGER',treasuryRouter:'420/APP/420TREASURY/TREASURY_ROUTER'};
/** Read-only owner witness. All pins are independently managed. Never signs or submits transactions. */
export function createCanonicalFinancialOwner(config,pay,{transport=fetch,timeoutMs=3000,clock=()=>Math.floor(Date.now()/1000)}={}){
 let url;try{url=new URL(config?.rpcEndpoint)}catch{deny()}
 if(url.protocol!=='https:'||url.username||url.password||url.hash||!Number.isSafeInteger(pay.chainId)||pay.chainId<1||
 !Number.isSafeInteger(config.assetDecimals)||config.assetDecimals<2||config.assetDecimals>18||!Number.isSafeInteger(config.refundSeconds)||config.refundSeconds<42||config.refundSeconds>2592000)deny();
 bytes32(config.registryCodeHash);bytes32(config.merchantId);bytes32(config.sourceApplicationId);address(config.developmentBeneficiary);
 const pins=Object.freeze(Object.fromEntries(required.map(k=>{const p=config.contracts?.[k];address(p?.address);bytes32(p?.codeHash);if(pay[k]&&pay[k]!==p.address)deny();return [k,Object.freeze({...p})]})));
 const c=Object.freeze({...config,contracts:pins}),unit=10n**BigInt(c.assetDecimals-2),chain='0x'+pay.chainId.toString(16);
 let id=0;
 async function rpc(method,params=[]){
  const seq=++id,signal=providerSignal(timeoutMs);
  const res=await transport(url.href,{method:'POST',redirect:'error',signal,headers:{'content-type':'application/json',accept:'application/json'},body:JSON.stringify({jsonrpc:'2.0',id:seq,method,params})});
  if(res.status!==200||res.headers.get('content-type')?.split(';')[0].trim()!=='application/json'||!res.body)deny();
  const reader=res.body.getReader(),parts=[];let length=0;try{for(;;){const p=await reader.read();if(p.done)break;length+=p.value.length;if(length>1048576)deny();parts.push(p.value)}}finally{await reader.cancel().catch(()=>{})}
  const out=JSON.parse(new TextDecoder('utf-8',{fatal:true}).decode(Buffer.concat(parts)));signal.throwIfAborted();if(out.id!==seq||out.jsonrpc!=='2.0'||out.error||!Object.hasOwn(out,'result'))deny();return out.result;
 }
 const units=cents=>{if(!Number.isSafeInteger(cents)||cents<0)deny();return BigInt(cents)*unit};
 const target=k=>pins[k].address;
 async function snapshot(names,work,tag='latest'){
  try{
   if(await rpc('eth_chainId')!==chain)deny();
   const b=await rpc('eth_getBlockByNumber',[tag,false]);if(!b||!hex(b.hash))deny();qty(b.number);qty(b.timestamp);
   const call=(to,s,...args)=>rpc('eth_call',[{to,data:sig(s,...args)},b.number]);
   const code=async(to,pin)=>{const result=await rpc('eth_getCode',[to,b.number]);if(typeof result!=='string'||!/^0x(?:[a-f0-9]{2})+$/.test(result)||raw(result.slice(2))!==pin)deny()};
   await code(PROTOCOL_REGISTRY,c.registryCodeHash);
   await Promise.all([...new Set(names)].map(async k=>{
    await code(target(k),pins[k].codeHash);
    if(components[k]){const key=bw(hash(components[k]));
     const [resolved,active,h]=await Promise.all([call(PROTOCOL_REGISTRY,'resolve(bytes32)',key),call(PROTOCOL_REGISTRY,'isActive(bytes32)',key),call(PROTOCOL_REGISTRY,'runtimeCodeHash(bytes32)',key)]);
     if(a(words(resolved,1)[0])!==target(k)||words(active,1)[0]!==trueWord||h!==pins[k].codeHash)deny();
    }
   }));
   const result=await work({b,call,rpc});
   const [end,network]=await Promise.all([rpc('eth_getBlockByNumber',[b.number,false]),rpc('eth_chainId')]);if(end?.hash!==b.hash||end.number!==b.number||network!==chain)deny();return result;
  }catch{deny()}
 }
 async function asset(ctx){
  const {call}=ctx,key=bw(await call(target('assetRegistry'),'assetIdOf(address)',aw(pay.asset)));
  const t=words(await call(target('assetRegistry'),'asset(bytes32)',key),5);
  if(t[0]!==key||a(t[1])!==pay.asset||n(t[2])!==BigInt(c.assetDecimals)||t[3]!==cad||t[4]!==trueWord||
   words(await call(target('assetRegistry'),'isCanonical(bytes32)',key),1)[0]!==trueWord||words(await call(target('assetRegistry'),'isUsable(bytes32)',key),1)[0]!==trueWord)deny();
 }
 const invoiceId=b=>raw(bw(hash('420/LIFTD/INVOICE/V1'))+bw(c.merchantId)+aw(pay.merchant)+bw('0x'+digest(b)));
 const terms=b=>({invoiceId:invoiceId(b),merchantId:c.merchantId,merchant:pay.merchant,currency:'CAD',amountUnits:units(b.totalCents).toString(),tipUnits:units(b.tipCents).toString(),refundSeconds:c.refundSeconds});
 // The merchant owner uses this exact unsigned descriptor and its own Wallet authority.
 function invoiceRequest(b){return Object.freeze({...terms(b),invoiceRegistry:target('invoiceRegistry'),asset:pay.asset,policy:'SINGLE_USE_FINALIZED_NO_PARTIAL',quoteHash:b.quoteHash})}
 function invoiceCreation(b,{marketId,inputAsset,expiresAt,refundUntil}){
  if(!Number.isSafeInteger(expiresAt)||!Number.isSafeInteger(refundUntil)||expiresAt<=clock()||refundUntil!==expiresAt+c.refundSeconds||address(inputAsset)===pay.asset)deny();
  const i=terms(b),policy=raw(bw(hash('420/PAY/CONVERSION_ASSETS/V1'))+bw(marketId)+aw(inputAsset)+aw(pay.asset));
  const data=sig('createMerchantInvoice(bytes32,(bytes32,address,bytes32,bytes3,uint256,uint64,uint64,uint8,uint8,bool,uint16,bytes32,bytes32,bytes32,bool))',bw(i.invoiceId),bw(c.merchantId),aw(pay.merchant),zero,cad,w(i.amountUnits),w(expiresAt),w(refundUntil),zero,trueWord,zero,w(42),bw(policy),zero,zero,trueWord);
  return Object.freeze({target:target('invoiceRegistry'),value:'0',calldata:data,controller:pay.merchant,invoiceId:i.invoiceId});
 }
 async function invoiceExists(b){
  return snapshot(['invoiceRegistry'],async({call})=>{
   const v=words(await call(target('invoiceRegistry'),'getInvoice(bytes32)',bw(invoiceId(b))),15);
   return v[1]!==zero;
  });
 }
 async function prepareQuote(b,selection){
  const t=terms(b);
  const intent=await snapshot(['assetRegistry','invoiceRegistry','merchantRegistry','quoteSource','payRouter','paymentRegistry','settlementAdapter'],async ctx=>{
   const {call,b:block}=ctx;await asset(ctx);
   const quotedAt=Number(qty(block.timestamp));if(!Number.isSafeInteger(quotedAt)||Math.abs(clock()-quotedAt)>10)deny();
   const i={...t,payer:address(selection.payer),controller:address(selection.controller),merchant:pay.merchant,asset:pay.asset,chainId:pay.chainId,currency:'CAD',target:pay.payRouter,value:'0',totalCents:b.totalCents,
    payerNonce:selection.payerNonce,conversion:{marketId:bytes32(selection.marketId),inputAsset:address(selection.inputAsset),maxInput:selection.maxInput,minOutput:t.amountUnits,quotedAt}};
   const q=words(await call(target('quoteSource'),'quoteConversion((bytes32,address,uint256,uint64,bytes32,address,address,uint256,uint256))',...conversionWords(i)),14);
   const expiry=Math.min(quotedAt+42,Number(n(q[13])),clock()+25);
   const output={invoiceId:i.invoiceId,payer:i.payer,controller:i.controller,merchant:i.merchant,asset:i.asset,chainId:i.chainId,currency:i.currency,target:i.target,value:i.value,totalCents:i.totalCents,payerNonce:i.payerNonce,conversion:i.conversion,conversionFeeUnits:n(q[7]).toString(),slippageBps:Number(n(q[8])),amountUnits:i.amountUnits,tipUnits:i.tipUnits,payQuoteId:'0x'+q[0],expiresAt:expiry};
   output.paymentId=derivePaymentId(output);output.calldata=convertedInvoiceCall(output);return output;
  });
  await verifyInvoice(intent,b);return Object.freeze(intent);
 }
 async function verifyInvoice(i,b){
  validateIntent(i,{...pay,requireConversion:true});
  const expected=terms(b);if(i.invoiceId!==expected.invoiceId||i.amountUnits!==expected.amountUnits||i.tipUnits!==expected.tipUnits||i.expiresAt>i.conversion.quotedAt+42)deny();
  return snapshot(['assetRegistry','invoiceRegistry','merchantRegistry','quoteSource','payRouter','paymentRegistry','settlementAdapter'],async ctx=>{
   const {call,b:block}=ctx;await asset(ctx);
   const v=words(await call(target('invoiceRegistry'),'getInvoice(bytes32)',bw(i.invoiceId)),15);
   const policy=raw(bw(hash('420/PAY/CONVERSION_ASSETS/V1'))+bw(i.conversion.marketId)+aw(i.conversion.inputAsset)+aw(i.asset));
   if(v[0]!==bw(c.merchantId)||a(v[1])!==pay.merchant||v[2]!==zero||v[3]!==cad||n(v[4])!==uint(i.amountUnits)||n(v[5])<BigInt(i.expiresAt)||n(v[6])!==n(v[5])+BigInt(c.refundSeconds)||n(v[7])!==0n||n(v[8])!==1n||v[9]!==zero||n(v[10])>42n||v[11]!==bw(policy)||v[12]!==zero||v[13]!==zero||v[14]!==trueWord||
    words(await call(target('invoiceRegistry'),'isClosed(bytes32)',bw(i.invoiceId)),1)[0]!==zero||words(await call(target('invoiceRegistry'),'paidAmount(bytes32)',bw(i.invoiceId)),1)[0]!==zero)deny();
   const m=words(await call(target('merchantRegistry'),'merchants(bytes32)',bw(c.merchantId)),6),p=words(await call(target('merchantRegistry'),'currentPayout(bytes32)',bw(c.merchantId)),3);
   if(a(m[0])!==pay.merchant||m[4]!==trueWord||a(p[0])!==pay.merchant||n(p[1])===0n||p[2]!==zero)deny();
   const q=words(await call(target('quoteSource'),'quoteConversion((bytes32,address,uint256,uint64,bytes32,address,address,uint256,uint256))',...conversionWords(i)),14);
   if(q[0]!==bw(i.payQuoteId)||q[1]!==bw(i.conversion.marketId)||a(q[2])!==i.conversion.inputAsset||a(q[3])!==i.asset||n(q[4])!==uint(i.conversion.maxInput)||n(q[5])!==uint(i.amountUnits)||n(q[6])!==uint(i.amountUnits)||n(q[7])!==uint(i.conversionFeeUnits)||n(q[7])>uint(i.conversion.maxInput)||n(q[8])!==BigInt(i.slippageBps)||n(q[8])>42n||n(q[9])!==BigInt(i.conversion.quotedAt)||a(q[10])!==i.merchant||a(q[11])!==i.merchant||n(q[12])!==uint(i.amountUnits)||n(q[13])<BigInt(i.expiresAt)||qty(block.timestamp)>=BigInt(i.expiresAt)||
    words(await call(target('payRouter'),'usedCheckoutNonces(address,uint256)',aw(i.payer),w(i.payerNonce)),1)[0]!==zero)deny();
   return true;
  });
 }
 async function receipt(ctx,txHash){
  bytes32(txHash);const {rpc,b}=ctx;const receipt=await rpc('eth_getTransactionReceipt',[txHash]);
  if(!receipt||receipt.transactionHash!==txHash||receipt.status!=='0x1'||qty(receipt.blockNumber)>qty(b.number)||!hex(receipt.blockHash)||!Array.isArray(receipt.logs)||receipt.logs.length>2048)deny();
  const block=await rpc('eth_getBlockByNumber',[receipt.blockNumber,false]);if(block?.hash!==receipt.blockHash)deny();
  return {receipt,block};
 }
 const event=(receipt,contract,topic,indexed,data)=>receipt.logs.some(l=>l.address===contract&&l.removed!==true&&l.transactionHash===receipt.transactionHash&&l.blockHash===receipt.blockHash&&canonical(l.topics)===canonical([topic,...indexed])&&l.data===data);
 const received=(receipt,asset,recipient,amount)=>{let sum=0n;for(const l of receipt.logs)if(l.address===asset&&l.removed!==true&&l.transactionHash===receipt.transactionHash&&l.blockHash===receipt.blockHash&&l.topics?.length===3&&l.topics[0]===transferTopic&&l.topics[2]==='0x'+aw(recipient))sum+=n(words(l.data,1)[0]);return sum===uint(amount)};
 async function verifyEvent(e,i,consent,prior,anchorOnly=false){
  return snapshot(['paymentRegistry','invoiceRegistry','payRouter','settlementAdapter'],async ctx=>{
   const {call}=ctx;
   if(e.type==='REORG'){
    if(!prior||prior.type==='REORG')deny();
    const old=await ctx.rpc('eth_getBlockByNumber',['0x'+prior.blockNumber.toString(16),false]);if(old?.hash===prior.blockHash)deny();return true;
   }
   const p=words(await call(target('paymentRegistry'),'getPayment(bytes32)',bw(i.paymentId)),13);
   if(e.type==='INVOICE_CLOSED_UNPAID'){
    const {receipt:r}=await receipt(ctx,e.receiptHash);
    if(p.some(x=>x!==zero)||r.blockHash!==e.blockHash||qty(r.blockNumber)!==BigInt(e.blockNumber)||await call(target('paymentRegistry'),'checkoutPaymentForInvoice(bytes32)',bw(i.invoiceId))!=='0x'+zero||words(await call(target('invoiceRegistry'),'paidAmount(bytes32)',bw(i.invoiceId)),1)[0]!==zero||words(await call(target('invoiceRegistry'),'isClosed(bytes32)',bw(i.invoiceId)),1)[0]!==trueWord||!event(r,target('invoiceRegistry'),hash('InvoiceClosed(bytes32)'),[i.invoiceId],'0x'))deny();return true;
   }
   if(p[0]!==bw(i.invoiceId)||a(p[1])!==i.payer||a(p[2])!==i.merchant||a(p[3])!==i.conversion.inputAsset||n(p[4])!==uint(i.conversion.maxInput)||a(p[5])!==i.asset||n(p[6])!==uint(i.amountUnits)||p[7]!==bw(i.payQuoteId)||n(p[8])!==uint(i.payerNonce)||(!anchorOnly&&(n(p[11])!==uint(e.refundedUnits)||n(p[12])!==BigInt(e.paymentStatus)))||(anchorOnly&&![5n,6n,7n].includes(n(p[12]))))deny();
   if(e.type==='FAILED'){const {receipt:r}=await receipt(ctx,e.receiptHash);if(n(p[12])!==8n||r.blockHash!==e.blockHash||qty(r.blockNumber)!==BigInt(e.blockNumber)||!event(r,target('paymentRegistry'),hash('PaymentSet(bytes32,bytes32,uint8)'),[i.paymentId,i.invoiceId],'0x'+w(8)))deny();return true}
   const {receipt:r,block}=await receipt(ctx,e.receiptHash);
   if(r.blockHash!==e.blockHash||qty(r.blockNumber)!==BigInt(e.blockNumber)||Number(qty(block.timestamp))!==e.submittedAt||!consent||qty(block.timestamp)<BigInt(consent.acceptedAt)||qty(block.timestamp)>=BigInt(Math.min(i.expiresAt,consent.expiresAt)))deny();
   if(n(p[10])!==0n||p[9]!==bw(raw(w(pay.chainId)+aw(target('paymentRegistry'))+bw(i.paymentId)))||
    await call(target('paymentRegistry'),'checkoutPaymentForInvoice(bytes32)',bw(i.invoiceId))!==i.paymentId||words(await call(target('invoiceRegistry'),'paidAmount(bytes32)',bw(i.invoiceId)),1)[0]!==w(i.amountUnits))deny();
   // Converted invoice contains total including separately disclosed LIFTd tip;
   // Pay's native-tip field is zero. Verify actual settlement transfer and checkout log.
   if(!event(r,target('paymentRegistry'),hash('PaymentSet(bytes32,bytes32,uint8)'),[i.paymentId,i.invoiceId],'0x'+w(5))||!received(r,i.asset,i.merchant,i.amountUnits))deny();
   return true;
  },'finalized');
 }
 function operationUnits(kind,cents,plan){
  if(kind==='development'||kind==='platform'){
   if(!plan||cents!==plan[kind==='development'?'developmentCents':'platformCents'])deny();
   const gross=units(plan.developmentCents+plan.platformCents),dev=gross/10n;
   return (kind==='development'?dev:gross-dev).toString();
  }
  return units(cents).toString();
 }
 function requiredBudget(plan,existing,kind,amount){
  const used=k=>existing.filter(x=>x.kind===k).reduce((s,x)=>s+uint(x.amount_units),0n)+(kind===k?uint(amount):0n);
  const max=(x,y)=>x>y?x:y;
  const gross=units(plan.platformCents+plan.developmentCents),dev=gross/10n;
  return used('refund')+max(used('driver'),units(plan.driverCents))+max(used('passThrough'),units(plan.passThroughCents))+max(used('development'),dev)+max(used('platform'),gross-dev)+units(plan.refundReserveCents??0);
 }
 function development(plan,paymentId){
  const gross=units(plan.developmentCents+plan.platformCents);
  return describeDevelopmentContribution({source:pay.merchant,sourceApplicationId:c.sourceApplicationId,revenueRef:raw(bw(hash('420/LIFTD/DEVELOPMENT/V1'))+bw(paymentId)),asset:pay.asset,vault:target('developmentVault'),beneficiary:c.developmentBeneficiary,adjustedCommissionUnits:gross.toString()});
 }
 async function treasury(ctx,id,recipient,amount,purpose,state){
  const {call,b}=ctx;
  const router=target('treasuryRouter'),d=target('disbursementRegistry'),bud=target('budgetRegistry');
  if(a(words(await call(router,'budgets()'),1)[0])!==bud||a(words(await call(router,'disbursements()'),1)[0])!==d||a(words(await call(d,'budgets()'),1)[0])!==bud)deny();
  const t=words(await call(d,'disbursement(bytes32)',bw(id)),11),v=words(await call(bud,'budget(bytes32)',t[0]),12);
  if(t[10]!==trueWord||a(t[1])!==recipient||a(t[2])!==pay.asset||n(t[3])!==uint(amount)||t[7]!==bw(purpose)||n(t[9])!==BigInt(state)||v[11]!==trueWord||a(v[2])!==pay.asset||v[8]!==t[6]||n(v[5])>n(v[4])||n(v[4])>n(v[3])||n(t[4])<n(v[6])||n(t[5])>n(v[7])||
    raw(bw(hash('420/TREASURY/DISBURSEMENT/V1'))+t[0]+t[1]+t[3]+t[4]+t[5]+t[6]+t[7])!==id)deny();
  if(state===1&&(qty(b.timestamp)>n(t[5])||v[10]!==trueWord||n(v[4])-n(v[5])<n(t[3])))deny();
  if(state===2&&(t[8]===zero||n(v[5])<n(t[3])))deny();
  return t;
 }
 const purpose=b=>raw(bw(hash('420/LIFTD/TREASURY/V1'))+bw('0x'+digest(b)));
 async function verifyFunding(f,b){
  if(!b||f.asset!==b.asset||f.chainId!==b.chainId||f.recipient!==pay.merchant||f.amountCents<b.requiredCents||uint(f.amountUnits)<uint(b.requiredUnits))deny();bytes32(f.disbursementId);if(f.fundingRef!==f.disbursementId.slice(2)||f.amountUnits!==units(f.amountCents).toString())deny();
  return snapshot(['treasuryRouter','disbursementRegistry','budgetRegistry','releaseExecutor'],async ctx=>{
   const t=await treasury(ctx,f.disbursementId,pay.merchant,f.amountUnits,purpose(b),2),{receipt:r}=await receipt(ctx,f.receiptHash);
   if(!event(r,target('disbursementRegistry'),hash('DisbursementExecuted(bytes32,bytes32,address)'),[f.disbursementId,'0x'+aw(target('releaseExecutor'))],'0x'+t[8])||!received(r,pay.asset,pay.merchant,f.amountUnits))deny();return true;
  },'finalized');
 }
 async function verifyReservation(op,b,plan){
  const amount=operationUnits(b.kind,b.amountCents,plan);if(op.amountUnits!==amount||uint(amount)===0n)deny();
  if(b.kind==='refund'){
   // Merchant execution is independently authorized; descriptor binds refund to original payer.
   if(op.payOperationId!==raw(bw(hash('420/LIFTD/REFUND/V1'))+bw('0x'+digest(b))))deny();return true;
  }
  if(b.kind==='development'){
   const d=development(plan,b.intent.paymentId);if(op.payOperationId!==d.contributionId||op.recipient!==d.beneficiary||op.amountUnits!==d.compensationAmount||canonical(op.development)!==canonical(d))deny();
   return snapshot(['developmentVault'],async({call})=>{if(a(words(await call(target('developmentVault'),'beneficiary()'),1)[0])!==c.developmentBeneficiary||words(await call(target('developmentVault'),'consumedRevenueContribution(bytes32)',bw(d.contributionId)),1)[0]!==zero)deny();return true});
  }
  return snapshot(['treasuryRouter','disbursementRegistry','budgetRegistry'],async ctx=>{await treasury(ctx,op.payOperationId,b.recipient,op.amountUnits,purpose(b),1);return true});
 }
 async function verifyOperation(e,old,i,prior){
  if(e.status==='RECOVERY_REQUIRED')return snapshot([],async ctx=>{if(!prior||prior.status!=='FINALIZED'||e.receiptHash!==prior.receiptHash||!Number.isSafeInteger(prior.blockNumber)||!hex(prior.blockHash))deny();const b=await ctx.rpc('eth_getBlockByNumber',['0x'+prior.blockNumber.toString(16),false]);if(b?.hash===prior.blockHash)deny();return true},'finalized');
  if(e.status==='FAILED')deny(); // an uncertain refund or payout must not release its reservation
  if(e.status!=='FINALIZED')deny();
  return snapshot(old.kind==='refund'?['refundManager','paymentRegistry']:old.kind==='development'?['developmentVault']:['treasuryRouter','disbursementRegistry','budgetRegistry','releaseExecutor'],async ctx=>{
   const {receipt:r}=await receipt(ctx,e.receiptHash),{call}=ctx,op=old.payload;
   if(r.blockHash!==e.blockHash||!Number.isSafeInteger(e.blockNumber)||qty(r.blockNumber)!==BigInt(e.blockNumber))deny();
   if(old.kind==='refund'){
    const t=words(await call(target('refundManager'),'refunds(bytes32)',bw(op.payOperationId)),6);
    if(t[0]!==bw(i.paymentId)||a(t[1])!==i.asset||a(t[2])!==i.payer||n(t[3])!==uint(op.amountUnits)||words(await call(target('refundManager'),'fundedRefundExecuted(bytes32)',bw(op.payOperationId)),1)[0]!==trueWord||
     !event(r,target('refundManager'),hash('FundedRefundPaid(bytes32,bytes32,address,address,uint256)'),[op.payOperationId,i.paymentId,'0x'+aw(i.payer)],'0x'+aw(i.asset)+w(op.amountUnits))||!received(r,i.asset,i.payer,op.amountUnits))deny();
   }else if(old.kind==='development'){
    const d=op.development;if(!d||words(await call(target('developmentVault'),'consumedRevenueContribution(bytes32)',bw(op.payOperationId)),1)[0]!==trueWord||
     !event(r,target('developmentVault'),hash('DevelopmentCompensationForwarded(bytes32,bytes32,bytes32,address,address,address,uint256,uint16,uint256,bytes32)'),[d.contributionId,d.sourceApplicationId,d.revenueRef],'0x'+aw(d.source)+aw(d.asset)+aw(d.beneficiary)+w(d.grossProtocolRevenue)+w(d.compensationBps)+w(d.compensationAmount)+bw(d.policyRef))||!received(r,i.asset,d.beneficiary,d.compensationAmount))deny();
   }else{
    const t=await treasury(ctx,op.payOperationId,op.recipient,op.amountUnits,op.treasuryPurpose,2);
    if(!event(r,target('disbursementRegistry'),hash('DisbursementExecuted(bytes32,bytes32,address)'),[op.payOperationId,'0x'+aw(target('releaseExecutor'))],'0x'+t[8])||!received(r,i.asset,op.recipient,op.amountUnits))deny();
   }
   return true;
  },'finalized');
 }
 return Object.freeze({invoiceRequest,invoiceCreation,invoiceExists,prepareQuote,verifyInvoice,verifyIntent:i=>verifyInvoice(i,{intentId:i.intentId,tripId:i.tripId,quoteHash:i.quoteHash,accountId:i.accountId,totalCents:i.totalCents,tipCents:i.tipCents,currency:'CAD'}),verifyEvent,verifyCaptureAnchor:(e,i,consent)=>verifyEvent(e,i,consent,null,true),verifyFunding,verifyReservation,verifyOperation,operationUnits,requiredBudget,development,purpose,developmentBeneficiary:c.developmentBeneficiary,async ready(){try{await snapshot(required,asset,'finalized');return true}catch{return false}}});
}
