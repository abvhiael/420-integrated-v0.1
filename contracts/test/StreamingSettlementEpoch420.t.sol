// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "../src/creative/economics/StreamingSettlementEpoch420.sol";
interface VmHZR05Epoch {
    function prank(address) external;
    function expectRevert(bytes4) external;
}
contract MockSealedPlayback420 is ISealedPlayback420 {
    struct Commitment { uint256 plays; uint256 msPlayed; bytes32 root; bool closed; }
    mapping(uint64 => Commitment) public override epochCommitments;
    function set(uint64 epoch, uint256 plays, uint256 msPlayed, bytes32 root, bool closed) external {
        epochCommitments[epoch] = Commitment(plays, msPlayed, root, closed);
    }
}
contract StreamingSettlementEpoch420Test {
    VmHZR05Epoch constant vm = VmHZR05Epoch(address(uint160(uint256(keccak256("hevm cheat code")))));
    address constant SUBMITTER = address(0xBEEF);
    bytes32 constant ROOT = keccak256("playback");
    bytes32 constant REVENUE = keccak256("revenue");
    MockSealedPlayback420 playback;
    StreamingSettlementEpoch420 settlement;
    function setUp() public {
        playback = new MockSealedPlayback420();
        settlement = new StreamingSettlementEpoch420(address(this), address(playback));
        settlement.setSubmitter(SUBMITTER, true);
        playback.set(7, 3, 90000, ROOT, true);
        playback.set(8, 3, 90000, ROOT, true);
    }
    function _commit(bytes32 id,uint64 e,bytes32 revenue) internal {
        vm.prank(SUBMITTER); settlement.commitSettlementEpoch(id,e,ROOT,revenue,3,90000,100);
    }
    function testCommitAndFinalizeExactSealedEpoch() public {
        bytes32 id = keccak256("settlement");
        _commit(id,7,REVENUE);
        require(!settlement.isFinalized(id), "not final yet");
        vm.expectRevert(CreativeErrors420.Unauthorized.selector);
        vm.prank(SUBMITTER); settlement.finalizeSettlementEpoch(id);
        settlement.finalizeSettlementEpoch(id);
        require(settlement.isFinalized(id), "final");
        vm.expectRevert(CreativeErrors420.InvalidTransition.selector); settlement.finalizeSettlementEpoch(id);
    }
    function testRejectUnsealedOrMismatchedPlayback() public {
        playback.set(7,3,90000,ROOT,false);
        vm.expectRevert(CreativeErrors420.InvalidSource.selector); _commit(keccak256("unsealed"),7,REVENUE);
        playback.set(7,3,90001,ROOT,true);
        vm.expectRevert(CreativeErrors420.InvalidSource.selector); _commit(keccak256("wrong-ms"),7,REVENUE);
    }
    function testEpochSettlementAndRevenueReceiptReplay() public {
        bytes32 id = keccak256("first");
        _commit(id,7,REVENUE);
        vm.expectRevert(CreativeErrors420.AlreadyExists.selector); _commit(id,8,keccak256("other"));
        vm.expectRevert(CreativeErrors420.AlreadyExists.selector); _commit(keccak256("other"),7,keccak256("other"));
        vm.expectRevert(CreativeErrors420.AlreadyExists.selector); _commit(keccak256("other"),8,REVENUE);
    }
    function testSubmitterRevocation() public {
        settlement.setSubmitter(SUBMITTER,false);
        vm.expectRevert(CreativeErrors420.Unauthorized.selector); _commit(keccak256("revoked"),7,REVENUE);
    }
}