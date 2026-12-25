// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "./MarketPaySettlementAdapter420.t.sol";
import "../src/arbitration/ArbitrationCaseRegistry420.sol";
import "../src/arbitration/ArbitrationPolicyRegistry420.sol";
import "../src/arbitration/ArbitrationRulingRegistry420.sol";

contract HSMR06MarketRemedyTest is MarketPaySettlementAdapter420Test {
    receive() external payable {}
    function testHSMR06BuyerDisputeAppealAndIndependentPayRemedy() public {
        bytes32 paymentId=_ready();reporter.reconcilePayment(ORDER);
        bytes32 domain=keccak256("420/arbitration/domain/market/v1");
        bytes32 origin=keccak256("420/component/market/v1");
        bytes32 claim=keccak256("buyer claim");
        bytes32 requested=keccak256("requested remedy");
        vm.prank(BUYER);orders.disputeOrder(ORDER,claim);
        ArbitrationPolicyRegistry420 policy=new ArbitrationPolicyRegistry420(address(this));
        policy.setPolicy(domain,address(this),address(this),100,100,1,true);
        ArbitrationCaseRegistry420 cases=new ArbitrationCaseRegistry420(address(this),address(policy));
        ArbitrationRulingRegistry420 rulings=new ArbitrationRulingRegistry420(address(cases));
        cases.bindRulingRegistry(address(rulings));
        vm.prank(BUYER);bytes32 caseId=cases.openCase(domain,SELLER,origin,ORDER,claim,requested);
        ArbitrationCaseRegistry420.CaseRecord memory record=cases.getCase(caseId);
        require(record.claimant==BUYER&&record.respondent==SELLER&&record.originObjectId==ORDER&&record.claimHash==claim);
        vm.prank(SELLER);cases.submitEvidence(caseId,keccak256("seller evidence"));
        vm.prank(SELLER);vm.expectRevert();cases.submitEvidence(caseId,keccak256("seller evidence"));
        vm.prank(address(0xBAD));vm.expectRevert();cases.submitEvidence(caseId,keccak256("outsider evidence"));
        rulings.submitRuling(caseId,1,keccak256("initial ruling"),keccak256("initial remedy"),bytes32(0));
        vm.expectRevert();rulings.finalizeRuling(caseId);
        vm.prank(SELLER);cases.appeal(caseId);
        vm.prank(BUYER);cases.submitEvidence(caseId,keccak256("buyer appeal evidence"));
        bytes32 remedy=keccak256(abi.encode(keccak256("420/market/arbitration/refund/v1"),block.chainid,caseId,uint8(1),ORDER,paymentId,BUYER,ASSET,uint256(40)));
        rulings.submitRuling(caseId,1,keccak256("appeal ruling"),remedy,bytes32(0));
        vm.prank(BUYER);vm.expectRevert();cases.appeal(caseId);
        vm.warp(block.timestamp+101);rulings.finalizeRuling(caseId);
        require(cases.getCase(caseId).state==ArbitrationCaseRegistry420.State.FINALIZED);
        require(rulings.getRuling(caseId,1).remedyCommitment==remedy);
        require(payments.getPayment(paymentId).refundedAmount==0&&BUYER.balance==900,"ruling must not move funds");
        vm.prank(BUYER);vm.expectRevert();payments.applyRefund(paymentId,40,false);
        payments.applyRefund(paymentId,40,false);
        vm.deal(address(this),40);refunds.fundAuthorizedRefund{value:40}(paymentId,ASSET,40);
        vm.prank(BUYER);vm.expectRevert();refunds.executeFundedRefund(remedy,paymentId,ASSET,BUYER,40,100,remedy);
        vm.expectRevert();refunds.executeFundedRefund(remedy,paymentId,ASSET,SELLER,40,100,remedy);
        refunds.executeFundedRefund(remedy,paymentId,ASSET,BUYER,40,100,remedy);
        require(refunds.fundedRefundExecuted(remedy)&&refunds.deliveredByPayment(paymentId)==40&&BUYER.balance==940);
        vm.expectRevert();refunds.executeFundedRefund(remedy,paymentId,ASSET,BUYER,40,100,remedy);
        require(orders.orderStatus(ORDER)==OrderRegistry420.Status.DISPUTED&&inventory.available(LISTING)==4,"partial remedy must not release stock");
    }
}
