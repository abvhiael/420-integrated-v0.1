// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "./ResourceSessionBoundary420.sol";

import "../interfaces/I420System.sol";
import "./ResourceAuthorization420.sol";
import "./StorageProofIds420.sol";
import "./StorageFullCiphertextVerifier420.sol";

contract StorageProofSchemeRegistry420 is I420System {
    struct Scheme { address verifier; bytes32 proofClass; bytes32 specHash; uint64 maxProofDelay; bool active; bool exists; }
    ResourceAuthorization420 public immutable authorization;
    mapping(bytes32 => Scheme) private _schemes;
    mapping(bytes32 => bytes32) private _verifierCodeHash;
    error ZeroAddress(); error InvalidScheme(); error SchemeExists(); error SchemeNotFound(); error Unauthorized(); error NoChange();
    event StorageProofSchemeRegistered(bytes32 indexed proofSchemeId, address indexed verifier, bytes32 indexed proofClass, bytes32 specHash, uint64 maxProofDelay);
    event StorageProofSchemeStateChanged(bytes32 indexed proofSchemeId, bool active);
    constructor(address authorization_) { if (authorization_ == address(0)) revert ZeroAddress(); authorization = ResourceAuthorization420(authorization_); }
    function systemName() external pure returns (string memory) { return "StorageProofSchemeRegistry420"; }
    function protocolVersion() external pure returns (uint32) { return 1; }
    bytes32 public constant FULL_CIPHERTEXT_SPEC = keccak256("420/STORAGE/FULL_CIPHERTEXT_KECCAK256/V1");
    function isProductionScheme(bytes32 id) public view returns(bool) {
        Scheme memory scheme = _schemes[id];
        return scheme.exists && scheme.active && scheme.specHash == FULL_CIPHERTEXT_SPEC
            && scheme.proofClass == StorageProofIds420.PROOF_AVAILABILITY_WINDOW
            && _validVerifier(id,scheme.verifier) && scheme.verifier.codehash == keccak256(type(StorageFullCiphertextVerifier420).runtimeCode);
    }
    function verifierCodeHash(bytes32 id) external view returns(bytes32) { return _verifierCodeHash[id]; }
    function registerScheme(bytes32 proofSchemeId, address verifier, bytes32 proofClass, bytes32 specHash, uint64 maxProofDelay) external {
        ResourceSessionBoundary420.requireOwner(msg.sender);
        if (proofSchemeId == bytes32(0) || verifier.code.length == 0 || specHash == bytes32(0) || maxProofDelay == 0 || !StorageProofIds420.validProofClass(proofClass)) revert InvalidScheme();
        if (specHash == FULL_CIPHERTEXT_SPEC && (proofClass != StorageProofIds420.PROOF_AVAILABILITY_WINDOW
            || verifier.codehash != keccak256(type(StorageFullCiphertextVerifier420).runtimeCode))) revert InvalidScheme();
        if (_schemes[proofSchemeId].exists) revert SchemeExists();
        if (!authorization.isProofSchemeAuthorized(msg.sender, proofSchemeId, StorageProofIds420.ACTION_REGISTER_PROOF_SCHEME)) revert Unauthorized();
        _verifierCodeHash[proofSchemeId] = verifier.codehash;
        _schemes[proofSchemeId] = Scheme(verifier, proofClass, specHash, maxProofDelay, true, true);
        emit StorageProofSchemeRegistered(proofSchemeId, verifier, proofClass, specHash, maxProofDelay);
    }
    function setSchemeActive(bytes32 proofSchemeId, bool active) external {
        ResourceSessionBoundary420.requireOwner(msg.sender);
        Scheme storage scheme = _get(proofSchemeId);
        if (scheme.active == active) revert NoChange();
        if (!authorization.isProofSchemeAuthorized(msg.sender, proofSchemeId, StorageProofIds420.ACTION_SET_PROOF_SCHEME_STATE)) revert Unauthorized();
        if (active && !_validVerifier(proofSchemeId, scheme.verifier)) revert InvalidScheme();
        scheme.active = active;
        emit StorageProofSchemeStateChanged(proofSchemeId, active);
    }
    function getScheme(bytes32 proofSchemeId) external view returns (Scheme memory) { return _get(proofSchemeId); }
    function isActive(bytes32 proofSchemeId) external view returns (bool) { Scheme storage scheme = _schemes[proofSchemeId]; return scheme.exists && scheme.active && _validVerifier(proofSchemeId, scheme.verifier); }
    function _validVerifier(bytes32 id, address verifier) private view returns (bool) { return verifier.code.length != 0 && verifier.codehash == _verifierCodeHash[id]; }
    function _get(bytes32 proofSchemeId) private view returns (Scheme storage scheme) { scheme = _schemes[proofSchemeId]; if (!scheme.exists) revert SchemeNotFound(); }
}
