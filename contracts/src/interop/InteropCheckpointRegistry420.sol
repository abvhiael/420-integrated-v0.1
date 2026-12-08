// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "./InteropProviderRegistry420.sol";

contract InteropCheckpointRegistry420 is SystemAccess {
    struct DomainPolicy {
        uint64 maxAge;
        uint64 revision;
    }

    struct Checkpoint {
        uint64 sequence;
        bytes32 stateHash;
        bytes32 previousCheckpointHash;
        bytes32 checkpointHash;
        uint64 publishedAt;
        uint64 providerRevision;
        uint64 policyRevision;
    }

    InteropProviderRegistry420 public immutable providers;
    mapping(bytes32 => mapping(bytes32 => Checkpoint)) private _latest;

    mapping(bytes32 => mapping(bytes32 => DomainPolicy)) public domainPolicy;

    error InvalidInput();
    error DomainUnavailable();
    error CheckpointUnavailable();
    error UnauthorizedAdapter();
    error InvalidSequence();
    error InvalidPreviousCheckpoint();

    event CheckpointPublished(bytes32 indexed providerId, bytes32 indexed domainId, uint64 indexed sequence, bytes32 stateHash, bytes32 checkpointHash);

    event DomainPolicyChanged(bytes32 indexed providerId, bytes32 indexed domainId, uint64 maxAge, uint64 revision);

    constructor(address providers_) SystemAccess(InteropProviderRegistry420(providers_).governanceTimelock()) {
        providers = InteropProviderRegistry420(providers_);
    }

    /// @notice Set the freshness window in seconds. Zero suspends the domain.
    function setDomainPolicy(bytes32 providerId, bytes32 domainId, uint64 maxAge) external onlyGovernance {
        InteropProviderRegistry420.Provider memory provider = providers.provider(providerId);
        if (domainId == bytes32(0) || provider.adapter == address(0)) revert InvalidInput();
        if (maxAge != 0 && !domainSupported(providerId, domainId, provider.adapter)) revert DomainUnavailable();
        DomainPolicy storage policy = domainPolicy[providerId][domainId];
        policy.maxAge = maxAge;
        ++policy.revision;
        emit DomainPolicyChanged(providerId, domainId, maxAge, policy.revision);
    }

    function providerSupports(bytes32 providerId, bytes32 domainId) external view returns (bool) {
        InteropProviderRegistry420.Provider memory provider = providers.provider(providerId);
        return domainPolicy[providerId][domainId].maxAge != 0 && domainSupported(providerId, domainId, provider.adapter);
    }

    function domainSupported(bytes32 providerId, bytes32 domainId, address adapter) private view returns (bool) {
        if (!providers.isActiveAdapter(providerId, adapter)) return false;
        try I420ISAdapter(adapter).supportsDomain(domainId) returns (bool supported) {
            return supported;
        } catch {
            return false;
        }
    }

    function publishCheckpoint(bytes32 providerId, bytes32 domainId, uint64 sequence, bytes32 stateHash, bytes32 previousCheckpointHash) external returns (bytes32 checkpointHash) {
        if (!providers.isActiveAdapter(providerId, msg.sender)) revert UnauthorizedAdapter();
        if (domainId == bytes32(0) || stateHash == bytes32(0)) revert InvalidInput();
        DomainPolicy memory policy = domainPolicy[providerId][domainId];
        if (policy.maxAge == 0 || !domainSupported(providerId, domainId, msg.sender)) revert DomainUnavailable();
        uint64 providerRevision = providers.provider(providerId).revision;
        Checkpoint storage prior = _latest[providerId][domainId];
        if (sequence != prior.sequence + 1) revert InvalidSequence();
        if (prior.sequence == 0) {
            if (previousCheckpointHash != bytes32(0)) revert InvalidPreviousCheckpoint();
        } else if (previousCheckpointHash != prior.checkpointHash) {
            revert InvalidPreviousCheckpoint();
        }
        checkpointHash = keccak256(abi.encode(
            "420/IS/CHECKPOINT/V2", block.chainid, address(this), providerId, domainId, sequence, stateHash,
            previousCheckpointHash, providerRevision, policy.revision, block.timestamp
        ));
        _latest[providerId][domainId] = Checkpoint(
            sequence, stateHash, previousCheckpointHash, checkpointHash, uint64(block.timestamp),
            providerRevision, policy.revision
        );
        emit CheckpointPublished(providerId, domainId, sequence, stateHash, checkpointHash);
    }

    function currentCheckpoint(bytes32 providerId, bytes32 domainId) external view returns (Checkpoint memory c) {
        InteropProviderRegistry420.Provider memory provider = providers.provider(providerId);
        DomainPolicy memory policy = domainPolicy[providerId][domainId];
        c = _latest[providerId][domainId];
        if (
            policy.maxAge == 0 || c.sequence == 0 || c.providerRevision != provider.revision
                || c.policyRevision != policy.revision || block.timestamp > uint256(c.publishedAt) + policy.maxAge
                || !domainSupported(providerId, domainId, provider.adapter)
        ) revert CheckpointUnavailable();
    }

    function latest(bytes32 providerId, bytes32 domainId) external view returns (Checkpoint memory) { return _latest[providerId][domainId]; }

    function latestCheckpoint(bytes32 providerId, bytes32 domainId) external view returns (uint64 sequence, bytes32 stateHash, bytes32 checkpointHash) {
        Checkpoint storage c = _latest[providerId][domainId];
        return (c.sequence, c.stateHash, c.checkpointHash);
    }
}
