// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "../../src/apps/ProtocolRegistry.sol";
import "../../src/governance/GovernanceTimelock.sol";
import "../../src/randomness/RandomnessRouter420.sol";
import "../../src/randomness/Bn254RandomnessVerifier420.sol";

interface VmGenesisRandomness420 {
    function readFile(
        string calldata
    ) external view returns (string memory);
    function parseJsonBytes(
        string calldata,
        string calldata
    ) external pure returns (bytes memory);
    function parseJsonBytes32(
        string calldata,
        string calldata
    ) external pure returns (bytes32);
    function etch(
        address,
        bytes calldata
    ) external;
    function store(
        address,
        bytes32,
        bytes32
    ) external;
    function load(
        address,
        bytes32
    ) external view returns (bytes32);
    function prank(
        address
    ) external;
    function warp(
        uint256
    ) external;
    function expectRevert(
        bytes4
    ) external;
    function expectRevert(
        bytes calldata
    ) external;
}

contract GenesisDeploymentRehearsal420Test {
    VmGenesisRandomness420 private constant vm =
        VmGenesisRandomness420(address(uint160(uint256(keccak256("hevm cheat code")))));
    RandomnessRegistry private constant REGISTRY = RandomnessRegistry(address(0x0428));
    GovernanceTimelock private constant TIMELOCK = GovernanceTimelock(payable(address(0x0429)));
    ProtocolRegistry private constant PROTOCOL = ProtocolRegistry(address(0x0434));
    address private constant BOOTSTRAP = address(0x0437);

    bytes32 private constant COMPONENT = keccak256("420/APP/420RANDOM/RANDOMNESS_ROUTER");
    bytes32 private constant SERVICE = keccak256("420/service/randomness/v1");
    bytes32 private constant METADATA = keccak256("420/RANDOMNESS/RELEASE/METADATA/V1");
    bytes32 private constant PRIMARY = keccak256("local primary");
    bytes32 private constant FALLBACK = keccak256("local fallback");
    bytes32 private constant PROFILE = keccak256("local profile");
    bytes32 private constant DOMAIN = keccak256("local domain");
    bytes32 private constant PURPOSE = keccak256("local purpose");

    RandomnessRouter420 private router;
    RandomnessRouteRegistry420 private routes;
    RandomnessProfileRegistry420 private profiles;
    bytes32 private dependencyRoot;
    bytes32 private manifestHash;
    bytes32 private interfaceHash;
    uint256 private nextOperation;

    function _install(
        address canonical,
        address deployed,
        string memory name
    ) private {
        string memory artifact = vm.readFile(string.concat("rehearsal/", name, ".json"));
        bytes memory runtime = vm.parseJsonBytes(artifact, ".deployedBytecode");
        bytes32 expected = vm.parseJsonBytes32(artifact, ".runtimeCodeHash");
        require(keccak256(runtime) == expected && deployed.codehash == expected, "predeploy runtime drift");
        vm.etch(canonical, runtime);
        require(canonical.codehash == expected, "canonical runtime materialization");
    }

    function setUp() public {
        require(block.chainid == 31337, "isolated local rehearsal only");
        vm.warp(1000);
        _install(address(REGISTRY), address(new RandomnessRegistry(address(TIMELOCK))), "RandomnessRegistry");
        _install(address(PROTOCOL), address(new ProtocolRegistry(address(TIMELOCK))), "ProtocolRegistry");
        GovernanceTimelock fresh = new GovernanceTimelock(BOOTSTRAP);
        _install(address(TIMELOCK), address(fresh), "GovernanceTimelock");
        bytes32 scheduler = vm.load(address(fresh), bytes32(0));
        require(scheduler == bytes32(uint256(uint160(BOOTSTRAP))), "constructor scheduler storage drift");
        vm.store(address(TIMELOCK), bytes32(0), scheduler);
        require(vm.load(address(REGISTRY), bytes32(0)) == 0, "registry initial storage");
        require(vm.load(address(TIMELOCK), bytes32(uint256(1))) == 0, "operation storage");
        require(REGISTRY.governanceTimelock() == address(TIMELOCK), "registry immutable");
        require(PROTOCOL.governanceTimelock() == address(TIMELOCK), "protocol immutable");
        require(TIMELOCK.bootstrapGovernor() == BOOTSTRAP && TIMELOCK.scheduler() == BOOTSTRAP, "timelock authority");
        require(!TIMELOCK.civicAuthorityActivated(), "unexpected Civic authority");
        require(PROTOCOL.getService(SERVICE).version == 0, "protocol initial storage");

        routes = new RandomnessRouteRegistry420(address(TIMELOCK));
        profiles = new RandomnessProfileRegistry420(address(TIMELOCK));
        router = new RandomnessRouter420(address(profiles), address(routes), address(REGISTRY));
        require(routes.governanceTimelock() == address(TIMELOCK), "route constructor");
        require(profiles.governanceTimelock() == address(TIMELOCK), "profile constructor");
        require(address(router.routeRegistry()) == address(routes), "router route constructor");
        require(address(router.profileRegistry()) == address(profiles), "router profile constructor");
        require(address(router.randomnessRegistry()) == address(REGISTRY), "router canonical registry");
        dependencyRoot = keccak256(
            abi.encode(
                address(routes),
                address(profiles),
                address(REGISTRY),
                address(router),
                address(routes).codehash,
                address(profiles).codehash,
                address(REGISTRY).codehash,
                address(router).codehash
            )
        );
        manifestHash = keccak256(bytes(vm.readFile("rehearsal/bundle.json")));
        interfaceHash = vm.parseJsonBytes32(
            vm.readFile("rehearsal/bundle.json"), ".protocol_registry_identity.router_interface_abi_hash"
        );
    }

    function _schedule(
        address target,
        bytes memory data
    ) private returns (bytes32 id) {
        id = keccak256(abi.encode(++nextOperation, target, data));
        vm.prank(BOOTSTRAP);
        TIMELOCK.schedule(id, target, 0, data, GovernanceTimelock.Class.G4);
    }

    function _govern(
        address target,
        bytes memory data
    ) private {
        bytes32 id = _schedule(target, data);
        vm.warp(block.timestamp + TIMELOCK.G4_DELAY());
        TIMELOCK.execute(id);
    }

    function _register() private {
        _govern(
            address(PROTOCOL),
            abi.encodeCall(
                PROTOCOL.registerComponent,
                (
                    COMPONENT,
                    address(router),
                    Types420.Version({ major: 1, minor: 0, patch: 0 }),
                    Types420.Lifecycle.ACTIVE
                )
            )
        );
    }

    function _publish(
        address implementation,
        bytes32 interfaceIdentity
    ) private {
        _govern(
            address(PROTOCOL),
            abi.encodeCall(
                PROTOCOL.publishRegisteredService,
                (
                    SERVICE,
                    implementation,
                    METADATA,
                    1,
                    true,
                    ProtocolRegistry.ComponentType.SERVICE,
                    manifestHash,
                    dependencyRoot,
                    interfaceIdentity
                )
            )
        );
    }

    function _bindingReady() private view returns (bool) {
        Types420.ContractRef memory component = PROTOCOL.component(COMPONENT);
        ProtocolRegistry.Service memory service = PROTOCOL.getService(SERVICE);
        ProtocolRegistry.RegistrationProfile memory profile = PROTOCOL.getRegistrationProfile(SERVICE, 1);
        return REGISTRY.randomnessRouter() == address(0) && component.implementation == address(router)
            && component.runtimeCodeHash == address(router).codehash && component.lifecycle == Types420.Lifecycle.ACTIVE
            && service.implementation == address(router) && service.codeHash == address(router).codehash
            && service.active && service.version == 1 && service.metadataHash == METADATA
            && profile.componentType == ProtocolRegistry.ComponentType.SERVICE && profile.manifestHash == manifestHash
            && profile.interfaceHash == interfaceHash && profile.dependencyRoot == dependencyRoot;
    }

    function testBindingPreflightRejectsUnpublishedOrMismatchedService() public {
        require(!_bindingReady(), "unpublished router was eligible");
        _register();
        require(!_bindingReady(), "component alone was eligible");
        RandomnessRouter420 other = new RandomnessRouter420(address(profiles), address(routes), address(REGISTRY));
        _publish(address(other), interfaceHash);
        require(!_bindingReady() && REGISTRY.randomnessRouter() == address(0), "mismatched router was eligible");
    }

    function testBindingPreflightRejectsWrongInterfaceCommitment() public {
        _register();
        _publish(address(router), bytes32(uint256(interfaceHash) ^ 1));
        require(!_bindingReady() && REGISTRY.randomnessRouter() == address(0), "incorrect ABI commitment was eligible");
    }

    function testCanonicalDeploymentAndRandomnessLifecycle() public {
        _register();
        _publish(address(router), interfaceHash);
        require(_bindingReady(), "publication preflight");
        (address published, uint32 version) = PROTOCOL.resolveActive(SERVICE);
        require(published == address(router) && version == 1, "service discovery");

        bytes memory bind = abi.encodeCall(REGISTRY.bindRouter, (published));
        vm.expectRevert(bytes4(keccak256("Unauthorized()")));
        REGISTRY.bindRouter(published);
        bytes32 id = _schedule(address(REGISTRY), bind);
        vm.expectRevert(abi.encodeWithSignature("Error(string)", "timelocked"));
        TIMELOCK.execute(id);
        vm.warp(block.timestamp + TIMELOCK.G4_DELAY());
        require(_bindingReady(), "publication changed before execution");
        TIMELOCK.execute(id);
        require(REGISTRY.randomnessRouter() == published, "canonical binding");
        bytes32 duplicate = _schedule(address(REGISTRY), bind);
        vm.warp(block.timestamp + TIMELOCK.G4_DELAY());
        vm.expectRevert(abi.encodeWithSignature("Error(string)", "execution failed"));
        TIMELOCK.execute(duplicate);
        require(REGISTRY.randomnessRouter() == published && !_bindingReady(), "binding was not terminal");

        Bn254RandomnessVerifier420 primary = new Bn254RandomnessVerifier420(1, 2);
        Bn254RandomnessVerifier420 fallbackVerifier = new Bn254RandomnessVerifier420(1, 2);
        _govern(
            address(routes),
            abi.encodeCall(
                routes.setRoute,
                (PRIMARY, address(11), address(primary), RandomnessIds420.METHOD_EXTERNAL_VRF, PRIMARY, PRIMARY, true)
            )
        );
        _govern(
            address(routes),
            abi.encodeCall(
                routes.setRoute,
                (
                    FALLBACK,
                    address(12),
                    address(fallbackVerifier),
                    RandomnessIds420.METHOD_EXTERNAL_VRF,
                    FALLBACK,
                    FALLBACK,
                    true
                )
            )
        );
        _govern(
            address(profiles),
            abi.encodeCall(
                profiles.setProfile,
                (PROFILE, PRIMARY, FALLBACK, uint32(60), uint32(300), uint8(2), uint8(1), PROFILE, true)
            )
        );
        uint64 deadline = uint64(block.timestamp + 300);
        RandomnessRouter420 canonical = RandomnessRouter420(published);
        bytes32 first = canonical.requestRandomness(PROFILE, DOMAIN, PURPOSE, deadline);
        bytes32 delayed = canonical.requestRandomness(PROFILE, DOMAIN, PURPOSE, deadline);
        bytes32 expired = canonical.requestRandomness(PROFILE, DOMAIN, PURPOSE, deadline);
        _fulfill(primary, first, address(11), PRIMARY);
        vm.warp(block.timestamp + 61);
        canonical.activateFallback(delayed);
        _fulfill(fallbackVerifier, delayed, address(12), FALLBACK);
        vm.warp(uint256(deadline) + 1);
        canonical.voidExpired(expired);
        require(canonical.status(expired) == IRandomnessRouter420.Status.VOIDED, "void status");
        require(!REGISTRY.record(expired).fulfilled, "void created registry result");
    }

    function _fulfill(
        Bn254RandomnessVerifier420 verifier,
        bytes32 id,
        address operator,
        bytes32 routeId
    ) private {
        // Disposable EVM fixture uses public scalar one. With test nonce one, gamma and v equal h.
        Bn254RandomnessVerifier420.Point memory h = verifier.hashPoint(id, DOMAIN, PURPOSE);
        uint256 c = verifier.challenge(id, DOMAIN, PURPOSE, h, h, Bn254RandomnessVerifier420.Point(1, 2), h);
        bytes memory proof = abi.encode(h.x, h.y, c, addmod(1, c, verifier.Q()));
        bytes32 output = verifier.entropy(id, DOMAIN, PURPOSE, h);
        vm.prank(operator);
        router.fulfillRandomness(id, output, proof);
        RandomnessRegistry.Record memory record = REGISTRY.record(id);
        (bytes32 result, bytes32 proofHash) = router.result(id);
        require(
            record.fulfilled && record.routeId == routeId && record.randomness == result, "canonical registry result"
        );
        require(record.proofHash == keccak256(proof) && proofHash == record.proofHash, "canonical proof commitment");
    }
}
