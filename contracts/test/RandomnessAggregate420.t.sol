// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "../src/randomness/Bn254Threshold420.sol";
import "../src/randomness/Bn254MultiProvider420.sol";

contract RandomnessAggregate420Test {
    uint256 constant Q = 21888242871839275222246405745257275088548364400416034343698204186575808495617;
    bytes32 constant R = keccak256("request");
    bytes32 constant D = keccak256("domain");
    bytes32 constant U = keccak256("purpose");

    function mul(
        Bn254RandomnessVerifier420.Point memory p,
        uint256 s
    ) private view returns (Bn254RandomnessVerifier420.Point memory out) {
        uint256[3] memory input = [p.x, p.y, s];
        bool ok;
        assembly ("memory-safe") {
            ok := staticcall(gas(), 7, input, 96, out, 64)
        }
        require(ok);
    }

    function share(
        Bn254Threshold420 t,
        uint256 i,
        uint256 secret
    ) private view returns (bytes memory) {
        Bn254RandomnessVerifier420.Point memory h = t.hashPoint(R, D, U);
        Bn254RandomnessVerifier420.Point memory g = mul(h, secret);
        uint256 k = 101 + i;
        uint256 c = t.shareChallenge(R, D, U, i, g, mul(Bn254RandomnessVerifier420.Point(1, 2), k), mul(h, k));
        return abi.encode(i, g.x, g.y, c, addmod(k, mulmod(c, secret, Q), Q));
    }

    function testThresholdSubsetIndependenceAndAdversarialShares() public {
        Bn254RandomnessVerifier420.Point[] memory commitments = new Bn254RandomnessVerifier420.Point[](2);
        commitments[0] = mul(Bn254RandomnessVerifier420.Point(1, 2), 17);
        commitments[1] = mul(Bn254RandomnessVerifier420.Point(1, 2), 31);
        Bn254Threshold420 t = new Bn254Threshold420(3, commitments);
        bytes memory a = share(t, 1, 48);
        bytes memory b = share(t, 2, 79);
        bytes memory c = share(t, 3, 110);
        bytes32 e = t.entropy(R, D, U, mul(t.hashPoint(R, D, U), 17));
        require(t.verifyRandomness(R, D, U, e, bytes.concat(a, b)));
        require(t.verifyRandomness(R, D, U, e, bytes.concat(a, c)));
        require(t.verifyRandomness(R, D, U, e, bytes.concat(b, c)));
        require(!t.verifyRandomness(R, D, U, e, a));
        require(!t.verifyRandomness(R, D, U, e, bytes.concat(a, a)));
        require(!t.verifyRandomness(R, D, U, e, bytes.concat(a, share(t, 2, 80))));
        require(!t.verifyRandomness(U, D, U, e, bytes.concat(a, b)));
        require(!t.verifyRandomness(R, U, U, e, bytes.concat(a, b)));
        require(!t.verifyRandomness(R, D, D, e, bytes.concat(a, b)));
    }

    function testMaximumThresholdProofFitsGasEnvelope() public {
        uint256 count = 16;
        Bn254RandomnessVerifier420.Point[] memory commitments = new Bn254RandomnessVerifier420.Point[](count);
        for (uint256 j; j < count; ++j) {
            commitments[j] = mul(Bn254RandomnessVerifier420.Point(1, 2), j + 1);
        }
        Bn254Threshold420 verifier = new Bn254Threshold420(count, commitments);
        bytes memory proof;
        for (uint256 member = 1; member <= count; ++member) {
            uint256 secret;
            for (uint256 j = count; j > 0; --j) {
                secret = addmod(mulmod(secret, member, Q), j, Q);
            }
            proof = bytes.concat(proof, share(verifier, member, secret));
        }
        bytes32 output = verifier.entropy(R, D, U, verifier.hashPoint(R, D, U));
        require(verifier.verifyRandomness{ gas: 2_000_000 }(R, D, U, output, proof), "valid proof gas envelope");
        require(
            !verifier.verifyRandomness{ gas: 75_000 }(R, D, U, output, bytes.concat(proof, hex"00")),
            "wrong-length proof gas envelope"
        );
    }

    function contribution(
        Bn254RandomnessVerifier420 v,
        uint256 secret
    ) private view returns (bytes32 e, bytes memory proof) {
        Bn254RandomnessVerifier420.Point memory h = v.hashPoint(R, D, U);
        Bn254RandomnessVerifier420.Point memory g = mul(h, secret);
        uint256 k = 109;
        uint256 c = v.challenge(R, D, U, h, g, mul(Bn254RandomnessVerifier420.Point(1, 2), k), mul(h, k));
        e = v.entropy(R, D, U, g);
        proof = abi.encode(g.x, g.y, c, addmod(k, mulmod(c, secret, Q), Q));
    }

    function testMaximumMultiProviderProofFitsGasEnvelope() public {
        uint256[2][] memory keys = new uint256[2][](8);
        for (uint256 member; member < keys.length; ++member) {
            Bn254RandomnessVerifier420.Point memory key = mul(Bn254RandomnessVerifier420.Point(1, 2), member + 1);
            keys[member] = [key.x, key.y];
        }
        Bn254MultiProvider420 verifier = new Bn254MultiProvider420(keys);
        bytes32 output = keccak256(
            abi.encode(verifier.SUITE(), block.chainid, address(verifier), verifier.configurationHash(), R, D, U)
        );
        bytes memory proof;
        for (uint256 member; member < keys.length; ++member) {
            (bytes32 entropy, bytes memory part) =
                contribution(Bn254RandomnessVerifier420(verifier.members(member)), member + 1);
            output = keccak256(abi.encode(output, entropy));
            proof = bytes.concat(proof, part);
        }
        require(verifier.verifyRandomness{ gas: 1_000_000 }(R, D, U, output, proof), "valid proof gas envelope");
        require(
            !verifier.verifyRandomness{ gas: 75_000 }(R, D, U, output, bytes.concat(proof, hex"00")),
            "wrong-length proof gas envelope"
        );
    }

    function testAllProviderAggregationRejectsSelectionAndSubstitution() public {
        uint256[2][] memory keys = new uint256[2][](2);
        Bn254RandomnessVerifier420.Point memory p = mul(Bn254RandomnessVerifier420.Point(1, 2), 17);
        keys[0] = [p.x, p.y];
        p = mul(Bn254RandomnessVerifier420.Point(1, 2), 31);
        keys[1] = [p.x, p.y];
        Bn254MultiProvider420 m = new Bn254MultiProvider420(keys);
        (bytes32 a, bytes memory pa) = contribution(Bn254RandomnessVerifier420(m.members(0)), 17);
        (bytes32 b, bytes memory pb) = contribution(Bn254RandomnessVerifier420(m.members(1)), 31);
        bytes32 e = keccak256(abi.encode(m.SUITE(), block.chainid, address(m), m.configurationHash(), R, D, U));
        e = keccak256(abi.encode(keccak256(abi.encode(e, a)), b));
        require(m.verifyRandomness(R, D, U, e, bytes.concat(pa, pb)));
        require(!m.verifyRandomness(R, D, U, e, pa));
        require(!m.verifyRandomness(R, D, U, e, bytes.concat(pb, pa)));
        require(!m.verifyRandomness(R, D, U, e, bytes.concat(pa, pa)));
        require(!m.verifyRandomness(U, D, U, e, bytes.concat(pa, pb)));
    }
}
