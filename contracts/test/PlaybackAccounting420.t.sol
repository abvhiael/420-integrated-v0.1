// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "../src/creative/media/PlaybackAccounting420.sol";
import "./PlaybackResolver420.t.sol";

interface VmPlaybackAccounting420 {
    function prank(address sender) external;
    function warp(uint256 timestamp) external;
    function expectRevert(bytes4 selector) external;
}
contract PlaybackAccounting420Test {
    VmPlaybackAccounting420 constant vm = VmPlaybackAccounting420(address(uint160(uint256(keccak256("hevm cheat code")))));
    address constant GOVERNANCE = address(0x420);
    address constant SUBMITTER = address(0xBEEF);
    address constant ATTESTOR = address(0xCAFE);
    address constant STRANGER = address(0xBAD);
    RecordingId constant TRACK = RecordingId.wrap(7);
    bytes32 constant SESSION = keccak256("session");
    bytes32 constant LISTENER = keccak256("listener");
    MockPlaybackCatalog420 catalog;
    PlaybackAccounting420 accounting;
    function setUp() public {
        MockPlaybackMediaManifest420 media = new MockPlaybackMediaManifest420();
        MockPlaybackStorageSource420 storageSources = new MockPlaybackStorageSource420();
        catalog = new MockPlaybackCatalog420();
        PlaybackResolver420 resolver = new PlaybackResolver420(address(media), address(storageSources), address(catalog));
        bytes32 master = keccak256("master");
        media.setManifest(TRACK, IPlaybackMediaManifest420.MediaManifest420(keccak256("manifest"), master, keccak256("tech"), keccak256("locator"), keccak256("prov"), 60000, 1, 1));
        storageSources.setBestSource(TRACK, 1, IPlaybackStorageSource420.StorageSource420(keccak256("provider"), keccak256("locator"), master, keccak256("proof"), 1, 1, 1, IPlaybackStorageSource420.SourceState.ACTIVE));
        accounting = new PlaybackAccounting420(GOVERNANCE, address(media), address(resolver));
        vm.prank(GOVERNANCE); accounting.setSubmitter(SUBMITTER, true);
        vm.prank(GOVERNANCE); accounting.setAttestor(ATTESTOR, true);
    }
    function _open() private { vm.prank(ATTESTOR); accounting.openSession(SESSION, LISTENER, 1, TRACK); }
    function _close() private { vm.warp(block.timestamp + 30); vm.prank(ATTESTOR); accounting.closeSession(SESSION, 30000); }
    function _ids() private pure returns(bytes32[] memory ids) { ids = new bytes32[](1); ids[0] = SESSION; }
    function _submit(bytes32 batch) private { bytes32[] memory ids = _ids(); vm.prank(SUBMITTER); accounting.submitQualifiedEvents(batch, uint64(block.timestamp / 1 days + 1), keccak256(abi.encode(ids)), ids); }
    function testAuthorizedSubmitterBatchesAndAggregatesPlayback() public {
        _open(); _close(); _submit(keccak256("batch"));
        PlaybackAccounting420.RecordingAggregate420 memory agg = accounting.lifetimeAggregate(TRACK);
        require(agg.playCount == 1 && agg.qualifiedMs == 30000, "aggregate");
    }
    function testBatchAndSourceEventReplayRejected() public {
        _open(); _close(); _submit(keccak256("batch"));
        vm.expectRevert(CreativeErrors420.AlreadyExists.selector); _submit(keccak256("batch"));
        vm.expectRevert(CreativeErrors420.AlreadyExists.selector); _submit(keccak256("different"));
        bytes32[] memory ids = new bytes32[](2); ids[0] = SESSION; ids[1] = keccak256("fake");
        vm.expectRevert(CreativeErrors420.AlreadyExists.selector); vm.prank(SUBMITTER);
        accounting.submitQualifiedEvents(keccak256("mixed"), uint64(block.timestamp / 1 days + 1), keccak256(abi.encode(ids)), ids);
    }
    function testFraudulentDurationAndConcurrentSessionRejected() public {
        _open();
        vm.expectRevert(CreativeErrors420.InvalidState.selector); vm.prank(ATTESTOR); accounting.closeSession(SESSION, 30000);
        vm.expectRevert(CreativeErrors420.AlreadyExists.selector); vm.prank(ATTESTOR); accounting.openSession(keccak256("second"), LISTENER, 1, TRACK);
        vm.warp(block.timestamp + 30);
        vm.expectRevert(CreativeErrors420.InvalidState.selector); vm.prank(ATTESTOR); accounting.closeSession(SESSION, 60000);
        _close();
    }
    function testWithdrawnReleaseTerminatesQualification() public {
        _open(); catalog.setAllowed(false); vm.warp(block.timestamp + 30);
        vm.expectRevert(CreativeErrors420.MissingAuthorization.selector); vm.prank(ATTESTOR); accounting.closeSession(SESSION, 30000);
        vm.prank(ATTESTOR); accounting.terminateSession(SESSION);
        vm.expectRevert(CreativeErrors420.InvalidState.selector); _submit(keccak256("terminated"));
    }
    function testWithdrawalAfterCompletionBlocksBatch() public {
        _open(); _close(); catalog.setAllowed(false);
        vm.expectRevert(CreativeErrors420.MissingAuthorization.selector); _submit(keccak256("withdrawn"));
    }
    function testUnauthorizedAndLegacyAggregateRejected() public {
        vm.expectRevert(CreativeErrors420.Unauthorized.selector); vm.prank(STRANGER); accounting.openSession(SESSION, LISTENER, 1, TRACK);
        vm.expectRevert(CreativeErrors420.Unauthorized.selector); vm.prank(STRANGER); accounting.submitQualifiedEvents(bytes32(0),1,bytes32(0),_ids());
        vm.expectRevert(CreativeErrors420.MissingAuthorization.selector); vm.prank(SUBMITTER);
        accounting.submitPlaybackBatch(keccak256("fake"),1,keccak256("root"),new RecordingId[](0),new uint64[](0),new uint64[](0));
    }
    function testGovernanceControlsSubmittersAndAttestors() public {
        vm.expectRevert(CreativeErrors420.Unauthorized.selector); vm.prank(STRANGER); accounting.setAttestor(STRANGER,true);
        _open(); _close();
        vm.prank(GOVERNANCE); accounting.setAttestor(ATTESTOR,false);
        vm.expectRevert(CreativeErrors420.InvalidState.selector); _submit(keccak256("revoked"));
        vm.prank(GOVERNANCE); accounting.setSubmitter(SUBMITTER,false);
        vm.expectRevert(CreativeErrors420.Unauthorized.selector); _submit(keccak256("revoked"));
    }
}
