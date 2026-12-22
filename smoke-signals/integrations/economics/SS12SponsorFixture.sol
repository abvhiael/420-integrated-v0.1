// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "../../../contracts/src/system/CapabilityRegistry420.sol";
import "../../../contracts/src/attention/AttentionRewardRegistry420.sol";
import "../../../contracts/src/smoke-signals/SmokeSignalsAttentionVerifier420.sol";

/// Disposable local EVM qualification only; never a production sponsor or authority.
contract SS12SponsorFixture {
    AttentionAuthorization420 public auth;
    AttentionConsentRegistry420 public consent;
    AttentionTreasury public treasury;
    CannaseurCampaignRegistry public campaigns;
    AttentionProofRegistry420 public proofs;
    AttentionRewardRegistry420 public rewards;
    SmokeSignalsAttentionVerifier420 public gate;
    address public immutable operator;
    bytes32 public immutable campaign;
    bytes32 public immutable policy;
    constructor(bytes32 metadata,bytes32 policy_,address operator_) payable {
        require(msg.value==0.1 ether&&operator_!=address(0));
        operator=operator_;policy=policy_;
        auth=new AttentionAuthorization420(address(new CapabilityRegistry420()));
        consent=new AttentionConsentRegistry420(address(auth));
        treasury=new AttentionTreasury(address(this));
        campaigns=new CannaseurCampaignRegistry(address(this));
        campaigns.bindAttentionTreasury(address(treasury));treasury.bindCampaignRegistry(address(campaigns));
        proofs=new AttentionProofRegistry420(address(campaigns),address(consent));
        rewards=new AttentionRewardRegistry420(address(campaigns),address(proofs),address(treasury),address(auth));
        treasury.bindRewardRegistry(address(rewards));
        gate=new SmokeSignalsAttentionVerifier420(address(this),address(proofs),0.01 ether,0.1 ether,420 ether);
        gate.setOperator(operator_,true);
        campaign=campaigns.createCampaign(metadata,policy_,address(gate),0.1 ether,0.01 ether,0.1 ether,uint64(block.timestamp-1 days),uint64(block.timestamp+7 days));
        gate.approve(campaign);treasury.fundCampaign{value:msg.value}(campaign);campaigns.activate(campaign);
    }
    function approveSponsorCampaign(bytes32 id) external {require(msg.sender==operator);gate.approve(id);}
    function admit(address account,bytes32 key) external {require(msg.sender==operator);proofs.setEligibility(campaign,account,key,true);}
    function cancel() external {require(msg.sender==operator);campaigns.pause(campaign);campaigns.cancel(campaign);}
    function refund() external {require(msg.sender==operator);treasury.claimUnused(campaign);}
    receive() external payable {}
}
