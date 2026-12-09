// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "../src/interfaces/genesis/ICapabilityRegistry420.sol";
import "../src/bet/BetAuthorization420.sol";
import "../src/bet/BetIds420.sol";
import "../src/bet/BetProfileRegistry420.sol";
import "../src/bet/BetRegistry420.sol";
import "../src/bet/BetTypes420.sol";
import "../src/bet/RandomnessRouter420.sol";

interface VmBetRandomness420 {
    function prank(address) external;
    function expectRevert(bytes4) external;
    function warp(uint256) external;
}

contract MockCapabilityRegistryBetRandomness420 is ICapabilityRegistry420 {
    mapping(bytes32 => CapabilityGrant) private _grants;
    mapping(bytes32 => bool) private _allowed;
    function setAllowed(address principal, bytes32 componentId, bytes32 capabilityId, bytes32 scopeHash, bool value) external {
        _allowed[keccak256(abi.encode(principal, componentId, capabilityId, scopeHash))] = value;
    }
    function grant(bytes32 grantId) external view returns (CapabilityGrant memory) { return _grants[grantId]; }
    function isAuthorized(address principal, bytes32 componentId, bytes32 capabilityId, bytes32 scopeHash, uint256) external view returns (bool) {
        return _allowed[keccak256(abi.encode(principal, componentId, capabilityId, scopeHash))];
    }
}

import {RandomnessRouter420 as CanonicalRouter} from "../src/randomness/RandomnessRouter420.sol";
import {RandomnessRouteRegistry420} from "../src/randomness/RandomnessRouteRegistry420.sol";
import {RandomnessProfileRegistry420} from "../src/randomness/RandomnessProfileRegistry420.sol";
import {RandomnessRegistry} from "../src/randomness/RandomnessRegistry.sol";
import {RandomnessIds420} from "../src/randomness/RandomnessIds420.sol";
import {IRandomnessRouter420} from "../src/interfaces/IRandomnessRouter420.sol";
import {IRandomnessVerifier420} from "../src/interfaces/IRandomnessVerifier420.sol";

contract AuthorityFixtureVerifier is IRandomnessVerifier420 {
    function verifyRandomness(bytes32 id, bytes32 domain, bytes32 purpose, bytes32 entropy, bytes calldata proof) external pure returns (bool) {
        return keccak256(proof) == keccak256(abi.encode(id, domain, purpose, entropy));
    }
}

contract BetRandomness420Test {
    VmBetRandomness420 constant vm = VmBetRandomness420(address(uint160(uint256(keccak256("hevm cheat code")))));
    address constant ADMIN = address(0xA11CE);
    address constant RECORDER = address(0xBEEF);
    address constant REQUESTER = address(0xCAFE);
    address constant PRIMARY = address(0x1111);
    address constant FALLBACK = address(0x2222);
    address constant PLAYER = address(0x3333);
    bytes32 constant PROFILE = keccak256("profile/randomness/v1");
    bytes32 constant WAGER = keccak256("wager/randomness/1");
    bytes32 constant GAME = keccak256("game/dice");
    bytes32 constant GAME_V1 = keccak256("game/dice/v1");
    bytes32 constant VAULT = keccak256("vault/1");

    struct Suite { MockCapabilityRegistryBetRandomness420 caps; BetAuthorization420 auth; BetProfileRegistry420 profiles; BetRegistry420 wagers; RandomnessRouter420 router; CanonicalRouter canonical; }

    function _allow(Suite memory s, address principal, bytes32 action, bytes32 scope) private {
        s.caps.setAllowed(principal, BetIds420.COMPONENT_BET, action, scope, true);
    }

    function _deploy() private returns (Suite memory) {
        Suite memory s = _deployWithMethod(RandomnessRouter420.Method.THRESHOLD_VRF, RandomnessIds420.METHOD_NATIVE_THRESHOLD_VRF);
        vm.prank(ADMIN); s.router.bindCanonicalProfile(PROFILE, PROFILE);
        return s;
    }

    function _deployWithMethod(RandomnessRouter420.Method method, bytes32 canonicalMethod) private returns (Suite memory s) {
        s.caps = new MockCapabilityRegistryBetRandomness420();
        s.auth = new BetAuthorization420(address(s.caps));
        s.profiles = new BetProfileRegistry420(address(s.auth));
        s.wagers = new BetRegistry420(address(s.auth));
        s.router = new RandomnessRouter420(address(s.auth), address(s.profiles), address(s.wagers));
        _allow(s, ADMIN, BetIds420.ACTION_PROFILE_REGISTER, s.auth.scopeForProfile(PROFILE));
        vm.prank(ADMIN);
        s.profiles.registerProfile(PROFILE, keccak256("RANDOMNESS"), keccak256("manifest"), keccak256("artifact"));
        _allow(s, ADMIN, BetIds420.ACTION_RANDOMNESS_CONFIGURE, s.auth.scopeForProfile(PROFILE));
        RandomnessRouter420.RandomnessProfile memory p = RandomnessRouter420.RandomnessProfile(PROFILE, method, PRIMARY, address(0), 100, keccak256("security"), keccak256("dice-domain"), keccak256("randomness-manifest"), false);
        vm.prank(ADMIN);
        s.router.configureProfile(p);
        RandomnessRouteRegistry420 routes = new RandomnessRouteRegistry420(address(this));
        RandomnessProfileRegistry420 profiles = new RandomnessProfileRegistry420(address(this));
        RandomnessRegistry registry = new RandomnessRegistry(address(this));
        AuthorityFixtureVerifier verifier = new AuthorityFixtureVerifier();
        routes.setRoute(PROFILE, PRIMARY, address(verifier), canonicalMethod, keccak256("stake"), keccak256("meta"), true);
        profiles.setProfile(PROFILE, PROFILE, bytes32(0), 100, 1 days, RandomnessIds420.SECURITY_HIGH, RandomnessIds420.FALLBACK_VOID, keccak256("meta"), true);
        s.canonical = new CanonicalRouter(address(profiles), address(routes), address(registry));
        registry.bindRouter(address(s.canonical));
        _allow(s, ADMIN, BetIds420.ACTION_RANDOMNESS_CONFIGURE, s.auth.scopeGlobal());
        vm.prank(ADMIN); s.router.bindCanonicalAuthority(address(registry), address(s.canonical));
        _allow(s, RECORDER, BetIds420.ACTION_WAGER_RECORD, s.auth.scopeForVault(VAULT));
        BetTypes420.Wager memory w = BetTypes420.Wager(WAGER, PLAYER, keccak256("operator"), GAME, GAME_V1, address(0x4444), 1 ether, 2 ether, keccak256("params"), VAULT, PROFILE, keccak256("risk"), keccak256("settlement"), keccak256("access"), keccak256("rules"), 0, uint64(block.timestamp + 1 days), BetTypes420.WagerStatus.NONE);
        vm.prank(RECORDER);
        s.wagers.recordAccepted(w);
    }

    function _request(Suite memory s) private returns (uint64 fallbackAt) {
        _allow(s, REQUESTER, BetIds420.ACTION_RANDOMNESS_REQUEST, s.auth.scopeForWager(WAGER));
        vm.prank(REQUESTER);
        fallbackAt = s.router.requestRandomness(WAGER, keccak256("draw-context/base"));
    }

    function _resolve(Suite memory s) private returns (bytes32 entropy, bytes32 proofHash) {
        bytes32 id = s.router.canonicalRequest(WAGER);
        IRandomnessRouter420.Request memory request_ = s.canonical.request(id);
        bytes32 raw = keccak256("fixture entropy");
        bytes memory proof = abi.encode(id, request_.domain, request_.purpose, raw);
        vm.prank(PRIMARY); s.canonical.fulfillRandomness(id, raw, proof);
        return s.canonical.result(id);
    }

    function testProfileBindingRejectsMethodMismatch() public {
        Suite memory s = _deployWithMethod(RandomnessRouter420.Method.THRESHOLD_VRF, RandomnessIds420.METHOD_EXTERNAL_VRF);
        vm.expectRevert(RandomnessRouter420.InvalidConfiguration.selector);
        vm.prank(ADMIN); s.router.bindCanonicalProfile(PROFILE, PROFILE);
    }

    function testMatchingExternalMethodBindsAndRequests() public {
        Suite memory s = _deployWithMethod(RandomnessRouter420.Method.EXTERNAL_VRF, RandomnessIds420.METHOD_EXTERNAL_VRF);
        vm.prank(ADMIN); s.router.bindCanonicalProfile(PROFILE, PROFILE);
        _request(s);
        require(s.canonical.request(s.router.canonicalRequest(WAGER)).primaryMethod == RandomnessIds420.METHOD_EXTERNAL_VRF);
    }

    function testNewRequestRequiresMethodMatchAfterCanonicalRouteUpdate() public {
        Suite memory s = _deploy();
        RandomnessRouteRegistry420 routes = s.canonical.routeRegistry();
        routes.setRoute(PROFILE, PRIMARY, routes.route(PROFILE).verifier, RandomnessIds420.METHOD_EXTERNAL_VRF, keccak256("stake"), keccak256("meta"), true);
        _allow(s, REQUESTER, BetIds420.ACTION_RANDOMNESS_REQUEST, s.auth.scopeForWager(WAGER));
        vm.expectRevert(RandomnessRouter420.InvalidConfiguration.selector);
        vm.prank(REQUESTER); s.router.requestRandomness(WAGER, keccak256("draw-context/base"));
    }

    function testRequestDefaultDeny() public {
        Suite memory s = _deploy();
        vm.expectRevert(RandomnessRouter420.Unauthorized.selector);
        vm.prank(REQUESTER); s.router.requestRandomness(WAGER, keccak256("context"));
    }

    function testUnverifiedEntropyRejected() public {
        Suite memory s = _deploy(); _request(s);
        _allow(s, PRIMARY, BetIds420.ACTION_RANDOMNESS_FULFILL, s.auth.scopeForWager(WAGER));
        vm.expectRevert(RandomnessRouter420.CanonicalAuthorityRequired.selector);
        vm.prank(PRIMARY); s.router.fulfillPrimary(WAGER, keccak256("forged"), keccak256("proof"));
    }

    function testVerifiedFulfillmentAndRerollRejection() public {
        Suite memory s = _deploy(); _request(s);
        _allow(s, PRIMARY, BetIds420.ACTION_RANDOMNESS_FULFILL, s.auth.scopeForWager(WAGER));
        (bytes32 entropy, bytes32 proof) = _resolve(s);
        vm.prank(PRIMARY); bytes32 root = s.router.fulfillPrimary(WAGER, entropy, proof);
        require(s.router.rootOf(WAGER) == root, "root");
        vm.prank(PRIMARY); require(s.router.fulfillPrimary(WAGER, entropy, proof) == root, "retry");
        vm.expectRevert(RandomnessRouter420.CanonicalAuthorityRequired.selector);
        vm.prank(PRIMARY); s.router.fulfillPrimary(WAGER, keccak256("different"), proof);
        vm.expectRevert(RandomnessRouter420.CanonicalAuthorityRequired.selector);
        vm.prank(FALLBACK); s.router.fulfillFallback(WAGER, entropy, proof);
        vm.expectRevert(RandomnessRouter420.AlreadyRequested.selector);
        vm.prank(REQUESTER); s.router.requestRandomness(WAGER, keccak256("different context"));
    }

    function testCrossConsumerSubstitutionRejected() public {
        Suite memory s = _deploy(); _request(s);
        bytes32 foreign = s.canonical.requestRandomness(PROFILE, RandomnessIds420.DOMAIN_BET, s.router.canonicalPurpose(WAGER), uint64(block.timestamp + 100));
        bytes32 raw = keccak256("foreign");
        bytes memory proof = abi.encode(foreign, RandomnessIds420.DOMAIN_BET, s.router.canonicalPurpose(WAGER), raw);
        vm.prank(PRIMARY); s.canonical.fulfillRandomness(foreign, raw, proof);
        (bytes32 entropy, bytes32 proofHash) = s.canonical.result(foreign);
        _allow(s, PRIMARY, BetIds420.ACTION_RANDOMNESS_FULFILL, s.auth.scopeForWager(WAGER));
        vm.expectRevert(RandomnessRouter420.CanonicalAuthorityRequired.selector);
        vm.prank(PRIMARY); s.router.fulfillPrimary(WAGER, entropy, proofHash);
    }

    function testWrongProviderCannotFulfill() public {
        Suite memory s = _deploy(); _request(s);
        (bytes32 entropy, bytes32 proof) = _resolve(s);
        vm.expectRevert(RandomnessRouter420.WrongProvider.selector);
        vm.prank(FALLBACK); s.router.fulfillPrimary(WAGER, entropy, proof);
    }

    function testDeprecatedProfileDoesNotDestroyAcceptedRequest() public {
        Suite memory s = _deploy(); _request(s);
        _allow(s, ADMIN, BetIds420.ACTION_PROFILE_DEPRECATE, s.auth.scopeForProfile(PROFILE));
        vm.prank(ADMIN); s.profiles.deprecate(PROFILE);
        (bytes32 entropy, bytes32 proof) = _resolve(s);
        _allow(s, PRIMARY, BetIds420.ACTION_RANDOMNESS_FULFILL, s.auth.scopeForWager(WAGER));
        vm.prank(PRIMARY); require(s.router.fulfillPrimary(WAGER, entropy, proof) != bytes32(0), "historical request");
    }
}
