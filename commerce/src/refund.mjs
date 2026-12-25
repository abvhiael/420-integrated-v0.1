import {AbiCoder,keccak256,toUtf8Bytes} from 'ethers';
import {requireThat,bytes32,wallet} from './security.mjs';

// Domain-separated, typed native refund commitment. This specifies a proposed
// remedy, not Pay approval or evidence of delivery. The deterministic refund ID
// is the exact commitment and is consumed by the existing RefundManager.
export function arbitrationRefundCommitment({chainId,caseId,round,orderId,paymentId,recipient,asset,amount}) {
 requireThat(Number.isInteger(round)&&round>=0&&round<=255,'invalid_arbitration_round');
 bytes32(caseId);bytes32(orderId);bytes32(paymentId);
 requireThat(typeof amount==='string'&&/^[1-9][0-9]{0,77}$/.test(amount)&&BigInt(amount)<2n**256n,'refund_amount_invalid');
 return keccak256(AbiCoder.defaultAbiCoder().encode(['bytes32','uint256','bytes32','uint8','bytes32','bytes32','address','address','uint256'],[keccak256(toUtf8Bytes('420/market/arbitration/refund/v1')),BigInt(chainId),caseId,round,orderId,paymentId,wallet(recipient),wallet(asset),BigInt(amount)]));
}

// Pure eligibility planning. Merchant-funded Pay checkout or independent governance
// must execute on-chain; an HTTP request or proposal is never financial authority.
export function canonicalRefundProposal({paymentId,orderId,payer,asset,payment,requestedAmount,reasonHash}) {
 bytes32(paymentId);bytes32(orderId);bytes32(reasonHash);
 requireThat(payment&&[5,7].includes(Number(payment.status)),'refund_payment_state',409);
 requireThat(wallet(payment.payer)===wallet(payer),'refund_recipient_mismatch',409);
 requireThat(wallet(payment.settlementAsset)===wallet(asset),'refund_asset_mismatch',409);
 const maximum=BigInt(payment.settlementAmount)+BigInt(payment.tipAmount);
 const refunded=BigInt(payment.refundedAmount);
 requireThat(maximum>0n&&refunded>=0n&&refunded<=maximum,'refund_accounting_invalid',503);
 requireThat(typeof requestedAmount==='string'&&/^[1-9][0-9]{0,77}$/.test(requestedAmount)&&BigInt(requestedAmount)<2n**256n,'refund_amount_invalid');
 const amount=BigInt(requestedAmount);
 requireThat(amount<=maximum-refunded,'refund_exceeds_available',409);
 return {paymentId,orderId,recipient:wallet(payer),settlementAsset:wallet(asset),amount:amount.toString(),previousRefunded:refunded.toString(),refundableMaximum:maximum.toString(),remainingAfterProposal:(maximum-refunded-amount).toString(),reasonHash,requiresGovernanceApproval:true,executed:false,transferExecuted:false,canonicalAuthorization:'PaymentRegistry420.applyRefund',canonicalEvidence:'RefundManager420.executeFundedRefund',status:'AWAITING_GENESIS_GOVERNANCE'};
}

export function refundAccounting(payment,delivered) {
 const principal=BigInt(payment.settlementAmount),tip=BigInt(payment.tipAmount),authorized=BigInt(payment.refundedAmount),maximum=principal+tip;
 requireThat(principal>0n&&tip>=0n&&maximum<2n**256n&&authorized>=0n&&authorized<=maximum,'refund_accounting_mismatch',503);
 requireThat(delivered===null||typeof delivered==='string'&&/^[0-9]+$/.test(delivered)&&BigInt(delivered)<=authorized,'refund_delivery_mismatch',503);
 // The canonical ledger caps authorizations. It is not a delivery receipt.
 return {paymentPrincipalBaseUnits:principal.toString(),tipBaseUnits:tip.toString(),grossPaidBaseUnits:maximum.toString(),refundAuthorizedBaseUnits:authorized.toString(),refundedBaseUnits:delivered,refundUndeliveredBaseUnits:delivered===null?null:(authorized-BigInt(delivered)).toString(),refundRemainingBaseUnits:(maximum-authorized).toString(),refundDeliveryState:delivered===null?'UNKNOWN':authorized===0n?'NONE':BigInt(delivered)===authorized?'DELIVERED':BigInt(delivered)>0n?'PARTIALLY_DELIVERED':'AUTHORIZED_NOT_DELIVERED'};
}
export function refundRequestEvidence(request,payment,proof,delivered,escrow,market,reported) {
 const accounting=refundAccounting(payment,delivered);
 const zero='0x'+'0'.repeat(64),record=proof?.record,exists=record&&record.paymentId!==zero;
 if(exists||proof?.executed){
  requireThat(exists&&record.paymentId===request.payment_id&&wallet(record.settlementAsset)===wallet(request.asset)&&wallet(record.recipient)===wallet(request.recipient)&&BigInt(record.amount)===BigInt(request.amount)&&record.reasonHash===request.reason_hash,'refund_proof_mismatch',503);
  requireThat(BigInt(accounting.refundAuthorizedBaseUnits)>=BigInt(request.payment_refunded_at_request)+BigInt(request.amount),'refund_pay_correlation',503);
 }
 let state=!proof?'PENDING_GOVERNANCE_OR_UNVERIFIED':exists?'RECORDED_NOT_DELIVERED':'PENDING_GOVERNANCE';
 let fundsReturned=false,marketReported=false;
 if(proof?.executed){
  requireThat(delivered!==null&&BigInt(delivered)>=BigInt(request.amount),'refund_delivery_unverified',503);
  fundsReturned=true;
  const full=BigInt(delivered)===BigInt(accounting.grossPaidBaseUnits);
  marketReported=full&&Number(market.status)===7&&reported===true;
  state=marketReported?'FUNDED_REFUND_MARKET_RECONCILED':full&&Number(market.status)===4?'FUNDS_RETURNED_COMPLETED_ORDER_TERMINAL':full?'FUNDS_RETURNED_MARKET_REPORT_PENDING':'PARTIAL_FUNDED_REFUND_FINALIZED';
 }else if(!exists&&proof&&BigInt(accounting.refundAuthorizedBaseUnits)>BigInt(request.payment_refunded_at_request)&&(delivered===null||BigInt(delivered)<BigInt(accounting.refundAuthorizedBaseUnits))){
  // A cumulative authorization or escrow is not attributable to a request ID.
  state='PAYMENT_AUTHORIZATION_PRESENT_REQUEST_UNCONFIRMED';
 }
 return {...accounting,state,fundsReturned,marketReported,canonicalPayoutProof:fundsReturned,requestRecorded:true,escrowBaseUnits:escrow,requestRecordExists:!!exists};
}
