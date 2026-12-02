// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "./ResourceSessionBoundary420.sol";

import "../interfaces/I420System.sol";
import "../vault/AssetVault420.sol";
import "./ResourceProviderCollateral420.sol";
import "./ResourceOfferRegistry420.sol";
import "./ResourceNodeRegistry420.sol";
import "./ResourceProviderRegistry420.sol";
import "./StorageAgreementRegistry420.sol";
import "./StorageProofRegistry420.sol";
import "./StorageFullCiphertextVerifier420.sol";
import "./StorageProofSchemeRegistry420.sol";

interface IStorageSettlementVault420 {
    function vaultId() external view returns (bytes32);
    function createObligation(bytes32 operationId, bytes32 obligationId, address asset, address beneficiary, uint256 amount, bytes32 obligationType, bytes32 sourceRef) external;
    function releaseObligation(bytes32 operationId, bytes32 obligationId) external;
    function cancelObligation(bytes32 operationId, bytes32 obligationId) external;
}

/// @notice SR-3.4 proof-driven settlement controller for 420Store agreements.
/// @dev Custody remains in canonical 420Vault. This contract only reserves, releases,
///      or cancels vault obligations according to immutable agreement/proof state.
contract StorageSettlementRegistry420 is I420System {
    bytes32 public constant OBLIGATION_STORAGE_PROOF_WINDOW = keccak256("420/STORAGE/OBLIGATION/PROOF_WINDOW/V1");
    uint32 public constant MAX_SETTLEMENT_WINDOWS = 4096;

    enum State { NONE, OPEN, FUNDED, COMPLETE, ABORTING, CANCELLED }
    enum WindowState { NONE, RESERVED, PAID, REFUNDED }

    struct Settlement {
        bytes32 agreementId;
        address consumer;
        address beneficiary;
        address vault;
        address asset;
        uint256 totalAmount420;
        uint256 paid420;
        uint256 refunded420;
        uint32 windowCount;
        uint32 reservedWindows;
        uint32 finalizedWindows;
        State state;
        bool exists;
    }

    StorageAgreementRegistry420 public immutable agreements;
    StorageProofRegistry420 public immutable proofs;
    StorageFullCiphertextVerifier420 public immutable productionVerifier;

    mapping(bytes32 => Settlement) private _settlements;
    mapping(bytes32 => mapping(uint32 => WindowState)) public windowState;
    mapping(bytes32 => uint256) public funded420;
    mapping(address => uint256) public outstanding420;
    mapping(bytes32 => bytes32) public vaultCodeHash;
    mapping(bytes32 => uint256) public reserved420;
    address public approvedEscrow;
    bytes32 public approvedEscrowCodeHash;
    bytes32 public approvedAssetPolicy;
    bytes32 public approvedReleasePolicy;
    event StorageEscrowApproved(address indexed vault, bytes32 runtimeHash, bytes32 assetPolicy, bytes32 releasePolicy);
    uint256 private entered;
    modifier lock() { if (entered != 0) revert InvalidState(); entered = 1; _; entered = 0; }

    error ZeroAddress();
    error InvalidSettlement();
    error SettlementExists();
    error SettlementNotFound();
    error InvalidState();
    error Unauthorized();
    error InvalidWindow();
    error InvalidProof();
    error ProofDeadlineOpen();

    event StorageSettlementOpened(bytes32 indexed settlementId, bytes32 indexed agreementId, address indexed consumer, address vault, address asset, address beneficiary, uint256 totalAmount420, uint32 windowCount);
    event StorageWindowReserved(bytes32 indexed settlementId, uint32 indexed windowIndex, bytes32 indexed obligationId, uint256 amount420);
    event StorageSettlementFunded(bytes32 indexed settlementId);
    event StorageWindowPaid(bytes32 indexed settlementId, uint32 indexed windowIndex, bytes32 indexed proofId, uint256 amount420);
    event StorageWindowRefunded(bytes32 indexed settlementId, uint32 indexed windowIndex, uint256 amount420);
    event StorageSettlementCompleted(bytes32 indexed settlementId, uint256 paid420, uint256 refunded420);
    event StorageSettlementAborting(bytes32 indexed settlementId);
    event StorageSettlementCancelled(bytes32 indexed settlementId, uint256 refunded420);

    constructor(address agreements_, address proofs_) {
        ResourceSessionBoundary420.requireOwner(msg.sender);
        if (agreements_ == address(0) || proofs_ == address(0)) revert ZeroAddress();
        agreements = StorageAgreementRegistry420(agreements_);
        proofs = StorageProofRegistry420(proofs_);
        productionVerifier = new StorageFullCiphertextVerifier420();
    }

    function systemName() external pure returns (string memory) { return "StorageSettlementRegistry420"; }
    function protocolVersion() external pure returns (uint32) { return 1; }

    function canonicalSettlementId(bytes32 agreementId, address vault) public view returns (bytes32) {
        return keccak256(abi.encode("420/STORAGE/SETTLEMENT/V1", block.chainid, address(this), agreementId, vault));
    }

    function canonicalChallengeId(bytes32 agreementId, uint32 windowIndex, uint64 challengeEpoch) public pure returns (bytes32) {
        return keccak256(abi.encode("420/STORAGE/SETTLEMENT_CHALLENGE/V1", agreementId, windowIndex, challengeEpoch));
    }

    function canonicalObligationId(bytes32 settlementId, uint32 windowIndex) public pure returns (bytes32) {
        return keccak256(abi.encode("420/STORAGE/SETTLEMENT_OBLIGATION/V1", settlementId, windowIndex));
    }

    function canonicalOperationId(bytes32 settlementId, uint32 windowIndex, bytes32 action) public pure returns (bytes32) {
        return keccak256(abi.encode("420/STORAGE/SETTLEMENT_OPERATION/V1", settlementId, windowIndex, action));
    }

    function approveEscrow(address candidate, bytes32 expectedRuntimeHash, bytes32 assetPolicy, bytes32 releasePolicy) external lock {
        ResourceSessionBoundary420.requireOwner(msg.sender);
        if (msg.sender != agreements.providers().governanceTimelock() || approvedEscrow != address(0)
            || candidate.code.length == 0 || expectedRuntimeHash == bytes32(0) || candidate.codehash != expectedRuntimeHash) revert Unauthorized();
        approvedEscrow = candidate;
        approvedEscrowCodeHash = expectedRuntimeHash;
        approvedAssetPolicy = assetPolicy;
        approvedReleasePolicy = releasePolicy;
        _canonicalVault(candidate);
        emit StorageEscrowApproved(candidate,expectedRuntimeHash,assetPolicy,releasePolicy);
    }
    function openSettlement(bytes32 agreementId, address vault, address asset) external lock returns (bytes32 settlementId) {
        ResourceSessionBoundary420.requireOwner(msg.sender);
        if (agreementId == bytes32(0) || vault == address(0) || asset != address(0)) revert InvalidSettlement();
        StorageAgreementRegistry420.Agreement memory agreement = agreements.getAgreement(agreementId);
        if (agreement.consumer != msg.sender || agreement.state != StorageAgreementRegistry420.State.ACTIVE || block.timestamp >= agreement.startTime) revert Unauthorized();

        ResourceOfferRegistry420.Offer memory offer = agreements.offers().getOffer(agreement.offerId);
        ResourceNodeRegistry420.Node memory node = agreements.nodes().getNode(offer.nodeId);
        ResourceProviderRegistry420.Provider memory provider = agreements.providers().getProvider(node.providerId);
        if (provider.operatorAccount == address(0) || offer.unitPrice420 == 0) revert InvalidSettlement();

        if (!proofs.isProductionAgreement(address(agreements), agreementId)) revert InvalidProof();
        uint256 duration = uint256(agreement.endTime) - uint256(agreement.startTime);
        uint256 windows = (duration + agreement.proofInterval - 1) / agreement.proofInterval;
        if (windows == 0 || windows > MAX_SETTLEMENT_WINDOWS || agreement.sizeBytes > offer.maxUnits) revert InvalidSettlement();
        uint32 windowCount = uint32(windows);

        uint256 totalAmount420 = uint256(agreement.sizeBytes) * uint256(offer.unitPrice420);
        if (totalAmount420 < windowCount) revert InvalidSettlement();

        AssetVault420 escrow = _canonicalVault(vault);
        if (escrow.registry().vaultState(escrow.vaultId()) != VaultRegistry420.VaultState.ACTIVE) revert InvalidSettlement();
        if (agreements.settlementController() != address(this) || agreements.settlementForAgreement(agreementId) != bytes32(0)) revert InvalidSettlement();
        settlementId = canonicalSettlementId(agreementId, vault);
        vaultCodeHash[settlementId] = vault.codehash;
        if (_settlements[settlementId].exists) revert SettlementExists();
        _settlements[settlementId] = Settlement({
            agreementId: agreementId,
            consumer: msg.sender,
            beneficiary: provider.operatorAccount,
            vault: vault,
            asset: asset,
            totalAmount420: totalAmount420,
            paid420: 0,
            refunded420: 0,
            windowCount: windowCount,
            reservedWindows: 0,
            finalizedWindows: 0,
            state: State.OPEN,
            exists: true
        });
        agreements.registerSettlement(agreementId, settlementId);
        emit StorageSettlementOpened(settlementId, agreementId, msg.sender, vault, asset, provider.operatorAccount, totalAmount420, windowCount);
    }

    function reserveWindows(bytes32 settlementId, uint32 fromWindow, uint32 count) external payable lock {
        ResourceSessionBoundary420.requireOwner(msg.sender);
        Settlement storage settlement = _get(settlementId);
        if (settlement.state != State.OPEN || block.timestamp >= agreements.getAgreement(settlement.agreementId).startTime) revert InvalidState();
        if (count == 0 || fromWindow != settlement.reservedWindows || uint256(fromWindow) + count > settlement.windowCount) revert InvalidWindow();

        if (msg.sender != settlement.consumer) revert Unauthorized();
        if (!proofs.isProductionAgreement(address(agreements), settlement.agreementId)) revert InvalidProof();
        AssetVault420 vault = _checkedVault(settlementId, settlement);
        uint256 amount;
        for (uint32 i = fromWindow; i < fromWindow + count; ++i) amount += windowAmount(settlementId, i);
        if (msg.value != amount) revert InvalidSettlement();
        VaultAccounting420.AssetAccounting memory beforeA = vault.accounting().getAccounting(vault.vaultId(), address(0));
        uint256 actualBefore = settlement.vault.balance;
        // Effects precede interactions; any failed deposit, obligation or custody
        // verification reverts the entire batch including all recorded effects.
        funded420[settlementId] += amount;
        reserved420[settlementId] += amount;
        outstanding420[settlement.vault] += amount;
        for (uint32 i = fromWindow; i < fromWindow + count; ++i) {
            if (windowState[settlementId][i] != WindowState.NONE) revert InvalidState();
            windowState[settlementId][i] = WindowState.RESERVED;
        }
        settlement.reservedWindows += count;
        bool fullyFunded = settlement.reservedWindows == settlement.windowCount;
        if (fullyFunded) settlement.state = State.FUNDED;

        Settlement memory snapshot = settlement;
        vault.depositNative{value: amount}();
        if (snapshot.vault.balance != actualBefore + amount) revert InvalidSettlement();
        if (vault.accounting().getAccounting(vault.vaultId(), address(0)).recordedBalance != beforeA.recordedBalance + amount) revert InvalidSettlement();
        for (uint32 i = fromWindow; i < fromWindow + count; ++i) {
            uint256 amount420 = windowAmount(settlementId, i);
            bytes32 obligationId = canonicalObligationId(settlementId, i);
            vault.createObligation(
                canonicalOperationId(settlementId, i, keccak256("RESERVE")),
                obligationId,
                snapshot.asset,
                snapshot.beneficiary,
                amount420,
                OBLIGATION_STORAGE_PROOF_WINDOW,
                _source(settlementId, snapshot.agreementId, i)
            );
            _verify(vault, settlementId, snapshot, i, obligationId, snapshot.beneficiary, 1);
            emit StorageWindowReserved(settlementId, i, obligationId, amount420);
        }
        VaultAccounting420.AssetAccounting memory afterA = vault.accounting().getAccounting(vault.vaultId(),address(0));
        if (afterA.reserved != beforeA.reserved + amount || afterA.recordedBalance != beforeA.recordedBalance + amount
            || afterA.claimable != beforeA.claimable || afterA.released != beforeA.released || !custodyInvariant(settlementId)) revert InvalidSettlement();
        if (fullyFunded) emit StorageSettlementFunded(settlementId);
    }

    function settleWindow(bytes32 settlementId, uint32 windowIndex, bytes32 proofId) external lock {
        ResourceSessionBoundary420.requireOwner(msg.sender);
        Settlement storage settlement = _get(settlementId);
        if (settlement.state != State.FUNDED || windowState[settlementId][windowIndex] != WindowState.RESERVED) revert InvalidState();
        (uint64 epoch,) = windowTiming(settlementId, windowIndex);
        if (_privateScheme(settlement.agreementId)) {
            if (!proofs.matchesPrivateWindowReceipt(proofId,settlement.agreementId,windowIndex,epoch)) revert InvalidProof();
        } else if (!proofs.matchesProductionReceipt(proofId, settlement.agreementId, canonicalChallengeId(settlement.agreementId, windowIndex, epoch), epoch)) revert InvalidProof();

        uint256 amount420 = windowAmount(settlementId, windowIndex);
        windowState[settlementId][windowIndex] = WindowState.PAID;
        settlement.paid420 += amount420;
        settlement.finalizedWindows += 1;
        outstanding420[settlement.vault] -= amount420;
        reserved420[settlementId] -= amount420;
        bool complete = _markComplete(settlementId, settlement);
        Settlement memory snapshot = settlement;
        _discharge(settlementId, snapshot, windowIndex, false);
        emit StorageWindowPaid(settlementId, windowIndex, proofId, amount420);
        _verifyAndFinalize(settlementId, snapshot, complete);
    }

    function refundMissedWindow(bytes32 settlementId, uint32 windowIndex) external lock {
        ResourceSessionBoundary420.requireOwner(msg.sender);
        Settlement storage settlement = _get(settlementId);
        if (settlement.state != State.FUNDED || windowState[settlementId][windowIndex] != WindowState.RESERVED) revert InvalidState();
        (uint64 epoch, uint64 deadline) = windowTiming(settlementId, windowIndex);
        if (block.timestamp <= deadline) revert ProofDeadlineOpen();
        StorageAgreementRegistry420.Agreement memory agreement = agreements.getAgreement(settlement.agreementId);
        if (_privateScheme(settlement.agreementId)) {
            bytes32 receipt=proofs.privateWindowReceipt(settlement.agreementId,windowIndex);
            if (proofs.matchesPrivateWindowReceipt(receipt,settlement.agreementId,windowIndex,epoch)) revert InvalidProof();
        } else if (proofs.isProductionAgreement(address(agreements), settlement.agreementId) && proofs.hasVerifiedChallenge(agreement.commitmentId, canonicalChallengeId(settlement.agreementId, windowIndex, epoch))) revert InvalidProof();
        uint256 amount420 = windowAmount(settlementId, windowIndex);
        windowState[settlementId][windowIndex] = WindowState.REFUNDED;
        settlement.refunded420 += amount420;
        settlement.finalizedWindows += 1;
        outstanding420[settlement.vault] -= amount420;
        reserved420[settlementId] -= amount420;
        bool complete = _markComplete(settlementId, settlement);
        Settlement memory snapshot = settlement;
        _discharge(settlementId, snapshot, windowIndex, true);
        emit StorageWindowRefunded(settlementId, windowIndex, amount420);
        _verifyAndFinalize(settlementId, snapshot, complete);
    }

    function abortUnfundedSettlement(bytes32 settlementId) external lock {
        ResourceSessionBoundary420.requireOwner(msg.sender);
        Settlement storage settlement = _get(settlementId);
        if (settlement.state != State.OPEN || (block.timestamp < agreements.getAgreement(settlement.agreementId).startTime && msg.sender != settlement.consumer)) revert InvalidState();
        settlement.state = State.ABORTING;
        emit StorageSettlementAborting(settlementId);
        if (settlement.reservedWindows == 0) {
            settlement.state = State.CANCELLED;
            agreements.finalizeSettlement(settlement.agreementId, settlementId);
            emit StorageSettlementCancelled(settlementId, 0);
        }
    }

    function refundAbortedWindows(bytes32 settlementId, uint32 fromWindow, uint32 count) external lock {
        ResourceSessionBoundary420.requireOwner(msg.sender);
        Settlement storage settlement = _get(settlementId);
        if (settlement.state != State.ABORTING || count == 0 || uint256(fromWindow) + count > settlement.reservedWindows) revert InvalidState();
        // Record every affected window before the first external interaction.
        bool[] memory refund = new bool[](count);
        for (uint32 j; j < count; ++j) {
            uint32 i = fromWindow + j;
            if (windowState[settlementId][i] != WindowState.RESERVED) continue;
            refund[j] = true;
            uint256 amount420 = windowAmount(settlementId, i);
            windowState[settlementId][i] = WindowState.REFUNDED;
            settlement.refunded420 += amount420;
            settlement.finalizedWindows += 1;
            outstanding420[settlement.vault] -= amount420;
            reserved420[settlementId] -= amount420;
        }
        bool complete = settlement.finalizedWindows == settlement.reservedWindows;
        if (complete) {
            if (funded420[settlementId] != settlement.refunded420) revert InvalidSettlement();
            settlement.state = State.CANCELLED;
        }
        Settlement memory snapshot = settlement;
        for (uint32 j; j < count; ++j) {
            if (!refund[j]) continue;
            uint32 i = fromWindow + j;
            _discharge(settlementId, snapshot, i, true);
            emit StorageWindowRefunded(settlementId, i, windowAmount(settlementId,i));
        }
        if (!custodyInvariant(settlementId)) revert InvalidSettlement();
        if (complete) {
            agreements.finalizeSettlement(snapshot.agreementId, settlementId);
            emit StorageSettlementCancelled(settlementId, snapshot.refunded420);
        }
    }

    function _privateScheme(bytes32 agreementId) private view returns(bool) {
        return agreements.schemes().getScheme(agreements.getAgreement(agreementId).proofSchemeId).specHash
            == keccak256("420/STORAGE/ZK_FULL_SHARD_MIMC_BN254/V1");
    }
    function _canonicalVault(address candidate) private view returns (AssetVault420 vault) {
        if (candidate != approvedEscrow || candidate.codehash != approvedEscrowCodeHash) revert InvalidSettlement();
        ResourceProviderCollateral420 anchor = ResourceProviderCollateral420(address(agreements.providers().collateral()));
        VaultRegistry420 registry = anchor.registry();
        bytes32 id = registry.vaultIdForAddress(candidate);
        if (id == bytes32(0)) revert InvalidSettlement();
        VaultRegistry420.Vault memory record = registry.getVault(id);
        vault = AssetVault420(payable(candidate));
        if (record.vaultAddress != candidate || record.vaultType != VaultIds420.VAULT_ESCROW
            || record.creatorAccount != agreements.providers().governanceTimelock()
            || vault.vaultId() != id || address(vault.registry()) != address(registry)
            || address(vault.accounting()) != address(anchor.accounting())
            || address(vault.authorization()) != address(registry.authorization())
            || address(anchor.accounting().registry()) != address(registry)
            || record.assetPolicyId != approvedAssetPolicy || record.releasePolicyId != approvedReleasePolicy
            || !registry.policies().isActiveOfType(approvedAssetPolicy,VaultIds420.POLICY_ASSET)
            || !registry.policies().isActiveOfType(approvedReleasePolicy,VaultIds420.POLICY_RELEASE)) revert InvalidSettlement();
    }
    function _checkedVault(bytes32 id, Settlement memory s) private view returns (AssetVault420 vault) {
        vault = _canonicalVault(s.vault);
        if (s.vault.codehash != vaultCodeHash[id] || agreements.settlementForAgreement(s.agreementId) != id) revert InvalidSettlement();
    }
    function _source(bytes32 id, bytes32 agreementId, uint32 i) private pure returns (bytes32) {
        return keccak256(abi.encode("420/STORAGE/WINDOW/SOURCE/V1", agreementId, id, i));
    }
    function _verify(AssetVault420 vault, bytes32 id, Settlement memory s, uint32 i, bytes32 key, address beneficiary, uint8 state) private view {
        VaultAccounting420.Obligation memory o = vault.accounting().getObligation(key);
        if (!o.exists || o.vaultId != vault.vaultId() || o.asset != address(0) || o.beneficiary != beneficiary
            || o.amount != windowAmount(id,i) || o.obligationType != OBLIGATION_STORAGE_PROOF_WINDOW
            || o.sourceRef != _source(id,s.agreementId,i) || o.state != state
            || vault.payerSafetyController(key) != address(this)) revert InvalidSettlement();
    }
    function _discharge(bytes32 id, Settlement memory s, uint32 i, bool refund) private {
        AssetVault420 vault = _checkedVault(id,s);
        bytes32 key = canonicalObligationId(id,i);
        uint256 amount = windowAmount(id,i);
        _verify(vault,id,s,i,key,s.beneficiary,1);
        VaultAccounting420.AssetAccounting memory beforeA = vault.accounting().getAccounting(vault.vaultId(),address(0));
        address recipient = s.beneficiary;
        if (refund) {
            vault.cancelObligation(canonicalOperationId(id,i,keccak256("CANCEL")),key);
            _verify(vault,id,s,i,key,s.beneficiary,4);
            key = keccak256(abi.encode("420/STORAGE/REFUND/V1",id,i));
            recipient = s.consumer;
            vault.createObligation(canonicalOperationId(id,i,keccak256("REFUND_RESERVE")),key,address(0),recipient,amount,OBLIGATION_STORAGE_PROOF_WINDOW,_source(id,s.agreementId,i));
            _verify(vault,id,s,i,key,recipient,1);
        }
        vault.releaseObligation(canonicalOperationId(id,i,keccak256("RELEASE")),key);
        _verify(vault,id,s,i,key,recipient,2);
        uint256 actualBefore = s.vault.balance;
        vault.claim(canonicalOperationId(id,i,keccak256("CLAIM")),key);
        if (s.vault.balance + amount != actualBefore) revert InvalidSettlement();
        _verify(vault,id,s,i,key,recipient,3);
        VaultAccounting420.AssetAccounting memory afterA = vault.accounting().getAccounting(vault.vaultId(),address(0));
        if (afterA.recordedBalance + amount != beforeA.recordedBalance || afterA.reserved + amount != beforeA.reserved
            || afterA.claimable != beforeA.claimable || afterA.released != beforeA.released + amount
            || s.vault.balance < afterA.recordedBalance) revert InvalidSettlement();
    }
    function custodyInvariant(bytes32 id) public view returns (bool) {
        Settlement memory s = _snapshot(id);
        AssetVault420 vault = _checkedVault(id,s);
        VaultAccounting420.AssetAccounting memory a = vault.accounting().getAccounting(vault.vaultId(),address(0));
        return funded420[id] == reserved420[id] + s.paid420 + s.refunded420 && funded420[id] <= s.totalAmount420
            && a.reserved >= outstanding420[s.vault] && a.recordedBalance >= a.reserved + a.claimable
            && s.vault.balance >= a.recordedBalance;
    }
    function windowAmount(bytes32 settlementId, uint32 windowIndex) public view returns (uint256) {
        Settlement memory settlement = _settlements[settlementId];
        if (!settlement.exists || windowIndex >= settlement.windowCount) revert InvalidWindow();
        uint256 base = settlement.totalAmount420 / settlement.windowCount;
        if (windowIndex + 1 == settlement.windowCount) return base + (settlement.totalAmount420 % settlement.windowCount);
        return base;
    }

    function windowTiming(bytes32 settlementId, uint32 windowIndex) public view returns (uint64 challengeEpoch, uint64 deadline) {
        Settlement memory settlement = _settlements[settlementId];
        if (!settlement.exists || windowIndex >= settlement.windowCount) revert InvalidWindow();
        StorageAgreementRegistry420.Agreement memory agreement = agreements.getAgreement(settlement.agreementId);
        uint256 candidate = uint256(agreement.startTime) + uint256(windowIndex + 1) * uint256(agreement.proofInterval);
        challengeEpoch = uint64(candidate > agreement.endTime ? agreement.endTime : candidate);
        StorageProofSchemeRegistry420.Scheme memory scheme = agreements.schemes().getScheme(agreement.proofSchemeId);
        uint256 expiry = uint256(challengeEpoch) + uint256(scheme.maxProofDelay);
        if (expiry > type(uint64).max) revert InvalidWindow();
        deadline = uint64(expiry);
    }

    function dischargeEvidence(bytes32 agreementId, bytes32 id) external view returns (bool) {
        Settlement memory s = _snapshot(id);
        return s.agreementId == agreementId && (s.state == State.COMPLETE || s.state == State.CANCELLED)
            && reserved420[id] == 0 && funded420[id] == s.paid420 + s.refunded420 && custodyInvariant(id);
    }
    function getSettlement(bytes32 settlementId) external view returns (Settlement memory) { return _get(settlementId); }

    function _markComplete(bytes32 settlementId, Settlement storage settlement) private returns (bool complete) {
        complete = settlement.finalizedWindows == settlement.windowCount;
        if (complete) {
            if (funded420[settlementId] != settlement.paid420 + settlement.refunded420) revert InvalidSettlement();
            settlement.state = State.COMPLETE;
        }
    }
    function _verifyAndFinalize(bytes32 settlementId, Settlement memory snapshot, bool complete) private {
        if (!custodyInvariant(settlementId)) revert InvalidSettlement();
        if (complete) {
            agreements.finalizeSettlement(snapshot.agreementId, settlementId);
            emit StorageSettlementCompleted(settlementId, snapshot.paid420, snapshot.refunded420);
        }
    }
    function _snapshot(bytes32 settlementId) private view returns (Settlement memory settlement) {
        settlement = _settlements[settlementId];
        if (!settlement.exists) revert SettlementNotFound();
    }

    function _get(bytes32 settlementId) private view returns (Settlement storage settlement) {
        settlement = _settlements[settlementId];
        if (!settlement.exists) revert SettlementNotFound();
    }
}
