// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "../interfaces/I420System.sol";
import "../vault/AssetVault420.sol";
import "./ResourceSessionRegistry420.sol";

/// @notice Canonical native $420 custody adapter. All funds remain in the registered escrow Vault.
/// @dev The immutable controller protects each reservation from generic Vault capability grants.
contract ResourcePaymentSettlement420 is I420System {
    bytes32 public constant PAYMENT_TYPE = keccak256("420/RESOURCE/SESSION-PAYMENT/V1");
    ResourceSessionRegistry420 public immutable sessions;
    AssetVault420 public immutable vault;
    VaultAccounting420 public immutable accounting;
    uint64 public immutable disputeDelay;
    enum State { NONE, RESERVED, HELD, DISCHARGED }
    struct Reservation {
        address consumer;
        address beneficiary;
        bytes32 providerId;
        address asset;
        uint128 unitPrice420;
        bytes32 termsHash;
        uint256 maximum;
        uint256 paid;
        uint256 refunded;
        uint64 releaseAfter;
        bytes32 dispute;
        State state;
    }
    mapping(bytes32 => Reservation) private _reservations;
    uint256 public totalReserved;
    uint256 public totalFunded;
    uint256 public totalPaid;
    uint256 public totalRefunded;
    bool private entered;
    error Unauthorized();
    error InvalidState();
    error AccountingMismatch();
    event PaymentReserved(bytes32 indexed sessionId, address indexed consumer, address indexed beneficiary, uint256 amount);
    event PaymentHeld(bytes32 indexed sessionId, bytes32 evidence, uint64 releaseAfter);
    event PaymentHoldResolved(bytes32 indexed sessionId, bytes32 decision);
    event PaymentDischarged(bytes32 indexed sessionId, uint256 paid, uint256 refunded);
    modifier lock() {
        if (entered) revert InvalidState();
        entered = true;
        _;
        entered = false;
    }
    constructor(address sessions_, address vault_, uint64 delay_) {
        if (sessions_.code.length == 0 || vault_.code.length == 0 || delay_ == 0) revert InvalidState();
        sessions = ResourceSessionRegistry420(sessions_);
        vault = AssetVault420(payable(vault_));
        accounting = vault.accounting();
        disputeDelay = delay_;
        if (!_registered()) revert InvalidState();
    }
    function systemName() external pure returns (string memory) { return "ResourcePaymentSettlement420"; }
    function protocolVersion() external pure returns (uint32) { return 1; }
    function obligationId(bytes32 sessionId, uint8 kind) public view returns (bytes32) {
        return keccak256(abi.encode("420/RESOURCE/PAYMENT/OBLIGATION/V1", block.chainid, address(this), sessionId, kind));
    }
    function getReservation(bytes32 sessionId) external view returns (Reservation memory) { return _reservations[sessionId]; }
    function isFunded(bytes32 sessionId) external view returns (bool) {
        State state = _reservations[sessionId].state;
        return state == State.RESERVED || state == State.HELD;
    }
    function dischargeEvidence(bytes32 sessionId) external view returns (bool, uint256) {
        Reservation storage r = _reservations[sessionId];
        return (!entered && r.state == State.DISCHARGED, r.paid);
    }
    function reserve(bytes32 sessionId) external payable lock {
        sessions.authorization().requireOwnerExecution(msg.sender);
        _reserve(sessionId, msg.sender);
    }
    function reserveFor(bytes32 sessionId, address consumer) external payable lock {
        if (msg.sender != address(sessions)) revert Unauthorized();
        _reserve(sessionId, consumer);
    }
    function _reserve(bytes32 sessionId, address consumer) private {
        ResourceSessionRegistry420.Session memory s = sessions.getSession(sessionId);
        ResourceSessionRegistry420.Metering memory m = sessions.getMetering(sessionId);
        if (consumer != s.consumer || sessions.economicSettlementController() != address(this)) revert Unauthorized();
        if (s.state != ResourceSessionRegistry420.State.OPEN || block.timestamp > s.expiresAt
            || _reservations[sessionId].state != State.NONE || msg.value != s.maxSpend420 || msg.value == 0
            || !_registered()) revert InvalidState();
        ResourceOfferRegistry420.Offer memory offer = sessions.offers().getOffer(s.offerId);
        bytes32 providerId = sessions.offers().nodes().getNode(offer.nodeId).providerId;
        address beneficiary = sessions.offers().providers().getProvider(providerId).operatorAccount;
        if (beneficiary == address(0) || beneficiary == address(vault) || beneficiary == address(this)) revert InvalidState();
        _reservations[sessionId] = Reservation(consumer, beneficiary, providerId, address(0), m.unitPrice420,
            m.termsHash, msg.value, 0, 0, 0, bytes32(0), State.RESERVED);
        totalReserved += msg.value;
        totalFunded += msg.value;
        vault.depositNative{value: msg.value}();
        _create(sessionId, 0, consumer, msg.value);
        if (!custodyInvariant()) revert AccountingMismatch();
        emit PaymentReserved(sessionId, consumer, beneficiary, msg.value);
    }
    /// @notice Freeze disputed usage pending governance adjudication. The accepted amount never changes.
    function holdDispute(bytes32 sessionId) external lock {
        Reservation storage r = _reservations[sessionId];
        ResourceSessionRegistry420.Metering memory m = sessions.getMetering(sessionId);
        sessions.authorization().requireOwnerExecution(msg.sender);
        if (msg.sender != r.consumer && msg.sender != r.beneficiary) revert Unauthorized();
        if (r.state != State.RESERVED || m.disputedUsageHash == 0) revert InvalidState();
        _hold(sessionId, r, m.disputedUsageHash);
    }
    function resolveDispute(bytes32 sessionId, bytes32 decision) external lock {
        sessions.authorization().requireOwnerExecution(msg.sender);
        if (msg.sender != sessions.offers().providers().governanceTimelock()) revert Unauthorized();
        Reservation storage r = _reservations[sessionId];
        if (r.state != State.HELD || decision == 0) revert InvalidState();
        r.state = State.RESERVED;
        r.releaseAfter = 0;
        emit PaymentHoldResolved(sessionId, decision);
    }
    /// @notice Anyone can execute the immutable payout/refund once usage is final.
    function discharge(bytes32 sessionId) external lock {
        Reservation storage r = _reservations[sessionId];
        ResourceSessionRegistry420.Session memory s = sessions.getSession(sessionId);
        if (s.state == ResourceSessionRegistry420.State.OPEN && block.timestamp > s.expiresAt) {
            sessions.finalizeExpiredSession(sessionId);
            s = sessions.getSession(sessionId);
        }
        ResourceSessionRegistry420.Metering memory m = sessions.getMetering(sessionId);
        if (r.state == State.NONE && m.finalized && m.finalAmount420 == 0
            && (s.state == ResourceSessionRegistry420.State.CLOSED || s.state == ResourceSessionRegistry420.State.CANCELLED)) {
            if (sessions.economicSettlementController() != address(this)) revert Unauthorized();
            r.consumer = s.consumer;
            r.state = State.DISCHARGED;
            emit PaymentDischarged(sessionId, 0, 0);
            return;
        }
        if (!m.finalized || (s.state != ResourceSessionRegistry420.State.CLOSED && s.state != ResourceSessionRegistry420.State.CANCELLED)
            || (r.state != State.RESERVED && r.state != State.HELD) || m.unitPrice420 != r.unitPrice420
            || m.termsHash != r.termsHash || m.finalAmount420 != uint256(m.finalUnits)*r.unitPrice420
            || m.finalAmount420 > r.maximum || r.maximum != s.maxSpend420) revert InvalidState();
        if (m.disputedUsageHash != 0 && r.dispute != m.disputedUsageHash) {
            _hold(sessionId, r, m.disputedUsageHash);
            return;
        }
        if (r.state == State.HELD && block.timestamp < r.releaseAfter) revert InvalidState();
        uint256 amount = m.finalAmount420;
        uint256 refund = r.maximum - amount;
        _verify(sessionId, 0, r.consumer, r.maximum, 1);
        r.state = State.DISCHARGED;
        r.paid = amount;
        r.refunded = refund;
        totalReserved -= r.maximum;
        totalPaid += amount;
        totalRefunded += refund;
        vault.cancelObligation(_op(sessionId, 0, "CANCEL"), obligationId(sessionId, 0));
        if (amount != 0) _pay(sessionId, 1, r.beneficiary, amount);
        if (refund != 0) _pay(sessionId, 2, r.consumer, refund);
        if (!custodyInvariant()) revert AccountingMismatch();
        emit PaymentDischarged(sessionId, amount, refund);
    }
    /// @notice Complete session status and collateral discharge after authoritative payment evidence.
    function releaseCollateral(bytes32 sessionId) external lock {
        Reservation storage r = _reservations[sessionId];
        if (r.state != State.DISCHARGED) revert InvalidState();
        entered = false;
        sessions.releaseDischargedSession(sessionId);
        entered = true;
    }
    function custodyInvariant() public view returns (bool) {
        VaultAccounting420.AssetAccounting memory a = accounting.getAccounting(vault.vaultId(), address(0));
        return _registered() && totalFunded == totalReserved + totalPaid + totalRefunded
            && a.reserved >= totalReserved && a.recordedBalance >= a.reserved + a.claimable
            && address(vault).balance >= a.recordedBalance;
    }
    function _registered() private view returns (bool) {
        VaultRegistry420.Vault memory v = vault.registry().getVault(vault.vaultId());
        return v.vaultAddress == address(vault) && v.vaultType == VaultIds420.VAULT_ESCROW
            && vault.registry().vaultIdForAddress(address(vault)) == vault.vaultId();
    }
    function _hold(bytes32 id, Reservation storage r, bytes32 evidence) private {
        r.state = State.HELD;
        r.dispute = evidence;
        if (block.timestamp + disputeDelay > type(uint64).max) revert InvalidState();
        r.releaseAfter = uint64(block.timestamp + disputeDelay);
        emit PaymentHeld(id, evidence, r.releaseAfter);
    }
    function _op(bytes32 id, uint8 kind, string memory action) private view returns (bytes32) {
        return keccak256(abi.encode(obligationId(id, kind), action));
    }
    function _create(bytes32 id, uint8 kind, address beneficiary, uint256 amount) private {
        vault.createObligation(_op(id, kind, "RESERVE"), obligationId(id, kind), address(0), beneficiary, amount, PAYMENT_TYPE, id);
        _verify(id, kind, beneficiary, amount, 1);
    }
    function _verify(bytes32 id, uint8 kind, address beneficiary, uint256 amount, uint8 state) private view {
        bytes32 key = obligationId(id, kind);
        VaultAccounting420.Obligation memory o = accounting.getObligation(key);
        if (!o.exists || o.state != state || o.vaultId != vault.vaultId() || o.asset != address(0)
            || o.beneficiary != beneficiary || o.amount != amount || o.obligationType != PAYMENT_TYPE
            || o.sourceRef != id || vault.payerSafetyController(key) != address(this)) revert AccountingMismatch();
    }
    function _pay(bytes32 id, uint8 kind, address recipient, uint256 amount) private {
        _create(id, kind, recipient, amount);
        vault.releaseObligation(_op(id, kind, "RELEASE"), obligationId(id, kind));
        vault.claim(_op(id, kind, "CLAIM"), obligationId(id, kind));
        _verify(id, kind, recipient, amount, 3);
    }
}
