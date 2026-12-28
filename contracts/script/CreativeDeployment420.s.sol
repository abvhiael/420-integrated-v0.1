// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "../src/creative/core/CreativeProtocolRegistry420.sol";
import "../src/creative/core/CreatorProfileRegistry420.sol";
import "../src/creative/music/WorkRegistry420.sol";
import "../src/creative/music/RecordingRegistry420.sol";
import "../src/creative/rights/ContributorRegistry420.sol";
import "../src/creative/rights/RightsRegistry420.sol";
import "../src/creative/rights/AuthorizationRegistry420.sol";
import "../src/creative/rights/LicenseRegistry420.sol";
import "../src/creative/economics/RoyaltyScheduleRegistry420.sol";
import "../src/creative/economics/RoyaltyVault420.sol";
import "../src/creative/economics/RoyaltyRouter420.sol";
import "../src/creative/catalog/CatalogRegistry420.sol";
import "../src/creative/catalog/CatalogMetadataRegistry420.sol";
import "../src/creative/media/MediaManifestRegistry420.sol";
import "../src/creative/media/StorageSourceRegistry420.sol";
import "../src/creative/media/PlaybackResolver420.sol";
import "../src/creative/media/PlaybackAccounting420.sol";
import "../src/creative/economics/StreamingSettlementEpoch420.sol";
import "../src/creative/economics/StreamingRevenueAllocator420.sol";
import "../src/creative/economics/StreamingRoyaltySettlement420.sol";
import "../src/creative/economics/HzStreamEconomicsPlan420.sol";

/// @notice Deployment and governance-call plan; no embedded private keys or implicit governance powers.
/// @dev Execute deployment on the intended chain, then submit the returned calls through the real timelock.
/// The caller must verify the configured release manifest commitment and chain before executing.
library CreativeDeployment420 {
    struct Kernel {
        CreativeProtocolRegistry420 protocol;
        CreatorProfileRegistry420 profiles;
        WorkRegistry420 works;
        RecordingRegistry420 recordings;
        ContributorRegistry420 contributors;
        RightsRegistry420 rights;
        AuthorizationRegistry420 authorization;
        LicenseRegistry420 licenses;
        RoyaltyScheduleRegistry420 schedules;
        RoyaltyVault420 vault;
        RoyaltyRouter420 router;
        CatalogRegistry420 catalog;
        CatalogMetadataRegistry420 metadata;
        MediaManifestRegistry420 manifests;
        StorageSourceRegistry420 sources;
        PlaybackResolver420 resolver;
        PlaybackAccounting420 playback;
        StreamingSettlementEpoch420 streamEpoch;
        StreamingRevenueAllocator420 streamAllocator;
        StreamingRoyaltySettlement420 streamSettlement;
    }
    struct GovernanceCall { address target; bytes data; }

    function deploy(address governance, address treasury) internal returns (Kernel memory k) {
        if (governance.code.length == 0 || treasury == address(0)) revert CreativeErrors420.InvalidSource();
        k.protocol = new CreativeProtocolRegistry420(governance);
        k.profiles = new CreatorProfileRegistry420(governance);
        k.works = new WorkRegistry420(governance, address(k.profiles));
        k.recordings = new RecordingRegistry420(governance, address(k.profiles), address(k.works));
        k.contributors = new ContributorRegistry420(address(k.profiles), address(k.works), address(k.recordings));
        k.rights = new RightsRegistry420(governance, address(k.profiles), address(k.works), address(k.recordings));
        k.authorization = new AuthorizationRegistry420(governance, address(k.profiles), address(k.works), address(k.recordings));
        k.licenses = new LicenseRegistry420(governance, address(k.profiles), address(k.recordings));
        k.schedules = new RoyaltyScheduleRegistry420(governance);
        k.vault = new RoyaltyVault420(governance, address(k.rights), address(k.profiles), treasury);
        k.router = new RoyaltyRouter420(governance, address(k.recordings), address(k.schedules), address(k.vault));
        k.catalog = new CatalogRegistry420(address(k.profiles), address(k.recordings));
        k.metadata = new CatalogMetadataRegistry420(address(k.profiles), address(k.catalog));
        k.manifests = new MediaManifestRegistry420(address(k.recordings), address(k.profiles));
        k.sources = new StorageSourceRegistry420(address(k.recordings), address(k.profiles));
        k.resolver = new PlaybackResolver420(address(k.manifests), address(k.sources), address(k.catalog));
        k.playback = new PlaybackAccounting420(governance, address(k.recordings), address(k.resolver));
        k.streamEpoch = new StreamingSettlementEpoch420(governance, address(k.playback));
        k.streamAllocator = new StreamingRevenueAllocator420(address(k.streamEpoch), address(k.playback));
        k.streamSettlement = new StreamingRoyaltySettlement420(address(k.streamAllocator), address(k.router));
    }

    function modules(Kernel memory k) internal pure returns (bytes32[20] memory keys, address[20] memory implementations) {
        keys[0] = keccak256("CREATIVE_PROTOCOL_REGISTRY"); implementations[0] = address(k.protocol);
        keys[1] = keccak256("CREATOR_PROFILE_REGISTRY"); implementations[1] = address(k.profiles);
        keys[2] = keccak256("WORK_REGISTRY"); implementations[2] = address(k.works);
        keys[3] = keccak256("RECORDING_REGISTRY"); implementations[3] = address(k.recordings);
        keys[4] = keccak256("CONTRIBUTOR_REGISTRY"); implementations[4] = address(k.contributors);
        keys[5] = keccak256("RIGHTS_REGISTRY"); implementations[5] = address(k.rights);
        keys[6] = keccak256("AUTHORIZATION_REGISTRY"); implementations[6] = address(k.authorization);
        keys[7] = keccak256("LICENSE_REGISTRY"); implementations[7] = address(k.licenses);
        keys[8] = keccak256("ROYALTY_SCHEDULE_REGISTRY"); implementations[8] = address(k.schedules);
        keys[9] = keccak256("ROYALTY_VAULT"); implementations[9] = address(k.vault);
        keys[10] = keccak256("ROYALTY_ROUTER"); implementations[10] = address(k.router);
        keys[11] = keccak256("CATALOG_REGISTRY"); implementations[11] = address(k.catalog);
        keys[12] = keccak256("CATALOG_METADATA_REGISTRY"); implementations[12] = address(k.metadata);
        keys[13] = keccak256("MEDIA_MANIFEST_REGISTRY"); implementations[13] = address(k.manifests);
        keys[14] = keccak256("STORAGE_SOURCE_REGISTRY"); implementations[14] = address(k.sources);
        keys[15] = keccak256("PLAYBACK_RESOLVER"); implementations[15] = address(k.resolver);
        keys[16] = keccak256("PLAYBACK_ACCOUNTING"); implementations[16] = address(k.playback);
        keys[17] = keccak256("STREAMING_SETTLEMENT_EPOCH"); implementations[17] = address(k.streamEpoch);
        keys[18] = keccak256("STREAMING_REVENUE_ALLOCATOR"); implementations[18] = address(k.streamAllocator);
        keys[19] = keccak256("STREAMING_ROYALTY_SETTLEMENT"); implementations[19] = address(k.streamSettlement);
    }

    function governanceCalls(Kernel memory k, bytes32 manifestHash)
        internal pure returns (GovernanceCall[] memory calls)
    {
        if (manifestHash == bytes32(0)) revert CreativeErrors420.InvalidId();
        calls = new GovernanceCall[](34);
        calls[0] = GovernanceCall(address(k.works), abi.encodeCall(k.works.setRightsRegistry, (address(k.rights))));
        calls[1] = GovernanceCall(address(k.recordings), abi.encodeCall(k.recordings.configureDependencies, (address(k.rights), address(k.authorization))));
        calls[2] = GovernanceCall(address(k.rights), abi.encodeCall(k.rights.setRoyaltyAccounting, (address(k.vault))));
        calls[3] = GovernanceCall(address(k.authorization), abi.encodeCall(k.authorization.setLicenseRegistry, (address(k.licenses))));
        calls[4] = GovernanceCall(address(k.licenses), abi.encodeCall(k.licenses.setRoyaltyRouter, (address(k.router))));
        calls[5] = GovernanceCall(address(k.vault), abi.encodeCall(k.vault.setRoyaltyRouter, (address(k.router))));
        calls[6] = GovernanceCall(address(k.router), abi.encodeCall(k.router.setSettlementSource, (address(k.licenses), true)));
        calls[7] = GovernanceCall(address(k.router), abi.encodeCall(k.router.bindStreamingSettlement, (address(k.streamSettlement))));
        calls[8] = GovernanceCall(address(k.router), abi.encodeCall(k.router.setSettlementSource, (address(k.streamSettlement), true)));
        calls[9] = GovernanceCall(address(k.schedules), abi.encodeCall(k.schedules.registerSchedule, (RecordingClass.ORIGINAL, RevenueType.STREAM, HzStreamEconomicsPlan420.originalSchedule())));
        calls[10] = GovernanceCall(address(k.schedules), abi.encodeCall(k.schedules.registerSchedule, (RecordingClass.REMIX, RevenueType.STREAM, HzStreamEconomicsPlan420.remixSchedule())));
        calls[11] = GovernanceCall(address(k.schedules), abi.encodeCall(k.schedules.registerSchedule, (RecordingClass.ORIGINAL, RevenueType.DIRECT_SALE, HzStreamEconomicsPlan420.nativePurchaseSchedule(RecordingClass.ORIGINAL, RevenueType.DIRECT_SALE))));
        calls[12] = GovernanceCall(address(k.schedules), abi.encodeCall(k.schedules.registerSchedule, (RecordingClass.ORIGINAL, RevenueType.REMIX_LICENSE, HzStreamEconomicsPlan420.nativePurchaseSchedule(RecordingClass.ORIGINAL, RevenueType.REMIX_LICENSE))));
        calls[13] = GovernanceCall(address(k.schedules), abi.encodeCall(k.schedules.registerSchedule, (RecordingClass.REMIX, RevenueType.DIRECT_SALE, HzStreamEconomicsPlan420.nativePurchaseSchedule(RecordingClass.REMIX, RevenueType.DIRECT_SALE))));
        (bytes32[20] memory keys, address[20] memory implementations) = modules(k);
        for (uint256 i; i < keys.length; ++i) {
            calls[i + 14] = GovernanceCall(
                address(k.protocol), abi.encodeCall(k.protocol.registerModule, (keys[i], implementations[i], uint32(1), manifestHash))
            );
        }
    }

    function verify(Kernel memory k, address governance, address treasury, bytes32 manifestHash) internal view {
        (bytes32[20] memory keys, address[20] memory implementations) = modules(k);
        for (uint256 i; i < keys.length; ++i) {
            require(implementations[i].code.length != 0, "missing runtime");
            require(k.protocol.resolveActiveModule(keys[i], 1, manifestHash) == implementations[i], "registry mismatch");
            for (uint256 j; j < i; ++j) require(implementations[j] != implementations[i], "duplicate module");
        }
        require(k.protocol.governanceTimelock() == governance, "protocol governance");
        require(k.profiles.governanceTimelock() == governance, "profiles governance");
        require(k.works.governanceTimelock() == governance, "works governance");
        require(k.recordings.governanceTimelock() == governance, "recordings governance");
        require(k.rights.governanceTimelock() == governance, "rights governance");
        require(k.authorization.governanceTimelock() == governance, "authorization governance");
        require(k.licenses.governanceTimelock() == governance, "licenses governance");
        require(k.schedules.governanceTimelock() == governance, "schedules governance");
        require(k.vault.governanceTimelock() == governance, "vault governance");
        require(k.router.governanceTimelock() == governance, "router governance");
        require(k.playback.governanceTimelock() == governance, "playback governance");
        require(address(k.works.creatorProfiles()) == address(k.profiles), "work profiles");
        require(address(k.recordings.creatorProfiles()) == address(k.profiles) && address(k.recordings.works()) == address(k.works), "recording dependencies");
        require(address(k.contributors.creatorProfiles()) == address(k.profiles) && address(k.contributors.works()) == address(k.works) && address(k.contributors.recordings()) == address(k.recordings), "contributor dependencies");
        require(address(k.rights.creatorProfiles()) == address(k.profiles) && address(k.rights.works()) == address(k.works) && address(k.rights.recordings()) == address(k.recordings), "rights dependencies");
        require(address(k.authorization.creatorProfiles()) == address(k.profiles) && address(k.authorization.works()) == address(k.works) && address(k.authorization.recordings()) == address(k.recordings), "authorization dependencies");
        require(address(k.licenses.creatorProfiles()) == address(k.profiles) && address(k.licenses.recordings()) == address(k.recordings), "license dependencies");
        require(k.vault.rightsRegistry() == address(k.rights) && address(k.vault.creatorProfiles()) == address(k.profiles) && k.vault.treasuryRecipient() == treasury, "vault dependencies");
        require(address(k.router.recordings()) == address(k.recordings) && address(k.router.schedules()) == address(k.schedules) && address(k.router.vault()) == address(k.vault), "router dependencies");
        require(address(k.catalog.creatorProfiles()) == address(k.profiles) && address(k.catalog.recordings()) == address(k.recordings), "catalog dependencies");
        require(address(k.metadata.creatorProfiles()) == address(k.profiles) && address(k.metadata.catalog()) == address(k.catalog), "metadata dependencies");
        require(address(k.manifests.creatorProfiles()) == address(k.profiles) && address(k.manifests.recordings()) == address(k.recordings), "manifest dependencies");
        require(address(k.sources.creatorProfiles()) == address(k.profiles) && address(k.sources.recordings()) == address(k.recordings), "storage dependencies");
        require(address(k.resolver.mediaManifests()) == address(k.manifests) && address(k.resolver.storageSources()) == address(k.sources) && address(k.resolver.catalog()) == address(k.catalog), "resolver dependencies");
        require(address(k.playback.recordings()) == address(k.recordings) && address(k.playback.resolver()) == address(k.resolver), "playback dependencies");
        require(k.works.rightsRegistry() == address(k.rights) && k.recordings.rightsRegistry() == address(k.rights) && k.recordings.authorizationRegistry() == address(k.authorization), "music wiring");
        require(k.rights.royaltyAccounting() == address(k.vault) && k.authorization.licenseRegistry() == address(k.licenses), "rights wiring");
        require(k.licenses.royaltyRouter() == address(k.router) && k.vault.royaltyRouter() == address(k.router), "royalty wiring");
        require(k.router.settlementSource(address(k.licenses)), "license settlement");
        require(k.streamEpoch.governanceTimelock() == governance && k.streamEpoch.playbackAccounting() == address(k.playback), "stream epoch");
        require(address(k.streamAllocator.settlements()) == address(k.streamEpoch) && address(k.streamAllocator.playbackAccounting()) == address(k.playback), "stream allocation");
        require(address(k.streamSettlement.allocator()) == address(k.streamAllocator) && address(k.streamSettlement.royaltyRouter()) == address(k.router), "stream settlement");
        require(k.router.streamingSettlement() == address(k.streamSettlement) && k.router.settlementSource(address(k.streamSettlement)), "stream authority");
        require(keccak256(abi.encode(k.schedules.schedule(RecordingClass.ORIGINAL, RevenueType.STREAM, 1))) == keccak256(abi.encode(HzStreamEconomicsPlan420.originalSchedule())), "original STREAM");
        require(keccak256(abi.encode(k.schedules.schedule(RecordingClass.REMIX, RevenueType.STREAM, 1))) == keccak256(abi.encode(HzStreamEconomicsPlan420.remixSchedule())), "remix STREAM");
        require(keccak256(abi.encode(k.schedules.schedule(RecordingClass.ORIGINAL, RevenueType.DIRECT_SALE, 1))) == keccak256(abi.encode(HzStreamEconomicsPlan420.nativePurchaseSchedule(RecordingClass.ORIGINAL, RevenueType.DIRECT_SALE))), "ORIGINAL DIRECT_SALE");
        require(keccak256(abi.encode(k.schedules.schedule(RecordingClass.ORIGINAL, RevenueType.REMIX_LICENSE, 1))) == keccak256(abi.encode(HzStreamEconomicsPlan420.nativePurchaseSchedule(RecordingClass.ORIGINAL, RevenueType.REMIX_LICENSE))), "ORIGINAL REMIX_LICENSE");
        require(keccak256(abi.encode(k.schedules.schedule(RecordingClass.REMIX, RevenueType.DIRECT_SALE, 1))) == keccak256(abi.encode(HzStreamEconomicsPlan420.nativePurchaseSchedule(RecordingClass.REMIX, RevenueType.DIRECT_SALE))), "REMIX DIRECT_SALE");
    }
}
