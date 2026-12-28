// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "../shared/CreativeTypes420.sol";
import "../shared/CreativeErrors420.sol";
import "./PlaybackResolver420.sol";

interface IPlaybackAccountingRecordingRegistry420 {
    function statusOf(RecordingId recordingId) external view returns (AssetStatus);
}

contract PlaybackAccounting420 {
    uint256 public constant MAX_RECORDINGS_PER_BATCH = 100;

    struct RecordingAggregate420 {
        uint256 playCount;
        uint256 qualifiedMs;
    }

    IPlaybackAccountingRecordingRegistry420 public immutable recordings;
    address public immutable governanceTimelock;

    PlaybackResolver420 public immutable resolver;
    uint256 public constant MAX_EVENTS_PER_BATCH = 100;
    uint64 public constant MIN_QUALIFIED_MS = 30000;
    uint64 public constant MAX_SESSION_SECONDS = 7200;
    struct Session {
        address attestor;
        bytes32 listenerCommitment;
        uint256 releaseId;
        RecordingId recordingId;
        bytes32 resolutionCommitment;
        uint64 openedAt;
        uint64 durationMs;
        uint64 qualifiedMs;
        uint64 epoch;
        bool closed;
    }
    mapping(address => bool) public attestors;
    mapping(bytes32 => Session) public sessions;
    mapping(bytes32 => bytes32) public activeListenerSession;
    mapping(bytes32 => bool) public processedEvent;
    mapping(bytes32 => bool) public processedRoot;
    event AttestorUpdated(address indexed attestor, bool allowed);
    event PlaybackSessionOpened(bytes32 indexed sessionId, uint256 indexed releaseId, uint256 indexed recordingId);
    event PlaybackSessionClosed(bytes32 indexed sessionId, uint64 qualifiedMs);
    mapping(address => bool) public submitters;
    mapping(bytes32 => bool) public processedBatch;
    struct EpochCommitment {
        uint256 playCount;
        uint256 qualifiedMs;
        bytes32 playbackRoot;
        bool closed;
    }
    mapping(uint64 => EpochCommitment) public epochCommitments;
    event PlaybackEpochSealed(uint64 indexed epoch, bytes32 indexed playbackRoot, uint256 playCount, uint256 qualifiedMs);
    // Governance closes a completed UTC epoch; no later batch can rewrite its economic input.
    function sealEpoch(uint64 epoch) external {
        if (msg.sender != governanceTimelock) revert CreativeErrors420.Unauthorized();
        EpochCommitment storage e = epochCommitments[epoch];
        if (epoch == 0 || epoch >= block.timestamp / 1 days + 1 || e.closed || e.playCount == 0)
            revert CreativeErrors420.InvalidState();
        e.closed = true;
        emit PlaybackEpochSealed(epoch, e.playbackRoot, e.playCount, e.qualifiedMs);
    }

    mapping(uint64 => mapping(uint256 => RecordingAggregate420)) private _epochRecording;
    mapping(uint256 => RecordingAggregate420) private _lifetimeRecording;

    event SubmitterUpdated(address indexed submitter, bool allowed);
    event PlaybackBatchAccepted(
        bytes32 indexed batchId,
        uint64 indexed epoch,
        bytes32 indexed eventRoot,
        uint256 recordingCount,
        uint256 totalPlayCount,
        uint256 totalQualifiedMs
    );

    constructor(address governanceTimelock_, address recordings_, address resolver_) {
        if (governanceTimelock_ == address(0) || recordings_ == address(0) || resolver_ == address(0)) revert CreativeErrors420.ZeroAddress();
        governanceTimelock = governanceTimelock_;
        recordings = IPlaybackAccountingRecordingRegistry420(recordings_);
        resolver = PlaybackResolver420(resolver_);
    }

    function setSubmitter(address submitter, bool allowed) external {
        if (msg.sender != governanceTimelock) revert CreativeErrors420.Unauthorized();
        if (submitter == address(0)) revert CreativeErrors420.ZeroAddress();
        submitters[submitter] = allowed;
        emit SubmitterUpdated(submitter, allowed);
    }

    function setAttestor(address attestor, bool allowed) external {
        if (msg.sender != governanceTimelock) revert CreativeErrors420.Unauthorized();
        if (attestor == address(0)) revert CreativeErrors420.ZeroAddress();
        attestors[attestor] = allowed;
        emit AttestorUpdated(attestor, allowed);
    }

    function openSession(bytes32 sessionId, bytes32 listenerCommitment, uint256 releaseId, RecordingId recordingId) external {
        if (!attestors[msg.sender]) revert CreativeErrors420.Unauthorized();
        if (sessionId == bytes32(0) || listenerCommitment == bytes32(0)) revert CreativeErrors420.InvalidId();
        if (sessions[sessionId].attestor != address(0) || activeListenerSession[listenerCommitment] != bytes32(0)) revert CreativeErrors420.AlreadyExists();
        PlaybackResolver420.PlaybackResolution420 memory r = resolver.resolvePublished(releaseId, recordingId);
        sessions[sessionId] = Session(msg.sender, listenerCommitment, releaseId, recordingId, keccak256(abi.encode(r)), uint64(block.timestamp), r.durationMs, 0, 0, false);
        activeListenerSession[listenerCommitment] = sessionId;
        emit PlaybackSessionOpened(sessionId, releaseId, RecordingId.unwrap(recordingId));
    }

    function closeSession(bytes32 sessionId, uint64 observedMs) external {
        Session storage s = sessions[sessionId];
        if (!attestors[msg.sender] || s.attestor != msg.sender) revert CreativeErrors420.Unauthorized();
        if (s.closed || block.timestamp >= s.openedAt + MAX_SESSION_SECONDS) revert CreativeErrors420.InvalidState();
        uint64 minimum = s.durationMs < MIN_QUALIFIED_MS ? s.durationMs : MIN_QUALIFIED_MS;
        if (observedMs < minimum || observedMs > s.durationMs || observedMs > (block.timestamp - s.openedAt) * 1000) revert CreativeErrors420.InvalidState();
        PlaybackResolver420.PlaybackResolution420 memory r = resolver.resolvePublished(s.releaseId, s.recordingId);
        if (keccak256(abi.encode(r)) != s.resolutionCommitment) revert CreativeErrors420.InvalidSource();
        s.closed = true;
        s.qualifiedMs = observedMs;
        s.epoch = uint64(block.timestamp / 1 days + 1);
        delete activeListenerSession[s.listenerCommitment];
        emit PlaybackSessionClosed(sessionId, observedMs);
    }

    function terminateSession(bytes32 sessionId) external {
        Session storage s = sessions[sessionId];
        if (s.attestor == address(0) || s.closed) revert CreativeErrors420.InvalidState();
        if (msg.sender != s.attestor && msg.sender != governanceTimelock &&
            block.timestamp < s.openedAt + MAX_SESSION_SECONDS) revert CreativeErrors420.Unauthorized();
        s.closed = true;
        delete activeListenerSession[s.listenerCommitment];
        emit PlaybackSessionClosed(sessionId, 0);
    }

    // Old aggregate-only ABI is retained, but unproven counts cannot enter economic accounting.
    function submitPlaybackBatch(bytes32, uint64, bytes32, RecordingId[] calldata, uint64[] calldata, uint64[] calldata) external view {
        if (!submitters[msg.sender]) revert CreativeErrors420.Unauthorized();
        revert CreativeErrors420.MissingAuthorization();
    }

    function submitQualifiedEvents(bytes32 batchId, uint64 epoch, bytes32 eventRoot, bytes32[] calldata sessionIds) external {
        if (!submitters[msg.sender]) revert CreativeErrors420.Unauthorized();
        if (batchId == bytes32(0) || epoch == 0 || sessionIds.length == 0 || sessionIds.length > MAX_EVENTS_PER_BATCH ||
            eventRoot != keccak256(abi.encode(sessionIds))) revert CreativeErrors420.InvalidId();
        if (epochCommitments[epoch].closed) revert CreativeErrors420.InvalidState();
        if (processedBatch[batchId] || processedRoot[eventRoot]) revert CreativeErrors420.AlreadyExists();
        uint256 totalMs;
        uint256 uniqueRecordings;
        uint256[] memory seen = new uint256[](sessionIds.length);
        for (uint256 i; i < sessionIds.length; ++i) {
            bytes32 id = sessionIds[i];
            if (processedEvent[id]) revert CreativeErrors420.AlreadyExists();
            Session storage s = sessions[id];
            if (!s.closed || s.qualifiedMs == 0 || s.epoch != epoch || !attestors[s.attestor]) revert CreativeErrors420.InvalidState();
            if (keccak256(abi.encode(resolver.resolvePublished(s.releaseId, s.recordingId))) != s.resolutionCommitment) revert CreativeErrors420.InvalidSource();
            uint256 raw = RecordingId.unwrap(s.recordingId);
            bool found;
            for (uint256 j; j < uniqueRecordings; ++j) if (seen[j] == raw) found = true;
            if (!found) seen[uniqueRecordings++] = raw;
            processedEvent[id] = true;
            _epochRecording[epoch][raw].playCount++;
            _epochRecording[epoch][raw].qualifiedMs += s.qualifiedMs;
            _lifetimeRecording[raw].playCount++;
            _lifetimeRecording[raw].qualifiedMs += s.qualifiedMs;
            totalMs += s.qualifiedMs;
        }
        EpochCommitment storage e = epochCommitments[epoch];
        e.playCount += sessionIds.length;
        e.qualifiedMs += totalMs;
        e.playbackRoot = keccak256(abi.encode(e.playbackRoot, batchId, eventRoot, sessionIds.length, totalMs));
        processedBatch[batchId] = true;
        processedRoot[eventRoot] = true;
        emit PlaybackBatchAccepted(batchId, epoch, eventRoot, uniqueRecordings, sessionIds.length, totalMs);
    }

    function epochAggregate(uint64 epoch, RecordingId recordingId)
        external
        view
        returns (RecordingAggregate420 memory)
    {
        if (epoch == 0 || RecordingId.unwrap(recordingId) == 0) revert CreativeErrors420.InvalidId();
        return _epochRecording[epoch][RecordingId.unwrap(recordingId)];
    }

    function lifetimeAggregate(RecordingId recordingId) external view returns (RecordingAggregate420 memory) {
        if (RecordingId.unwrap(recordingId) == 0) revert CreativeErrors420.InvalidId();
        return _lifetimeRecording[RecordingId.unwrap(recordingId)];
    }
}
