// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

/// @notice Bounded full ciphertext preimage verification, not a proof of physical location.
/// @dev No sampling or unpredictable challenge is needed: every byte is checked.
/// The 64 KiB limit is intentional; larger objects require independently committed shards.
contract StorageFullCiphertextVerifier420 {
    bytes32 public constant SPEC = keccak256("420/STORAGE/FULL_CIPHERTEXT_KECCAK256/V1");
    uint256 public constant MAX_BYTES = 65504;
    function verifyStorageProof(bytes32,bytes32,bytes32,bytes32,bytes32 contentRoot,bytes32,bytes32 challengeId,uint64,bytes calldata proof) external pure returns (bool) {
        return proof.length > 32 && proof.length <= MAX_BYTES + 32 && bytes32(proof[:32]) == challengeId && keccak256(proof[32:]) == contentRoot;
    }
    function verify(bytes32 root, uint128 size, bytes calldata ciphertext) external pure returns (bool) {
        return size != 0 && size <= MAX_BYTES && ciphertext.length == size && keccak256(ciphertext) == root;
    }
}
