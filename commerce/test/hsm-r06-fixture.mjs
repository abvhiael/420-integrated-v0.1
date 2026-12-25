import {Interface} from 'ethers';
import {setup,checkout,buyer,seller,attacker,b32,NOW,address} from './fixtures.mjs';
import {ABIS,refundReadABI} from '../src/authority.mjs';
import {MARKET_ARBITRATION_DOMAIN,MARKET_ORIGIN_COMPONENT} from '../src/arbitration.mjs';
import {arbitrationRefundCommitment} from '../src/refund.mjs';
export async function disputeFixture(){
 const f=setup(),{store,attempt,order}=await checkout(f);
 order.status='2';order.paymentRef=b32(901);order.disputeHash=b32(0);f.orders.set(attempt.orderId,order);
 const claim=b32(701),requested=b32(702),caseId=b32(703),resolver=attacker.address.toLowerCase(),payId=b32(901);
 const record={exists:true,claimant:order.buyer,respondent:order.seller,domainId:MARKET_ARBITRATION_DOMAIN,originComponentId:MARKET_ORIGIN_COMPONENT,originObjectId:attempt.orderId,claimHash:claim,requestedRemedyHash:requested,resolver,appealResolver:resolver,evidenceWindow:'200',appealWindow:'100',openedAt:String(NOW/1000),evidenceDeadline:String(NOW/1000+200),appealDeadline:'0',maxAppeals:'1',round:'0',state:'1'};
 const policy={exists:true,active:true,resolver,appealResolver:resolver,evidenceWindow:'200',appealWindow:'100',maxAppeals:'1'};
 const payment={invoiceId:b32(900),payer:order.buyer,merchant:order.seller,settlementAsset:order.paymentAsset,settlementAmount:'100',tipAmount:'10',receiptHash:b32(55),status:'5',refundedAmount:'0'};
 f.payments.set(payId,payment);
 f.invoices.set(b32(900),{active:true,merchantId:b32(1),merchant:order.seller,amount:'100',currency:'0x343230',mode:'0',acceptance:'1',partialPayments:false,expiresAt:String(NOW/1000+1000),refundUntil:String(NOW/1000+2000)});
 const evidence=new Map();let delivered='0',escrow='0',recorded='0';
 const commitment=(amount,round=Number(record.round))=>arbitrationRefundCommitment({chainId:'420',caseId,round,orderId:attempt.orderId,paymentId:payId,recipient:order.buyer,asset:order.paymentAsset,amount});
 const ruling={exists:true,outcomeCode:'1',resolver,rulingHash:b32(704),remedyCommitment:commitment('40'),panelCommitment:b32(705),ruledAt:String(NOW/1000)};
 const arbitration={domainId:MARKET_ARBITRATION_DOMAIN,componentId:MARKET_ORIGIN_COMPONENT,policy:async()=>policy,getCase:async id=>{if(id!==caseId)throw Error('unknown case');return record;},getRuling:async(id,round)=>{if(id!==caseId||round!==Number(record.round))throw Error('unknown ruling');return ruling;},intent:(method,args)=>({method,args,chainId:'420',contract:method==='finalizeRuling'?'ArbitrationRulingRegistry420':'ArbitrationCaseRegistry420',target:method==='finalizeRuling'?address(204):address(203),requiresWalletAuthorization:true,canonicalAuthority:false})};
 f.source.blockTimestamp=NOW/1000;f.source.arbitration=arbitration;
 f.source.fundedRefund=async id=>evidence.get(id)??{executed:false,record:{paymentId:b32(0)}};
 f.source.deliveredRefund=async()=>delivered;f.source.refundEscrow=async()=>escrow;f.source.refundRecorded=async()=>recorded;
 f.source.transaction=(contract,method,args)=>({contract,method,args,chainId:'420',target:contract==='RefundManager420'?address(88):f.contracts[contract].address,data:new Interface(contract==='RefundManager420'?refundReadABI:ABIS[contract]).encodeFunctionData(method,args),canonicalAuthority:false,requiresWalletAuthorization:true});
 function advanceBlock(seconds=1){f.source.blockTimestamp+=seconds;f.source.blockNumber++;f.source.blockHash=b32(f.source.blockNumber);}
 function setAccounting(auth,payout,held='0',count=payout){payment.refundedAmount=auth;payment.status=auth==='110'?'6':auth==='0'?'5':'7';delivered=payout;escrow=held;recorded=count;advanceBlock();}
 function setProof(p,executed=true){evidence.set(p.refundId,{executed,record:{paymentId:p.paymentId,settlementAsset:p.settlementAsset,recipient:p.recipient,amount:p.amount,reasonHash:p.reasonHash}});}
 async function prepareBound(){
  const p=await f.service.buyerDisputePrepare(buyer.address,attempt.attemptId,{disputeHash:claim});
  order.status='6';order.disputeHash=claim;advanceBlock();
  await f.service.buyerArbitration(buyer.address,attempt.attemptId,'prepare',{remedyHash:requested});
  await f.service.merchantArbitrationBind(seller.address,store.store_id,attempt.attemptId,{caseId});
  return p;
 }
 function rule(amount='40'){record.state='2';record.appealDeadline=String(f.source.blockTimestamp+100);ruling.remedyCommitment=commitment(amount);}
 function finalize(){record.state='3';advanceBlock(101);}
 return {f,store,attempt,order,payment,record,policy,ruling,arbitration,caseId,claim,requested,commitment,evidence,advanceBlock,setAccounting,setProof,prepareBound,rule,finalize};
}
