// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import {RandomnessRouter420 as BetRouter} from "../../src/bet/RandomnessRouter420.sol";
import {RandomnessRouter420 as CanonicalRouter} from "../../src/randomness/RandomnessRouter420.sol";
import {RandomnessRegistry} from "../../src/randomness/RandomnessRegistry.sol";
import {RandomnessRouteRegistry420} from "../../src/randomness/RandomnessRouteRegistry420.sol";
import {RandomnessProfileRegistry420} from "../../src/randomness/RandomnessProfileRegistry420.sol";
import {RandomnessIds420} from "../../src/randomness/RandomnessIds420.sol";
import {IRandomnessRouter420} from "../../src/interfaces/IRandomnessRouter420.sol";
import {IRandomnessVerifier420} from "../../src/interfaces/IRandomnessVerifier420.sol";

interface VmCanonicalBetFixture {
    function prank(address) external;
}

/// @dev Test-only proof fixture; no production deployment may use this verifier.
contract CanonicalBetFixtureVerifier is IRandomnessVerifier420 {
    function verifyRandomness(bytes32 id, bytes32 domain, bytes32 purpose, bytes32 entropy, bytes calldata proof) external pure returns (bool) {
        return keccak256(proof) == keccak256(abi.encode(id, domain, purpose, entropy));
    }
}

library CanonicalBetFixture {
    VmCanonicalBetFixture private constant vm = VmCanonicalBetFixture(address(uint160(uint256(keccak256("hevm cheat code")))));

    function bind(BetRouter bet, address admin, bytes32 profile, address provider) internal {
        RandomnessRegistry registry = new RandomnessRegistry(address(this));
        RandomnessRouteRegistry420 routes = new RandomnessRouteRegistry420(address(this));
        RandomnessProfileRegistry420 profiles = new RandomnessProfileRegistry420(address(this));
        CanonicalBetFixtureVerifier verifier = new CanonicalBetFixtureVerifier();
        routes.setRoute(profile, provider, address(verifier), RandomnessIds420.METHOD_NATIVE_THRESHOLD_VRF, keccak256("fixture-stake"), keccak256("fixture-route"), true);
        profiles.setProfile(profile, profile, bytes32(0), 100, 7 days, RandomnessIds420.SECURITY_HIGH, RandomnessIds420.FALLBACK_VOID, keccak256("fixture-profile"), true);
        CanonicalRouter canonical = new CanonicalRouter(address(profiles), address(routes), address(registry));
        registry.bindRouter(address(canonical));
        vm.prank(admin); bet.bindCanonicalAuthority(address(registry), address(canonical));
        vm.prank(admin); bet.bindCanonicalProfile(profile, profile);
    }

    function resolve(BetRouter bet, address provider, bytes32 wager, bytes32 raw) internal returns (bytes32 root) {
        IRandomnessRouter420 canonical = bet.canonicalRouter();
        bytes32 id = bet.canonicalRequest(wager);
        IRandomnessRouter420.Request memory req = canonical.request(id);
        bytes memory proof = abi.encode(id, req.domain, req.purpose, raw);
        vm.prank(provider); canonical.fulfillRandomness(id, raw, proof);
        (bytes32 entropy, bytes32 proofHash) = canonical.result(id);
        vm.prank(provider); return bet.fulfillPrimary(wager, entropy, proofHash);
    }
}
