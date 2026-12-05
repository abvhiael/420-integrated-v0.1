// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "./Bn254RandomnessVerifier420.sol";

/// @notice Fixed all-of-N independent VRFs. No subset selection or mutable member configuration.
contract Bn254MultiProvider420 is IRandomnessVerifier420 {
    bytes32 public constant SUITE = keccak256("420.RANDOM.MULTI.ALL.V1");
    address[] public members;
    bytes32[] public codeHashes;
    bytes32 public immutable configurationHash;

    constructor(
        uint256[2][] memory keys
    ) {
        require(keys.length >= 2 && keys.length <= 8, "committee size");
        for (uint256 i; i < keys.length; ++i) {
            for (uint256 j; j < i; ++j) {
                require(keys[i][0] != keys[j][0] || keys[i][1] != keys[j][1], "duplicate key");
            }
            address member = address(new Bn254RandomnessVerifier420(keys[i][0], keys[i][1]));
            members.push(member);
            codeHashes.push(member.codehash);
        }
        configurationHash = keccak256(abi.encode(keys, members, codeHashes));
    }

    function verifyRandomness(
        bytes32 requestId,
        bytes32 domain,
        bytes32 purpose,
        bytes32 providerRandomness,
        bytes calldata proof
    ) external view returns (bool) {
        if (proof.length != members.length * 128) return false;
        bytes32 acc =
            keccak256(abi.encode(SUITE, block.chainid, address(this), configurationHash, requestId, domain, purpose));
        for (uint256 i; i < members.length; ++i) {
            Bn254RandomnessVerifier420 member = Bn254RandomnessVerifier420(members[i]);
            if (address(member).codehash != codeHashes[i]) return false;
            bytes calldata share = proof[i * 128:(i + 1) * 128];
            (uint256 x, uint256 y,,) = abi.decode(share, (uint256, uint256, uint256, uint256));
            bytes32 output = member.entropy(requestId, domain, purpose, Bn254RandomnessVerifier420.Point(x, y));
            if (!member.verifyRandomness(requestId, domain, purpose, output, share)) return false;
            acc = keccak256(abi.encode(acc, output));
        }
        return acc == providerRandomness;
    }
}
