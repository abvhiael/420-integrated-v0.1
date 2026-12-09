// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "../system/CannaseurCampaignRegistry.sol";
import "../system/AttentionTreasury.sol";
import "./AttentionConsentRegistry420.sol";
import "./AttentionProofRegistry420.sol";

contract AttentionRouter420 {
    CannaseurCampaignRegistry public immutable campaigns;
    AttentionTreasury public immutable treasury;
    AttentionConsentRegistry420 public immutable consent;

    constructor(address campaigns_, address treasury_, address consent_) {
        require(campaigns_ != address(0) && treasury_ != address(0) && consent_ != address(0), "420ATTN: zero address");
        campaigns = CannaseurCampaignRegistry(campaigns_);
        treasury = AttentionTreasury(payable(treasury_));
        consent = AttentionConsentRegistry420(consent_);
    }

    function campaignReady(bytes32 campaignId) external view returns (bool) {
        CannaseurCampaignRegistry.Campaign memory c = campaigns.campaign(campaignId);
        AttentionTreasury.CampaignFunds memory f = treasury.campaignFunds(campaignId);
        if (f.closed || !campaigns.acceptsProof(campaignId, uint64(block.timestamp))) return false;
        uint256 spent = f.paid + f.reserved;
        return f.funded >= c.declaredBudget && spent < c.declaredBudget
            && c.declaredBudget - spent >= c.rewardPerUnit;
    }

    function eligibleForProof(bytes32 campaignId, address account, uint64 observedAt) external view returns (bool) {
        address rewardRegistry = treasury.rewardRegistry();
        if (rewardRegistry.code.length == 0) return false;
        address proofRegistry = IAttentionRewardSettlement420(rewardRegistry).proofs();
        if (proofRegistry.code.length == 0) return false;
        AttentionProofRegistry420 registry = AttentionProofRegistry420(proofRegistry);
        return address(registry.campaigns()) == address(campaigns) && address(registry.consent()) == address(consent)
            && registry.observationEligible(campaignId, account, observedAt);
    }
}
