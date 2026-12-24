// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "./MarketPaySettlementAdapter420.t.sol";
import "./RefundManager420Funded.t.sol";

contract HSMR05RefundRecoveryTest is MarketPaySettlementAdapter420Test {
    receive() external payable {}
    function _merchantRefund(bytes32 rid,bytes32 paymentId,uint256 amount) private {
        vm.prank(SELLER);
        refunds.payMerchantRefund{value:amount}(rid,paymentId,amount,keccak256("refund reason"));
    }
    function _assertTotals(bytes32 id,uint256 authorized,uint256 delivered,uint256 escrow) private view {
        require(payments.getPayment(id).refundedAmount==authorized,"authorized");
        require(refunds.deliveredByPayment(id)==delivered,"delivered");
        require(refunds.refundedByPayment(id)==delivered,"recorded");
        require(refunds.authorizedRefundEscrow(id)==escrow,"escrow");
        require(address(refunds).balance==escrow,"native custody");
        require(inventory.conserved(LISTING),"inventory");
    }
    function testHSMR05MerchantPartialFullDuplicateAndActualBalances() public {
        bytes32 id=_ready();reporter.reconcilePayment(ORDER);
        vm.deal(SELLER,100);
        bytes32 first=keccak256("first");
        _merchantRefund(first,id,40);
        _assertTotals(id,40,40,0);
        require(BUYER.balance==940&&SELLER.balance==60&&PAYOUT.balance==100);
        require(orders.orderStatus(ORDER)==OrderRegistry420.Status.PAID&&inventory.available(LISTING)==4);
        vm.prank(SELLER);vm.expectRevert();refunds.payMerchantRefund{value:40}(first,id,40,keccak256("reason"));
        vm.prank(SELLER);vm.expectRevert();refunds.payMerchantRefund{value:59}(keccak256("underfund"),id,60,bytes32(0));
        vm.deal(SELLER,61);
        vm.prank(SELLER);vm.expectRevert();refunds.payMerchantRefund{value:61}(keccak256("over"),id,61,bytes32(0));
        _assertTotals(id,40,40,0);
        _merchantRefund(keccak256("second"),id,60);
        require(BUYER.balance==1000&&SELLER.balance==1&&PAYOUT.balance==100);
        _assertTotals(id,100,100,0);
        require(orders.orderStatus(ORDER)==OrderRegistry420.Status.PAID);
        reporter.reconcilePayment(ORDER);
        require(orders.orderStatus(ORDER)==OrderRegistry420.Status.REFUNDED&&inventory.available(LISTING)==5);
        reporter.reconcilePayment(ORDER);
        require(BUYER.balance==1000);
    }
    function testHSMR05GovernanceEscrowUnwindAndCrossRouteRace() public {
        bytes32 id=_ready();reporter.reconcilePayment(ORDER);
        payments.applyRefund(id,60,false);
        vm.deal(address(this),60);refunds.fundAuthorizedRefund{value:60}(id,ASSET,60);
        _assertTotals(id,60,0,60);require(BUYER.balance==900);
        refunds.cancelAuthorizedRefundFunding(id,ASSET,20);
        require(address(this).balance==20);_assertTotals(id,60,0,40);
        vm.deal(SELLER,41);bytes32 same=keccak256("same request");
        _merchantRefund(same,id,40);
        _assertTotals(id,100,40,40);require(BUYER.balance==940&&SELLER.balance==1);
        vm.expectRevert();refunds.executeFundedRefund(same,id,ASSET,BUYER,40,100,bytes32(0));
        vm.prank(SELLER);vm.expectRevert();refunds.payMerchantRefund{value:1}(keccak256("excess"),id,1,bytes32(0));
        vm.expectRevert();reporter.reportRefund(ORDER);
        refunds.fundAuthorizedRefund{value:20}(id,ASSET,20);
        bytes32 gov=keccak256("governance request");
        refunds.executeFundedRefund(gov,id,ASSET,BUYER,60,100,keccak256("reason"));
        _assertTotals(id,100,100,0);
        require(BUYER.balance==1000&&refunds.fundedRefundExecuted(gov));
        vm.expectRevert();refunds.executeFundedRefund(gov,id,ASSET,BUYER,60,100,bytes32(0));
        reporter.reconcilePayment(ORDER);
        require(orders.orderStatus(ORDER)==OrderRegistry420.Status.REFUNDED&&inventory.available(LISTING)==5);
    }
    function testHSMR05CompletedRefundDoesNotReopenOrReleaseSoldStock() public {
        bytes32 id=_ready();reporter.reconcilePayment(ORDER);
        vm.prank(SELLER);orders.recordFulfillment(ORDER,keccak256("fulfilled"));
        vm.prank(BUYER);orders.completeOrder(ORDER);
        vm.deal(SELLER,100);
        _merchantRefund(keccak256("completed partial"),id,30);
        reporter.reconcilePayment(ORDER);
        _merchantRefund(keccak256("completed full"),id,70);
        reporter.reconcilePayment(ORDER);
        vm.expectRevert();reporter.reportRefund(ORDER);
        vm.prank(BUYER);vm.expectRevert();orders.cancelOrder(ORDER);
        require(orders.orderStatus(ORDER)==OrderRegistry420.Status.COMPLETED&&!reporter.refundReported(ORDER));
        require(inventory.available(LISTING)==4&&BUYER.balance==1000);
        _assertTotals(id,100,100,0);
    }
    function testHSMR05TipInclusiveMerchantRefundAndPreReportRecovery() public {
        bytes32 other=keccak256("tip refund order");bytes32 inv=_newOrder(other);
        InvoiceRegistry420.Invoice memory i=_terms(100);
        i.tipPolicyHash=quotes.tipCommitment(PAYOUT,10);_publish(inv,i);
        CanonicalPayQuote420.NativePolicy memory terms;
        terms.recipients=new address[](1);terms.recipients[0]=PAYOUT;
        terms.bps=new uint16[](1);terms.bps[0]=10000;terms.tipRecipient=PAYOUT;terms.tipMaximum=10;terms.tip=10;
        uint64 at=uint64(block.timestamp);
        CanonicalPayQuote420.NativeQuote memory q=quotes.quoteNativePolicy(inv,BUYER,2,at,terms);
        vm.prank(BUYER);bytes32 id=router.payNativeInvoiceWithPolicy{value:110}(inv,2,at,q.quoteId,terms);
        vm.deal(SELLER,110);
        _merchantRefund(keccak256("principal"),id,100);
        require(payments.getPayment(id).status==PaymentRegistry420.Status.PARTIALLY_REFUNDED);
        require(BUYER.balance==990&&orders.orderStatus(other)==OrderRegistry420.Status.CREATED);
        _merchantRefund(keccak256("tip"),id,10);
        reporter.reconcilePayment(other);
        require(orders.orderStatus(other)==OrderRegistry420.Status.REFUNDED&&inventory.available(LISTING)==4);
        require(BUYER.balance==1000&&PAYOUT.balance==110&&SELLER.balance==0);
        _assertTotals(id,110,110,0);
    }
    function testHSMR05MerchantWindowRevocationAndGovernedRecovery() public {
        bytes32 id=_ready();
        vm.deal(SELLER,100);
        vm.prank(BUYER);vm.expectRevert();refunds.payMerchantRefund{value:1}(keccak256("wrong caller"),id,1,bytes32(0));
        merchants.setStatus(MERCHANT,MerchantRegistry420.Status.REGISTERED,false);
        vm.prank(SELLER);vm.expectRevert();refunds.payMerchantRefund{value:1}(keccak256("inactive"),id,1,bytes32(0));
        merchants.setStatus(MERCHANT,MerchantRegistry420.Status.REGISTERED,true);
        vm.warp(block.timestamp+2001);
        vm.prank(SELLER);vm.expectRevert();refunds.payMerchantRefund{value:1}(keccak256("expired"),id,1,bytes32(0));
        require(BUYER.balance==900&&SELLER.balance==100);
        payments.applyRefund(id,100,true);
        vm.deal(address(this),100);refunds.fundAuthorizedRefund{value:100}(id,ASSET,100);
        refunds.executeFundedRefund(keccak256("governed after expiry"),id,ASSET,BUYER,100,100,bytes32(0));
        reporter.reconcilePayment(ORDER);
        require(BUYER.balance==1000&&orders.orderStatus(ORDER)==OrderRegistry420.Status.REFUNDED);
    }
    function testHSMR05TokenMerchantFundingActualConservation() public {
        RefundFundingTokenMock420 token=new RefundFundingTokenMock420();
        env.setSettlementAsset(address(token),keccak256("refund token"),true);
        // Separate unguarded canonical Pay token settlement fixture. No unsupported
        // browser conversion or guarded-token checkout route is asserted here.
        bytes32 inv=keccak256("token invoice");
        _publish(inv,_terms(100));
        token.mint(BUYER,100);vm.prank(BUYER);token.approve(address(settlement),100);
        bytes32 id=payments.createPayment(inv,BUYER,SELLER,address(token),100,address(token),100,bytes32(0),88);
        payments.recordFinalized(id,inv,keccak256("receipt"),address(token),100,0);
        address[] memory recipients=new address[](1);recipients[0]=SELLER;
        uint16[] memory bps=new uint16[](1);bps[0]=10000;
        vm.prank(BUYER);router.executeDirectTokenSplitSettlement(id,BUYER,address(token),100,recipients,bps,0);
        payments.recordSettled(id);
        require(token.balanceOf(BUYER)==0&&token.balanceOf(SELLER)==100);
        vm.prank(SELLER);token.approve(address(refunds),100);
        vm.prank(SELLER);refunds.payMerchantRefund(keccak256("token partial"),id,40,bytes32(0));
        require(token.balanceOf(BUYER)==40&&token.balanceOf(SELLER)==60&&token.balanceOf(address(refunds))==0);
        token.fail(true);
        vm.prank(SELLER);vm.expectRevert();refunds.payMerchantRefund(keccak256("token fail"),id,60,bytes32(0));
        require(payments.getPayment(id).refundedAmount==40&&refunds.deliveredByPayment(id)==40&&token.balanceOf(SELLER)==60);
        token.fail(false);
        vm.prank(SELLER);refunds.payMerchantRefund(keccak256("token full"),id,60,bytes32(0));
        require(token.balanceOf(BUYER)==100&&token.balanceOf(SELLER)==0&&token.balanceOf(address(refunds))==0);
        require(payments.getPayment(id).status==PaymentRegistry420.Status.REFUNDED&&refunds.deliveredByPayment(id)==100);
    }
    function testFuzzHSMR05ConcurrentRefundBudget(uint8 first,uint8 second) public {
        uint256 a=uint256(first)%100+1;uint256 b=uint256(second)%100+1;
        bytes32 id=_ready();reporter.reconcilePayment(ORDER);
        vm.deal(SELLER,200);
        _merchantRefund(keccak256("concurrent a"),id,a);
        if(a+b>100){
            vm.prank(SELLER);vm.expectRevert();refunds.payMerchantRefund{value:b}(keccak256("concurrent b"),id,b,bytes32(0));
            _assertTotals(id,a,a,0);
            require(BUYER.balance==900+a);
        }else{
            _merchantRefund(keccak256("concurrent b"),id,b);
            _assertTotals(id,a+b,a+b,0);
            require(BUYER.balance==900+a+b);
        }
        require(inventory.available(LISTING)==4);
    }
}
