// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "./IStorageProofVerifier420.sol";

interface IStorageGroth16Core420 {
    function verifyProof(uint256[8] calldata proof,uint256[6] calldata input) external view;
}

/// @notice Immutable candidate verifier adapter. No production or settlement authority.
/// @dev Scope is derived by the canonical caller; candidate legacy submission is deliberately denied.
contract StoragePrivateWitnessVerifier420 is IStorageProofVerifier420 {
    bytes32 public constant SPEC = keccak256("420/STORAGE/ZK_FULL_SHARD_MIMC_BN254/V1");
    uint256 private constant FR = 21888242871839275222246405745257275088548364400416034343698204186575808495617;
    address public immutable core;
    bytes32 public immutable coreCodeHash;
    bytes32 public immutable relationDigest;
    bytes32 public immutable verifyingKeyDigest;
    bytes32 public immutable bundleDigest;
    bytes32 public immutable provenanceId;
    error InvalidIdentity();
    constructor(address core_,bytes32 runtimeHash,bytes32 relation,bytes32 key,bytes32 bundle) {
        if(core_.code.length==0 || runtimeHash==bytes32(0) || core_.codehash!=runtimeHash
            || relation==bytes32(0)||key==bytes32(0)||bundle==bytes32(0)) revert InvalidIdentity();
        core=core_;coreCodeHash=runtimeHash;relationDigest=relation;verifyingKeyDigest=key;bundleDigest=bundle;
        provenanceId=keccak256(abi.encode("420/STORAGE/VERIFIER_PROVENANCE/V1",SPEC,block.chainid,core_,runtimeHash,relation,key,bundle));
    }
    function verifyStorageProof(bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,bytes32,uint64,bytes calldata) external pure returns(bool) {
        // The historical interface lacks canonical agreement/window scope.
        return false;
    }
    function verifyScoped(bytes32 root,bytes32 scope,bytes32 challenge,bytes calldata encoded) external view returns(bool) {
        if(core.codehash!=coreCodeHash||root==0||scope==0||challenge==0||uint256(root)>=FR||encoded.length!=288)return false;
        (uint256[8] memory p,uint256 response)=abi.decode(encoded,(uint256[8],uint256));
        if(response>=FR)return false;
        uint256[6] memory x=[uint256(root),uint256(scope)>>128,uint256(uint128(uint256(scope))),uint256(challenge)>>128,uint256(uint128(uint256(challenge))),response];
        try IStorageGroth16Core420(core).verifyProof(p,x) {return true;} catch {return false;}
    }
}
