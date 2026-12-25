import test from 'node:test';
import assert from 'node:assert/strict';
import {Interface} from 'ethers';
import {payNative420Invoice,reconcileNative420Payment,qualifiedSwapRoute,invoiceABI,orderABI,merchantABI,paymentABI,routerABI,quoteABI,adapterABI} from '../native-pay.js';
const addr=n=>'0x'+n.toString(16).padStart(40,'0'),word=n=>'0x'+n.toString(16).padStart(64,'0'),ZERO=addr(0),Z32=word(0),now=1800000000000;
const buyer=addr(11),seller=addr(12),recipient=addr(13),mid=word(14),orderId=word(15),invoiceId=word(16),paymentId=word(17);
const invoice=invoiceABI,order=orderABI,merchant=merchantABI,pay=paymentABI,router=routerABI;
const quoteId=word(18), guardCode=word(19);
const status={state:'PAYMENT_SIGNATURE_REQUIRED',paymentAllowed:true,paid:false,reserved:true,orderId,invoiceId,merchantId:mid,seller,buyer,asset:ZERO,total:'420',provenance:{chainId:'420',finalized:true}};
function mock({invoiceAmount='420',orderStatus=1,payout=recipient,submitted=false,consumed=false,chain='0x1a4',closed=false,guardMismatch=false,quoteMismatch=false,latestReverted=false}={}){
 const contracts=Object.fromEntries(['InvoiceRegistry420','OrderRegistry420','MerchantRegistry420','PaymentRegistry420','PaymentRouter420','CanonicalPayQuote420','SettlementRouter420','MarketPaySettlementAdapter420'].map((n,i)=>[n,{address:addr(i+30),verified:true,codeHash:guardCode}]));
 const calls=[];
 const provider={request:async({method,params=[]})=>{
   calls.push({method,params});
   if(method==='eth_chainId')return chain;
   if(method==='eth_accounts')return [buyer];
   if(method==='eth_sendTransaction')return word(999);
   if(method!=='eth_call')throw Error('unexpected_method');
   const tx=params[0];const data=tx.data;if(latestReverted&&params[1]==='latest'&&tx.from)throw Error('latest_state_reverted');
   const adapter=contracts.MarketPaySettlementAdapter420.address;
   if(data.startsWith(invoice.getFunction('guardedInvoices').selector))return invoice.encodeFunctionResult('guardedInvoices',[guardMismatch?addr(999):adapter,guardCode,seller,buyer,ZERO,420]);
   if(data.startsWith(invoice.getFunction('isClosed').selector))return invoice.encodeFunctionResult('isClosed',[closed]);
   if(data.startsWith(invoice.getFunction('paidAmount').selector))return invoice.encodeFunctionResult('paidAmount',[closed?420:0]);
   if(data.startsWith(order.getFunction('orderGuard').selector))return order.encodeFunctionResult('orderGuard',[adapter]);
   if(data.startsWith(adapterABI.getFunction('invoiceIdForOrder').selector))return adapterABI.encodeFunctionResult('invoiceIdForOrder',[invoiceId]);
   if(data.startsWith(adapterABI.getFunction('invoiceOrder').selector))return adapterABI.encodeFunctionResult('invoiceOrder',[orderId]);
   if(data.startsWith(pay.getFunction('checkoutPaymentForInvoice').selector))return pay.encodeFunctionResult('checkoutPaymentForInvoice',[submitted?paymentId:Z32]);
   if(data.startsWith(quoteABI.getFunction('nativeAcceptedAssetsHash').selector))return quoteABI.encodeFunctionResult('nativeAcceptedAssetsHash',[word(5)]);
   if(data.startsWith(quoteABI.getFunction('quoteNative').selector))return quoteABI.encodeFunctionResult('quoteNative',[[quoteId,seller,quoteMismatch?addr(999):payout,420,now/1000+42]]);
   if(data.startsWith(router.getFunction('usedCheckoutNonces').selector))return router.encodeFunctionResult('usedCheckoutNonces',[consumed]);
   if(data.startsWith(invoice.getFunction('getInvoice').selector))return invoice.encodeFunctionResult('getInvoice',[[mid,seller,Z32,'0x343230',invoiceAmount,BigInt(Math.floor(now/1000)+1000),BigInt(Math.floor(now/1000)+2000),0,1,false,0,word(5),Z32,Z32,true]]);
   if(data.startsWith(order.getFunction('getOrder').selector))return order.encodeFunctionResult('getOrder',[[word(20),1,buyer,seller,1,ZERO,420,word(21),Z32,Z32,Z32,orderStatus,0,0]]);
   if(data.startsWith(merchant.getFunction('currentPayout').selector))return merchant.encodeFunctionResult('currentPayout',[payout,1,Z32]);
   if(data.startsWith(pay.getFunction('derivePaymentId').selector))return pay.encodeFunctionResult('derivePaymentId',[paymentId]);
   if(data.startsWith(pay.getFunction('getPayment').selector))return pay.encodeFunctionResult('getPayment',[[invoiceId,buyer,seller,ZERO,420,ZERO,420,Z32,BigInt('0x'+Buffer.alloc(32,1).toString('hex')),Z32,0,0,submitted?1:0]]);
   if(data.startsWith(router.getFunction('consumedPaymentAuthorization').selector))return router.encodeFunctionResult('consumedPaymentAuthorization',[consumed]);
   return '0x';
 }};
 const s={address:buyer,epoch:0,pending:false,provider,config:{chainId:'420',contracts,nativePayment:{approved:true,native420AcceptedAssetsHash:word(5)}},verify:async()=>({epoch:0,address:buyer,tag:{blockHash:word(90),requireCanonical:true},blockTimestamp:now/1000})};
 return {s,calls};
}
const nonce=new Uint8Array(32).fill(1);
test('atomic native checkout sends exactly one canonical transaction after explicit approval',async()=>{
 const {s,calls}=mock();
 const r=await payNative420Invoice(s,status,{now:()=>now,nonceBytes:nonce,approve:()=>true});
 assert.equal(r.paymentId,paymentId); assert.equal(r.paid,false); assert.equal(r.state,'NATIVE_CHECKOUT_BROADCAST_NOT_FINAL');
 const sends=calls.filter(x=>x.method==='eth_sendTransaction');
 assert.equal(sends.length,1); const tx=sends[0].params[0]; assert.equal(tx.value,'0x1a4');
 const decoded=routerABI.parseTransaction({data:tx.data}); assert.equal(decoded.name,'payNativeInvoice'); assert.equal(decoded.args[0],invoiceId); assert.equal(decoded.args[3],quoteId);
});
test('checkout fails closed for wrong invoice, order, guard, payout, quote or replay',async()=>{
 for(const bad of [{invoiceAmount:'421'},{orderStatus:0},{payout:ZERO},{guardMismatch:true},{quoteMismatch:true},{closed:true},{submitted:true},{consumed:true}]){
  const {s,calls}=mock(bad); await assert.rejects(()=>payNative420Invoice(s,status,{now:()=>now,nonceBytes:nonce,approve:()=>true})); assert.equal(calls.some(x=>x.method==='eth_sendTransaction'),false);
 }
 const {s,calls}=mock(); delete s.config.contracts.CanonicalPayQuote420; await assert.rejects(()=>payNative420Invoice(s,status,{now:()=>now,nonceBytes:nonce,approve:()=>true})); assert.equal(calls.some(x=>x.method==='eth_sendTransaction'),false);
});
test('checkout never sends on buyer rejection',async()=>{
 const {s,calls}=mock(); await assert.rejects(()=>payNative420Invoice(s,status,{now:()=>now,nonceBytes:nonce,approve:()=>false}),/buyer_cancelled/); assert.equal(calls.some(x=>x.method==='eth_sendTransaction'),false);
});
test('recovery derives canonical payment and submits zero-value reconciliation only',async()=>{
 const {s,calls}=mock({submitted:true});
 const recovery={...status,state:'PAYMENT_REPORT_PENDING',paymentAllowed:false,paymentId,recoveryIntent:{chainId:'420',contract:'MarketPaySettlementAdapter420',target:s.config.contracts.MarketPaySettlementAdapter420.address,method:'reconcilePayment',data:adapterABI.encodeFunctionData('reconcilePayment',[orderId]),requiresWalletAuthorization:true,canonicalAuthority:false}};
 const r=await reconcileNative420Payment(s,recovery,{approve:()=>true});
 assert.equal(r.paid,false); const tx=calls.find(x=>x.method==='eth_sendTransaction').params[0]; assert.equal(tx.value,'0x0'); assert.equal(adapterABI.parseTransaction({data:tx.data}).name,'reconcilePayment');
});
test('recovery denies substituted payment, calldata and missing canonical index',async()=>{
 for(const bad of ['payment','data','index']){
  const {s,calls}=mock({submitted:bad!=='index'});
  const recovery={...status,state:'PAYMENT_REPORT_PENDING',paymentAllowed:false,paymentId:bad==='payment'?word(999):paymentId,recoveryIntent:{chainId:'420',contract:'MarketPaySettlementAdapter420',target:s.config.contracts.MarketPaySettlementAdapter420.address,method:'reconcilePayment',data:adapterABI.encodeFunctionData('reconcilePayment',[bad==='data'?word(999):orderId]),requiresWalletAuthorization:true,canonicalAuthority:false}};
  await assert.rejects(()=>reconcileNative420Payment(s,recovery,{approve:()=>true})); assert.equal(calls.some(x=>x.method==='eth_sendTransaction'),false);
 }
});
test('Swap is unavailable absent approved executable routing and quote',()=>{assert.equal(qualifiedSwapRoute().available,false)});

test('COM-7 unqualified Swap cannot create a funded transaction under a forged quote or route',async()=>{
 const {s,calls}=mock({submitted:true});
 for(const candidate of [
  {quoteId:word(77),expiresAt:now+1000},
  {quoteId:word(77),expiresAt:now-1},
  {route:['unapproved-router'],minimumOut:'420'},
  {recipient:addr(99),minimumOut:'419',slippageBps:10000},
  {network:'421',quoteId:word(77),replay:true},
  {status:'reverted',nonce:word(77)}
 ]) {
  const availability=qualifiedSwapRoute(s,candidate);
  assert.equal(availability.available,false);
 }
 assert.equal(calls.some(x=>x.method==='eth_sendTransaction'),false);
});

test('HSM-R08 a payment mined after finalized quote causes latest-state simulation to reject duplicate submission',async()=>{
 const {s,calls}=mock({latestReverted:true});
 await assert.rejects(()=>payNative420Invoice(s,status,{now:()=>now,nonceBytes:nonce,approve:()=>true}),/latest_state_reverted/);
 assert.equal(calls.some(x=>x.method==='eth_sendTransaction'),false);
});
