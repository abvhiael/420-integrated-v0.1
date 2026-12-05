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
        return approvalEvidence[providerBinding(r.operator, r.verifier, r.methodId, r.stakeReference, r.metadataHash)]
            != bytes32(0);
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
            if (
                approvalEvidence[providerBinding(operator, verifier, methodId, stakeReference, metadataHash)]
                    == bytes32(0)
            ) {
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
