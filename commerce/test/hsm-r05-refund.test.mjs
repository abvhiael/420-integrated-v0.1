import test from 'node:test';
import assert from 'node:assert/strict';
import {Interface} from 'ethers';
import {Database} from '../src/database.mjs';
import {refundReadABI,ABIS} from '../src/authority.mjs';
import {setup,checkout,buyer,seller,attacker,b32,NOW} from './fixtures.mjs';
async function ready(t,{tip='0',completed=false}={}){
 const f=setup();t.after(()=>f.close());
 const {store,attempt,order}=await checkout(f);
 order.status=completed?'4':'2';order.paymentRef=b32(901);f.orders.set(attempt.orderId,order);
 f.invoices.set(b32(900),{active:true,merchantId:b32(1),merchant:seller.address.toLowerCase(),amount:'100',currency:'0x343230',mode:'0',acceptance:'1',partialPayments:false,expiresAt:String(NOW/1000+1000),refundUntil:String(NOW/1000+2000)});
 const payment={invoiceId:b32(900),payer:buyer.address.toLowerCase(),merchant:seller.address.toLowerCase(),settlementAsset:order.paymentAsset,settlementAmount:'100',tipAmount:tip,receiptHash:b32(55),status:'5',refundedAmount:'0'};
 f.payments.set(b32(901),payment);
 const evidence=new Map();
 let delivered='0',escrow='0',recorded='0';
 f.source.blockTimestamp=NOW/1000;
 f.source.deliveredRefund=async()=>delivered;
 f.source.refundEscrow=async()=>escrow;
 f.source.refundRecorded=async()=>recorded;
 f.source.fundedRefund=async id=>evidence.get(id)??{executed:false,record:{paymentId:b32(0)}};
 f.source.transaction=(contract,method,args)=>({contract,method,args,chainId:'420',target:contract==='RefundManager420'?'0x'+'88'.repeat(20):f.contracts[contract].address,data:new Interface(contract==='RefundManager420'?refundReadABI:ABIS[contract]).encodeFunctionData(method,args),canonicalAuthority:false,requiresWalletAuthorization:true});
 const remedy=(amount,reasonHash=b32(404),actor=seller.address)=>f.service.merchantRemedy(actor,store.store_id,attempt.attemptId,'refund',{amount,reasonHash});
 const refundList=()=>f.service.merchantRefunds(seller.address,store.store_id);
 const state=()=>f.service.status(buyer.address,attempt.attemptId);
 const stats=()=>f.service.merchantAnalytics(seller.address,store.store_id);
 const setAccounting=(auth,payout,held='0',record=payout)=>{payment.refundedAmount=auth;payment.status=BigInt(auth)===100n+BigInt(tip)?'6':auth==='0'?'5':'7';delivered=payout;escrow=held;recorded=record;f.source.blockNumber++;f.source.blockHash=b32(f.source.blockNumber);};
 const setProof=(proposal,executed=true)=>evidence.set(proposal.refundId,{executed,record:{paymentId:proposal.paymentId,settlementAsset:proposal.settlementAsset,recipient:proposal.recipient,amount:proposal.amount,reasonHash:proposal.reasonHash}});
 return {f,store,attempt,order,payment,evidence,remedy,refundList,state,stats,setAccounting,setProof};
}
test('HSM-R05 same durable request ID supports merchant and independently authorized governance path',async t=>{
 const x=await ready(t);const p=(await x.remedy('40')).proposal;
 assert.equal(p.merchantIntent.method,'payMerchantRefund');assert.equal(p.merchantIntent.value,'0');
 assert.deepEqual(p.merchantIntent.args,[p.refundId,p.paymentId,'40',p.reasonHash]);
 assert.equal(p.governanceIntents.authorize.method,'applyRefund');assert.equal(p.governanceIntents.execute,undefined);
 assert.equal(p.transferExecuted,false);
 x.setAccounting('40','0');
 const funded=(await x.remedy('40')).proposal;assert.equal(funded.refundId,p.refundId);
 assert.equal(funded.merchantIntent,null);assert.equal(funded.governanceIntents.authorize,undefined);
 assert.equal(funded.governanceIntents.fund.args[2],'40');assert.equal(funded.governanceIntents.execute,undefined);
 x.setAccounting('40','0','15');
 const deficit=(await x.remedy('40')).proposal;assert.equal(deficit.governanceIntents.fund.args[2],'25');assert.equal(deficit.governanceIntents.unwind.args[2],'15');
 x.setAccounting('40','0','40');
 const execution=(await x.remedy('40')).proposal;assert.equal(execution.governanceIntents.fund,undefined);assert.equal(execution.governanceIntents.execute.args[0],p.refundId);
 assert.equal((await x.refundList()).items[0].fundsReturned,false);
});
test('HSM-R05 delivered request budget is reclaimed durably and a duplicate full refund cannot create a new ID',async t=>{
 const x=await ready(t);const p=(await x.remedy('40')).proposal;
 x.setAccounting('40','40');x.setProof(p);
 assert.equal((await x.refundList()).items[0].state,'PARTIAL_FUNDED_REFUND_FINALIZED');
 const db=new Database(x.f.file);
 try{assert.equal(db.get('SELECT funds_returned FROM refund_reconciliations WHERE request_id=?',p.requestId).funds_returned,1);assert.equal(db.get('SELECT MAX(version) AS version FROM migrations').version,10);}finally{db.close();}
 const second=(await x.remedy('60',b32(405))).proposal;
 assert.notEqual(second.refundId,p.refundId);
 x.setAccounting('100','100');x.setProof(second);
 const again=(await x.remedy('60',b32(405))).proposal;
 assert.equal(again.refundId,second.refundId);assert.equal(again.merchantIntent,undefined);
 assert.equal((await x.refundList()).items.every(r=>r.fundsReturned),true);
 assert.equal(x.f.db.get('SELECT COUNT(*) AS n FROM refund_requests').n,2);
});
test('HSM-R05 concurrent duplicate and distinct requests cannot overbook remaining local budget',async t=>{
 const x=await ready(t);
 const dup=await Promise.all([x.remedy('30'),x.remedy('30')]);assert.equal(dup[0].proposal.refundId,dup[1].proposal.refundId);
 const result=await Promise.allSettled([x.remedy('50',b32(405)),x.remedy('50',b32(406))]);
 assert.equal(result.filter(r=>r.status==='fulfilled').length,1);
 assert.equal(result.find(r=>r.status==='rejected').reason.code,'refund_pending_exceeds_available');
 await assert.rejects(()=>x.remedy('1',b32(407),attacker.address),e=>e.code==='forbidden');
});
test('HSM-R05 tip-inclusive analytics preserves unknown and authorization-only delivery',async t=>{
 const x=await ready(t,{tip:'10'});
 x.setAccounting('100','0');let s=await x.state();assert.equal(s.grossPaidBaseUnits,'110');assert.equal(s.refundRemainingBaseUnits,'10');assert.equal(s.refundDeliveryState,'AUTHORIZED_NOT_DELIVERED');
 let a=await x.stats();assert.equal(a.byAsset[x.order.paymentAsset].netBaseUnits,'110');assert.equal(a.byAsset[x.order.paymentAsset].refundedBaseUnits,'0');
 delete x.f.source.deliveredRefund;
 s=await x.state();assert.equal(s.refundedBaseUnits,null);assert.equal(s.refundDeliveryState,'UNKNOWN');
 a=await x.stats();assert.equal(a.byAsset[x.order.paymentAsset].netBaseUnits,null);assert.equal(a.byAsset[x.order.paymentAsset].refundedBaseUnits,null);assert.equal(a.totals.unknownRefundDelivery,1);
});
test('HSM-R05 completed order can receive a full tip-inclusive refund without requesting Market reopening',async t=>{
 const x=await ready(t,{tip:'10',completed:true});const p=(await x.remedy('110')).proposal;
 x.setAccounting('110','110');x.setProof(p);
 const s=await x.state();assert.equal(s.state,'COMPLETED');assert.equal(s.reserved,false);assert.equal(s.recoveryIntent,null);assert.equal(s.refundedBaseUnits,'110');
 const item=(await x.refundList()).items[0];assert.equal(item.state,'FUNDS_RETURNED_COMPLETED_ORDER_TERMINAL');assert.equal(item.marketReported,false);assert.equal(item.fundsReturned,true);
 assert.equal((await x.stats()).byAsset[x.order.paymentAsset].netBaseUnits,'0');
});
test('HSM-R05 record-only authorization is not delivered, cannot be reissued using the same ID',async t=>{
 const x=await ready(t);const p=(await x.remedy('20')).proposal;
 x.setAccounting('20','0','0','20');x.setProof(p,false);
 const item=(await x.refundList()).items[0];assert.equal(item.state,'RECORDED_NOT_DELIVERED');assert.equal(item.fundsReturned,false);
 const again=(await x.remedy('20')).proposal;assert.equal(again.refundId,p.refundId);assert.equal(again.merchantIntent,undefined);assert.equal(again.governanceIntents,undefined);
});
test('HSM-R05 exact proof must match delivery, recipient and finalized block; stale observation rejected',async t=>{
 const x=await ready(t);const p=(await x.remedy('20')).proposal;
 x.setAccounting('20','0');x.setProof(p);
 await assert.rejects(()=>x.refundList(),e=>e.code==='refund_delivery_unverified');
 x.setAccounting('20','20');await x.refundList();
 x.f.source.blockNumber--;await assert.rejects(()=>x.refundList(),e=>e.code==='refund_snapshot_regression');
 x.f.source.blockNumber+=2;x.f.source.blockHash=b32(x.f.source.blockNumber);
 x.evidence.get(p.refundId).record.recipient=attacker.address.toLowerCase();
 await assert.rejects(()=>x.refundList(),e=>e.code==='refund_proof_mismatch');
});
