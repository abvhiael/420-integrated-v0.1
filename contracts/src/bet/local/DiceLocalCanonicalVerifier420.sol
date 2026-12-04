// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "../../interfaces/IRandomnessVerifier420.sol";
/// @dev Local smoke fixture only; intentionally not cryptographic proof verification.
contract DiceLocalCanonicalVerifier420 is IRandomnessVerifier420 {
    constructor() { require(block.chainid == 31337, "local only"); }
    function verifyRandomness(bytes32 id, bytes32 domain, bytes32 purpose, bytes32 entropy, bytes calldata proof) external view returns (bool) {
        return block.chainid == 31337 && keccak256(proof) == keccak256(abi.encode(id, domain, purpose, entropy));
    }
}
