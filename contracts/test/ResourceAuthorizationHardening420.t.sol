// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "./ResourceGenesis420.t.sol";

// Exercise real Resource, Store, Vault and CapabilityRegistry state in one graph.
contract A12AuthorizationHandler420 is ResourceGenesis420Test {
    Env private e;
    StorageCapacityRegistry420 private capacity;
    bytes32 private provider;
    bytes32 private foreignProvider;
    bytes32[4] private node;
    bytes32 private offer;
    bytes32 private session;
    bytes32 private active;
    bytes32 private capGrant;
    bytes32 private constant OTHER_COMPONENT = keccak256("A12 unrelated");
    uint256 private serial;
    uint256 private expectedUsage;
    uint128 private expectedCapacity;
    bool private settled;
    bool private initialized;
    uint64 private expiry;
    bytes32 private foreignSnapshot;
    uint256 private initialVault;
    uint256 private initialExposure;
    bytes32 private position;

    function initialize() external {
        require(!initialized); initialized=true;
        e=setup();
        (provider,)=registerRelayNode(e);
        foreignProvider=_a44Provider(e,BOB,77);
        foreignSnapshot=_a44Snapshot(e,foreignProvider);
        node=_a53FourNodes(e,provider);
        capacity=new StorageCapacityRegistry420(address(e.auth),address(e.nodes),address(e.providers));
        ResourceCollateralFixture420.enable(e.providers,address(capacity));
        vm.prank(ALICE); capacity.configureCapacity(node[1],1000,bytes32(uint256(1)));
        expectedCapacity=1000;
        offer=e.offers.canonicalOfferId(node[0],2,100,bytes32(uint256(1)),uint64(block.timestamp+100000));
        vm.prank(ALICE); e.offers.publishOffer(offer,node[0],2,100,bytes32(uint256(1)),uint64(block.timestamp+100000));
        vm.prank(BOB); session=e.sessions.openCanonicalSession(offer,10,uint64(block.timestamp+100),5);
        ResourceCollateralFixture420.fundPayment(e.sessions,session);
        vm.prank(BOB); e.sessions.closeSession(session);
        ResourcePaymentSettlement420(e.sessions.economicSettlementController()).discharge(session);
        e.caps.registerProtocolComponent(OTHER_COMPONENT,address(this));
        capGrant=keccak256("A12 metered");
        e.caps.createGrant(capGrant,DELEGATE,ResourceIds420.COMPONENT_RESOURCE,ResourceIds420.ACTION_UPDATE_PROVIDER,e.auth.scopeProvider(provider),7,19,1000000000,0,0);
        position=ResourceProviderCollateral420(address(e.providers.collateral())).positionId(provider);
        initialVault=address(ResourceProviderCollateral420(address(e.providers.collateral())).vault()).balance;
        initialExposure=ResourceProviderCollateral420(address(e.providers.collateral())).outstandingExposure(position);
        assertState();
    }

    function actGrant(uint8 kind) external {
        bytes32 old=active;
        uint8 k=kind%5;
        bytes32 id=keccak256(abi.encode("A12 grant",++serial));
        expiry=uint64(block.timestamp+5);
        e.caps.createGrant(id,DELEGATE,k==1?OTHER_COMPONENT:ResourceIds420.COMPONENT_RESOURCE,
            k==2?StorageIds420.ACTION_RESERVE_STORAGE_CAPACITY:StorageIds420.ACTION_CONFIGURE_STORAGE_CAPACITY,
            k==3?e.auth.scopeNode(provider,node[0]):e.auth.scopeNode(provider,node[1]),0,0,0,0,expiry);
        if(k==0 || k==4) {
            if(old!=0) require(e.caps.grant(old).revoked,"replacement");
            active=id;
            if(k==4) {e.caps.revokeGrant(id);require(e.caps.grant(id).revoked,"revocation");}
        }
        assertState();
    }
    function actTime(uint8 delta) external {
        // Stay within the same metering period so ghost cumulative usage is exact.
        vm.warp(block.timestamp+uint256(delta%8));
        assertState();
    }
    function actCapacity(uint8 who,uint8 which,uint128 raw) external {
        uint256 i=which%4;
        address actor=who%3==0?DELEGATE:who%3==1?SETTLER:ALICE;
        bool allowed=i==1 && (actor==ALICE || (actor==DELEGATE && active!=0 && !e.caps.grant(active).revoked && block.timestamp<=expiryForActive()));
        uint128 size=1+raw%10000;
        vm.prank(actor);
        (bool ok,)=address(capacity).call(abi.encodeCall(capacity.configureCapacity,(node[i],size,bytes32(uint256(2)))));
        require(ok==allowed,"capacity authorization");
        if(ok) expectedCapacity=size;
        assertState();
    }
    function expiryForActive() private view returns(uint64) {return e.caps.grant(active).validUntil;}
    function actConsume(uint8 raw,bool outsider) external {
        uint256 amount=uint256(raw)%24;
        bool allowed=!outsider && amount<=7 && expectedUsage+amount<=19;
        if(outsider) vm.prank(DELEGATE);
        (bool ok,)=address(e.caps).call(abi.encodeCall(e.caps.consume,(capGrant,amount)));
        require(ok==allowed,"consumption limit or authority");
        if(ok) expectedUsage+=amount;
        assertState();
    }
    function actSettlement(uint8 raw,bool wrongScope,bool metered) external {
        uint256 amount=uint256(raw)%24;
        bytes32 id=keccak256(abi.encode("A12 settlement",++serial));
        e.caps.createGrant(id,DELEGATE,ResourceIds420.COMPONENT_RESOURCE,ResourceIds420.ACTION_SETTLE,e.auth.scopeSession(wrongScope?bytes32(uint256(1)):session),10,metered?10:0,metered?60:0,0,0);
        vm.prank(DELEGATE);
        (bool ok,)=address(e.sessions).call(abi.encodeCall(e.sessions.markSettled,(session,amount)));
        // Wrong scope does not replace an existing exact grant. Explicitly revoke it after each attempt.
        require(ok==(!settled&&!wrongScope&&!metered&&amount==0),"settlement authorization");
        if(ok) settled=true;
        e.caps.revokeGrant(id);
        assertState();
    }
    function actDenied(uint8 which) external {
        bytes memory data;
        address target;
        uint8 k=which%7;
        if(k==0){target=address(e.providers);data=abi.encodeCall(e.providers.updateProvider,(foreignProvider,bytes32(uint256(99)),e.providers.getProvider(foreignProvider).stakeRef));}
        else if(k==1){target=address(e.providers);data=abi.encodeCall(e.providers.setAdmissionSuspended,(true));}
        else if(k==2){target=address(e.providers);data=abi.encodeCall(e.providers.disqualifyProvider,(provider,bytes32(uint256(1))));}
        else if(k==3){target=address(e.sessions);data=abi.encodeCall(e.sessions.cancelSession,(session));}
        else if(k==4){target=address(e.sessions);data=abi.encodeCall(e.sessions.openCanonicalSession,(offer,uint128(10),uint64(block.timestamp+100),uint256(5)));}
        else if(k==5){target=address(e.receipts);data=abi.encodeCall(e.receipts.submitReceipt,(e.receipts.canonicalReceiptId(session,1,bytes32(uint256(1))),session,uint128(1),bytes32(uint256(1))));}
        else {target=address(e.sessions);data=abi.encodeCall(e.sessions.releaseDischargedSession,(session));}
        vm.prank(k==4?BOB:DELEGATE);
        (bool ok,)=target.call(data);require(!ok,"unauthorized or replay mutation");
        assertState();
    }
    function assertState() public view {
        require(_a44Snapshot(e,foreignProvider)==foreignSnapshot,"foreign provider mutation");
        require(!e.providers.admissionSuspended()&&!e.providers.permanentlyDisqualified(provider),"governance mutation");
        bytes32[4] memory services=_a53Services();
        for(uint256 i;i<4;i++){
            ResourceNodeRegistry420.Node memory n=e.nodes.getNode(node[i]);
            require(n.providerId==provider&&n.serviceId==services[i]&&n.operatorAccount==BOB,"node association");
        }
        require(capacity.getCapacity(node[1]).totalBytes==expectedCapacity&&capacity.getCapacity(node[1]).reservedBytes==0,"capacity state");
        ResourceSessionRegistry420.Session memory s=e.sessions.getSession(session);
        require(s.consumer==BOB&&s.offerId==offer&&s.maxSpend420==20&&s.state==(settled?ResourceSessionRegistry420.State.SETTLED:ResourceSessionRegistry420.State.CLOSED),"session state");
        require(e.receipts.lastUnits(session)==0&&!e.sessions.collateralReleased(session),"receipt/discharge mutation");
        require(e.caps.usage(capGrant).used==expectedUsage&&expectedUsage<=19,"metering");
        ResourceProviderCollateral420 c=ResourceProviderCollateral420(address(e.providers.collateral()));
        require(address(c.vault()).balance==initialVault&&c.outstandingExposure(position)==initialExposure&&c.custodyInvariant(),"custody mutation");
    }
}

contract ResourceAuthorizationHardening420Test is ResourceGenesis420Test {
    function testA12InvalidRegistryDefaultDeny() public {
        // Constructor rejects missing code before any authorization can occur.
        try new ResourceAuthorization420(address(0x123456)) returns (ResourceAuthorization420) {
            revert("accepted empty registry");
        } catch (bytes memory reason) {
            require(keccak256(reason)==keccak256(abi.encodeWithSelector(ResourceAuthorization420.ZeroAddress.selector)),"wrong empty registry error");
        }
        try new ResourceAuthorization420(address(0)) returns (ResourceAuthorization420) {
            revert("accepted zero registry");
        } catch (bytes memory reason) {
            require(keccak256(reason)==keccak256(abi.encodeWithSelector(ResourceAuthorization420.ZeroAddress.selector)),"wrong zero registry error");
        }
        ResourceAuthorization420 bad=new ResourceAuthorization420(address(new A12MalformedRegistry420()));
        // Malformed ABI responses must never authorize; decoder rejection is also fail-closed.
        (bool ok,bytes memory result)=address(bad).staticcall(abi.encodeCall(bad.isNodeAuthorized,(DELEGATE,bytes32(uint256(1)),bytes32(uint256(2)),ResourceIds420.ACTION_UPDATE_NODE)));
        require(!ok || (result.length==32 && abi.decode(result,(uint256))==0),"malformed registry authorized node");
        (ok,result)=address(bad).staticcall(abi.encodeCall(bad.isSessionAuthorized,(DELEGATE,bytes32(uint256(1)),ResourceIds420.ACTION_SETTLE,uint256(1))));
        require(!ok || (result.length==32 && abi.decode(result,(uint256))==0),"malformed registry authorized session");
    }
    function testA12CrossContractSequence() public {
        A12AuthorizationHandler420 h=new A12AuthorizationHandler420();h.initialize();
        h.actCapacity(0,1,200);h.actGrant(0);h.actCapacity(0,1,200);
        h.actGrant(1);h.actCapacity(0,0,200);h.actTime(7);h.actCapacity(0,1,200);
        h.actGrant(4);h.actCapacity(0,1,200);
        h.actConsume(7,false);h.actConsume(7,false);h.actConsume(7,false);h.actConsume(1,true);
        h.actSettlement(11,false,false);h.actSettlement(5,true,false);h.actSettlement(5,false,true);h.actSettlement(0,false,false);h.actSettlement(0,false,false);
        for(uint8 i;i<7;i++)h.actDenied(i);
        h.assertState();
    }
}
contract A12MalformedRegistry420 {fallback() external {assembly {mstore(0,2) return(0,32)}}}

contract ResourceAuthorizationInvariant420Test {
    A12AuthorizationHandler420 private handler;
    struct FuzzSelector { address addr; bytes4[] selectors; }
    function setUp() public {handler=new A12AuthorizationHandler420();handler.initialize();}
    function targetContracts() external view returns(address[] memory a){a=new address[](1);a[0]=address(handler);}
    function targetSelectors() external view returns(FuzzSelector[] memory a){
        bytes4[] memory s=new bytes4[](6);
        s[0]=handler.actGrant.selector;s[1]=handler.actTime.selector;s[2]=handler.actCapacity.selector;
        s[3]=handler.actConsume.selector;s[4]=handler.actSettlement.selector;s[5]=handler.actDenied.selector;
        a=new FuzzSelector[](1);a[0]=FuzzSelector(address(handler),s);
    }
    function invariant_authorizationAndCustody() public view {handler.assertState();}
}
