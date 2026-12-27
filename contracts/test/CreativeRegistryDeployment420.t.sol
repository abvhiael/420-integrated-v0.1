// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "../script/CreativeDeployment420.s.sol";
import "../src/apps/ProtocolRegistry.sol";

interface VmHZR02 {
    function prank(address) external;
    function expectRevert(bytes4) external;
    function expectRevert(bytes calldata) external;
}

contract HZR02GovernanceHarness {
    address immutable governor;
    constructor(address governor_) { governor = governor_; }
    function execute(address target, bytes calldata data) external {
        require(msg.sender == governor, "not governor");
        (bool ok, bytes memory ret) = target.call(data);
        if (!ok) assembly { revert(add(ret, 32), mload(ret)) }
    }
}

contract CreativeRegistryDeployment420Test {
    VmHZR02 private constant vm = VmHZR02(address(uint160(uint256(keccak256("hevm cheat code")))));
    bytes32 private constant MANIFEST = keccak256("HZ-R02/local-only/manifest");
    bytes32 private constant SERVICE = keccak256("HZ-R02/local-only/service");
    address private constant TREASURY = address(0x420);
    address private constant STRANGER = address(0xBAD);
    HZR02GovernanceHarness private governance;
    CreativeDeployment420.Kernel private k;
    ProtocolRegistry private canonical;

    function setUp() public {
        governance = new HZR02GovernanceHarness(address(this));
        canonical = new ProtocolRegistry(address(governance));
        k = CreativeDeployment420.deploy(address(governance), TREASURY);
        CreativeDeployment420.GovernanceCall[] memory calls = CreativeDeployment420.governanceCalls(k, MANIFEST);
        for (uint256 i; i < calls.length; ++i) governance.execute(calls[i].target, calls[i].data);
    }

    function testAll17ModulesAndConstructorBindings() public view {
        CreativeDeployment420.verify(k, address(governance), TREASURY, MANIFEST);
        require(!k.router.settlementSource(address(this)) && !k.playback.submitters(address(this)), "implicit operator authority");
    }

    function testCanonicalRegistryExplicitApprovalAndDiscovery() public {
        bytes memory publish = abi.encodeCall(canonical.publishRegisteredService, (SERVICE, address(k.protocol),
            MANIFEST, uint32(1), true, ProtocolRegistry.ComponentType.REGISTRY, MANIFEST,
            keccak256("local dependencies"), keccak256("local interface")));
        vm.expectRevert(ProtocolRegistry.UnapprovedServiceId.selector);
        governance.execute(address(canonical), publish);
        governance.execute(address(canonical), abi.encodeCall(canonical.approveServiceId, (SERVICE, MANIFEST)));
        governance.execute(address(canonical), publish);
        (address implementation, uint32 version) = canonical.resolveActive(SERVICE);
        require(implementation == address(k.protocol) && version == 1, "canonical discovery");
        governance.execute(address(canonical), abi.encodeCall(canonical.deprecateService, (SERVICE)));
        vm.expectRevert(ProtocolRegistry.UnknownService.selector);
        canonical.resolveActive(SERVICE);
    }

    function testUnauthorizedRegistrationAndWiring() public {
        CreativeDeployment420.GovernanceCall[] memory calls = CreativeDeployment420.governanceCalls(k, MANIFEST);
        for (uint256 i; i < calls.length; ++i) {
            vm.prank(STRANGER);
            (bool ok,) = calls[i].target.call(calls[i].data);
            require(!ok, "unauthorized governance call");
        }
        vm.prank(STRANGER);
        vm.expectRevert(abi.encodeWithSignature("Error(string)", "not governor"));
        governance.execute(address(k.protocol), calls[7].data);
    }

    function testRegistryRejectsEOAZeroCommitmentAndVersionRollback() public {
        bytes32 key = keccak256("WORK_REGISTRY");
        vm.expectRevert(CreativeErrors420.InvalidSource.selector);
        governance.execute(address(k.protocol), abi.encodeCall(k.protocol.registerModule, (key, STRANGER, uint32(2), MANIFEST)));
        vm.expectRevert(CreativeErrors420.InvalidId.selector);
        governance.execute(address(k.protocol), abi.encodeCall(k.protocol.registerModule, (key, address(k.works), uint32(2), bytes32(0))));
        vm.expectRevert(CreativeErrors420.InvalidTransition.selector);
        governance.execute(address(k.protocol), abi.encodeCall(k.protocol.registerModule, (key, address(k.works), uint32(1), MANIFEST)));
        vm.expectRevert(CreativeErrors420.InvalidTransition.selector);
        governance.execute(address(k.protocol), abi.encodeCall(k.protocol.registerModule, (key, address(k.works), uint32(3), MANIFEST)));
    }

    function testLifecycleAndHistoricalVersionPreservation() public {
        bytes32 key = keccak256("WORK_REGISTRY");
        governance.execute(address(k.protocol), abi.encodeCall(k.protocol.setLifecycle, (key, CreativeProtocolRegistry420.ModuleLifecycle.SETTLEMENT_ONLY)));
        vm.expectRevert(CreativeErrors420.InvalidState.selector);
        k.protocol.resolveActiveModule(key, 1, MANIFEST);
        governance.execute(address(k.protocol), abi.encodeCall(k.protocol.setLifecycle, (key, CreativeProtocolRegistry420.ModuleLifecycle.ARCHIVED)));
        vm.expectRevert(CreativeErrors420.InvalidTransition.selector);
        governance.execute(address(k.protocol), abi.encodeCall(k.protocol.setLifecycle, (key, CreativeProtocolRegistry420.ModuleLifecycle.ACTIVE)));
        WorkRegistry420 replacement = new WorkRegistry420(address(governance), address(k.profiles));
        bytes32 nextManifest = keccak256("local-v2");
        governance.execute(address(k.protocol), abi.encodeCall(k.protocol.registerModule, (key, address(replacement), uint32(2), nextManifest)));
        require(k.protocol.moduleAt(key, 1).implementation == address(k.works), "lost version history");
        require(k.protocol.moduleAt(key, 1).lifecycle == CreativeProtocolRegistry420.ModuleLifecycle.ARCHIVED, "lost lifecycle");
        require(k.protocol.resolveActiveModule(key, 2, nextManifest) == address(replacement), "new version");
    }

    function testFuzzWrongManifestFailsClosed(bytes32 wrong) public {
        if (wrong == MANIFEST) return;
        vm.expectRevert(CreativeErrors420.InvalidState.selector);
        k.protocol.resolveActiveModule(keccak256("WORK_REGISTRY"), 1, wrong);
    }

    function testDeploymentManifestInvariant() public view {
        CreativeDeployment420.verify(k, address(governance), TREASURY, MANIFEST);
    }
}
