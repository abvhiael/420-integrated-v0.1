import {Interface} from 'ethers';
import {invoiceABI,orderABI,paymentABI,adapterABI} from './native-pay.js';
const ZERO='0x'+'0'.repeat(40),ZERO32='0x'+'0'.repeat(64);
const ID=/^0x[0-9a-f]{64}$/,ADDRESS=/^0x[0-9a-f]{40}$/;
const fail=reason=>{throw Error(reason);};
const validId=x=>ID.test(x)&&x!==ZERO32;
const same=(a,b)=>typeof a==='string'&&typeof b==='string'&&a.toLowerCase()===b.toLowerCase();
export const refundABI=new Interface([
 'function payMerchantRefund(bytes32,bytes32,uint256,bytes32) payable',
 'function paymentRegistry() view returns(address)',
 'function fundedRefundExecuted(bytes32) view returns(bool)',
 'function refunds(bytes32) view returns(bytes32 paymentId,address settlementAsset,address recipient,uint256 amount,bytes32 reasonHash,uint64 createdAt)',
 'function deliveredByPayment(bytes32) view returns(uint256)',
 'function refundedByPayment(bytes32) view returns(uint256)',
 'function authorizedRefundEscrow(bytes32) view returns(uint256)'
]);
const merchantABI=new Interface(['function merchants(bytes32) view returns(address controller,bytes32 profileId,bytes32 metadataHash,uint8 status,bool active,uint32 payoutVersion)']);
const tokenABI=new Interface(['function allowance(address,address) view returns(uint256)','function approve(address,uint256) returns(bool)']);
function binding(session,name){const b=session.config.contracts[name];if(!b?.verified||!ADDRESS.test(b.address.toLowerCase()))fail('refund_authority_unavailable');return b.address;}
async function call(session,checked,target,abi,method,args=[]){
 if(checked.epoch!==session.epoch||session.now()>checked.deadline)fail('refund_wallet_changed');
 const raw=await session.provider.request({method:'eth_call',params:[{to:target,data:abi.encodeFunctionData(method,args)},checked.tag]});
 if(checked.epoch!==session.epoch||session.now()>checked.deadline)fail('refund_wallet_changed');
 return abi.decodeFunctionResult(method,raw);
}
async function review(session,plan,checked){
 const i=plan?.merchantIntent;
 if(!i||!plan.provenance?.finalized||plan.provenance.chainId!==session.config.chainId||!['PENDING_GOVERNANCE','PENDING_GOVERNANCE_OR_UNVERIFIED'].includes(plan.requestState)||plan.executed!==false||!same(plan.seller,checked.address)||!validId(plan.refundId)||plan.refundId!=='0x'+plan.requestId||!validId(plan.paymentId)||!validId(plan.orderId)||!validId(plan.invoiceId)||!validId(plan.merchantId)||!validId(plan.reasonHash)||!ADDRESS.test(plan.recipient)||!ADDRESS.test(plan.settlementAsset)||typeof plan.amount!=='string'||! /^[1-9][0-9]{0,77}$/.test(plan.amount)||BigInt(plan.amount)>=2n**256n)fail('unsafe_refund_plan');
 const target=binding(session,'RefundManager420'),pay=binding(session,'PaymentRegistry420'),asset=plan.settlementAsset,amount=BigInt(plan.amount);
 const args=[plan.refundId,plan.paymentId,plan.amount,plan.reasonHash];
 const data=refundABI.encodeFunctionData('payMerchantRefund',args),value=asset===ZERO?amount:0n;
 if(i.contract!=='RefundManager420'||i.method!=='payMerchantRefund'||i.chainId!==session.config.chainId||!same(i.target,target)||i.requiresWalletAuthorization!==true||i.canonicalAuthority!==false||i.data!==data||JSON.stringify(i.args)!==JSON.stringify(args)||i.value!==value.toString())fail('refund_intent_mismatch');
 const r=(name,abi,method,args)=>call(session,checked,binding(session,name),abi,method,args);
 const order=(await r('OrderRegistry420',orderABI,'getOrder',[plan.orderId]))[0];
 const payment=(await r('PaymentRegistry420',paymentABI,'getPayment',[plan.paymentId]))[0];
 const invoice=(await r('InvoiceRegistry420',invoiceABI,'getInvoice',[plan.invoiceId]))[0];
 const merchant=await r('MerchantRegistry420',merchantABI,'merchants',[plan.merchantId]);
 const derived=(await r('MarketPaySettlementAdapter420',adapterABI,'invoiceIdForOrder',[plan.orderId]))[0];
 const invoiceOrder=(await r('MarketPaySettlementAdapter420',adapterABI,'invoiceOrder',[plan.invoiceId]))[0];
 const checkout=(await r('PaymentRegistry420',paymentABI,'checkoutPaymentForInvoice',[plan.invoiceId]))[0];
 const guard=(await r('OrderRegistry420',orderABI,'orderGuard',[plan.orderId]))[0];
 const managerRegistry=(await call(session,checked,target,refundABI,'paymentRegistry'))[0];
 const refund=await call(session,checked,target,refundABI,'refunds',[plan.refundId]);
 const executed=(await call(session,checked,target,refundABI,'fundedRefundExecuted',[plan.refundId]))[0];
 const delivered=(await call(session,checked,target,refundABI,'deliveredByPayment',[plan.paymentId]))[0];
 const recorded=(await call(session,checked,target,refundABI,'refundedByPayment',[plan.paymentId]))[0];
 const escrow=(await call(session,checked,target,refundABI,'authorizedRefundEscrow',[plan.paymentId]))[0];
 if(![1,2,3,4,6].includes(Number(order.status))||!same(order.buyer,plan.recipient)||!same(order.seller,checked.address)||!same(order.paymentAsset,asset)||!same(guard,binding(session,'MarketPaySettlementAdapter420'))||derived!==plan.invoiceId||invoiceOrder!==plan.orderId||checkout!==plan.paymentId||Number(order.status)!==1&&order.paymentRef!==plan.paymentId||payment.invoiceId!==plan.invoiceId||!same(payment.payer,plan.recipient)||!same(payment.merchant,checked.address)||!same(payment.settlementAsset,asset)||payment.settlementAmount!==order.totalAmount||!validId(payment.receiptHash)||![5,7].includes(Number(payment.status))||!invoice.active||invoice.merchantId!==plan.merchantId||!same(invoice.merchant,checked.address)||invoice.amount!==order.totalAmount||BigInt(invoice.refundUntil)<BigInt(checked.blockTimestamp)||!merchant.active||!same(merchant.controller,checked.address)||!same(managerRegistry,pay)||refund.paymentId!==ZERO32||executed||escrow!==0n||delivered!==payment.refundedAmount||recorded!==delivered||amount>payment.settlementAmount+payment.tipAmount-payment.refundedAmount)fail('canonical_refund_mismatch');
 return {target,asset,amount,tx:{from:checked.address,to:target,data,value:'0x'+value.toString(16)}};
}
export async function submitMerchantRefund(session,plan,{approve=()=>false,allowanceOnly=false}={}){
 if(session.pending)fail('wallet_busy');
 session.pending=true;
 try{
   const checked=await session.verify(),r=await review(session,plan,checked);
   let tx=r.tx;
   if(r.asset!==ZERO){
     const allowance=(await call(session,checked,r.asset,tokenABI,'allowance',[checked.address,r.target]))[0];
     if(allowanceOnly){
       if(allowance>=r.amount)fail('refund_allowance_already_sufficient');
       // No unlimited approvals or automatic follow-up transfer.
       tx={from:checked.address,to:r.asset,data:tokenABI.encodeFunctionData('approve',[r.target,r.amount]),value:'0x0'};
     }else if(allowance<r.amount)fail('refund_exact_token_allowance_required');
   }else if(allowanceOnly)fail('native_refund_no_allowance');
   if(!await approve({action:allowanceOnly?'approve_exact_refund_token_allowance':'merchant_funded_refund',chainId:session.config.chainId,refundId:plan.refundId,paymentId:plan.paymentId,orderId:plan.orderId,recipient:plan.recipient,asset:r.asset,amount:r.amount.toString(),target:tx.to,refundManager:r.target}))fail('merchant_cancelled');
   // Reverify after the human review; preserve exact reviewed calldata.
   const latest=await session.verify();
   const reviewed=await review(session,plan,latest);
   if(!same(reviewed.target,r.target)||reviewed.tx.data!==r.tx.data||reviewed.tx.value!==r.tx.value||latest.epoch!==checked.epoch)fail('refund_authority_changed');
   const result=await session.provider.request({method:'eth_call',params:[tx,'latest']});
   if(allowanceOnly&&!tokenABI.decodeFunctionResult('approve',result)[0])fail('refund_allowance_failed');
   if(BigInt(await session.provider.request({method:'eth_chainId'}))!==BigInt(session.config.chainId)||(await session.provider.request({method:'eth_accounts'}))[0]?.toLowerCase()!==checked.address||checked.epoch!==session.epoch||session.now()>latest.deadline)fail('refund_wallet_changed');
   const hash=await session.provider.request({method:'eth_sendTransaction',params:[tx]});
   if(!validId(hash)||checked.epoch!==session.epoch)fail('refund_broadcast_unverified');
   return {transactionHash:hash,refundId:plan.refundId,state:allowanceOnly?'ALLOWANCE_BROADCAST_NOT_FINAL':'REFUND_BROADCAST_NOT_FINAL',fundsReturned:false};
 }finally{session.pending=false;}
}
