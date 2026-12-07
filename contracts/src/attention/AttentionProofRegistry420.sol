// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "../interfaces/I420System.sol";
import "../system/CannaseurCampaignRegistry.sol";
import "./AttentionConsentRegistry420.sol";

interface IAttentionRewardSettlement420 {
    function proofs() external view returns (address);
    function treasury() external view returns (address);
    function accrue(bytes32 proofId) external returns (bytes32);
}

contract AttentionProofRegistry420 is I420System {
    uint256 public constant MAX_OBSERVATION_AGE = 15 minutes;

    struct Eligibility {
        bytes32 subject;
        uint256 enabledAt;
        bool enabled;
    }

    struct ProofRecord {
        bytes32 campaignId;
        address account;
        address verifier;
        uint64 observedAt;
        uint64 attentionUnits;
        bytes32 evidenceHash;
        bool exists;
    }

    CannaseurCampaignRegistry public immutable campaigns;
    AttentionConsentRegistry420 public immutable consent;
    mapping(bytes32 => ProofRecord) private _proofs;
    mapping(bytes32 => bool) public nullifierUsed;
    mapping(bytes32 => mapping(address => Eligibility)) public eligibility;
    mapping(bytes32 => mapping(bytes32 => address)) public subjectAccount;
    mapping(bytes32 => mapping(bytes32 => bytes32)) public engagementProof;
    mapping(bytes32 => mapping(bytes32 => bool)) private _evidenceUsed;

    error InvalidInput();
    error UnauthorizedVerifier();
    error ConsentRequired();
    error CampaignNotAcceptingProofs();
    error Replay();
    error RewardRegistryNotBound();
    error Ineligible();
    error UnauthorizedSponsor();
    error InvalidObservationTime();
    error ConsentRevisionMismatch();

    event AttentionProofCommitted(bytes32 indexed proofId, bytes32 indexed campaignId, address indexed account, uint64 attentionUnits, bytes32 evidenceHash);

    event CampaignEligibilitySet(bytes32 indexed campaignId, address indexed account, bool enabled);

    constructor(address campaigns_, address consent_) {
        if (campaigns_ == address(0) || consent_ == address(0)) revert InvalidInput();
        campaigns = CannaseurCampaignRegistry(campaigns_);
        consent = AttentionConsentRegistry420(consent_);
    }

    function systemName() external pure returns (string memory) { return "AttentionProofRegistry420"; }
    function protocolVersion() external pure returns (uint32) { return 1; }

    /// @notice Admit an independently vetted participant using an opaque campaign-scoped subject commitment.
    /// @dev A subject and account remain paired for this campaign even after revocation.
    function setEligibility(bytes32 campaignId, address account, bytes32 subject, bool enabled) external {
        if (campaigns.campaign(campaignId).sponsor != msg.sender) revert UnauthorizedSponsor();
        if (account == address(0) || subject == bytes32(0)) revert InvalidInput();

        Eligibility storage entry = eligibility[campaignId][account];
        if (entry.subject == bytes32(0)) {
            if (!enabled || subjectAccount[campaignId][subject] != address(0)) revert Ineligible();
            entry.subject = subject;
            subjectAccount[campaignId][subject] = account;
        } else if (entry.subject != subject) {
            revert Ineligible();
        }
        if (entry.enabled == enabled) return;
        entry.enabled = enabled;
        if (enabled) entry.enabledAt = block.timestamp;
        emit CampaignEligibilitySet(campaignId, account, enabled);
    }

    /// @notice Accept a proof and reserve its funded reward in the same transaction.
    /// @dev A failed reservation rolls back the proof, nullifier and all emitted events.
    function commitProof(
        bytes32 campaignId,
        address account,
        uint64 observedAt,
        uint64 attentionUnits,
        bytes32 evidenceHash,
        bytes32 nullifier,
        bytes32 engagementId,
        bytes32 consentKey
    ) external returns (bytes32 proofId) {
        if (campaignId == bytes32(0) || account == address(0) || attentionUnits == 0 || evidenceHash == bytes32(0) || nullifier == bytes32(0) || engagementId == bytes32(0)) revert InvalidInput();
        CannaseurCampaignRegistry.Campaign memory c = campaigns.campaign(campaignId);
        if (msg.sender != c.verifier) revert UnauthorizedVerifier();
        (bool optedIn, bytes32 currentConsentKey, uint256 consentChangedAt) = consent.effectiveConsent(account, campaignId);
        if (!optedIn) revert ConsentRequired();
        if (consentKey != currentConsentKey) revert ConsentRevisionMismatch();
        if (!campaigns.acceptsProof(campaignId, observedAt)) revert CampaignNotAcceptingProofs();
        Eligibility storage entry = eligibility[campaignId][account];
        if (!entry.enabled) revert Ineligible();
        if (!_validObservationTime(observedAt, consentChangedAt, entry.enabledAt)) revert InvalidObservationTime();
        if (nullifierUsed[nullifier] || engagementProof[campaignId][engagementId] != bytes32(0) ||
            _evidenceUsed[campaignId][evidenceHash]) revert Replay();
        nullifierUsed[nullifier] = true;
        proofId = keccak256(abi.encode("420/ATTENTION/PROOF/V1", block.chainid, campaignId, account, observedAt, attentionUnits, evidenceHash, nullifier));
        if (_proofs[proofId].exists) revert Replay();
        _proofs[proofId] = ProofRecord(campaignId, account, msg.sender, observedAt, attentionUnits, evidenceHash, true);
        engagementProof[campaignId][engagementId] = proofId;
        _evidenceUsed[campaignId][evidenceHash] = true;
        emit AttentionProofCommitted(proofId, campaignId, account, attentionUnits, evidenceHash);

        AttentionTreasury treasury = campaigns.attentionTreasury();
        address rewardRegistry = treasury.rewardRegistry();
        if (rewardRegistry.code.length == 0) revert RewardRegistryNotBound();
        IAttentionRewardSettlement420 settlement = IAttentionRewardSettlement420(rewardRegistry);
        if (settlement.proofs() != address(this) || settlement.treasury() != address(treasury)) revert RewardRegistryNotBound();
        settlement.accrue(proofId);
    }

    /// @notice Preflight eligibility at an observation timestamp. Submission also binds the
    ///         consent key and validates engagement identity, funding, caps and verifier authority.
    function observationEligible(bytes32 campaignId, address account, uint64 observedAt) external view returns (bool) {
        (bool optedIn,, uint256 changedAt) = consent.effectiveConsent(account, campaignId);
        Eligibility storage entry = eligibility[campaignId][account];
        return optedIn && entry.enabled && campaigns.acceptsProof(campaignId, observedAt)
            && _validObservationTime(observedAt, changedAt, entry.enabledAt);
    }

    function _validObservationTime(uint64 observedAt, uint256 consentChangedAt, uint256 eligibleAt)
        private view returns (bool)
    {
        return observedAt <= block.timestamp && block.timestamp - observedAt <= MAX_OBSERVATION_AGE
            && observedAt > consentChangedAt && observedAt > eligibleAt;
    }

    function proof(bytes32 proofId) external view returns (ProofRecord memory) { return _proofs[proofId]; }
}
