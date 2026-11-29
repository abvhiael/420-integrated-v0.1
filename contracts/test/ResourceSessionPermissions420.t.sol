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
        _ownerCall(address(sessions),abi.encodeCall(sessions.closeSession,(id)),0);
        caps.createGrant(keccak256("account settlement"),address(account),ResourceIds420.COMPONENT_RESOURCE,ResourceIds420.ACTION_SETTLE,auth.scopeSession(id),20,0,0,0,0);
        _grant(address(sessions),sessions.markSettled.selector);
        require(!_run(address(sessions),abi.encodeCall(sessions.markSettled,(id,uint256(5)))),"missing signer scope");
        caps.createGrant(keccak256("signer settlement"),sessionKey,ResourceIds420.COMPONENT_RESOURCE,ResourceIds420.ACTION_SETTLE,auth.scopeSession(id),5,0,0,0,0);
        require(!_run(address(sessions),abi.encodeCall(sessions.markSettled,(id,uint256(6)))),"amount exceeded");
        require(_run(address(sessions),abi.encodeCall(sessions.markSettled,(id,uint256(5)))),"scoped settlement");
    }
}
