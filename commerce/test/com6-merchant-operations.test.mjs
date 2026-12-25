import test from 'node:test';
import assert from 'node:assert/strict';
import {setup,checkout,buyer,seller,attacker,b32} from './fixtures.mjs';

test('COM-6 tenant owner can view canonical nonfinancial order projections, but buyer and spoofed merchant cannot',async t=>{
 const f=setup();t.after(()=>f.close());const {store,attempt,order}=await checkout(f);
 f.orders.set(attempt.orderId,order);
 const view=await f.service.merchantOperations(seller.address,store.store_id);
 assert.equal(view.totalCount,1);assert.equal(view.items.length,1);
 assert.equal(view.items[0].state,'MERCHANT_INVOICE_PENDING');
 assert.equal(view.items[0].paid,false);
 assert.equal(view.items[0].orderId,attempt.orderId);
 assert.equal(view.provenance.finalized,true);
 await assert.rejects(()=>f.service.merchantOperations(buyer.address,store.store_id),e=>e.code==='forbidden');
 await assert.rejects(()=>f.service.merchantOperations(attacker.address,store.store_id),e=>e.code==='forbidden');
});
test('COM-6 dashboard shows no synthetic settlement or refund on pending order',async t=>{
 const f=setup();t.after(()=>f.close());const {store,attempt,order}=await checkout(f);
 f.orders.set(attempt.orderId,order);
 const stats=await f.service.merchantAnalytics(seller.address,store.store_id);
 assert.equal(stats.totals.orders,1);assert.equal(stats.totals.paid,0);
 assert.deepEqual(stats.byAsset[order.paymentAsset.toLowerCase()],{paidBaseUnits:'0',refundedBaseUnits:'0',netBaseUnits:'0'});
 assert.equal(stats.scope,'finalized_checkout_page_only');
 assert.equal(stats.partial,false);
 await assert.rejects(()=>f.service.merchantRemedy(seller.address,store.store_id,attempt.attemptId,'refund'),e=>e.code==='refund_not_authorized');
 await assert.rejects(()=>f.service.merchantRemedy(seller.address,store.store_id,attempt.attemptId,'dispute',{disputeHash:b32(406)}),e=>e.code==='dispute_not_eligible');
});
test('COM-6 refund and dispute handoff never mutates Pay, Market, receipt, order or balances',async t=>{
 const f=setup();t.after(()=>f.close());const {store,attempt,order}=await checkout(f);
 f.orders.set(attempt.orderId,order);
 f.invoices.set(b32(900),{active:true,merchantId:b32(1),merchant:seller.address.toLowerCase(),amount:'100',currency:'0x343230',mode:'0',acceptance:'1',partialPayments:false,expiresAt:'0'});
 order.status='2';order.paymentRef=b32(901);
 f.payments.set(b32(901),{invoiceId:b32(900),payer:buyer.address.toLowerCase(),merchant:seller.address.toLowerCase(),settlementAsset:order.paymentAsset,settlementAmount:'100',receiptHash:b32(55),status:'5',refundedAmount:'0',tipAmount:'0'});
 const data=await f.service.merchantAnalytics(seller.address,store.store_id);
 assert.equal(data.totals.paid,1);assert.equal(data.byAsset[order.paymentAsset.toLowerCase()].paidBaseUnits,'100');
 const refund=await f.service.merchantRemedy(seller.address,store.store_id,attempt.attemptId,'refund',{amount:'100',reasonHash:b32(404)});
 assert.equal(refund.executed,false);assert.equal(refund.proposal.amount,'100');assert.equal(refund.proposal.remainingAfterProposal,'0');
 assert.equal(refund.proposal.requestState,'PENDING_GOVERNANCE');
 assert.equal(f.db.get('SELECT COUNT(*) AS n FROM refund_requests').n,1);
 const repeat=await f.service.merchantRemedy(seller.address,store.store_id,attempt.attemptId,'refund',{amount:'100',reasonHash:b32(404)});
 assert.equal(repeat.proposal.requestId,refund.proposal.requestId);
 assert.equal(f.db.get('SELECT COUNT(*) AS n FROM refund_requests').n,1);
 const before=await f.service.merchantRefunds(seller.address,store.store_id);
 assert.equal(before.items[0].fundsReturned,false);
 assert.equal(before.refundAuthority,'UNBOUND_REFUND_MANAGER');
 f.source.fundedRefund=async()=>({executed:true,record:{paymentId:b32(901),settlementAsset:order.paymentAsset,recipient:buyer.address.toLowerCase(),amount:'100',reasonHash:b32(404)}});
 await assert.rejects(()=>f.service.merchantRefunds(seller.address,store.store_id),e=>e.code==='refund_pay_correlation');
 f.payments.get(b32(901)).refundedAmount='100';f.source.deliveredRefund=async()=> '100';
 const completed=await f.service.merchantRefunds(seller.address,store.store_id);
 assert.equal(completed.items[0].fundsReturned,true);
 assert.equal(completed.items[0].state,'FUNDS_RETURNED_MARKET_REPORT_PENDING');
 assert.equal(completed.items[0].marketReported,false);
 f.orders.get(attempt.orderId).status='7';
 f.source.marketRefundReported=async()=>true;
 const reconciled=await f.service.merchantRefunds(seller.address,store.store_id);
 assert.equal(reconciled.items[0].state,'FUNDED_REFUND_MARKET_RECONCILED');
 assert.equal(reconciled.items[0].marketReported,true);
 f.orders.get(attempt.orderId).status='2';
 f.source.marketRefundReported=null;
 assert.equal(completed.items[0].refundId,'0x'+refund.proposal.requestId);
 assert.equal(completed.provenance.finalized,true);
 f.source.fundedRefund=async()=>({executed:true,record:{paymentId:b32(901),settlementAsset:order.paymentAsset,recipient:attacker.address.toLowerCase(),amount:'100',reasonHash:b32(404)}});
 await assert.rejects(()=>f.service.merchantRefunds(seller.address,store.store_id),e=>e.code==='refund_proof_mismatch');
 f.source.fundedRefund=null;
 await assert.rejects(()=>f.service.merchantRefunds(attacker.address,store.store_id),e=>e.code==='forbidden');
 await assert.rejects(()=>f.service.merchantRemedy(seller.address,store.store_id,attempt.attemptId,'refund',{amount:'1',reasonHash:b32(405)}),e=>e.code==='refund_exceeds_available');
assert.equal(refund.refunded,false);assert.equal(refund.authority,'Pay.RefundManager420');
 const dispute=await f.service.merchantRemedy(seller.address,store.store_id,attempt.attemptId,'dispute',{disputeHash:b32(406)});
 assert.equal(dispute.executed,false);assert.equal(dispute.disputed,false);
 assert.equal(order.status,'2');assert.equal(f.payments.get(b32(901)).status,'5');
 await assert.rejects(()=>f.service.merchantRemedy(buyer.address,store.store_id,attempt.attemptId,'refund'),e=>e.code==='forbidden');
});
test('COM-6 optional identity, names, notifications and external analytics fail closed, without pretending verified credential',async t=>{
 const f=setup();t.after(()=>f.close());const {store}=await checkout(f);
 const adapters=await f.service.merchantIntegrations(seller.address,store.store_id);
 assert.equal(adapters.notifications.status,'LOCAL_OPT_IN_FEED_ONLY');
 assert.equal(adapters.notifications.externalDelivery,'NOT_CONFIGURED');
 assert.equal(adapters.notifications.sideEffects,false);
 assert.equal(adapters.names.status,'NOT_VERIFIED');
 assert.equal(adapters.identity.status,'NOT_VERIFIED');
 assert.equal(adapters.analytics.status,'LOCAL_FINALIZED_PROJECTION');
 await assert.rejects(()=>f.service.merchantIntegrations(attacker.address,store.store_id),e=>e.code==='forbidden');
});

test('COM-6E aggregates more than 100 attempts without silent preview truncation',async t=>{
 const f=setup();t.after(()=>f.close());const {store,attempt,order}=await checkout(f);
 f.orders.set(attempt.orderId,order);
 for(let i=1;i<105;i++){
   const attemptId=b32(20000+i).slice(2);
   const orderId=b32(30000+i);
   f.db.run('INSERT INTO checkout_attempts SELECT ?,cart_id,customer_scope,merchant_id,network_id,?,listing_id,listing_revision,quantity,seller,asset,total,payment_id,quote_id,?,request_hash,state,expires_at FROM checkout_attempts WHERE attempt_id=?',attemptId,orderId,'generated-'+i,attempt.attemptId);
   f.orders.set(orderId,{...order});
 }
 const stats=await f.service.merchantAnalytics(seller.address,store.store_id);
 assert.equal(stats.totals.orders,100);
 assert.equal(stats.partial,true);
 assert.equal(stats.nextOffset,100);
 const next=await f.service.merchantAnalytics(seller.address,store.store_id,{offset:100,limit:100});
 assert.equal(next.totals.orders,5);
 assert.equal(next.nextOffset,null);
 assert.equal(next.partial,true);
 assert.equal(stats.scope,'finalized_checkout_page_only');
 assert.equal(stats.totals.paid,0);
 await assert.rejects(()=>f.service.merchantAnalytics(attacker.address,store.store_id),e=>e.code==='forbidden');
});

test('COM-6E fails closed if finalized RPC snapshot changes during aggregation',async t=>{
 const f=setup();t.after(()=>f.close());const {store,attempt,order}=await checkout(f);
 f.orders.set(attempt.orderId,order);
 const original=f.source.order;
 f.source.order=async key=>{const value=await original(key);f.source.blockHash=b32(700);return value;};
 await assert.rejects(()=>f.service.merchantAnalytics(seller.address,store.store_id),e=>e.code==='analytics_snapshot_changed');
});

test('COM-6E reconciles partial Pay refunds and rejects impossible refund amounts',async t=>{
 const f=setup();t.after(()=>f.close());const {store,attempt,order}=await checkout(f);
 order.status='2';order.paymentRef=b32(901);f.orders.set(attempt.orderId,order);
 f.invoices.set(b32(900),{active:true,merchantId:b32(1),merchant:seller.address.toLowerCase(),amount:'100',currency:'0x343230',mode:'0',acceptance:'1',partialPayments:false,expiresAt:'0'});
 f.payments.set(b32(901),{invoiceId:b32(900),payer:buyer.address.toLowerCase(),merchant:seller.address.toLowerCase(),settlementAsset:order.paymentAsset,settlementAmount:'100',receiptHash:b32(55),status:'5',refundedAmount:'40',tipAmount:'0'});
 f.source.deliveredRefund=async()=> '40';
 const data=await f.service.merchantAnalytics(seller.address,store.store_id);
 assert.deepEqual(data.byAsset[order.paymentAsset],{paidBaseUnits:'100',refundedBaseUnits:'40',netBaseUnits:'60'});
 assert.equal(data.totals.refunded,1);
 f.payments.get(b32(901)).refundedAmount='101';
 await assert.rejects(()=>f.service.merchantAnalytics(seller.address,store.store_id),e=>e.code==='refund_accounting_mismatch');
});
test('COM-6E rejects invalid page boundaries and other merchant access',async t=>{
 const f=setup();t.after(()=>f.close());const {store,attempt,order}=await checkout(f);f.orders.set(attempt.orderId,order);
 await assert.rejects(()=>f.service.merchantAnalytics(seller.address,store.store_id,{limit:101}),e=>e.code==='invalid_integer');
 await assert.rejects(()=>f.service.merchantAnalytics(seller.address,store.store_id,{offset:-1}),e=>e.code==='invalid_integer');
 await assert.rejects(()=>f.service.merchantAnalytics(attacker.address,store.store_id,{offset:0}),e=>e.code==='forbidden');
});

test('COM-6E supports page offsets beyond five thousand attempts',async t=>{
 const f=setup();t.after(()=>f.close());const {store,attempt,order}=await checkout(f);f.orders.set(attempt.orderId,order);
 f.db.transaction(()=>{
  for(let i=1;i<=5000;i++){
   const attemptId=b32(100000+i).slice(2),orderId=b32(200000+i);
   f.db.run('INSERT INTO checkout_attempts SELECT ?,cart_id,customer_scope,merchant_id,network_id,?,listing_id,listing_revision,quantity,seller,asset,total,payment_id,quote_id,?,request_hash,state,expires_at FROM checkout_attempts WHERE attempt_id=?',attemptId,orderId,'large-'+i,attempt.attemptId);
   if(i===5000)f.orders.set(orderId,{...order});
  }
 });
 const end=await f.service.merchantAnalytics(seller.address,store.store_id,{offset:5000,limit:10});
 assert.equal(end.totalCount,5001);assert.equal(end.totals.orders,1);
 assert.equal(end.nextOffset,null);assert.equal(end.partial,true);
});

test('HSM-R09 seller invoice intent is exact native Pay terms, immutable and guard-bound',async t=>{
 const f=setup();t.after(()=>f.close());const {store,attempt,order}=await checkout(f);
 f.db.run('UPDATE checkout_attempts SET asset=? WHERE attempt_id=?','0x'+'0'.repeat(40),attempt.attemptId);
 order.paymentAsset='0x'+'0'.repeat(40);f.orders.set(attempt.orderId,order);f.source.nativeAcceptedAssetsHash=async()=>b32(700);
 const input={action:'createMerchantInvoice',expiresInSeconds:3600,refundWindowSeconds:86400};
 const plan=await f.service.merchantOrderAction(seller.address,store.store_id,attempt.attemptId,input);
 assert.equal(plan.intent.contract,'InvoiceRegistry420');assert.equal(plan.intent.method,'createMerchantInvoice');assert.equal(plan.intent.args[0],b32(900));
 assert.deepEqual(plan.intent.args[1],[b32(1),order.seller,b32(0),'0x343230','100',f.now()/1000+3600,f.now()/1000+90000,0,1,false,0,b32(700),b32(0),b32(0),true]);
 assert.equal(order.status,'1');assert.equal(f.invoices.size,0);
 await assert.rejects(()=>f.service.merchantOrderAction(attacker.address,store.store_id,attempt.attemptId,input),e=>e.code==='forbidden');
 f.source.guardedOrder=async()=>false;await assert.rejects(()=>f.service.merchantOrderAction(seller.address,store.store_id,attempt.attemptId,input),e=>e.code==='invoice_not_eligible');
 f.source.guardedOrder=async()=>true;f.invoices.set(b32(900),{active:true});await assert.rejects(()=>f.service.merchantOrderAction(seller.address,store.store_id,attempt.attemptId,input),e=>e.code==='invoice_not_eligible');
});
test('HSM-R09 merchant cancellation, fulfillment and private delivery are seller-scoped',async t=>{
 const f=setup();t.after(()=>f.close());const {store,attempt,order}=await checkout(f);f.orders.set(attempt.orderId,order);
 const cancel=await f.service.merchantOrderAction(seller.address,store.store_id,attempt.attemptId,{action:'cancelOrder'});
 assert.equal(cancel.intent.method,'cancelOrder');assert.deepEqual(cancel.intent.args,[attempt.orderId]);
 await assert.rejects(()=>f.service.merchantOrderAction(seller.address,store.store_id,attempt.attemptId,{action:'recordFulfillment',fulfillmentHash:b32(1)}),e=>e.code==='order_action_ineligible');
 await f.service.putDelivery(buyer.address,attempt.attemptId,{address:'private',contact:'private'});
 assert.equal((await f.service.merchantOrderDelivery(seller.address,store.store_id,attempt.attemptId)).address,'private');
 await assert.rejects(()=>f.service.merchantOrderDelivery(attacker.address,store.store_id,attempt.attemptId),e=>e.code==='forbidden');
 order.status='2';order.paymentRef=b32(901);
 f.invoices.set(b32(900),{active:true,merchantId:b32(1),merchant:order.seller,amount:'100',currency:'0x343230',mode:'0',acceptance:'1',partialPayments:false,expiresAt:'0'});
 f.payments.set(b32(901),{invoiceId:b32(900),payer:order.buyer,merchant:order.seller,settlementAsset:order.paymentAsset,settlementAmount:'100',receiptHash:b32(55),status:'5',refundedAmount:'0',tipAmount:'0'});
 const plan=await f.service.merchantOrderAction(seller.address,store.store_id,attempt.attemptId,{action:'recordFulfillment',fulfillmentHash:b32(70)});
 assert.deepEqual(plan.intent.args,[attempt.orderId,b32(70)]);assert.equal(order.status,'2');
 await assert.rejects(()=>f.service.merchantOrderAction(seller.address,store.store_id,attempt.attemptId,{action:'cancelOrder'}),e=>e.code==='order_action_ineligible');
 f.setController(attacker.address);await assert.rejects(()=>f.service.merchantOrderAction(attacker.address,store.store_id,attempt.attemptId,{action:'recordFulfillment',fulfillmentHash:b32(70)}),e=>e.code==='order_seller_mismatch');
});

test('HSM-R10 merchant pages pin chain and local dataset; tips and unknown refunded delivery remain separate',async t=>{
 const f=setup();t.after(()=>f.close());const {store,attempt,order}=await checkout(f);f.orders.set(attempt.orderId,order);order.status='2';order.paymentRef=b32(901);
 f.invoices.set(b32(900),{active:true,merchantId:b32(1),merchant:order.seller,amount:'100',currency:'0x343230',mode:'0',acceptance:'1',partialPayments:false,expiresAt:'0'});
 f.payments.set(b32(901),{invoiceId:b32(900),payer:order.buyer,merchant:order.seller,settlementAsset:order.paymentAsset,settlementAmount:'100',receiptHash:b32(55),status:'5',refundedAmount:'20',tipAmount:'10'});
 const page=await f.service.merchantOperations(seller.address,store.store_id,{limit:1});const stats=await f.service.merchantAnalytics(seller.address,store.store_id,{limit:1,snapshot:page.snapshot});
 assert.equal(stats.snapshot,page.snapshot);assert.deepEqual(stats.assetAccounting[order.paymentAsset],{principalBaseUnits:'100',tipBaseUnits:'10',grossBaseUnits:'110',refundAuthorizedBaseUnits:'20',refundDeliveredBaseUnits:null,refundUndeliveredBaseUnits:null,netDeliveredBaseUnits:null,unknownRefundOrders:1});
 f.source.deliveredRefund=async()=> '5';const delivered=await f.service.merchantAnalytics(seller.address,store.store_id,{snapshot:page.snapshot});assert.equal(delivered.assetAccounting[order.paymentAsset].netDeliveredBaseUnits,'105');assert.equal(delivered.assetAccounting[order.paymentAsset].refundUndeliveredBaseUnits,'15');
 f.source.blockHash=b32(600);await assert.rejects(()=>f.service.merchantOperations(seller.address,store.store_id,{snapshot:page.snapshot}),e=>e.code==='merchant_snapshot_changed');
});

test('HSM-R10 asset-separated ledgers never merge token and native principal or unknown refunds',async t=>{
 const f=setup();t.after(()=>f.close());const {store,attempt,order}=await checkout(f),otherId=b32(1010),otherAttempt=b32(1011).slice(2),asset='0x'+'0'.repeat(40);order.status='2';order.paymentRef=b32(901);f.orders.set(attempt.orderId,order);
 f.db.run('INSERT INTO checkout_attempts SELECT ?,cart_id,customer_scope,merchant_id,network_id,?,listing_id,listing_revision,quantity,seller,?,total,payment_id,quote_id,?,request_hash,state,expires_at FROM checkout_attempts WHERE attempt_id=?',otherAttempt,otherId,asset,'r10-second-asset',attempt.attemptId);
 f.orders.set(otherId,{...order,paymentAsset:asset,paymentRef:b32(903)});
 f.source.invoiceId=async id=>id===otherId?b32(902):b32(900);f.source.boundPayment=async id=>id===otherId?b32(903):b32(901);f.source.checkoutPayment=async id=>id===b32(902)?b32(903):b32(901);f.source.invoicePaid=async()=>({amount:'100',closed:true});
 for(const [invoice,payment,settlementAsset,tip,refund] of [[b32(900),b32(901),order.paymentAsset,'10','20'],[b32(902),b32(903),asset,'5','0']]){f.invoices.set(invoice,{active:true,merchantId:b32(1),merchant:order.seller,amount:'100',currency:'0x343230',mode:'0',acceptance:'1',partialPayments:false,expiresAt:'0'});f.payments.set(payment,{invoiceId:invoice,payer:order.buyer,merchant:order.seller,settlementAsset,settlementAmount:'100',receiptHash:b32(55),status:'5',refundedAmount:refund,tipAmount:tip});}
 const stats=await f.service.merchantAnalytics(seller.address,store.store_id);assert.equal(stats.totals.orders,2);assert.equal(stats.assetAccounting[order.paymentAsset].grossBaseUnits,'110');assert.equal(stats.assetAccounting[order.paymentAsset].netDeliveredBaseUnits,null);assert.equal(stats.assetAccounting[asset].grossBaseUnits,'105');assert.equal(stats.assetAccounting[asset].netDeliveredBaseUnits,'105');assert.equal(Object.keys(stats.assetAccounting).length,2);
});
