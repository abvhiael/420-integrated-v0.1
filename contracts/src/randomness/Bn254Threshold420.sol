// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "./Bn254RandomnessVerifier420.sol";

/// @notice Shamir threshold VRF candidate with Feldman public polynomial commitments.
/// @dev DLEQ proofs use one common hash point; interpolate gamma, never secret scalars.
/// Requires independently qualified DKG and private authenticated share delivery.
contract Bn254Threshold420 is Bn254RandomnessVerifier420 {
    uint256 public immutable threshold;
    uint256 public immutable committeeSize;
    bytes32 public immutable configurationHash;
    Point[] public shareKeys;

    constructor(
        uint256 n,
        Point[] memory commitments
    ) Bn254RandomnessVerifier420(commitments[0].x, commitments[0].y) {
        require(commitments.length >= 2 && commitments.length <= n && n <= 16, "committee");
        threshold = commitments.length;
        committeeSize = n;
        for (uint256 j; j < commitments.length; ++j) require(_valid(commitments[j]), "commitment");
        for (uint256 i = 1; i <= n; ++i) {
            Point memory pk;
            uint256 power = 1;
            for (uint256 j; j < commitments.length; ++j) {
                pk = _add(pk, _mul(commitments[j], power));
                power = mulmod(power, i, Q);
            }
            require(_valid(pk), "share key");
            shareKeys.push(pk);
        }
        configurationHash = keccak256(abi.encode(n, commitments));
    }

    function shareChallenge(
        bytes32 requestId,
        bytes32 domain,
        bytes32 purpose,
        uint256 index,
        Point memory gamma,
        Point memory u,
        Point memory v
    ) public view returns (uint256) {
        return uint256(
            keccak256(
            abi.encode(configurationHash, block.chainid, address(this), requestId, domain, purpose, index, gamma, u, v)
        )
        ) % Q;
    }

    function inverse(
        uint256 x
    ) private view returns (uint256 result) {
        uint256[6] memory input = [uint256(32), 32, 32, x, Q - 2, Q];
        bool ok;
        assembly ("memory-safe") {
            ok := staticcall(gas(), 5, input, 192, input, 32)
            result := mload(input)
        }
        require(ok && x != 0, "inverse");
    }

    function verifyRandomness(
        bytes32 requestId,
        bytes32 domain,
        bytes32 purpose,
        bytes32 providerRandomness,
        bytes calldata proof
    ) external view override returns (bool) {
        if (proof.length != threshold * 160 || requestId == 0 || domain == 0 || purpose == 0) return false;
        Point memory h = hashPoint(requestId, domain, purpose);
        Point memory aggregate;
        uint256 previous;
        for (uint256 i; i < threshold; ++i) {
            (uint256 index, uint256 x, uint256 y, uint256 c, uint256 s) =
                abi.decode(proof[i * 160:(i + 1) * 160], (uint256, uint256, uint256, uint256, uint256));
            if (index <= previous || index > committeeSize || c == 0 || c >= Q || s >= Q) return false;
            previous = index;
            Point memory gamma = Point(x, y);
            if (!_valid(gamma)) return false;
            Point memory u = _add(_mul(Point(1, 2), s), _mul(shareKeys[index - 1], Q - c));
            Point memory v = _add(_mul(h, s), _mul(gamma, Q - c));
            if (!_valid(u) || !_valid(v) || c != shareChallenge(requestId, domain, purpose, index, gamma, u, v)) {
                return false;
            }
            uint256 numerator = 1;
            uint256 denominator = 1;
            for (uint256 j; j < threshold; ++j) {
                if (i == j) continue;
                uint256 other = abi.decode(proof[j * 160:j * 160 + 32], (uint256));
                if (other == 0 || other > committeeSize || other == index) return false;
                numerator = mulmod(numerator, Q - other, Q);
                denominator = mulmod(denominator, addmod(index, Q - other, Q), Q);
            }
            aggregate = _add(aggregate, _mul(gamma, mulmod(numerator, inverse(denominator), Q)));
        }
        return _valid(aggregate) && providerRandomness == entropy(requestId, domain, purpose, aggregate);
    }
}
