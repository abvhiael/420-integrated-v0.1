// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "./StorageSettlementRegistry420.sol";
import "../randomness/RandomnessRouter420.sol";

/// @notice Canonical single-request storage window challenge scheduler.
/// @dev No payment authority. Production proof admission remains disabled.
/// Deploy through Resource governance using the canonical 420Random registry.
contract StorageProofChallengeRegistry420 {
    bytes32 public constant DOMAIN = keccak256("420.RANDOM.DOMAIN.STORAGE.V1");
    StorageAgreementRegistry420 public immutable agreements;
    RandomnessRouter420 public immutable router;
    RandomnessRegistry public immutable randomness;
    bytes32 public immutable profileId;
    bytes32 public immutable routerHash;
    bytes32 public immutable registryHash;
    uint32 public immutable profileRevision;
    uint32 public immutable routeRevision;
    bytes32 public immutable routeId;
    address public immutable verifier;
    bytes32 public immutable verifierHash;

    struct Challenge {
        bytes32 requestId;
        bytes32 purpose;
        bytes32 commitmentId;
        uint64 epoch;
        uint64 entropyDeadline;
        uint64 proofDeadline;
    }
    mapping(bytes32 => Challenge) public challenges;
    error InvalidConfiguration();
    error InvalidWindow();
    error AlreadyScheduled();
    error EntropyUnavailable();
    event ChallengeScheduled(bytes32 indexed windowKey, bytes32 indexed requestId, bytes32 indexed agreementId, uint32 index, bytes32 commitmentId, uint64 epoch, uint64 entropyDeadline, uint64 proofDeadline);

    constructor(address agreements_,address router_,bytes32 profile_) {
        agreements = StorageAgreementRegistry420(agreements_);
        router = RandomnessRouter420(router_);
        if (msg.sender != agreements.providers().governanceTimelock() || router_.code.length == 0 || profile_ == bytes32(0)) revert InvalidConfiguration();
        randomness = router.randomnessRegistry();
        if (randomness.randomnessRouter() != router_ || randomness.governanceTimelock() != msg.sender
            || router.profileRegistry().governanceTimelock() != msg.sender || router.routeRegistry().governanceTimelock() != msg.sender) revert InvalidConfiguration();
        RandomnessProfileRegistry420.Profile memory p = router.profileRegistry().profile(profile_);
        RandomnessRouteRegistry420.Route memory route = router.routeRegistry().route(p.primaryRoute);
        if (!p.active || p.securityTier < RandomnessIds420.SECURITY_HIGH || p.fallbackPolicy != RandomnessIds420.FALLBACK_VOID
            || p.fallbackRoute != bytes32(0) || !route.active || route.verifier.code.length == 0
            || (route.methodId != RandomnessIds420.METHOD_NATIVE_THRESHOLD_VRF && route.methodId != RandomnessIds420.METHOD_EXTERNAL_VRF)) revert InvalidConfiguration();
        profileId = profile_; profileRevision = p.revision; routeId = p.primaryRoute; routeRevision = route.revision;
        verifier = route.verifier; verifierHash = route.verifier.codehash; routerHash = router_.codehash; registryHash = address(randomness).codehash;
    }

    function windowKey(bytes32 agreementId,uint32 index) public view returns(bytes32) {
        return keccak256(abi.encode("420/STORAGE/WINDOW/V2",block.chainid,address(agreements),agreementId,index));
    }

    /// @notice Permissionless scheduling at the window boundary; no caller-selected seed, deadline or profile.
    function schedule(bytes32 agreementId,uint32 index) external returns(bytes32 requestId) {
        bytes32 key = windowKey(agreementId,index);
        if (challenges[key].requestId != bytes32(0)) revert AlreadyScheduled();
        if (address(router).codehash != routerHash || address(randomness).codehash != registryHash || verifier.codehash != verifierHash) revert InvalidConfiguration();
        StorageAgreementRegistry420.Agreement memory a = agreements.getAgreement(agreementId);
        address controller = agreements.settlementController();
        if (controller.code.length == 0 || controller.codehash != agreements.settlementControllerCodeHash()
            || a.state != StorageAgreementRegistry420.State.ACTIVE || a.commitmentId == bytes32(0)
            || agreements.agreementForCommitment(a.commitmentId) != agreementId || agreements.settlementFinalized(agreementId)) revert InvalidWindow();
        StorageSettlementRegistry420 settlement = StorageSettlementRegistry420(controller);
        bytes32 id = agreements.settlementForAgreement(agreementId);
        StorageSettlementRegistry420.Settlement memory funded = settlement.getSettlement(id);
        if (funded.agreementId != agreementId || funded.state != StorageSettlementRegistry420.State.FUNDED
            || index >= funded.windowCount || settlement.windowState(id,index) != StorageSettlementRegistry420.WindowState.RESERVED) revert InvalidWindow();
        (uint64 epoch,uint64 deadline) = settlement.windowTiming(id,index);
        // First half of the proof grace period is reserved for entropy, second half for proof generation.
        uint64 entropyDeadline = epoch + (deadline - epoch)/2;
        if (block.timestamp < epoch || block.timestamp >= entropyDeadline || entropyDeadline == epoch) revert InvalidWindow();
        bytes32 purpose = keccak256(abi.encode("420/STORAGE/CHALLENGE_REQUEST/V2",block.chainid,address(this),key,id,a.commitmentId,a.proofSchemeId,epoch,entropyDeadline,deadline));
        // A revert unwinds both scheduler and router state. A successful request cannot be replaced.
        challenges[key] = Challenge(bytes32(uint256(1)),purpose,a.commitmentId,epoch,entropyDeadline,deadline);
        requestId = router.requestRandomness(profileId,DOMAIN,purpose,entropyDeadline);
        IRandomnessRouter420.Request memory req = router.request(requestId);
        if (requestId == bytes32(0) || req.requester != address(this) || req.profileId != profileId || req.profileRevision != profileRevision
            || req.primaryRoute != routeId || req.primaryRouteRevision != routeRevision || req.primaryVerifier != verifier
            || req.domain != DOMAIN || req.purpose != purpose || req.deadline != entropyDeadline || req.status != IRandomnessRouter420.Status.REQUESTED) revert InvalidConfiguration();
        challenges[key].requestId = requestId;
        emit ChallengeScheduled(key,requestId,agreementId,index,a.commitmentId,epoch,entropyDeadline,deadline);
    }

    /// @notice Immutable challenge derivation; historical results remain readable after proof deadline.
    function resolvedChallenge(bytes32 agreementId,uint32 index) external view returns(bytes32 challengeId,bytes32 seed,bytes32 requestId) {
        bytes32 key = windowKey(agreementId,index);
        Challenge memory c = challenges[key];
        requestId = c.requestId;
        if (requestId == bytes32(0) || address(router).codehash != routerHash || address(randomness).codehash != registryHash
            || router.status(requestId) != IRandomnessRouter420.Status.FULFILLED) revert EntropyUnavailable();
        RandomnessRegistry.Record memory record = randomness.record(requestId);
        if (!record.fulfilled || record.routeId != routeId || record.requestedAt < c.epoch
            || record.fulfilledAt < record.requestedAt || record.fulfilledAt > c.entropyDeadline) revert EntropyUnavailable();
        seed = record.randomness;
        challengeId = keccak256(abi.encode("420/STORAGE/CHALLENGE/V2",block.chainid,address(this),key,c.purpose,c.commitmentId,requestId,seed));
    }
}
