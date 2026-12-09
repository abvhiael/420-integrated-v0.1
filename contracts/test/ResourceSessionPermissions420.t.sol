// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "./ResourceSmartAccountOwnership420.t.sol";
contract ResourceSessionPermissions420Test is ResourceSmartAccountOwnership420Test {
    function _grant(address target,bytes4 selector) private {
        vm.prank(owner); account.createSessionGrant(sessionKey,target,selector,0,0,0,0,0);
    }
    function _run(address target,bytes memory data) private returns(bool ok) {
        (ok,)=entryPoint.handleOp(_sessionOp(target,data));
        require(account.activeSessionSigner()==address(0),"session context leaked");
    }
    function _nodeGrant(bytes32 node,bytes32 action) private {
        caps.createGrant(keccak256(abi.encode(node,action)),sessionKey,ResourceIds420.COMPONENT_RESOURCE,action,auth.scopeNode(providerId,node),0,0,0,0,0);
    }
    function testA92RoutineNodeRequiresBothScopesAndCannotRetire() public {
        _grant(address(nodes),nodes.setState.selector);
        bytes memory suspend=abi.encodeCall(nodes.setState,(relayNode,ResourceNodeRegistry420.State.SUSPENDED));
        require(!_run(address(nodes),suspend),"missing node scope");
        _nodeGrant(relayNode,ResourceIds420.ACTION_SET_NODE_STATE);
        require(_run(address(nodes),suspend),"scoped suspend");
        require(!_run(address(nodes),abi.encodeCall(nodes.setState,(relayNode,ResourceNodeRegistry420.State.RETIRED))),"retire bypass");
        _grant(address(nodes),nodes.updateNode.selector);
        _nodeGrant(relayNode,ResourceIds420.ACTION_UPDATE_NODE);
        require(_run(address(nodes),abi.encodeCall(nodes.updateNode,(relayNode,META,CAPACITY))),"scoped update");
    }
    function testA92ReceiptRequiresNodeScope() public {
        bytes32 id=abi.decode(_ownerOp(address(sessions),abi.encodeCall(sessions.openCanonicalSession,(relayOffer,uint128(10),uint64(block.timestamp+100),uint256(42))),OWNER_PK),(bytes32));
        bytes memory receipt=abi.encodeCall(receipts.submitReceipt,(receipts.canonicalReceiptId(id,1,META),id,uint128(1),META));
        _grant(address(receipts),receipts.submitReceipt.selector);
        require(!_run(address(receipts),receipt),"unscoped receipt");
        _nodeGrant(relayNode,ResourceIds420.ACTION_SUBMIT_RECEIPT);
        require(_run(address(receipts),receipt),"scoped receipt");
    }
    function testA92EconomicAndAdministrativeOperationsOwnerOnly() public {
        _grant(address(providers),providers.setCollateralSponsor.selector);
        require(!_run(address(providers),abi.encodeCall(providers.setCollateralSponsor,(providerId,sessionKey))),"sponsorship bypass");
        _grant(address(providers),providers.setState.selector);
        require(!_run(address(providers),abi.encodeCall(providers.setState,(providerId,ResourceProviderRegistry420.State.RETIRED))),"retirement bypass");
        _grant(address(offers),offers.publishOffer.selector);
        uint64 until=uint64(block.timestamp+1000);
        bytes32 offer=offers.canonicalOfferId(relayNode,3,100,TERMS,until);
        require(!_run(address(offers),abi.encodeCall(offers.publishOffer,(offer,relayNode,uint128(3),uint128(100),TERMS,until))),"offer bypass");
        _grant(address(sessions),sessions.openCanonicalSession.selector);
        require(!_run(address(sessions),abi.encodeCall(sessions.openCanonicalSession,(relayOffer,uint128(10),uint64(block.timestamp+100),uint256(99)))),"unmetered exposure");
    }
    function testA92SettlementRequiresExactSessionAndAmount() public {
        bytes32 id=abi.decode(_ownerOp(address(sessions),abi.encodeCall(sessions.openCanonicalSession,(relayOffer,uint128(10),uint64(block.timestamp+100),uint256(43))),OWNER_PK),(bytes32));
        _ownerCall(address(receipts),abi.encodeCall(receipts.submitReceipt,(receipts.canonicalReceiptId(id,2,META),id,uint128(2),META)),0);
        _ownerCall(address(sessions),abi.encodeCall(sessions.acknowledgeUsage,(id,uint128(2),META)),0);
        _ownerCall(address(sessions),abi.encodeCall(sessions.closeSession,(id)),0);
        ResourcePaymentSettlement420(sessions.economicSettlementController()).discharge(id);
        caps.createGrant(keccak256("account settlement"),address(account),ResourceIds420.COMPONENT_RESOURCE,ResourceIds420.ACTION_SETTLE,auth.scopeSession(id),20,0,0,0,0);
        _grant(address(sessions),sessions.markSettled.selector);
        require(!_run(address(sessions),abi.encodeCall(sessions.markSettled,(id,uint256(4)))),"missing signer scope");
        caps.createGrant(keccak256("signer settlement"),sessionKey,ResourceIds420.COMPONENT_RESOURCE,ResourceIds420.ACTION_SETTLE,auth.scopeSession(id),4,0,0,0,0);
        require(!_run(address(sessions),abi.encodeCall(sessions.markSettled,(id,uint256(6)))),"amount exceeded");
        require(_run(address(sessions),abi.encodeCall(sessions.markSettled,(id,uint256(4)))),"scoped settlement");
    }
    function testA92CrossNodeScopeCannotBeSubstituted() public {
        (bytes32 secondNode,)=_publish(ResourceIds420.SERVICE_STORE);
        _grant(address(nodes),nodes.setState.selector);
        _nodeGrant(relayNode,ResourceIds420.ACTION_SET_NODE_STATE);
        require(!_run(address(nodes),abi.encodeCall(nodes.setState,(secondNode,ResourceNodeRegistry420.State.SUSPENDED))),"cross node scope");
        require(nodes.getNode(secondNode).state==ResourceNodeRegistry420.State.ACTIVE,"foreign node mutated");
    }

    function testA92CrossSessionSettlementCannotBeSubstituted() public {
        bytes32 a=abi.decode(_ownerOp(address(sessions),abi.encodeCall(sessions.openCanonicalSession,(relayOffer,uint128(10),uint64(block.timestamp+100),uint256(101))),OWNER_PK),(bytes32));
        bytes32 b=abi.decode(_ownerOp(address(sessions),abi.encodeCall(sessions.openCanonicalSession,(relayOffer,uint128(10),uint64(block.timestamp+100),uint256(102))),OWNER_PK),(bytes32));
        _ownerCall(address(sessions),abi.encodeCall(sessions.closeSession,(a)),0);
        _ownerCall(address(receipts),abi.encodeCall(receipts.submitReceipt,(receipts.canonicalReceiptId(b,1,META),b,uint128(1),META)),0);
        _ownerCall(address(sessions),abi.encodeCall(sessions.acknowledgeUsage,(b,uint128(1),META)),0);
        _ownerCall(address(sessions),abi.encodeCall(sessions.closeSession,(b)),0);
        caps.createGrant(keccak256("account B"),address(account),ResourceIds420.COMPONENT_RESOURCE,ResourceIds420.ACTION_SETTLE,auth.scopeSession(b),20,0,0,0,0);
        caps.createGrant(keccak256("signer A"),sessionKey,ResourceIds420.COMPONENT_RESOURCE,ResourceIds420.ACTION_SETTLE,auth.scopeSession(a),20,0,0,0,0);
        _grant(address(sessions),sessions.markSettled.selector);
        require(!_run(address(sessions),abi.encodeCall(sessions.markSettled,(b,uint256(2)))),"cross session scope");
        require(sessions.getSession(b).state==ResourceSessionRegistry420.State.CLOSED,"foreign settlement");
    }

    function testA92CappedUnknownSelectorFailsValidation() public {
        vm.prank(owner);
        account.createSessionGrant(sessionKey,address(nodes),nodes.updateNode.selector,1,0,0,0,0);
        PackedUserOperation420 memory op=_sessionOp(address(nodes),abi.encodeCall(nodes.updateNode,(relayNode,META,CAPACITY)));
        vm.expectRevert(EntryPoint420.ValidationFailed.selector);
        entryPoint.handleOp(op);
    }

    function testA92GovernanceSessionRejected() public {
        _grant(address(providers),providers.setAdmissionSuspended.selector);
        require(!_run(address(providers),abi.encodeCall(providers.setAdmissionSuspended,(true))),"governance bypass");
        require(!providers.admissionSuspended(),"governance state changed");
    }

    function testA92ContextRollbackAndOwnerCallbackIsolation() public {
        A92OwnerCallback target=new A92OwnerCallback(account,providers,providerId);
        _grant(address(target),target.attack.selector);
        // The target is now the genuine owner, not merely an untrusted third party.
        vm.prank(RECOVERY); account.proposeRecovery(address(target));
        vm.warp(account.recoveryExecutableAt());
        vm.prank(RECOVERY); account.finalizeRecovery();
        target.configure(sessionKey);
        require(_run(address(target),abi.encodeCall(target.attack,(sessionKey))),"callback probe failed");
        require(target.observed()==sessionKey && target.denied(),"owner callback was not blocked");
        require(providers.getProvider(providerId).state==ResourceProviderRegistry420.State.ACTIVE,"retired by callback");
        require(!_run(address(target),abi.encodeCall(target.fail,(sessionKey))),"expected target failure");
        require(account.activeSessionSigner()==address(0),"failed call retained context");
    }
}
contract A92OwnerCallback {
    SmartAccount420 immutable account;
    ResourceProviderRegistry420 immutable providers;
    bytes32 immutable providerId;
    address public observed;
    bool public denied;
    constructor(SmartAccount420 a,ResourceProviderRegistry420 p,bytes32 id) { account=a;providers=p;providerId=id; }
    function configure(address key) external {
        account.enableSessionKey(key);
        account.createSessionGrant(key,address(this),this.attack.selector,0,0,0,0,0);
        account.createSessionGrant(key,address(this),this.fail.selector,0,0,0,0,0);
    }
    function attack(address key) external {
        observed=account.activeSessionSigner();
        require(observed==key,"context not established");
        (bool ok,)=address(account).call(abi.encodeCall(account.execute,(address(providers),0,abi.encodeCall(providers.setState,(providerId,ResourceProviderRegistry420.State.RETIRED)))));
        require(!ok,"owner callback escalated");
        (ok,)=address(account).call(abi.encodeCall(account.enableSessionKey,(address(0x123))));
        require(!ok,"owner administration escalated");
        SmartAccount420.Call[] memory calls=new SmartAccount420.Call[](0);
        (ok,)=address(account).call(abi.encodeCall(account.executeSession,(key,calls)));
        require(!ok,"nested session accepted");
        denied=true;
    }
    function fail(address key) external view { require(account.activeSessionSigner()==key,"missing context"); revert("rollback"); }
}
