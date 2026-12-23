// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

/// @notice Immutable application release descriptor for extension registration.
/// @dev No token, signing, execution, moderation, reward or upgrade authority.
/// Registry governance alone decides whether a release is approved and active.
contract SmokeSignalsApplication420 {
    bytes32 public constant serviceId = keccak256("420/service/smoke-signals/v1");
    bytes32 public constant originHash = keccak256("https://smokesignals.420integrated.org");
    bytes32 public immutable manifestHash;
    constructor(bytes32 manifestHash_) {
        require(manifestHash_ != bytes32(0), "manifest required");
        manifestHash = manifestHash_;
    }
    function systemName() external pure returns (string memory) { return "SmokeSignals"; }
    function protocolVersion() external pure returns (uint32) { return 1; }
}
