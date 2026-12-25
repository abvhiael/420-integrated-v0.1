import test from 'node:test';
import assert from 'node:assert/strict';
import {Interface,keccak256,toUtf8Bytes} from 'ethers';
import {submitMerchantRefund,refundABI} from '../merchant-refund.js';
import {invoiceABI,orderABI,paymentABI,adapterABI} from '../native-pay.js';
import {receiptLabel} from '../public-core.js';
import {validateConfig} from '../core/wallet.js';
import {canonicalVersionResult} from '../../src/authority-spec.mjs';
import {fixture} from './fixture.mjs';
const addr=n=>'0x'+n.toString(16).padStart(40,'0'),word=n=>'0x'+n.toString(16).padStart(64,'0'),ZERO=addr(0),Z32=word(0);
const buyer=addr(10),seller=addr(11),other=addr(12),merchantId=word(20),orderId=word(21),invoiceId=word(22),paymentId=word(23),refundId=word(24),reasonHash=word(25),now=1800000000000;
const merchant=new Interface(['function merchants(bytes32) view returns(address controller,bytes32 profileId,bytes32 metadataHash,uint8 status,bool active,uint32 payoutVersion)']);
const tokenABI=new Interface(['function allowance(address,address) view returns(uint256)','function approve(address,uint256) returns(bool)']);
function setup(options={}){
 const asset=options.token?addr(70):ZERO,amount='60';
 const contracts=Object.fromEntries(['OrderRegistry420','PaymentRegistry420','InvoiceRegistry420','MerchantRegistry420','MarketPaySettlementAdapter420','RefundManager420'].map((n,i)=>[n,{address:addr(i+30),verified:true}]));
 const target=contracts.RefundManager420.address,adapter=contracts.MarketPaySettlementAdapter420.address,args=[refundId,paymentId,amount,reasonHash];
 const plan={requestId:refundId.slice(2),requestState:'PENDING_GOVERNANCE',refundId,orderId,paymentId,invoiceId,merchantId,seller,recipient:buyer,settlementAsset:asset,amount,reasonHash,executed:false,provenance:{chainId:'420',finalized:true},merchantIntent:{chainId:'420',contract:'RefundManager420',method:'payMerchantRefund',target,args,data:refundABI.encodeFunctionData('payMerchantRefund',args),value:asset===ZERO?amount:'0',requiresWalletAuthorization:true,canonicalAuthority:false}};
 const calls=[];
 const provider={request:async({method,params=[]})=>{
   calls.push({method,params});
   if(method==='eth_chainId')return options.chain??'0x1a4';
   if(method==='eth_accounts')return [options.account??seller];
   if(method==='eth_sendTransaction')return word(99);
   if(method!=='eth_call')throw Error('unexpected_method');
   const tx=params[0],data=tx.data;
   if(params[1]==='latest'){if(options.revert)throw Error('simulation_reverted');return tx.to===asset&&asset!==ZERO?tokenABI.encodeFunctionResult('approve',[!options.approveFails]):'0x';}
   const name=Object.keys(contracts).find(n=>contracts[n].address===tx.to);
   const abi=({OrderRegistry420:orderABI,PaymentRegistry420:paymentABI,InvoiceRegistry420:invoiceABI,MerchantRegistry420:merchant,MarketPaySettlementAdapter420:adapterABI,RefundManager420:refundABI})[name]??tokenABI;
   const fn=abi.parseTransaction({data}).name;
   const values={
     getOrder:[[word(26),1,buyer,seller,1,asset,100,word(27),paymentId,Z32,Z32,options.orderStatus??4,1,2]],
     getPayment:[[invoiceId,options.payer??buyer,seller,asset,100,asset,100,word(28),1,word(29),10,options.authorized??20,options.paymentStatus??7]],
     getInvoice:[[merchantId,seller,Z32,'0x343230',100,now/1000+1000,options.expired?now/1000-1:now/1000+2000,0,1,false,0,word(31),Z32,Z32,true]],
     merchants:[options.controller??seller,Z32,Z32,1,!options.inactive,1],
     invoiceIdForOrder:[invoiceId],invoiceOrder:[options.wrongOrder?word(98):orderId],checkoutPaymentForInvoice:[options.wrongPayment?word(98):paymentId],
     orderGuard:[adapter],paymentRegistry:[options.wrongRegistry?other:contracts.PaymentRegistry420.address],
     refunds:[options.replay?paymentId:Z32,ZERO,ZERO,0,Z32,0],fundedRefundExecuted:[!!options.replay],
     deliveredByPayment:[options.delivered??20],refundedByPayment:[options.recorded??20],authorizedRefundEscrow:[options.escrow??0],allowance:[options.allowance??0]
   };
   if(!values[fn])throw Error('unhandled '+fn);
   return abi.encodeFunctionResult(fn,values[fn]);
 }};
 const session={address:seller,epoch:0,pending:false,provider,config:{chainId:'420',contracts},now:()=>now,verify:async()=>({epoch:session.epoch,address:session.address,tag:{blockHash:word(100),requireCanonical:true},blockTimestamp:now/1000,deadline:now+10000})};
 return {session,plan,calls,asset,target};
}
const sends=x=>x.calls.filter(c=>c.method==='eth_sendTransaction');
test('HSM-R05 reviewed native merchant refund sends exact value and never asserts delivery',async()=>{
 const f=setup();const r=await submitMerchantRefund(f.session,f.plan,{approve:t=>t.recipient===buyer&&t.amount==='60'});
 assert.equal(r.fundsReturned,false);assert.equal(r.state,'REFUND_BROADCAST_NOT_FINAL');assert.equal(sends(f).length,1);
 const tx=sends(f)[0].params[0];assert.equal(tx.to,f.target);assert.equal(tx.value,'0x3c');assert.equal(refundABI.parseTransaction({data:tx.data}).args[0],refundId);
});
test('HSM-R05 exact ERC20 allowance and refund separately authorized',async()=>{
 const f=setup({token:true});const r=await submitMerchantRefund(f.session,f.plan,{approve:()=>true,allowanceOnly:true});assert.equal(r.state,'ALLOWANCE_BROADCAST_NOT_FINAL');assert.equal(sends(f).length,1);
 const tx=sends(f)[0].params[0],d=tokenABI.parseTransaction({data:tx.data});assert.equal(tx.to,f.asset);assert.equal(tx.value,'0x0');assert.equal(d.args[0].toLowerCase(),f.target);assert.equal(d.args[1],60n);
 const g=setup({token:true,allowance:60});await submitMerchantRefund(g.session,g.plan,{approve:()=>true});assert.equal(sends(g)[0].params[0].to,g.target);assert.equal(sends(g)[0].params[0].value,'0x0');
 const bad=setup({token:true});await assert.rejects(()=>submitMerchantRefund(bad.session,bad.plan,{approve:()=>true}),/allowance_required/);assert.equal(sends(bad).length,0);
});
test('HSM-R05 wrong canonical identities, replay, accounting, expiry and simulation fail closed',async()=>{
 for(const options of [{wrongRegistry:true},{wrongOrder:true},{wrongPayment:true},{payer:other},{controller:other},{inactive:true},{expired:true},{replay:true},{escrow:20},{delivered:0},{recorded:0},{authorized:100,delivered:100,recorded:100},{paymentStatus:6},{orderStatus:5},{revert:true},{chain:'0x1'},{account:other}]){
   const f=setup(options);await assert.rejects(()=>submitMerchantRefund(f.session,f.plan,{approve:()=>true}),JSON.stringify(options));assert.equal(sends(f).length,0);
 }
 for(const key of ['data','target','value','chainId','requiresWalletAuthorization']){
   const f=setup();f.plan.merchantIntent[key]=key==='requiresWalletAuthorization'?false:'tampered';await assert.rejects(()=>submitMerchantRefund(f.session,f.plan,{approve:()=>true}));assert.equal(sends(f).length,0);
 }
 const f=setup();delete f.session.config.contracts.RefundManager420;await assert.rejects(()=>submitMerchantRefund(f.session,f.plan,{approve:()=>true}));assert.equal(sends(f).length,0);
});
test('HSM-R05 rejected and concurrent Wallet prompts cannot send twice',async()=>{
 const f=setup();await assert.rejects(()=>submitMerchantRefund(f.session,f.plan,{approve:()=>false}),/merchant_cancelled/);assert.equal(sends(f).length,0);
 let release;const blocked=new Promise(r=>release=r);const first=submitMerchantRefund(f.session,f.plan,{approve:()=>blocked});
 await assert.rejects(()=>submitMerchantRefund(f.session,f.plan,{approve:()=>true}),/wallet_busy/);release(true);await first;assert.equal(sends(f).length,1);
});
test('HSM-R05 optional browser RefundManager pins approved identity',()=>{
 const f=fixture();f.config.contracts.RefundManager420={address:addr(88),codeHash:f.config.registry.codeHash,verified:true,version:'1',versionResult:canonicalVersionResult('RefundManager420'),componentId:keccak256(toUtf8Bytes('420/APP/420PAY/REFUND_MANAGER')),registryVersion:[1,0,0]};
 assert.ok(validateConfig(f.config).contracts.RefundManager420);f.config.contracts.RefundManager420.componentId=word(99);assert.throws(()=>validateConfig(f.config));
});
test('HSM-R05 unknown, authorized and terminal delivery presentation',()=>{
 const b={paymentId,grossPaidBaseUnits:'110',provenance:{finalized:true},paid:false,state:'REFUND_REPORT_PENDING'};
 assert.match(receiptLabel({...b,refundDeliveryState:'UNKNOWN'}),/unknown/);assert.match(receiptLabel({...b,refundDeliveryState:'AUTHORIZED_NOT_DELIVERED'}),/not full delivery/);
 assert.match(receiptLabel({...b,refundDeliveryState:'DELIVERED',refundedBaseUnits:'110'}),/Market reconciliation pending/);
 assert.match(receiptLabel({...b,state:'COMPLETED',refundDeliveryState:'DELIVERED',refundedBaseUnits:'110'}),/remains terminal/);
});
