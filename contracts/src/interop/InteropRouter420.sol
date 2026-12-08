// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "./InteropProviderRegistry420.sol";
import "./InteropNamespaceRegistry420.sol";
import "./InteropCheckpointRegistry420.sol";
import "./InteropIds420.sol";
import "../apps/ProtocolRegistry.sol";
import "../libraries/ServiceIds420.sol";

contract InteropRouter420 {
    InteropProviderRegistry420 public immutable providers;
    InteropNamespaceRegistry420 public immutable namespaces;
    InteropCheckpointRegistry420 public immutable checkpoints;

    ProtocolRegistry public immutable protocolRegistry;

    error InvalidDeployment();
    error ServiceUnavailable();
    error NamespaceUnavailable();
    error ProviderUnavailable();
    error MappingUnavailable();
    error CheckpointUnavailable();

    constructor(address providers_, address namespaces_, address checkpoints_, address protocolRegistry_) {
        if (
            providers_.code.length == 0 || namespaces_.code.length == 0
                || checkpoints_.code.length == 0 || protocolRegistry_.code.length == 0
        ) revert InvalidDeployment();
        providers = InteropProviderRegistry420(providers_);
        namespaces = InteropNamespaceRegistry420(namespaces_);
        checkpoints = InteropCheckpointRegistry420(checkpoints_);
        protocolRegistry = ProtocolRegistry(protocolRegistry_);
        if (address(namespaces.providers()) != providers_ || address(checkpoints.providers()) != providers_) {
            revert InvalidDeployment();
        }
    }

    function standardVersion() external pure returns (uint32) { return InteropIds420.STANDARD_VERSION; }

    /// @notice Return the stored state of an exact mapping revision for historical inspection.
    function resolve(bytes32 namespaceId, bytes32 externalIdHash, uint64 revision)
        external view returns (bytes32 canonicalId, bytes32 attestationHash, InteropNamespaceRegistry420.MappingStatus status)
    {
        bytes32 key = namespaces.mappingKey(namespaceId, externalIdHash, revision);
        InteropNamespaceRegistry420.ExternalMapping memory m = namespaces.externalMapping(key);
        return (m.canonicalId, m.attestationHash, m.status);
    }

    /// @notice Resolve an active revision against the current service and a caller-approved latest checkpoint.
    /// @dev Consumers choose the domain, checkpoint commitment and minimum publication timestamp under their own policy.
    function resolveCurrent(
        bytes32 namespaceId,
        bytes32 externalIdHash,
        uint64 revision,
        bytes32 domainId,
        bytes32 expectedCheckpointHash,
        uint64 minPublishedAt
    ) external view returns (
        InteropNamespaceRegistry420.ExternalMapping memory mappingRecord,
        InteropCheckpointRegistry420.Checkpoint memory checkpoint
    ) {
        ProtocolRegistry.Service memory service = protocolRegistry.getService(ServiceIds420.INTEROP);
        if (!service.active || service.implementation != address(this) || service.codeHash != address(this).codehash) {
            revert ServiceUnavailable();
        }

        InteropNamespaceRegistry420.Namespace memory namespaceRecord = namespaces.namespace(namespaceId);
        if (!namespaceRecord.active) revert NamespaceUnavailable();

        InteropProviderRegistry420.Provider memory provider = providers.provider(namespaceRecord.providerId);
        if (
            domainId == bytes32(0) || !provider.active || provider.adapter.code.length == 0
                || !I420ISAdapter(provider.adapter).supportsDomain(domainId)
        ) revert ProviderUnavailable();

        mappingRecord = namespaces.externalMapping(namespaces.mappingKey(namespaceId, externalIdHash, revision));
        if (mappingRecord.status != InteropNamespaceRegistry420.MappingStatus.ACTIVE) revert MappingUnavailable();

        checkpoint = checkpoints.latest(namespaceRecord.providerId, domainId);
        if (
            checkpoint.sequence == 0 || checkpoint.checkpointHash != expectedCheckpointHash
                || checkpoint.publishedAt < minPublishedAt
        ) revert CheckpointUnavailable();
    }

    function providerSupports(bytes32 providerId, bytes32 domainId) external view returns (bool) {
        InteropProviderRegistry420.Provider memory p = providers.provider(providerId);
        if (!p.active) return false;
        return I420ISAdapter(p.adapter).supportsDomain(domainId);
    }
}
