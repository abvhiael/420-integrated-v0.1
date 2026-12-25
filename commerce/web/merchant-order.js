import {Interface} from 'ethers';
import {invoiceABI,orderABI,adapterABI,quoteABI,paymentABI} from './native-pay.js';
import {stateABIs} from './core/wallet.js';
const ID=/^0x[a-f0-9]{64}$/,ZERO='0x'+'0'.repeat(64),ZERO_ADDRESS='0x'+'0'.repeat(40);
export const merchantOrderABI=new Interface(['function cancelOrder(bytes32)','function recordFulfillment(bytes32,bytes32)']);
export const issueInvoiceABI=new Interface(['function createMerchantInvoice(bytes32,tuple(bytes32 merchantId,address merchant,bytes32 metadataHash,bytes3 currency,uint256 amount,uint64 expiresAt,uint64 refundUntil,uint8 mode,uint8 acceptance,bool partialPayments,uint16 quoteMaxSlippageBps,bytes32 acceptedAssetsHash,bytes32 settlementPlanHash,bytes32 tipPolicyHash,bool active))']);
const merchantABI=new Interface(stateABIs.MerchantRegistry420);
const fail=()=>{throw Error('Merchant order action no longer safe or authorized');};
export async function submitMerchantOrderAction(session,plan,review,{now=Date.now,approve=()=>false}={}){
 if(!session?.address||session.pending||!plan||!review||plan.seller!==session.address||plan.action!==review.action||plan.orderId!==review.orderId||plan.merchantId!==review.merchantId||plan.buyer!==review.buyer||plan.asset!==review.asset||String(plan.total)!==String(review.total)||!ID.test(plan.orderId)||!ID.test(plan.merchantId)||!Number.isSafeInteger(plan.expiresAt)||plan.expiresAt<=now()||plan.expiresAt>now()+60000||!plan.provenance?.finalized||plan.provenance.chainId!==session.config.chainId)fail();
 const action=plan.action,i=plan.intent,invoice=action==='createMerchantInvoice',fulfill=action==='recordFulfillment';
 if(!invoice&&!fulfill&&action!=='cancelOrder')fail();
 const target=invoice?'InvoiceRegistry420':'OrderRegistry420',binding=session.config.contracts[target],abi=invoice?issueInvoiceABI:merchantOrderABI;
 if(!binding?.verified||!i||i.contract!==target||i.method!==action||i.chainId!==session.config.chainId||i.target?.toLowerCase()!==binding.address.toLowerCase()||i.requiresWalletAuthorization!==true||i.canonicalAuthority!==false||!Array.isArray(i.args))fail();
 session.pending=true;
 try{
   const checked=await session.verify(),request=(method,params)=>session.provider.request({method,params});
   const read=async(name,iface,method,args)=>{const b=session.config.contracts[name];if(!b?.verified)fail();return iface.decodeFunctionResult(method,await request('eth_call',[{to:b.address,data:iface.encodeFunctionData(method,args)},checked.tag]));};
   const merchant=await read('MerchantRegistry420',merchantABI,'merchants',[plan.merchantId]);
   const order=(await read('OrderRegistry420',orderABI,'getOrder',[plan.orderId]))[0];
   if(!merchant.active||merchant.controller.toLowerCase()!==checked.address||order.seller.toLowerCase()!==checked.address||order.buyer.toLowerCase()!==plan.buyer||order.paymentAsset.toLowerCase()!==plan.asset||order.totalAmount.toString()!==String(plan.total)||Number(order.status)!==(fulfill?2:1))fail();
   let args;
   if(invoice){
     if(plan.asset!==ZERO_ADDRESS||!ID.test(plan.invoiceId)||!Number.isSafeInteger(plan.invoiceExpiresAt)||!Number.isSafeInteger(plan.refundUntil)||plan.invoiceExpiresAt<=now()/1000||plan.invoiceExpiresAt>now()/1000+7*86400+120||plan.refundUntil<plan.invoiceExpiresAt||plan.refundUntil-plan.invoiceExpiresAt!==review.refundWindowSeconds||Math.abs(plan.invoiceExpiresAt-now()/1000-review.expiresInSeconds)>120)fail();
     const derived=(await read('MarketPaySettlementAdapter420',adapterABI,'invoiceIdForOrder',[plan.orderId]))[0],bound=(await read('MarketPaySettlementAdapter420',adapterABI,'invoiceOrder',[derived]))[0];
     const guard=await read('InvoiceRegistry420',invoiceABI,'guardedInvoices',[derived]),pinned=(await read('OrderRegistry420',orderABI,'orderGuard',[plan.orderId]))[0];
     const adapter=session.config.contracts.MarketPaySettlementAdapter420;
     if(derived!==plan.invoiceId||bound!==plan.orderId||pinned.toLowerCase()!==adapter.address.toLowerCase()||guard.guard.toLowerCase()!==adapter.address.toLowerCase()||guard.codeHash!==adapter.codeHash||guard.merchant.toLowerCase()!==checked.address||guard.payer.toLowerCase()!==plan.buyer||guard.asset.toLowerCase()!==ZERO_ADDRESS||guard.amount.toString()!==String(plan.total))fail();
     const existing=(await read('InvoiceRegistry420',invoiceABI,'getInvoice',[derived]))[0];
     if(existing.active||existing.merchant.toLowerCase()!==ZERO_ADDRESS||(await read('InvoiceRegistry420',invoiceABI,'isClosed',[derived]))[0]||(await read('InvoiceRegistry420',invoiceABI,'paidAmount',[derived]))[0]!==0n||(await read('PaymentRegistry420',paymentABI,'checkoutPaymentForInvoice',[derived]))[0]!==ZERO)fail();
     const assets=(await read('CanonicalPayQuote420',quoteABI,'nativeAcceptedAssetsHash',[]))[0];
     if(!ID.test(assets)||assets===ZERO||session.config.nativePayment?.approved!==true||assets!==session.config.nativePayment.native420AcceptedAssetsHash)fail();
     args=[derived,[plan.merchantId,checked.address,ZERO,'0x343230',String(plan.total),plan.invoiceExpiresAt,plan.refundUntil,0,1,false,0,assets,ZERO,ZERO,true]];
   }else if(fulfill){
     if(!ID.test(review.fulfillmentHash)||review.fulfillmentHash===ZERO||plan.fulfillmentHash!==review.fulfillmentHash)fail();
     args=[plan.orderId,review.fulfillmentHash];
   }else args=[plan.orderId];
   const data=abi.encodeFunctionData(action,args);
   if(data!==i.data||data!==abi.encodeFunctionData(action,i.args))fail();
   const tx={from:checked.address,to:binding.address,data,value:'0x0'};
   await request('eth_call',[tx,checked.tag]);await request('eth_call',[tx,'latest']);
   if(!await approve({action,orderId:plan.orderId,merchant:checked.address,buyer:plan.buyer,asset:plan.asset,total:plan.total,target:binding.address,invoiceId:plan.invoiceId,invoiceExpiresAt:plan.invoiceExpiresAt,refundUntil:plan.refundUntil,fulfillmentHash:plan.fulfillmentHash,value:'0'}))throw Error('merchant_cancelled');
   if(checked.epoch!==session.epoch||checked.address!==session.address||now()>=plan.expiresAt||BigInt(await request('eth_chainId',[]))!==BigInt(session.config.chainId)||(await request('eth_accounts',[]))[0]?.toLowerCase()!==checked.address)fail();
   await request('eth_call',[tx,'latest']);
   if(checked.epoch!==session.epoch||checked.address!==session.address||now()>=plan.expiresAt)fail();
   const transactionHash=await request('eth_sendTransaction',[tx]);if(!ID.test(transactionHash)||checked.epoch!==session.epoch)fail();
   return {transactionHash,finalized:false,state:'MERCHANT_ACTION_BROADCAST_NOT_FINAL'};
 }finally{session.pending=false;}
}
