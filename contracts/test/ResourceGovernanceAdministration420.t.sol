// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "./ResourceDeploymentBinding420.t.sol";
import "../src/resource/ResourcePaymentSettlement420.sol";
import "../src/governance/GovernanceTimelock.sol";

interface VmResourceGovernance420 {
    function prank(address) external;
    function warp(uint256) external;
    function deal(address,uint256) external;
}

contract ResourceGovernanceAdministration420Test {
    VmResourceGovernance420 constant vm=VmResourceGovernance420(address(uint160(uint256(keccak256("hevm cheat code")))));
    address constant OPERATOR=address(0xA101);
    address constant OUTSIDER=address(0xA102);
    bytes32 constant EVIDENCE=keccak256("A10.1 discipline");
    bytes32 constant REMEDIATION=keccak256("A10.1 remediation");
    GovernanceTimelock timelock;
    CapabilityRegistry420 caps;
    ResourceAuthorization420 auth;
    ResourceProviderRegistry420 providers;
    ResourcePolicyRegistry420 policy;
    ResourceProviderCollateral420 collateral;
    ResourceSessionRegistry420 sessions;
    StorageCapacityRegistry420 capacity;
    StorageAgreementRegistry420 agreements;
    StorageSettlementRegistry420 settlements;
    ResourcePaymentSettlement420 payment;
    bytes32 providerId;
    uint256 sequence;

    function _deny(address actor,address target,bytes memory data) internal {
        vm.prank(actor);
        (bool ok,)=target.call(data);
        require(!ok,"unauthorized governance action");
    }
    function _govern(address target,bytes memory data) internal {
        bytes32 id=keccak256(abi.encode(++sequence,target,data));
        _deny(OUTSIDER,address(timelock),abi.encodeCall(timelock.schedule,(id,target,0,data,GovernanceTimelock.Class.G1)));
        timelock.schedule(id,target,0,data,GovernanceTimelock.Class.G1);
        _deny(OUTSIDER,address(timelock),abi.encodeCall(timelock.execute,(id)));
        (,,,uint64 after_,,,)=timelock.operations(id);
        vm.warp(after_);
        vm.prank(OUTSIDER);
        timelock.execute(id);
        _deny(OUTSIDER,address(timelock),abi.encodeCall(timelock.execute,(id)));
    }
    function _deniedThenGovern(address target,bytes memory data) internal {
        _deny(address(this),target,data);
        _deny(OPERATOR,target,data);
        _deny(OUTSIDER,target,data);
        _govern(target,data);
    }
    function setUp() public {
        timelock=new GovernanceTimelock(address(this));
        caps=new CapabilityRegistry420();
        caps.transferComponentRegistrar(address(timelock));
        auth=new ResourceAuthorization420(address(caps));
        providers=new ResourceProviderRegistry420(address(auth),address(timelock));
        policy=new ResourcePolicyRegistry420(address(timelock));
        VaultAuthorization420 va=new VaultAuthorization420(address(caps));
        VaultPolicyRegistry420 vp=new VaultPolicyRegistry420(address(timelock));
        VaultRegistry420 vr=new VaultRegistry420(address(va),address(vp));
        VaultAccounting420 accounting=new VaultAccounting420(address(vr));
        bytes32 a=keccak256("auth"); bytes32 b=keccak256("asset"); bytes32 c=keccak256("release"); bytes32 d=keccak256("accounting");
        _govern(address(vp),abi.encodeCall(vp.setPolicy,(a,VaultIds420.POLICY_AUTHORIZATION,a,bytes32(0),true)));
        _govern(address(vp),abi.encodeCall(vp.setPolicy,(b,VaultIds420.POLICY_ASSET,b,bytes32(0),true)));
        _govern(address(vp),abi.encodeCall(vp.setPolicy,(c,VaultIds420.POLICY_RELEASE,c,bytes32(0),true)));
        _govern(address(vp),abi.encodeCall(vp.setPolicy,(d,VaultIds420.POLICY_ACCOUNTING,d,bytes32(0),true)));
        bytes32 vid=keccak256("420/RESOURCE/COLLATERAL/VAULT/V1");
        AssetVault420 vault=new AssetVault420(vid,address(vr),address(va),address(accounting),address(timelock));
        _govern(address(vr),abi.encodeCall(vr.registerVault,(vid,address(vault),VaultIds420.VAULT_COLLATERAL,a,b,c,d,bytes32(0),a,b)));
        collateral=new ResourceProviderCollateral420(address(providers),address(vault),address(vr),address(accounting));
        _deniedThenGovern(address(providers),abi.encodeCall(providers.bindCollateral,(address(collateral))));
        _govern(address(caps),abi.encodeCall(caps.registerProtocolComponent,(VaultIds420.COMPONENT_VAULT,address(timelock))));
        _govern(address(caps),abi.encodeCall(caps.registerProtocolComponent,(ResourceIds420.COMPONENT_RESOURCE,address(timelock))));
        bytes32[4] memory actions=[VaultIds420.ACTION_CREATE_OBLIGATION,VaultIds420.ACTION_CANCEL_OBLIGATION,VaultIds420.ACTION_RELEASE_OBLIGATION,VaultIds420.ACTION_CLAIM];
        for(uint256 i;i<actions.length;++i) {
            _govern(address(caps),abi.encodeCall(caps.createGrant,(keccak256(abi.encode(vid,actions[i])),address(collateral),VaultIds420.COMPONENT_VAULT,actions[i],va.scopeForVault(vid),0,0,0,0,0)));
        }
        _deniedThenGovern(address(providers),abi.encodeCall(providers.publishCollateralPolicy,(1 ether,1 ether,uint64(1 days),uint32(10000),true,EVIDENCE)));
        ResourceNodeRegistry420 nodes=new ResourceNodeRegistry420(address(auth),address(providers));
        ResourceOfferRegistry420 offers=new ResourceOfferRegistry420(address(nodes),address(providers),address(policy),address(auth));
        sessions=new ResourceSessionRegistry420(address(offers),address(auth));
        bytes32 paymentId=keccak256("420/RESOURCE/PAYMENT/VAULT/V1");
        AssetVault420 escrow=new AssetVault420(paymentId,address(vr),address(va),address(accounting),address(timelock));
        _govern(address(vr),abi.encodeCall(vr.registerVault,(paymentId,address(escrow),VaultIds420.VAULT_ESCROW,a,b,c,d,bytes32(0),a,b)));
        payment=new ResourcePaymentSettlement420(address(sessions),address(escrow),1 days);
        for(uint256 i;i<actions.length;++i) {
            _govern(address(caps),abi.encodeCall(caps.createGrant,(keccak256(abi.encode(paymentId,actions[i])),address(payment),VaultIds420.COMPONENT_VAULT,actions[i],va.scopeForVault(paymentId),0,0,0,0,0)));
        }
        StorageProofSchemeRegistry420 schemes=new StorageProofSchemeRegistry420(address(auth));
        capacity=new StorageCapacityRegistry420(address(auth),address(nodes),address(providers));
        StorageCommitmentRegistry420 commitments=new StorageCommitmentRegistry420(address(auth),address(providers),address(nodes),address(schemes));
        agreements=new StorageAgreementRegistry420(address(auth),address(offers),address(nodes),address(providers),address(schemes),address(commitments),address(capacity));
        StorageProofRegistry420 proofs=new StorageProofRegistry420(address(commitments),address(schemes),address(nodes));
        settlements=new StorageSettlementRegistry420(address(agreements),address(proofs));
        providerId=providers.canonicalProviderId(OPERATOR,1);
        vm.prank(OPERATOR); providers.registerProvider(providerId,OPERATOR,EVIDENCE,bytes32(0));
        vm.deal(OPERATOR,10 ether);
        vm.prank(OPERATOR); bytes32 position=collateral.deposit{value:10 ether}(providerId,EVIDENCE);
        vm.prank(OPERATOR); providers.updateProvider(providerId,EVIDENCE,position);
        vm.prank(OPERATOR); providers.setState(providerId,ResourceProviderRegistry420.State.ACTIVE);
    }
    function testA101PolicyAndAdmissionExclusive() public {
        _deniedThenGovern(address(providers),abi.encodeCall(providers.publishCollateralPolicy,(2 ether,1 ether,uint64(1 days),uint32(10000),true,REMEDIATION)));
        require(providers.collateralPolicyRevision()==2 && providers.minimumCollateral()==2 ether,"policy not published");
        _deniedThenGovern(address(providers),abi.encodeCall(providers.setAdmissionSuspended,(true)));
        require(providers.admissionSuspended() && !providers.isActive(providerId),"admission not suspended");
        _deniedThenGovern(address(providers),abi.encodeCall(providers.setAdmissionSuspended,(false)));
        require(!providers.admissionSuspended(),"admission not restored");
    }
    function testA101DisciplineReinstatementAndPermanentDisqualification() public {
        _deniedThenGovern(address(providers),abi.encodeCall(providers.setDisciplinarySuspension,(providerId,true,EVIDENCE)));
        require(providers.disciplinarySuspension(providerId) && providers.disciplineEvidence(providerId)==EVIDENCE,"discipline not recorded");
        _deny(OPERATOR,address(providers),abi.encodeCall(providers.setState,(providerId,ResourceProviderRegistry420.State.ACTIVE)));
        _deniedThenGovern(address(providers),abi.encodeCall(providers.reinstateProvider,(providerId,REMEDIATION)));
        require(!providers.disciplinarySuspension(providerId) && providers.disciplineEvidence(providerId)==REMEDIATION,"remediation missing");
        require(providers.disciplineRevision(providerId)==2,"revision");
        _deniedThenGovern(address(providers),abi.encodeCall(providers.disqualifyProvider,(providerId,EVIDENCE)));
        require(providers.permanentlyDisqualified(providerId),"disqualification missing");
        bytes memory data=abi.encodeCall(providers.reinstateProvider,(providerId,REMEDIATION));
        bytes32 id=keccak256("permanent denial");
        timelock.schedule(id,address(providers),0,data,GovernanceTimelock.Class.G1);
        vm.warp(block.timestamp+7 days);
        _deny(OUTSIDER,address(timelock),abi.encodeCall(timelock.execute,(id)));
        require(providers.permanentlyDisqualified(providerId),"permanent state changed");
    }
    function testA101CanonicalDependencyAndSettlementBinding() public {
        require(providers.governanceTimelock()==address(timelock) && policy.governanceTimelock()==address(timelock),"timelock identity");
        require(address(auth.capabilityRegistry())==address(caps) && address(providers.collateral())==address(collateral),"canonical dependency");
        _deniedThenGovern(address(collateral),abi.encodeCall(collateral.configureReservationController,(address(sessions),true)));
        _deniedThenGovern(address(capacity),abi.encodeCall(capacity.bindAgreementRegistry,(address(agreements))));
        _deniedThenGovern(address(agreements),abi.encodeCall(agreements.bindSettlementController,(address(settlements))));
        // Controller binding is a governance-only commitment to deployed code. Actual economic discharge is separately qualified.
        _deniedThenGovern(address(sessions),abi.encodeCall(sessions.bindEconomicSettlementController,(address(payment))));
        require(agreements.settlementController()==address(settlements) && sessions.economicSettlementController()==address(payment),"controller binding");
        require(sessions.economicSettlementCodeHash()==address(payment).codehash,"controller code hash");
    }
    function testA101CapabilityRegistrationRotationAndGrantLifecycle() public {
        bytes32 component=ResourceIds420.COMPONENT_RESOURCE;
        bytes32 action=ResourceIds420.ACTION_SET_PROVIDER_STATE;
        bytes32 scope=auth.scopeProvider(providerId);
        bytes32 id=keccak256("A10.1 grant");
        bytes memory issue=abi.encodeCall(caps.createGrant,(id,OPERATOR,component,action,scope,0,0,0,0,0));
        require(caps.componentRegistrar()==address(timelock),"registrar wiring");
        _deniedThenGovern(address(caps),abi.encodeCall(caps.registerProtocolComponent,(keccak256("A10.1 component"),address(timelock))));
        _deniedThenGovern(address(caps),issue);
        require(caps.isAuthorized(OPERATOR,component,action,scope,0),"grant missing");
        _deniedThenGovern(address(caps),abi.encodeCall(caps.revokeGrant,(id)));
        require(!caps.isAuthorized(OPERATOR,component,action,scope,0),"grant still active");
        GovernanceTimelock next=new GovernanceTimelock(address(this));
        _deniedThenGovern(address(caps),abi.encodeCall(caps.updateProtocolComponentAuthority,(component,address(next))));
        require(caps.componentAuthority(component)==address(next),"rotation missing");
        bytes memory issue2=abi.encodeCall(caps.createGrant,(keccak256("A10.1 replacement"),OPERATOR,component,action,scope,0,0,0,0,0));
        bytes32 oldId=keccak256("retired authority");
        timelock.schedule(oldId,address(caps),0,issue2,GovernanceTimelock.Class.G1);
        vm.warp(block.timestamp+7 days);
        _deny(OUTSIDER,address(timelock),abi.encodeCall(timelock.execute,(oldId)));
        bytes32 newId=keccak256("new authority");
        next.schedule(newId,address(caps),0,issue2,GovernanceTimelock.Class.G1);
        vm.warp(block.timestamp+7 days);
        next.execute(newId);
        require(caps.isAuthorized(OPERATOR,component,action,scope,0),"new authority failed");
    }
}
