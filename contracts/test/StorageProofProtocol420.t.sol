// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "./helpers/ResourceCollateralFixture420.sol";

import "../src/interfaces/genesis/ICapabilityRegistry420.sol";
import "../src/resource/ResourceIds420.sol";
import "../src/resource/ResourceAuthorization420.sol";
import "../src/resource/ResourceProviderRegistry420.sol";
import "../src/resource/ResourceNodeRegistry420.sol";
import "../src/resource/StorageProofIds420.sol";
import "../src/resource/IStorageProofVerifier420.sol";
import "../src/resource/StorageProofSchemeRegistry420.sol";
import "../src/resource/StorageCommitmentRegistry420.sol";
import "../src/resource/StorageProofRegistry420.sol";

interface VmStorageProof420 { function prank(address) external; function warp(uint256) external; function expectRevert(bytes4) external; function getBlockTimestamp() external view returns (uint256); function etch(address,bytes calldata) external; }

contract MockStorageProofCaps420 is ICapabilityRegistry420 {
    mapping(bytes32 => bool) internal ok;
    function key(address p, bytes32 c, bytes32 a, bytes32 s) public pure returns (bytes32) { return keccak256(abi.encode(p,c,a,s)); }
    function set(address p, bytes32 c, bytes32 a, bytes32 s, bool v) external { ok[key(p,c,a,s)] = v; }
    function grant(bytes32) external pure returns (CapabilityGrant memory g) { return g; }
    function isAuthorized(address p, bytes32 c, bytes32 a, bytes32 s, uint256) external view returns (bool) { return ok[key(p,c,a,s)]; }
}

contract MockStorageProofVerifier420 is IStorageProofVerifier420 {
    bool public enabled = true;
    function setEnabled(bool value) external { enabled = value; }
    function verifyStorageProof(bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,uint64,bytes calldata proof) external view returns (bool) {
        return enabled && keccak256(proof) == keccak256(bytes("valid-proof"));
    }
}

// Test-only core exercises identity enforcement, not cryptographic soundness.
contract ProvenanceCoreFixture420 {
    function verifyProof(uint256[8] calldata p,uint256[6] calldata x) external pure {
        require(p[0]==42 && x[0]==1 && x[1]==0 && x[2]==2 && x[3]==0 && x[4]==3 && x[5]==4);
    }
}
contract StorageProofProtocol420Test {
    VmStorageProof420 constant vm = VmStorageProof420(address(uint160(uint256(keccak256("hevm cheat code")))));
    address constant ALICE = address(0xA11CE);
    address constant BOB = address(0xB0B);
    address constant GOVERNOR = address(0x420420);

    struct Env {
        MockStorageProofCaps420 caps;
        ResourceAuthorization420 auth;
        ResourceProviderRegistry420 providers;
        ResourceNodeRegistry420 nodes;
        MockStorageProofVerifier420 verifier;
        StorageProofSchemeRegistry420 schemes;
        StorageCommitmentRegistry420 commitments;
        StorageProofRegistry420 proofs;
        bytes32 providerId;
        bytes32 nodeId;
        bytes32 schemeId;
    }

    function setup() internal returns (Env memory e) {
        e.caps = new MockStorageProofCaps420();
        e.auth = new ResourceAuthorization420(address(e.caps));
        e.providers = new ResourceProviderRegistry420(address(e.auth),address(this));ResourceCollateralFixture420.deploy(e.providers,address(e.caps));
        e.nodes = new ResourceNodeRegistry420(address(e.auth), address(e.providers));
        e.verifier = new MockStorageProofVerifier420();
        e.schemes = new StorageProofSchemeRegistry420(address(e.auth));
        e.commitments = new StorageCommitmentRegistry420(address(e.auth), address(e.providers), address(e.nodes), address(e.schemes));ResourceCollateralFixture420.enable(e.providers,address(e.commitments));
        e.proofs = new StorageProofRegistry420(address(e.commitments), address(e.schemes), address(e.nodes));
        e.providerId = e.providers.canonicalProviderId(ALICE, 1);
        e.nodeId = e.nodes.canonicalNodeId(e.providerId, ResourceIds420.SERVICE_STORE, ALICE, keccak256("endpoint"), keccak256("capacity"));
        e.schemeId = keccak256("proof-scheme-v1");

        vm.prank(ALICE); e.providers.registerProvider(e.providerId, ALICE, keccak256("provider-meta"), keccak256("stake"));ResourceCollateralFixture420.fund(e.providers,e.providerId,ALICE);
        vm.prank(ALICE); e.providers.setState(e.providerId, ResourceProviderRegistry420.State.ACTIVE);
        vm.prank(ALICE); e.nodes.registerNode(e.nodeId, e.providerId, ResourceIds420.SERVICE_STORE, ALICE, keccak256("endpoint"), keccak256("capacity"));
        vm.prank(ALICE); e.nodes.setState(e.nodeId, ResourceNodeRegistry420.State.ACTIVE);

        e.caps.set(GOVERNOR, ResourceIds420.COMPONENT_RESOURCE, StorageProofIds420.ACTION_REGISTER_PROOF_SCHEME, e.auth.scopeProofScheme(e.schemeId), true);
        vm.prank(GOVERNOR); e.schemes.registerScheme(e.schemeId, address(e.verifier), StorageProofIds420.PROOF_AVAILABILITY_WINDOW, keccak256("spec-v1"), 300);
    }

    function registerCommitment(Env memory e, bytes32 commitmentId) internal {
        vm.prank(ALICE);
        e.commitments.registerCommitment(commitmentId, e.nodeId, e.schemeId, keccak256("content-root"), keccak256("replica-root"), 1_048_576, uint64(block.timestamp), uint64(block.timestamp + 3600), keccak256("commitment-meta"));
    }

    function testA8SchemeRejectsNonContractVerifierEvenWithExactGrant() public {
        Env memory e = setup();
        bytes32 id = keccak256("A8 no code verifier");
        e.caps.set(GOVERNOR,ResourceIds420.COMPONENT_RESOURCE,StorageProofIds420.ACTION_REGISTER_PROOF_SCHEME,e.auth.scopeProofScheme(id),true);
        vm.prank(GOVERNOR);
        (bool ok,) = address(e.schemes).call(abi.encodeCall(e.schemes.registerScheme,(id,address(0x123456),StorageProofIds420.PROOF_AUDIT_RESPONSE,keccak256("spec"),uint64(60))));
        require(!ok && !e.schemes.isActive(id),"non-contract verifier accepted");
    }

    function testProofSchemeRegistrationIsDefaultDeny() public {
        MockStorageProofCaps420 caps = new MockStorageProofCaps420();
        ResourceAuthorization420 auth = new ResourceAuthorization420(address(caps));
        StorageProofSchemeRegistry420 schemes = new StorageProofSchemeRegistry420(address(auth));
        MockStorageProofVerifier420 verifier = new MockStorageProofVerifier420();
        bytes32 schemeId = keccak256("denied-scheme");
        vm.prank(BOB);
        (bool ok,) = address(schemes).call(abi.encodeWithSelector(schemes.registerScheme.selector, schemeId, address(verifier), StorageProofIds420.PROOF_AUDIT_RESPONSE, keccak256("spec"), uint64(60)));
        require(!ok, "unauthorized scheme registered");
    }

    function testCommitmentRequiresActiveStoreNodeAndProviderAuthority() public {
        Env memory e = setup();
        bytes32 commitmentId = keccak256("commitment-denied");
        vm.prank(BOB);
        (bool denied,) = address(e.commitments).call(abi.encodeWithSelector(e.commitments.registerCommitment.selector, commitmentId, e.nodeId, e.schemeId, keccak256("content"), keccak256("replica"), uint128(1024), uint64(block.timestamp), uint64(block.timestamp + 1000), keccak256("meta")));
        require(!denied, "unrelated actor created commitment");

        bytes32 relayNode = e.nodes.canonicalNodeId(e.providerId, ResourceIds420.SERVICE_RELAY, ALICE, keccak256("relay-endpoint"), keccak256("relay-capacity"));
        vm.prank(ALICE); e.nodes.registerNode(relayNode, e.providerId, ResourceIds420.SERVICE_RELAY, ALICE, keccak256("relay-endpoint"), keccak256("relay-capacity"));
        vm.prank(ALICE); e.nodes.setState(relayNode, ResourceNodeRegistry420.State.ACTIVE);
        vm.prank(ALICE);
        (bool wrongService,) = address(e.commitments).call(abi.encodeWithSelector(e.commitments.registerCommitment.selector, keccak256("wrong-service"), relayNode, e.schemeId, keccak256("content"), keccak256("replica"), uint128(1024), uint64(block.timestamp), uint64(block.timestamp + 1000), keccak256("meta")));
        require(!wrongService, "non-store node accepted");
    }

    function testVerifiedProofCreatesReplaySafeReceipt() public {
        Env memory e = setup();
        bytes32 commitmentId = keccak256("commitment-1");
        registerCommitment(e, commitmentId);
        bytes32 challengeId = keccak256("challenge-1");
        uint64 challengeEpoch = uint64(block.timestamp);
        bytes memory proof = bytes("valid-proof");
        bytes32 proofId = e.proofs.submitProof(commitmentId, challengeId, challengeEpoch, proof);
        StorageProofRegistry420.ProofReceipt memory receipt = e.proofs.getProof(proofId);
        require(receipt.commitmentId == commitmentId && receipt.challengeId == challengeId, "bad receipt");
        require(receipt.proofDigest == keccak256(proof), "bad proof digest");
        require(e.proofs.receiptProvenance(proofId)==keccak256(abi.encode("420/STORAGE/RECEIPT_PROVENANCE/V1",block.chainid,address(e.proofs),e.schemeId,keccak256("spec-v1"),address(e.verifier),address(e.verifier).codehash,bytes32(0),commitmentId,challengeId,challengeEpoch,keccak256(proof))),"receipt identity mismatch");
        (bool replay,) = address(e.proofs).call(abi.encodeWithSelector(e.proofs.submitProof.selector, commitmentId, challengeId, challengeEpoch, proof));
        require(!replay, "challenge replay accepted");
    }

    function testInvalidOrLateProofFailsClosed() public {
        Env memory e = setup();
        bytes32 commitmentId = keccak256("commitment-2");
        registerCommitment(e, commitmentId);
        uint64 challengeEpoch = uint64(vm.getBlockTimestamp());
        (bool invalid,) = address(e.proofs).call(abi.encodeWithSelector(e.proofs.submitProof.selector, commitmentId, keccak256("bad-challenge"), challengeEpoch, bytes("invalid")));
        require(!invalid, "invalid proof accepted");
        require(!e.proofs.challengeConsumed(commitmentId, keccak256("bad-challenge")), "failed proof consumed challenge");
        uint256 deadline = uint256(challengeEpoch) + uint256(e.schemes.getScheme(e.schemeId).maxProofDelay);
        vm.warp(deadline + 1);
        require(vm.getBlockTimestamp() > deadline, "warp did not pass proof deadline");
        vm.expectRevert(StorageProofRegistry420.ProofTooLate.selector);
        e.proofs.submitProof(commitmentId, keccak256("late-challenge"), challengeEpoch, bytes("valid-proof"));
        require(!e.proofs.challengeConsumed(commitmentId, keccak256("late-challenge")), "late proof consumed challenge");
    }

    function testSchemeOrNodeSuspensionStopsProofAcceptance() public {
        Env memory e = setup();
        bytes32 commitmentId = keccak256("commitment-3");
        registerCommitment(e, commitmentId);
        e.caps.set(GOVERNOR, ResourceIds420.COMPONENT_RESOURCE, StorageProofIds420.ACTION_SET_PROOF_SCHEME_STATE, e.auth.scopeProofScheme(e.schemeId), true);
        vm.prank(GOVERNOR); e.schemes.setSchemeActive(e.schemeId, false);
        (bool inactiveScheme,) = address(e.proofs).call(abi.encodeWithSelector(e.proofs.submitProof.selector, commitmentId, keccak256("challenge-scheme"), uint64(block.timestamp), bytes("valid-proof")));
        require(!inactiveScheme, "inactive scheme accepted proof");
        vm.prank(GOVERNOR); e.schemes.setSchemeActive(e.schemeId, true);
        vm.prank(ALICE); e.nodes.setState(e.nodeId, ResourceNodeRegistry420.State.SUSPENDED);
        (bool inactiveNode,) = address(e.proofs).call(abi.encodeWithSelector(e.proofs.submitProof.selector, commitmentId, keccak256("challenge-node"), uint64(block.timestamp), bytes("valid-proof")));
        require(!inactiveNode, "suspended node accepted proof");
    }

    function testProviderDisciplineStopsProofWithoutConsumingChallenge() public {
        Env memory e = setup();
        bytes32 commitmentId = keccak256("provider-discipline");
        registerCommitment(e, commitmentId);
        bytes32 challengeId = keccak256("provider-discipline-challenge");
        uint64 epoch = uint64(block.timestamp);

        e.providers.setDisciplinarySuspension(e.providerId, true, keccak256("suspension-evidence"));
        require(e.nodes.getNode(e.nodeId).state == ResourceNodeRegistry420.State.ACTIVE, "node state changed");
        vm.expectRevert(StorageProofRegistry420.InactiveStoreNode.selector);
        e.proofs.submitProof(commitmentId, challengeId, epoch, bytes("valid-proof"));
        require(!e.proofs.challengeConsumed(commitmentId, challengeId), "suspension consumed challenge");

        e.providers.reinstateProvider(e.providerId, keccak256("remediation-evidence"));
        vm.prank(ALICE); e.providers.setState(e.providerId, ResourceProviderRegistry420.State.ACTIVE);
        e.proofs.submitProof(commitmentId, challengeId, epoch, bytes("valid-proof"));
        require(e.proofs.challengeConsumed(commitmentId, challengeId), "reinstated proof rejected");

        bytes32 nextChallenge = keccak256("disqualified-provider-challenge");
        e.providers.disqualifyProvider(e.providerId, keccak256("disqualification-evidence"));
        vm.expectRevert(StorageProofRegistry420.InactiveStoreNode.selector);
        e.proofs.submitProof(commitmentId, nextChallenge, epoch, bytes("valid-proof"));
        require(!e.proofs.challengeConsumed(commitmentId, nextChallenge), "disqualification consumed challenge");
    }

    function testNodeSuspensionAndRetirementPreserveUnconsumedChallenges() public {
        Env memory e = setup();
        bytes32 commitmentId = keccak256("node-lifecycle");
        registerCommitment(e, commitmentId);
        bytes32 challengeId = keccak256("node-lifecycle-challenge");
        uint64 epoch = uint64(block.timestamp);
        vm.prank(ALICE); e.nodes.setState(e.nodeId, ResourceNodeRegistry420.State.SUSPENDED);
        vm.expectRevert(StorageProofRegistry420.InactiveStoreNode.selector);
        e.proofs.submitProof(commitmentId, challengeId, epoch, bytes("valid-proof"));
        require(!e.proofs.challengeConsumed(commitmentId, challengeId), "suspension consumed challenge");
        vm.prank(ALICE); e.nodes.setState(e.nodeId, ResourceNodeRegistry420.State.ACTIVE);
        e.proofs.submitProof(commitmentId, challengeId, epoch, bytes("valid-proof"));

        bytes32 nextChallenge = keccak256("retired-node-challenge");
        vm.prank(ALICE); e.nodes.setState(e.nodeId, ResourceNodeRegistry420.State.RETIRED);
        vm.expectRevert(StorageProofRegistry420.InactiveStoreNode.selector);
        e.proofs.submitProof(commitmentId, nextChallenge, epoch, bytes("valid-proof"));
        require(!e.proofs.challengeConsumed(commitmentId, nextChallenge), "retirement consumed challenge");
    }

    function testA53EveryNonStoreCommitmentDeniedDespiteExactGrant() public {
        Env memory e = setup();
        bytes32[3] memory services = [ResourceIds420.SERVICE_RELAY,ResourceIds420.SERVICE_CACHE,ResourceIds420.SERVICE_GATEWAY];
        for (uint256 i; i<3; ++i) {
            bytes32 endpoint = keccak256(abi.encode("A5.3 endpoint",i));
            bytes32 capacity = keccak256(abi.encode("A5.3 capacity",i));
            bytes32 node = e.nodes.canonicalNodeId(e.providerId,services[i],BOB,endpoint,capacity);
            vm.prank(ALICE); e.nodes.registerNode(node,e.providerId,services[i],BOB,endpoint,capacity);
            vm.prank(BOB); e.nodes.setState(node,ResourceNodeRegistry420.State.ACTIVE);
            e.caps.set(BOB,ResourceIds420.COMPONENT_RESOURCE,StorageProofIds420.ACTION_REGISTER_STORAGE_COMMITMENT,e.auth.scopeNode(e.providerId,node),true);
            bytes32 id = keccak256(abi.encode("A5.3 rejected commitment",i));
            vm.prank(BOB);
            vm.expectRevert(StorageCommitmentRegistry420.InvalidStoreNode.selector);
            e.commitments.registerCommitment(id,node,e.schemeId,keccak256("content"),keccak256("replica"),1024,uint64(block.timestamp),uint64(block.timestamp+1000),keccak256("meta"));
            require(e.commitments.collateralReservation(id)==0,"rejected commitment reserved collateral");
            vm.expectRevert(StorageCommitmentRegistry420.CommitmentNotFound.selector);
            e.proofs.submitProof(id,keccak256("challenge"),uint64(block.timestamp),bytes("valid-proof"));
            require(!e.proofs.challengeConsumed(id,keccak256("challenge")),"non-store proof consumed challenge");
        }
        bytes32 validId = keccak256("A5.3 valid store commitment");
        registerCommitment(e,validId);
        bytes32 challenge = keccak256("A5.3 valid challenge");
        vm.prank(BOB);
        bytes32 proofId = e.proofs.submitProof(validId,challenge,uint64(block.timestamp),bytes("valid-proof"));
        require(e.proofs.getProof(proofId).commitmentId==validId && e.proofs.challengeConsumed(validId,challenge),"permissionless valid store proof rejected");
    }
    function testA875ImmutableCandidateIdentity() public {
        Env memory e=setup();
        ProvenanceCoreFixture420 core=new ProvenanceCoreFixture420();
        StoragePrivateWitnessVerifier420 v=new StoragePrivateWitnessVerifier420(address(core),address(core).codehash,bytes32(uint256(1)),bytes32(uint256(2)),bytes32(uint256(3)));
        bytes32 id=keccak256("private candidate");
        bytes32 prov=v.provenanceId();
        bytes32 spec=v.SPEC();
        e.caps.set(GOVERNOR,ResourceIds420.COMPONENT_RESOURCE,StorageProofIds420.ACTION_REGISTER_PROOF_SCHEME,e.auth.scopeProofScheme(id),true);
        vm.expectRevert(StorageProofSchemeRegistry420.Unauthorized.selector);
        e.schemes.registerPrivateWitnessScheme(id,address(v),address(v).codehash,prov,300);
        vm.prank(GOVERNOR);
        vm.expectRevert(StorageProofSchemeRegistry420.InvalidScheme.selector);
        e.schemes.registerScheme(id,address(v),StorageProofIds420.PROOF_AVAILABILITY_WINDOW,spec,300);
        vm.prank(GOVERNOR);
        vm.expectRevert(StorageProofSchemeRegistry420.InvalidScheme.selector);
        e.schemes.registerPrivateWitnessScheme(id,address(v),address(v).codehash,bytes32(uint256(99)),300);
        vm.prank(GOVERNOR);
        e.schemes.registerPrivateWitnessScheme(id,address(v),address(v).codehash,prov,300);
        require(e.schemes.schemeProvenance(id)==prov && e.schemes.isActive(id) && !e.schemes.isProductionScheme(id),"candidate identity");
        vm.prank(GOVERNOR);
        vm.expectRevert(StorageProofSchemeRegistry420.SchemeExists.selector);
        e.schemes.registerPrivateWitnessScheme(id,address(v),address(v).codehash,prov,300);
        uint256[8] memory p;p[0]=42;
        bytes memory encoded=abi.encode(p,uint256(4));
        require(v.verifyScoped(bytes32(uint256(1)),bytes32(uint256(2)),bytes32(uint256(3)),encoded),"scope encoding");
        require(!v.verifyScoped(bytes32(uint256(1)),bytes32(uint256(2)),bytes32(uint256(4)),encoded),"challenge substitution");
        require(!v.verifyScoped(bytes32(uint256(1)),bytes32(uint256(2)),bytes32(uint256(3)),hex"01"),"malformed proof");
        require(!v.verifyStorageProof(id,id,id,id,id,id,id,1,encoded),"legacy bypass");
        vm.etch(address(core),hex"60006000f3");
        require(!e.schemes.isActive(id) && !v.verifyScoped(bytes32(uint256(1)),bytes32(uint256(2)),bytes32(uint256(3)),encoded),"core replacement");
    }
}
