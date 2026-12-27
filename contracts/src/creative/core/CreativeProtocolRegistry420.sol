// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "../../system/SystemAccess.sol";
import "../shared/CreativeErrors420.sol";
import "../shared/CreativeEvents420.sol";

contract CreativeProtocolRegistry420 is SystemAccess, CreativeEvents420 {
    enum ModuleLifecycle { ACTIVE, DEPRECATED, SETTLEMENT_ONLY, ARCHIVED }

    struct ModuleRef {
        address implementation;
        uint32 version;
        ModuleLifecycle lifecycle;
        bytes32 manifestHash;
        uint64 activatedAt;
    }

    mapping(bytes32 => ModuleRef) private _modules;
    mapping(bytes32 => mapping(uint32 => ModuleRef)) private _history;
    mapping(bytes32 => mapping(uint32 => bytes32)) public moduleRuntimeCodeHash;

    event CreativeModuleLifecycleChanged(bytes32 indexed moduleKey, uint32 indexed version, ModuleLifecycle lifecycle);

    constructor(address governanceTimelock_) SystemAccess(governanceTimelock_) {}

    function registerModule(bytes32 moduleKey, address implementation, uint32 version, bytes32 manifestHash)
        external onlyGovernance
    {
        if (moduleKey == bytes32(0) || implementation == address(0) || version == 0 || manifestHash == bytes32(0)) {
            revert CreativeErrors420.InvalidId();
        }
        if (implementation.code.length == 0) revert CreativeErrors420.InvalidSource();
        ModuleRef storage previous = _modules[moduleKey];
        if (version != uint256(previous.version) + 1) revert CreativeErrors420.InvalidTransition();
        if (previous.version != 0 && previous.lifecycle == ModuleLifecycle.ACTIVE) {
            _history[moduleKey][previous.version].lifecycle = ModuleLifecycle.DEPRECATED;
            emit CreativeModuleLifecycleChanged(moduleKey, previous.version, ModuleLifecycle.DEPRECATED);
        }
        ModuleRef memory next = ModuleRef(implementation, version, ModuleLifecycle.ACTIVE, manifestHash, uint64(block.timestamp));
        _modules[moduleKey] = next;
        _history[moduleKey][version] = next;
        moduleRuntimeCodeHash[moduleKey][version] = implementation.codehash;
        emit CreativeModuleRegistered(moduleKey, implementation, version);
    }

    function setLifecycle(bytes32 moduleKey, ModuleLifecycle lifecycle) external onlyGovernance {
        ModuleRef storage ref = _modules[moduleKey];
        if (ref.implementation == address(0)) revert CreativeErrors420.NotFound();
        if (ref.lifecycle == lifecycle || ref.lifecycle == ModuleLifecycle.ARCHIVED) {
            revert CreativeErrors420.InvalidTransition();
        }
        if (lifecycle == ModuleLifecycle.ACTIVE &&
            (ref.implementation.code.length == 0 || ref.implementation.codehash != moduleRuntimeCodeHash[moduleKey][ref.version])) {
            revert CreativeErrors420.InvalidSource();
        }
        ref.lifecycle = lifecycle;
        _history[moduleKey][ref.version].lifecycle = lifecycle;
        emit CreativeModuleLifecycleChanged(moduleKey, ref.version, lifecycle);
    }

    function module(bytes32 moduleKey) external view returns (ModuleRef memory) {
        return _modules[moduleKey];
    }

    function moduleAt(bytes32 moduleKey, uint32 version) external view returns (ModuleRef memory) {
        return _history[moduleKey][version];
    }

    /// @notice Resolve only the exact active version, manifest and recorded runtime code.
    /// @dev Discovery does not grant any execution, custody or mutation authority.
    function resolveActiveModule(bytes32 moduleKey, uint32 expectedVersion, bytes32 expectedManifestHash)
        external view returns (address)
    {
        ModuleRef memory ref = _modules[moduleKey];
        if (ref.implementation == address(0) || ref.lifecycle != ModuleLifecycle.ACTIVE ||
            ref.version != expectedVersion || ref.manifestHash != expectedManifestHash ||
            ref.implementation.code.length == 0 ||
            ref.implementation.codehash != moduleRuntimeCodeHash[moduleKey][ref.version]) {
            revert CreativeErrors420.InvalidState();
        }
        return ref.implementation;
    }
}
