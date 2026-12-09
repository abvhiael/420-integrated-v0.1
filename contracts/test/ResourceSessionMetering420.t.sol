// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "./ResourceGenesis420.t.sol";

contract ResourceSessionMetering420Test is ResourceGenesis420Test {
    function test8A4AuthenticatedFinalUsageAndDispute() public {
        Env memory e=setup();
        (,,bytes32 offer)=activateRelay(e);
        bytes32 id=_a71Open(e,e.sessions,BOB,offer,9001);
        bytes32 evidence=keccak256("metered");
        vm.prank(BOB);
        (bool ok,)=address(e.sessions).call(abi.encodeCall(e.sessions.acknowledgeUsage,(id,uint128(4),evidence)));
        require(!ok,"fabricated receipt");
        _a74Submit(e,ALICE,id,4,evidence);
        vm.prank(ALICE);
        (ok,)=address(e.sessions).call(abi.encodeCall(e.sessions.acknowledgeUsage,(id,uint128(4),evidence)));
        require(!ok,"provider self acknowledgement");
        vm.prank(BOB); e.sessions.acknowledgeUsage(id,4,evidence);
        bytes32 disputed=keccak256("inflated");
        _a74Submit(e,ALICE,id,10,disputed);
        vm.prank(BOB); e.sessions.disputeUsage(id,disputed);
        vm.prank(BOB); e.sessions.closeSession(id);
        ResourceSessionRegistry420.Metering memory m=e.sessions.getMetering(id);
        require(m.finalized && m.finalUnits==4 && m.finalAmount420==8 && m.unitPrice420==2 && m.termsHash==keccak256("terms"),"final economics");
        _a73Grant(e,id,999,20,0,0,0,0);
        vm.prank(SETTLER);
        (ok,)=address(e.sessions).call(abi.encodeCall(e.sessions.markSettled,(id,uint256(20))));
        require(!ok,"inflated claim");
        ResourcePaymentSettlement420 p=ResourcePaymentSettlement420(e.sessions.economicSettlementController()); p.discharge(id); p.resolveDispute(id,keccak256("resolution")); p.discharge(id);
        vm.prank(SETTLER); e.sessions.markSettled(id,8);
        vm.prank(SETTLER);
        (ok,)=address(e.sessions).call(abi.encodeCall(e.sessions.markSettled,(id,uint256(8))));
        require(!ok && !e.sessions.collateralReleased(id),"duplicate claim or release");
    }
    function test8A4OfferExpiryAndPermissionlessFinalization() public {
        Env memory e=setup();
        (,,bytes32 offer)=activateRelay(e);
        uint64 end=e.offers.getOffer(offer).validUntil;
        vm.prank(BOB);
        (bool ok,)=address(e.sessions).call(abi.encodeCall(e.sessions.openCanonicalSession,(offer,uint128(10),end+1,uint256(9002))));
        require(!ok,"offer expiry bypass");
        vm.prank(BOB); bytes32 id=e.sessions.openCanonicalSession(offer,10,end,9002);
        ResourceCollateralFixture420.fundPayment(e.sessions,id);
        _ack(e,id,2);
        vm.warp(uint256(end)+1);
        vm.prank(DELEGATE); e.sessions.finalizeExpiredSession(id);
        require(e.sessions.getMetering(id).finalAmount420==4 && !e.sessions.collateralReleased(id),"expiry accounting");
    }
    function test8A4CancellationPreservesAcceptedDebt() public {
        Env memory e=setup();
        (,,bytes32 offer)=activateRelay(e);
        bytes32 id=_a71Open(e,e.sessions,BOB,offer,9003);
        _ack(e,id,3);
        vm.prank(BOB); e.sessions.cancelSession(id);
        require(e.sessions.getMetering(id).finalAmount420==6,"cancel erased usage");
        _a73Grant(e,id,998,20,0,0,0,0);
        ResourcePaymentSettlement420(e.sessions.economicSettlementController()).discharge(id);
        vm.prank(SETTLER); e.sessions.markSettled(id,6);
        require(!e.sessions.collateralReleased(id),"cancel released exposure");
    }
}
