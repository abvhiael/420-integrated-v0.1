// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "../interfaces/IRandomnessVerifier420.sol";

/// @notice RFC 9381 ECVRF-inspired DLEQ construction over the EVM BN254 G1 group.
/// @dev This is NOT RFC 9381 interoperability or a threshold DKG implementation.
/// Hash-to-curve uses try-and-increment with canonical even y, not a known scalar
/// multiple of the generator. Security assumes DDH/DLP on BN254 and Fiat-Shamir
/// in the random oracle model. The public key is fixed in runtime bytecode.
contract Bn254RandomnessVerifier420 is IRandomnessVerifier420 {
    uint256 public constant P = 21888242871839275222246405745257275088696311157297823662689037894645226208583;
    uint256 public constant Q = 21888242871839275222246405745257275088548364400416034343698204186575808495617;
    bytes32 public constant SUITE = keccak256("420.RANDOM.BN254.DLEQ.V1");
    uint256 public immutable keyX;
    uint256 public immutable keyY;
    error InvalidKey();

    struct Point {
        uint256 x;
        uint256 y;
    }

    constructor(
        uint256 x,
        uint256 y
    ) {
        if (!_valid(Point(x, y))) revert InvalidKey();
        keyX = x;
        keyY = y;
    }

    function _valid(
        Point memory p
    ) internal pure returns (bool) {
        return p.x < P && p.y < P && (p.x != 0 || p.y != 0)
            && mulmod(p.y, p.y, P) == addmod(mulmod(mulmod(p.x, p.x, P), p.x, P), 3, P);
    }

    function _modexp(
        uint256 a,
        uint256 e
    ) internal view returns (uint256 result) {
        uint256[6] memory input = [uint256(32), 32, 32, a, e, P];
        bool ok;
        assembly ("memory-safe") {
            ok := staticcall(gas(), 5, input, 192, input, 32)
            result := mload(input)
        }
        require(ok, "modexp");
    }

    function hashPoint(
        bytes32 requestId,
        bytes32 domain,
        bytes32 purpose
    ) public view returns (Point memory) {
        for (uint256 i; i < 256; ++i) {
            uint256 x = uint256(
                keccak256(abi.encode(SUITE, block.chainid, address(this), keyX, keyY, requestId, domain, purpose, i))
            ) % P;
            uint256 rhs = addmod(mulmod(mulmod(x, x, P), x, P), 3, P);
            uint256 y = _modexp(rhs, (P + 1) / 4);
            if (mulmod(y, y, P) == rhs && y != 0) {
                if (y % 2 != 0) y = P - y;
                return Point(x, y);
            }
        }
        revert("hash-to-curve");
    }

    function _mul(
        Point memory p,
        uint256 s
    ) internal view returns (Point memory out) {
        uint256[3] memory input = [p.x, p.y, s];
        bool ok;
        assembly ("memory-safe") {
            ok := staticcall(gas(), 7, input, 96, out, 64)
        }
        require(ok, "ecmul");
    }

    function _add(
        Point memory a,
        Point memory b
    ) internal view returns (Point memory out) {
        uint256[4] memory input = [a.x, a.y, b.x, b.y];
        bool ok;
        assembly ("memory-safe") {
            ok := staticcall(gas(), 6, input, 128, out, 64)
        }
        require(ok, "ecadd");
    }

    function challenge(
        bytes32 requestId,
        bytes32 domain,
        bytes32 purpose,
        Point memory h,
        Point memory gamma,
        Point memory u,
        Point memory v
    ) public view returns (uint256) {
        return uint256(
            keccak256(
            abi.encode(SUITE, block.chainid, address(this), keyX, keyY, requestId, domain, purpose, h, gamma, u, v)
        )
        ) % Q;
    }

    function entropy(
        bytes32 requestId,
        bytes32 domain,
        bytes32 purpose,
        Point memory gamma
    ) public view returns (bytes32) {
        return keccak256(abi.encode(SUITE, "OUTPUT", block.chainid, address(this), requestId, domain, purpose, gamma));
    }

    /// @dev proof = abi.encode(gamma.x,gamma.y,c,s), with s=k+c*x mod Q.
    function verifyRandomness(
        bytes32 requestId,
        bytes32 domain,
        bytes32 purpose,
        bytes32 providerRandomness,
        bytes calldata proof
    ) external view virtual returns (bool) {
        if (proof.length != 128 || requestId == 0 || domain == 0 || purpose == 0) return false;
        (uint256 gx, uint256 gy, uint256 c, uint256 s) = abi.decode(proof, (uint256, uint256, uint256, uint256));
        Point memory gamma = Point(gx, gy);
        if (!_valid(gamma) || c == 0 || c >= Q || s >= Q) return false;
        if (providerRandomness != entropy(requestId, domain, purpose, gamma)) return false;
        Point memory h = hashPoint(requestId, domain, purpose);
        Point memory u = _add(_mul(Point(1, 2), s), _mul(Point(keyX, keyY), Q - c));
        Point memory v = _add(_mul(h, s), _mul(gamma, Q - c));
        return _valid(u) && _valid(v) && c == challenge(requestId, domain, purpose, h, gamma, u, v);
    }
}
