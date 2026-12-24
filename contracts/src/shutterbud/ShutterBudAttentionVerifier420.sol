// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "../system/SystemAccess.sol";
import "../attention/AttentionProofRegistry420.sol";

/// Governed campaign-bound verifier, shared by approved placement operators.
/// All placement operators must use the same private subject/engagement
/// derivation. No raw audience attributes, content or telemetry on chain.
contract ShutterBudAttentionVerifier420 is SystemAccess {
    AttentionProofRegistry420 public immutable proofs;
    CannaseurCampaignRegistry public immutable campaigns;
    AttentionConsentRegistry420 public immutable consent;
    uint256 public immutable maxRate;
    uint256 public immutable maxAccount;
    uint256 public immutable maxBudget;
    mapping(address=>bool) public operators;
    mapping(bytes32=>bool) public approved;
    mapping(bytes32=>mapping(address=>bool)) public excluded;
    struct OptIn { bool enabled; uint64 revision; uint64 changedAt; }
    mapping(address=>OptIn) public appConsent;
    mapping(bytes32=>bool) public usedEngagement;
    mapping(bytes32=>mapping(bytes32=>uint64)) private campaignLast;
    mapping(bytes32=>mapping(address=>uint64)) private campaignAccountLast;
    mapping(bytes32=>uint64[3]) private subjectRecent;
    mapping(address=>uint64[3]) private accountRecent;
    bool public paused=true;
    error Denied();
    event CampaignApproved(bytes32 indexed campaign);
    event AppConsent(address indexed account,bool enabled,uint64 revision);
    event Committed(bytes32 indexed engagement,bytes32 indexed proof);
    constructor(address governance,address proofs_,uint256 rate,uint256 account,uint256 budget) SystemAccess(governance) {
        if(proofs_.code.length==0||!((rate==0.0001 ether&&account==0.001 ether&&budget==4.2 ether)||(rate==0.01 ether&&account==0.1 ether&&budget==420 ether))) revert Denied();
        proofs=AttentionProofRegistry420(proofs_);
        campaigns=proofs.campaigns();consent=proofs.consent();
        maxRate=rate;maxAccount=account;maxBudget=budget;
    }
    function setOperator(address operator,bool enabled) external onlyGovernance {
        if(operator==address(0))revert Denied();operators[operator]=enabled;
    }
    function setPaused(bool value) external onlyGovernance {paused=value;}
    function setExcluded(bytes32 id,address account,bool value) external onlyGovernance {
        if(account==address(0))revert Denied();excluded[id][account]=value;
    }
    function approve(bytes32 id) external onlyGovernance {
        CannaseurCampaignRegistry.Campaign memory c=campaigns.campaign(id);
        if(!proofs.sharedReady()||!proofs.managedVerifier(address(this))||c.verifier!=address(this)||c.state!=CannaseurCampaignRegistry.CampaignState.DRAFT||
            c.rewardPerUnit==0||c.rewardPerUnit>maxRate||c.maxRewardPerAccount<c.rewardPerUnit||
            c.maxRewardPerAccount>maxAccount||c.declaredBudget<c.maxRewardPerAccount||c.declaredBudget>maxBudget||
            c.endsAt-c.startsAt<7 days||c.endsAt-c.startsAt>30 days||block.timestamp>=c.endsAt)revert Denied();
        approved[id]=true;emit CampaignApproved(id);
    }
    function withdrawApproval(bytes32 id) external onlyGovernance {approved[id]=false;}
    function setAppConsent(bool enabled) external {
        OptIn storage c=appConsent[msg.sender];c.enabled=enabled;c.revision++;c.changedAt=uint64(block.timestamp);
        emit AppConsent(msg.sender,enabled,c.revision);
    }
    function allowed(bytes32 id,address account) public view returns(bool) {
        CannaseurCampaignRegistry.Campaign memory c=campaigns.campaign(id);
        AttentionConsentRegistry420.Consent memory g=consent.globalConsent(account);
        AttentionConsentRegistry420.Consent memory s=consent.campaignConsent(account,id);
        (bytes32 subject,,bool enabled)=proofs.eligibility(id,account);
        return proofs.sharedReady()&&proofs.managedVerifier(address(this))&&!paused&&approved[id]&&c.verifier==address(this)&&c.sponsor!=account&&
            !operators[account]&&!excluded[id][account]&&enabled&&subject!=0&&proofs.independentlyAdmitted(id,account)&&
            appConsent[account].enabled&&g.enabled&&s.enabled&&s.revision!=0&&s.policyHash==c.audiencePolicyHash;
    }
    function ready(bytes32 id,address account) external view returns(bool){
        if(!allowed(id,account)||!campaigns.acceptsProof(id,uint64(block.timestamp)))return false;
        CannaseurCampaignRegistry.Campaign memory c=campaigns.campaign(id);
        (bytes32 subject,,)=proofs.eligibility(id,account);
        AttentionTreasury.CampaignFunds memory f=campaigns.attentionTreasury().campaignFunds(id);
        return (!proofs.sharedReady()||proofs.sharedAvailable(id,subject,account))&&!f.closed&&f.funded==c.declaredBudget&&f.paid+f.reserved+c.rewardPerUnit<=f.funded&&
            (campaignLast[id][subject]==0||block.timestamp-campaignLast[id][subject]>=1 days)&&
            (campaignAccountLast[id][account]==0||block.timestamp-campaignAccountLast[id][account]>=1 days)&&
            _count(subjectRecent[subject])<3&&_count(accountRecent[account])<3;
    }
    function _count(uint64[3] storage times) private view returns(uint256 n){
        for(uint i;i<3;i++)if(times[i]!=0&&block.timestamp-times[i]<1 days)n++;
    }
    function commit(bytes32 id,address account,bytes32 subject,uint64 observedAt,bytes32 engagement,
        bytes32 evidence,bytes32 consentKey,uint64 appRevision,uint64 globalRevision) external returns(bytes32 proof) {
        if(!operators[msg.sender]||!allowed(id,account)||engagement==0||evidence==0||subject==0||usedEngagement[engagement])revert Denied();
        (bytes32 registered,,)=proofs.eligibility(id,account);
        OptIn memory a=appConsent[account];
        AttentionConsentRegistry420.Consent memory g=consent.globalConsent(account);
        if(registered!=subject||a.revision!=appRevision||g.revision!=globalRevision||observedAt<=a.changedAt||observedAt<=consent.globalChangedAt(account)||
           observedAt>block.timestamp||block.timestamp-observedAt>15 minutes||
           (campaignLast[id][subject]!=0&&block.timestamp-campaignLast[id][subject]<1 days)||
           (campaignAccountLast[id][account]!=0&&block.timestamp-campaignAccountLast[id][account]<1 days)||
           _count(subjectRecent[subject])>=3||_count(accountRecent[account])>=3||(proofs.sharedReady()&&!proofs.sharedAvailable(id,subject,account)))revert Denied();
        usedEngagement[engagement]=true;
        uint64 now_=uint64(block.timestamp);
        campaignLast[id][subject]=now_;campaignAccountLast[id][account]=now_;
        subjectRecent[subject][0]=subjectRecent[subject][1];subjectRecent[subject][1]=subjectRecent[subject][2];subjectRecent[subject][2]=now_;
        accountRecent[account][0]=accountRecent[account][1];accountRecent[account][1]=accountRecent[account][2];accountRecent[account][2]=now_;
        // Same stable engagement used as canonical global nullifier; no campaign
        // salt permits reusing the same independently observed action.
        proof=proofs.commitProof(id,account,observedAt,1,evidence,engagement,engagement,consentKey);
        emit Committed(engagement,proof);
    }
}
