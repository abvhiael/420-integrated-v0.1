// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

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
import "../src/creative/media/MediaManifestRegistry420.sol";
import "../src/creative/media/StorageSourceRegistry420.sol";
import "../src/creative/media/PlaybackAccounting420.sol";
import "../src/creative/economics/StreamingSettlementEpoch420.sol";
import "../src/creative/economics/StreamingRevenueAllocator420.sol";
import "../src/creative/economics/StreamingRoyaltySettlement420.sol";
import "../src/creative/economics/HzStreamEconomicsPlan420.sol";

interface VmAcceptance420 {
    function deal(address who, uint256 newBalance) external;
    function prank(address msgSender) external;
    function warp(uint256 newTimestamp) external;
    function expectRevert(bytes4 revertData) external;
    function expectRevert(bytes calldata revertData) external;
}

contract CreativeKernelAcceptance420Test {
    VmAcceptance420 private constant vm =
        VmAcceptance420(address(uint160(uint256(keccak256("hevm cheat code")))));

    address private constant ALICE = address(0xA11CE);
    address private constant BOB = address(0xB0B);
    address private constant CAROL = address(0xCA201);
    address private constant PRODUCER = address(0xBEEF);
    address private constant REMIXER = address(0xCAFE);

    CreatorProfileRegistry420 profiles;
    WorkRegistry420 works;
    RecordingRegistry420 recordings;
    ContributorRegistry420 contributors;
    RightsRegistry420 rights;
    AuthorizationRegistry420 auth;
    LicenseRegistry420 licenses;
    RoyaltyScheduleRegistry420 schedules;
    RoyaltyVault420 vault;
    RoyaltyRouter420 router;

    CreatorId aliceId;
    CreatorId bobId;
    CreatorId carolId;
    CreatorId producerId;
    CreatorId remixerId;

    function setUp() public {
        profiles = new CreatorProfileRegistry420(address(this));
        works = new WorkRegistry420(address(this), address(profiles));
        recordings = new RecordingRegistry420(address(this), address(profiles), address(works));
        contributors = new ContributorRegistry420(address(profiles), address(works), address(recordings));
        rights = new RightsRegistry420(address(this), address(profiles), address(works), address(recordings));
        auth = new AuthorizationRegistry420(address(this), address(profiles), address(works), address(recordings));
        licenses = new LicenseRegistry420(address(this), address(profiles), address(recordings));
        schedules = new RoyaltyScheduleRegistry420(address(this));
        vault = new RoyaltyVault420(address(this), address(rights), address(profiles), address(this));
        router = new RoyaltyRouter420(address(this), address(recordings), address(schedules), address(vault));

        works.setRightsRegistry(address(rights));
        recordings.configureDependencies(address(rights), address(auth));
        rights.setRoyaltyAccounting(address(vault));
        auth.setLicenseRegistry(address(licenses));
        licenses.setRoyaltyRouter(address(router));
        vault.setRoyaltyRouter(address(router));
        router.setSettlementSource(address(this), true);
        router.setSettlementSource(address(licenses), true);

        vm.prank(ALICE);
        aliceId = profiles.createProfile(IdentityType.ARTIST_PROJECT, keccak256("alice"));
        vm.prank(BOB);
        bobId = profiles.createProfile(IdentityType.INDIVIDUAL, keccak256("bob"));
        vm.prank(CAROL);
        carolId = profiles.createProfile(IdentityType.INDIVIDUAL, keccak256("carol"));
        vm.prank(PRODUCER);
        producerId = profiles.createProfile(IdentityType.INDIVIDUAL, keccak256("producer"));
        vm.prank(REMIXER);
        remixerId = profiles.createProfile(IdentityType.ARTIST_PROJECT, keccak256("remixer"));

        vm.deal(address(this), 10_000 ether);
        vm.deal(ALICE, 1_000 ether);
        vm.deal(BOB, 1_000 ether);
        vm.deal(CAROL, 1_000 ether);
        vm.deal(PRODUCER, 1_000 ether);
        vm.deal(REMIXER, 1_000 ether);
    }

    function testContributorAcceptanceIsPartOfEndToEndFixture() public {
        WorkId workId = _createActiveWorkWithContributors();
        RecordingId recordingId = _createActiveOriginalWithContributors(workId);
        require(WorkId.unwrap(workId) != 0, "work missing");
        require(RecordingId.unwrap(recordingId) != 0, "recording missing");
    }

    function testRejects9999BasisPointInitialSplit() public {
        WorkId workId = _registerWorkOnly();
        uint256[] memory holders = _twoHolders(CreatorId.unwrap(aliceId), CreatorId.unwrap(bobId));
        uint16[] memory split = _twoBps(6000, 3999);
        vm.expectRevert(abi.encodeWithSelector(CreativeErrors420.InvalidSplitTotal.selector, uint256(9999)));
        vm.prank(ALICE);
        rights.proposeInitialSplit(CreativeAssetType.WORK, WorkId.unwrap(workId), holders, split);
    }

    function testRejects10001BasisPointInitialSplit() public {
        WorkId workId = _registerWorkOnly();
        uint256[] memory holders = _twoHolders(CreatorId.unwrap(aliceId), CreatorId.unwrap(bobId));
        uint16[] memory split = _twoBps(6000, 4001);
        vm.expectRevert(abi.encodeWithSelector(CreativeErrors420.InvalidSplitTotal.selector, uint256(10001)));
        vm.prank(ALICE);
        rights.proposeInitialSplit(CreativeAssetType.WORK, WorkId.unwrap(workId), holders, split);
    }

    function testFinalizedSplitCannotBeWholesaleReplacedOrDiluted() public {
        WorkId workId = _createActiveWorkWithContributors();
        uint256[] memory holders = new uint256[](1);
        uint16[] memory split = new uint16[](1);
        holders[0] = CreatorId.unwrap(aliceId);
        split[0] = 10_000;

        vm.expectRevert(CreativeErrors420.SplitAlreadyFinalized.selector);
        vm.prank(ALICE);
        rights.proposeInitialSplit(CreativeAssetType.WORK, WorkId.unwrap(workId), holders, split);

        bytes32 workKey = CreativeAssetKeys420.key(CreativeAssetType.WORK, WorkId.unwrap(workId));
        require(rights.currentShare(workKey, CreatorId.unwrap(aliceId)) == 6000, "alice diluted");
        require(rights.currentShare(workKey, CreatorId.unwrap(bobId)) == 4000, "bob diluted");
        require(rights.rightsVersion(workKey) == 1, "rights version changed");
    }

    function testRightsTransferCheckpointsOldAccrualAndAdvancesRightsVersion() public {
        WorkId workId = _createActiveWorkWithContributors();
        RecordingId originalId = _createActiveOriginalWithContributors(workId);
        _registerOriginalDirectSaleSchedule();

        bytes32 recordingKey = CreativeAssetKeys420.key(CreativeAssetType.RECORDING, RecordingId.unwrap(originalId));
        require(rights.rightsVersion(recordingKey) == 1, "initial rights version");

        router.route{value: 100 ether}(originalId, RevenueType.DIRECT_SALE, keccak256("pre-transfer-sale"));
        require(vault.pending(recordingKey, CreatorId.unwrap(aliceId)) == 59.5 ether, "alice pre-transfer accrual");
        require(vault.pending(recordingKey, CreatorId.unwrap(carolId)) == 0, "carol inherited old accrual");

        vm.prank(ALICE);
        uint256 transferId = rights.proposeTransfer(
            CreativeAssetType.RECORDING,
            RecordingId.unwrap(originalId),
            CreatorId.unwrap(aliceId),
            CreatorId.unwrap(carolId),
            1000,
            0
        );
        vm.prank(CAROL);
        rights.acceptTransfer(transferId);

        require(rights.rightsVersion(recordingKey) == 2, "rights version did not advance");
        require(rights.shareAt(recordingKey, 1, CreatorId.unwrap(aliceId)) == 7000, "v1 alice wrong");
        require(rights.shareAt(recordingKey, 1, CreatorId.unwrap(producerId)) == 3000, "v1 producer wrong");
        require(rights.shareAt(recordingKey, 1, CreatorId.unwrap(carolId)) == 0, "v1 carol wrong");
        require(rights.shareAt(recordingKey, 2, CreatorId.unwrap(aliceId)) == 6000, "v2 alice wrong");
        require(rights.shareAt(recordingKey, 2, CreatorId.unwrap(producerId)) == 3000, "v2 producer wrong");
        require(rights.shareAt(recordingKey, 2, CreatorId.unwrap(carolId)) == 1000, "v2 carol wrong");

        require(vault.pending(recordingKey, CreatorId.unwrap(aliceId)) == 59.5 ether, "old alice accrual moved");
        require(vault.pending(recordingKey, CreatorId.unwrap(carolId)) == 0, "carol received historic accrual");

        router.route{value: 100 ether}(originalId, RevenueType.DIRECT_SALE, keccak256("post-transfer-sale"));
        require(vault.pending(recordingKey, CreatorId.unwrap(aliceId)) == 110.5 ether, "alice post-transfer accrual");
        require(vault.pending(recordingKey, CreatorId.unwrap(producerId)) == 51 ether, "producer post-transfer accrual");
        require(vault.pending(recordingKey, CreatorId.unwrap(carolId)) == 8.5 ether, "carol future accrual");
    }

    function testSettlementReplayIsRejected() public {
        WorkId workId = _createActiveWorkWithContributors();
        RecordingId originalId = _createActiveOriginalWithContributors(workId);
        _registerOriginalDirectSaleSchedule();
        bytes32 settlementId = keccak256("same-settlement");

        router.route{value: 1 ether}(originalId, RevenueType.DIRECT_SALE, settlementId);
        vm.expectRevert(abi.encodeWithSelector(CreativeErrors420.RevenueAlreadyProcessed.selector, settlementId));
        router.route{value: 1 ether}(originalId, RevenueType.DIRECT_SALE, settlementId);
    }

    function testExpiredLicenseOfferCannotBeAccepted() public {
        WorkId workId = _createActiveWorkWithContributors();
        RecordingId originalId = _createActiveOriginalWithContributors(workId);
        uint64 expiry = uint64(block.timestamp + 1);

        vm.prank(ALICE);
        uint256 offerId = licenses.createRecordingOffer(
            originalId,
            CreativePermissions420.CREATE_REMIX | CreativePermissions420.USE_MASTER
                | CreativePermissions420.COMMERCIALIZE,
            0,
            0,
            expiry,
            0,
            keccak256("expiring-license")
        );
        vm.warp(uint256(expiry) + 1);

        vm.expectRevert(CreativeErrors420.LicenseExpired.selector);
        vm.prank(REMIXER);
        licenses.acceptOffer(offerId, remixerId);
    }

    function testExhaustedLicenseOfferCannotIssueAgain() public {
        WorkId workId = _createActiveWorkWithContributors();
        RecordingId originalId = _createActiveOriginalWithContributors(workId);

        vm.prank(ALICE);
        uint256 offerId = licenses.createRecordingOffer(
            originalId,
            CreativePermissions420.CREATE_REMIX | CreativePermissions420.USE_MASTER
                | CreativePermissions420.COMMERCIALIZE,
            0,
            0,
            0,
            1,
            keccak256("one-license-only")
        );

        vm.prank(REMIXER);
        licenses.acceptOffer(offerId, remixerId);

        vm.expectRevert(CreativeErrors420.LicenseExhausted.selector);
        vm.prank(CAROL);
        licenses.acceptOffer(offerId, carolId);
    }

    function testDerivativeActivationRequiresSourceAuthorization() public {
        WorkId workId = _createActiveWorkWithContributors();
        RecordingId originalId = _createActiveOriginalWithContributors(workId);
        RecordingId remixId = _registerRemixWithFinalizedRights(workId, originalId, remixerId, REMIXER);

        vm.expectRevert(CreativeErrors420.MissingAuthorization.selector);
        vm.prank(REMIXER);
        recordings.activateRecording(remixId, LicenseId.wrap(0));
    }

    function testExpiredIssuedLicenseCannotActivateDerivative() public {
        WorkId workId = _createActiveWorkWithContributors();
        RecordingId originalId = _createActiveOriginalWithContributors(workId);
        uint64 expiry = uint64(block.timestamp + 10);

        vm.prank(ALICE);
        uint256 offerId = licenses.createRecordingOffer(
            originalId,
            CreativePermissions420.CREATE_REMIX | CreativePermissions420.USE_MASTER
                | CreativePermissions420.COMMERCIALIZE,
            0,
            0,
            expiry,
            1,
            keccak256("expiring-issued-license")
        );
        vm.prank(REMIXER);
        LicenseId licenseId = licenses.acceptOffer(offerId, remixerId);
        RecordingId remixId = _registerRemixWithFinalizedRights(workId, originalId, remixerId, REMIXER);

        vm.warp(uint256(expiry) + 1);
        vm.expectRevert(CreativeErrors420.MissingAuthorization.selector);
        vm.prank(REMIXER);
        recordings.activateRecording(remixId, licenseId);
    }

    function testOneKiefRoundingRemainderGoesToCurrentRecordingNotTreasury() public {
        WorkId workId = _createActiveWorkWithContributors();
        RecordingId originalId = _createActiveOriginalWithContributors(workId);
        _registerOriginalDirectSaleSchedule();

        router.route{value: 1}(originalId, RevenueType.DIRECT_SALE, keccak256("one-kief"));

        bytes32 workKey = CreativeAssetKeys420.key(CreativeAssetType.WORK, WorkId.unwrap(workId));
        bytes32 recordingKey = CreativeAssetKeys420.key(CreativeAssetType.RECORDING, RecordingId.unwrap(originalId));
        require(vault.pool(workKey).totalReceived == 0, "work received rounded kief");
        require(vault.treasuryClaimable() == 0, "treasury captured dust");
        require(vault.pool(recordingKey).totalReceived == 1, "current did not receive remainder");
    }

    function testForeignWorkVersionCannotBeRegistered() public {
        WorkId workId = _createActiveWorkWithContributors();
        vm.expectRevert(CreativeErrors420.Unauthorized.selector);
        vm.prank(REMIXER);
        works.registerWork(remixerId, workId, keccak256("stolen"), keccak256("meta"), keccak256("prov"),
            ProvenanceClass.EXTERNAL_DECLARED, RightsStatus.RIGHTS_DECLARED);
    }

    function testOfferWithdrawalAndLicenseTerminationFailClosed() public {
        WorkId workId = _createActiveWorkWithContributors();
        RecordingId original = _createActiveOriginalWithContributors(workId);
        uint256 mask = CreativePermissions420.CREATE_REMIX | CreativePermissions420.USE_MASTER | CreativePermissions420.COMMERCIALIZE;
        vm.prank(ALICE);
        uint256 offerId = licenses.createRecordingOffer(original, mask, 0, 0, 0, 0, keccak256("terms"));
        vm.prank(REMIXER);
        LicenseId l = licenses.acceptOffer(offerId, remixerId);
        require(auth.canCreateDerivative(remixerId, workId, original, RecordingClass.REMIX, l), "valid grant rejected");
        require(!auth.canCreateDerivative(carolId, workId, original, RecordingClass.REMIX, l), "cross-actor reuse");
        vm.prank(ALICE);
        licenses.withdrawOffer(offerId);
        require(auth.canCreateDerivative(remixerId, workId, original, RecordingClass.REMIX, l), "withdrawal terminated existing grant");
        vm.expectRevert(CreativeErrors420.NotFound.selector);
        vm.prank(CAROL);
        licenses.acceptOffer(offerId, carolId);
        vm.expectRevert(CreativeErrors420.Unauthorized.selector);
        vm.prank(CAROL);
        licenses.terminateLicense(l, keccak256("unauthorized"));
        vm.prank(REMIXER);
        licenses.terminateLicense(l, keccak256("surrender"));
        require(!auth.canCreateDerivative(remixerId, workId, original, RecordingClass.REMIX, l), "revoked grant reused");
        require(!licenses.hasPermissions(LicenseId.wrap(0), remixerId, CreativeAssetType.RECORDING, RecordingId.unwrap(original), 0), "empty grant");
    }

    function testExpiredTransferReservationCanBeReleased() public {
        WorkId workId = _createActiveWorkWithContributors();
        uint64 expiry = uint64(block.timestamp + 1);
        vm.prank(ALICE);
        uint256 id = rights.proposeTransfer(CreativeAssetType.WORK, WorkId.unwrap(workId), CreatorId.unwrap(aliceId), CreatorId.unwrap(carolId), 6000, expiry);
        vm.warp(expiry);
        vm.expectRevert(CreativeErrors420.TransferNotPending.selector);
        vm.prank(CAROL);
        rights.acceptTransfer(id);
        rights.cancelTransfer(id);
        vm.prank(ALICE);
        rights.proposeTransfer(CreativeAssetType.WORK, WorkId.unwrap(workId), CreatorId.unwrap(aliceId), CreatorId.unwrap(carolId), 6000, 0);
    }

    function testTrainingPermissionCannotAuthorizeTransformation() public {
        WorkId workId = _createActiveWorkWithContributors();
        RecordingId original = _createActiveOriginalWithContributors(workId);
        vm.prank(ALICE);
        auth.setPolicy(CreativeAssetType.WORK, WorkId.unwrap(workId), PolicyPreset.CUSTOM,
            CreativePermissions420.AI_TRANSFORM | CreativePermissions420.COMMERCIALIZE, 0, 0, 0, keccak256("work-transform"));
        vm.prank(ALICE);
        auth.setPolicy(CreativeAssetType.RECORDING, RecordingId.unwrap(original), PolicyPreset.CUSTOM,
            CreativePermissions420.USE_MASTER | CreativePermissions420.COMMERCIALIZE, CreativePermissions420.AI_TRANSFORM, 0, 0, keccak256("training-only"));
        require(auth.hasCreativeTrainingDeclaration(CreativeAssetType.RECORDING, RecordingId.unwrap(original), CreativePermissions420.AI_TRANSFORM), "training not available");
        require(!auth.canCreateDerivative(remixerId, workId, original, RecordingClass.AI_DERIVATIVE, LicenseId.wrap(0)), "training reused as transformation");
        vm.prank(ALICE);
        auth.revokePolicy(CreativeAssetType.RECORDING, RecordingId.unwrap(original));
        require(!auth.hasCreativeTrainingDeclaration(CreativeAssetType.RECORDING, RecordingId.unwrap(original), CreativePermissions420.AI_TRANSFORM), "revoked training");
    }

    function testDistributionRequiresOwnerOrSpecificLiveLicense() public {
        WorkId workId = _createActiveWorkWithContributors();
        RecordingId original = _createActiveOriginalWithContributors(workId);
        require(recordings.canDistribute(original, aliceId, LicenseId.wrap(0)), "owner denied");
        require(!recordings.canDistribute(original, remixerId, LicenseId.wrap(0)), "unlicensed distribution");
        vm.prank(ALICE);
        uint256 offerId = licenses.createRecordingOffer(original, CreativePermissions420.DISTRIBUTE | CreativePermissions420.COMMERCIALIZE, 0, 0, 0, 0, keccak256("distribution"));
        vm.prank(REMIXER);
        LicenseId l = licenses.acceptOffer(offerId, remixerId);
        require(recordings.canDistribute(original, remixerId, l), "license denied");
        require(!recordings.canDistribute(original, carolId, l), "cross-actor distribution");
        vm.prank(REMIXER);
        licenses.terminateLicense(l, keccak256("revoked"));
        require(!recordings.canDistribute(original, remixerId, l), "revocation bypass");
    }

    function testScopedVoiceConsentCannotBeReusedForDifferentActorPurposeOrRequest() public {
        bytes32 scope = keccak256("canonical-request-A");
        uint64 expiry = uint64(block.timestamp + 100);
        vm.expectRevert(CreativeErrors420.MissingAuthorization.selector);
        vm.prank(ALICE);
        auth.grantScopedConsent(aliceId, remixerId, AuthorizationRegistry420.ConsentPurpose.VOICE_PERSONA,
            scope, keccak256("consent-terms"), 0, expiry);
        vm.expectRevert(CreativeErrors420.Unauthorized.selector);
        vm.prank(ALICE);
        auth.bindConsentSubject(aliceId, keccak256("verified-performer"));
        auth.bindConsentSubject(aliceId, keccak256("verified-performer"));
        vm.expectRevert(CreativeErrors420.InvalidPermissionMask.selector);
        vm.prank(ALICE);
        auth.grantScopedConsent(aliceId, remixerId, AuthorizationRegistry420.ConsentPurpose.AI_TRAINING,
            scope, keccak256("training"), 0, expiry);
        vm.prank(ALICE);
        uint256 id = auth.grantScopedConsent(aliceId, remixerId, AuthorizationRegistry420.ConsentPurpose.VOICE_PERSONA,
            scope, keccak256("consent-terms"), 0, expiry);
        require(auth.hasScopedConsent(id, aliceId, remixerId, AuthorizationRegistry420.ConsentPurpose.VOICE_PERSONA, scope), "valid consent denied");
        require(!auth.hasScopedConsent(id, aliceId, carolId, AuthorizationRegistry420.ConsentPurpose.VOICE_PERSONA, scope), "actor replay");
        require(!auth.hasScopedConsent(id, aliceId, remixerId, AuthorizationRegistry420.ConsentPurpose.AI_TRAINING, scope), "purpose replay");
        require(!auth.hasScopedConsent(id, aliceId, remixerId, AuthorizationRegistry420.ConsentPurpose.VOICE_PERSONA, keccak256("request-B")), "scope replay");
        vm.expectRevert(CreativeErrors420.Unauthorized.selector);
        vm.prank(CAROL);
        auth.revokeScopedConsent(id);
        vm.prank(ALICE);
        auth.revokeScopedConsent(id);
        require(!auth.hasScopedConsent(id, aliceId, remixerId, AuthorizationRegistry420.ConsentPurpose.VOICE_PERSONA, scope), "revoked consent");
        vm.prank(ALICE);
        uint256 second = auth.grantScopedConsent(aliceId, remixerId, AuthorizationRegistry420.ConsentPurpose.VOICE_PERSONA,
            scope, keccak256("consent-terms-2"), 0, expiry);
        auth.unbindConsentSubject(aliceId);
        require(!auth.hasScopedConsent(second, aliceId, remixerId, AuthorizationRegistry420.ConsentPurpose.VOICE_PERSONA, scope), "identity revocation bypass");
        vm.prank(ALICE);
        id = auth.grantScopedConsent(aliceId, remixerId, AuthorizationRegistry420.ConsentPurpose.REFERENCE_AUDIO,
            scope, keccak256("reference-terms"), 0, expiry);
        vm.warp(expiry);
        require(!auth.hasScopedConsent(id, aliceId, remixerId, AuthorizationRegistry420.ConsentPurpose.REFERENCE_AUDIO, scope), "expired consent");
    }

    function testPublishedRecordingPlaybackLifecycle() public {
        RecordingId id = _createActiveOriginalWithContributors(_createActiveWorkWithContributors());
        CatalogRegistry420 catalog = new CatalogRegistry420(address(profiles), address(recordings));
        MediaManifestRegistry420 media = new MediaManifestRegistry420(address(recordings), address(profiles));
        StorageSourceRegistry420 sources = new StorageSourceRegistry420(address(recordings), address(profiles));
        PlaybackResolver420 resolver = new PlaybackResolver420(address(media), address(sources), address(catalog));
        PlaybackAccounting420 accounting = new PlaybackAccounting420(address(this), address(recordings), address(resolver));
        accounting.setAttestor(address(this), true);
        accounting.setSubmitter(address(this), true);
        vm.prank(ALICE);
        uint256 releaseId = catalog.createRelease(aliceId, CatalogRegistry420.ReleaseType.SINGLE, keccak256("metadata"), keccak256("art"));
        vm.prank(ALICE); catalog.addTrack(releaseId, id);
        vm.prank(ALICE); media.publishMediaManifest(id, keccak256("media-manifest"), keccak256("master-original"), keccak256("tech"),
            keccak256("locator"), keccak256("recording-prov"), 60000);
        vm.prank(ALICE); uint64 sourceId = sources.addSource(id, keccak256("storage"), keccak256("locator"), keccak256("master-original"), keccak256("proof"), 1);
        vm.expectRevert(CreativeErrors420.MissingAuthorization.selector);
        resolver.resolvePublished(releaseId, id);
        vm.prank(ALICE); catalog.publishRelease(releaseId);
        require(resolver.resolvePublished(releaseId, id).sourceId == sourceId, "published source");
        bytes32 session = keccak256("real session");
        accounting.openSession(session, keccak256("listener"), releaseId, id);
        vm.warp(block.timestamp + 30);
        accounting.closeSession(session, 30000);
        bytes32[] memory ids = new bytes32[](1); ids[0] = session;
        accounting.submitQualifiedEvents(keccak256("batch"), uint64(block.timestamp / 1 days + 1), keccak256(abi.encode(ids)), ids);
        require(accounting.lifetimeAggregate(id).playCount == 1, "qualified play");
        vm.prank(ALICE); sources.updateSourceState(id, sourceId, StorageSourceRegistry420.SourceState.UNAVAILABLE, keccak256("offline"));
        vm.expectRevert(CreativeErrors420.NotFound.selector); resolver.resolvePublished(releaseId, id);
        vm.prank(ALICE); catalog.withdrawRelease(releaseId);
        vm.expectRevert(CreativeErrors420.MissingAuthorization.selector); resolver.resolvePublished(releaseId, id);
    }

    function testFractionalRightsTransfersClaimsAndConservation() public {
        RecordingId id = _createActiveOriginalWithContributors(_createActiveWorkWithContributors());
        _registerOriginalDirectSaleSchedule();
        bytes32 key = CreativeAssetKeys420.key(CreativeAssetType.RECORDING, RecordingId.unwrap(id));
        uint256 scale = vault.ACC_SCALE();
        router.route{value: 1}(id, RevenueType.DIRECT_SALE, keccak256("rounding1"));
        vm.prank(ALICE);
        uint256 transfer = rights.proposeTransfer(CreativeAssetType.RECORDING, RecordingId.unwrap(id),
            CreatorId.unwrap(aliceId), CreatorId.unwrap(carolId), 3000, 0);
        vm.prank(CAROL); rights.acceptTransfer(transfer);
        router.route{value: 1}(id, RevenueType.DIRECT_SALE, keccak256("rounding2"));
        require(vault.scaledEntitlement(key, CreatorId.unwrap(aliceId)) == 11 * scale / 10, "alice exact fraction");
        require(vault.scaledEntitlement(key, CreatorId.unwrap(producerId)) == 6 * scale / 10, "producer exact fraction");
        require(vault.scaledEntitlement(key, CreatorId.unwrap(carolId)) == 3 * scale / 10, "carol exact fraction");
        vm.prank(ALICE);
        require(vault.claim(key, aliceId, payable(ALICE)) == 1, "claim whole wei");
        vm.prank(ALICE);
        require(vault.claim(key, aliceId, payable(ALICE)) == 0, "no replay");
        vm.prank(CAROL);
        transfer = rights.proposeTransfer(CreativeAssetType.RECORDING, RecordingId.unwrap(id),
            CreatorId.unwrap(carolId), CreatorId.unwrap(aliceId), 3000, 0);
        vm.prank(ALICE); rights.acceptTransfer(transfer);
        for (uint256 i; i < 8; ++i) {
            router.route{value: 1}(id, RevenueType.DIRECT_SALE, keccak256(abi.encode("rounding3", i)));
        }
        vm.prank(ALICE);
        require(vault.claim(key, aliceId, payable(ALICE)) == 5, "fraction carried");
        vm.prank(PRODUCER);
        require(vault.claim(key, producerId, payable(PRODUCER)) == 3, "producer whole entitlement");
        require(vault.poolPaid(key) == 9 && vault.accountedBalance() == 1, "one wei fraction retained");
        uint256 fractions = vault.scaledEntitlement(key, CreatorId.unwrap(aliceId))
            + vault.scaledEntitlement(key, CreatorId.unwrap(producerId))
            + vault.scaledEntitlement(key, CreatorId.unwrap(carolId));
        require(fractions == scale && address(vault).balance == 1, "exact scaled conservation");
    }

    function testRejectedClaimAndUnauthorizedAccountingCannotConsumeFunds() public {
        RecordingId id = _createActiveOriginalWithContributors(_createActiveWorkWithContributors());
        _registerOriginalDirectSaleSchedule();
        router.route{value: 100 ether}(id, RevenueType.DIRECT_SALE, keccak256("claim-source"));
        bytes32 key = CreativeAssetKeys420.key(CreativeAssetType.RECORDING, RecordingId.unwrap(id));
        HZR05RejectingRecipient bad = new HZR05RejectingRecipient();
        vm.expectRevert(CreativeErrors420.TransferFailed.selector);
        vm.prank(ALICE); vault.claim(key, aliceId, payable(address(bad)));
        require(vault.pending(key, CreatorId.unwrap(aliceId)) == 59.5 ether, "failed claim lost funds");
        require(vault.poolPaid(key) == 0 && vault.accountedBalance() == 100 ether, "failed claim altered ledger");
        vm.expectRevert(CreativeErrors420.Unauthorized.selector);
        vm.prank(BOB); vault.claim(key, aliceId, payable(BOB));
        vm.expectRevert(CreativeErrors420.OnlyRoyaltyRouter.selector);
        vault.depositPool{value: 1}(key);
        vm.expectRevert(CreativeErrors420.Unauthorized.selector);
        vm.prank(BOB); vault.claimTreasury();
        vm.prank(ALICE);
        require(vault.claim(key, aliceId, payable(ALICE)) == 59.5 ether, "claim recovery");
        require(vault.claimTreasury() == 2.5 ether, "treasury claim");
        require(vault.totalPoolReceived() + vault.totalTreasuryReceived() == router.totalRouted(), "funded");
        require(vault.totalPoolPaid() + vault.totalTreasuryPaid() + vault.accountedBalance() == 100 ether, "conserved");
        require(address(vault).balance == vault.accountedBalance() && address(router).balance == 0, "actual balances");
    }

    function testPaidLicenseReceiptRollbackRetryAndDerivativeSale() public {
        WorkId workId = _createActiveWorkWithContributors();
        RecordingId original = _createActiveOriginalWithContributors(workId);
        uint256 mask = CreativePermissions420.CREATE_REMIX | CreativePermissions420.USE_MASTER | CreativePermissions420.COMMERCIALIZE;
        vm.prank(ALICE);
        uint256 offer = licenses.createRecordingOffer(original, mask, 20 ether, 0, 0, 1, keccak256("paid"));
        bytes32 nonce = keccak256("payer-purchase");
        bytes32 purchaseId = keccak256(abi.encode("420/LICENSE_PURCHASE", block.chainid, address(licenses), remixerId, nonce));
        uint256 payerBefore = REMIXER.balance;
        vm.expectRevert(CreativeErrors420.NotFound.selector);
        vm.prank(REMIXER); licenses.acceptOfferWithReceipt{value: 20 ether}(offer, remixerId, nonce);
        require(REMIXER.balance == payerBefore && address(vault).balance == 0, "failed settlement kept value");
        require(LicenseId.unwrap(licenses.purchasedLicense(purchaseId)) == 0, "failed receipt consumed");
        require(licenses.offer(offer).issuedCount == 0, "failed issuance consumed");
        _registerSchedule(RecordingClass.ORIGINAL, RevenueType.REMIX_LICENSE, 1250, 0, 8500, 250, 1);
        vm.expectRevert(abi.encodeWithSelector(CreativeErrors420.InvalidPayment.selector, 20 ether, 19 ether));
        vm.prank(REMIXER); licenses.acceptOfferWithReceipt{value: 19 ether}(offer, remixerId, nonce);
        vm.prank(REMIXER);
        LicenseId issued = licenses.acceptOfferWithReceipt{value: 20 ether}(offer, remixerId, nonce);
        require(LicenseId.unwrap(issued) == LicenseId.unwrap(licenses.purchasedLicense(purchaseId)), "purchase receipt");
        vm.expectRevert(abi.encodeWithSelector(CreativeErrors420.RevenueAlreadyProcessed.selector, purchaseId));
        vm.prank(REMIXER); licenses.acceptOfferWithReceipt{value: 20 ether}(offer, remixerId, nonce);
        require(REMIXER.balance == payerBefore - 20 ether && address(vault).balance == 20 ether, "no double charge");
        RecordingId remix = _registerRemixWithFinalizedRights(workId, original, remixerId, REMIXER);
        vm.prank(REMIXER); recordings.activateRecording(remix, issued);
        _registerSchedule(RecordingClass.REMIX, RevenueType.DIRECT_SALE, 1000, 1500, 7250, 250, 1);
        router.route{value: 100 ether}(remix, RevenueType.DIRECT_SALE, keccak256("derivative-purchase"));
        bytes32 originalKey = CreativeAssetKeys420.key(CreativeAssetType.RECORDING, RecordingId.unwrap(original));
        bytes32 remixKey = CreativeAssetKeys420.key(CreativeAssetType.RECORDING, RecordingId.unwrap(remix));
        require(vault.pool(originalKey).totalReceived == 32 ether, "one hop original source");
        require(vault.pool(remixKey).totalReceived == 72.5 ether, "remix current");
        require(vault.treasuryClaimable() == 3 ether && router.totalRouted() == 120 ether, "gross");
        require(vault.accountedBalance() == 120 ether && address(vault).balance == 120 ether, "balance");
    }

    function testStreamingSealedEpochRoutesOriginalAndRemix() public {
        WorkId workId = _createActiveWorkWithContributors();
        RecordingId original = _createActiveOriginalWithContributors(workId);
        vm.prank(ALICE);
        uint256 offer = licenses.createRecordingOffer(original,
            CreativePermissions420.CREATE_REMIX | CreativePermissions420.USE_MASTER | CreativePermissions420.COMMERCIALIZE,
            0, 0, 0, 1, keccak256("stream-source"));
        vm.prank(REMIXER); LicenseId grant = licenses.acceptOffer(offer, remixerId);
        RecordingId remix = _registerRemixWithFinalizedRights(workId, original, remixerId, REMIXER);
        vm.prank(REMIXER); recordings.activateRecording(remix, grant);
        CatalogRegistry420 catalog = new CatalogRegistry420(address(profiles), address(recordings));
        MediaManifestRegistry420 media = new MediaManifestRegistry420(address(recordings), address(profiles));
        StorageSourceRegistry420 sources = new StorageSourceRegistry420(address(recordings), address(profiles));
        PlaybackResolver420 resolver = new PlaybackResolver420(address(media), address(sources), address(catalog));
        PlaybackAccounting420 accounting = new PlaybackAccounting420(address(this), address(recordings), address(resolver));
        accounting.setAttestor(address(this), true);
        accounting.setSubmitter(address(this), true);
        uint256 first = _publishEconomicTrack(catalog, media, sources, original, aliceId, ALICE,
            keccak256("media-manifest"), keccak256("master-original"), keccak256("recording-prov"));
        uint256 second = _publishEconomicTrack(catalog, media, sources, remix, remixerId, REMIXER,
            keccak256("remix-media"), keccak256(abi.encode("remix-master", CreatorId.unwrap(remixerId))), keccak256("remix-prov"));
        vm.warp(86400);
        bytes32[] memory events = new bytes32[](2);
        events[0] = keccak256("original-event"); events[1] = keccak256("remix-event");
        accounting.openSession(events[0], keccak256("original-listener"), first, original);
        accounting.openSession(events[1], keccak256("remix-listener"), second, remix);
        vm.warp(block.timestamp + 30);
        accounting.closeSession(events[0], 30000); accounting.closeSession(events[1], 30000);
        uint64 epoch = uint64(block.timestamp / 1 days + 1);
        accounting.submitQualifiedEvents(keccak256("economic-batch"), epoch, keccak256(abi.encode(events)), events);
        (uint256 plays, uint256 msPlayed, bytes32 root, bool closed) = accounting.epochCommitments(epoch);
        require(plays == 2 && msPlayed == 60000 && !closed, "canonical aggregate");
        StreamingSettlementEpoch420 epochs = new StreamingSettlementEpoch420(address(this), address(accounting));
        StreamingRevenueAllocator420 allocator = new StreamingRevenueAllocator420(address(epochs), address(accounting));
        StreamingRoyaltySettlement420 stream = new StreamingRoyaltySettlement420(address(allocator), address(router));
        epochs.setSubmitter(address(this), true);
        bytes32 settlementId = keccak256("epoch-revenue");
        bytes32 revenueRoot = keccak256("verified native receipts");
        vm.expectRevert(CreativeErrors420.InvalidSource.selector);
        epochs.commitSettlementEpoch(settlementId, epoch, root, revenueRoot, plays, msPlayed, 100 ether);
        vm.warp(uint256(epoch) * 1 days);
        accounting.sealEpoch(epoch);
        epochs.commitSettlementEpoch(settlementId, epoch, root, revenueRoot, plays, msPlayed, 100 ether);
        epochs.finalizeSettlementEpoch(settlementId);
        RecordingId[] memory tracks = new RecordingId[](2);
        tracks[0] = original; tracks[1] = remix;
        allocator.allocate(settlementId, tracks);
        require(allocator.allocation(settlementId, original).revenue == 50 ether, "original allocation");
        require(allocator.allocation(settlementId, remix).revenue == 50 ether, "remix allocation");
        schedules.registerSchedule(RecordingClass.ORIGINAL, RevenueType.STREAM, HzStreamEconomicsPlan420.originalSchedule());
        schedules.registerSchedule(RecordingClass.REMIX, RevenueType.STREAM, HzStreamEconomicsPlan420.remixSchedule());
        vm.expectRevert(CreativeErrors420.Unauthorized.selector);
        router.route{value: 50 ether}(original, RevenueType.STREAM, keccak256("stream bypass"));
        router.bindStreamingSettlement(address(stream));
        router.setSettlementSource(address(stream), true);
        stream.routeRecording{value: 50 ether}(settlementId, original);
        stream.routeRecording{value: 50 ether}(settlementId, remix);
        require(stream.routedRevenueOf(settlementId) == 100 ether, "stream routed total");
        require(vault.pool(CreativeAssetKeys420.key(CreativeAssetType.WORK, WorkId.unwrap(workId))).totalReceived == 11.25 ether, "work");
        require(vault.pool(CreativeAssetKeys420.key(CreativeAssetType.RECORDING, RecordingId.unwrap(original))).totalReceived == 50 ether, "source plus current");
        require(vault.pool(CreativeAssetKeys420.key(CreativeAssetType.RECORDING, RecordingId.unwrap(remix))).totalReceived == 36.25 ether, "remix");
        require(vault.treasuryClaimable() == 2.5 ether && vault.accountedBalance() == 100 ether, "gross conserved");
        require(address(vault).balance == 100 ether && address(stream).balance == 0 && address(router).balance == 0, "real value");
        vm.expectRevert(CreativeErrors420.AlreadyExists.selector);
        stream.routeRecording{value: 50 ether}(settlementId, remix);
    }

    function _publishEconomicTrack(CatalogRegistry420 catalog, MediaManifestRegistry420 media,
        StorageSourceRegistry420 sources, RecordingId id, CreatorId owner, address account,
        bytes32 manifest, bytes32 master, bytes32 provenance) internal returns (uint256 releaseId)
    {
        vm.prank(account);
        releaseId = catalog.createRelease(owner, CatalogRegistry420.ReleaseType.SINGLE, keccak256("meta"), keccak256("art"));
        vm.prank(account); catalog.addTrack(releaseId, id);
        vm.prank(account); media.publishMediaManifest(id, manifest, master, keccak256("tech"), keccak256("locator"), provenance, 60000);
        vm.prank(account); sources.addSource(id, keccak256("storage"), keccak256("locator"), master, keccak256("proof"), 1);
        vm.prank(account); catalog.publishRelease(releaseId);
    }

    function _registerWorkOnly() internal returns (WorkId workId) {
        vm.prank(ALICE);
        workId = works.registerWork(
            aliceId,
            WorkId.wrap(0),
            keccak256("composition"),
            keccak256("work-meta"),
            keccak256("work-prov"),
            ProvenanceClass.NATIVE_VERIFIED,
            RightsStatus.RIGHTS_VERIFIED
        );
    }

    function _createActiveWorkWithContributors() internal returns (WorkId workId) {
        workId = _registerWorkOnly();

        vm.prank(ALICE);
        bytes32 aliceCredit = contributors.proposeCredit(
            CreativeAssetType.WORK, WorkId.unwrap(workId), aliceId, 1, 1
        );
        vm.prank(ALICE);
        contributors.acceptCredit(aliceCredit);

        vm.prank(ALICE);
        bytes32 bobCredit = contributors.proposeCredit(
            CreativeAssetType.WORK, WorkId.unwrap(workId), bobId, 1, 1
        );
        vm.prank(BOB);
        contributors.acceptCredit(bobCredit);

        require(contributors.credit(aliceCredit).status == CreditStatus.ACCEPTED, "alice work credit not accepted");
        require(contributors.credit(bobCredit).status == CreditStatus.ACCEPTED, "bob work credit not accepted");

        uint256[] memory holders = _twoHolders(CreatorId.unwrap(aliceId), CreatorId.unwrap(bobId));
        uint16[] memory split = _twoBps(6000, 4000);
        vm.prank(ALICE);
        rights.proposeInitialSplit(CreativeAssetType.WORK, WorkId.unwrap(workId), holders, split);
        vm.prank(ALICE);
        rights.acceptInitialShare(CreativeAssetType.WORK, WorkId.unwrap(workId));
        vm.prank(BOB);
        rights.acceptInitialShare(CreativeAssetType.WORK, WorkId.unwrap(workId));
        vm.prank(ALICE);
        rights.finalizeInitialSplit(CreativeAssetType.WORK, WorkId.unwrap(workId));
        vm.prank(ALICE);
        works.activateWork(workId);

        vm.prank(ALICE);
        auth.setPolicy(
            CreativeAssetType.WORK,
            WorkId.unwrap(workId),
            PolicyPreset.OPEN_REMIX,
            CreativePermissions420.CREATE_REMIX | CreativePermissions420.COMMERCIALIZE,
            0,
            0,
            0,
            keccak256("work-open-remix")
        );
    }

    function _createActiveOriginalWithContributors(WorkId workId) internal returns (RecordingId originalId) {
        RecordingRegistration420 memory request = RecordingRegistration420({
            registrantProfileId: aliceId,
            workId: workId,
            parentRecordingId: RecordingId.wrap(0),
            supersedesRecordingId: RecordingId.wrap(0),
            recordingClass: RecordingClass.ORIGINAL,
            masterHash: keccak256("master-original"),
            metadataHash: keccak256("recording-meta"),
            provenanceHash: keccak256("recording-prov"),
            mediaManifestHash: keccak256("media-manifest"),
            authorizationManifestHash: bytes32(0),
            provenanceClass: ProvenanceClass.NATIVE_VERIFIED,
            rightsStatus: RightsStatus.RIGHTS_VERIFIED,
            royaltyScheduleVersion: 1,
            authorizationPolicyVersion: 1
        });
        vm.prank(ALICE);
        originalId = recordings.registerRecording(request);

        vm.prank(ALICE);
        bytes32 artistCredit = contributors.proposeCredit(
            CreativeAssetType.RECORDING, RecordingId.unwrap(originalId), aliceId, 1, 1
        );
        vm.prank(ALICE);
        contributors.acceptCredit(artistCredit);

        vm.prank(ALICE);
        bytes32 producerCredit = contributors.proposeCredit(
            CreativeAssetType.RECORDING, RecordingId.unwrap(originalId), producerId, 1, 2
        );
        vm.prank(PRODUCER);
        contributors.acceptCredit(producerCredit);

        require(contributors.credit(artistCredit).status == CreditStatus.ACCEPTED, "artist credit not accepted");
        require(contributors.credit(producerCredit).status == CreditStatus.ACCEPTED, "producer credit not accepted");

        uint256[] memory holders = _twoHolders(CreatorId.unwrap(aliceId), CreatorId.unwrap(producerId));
        uint16[] memory split = _twoBps(7000, 3000);
        vm.prank(ALICE);
        rights.proposeInitialSplit(CreativeAssetType.RECORDING, RecordingId.unwrap(originalId), holders, split);
        vm.prank(ALICE);
        rights.acceptInitialShare(CreativeAssetType.RECORDING, RecordingId.unwrap(originalId));
        vm.prank(PRODUCER);
        rights.acceptInitialShare(CreativeAssetType.RECORDING, RecordingId.unwrap(originalId));
        vm.prank(ALICE);
        rights.finalizeInitialSplit(CreativeAssetType.RECORDING, RecordingId.unwrap(originalId));

        vm.prank(ALICE);
        auth.setPolicy(
            CreativeAssetType.RECORDING,
            RecordingId.unwrap(originalId),
            PolicyPreset.APPROVAL_REQUIRED,
            CreativePermissions420.USE_MASTER,
            0,
            0,
            0,
            keccak256("source-approval")
        );
        vm.prank(ALICE);
        recordings.activateRecording(originalId, LicenseId.wrap(0));
    }

    function _registerRemixWithFinalizedRights(
        WorkId workId,
        RecordingId sourceId,
        CreatorId registrantId,
        address registrantAccount
    ) internal returns (RecordingId remixId) {
        RecordingRegistration420 memory request = RecordingRegistration420({
            registrantProfileId: registrantId,
            workId: workId,
            parentRecordingId: sourceId,
            supersedesRecordingId: RecordingId.wrap(0),
            recordingClass: RecordingClass.REMIX,
            masterHash: keccak256(abi.encode("remix-master", CreatorId.unwrap(registrantId))),
            metadataHash: keccak256("remix-meta"),
            provenanceHash: keccak256("remix-prov"),
            mediaManifestHash: keccak256("remix-media"),
            authorizationManifestHash: keccak256("remix-auth"),
            provenanceClass: ProvenanceClass.NATIVE_VERIFIED,
            rightsStatus: RightsStatus.RIGHTS_VERIFIED,
            royaltyScheduleVersion: 1,
            authorizationPolicyVersion: 0
        });
        vm.prank(registrantAccount);
        remixId = recordings.registerRecording(request);

        uint256[] memory holders = new uint256[](1);
        uint16[] memory split = new uint16[](1);
        holders[0] = CreatorId.unwrap(registrantId);
        split[0] = 10_000;
        vm.prank(registrantAccount);
        rights.proposeInitialSplit(CreativeAssetType.RECORDING, RecordingId.unwrap(remixId), holders, split);
        vm.prank(registrantAccount);
        rights.acceptInitialShare(CreativeAssetType.RECORDING, RecordingId.unwrap(remixId));
        vm.prank(registrantAccount);
        rights.finalizeInitialSplit(CreativeAssetType.RECORDING, RecordingId.unwrap(remixId));
    }

    function _registerOriginalDirectSaleSchedule() internal {
        _registerSchedule(RecordingClass.ORIGINAL, RevenueType.DIRECT_SALE, 1250, 0, 8500, 250, 1);
    }

    function _registerSchedule(
        RecordingClass class_,
        RevenueType revenueType_,
        uint16 workBps,
        uint16 sourceBps,
        uint16 currentBps,
        uint16 protocolBps,
        uint32 version
    ) internal {
        schedules.registerSchedule(
            class_,
            revenueType_,
            RoyaltySchedule420({
                workBps: workBps,
                sourceBps: sourceBps,
                currentRecordingBps: currentBps,
                protocolBps: protocolBps,
                version: version,
                effectiveAt: uint64(block.timestamp),
                termsHash: keccak256(abi.encode(class_, revenueType_, version))
            })
        );
    }

    function _twoHolders(uint256 first, uint256 second) internal pure returns (uint256[] memory holders) {
        holders = new uint256[](2);
        holders[0] = first;
        holders[1] = second;
    }

    function _twoBps(uint16 first, uint16 second) internal pure returns (uint16[] memory bps) {
        bps = new uint16[](2);
        bps[0] = first;
        bps[1] = second;
    }

    receive() external payable {}
}

contract HZR05RejectingRecipient {
    receive() external payable { revert("reject"); }
}

contract RoyaltyRouterHarness420 is RoyaltyRouter420 {
    constructor() RoyaltyRouter420(address(1), address(2), address(3), address(4)) {}

    function exposedAmounts(uint256 gross, RoyaltySchedule420 calldata schedule_)
        external
        pure
        returns (uint256 workAmount, uint256 sourceAmount, uint256 currentAmount, uint256 protocolAmount)
    {
        RouteAmounts memory amounts = _amounts(gross, schedule_);
        return (amounts.workAmount, amounts.sourceAmount, amounts.currentAmount, amounts.protocolAmount);
    }
}

contract RoyaltyAllocationFuzz420Test {
    RoyaltyRouterHarness420 private routerHarness;

    function setUp() public {
        routerHarness = new RoyaltyRouterHarness420();
    }

    function testFuzzGrossConservationOriginal(uint96 gross) public view {
        RoyaltySchedule420 memory schedule_ = RoyaltySchedule420({
            workBps: 1250,
            sourceBps: 0,
            currentRecordingBps: 8500,
            protocolBps: 250,
            version: 1,
            effectiveAt: 0,
            termsHash: bytes32(0)
        });
        (uint256 workAmount, uint256 sourceAmount, uint256 currentAmount, uint256 protocolAmount) =
            routerHarness.exposedAmounts(uint256(gross), schedule_);
        require(workAmount + sourceAmount + currentAmount + protocolAmount == uint256(gross), "original conservation");
    }

    function testFuzzGrossConservationRemix(uint96 gross) public view {
        RoyaltySchedule420 memory schedule_ = RoyaltySchedule420({
            workBps: 1000,
            sourceBps: 1500,
            currentRecordingBps: 7250,
            protocolBps: 250,
            version: 1,
            effectiveAt: 0,
            termsHash: bytes32(0)
        });
        (uint256 workAmount, uint256 sourceAmount, uint256 currentAmount, uint256 protocolAmount) =
            routerHarness.exposedAmounts(uint256(gross), schedule_);
        require(workAmount + sourceAmount + currentAmount + protocolAmount == uint256(gross), "remix conservation");
    }
}
