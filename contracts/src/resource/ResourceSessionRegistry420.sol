// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "../interfaces/I420System.sol";
import "./ResourceOfferRegistry420.sol";
import "./ResourcePolicyRegistry420.sol";
import "./ResourceAuthorization420.sol";
import "./ResourceIds420.sol";
import "./ResourceProviderRegistry420.sol";

interface IResourceMeteringReceipt420 {
    function sessions() external view returns (address);
    function offers() external view returns (address);
    function nodes() external view returns (address);
    function canonicalReceiptId(
        bytes32 sessionId,
        uint128 units,
        bytes32 usageHash
    ) external view returns (bytes32);
    function matchesReceipt(
        bytes32 id,
        bytes32 sessionId,
        uint128 units,
        bytes32 usageHash
    ) external view returns (bool);
}

interface IResourcePaymentAuthority420 {
    function sessions() external view returns (address);
    function isFunded(
        bytes32 sessionId
    ) external view returns (bool);
    function reserveFor(
        bytes32 sessionId,
        address consumer
    ) external payable;
    function dischargeEvidence(
        bytes32 sessionId
    ) external view returns (bool, uint256);
}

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

    // Append-only metering storage; the historical Session ABI is unchanged.
    struct Metering {
        uint128 unitPrice420;
        bytes32 termsHash;
        uint128 acknowledgedUnits;
        bytes32 acknowledgedUsageHash;
        uint128 finalUnits;
        uint256 finalAmount420;
        bool finalized;
        bytes32 disputedUsageHash;
    }
    event UsageAcknowledged(bytes32 indexed sessionId, uint128 cumulativeUnits, bytes32 usageHash);
    event UsageDisputed(bytes32 indexed sessionId, bytes32 usageHash);
    event UsageFinalized(bytes32 indexed sessionId, uint128 units, uint256 amount420);
    event SessionExpired(bytes32 indexed sessionId);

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
    ) external payable returns (bytes32 sessionId) {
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
                || (o.validUntil != 0 && expiresAt > o.validUntil)
                || uint256(expiresAt) - block.timestamp > servicePolicy.maxSessionSeconds
        ) revert InvalidSession();

        uint256 maxSpend420 = uint256(maxUnits) * uint256(o.unitPrice420);
        collateralReservation[sessionId] = offers.providers()
            .collateral()
            .reserveExposure(offers.nodes().getNode(o.nodeId).providerId, sessionId, maxSpend420);
        _sessions[sessionId] =
            Session(offerId, msg.sender, maxUnits, maxSpend420, uint64(block.timestamp), expiresAt, State.OPEN, true);
        _metering[sessionId].unitPrice420 = o.unitPrice420;
        _metering[sessionId].termsHash = o.termsHash;
        emit SessionOpened(sessionId, offerId, msg.sender, maxUnits, maxSpend420, expiresAt);
        if (msg.value != 0) {
            if (
                economicSettlementController == address(0)
                    || economicSettlementController.codehash != economicSettlementCodeHash
            ) revert InvalidState();
            IResourcePaymentAuthority420(economicSettlementController).reserveFor{ value: msg.value }(
                sessionId, msg.sender
            );
        }
    }

    function closeSession(
        bytes32 sessionId
    ) external {
        Session storage s = _get(sessionId);
        if (msg.sender != s.consumer) revert Unauthorized();
        if (s.state != State.OPEN) revert InvalidState();

        _finalizeUsage(sessionId);
        s.state = State.CLOSED;
        emit SessionClosed(sessionId);
    }

    function cancelSession(
        bytes32 sessionId
    ) external {
        Session storage s = _get(sessionId);
        if (msg.sender != s.consumer) revert Unauthorized();
        if (s.state != State.OPEN) revert InvalidState();

        _finalizeUsage(sessionId);
        s.state = State.CANCELLED;
        emit SessionCancelled(sessionId);
    }

    function markSettled(
        bytes32 sessionId,
        uint256 settledAmount420
    ) external {
        authorization.requireSettlementSessionScope(msg.sender, sessionId, settledAmount420);
        Session storage s = _get(sessionId);
        if (
            settledAmount420 > s.maxSpend420
                || (s.state != State.CLOSED && (s.state != State.CANCELLED || _metering[sessionId].finalAmount420 == 0))
        ) {
            revert InvalidState();
        }
        if (!authorization.isSessionAuthorized(msg.sender, sessionId, ResourceIds420.ACTION_SETTLE, settledAmount420)) {
            revert Unauthorized();
        }
        if (
            !_metering[sessionId].finalized || settledAmount420 != _metering[sessionId].finalAmount420
                || (s.state == State.CANCELLED && settledAmount420 == 0)
        ) revert InvalidState();
        if (
            economicSettlementController == address(0)
                || economicSettlementController.codehash != economicSettlementCodeHash
        ) revert InvalidState();
        (bool discharged, uint256 paid) =
            IResourcePaymentAuthority420(economicSettlementController).dischargeEvidence(sessionId);
        if (!discharged || paid != settledAmount420) revert InvalidState();
        s.state = State.SETTLED;
        emit SessionSettled(sessionId, settledAmount420);
    }

    /// @notice Release only after the canonical economic settlement authority has
    /// confirmed discharge. A legacy SETTLED/CANCELLED marker alone is not payment evidence.
    /// Governance must bind the actual settlement controller before release is possible.
    address public economicSettlementController;
    bytes32 public economicSettlementCodeHash;
    mapping(bytes32 => Metering) private _metering;
    address public receiptRegistry;
    bytes32 public receiptRegistryCodeHash;
    mapping(bytes32 => bytes32) public acknowledgedReceipt;
    event ReceiptRegistryBound(address indexed registry, bytes32 codeHash);

    function bindEconomicSettlementController(
        address controller
    ) external {
        authorization.requireOwnerExecution(msg.sender);
        if (
            msg.sender != offers.providers().governanceTimelock() || economicSettlementController != address(0)
                || controller.code.length == 0 || IResourcePaymentAuthority420(controller).sessions() != address(this)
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
                || (s.state != State.SETTLED
                    && (s.state != State.CANCELLED || _metering[sessionId].finalAmount420 != 0))
                || collateralReleased[sessionId]
        ) revert Unauthorized();
        (bool discharged, uint256 paid) =
            IResourcePaymentAuthority420(economicSettlementController).dischargeEvidence(sessionId);
        if (!discharged || paid != _metering[sessionId].finalAmount420) revert InvalidState();
        collateralReleased[sessionId] = true;
        offers.providers().collateral().releaseExposure(collateralReservation[sessionId]);
    }

    /// @notice Consumer accepts an exact cumulative claim, independently of the reporting principal.
    /// The consumer is responsible for checking the off-chain evidence before accepting it.
    function bindReceiptRegistry(
        address registry
    ) external {
        authorization.requireOwnerExecution(msg.sender);
        if (
            msg.sender != offers.providers().governanceTimelock() || receiptRegistry != address(0)
                || registry.code.length == 0
        ) revert Unauthorized();
        IResourceMeteringReceipt420 candidate = IResourceMeteringReceipt420(registry);
        if (
            candidate.sessions() != address(this) || candidate.offers() != address(offers)
                || candidate.nodes() != address(offers.nodes())
        ) revert InvalidSession();
        receiptRegistry = registry;
        receiptRegistryCodeHash = registry.codehash;
        emit ReceiptRegistryBound(registry, registry.codehash);
    }

    function acknowledgeUsage(
        bytes32 sessionId,
        uint128 units,
        bytes32 usageHash
    ) external {
        Session storage s = _get(sessionId);
        if (msg.sender != s.consumer) revert Unauthorized();
        authorization.requireOwnerExecution(msg.sender);
        Metering storage m = _metering[sessionId];
        if (!this.isOpen(sessionId) || units <= m.acknowledgedUnits || units > s.maxUnits || usageHash == 0) {
            revert InvalidState();
        }
        if (receiptRegistry == address(0) || receiptRegistry.codehash != receiptRegistryCodeHash) {
            revert InvalidState();
        }
        bytes32 receiptId = IResourceMeteringReceipt420(receiptRegistry).canonicalReceiptId(sessionId, units, usageHash);
        if (!IResourceMeteringReceipt420(receiptRegistry).matchesReceipt(receiptId, sessionId, units, usageHash)) {
            revert InvalidState();
        }
        acknowledgedReceipt[sessionId] = receiptId;
        m.acknowledgedUnits = units;
        m.acknowledgedUsageHash = usageHash;
        m.disputedUsageHash = 0;
        emit UsageAcknowledged(sessionId, units, usageHash);
    }

    /// @notice Reject an unaccepted claim without reversing previously accepted usage.
    function disputeUsage(
        bytes32 sessionId,
        bytes32 usageHash
    ) external {
        Session storage s = _get(sessionId);
        if (msg.sender != s.consumer) revert Unauthorized();
        authorization.requireOwnerExecution(msg.sender);
        if (s.state != State.OPEN || block.timestamp > s.expiresAt || usageHash == 0) revert InvalidState();
        _metering[sessionId].disputedUsageHash = usageHash;
        emit UsageDisputed(sessionId, usageHash);
    }

    function finalizeExpiredSession(
        bytes32 sessionId
    ) external {
        Session storage s = _get(sessionId);
        if (s.state != State.OPEN || block.timestamp <= s.expiresAt) revert InvalidState();
        _finalizeUsage(sessionId);
        s.state = State.CLOSED;
        emit SessionExpired(sessionId);
        emit SessionClosed(sessionId);
    }

    function getMetering(
        bytes32 sessionId
    ) external view returns (Metering memory) {
        _get(sessionId);
        return _metering[sessionId];
    }

    function _finalizeUsage(
        bytes32 sessionId
    ) private {
        Metering storage m = _metering[sessionId];
        if (m.finalized) revert InvalidState();
        m.finalUnits = m.acknowledgedUnits;
        m.finalAmount420 = uint256(m.finalUnits) * uint256(m.unitPrice420);
        m.finalized = true;
        emit UsageFinalized(sessionId, m.finalUnits, m.finalAmount420);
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
        return s.exists && s.state == State.OPEN && block.timestamp <= s.expiresAt
            && economicSettlementController != address(0)
            && economicSettlementController.codehash == economicSettlementCodeHash
            && IResourcePaymentAuthority420(economicSettlementController).isFunded(id);
    }

    function _get(
        bytes32 id
    ) private view returns (Session storage s) {
        s = _sessions[id];
        if (!s.exists) revert InvalidSession();
    }
}
