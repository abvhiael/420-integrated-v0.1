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

    // Shared, one-way governed admission mode. All proof entry paths use it
    // after sealing, including existing placement verifiers.
    bool public sharedReady;
    bool public sharedMigrating;
    function beginSharedMigration() external onlyGovernance {if(sharedReady||sharedMigrating)revert SharedAdmissionDenied();sharedMigrating=true;}
    bytes32 public historyManifest;
    bytes32 public historyDigest;
    mapping(address=>bool) public managedVerifier;
    mapping(address=>bool) public admissionOperator;
    mapping(bytes32=>mapping(address=>bool)) public independentlyAdmitted;
    function setAdmissionOperator(address operator,bool enabled) external onlyGovernance {if(operator==address(0))revert SharedAdmissionDenied();admissionOperator[operator]=enabled;}
    mapping(bytes32=>mapping(bytes32=>uint64)) private lastSubject;
    mapping(bytes32=>mapping(address=>uint64)) private lastWallet;
    mapping(bytes32=>uint64[3]) private subjectRecent;
    mapping(address=>uint64[3]) private walletRecent;
    mapping(bytes32=>bool) private importedUsage;
    mapping(bytes32=>bool) public sharedEngagementUsed;
    error SharedAdmissionDenied();
    modifier onlyGovernance(){if(msg.sender!=campaigns.governanceTimelock())revert SharedAdmissionDenied();_;}
    function setManagedVerifier(address verifier,bool enabled) external onlyGovernance {
        if(verifier.code.length==0)revert SharedAdmissionDenied();
        managedVerifier[verifier]=enabled;
    }
    function importSpent(bytes32[] calldata keys) external onlyGovernance {
        if(sharedReady||!sharedMigrating||keys.length==0||keys.length>128)revert SharedAdmissionDenied();
        for(uint i;i<keys.length;i++){
            bytes32 key=keys[i];if(key==0||sharedEngagementUsed[key])revert SharedAdmissionDenied();
            sharedEngagementUsed[key]=true;nullifierUsed[key]=true;
            historyDigest=keccak256(abi.encode(historyDigest,"spent",key));
        }
    }
    function importUsage(bytes32 record,bytes32 campaign,bytes32 subject,address wallet,uint64 at) external onlyGovernance {
        if(sharedReady||!sharedMigrating||record==0||campaign==0||subject==0||wallet==address(0)||at==0||at>block.timestamp||block.timestamp-at>=1 days||importedUsage[record]||
           subjectRecent[subject][2]>at||walletRecent[wallet][2]>at||lastSubject[campaign][subject]>at||lastWallet[campaign][wallet]>at)revert SharedAdmissionDenied();
        importedUsage[record]=true;_record(campaign,subject,wallet,at);
        historyDigest=keccak256(abi.encode(historyDigest,"usage",record,campaign,subject,wallet,at));
    }
    function sealShared(bytes32 manifest,bytes32 expectedDigest) external onlyGovernance {
        if(sharedReady||!sharedMigrating||manifest==0||historyDigest!=expectedDigest)revert SharedAdmissionDenied();
        historyManifest=manifest;sharedReady=true;sharedMigrating=false;
    }
    function _count(uint64[3] storage times) private view returns(uint n){
        for(uint i;i<3;i++)if(times[i]!=0&&block.timestamp-times[i]<1 days)n++;
    }
    function sharedAvailable(bytes32 campaign,bytes32 subject,address wallet) public view returns(bool){
        return sharedReady&&subject!=0&&wallet!=address(0)&&
            (lastSubject[campaign][subject]==0||block.timestamp-lastSubject[campaign][subject]>=1 days)&&
            (lastWallet[campaign][wallet]==0||block.timestamp-lastWallet[campaign][wallet]>=1 days)&&
            _count(subjectRecent[subject])<3&&_count(walletRecent[wallet])<3;
    }
    function _record(bytes32 campaign,bytes32 subject,address wallet,uint64 at) private {
        lastSubject[campaign][subject]=at;lastWallet[campaign][wallet]=at;
        subjectRecent[subject][0]=subjectRecent[subject][1];subjectRecent[subject][1]=subjectRecent[subject][2];subjectRecent[subject][2]=at;
        walletRecent[wallet][0]=walletRecent[wallet][1];walletRecent[wallet][1]=walletRecent[wallet][2];walletRecent[wallet][2]=at;
    }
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
        address sponsor=campaigns.campaign(campaignId).sponsor;
        if(sharedReady){
            if(!admissionOperator[msg.sender]||msg.sender==sponsor||msg.sender==account)revert SharedAdmissionDenied();
            independentlyAdmitted[campaignId][account]=enabled;
        }else if(sponsor!=msg.sender)revert UnauthorizedSponsor();
        if (sponsor==address(0)||account == address(0) || subject == bytes32(0)) revert InvalidInput();

        Eligibility storage entry = eligibility[campaignId][account];
        if (entry.subject == bytes32(0)) {
            if (!enabled || subjectAccount[campaignId][subject] != address(0)) revert Ineligible();
            entry.subject = subject;
            subjectAccount[campaignId][subject] = account;
        } else if (entry.subject != subject) {
            revert Ineligible();
        }
        if (entry.enabled == enabled && !sharedReady) return;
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
        if(sharedMigrating)revert SharedAdmissionDenied();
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
        if(sharedReady){
            AttentionConsentRegistry420.Consent memory global=consent.globalConsent(account);
            AttentionConsentRegistry420.Consent memory specific=consent.campaignConsent(account,campaignId);
            if(!managedVerifier[msg.sender]||!independentlyAdmitted[campaignId][account]||attentionUnits!=1||nullifier!=engagementId||sharedEngagementUsed[engagementId]||
               !global.enabled||!specific.enabled||specific.policyHash!=c.audiencePolicyHash||
               observedAt<=consent.globalChangedAt(account)||!sharedAvailable(campaignId,entry.subject,account))revert SharedAdmissionDenied();
            sharedEngagementUsed[engagementId]=true;
            _record(campaignId,entry.subject,account,uint64(block.timestamp));
        }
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
