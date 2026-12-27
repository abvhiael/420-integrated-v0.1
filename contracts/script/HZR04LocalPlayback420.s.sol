// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "../src/creative/core/CreatorProfileRegistry420.sol";
import "../src/creative/music/WorkRegistry420.sol";
import "../src/creative/music/RecordingRegistry420.sol";
import "../src/creative/rights/RightsRegistry420.sol";
import "../src/creative/rights/AuthorizationRegistry420.sol";
import "../src/creative/catalog/CatalogRegistry420.sol";
import "../src/creative/media/MediaManifestRegistry420.sol";
import "../src/creative/media/StorageSourceRegistry420.sol";
import "../src/creative/media/PlaybackAccounting420.sol";
interface VmHZR04Local {
    function envAddress(string calldata) external returns(address);
    function envBytes32(string calldata) external returns(bytes32);
    function startBroadcast(address) external;
    function stopBroadcast() external;
    function serializeAddress(string calldata,string calldata,address) external returns(string memory);
    function serializeUint(string calldata,string calldata,uint256) external returns(string memory);
    function writeJson(string calldata,string calldata) external;
}
/// TEST ONLY. Uses an unlocked, valueless local Anvil account; never a network deployment.
contract HZR04LocalPlayback420 {
    VmHZR04Local constant vm = VmHZR04Local(address(uint160(uint256(keccak256("hevm cheat code")))));
    function run() external {
        require(block.chainid == 31337, "local chain only");
        address operator = vm.envAddress("HZ_R04_OPERATOR");
        bytes32 master = vm.envBytes32("HZ_R04_MASTER");
        vm.startBroadcast(operator);
        CreatorProfileRegistry420 profiles = new CreatorProfileRegistry420(operator);
        WorkRegistry420 works = new WorkRegistry420(operator, address(profiles));
        RecordingRegistry420 recordings = new RecordingRegistry420(operator, address(profiles), address(works));
        RightsRegistry420 rights = new RightsRegistry420(operator, address(profiles), address(works), address(recordings));
        AuthorizationRegistry420 authorization = new AuthorizationRegistry420(operator, address(profiles), address(works), address(recordings));
        works.setRightsRegistry(address(rights));
        recordings.configureDependencies(address(rights), address(authorization));
        CreatorId artist = profiles.createProfile(IdentityType.ARTIST_PROJECT, keccak256("local artist"));
        WorkId workId = works.registerWork(artist, WorkId.wrap(0), keccak256("composition"), keccak256("metadata"), keccak256("provenance"), ProvenanceClass.NATIVE_VERIFIED, RightsStatus.RIGHTS_VERIFIED);
        uint256[] memory holders = new uint256[](1); holders[0] = CreatorId.unwrap(artist);
        uint16[] memory split = new uint16[](1); split[0] = 10000;
        rights.proposeInitialSplit(CreativeAssetType.WORK, WorkId.unwrap(workId), holders, split);
        rights.acceptInitialShare(CreativeAssetType.WORK, WorkId.unwrap(workId));
        rights.finalizeInitialSplit(CreativeAssetType.WORK, WorkId.unwrap(workId));
        works.activateWork(workId);
        RecordingId id = recordings.registerRecording(RecordingRegistration420({
            registrantProfileId: artist, workId: workId, parentRecordingId: RecordingId.wrap(0), supersedesRecordingId: RecordingId.wrap(0),
            recordingClass: RecordingClass.ORIGINAL, masterHash: master, metadataHash: keccak256("recording metadata"),
            provenanceHash: keccak256("recording provenance"), mediaManifestHash: keccak256("media manifest"), authorizationManifestHash: bytes32(0),
            provenanceClass: ProvenanceClass.NATIVE_VERIFIED, rightsStatus: RightsStatus.RIGHTS_VERIFIED,
            royaltyScheduleVersion: 1, authorizationPolicyVersion: 0
        }));
        rights.proposeInitialSplit(CreativeAssetType.RECORDING, RecordingId.unwrap(id), holders, split);
        rights.acceptInitialShare(CreativeAssetType.RECORDING, RecordingId.unwrap(id));
        rights.finalizeInitialSplit(CreativeAssetType.RECORDING, RecordingId.unwrap(id));
        recordings.activateRecording(id, LicenseId.wrap(0));
        CatalogRegistry420 catalog = new CatalogRegistry420(address(profiles), address(recordings));
        MediaManifestRegistry420 media = new MediaManifestRegistry420(address(recordings), address(profiles));
        StorageSourceRegistry420 sources = new StorageSourceRegistry420(address(recordings), address(profiles));
        PlaybackResolver420 resolver = new PlaybackResolver420(address(media), address(sources), address(catalog));
        PlaybackAccounting420 accounting = new PlaybackAccounting420(operator, address(recordings), address(resolver));
        accounting.setAttestor(operator,true);
        accounting.setSubmitter(operator,true);
        media.publishMediaManifest(id, keccak256("media manifest"), master, keccak256("pcm wav"), keccak256("local wav"), keccak256("recording provenance"), 30000);
        uint64 source = sources.addSource(id, keccak256("local store"), keccak256("local wav"), master, master, 1);
        uint256 releaseId = catalog.createRelease(artist, CatalogRegistry420.ReleaseType.SINGLE, keccak256("release metadata"), keccak256("artwork"));
        catalog.addTrack(releaseId,id);
        catalog.publishRelease(releaseId);
        vm.stopBroadcast();
        string memory key = "hz-r04";
        vm.serializeAddress(key,"catalog",address(catalog));
        vm.serializeAddress(key,"resolver",address(resolver));
        vm.serializeAddress(key,"sources",address(sources));
        vm.serializeAddress(key,"accounting",address(accounting));
        vm.serializeAddress(key,"operator",operator);
        vm.serializeUint(key,"recording",RecordingId.unwrap(id));
        vm.serializeUint(key,"release",releaseId);
        vm.writeJson(vm.serializeUint(key,"source",source),"../artifacts/contracts/hz-r04-local.json");
    }
}
