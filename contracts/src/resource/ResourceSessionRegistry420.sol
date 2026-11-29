// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "../interfaces/I420System.sol";
import "./ResourceOfferRegistry420.sol";
import "./ResourcePolicyRegistry420.sol";
import "./ResourceAuthorization420.sol";
import "./ResourceIds420.sol";
import "./ResourceProviderRegistry420.sol";

contract ResourceSessionRegistry420 is I420System {
    enum State {
        NONE,
        OPEN,
        CLOSED,
        SETTLED,
        CANCELLED
    }

    struct Session {
        bytes32 offerId;
        address consumer;
        uint128 maxUnits;
        uint256 maxSpend420;
        uint64 openedAt;
        uint64 expiresAt;
        State state;
        bool exists;
    }

    ResourceOfferRegistry420 public immutable offers;
    ResourceAuthorization420 public immutable authorization;
    mapping(bytes32 => Session) private _sessions;
    mapping(bytes32 => bytes32) public collateralReservation;
    mapping(bytes32 => bool) public collateralReleased;

    error InvalidSession();
    error SessionExists();
    error Unauthorized();
    error InvalidState();

    event SessionOpened(
        bytes32 indexed sessionId,
        bytes32 indexed offerId,
        address indexed consumer,
        uint128 maxUnits,
        uint256 maxSpend420,
        uint64 expiresAt
    );
    event SessionClosed(bytes32 indexed sessionId);
    event SessionCancelled(bytes32 indexed sessionId);
    event SessionSettled(bytes32 indexed sessionId, uint256 settledAmount420);

    constructor(
        address offers_,
        address authorization_
    ) {
        require(offers_ != address(0) && authorization_ != address(0), "dependency");
        offers = ResourceOfferRegistry420(offers_);
        authorization = ResourceAuthorization420(authorization_);
    }

    function systemName() external pure returns (string memory) {
        return "ResourceSessionRegistry420";
    }

    function protocolVersion() external pure returns (uint32) {
        return 1;
    }

    function canonicalSessionId(
        address consumer,
        bytes32 offerId,
        uint256 nonce
    ) public view returns (bytes32) {
        return keccak256(abi.encode("420/RESOURCE/SESSION/V1", block.chainid, address(this), consumer, offerId, nonce));
    }

    // Preserve the legacy selector but reject caller-chosen, unverifiable session IDs.
    function openSession(
        bytes32,
        bytes32,
        uint128,
        uint64
    ) external pure {
        revert InvalidSession();
    }

    function openCanonicalSession(
        bytes32 offerId,
        uint128 maxUnits,
        uint64 expiresAt,
        uint256 nonce
    ) external returns (bytes32 sessionId) {
        authorization.requireOwnerExecution(msg.sender);
        sessionId = canonicalSessionId(msg.sender, offerId, nonce);
        if (
            sessionId == bytes32(0) || offerId == bytes32(0) || maxUnits == 0 || expiresAt <= block.timestamp
                || !offers.isEffective(offerId)
        ) revert InvalidSession();
        if (_sessions[sessionId].exists) revert SessionExists();

        ResourceOfferRegistry420.Offer memory o = offers.getOffer(offerId);
        ResourcePolicyRegistry420.Policy memory servicePolicy = offers.policy().getPolicy(o.serviceId);
        if (
            maxUnits > o.maxUnits || maxUnits > servicePolicy.maxUnits
                || uint256(expiresAt) - block.timestamp > servicePolicy.maxSessionSeconds
        ) revert InvalidSession();

        uint256 maxSpend420 = uint256(maxUnits) * uint256(o.unitPrice420);
        collateralReservation[sessionId] = offers.providers()
            .collateral()
            .reserveExposure(offers.nodes().getNode(o.nodeId).providerId, sessionId, maxSpend420);
        _sessions[sessionId] =
            Session(offerId, msg.sender, maxUnits, maxSpend420, uint64(block.timestamp), expiresAt, State.OPEN, true);
        emit SessionOpened(sessionId, offerId, msg.sender, maxUnits, maxSpend420, expiresAt);
    }

    function closeSession(
        bytes32 sessionId
    ) external {
        Session storage s = _get(sessionId);
        if (msg.sender != s.consumer) revert Unauthorized();
        if (s.state != State.OPEN) revert InvalidState();

        s.state = State.CLOSED;
        emit SessionClosed(sessionId);
    }

    function cancelSession(
        bytes32 sessionId
    ) external {
        Session storage s = _get(sessionId);
        if (msg.sender != s.consumer) revert Unauthorized();
        if (s.state != State.OPEN) revert InvalidState();

        s.state = State.CANCELLED;
        emit SessionCancelled(sessionId);
    }

    function markSettled(
        bytes32 sessionId,
        uint256 settledAmount420
    ) external {
        authorization.requireSettlementSessionScope(msg.sender, sessionId, settledAmount420);
        Session storage s = _get(sessionId);
        if (s.state != State.CLOSED || settledAmount420 > s.maxSpend420) revert InvalidState();
        if (!authorization.isSessionAuthorized(msg.sender, sessionId, ResourceIds420.ACTION_SETTLE, settledAmount420)) {
            revert Unauthorized();
        }

        s.state = State.SETTLED;
        emit SessionSettled(sessionId, settledAmount420);
    }

    /// @notice Release only after the canonical economic settlement authority has
    /// confirmed discharge. A legacy SETTLED/CANCELLED marker alone is not payment evidence.
    /// Governance must bind the actual settlement controller before release is possible.
    address public economicSettlementController;
    bytes32 public economicSettlementCodeHash;

    function bindEconomicSettlementController(
        address controller
    ) external {
        authorization.requireOwnerExecution(msg.sender);
        if (
            msg.sender != offers.providers().governanceTimelock() || economicSettlementController != address(0)
                || controller.code.length == 0
        ) revert Unauthorized();
        economicSettlementController = controller;
        economicSettlementCodeHash = controller.codehash;
    }

    function releaseDischargedSession(
        bytes32 sessionId
    ) external {
        authorization.requireOwnerExecution(msg.sender);
        Session storage s = _get(sessionId);
        if (
            msg.sender != economicSettlementController || msg.sender.codehash != economicSettlementCodeHash
                || (s.state != State.SETTLED && s.state != State.CANCELLED) || collateralReleased[sessionId]
        ) revert Unauthorized();
        collateralReleased[sessionId] = true;
        offers.providers().collateral().releaseExposure(collateralReservation[sessionId]);
    }

    function getSession(
        bytes32 id
    ) external view returns (Session memory) {
        return _get(id);
    }

    function isOpen(
        bytes32 id
    ) external view returns (bool) {
        Session memory s = _sessions[id];
        return s.exists && s.state == State.OPEN && block.timestamp <= s.expiresAt;
    }

    function _get(
        bytes32 id
    ) private view returns (Session storage s) {
        s = _sessions[id];
        if (!s.exists) revert InvalidSession();
    }
}
