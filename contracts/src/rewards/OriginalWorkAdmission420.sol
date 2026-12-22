// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "../system/SystemAccess.sol";
import "./ContributionRegistry420.sol";
import "./RewardDistributor420.sol";
import "./OriginalWorkIds420.sol";
import "./IRewardScorer420.sol";
import "./IRewardPolicy420.sol";

/// Shared governed admission. Reviewers attest source/identity/rights using
/// opaque versioned fingerprints; no content or identity UUID is stored here.
/// Deployment must reconcile ALL prior participating-app work and grants.
contract OriginalWorkAdmission420 is SystemAccess, IOriginalWorkAdmission420, IRewardScorer420, IRewardPolicy420 {
    struct Review {
        bytes32 app; bytes32 kind; bytes32 source; bytes32 subjectKey;
        address publisher; address beneficiary; bytes32 evidence; bytes32 campaign;
        uint64 publishedAt; uint64 accountCreatedAt; uint64 expiresAt;
    }
    struct ApprovedCampaign { uint256 rate; bytes32 kind; bytes32 app; bool approved; }
    struct Admission { bytes32 reviewKey; bytes32 campaign; address beneficiary; bool accrued; }
    struct Usage { uint64 at; uint256 amount; }
    address public immutable override registry;
    address public immutable override distributor;
    RewardAuthorization420 public immutable authorization;
    uint256 public immutable maxContribution;
    uint256 public immutable maxAccount;
    uint256 public immutable maxBudget;
    uint256 public immutable maxRollingMonth;
    mapping(bytes32=>address) public publisherForApp;
    struct Consent {bool enabled; uint64 revision;}
    mapping(bytes32=>mapping(address=>Consent)) public consent;
    mapping(bytes32=>uint64) public reviewedConsent;
    mapping(bytes32=>uint256) public fixedRate;
    mapping(bytes32=>ApprovedCampaign) public approvedCampaign;
    mapping(bytes32=>Review) private reviews;
    mapping(bytes32=>address) public reviewAuthority;
    mapping(bytes32=>bytes32[]) private reviewFingerprints;
    mapping(bytes32=>bool) public revoked;
    mapping(bytes32=>bool) public spentFingerprint;
    mapping(bytes32=>bool) public spentSource;
    mapping(bytes32=>Admission) public admissions;
    mapping(bytes32=>Usage[]) private usage;
    mapping(address=>Usage[]) private walletUsage;
    bytes32 public historyManifest;
    bool public override ready;
    bool public paused;
    error InvalidAdmission();
    error DuplicateWork();
    event HistoricalWorkImported(bytes32 indexed fingerprint);
    event HistoricalSourceImported(bytes32 indexed app, bytes32 indexed source);
    event HistorySealed(bytes32 indexed manifest);
    event Reviewed(bytes32 indexed sourceKey, bytes32 indexed campaign, bytes32 evidence);
    event ReviewRevoked(bytes32 indexed sourceKey);
    event OriginalAdmitted(bytes32 indexed contribution, bytes32 indexed sourceKey, bytes32 indexed campaign);
    event CampaignApproved(bytes32 indexed campaign, uint256 rate);
    constructor(address governance, address registry_, address distributor_, uint256[4] memory rates, uint256[4] memory caps) SystemAccess(governance) {
        if (registry_.code.length == 0 || distributor_.code.length == 0) revert InvalidAdmission();
        registry=registry_; distributor=distributor_;
        RewardDistributor420 d=RewardDistributor420(distributor_);
        authorization=ContributionRegistry420(registry_).authorization();
        if(address(d.contributions())!=registry_ || address(d.authorization())!=address(authorization) ||
           d.pool().distributor()!=distributor_) revert InvalidAdmission();
        maxContribution=caps[0]; maxAccount=caps[1]; maxBudget=caps[2]; maxRollingMonth=caps[3];
        if(caps[0]==0 || caps[0]>caps[1] || caps[1]>caps[2] || caps[1]>caps[3]) revert InvalidAdmission();
        bytes32[4] memory types_=[OriginalWorkIds420.POST,OriginalWorkIds420.THREAD,OriginalWorkIds420.ARTICLE,OriginalWorkIds420.MEDIA];
        for(uint256 i;i<4;i++){if(rates[i]==0||rates[i]>caps[0])revert InvalidAdmission();fixedRate[types_[i]]=rates[i];}
    }
    // Imported keys include spent original roots AND all primary components;
    // historical unaccrued legacy contributions are quarantined for new accrual.
    function importHistory(bytes32[] calldata keys) external onlyGovernance {
        if(ready || keys.length==0 || keys.length>256)revert InvalidAdmission();
        for(uint256 i;i<keys.length;i++){if(keys[i]==0)revert InvalidAdmission();spentFingerprint[keys[i]]=true;emit HistoricalWorkImported(keys[i]);}
    }
    function importHistoricalSources(bytes32 app,bytes32[] calldata sources) external onlyGovernance {
        if(ready||sources.length==0||sources.length>256||
           (app!=OriginalWorkIds420.SS&&app!=OriginalWorkIds420.BG&&app!=OriginalWorkIds420.TOWN))revert InvalidAdmission();
        for(uint256 i;i<sources.length;i++){
            if(sources[i]==0)revert InvalidAdmission();
            spentSource[key(app,sources[i])]=true;emit HistoricalSourceImported(app,sources[i]);
        }
    }
    function setPublisher(bytes32 app,address publisher) external onlyGovernance {
        if((app!=OriginalWorkIds420.SS&&app!=OriginalWorkIds420.BG&&app!=OriginalWorkIds420.TOWN)||
           publisher.code.length==0||!authorization.canPublish(publisher,app))revert InvalidAdmission();
        publisherForApp[app]=publisher;
    }
    function setConsent(bytes32 app,bool enabled) external {
        if(app!=OriginalWorkIds420.SS&&app!=OriginalWorkIds420.BG&&app!=OriginalWorkIds420.TOWN)revert InvalidAdmission();
        Consent storage c=consent[app][msg.sender];c.enabled=enabled;c.revision++;
        emit CreatorConsent(app,msg.sender,enabled,c.revision);
    }
    event CreatorConsent(bytes32 indexed app,address indexed account,bool enabled,uint64 revision);
    function sealHistory(bytes32 manifest) external onlyGovernance {
        if(ready||manifest==0||publisherForApp[OriginalWorkIds420.SS]==address(0)||publisherForApp[OriginalWorkIds420.BG]==address(0)||publisherForApp[OriginalWorkIds420.TOWN]==address(0))revert InvalidAdmission();
        historyManifest=manifest;ready=true;emit HistorySealed(manifest);
    }
    function setPaused(bool value) external onlyGovernance {paused=value;}
    function approveCampaign(bytes32 id,uint256 rate) external onlyGovernance {
        RewardCampaignRegistry420.Campaign memory c=RewardDistributor420(distributor).campaigns().campaign(id);
        if(!ready||approvedCampaign[id].approved||!c.exists||c.active||block.timestamp>=c.endsAt||RewardDistributor420(distributor).pool().funded(id)!=0||!OriginalWorkIds420.supported(c.appId,c.contributionType)||
           RewardDistributor420(distributor).campaigns().originalAdmission(id)!=address(this)||c.scorer!=address(this)||c.policy!=address(this)||rate==0||rate>maxContribution||
           (c.appId==OriginalWorkIds420.SS&&rate!=fixedRate[c.contributionType])||
           c.maxRewardPerContribution<rate||c.maxRewardPerContribution>maxContribution||
           c.maxRewardPerAccount<c.maxRewardPerContribution||c.maxRewardPerAccount>maxAccount||
           c.totalBudget<c.maxRewardPerAccount||c.totalBudget>maxBudget||c.endsAt-c.startsAt<7 days||c.endsAt-c.startsAt>30 days)
            revert InvalidAdmission();
        approvedCampaign[id]=ApprovedCampaign(rate,c.contributionType,c.appId,true);emit CampaignApproved(id,rate);
    }
    function canFund(bytes32 id,address sponsor,uint256 amount) external view returns(bool){
        RewardDistributor420 d=RewardDistributor420(distributor);
        RewardCampaignRegistry420.Campaign memory c=d.campaigns().campaign(id);
        return ready&&!paused&&address(ContributionRegistry420(registry).originalWork())==address(this)&&
            d.campaigns().originalAdmission(id)==address(this)&&approvedCampaign[id].approved&&c.exists&&!c.active&&
            sponsor==c.sponsor&&block.timestamp<c.endsAt&&amount==c.totalBudget&&
            d.pool().funded(id)==0&&d.accruedByCampaign(id)==0;
    }
    function canActivate(bytes32 id) external view returns(bool){
        RewardDistributor420 d=RewardDistributor420(distributor);
        RewardCampaignRegistry420.Campaign memory c=d.campaigns().campaign(id);
        uint256 accrued=d.accruedByCampaign(id);uint256 reserved=d.pool().reserved(id);
        return ready&&!paused&&address(ContributionRegistry420(registry).originalWork())==address(this)&&
            approvedCampaign[id].approved&&c.exists&&block.timestamp<c.endsAt&&reserved<=accrued&&
            d.pool().funded(id)+accrued-reserved==c.totalBudget;
    }
    function key(bytes32 app,bytes32 source) public pure returns(bytes32){return keccak256(abi.encode("420/ORIGINAL_WORK/SOURCE/V1",app,source));}
    function review(bytes32 app,bytes32 source) external view returns(Review memory){return reviews[key(app,source)];}
    function recordReview(Review calldata v,bytes32[] calldata fingerprints) external {
        if(!ready||paused||!authorization.canReviewOriginalWork(msg.sender,v.app)||
           v.publisher!=publisherForApp[v.app]||msg.sender==v.publisher||!authorization.canPublish(v.publisher,v.app)||!consent[v.app][v.beneficiary].enabled||v.source==0||v.subjectKey==0||v.beneficiary==address(0)||v.evidence==0||
           v.expiresAt<=block.timestamp||v.expiresAt>block.timestamp+120 seconds||
           v.accountCreatedAt>block.timestamp||block.timestamp-v.accountCreatedAt<7 days||
           v.publishedAt>block.timestamp||block.timestamp-v.publishedAt<1 days||block.timestamp-v.publishedAt>7 days||
           fingerprints.length==0||fingerprints.length>32)revert InvalidAdmission();
        ApprovedCampaign memory plan=approvedCampaign[v.campaign];
        if(!plan.approved||plan.app!=v.app||plan.kind!=v.kind)revert InvalidAdmission();
        bytes32 k=key(v.app,v.source);if(spentSource[k])revert DuplicateWork();
        delete reviewFingerprints[k];
        for(uint256 i;i<fingerprints.length;i++){
            bytes32 fp=fingerprints[i];if(fp==0||spentFingerprint[fp]||(i>0&&fp<=fingerprints[i-1]))revert DuplicateWork();
            reviewFingerprints[k].push(fp);
        }
        reviews[k]=v;reviewAuthority[k]=msg.sender;reviewedConsent[k]=consent[v.app][v.beneficiary].revision;revoked[k]=false;emit Reviewed(k,v.campaign,v.evidence);
    }
    function revoke(bytes32 app,bytes32 source) external {
        if(msg.sender!=governanceTimelock&&!authorization.canReviewOriginalWork(msg.sender,app))revert InvalidAdmission();
        bytes32 k=key(app,source);revoked[k]=true;emit ReviewRevoked(k);
    }
    function admit(bytes32 id,bytes32 app,bytes32 kind,address publisher,address beneficiary,bytes32 evidence,bytes32 source) external override {
        if(msg.sender!=registry||!ready||paused||id==0)revert InvalidAdmission();
        bytes32 k=key(app,source);Review memory v=reviews[k];
        if(spentSource[k])revert DuplicateWork();
        if(revoked[k]||v.app!=app||v.kind!=kind||v.publisher!=publisher||v.beneficiary!=beneficiary||v.evidence!=evidence||
           v.expiresAt<=block.timestamp||publisher!=publisherForApp[app]||!consent[app][beneficiary].enabled||consent[app][beneficiary].revision!=reviewedConsent[k]||!authorization.canReviewOriginalWork(reviewAuthority[k],app))revert InvalidAdmission();
        bytes32[] storage keys=reviewFingerprints[k];if(keys.length==0)revert InvalidAdmission();
        spentSource[k]=true;for(uint256 i;i<keys.length;i++){if(spentFingerprint[keys[i]])revert DuplicateWork();spentFingerprint[keys[i]]=true;}
        admissions[id]=Admission(k,v.campaign,beneficiary,false);emit OriginalAdmitted(id,k,v.campaign);
    }
    function _within(Usage[] storage items,uint256 amount) private view returns(bool){
        uint256 day;uint256 week;uint256 month;
        for(uint256 i=items.length;i>0;i--){Usage storage u=items[i-1];uint256 age=block.timestamp-u.at;
            if(age>=30 days)break;
            month+=u.amount;if(age<7 days)week++;if(age<1 days)day++;
        }
        return day<3&&week<10&&month+amount<=maxRollingMonth;
    }
    function eligible(bytes32 id,bytes32 campaign,address beneficiary,uint256 amount) public view override returns(bool){
        Admission memory a=admissions[id];Review memory v=reviews[a.reviewKey];ApprovedCampaign memory p=approvedCampaign[campaign];
        if(!ready||paused||a.reviewKey==0||a.accrued||a.campaign!=campaign||a.beneficiary!=beneficiary||revoked[a.reviewKey]||
           v.expiresAt<=block.timestamp||!authorization.canReviewOriginalWork(reviewAuthority[a.reviewKey],v.app)||
           v.publisher!=publisherForApp[v.app]||!consent[v.app][beneficiary].enabled||consent[v.app][beneficiary].revision!=reviewedConsent[a.reviewKey]||!authorization.canPublish(v.publisher,v.app)||!p.approved||amount!=p.rate||amount==0)return false;
        RewardDistributor420 d=RewardDistributor420(distributor);
        RewardCampaignRegistry420.Campaign memory c=d.campaigns().campaign(campaign);
        if(!c.active||block.timestamp<c.startsAt||block.timestamp>=c.endsAt||v.publishedAt<c.startsAt||
           block.timestamp-v.publishedAt>7 days||c.scorer!=address(this)||c.policy!=address(this))return false;
        uint256 reserved=d.pool().reserved(campaign);uint256 accrued=d.accruedByCampaign(campaign);
        if(reserved>accrued||d.pool().funded(campaign)+accrued-reserved!=c.totalBudget||
           d.pool().available(campaign)<amount)return false;
        return _within(usage[v.subjectKey],amount)&&_within(walletUsage[beneficiary],amount);
    }
    function score(bytes32 campaign,bytes32 id,address beneficiary,bytes32 evidence) external view override returns(uint256){
        Admission memory a=admissions[id];uint256 amount=approvedCampaign[campaign].rate;
        return reviews[a.reviewKey].evidence==evidence&&eligible(id,campaign,beneficiary,amount)?amount:0;
    }
    function isEligible(bytes32 campaign,bytes32 id,address beneficiary,uint256 amount) external view override returns(bool){
        return eligible(id,campaign,beneficiary,amount);
    }
    function authorizeAccrual(bytes32 id,bytes32 campaign,uint256 amount) external override {
        if(msg.sender!=distributor)revert InvalidAdmission();
        Admission storage a=admissions[id];if(!eligible(id,campaign,a.beneficiary,amount))revert InvalidAdmission();
        a.accrued=true;Review storage v=reviews[a.reviewKey];
        usage[v.subjectKey].push(Usage(uint64(block.timestamp),amount));walletUsage[a.beneficiary].push(Usage(uint64(block.timestamp),amount));
    }
}
