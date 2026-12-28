// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "../shared/CreativeTypes420.sol";
import "../shared/CreativeErrors420.sol";

interface IStreamingSettlementEpoch420 {
    enum EpochState { NONE, COMMITTED, FINALIZED }
    struct SettlementEpoch420 {
        uint64 playbackEpoch;
        uint64 committedAt;
        uint64 finalizedAt;
        uint256 totalPlayCount;
        uint256 totalQualifiedMs;
        uint256 grossRevenue;
        bytes32 playbackRoot;
        bytes32 revenueRoot;
        EpochState state;
    }
    function epoch(bytes32 settlementId) external view returns (SettlementEpoch420 memory);
}

interface IStreamingPlaybackAccounting420 {
    struct RecordingAggregate420 {
        uint256 playCount;
        uint256 qualifiedMs;
    }
    function epochAggregate(uint64 epoch, RecordingId recordingId)
        external
        view
        returns (RecordingAggregate420 memory);
}

/// @notice HZ-4.2 deterministic per-recording streaming revenue allocation.
/// @dev Allocations are derived from finalized HZ-4.1 epochs and canonical HZ-3 playback aggregates.
contract StreamingRevenueAllocator420 {
    uint256 public constant MAX_RECORDINGS_PER_ALLOCATION = 100;

    struct RecordingAllocation420 {
        uint256 playCount;
        uint256 qualifiedMs;
        uint256 revenue;
    }

    IStreamingSettlementEpoch420 public immutable settlements;
    IStreamingPlaybackAccounting420 public immutable playbackAccounting;

    mapping(bytes32 => bool) public allocatedSettlement;
    mapping(bytes32 => bytes32) public allocationRootOf;
    mapping(bytes32 => uint256) public allocatedRevenueOf;
    struct AllocationAttempt {
        uint256 previousId;
        uint256 plays;
        uint256 qualifiedMs;
        uint256 revenue;
        uint256 count;
        bytes32 root;
    }
    mapping(bytes32 => mapping(address => uint256)) public attemptNumber;
    mapping(bytes32 => AllocationAttempt) private _attempts;
    mapping(bytes32 => bytes32) public canonicalAttemptOf;
    mapping(bytes32 => mapping(uint256 => RecordingAllocation420)) private _allocations;

    event RecordingRevenueAllocationProposed(
        bytes32 indexed settlementId, bytes32 indexed attemptId, uint256 indexed recordingId,
        uint256 playCount, uint256 qualifiedMs, uint256 revenue
    );
    event SettlementAllocationPlanSelected(bytes32 indexed settlementId, bytes32 indexed attemptId);
    event AllocationAttemptAbandoned(bytes32 indexed settlementId, bytes32 indexed attemptId);

    function attemptId(bytes32 settlementId, address allocator) public view returns (bytes32) {
        return keccak256(abi.encode(settlementId, allocator, attemptNumber[settlementId][allocator]));
    }

    /// @notice A caller can abandon its own unfinished proposal; no caller can block other proposals.
    function resetAllocationAttempt(bytes32 settlementId) external {
        if (allocatedSettlement[settlementId]) revert CreativeErrors420.AlreadyExists();
        bytes32 id = attemptId(settlementId, msg.sender);
        if (_attempts[id].count == 0) revert CreativeErrors420.InvalidState();
        ++attemptNumber[settlementId][msg.sender];
        emit AllocationAttemptAbandoned(settlementId, id);
    }

    event RecordingRevenueAllocated(
        bytes32 indexed settlementId,
        uint256 indexed recordingId,
        uint256 playCount,
        uint256 qualifiedMs,
        uint256 revenue
    );
    event SettlementAllocated(
        bytes32 indexed settlementId,
        uint64 indexed playbackEpoch,
        bytes32 indexed allocationRoot,
        uint256 recordingCount,
        uint256 allocatedRevenue
    );

    constructor(address settlements_, address playbackAccounting_) {
        if (settlements_ == address(0) || playbackAccounting_ == address(0)) {
            revert CreativeErrors420.ZeroAddress();
        }
        settlements = IStreamingSettlementEpoch420(settlements_);
        playbackAccounting = IStreamingPlaybackAccounting420(playbackAccounting_);
    }

    /// @notice Preserve the original atomic HZ-4 allocation interface.
    function allocate(bytes32 settlementId, RecordingId[] calldata recordingIds) external {
        if (allocatedSettlement[settlementId]) revert CreativeErrors420.AlreadyExists();
        if (_attempts[attemptId(settlementId, msg.sender)].count != 0) revert CreativeErrors420.InvalidState();
        _append(settlementId, recordingIds, true, true);
    }

    /// @notice Bounded chunks retain the original ascending-ID order, rounding and root.
    /// @dev Independent, caller-scoped attempts cannot poison a settlement. Only a complete
    ///      conservation-checked attempt becomes canonical; proposals never authorize payments.
    function appendAllocation(bytes32 settlementId, RecordingId[] calldata recordingIds, bool finalChunk) external {
        _append(settlementId, recordingIds, finalChunk, false);
    }

    function _append(bytes32 settlementId, RecordingId[] calldata recordingIds, bool finalChunk, bool atomic) internal {
        if (settlementId == bytes32(0)) revert CreativeErrors420.InvalidId();
        if (allocatedSettlement[settlementId]) revert CreativeErrors420.AlreadyExists();
        IStreamingSettlementEpoch420.SettlementEpoch420 memory settlement = settlements.epoch(settlementId);
        if (settlement.state != IStreamingSettlementEpoch420.EpochState.FINALIZED) revert CreativeErrors420.InvalidState();
        uint256 length = recordingIds.length;
        if (length == 0 || length > MAX_RECORDINGS_PER_ALLOCATION) revert CreativeErrors420.InvalidState();
        bytes32 id = attemptId(settlementId, msg.sender);
        AllocationAttempt storage progress = _attempts[id];
        for (uint256 i; i < length; ++i) {
            uint256 rawId = RecordingId.unwrap(recordingIds[i]);
            if (rawId == 0) revert CreativeErrors420.InvalidId();
            if (rawId <= progress.previousId) revert CreativeErrors420.InvalidState();
            progress.previousId = rawId;
            IStreamingPlaybackAccounting420.RecordingAggregate420 memory aggregate =
                playbackAccounting.epochAggregate(settlement.playbackEpoch, recordingIds[i]);
            if (aggregate.playCount == 0 || aggregate.qualifiedMs == 0) revert CreativeErrors420.InvalidState();
            progress.plays += aggregate.playCount;
            progress.qualifiedMs += aggregate.qualifiedMs;
            if (progress.plays > settlement.totalPlayCount || progress.qualifiedMs > settlement.totalQualifiedMs)
                revert CreativeErrors420.InvalidState();
            uint256 revenue;
            if (finalChunk && i + 1 == length) {
                if (progress.plays != settlement.totalPlayCount || progress.qualifiedMs != settlement.totalQualifiedMs)
                    revert CreativeErrors420.InvalidState();
                revenue = settlement.grossRevenue - progress.revenue;
            } else {
                // A completed epoch must designate its final canonical recording for the rounding remainder.
                if (progress.plays == settlement.totalPlayCount || progress.qualifiedMs == settlement.totalQualifiedMs)
                    revert CreativeErrors420.InvalidState();
                revenue = _mulDiv(settlement.grossRevenue, aggregate.qualifiedMs, settlement.totalQualifiedMs);
            }
            progress.revenue += revenue;
            ++progress.count;
            _allocations[id][rawId] = RecordingAllocation420(aggregate.playCount, aggregate.qualifiedMs, revenue);
            progress.root = keccak256(abi.encode(progress.root, rawId, aggregate.playCount, aggregate.qualifiedMs, revenue));
            if (atomic) emit RecordingRevenueAllocated(settlementId, rawId, aggregate.playCount, aggregate.qualifiedMs, revenue);
            else emit RecordingRevenueAllocationProposed(settlementId, id, rawId, aggregate.playCount, aggregate.qualifiedMs, revenue);
        }
        if (!finalChunk) return;
        if (progress.revenue != settlement.grossRevenue) revert CreativeErrors420.InvalidState();
        allocatedSettlement[settlementId] = true;
        canonicalAttemptOf[settlementId] = id;
        allocationRootOf[settlementId] = progress.root;
        allocatedRevenueOf[settlementId] = progress.revenue;
        if (!atomic) emit SettlementAllocationPlanSelected(settlementId, id);
        emit SettlementAllocated(settlementId, settlement.playbackEpoch, progress.root, progress.count, progress.revenue);
    }

    // Full-precision floor division: no intermediate product overflow.
    function _mulDiv(uint256 x, uint256 y, uint256 d) internal pure returns (uint256 result) {
        unchecked {
            uint256 lo;
            uint256 hi;
            assembly {
                let mm := mulmod(x, y, not(0))
                lo := mul(x, y)
                hi := sub(sub(mm, lo), lt(mm, lo))
            }
            if (hi == 0) return lo / d;
            if (d <= hi) revert CreativeErrors420.InvalidState();
            uint256 rem;
            assembly {
                rem := mulmod(x, y, d)
                hi := sub(hi, gt(rem, lo))
                lo := sub(lo, rem)
            }
            uint256 twos = d & (0 - d);
            assembly {
                d := div(d, twos)
                lo := div(lo, twos)
                twos := add(div(sub(0, twos), twos), 1)
            }
            lo |= hi * twos;
            uint256 inverse = (3 * d) ^ 2;
            for (uint256 i; i < 6; ++i) inverse *= 2 - d * inverse;
            result = lo * inverse;
        }
    }

    function allocation(bytes32 settlementId, RecordingId recordingId)
        external
        view
        returns (RecordingAllocation420 memory)
    {
        if (settlementId == bytes32(0) || RecordingId.unwrap(recordingId) == 0) {
            revert CreativeErrors420.InvalidId();
        }
        if (!allocatedSettlement[settlementId]) revert CreativeErrors420.NotFound();
        RecordingAllocation420 memory result = _allocations[canonicalAttemptOf[settlementId]][RecordingId.unwrap(recordingId)];
        if (result.qualifiedMs == 0) revert CreativeErrors420.NotFound();
        return result;
    }
}
