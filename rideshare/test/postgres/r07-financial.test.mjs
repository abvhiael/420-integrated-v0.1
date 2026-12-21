// Real durable service and independent signed owner projections, using controlled RPC chain witnesses.
import test from 'node:test';
import assert from 'node:assert/strict';
import {createDatabasePool,migrate} from '../../src/postgres-store.mjs';
import {generateRoots} from './dispatch-fixture.mjs';
import {paymentFixture,paymentConfig,hex} from './payment-fixture.mjs';
import {canonicalFixture,h,address,word,aw,bw,hash,raw} from '../r07-financial-fixture.mjs';
import {digest} from '../../src/payment-protocol.mjs';
import {createEconomicReconciliationService} from '../../src/economic-reconciliation.mjs';
assert.ok(process.env.LIFTD_DATABASE_URL,'Actual PostgreSQL required');
test('R07 PostgreSQL canonical checkout, independent consent, capture, Treasury reservations, development, funded refund and duplicate prevention',async()=>{
 const pool=createDatabasePool({connectionString:process.env.LIFTD_DATABASE_URL});const controls={now:100,quotes:true,pay:true,economics:true,encryptionKey:Buffer.alloc(32,13).toString('base64')};
 try{
  await migrate(pool);
  const f=canonicalFixture({pay:paymentConfig,clock:()=>controls.now}),reserved=new Map();let event,seq=200;
  const options={financialOwner:f.owner,resolvers:base=>{
   const signed=(i,purpose,fn)=>async r=>base.jwt(i,{purpose,sub:r.subject,nonce:r.nonce,binding:digest(r.binding),...await fn(r.binding)});
   return {
    prepare:signed(10,'liftd_pay_intent',async b=>{const {invoiceRequest,...terms}=b;assert.deepEqual(invoiceRequest,f.owner.invoiceRequest(terms));return {intent:await f.prepare(terms)}}),
    event:signed(10,'liftd_pay_event',b=>({event:{...event,eventId:hex([b.intentId,event.type,event.authorityRevision]),paymentId:b.intent.paymentId,invoiceId:b.intent.invoiceId,payer:b.intent.payer,merchant:b.intent.merchant,asset:b.intent.asset,amountUnits:b.intent.amountUnits,tipUnits:b.intent.tipUnits,registry:paymentConfig.paymentRegistry,chainId:420,recoveryRef:null,canonical:true,finality:'FINALIZED'}})),
    operation:signed(10,'liftd_pay_operation',b=>{
     if(b.reconcile){
      const op=b.operation,k=op.payOperationId;let tx;
      if(reserved.get(k).tx)tx=reserved.get(k).tx;
      else if(op.kind==='development'){
       const d=op.development;f.state.consumed=true;tx=h(++seq);
       f.receipt(tx,[f.log(f.target('developmentVault'),'DevelopmentCompensationForwarded(bytes32,bytes32,bytes32,address,address,address,uint256,uint16,uint256,bytes32)',[d.contributionId,d.sourceApplicationId,d.revenueRef],'0x'+aw(d.source)+aw(d.asset)+aw(d.beneficiary)+word(d.grossProtocolRevenue)+word(d.compensationBps)+word(d.compensationAmount)+bw(d.policyRef)),f.transfer(f.target('developmentVault'),d.beneficiary,d.compensationAmount)]);
      }else if(op.kind==='refund'){
       const i=b.intent;tx=h(++seq);f.state.refunds.set(k,[bw(i.paymentId),aw(i.asset),aw(i.payer),word(op.amountUnits),bw(h(97)),word(100)]);
       f.receipt(tx,[f.log(f.target('refundManager'),'FundedRefundPaid(bytes32,bytes32,address,address,uint256)',[k,i.paymentId,'0x'+aw(i.payer)],'0x'+aw(i.asset)+word(op.amountUnits)),f.transfer(f.target('refundManager'),i.payer,op.amountUnits)]);
       f.state.paymentStatus=7;f.state.refundedUnits=op.amountUnits;event={...event,authorityRevision:2,type:'REFUND_STATE',paymentStatus:7,refundedUnits:op.amountUnits};
      }else tx=f.release(reserved.get(k).disbursement,op.recipient,h(++seq));
      reserved.get(k).tx=tx;
      return {operation:{eventId:hex([k,'finalized']),receiptHash:tx,blockHash:f.state.blockHash,blockNumber:100,payOperationId:k,kind:op.kind,recipient:op.recipient,amountCents:op.amountCents,amountUnits:op.amountUnits,status:'FINALIZED',canonical:true,finality:'FINALIZED',paymentStatus:op.kind==='refund'?7:5,asset:paymentConfig.asset,chainId:420,executor:op.executor}};
     }
     let payOperationId,disbursement;
     if(b.kind==='development')payOperationId=b.development.contributionId;
     else if(b.kind==='refund')payOperationId=raw(bw(hash('420/LIFTD/REFUND/V1'))+digest(b));
     else {disbursement=f.schedule(b,b.recipient,b.expectedUnits);payOperationId=disbursement.id}
     reserved.set(payOperationId,{disbursement});
     return {operation:{payOperationId,amountUnits:b.expectedUnits,approved:true,recipient:b.recipient,amountCents:b.amountCents,kind:b.kind,refunds:b.kind==='refund'?{fare:b.amountCents,taxes:0,passThrough:0,tips:0}:null,asset:paymentConfig.asset,chainId:420,executor:paymentConfig[b.kind==='refund'?'refundManager':b.kind==='development'?'developmentVault':'disbursementRegistry'],...(b.development?{development:b.development}:{})}};
    }),
    funding:signed(8,'liftd_settlement_funding',b=>{
     const amountCents=Math.max(b.requiredCents,Number((BigInt(b.requiredUnits)+99n)/100n)),amountUnits=String(amountCents*100),d=f.schedule(b,paymentConfig.merchant,amountUnits),tx=f.release(d,paymentConfig.merchant,h(++seq));
     return {funding:{fundingRef:d.id.slice(2),disbursementId:d.id,receiptHash:tx,amountCents,amountUnits,payer:'liftd-platform',reserved:true,canonical:true,finality:'FINALIZED',asset:paymentConfig.asset,chainId:420,recipient:paymentConfig.merchant}};
    })
   };
  }};
  const app=paymentFixture(pool,[...generateRoots(),...generateRoots()],controls,options),trip='r07_strict';
  await app.create(trip);const key=app.cid(),i=await app.prepareIntent(trip,100,key);assert.equal(i.status,'PREPARED');assert.equal((await app.prepareIntent(trip,100,key)).intentId,i.intentId);
  await app.authorize(trip,i);await app.complete(trip);
  event={...f.capture(i),authorityRevision:1};
  const proof=f.state.receipts.get(event.receiptHash),logs=proof.logs;proof.logs=[];await assert.rejects(()=>app.capture(trip));proof.logs=logs;
  assert.equal((await app.capture(trip)).status,'CAPTURED');
  const p=await app.plan(trip);assert.equal(p.conserved,true);assert.ok(p.developmentCents>0);
  const dk=app.cid(),dev=await app.reserve(trip,'development',p.developmentCents,dk);
  assert.deepEqual(await app.reserve(trip,'development',p.developmentCents,dk),dev);await assert.rejects(()=>app.reserve(trip,'development',p.developmentCents));
  assert.equal((await app.reconcileOperation(trip,dev)).status,'FINALIZED');
  const d=await app.reserve(trip,'driver',p.driverCents);assert.equal((await app.reconcileOperation(trip,d)).status,'FINALIZED');
  const platform=await app.reserve(trip,'platform',p.platformCents);await app.reconcileOperation(trip,platform);
  assert.equal(BigInt(dev.amountUnits)+BigInt(platform.amountUnits),BigInt(p.developmentCents+p.platformCents)*100n);
  const refund=await app.reserve(trip,'refund',100);assert.equal(refund.recipient,i.payer);assert.ok((await pool.query('SELECT 1 FROM liftd.settlement_funding WHERE trip_id=$1',[trip])).rowCount>0);
  await app.reconcileOperation(trip,refund);assert.equal((await app.capture(trip)).status,'CAPTURED');
  const audit=createEconomicReconciliationService({pool,authenticator:app.authenticator,clock:()=>controls.now});
  assert.equal((await audit.reconcile(app.operator(trip),trip)).assetConserved,true);
  assert.equal((await pool.query('SELECT count(*)::int n FROM liftd.pay_operations WHERE trip_id=$1',[trip])).rows[0].n,4);
 }finally{await pool.end()}
});
