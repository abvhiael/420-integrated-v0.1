// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "./ResourceGenesis420.t.sol";

contract ResourcePaymentSettlement420Test is ResourceGenesis420Test {
    function _paymentSetup() internal returns(Env memory e,ResourcePaymentSettlement420 p,bytes32 offer) {
        e=setup();
        p=ResourcePaymentSettlement420(e.sessions.economicSettlementController());
        (,,offer)=activateRelay(e);
    }
    function _open(Env memory e,bytes32 offer,uint256 nonce) internal returns(bytes32 id) {
        vm.prank(BOB); id=e.sessions.openCanonicalSession(offer,10,uint64(block.timestamp+90),nonce);
    }
    function testPaymentPartialAndFullConservation() public {
        (Env memory e,ResourcePaymentSettlement420 p,bytes32 offer)=_paymentSetup();
        bytes32 a=_open(e,offer,8001);
        bytes32 b=_open(e,offer,8002);
        ResourceCollateralFixture420.fundPayment(e.sessions,a);
        ResourceCollateralFixture420.fundPayment(e.sessions,b);
        _ack(e,a,4);
        _ack(e,b,10);
        vm.prank(BOB); e.sessions.closeSession(a);
        vm.prank(BOB); e.sessions.closeSession(b);
        uint256 providerBefore=ALICE.balance;
        uint256 consumerBefore=BOB.balance;
        p.discharge(a);
        require(ALICE.balance==providerBefore+8 && BOB.balance==consumerBefore+12,"partial transfer");
        require(p.totalReserved()==20 && p.custodyInvariant(),"isolation");
        p.discharge(b);
        require(ALICE.balance==providerBefore+28 && BOB.balance==consumerBefore+12,"full transfer");
        require(p.totalFunded()==40 && p.totalPaid()==28 && p.totalRefunded()==12 && p.totalReserved()==0 && p.custodyInvariant(),"conservation");
        (bool ok,)=address(p).call(abi.encodeCall(p.discharge,(a)));
        require(!ok,"duplicate payment");
        _a73Grant(e,a,8001,20,0,0,0,0);
        vm.prank(SETTLER); e.sessions.markSettled(a,8);
        p.releaseCollateral(a);
        require(e.sessions.collateralReleased(a) && !e.sessions.collateralReleased(b),"collateral isolation");
    }
    function testFundingRequiredAndZeroCancellation() public {
        (Env memory e,ResourcePaymentSettlement420 p,bytes32 offer)=_paymentSetup();
        bytes32 id=_open(e,offer,8003);
        require(!e.sessions.isOpen(id),"unfunded service");
        vm.deal(BOB,20);
        vm.prank(BOB); (bool ok,)=address(p).call{value:19}(abi.encodeCall(p.reserve,(id)));
        require(!ok,"underfunded reservation");
        vm.prank(ALICE); (ok,)=address(p).call{value:20}(abi.encodeCall(p.reserve,(id)));
        require(!ok,"foreign funding");
        ResourceCollateralFixture420.fundPayment(e.sessions,id);
        require(e.sessions.isOpen(id),"funded service unavailable");
        vm.prank(BOB); e.sessions.cancelSession(id);
        uint256 beforeBalance=BOB.balance;
        p.discharge(id);
        require(BOB.balance==beforeBalance+20 && p.totalPaid()==0 && p.custodyInvariant(),"zero cancellation");
        p.releaseCollateral(id);
        require(e.sessions.collateralReleased(id),"cancel collateral");
    }
    function testExpiryAndDisputeHold() public {
        (Env memory e,ResourcePaymentSettlement420 p,bytes32 offer)=_paymentSetup();
        bytes32 id=_open(e,offer,8004);
        ResourceCollateralFixture420.fundPayment(e.sessions,id);
        _ack(e,id,3);
        vm.prank(BOB); e.sessions.disputeUsage(id,keccak256("disputed"));
        vm.warp(block.timestamp+91);
        p.discharge(id);
        require(p.totalReserved()==20 && p.totalPaid()==0,"hold paid");
        (bool ok,)=address(p).call(abi.encodeCall(p.discharge,(id)));
        require(!ok,"early release");
        vm.prank(ALICE); (ok,)=address(p).call(abi.encodeCall(p.resolveDispute,(id,keccak256("decision"))));
        require(!ok,"unauthorized adjudication");
        p.resolveDispute(id,keccak256("decision"));
        p.discharge(id);
        require(p.totalPaid()==6 && p.totalRefunded()==14 && p.custodyInvariant(),"dispute altered accepted debt");
    }
    function testMarkerRequiresEconomicEvidence() public {
        (Env memory e,ResourcePaymentSettlement420 p,bytes32 offer)=_paymentSetup();
        bytes32 id=_open(e,offer,8005);
        ResourceCollateralFixture420.fundPayment(e.sessions,id);
        _ack(e,id,4);
        vm.prank(BOB); e.sessions.closeSession(id);
        _a73Grant(e,id,8005,20,0,0,0,0);
        vm.prank(SETTLER); (bool ok,)=address(e.sessions).call(abi.encodeCall(e.sessions.markSettled,(id,uint256(8))));
        require(!ok,"unpaid marker");
        p.discharge(id);
        vm.prank(SETTLER); (ok,)=address(e.sessions).call(abi.encodeCall(e.sessions.markSettled,(id,uint256(9))));
        require(!ok,"inflated marker");
        vm.prank(SETTLER); e.sessions.markSettled(id,8);
    }
}
