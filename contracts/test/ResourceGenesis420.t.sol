// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "./helpers/ResourceCollateralFixture420.sol";

import "../src/system/CapabilityRegistry420.sol";
import "../src/resource/ResourceIds420.sol";
import "../src/resource/ResourceAuthorization420.sol";
import "../src/resource/ResourcePolicyRegistry420.sol";
import "../src/resource/ResourceProviderRegistry420.sol";
import "../src/resource/ResourceNodeRegistry420.sol";
import "../src/resource/ResourceOfferRegistry420.sol";
import "../src/resource/ResourceSessionRegistry420.sol";
import "../src/resource/ResourceReceiptRegistry420.sol";
import "../src/resource/ResourceRouter420.sol";
import "../src/resource/StorageCapacityRegistry420.sol";
import "../src/resource/StorageCommitmentRegistry420.sol";
import "../src/resource/StorageProofRegistry420.sol";
import "../src/resource/StorageAgreementRegistry420.sol";
import "../src/resource/IStorageProofVerifier420.sol";

interface VmResource420 { function prank(address) external; function warp(uint256) external; function deal(address,uint256) external; function chainId(uint256) external; function etch(address,bytes calldata) external; }
// Shared legacy fixture retained for collateral custody tests; lifecycle tests use the real registry.
contract MockResourceCaps420 is ICapabilityRegistry420 {
    mapping(bytes32=>bool) internal ok;
    function key(address p,bytes32 c,bytes32 a,bytes32 s) public pure returns(bytes32){return keccak256(abi.encode(p,c,a,s));}
    function set(address p,bytes32 c,bytes32 a,bytes32 s,bool v) external {ok[key(p,c,a,s)]=v;}
    function grant(bytes32) external pure returns(CapabilityGrant memory g){return g;}
    function isAuthorized(address p,bytes32 c,bytes32 a,bytes32 s,uint256) external view returns(bool){return ok[key(p,c,a,s)];}
}
contract A8CapacityVerifier420 is IStorageProofVerifier420 {
    function verifyStorageProof(bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,uint64,bytes calldata) external pure returns(bool) { return true; }
}
contract ResourceGenesis420Test {
    VmResource420 constant vm=VmResource420(address(uint160(uint256(keccak256("hevm cheat code")))));
    address constant ALICE=address(0xA11CE); address constant BOB=address(0xB0B); address constant SETTLER=address(0x420); address constant DELEGATE=address(0xD311);
    struct Env { CapabilityRegistry420 caps; ResourceAuthorization420 auth; ResourcePolicyRegistry420 policy; ResourceProviderRegistry420 providers; ResourceNodeRegistry420 nodes; ResourceOfferRegistry420 offers; ResourceSessionRegistry420 sessions; ResourceReceiptRegistry420 receipts; ResourceRouter420 router; }
    function setup() internal returns(Env memory e){e.caps=new CapabilityRegistry420();e.caps.registerProtocolComponent(ResourceIds420.COMPONENT_RESOURCE,address(this));e.caps.registerProtocolComponent(VaultIds420.COMPONENT_VAULT,address(this));e.auth=new ResourceAuthorization420(address(e.caps));e.policy=new ResourcePolicyRegistry420(address(this));e.providers=new ResourceProviderRegistry420(address(e.auth),address(this));ResourceCollateralFixture420.deployWithRegistry(e.providers,e.caps);e.nodes=new ResourceNodeRegistry420(address(e.auth),address(e.providers));e.offers=new ResourceOfferRegistry420(address(e.nodes),address(e.providers),address(e.policy),address(e.auth));e.sessions=new ResourceSessionRegistry420(address(e.offers),address(e.auth));ResourceCollateralFixture420.enable(e.providers,address(e.sessions));e.receipts=new ResourceReceiptRegistry420(address(e.sessions),address(e.offers),address(e.nodes));e.sessions.bindReceiptRegistry(address(e.receipts));ResourceCollateralFixture420.payment(e.sessions,e.caps);e.router=new ResourceRouter420(address(e.policy),address(e.nodes),address(e.offers));e.policy.setPolicy(ResourceIds420.SERVICE_RELAY,keccak256("relay-policy"),3600,1_000_000,true);e.policy.setPolicy(ResourceIds420.SERVICE_STORE,keccak256("store-policy"),86400,1_000_000,true);}
    function registerRelayNode(Env memory e) internal returns(bytes32 providerId,bytes32 nodeId){providerId=e.providers.canonicalProviderId(ALICE,1);nodeId=e.nodes.canonicalNodeId(providerId,ResourceIds420.SERVICE_RELAY,ALICE,keccak256("endpoint"),keccak256("capacity"));vm.prank(ALICE);e.providers.registerProvider(providerId,ALICE,keccak256("meta"),keccak256("stake"));ResourceCollateralFixture420.fund(e.providers,providerId,ALICE);vm.prank(ALICE);e.providers.setState(providerId,ResourceProviderRegistry420.State.ACTIVE);vm.prank(ALICE);e.nodes.registerNode(nodeId,providerId,ResourceIds420.SERVICE_RELAY,ALICE,keccak256("endpoint"),keccak256("capacity"));}
    function activateRelay(Env memory e) internal returns(bytes32 providerId,bytes32 nodeId,bytes32 offerId){(providerId,nodeId)=registerRelayNode(e);offerId=e.offers.canonicalOfferId(nodeId,2,1000,keccak256("terms"),uint64(block.timestamp+1000));vm.prank(ALICE);e.nodes.setState(nodeId,ResourceNodeRegistry420.State.ACTIVE);vm.prank(ALICE);e.offers.publishOffer(offerId,nodeId,2,1000,keccak256("terms"),uint64(block.timestamp+1000));}
    function _ack(Env memory e, bytes32 id, uint128 units) internal {
        bytes32 usage=keccak256("accepted usage");
        bytes32 receiptId=e.receipts.canonicalReceiptId(id,units,usage);
        vm.prank(ALICE); e.receipts.submitReceipt(receiptId,id,units,usage);
        vm.prank(BOB); e.sessions.acknowledgeUsage(id,units,usage);
    }
    function testProviderNeedsStakeAndDefaultDeny() public {Env memory e=setup();bytes32 p=e.providers.canonicalProviderId(ALICE,1);vm.prank(BOB);(bool bad,)=address(e.providers).call(abi.encodeWithSelector(e.providers.registerProvider.selector,p,ALICE,bytes32(0),bytes32(0)));require(!bad,"third party register");vm.prank(ALICE);e.providers.registerProvider(p,ALICE,bytes32(0),bytes32(0));vm.prank(ALICE);(bool active,)=address(e.providers).call(abi.encodeWithSelector(e.providers.setState.selector,p,ResourceProviderRegistry420.State.ACTIVE));require(!active,"stake bypass");}
    function testFourServiceClassesAreDistinct() public {require(ResourceIds420.SERVICE_RELAY!=ResourceIds420.SERVICE_STORE&&ResourceIds420.SERVICE_STORE!=ResourceIds420.SERVICE_CACHE&&ResourceIds420.SERVICE_CACHE!=ResourceIds420.SERVICE_GATEWAY,"service collision");}
    function testOfferSessionReceiptReplayAndBounds() public {Env memory e=setup();(,bytes32 nodeId,bytes32 offerId)=activateRelay(e);require(e.router.canRoute(nodeId,ResourceIds420.SERVICE_RELAY),"relay route");require(!e.router.canRoute(nodeId,ResourceIds420.SERVICE_STORE),"service confusion");bytes32 sessionId=e.sessions.canonicalSessionId(BOB,offerId,1);vm.prank(BOB);e.sessions.openCanonicalSession(offerId,100,uint64(block.timestamp+500),1); ResourceCollateralFixture420.fundPayment(e.sessions,sessionId);vm.prank(BOB);(bool replay,)=address(e.sessions).call(abi.encodeWithSelector(e.sessions.openCanonicalSession.selector,offerId,uint128(100),uint64(block.timestamp+500),uint256(1)));require(!replay,"session replay");bytes32 receiptId=e.receipts.canonicalReceiptId(sessionId,50,keccak256("usage"));vm.prank(ALICE);e.receipts.submitReceipt(receiptId,sessionId,50,keccak256("usage"));vm.prank(ALICE);(bool rr,)=address(e.receipts).call(abi.encodeWithSelector(e.receipts.submitReceipt.selector,receiptId,sessionId,uint128(50),keccak256("usage")));require(!rr,"receipt replay");vm.prank(ALICE);(bool over,)=address(e.receipts).call(abi.encodeWithSelector(e.receipts.submitReceipt.selector,e.receipts.canonicalReceiptId(sessionId,101,keccak256("over")),sessionId,uint128(101),keccak256("over")));require(!over,"unit cap bypass");}
    function testSettlementIsCapabilityScoped() public {Env memory e=setup();(,,bytes32 offerId)=activateRelay(e);bytes32 sessionId=e.sessions.canonicalSessionId(BOB,offerId,2);vm.prank(BOB);e.sessions.openCanonicalSession(offerId,10,uint64(block.timestamp+100),2); ResourceCollateralFixture420.fundPayment(e.sessions,sessionId);_ack(e,sessionId,10);vm.prank(BOB);e.sessions.closeSession(sessionId);vm.prank(ALICE);(bool bad,)=address(e.sessions).call(abi.encodeWithSelector(e.sessions.markSettled.selector,sessionId,uint256(20)));require(!bad,"arbitrary settlement");e.caps.createGrant(keccak256(abi.encode(SETTLER,ResourceIds420.COMPONENT_RESOURCE,ResourceIds420.ACTION_SETTLE,e.auth.scopeSession(sessionId))),SETTLER,ResourceIds420.COMPONENT_RESOURCE,ResourceIds420.ACTION_SETTLE,e.auth.scopeSession(sessionId),0,0,0,0,0);ResourcePaymentSettlement420(e.sessions.economicSettlementController()).discharge(sessionId);vm.prank(SETTLER); e.sessions.markSettled(sessionId,20);require(e.sessions.getSession(sessionId).state==ResourceSessionRegistry420.State.SETTLED,"not settled");}
    function testExpiredSessionCannotReceiveUsage() public {Env memory e=setup();(,,bytes32 offerId)=activateRelay(e);bytes32 sessionId=e.sessions.canonicalSessionId(BOB,offerId,3);vm.prank(BOB);e.sessions.openCanonicalSession(offerId,10,uint64(block.timestamp+10),3); ResourceCollateralFixture420.fundPayment(e.sessions,sessionId);vm.warp(block.timestamp+11);vm.prank(ALICE);(bool ok,)=address(e.receipts).call(abi.encodeWithSelector(e.receipts.submitReceipt.selector,e.receipts.canonicalReceiptId(sessionId,1,keccak256("late")),sessionId,uint128(1),keccak256("late")));require(!ok,"expired receipt");}
    function testServicePolicyCapsOfferAndSessionDuration() public {Env memory e=setup();e.policy.setPolicy(ResourceIds420.SERVICE_RELAY,keccak256("bounded"),60,100,true);(,bytes32 nodeId)=registerRelayNode(e);vm.prank(ALICE);e.nodes.setState(nodeId,ResourceNodeRegistry420.State.ACTIVE);bytes32 oversizedId=e.offers.canonicalOfferId(nodeId,1,101,keccak256("terms"),uint64(block.timestamp+100));vm.prank(ALICE);(bool oversizedOffer,)=address(e.offers).call(abi.encodeWithSelector(e.offers.publishOffer.selector,oversizedId,nodeId,uint128(1),uint128(101),keccak256("terms"),uint64(block.timestamp+100)));require(!oversizedOffer,"policy unit ceiling bypass");bytes32 offerId=e.offers.canonicalOfferId(nodeId,1,100,keccak256("terms"),uint64(block.timestamp+100));vm.prank(ALICE);e.offers.publishOffer(offerId,nodeId,1,100,keccak256("terms"),uint64(block.timestamp+100));bytes32 sessionId=e.sessions.canonicalSessionId(BOB,offerId,9);vm.prank(BOB);(bool tooLong,)=address(e.sessions).call(abi.encodeWithSelector(e.sessions.openCanonicalSession.selector,offerId,uint128(10),uint64(block.timestamp+61),uint256(9)));require(!tooLong,"policy duration bypass");}
    function testNodeUpdateUsesDeclaredCapabilityAndRequiresInactiveState() public {Env memory e=setup();(bytes32 providerId,bytes32 nodeId)=registerRelayNode(e);e.caps.createGrant(keccak256(abi.encode(DELEGATE,ResourceIds420.COMPONENT_RESOURCE,ResourceIds420.ACTION_UPDATE_NODE,e.auth.scopeNode(providerId,nodeId))),DELEGATE,ResourceIds420.COMPONENT_RESOURCE,ResourceIds420.ACTION_UPDATE_NODE,e.auth.scopeNode(providerId,nodeId),0,0,0,0,0);vm.prank(DELEGATE);e.nodes.updateNode(nodeId,keccak256("endpoint-2"),keccak256("capacity-2"));ResourceNodeRegistry420.Node memory n=e.nodes.getNode(nodeId);require(n.revision==2&&n.endpointHash==keccak256("endpoint-2")&&n.capacityHash==keccak256("capacity-2"),"node update not recorded");vm.prank(ALICE);e.nodes.setState(nodeId,ResourceNodeRegistry420.State.ACTIVE);vm.prank(DELEGATE);(bool activeUpdate,)=address(e.nodes).call(abi.encodeWithSelector(e.nodes.updateNode.selector,nodeId,keccak256("endpoint-3"),keccak256("capacity-3")));require(!activeUpdate,"active node mutated");}
    function testReceiptSubmissionSupportsScopedDelegateOnly() public {Env memory e=setup();(bytes32 providerId,bytes32 nodeId,bytes32 offerId)=activateRelay(e);bytes32 sessionId=e.sessions.canonicalSessionId(BOB,offerId,10);vm.prank(BOB);e.sessions.openCanonicalSession(offerId,10,uint64(block.timestamp+100),10); ResourceCollateralFixture420.fundPayment(e.sessions,sessionId);bytes32 usage=keccak256("delegated-usage");bytes32 receiptId=e.receipts.canonicalReceiptId(sessionId,1,usage);vm.prank(DELEGATE);(bool denied,)=address(e.receipts).call(abi.encodeWithSelector(e.receipts.submitReceipt.selector,receiptId,sessionId,uint128(1),usage));require(!denied,"ungranted delegate accepted");e.caps.createGrant(keccak256(abi.encode(DELEGATE,ResourceIds420.COMPONENT_RESOURCE,ResourceIds420.ACTION_SUBMIT_RECEIPT,e.auth.scopeNode(providerId,nodeId))),DELEGATE,ResourceIds420.COMPONENT_RESOURCE,ResourceIds420.ACTION_SUBMIT_RECEIPT,e.auth.scopeNode(providerId,nodeId),0,0,0,0,0);vm.prank(DELEGATE);e.receipts.submitReceipt(receiptId,sessionId,1,usage);require(e.receipts.getReceipt(receiptId).nodeId==nodeId,"delegated receipt missing");}
    function testReceiptsMustAdvanceAndBeNonzero() public {Env memory e=setup();(,,bytes32 offerId)=activateRelay(e);bytes32 sessionId=e.sessions.canonicalSessionId(BOB,offerId,11);vm.prank(BOB);e.sessions.openCanonicalSession(offerId,10,uint64(block.timestamp+100),11); ResourceCollateralFixture420.fundPayment(e.sessions,sessionId);bytes32 zeroUsage=keccak256("zero");bytes32 zeroReceiptId=e.receipts.canonicalReceiptId(sessionId,0,zeroUsage);vm.prank(ALICE);(bool zeroOk,)=address(e.receipts).call(abi.encodeWithSelector(e.receipts.submitReceipt.selector,zeroReceiptId,sessionId,uint128(0),zeroUsage));require(!zeroOk,"zero receipt accepted");bytes32 firstUsage=keccak256("first");bytes32 firstReceiptId=e.receipts.canonicalReceiptId(sessionId,2,firstUsage);vm.prank(ALICE);e.receipts.submitReceipt(firstReceiptId,sessionId,2,firstUsage);bytes32 equalUsage=keccak256("equal");bytes32 equalReceiptId=e.receipts.canonicalReceiptId(sessionId,2,equalUsage);vm.prank(ALICE);(bool equalOk,)=address(e.receipts).call(abi.encodeWithSelector(e.receipts.submitReceipt.selector,equalReceiptId,sessionId,uint128(2),equalUsage));require(!equalOk,"non-advancing receipt accepted");}
    function testConsumerCanCancelOpenSessionOnly() public {Env memory e=setup();(,,bytes32 offerId)=activateRelay(e);bytes32 sessionId=e.sessions.canonicalSessionId(BOB,offerId,12);vm.prank(BOB);e.sessions.openCanonicalSession(offerId,10,uint64(block.timestamp+100),12); ResourceCollateralFixture420.fundPayment(e.sessions,sessionId);vm.prank(ALICE);(bool unauthorized,)=address(e.sessions).call(abi.encodeWithSelector(e.sessions.cancelSession.selector,sessionId));require(!unauthorized,"third-party cancellation");vm.prank(BOB);e.sessions.cancelSession(sessionId);require(e.sessions.getSession(sessionId).state==ResourceSessionRegistry420.State.CANCELLED,"session not cancelled");}

    function testForgedNonzeroStakeCannotActivateProvider() public {
        Env memory e = setup();
        bytes32 id = e.providers.canonicalProviderId(ALICE, 1);
        vm.prank(ALICE);
        e.providers.registerProvider(id, ALICE, keccak256("meta"), keccak256("fabricated-collateral"));
        vm.prank(ALICE);
        (bool accepted,) = address(e.providers).call(abi.encodeWithSelector(
            e.providers.setState.selector, id, ResourceProviderRegistry420.State.ACTIVE
        ));
        require(!accepted, "arbitrary nonzero referenceId activated provider");
        require(!e.providers.isActive(id), "forged collateral is economically eligible");
    }

    function testFuzzArbitraryNonzeroStakeReferenceCannotActivate(bytes32 referenceId) public {
        if (referenceId == bytes32(0)) return;
        Env memory e = setup();
        bytes32 id = e.providers.canonicalProviderId(ALICE, 1);
        vm.prank(ALICE);
        e.providers.registerProvider(id, ALICE, keccak256("meta"), referenceId);
        vm.prank(ALICE);
        (bool accepted,) = address(e.providers).call(abi.encodeWithSelector(
            e.providers.setState.selector, id, ResourceProviderRegistry420.State.ACTIVE
        ));
        require(!accepted, "unfunded referenceId accepted");
    }

    function testUnauthorizedProviderActivationCannotUseForgedReference() public {
        Env memory e = setup();
        bytes32 id = e.providers.canonicalProviderId(ALICE, 1);
        vm.prank(ALICE);
        e.providers.registerProvider(id, ALICE, keccak256("meta"), keccak256("fabricated"));
        vm.prank(BOB);
        (bool accepted,) = address(e.providers).call(abi.encodeWithSelector(
            e.providers.setState.selector, id, ResourceProviderRegistry420.State.ACTIVE
        ));
        require(!accepted, "unauthorized activation");
        require(!e.providers.isActive(id), "unexpected active provider");
    }

    function testActiveAndClosedSessionBlockCollateralWithdrawalUntilDischarge() public {
        Env memory e=setup();
        (bytes32 providerId,,bytes32 offerId)=activateRelay(e);
        ResourceProviderCollateral420 c=ResourceProviderCollateral420(address(e.providers.collateral()));
        bytes32 id=c.positionId(providerId);
        bytes32 session=e.sessions.canonicalSessionId(BOB,offerId,99);
        vm.prank(BOB);
        e.sessions.openCanonicalSession(offerId,10,uint64(block.timestamp+100),99); ResourceCollateralFixture420.fundPayment(e.sessions,sessionId);
        _ack(e,session,10);
        require(e.sessions.economicSettlementController()!=address(0),"payment controller missing");
        vm.prank(ALICE);
        c.requestExit(id);
        vm.warp(c.withdrawableAt(id));
        vm.prank(ALICE);
        (bool ok,)=address(c).call(abi.encodeCall(c.withdraw,(id)));
        require(!ok && c.outstandingReservations(id)==1,"active session withdrawal");
        vm.prank(BOB);
        e.sessions.closeSession(session);
        (ok,)=address(e.sessions).call(abi.encodeCall(e.sessions.releaseDischargedSession,(session)));
        require(!ok,"closed session premature discharge");
        e.caps.createGrant(keccak256(abi.encode(SETTLER,ResourceIds420.COMPONENT_RESOURCE,ResourceIds420.ACTION_SETTLE,e.auth.scopeSession(session))),SETTLER,ResourceIds420.COMPONENT_RESOURCE,ResourceIds420.ACTION_SETTLE,e.auth.scopeSession(session),0,0,0,0,0);
        ResourcePaymentSettlement420(e.sessions.economicSettlementController()).discharge(session);
        vm.prank(SETTLER); e.sessions.markSettled(session,20);
        vm.prank(ALICE);
        (ok,)=address(c).call(abi.encodeCall(c.withdraw,(id)));
        require(!ok,"legacy settled marker released collateral");
        ResourcePaymentSettlement420(e.sessions.economicSettlementController()).releaseCollateral(session);
        (ok,)=address(e.sessions).call(abi.encodeCall(e.sessions.releaseDischargedSession,(session)));
        require(!ok && c.outstandingReservations(id)==0,"session discharge replay");
        vm.prank(ALICE);
        c.withdraw(id);
        require(c.getPosition(id).slashable==0 && c.custodyInvariant(),"discharged session exit");
    }

    function testRealSettlementGrantLifecycleAndLimits() public {
        Env memory e = setup();
        (,,bytes32 offerId) = activateRelay(e);
        vm.prank(BOB);
        bytes32 sessionId = e.sessions.openCanonicalSession(offerId,10,uint64(block.timestamp+100),101); ResourceCollateralFixture420.fundPayment(e.sessions,sessionId);
        _ack(e,sessionId,10);
        vm.prank(BOB);
        e.sessions.closeSession(sessionId);
        bytes32 scope = e.auth.scopeSession(sessionId);
        bytes32 action = ResourceIds420.ACTION_SETTLE;
        bytes32 component = ResourceIds420.COMPONENT_RESOURCE;
        bytes32 id = keccak256("future settlement");
        e.caps.createGrant(id,SETTLER,component,action,scope,20,0,0,uint64(block.timestamp+10),uint64(block.timestamp+20));
        require(!e.auth.isSessionAuthorized(SETTLER,sessionId,action,20),"future grant");
        vm.warp(block.timestamp+10);
        require(e.auth.isSessionAuthorized(SETTLER,sessionId,action,20),"valid exact limit");
        require(!e.auth.isSessionAuthorized(SETTLER,sessionId,action,21),"over limit");
        require(!e.auth.isSessionAuthorized(ALICE,sessionId,action,20),"wrong principal");
        require(!e.auth.isSessionAuthorized(SETTLER,bytes32(uint256(123)),action,20),"wrong scope");
        require(!e.auth.isSessionAuthorized(SETTLER,sessionId,ResourceIds420.ACTION_UPDATE_PROVIDER,20),"wrong action");
        vm.warp(block.timestamp+10);
        require(e.auth.isSessionAuthorized(SETTLER,sessionId,action,20),"exact expiration boundary");
        vm.warp(block.timestamp+1);
        require(!e.auth.isSessionAuthorized(SETTLER,sessionId,action,20),"expired");
        bytes32 metered = keccak256("metered settlement");
        e.caps.createGrant(metered,SETTLER,component,action,scope,20,20,60,0,0);
        require(!e.auth.isSessionAuthorized(SETTLER,sessionId,action,20),"unconsumed period allowance");
        require(e.caps.grant(id).revoked,"old grant not replaced");
        bytes32 valid = keccak256("valid settlement");
        e.caps.createGrant(valid,SETTLER,component,action,scope,20,0,0,0,0);
        e.caps.revokeGrant(valid);
        require(!e.auth.isSessionAuthorized(SETTLER,sessionId,action,20),"revoked");
        bytes32 finalGrant = keccak256("final settlement");
        e.caps.createGrant(finalGrant,SETTLER,component,action,scope,20,0,0,0,0);
        ResourcePaymentSettlement420(e.sessions.economicSettlementController()).discharge(sessionId);
        vm.prank(SETTLER); e.sessions.markSettled(sessionId,20);
        vm.prank(SETTLER);
        (bool replay,) = address(e.sessions).call(abi.encodeCall(e.sessions.markSettled,(sessionId,20)));
        require(!replay,"settlement replay");
    }

    function testProviderRegistrationIdentityAndConsent() public {
        Env memory e = setup();
        bytes32 id = e.providers.canonicalProviderId(ALICE, 1);
        bytes32 meta = keccak256("meta");
        bytes32 stake = keccak256("stake");
        require(id != e.providers.canonicalProviderId(BOB, 1), "operator collision");
        vm.prank(BOB);
        (bool ok,) = address(e.providers).call(abi.encodeCall(e.providers.registerProvider,(id,BOB,meta,stake)));
        require(!ok,"preemption");
        vm.prank(BOB);
        (ok,) = address(e.providers).call(abi.encodeCall(e.providers.setRegistrationConsent,(id,BOB,meta,stake)));
        require(!ok,"unrelated consent");
        vm.prank(ALICE);
        (ok,) = address(e.providers).call(abi.encodeCall(e.providers.registerProvider,(bytes32(0),ALICE,meta,stake)));
        require(!ok,"zero id");
        vm.prank(ALICE);
        (ok,) = address(e.providers).call(abi.encodeCall(e.providers.registerProvider,(bytes32(uint256(uint160(ALICE))<<96),ALICE,meta,stake)));
        require(!ok,"zero serial");
        vm.prank(ALICE);
        (ok,) = address(e.providers).call(abi.encodeCall(e.providers.registerProvider,(id,address(0),meta,stake)));
        require(!ok,"zero operator");
        bytes32 grantId = keccak256("provider-registration");
        e.caps.createGrant(grantId,DELEGATE,ResourceIds420.COMPONENT_RESOURCE,ResourceIds420.ACTION_REGISTER_PROVIDER,e.auth.scopeProvider(id),0,0,0,0,0);
        vm.prank(DELEGATE);
        (ok,) = address(e.providers).call(abi.encodeCall(e.providers.registerProvider,(id,ALICE,meta,stake)));
        require(!ok,"grant without consent");
        vm.prank(ALICE);
        e.providers.setRegistrationConsent(id,DELEGATE,meta,stake);
        vm.prank(BOB);
        (ok,) = address(e.providers).call(abi.encodeCall(e.providers.registerProvider,(id,ALICE,meta,stake)));
        require(!ok,"copied payload");
        vm.prank(DELEGATE);
        (ok,) = address(e.providers).call(abi.encodeCall(e.providers.registerProvider,(id,ALICE,bytes32(0),stake)));
        require(!ok,"metadata substitution");
        vm.prank(DELEGATE);
        (ok,) = address(e.providers).call(abi.encodeCall(e.providers.registerProvider,(id,ALICE,meta,bytes32(0))));
        require(!ok,"stake substitution");
        vm.prank(ALICE);
        e.providers.setRegistrationConsent(id,address(0),0,0);
        vm.prank(DELEGATE);
        (ok,) = address(e.providers).call(abi.encodeCall(e.providers.registerProvider,(id,ALICE,meta,stake)));
        require(!ok,"revoked consent");
        vm.prank(ALICE);
        e.providers.setRegistrationConsent(id,DELEGATE,meta,stake);
        vm.prank(DELEGATE);
        e.providers.registerProvider(id,ALICE,meta,stake);
        require(e.providers.getProvider(id).operatorAccount==ALICE,"wrong operator");
        vm.prank(ALICE);
        (ok,) = address(e.providers).call(abi.encodeCall(e.providers.registerProvider,(id,ALICE,meta,stake)));
        require(!ok,"duplicate");
        vm.prank(DELEGATE);
        (ok,) = address(e.providers).call(abi.encodeCall(e.providers.registerProvider,(id,DELEGATE,meta,stake)));
        require(!ok,"operator substitution");
        bytes32 second = e.providers.canonicalProviderId(ALICE,2);
        vm.prank(ALICE);
        e.providers.registerProvider(second,ALICE,meta,stake);
        require(e.providers.getProvider(second).operatorAccount==ALICE,"second provider");
    }

    function testProviderAdministrationAuthorityIsolation() public {
        Env memory e = setup();
        bytes32 id = e.providers.canonicalProviderId(ALICE, 1);
        bytes32 original = keccak256("original");
        bytes32 changed = keccak256("changed");
        bytes32 stake = keccak256("stake");
        vm.prank(ALICE);
        e.providers.registerProvider(id, ALICE, original, stake);
        bytes32 grantId = keccak256("metadata-only");
        e.caps.createGrant(grantId,DELEGATE,ResourceIds420.COMPONENT_RESOURCE,ResourceIds420.ACTION_UPDATE_PROVIDER,e.auth.scopeProvider(id),0,0,0,0,0);
        vm.prank(DELEGATE);
        e.providers.updateProvider(id,changed,stake);
        require(e.providers.getProvider(id).metadataHash==changed,"metadata delegate denied");
        vm.prank(DELEGATE);
        (bool ok,) = address(e.providers).call(abi.encodeCall(e.providers.updateProvider,(id,original,bytes32(0))));
        require(!ok,"metadata grant cleared collateral");
        vm.prank(DELEGATE);
        (ok,) = address(e.providers).call(abi.encodeCall(e.providers.updateProvider,(id,original,changed)));
        require(!ok,"metadata grant replaced collateral");
        vm.prank(DELEGATE);
        (ok,) = address(e.providers).call(abi.encodeCall(e.providers.setCollateralSponsor,(id,DELEGATE)));
        require(!ok,"metadata grant changed sponsor");
        vm.prank(DELEGATE);
        (ok,) = address(e.providers).call(abi.encodeCall(e.providers.setState,(id,ResourceProviderRegistry420.State.RETIRED)));
        require(!ok,"metadata grant retired provider");
        vm.prank(DELEGATE);
        (ok,) = address(e.providers).call(abi.encodeCall(e.providers.setState,(id,ResourceProviderRegistry420.State.ACTIVE)));
        require(!ok,"metadata grant activated provider");
        vm.prank(DELEGATE);
        (ok,) = address(e.providers).call(abi.encodeCall(e.providers.reinstateProvider,(id,changed)));
        require(!ok,"metadata grant reinstated provider");
        vm.prank(DELEGATE);
        (ok,) = address(e.providers).call(abi.encodeCall(e.providers.setDisciplinarySuspension,(id,true,changed)));
        require(!ok,"metadata grant disciplined provider");
        vm.prank(DELEGATE);
        (ok,) = address(e.providers).call(abi.encodeCall(e.providers.disqualifyProvider,(id,changed)));
        require(!ok,"metadata grant disqualified provider");
        vm.prank(DELEGATE);
        (ok,) = address(e.providers).call(abi.encodeCall(e.providers.setAdmissionSuspended,(true)));
        require(!ok,"metadata grant suspended admission");
        vm.prank(DELEGATE);
        (ok,) = address(e.providers).call(abi.encodeCall(e.providers.publishCollateralPolicy,(1,1,1,10000,true,changed)));
        require(!ok,"metadata grant changed policy");
        require(e.providers.getProvider(id).stakeRef==stake && e.providers.getProvider(id).revision==2 && e.providers.collateralSponsor(id)==address(0),"unauthorized mutation");
        e.caps.revokeGrant(grantId);
        vm.prank(DELEGATE);
        (ok,) = address(e.providers).call(abi.encodeCall(e.providers.updateProvider,(id,original,stake)));
        require(!ok,"revoked grant");
        vm.prank(ALICE);
        e.providers.updateProvider(id,original,bytes32(0));
        vm.prank(ALICE);
        e.providers.setCollateralSponsor(id,BOB);
        require(e.providers.collateralSponsor(id)==BOB,"operator sponsor denied");
    }

    function testProviderStateDelegateCannotRetireOrReinstateDiscipline() public {
        Env memory e = setup();
        (bytes32 id,) = registerRelayNode(e);
        e.caps.createGrant(keccak256("state-only"),DELEGATE,ResourceIds420.COMPONENT_RESOURCE,ResourceIds420.ACTION_SET_PROVIDER_STATE,e.auth.scopeProvider(id),0,0,0,0,0);
        vm.prank(DELEGATE);
        e.providers.setState(id,ResourceProviderRegistry420.State.SUSPENDED);
        vm.prank(DELEGATE);
        e.providers.setState(id,ResourceProviderRegistry420.State.ACTIVE);
        vm.prank(DELEGATE);
        (bool ok,) = address(e.providers).call(abi.encodeCall(e.providers.setState,(id,ResourceProviderRegistry420.State.RETIRED)));
        require(!ok,"state grant retired provider");
        e.providers.setDisciplinarySuspension(id,true,keccak256("discipline"));
        vm.prank(DELEGATE);
        (ok,) = address(e.providers).call(abi.encodeCall(e.providers.setState,(id,ResourceProviderRegistry420.State.ACTIVE)));
        require(!ok,"state grant bypassed discipline");
        vm.prank(ALICE);
        (ok,) = address(e.providers).call(abi.encodeCall(e.providers.reinstateProvider,(id,keccak256("remediation"))));
        require(!ok,"operator reinstated discipline");
        e.providers.reinstateProvider(id,keccak256("remediation"));
        vm.prank(DELEGATE);
        e.providers.setState(id,ResourceProviderRegistry420.State.ACTIVE);
        vm.prank(ALICE);
        e.providers.setState(id,ResourceProviderRegistry420.State.RETIRED);
        vm.prank(ALICE);
        (ok,) = address(e.providers).call(abi.encodeCall(e.providers.setCollateralSponsor,(id,BOB)));
        require(!ok,"retired sponsor mutation");
        require(!e.providers.isActive(id),"retired active");
    }

    function _grantCollateralIdentityDelegate(Env memory e, bytes32 id) internal {
        bytes32[3] memory actions = [ResourceIds420.ACTION_REGISTER_PROVIDER, ResourceIds420.ACTION_UPDATE_PROVIDER, ResourceIds420.ACTION_SET_PROVIDER_STATE];
        for (uint256 i; i < actions.length; ++i) {
            e.caps.createGrant(keccak256(abi.encode("A4.3",id,actions[i])),DELEGATE,ResourceIds420.COMPONENT_RESOURCE,actions[i],e.auth.scopeProvider(id),0,0,0,0,0);
        }
    }

    function _denyCollateralIdentity(address caller, address target, bytes memory data, bytes4 expected) internal {
        vm.prank(caller);
        (bool ok, bytes memory result) = target.call(data);
        require(!ok && result.length >= 4 && bytes4(result) == expected,"unexpected denial");
    }

    function testCollateralIdentityDelegatedForeignReferenceAndEconomicBoundary() public {
        Env memory e = setup();
        (bytes32 foreignId,) = registerRelayNode(e);
        ResourceProviderCollateral420 c = ResourceProviderCollateral420(address(e.providers.collateral()));
        bytes32 foreignPosition = c.positionId(foreignId);
        bytes32 id = e.providers.canonicalProviderId(BOB,1);
        _grantCollateralIdentityDelegate(e,id);
        vm.prank(BOB);
        e.providers.setRegistrationConsent(id,DELEGATE,0,foreignPosition);
        vm.prank(DELEGATE);
        e.providers.registerProvider(id,BOB,0,foreignPosition);
        _denyCollateralIdentity(DELEGATE,address(e.providers),abi.encodeCall(e.providers.setState,(id,ResourceProviderRegistry420.State.ACTIVE)),ResourceProviderRegistry420.StakeRequired.selector);
        _denyCollateralIdentity(DELEGATE,address(e.providers),abi.encodeCall(e.providers.updateProvider,(id,bytes32(0),c.positionId(id))),ResourceProviderRegistry420.Unauthorized.selector);
        _denyCollateralIdentity(DELEGATE,address(e.providers),abi.encodeCall(e.providers.setCollateralSponsor,(id,DELEGATE)),ResourceProviderRegistry420.Unauthorized.selector);
        vm.deal(DELEGATE,1 ether);
        vm.prank(DELEGATE);
        (bool funded, bytes memory result) = address(c).call{value:1 ether}(abi.encodeCall(c.deposit,(id,keccak256("unauthorized sponsorship"))));
        require(!funded && bytes4(result)==ResourceProviderCollateral420.Unauthorized.selector,"unauthorized sponsor funding");
        vm.deal(BOB,1 ether);
        vm.prank(BOB);
        bytes32 own = c.deposit{value:1 ether-1}(id,keccak256("partial"));
        vm.prank(BOB);
        e.providers.updateProvider(id,0,own);
        _denyCollateralIdentity(DELEGATE,address(e.providers),abi.encodeCall(e.providers.setState,(id,ResourceProviderRegistry420.State.ACTIVE)),ResourceProviderRegistry420.StakeRequired.selector);
        vm.prank(BOB);
        c.deposit{value:1}(id,keccak256("boundary"));
        vm.prank(DELEGATE);
        e.providers.setState(id,ResourceProviderRegistry420.State.ACTIVE);
        require(e.providers.isActive(id) && e.providers.isActive(foreignId),"valid delegation denied");
        require(c.getPosition(foreignPosition).owner==ALICE && c.getPosition(own).owner==BOB && c.getPosition(own).slashable==1 ether && c.custodyInvariant(),"identity or custody corrupted");
    }

    function testCollateralIdentityDelegatedExitCannotReopenAdmissionOrStealSponsor() public {
        Env memory e = setup();
        ResourceProviderCollateral420 c = ResourceProviderCollateral420(address(e.providers.collateral()));
        bytes32 id = e.providers.canonicalProviderId(ALICE,1);
        vm.prank(ALICE);
        e.providers.registerProvider(id,ALICE,0,0);
        vm.prank(ALICE);
        e.providers.setCollateralSponsor(id,BOB);
        vm.deal(BOB,2 ether);
        vm.prank(BOB);
        bytes32 position = c.deposit{value:2 ether}(id,keccak256("sponsor bond"));
        vm.prank(ALICE);
        e.providers.updateProvider(id,0,position);
        _grantCollateralIdentityDelegate(e,id);
        vm.prank(DELEGATE);
        e.providers.setState(id,ResourceProviderRegistry420.State.ACTIVE);
        bytes32 node = e.nodes.canonicalNodeId(id,ResourceIds420.SERVICE_RELAY,ALICE,keccak256("endpoint"),keccak256("capacity"));
        vm.prank(ALICE);
        e.nodes.registerNode(node,id,ResourceIds420.SERVICE_RELAY,ALICE,keccak256("endpoint"),keccak256("capacity"));
        vm.prank(ALICE);
        e.nodes.setState(node,ResourceNodeRegistry420.State.ACTIVE);
        bytes32 offer = e.offers.canonicalOfferId(node,2,1000,keccak256("terms"),uint64(block.timestamp+1000));
        vm.prank(ALICE);
        e.offers.publishOffer(offer,node,2,1000,keccak256("terms"),uint64(block.timestamp+1000));
        vm.prank(DELEGATE);
        bytes32 session = e.sessions.openCanonicalSession(offer,10,uint64(block.timestamp+100),1); ResourceCollateralFixture420.fundPayment(e.sessions,session);
        require(c.outstandingReservations(position)==1,"missing exposure");
        _denyCollateralIdentity(DELEGATE,address(c),abi.encodeCall(c.requestExit,(position)),ResourceProviderCollateral420.Unauthorized.selector);
        vm.prank(BOB);
        c.requestExit(position);
        uint64 maturity = c.withdrawableAt(position);
        vm.prank(DELEGATE);
        e.providers.setState(id,ResourceProviderRegistry420.State.SUSPENDED);
        vm.prank(DELEGATE);
        e.providers.updateProvider(id,keccak256("new metadata"),position);
        _denyCollateralIdentity(DELEGATE,address(e.providers),abi.encodeCall(e.providers.setState,(id,ResourceProviderRegistry420.State.ACTIVE)),ResourceProviderRegistry420.StakeRequired.selector);
        require(!e.providers.isActive(id) && !e.offers.isEffective(offer) && !e.router.canRoute(node,ResourceIds420.SERVICE_RELAY),"exit bypassed service admission");
        _denyCollateralIdentity(DELEGATE,address(e.sessions),abi.encodeCall(e.sessions.openCanonicalSession,(offer,uint128(10),uint64(block.timestamp+100),uint256(2))),ResourceSessionRegistry420.InvalidSession.selector);
        vm.prank(ALICE);
        e.providers.setCollateralSponsor(id,DELEGATE);
        require(c.getPosition(position).owner==BOB && c.withdrawableAt(position)==maturity,"sponsor reassignment changed ownership or maturity");
        vm.warp(maturity);
        _denyCollateralIdentity(BOB,address(c),abi.encodeCall(c.withdraw,(position)),ResourceProviderCollateral420.Unauthorized.selector);
        vm.prank(DELEGATE);
        e.sessions.cancelSession(session);
        require(c.outstandingReservations(position)==1,"cancellation released collateral without discharge");
        _denyCollateralIdentity(BOB,address(c),abi.encodeCall(c.withdraw,(position)),ResourceProviderCollateral420.Unauthorized.selector);
        require(e.sessions.economicSettlementController()!=address(0),"payment controller missing");
        _denyCollateralIdentity(DELEGATE,address(e.sessions),abi.encodeCall(e.sessions.releaseDischargedSession,(session)),ResourceSessionRegistry420.Unauthorized.selector);
        ResourcePaymentSettlement420(e.sessions.economicSettlementController()).discharge(session);
        ResourcePaymentSettlement420(e.sessions.economicSettlementController()).releaseCollateral(session);
        require(c.outstandingReservations(position)==0,"authorized discharge did not release reservation");
        _denyCollateralIdentity(address(this),address(e.sessions),abi.encodeCall(e.sessions.releaseDischargedSession,(session)),ResourceSessionRegistry420.Unauthorized.selector);
        _denyCollateralIdentity(DELEGATE,address(c),abi.encodeCall(c.withdraw,(position)),ResourceProviderCollateral420.Unauthorized.selector);
        _denyCollateralIdentity(ALICE,address(c),abi.encodeCall(c.withdraw,(position)),ResourceProviderCollateral420.Unauthorized.selector);
        uint256 beforeBalance = BOB.balance;
        vm.prank(BOB);
        c.withdraw(position);
        require(BOB.balance==beforeBalance+2 ether && c.getPosition(position).state==ResourceProviderCollateral420.State.WITHDRAWN && c.custodyInvariant(),"owner payout");
        _denyCollateralIdentity(DELEGATE,address(e.providers),abi.encodeCall(e.providers.setState,(id,ResourceProviderRegistry420.State.ACTIVE)),ResourceProviderRegistry420.StakeRequired.selector);
    }

    function testCollateralIdentityDelegatedDisciplineAndPermanentDisqualification() public {
        Env memory e = setup();
        (bytes32 id,bytes32 node,bytes32 offer) = activateRelay(e);
        ResourceProviderCollateral420 c = ResourceProviderCollateral420(address(e.providers.collateral()));
        bytes32 position = c.positionId(id);
        _grantCollateralIdentityDelegate(e,id);
        e.providers.setDisciplinarySuspension(id,true,keccak256("discipline"));
        _denyCollateralIdentity(DELEGATE,address(e.providers),abi.encodeCall(e.providers.reinstateProvider,(id,keccak256("forged"))),ResourceProviderRegistry420.Unauthorized.selector);
        _denyCollateralIdentity(DELEGATE,address(e.providers),abi.encodeCall(e.providers.setState,(id,ResourceProviderRegistry420.State.ACTIVE)),ResourceProviderRegistry420.StakeRequired.selector);
        require(!e.router.canRoute(node,ResourceIds420.SERVICE_RELAY) && !e.offers.isEffective(offer),"disciplinary admission");
        e.providers.reinstateProvider(id,keccak256("remediated"));
        vm.prank(DELEGATE);
        e.providers.setState(id,ResourceProviderRegistry420.State.ACTIVE);
        require(e.providers.isActive(id),"legitimate reinstatement");
        e.providers.disqualifyProvider(id,keccak256("permanent"));
        uint64 revision = e.providers.disciplineRevision(id);
        _denyCollateralIdentity(DELEGATE,address(e.providers),abi.encodeCall(e.providers.reinstateProvider,(id,keccak256("forged"))),ResourceProviderRegistry420.Unauthorized.selector);
        _denyCollateralIdentity(address(this),address(e.providers),abi.encodeCall(e.providers.reinstateProvider,(id,keccak256("retry"))),ResourceProviderRegistry420.InvalidState.selector);
        _denyCollateralIdentity(DELEGATE,address(e.providers),abi.encodeCall(e.providers.setState,(id,ResourceProviderRegistry420.State.ACTIVE)),ResourceProviderRegistry420.StakeRequired.selector);
        require(e.providers.permanentlyDisqualified(id) && e.providers.disciplineRevision(id)==revision && !e.providers.isActive(id) && !e.offers.isEffective(offer),"permanent disqualification bypass");
        require(c.getPosition(position).owner==ALICE && c.custodyInvariant(),"discipline changed custody");
    }

    // A4.4: independent acceptance cases, with real scoped grants and funded providers.
    function _a44Provider(Env memory e, address operator, uint96 serial) internal returns (bytes32 id) {
        id = e.providers.canonicalProviderId(operator,serial);
        vm.prank(operator);
        e.providers.registerProvider(id,operator,keccak256(abi.encode(operator,serial)),0);
        ResourceCollateralFixture420.fund(e.providers,id,operator);
    }

    function _a44Grant(Env memory e, bytes32 id, bytes32 action) internal returns (bytes32 grantId) {
        grantId = keccak256(abi.encode("A4.4",id,action));
        e.caps.createGrant(grantId,DELEGATE,ResourceIds420.COMPONENT_RESOURCE,action,e.auth.scopeProvider(id),0,0,0,0,0);
        require(e.auth.isProviderAuthorized(DELEGATE,id,action),"grant not effective");
    }

    function _a44Snapshot(Env memory e, bytes32 id) internal view returns (bytes32) {
        return keccak256(abi.encode(e.providers.getProvider(id),e.providers.collateralSponsor(id),e.providers.disciplinarySuspension(id),e.providers.permanentlyDisqualified(id),e.providers.disciplineEvidence(id),e.providers.disciplineRevision(id)));
    }

    function _a44RejectUpdate(Env memory e, address caller, bytes32 id) internal {
        bytes32 beforeState = _a44Snapshot(e,id);
        bytes32 stake = e.providers.getProvider(id).stakeRef;
        _denyCollateralIdentity(caller,address(e.providers),abi.encodeCall(e.providers.updateProvider,(id,keccak256("unauthorized"),stake)),ResourceProviderRegistry420.Unauthorized.selector);
        require(_a44Snapshot(e,id)==beforeState,"rejected update mutated provider");
    }

    function testA44ProviderACannotModifyProviderB() public {
        Env memory e = setup();
        bytes32 a = _a44Provider(e,ALICE,1);
        bytes32 b = _a44Provider(e,BOB,1);
        bytes32 beforeA = _a44Snapshot(e,a);
        _a44RejectUpdate(e,ALICE,b);
        _a44RejectUpdate(e,BOB,a);
        require(_a44Snapshot(e,a)==beforeA,"foreign update changed caller provider");
        bytes32 beforeB = _a44Snapshot(e,b);
        _denyCollateralIdentity(ALICE,address(e.providers),abi.encodeCall(e.providers.setState,(b,ResourceProviderRegistry420.State.RETIRED)),ResourceProviderRegistry420.Unauthorized.selector);
        require(_a44Snapshot(e,b)==beforeB,"foreign retirement mutated provider");
    }

    function testA44DelegateUpdatesAuthorizedProvider() public {
        Env memory e = setup();
        bytes32 id = _a44Provider(e,ALICE,1);
        _a44Grant(e,id,ResourceIds420.ACTION_UPDATE_PROVIDER);
        ResourceProviderRegistry420.Provider memory beforeP = e.providers.getProvider(id);
        bytes32 metadata = keccak256("authorized metadata");
        vm.prank(DELEGATE);
        e.providers.updateProvider(id,metadata,beforeP.stakeRef);
        ResourceProviderRegistry420.Provider memory afterP = e.providers.getProvider(id);
        require(afterP.metadataHash==metadata && afterP.revision==beforeP.revision+1,"authorized update missing");
        require(afterP.operatorAccount==beforeP.operatorAccount && afterP.stakeRef==beforeP.stakeRef && afterP.state==beforeP.state && afterP.exists,"metadata changed protected fields");
    }

    function testA44DelegateCannotModifyAnotherProvider() public {
        Env memory e = setup();
        bytes32 a = _a44Provider(e,ALICE,1);
        bytes32 b = _a44Provider(e,BOB,1);
        bytes32 sibling = _a44Provider(e,ALICE,2);
        _a44Grant(e,a,ResourceIds420.ACTION_UPDATE_PROVIDER);
        require(!e.auth.isProviderAuthorized(DELEGATE,b,ResourceIds420.ACTION_UPDATE_PROVIDER),"foreign scope effective");
        _a44RejectUpdate(e,DELEGATE,b);
        _a44RejectUpdate(e,DELEGATE,sibling);
        bytes32 stake = e.providers.getProvider(a).stakeRef;
        vm.prank(DELEGATE);
        e.providers.updateProvider(a,keccak256("correct scope"),stake);
        require(e.providers.getProvider(a).metadataHash==keccak256("correct scope"),"positive scope control");
    }

    function testA44MetadataGrantCannotRetireProvider() public {
        Env memory e = setup();
        bytes32 id = _a44Provider(e,ALICE,1);
        _a44Grant(e,id,ResourceIds420.ACTION_UPDATE_PROVIDER);
        bytes32 beforeState = _a44Snapshot(e,id);
        _denyCollateralIdentity(DELEGATE,address(e.providers),abi.encodeCall(e.providers.setState,(id,ResourceProviderRegistry420.State.RETIRED)),ResourceProviderRegistry420.Unauthorized.selector);
        require(_a44Snapshot(e,id)==beforeState,"retirement mutated provider");
        vm.prank(ALICE);
        e.providers.setState(id,ResourceProviderRegistry420.State.RETIRED);
        require(e.providers.getProvider(id).state==ResourceProviderRegistry420.State.RETIRED,"operator retirement denied");
    }

    function testA44UnauthorizedCollateralSponsorRejected() public {
        Env memory e = setup();
        bytes32 id = _a44Provider(e,ALICE,1);
        _grantCollateralIdentityDelegate(e,id);
        bytes32 beforeState = _a44Snapshot(e,id);
        _denyCollateralIdentity(DELEGATE,address(e.providers),abi.encodeCall(e.providers.setCollateralSponsor,(id,DELEGATE)),ResourceProviderRegistry420.Unauthorized.selector);
        _denyCollateralIdentity(BOB,address(e.providers),abi.encodeCall(e.providers.setCollateralSponsor,(id,BOB)),ResourceProviderRegistry420.Unauthorized.selector);
        require(_a44Snapshot(e,id)==beforeState,"sponsor mutation");
        ResourceProviderCollateral420 c = ResourceProviderCollateral420(address(e.providers.collateral()));
        vm.deal(DELEGATE,1 ether);
        vm.prank(DELEGATE);
        (bool ok,bytes memory result) = address(c).call{value:1 ether}(abi.encodeCall(c.deposit,(id,keccak256("A4.4 unauthorized sponsor"))));
        require(!ok && result.length>=4 && bytes4(result)==ResourceProviderCollateral420.Unauthorized.selector,"sponsor deposit accepted");
        require(c.getPosition(c.positionId(id)).owner==ALICE && c.custodyInvariant(),"custody mutated");
    }

    function testA44DisciplinarySuspendedProviderCannotActivate() public {
        Env memory e = setup();
        (bytes32 id,) = registerRelayNode(e);
        _a44Grant(e,id,ResourceIds420.ACTION_SET_PROVIDER_STATE);
        e.providers.setDisciplinarySuspension(id,true,keccak256("A4.4 discipline"));
        bytes32 beforeState = _a44Snapshot(e,id);
        _denyCollateralIdentity(ALICE,address(e.providers),abi.encodeCall(e.providers.setState,(id,ResourceProviderRegistry420.State.ACTIVE)),ResourceProviderRegistry420.StakeRequired.selector);
        _denyCollateralIdentity(DELEGATE,address(e.providers),abi.encodeCall(e.providers.setState,(id,ResourceProviderRegistry420.State.ACTIVE)),ResourceProviderRegistry420.StakeRequired.selector);
        require(_a44Snapshot(e,id)==beforeState && !e.providers.isActive(id),"disciplinary bypass");
        e.providers.reinstateProvider(id,keccak256("A4.4 remediation"));
        vm.prank(ALICE);
        e.providers.setState(id,ResourceProviderRegistry420.State.ACTIVE);
        require(e.providers.isActive(id),"legitimate reinstatement denied");
    }

    function testA44DisqualifiedProviderCannotReinstate() public {
        Env memory e = setup();
        (bytes32 id,) = registerRelayNode(e);
        _grantCollateralIdentityDelegate(e,id);
        e.providers.disqualifyProvider(id,keccak256("A4.4 permanent"));
        bytes32 beforeState = _a44Snapshot(e,id);
        bytes memory callData = abi.encodeCall(e.providers.reinstateProvider,(id,keccak256("A4.4 attempted reinstatement")));
        _denyCollateralIdentity(ALICE,address(e.providers),callData,ResourceProviderRegistry420.Unauthorized.selector);
        _denyCollateralIdentity(DELEGATE,address(e.providers),callData,ResourceProviderRegistry420.Unauthorized.selector);
        _denyCollateralIdentity(address(this),address(e.providers),callData,ResourceProviderRegistry420.InvalidState.selector);
        require(_a44Snapshot(e,id)==beforeState && !e.providers.isActive(id),"permanent disqualification mutated");
    }

    function testA44RevokedDelegateCannotUpdateProvider() public {
        Env memory e = setup();
        bytes32 id = _a44Provider(e,ALICE,1);
        bytes32 grantId = _a44Grant(e,id,ResourceIds420.ACTION_UPDATE_PROVIDER);
        bytes32 stake = e.providers.getProvider(id).stakeRef;
        vm.prank(DELEGATE);
        e.providers.updateProvider(id,keccak256("before revocation"),stake);
        e.caps.revokeGrant(grantId);
        require(!e.auth.isProviderAuthorized(DELEGATE,id,ResourceIds420.ACTION_UPDATE_PROVIDER),"revoked grant effective");
        _a44RejectUpdate(e,DELEGATE,id);
        vm.prank(ALICE);
        e.providers.updateProvider(id,keccak256("owner after revocation"),stake);
        require(e.providers.getProvider(id).metadataHash==keccak256("owner after revocation"),"owner update denied");
    }

    function testA51NodeIdentityPreemptionAndSubstitution() public {
        Env memory e = setup();
        (bytes32 a,) = registerRelayNode(e);
        bytes32 b = _a44Provider(e,BOB,1);
        vm.prank(BOB);
        e.providers.setState(b,ResourceProviderRegistry420.State.ACTIVE);
        bytes32 endpoint = keccak256("A5.1 endpoint");
        bytes32 capacity = keccak256("A5.1 capacity");
        bytes32 id = e.nodes.canonicalNodeId(a,ResourceIds420.SERVICE_STORE,ALICE,endpoint,capacity);
        _denyCollateralIdentity(BOB,address(e.nodes),abi.encodeCall(e.nodes.registerNode,(id,b,ResourceIds420.SERVICE_STORE,BOB,endpoint,capacity)),ResourceNodeRegistry420.InvalidNode.selector);
        _denyCollateralIdentity(BOB,address(e.nodes),abi.encodeCall(e.nodes.registerNode,(id,a,ResourceIds420.SERVICE_STORE,ALICE,endpoint,capacity)),ResourceNodeRegistry420.Unauthorized.selector);
        _denyCollateralIdentity(ALICE,address(e.nodes),abi.encodeCall(e.nodes.registerNode,(id,a,ResourceIds420.SERVICE_RELAY,ALICE,endpoint,capacity)),ResourceNodeRegistry420.InvalidNode.selector);
        _denyCollateralIdentity(ALICE,address(e.nodes),abi.encodeCall(e.nodes.registerNode,(id,a,ResourceIds420.SERVICE_STORE,BOB,endpoint,capacity)),ResourceNodeRegistry420.InvalidNode.selector);
        _denyCollateralIdentity(ALICE,address(e.nodes),abi.encodeCall(e.nodes.registerNode,(id,a,ResourceIds420.SERVICE_STORE,ALICE,capacity,capacity)),ResourceNodeRegistry420.InvalidNode.selector);
        _denyCollateralIdentity(ALICE,address(e.nodes),abi.encodeCall(e.nodes.registerNode,(id,a,ResourceIds420.SERVICE_STORE,ALICE,endpoint,endpoint)),ResourceNodeRegistry420.InvalidNode.selector);
        vm.prank(ALICE);
        e.nodes.registerNode(id,a,ResourceIds420.SERVICE_STORE,ALICE,endpoint,capacity);
        _denyCollateralIdentity(ALICE,address(e.nodes),abi.encodeCall(e.nodes.registerNode,(id,a,ResourceIds420.SERVICE_STORE,ALICE,endpoint,capacity)),ResourceNodeRegistry420.NodeExists.selector);
        vm.prank(ALICE);
        e.nodes.updateNode(id,capacity,endpoint);
        vm.prank(ALICE);
        e.nodes.setState(id,ResourceNodeRegistry420.State.ACTIVE);
        ResourceNodeRegistry420.Node memory n = e.nodes.getNode(id);
        require(n.providerId==a && n.serviceId==ResourceIds420.SERVICE_STORE && n.operatorAccount==ALICE && n.endpointHash==capacity && n.capacityHash==endpoint,"identity changed");
        require(e.nodes.isActiveFor(id,ResourceIds420.SERVICE_STORE) && !e.nodes.isActiveFor(id,ResourceIds420.SERVICE_RELAY),"service substitution");
        vm.prank(ALICE);
        e.nodes.setState(id,ResourceNodeRegistry420.State.RETIRED);
        _denyCollateralIdentity(ALICE,address(e.nodes),abi.encodeCall(e.nodes.registerNode,(id,a,ResourceIds420.SERVICE_STORE,ALICE,endpoint,capacity)),ResourceNodeRegistry420.NodeExists.selector);
    }

    function testA51DelegatedRegistrationRequiresExactConsentAndGrant() public {
        Env memory e = setup();
        (bytes32 a,) = registerRelayNode(e);
        bytes32 endpoint = keccak256("delegate endpoint");
        bytes32 capacity = keccak256("delegate capacity");
        bytes32 id = e.nodes.canonicalNodeId(a,ResourceIds420.SERVICE_STORE,BOB,endpoint,capacity);
        bytes memory data = abi.encodeCall(e.nodes.registerNode,(id,a,ResourceIds420.SERVICE_STORE,BOB,endpoint,capacity));
        bytes32 grantId = keccak256("A5.1 registration grant");
        e.caps.createGrant(grantId,DELEGATE,ResourceIds420.COMPONENT_RESOURCE,ResourceIds420.ACTION_REGISTER_NODE,e.auth.scopeNode(a,id),0,0,0,0,0);
        _denyCollateralIdentity(DELEGATE,address(e.nodes),data,ResourceNodeRegistry420.Unauthorized.selector);
        _denyCollateralIdentity(DELEGATE,address(e.nodes),abi.encodeCall(e.nodes.setNodeRegistrationConsent,(a,id,DELEGATE)),ResourceNodeRegistry420.Unauthorized.selector);
        vm.prank(ALICE);
        e.nodes.setNodeRegistrationConsent(a,id,DELEGATE);
        vm.prank(ALICE);
        e.nodes.setNodeRegistrationConsent(a,id,address(0));
        _denyCollateralIdentity(DELEGATE,address(e.nodes),data,ResourceNodeRegistry420.Unauthorized.selector);
        vm.prank(ALICE);
        e.nodes.setNodeRegistrationConsent(a,id,DELEGATE);
        e.caps.revokeGrant(grantId);
        _denyCollateralIdentity(DELEGATE,address(e.nodes),data,ResourceNodeRegistry420.Unauthorized.selector);
        e.caps.createGrant(keccak256("A5.1 replacement grant"),DELEGATE,ResourceIds420.COMPONENT_RESOURCE,ResourceIds420.ACTION_REGISTER_NODE,e.auth.scopeNode(a,id),0,0,0,0,0);
        vm.prank(DELEGATE);
        e.nodes.registerNode(id,a,ResourceIds420.SERVICE_STORE,BOB,endpoint,capacity);
        ResourceNodeRegistry420.Node memory n = e.nodes.getNode(id);
        require(n.providerId==a && n.operatorAccount==BOB && n.serviceId==ResourceIds420.SERVICE_STORE && n.endpointHash==endpoint && n.capacityHash==capacity,"delegated payload mismatch");
        vm.prank(BOB);
        e.nodes.setState(id,ResourceNodeRegistry420.State.ACTIVE);
        require(e.nodes.isActiveFor(id,ResourceIds420.SERVICE_STORE),"appointed operator denied");
        _denyCollateralIdentity(DELEGATE,address(e.nodes),data,ResourceNodeRegistry420.NodeExists.selector);
    }

    // A5.2: independent provider, node and delegated principals.
    function _a52Node(Env memory e, bytes32 provider, address owner, address operator, uint256 serial) internal returns (bytes32 id) {
        bytes32 endpoint = keccak256(abi.encode("A5.2 endpoint",serial));
        bytes32 capacity = keccak256(abi.encode("A5.2 capacity",serial));
        id = e.nodes.canonicalNodeId(provider,ResourceIds420.SERVICE_RELAY,operator,endpoint,capacity);
        vm.prank(owner);
        e.nodes.registerNode(id,provider,ResourceIds420.SERVICE_RELAY,operator,endpoint,capacity);
    }

    function _a52Grant(Env memory e, bytes32 provider, bytes32 node, bytes32 action, address principal) internal returns (bytes32 id) {
        id = keccak256(abi.encode("A5.2",provider,node,action,principal));
        e.caps.createGrant(id,principal,ResourceIds420.COMPONENT_RESOURCE,action,e.auth.scopeNode(provider,node),0,0,0,0,0);
        require(e.auth.isNodeAuthorized(principal,provider,node,action),"node grant missing");
    }

    function _a52Snapshot(Env memory e, bytes32 node) internal view returns (bytes32) {
        return keccak256(abi.encode(e.nodes.getNode(node)));
    }

    function _a52RejectUpdate(Env memory e, bytes32 node, address actor) internal {
        bytes32 beforeNode = _a52Snapshot(e,node);
        _denyCollateralIdentity(actor,address(e.nodes),abi.encodeCall(e.nodes.updateNode,(node,keccak256("bad endpoint"),keccak256("bad capacity"))),ResourceNodeRegistry420.Unauthorized.selector);
        require(_a52Snapshot(e,node)==beforeNode,"denied update mutated node");
    }

    function _a52RejectState(Env memory e, bytes32 node, address actor, ResourceNodeRegistry420.State next) internal {
        bytes32 beforeNode = _a52Snapshot(e,node);
        _denyCollateralIdentity(actor,address(e.nodes),abi.encodeCall(e.nodes.setState,(node,next)),ResourceNodeRegistry420.Unauthorized.selector);
        require(_a52Snapshot(e,node)==beforeNode,"denied transition mutated node");
    }

    function testA52NodeOperatorCannotAdministerProviderOrRegisterSibling() public {
        Env memory e = setup();
        (bytes32 provider,) = registerRelayNode(e);
        bytes32 node = _a52Node(e,provider,ALICE,BOB,1);
        bytes32 sibling = _a52Node(e,provider,ALICE,ALICE,2);
        vm.prank(ALICE);
        e.providers.setState(provider,ResourceProviderRegistry420.State.SUSPENDED);
        _a44RejectUpdate(e,BOB,provider);
        // Positive control: metadata mutation is possible in this lifecycle state.
        bytes32 stake = e.providers.getProvider(provider).stakeRef;
        vm.prank(ALICE);
        e.providers.updateProvider(provider,keccak256("A5.2 owner metadata"),stake);
        vm.prank(ALICE);
        e.providers.setState(provider,ResourceProviderRegistry420.State.ACTIVE);
        bytes32 beforeProvider = _a44Snapshot(e,provider);
        _denyCollateralIdentity(BOB,address(e.providers),abi.encodeCall(e.providers.setState,(provider,ResourceProviderRegistry420.State.SUSPENDED)),ResourceProviderRegistry420.Unauthorized.selector);
        _denyCollateralIdentity(BOB,address(e.providers),abi.encodeCall(e.providers.setCollateralSponsor,(provider,BOB)),ResourceProviderRegistry420.Unauthorized.selector);
        bytes32 endpoint = keccak256("unapproved endpoint");
        bytes32 capacity = keccak256("unapproved capacity");
        bytes32 newId = e.nodes.canonicalNodeId(provider,ResourceIds420.SERVICE_RELAY,BOB,endpoint,capacity);
        _denyCollateralIdentity(BOB,address(e.nodes),abi.encodeCall(e.nodes.registerNode,(newId,provider,ResourceIds420.SERVICE_RELAY,BOB,endpoint,capacity)),ResourceNodeRegistry420.Unauthorized.selector);
        _denyCollateralIdentity(BOB,address(e.nodes),abi.encodeCall(e.nodes.setNodeRegistrationConsent,(provider,newId,BOB)),ResourceNodeRegistry420.Unauthorized.selector);
        _a52RejectUpdate(e,sibling,BOB);
        _a52RejectState(e,sibling,BOB,ResourceNodeRegistry420.State.ACTIVE);
        vm.prank(BOB);
        e.nodes.updateNode(node,endpoint,capacity);
        require(e.nodes.getNode(node).endpointHash==endpoint && e.nodes.getNode(node).capacityHash==capacity,"own update denied");
        require(_a44Snapshot(e,provider)==beforeProvider,"provider mutated");
    }

    function testA52DistinctOperatorsAndLifecycle() public {
        Env memory e = setup();
        (bytes32 provider,) = registerRelayNode(e);
        bytes32 node = _a52Node(e,provider,ALICE,BOB,1);
        vm.prank(BOB);
        e.nodes.setState(node,ResourceNodeRegistry420.State.ACTIVE);
        _denyCollateralIdentity(BOB,address(e.nodes),abi.encodeCall(e.nodes.updateNode,(node,keccak256("endpoint"),keccak256("capacity"))),ResourceNodeRegistry420.InvalidState.selector);
        vm.prank(ALICE);
        e.nodes.setState(node,ResourceNodeRegistry420.State.SUSPENDED);
        vm.prank(ALICE);
        e.nodes.updateNode(node,keccak256("provider endpoint"),keccak256("provider capacity"));
        vm.prank(BOB);
        e.nodes.setState(node,ResourceNodeRegistry420.State.ACTIVE);
        vm.prank(BOB);
        e.nodes.setState(node,ResourceNodeRegistry420.State.SUSPENDED);
        vm.prank(ALICE);
        e.nodes.setState(node,ResourceNodeRegistry420.State.ACTIVE);
        vm.prank(BOB);
        e.nodes.setState(node,ResourceNodeRegistry420.State.RETIRED);
        bytes32 beforeNode = _a52Snapshot(e,node);
        _denyCollateralIdentity(ALICE,address(e.nodes),abi.encodeCall(e.nodes.setState,(node,ResourceNodeRegistry420.State.ACTIVE)),ResourceNodeRegistry420.InvalidState.selector);
        _denyCollateralIdentity(BOB,address(e.nodes),abi.encodeCall(e.nodes.updateNode,(node,keccak256("endpoint"),keccak256("capacity"))),ResourceNodeRegistry420.InvalidState.selector);
        require(_a52Snapshot(e,node)==beforeNode && e.providers.isActive(provider),"retirement affected provider or node");
    }

    function testA52DelegateScopeActionAndRevocation() public {
        Env memory e = setup();
        (bytes32 provider,) = registerRelayNode(e);
        bytes32 node = _a52Node(e,provider,ALICE,BOB,1);
        bytes32 sibling = _a52Node(e,provider,ALICE,BOB,2);
        bytes32 foreignProvider = _a44Provider(e,SETTLER,1);
        vm.prank(SETTLER);
        e.providers.setState(foreignProvider,ResourceProviderRegistry420.State.ACTIVE);
        bytes32 foreignNode = _a52Node(e,foreignProvider,SETTLER,SETTLER,3);
        bytes32 updateGrant = _a52Grant(e,provider,node,ResourceIds420.ACTION_UPDATE_NODE,DELEGATE);
        _a52RejectUpdate(e,sibling,DELEGATE);
        _a52RejectUpdate(e,foreignNode,DELEGATE);
        _a52RejectState(e,node,DELEGATE,ResourceNodeRegistry420.State.ACTIVE);
        vm.prank(ALICE);
        e.providers.setState(provider,ResourceProviderRegistry420.State.SUSPENDED);
        _a44RejectUpdate(e,DELEGATE,provider);
        vm.prank(ALICE);
        e.providers.setState(provider,ResourceProviderRegistry420.State.ACTIVE);
        vm.prank(DELEGATE);
        e.nodes.updateNode(node,keccak256("delegate endpoint"),keccak256("delegate capacity"));
        require(e.nodes.getNode(node).revision==2,"delegate update denied");
        e.caps.revokeGrant(updateGrant);
        _a52RejectUpdate(e,node,DELEGATE);
        bytes32 stateGrant = _a52Grant(e,provider,node,ResourceIds420.ACTION_SET_NODE_STATE,DELEGATE);
        _a52RejectUpdate(e,node,DELEGATE);
        _a52RejectState(e,sibling,DELEGATE,ResourceNodeRegistry420.State.ACTIVE);
        _a52RejectState(e,foreignNode,DELEGATE,ResourceNodeRegistry420.State.ACTIVE);
        vm.prank(DELEGATE);
        e.nodes.setState(node,ResourceNodeRegistry420.State.ACTIVE);
        vm.prank(DELEGATE);
        e.nodes.setState(node,ResourceNodeRegistry420.State.SUSPENDED);
        e.caps.revokeGrant(stateGrant);
        _a52RejectState(e,node,DELEGATE,ResourceNodeRegistry420.State.RETIRED);
        vm.prank(ALICE);
        e.nodes.setState(node,ResourceNodeRegistry420.State.RETIRED);
        require(e.nodes.getNode(node).state==ResourceNodeRegistry420.State.RETIRED,"owner retirement denied");
    }

    function testA52OfferPublicationDoesNotFollowNodeOwnership() public {
        Env memory e = setup();
        (bytes32 provider,) = registerRelayNode(e);
        bytes32 node = _a52Node(e,provider,ALICE,BOB,1);
        vm.prank(BOB);
        e.nodes.setState(node,ResourceNodeRegistry420.State.ACTIVE);
        bytes32 offer = e.offers.canonicalOfferId(node,2,100,keccak256("terms"),uint64(block.timestamp+100));
        bytes memory data = abi.encodeCall(e.offers.publishOffer,(offer,node,uint128(2),uint128(100),keccak256("terms"),uint64(block.timestamp+100)));
        _denyCollateralIdentity(BOB,address(e.offers),data,ResourceOfferRegistry420.Unauthorized.selector);
        _a52Grant(e,provider,node,ResourceIds420.ACTION_UPDATE_NODE,DELEGATE);
        _denyCollateralIdentity(DELEGATE,address(e.offers),data,ResourceOfferRegistry420.Unauthorized.selector);
        bytes32 grant = _a52Grant(e,provider,node,ResourceIds420.ACTION_PUBLISH_OFFER,BOB);
        vm.prank(BOB);
        e.offers.publishOffer(offer,node,2,100,keccak256("terms"),uint64(block.timestamp+100));
        require(e.offers.isEffective(offer),"explicit publication grant denied");
        e.caps.revokeGrant(grant);
        bytes32 second = e.offers.canonicalOfferId(node,2,100,keccak256("second terms"),uint64(block.timestamp+100));
        bytes memory secondData = abi.encodeCall(e.offers.publishOffer,(second,node,uint128(2),uint128(100),keccak256("second terms"),uint64(block.timestamp+100)));
        _denyCollateralIdentity(BOB,address(e.offers),secondData,ResourceOfferRegistry420.Unauthorized.selector);
        vm.prank(ALICE);
        e.offers.publishOffer(second,node,2,100,keccak256("second terms"),uint64(block.timestamp+100));
        require(e.offers.isEffective(second),"provider publication denied");
    }

    function testA52ReceiptAuthorityDoesNotFollowProviderOwnership() public {
        Env memory e = setup();
        (bytes32 provider,) = registerRelayNode(e);
        bytes32 node = _a52Node(e,provider,ALICE,BOB,1);
        vm.prank(BOB);
        e.nodes.setState(node,ResourceNodeRegistry420.State.ACTIVE);
        bytes32 offer = e.offers.canonicalOfferId(node,2,100,keccak256("terms"),uint64(block.timestamp+100));
        vm.prank(ALICE);
        e.offers.publishOffer(offer,node,2,100,keccak256("terms"),uint64(block.timestamp+100));
        vm.prank(SETTLER);
        bytes32 session = e.sessions.openCanonicalSession(offer,10,uint64(block.timestamp+90),1); ResourceCollateralFixture420.fundPayment(e.sessions,session);
        bytes32 usage = keccak256("A5.2 usage");
        bytes32 receipt = e.receipts.canonicalReceiptId(session,1,usage);
        bytes memory data = abi.encodeCall(e.receipts.submitReceipt,(receipt,session,uint128(1),usage));
        _denyCollateralIdentity(ALICE,address(e.receipts),data,ResourceReceiptRegistry420.Unauthorized.selector);
        _denyCollateralIdentity(SETTLER,address(e.receipts),data,ResourceReceiptRegistry420.Unauthorized.selector);
        _a52Grant(e,provider,node,ResourceIds420.ACTION_PUBLISH_OFFER,DELEGATE);
        _denyCollateralIdentity(DELEGATE,address(e.receipts),data,ResourceReceiptRegistry420.Unauthorized.selector);
        require(e.receipts.lastUnits(session)==0,"denied receipt advanced accounting");
        vm.prank(BOB);
        e.receipts.submitReceipt(receipt,session,1,usage);
        require(e.receipts.lastUnits(session)==1 && e.receipts.getReceipt(receipt).nodeId==node,"node receipt denied");
        bytes32 grant = _a52Grant(e,provider,node,ResourceIds420.ACTION_SUBMIT_RECEIPT,DELEGATE);
        bytes32 secondReceipt = e.receipts.canonicalReceiptId(session,2,usage);
        vm.prank(DELEGATE);
        e.receipts.submitReceipt(secondReceipt,session,2,usage);
        require(e.receipts.getReceipt(secondReceipt).nodeId==node,"delegate receipt missing");
        e.caps.revokeGrant(grant);
        _denyCollateralIdentity(DELEGATE,address(e.receipts),abi.encodeCall(e.receipts.submitReceipt,(e.receipts.canonicalReceiptId(session,3,usage),session,uint128(3),usage)),ResourceReceiptRegistry420.Unauthorized.selector);
        require(e.receipts.lastUnits(session)==2,"revoked receipt advanced accounting");
    }

    function _a53Services() internal pure returns (bytes32[4] memory) {
        return [ResourceIds420.SERVICE_RELAY,ResourceIds420.SERVICE_STORE,ResourceIds420.SERVICE_CACHE,ResourceIds420.SERVICE_GATEWAY];
    }

    function _a53Node(Env memory e, bytes32 provider, bytes32 service, uint256 serial) internal returns (bytes32 id) {
        bytes32 endpoint = keccak256(abi.encode("A5.3 endpoint",serial));
        bytes32 capacity = keccak256(abi.encode("A5.3 capacity",serial));
        id = e.nodes.canonicalNodeId(provider,service,BOB,endpoint,capacity);
        vm.prank(ALICE);
        e.nodes.registerNode(id,provider,service,BOB,endpoint,capacity);
        vm.prank(BOB);
        e.nodes.setState(id,ResourceNodeRegistry420.State.ACTIVE);
    }

    function _a53FourNodes(Env memory e, bytes32 provider) internal returns (bytes32[4] memory ids) {
        bytes32[4] memory services = _a53Services();
        for (uint256 i; i<4; ++i) {
            e.policy.setPolicy(services[i],keccak256(abi.encode("A5.3 policy",i)),3600,1000,true);
            ids[i] = _a53Node(e,provider,services[i],i);
        }
    }

    function testA53FourServiceRoutingAndOfferReceiptIsolation() public {
        Env memory e = setup();
        (bytes32 provider,) = registerRelayNode(e);
        bytes32[4] memory ids = _a53FourNodes(e,provider);
        bytes32[4] memory services = _a53Services();
        for (uint256 i; i<4; ++i) {
            for (uint256 j; j<4; ++j) {
                require(e.nodes.isActiveFor(ids[i],services[j])==(i==j),"node service substitution");
                require(e.router.canRoute(ids[i],services[j])==(i==j),"route service substitution");
            }
            bytes32 offer = e.offers.canonicalOfferId(ids[i],2,100,keccak256("terms"),uint64(block.timestamp+100));
            vm.prank(ALICE);
            e.offers.publishOffer(offer,ids[i],2,100,keccak256("terms"),uint64(block.timestamp+100));
            ResourceOfferRegistry420.Offer memory o = e.offers.getOffer(offer);
            require(o.nodeId==ids[i] && o.serviceId==services[i] && e.router.canOpen(offer),"offer service binding");
            vm.prank(SETTLER);
            bytes32 session = e.sessions.openCanonicalSession(offer,10,uint64(block.timestamp+90),i+1); ResourceCollateralFixture420.fundPayment(e.sessions,session);
            bytes32 usage = keccak256(abi.encode("A5.3 usage",i));
            bytes32 receipt = e.receipts.canonicalReceiptId(session,1,usage);
            vm.prank(BOB);
            e.receipts.submitReceipt(receipt,session,1,usage);
            require(e.receipts.getReceipt(receipt).nodeId==ids[i],"receipt node substitution");
            vm.prank(BOB);
            e.nodes.setState(ids[i],ResourceNodeRegistry420.State.SUSPENDED);
            require(!e.router.canRoute(ids[i],services[i]) && !e.offers.isEffective(offer),"suspension route leak");
            vm.prank(BOB);
            e.nodes.updateNode(ids[i],keccak256("updated endpoint"),keccak256("updated capacity"));
            vm.prank(BOB);
            e.nodes.setState(ids[i],ResourceNodeRegistry420.State.ACTIVE);
            require(e.nodes.getNode(ids[i]).serviceId==services[i] && e.router.canRoute(ids[i],services[i]),"service changed on update");
        }
    }

    function testA53NodeGrantsCannotCrossServiceOrSiblingScope() public {
        Env memory e = setup();
        (bytes32 provider,) = registerRelayNode(e);
        bytes32[4] memory ids = _a53FourNodes(e,provider);
        for (uint256 i; i<4; ++i) {
            bytes32 grant = _a52Grant(e,provider,ids[i],ResourceIds420.ACTION_PUBLISH_OFFER,DELEGATE);
            for (uint256 j; j<4; ++j) {
                require(e.auth.isNodeAuthorized(DELEGATE,provider,ids[j],ResourceIds420.ACTION_PUBLISH_OFFER)==(i==j),"cross-node grant");
                if (i==j) continue;
                _denyCollateralIdentity(DELEGATE,address(e.offers),abi.encodeCall(e.offers.publishOffer,(e.offers.canonicalOfferId(ids[j],2,10,keccak256("terms"),uint64(block.timestamp+100)),ids[j],uint128(2),uint128(10),keccak256("terms"),uint64(block.timestamp+100))),ResourceOfferRegistry420.Unauthorized.selector);
            }
            bytes32 offer = e.offers.canonicalOfferId(ids[i],2,10,keccak256("terms"),uint64(block.timestamp+100));
            vm.prank(DELEGATE);
            e.offers.publishOffer(offer,ids[i],2,10,keccak256("terms"),uint64(block.timestamp+100));
            require(e.offers.isEffective(offer),"correct node grant denied");
            e.caps.revokeGrant(grant);
        }
        bytes32 sibling = _a53Node(e,provider,ResourceIds420.SERVICE_STORE,99);
        // Revocation does not permit reusing a historical grant identifier.
        bytes32 siblingGrant = keccak256(abi.encode("A5.3 sibling isolation",provider,ids[1],DELEGATE));
        e.caps.createGrant(siblingGrant,DELEGATE,ResourceIds420.COMPONENT_RESOURCE,ResourceIds420.ACTION_PUBLISH_OFFER,e.auth.scopeNode(provider,ids[1]),0,0,0,0,0);
        require(e.auth.isNodeAuthorized(DELEGATE,provider,ids[1],ResourceIds420.ACTION_PUBLISH_OFFER),"fresh source grant inactive");
        require(!e.auth.isNodeAuthorized(DELEGATE,provider,sibling,ResourceIds420.ACTION_PUBLISH_OFFER),"sibling scope leaked");
        _denyCollateralIdentity(DELEGATE,address(e.offers),abi.encodeCall(e.offers.publishOffer,(e.offers.canonicalOfferId(sibling,2,10,keccak256("terms"),uint64(block.timestamp+100)),sibling,uint128(2),uint128(10),keccak256("terms"),uint64(block.timestamp+100))),ResourceOfferRegistry420.Unauthorized.selector);
        bytes32 siblingControlOffer = e.offers.canonicalOfferId(ids[1],2,10,keccak256("sibling terms"),uint64(block.timestamp+100));
        vm.prank(DELEGATE);
        e.offers.publishOffer(siblingControlOffer,ids[1],2,10,keccak256("sibling terms"),uint64(block.timestamp+100));
        require(e.offers.isEffective(siblingControlOffer),"fresh grant positive control denied");
        e.caps.revokeGrant(siblingGrant);
        require(!e.auth.isNodeAuthorized(DELEGATE,provider,ids[1],ResourceIds420.ACTION_PUBLISH_OFFER),"revoked sibling control grant active");
    }

    function _a8CapacityProposal(Env memory e, StorageCapacityRegistry420 capacity, bytes32 node) internal returns(bytes32) {
        StorageProofSchemeRegistry420 schemes = new StorageProofSchemeRegistry420(address(e.auth));
        bytes32 scheme = keccak256("A8 capacity scheme");
        e.caps.createGrant(keccak256("A8 capacity scheme grant"),address(this),ResourceIds420.COMPONENT_RESOURCE,StorageProofIds420.ACTION_REGISTER_PROOF_SCHEME,e.auth.scopeProofScheme(scheme),0,0,0,0,0);
        schemes.registerScheme(scheme,address(new A8CapacityVerifier420()),StorageProofIds420.PROOF_AVAILABILITY_WINDOW,keccak256("spec"),300);
        StorageCommitmentRegistry420 commitments = new StorageCommitmentRegistry420(address(e.auth),address(e.providers),address(e.nodes),address(schemes));
        StorageAgreementRegistry420 agreements = new StorageAgreementRegistry420(address(e.auth),address(e.offers),address(e.nodes),address(e.providers),address(schemes),address(commitments),address(capacity));
        capacity.bindAgreementRegistry(address(agreements));
        bytes32 terms = keccak256("A8 capacity terms");
        uint64 expiry = uint64(block.timestamp+100);
        bytes32 offer = e.offers.canonicalOfferId(node,2,100,terms,expiry);
        vm.prank(ALICE); e.offers.publishOffer(offer,node,2,100,terms,expiry);
        vm.prank(SETTLER);
        return agreements.proposeAgreement(offer,keccak256("object"),keccak256("root"),keccak256("manifest"),keccak256("class"),keccak256("repair"),scheme,10,uint64(block.timestamp+10),expiry,10,1,1,1);
    }

    function testA53StorageCapacityRejectsEveryNonStoreEvenWithGrant() public {
        Env memory e = setup();
        (bytes32 provider,) = registerRelayNode(e);
        bytes32[4] memory ids = _a53FourNodes(e,provider);
        StorageCapacityRegistry420 capacity = new StorageCapacityRegistry420(address(e.auth),address(e.nodes),address(e.providers));
        ResourceCollateralFixture420.enable(e.providers,address(capacity)); ResourceCollateralFixture420.payment(capacity,e.caps);
        for (uint256 i; i<4; ++i) {
            _a52Grant(e,provider,ids[i],StorageIds420.ACTION_CONFIGURE_STORAGE_CAPACITY,DELEGATE);
            _a52Grant(e,provider,ids[i],StorageIds420.ACTION_RESERVE_STORAGE_CAPACITY,DELEGATE);
            if (i==1) continue;
            bytes memory config = abi.encodeCall(capacity.configureCapacity,(ids[i],uint128(1000),keccak256("meta")));
            bytes memory reserve = abi.encodeCall(capacity.reserveCapacity,(ids[i],keccak256("agreement"),uint128(10),uint64(block.timestamp+100)));
            _denyCollateralIdentity(ALICE,address(capacity),config,StorageCapacityRegistry420.InvalidStoreNode.selector);
            _denyCollateralIdentity(BOB,address(capacity),config,StorageCapacityRegistry420.InvalidStoreNode.selector);
            _denyCollateralIdentity(DELEGATE,address(capacity),config,StorageCapacityRegistry420.InvalidStoreNode.selector);
            _denyCollateralIdentity(DELEGATE,address(capacity),reserve,StorageCapacityRegistry420.InvalidStoreNode.selector);
        }
        vm.prank(DELEGATE);
        capacity.configureCapacity(ids[1],1000,keccak256("meta"));
        bytes32 agreement = _a8CapacityProposal(e,capacity,ids[1]);
        vm.prank(DELEGATE);
        bytes32 reservation = capacity.reserveCapacity(ids[1],agreement,10,uint64(block.timestamp+100));
        require(capacity.availableBytes(ids[1])==990 && capacity.getReservation(reservation).nodeId==ids[1],"store reservation denied");
        bytes32 sibling = _a53Node(e,provider,ResourceIds420.SERVICE_STORE,99);
        _denyCollateralIdentity(DELEGATE,address(capacity),abi.encodeCall(capacity.configureCapacity,(sibling,uint128(1000),keccak256("meta"))),StorageCapacityRegistry420.Unauthorized.selector);
    }

    // A5.4: adversarial qualification using real capability and collateral registries.
    function _a54Grant(Env memory e, bytes32 action, bytes32 scope, uint256 serial) internal returns(bytes32 id) {
        id=keccak256(abi.encode("A5.4",action,scope,serial));
        e.caps.createGrant(id,DELEGATE,ResourceIds420.COMPONENT_RESOURCE,action,scope,0,0,0,0,0);
    }

    function testA54CrossProviderRegistrationAndOperatorAssignment() public {
        Env memory e=setup();
        (bytes32 a,)=registerRelayNode(e);
        bytes32 b=_a44Provider(e,BOB,1);
        vm.prank(BOB);
        e.providers.setState(b,ResourceProviderRegistry420.State.ACTIVE);
        bytes32 ep=keccak256("A5.4 endpoint");
        bytes32 cap=keccak256("A5.4 capacity");
        bytes32 id=e.nodes.canonicalNodeId(b,ResourceIds420.SERVICE_GATEWAY,SETTLER,ep,cap);
        bytes memory data=abi.encodeCall(e.nodes.registerNode,(id,b,ResourceIds420.SERVICE_GATEWAY,SETTLER,ep,cap));
        _denyCollateralIdentity(ALICE,address(e.nodes),data,ResourceNodeRegistry420.Unauthorized.selector);
        _denyCollateralIdentity(SETTLER,address(e.nodes),data,ResourceNodeRegistry420.Unauthorized.selector);
        _denyCollateralIdentity(ALICE,address(e.nodes),abi.encodeCall(e.nodes.setNodeRegistrationConsent,(b,id,DELEGATE)),ResourceNodeRegistry420.Unauthorized.selector);
        _a54Grant(e,ResourceIds420.ACTION_REGISTER_NODE,e.auth.scopeNode(a,id),1);
        vm.prank(BOB);
        e.nodes.setNodeRegistrationConsent(b,id,DELEGATE);
        _denyCollateralIdentity(DELEGATE,address(e.nodes),data,ResourceNodeRegistry420.Unauthorized.selector);
        bytes32 grant=_a54Grant(e,ResourceIds420.ACTION_REGISTER_NODE,e.auth.scopeNode(b,id),2);
        bytes32 forged=e.nodes.canonicalNodeId(b,ResourceIds420.SERVICE_GATEWAY,DELEGATE,ep,cap);
        _denyCollateralIdentity(DELEGATE,address(e.nodes),abi.encodeCall(e.nodes.registerNode,(id,b,ResourceIds420.SERVICE_GATEWAY,DELEGATE,ep,cap)),ResourceNodeRegistry420.InvalidNode.selector);
        _a54Grant(e,ResourceIds420.ACTION_REGISTER_NODE,e.auth.scopeNode(b,forged),3);
        _denyCollateralIdentity(DELEGATE,address(e.nodes),abi.encodeCall(e.nodes.registerNode,(forged,b,ResourceIds420.SERVICE_GATEWAY,DELEGATE,ep,cap)),ResourceNodeRegistry420.Unauthorized.selector);
        e.caps.revokeGrant(grant);
        _denyCollateralIdentity(DELEGATE,address(e.nodes),data,ResourceNodeRegistry420.Unauthorized.selector);
        require(!e.nodes.isActiveFor(id,ResourceIds420.SERVICE_GATEWAY),"denied registration active");
        _a54Grant(e,ResourceIds420.ACTION_REGISTER_NODE,e.auth.scopeNode(b,id),4);
        vm.prank(DELEGATE);
        e.nodes.registerNode(id,b,ResourceIds420.SERVICE_GATEWAY,SETTLER,ep,cap);
        ResourceNodeRegistry420.Node memory n=e.nodes.getNode(id);
        require(n.providerId==b && n.operatorAccount==SETTLER && n.serviceId==ResourceIds420.SERVICE_GATEWAY,"operator assignment corrupted");
        _a52RejectState(e,id,DELEGATE,ResourceNodeRegistry420.State.ACTIVE);
        vm.prank(SETTLER);
        e.nodes.setState(id,ResourceNodeRegistry420.State.ACTIVE);
        require(e.nodes.isActiveFor(id,ResourceIds420.SERVICE_GATEWAY),"appointed operator failed");
    }

    function testA54ForeignNodeUpdatesAndIncorrectScopeDerivations() public {
        Env memory e=setup();
        (bytes32 a,bytes32 nodeA)=registerRelayNode(e);
        bytes32 b=_a44Provider(e,BOB,1);
        vm.prank(BOB);
        e.providers.setState(b,ResourceProviderRegistry420.State.ACTIVE);
        bytes32 nodeB=_a52Node(e,b,BOB,SETTLER,54);
        _a52RejectUpdate(e,nodeB,ALICE);
        _a52RejectUpdate(e,nodeA,SETTLER);
        bytes32 action=ResourceIds420.ACTION_UPDATE_NODE;
        bytes32[5] memory wrong=[e.auth.scopeProvider(b),e.auth.scopeNode(a,nodeB),e.auth.scopeNode(b,nodeA),keccak256(abi.encodePacked("420/RESOURCE/NODE/SCOPE/V1",b,nodeB)),e.auth.scopeSession(nodeB)];
        for(uint256 i;i<wrong.length;++i){
            require(wrong[i]!=e.auth.scopeNode(b,nodeB),"scope collision");
            _a54Grant(e,action,wrong[i],i);
            _a52RejectUpdate(e,nodeB,DELEGATE);
        }
        bytes32 grant=_a54Grant(e,action,e.auth.scopeNode(b,nodeB),99);
        _a52RejectUpdate(e,nodeA,DELEGATE);
        _a52RejectState(e,nodeB,DELEGATE,ResourceNodeRegistry420.State.ACTIVE);
        vm.prank(DELEGATE);
        e.nodes.updateNode(nodeB,keccak256("valid endpoint"),keccak256("valid capacity"));
        require(e.nodes.getNode(nodeB).revision==2,"valid update failed");
        e.caps.revokeGrant(grant);
        _a52RejectUpdate(e,nodeB,DELEGATE);
    }

    function testA54InvalidServiceAndCanonicalServiceImpersonation() public {
        Env memory e=setup();
        (bytes32 a,)=registerRelayNode(e);
        bytes32 ep=keccak256("A5.4 service endpoint");
        bytes32 cap=keccak256("A5.4 service capacity");
        bytes32[4] memory services=_a53Services();
        for(uint256 i;i<services.length;++i){
            bytes32 id=e.nodes.canonicalNodeId(a,services[i],ALICE,ep,cap);
            for(uint256 j;j<services.length;++j){
                if(i==j)continue;
                _denyCollateralIdentity(ALICE,address(e.nodes),abi.encodeCall(e.nodes.registerNode,(id,a,services[j],ALICE,ep,cap)),ResourceNodeRegistry420.InvalidNode.selector);
            }
            vm.prank(ALICE);
            e.nodes.registerNode(id,a,services[i],ALICE,ep,cap);
            require(e.nodes.getNode(id).serviceId==services[i],"service changed");
        }
        bytes32[3] memory invalid=[bytes32(0),keccak256("RELAY"),bytes32(type(uint256).max)];
        for(uint256 i;i<invalid.length;++i){
            bytes32 forged=keccak256(abi.encode(keccak256("420/RESOURCE/NODE/IDENTITY/V1"),a,invalid[i],ALICE,ep,cap));
            _denyCollateralIdentity(ALICE,address(e.nodes),abi.encodeCall(e.nodes.registerNode,(forged,a,invalid[i],ALICE,ep,cap)),ResourceNodeRegistry420.InvalidNode.selector);
            _denyCollateralIdentity(ALICE,address(e.nodes),abi.encodeCall(e.nodes.canonicalNodeId,(a,invalid[i],ALICE,ep,cap)),ResourceNodeRegistry420.InvalidNode.selector);
        }
        _denyCollateralIdentity(ALICE,address(e.nodes),abi.encodeCall(e.nodes.registerNode,(keccak256("zero operator"),a,services[0],address(0),ep,cap)),ResourceNodeRegistry420.InvalidNode.selector);
    }

    function testA54StateDelegationRevocationAndInactiveProviderActivation() public {
        Env memory e=setup();
        (bytes32 a,bytes32 node)=registerRelayNode(e);
        bytes32 sibling=_a52Node(e,a,ALICE,BOB,54);
        bytes32 grant=_a54Grant(e,ResourceIds420.ACTION_SET_NODE_STATE,e.auth.scopeNode(a,node),1);
        _a52RejectState(e,node,BOB,ResourceNodeRegistry420.State.ACTIVE);
        _a52RejectState(e,sibling,DELEGATE,ResourceNodeRegistry420.State.ACTIVE);
        vm.prank(ALICE);
        e.providers.setState(a,ResourceProviderRegistry420.State.SUSPENDED);
        bytes32 snapshot=_a52Snapshot(e,node);
        bytes memory activate=abi.encodeCall(e.nodes.setState,(node,ResourceNodeRegistry420.State.ACTIVE));
        _denyCollateralIdentity(ALICE,address(e.nodes),activate,ResourceNodeRegistry420.InvalidState.selector);
        _denyCollateralIdentity(DELEGATE,address(e.nodes),activate,ResourceNodeRegistry420.InvalidState.selector);
        require(_a52Snapshot(e,node)==snapshot && !e.router.canRoute(node,ResourceIds420.SERVICE_RELAY),"inactive provider activation mutated node");
        vm.prank(ALICE);
        e.providers.setState(a,ResourceProviderRegistry420.State.ACTIVE);
        vm.prank(DELEGATE);
        e.nodes.setState(node,ResourceNodeRegistry420.State.ACTIVE);
        require(e.router.canRoute(node,ResourceIds420.SERVICE_RELAY),"authorized activation denied");
        e.caps.revokeGrant(grant);
        _a52RejectState(e,node,DELEGATE,ResourceNodeRegistry420.State.SUSPENDED);
        _a52RejectState(e,node,DELEGATE,ResourceNodeRegistry420.State.RETIRED);
        vm.prank(ALICE);
        e.nodes.setState(node,ResourceNodeRegistry420.State.SUSPENDED);
        _a52RejectState(e,node,DELEGATE,ResourceNodeRegistry420.State.ACTIVE);
        vm.prank(ALICE);
        e.nodes.setState(node,ResourceNodeRegistry420.State.RETIRED);
        _denyCollateralIdentity(ALICE,address(e.nodes),activate,ResourceNodeRegistry420.InvalidState.selector);
        require(!e.router.canRoute(node,ResourceIds420.SERVICE_RELAY),"retired node routed");
    }

    function testA6OfferCanonicalIdentityAndImmutableTerms() public {
        Env memory e=setup();
        (bytes32 provider,bytes32 node)=registerRelayNode(e);
        vm.prank(ALICE);
        e.nodes.setState(node,ResourceNodeRegistry420.State.ACTIVE);
        bytes32 terms=keccak256("A6 terms");
        uint64 expiry=uint64(block.timestamp+100);
        bytes32 id=e.offers.canonicalOfferId(node,2,100,terms,expiry);
        require(id==keccak256(abi.encode(keccak256("420/RESOURCE/OFFER/IDENTITY/V1"),provider,node,ResourceIds420.SERVICE_RELAY,uint128(2),uint128(100),terms,expiry)),"canonical identity");
        bytes memory valid=abi.encodeCall(e.offers.publishOffer,(id,node,uint128(2),uint128(100),terms,expiry));
        _denyCollateralIdentity(BOB,address(e.offers),valid,ResourceOfferRegistry420.Unauthorized.selector);
        _a52Grant(e,provider,node,ResourceIds420.ACTION_SUBMIT_RECEIPT,DELEGATE);
        _denyCollateralIdentity(DELEGATE,address(e.offers),valid,ResourceOfferRegistry420.Unauthorized.selector);
        _denyCollateralIdentity(ALICE,address(e.offers),abi.encodeCall(e.offers.publishOffer,(keccak256("arbitrary"),node,uint128(2),uint128(100),terms,expiry)),ResourceOfferRegistry420.InvalidOffer.selector);
        vm.prank(ALICE);
        e.offers.publishOffer(id,node,2,100,terms,expiry);
        _denyCollateralIdentity(ALICE,address(e.offers),valid,ResourceOfferRegistry420.OfferExists.selector);
        _denyCollateralIdentity(ALICE,address(e.offers),abi.encodeCall(e.offers.publishOffer,(id,node,uint128(3),uint128(100),terms,expiry)),ResourceOfferRegistry420.InvalidOffer.selector);
        _denyCollateralIdentity(ALICE,address(e.offers),abi.encodeCall(e.offers.publishOffer,(id,node,uint128(2),uint128(101),terms,expiry)),ResourceOfferRegistry420.InvalidOffer.selector);
        _denyCollateralIdentity(ALICE,address(e.offers),abi.encodeCall(e.offers.publishOffer,(id,node,uint128(2),uint128(100),keccak256("substituted"),expiry)),ResourceOfferRegistry420.InvalidOffer.selector);
        _denyCollateralIdentity(ALICE,address(e.offers),abi.encodeCall(e.offers.publishOffer,(id,node,uint128(2),uint128(100),terms,expiry+1)),ResourceOfferRegistry420.InvalidOffer.selector);
        ResourceOfferRegistry420.Offer memory o=e.offers.getOffer(id);
        require(o.nodeId==node && o.serviceId==ResourceIds420.SERVICE_RELAY && o.unitPrice420==2 && o.maxUnits==100 && o.termsHash==terms && o.validUntil==expiry,"offer mutated");
        vm.prank(BOB);
        bytes32 session=e.sessions.openCanonicalSession(id,100,expiry,1); ResourceCollateralFixture420.fundPayment(e.sessions,session);
        require(e.sessions.getSession(session).maxSpend420==200,"price substitution");
        vm.warp(expiry);
        require(!e.offers.isEffective(id) && !e.router.canOpen(id),"expired offer effective");
        _denyCollateralIdentity(BOB,address(e.sessions),abi.encodeCall(e.sessions.openCanonicalSession,(id,uint128(1),expiry+1,uint256(2))),ResourceSessionRegistry420.InvalidSession.selector);
    }

    function testA6InactiveProviderNodeAndPolicyPreventNewExposure() public {
        Env memory e=setup();
        (bytes32 provider,bytes32 node,bytes32 offer)=activateRelay(e);
        bytes32 terms=keccak256("A6 new terms");
        uint64 expiry=uint64(block.timestamp+100);
        bytes32 newId=e.offers.canonicalOfferId(node,2,100,terms,expiry);
        bytes memory publish=abi.encodeCall(e.offers.publishOffer,(newId,node,uint128(2),uint128(100),terms,expiry));
        bytes memory open=abi.encodeCall(e.sessions.openCanonicalSession,(offer,uint128(10),expiry,uint256(2)));
        vm.prank(ALICE);
        e.providers.setState(provider,ResourceProviderRegistry420.State.SUSPENDED);
        _denyCollateralIdentity(ALICE,address(e.offers),publish,ResourceOfferRegistry420.InvalidOffer.selector);
        _denyCollateralIdentity(BOB,address(e.sessions),open,ResourceSessionRegistry420.InvalidSession.selector);
        vm.prank(ALICE);
        e.providers.setState(provider,ResourceProviderRegistry420.State.ACTIVE);
        vm.prank(ALICE);
        e.nodes.setState(node,ResourceNodeRegistry420.State.SUSPENDED);
        _denyCollateralIdentity(ALICE,address(e.offers),publish,ResourceOfferRegistry420.InvalidOffer.selector);
        _denyCollateralIdentity(BOB,address(e.sessions),open,ResourceSessionRegistry420.InvalidSession.selector);
        vm.prank(ALICE);
        e.nodes.setState(node,ResourceNodeRegistry420.State.ACTIVE);
        e.policy.setPolicy(ResourceIds420.SERVICE_RELAY,keccak256("lower limit"),3600,99,true);
        require(!e.offers.isEffective(offer),"stale offer exceeds policy");
        _denyCollateralIdentity(ALICE,address(e.offers),publish,ResourceOfferRegistry420.InvalidOffer.selector);
        _denyCollateralIdentity(BOB,address(e.sessions),open,ResourceSessionRegistry420.InvalidSession.selector);
    }

    // A7.1: exercise actual session creation and real collateral reservations.
    function _a71Open(Env memory e, ResourceSessionRegistry420 registry, address consumer, bytes32 offer, uint256 nonce) internal returns(bytes32 id) {
        bytes32 expected=keccak256(abi.encode("420/RESOURCE/SESSION/V1",block.chainid,address(registry),consumer,offer,nonce));
        require(registry.canonicalSessionId(consumer,offer,nonce)==expected,"session ABI derivation");
        vm.prank(consumer);
        id=registry.openCanonicalSession(offer,10,uint64(block.timestamp+90),nonce); ResourceCollateralFixture420.fundPayment(registry,id);
        require(id==expected,"returned session identity");
        ResourceSessionRegistry420.Session memory session=registry.getSession(id);
        require(session.exists && session.consumer==consumer && session.offerId==offer && session.maxUnits==10 && session.maxSpend420==20 && session.state==ResourceSessionRegistry420.State.OPEN,"session binding");
        require(registry.collateralReservation(id)!=0 && registry.isOpen(id),"missing exposure");
        require(e.offers.isEffective(offer),"offer inactive");
    }

    function testA71ConsumerOfferNonceAndPreemption() public {
        Env memory e=setup();
        (,bytes32 node,bytes32 offer)=activateRelay(e);
        bytes32 target=e.sessions.canonicalSessionId(BOB,offer,7);
        uint64 expiry=uint64(block.timestamp+90);
        _denyCollateralIdentity(DELEGATE,address(e.sessions),abi.encodeCall(e.sessions.openSession,(target,offer,uint128(10),expiry)),ResourceSessionRegistry420.InvalidSession.selector);
        _denyCollateralIdentity(BOB,address(e.sessions),abi.encodeCall(e.sessions.openSession,(keccak256("arbitrary"),offer,uint128(10),expiry)),ResourceSessionRegistry420.InvalidSession.selector);
        require(e.sessions.collateralReservation(target)==0 && !e.sessions.isOpen(target),"legacy preemption");
        bytes32 attacker=_a71Open(e,e.sessions,DELEGATE,offer,7);
        require(attacker!=target && !e.sessions.isOpen(target),"foreign nonce preemption");
        bytes32 first=_a71Open(e,e.sessions,BOB,offer,7);
        require(first==target,"consumer target changed");
        bytes32 reservation=e.sessions.collateralReservation(first);
        _denyCollateralIdentity(BOB,address(e.sessions),abi.encodeCall(e.sessions.openCanonicalSession,(offer,uint128(11),expiry,uint256(7))),ResourceSessionRegistry420.SessionExists.selector);
        require(e.sessions.getSession(first).maxUnits==10 && e.sessions.collateralReservation(first)==reservation,"duplicate changed exposure");
        bytes32 otherNonce=_a71Open(e,e.sessions,BOB,offer,8);
        bytes32 terms=keccak256("A7.1 second offer");
        bytes32 otherOffer=e.offers.canonicalOfferId(node,2,1000,terms,expiry);
        vm.prank(ALICE);
        e.offers.publishOffer(otherOffer,node,2,1000,terms,expiry);
        bytes32 second=_a71Open(e,e.sessions,BOB,otherOffer,7);
        require(second!=first && second!=attacker && second!=otherNonce && otherNonce!=first,"offer or nonce collision");
        vm.prank(BOB);
        e.sessions.cancelSession(first);
        _denyCollateralIdentity(BOB,address(e.sessions),abi.encodeCall(e.sessions.openCanonicalSession,(offer,uint128(10),expiry,uint256(7))),ResourceSessionRegistry420.SessionExists.selector);
    }

    function testA71ChainAndRegistryDeploymentIsolation() public {
        // Set explicit chain IDs before funding either chain; avoid optimizer caching CHAINID.
        vm.chainId(42001);
        Env memory e=setup();
        (,,bytes32 offer)=activateRelay(e);
        bytes32 first=_a71Open(e,e.sessions,BOB,offer,7);
        vm.chainId(42002);
        bytes32 otherChain=e.sessions.canonicalSessionId(BOB,offer,7);
        require(otherChain!=first,"chain replay");
        // Changing the chain ID in place invalidates the original chain-bound collateral.
        // A real second chain must establish its own collateral and provider state.
        require(!e.offers.isEffective(offer),"foreign chain collateral accepted");
        _denyCollateralIdentity(BOB,address(e.sessions),abi.encodeCall(e.sessions.openCanonicalSession,(offer,uint128(10),uint64(block.timestamp+90),uint256(7))),ResourceSessionRegistry420.InvalidSession.selector);
        require(e.sessions.collateralReservation(otherChain)==0,"foreign chain exposure");
        Env memory foreign=setup();
        (,,bytes32 foreignOffer)=activateRelay(foreign);
        require(foreignOffer==offer,"offer fixture identity drift");
        _a71Open(foreign,foreign.sessions,BOB,foreignOffer,7);
        vm.chainId(42001);
        require(e.sessions.canonicalSessionId(BOB,offer,7)==first,"chain restoration");
        ResourceSessionRegistry420 secondRegistry=new ResourceSessionRegistry420(address(e.offers),address(e.auth));
        ResourceCollateralFixture420.enable(e.providers,address(secondRegistry)); ResourceCollateralFixture420.payment(secondRegistry,e.caps);
        bytes32 otherRegistry=_a71Open(e,secondRegistry,BOB,offer,7);
        require(otherRegistry!=first && otherRegistry!=otherChain,"registry replay");
        require(e.sessions.collateralReservation(otherRegistry)==0 && secondRegistry.collateralReservation(first)==0,"registry state alias");
        require(e.sessions.collateralReservation(first)!=secondRegistry.collateralReservation(otherRegistry),"reservation alias");
    }

    function testA71RejectExpiredOfferAndUnitBoundsWithoutExposure() public {
        Env memory e=setup();
        (,,bytes32 offer)=activateRelay(e);
        bytes32 target=e.sessions.canonicalSessionId(BOB,offer,7);
        uint64 expiry=uint64(block.timestamp+90);
        _denyCollateralIdentity(BOB,address(e.sessions),abi.encodeCall(e.sessions.openCanonicalSession,(offer,uint128(1001),expiry,uint256(7))),ResourceSessionRegistry420.InvalidSession.selector);
        _denyCollateralIdentity(BOB,address(e.sessions),abi.encodeCall(e.sessions.openCanonicalSession,(offer,uint128(0),expiry,uint256(7))),ResourceSessionRegistry420.InvalidSession.selector);
        require(!e.sessions.isOpen(target) && e.sessions.collateralReservation(target)==0,"invalid units reserved");
        vm.prank(BOB);
        bytes32 accepted=e.sessions.openCanonicalSession(offer,1000,expiry,7); ResourceCollateralFixture420.fundPayment(e.sessions,accepted);
        require(accepted==target && e.sessions.getSession(accepted).maxSpend420==2000,"exact offer maximum denied");
        vm.warp(e.offers.getOffer(offer).validUntil);
        bytes32 expired=e.sessions.canonicalSessionId(BOB,offer,8);
        _denyCollateralIdentity(BOB,address(e.sessions),abi.encodeCall(e.sessions.openCanonicalSession,(offer,uint128(1),uint64(block.timestamp+90),uint256(8))),ResourceSessionRegistry420.InvalidSession.selector);
        require(!e.sessions.isOpen(expired) && e.sessions.collateralReservation(expired)==0,"expired offer reserved");
    }

    // A7.3: snapshot complete session terms, reservation and provider exposure
    // before each rejected transition. All calls use the actual capability registry.
    function _a73Snapshot(Env memory e, bytes32 provider, bytes32 session) internal view returns(bytes32) {
        ResourceProviderCollateral420 c=ResourceProviderCollateral420(address(e.providers.collateral()));
        bytes32 pos=c.positionId(provider);
        bytes32 key=e.sessions.collateralReservation(session);
        (bytes32 p,address controller,uint256 exposure,uint32 revision,bool released)=c.reservations(key);
        return keccak256(abi.encode(e.sessions.getSession(session),key,e.sessions.collateralReleased(session),
            p,controller,exposure,revision,released,c.outstandingExposure(pos),c.outstandingReservations(pos),
            c.withdrawnAmount(pos),c.slashedAmount(pos),c.outstandingPenaltyHolds(pos),c.getPosition(pos)));
    }

    function _a73Denied(Env memory e,bytes32 provider,bytes32 session,address actor,bytes memory data,bytes4 errorSelector) internal {
        bytes32 beforeState=_a73Snapshot(e,provider,session);
        _denyCollateralIdentity(actor,address(e.sessions),data,errorSelector);
        require(_a73Snapshot(e,provider,session)==beforeState,"failed lifecycle changed session or collateral");
    }

    function _a73Grant(Env memory e,bytes32 session,uint256 serial,uint256 limit,uint256 period,uint64 seconds_,uint64 from,uint64 until) internal returns(bytes32 id) {
        id=keccak256(abi.encode("A7.3 settlement",session,serial));
        e.caps.createGrant(id,SETTLER,ResourceIds420.COMPONENT_RESOURCE,ResourceIds420.ACTION_SETTLE,
            e.auth.scopeSession(session),limit,period,seconds_,from,until);
    }

    function _a73Terminal(Env memory e,bytes32 provider,bytes32 offer,bytes32 session,uint256 nonce) internal {
        _a73Denied(e,provider,session,BOB,abi.encodeCall(e.sessions.closeSession,(session)),ResourceSessionRegistry420.InvalidState.selector);
        _a73Denied(e,provider,session,BOB,abi.encodeCall(e.sessions.cancelSession,(session)),ResourceSessionRegistry420.InvalidState.selector);
        _a73Denied(e,provider,session,SETTLER,abi.encodeCall(e.sessions.markSettled,(session,uint256(1))),ResourceSessionRegistry420.InvalidState.selector);
        _a73Denied(e,provider,session,BOB,abi.encodeCall(e.sessions.openCanonicalSession,(offer,uint128(10),uint64(block.timestamp+90),nonce)),ResourceSessionRegistry420.SessionExists.selector);
        _a73Denied(e,provider,session,BOB,abi.encodeCall(e.sessions.openSession,(session,offer,uint128(10),uint64(block.timestamp+90))),ResourceSessionRegistry420.InvalidSession.selector);
        require(!e.sessions.isOpen(session),"terminal session open");
    }

    function testA73ConsumerLifecycleAndReceiptAuthorityIsolation() public {
        Env memory e=setup();
        (bytes32 provider,bytes32 node,bytes32 offer)=activateRelay(e);
        bytes32 session=_a71Open(e,e.sessions,BOB,offer,71);
        _a52Grant(e,provider,node,ResourceIds420.ACTION_SUBMIT_RECEIPT,DELEGATE);
        _a73Grant(e,session,1,20,0,0,0,0);
        bytes32 usage=keccak256("A7.3 usage");
        bytes32 receipt=e.receipts.canonicalReceiptId(session,1,usage);
        vm.prank(DELEGATE);
        e.receipts.submitReceipt(receipt,session,1,usage);
        require(e.receipts.lastUnits(session)==1,"receipt grant not exercised");
        address[3] memory actors=[ALICE,DELEGATE,SETTLER];
        for(uint256 i;i<actors.length;++i) {
            _a73Denied(e,provider,session,actors[i],abi.encodeCall(e.sessions.closeSession,(session)),ResourceSessionRegistry420.Unauthorized.selector);
            _a73Denied(e,provider,session,actors[i],abi.encodeCall(e.sessions.cancelSession,(session)),ResourceSessionRegistry420.Unauthorized.selector);
            _a73Denied(e,provider,session,actors[i],abi.encodeCall(e.sessions.openSession,(session,offer,uint128(10),uint64(block.timestamp+90))),ResourceSessionRegistry420.InvalidSession.selector);
        }
        _a73Denied(e,provider,session,SETTLER,abi.encodeCall(e.sessions.markSettled,(session,uint256(20))),ResourceSessionRegistry420.InvalidState.selector);
        vm.prank(BOB);
        e.sessions.cancelSession(session);
        require(e.sessions.getSession(session).state==ResourceSessionRegistry420.State.CANCELLED,"consumer cancellation");
        _a73Terminal(e,provider,offer,session,71);
        _a73Denied(e,provider,session,SETTLER,abi.encodeCall(e.sessions.releaseDischargedSession,(session)),ResourceSessionRegistry420.Unauthorized.selector);
        require(!e.sessions.collateralReleased(session),"cancel marker released exposure");
        bytes32 next=e.receipts.canonicalReceiptId(session,2,usage);
        _denyCollateralIdentity(DELEGATE,address(e.receipts),abi.encodeCall(e.receipts.submitReceipt,(next,session,uint128(2),usage)),ResourceReceiptRegistry420.InvalidReceipt.selector);
        require(e.receipts.lastUnits(session)==1,"terminal receipt mutated usage");
    }

    function testA73SettlementExactScopeSpendAndTerminalReplay() public {
        Env memory e=setup();
        (bytes32 provider,bytes32 node,bytes32 offer)=activateRelay(e);
        bytes32 session=_a71Open(e,e.sessions,BOB,offer,72);
        bytes32 sibling=_a71Open(e,e.sessions,BOB,offer,73);
        _ack(e,session,10);
        _a52Grant(e,provider,node,ResourceIds420.ACTION_SUBMIT_RECEIPT,DELEGATE);
        vm.prank(BOB);
        e.sessions.closeSession(session);
        vm.prank(BOB);
        e.sessions.closeSession(sibling);
        require(e.sessions.getSession(session).state==ResourceSessionRegistry420.State.CLOSED,"consumer close");
        bytes memory settle=abi.encodeCall(e.sessions.markSettled,(session,uint256(20)));
        _a73Denied(e,provider,session,BOB,settle,ResourceSessionRegistry420.Unauthorized.selector);
        _a73Denied(e,provider,session,ALICE,settle,ResourceSessionRegistry420.Unauthorized.selector);
        _a73Denied(e,provider,session,DELEGATE,settle,ResourceSessionRegistry420.Unauthorized.selector);
        _a73Grant(e,sibling,1,20,0,0,0,0);
        _a73Denied(e,provider,session,SETTLER,settle,ResourceSessionRegistry420.Unauthorized.selector);
        _a73Grant(e,session,2,19,0,0,0,0);
        _a73Denied(e,provider,session,SETTLER,settle,ResourceSessionRegistry420.Unauthorized.selector);
        _a73Grant(e,session,3,20,100,60,0,0);
        _a73Denied(e,provider,session,SETTLER,settle,ResourceSessionRegistry420.Unauthorized.selector);
        bytes32 revoked=_a73Grant(e,session,4,20,0,0,0,0);
        e.caps.revokeGrant(revoked);
        _a73Denied(e,provider,session,SETTLER,settle,ResourceSessionRegistry420.Unauthorized.selector);
        _a73Grant(e,session,5,20,0,0,uint64(block.timestamp+10),0);
        _a73Denied(e,provider,session,SETTLER,settle,ResourceSessionRegistry420.Unauthorized.selector);
        _a73Grant(e,session,6,20,0,0,0,uint64(block.timestamp+10));
        vm.warp(block.timestamp+11);
        _a73Denied(e,provider,session,SETTLER,settle,ResourceSessionRegistry420.Unauthorized.selector);
        _a73Grant(e,session,7,100,0,0,0,0);
        _a73Denied(e,provider,session,SETTLER,abi.encodeCall(e.sessions.markSettled,(session,uint256(21))),ResourceSessionRegistry420.InvalidState.selector);
        bytes32 siblingBefore=_a73Snapshot(e,provider,sibling);
        ResourcePaymentSettlement420(e.sessions.economicSettlementController()).discharge(session);
        vm.prank(SETTLER); e.sessions.markSettled(session,20);
        require(e.sessions.getSession(session).state==ResourceSessionRegistry420.State.SETTLED,"exact cap settlement");
        require(_a73Snapshot(e,provider,sibling)==siblingBefore,"settlement affected sibling");
        _a73Terminal(e,provider,offer,session,72);
        _a73Denied(e,provider,session,SETTLER,abi.encodeCall(e.sessions.releaseDischargedSession,(session)),ResourceSessionRegistry420.Unauthorized.selector);
        require(!e.sessions.collateralReleased(session),"settlement marker released exposure");
    }

    // A7.4: independently derive receipt identity, verify immutable record
    // and check both usage accounting and collateral/session atomicity.
    function _a74Submit(Env memory e,address actor,bytes32 session,uint128 units,bytes32 usage) internal returns(bytes32 id) {
        id=keccak256(abi.encode("420/RESOURCE/RECEIPT/V1",block.chainid,address(e.receipts),session,units,usage));
        require(e.receipts.canonicalReceiptId(session,units,usage)==id,"receipt derivation");
        vm.prank(actor);
        e.receipts.submitReceipt(id,session,units,usage);
        ResourceReceiptRegistry420.Receipt memory r=e.receipts.getReceipt(id);
        require(r.exists && r.sessionId==session && r.nodeId==e.offers.getOffer(e.sessions.getSession(session).offerId).nodeId
            && r.cumulativeUnits==units && r.usageHash==usage && r.observedAt==block.timestamp
            && e.receipts.lastUnits(session)==units,"receipt record mismatch");
    }

    function _a74Denied(Env memory e,bytes32 provider,bytes32 session,address actor,bytes32 id,uint128 units,bytes32 usage,bytes4 err) internal {
        bytes32 beforeState=_a73Snapshot(e,provider,session);
        uint128 beforeUnits=e.receipts.lastUnits(session);
        (bool existed,bytes memory beforeReceipt)=address(e.receipts).staticcall(abi.encodeCall(e.receipts.getReceipt,(id)));
        _denyCollateralIdentity(actor,address(e.receipts),abi.encodeCall(e.receipts.submitReceipt,(id,session,units,usage)),err);
        (bool exists,bytes memory afterReceipt)=address(e.receipts).staticcall(abi.encodeCall(e.receipts.getReceipt,(id)));
        require(existed==exists && keccak256(beforeReceipt)==keccak256(afterReceipt),"denial changed receipt");
        require(e.receipts.lastUnits(session)==beforeUnits && _a73Snapshot(e,provider,session)==beforeState,"denial changed session, usage or collateral");
    }

    function _a74RejectCanonical(Env memory e,bytes32 provider,bytes32 session,address actor,uint128 units,bytes32 usage,bytes4 err) internal {
        _a74Denied(e,provider,session,actor,e.receipts.canonicalReceiptId(session,units,usage),units,usage,err);
    }

    function _a74Offer(Env memory e,bytes32 node,address owner,address operator) internal returns(bytes32 offer) {
        vm.prank(operator);
        e.nodes.setState(node,ResourceNodeRegistry420.State.ACTIVE);
        uint64 expiry=uint64(block.timestamp+1000);
        bytes32 terms=keccak256("A7.4 terms");
        offer=e.offers.canonicalOfferId(node,2,100,terms,expiry);
        vm.prank(owner);
        e.offers.publishOffer(offer,node,2,100,terms,expiry);
    }

    function testA74ReceiptForgeryReplayAndMonotonicBounds() public {
        Env memory e=setup();
        (bytes32 provider,,bytes32 offer)=activateRelay(e);
        bytes32 a=_a71Open(e,e.sessions,BOB,offer,741);
        bytes32 b=_a71Open(e,e.sessions,BOB,offer,742);
        bytes32 usage=keccak256("A7.4 usage");
        bytes4 invalid=ResourceReceiptRegistry420.InvalidReceipt.selector;
        bytes32 accepted=_a74Submit(e,ALICE,a,2,usage);
        _a74Denied(e,provider,a,ALICE,accepted,2,usage,ResourceReceiptRegistry420.ReceiptExists.selector);
        _a74Denied(e,provider,b,ALICE,accepted,2,usage,invalid);
        _a74Denied(e,provider,a,ALICE,keccak256("forged"),3,usage,invalid);
        _a74Denied(e,provider,a,ALICE,e.receipts.canonicalReceiptId(a,3,usage),4,usage,invalid);
        _a74Denied(e,provider,a,ALICE,e.receipts.canonicalReceiptId(a,3,usage),3,keccak256("substitution"),invalid);
        _a74RejectCanonical(e,provider,a,ALICE,0,usage,invalid);
        _a74RejectCanonical(e,provider,a,ALICE,3,0,invalid);
        _a74RejectCanonical(e,provider,a,ALICE,1,usage,invalid);
        _a74RejectCanonical(e,provider,a,ALICE,2,keccak256("equal"),invalid);
        _a74RejectCanonical(e,provider,a,ALICE,11,usage,invalid);
        _a74Submit(e,ALICE,a,10,usage);
        require(e.receipts.lastUnits(b)==0,"cross-session usage changed");
        _a74Submit(e,ALICE,b,1,usage);
        vm.warp(block.timestamp+91);
        _a74RejectCanonical(e,provider,b,ALICE,2,usage,invalid);
        require(e.receipts.getReceipt(accepted).cumulativeUnits==2,"historical receipt rewritten");
    }

    function testA74ReceiptExactNodeAndProviderDelegation() public {
        Env memory e=setup();
        (bytes32 provider,bytes32 node,bytes32 offer)=activateRelay(e);
        bytes32 siblingNode=_a52Node(e,provider,ALICE,BOB,741);
        bytes32 siblingOffer=_a74Offer(e,siblingNode,ALICE,BOB);
        bytes32 foreignProvider=_a44Provider(e,SETTLER,1);
        vm.prank(SETTLER);
        e.providers.setState(foreignProvider,ResourceProviderRegistry420.State.ACTIVE);
        bytes32 foreignNode=_a52Node(e,foreignProvider,SETTLER,SETTLER,742);
        bytes32 foreignOffer=_a74Offer(e,foreignNode,SETTLER,SETTLER);
        bytes32 a=_a71Open(e,e.sessions,DELEGATE,offer,1);
        bytes32 b=_a71Open(e,e.sessions,DELEGATE,siblingOffer,1);
        bytes32 c=_a71Open(e,e.sessions,DELEGATE,foreignOffer,1);
        bytes32 usage=keccak256("A7.4 scoped receipt");
        bytes4 denied=ResourceReceiptRegistry420.Unauthorized.selector;
        _a74RejectCanonical(e,provider,a,BOB,1,usage,denied);
        _a74RejectCanonical(e,provider,b,ALICE,1,usage,denied);
        _a74RejectCanonical(e,provider,a,SETTLER,1,usage,denied);
        _a74RejectCanonical(e,foreignProvider,c,ALICE,1,usage,denied);
        _a74RejectCanonical(e,provider,a,DELEGATE,1,usage,denied);
        bytes32 grant=_a52Grant(e,provider,node,ResourceIds420.ACTION_SUBMIT_RECEIPT,DELEGATE);
        _a74RejectCanonical(e,provider,b,DELEGATE,1,usage,denied);
        _a74RejectCanonical(e,foreignProvider,c,DELEGATE,1,usage,denied);
        _a74Submit(e,DELEGATE,a,1,usage);
        e.caps.revokeGrant(grant);
        _a74RejectCanonical(e,provider,a,DELEGATE,2,usage,denied);
        _a74Submit(e,ALICE,a,2,usage);
        _a74Submit(e,BOB,b,1,usage);
        _a74Submit(e,SETTLER,c,1,usage);
    }

    function testA74SuspensionPreservesBoundedExistingReceiptObligations() public {
        Env memory e=setup();
        (bytes32 provider,bytes32 node,bytes32 offer)=activateRelay(e);
        bytes32 session=_a71Open(e,e.sessions,BOB,offer,741);
        bytes32 grant=_a52Grant(e,provider,node,ResourceIds420.ACTION_SUBMIT_RECEIPT,DELEGATE);
        bytes32 usage=keccak256("A7.4 existing obligation");
        _a74Submit(e,ALICE,session,1,usage);
        bytes32 beforeState=_a73Snapshot(e,provider,session);
        vm.prank(ALICE);
        e.providers.setState(provider,ResourceProviderRegistry420.State.SUSPENDED);
        require(!e.router.canRoute(node,ResourceIds420.SERVICE_RELAY) && !e.offers.isEffective(offer),"suspended provider admitted");
        bytes memory open=abi.encodeCall(e.sessions.openCanonicalSession,(offer,uint128(10),uint64(block.timestamp+90),uint256(742)));
        _denyCollateralIdentity(BOB,address(e.sessions),open,ResourceSessionRegistry420.InvalidSession.selector);
        _a74RejectCanonical(e,provider,session,BOB,2,usage,ResourceReceiptRegistry420.Unauthorized.selector);
        _a74Submit(e,DELEGATE,session,2,usage);
        vm.prank(ALICE);
        e.providers.setState(provider,ResourceProviderRegistry420.State.ACTIVE);
        vm.prank(ALICE);
        e.nodes.setState(node,ResourceNodeRegistry420.State.SUSPENDED);
        require(!e.router.canRoute(node,ResourceIds420.SERVICE_RELAY) && !e.offers.isEffective(offer),"suspended node admitted");
        _denyCollateralIdentity(BOB,address(e.sessions),open,ResourceSessionRegistry420.InvalidSession.selector);
        e.caps.revokeGrant(grant);
        _a74RejectCanonical(e,provider,session,DELEGATE,3,usage,ResourceReceiptRegistry420.Unauthorized.selector);
        _a74RejectCanonical(e,provider,session,ALICE,11,usage,ResourceReceiptRegistry420.InvalidReceipt.selector);
        _a74Submit(e,ALICE,session,10,usage);
        require(_a73Snapshot(e,provider,session)==beforeState,"suspension/receipt changed existing obligation");
        vm.prank(BOB);
        e.sessions.closeSession(session);
        _a74RejectCanonical(e,provider,session,ALICE,10,keccak256("late"),ResourceReceiptRegistry420.InvalidReceipt.selector);
        require(!e.sessions.collateralReleased(session),"suspension discharged collateral");
    }

    // A7.5: the test harness stands in for the future governance-bound
    // economic controller ONLY to exercise the release boundary. No payment
    // or discharge verification implementation is introduced here.
    function _a75RejectRelease(Env memory e,bytes32 provider,bytes32 session,address actor) internal {
        _a73Denied(e,provider,session,actor,abi.encodeCall(e.sessions.releaseDischargedSession,(session)),ResourceSessionRegistry420.Unauthorized.selector);
        ResourceProviderCollateral420 c=ResourceProviderCollateral420(address(e.providers.collateral()));
        bytes32 key=e.sessions.collateralReservation(session);
        _denyCollateralIdentity(actor,address(c),abi.encodeCall(c.releaseExposure,(key)),ResourceProviderCollateral420.Unauthorized.selector);
    }

    function testA75MarkerDoesNotPayOrReleaseCollateral() public {
        Env memory e=setup();
        (bytes32 provider,bytes32 node,bytes32 offer)=activateRelay(e);
        bytes32 a=_a71Open(e,e.sessions,BOB,offer,751);
        bytes32 b=_a71Open(e,e.sessions,BOB,offer,752);
        ResourceProviderCollateral420 c=ResourceProviderCollateral420(address(e.providers.collateral()));
        bytes32 pos=c.positionId(provider);
        _a74Submit(e,ALICE,a,4,keccak256("A7.5 usage"));
        vm.prank(BOB); e.sessions.acknowledgeUsage(a,4,keccak256("A7.5 usage"));
        _a52Grant(e,provider,node,ResourceIds420.ACTION_SUBMIT_RECEIPT,DELEGATE);
        _a73Grant(e,a,1,20,0,0,0,0);
        vm.prank(BOB);
        e.sessions.closeSession(a);
        vm.prank(BOB);
        e.sessions.cancelSession(b);
        bytes32 beforePosition=keccak256(abi.encode(c.getPosition(pos)));
        uint256 vaultBalance=address(c.vault()).balance;
        uint256 consumerBalance=BOB.balance;
        uint256 providerBalance=ALICE.balance;
        uint256 settlerBalance=SETTLER.balance;
        address[4] memory actors=[ALICE,BOB,DELEGATE,address(this)];
        for(uint256 i;i<actors.length;++i) {
            _a73Denied(e,provider,a,actors[i],abi.encodeCall(e.sessions.markSettled,(a,uint256(8))),ResourceSessionRegistry420.Unauthorized.selector);
        }
        _a73Denied(e,provider,a,SETTLER,abi.encodeCall(e.sessions.markSettled,(a,uint256(21))),ResourceSessionRegistry420.InvalidState.selector);
        _a73Denied(e,provider,a,SETTLER,abi.encodeCall(e.sessions.markSettled,(a,uint256(8))),ResourceSessionRegistry420.InvalidState.selector);
        require(e.sessions.getSession(a).state==ResourceSessionRegistry420.State.CLOSED,"unpaid marker accepted");
        require(c.outstandingExposure(pos)==40 && c.outstandingReservations(pos)==2,"marker/cancel discharged exposure");
        require(!e.sessions.collateralReleased(a) && !e.sessions.collateralReleased(b),"marker/cancel released collateral");
        require(keccak256(abi.encode(c.getPosition(pos)))==beforePosition && c.custodyInvariant(),"marker changed custody");
        require(address(c.vault()).balance==vaultBalance && BOB.balance==consumerBalance && ALICE.balance==providerBalance && SETTLER.balance==settlerBalance,"marker moved native funds");
        require(e.receipts.lastUnits(a)==4,"marker changed usage");
        _a75RejectRelease(e,provider,a,SETTLER);
        _a75RejectRelease(e,provider,b,BOB);
        _a75RejectRelease(e,provider,a,address(this));
        _a73Terminal(e,provider,offer,a,751);
        _a73Terminal(e,provider,offer,b,752);
    }

    function testA75DischargeBindingAndExactReservationIsolation() public {
        Env memory e=setup();
        (bytes32 provider,,bytes32 offer)=activateRelay(e);
        bytes32 a=_a71Open(e,e.sessions,BOB,offer,753);
        bytes32 b=_a71Open(e,e.sessions,BOB,offer,754);
        bytes32 cSession=_a71Open(e,e.sessions,BOB,offer,755);
        _ack(e,a,10);
        ResourceProviderCollateral420 c=ResourceProviderCollateral420(address(e.providers.collateral()));
        bytes32 pos=c.positionId(provider);
        address controller=e.sessions.economicSettlementController();
        address sibling=address(new A75DischargeBoundaryHarness420());
        _denyCollateralIdentity(ALICE,address(e.sessions),abi.encodeCall(e.sessions.bindEconomicSettlementController,(controller)),ResourceSessionRegistry420.Unauthorized.selector);
        _denyCollateralIdentity(address(this),address(e.sessions),abi.encodeCall(e.sessions.bindEconomicSettlementController,(BOB)),ResourceSessionRegistry420.Unauthorized.selector);
        require(e.sessions.economicSettlementController()==controller && e.sessions.economicSettlementCodeHash()==controller.codehash,"denied binding mutated state");
        require(e.sessions.economicSettlementController()==controller && e.sessions.economicSettlementCodeHash()==controller.codehash,"binding mismatch");
        _denyCollateralIdentity(address(this),address(e.sessions),abi.encodeCall(e.sessions.bindEconomicSettlementController,(sibling)),ResourceSessionRegistry420.Unauthorized.selector);
        require(e.sessions.economicSettlementController()==controller,"controller replaced");
        _a75RejectRelease(e,provider,a,controller);
        vm.prank(BOB);
        e.sessions.closeSession(a);
        _a75RejectRelease(e,provider,a,controller);
        vm.prank(BOB);
        e.sessions.cancelSession(b);
        _a73Grant(e,a,1,20,0,0,0,0);
        ResourcePaymentSettlement420(e.sessions.economicSettlementController()).discharge(a);
        vm.prank(SETTLER); e.sessions.markSettled(a,20);
        address[5] memory actors=[ALICE,BOB,SETTLER,address(this),sibling];
        for(uint256 i;i<actors.length;++i) {
            _a75RejectRelease(e,provider,a,actors[i]);
            _a75RejectRelease(e,provider,b,actors[i]);
        }
        bytes memory original=controller.code;
        vm.etch(controller,hex"60006000fd");
        _a75RejectRelease(e,provider,a,controller);
        vm.etch(controller,original);
        require(controller.codehash==e.sessions.economicSettlementCodeHash(),"restored controller hash");
        bytes32 beforePosition=keccak256(abi.encode(c.getPosition(pos)));
        uint256 vaultBalance=address(c.vault()).balance;
        // Exercise only the trusted caller boundary, not economic proof.
        ResourcePaymentSettlement420(controller).releaseCollateral(a);
        require(e.sessions.collateralReleased(a) && !e.sessions.collateralReleased(b) && !e.sessions.collateralReleased(cSession),"foreign reservation released");
        require(c.outstandingExposure(pos)==40 && c.outstandingReservations(pos)==2,"wrong reservation decrement");
        _a75RejectRelease(e,provider,a,controller);
        ResourcePaymentSettlement420(controller).discharge(b);
        ResourcePaymentSettlement420(controller).releaseCollateral(b);
        require(e.sessions.collateralReleased(b) && !e.sessions.collateralReleased(cSession),"cancel release isolation");
        require(c.outstandingExposure(pos)==20 && c.outstandingReservations(pos)==1,"wrong remaining exposure");
        require(keccak256(abi.encode(c.getPosition(pos)))==beforePosition && address(c.vault()).balance==vaultBalance && c.custodyInvariant(),"reservation release moved custody");
        _a75RejectRelease(e,provider,b,controller);
        _a75RejectRelease(e,provider,cSession,controller);
    }
}

// Test-only caller exercising the existing trusted discharge boundary.
// NOT a production economic controller, proof verifier, or payment mechanism.
contract A75DischargeBoundaryHarness420 {
    function release(ResourceSessionRegistry420 registry,bytes32 session) external {
        registry.releaseDischargedSession(session);
    }
}
