import {Interface} from 'ethers';

const ZERO='0x0000000000000000000000000000000000000000';
const ZERO32='0x'+'0'.repeat(64);
const ID=/^0x[0-9a-f]{64}$/;
const ADDRESS=/^0x[0-9a-f]{40}$/;
const fail=(reason='native_payment_unavailable')=>{throw new Error(reason)};
export const invoiceABI=new Interface(['function getInvoice(bytes32) view returns(tuple(bytes32 merchantId,address merchant,bytes32 metadataHash,bytes3 currency,uint256 amount,uint64 expiresAt,uint64 refundUntil,uint8 mode,uint8 acceptance,bool partialPayments,uint16 quoteMaxSlippageBps,bytes32 acceptedAssetsHash,bytes32 settlementPlanHash,bytes32 tipPolicyHash,bool active))','function guardedInvoices(bytes32) view returns(address guard,bytes32 codeHash,address merchant,address payer,address asset,uint256 amount)','function isClosed(bytes32) view returns(bool)','function paidAmount(bytes32) view returns(uint256)']);
export const orderABI=new Interface(['function getOrder(bytes32) view returns(tuple(bytes32 listingId,uint32 listingRevision,address buyer,address seller,uint256 quantity,address paymentAsset,uint256 totalAmount,bytes32 settlementAdapterId,bytes32 paymentRef,bytes32 fulfillmentHash,bytes32 disputeHash,uint8 status,uint64 createdAt,uint64 updatedAt))','function orderGuard(bytes32) view returns(address)']);
export const merchantABI=new Interface(['function currentPayout(bytes32) view returns(address primary,uint32 version,bytes32 planHash)']);
export const paymentABI=new Interface([
  'function derivePaymentId(bytes32,address,address,address,uint256,address,uint256,bytes32,uint256) pure returns(bytes32)',
  'function checkoutPaymentForInvoice(bytes32) view returns(bytes32)',
  'function getPayment(bytes32) view returns(tuple(bytes32 invoiceId,address payer,address merchant,address inputAsset,uint256 inputAmount,address settlementAsset,uint256 settlementAmount,bytes32 quoteId,uint256 payerNonce,bytes32 receiptHash,uint256 tipAmount,uint256 refundedAmount,uint8 status))'
]);
export const routerABI=new Interface([
  'function payNativeInvoice(bytes32,uint256,uint64,bytes32) payable returns(bytes32)',
  'function consumedPaymentAuthorization(bytes32) view returns(bool)','function usedCheckoutNonces(address,uint256) view returns(bool)'
]);
export const quoteABI=new Interface(['function quoteNative(bytes32,address,uint256,uint64) view returns(tuple(bytes32 quoteId,address merchant,address recipient,uint256 amount,uint64 expiresAt))','function nativeAcceptedAssetsHash() view returns(bytes32)']);
export const adapterABI=new Interface(['function invoiceIdForOrder(bytes32) view returns(bytes32)','function invoiceOrder(bytes32) view returns(bytes32)','function reconcilePayment(bytes32) returns(bytes32)']);
function verifyStatus(status,session,now) {
 if(!status||status.paymentAllowed!==true||status.state!=='PAYMENT_SIGNATURE_REQUIRED'||status.paid!==false||status.reserved!==true||!status.provenance?.finalized)fail('canonical_invoice_not_ready');
 if(!ID.test(status.orderId)||!ID.test(status.invoiceId)||!ID.test(status.merchantId)||!ADDRESS.test(status.seller)||!ADDRESS.test(status.buyer)||!/^([1-9][0-9]*)$/.test(String(status.total)))fail('invalid_payment_economics');
 if(status.buyer!==session.address||status.asset!==ZERO||status.provenance.chainId!==session.config.chainId)fail('not_approved_native_420_route');
 if(!['PaymentRouter420','CanonicalPayQuote420','SettlementRouter420','MarketPaySettlementAdapter420'].every(n=>session.config.contracts[n]?.verified))fail('approved_pay_router_missing');
 if(now<=0)fail('invalid_time');
}
function assertBinding(session,name) {
 const binding=session.config.contracts[name];
 if(!binding?.verified||!ADDRESS.test(binding.address.toLowerCase()))fail('unapproved_pay_binding');
 return binding.address;
}
async function finalizedRead(session,checked,name,iface,method,args) {
 const to=assertBinding(session,name);
 const data=iface.encodeFunctionData(method,args);
 const result=await session.provider.request({method:'eth_call',params:[{to,data},checked.tag]});
 return iface.decodeFunctionResult(method,result);
}
async function verifyInvoiceOrderPayout(session,status,checked,now) {
 const invoice=(await finalizedRead(session,checked,'InvoiceRegistry420',invoiceABI,'getInvoice',[status.invoiceId]))[0];
 const assetPolicy=session.config.nativePayment;
 if(assetPolicy?.approved!==true||!ID.test(assetPolicy.native420AcceptedAssetsHash)||assetPolicy.native420AcceptedAssetsHash===ZERO32)fail('approved_native_asset_policy_missing');
 if(!invoice.active||invoice.merchantId!==status.merchantId||invoice.merchant.toLowerCase()!==status.seller||invoice.amount.toString()!==String(status.total)||invoice.currency.toLowerCase()!=='0x343230'||Number(invoice.mode)!==0||Number(invoice.acceptance)<1||invoice.partialPayments||Number(invoice.expiresAt)<=Math.floor(now/1000)||invoice.acceptedAssetsHash!==assetPolicy.native420AcceptedAssetsHash||invoice.settlementPlanHash!==ZERO32||invoice.tipPolicyHash!==ZERO32)fail('canonical_invoice_mismatch');
 const order=(await finalizedRead(session,checked,'OrderRegistry420',orderABI,'getOrder',[status.orderId]))[0];
 if(Number(order.status)!==1||order.buyer.toLowerCase()!==status.buyer||order.seller.toLowerCase()!==status.seller||order.paymentAsset.toLowerCase()!==ZERO||order.totalAmount.toString()!==String(status.total))fail('canonical_order_mismatch');
 const adapter=assertBinding(session,'MarketPaySettlementAdapter420').toLowerCase();
 const pinned=(await finalizedRead(session,checked,'OrderRegistry420',orderABI,'orderGuard',[status.orderId]))[0].toLowerCase();
 const guard=await finalizedRead(session,checked,'InvoiceRegistry420',invoiceABI,'guardedInvoices',[status.invoiceId]);
 const derived=(await finalizedRead(session,checked,'MarketPaySettlementAdapter420',adapterABI,'invoiceIdForOrder',[status.orderId]))[0];
 const bound=(await finalizedRead(session,checked,'MarketPaySettlementAdapter420',adapterABI,'invoiceOrder',[status.invoiceId]))[0];
 if(pinned!==adapter||guard.guard.toLowerCase()!==adapter||guard.codeHash!==session.config.contracts.MarketPaySettlementAdapter420.codeHash||guard.merchant.toLowerCase()!==status.seller||guard.payer.toLowerCase()!==status.buyer||guard.asset.toLowerCase()!==ZERO||guard.amount.toString()!==String(status.total)||derived!==status.invoiceId||bound!==status.orderId)fail('guarded_invoice_mismatch');
 if((await finalizedRead(session,checked,'InvoiceRegistry420',invoiceABI,'isClosed',[status.invoiceId]))[0]||(await finalizedRead(session,checked,'InvoiceRegistry420',invoiceABI,'paidAmount',[status.invoiceId]))[0]!==0n||(await finalizedRead(session,checked,'PaymentRegistry420',paymentABI,'checkoutPaymentForInvoice',[status.invoiceId]))[0]!==ZERO32)fail('invoice_already_paid_or_closed');
 const payout=await finalizedRead(session,checked,'MerchantRegistry420',merchantABI,'currentPayout',[status.merchantId]);
 const recipient=payout[0].toLowerCase();
 if(!ADDRESS.test(recipient)||recipient===ZERO||Number(payout[1])<1||payout[2]!==ZERO32)fail('canonical_payout_unavailable');
 return recipient;
}
async function guardSend(session,checked,transaction) {
 if(checked.epoch!==session.epoch||checked.address!==session.address)fail('wallet_changed');
 await session.provider.request({method:'eth_call',params:[transaction,checked.tag]});
 await session.provider.request({method:'eth_call',params:[transaction,'latest']});
 if(BigInt(await session.provider.request({method:'eth_chainId'}))!==BigInt(session.config.chainId)||(await session.provider.request({method:'eth_accounts'}))[0]?.toLowerCase()!==checked.address)fail('wallet_changed');
 if(checked.epoch!==session.epoch||checked.address!==session.address)fail('wallet_changed');
 const txHash=await session.provider.request({method:'eth_sendTransaction',params:[transaction]});
 if(!ID.test(txHash)||checked.epoch!==session.epoch)fail('invalid_transaction_response');
 return txHash;
}
export async function payNative420Invoice(session,status,{now=Date.now,nonceBytes,approve=()=>false}={}) {
 if(session.pending)fail('wallet_busy');
 verifyStatus(status,session,now());
 const nonce=nonceBytes??crypto.getRandomValues(new Uint8Array(32));
 if(!(nonce instanceof Uint8Array)||nonce.length!==32)fail('invalid_nonce');
 const payerNonce=BigInt('0x'+[...nonce].map(x=>x.toString(16).padStart(2,'0')).join('')).toString();
 if(payerNonce==='0')fail('invalid_nonce');
 session.pending=true;
 try {
   const checked=await session.verify();
   const recipient=await verifyInvoiceOrderPayout(session,status,checked,now());
   const quotedAt=checked.blockTimestamp;
   if(!Number.isSafeInteger(quotedAt)||quotedAt<=0||now()/1000-quotedAt>30||quotedAt>now()/1000+5)fail('finalized_quote_stale');
   const expectedAssets=(await finalizedRead(session,checked,'CanonicalPayQuote420',quoteABI,'nativeAcceptedAssetsHash',[]))[0];
   if(expectedAssets!==session.config.nativePayment.native420AcceptedAssetsHash)fail('native_asset_policy_changed');
   const q=(await finalizedRead(session,checked,'CanonicalPayQuote420',quoteABI,'quoteNative',[status.invoiceId,status.buyer,payerNonce,quotedAt]))[0];
   if(!ID.test(q.quoteId)||q.quoteId===ZERO32||q.merchant.toLowerCase()!==status.seller||q.recipient.toLowerCase()!==recipient||q.amount.toString()!==String(status.total)||Number(q.expiresAt)<=now()/1000)fail('canonical_quote_mismatch');
   const args=[status.invoiceId,status.buyer,status.seller,ZERO,String(status.total),ZERO,String(status.total),q.quoteId,payerNonce];
   const paymentId=(await finalizedRead(session,checked,'PaymentRegistry420',paymentABI,'derivePaymentId',args))[0];
   if(!ID.test(paymentId)||paymentId===ZERO32)fail('payment_id_invalid');
   if(Number((await finalizedRead(session,checked,'PaymentRegistry420',paymentABI,'getPayment',[paymentId]))[0].status)!==0||(await finalizedRead(session,checked,'PaymentRouter420',routerABI,'usedCheckoutNonces',[status.buyer,payerNonce]))[0])fail('payment_replay');
   const tx={from:checked.address,to:assertBinding(session,'PaymentRouter420'),data:routerABI.encodeFunctionData('payNativeInvoice',[status.invoiceId,payerNonce,quotedAt,q.quoteId]),value:'0x'+BigInt(status.total).toString(16)};
   if(!await approve({action:'atomic_native_invoice_checkout',payer:status.buyer,seller:status.seller,recipient,asset:ZERO,amount:String(status.total),chainId:session.config.chainId,target:tx.to,paymentId,invoiceId:status.invoiceId,quoteId:q.quoteId,expiresAt:Number(q.expiresAt)}))fail('buyer_cancelled');
   if(now()/1000>=Number(q.expiresAt))fail('quote_expired');
   const transactionHash=await guardSend(session,checked,tx);
   return {paymentId,invoiceId:status.invoiceId,orderId:status.orderId,recipient,amount:String(status.total),transactionHash,state:'NATIVE_CHECKOUT_BROADCAST_NOT_FINAL',paid:false};
 } finally{session.pending=false;}
}
export async function reconcileNative420Payment(session,status,{approve=()=>false}={}) {
 if(session.pending)fail('wallet_busy');
 const intent=status?.recoveryIntent;
 if(!status?.provenance?.finalized||status.provenance.chainId!==session.config.chainId||!['PAYMENT_REPORT_PENDING','REFUND_REPORT_PENDING'].includes(status.state)||status.paid!==false||status.paymentAllowed!==false||![status.buyer,status.seller].includes(session.address)||!ID.test(status.orderId)||!ID.test(status.invoiceId)||!ID.test(status.paymentId)||status.paymentId===ZERO32||!intent)fail('recovery_unavailable');
 session.pending=true;
 try{
   const checked=await session.verify();
   const target=assertBinding(session,'MarketPaySettlementAdapter420'),data=adapterABI.encodeFunctionData('reconcilePayment',[status.orderId]);
   if(intent.chainId!==session.config.chainId||intent.contract!=='MarketPaySettlementAdapter420'||intent.target.toLowerCase()!==target.toLowerCase()||intent.method!=='reconcilePayment'||intent.data!==data||intent.requiresWalletAuthorization!==true||intent.canonicalAuthority!==false)fail('recovery_intent_mismatch');
   const inv=(await finalizedRead(session,checked,'MarketPaySettlementAdapter420',adapterABI,'invoiceIdForOrder',[status.orderId]))[0];
   const bound=(await finalizedRead(session,checked,'MarketPaySettlementAdapter420',adapterABI,'invoiceOrder',[inv]))[0];
   const checkout=(await finalizedRead(session,checked,'PaymentRegistry420',paymentABI,'checkoutPaymentForInvoice',[inv]))[0];
   if(inv!==status.invoiceId||bound!==status.orderId||checkout!==status.paymentId)fail('recovery_payment_mismatch');
   if(!await approve({action:'reconcile_market_payment_no_value',payer:status.buyer,seller:status.seller,recipient:target,asset:ZERO,amount:'0',chainId:session.config.chainId,target,paymentId:checkout,invoiceId:inv}))fail('buyer_cancelled');
   const transactionHash=await guardSend(session,checked,{from:checked.address,to:target,data,value:'0x0'});
   return {transactionHash,paymentId:checkout,state:'MARKET_RECONCILIATION_BROADCAST_NOT_FINAL',paid:false};
 }finally{session.pending=false;}
}
// The canonical quote/health/fee/settlement adapter integration is not configured
// by the Commerce web manifest. No guessed Swap quote or unsafe fallback is allowed.
export function qualifiedSwapRoute() { return {available:false,reason:'No approved executable Pay/Swap quote adapter or verified quote has been configured.'}; }
