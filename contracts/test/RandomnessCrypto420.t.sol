// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "../src/randomness/Bn254RandomnessVerifier420.sol";
import "../src/randomness/RandomnessRouter420.sol";

interface VmCrypto420 {
    function warp(
        uint256
    ) external;
    function chainId(
        uint256
    ) external;
    function prank(
        address
    ) external;
    function etch(
        address,
        bytes calldata
    ) external;
    function expectRevert(
        bytes4
    ) external;
}

contract RandomnessCrypto420Test {
    VmCrypto420 private constant vm = VmCrypto420(address(uint160(uint256(keccak256("hevm cheat code")))));
    uint256 private constant Q = 21888242871839275222246405745257275088548364400416034343698204186575808495617;
    bytes32 private constant P = keccak256("crypto-profile");
    bytes32 private constant A = keccak256("primary");
    bytes32 private constant B = keccak256("fallback");
    bytes32 private constant D = keccak256("domain");
    bytes32 private constant U = keccak256("purpose");
    Bn254RandomnessVerifier420 private primary;
    Bn254RandomnessVerifier420 private fallbackVerifier;
    RandomnessRouteRegistry420 private routes;
    RandomnessProfileRegistry420 private profiles;
    RandomnessRouter420 private router;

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

    function setUp() public {
        vm.warp(1000);
        Bn254RandomnessVerifier420.Point memory a = mul(Bn254RandomnessVerifier420.Point(1, 2), 17);
        Bn254RandomnessVerifier420.Point memory b = mul(Bn254RandomnessVerifier420.Point(1, 2), 31);
        primary = new Bn254RandomnessVerifier420(a.x, a.y);
        fallbackVerifier = new Bn254RandomnessVerifier420(b.x, b.y);
        routes = new RandomnessRouteRegistry420(address(this));
        routes.setRoute(A, address(11), address(primary), RandomnessIds420.METHOD_EXTERNAL_VRF, A, A, true);
        routes.setRoute(B, address(12), address(fallbackVerifier), RandomnessIds420.METHOD_EXTERNAL_VRF, B, B, true);
        profiles = new RandomnessProfileRegistry420(address(this));
        profiles.setProfile(P, A, B, 60, 300, 2, 1, P, true);
        RandomnessRegistry registry = new RandomnessRegistry(address(this));
        router = new RandomnessRouter420(address(profiles), address(routes), address(registry));
        registry.bindRouter(address(router));
    }

    function prove(
        Bn254RandomnessVerifier420 verifier,
        bytes32 id,
        uint256 secret,
        uint256 nonce
    ) private view returns (bytes32 output, bytes memory proof) {
        Bn254RandomnessVerifier420.Point memory h = verifier.hashPoint(id, D, U);
        Bn254RandomnessVerifier420.Point memory gamma = mul(h, secret);
        Bn254RandomnessVerifier420.Point memory u = mul(Bn254RandomnessVerifier420.Point(1, 2), nonce);
        Bn254RandomnessVerifier420.Point memory v = mul(h, nonce);
        uint256 c = verifier.challenge(id, D, U, h, gamma, u, v);
        proof = abi.encode(gamma.x, gamma.y, c, addmod(nonce, mulmod(c, secret, Q), Q));
        output = verifier.entropy(id, D, U, gamma);
    }

    function testActualPrimaryProofAndUniqueOutput() public {
        bytes32 id = router.requestRandomness(P, D, U, 1300);
        (bytes32 e, bytes memory proof) = prove(primary, id, 17, 53);
        (bytes32 e2, bytes memory proof2) = prove(primary, id, 17, 71);
        require(e == e2 && keccak256(proof) != keccak256(proof2));
        require(primary.verifyRandomness(id, D, U, e2, proof2));
        vm.prank(address(11));
        router.fulfillRandomness(id, e, proof);
        (bytes32 root, bytes32 ph) = router.result(id);
        require(root != 0 && ph == keccak256(proof));
        vm.expectRevert(RandomnessRouter420.WrongStatus.selector);
        vm.prank(address(11));
        router.fulfillRandomness(id, e, proof2);
    }

    function testMalformedSubstitutedAndReplayedProofs() public {
        bytes32 id = router.requestRandomness(P, D, U, 1300);
        bytes32 other = router.requestRandomness(P, D, U, 1300);
        (bytes32 e, bytes memory proof) = prove(primary, id, 17, 53);
        require(!primary.verifyRandomness(other, D, U, e, proof));
        require(!primary.verifyRandomness(id, A, U, e, proof));
        require(!primary.verifyRandomness(id, D, B, e, proof));
        require(!primary.verifyRandomness(id, D, U, bytes32(uint256(e) ^ 1), proof));
        require(!primary.verifyRandomness(id, D, U, e, hex"01"));
        require(!primary.verifyRandomness(id, D, U, e, new bytes(129)));
        require(!primary.verifyRandomness(id, D, U, e, abi.encode(uint256(0), uint256(0), uint256(1), uint256(1))));
        (uint256 x, uint256 y, uint256 c, uint256 s) = abi.decode(proof, (uint256, uint256, uint256, uint256));
        require(!primary.verifyRandomness(id, D, U, e, abi.encode(x, y, c, addmod(s, 1, Q))));
        require(!primary.verifyRandomness(id, D, U, e, abi.encode(x, y, c, Q)));
        require(!fallbackVerifier.verifyRandomness(id, D, U, e, proof));
        vm.expectRevert(RandomnessRouter420.InvalidProof.selector);
        vm.prank(address(11));
        router.fulfillRandomness(other, e, proof);
    }

    function testVerifierBindsChainAndContractWithSameKey() public {
        bytes32 id = router.requestRandomness(P, D, U, 1300);
        (bytes32 output, bytes memory proof) = prove(primary, id, 17, 53);
        (uint256 x, uint256 y,,) = abi.decode(proof, (uint256, uint256, uint256, uint256));
        Bn254RandomnessVerifier420.Point memory gamma = Bn254RandomnessVerifier420.Point(x, y);
        Bn254RandomnessVerifier420 sameKey = new Bn254RandomnessVerifier420(primary.keyX(), primary.keyY());
        bytes32 otherOutput = sameKey.entropy(id, D, U, gamma);
        require(!sameKey.verifyRandomness(id, D, U, otherOutput, proof), "cross-contract proof accepted");
        require(primary.verifyRandomness(id, D, U, output, proof), "original binding failed");
        vm.chainId(31338);
        bytes32 otherChainOutput = primary.entropy(id, D, U, gamma);
        require(otherChainOutput != output, "test chain did not change");
        require(!primary.verifyRandomness(id, D, U, otherChainOutput, proof), "cross-chain proof accepted");
    }

    function testFuzzNoncanonicalProofLengthsAreRejected(
        uint16 length
    ) public view {
        if (length == 128) length = 129;
        require(!primary.verifyRandomness(A, D, U, B, new bytes(length)), "noncanonical proof accepted");
    }

    function testUnauthorizedConfigurationLeavesRevisionsUnchanged() public {
        bytes4 unauthorized = bytes4(keccak256("Unauthorized()"));
        vm.expectRevert(unauthorized);
        vm.prank(address(11));
        routes.setRoute(A, address(11), address(primary), RandomnessIds420.METHOD_EXTERNAL_VRF, A, A, false);
        vm.expectRevert(unauthorized);
        vm.prank(address(11));
        profiles.setProfile(P, A, B, 60, 300, 2, 1, P, false);
        require(routes.route(A).revision == 1 && profiles.profile(P).revision == 1, "revision changed");
    }

    function testExactDeadlineBoundaries() public {
        bytes32 primaryLast = router.requestRandomness(P, D, U, 1300);
        bytes32 fallbackLast = router.requestRandomness(P, D, U, 1300);
        bytes32 expired = router.requestRandomness(P, D, U, 1300);
        vm.warp(1060);
        vm.expectRevert(RandomnessRouter420.FallbackTooEarly.selector);
        router.activateFallback(fallbackLast);
        (bytes32 output, bytes memory proof) = prove(primary, primaryLast, 17, 53);
        vm.prank(address(11));
        router.fulfillRandomness(primaryLast, output, proof);
        vm.warp(1300);
        vm.expectRevert(RandomnessRouter420.DeadlineNotReached.selector);
        router.voidExpired(expired);
        router.activateFallback(fallbackLast);
        (output, proof) = prove(fallbackVerifier, fallbackLast, 31, 71);
        vm.prank(address(12));
        router.fulfillRandomness(fallbackLast, output, proof);
        vm.warp(1301);
        router.voidExpired(expired);
        require(router.status(expired) == IRandomnessRouter420.Status.VOIDED);
    }

    function testWithholdingFallbackAndExpiry() public {
        bytes32 id = router.requestRandomness(P, D, U, 1300);
        bytes32 expired = router.requestRandomness(P, D, U, 1300);
        (bytes32 e, bytes memory proof) = prove(primary, id, 17, 53);
        vm.expectRevert(RandomnessRouter420.FallbackTooEarly.selector);
        router.activateFallback(id);
        vm.warp(1061);
        router.activateFallback(id);
        vm.expectRevert(RandomnessRouter420.UnauthorizedOperator.selector);
        vm.prank(address(11));
        router.fulfillRandomness(id, e, proof);
        (e, proof) = prove(fallbackVerifier, id, 31, 71);
        vm.prank(address(12));
        router.fulfillRandomness(id, e, proof);
        vm.warp(1301);
        router.voidExpired(expired);
        require(router.status(expired) == IRandomnessRouter420.Status.VOIDED);
    }

    function testRuntimeSubstitutionAndEmptyVerifierRejected() public {
        bytes32 id = router.requestRandomness(P, D, U, 1300);
        (bytes32 e, bytes memory proof) = prove(primary, id, 17, 53);
        vm.etch(address(primary), address(fallbackVerifier).code);
        vm.expectRevert(RandomnessRouter420.VerifierIdentityChanged.selector);
        vm.prank(address(11));
        router.fulfillRandomness(id, e, proof);
        vm.expectRevert(RandomnessRouter420.VerifierIdentityChanged.selector);
        router.requestRandomness(P, D, U, 1300);
        vm.expectRevert(RandomnessRouteRegistry420.InvalidVerifier.selector);
        routes.setRoute(A, address(11), address(999), RandomnessIds420.METHOD_EXTERNAL_VRF, A, A, true);
    }
}
