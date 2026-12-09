// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "./ResourceGovernanceAdministration420.t.sol";

contract ResourceEmergencyBehaviour420Test is ResourceGovernanceAdministration420Test {
    bytes32 constant TERMS=keccak256("emergency terms");
    bytes32 constant ENDPOINT=keccak256("emergency endpoint");
    bytes32 constant CAPACITY=keccak256("emergency capacity");
    address constant CONSUMER=address(0xA203);

    function _rejectGovernance(address target,bytes memory data) internal {
        bytes32 id=keccak256(abi.encode(++sequence,target,data));
        timelock.schedule(id,target,0,data,GovernanceTimelock.Class.G1);
        vm.warp(block.timestamp+7 days);
        _deny(OUTSIDER,address(timelock),abi.encodeCall(timelock.execute,(id)));
        (,,,,,bool executed,)=timelock.operations(id);
        require(!executed,"failed action recorded as executed");
    }

    function _openExisting() internal returns(bytes32 sid,bytes32 offerId,ResourceReceiptRegistry420 receipts) {
        ResourceOfferRegistry420 offers=sessions.offers();
        ResourceNodeRegistry420 nodes=offers.nodes();
        _govern(address(collateral),abi.encodeCall(collateral.configureReservationController,(address(sessions),true)));
        _govern(address(policy),abi.encodeCall(policy.setPolicy,(ResourceIds420.SERVICE_RELAY,TERMS,uint64(90 days),uint128(1000),true)));
        bytes32 node=nodes.canonicalNodeId(providerId,ResourceIds420.SERVICE_RELAY,OPERATOR,ENDPOINT,CAPACITY);
        vm.prank(OPERATOR); nodes.registerNode(node,providerId,ResourceIds420.SERVICE_RELAY,OPERATOR,ENDPOINT,CAPACITY);
        vm.prank(OPERATOR); nodes.setState(node,ResourceNodeRegistry420.State.ACTIVE);
        _govern(address(sessions),abi.encodeCall(sessions.bindEconomicSettlementController,(address(payment))));
        uint64 end=uint64(block.timestamp+90 days);
        offerId=offers.canonicalOfferId(node,2,1000,TERMS,end);
        vm.prank(OPERATOR); offers.publishOffer(offerId,node,2,1000,TERMS,end);
        vm.deal(CONSUMER,200);
        vm.prank(CONSUMER); sid=sessions.openCanonicalSession{value:200}(offerId,100,end,1);
        receipts=new ResourceReceiptRegistry420(address(sessions),address(offers),address(nodes));
        _govern(address(sessions),abi.encodeCall(sessions.bindReceiptRegistry,(address(receipts))));
        require(collateral.outstandingReservations(collateral.positionId(providerId))==1,"reservation missing");
    }

    function testA102EmergencyStopsNewExposurePreservesReceiptsAndClose() public {
        (bytes32 sid,bytes32 offerId,ResourceReceiptRegistry420 receipts)=_openExisting();
        bytes32 pos=collateral.positionId(providerId);
        bytes32 reservation=sessions.collateralReservation(sid);
        uint256 exposure=collateral.outstandingExposure(pos);
        bytes32 grantId=keccak256("existing settlement authority");
        _govern(address(caps),abi.encodeCall(caps.createGrant,(grantId,OPERATOR,ResourceIds420.COMPONENT_RESOURCE,ResourceIds420.ACTION_SETTLE,auth.scopeSession(sid),200,0,0,0,0)));
        _govern(address(providers),abi.encodeCall(providers.setAdmissionSuspended,(true)));
        require(!sessions.offers().isEffective(offerId) && sessions.isOpen(sid),"emergency scope incorrect");
        _deny(CONSUMER,address(sessions),abi.encodeCall(sessions.openCanonicalSession,(offerId,uint128(100),uint64(block.timestamp+1 days),uint256(2))));
        require(collateral.outstandingExposure(pos)==exposure && collateral.outstandingReservations(pos)==1,"reservation changed");
        bytes32 receipt=receipts.canonicalReceiptId(sid,10,EVIDENCE);
        _deny(OUTSIDER,address(receipts),abi.encodeCall(receipts.submitReceipt,(receipt,sid,uint128(10),EVIDENCE)));
        vm.prank(OPERATOR); receipts.submitReceipt(receipt,sid,10,EVIDENCE);
        vm.prank(CONSUMER); sessions.acknowledgeUsage(sid,10,EVIDENCE);
        require(receipts.lastUnits(sid)==10,"legitimate receipt blocked");
        _deny(OUTSIDER,address(sessions),abi.encodeCall(sessions.closeSession,(sid)));
        vm.prank(CONSUMER); sessions.closeSession(sid);
        _deny(OUTSIDER,address(sessions),abi.encodeCall(sessions.markSettled,(sid,uint256(20))));
        _rejectGovernance(address(sessions),abi.encodeCall(sessions.markSettled,(sid,uint256(20))));
        payment.discharge(sid);
        vm.prank(OPERATOR); sessions.markSettled(sid,20);
        require(sessions.getSession(sid).state==ResourceSessionRegistry420.State.SETTLED,"authorized marker blocked");
        _rejectGovernance(address(sessions),abi.encodeCall(sessions.releaseDischargedSession,(sid)));
        _deny(OPERATOR,address(collateral),abi.encodeCall(collateral.releaseExposure,(reservation)));
        require(!sessions.collateralReleased(sid) && collateral.outstandingExposure(pos)==exposure,"marker released collateral");
        require(collateral.custodyInvariant(),"custody");
    }

    function testA102EmergencyCannotSeizeWithoutEvidenceAndDecision() public {
        bytes32 pos=collateral.positionId(providerId);
        _govern(address(providers),abi.encodeCall(providers.setAdmissionSuspended,(true)));
        uint256 before_=collateral.getPosition(pos).slashable;
        _rejectGovernance(address(collateral),abi.encodeCall(collateral.holdPenalty,(pos,bytes32(0),1 ether)));
        bytes32 key=keccak256(abi.encode("420/RESOURCE/COLLATERAL/PENALTY/V1",block.chainid,address(collateral),pos,EVIDENCE));
        _deny(OUTSIDER,address(collateral),abi.encodeCall(collateral.holdPenalty,(pos,EVIDENCE,1 ether)));
        _rejectGovernance(address(collateral),abi.encodeCall(collateral.authorizePenalty,(key,REMEDIATION,OUTSIDER)));
        _govern(address(collateral),abi.encodeCall(collateral.holdPenalty,(pos,EVIDENCE,1 ether)));
        _rejectGovernance(address(collateral),abi.encodeCall(collateral.executePenalty,(key,uint64(1))));
        _rejectGovernance(address(collateral),abi.encodeCall(collateral.authorizePenalty,(key,bytes32(0),OUTSIDER)));
        require(collateral.getPosition(pos).slashable==before_ && collateral.outstandingPenaltyHolds(pos)==1 ether,"unauthorized seizure");
        _govern(address(collateral),abi.encodeCall(collateral.dismissPenalty,(key)));
        require(collateral.outstandingPenaltyHolds(pos)==0 && collateral.getPosition(pos).slashable==before_ && collateral.custodyInvariant(),"dismissal confiscated funds");
    }

    function testA102EmergencyCannotBypassReinstatement() public {
        _govern(address(providers),abi.encodeCall(providers.setDisciplinarySuspension,(providerId,true,EVIDENCE)));
        _govern(address(providers),abi.encodeCall(providers.setAdmissionSuspended,(true)));
        _rejectGovernance(address(providers),abi.encodeCall(providers.reinstateProvider,(providerId,bytes32(0))));
        _rejectGovernance(address(providers),abi.encodeCall(providers.reinstateProvider,(providerId,REMEDIATION)));
        require(providers.disciplinarySuspension(providerId),"emergency bypassed suspension");
        _govern(address(providers),abi.encodeCall(providers.setAdmissionSuspended,(false)));
        require(!providers.isActive(providerId),"lifting emergency cleared discipline");
        _govern(address(providers),abi.encodeCall(providers.disqualifyProvider,(providerId,EVIDENCE)));
        _rejectGovernance(address(providers),abi.encodeCall(providers.reinstateProvider,(providerId,REMEDIATION)));
        require(providers.permanentlyDisqualified(providerId) && !providers.isActive(providerId),"permanent disqualification bypass");
    }

    function testA102EmergencyCannotBypassWithdrawalDelayOrHolds() public {
        (bytes32 sid,,)=_openExisting();
        bytes32 pos=collateral.positionId(providerId);
        _govern(address(providers),abi.encodeCall(providers.setAdmissionSuspended,(true)));
        _govern(address(collateral),abi.encodeCall(collateral.holdPenalty,(pos,EVIDENCE,1 ether)));
        vm.prank(OPERATOR); collateral.requestExit(pos);
        require(!collateral.canWithdraw(pos),"premature withdrawal");
        _deny(OPERATOR,address(collateral),abi.encodeCall(collateral.withdraw,(pos)));
        vm.warp(collateral.withdrawableAt(pos));
        _deny(OPERATOR,address(collateral),abi.encodeCall(collateral.withdraw,(pos)));
        vm.prank(CONSUMER); sessions.cancelSession(sid);
        _rejectGovernance(address(sessions),abi.encodeCall(sessions.releaseDischargedSession,(sid)));
        _rejectGovernance(address(collateral),abi.encodeCall(collateral.withdraw,(pos)));
        require(!collateral.canWithdraw(pos) && collateral.outstandingReservations(pos)==1 && collateral.outstandingPenaltyHolds(pos)==1 ether,"emergency cleared obligations");
        require(collateral.withdrawnAmount(pos)==0 && collateral.custodyInvariant(),"custody lost");
    }
}
