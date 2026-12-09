// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "../system/SystemAccess.sol";
import "../interfaces/I420System.sol";
import "./RandomnessIds420.sol";

/// @notice Governance-versioned registry of approved randomness provider routes.
/// @dev A route can represent a threshold committee or multi-provider adapter; applications never select operators directly.
contract RandomnessRouteRegistry420 is SystemAccess, I420System {
    struct Route {
        address operator;
        address verifier;
        bytes32 methodId;
        bytes32 stakeReference;
        bytes32 metadataHash;
        uint32 revision;
        bool active;
    }

    mapping(bytes32 => Route) private _routes;

    mapping(bytes32 => mapping(uint32 => bytes32)) public verifierCodeHash;

    // Approval binds the exact route tuple and runtime identity to independently retained evidence.
    mapping(bytes32 => bytes32) public approvalEvidence;
    bool public productionEnforced;
    address public reviewerA;
    address public reviewerB;
    mapping(bytes32 => uint64) public independentExpiry;
    mapping(bytes32 => bool) public revokedApproval;
    mapping(bytes32 => mapping(uint32 => bytes32)) public revisionBinding;
    uint256 public reviewerEpoch;
    mapping(bytes32 => uint256) public approvalEpoch;

    function setIndependentReviewers(
        address a,
        address b
    ) external onlyGovernance {
        if (a == address(0) || b == address(0) || a == b) revert UnapprovedProvider();
        reviewerA = a;
        reviewerB = b;
        ++reviewerEpoch;
    }

    function reviewDigest(
        bytes32 binding,
        bytes32 evidence,
        uint64 expiry
    ) public view returns (bytes32) {
        return keccak256(
            abi.encode(
                keccak256("420.INDEPENDENT.REVIEW.V1"),
                block.chainid,
                address(this),
                reviewerEpoch,
                binding,
                evidence,
                expiry
            )
        );
    }

    function submitIndependentApproval(
        bytes32 binding,
        bytes32 evidence,
        uint64 expiry,
        uint8[2] calldata v,
        bytes32[2] calldata r,
        bytes32[2] calldata s
    ) external {
        if (reviewerA == address(0) || evidence == bytes32(0) || expiry <= block.timestamp || revokedApproval[binding]) revert UnapprovedProvider();
        bytes32 digest = reviewDigest(binding, evidence, expiry);
        if (ecrecover(digest, v[0], r[0], s[0]) != reviewerA || ecrecover(digest, v[1], r[1], s[1]) != reviewerB) {
            revert UnapprovedProvider();
        }
        if (reviewerB == address(0) || approvalEvidence[binding] != evidence) revert UnapprovedProvider();
        independentExpiry[binding] = expiry;
        approvalEpoch[binding] = reviewerEpoch;
    }

    function revokeIndependentApproval(
        bytes32 binding
    ) external onlyGovernance {
        revokedApproval[binding] = true;
    }

    function _approved(
        bytes32 binding
    ) private view returns (bool) {
        return approvalEvidence[binding] != bytes32(0) && !revokedApproval[binding]
            && independentExpiry[binding] > block.timestamp && approvalEpoch[binding] == reviewerEpoch;
    }

    function isRevisionApproved(
        bytes32 routeId,
        uint32 revision
    ) external view returns (bool) {
        if (!productionEnforced && block.chainid == 31337) return true;
        return _approved(revisionBinding[routeId][revision]);
    }

    error UnapprovedProvider();
    event ProviderApproval(bytes32 indexed binding, bytes32 evidence);
    event ProductionEnforced();

    function providerBinding(
        address operator,
        address verifier,
        bytes32 methodId,
        bytes32 stakeReference,
        bytes32 metadataHash
    ) public view returns (bytes32) {
        return keccak256(
            abi.encode(
                block.chainid,
                address(this),
                operator,
                verifier,
                verifier.codehash,
                methodId,
                stakeReference,
                metadataHash
            )
        );
    }

    function approveProvider(
        address operator,
        address verifier,
        bytes32 methodId,
        bytes32 stakeReference,
        bytes32 metadataHash,
        bytes32 evidence
    ) external onlyGovernance {
        if (
            operator == address(0) || verifier.code.length == 0 || stakeReference == bytes32(0)
                || metadataHash == bytes32(0)
        ) revert UnapprovedProvider();
        if (
            methodId != RandomnessIds420.METHOD_NATIVE_THRESHOLD_VRF && methodId != RandomnessIds420.METHOD_EXTERNAL_VRF
                && methodId != RandomnessIds420.METHOD_MULTI_PROVIDER
                && methodId != RandomnessIds420.METHOD_COMMIT_REVEAL
        ) revert InvalidRoute();
        bytes32 binding = providerBinding(operator, verifier, methodId, stakeReference, metadataHash);
        if (approvalEvidence[binding] != evidence) independentExpiry[binding] = 0;
        approvalEvidence[binding] = evidence;
        emit ProviderApproval(binding, evidence);
    }

    function enforceProduction() external onlyGovernance {
        productionEnforced = true;
        emit ProductionEnforced();
    }

    function isApproved(
        bytes32 routeId
    ) external view returns (bool) {
        Route storage r = _routes[routeId];
        if (!productionEnforced && block.chainid == 31337) return true;
        return _approved(providerBinding(r.operator, r.verifier, r.methodId, r.stakeReference, r.metadataHash));
    }

    error InvalidRoute();
    error InvalidOperator();
    error InvalidVerifier();

    event RouteSet(
        bytes32 indexed routeId,
        uint32 indexed revision,
        address indexed operator,
        address verifier,
        bytes32 methodId,
        bytes32 stakeReference,
        bytes32 metadataHash,
        bool active
    );

    constructor(
        address timelock_
    ) SystemAccess(timelock_) { }

    function systemName() external pure returns (string memory) {
        return "RandomnessRouteRegistry420";
    }

    function protocolVersion() external pure returns (uint32) {
        return 1;
    }

    function setRoute(
        bytes32 routeId,
        address operator,
        address verifier,
        bytes32 methodId,
        bytes32 stakeReference,
        bytes32 metadataHash,
        bool active
    ) external onlyGovernance {
        if (routeId == bytes32(0) || methodId == bytes32(0)) revert InvalidRoute();
        if (operator == address(0)) revert InvalidOperator();
        if (verifier.code.length == 0) revert InvalidVerifier();

        if (active && (productionEnforced || block.chainid != 31337)) {
            if (!_approved(providerBinding(operator, verifier, methodId, stakeReference, metadataHash))) {
                revert UnapprovedProvider();
            }
        }

        Route storage route = _routes[routeId];
        uint32 nextRevision = route.revision + 1;
        route.operator = operator;
        route.verifier = verifier;
        route.methodId = methodId;
        route.stakeReference = stakeReference;
        route.metadataHash = metadataHash;
        route.revision = nextRevision;
        route.active = active;
        verifierCodeHash[routeId][nextRevision] = verifier.codehash;
        revisionBinding[routeId][nextRevision] =
            providerBinding(operator, verifier, methodId, stakeReference, metadataHash);

        emit RouteSet(routeId, nextRevision, operator, verifier, methodId, stakeReference, metadataHash, active);
    }

    function route(
        bytes32 routeId
    ) external view returns (Route memory) {
        return _routes[routeId];
    }

    function isAuthorizedOperator(
        bytes32 routeId,
        address operator
    ) external view returns (bool) {
        Route storage route_ = _routes[routeId];
        return route_.active && route_.operator == operator;
    }
}
