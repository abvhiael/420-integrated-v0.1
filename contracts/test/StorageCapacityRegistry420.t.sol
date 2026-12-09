// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "./helpers/ResourceCollateralFixture420.sol";

import "../src/interfaces/genesis/ICapabilityRegistry420.sol";
import "../src/resource/ResourceAuthorization420.sol";
import "../src/resource/ResourceIds420.sol";
import "../src/resource/ResourceNodeRegistry420.sol";
import "../src/resource/ResourceProviderRegistry420.sol";
import "../src/resource/StorageCapacityRegistry420.sol";
import "../src/resource/StorageAgreementRegistry420.sol";
import "../src/resource/IStorageProofVerifier420.sol";

interface VmStorageCapacity420 { function prank(address) external; function warp(uint256) external; }

contract MockStorageCapacityCaps420 is ICapabilityRegistry420 {
    mapping(bytes32 => bool) internal ok;
    function key(address p, bytes32 c, bytes32 a, bytes32 s) public pure returns (bytes32) { return keccak256(abi.encode(p,c,a,s)); }
    function set(address p, bytes32 c, bytes32 a, bytes32 s, bool v) external { ok[key(p,c,a,s)] = v; }
    function grant(bytes32) external pure returns (CapabilityGrant memory g) { return g; }
    function isAuthorized(address p, bytes32 c, bytes32 a, bytes32 s, uint256) external view returns (bool) { return ok[key(p,c,a,s)]; }
}

contract CapacityTestVerifier420 is IStorageProofVerifier420 {
    function verifyStorageProof(bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,uint64,bytes calldata) external pure returns(bool) { return true; }
}
contract StorageCapacityRegistry420Test {
    VmStorageCapacity420 constant vm = VmStorageCapacity420(address(uint160(uint256(keccak256("hevm cheat code")))));
    address constant ALICE = address(0xA11CE);
    address constant BOB = address(0xB0B);

    struct Env {
        MockStorageCapacityCaps420 caps;
        ResourceAuthorization420 auth;
        ResourceProviderRegistry420 providers;
        ResourceNodeRegistry420 nodes;
        StorageCapacityRegistry420 capacity;
        StorageAgreementRegistry420 agreements;
        bytes32 offerId;
        bytes32 schemeId;
        bytes32 providerId;
        bytes32 nodeId;
    }

    function setup() internal returns (Env memory e) {
        e.caps = new MockStorageCapacityCaps420();
        e.auth = new ResourceAuthorization420(address(e.caps));
        e.providers = new ResourceProviderRegistry420(address(e.auth),address(this));ResourceCollateralFixture420.deploy(e.providers,address(e.caps));
        e.nodes = new ResourceNodeRegistry420(address(e.auth), address(e.providers));
        e.capacity = new StorageCapacityRegistry420(address(e.auth), address(e.nodes), address(e.providers));ResourceCollateralFixture420.enable(e.providers,address(e.capacity));
        e.providerId = e.providers.canonicalProviderId(ALICE, 1);
        e.nodeId = e.nodes.canonicalNodeId(e.providerId, ResourceIds420.SERVICE_STORE, ALICE, keccak256("endpoint"), keccak256("capacity-hash"));

        vm.prank(ALICE); e.providers.registerProvider(e.providerId, ALICE, keccak256("provider-meta"), keccak256("stake"));ResourceCollateralFixture420.fund(e.providers,e.providerId,ALICE);
        vm.prank(ALICE); e.providers.setState(e.providerId, ResourceProviderRegistry420.State.ACTIVE);
        vm.prank(ALICE); e.nodes.registerNode(e.nodeId, e.providerId, ResourceIds420.SERVICE_STORE, ALICE, keccak256("endpoint"), keccak256("capacity-hash"));
        vm.prank(ALICE); e.nodes.setState(e.nodeId, ResourceNodeRegistry420.State.ACTIVE);
        ResourcePolicyRegistry420 policy = new ResourcePolicyRegistry420(address(this));
        policy.setPolicy(ResourceIds420.SERVICE_STORE,keccak256("terms"),30 days,100_000,true);
        ResourceOfferRegistry420 offers = new ResourceOfferRegistry420(address(e.nodes),address(e.providers),address(policy),address(e.auth));
        e.offerId = offers.canonicalOfferId(e.nodeId,1,100_000,keccak256("terms"),uint64(block.timestamp+2 days));
        vm.prank(ALICE); offers.publishOffer(e.offerId,e.nodeId,1,100_000,keccak256("terms"),uint64(block.timestamp+2 days));
        StorageProofSchemeRegistry420 schemes = new StorageProofSchemeRegistry420(address(e.auth));
        e.schemeId = keccak256("capacity scheme");
        e.caps.set(address(this),ResourceIds420.COMPONENT_RESOURCE,StorageProofIds420.ACTION_REGISTER_PROOF_SCHEME,e.auth.scopeProofScheme(e.schemeId),true);
        schemes.registerScheme(e.schemeId,address(new CapacityTestVerifier420()),StorageProofIds420.PROOF_AVAILABILITY_WINDOW,keccak256("spec"),300);
        StorageCommitmentRegistry420 commitments = new StorageCommitmentRegistry420(address(e.auth),address(e.providers),address(e.nodes),address(schemes));
        e.agreements = new StorageAgreementRegistry420(address(e.auth),address(offers),address(e.nodes),address(e.providers),address(schemes),address(commitments),address(e.capacity));
        e.capacity.bindAgreementRegistry(address(e.agreements));
    }
    function proposal(Env memory e,uint128 size,uint256 nonce) internal returns(bytes32) {
        vm.prank(BOB);
        return e.agreements.proposeAgreement(e.offerId,keccak256("object"),keccak256("root"),keccak256("manifest"),keccak256("class"),keccak256("repair"),e.schemeId,size,uint64(block.timestamp+60),uint64(block.timestamp+1 days),60,1,1,nonce);
    }

    function testA8RejectsForgedAgreementAndMismatchedTerms() public {
        Env memory e = setup();
        vm.prank(ALICE); e.capacity.configureCapacity(e.nodeId,10000,keccak256("meta"));
        bytes32 id = proposal(e,1000,1);
        uint64 endTime = uint64(block.timestamp+1 days);
        vm.prank(ALICE);
        (bool forged,) = address(e.capacity).call(abi.encodeCall(e.capacity.reserveCapacity,(e.nodeId,keccak256("forged"),uint128(1000),endTime)));
        vm.prank(ALICE);
        (bool wrongSize,) = address(e.capacity).call(abi.encodeCall(e.capacity.reserveCapacity,(e.nodeId,id,uint128(999),endTime)));
        vm.prank(ALICE);
        (bool wrongEnd,) = address(e.capacity).call(abi.encodeCall(e.capacity.reserveCapacity,(e.nodeId,id,uint128(1000),endTime+1)));
        require(!forged && !wrongSize && !wrongEnd && e.capacity.availableBytes(e.nodeId)==10000,"invalid proposal mutated capacity");
        vm.prank(ALICE); e.capacity.reserveCapacity(e.nodeId,id,1000,endTime);
        require(e.capacity.availableBytes(e.nodeId)==9000,"valid proposal rejected");
    }
    function testProviderConfiguresCapacityAndAvailability() public {
        Env memory e = setup();
        vm.prank(ALICE); e.capacity.configureCapacity(e.nodeId, 10_000, keccak256("capacity-meta"));
        StorageCapacityRegistry420.Capacity memory c = e.capacity.getCapacity(e.nodeId);
        require(c.totalBytes == 10_000 && c.reservedBytes == 0, "capacity mismatch");
        require(c.revision == 1 && c.exists, "capacity state");
        require(e.capacity.availableBytes(e.nodeId) == 10_000, "available mismatch");
    }

    function testUnrelatedActorCannotConfigureOrReserve() public {
        Env memory e = setup();
        vm.prank(BOB);
        (bool configured,) = address(e.capacity).call(abi.encodeWithSelector(e.capacity.configureCapacity.selector, e.nodeId, uint128(10_000), keccak256("meta")));
        require(!configured, "unauthorized capacity configuration");

        vm.prank(ALICE); e.capacity.configureCapacity(e.nodeId, 10_000, keccak256("meta"));
        bytes32 agreementId = proposal(e,1000,1);
        vm.prank(BOB);
        (bool reserved,) = address(e.capacity).call(abi.encodeWithSelector(e.capacity.reserveCapacity.selector, e.nodeId, agreementId, uint128(1_000), uint64(block.timestamp + 1 days)));
        require(!reserved, "unauthorized reservation");
    }

    function testReservationsPreventOverselling() public {
        Env memory e = setup();
        vm.prank(ALICE); e.capacity.configureCapacity(e.nodeId, 10_000, keccak256("meta"));

        bytes32 firstAgreement = proposal(e,7000,1);
        bytes32 oversoldAgreement = proposal(e,3001,2);
        bytes32 secondAgreement = proposal(e,3000,3);
        vm.prank(ALICE);
        bytes32 first = e.capacity.reserveCapacity(e.nodeId, firstAgreement, 7_000, uint64(block.timestamp + 1 days));
        require(e.capacity.availableBytes(e.nodeId) == 3_000, "reservation not accounted");
        require(e.capacity.isReservationActive(first), "reservation inactive");

        vm.prank(ALICE);
        (bool oversold,) = address(e.capacity).call(abi.encodeWithSelector(e.capacity.reserveCapacity.selector, e.nodeId, oversoldAgreement, uint128(3_001), uint64(block.timestamp + 1 days)));
        require(!oversold, "oversold capacity");

        vm.prank(ALICE);
        bytes32 second = e.capacity.reserveCapacity(e.nodeId, secondAgreement, 3_000, uint64(block.timestamp + 1 days));
        require(second != first, "reservation collision");
        require(e.capacity.availableBytes(e.nodeId) == 0, "capacity should be full");
    }

    function testCapacityCannotShrinkBelowReservations() public {
        Env memory e = setup();
        vm.prank(ALICE); e.capacity.configureCapacity(e.nodeId, 10_000, keccak256("meta"));
        bytes32 agreementId = proposal(e,6000,1);
        vm.prank(ALICE); e.capacity.reserveCapacity(e.nodeId, agreementId, 6_000, uint64(block.timestamp + 1 days));

        vm.prank(ALICE);
        (bool shrunk,) = address(e.capacity).call(abi.encodeWithSelector(e.capacity.configureCapacity.selector, e.nodeId, uint128(5_999), keccak256("smaller")));
        require(!shrunk, "capacity shrank below reservations");

        vm.prank(ALICE); e.capacity.configureCapacity(e.nodeId, 6_000, keccak256("exact"));
        require(e.capacity.availableBytes(e.nodeId) == 0, "exact shrink incorrect");
    }

    function testReservationCannotReleaseBeforeStorageTerm() public {
        Env memory e = setup();
        vm.prank(ALICE); e.capacity.configureCapacity(e.nodeId, 10_000, keccak256("meta"));
        bytes32 agreementId = proposal(e,4000,1);
        uint64 releaseAfter = uint64(block.timestamp + 1 days);
        vm.prank(ALICE);
        bytes32 reservationId = e.capacity.reserveCapacity(e.nodeId, agreementId, 4_000, releaseAfter);

        (bool early,) = address(e.capacity).call(abi.encodeWithSelector(e.capacity.releaseCapacity.selector, reservationId));
        require(!early, "capacity released early");
        require(e.capacity.availableBytes(e.nodeId) == 6_000, "early release changed accounting");

        vm.warp(releaseAfter);
        e.capacity.releaseCapacity(reservationId);
        require(e.capacity.availableBytes(e.nodeId) == 10_000, "capacity not restored");
        require(!e.capacity.isReservationActive(reservationId), "reservation still active");
    }

    function testA88CancelledProposalReleasesCapacityExactlyOnce() public {
        Env memory e = setup();
        vm.prank(ALICE); e.capacity.configureCapacity(e.nodeId,10000,keccak256("meta"));
        bytes32 id = proposal(e,10000,88);
        uint64 end = uint64(block.timestamp+1 days);
        vm.prank(ALICE); bytes32 rid=e.capacity.reserveCapacity(e.nodeId,id,10000,end);
        vm.prank(BOB); e.agreements.cancelAgreement(id);
        e.capacity.releaseCapacity(rid);
        require(e.capacity.availableBytes(e.nodeId)==10000,"cancelled capacity locked");
        (bool replay,)=address(e.capacity).call(abi.encodeCall(e.capacity.releaseCapacity,(rid)));
        require(!replay&&e.capacity.availableBytes(e.nodeId)==10000,"double release");
        StorageCapacityRegistry420.Reservation memory old=e.capacity.getReservation(rid);
        require(old.exists&&!old.active&&old.agreementId==id&&old.sizeBytes==10000&&old.releaseAfter==end,"history changed");
        bytes32 next=proposal(e,10000,89);
        vm.prank(ALICE); e.capacity.reserveCapacity(e.nodeId,next,10000,end);
        require(e.capacity.availableBytes(e.nodeId)==0,"capacity reuse failed");
    }

    function testReservationIdIsCanonicalAndReplaySafe() public {
        Env memory e = setup();
        vm.prank(ALICE); e.capacity.configureCapacity(e.nodeId, 10_000, keccak256("meta"));
        bytes32 agreementId = proposal(e,1000,1);
        vm.prank(ALICE);
        bytes32 reservationId = e.capacity.reserveCapacity(e.nodeId, agreementId, 1_000, uint64(block.timestamp + 1 days));
        require(reservationId == e.capacity.canonicalReservationId(e.nodeId, agreementId), "noncanonical reservation");

        vm.prank(ALICE);
        (bool replay,) = address(e.capacity).call(abi.encodeWithSelector(e.capacity.reserveCapacity.selector, e.nodeId, agreementId, uint128(1_000), uint64(block.timestamp + 1 days)));
        require(!replay, "duplicate reservation accepted");
    }
}
