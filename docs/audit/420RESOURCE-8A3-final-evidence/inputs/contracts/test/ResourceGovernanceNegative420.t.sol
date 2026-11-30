// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "./ResourceEmergencyBehaviour420.t.sol";

contract ResourceGovernanceNegative420Test is ResourceEmergencyBehaviour420Test {
    function _rejectRoles(address target,bytes memory data) internal {
        _deny(address(this),target,data);
        _deny(OPERATOR,target,data);
        _deny(OUTSIDER,target,data);
    }

    function testA103ResourceCapabilitiesDoNotConferGovernance() public {
        bytes32 component=ResourceIds420.COMPONENT_RESOURCE;
        bytes32 action=ResourceIds420.ACTION_SET_PROVIDER_STATE;
        bytes32 scope=auth.scopeProvider(providerId);
        _govern(address(caps),abi.encodeCall(caps.createGrant,(keccak256("delegated provider control"),OUTSIDER,component,action,scope,0,0,0,0,0)));
        require(auth.isProviderAuthorized(OUTSIDER,providerId,action),"positive capability control");
        _rejectRoles(address(providers),abi.encodeCall(providers.publishCollateralPolicy,(2 ether,1 ether,uint64(1 days),uint32(10000),false,REMEDIATION)));
        _rejectRoles(address(policy),abi.encodeCall(policy.setPolicy,(ResourceIds420.SERVICE_RELAY,TERMS,uint64(1 days),uint128(100),true)));
        _rejectRoles(address(providers),abi.encodeCall(providers.setAdmissionSuspended,(true)));
        _rejectRoles(address(providers),abi.encodeCall(providers.setDisciplinarySuspension,(providerId,true,EVIDENCE)));
        _rejectRoles(address(providers),abi.encodeCall(providers.disqualifyProvider,(providerId,EVIDENCE)));
        require(providers.collateralPolicyRevision()==1 && !providers.admissionSuspended() && !providers.permanentlyDisqualified(providerId),"unauthorized state mutation");
        GovernanceTimelock forged=new GovernanceTimelock(address(this));
        bytes32 id=keccak256("forged emergency");
        forged.schedule(id,address(providers),0,abi.encodeCall(providers.setAdmissionSuspended,(true)),GovernanceTimelock.Class.G1);
        vm.warp(block.timestamp+7 days);
        _deny(OUTSIDER,address(forged),abi.encodeCall(forged.execute,(id)));
        require(!providers.admissionSuspended(),"foreign timelock accepted");
        _govern(address(providers),abi.encodeCall(providers.setDisciplinarySuspension,(providerId,true,EVIDENCE)));
        _rejectRoles(address(providers),abi.encodeCall(providers.reinstateProvider,(providerId,REMEDIATION)));
        _rejectRoles(address(providers),abi.encodeCall(providers.setState,(providerId,ResourceProviderRegistry420.State.ACTIVE)));
        require(providers.disciplinarySuspension(providerId) && providers.disciplineEvidence(providerId)==EVIDENCE,"discipline bypass");
    }

    function testA103OneTimeDependenciesRejectReplacementEvenFromGovernance() public {
        _rejectRoles(address(capacity),abi.encodeCall(capacity.bindAgreementRegistry,(address(agreements))));
        _rejectRoles(address(agreements),abi.encodeCall(agreements.bindSettlementController,(address(settlements))));
        _rejectRoles(address(sessions),abi.encodeCall(sessions.bindEconomicSettlementController,(address(settlements))));
        _rejectRoles(address(collateral),abi.encodeCall(collateral.configureReservationController,(address(sessions),true)));
        _govern(address(capacity),abi.encodeCall(capacity.bindAgreementRegistry,(address(agreements))));
        _govern(address(agreements),abi.encodeCall(agreements.bindSettlementController,(address(settlements))));
        _govern(address(sessions),abi.encodeCall(sessions.bindEconomicSettlementController,(address(settlements))));
        _rejectGovernance(address(providers),abi.encodeCall(providers.bindCollateral,(address(collateral))));
        _rejectGovernance(address(capacity),abi.encodeCall(capacity.bindAgreementRegistry,(address(agreements))));
        _rejectGovernance(address(agreements),abi.encodeCall(agreements.bindSettlementController,(address(sessions))));
        _rejectGovernance(address(sessions),abi.encodeCall(sessions.bindEconomicSettlementController,(address(agreements))));
        require(address(providers.collateral())==address(collateral) && agreements.settlementController()==address(settlements) && sessions.economicSettlementController()==address(settlements),"binding changed");
    }

    function testA103UnauthorizedCapabilityOperationsAndRotationDisposition() public {
        bytes32 component=ResourceIds420.COMPONENT_RESOURCE;
        bytes32 action=ResourceIds420.ACTION_SET_PROVIDER_STATE;
        bytes32 scope=auth.scopeProvider(providerId);
        bytes32 id=keccak256("A103 existing metered grant");
        bytes memory issue=abi.encodeCall(caps.createGrant,(id,OUTSIDER,component,action,scope,10,20,uint64(365 days),0,0));
        _rejectRoles(address(caps),abi.encodeCall(caps.registerProtocolComponent,(keccak256("forged component"),OUTSIDER)));
        _rejectRoles(address(caps),abi.encodeCall(caps.updateProtocolComponentAuthority,(component,OUTSIDER)));
        _rejectRoles(address(caps),abi.encodeCall(caps.transferComponentRegistrar,(OUTSIDER)));
        _rejectRoles(address(caps),issue);
        _govern(address(caps),issue);
        _rejectRoles(address(caps),abi.encodeCall(caps.consume,(id,uint256(5))));
        require(caps.usage(id).used==0,"unauthorized usage");
        _govern(address(caps),abi.encodeCall(caps.consume,(id,uint256(5))));
        uint64 period=caps.usage(id).periodIndex;
        require(caps.usage(id).used==5,"authorized consumption failed");
        GovernanceTimelock next=new GovernanceTimelock(address(this));
        _govern(address(caps),abi.encodeCall(caps.updateProtocolComponentAuthority,(component,address(next))));
        // Rotation transfers administration, not grant ownership or quota history.
        require(caps.componentAuthority(component)==address(next) && caps.activeGrantId(OUTSIDER,component,action,scope)==id,"rotation lost grant");
        require(!caps.grant(id).revoked && caps.isAuthorized(OUTSIDER,component,action,scope,10),"existing grant unexpectedly revoked");
        require(caps.usage(id).periodIndex==period && caps.usage(id).used==5,"rotation reset quota");
        _rejectGovernance(address(caps),abi.encodeCall(caps.consume,(id,uint256(1))));
        _rejectGovernance(address(caps),abi.encodeCall(caps.revokeGrant,(id)));
        bytes32 replacement=keccak256("A103 replacement grant");
        bytes memory replacementData=abi.encodeCall(caps.createGrant,(replacement,OUTSIDER,component,action,scope,10,20,uint64(365 days),0,0));
        _rejectGovernance(address(caps),replacementData);
        _next(next,abi.encodeCall(caps.consume,(id,uint256(5))));
        require(caps.usage(id).used==10,"new authority cannot consume inherited grant");
        _next(next,replacementData);
        require(caps.grant(id).revoked && caps.activeGrantId(OUTSIDER,component,action,scope)==replacement,"replacement did not revoke old grant");
        _next(next,abi.encodeCall(caps.revokeGrant,(replacement)));
        require(!caps.isAuthorized(OUTSIDER,component,action,scope,1),"revoked replacement active");
    }

    function _next(GovernanceTimelock next,bytes memory data) internal {
        bytes32 id=keccak256(abi.encode(++sequence,data));
        next.schedule(id,address(caps),0,data,GovernanceTimelock.Class.G1);
        vm.warp(block.timestamp+7 days);
        next.execute(id);
    }

    function testA103CollateralReleaseRequiresCanonicalController() public {
        (bytes32 sid,,)=_openExisting();
        bytes32 pos=collateral.positionId(providerId);
        bytes32 reservation=sessions.collateralReservation(sid);
        uint256 exposure=collateral.outstandingExposure(pos);
        _govern(address(providers),abi.encodeCall(providers.setAdmissionSuspended,(true)));
        vm.prank(CONSUMER); sessions.cancelSession(sid);
        _rejectRoles(address(collateral),abi.encodeCall(collateral.releaseExposure,(reservation)));
        _rejectRoles(address(sessions),abi.encodeCall(sessions.releaseDischargedSession,(sid)));
        _rejectGovernance(address(collateral),abi.encodeCall(collateral.releaseExposure,(reservation)));
        _rejectGovernance(address(sessions),abi.encodeCall(sessions.releaseDischargedSession,(sid)));
        require(!sessions.collateralReleased(sid) && collateral.outstandingReservations(pos)==1 && collateral.outstandingExposure(pos)==exposure && collateral.custodyInvariant(),"unauthorized release");
    }
}
