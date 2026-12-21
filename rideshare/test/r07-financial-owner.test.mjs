import test from 'node:test';
import assert from 'node:assert/strict';
import {generateKeyPairSync} from 'node:crypto';
import {canonicalFixture,address,h,word,aw,bw,hash,raw} from './r07-financial-fixture.mjs';
import {digest,validateIntent,derivePaymentId,convertedInvoiceCall} from '../src/payment-protocol.mjs';
import {createFareAuthority,createFinancialSigner,createPayPreparationAuthority} from '../src/financial-authority.mjs';
import {createAuthorityVerifier} from '../src/auth.mjs';
import {createFareRulesAdapter,quoteAmounts} from '../src/fare.mjs';
import {authorityDigest} from '../src/runtime-provider.mjs';
import {compensation} from '../src/compensation.mjs';
import {reviewPreparedPayment,sendReviewedPayment} from '../web/rider-payment.mjs';
const keys=issuer=>{const {privateKey,publicKey}=generateKeyPairSync('rsa',{modulusLength:2048});const trust={issuer,audience:'liftd-api',keys:{main:publicKey.export({format:'pem',type:'spki'})}};return {kid:'main',issuer,privateKey:privateKey.export({format:'pem',type:'pkcs8'}),publicKeyDigest:authorityDigest(trust),trust}};
test('R07 approved fare authority signs exact policy and rejects expired or unpinned rates',async()=>{
 let now=100;const clock=()=>now,k=keys('fare-owner'),policy={rulesRef:'rules_1',revision:1,validFrom:1,validUntil:200,minimumFareCents:1100,minimumDriverCentsPerHour:2500,minimumAllowanceCentsPerKm:45,taxes:[{code:'fixture_tax',bps:500}],passThrough:[{code:'fixture_fee',amountCents:25}]};
 const config={...k,policy,policyDigest:digest(policy)},service=createFareAuthority({config,clock});
 const adapter=createFareRulesAdapter({authority:k.trust,resolveRules:service.fare,clock});
 const route={descriptor:{routeRef:'route',provenanceRef:'proof',distanceMeters:100,durationSeconds:100},scope:{revision:1}};
 const rules=await adapter.resolve('rider',route);assert.equal(quoteAmounts(route.descriptor,rules).totalCents,1180);
 assert.throws(()=>createFareAuthority({config:{...config,policy:{...policy,minimumFareCents:1}},clock}));
 const verify=createAuthorityVerifier(k.trust,{purpose:'liftd_compensation_rules',fields:['nonce','binding','rules']});
 const binding={tripId:'trip',quoteHash:'a'.repeat(64),periodId:'period',assignedAt:10,endedAt:90};
 assert.equal(verify(await service.compensation({nonce:'nonce',subject:'rider',binding}),100).rules.minimumDriverCentsPerHour,2500);
 now=200;assert.equal(await service.ready(),false);await assert.rejects(()=>adapter.resolve('rider',route));
});
test('R07 independently signed selection and canonical merchant invoice preparation use exact immutable request',async()=>{
 const f=canonicalFixture(),wallet=keys('wallet-selection'),merchant=keys('merchant-pay'),clock=()=>100,signer=createFinancialSigner(wallet,clock);f.state.invoice=false;
 let calls=0;
 const svc=createPayPreparationAuthority({config:{...merchant,walletSelectionTrust:wallet.trust,invoiceSeconds:500},owner:f.owner,clock,
 selectWallet:async r=>signer.issue(r.subject,'liftd_pay_selection',{nonce:r.nonce,binding:digest(r.binding),...f.selection}),
 ensureMerchantInvoice:async({commandId,descriptor,binding})=>{calls++;assert.equal(commandId,descriptor.invoiceId);assert.equal(descriptor.target,f.target('invoiceRegistry'));assert.equal(descriptor.calldata.slice(0,10),hash('createMerchantInvoice(bytes32,(bytes32,address,bytes32,bytes3,uint256,uint64,uint64,uint8,uint8,bool,uint16,bytes32,bytes32,bytes32,bool))').slice(0,10));assert.equal(descriptor.calldata.length,10+16*64);assert.equal(binding.invoiceRequest.invoiceId,commandId);f.state.invoice=true}});
 const request={nonce:'nonce',subject:'rider',binding:{...f.b,invoiceRequest:f.owner.invoiceRequest(f.b)}};
 const verify=createAuthorityVerifier(merchant.trust,{purpose:'liftd_pay_intent',fields:['nonce','binding','intent']});
 const p=verify(await svc.prepare(request),100);assert.equal(calls,1);assert.equal(p.binding,digest(request.binding));assert.equal(p.intent.amountUnits,'100000');assert.equal(p.intent.tipUnits,'10000');assert.equal(p.intent.conversionFeeUnits,'10');
 assert.equal(validateIntent(p.intent,{...f.pay,requireConversion:true}).paymentId,derivePaymentId(p.intent));assert.equal(p.intent.calldata,convertedInvoiceCall(p.intent));
 await svc.prepare(request);assert.equal(calls,1);
 await assert.rejects(()=>svc.prepare({...request,binding:{...request.binding,totalCents:1}}));
 f.state.invoice=false;f.state.output=100001;await assert.rejects(()=>svc.prepare(request));
});
test('R07 rejects registry, asset denomination, overcollection, changed conversion fee and reused nonce',async()=>{
 const f=canonicalFixture(),i=await f.prepare();
 for(const [k,v] of [['chain','0x1'],['registryActive',false],['badCode',true],['decimals',5],['output',100001],['merchantActive',false],['nonceUsed',true],['fee',11],['slippage',4]]){
  const prior=f.state[k];f.state[k]=v;await assert.rejects(()=>f.owner.verifyInvoice(i,f.b),/CANONICAL_FINANCIAL_WITNESS_REQUIRED/,k);f.state[k]=prior;
 }
 const changed={...i,calldata:i.calldata.slice(0,-1)+'9'};await assert.rejects(()=>f.owner.verifyInvoice(changed,f.b));
});
test('R07 finalized actual registry/receipt/transfer witness and reorganization denial',async()=>{
 const f=canonicalFixture(),i=await f.prepare(),e=f.capture(i),consent={acceptedAt:99,expiresAt:120};
 assert.equal(await f.owner.verifyEvent(e,i,consent),true);
 const receipt=f.state.receipts.get(e.receiptHash),saved=structuredClone(receipt);
 for(const patch of [{status:'0x0'},{logs:[]},{blockHash:h(999)}]){Object.assign(receipt,patch);await assert.rejects(()=>f.owner.verifyEvent(e,i,consent));Object.assign(receipt,structuredClone(saved))}
 f.state.notFinalized=true;await assert.rejects(()=>f.owner.verifyEvent(e,i,consent));f.state.notFinalized=false;
 await assert.rejects(()=>f.owner.verifyEvent({...e,submittedAt:98},i,consent));
 await assert.rejects(()=>f.owner.verifyEvent({type:'REORG'},i,consent,e));
 f.state.blockHash=h(101);assert.equal(await f.owner.verifyEvent({type:'REORG'},i,consent,e),true);
 await assert.rejects(()=>f.owner.verifyCaptureAnchor(e,i,consent));
});
test('R07 Treasury funded reservation, finalized release, purpose and recipient checks',async()=>{
 const f=canonicalFixture(),b={tripId:'trip',planHash:'b'.repeat(64),requiredCents:100,requiredUnits:'10000',asset:f.pay.asset,chainId:420},d=f.schedule(b,f.pay.merchant,'10000'),tx=f.release(d,f.pay.merchant);
 const funding={fundingRef:d.id.slice(2),disbursementId:d.id,receiptHash:tx,amountUnits:'10000',amountCents:100,asset:f.pay.asset,chainId:420,recipient:f.pay.merchant};
 assert.equal(await f.owner.verifyFunding(funding,b),true);
 await assert.rejects(()=>f.owner.verifyFunding(funding,{...b,tripId:'another'}));
 const plan={driverCents:300,platformCents:45,developmentCents:5,passThroughCents:10,refundReserveCents:100};
 const opBinding={kind:'driver',amountCents:300,recipient:address(24)},p=f.schedule(opBinding,opBinding.recipient,'30000'),op={payOperationId:p.id,amountUnits:'30000'};
 assert.equal(await f.owner.verifyReservation(op,opBinding,plan),true);
 const release=f.release(p,opBinding.recipient,h(52)),old={kind:'driver',payload:{...op,recipient:opBinding.recipient,treasuryPurpose:f.owner.purpose(opBinding)}};
 assert.equal(await f.owner.verifyOperation({status:'FINALIZED',receiptHash:release,blockHash:f.state.blockHash,blockNumber:100},old,{asset:f.pay.asset}),true);
 f.state.receipts.get(release).logs.pop();await assert.rejects(()=>f.owner.verifyOperation({status:'FINALIZED',receiptHash:release,blockHash:f.state.blockHash,blockNumber:100},old,{asset:f.pay.asset}));
});
test('R07 exact funded refund and canonical 10 percent development contribution receipts',async()=>{
 const f=canonicalFixture(),i=await f.prepare(),binding={kind:'refund',amountCents:10,intent:i,recipient:i.payer},op={payOperationId:raw(bw(hash('420/LIFTD/REFUND/V1'))+digest(binding)),amountUnits:'1000'};
 assert.equal(await f.owner.verifyReservation(op,binding,null),true);
 f.state.refunds.set(op.payOperationId,[bw(i.paymentId),aw(i.asset),aw(i.payer),word(1000),bw(h(55)),word(100)]);
 const tx=h(56),event={status:'FINALIZED',receiptHash:tx,blockHash:f.state.blockHash,blockNumber:100};
 f.receipt(tx,[f.log(f.target('refundManager'),'FundedRefundPaid(bytes32,bytes32,address,address,uint256)',[op.payOperationId,i.paymentId,'0x'+aw(i.payer)],'0x'+aw(i.asset)+word(1000)),f.transfer(f.target('refundManager'),i.payer,1000)]);
 assert.equal(await f.owner.verifyOperation(event,{kind:'refund',payload:op},i),true);
 await assert.rejects(()=>f.owner.verifyOperation(event,{kind:'refund',payload:{...op,amountUnits:'1001'}},i));
 const plan={developmentCents:5,platformCents:47,driverCents:300,passThroughCents:20,refundReserveCents:8},dev=f.owner.development(plan,i.paymentId),d={payOperationId:dev.contributionId,recipient:dev.beneficiary,amountUnits:dev.compensationAmount,development:dev};
 assert.equal(dev.grossProtocolRevenue,'5200');assert.equal(dev.compensationAmount,'520');assert.equal(f.owner.operationUnits('platform',47,plan),'4680');assert.equal(f.owner.requiredBudget(plan,[], 'driver','30000'),38000n);
 assert.equal(await f.owner.verifyReservation(d,{kind:'development',amountCents:5,intent:i},plan),true);
 f.state.consumed=true;await assert.rejects(()=>f.owner.verifyReservation(d,{kind:'development',amountCents:5,intent:i},plan));
 const dtx=h(57);f.receipt(dtx,[f.log(f.target('developmentVault'),'DevelopmentCompensationForwarded(bytes32,bytes32,bytes32,address,address,address,uint256,uint16,uint256,bytes32)',[dev.contributionId,dev.sourceApplicationId,dev.revenueRef],'0x'+aw(dev.source)+aw(dev.asset)+aw(dev.beneficiary)+word(dev.grossProtocolRevenue)+word(dev.compensationBps)+word(dev.compensationAmount)+bw(dev.policyRef)),f.transfer(f.target('developmentVault'),dev.beneficiary,dev.compensationAmount)]);
 assert.equal(await f.owner.verifyOperation({...event,receiptHash:dtx},{kind:'development',payload:d},i),true);
});
test('R07 Wallet hands off the reviewed exact call once, rejects scope and unknown submission outcomes',async()=>{
 const f=canonicalFixture(),i={...await f.prepare(),intentId:f.b.intentId,tripId:f.b.tripId,quoteHash:f.b.quoteHash,riderId:'rider',accountId:f.b.accountId,tipCents:f.b.tipCents};
 const response={...i,status:'PREPARED',intentHash:digest(i)},session={subject:'rider',accountId:f.b.accountId};
 const review=await reviewPreparedPayment(response,i.tripId,session,100);
 await assert.rejects(()=>reviewPreparedPayment({...response,totalCents:1},i.tripId,session,100));
 const values=new Map(),storage={getItem:k=>values.get(k)??null,setItem:(k,v)=>values.set(k,v)},locks={request:async(_k,_opts,fn)=>fn({})};
 let sends=0,failSend=false,chain='0x1a4';const provider={is420Wallet:true,request:async({method,params})=>{if(method==='eth_chainId')return chain;if(method==='eth_sendTransaction'){sends++;assert.deepEqual(params,[{chainId:chain,from:i.payer,to:i.target,data:i.calldata,value:'0x0'}]);if(failSend)throw Error('unknown');return h(81)}return [i.payer]}};
 const args={review,consented:true,provider,storage,locks,clock:()=>100,authorize:async(intentId,intentHash)=>({status:'AUTHORIZED',intentId,intentHash,intent:i,expiresAt:120})};
 chain='0x1';await assert.rejects(()=>sendReviewedPayment(args));chain='0x1a4';assert.equal(sends,0);
 assert.equal((await sendReviewedPayment(args)).submissionHash,h(81));assert.equal((await sendReviewedPayment(args)).duplicate,true);assert.equal(sends,1);
 values.clear();failSend=true;await assert.rejects(()=>sendReviewedPayment(args),/WALLET_OUTCOME_UNKNOWN/);await assert.rejects(()=>sendReviewedPayment(args),/PREVIOUS_WALLET_OUTCOME_UNKNOWN/);assert.equal(sends,2);
});
test('R07 cancellation holds every unused collected cent and mandatory driver obligations',()=>{
 const p=compensation({fareCents:1000,taxesCents:50,passThroughCents:20,tipCents:100,meter:{engagedMeters:1000,engagedSeconds:60,onlineSeconds:60,minimumDriverCentsPerHour:2500,minimumAllowanceCentsPerKm:45,periodId:'p'},completed:false,captured:true});
 assert.equal(p.conserved,true);assert.equal(p.driverCents,187);assert.equal(p.refundReserveCents,913);
});
