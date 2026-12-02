// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "./ResourceSessionBoundary420.sol";

import "../interfaces/I420System.sol";
import "./ResourceAuthorization420.sol";
import "./StorageProofIds420.sol";
import "./StorageFullCiphertextVerifier420.sol";
import "./StoragePrivateWitnessVerifier420.sol";

contract StorageProofSchemeRegistry420 is I420System {
    struct Scheme { address verifier; bytes32 proofClass; bytes32 specHash; uint64 maxProofDelay; bool active; bool exists; }
    ResourceAuthorization420 public immutable authorization;
    mapping(bytes32 => Scheme) private _schemes;
    mapping(bytes32 => bytes32) private _verifierCodeHash;
    mapping(bytes32 => bytes32) public schemeProvenance;
    bytes32 public constant PRIVATE_WITNESS_SPEC = keccak256("420/STORAGE/ZK_FULL_SHARD_MIMC_BN254/V1");
    event StorageVerifierProvenanceBound(bytes32 indexed schemeId, bytes32 indexed provenanceId);
    error ZeroAddress(); error InvalidScheme(); error SchemeExists(); error SchemeNotFound(); error Unauthorized(); error NoChange();
    event StorageProofSchemeRegistered(bytes32 indexed proofSchemeId, address indexed verifier, bytes32 indexed proofClass, bytes32 specHash, uint64 maxProofDelay);
    event StorageProofSchemeStateChanged(bytes32 indexed proofSchemeId, bool active);
    constructor(address authorization_) { if (authorization_ == address(0)) revert ZeroAddress(); authorization = ResourceAuthorization420(authorization_); }
    function systemName() external pure returns (string memory) { return "StorageProofSchemeRegistry420"; }
    function protocolVersion() external pure returns (uint32) { return 1; }
    bytes32 public constant FULL_CIPHERTEXT_SPEC = keccak256("420/STORAGE/FULL_CIPHERTEXT_KECCAK256/V1");
    function isProductionScheme(bytes32 id) public view virtual returns(bool) {
        // No currently registered verifier qualifies for recurring storage rewards.
        // The full-ciphertext verifier exposes its witness in public calldata.
        id;
        return false;
    }
    function verifierCodeHash(bytes32 id) external view returns(bytes32) { return _verifierCodeHash[id]; }
    function registerScheme(bytes32 proofSchemeId, address verifier, bytes32 proofClass, bytes32 specHash, uint64 maxProofDelay) external {
        ResourceSessionBoundary420.requireOwner(msg.sender);
        if (proofSchemeId == bytes32(0) || verifier.code.length == 0 || specHash == bytes32(0) || maxProofDelay == 0 || !StorageProofIds420.validProofClass(proofClass)) revert InvalidScheme();
        if (specHash == FULL_CIPHERTEXT_SPEC && (proofClass != StorageProofIds420.PROOF_AVAILABILITY_WINDOW
            || verifier.codehash != keccak256(type(StorageFullCiphertextVerifier420).runtimeCode))) revert InvalidScheme();
        if (specHash == PRIVATE_WITNESS_SPEC) revert InvalidScheme(); // must use explicit provenance registration
        if (_schemes[proofSchemeId].exists) revert SchemeExists();
        if (!authorization.isProofSchemeAuthorized(msg.sender, proofSchemeId, StorageProofIds420.ACTION_REGISTER_PROOF_SCHEME)) revert Unauthorized();
        _verifierCodeHash[proofSchemeId] = verifier.codehash;
        _schemes[proofSchemeId] = Scheme(verifier, proofClass, specHash, maxProofDelay, true, true);
        emit StorageProofSchemeRegistered(proofSchemeId, verifier, proofClass, specHash, maxProofDelay);
    }
    /// @notice Register an immutable candidate identity with explicit expected deployed code.
    /// @dev A capability grant attests candidate identity, not trusted-setup provenance or production eligibility.
    function registerPrivateWitnessScheme(bytes32 id,address verifier,bytes32 adapterHash,bytes32 provenance,uint64 delay) external {
        ResourceSessionBoundary420.requireOwner(msg.sender);
        if(id==0||verifier.code.length==0||verifier.codehash!=adapterHash||provenance==0||delay==0) revert InvalidScheme();
        if(_schemes[id].exists) revert SchemeExists();
        if(!authorization.isProofSchemeAuthorized(msg.sender,id,StorageProofIds420.ACTION_REGISTER_PROOF_SCHEME)) revert Unauthorized();
        StoragePrivateWitnessVerifier420 v=StoragePrivateWitnessVerifier420(verifier);
        if(v.SPEC()!=PRIVATE_WITNESS_SPEC||v.provenanceId()!=provenance||v.core().codehash!=v.coreCodeHash()) revert InvalidScheme();
        _verifierCodeHash[id]=adapterHash;
        schemeProvenance[id]=provenance;
        _schemes[id]=Scheme(verifier,StorageProofIds420.PROOF_AVAILABILITY_WINDOW,PRIVATE_WITNESS_SPEC,delay,true,true);
        emit StorageProofSchemeRegistered(id,verifier,StorageProofIds420.PROOF_AVAILABILITY_WINDOW,PRIVATE_WITNESS_SPEC,delay);
        emit StorageVerifierProvenanceBound(id,provenance);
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
    function _validVerifier(bytes32 id, address verifier) private view returns (bool) { if(verifier.code.length == 0 || verifier.codehash != _verifierCodeHash[id]) return false;
        if(_schemes[id].specHash != PRIVATE_WITNESS_SPEC) return true;
        StoragePrivateWitnessVerifier420 v=StoragePrivateWitnessVerifier420(verifier);
        return schemeProvenance[id]!=0 && v.provenanceId()==schemeProvenance[id] && v.core().codehash==v.coreCodeHash(); }
    function _get(bytes32 proofSchemeId) private view returns (Scheme storage scheme) { scheme = _schemes[proofSchemeId]; if (!scheme.exists) revert SchemeNotFound(); }
}
