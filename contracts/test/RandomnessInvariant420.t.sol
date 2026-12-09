// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "./Randomness420.t.sol";

contract RandomnessLifecycleHandler420 {
    bytes32 public constant PROFILE = keccak256("invariant profile");
    bytes32 public constant DOMAIN = keccak256("invariant domain");
    bytes32 public constant PURPOSE = keccak256("invariant purpose");
    VmRandomness420 private constant vm = VmRandomness420(address(uint160(uint256(keccak256("hevm cheat code")))));
    RandomnessRouter420 public immutable router;
    RandomnessRegistry public immutable registry;
    bytes32 public immutable requestId;
    RandomnessRegistry.Record private terminalRecord;
    IRandomnessRouter420.Status public terminalStatus;
    uint256 public resolutions;
    uint256 public terminalTransitions;

    constructor() {
        MockRandomnessVerifier420 verifier = new MockRandomnessVerifier420();
        RandomnessRouteRegistry420 routes = new RandomnessRouteRegistry420(address(this));
        RandomnessProfileRegistry420 profiles = new RandomnessProfileRegistry420(address(this));
        bytes32 primary = keccak256("invariant primary");
        bytes32 fallbackRoute = keccak256("invariant fallback");
        routes.setRoute(
            primary, address(this), address(verifier), RandomnessIds420.METHOD_EXTERNAL_VRF, primary, primary, true
        );
        routes.setRoute(
            fallbackRoute,
            address(this),
            address(verifier),
            RandomnessIds420.METHOD_EXTERNAL_VRF,
            fallbackRoute,
            fallbackRoute,
            true
        );
        profiles.setProfile(PROFILE, primary, fallbackRoute, 60, 300, 2, 1, PROFILE, true);
        registry = new RandomnessRegistry(address(this));
        router = new RandomnessRouter420(address(profiles), address(routes), address(registry));
        registry.bindRouter(address(router));
        requestId = router.requestRandomness(PROFILE, DOMAIN, PURPOSE, uint64(block.timestamp + 300));
    }

    function advanceTime(
        uint8 elapsed
    ) external {
        vm.warp(block.timestamp + elapsed);
    }

    function activateFallback() external {
        try router.activateFallback(requestId) { } catch { }
    }

    function expire() external {
        try router.voidExpired(requestId) {
            _captureTerminal(IRandomnessRouter420.Status.VOIDED);
        } catch { }
    }

    function fulfill(
        bytes32 value
    ) external {
        bytes memory proof = abi.encode(keccak256(abi.encode(requestId, DOMAIN, PURPOSE, value)));
        try router.fulfillRandomness(requestId, value, proof) {
            ++resolutions;
            _captureTerminal(IRandomnessRouter420.Status.FULFILLED);
        } catch { }
    }

    function _captureTerminal(
        IRandomnessRouter420.Status status
    ) private {
        ++terminalTransitions;
        if (terminalStatus != IRandomnessRouter420.Status.NONE) return;
        terminalStatus = status;
        terminalRecord = registry.record(requestId);
    }

    function terminalDigest() external view returns (bytes32) {
        return keccak256(abi.encode(terminalRecord));
    }
}

contract RandomnessInvariant420Test {
    RandomnessLifecycleHandler420 private handler;

    function setUp() public {
        handler = new RandomnessLifecycleHandler420();
    }

    function targetContracts() external view returns (address[] memory targets) {
        targets = new address[](1);
        targets[0] = address(handler);
    }

    function invariant_terminalStateAndResultAreImmutable() public view {
        bytes32 id = handler.requestId();
        IRandomnessRouter420.Status status = handler.router().status(id);
        RandomnessRegistry.Record memory record = handler.registry().record(id);
        require(record.exists && record.bindingHash != bytes32(0), "request binding missing");
        require(handler.resolutions() <= 1 && handler.terminalTransitions() <= 1, "duplicate terminal transition");
        require(record.fulfilled == (status == IRandomnessRouter420.Status.FULFILLED), "registry/router disagree");
        if (handler.terminalStatus() != IRandomnessRouter420.Status.NONE) {
            require(status == handler.terminalStatus(), "terminal status changed");
            require(keccak256(abi.encode(record)) == handler.terminalDigest(), "terminal record changed");
        }
    }
}
