// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "./MarketPaySettlementAdapter420.t.sol";

contract HSMR04Callback420 {
    address[] private targets;
    bytes[] private payloads;
    uint256[] private values;
    uint256 public attempts;
    uint256 public successes;
    uint256 public received;
    function arm(address target, bytes calldata data) external {
        targets.push(target); payloads.push(data); values.push(0);
    }
    function armValue(address target,bytes calldata data,uint256 value) external {targets.push(target);payloads.push(data);values.push(value);}
    receive() external payable {
        received += msg.value;
        for(uint256 i;i<targets.length;++i){
            attempts++;
            (bool ok,) = targets[i].call{value:values[i]}(payloads[i]);
            if(ok) successes++;
        }
    }
}

contract HSMR04TokenCallback420 {
    mapping(address=>uint256) public balanceOf;
    mapping(address=>mapping(address=>uint256)) public allowance;
    address private target;
    bytes private payload;
    uint256 public attempts;
    uint256 public successes;
    bool private inside;
    function arm(address t,bytes calldata p) external { target=t;payload=p; }
    function mint(address to,uint256 n) external {balanceOf[to]+=n;}
    function approve(address s,uint256 n) external returns(bool){allowance[msg.sender][s]=n;return true;}
    function _callback() private {
        if(target!=address(0)&&!inside){
            inside=true;attempts++;
            (bool ok,)=target.call(payload);
            if(ok)successes++;
            inside=false;
        }
    }
    function transfer(address to,uint256 n) external returns(bool){
        _callback();balanceOf[msg.sender]-=n;balanceOf[to]+=n;return true;
    }
    function transferFrom(address from,address to,uint256 n) external returns(bool){
        _callback();allowance[from][msg.sender]-=n;balanceOf[from]-=n;balanceOf[to]+=n;return true;
    }
}

contract HSMR04CallbackSecurityTest is MarketPaySettlementAdapter420Test {
    function testHSMR04CallbackCannotCancelOrReenterInFlightCheckout() public {
        HSMR04Callback420 receiver=new HSMR04Callback420();
        vm.prank(SELLER);merchants.schedulePayout(MERCHANT,address(receiver),bytes32(0),uint64(block.timestamp));
        // Receiver is itself buyer of another valid guarded order, so denial is not just caller mismatch.
        bytes32 id2=keccak256("receiver order");
        vm.prank(address(receiver));orders.createOrder(id2,LISTING,1,1,ASSET,100);
        bytes32 inv2=reporter.invoiceIdForOrder(id2);_publish(inv2,_terms(100));
        uint64 at=uint64(block.timestamp);
        CanonicalPayQuote420.NativeQuote memory q2=quotes.quoteNative(inv2,address(receiver),2,at);
        receiver.armValue(address(router),abi.encodeCall(router.payNativeInvoice,(inv2,2,at,q2.quoteId)),100);
        receiver.arm(address(reporter),abi.encodeCall(reporter.reconcilePayment,(ORDER)));
        receiver.arm(address(orders),abi.encodeCall(orders.cancelOrder,(ORDER)));
        CanonicalPayQuote420.NativeQuote memory q=quotes.quoteNative(invoiceId,BUYER,1,at);
        vm.prank(BUYER);bytes32 id=router.payNativeInvoice{value:100}(invoiceId,1,at,q.quoteId);
        require(receiver.attempts()==3 && receiver.successes()==0 && receiver.received()==100);
        require(invoices.paidAmount(invoiceId)==100 && invoices.closed(invoiceId));
        require(!invoices.closed(inv2)&&!router.usedCheckoutNonces(address(receiver),2));
        require(payments.checkoutPaymentForInvoice(invoiceId)==id&&inventory.available(LISTING)==3);
        reporter.reconcilePayment(ORDER);require(orders.orderStatus(ORDER)==OrderRegistry420.Status.PAID);
        require(address(router).balance==0&&address(settlement).balance==0);
    }
    function testHSMR04CallbackTokenSplitCannotReenterAuthorizedRouter() public {
        HSMR04TokenCallback420 token=new HSMR04TokenCallback420();
        env.setSettlementAsset(address(token),keccak256("callback token"),true);
        token.mint(BUYER,100);vm.prank(BUYER);token.approve(address(settlement),100);
        address[] memory recipients=new address[](1);recipients[0]=PAYOUT;
        uint16[] memory bps=new uint16[](1);bps[0]=10000;
        bytes32 id=keccak256("token outer");
        token.arm(address(settlement),abi.encodeCall(settlement.executeDirectTokenSplit,(keccak256("nested"),BUYER,address(token),100,recipients,bps,0)));
        vm.prank(BUYER);router.executeDirectTokenSplitSettlement(id,BUYER,address(token),100,recipients,bps,0);
        require(token.attempts()==2&&token.successes()==0);
        require(token.balanceOf(BUYER)==0&&token.balanceOf(PAYOUT)==100&&token.balanceOf(address(settlement))==0);
        require(settlement.consumedSplit(id)&&!settlement.consumedSplit(keccak256("nested")));
        vm.prank(address(0xBAD));vm.expectRevert();router.executeDirectTokenSplitSettlement(keccak256("unauthorized"),BUYER,address(token),100,recipients,bps,0);
    }
    function testHSMR04CallbackRefundFundingAndDeliveryCannotReenter() public {
        HSMR04TokenCallback420 token=new HSMR04TokenCallback420();
        env.setSettlementAsset(address(token),keccak256("refund token"),true);
        bytes32 inv=keccak256("unguarded refund invoice");
        bytes32 id=payments.createPayment(inv,BUYER,SELLER,address(token),100,address(token),100,bytes32(0),77);
        payments.recordFinalized(id,inv,keccak256("receipt"),address(token),100,0);payments.recordSettled(id);
        payments.applyRefund(id,100,true);
        token.mint(address(this),100);token.approve(address(refunds),100);
        token.arm(address(refunds),abi.encodeCall(refunds.fundAuthorizedRefund,(id,address(token),100)));
        refunds.fundAuthorizedRefund(id,address(token),100);
        require(token.attempts()==1&&token.successes()==0&&refunds.authorizedRefundEscrow(id)==100);
        token.arm(address(refunds),abi.encodeCall(refunds.cancelAuthorizedRefundFunding,(id,address(token),100)));
        refunds.cancelAuthorizedRefundFunding(id,address(token),20);
        require(token.attempts()==2&&token.successes()==0&&refunds.authorizedRefundEscrow(id)==80);
        token.arm(address(refunds),abi.encodeCall(refunds.executeFundedRefund,(keccak256("nested refund"),id,address(token),BUYER,80,100,bytes32(0))));
        refunds.executeFundedRefund(keccak256("outer refund"),id,address(token),BUYER,80,100,bytes32(0));
        require(token.attempts()==3&&token.successes()==0);
        require(token.balanceOf(BUYER)==80&&token.balanceOf(address(refunds))==0&&token.balanceOf(address(this))==20);
        require(refunds.deliveredByPayment(id)==80&&refunds.refundedByPayment(id)==80&&refunds.authorizedRefundEscrow(id)==0);
    }
}
