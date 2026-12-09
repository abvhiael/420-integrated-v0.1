// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "../src/accounts/EntryPoint420.sol";
import "../src/accounts/SmartAccountFactory420.sol";
import "../src/resource/ResourceSessionRegistry420.sol";
import "../src/resource/ResourceReceiptRegistry420.sol";
import "../src/resource/StorageAgreementRegistry420.sol";
import "../src/resource/IStorageProofVerifier420.sol";
import "./helpers/ResourceCollateralFixture420.sol";

interface VmResourceSmart420 {
    function addr(uint256) external returns (address);
    function sign(uint256,bytes32) external returns (uint8,bytes32,bytes32);
    function prank(address) external;
    function deal(address,uint256) external;
    function warp(uint256) external;
    function expectRevert(bytes4) external;
}

// Only scheme registration is exercised, never proof validation.
contract A91UnusedProofVerifier420 is IStorageProofVerifier420 {
    function verifyStorageProof(bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,uint64,bytes calldata)
        external pure returns(bool) { return false; }
}

contract ResourceSmartAccountOwnership420Test {
    VmResourceSmart420 constant vm = VmResourceSmart420(address(uint160(uint256(keccak256("hevm cheat code")))));
    uint256 constant OWNER_PK = 0xA911;
    uint256 constant SESSION_PK = 0xA912;
    uint256 constant NEW_PK = 0xA913;
    address constant RECOVERY = address(0xA914);
    bytes32 constant META = keccak256("provider metadata");
    bytes32 constant ENDPOINT = keccak256("endpoint");
    bytes32 constant CAPACITY = keccak256("capacity");
    bytes32 constant TERMS = keccak256("terms");
    CapabilityRegistry420 caps;
    EntryPoint420 entryPoint;
    SmartAccount420 account;
    ResourceAuthorization420 auth;
    ResourceProviderRegistry420 providers;
    ResourceNodeRegistry420 nodes;
    ResourceOfferRegistry420 offers;
    ResourcePolicyRegistry420 policy;
    ResourceSessionRegistry420 sessions;
    ResourceReceiptRegistry420 receipts;
    address owner;
    address sessionKey;
    bytes32 providerId;
    bytes32 relayNode;
    bytes32 relayOffer;

    function setUp() public {
        owner = vm.addr(OWNER_PK);
        sessionKey = vm.addr(SESSION_PK);
        caps = new CapabilityRegistry420();
        caps.registerProtocolComponent(ResourceIds420.COMPONENT_RESOURCE,address(this));
        caps.registerProtocolComponent(VaultIds420.COMPONENT_VAULT,address(this));
        entryPoint = new EntryPoint420();
        SmartAccountFactory420 factory = new SmartAccountFactory420(address(entryPoint),address(caps));
        bytes32 salt = keccak256("A9.1");
        address predicted = factory.getAddress(owner,RECOVERY,salt);
        account = factory.createAccount(owner,RECOVERY,salt);
        require(address(account)==predicted && predicted.code.length>0,"deployed account identity");
        require(caps.componentAuthority(account.accountComponentId())==predicted,"account component");
        auth = new ResourceAuthorization420(address(caps));
        providers = new ResourceProviderRegistry420(address(auth),address(this));
        ResourceCollateralFixture420.deployWithRegistry(providers,caps);
        nodes = new ResourceNodeRegistry420(address(auth),address(providers));
        policy = new ResourcePolicyRegistry420(address(this));
        offers = new ResourceOfferRegistry420(address(nodes),address(providers),address(policy),address(auth));
        sessions = new ResourceSessionRegistry420(address(offers),address(auth));
        receipts = new ResourceReceiptRegistry420(address(sessions),address(offers),address(nodes));
        sessions.bindReceiptRegistry(address(receipts));
        ResourceCollateralFixture420.payment(sessions,caps);
        ResourceCollateralFixture420.enable(providers,address(sessions));
        policy.setPolicy(ResourceIds420.SERVICE_RELAY,TERMS,3600,10000,true);
        policy.setPolicy(ResourceIds420.SERVICE_STORE,TERMS,86400,10000,true);
        vm.prank(owner); account.enableSessionKey(sessionKey);
        providerId = providers.canonicalProviderId(address(account),1);
        bytes memory registration = abi.encodeCall(providers.registerProvider,(providerId,address(account),META,bytes32(0)));
        _denyRoles(address(providers),registration,ResourceProviderRegistry420.Unauthorized.selector);
        _ownerCall(address(providers),registration,0);
        require(providers.getProvider(providerId).operatorAccount==address(account),"stored provider principal");
        // Economic setup uses the actual deployed account and custody path.
        ResourceProviderCollateral420 collateral = ResourceProviderCollateral420(address(providers.collateral()));
        vm.deal(address(account),100 ether);
        bytes memory result = _ownerCall(address(collateral),abi.encodeCall(collateral.deposit,(providerId,keccak256("fund"))),100 ether);
        bytes32 position = abi.decode(result,(bytes32));
        _ownerCall(address(providers),abi.encodeCall(providers.updateProvider,(providerId,META,position)),0);
        _ownerCall(address(providers),abi.encodeCall(providers.setState,(providerId,ResourceProviderRegistry420.State.ACTIVE)),0);
        (relayNode,relayOffer) = _publish(ResourceIds420.SERVICE_RELAY);
    }

    function _publish(bytes32 service) internal returns(bytes32 nodeId,bytes32 offerId) {
        nodeId = nodes.canonicalNodeId(providerId,service,address(account),ENDPOINT,CAPACITY);
        bytes memory registration = abi.encodeCall(nodes.registerNode,(nodeId,providerId,service,address(account),ENDPOINT,CAPACITY));
        _denyRoles(address(nodes),registration,ResourceNodeRegistry420.Unauthorized.selector);
        _ownerCall(address(nodes),registration,0);
        require(nodes.getNode(nodeId).operatorAccount==address(account),"stored node principal");
        _ownerCall(address(nodes),abi.encodeCall(nodes.setState,(nodeId,ResourceNodeRegistry420.State.ACTIVE)),0);
        uint64 until = uint64(block.timestamp+100000);
        offerId = offers.canonicalOfferId(nodeId,2,1000,TERMS,until);
        bytes memory publish = abi.encodeCall(offers.publishOffer,(offerId,nodeId,uint128(2),uint128(1000),TERMS,until));
        _denyRoles(address(offers),publish,ResourceOfferRegistry420.Unauthorized.selector);
        _ownerCall(address(offers),publish,0);
    }

    function _ownerCall(address target,bytes memory data,uint256 value) internal returns(bytes memory) {
        vm.prank(owner);
        return account.execute(target,value,data);
    }

    function _deny(address actor,address target,bytes memory data,bytes4 reason) internal {
        vm.prank(actor);
        (bool ok,bytes memory result) = target.call(data);
        require(!ok && result.length>=4 && bytes4(result)==reason,"direct caller inherited principal or wrong revert");
    }

    function _denyRoles(address target,bytes memory data,bytes4 reason) internal {
        _deny(owner,target,data,reason);
        _deny(RECOVERY,target,data,reason);
        _deny(sessionKey,target,data,reason);
    }

    function _op(uint256 pk,uint192 lane,bytes memory callData) internal returns(PackedUserOperation420 memory op) {
        op.sender=address(account);
        op.nonce=entryPoint.getNonce(address(account),lane);
        op.callData=callData;
        bytes32 hash=entryPoint.getUserOpHash(op);
        (uint8 v,bytes32 r,bytes32 s)=vm.sign(pk,ECDSA420.toEthSignedMessageHash(hash));
        op.signature=abi.encodePacked(r,s,v);
    }

    function _ownerOp(address target,bytes memory data,uint256 pk) internal returns(bytes memory) {
        (bool ok,bytes memory result)=entryPoint.handleOp(_op(pk,0,abi.encodeCall(account.execute,(target,0,data))));
        require(ok,"owner user operation failed");
        bytes memory decoded=abi.decode(result,(bytes));
        if(target==address(sessions) && bytes4(data)==sessions.openCanonicalSession.selector) {
            bytes32 id=abi.decode(decoded,(bytes32));
            uint256 amount=sessions.getSession(id).maxSpend420;
            vm.deal(address(account),address(account).balance+amount);
            _ownerCall(sessions.economicSettlementController(),abi.encodeCall(ResourcePaymentSettlement420.reserve,(id)),amount);
        }
        return decoded;
    }

    function _sessionOp(address target,bytes memory data) internal returns(PackedUserOperation420 memory) {
        SmartAccount420.Call[] memory calls=new SmartAccount420.Call[](1);
        calls[0]=SmartAccount420.Call(target,0,data);
        return _op(SESSION_PK,uint192(uint160(sessionKey)),abi.encodeCall(account.executeSession,(sessionKey,calls)));
    }

    function testA91OwnerUserOpStoresAccountAsConsumerAndProtectsLifecycle() public {
        bytes32 id=sessions.canonicalSessionId(address(account),relayOffer,1);
        bytes memory data=abi.encodeCall(sessions.openCanonicalSession,(relayOffer,uint128(10),uint64(block.timestamp+100),uint256(1)));
        require(abi.decode(_ownerOp(address(sessions),data,OWNER_PK),(bytes32))==id,"session identity");
        require(sessions.getSession(id).consumer==address(account),"consumer is not account");
        require(id!=sessions.canonicalSessionId(owner,relayOffer,1),"controller alias");
        bytes memory receipt=abi.encodeCall(receipts.submitReceipt,(receipts.canonicalReceiptId(id,1,META),id,uint128(1),META));
        _denyRoles(address(receipts),receipt,ResourceReceiptRegistry420.Unauthorized.selector);
        _ownerCall(address(receipts),receipt,0);
        bytes memory close=abi.encodeCall(sessions.closeSession,(id));
        _denyRoles(address(sessions),close,ResourceSessionRegistry420.Unauthorized.selector);
        _ownerOp(address(sessions),close,OWNER_PK);
        require(sessions.getSession(id).state==ResourceSessionRegistry420.State.CLOSED,"session not closed");
    }

    function testA91SessionGrantExecutesAsAccountButNeverDirectly() public {
        bytes memory data=abi.encodeCall(sessions.openCanonicalSession,(relayOffer,uint128(10),uint64(block.timestamp+100),uint256(2)));
        {
            PackedUserOperation420 memory rejected = _sessionOp(address(sessions),data);
            vm.expectRevert(EntryPoint420.ValidationFailed.selector);
            entryPoint.handleOp(rejected);
        }
        vm.prank(owner); account.createSessionGrant(sessionKey,address(sessions),sessions.openCanonicalSession.selector,0,0,0,0,0);
        (bool ok,)=entryPoint.handleOp(_sessionOp(address(sessions),data));
        require(!ok,"unmetered session opening must be denied");
        _ownerOp(address(sessions),data,OWNER_PK);
        bytes32 id=sessions.canonicalSessionId(address(account),relayOffer,2);
        require(sessions.getSession(id).consumer==address(account),"session key became consumer");
        bytes memory cancel=abi.encodeCall(sessions.cancelSession,(id));
        _denyRoles(address(sessions),cancel,ResourceSessionRegistry420.Unauthorized.selector);
        {
            PackedUserOperation420 memory rejected = _sessionOp(address(sessions),cancel);
            vm.expectRevert(EntryPoint420.ValidationFailed.selector);
            entryPoint.handleOp(rejected);
        }
        vm.prank(owner); account.createSessionGrant(sessionKey,address(sessions),sessions.cancelSession.selector,0,0,0,0,0);
        (ok,)=entryPoint.handleOp(_sessionOp(address(sessions),cancel));
        require(ok && sessions.getSession(id).state==ResourceSessionRegistry420.State.CANCELLED,"scoped cancellation");
    }

    function testA91RecoveryChangesControllerNotResourcePrincipal() public {
        address next=vm.addr(NEW_PK);
        vm.prank(RECOVERY); account.proposeRecovery(next);
        vm.warp(account.recoveryExecutableAt());
        vm.prank(RECOVERY); account.finalizeRecovery();
        require(account.owner()==next && account.sessionEpoch(sessionKey)!=account.authorizationEpoch(),"recovery epoch");
        bytes memory retire=abi.encodeCall(providers.setState,(providerId,ResourceProviderRegistry420.State.RETIRED));
        _denyRoles(address(providers),retire,ResourceProviderRegistry420.Unauthorized.selector);
        _deny(next,address(providers),retire,ResourceProviderRegistry420.Unauthorized.selector);
        {
            PackedUserOperation420 memory rejected = _op(OWNER_PK,0,abi.encodeCall(account.execute,(address(providers),0,retire)));
            vm.expectRevert(EntryPoint420.ValidationFailed.selector);
            entryPoint.handleOp(rejected);
        }
        _ownerOp(address(providers),retire,NEW_PK);
        require(providers.getProvider(providerId).operatorAccount==address(account),"recovery changed resource principal");
        require(providers.getProvider(providerId).state==ResourceProviderRegistry420.State.RETIRED,"new controller execution");
    }

    function testA91StorageAgreementUsesSameAccountPrincipal() public {
        (,bytes32 offer)=_publish(ResourceIds420.SERVICE_STORE);
        StorageProofSchemeRegistry420 schemes=new StorageProofSchemeRegistry420(address(auth));
        StorageCommitmentRegistry420 commitments=new StorageCommitmentRegistry420(address(auth),address(providers),address(nodes),address(schemes));
        StorageCapacityRegistry420 capacity=new StorageCapacityRegistry420(address(auth),address(nodes),address(providers));
        StorageAgreementRegistry420 agreements=new StorageAgreementRegistry420(address(auth),address(offers),address(nodes),address(providers),address(schemes),address(commitments),address(capacity));
        capacity.bindAgreementRegistry(address(agreements));
        bytes32 scheme=keccak256("A9.1 proof");
        caps.createGrant(keccak256("scheme grant"),address(this),ResourceIds420.COMPONENT_RESOURCE,StorageProofIds420.ACTION_REGISTER_PROOF_SCHEME,auth.scopeProofScheme(scheme),0,0,0,0,0);
        schemes.registerScheme(scheme,address(new A91UnusedProofVerifier420()),StorageProofIds420.PROOF_AVAILABILITY_WINDOW,META,300);
        bytes32 object=keccak256("object");
        bytes memory data=abi.encodeCall(agreements.proposeAgreement,(offer,object,META,META,META,META,scheme,uint128(100),uint64(block.timestamp+600),uint64(block.timestamp+3600),uint64(300),uint32(2),uint32(3),uint256(1)));
        bytes32 id=abi.decode(_ownerOp(address(agreements),data,OWNER_PK),(bytes32));
        require(id==agreements.canonicalAgreementId(address(account),offer,object,1),"agreement identity");
        require(agreements.getAgreement(id).consumer==address(account),"agreement consumer");
        bytes memory cancel=abi.encodeCall(agreements.cancelAgreement,(id));
        _denyRoles(address(agreements),cancel,StorageAgreementRegistry420.Unauthorized.selector);
        _ownerCall(address(agreements),cancel,0);
        require(agreements.getAgreement(id).state==StorageAgreementRegistry420.State.CANCELLED,"agreement cancellation");
    }
}
