// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "./ResourceSmartAccountOwnership420.t.sol";

contract A93NativeReceiver {
    receive() external payable {}
}

contract ResourceAccountLifecycle420Test is ResourceSmartAccountOwnership420Test {
    function _open(uint256 nonce) internal returns (bytes32) {
        return abi.decode(_ownerOp(address(sessions),abi.encodeCall(sessions.openCanonicalSession,
            (relayOffer,uint128(10),uint64(block.timestamp+100),nonce)),OWNER_PK),(bytes32));
    }

    function _grant(address target,bytes4 selector,uint64 from,uint64 until) internal returns(bytes32) {
        vm.prank(owner);
        return account.createSessionGrant(sessionKey,target,selector,0,0,0,from,until);
    }

    function _reject(PackedUserOperation420 memory op) internal {
        vm.expectRevert(EntryPoint420.ValidationFailed.selector);
        entryPoint.handleOp(op);
        require(account.activeSessionSigner()==address(0),"context leaked");
    }

    function _cancel(bytes32 id) internal returns(bytes memory) {
        return abi.encodeCall(sessions.cancelSession,(id));
    }

    function _assertOpen(bytes32 id) internal view {
        require(sessions.getSession(id).state==ResourceSessionRegistry420.State.OPEN,"unauthorized resource mutation");
        require(sessions.getSession(id).consumer==address(account),"principal changed");
    }

    function _run(bytes memory data) internal {
        (bool ok,)=entryPoint.handleOp(_sessionOp(address(sessions),data));
        require(ok && account.activeSessionSigner()==address(0),"session execution");
    }

    function testA93OwnerAndAuthorizedSessionLifecycle() public {
        bytes32 id=_open(1);
        _reject(_sessionOp(address(sessions),_cancel(id)));
        _assertOpen(id);
        _grant(address(sessions),sessions.cancelSession.selector,0,0);
        _run(_cancel(id));
        require(sessions.getSession(id).state==ResourceSessionRegistry420.State.CANCELLED,"cancel failed");
        require(sessions.getSession(id).consumer==address(account),"wrong principal");
    }

    function testA93ExpiredAndNotYetActiveGrant() public {
        bytes32 id=_open(2);
        uint64 now_=uint64(block.timestamp);
        _grant(address(sessions),sessions.cancelSession.selector,now_+5,now_+10);
        _reject(_sessionOp(address(sessions),_cancel(id)));
        vm.warp(now_+11);
        _reject(_sessionOp(address(sessions),_cancel(id)));
        _assertOpen(id);
        _grant(address(sessions),sessions.cancelSession.selector,0,0);
        _run(_cancel(id));
    }

    function testA93RevokedGrantCannotExecute() public {
        bytes32 id=_open(3);
        bytes32 grantId=_grant(address(sessions),sessions.cancelSession.selector,0,0);
        vm.prank(owner); account.revokeCapabilityGrant(grantId);
        require(caps.grant(grantId).revoked,"not revoked");
        _reject(_sessionOp(address(sessions),_cancel(id)));
        _assertOpen(id);
        _grant(address(sessions),sessions.cancelSession.selector,0,0);
        _run(_cancel(id));
    }

    function testA93RevokedKeyAndEpochRotation() public {
        bytes32 id=_open(4);
        _grant(address(sessions),sessions.cancelSession.selector,0,0);
        vm.prank(owner); account.revokeKey(sessionKey);
        _reject(_sessionOp(address(sessions),_cancel(id)));
        vm.prank(owner); vm.expectRevert(SmartAccount420.InvalidSessionKey.selector); account.enableSessionKey(sessionKey);
        vm.prank(owner); account.revokeAllAuthorizations();
        vm.prank(owner); account.enableSessionKey(sessionKey);
        _reject(_sessionOp(address(sessions),_cancel(id)));
        _assertOpen(id);
        _grant(address(sessions),sessions.cancelSession.selector,0,0);
        _run(_cancel(id));
    }

    function testA93PolicyEpochInvalidatesExistingGrant() public {
        bytes32 id=_open(5);
        _grant(address(sessions),sessions.cancelSession.selector,0,0);
        uint32 next=account.authorizationPolicyVersion()+1;
        vm.prank(owner); account.setAuthorizationPolicyVersion(next);
        _reject(_sessionOp(address(sessions),_cancel(id)));
        vm.prank(owner); account.enableSessionKey(sessionKey);
        _reject(_sessionOp(address(sessions),_cancel(id)));
        _assertOpen(id);
        _grant(address(sessions),sessions.cancelSession.selector,0,0);
        _run(_cancel(id));
    }

    function testA93RecoveryInvalidatesOldSessionGrants() public {
        bytes32 id=_open(6);
        _grant(address(sessions),sessions.cancelSession.selector,0,0);
        address next=vm.addr(NEW_PK);
        vm.prank(RECOVERY); account.proposeRecovery(next);
        vm.warp(account.recoveryExecutableAt());
        vm.prank(RECOVERY); account.finalizeRecovery();
        _reject(_sessionOp(address(sessions),_cancel(id)));
        _reject(_op(OWNER_PK,0,abi.encodeCall(account.execute,(address(sessions),0,_cancel(id)))));
        vm.prank(next); account.enableSessionKey(sessionKey);
        _reject(_sessionOp(address(sessions),_cancel(id)));
        _assertOpen(id);
        _ownerOp(address(sessions),_cancel(id),NEW_PK);
        require(sessions.getSession(id).state==ResourceSessionRegistry420.State.CANCELLED,"new owner failed");
    }

    function testA93CrossAccountTargetAndSelectorIsolation() public {
        bytes32 id=_open(7);
        _grant(address(sessions),sessions.cancelSession.selector,0,0);
        _reject(_sessionOp(address(sessions),abi.encodeCall(sessions.closeSession,(id))));
        ResourceSessionRegistry420 other=new ResourceSessionRegistry420(address(offers),address(auth));
        _reject(_sessionOp(address(other),abi.encodeCall(other.cancelSession,(id))));
        SmartAccountFactory420 factory=new SmartAccountFactory420(address(entryPoint),address(caps));
        SmartAccount420 second=factory.createAccount(owner,RECOVERY,keccak256("A93 second account"));
        vm.prank(owner); second.enableSessionKey(sessionKey);
        SmartAccount420.Call[] memory calls=new SmartAccount420.Call[](1);
        calls[0]=SmartAccount420.Call(address(sessions),0,_cancel(id));
        PackedUserOperation420 memory op;
        op.sender=address(second);
        op.nonce=entryPoint.getNonce(address(second),uint192(uint160(sessionKey)));
        op.callData=abi.encodeCall(second.executeSession,(sessionKey,calls));
        (uint8 v,bytes32 r,bytes32 s)=vm.sign(SESSION_PK,ECDSA420.toEthSignedMessageHash(entryPoint.getUserOpHash(op)));
        op.signature=abi.encodePacked(r,s,v);
        _reject(op);
        _assertOpen(id);
        _run(_cancel(id));
    }

    function _batch(SmartAccount420.Call[] memory calls) internal returns(PackedUserOperation420 memory) {
        return _op(SESSION_PK,uint192(uint160(sessionKey)),abi.encodeCall(account.executeSession,(sessionKey,calls)));
    }

    function testA93ResourceBatchAtomicRollbackAndSuccess() public {
        bytes32 first=_open(8);
        bytes32 second=_open(9);
        _grant(address(sessions),sessions.cancelSession.selector,0,0);
        SmartAccount420.Call[] memory calls=new SmartAccount420.Call[](2);
        calls[0]=SmartAccount420.Call(address(sessions),0,_cancel(first));
        calls[1]=SmartAccount420.Call(address(sessions),0,_cancel(first));
        (bool ok,)=entryPoint.handleOp(_batch(calls));
        require(!ok,"duplicate cancellation succeeded");
        _assertOpen(first);
        require(account.activeSessionSigner()==address(0),"context retained after rollback");
        calls[1]=SmartAccount420.Call(address(sessions),0,_cancel(second));
        (ok,)=entryPoint.handleOp(_batch(calls));
        require(ok,"valid batch failed");
        require(sessions.getSession(first).state==ResourceSessionRegistry420.State.CANCELLED,"first not cancelled");
        require(sessions.getSession(second).state==ResourceSessionRegistry420.State.CANCELLED,"second not cancelled");
    }

    function testA93EconomicQuotaAndResourceFailureRollback() public {
        bytes32 id=_open(10);
        A93NativeReceiver receiver=new A93NativeReceiver();
        vm.deal(address(account),10 ether);
        vm.prank(owner);
        bytes32 grantId=account.createSessionGrant(sessionKey,address(receiver),bytes4(0),2 ether,3 ether,86400,0,0);
        // A wallet grant does not confer Resource-specific authority.
        _grant(address(sessions),sessions.openCanonicalSession.selector,0,0);
        SmartAccount420.Call[] memory calls=new SmartAccount420.Call[](2);
        calls[0]=SmartAccount420.Call(address(receiver),2 ether,"");
        calls[1]=SmartAccount420.Call(address(sessions),0,abi.encodeCall(sessions.openCanonicalSession,
            (relayOffer,uint128(1),uint64(block.timestamp+100),uint256(11))));
        (bool ok,)=entryPoint.handleOp(_batch(calls));
        require(!ok,"unmetered Resource exposure allowed");
        require(address(receiver).balance==0 && caps.usage(grantId).used==0,"economic rollback failed");
        _assertOpen(id);
        calls[1]=SmartAccount420.Call(address(receiver),2 ether,"");
        _reject(_batch(calls));
        require(caps.usage(grantId).used==0,"invalid batch consumed quota");
        calls[1]=SmartAccount420.Call(address(receiver),1 ether,"");
        (ok,)=entryPoint.handleOp(_batch(calls));
        require(ok && address(receiver).balance==3 ether && caps.usage(grantId).used==3 ether,"quota consumption");
        SmartAccount420.Call[] memory extra=new SmartAccount420.Call[](1);
        extra[0]=SmartAccount420.Call(address(receiver),1,"");
        _reject(_batch(extra));
        require(address(receiver).balance==3 ether && caps.usage(grantId).used==3 ether,"quota exceeded");
    }
}
