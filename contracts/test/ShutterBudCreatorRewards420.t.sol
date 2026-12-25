// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "../src/smoke-signals/SmokeSignalsRewardsAdapter420.sol";
import "../src/shutterbud/ShutterBudRewardsAdapter420.sol";
import "../src/system/CapabilityRegistry420.sol";
import "../src/rewards/RewardIds420.sol";
import "../src/bonggoggles/BongGogglesRewardsAdapter420.sol";
import "../src/town/TownRewardsAdapter420.sol";
import "./BongGogglesRewardsIntegration420.t.sol";
import "./RewardsCrossDappHardening420.t.sol";
interface VmSB10 {function warp(uint256) external;function deal(address,uint256) external;function prank(address) external;function expectRevert() external;}
contract SB19ReentrantBeneficiary {
    RewardDistributor420 public immutable distributor;
    bytes32 public rewardId;
    bool public reentrySucceeded;
    constructor(RewardDistributor420 d){distributor=d;}
    function claim(bytes32 id) external {rewardId=id;distributor.claim(id,address(this));}
    receive() external payable{
        (bool ok,)=address(distributor).call(abi.encodeCall(distributor.claim,(rewardId,address(this))));
        reentrySucceeded=ok;
    }
}
contract ShutterBudCreatorRewards420Test {
    VmSB10 constant vm=VmSB10(address(uint160(uint256(keccak256("hevm cheat code")))));
    CapabilityRegistry420 caps;RewardAuthorization420 auth;ContributionRegistry420 registry;RewardCampaignRegistry420 campaigns;
    RewardPool420 pool;RewardDistributor420 distributor;OriginalWorkAdmission420 gate;SmokeSignalsRewardsAdapter420 ss;ShutterBudRewardsAdapter420 adapter;
    BongGogglesRewardsAdapter420 bg;MockBGRewardSocialObjects420 social;TownRewardsAdapter420 town;BoundTownVerifier420 tv;
    address constant USER=address(0x1234);address constant USER2=address(0x1235);address constant SPONSOR=address(0x1236);
    address constant REVIEWER=address(0x1237);uint64 constant NOW=2000000;
    bytes32 campaign;bytes32 carousel;bytes32 reel;bytes32 ssCampaign;bytes32 bgCampaign;bytes32 townCampaign;
    function grant(address principal,bytes32 action,bytes32 scope) internal {
        caps.createGrant(keccak256(abi.encode(principal,action,scope)),principal,RewardIds420.COMPONENT_REWARDS,action,scope,0,0,0,0,0);
    }
    function setUp() public {
        vm.warp(NOW);vm.deal(SPONSOR,100 ether);vm.deal(USER,1 ether);
        caps=new CapabilityRegistry420();caps.registerProtocolComponent(RewardIds420.COMPONENT_REWARDS,address(this));
        auth=new RewardAuthorization420(address(caps));registry=new ContributionRegistry420(address(auth));campaigns=new RewardCampaignRegistry420();
        pool=new RewardPool420(address(auth));distributor=new RewardDistributor420(address(registry),address(campaigns),address(pool),address(auth));
        grant(address(this),RewardIds420.ACTION_BIND_DISTRIBUTOR,auth.globalScope());pool.bindDistributor(address(distributor));
        grant(address(this),RewardIds420.ACTION_BIND_ORIGINAL_WORK,auth.globalScope());
        gate=new OriginalWorkAdmission420(address(this),address(registry),address(distributor),[uint256(0.001 ether),0.002 ether,0.005 ether,0.0025 ether],[uint256(0.005 ether),0.05 ether,4.2 ether,0.1 ether]);
        ss=new SmokeSignalsRewardsAdapter420(address(new SmokeSignalsContributionVerifier420(address(gate))));
        adapter=new ShutterBudRewardsAdapter420(address(new ShutterBudContributionVerifier420(address(gate))));
        bytes32 fp=keccak256("historic");bytes32 historical=keccak256("historical-source");bytes32 digest=keccak256(abi.encode(bytes32(0),"fingerprint",fp));digest=keccak256(abi.encode(digest,"source",OriginalWorkIds420.SS,historical));
        gate.configureShutterBud([uint256(0.001 ether),0.002 ether,0.0025 ether],address(0),keccak256("independently reconciled local fixture history"),digest);
        social=new MockBGRewardSocialObjects420();bg=new BongGogglesRewardsAdapter420(address(new BongGogglesContributionVerifier420(address(social),address(new MockBGRewardDiscovery420()))),address(registry));
        tv=new BoundTownVerifier420();town=new TownRewardsAdapter420(address(registry),address(tv));
        _setupApp(OriginalWorkIds420.SS,address(ss));_setupApp(OriginalWorkIds420.SB,address(adapter));_setupApp(OriginalWorkIds420.BG,address(bg));_setupApp(OriginalWorkIds420.TOWN,address(town));
        bytes32[] memory history=new bytes32[](1);history[0]=keccak256("historic");gate.importHistory(history);
        history[0]=keccak256("historical-source");gate.importHistoricalSources(OriginalWorkIds420.SS,history);
        gate.sealHistory(keccak256("independently reconciled local fixture history"));registry.bindOriginalWork(address(gate));
        campaign=_campaign(OriginalWorkIds420.SB,OriginalWorkIds420.SB_PHOTO,0.001 ether,0.05 ether);
        carousel=_campaign(OriginalWorkIds420.SB,OriginalWorkIds420.SB_CAROUSEL,0.002 ether,0.05 ether);
        reel=_campaign(OriginalWorkIds420.SB,OriginalWorkIds420.SB_REEL,0.0025 ether,0.05 ether);
        ssCampaign=_campaign(OriginalWorkIds420.SS,OriginalWorkIds420.POST,0.001 ether,0.05 ether);
        bgCampaign=_campaign(OriginalWorkIds420.BG,keccak256("420/BONG_GOGGLES/REWARD/POST/V1"),0.001 ether,0.05 ether);
        townCampaign=_campaign(OriginalWorkIds420.TOWN,OriginalWorkIds420.TOWN_POST,0.001 ether,0.05 ether);
    }
    function _setupApp(bytes32 app,address publisher) internal {
        grant(publisher,RewardIds420.ACTION_PUBLISH_CONTRIBUTION,auth.scopeForApp(app));gate.setPublisher(app,publisher);
        grant(REVIEWER,RewardIds420.ACTION_REVIEW_ORIGINAL_WORK,auth.scopeForApp(app));
        vm.prank(USER);gate.setConsent(app,true);vm.prank(USER2);gate.setConsent(app,true);
    }
    function _create(bytes32 app,bytes32 kind,uint256 budget) internal returns(bytes32 id){
        vm.prank(SPONSOR);id=campaigns.createOriginalCampaign(app,kind,address(gate),0.001 ether,0.001 ether,budget,NOW-2 days,NOW+5 days);
        gate.approveCampaign(id,0.001 ether);
    }
    function _campaign(bytes32 app,bytes32 kind,uint256 rate,uint256 budget) internal returns(bytes32 id){
        vm.prank(SPONSOR);id=campaigns.createOriginalCampaign(app,kind,address(gate),rate,0.05 ether,budget,NOW-2 days,NOW+5 days);
        gate.approveCampaign(id,rate);
        vm.prank(SPONSOR);pool.fund{value:budget}(id);vm.prank(SPONSOR);campaigns.setActive(id,true);
    }
    function _review(bytes32 app,bytes32 kind,address publisher,bytes32 id,bytes32 hash,bytes32 camp,address user,bytes32 fp) internal {
        OriginalWorkAdmission420.Review memory v=OriginalWorkAdmission420.Review(app,kind,id,keccak256(abi.encode("verified subject",user)),publisher,user,hash,camp,uint64(block.timestamp-1 days),NOW-8 days,uint64(block.timestamp+120));
        uint256 n=app==OriginalWorkIds420.SB?(kind==OriginalWorkIds420.SB_CAROUSEL?3:2):1;
        bytes32[] memory keys=new bytes32[](n);keys[0]=fp;for(uint256 i=1;i<n;i++)keys[i]=keccak256(abi.encode("root or component",id,i));
        for(uint256 i=0;i<n;i++)for(uint256 j=i+1;j<n;j++)if(keys[j]<keys[i]){(keys[i],keys[j])=(keys[j],keys[i]);}
        vm.prank(REVIEWER);gate.recordReview(v,keys);
    }
    function _ss(bytes32 id,bytes32 fp,bytes32 camp,address user) internal {
        _review(OriginalWorkIds420.SS,OriginalWorkIds420.POST,address(ss),id,keccak256(abi.encode(id)),camp,user,fp);
    }
    function _submit(bytes32 id) internal returns(bytes32 contribution,bytes32 reward){vm.prank(REVIEWER);return adapter.submit(id);}

    function _sb(bytes32 id,bytes32 fp,bytes32 camp,bytes32 kind,address user) internal {
        _review(OriginalWorkIds420.SB,kind,address(adapter),id,keccak256(abi.encode(id)),camp,user,fp);
    }
    function _photo(bytes32 id,bytes32 fp,address user) internal{_sb(id,fp,campaign,OriginalWorkIds420.SB_PHOTO,user);}
    function testSB10FundedThreeClassesAndExactClaims() public {
        bytes32[3] memory kinds=[OriginalWorkIds420.SB_PHOTO,OriginalWorkIds420.SB_CAROUSEL,OriginalWorkIds420.SB_REEL];
        bytes32[3] memory plans=[campaign,carousel,reel];
        uint256[3] memory rates=[uint256(0.001 ether),0.002 ether,0.0025 ether];
        uint256 initial=USER.balance;
        for(uint256 i;i<3;i++){
            bytes32 id=keccak256(abi.encode("source",i));_sb(id,keccak256(abi.encode("fingerprint",i)),plans[i],kinds[i],USER);
            (bytes32 contribution,bytes32 reward)=_submit(id);
            ContributionRegistry420.Contribution memory v=registry.contribution(contribution);
            require(v.appId==OriginalWorkIds420.SB&&v.contributionType==kinds[i]&&v.beneficiary==USER);
            require(distributor.reward(reward).amount==rates[i]&&pool.reserved(plans[i])==rates[i]&&pool.available(plans[i])==0.05 ether-rates[i]);
            vm.expectRevert();distributor.claim(reward,USER2);
            vm.expectRevert();distributor.claim(reward,USER);
            vm.prank(USER);distributor.claim(reward,USER);
            require(pool.reserved(plans[i])==0&&pool.funded(plans[i])==0.05 ether-rates[i]&&distributor.accruedByCampaign(plans[i])==rates[i]);
            vm.expectRevert();vm.prank(USER);distributor.claim(reward,USER);
        }
        require(USER.balance-initial==0.0055 ether);
    }
    function testSB10UnknownAndDirectLegacyBypassRejected() public {
        bytes32 unsupported=keccak256("unsupported");
        vm.expectRevert();vm.prank(address(adapter));registry.publish(OriginalWorkIds420.SB,unsupported,USER,keccak256("x"),keccak256("y"));
        vm.expectRevert();vm.prank(address(adapter));registry.publishOriginal(OriginalWorkIds420.SB,unsupported,USER,keccak256("x"),keccak256("y"));
        vm.expectRevert();vm.prank(SPONSOR);campaigns.createCampaign(OriginalWorkIds420.SB,unsupported,address(gate),address(0),1,1,1,NOW,NOW+7 days);
        vm.expectRevert();vm.prank(SPONSOR);campaigns.createOriginalCampaign(OriginalWorkIds420.SB,unsupported,address(gate),1,1,1,NOW,NOW+7 days);
        vm.expectRevert();adapter.submit(keccak256("never reviewed"));
        bytes32 id=keccak256("auth");_photo(id,keccak256("auth fp"),USER);
        vm.expectRevert();adapter.submit(id);
        (bytes32 con,)=_submit(id);
        vm.expectRevert();distributor.accrue(carousel,con);
        vm.expectRevert();_submit(id);
    }
    function testSB10GlobalFingerprintAcrossActualApplications() public {
        bytes32 fp=keccak256("common original image");bytes32 id=keccak256("sb");
        _photo(id,fp,USER);_submit(id);
        vm.expectRevert();_ss(keccak256("ss"),fp,ssCampaign,USER2);
        vm.expectRevert();_sb(keccak256("carousel"),fp,carousel,OriginalWorkIds420.SB_CAROUSEL,USER2);
        bytes32 bgid=keccak256("bg");IBongGogglesSocialObjectsForRewards420.SocialObject memory obj;
        obj.objectId=bgid;obj.objectType=BongGogglesTypes420.SocialObjectType.STATUS;obj.author=USER2;obj.status=BongGogglesTypes420.SocialObjectStatus.ACTIVE;obj.exists=true;obj.version=1;obj.contentHash=keccak256("content");social.setObject(bgid,obj);
        BongGogglesContributionVerifier420.VerifiedContribution memory v=bg.verifier().verifySocialObject(bgid);
        vm.expectRevert();_review(OriginalWorkIds420.BG,v.contributionType,address(bg),v.sourceKey,v.evidenceHash,bgCampaign,USER2,fp);
        _review(OriginalWorkIds420.BG,v.contributionType,address(bg),v.sourceKey,v.evidenceHash,bgCampaign,USER2,keccak256("different BG"));vm.prank(REVIEWER);bytes32 bgCon=bg.submitOriginalSocialObject(bgid);require(distributor.contributionConsumed(bgCampaign,bgCon));
        bytes32 source=keccak256("town");bytes32 evidence=keccak256("town evidence");tv.set(OriginalWorkIds420.TOWN_POST,source,USER2,evidence);
        bytes32 nonce=keccak256(abi.encode("420/TOWN/REWARD_SOURCE/V1",OriginalWorkIds420.TOWN_POST,source));
        bytes32 hash=keccak256(abi.encode("420/TOWN/REWARD_EVIDENCE/V1",block.chainid,OriginalWorkIds420.TOWN_POST,source,USER2,evidence));
        vm.expectRevert();_review(OriginalWorkIds420.TOWN,OriginalWorkIds420.TOWN_POST,address(town),nonce,hash,townCampaign,USER2,fp);
        _review(OriginalWorkIds420.TOWN,OriginalWorkIds420.TOWN_POST,address(town),nonce,hash,townCampaign,USER2,keccak256("different Town"));
        vm.prank(REVIEWER);bytes32 townCon=town.publishContribution(OriginalWorkIds420.TOWN_POST,source,USER2,evidence);require(distributor.contributionConsumed(townCampaign,townCon));
        bytes32 ssID=keccak256("ss independent");bytes32 ssFP=keccak256("ss independent fp");_ss(ssID,ssFP,ssCampaign,USER);
        vm.prank(REVIEWER);ss.submit(ssID);
        vm.expectRevert();_photo(keccak256("reposted SS"),ssFP,USER2);
    }
    function testSB10RevocationMaturityFrequencyAndRollback() public {
        bytes32 id=keccak256("revoked");bytes32 fp=keccak256("revoked fp");
        _photo(id,fp,USER);vm.prank(USER);gate.setConsent(OriginalWorkIds420.SB,false);vm.prank(USER);gate.setConsent(OriginalWorkIds420.SB,true);
        vm.expectRevert();_submit(id);require(!gate.spentFingerprint(fp)&&!gate.spentSource(gate.key(OriginalWorkIds420.SB,id)));
        for(uint256 i;i<3;i++){bytes32 k=keccak256(abi.encode("day",i));_photo(k,keccak256(abi.encode("day fp",i)),USER);_submit(k);}
        _photo(id,fp,USER);vm.expectRevert();_submit(id);require(!gate.spentFingerprint(fp));
        vm.warp(NOW+1 days);_photo(id,fp,USER);_submit(id);require(gate.spentFingerprint(fp));
        bytes32 expired=keccak256("expired");_photo(expired,keccak256("expired fp"),USER2);vm.warp(block.timestamp+120);vm.expectRevert();_submit(expired);
        vm.expectRevert();_photo(keccak256("historic reuse"),keccak256("historic"),USER2);
    }
    function testSB10FundingApprovalAndExactBudget() public {
        bytes32 id=_create(OriginalWorkIds420.SB,OriginalWorkIds420.SB_PHOTO,0.001 ether);
        vm.expectRevert();vm.prank(SPONSOR);campaigns.setActive(id,true);
        vm.expectRevert();vm.prank(USER);pool.fund{value:0.001 ether}(id);
        vm.expectRevert();vm.prank(SPONSOR);pool.fund{value:0.0005 ether}(id);
        vm.expectRevert();vm.prank(SPONSOR);pool.fund{value:0.002 ether}(id);
        vm.prank(SPONSOR);pool.fund{value:0.001 ether}(id);vm.prank(SPONSOR);campaigns.setActive(id,true);
        bytes32 src=keccak256("single");_sb(src,keccak256("single fp"),id,OriginalWorkIds420.SB_PHOTO,USER);_submit(src);
        bytes32 next=keccak256("second");bytes32 fp=keccak256("second fp");_sb(next,fp,id,OriginalWorkIds420.SB_PHOTO,USER2);
        vm.expectRevert();_submit(next);require(!gate.spentFingerprint(fp)&&pool.available(id)==0);
    }
    function testSB10ClaimsSurvivePauseAndWithdrawal() public {
        bytes32 id=keccak256("earned");_photo(id,keccak256("earned fp"),USER);(,bytes32 reward)=_submit(id);
        gate.setPaused(true);vm.prank(USER);gate.setConsent(OriginalWorkIds420.SB,false);
        uint256 prior=USER.balance;vm.prank(USER);distributor.claim(reward,USER);require(USER.balance-prior==0.001 ether);
    }
    function testSB19ReentrantBeneficiaryCannotDrainReservedFunds() public {
        SB19ReentrantBeneficiary receiver=new SB19ReentrantBeneficiary(distributor);
        vm.prank(address(receiver));gate.setConsent(OriginalWorkIds420.SB,true);
        bytes32 id=keccak256("SB19 callback source");
        _photo(id,keccak256("SB19 callback fingerprint"),address(receiver));
        (,bytes32 reward)=_submit(id);
        receiver.claim(reward);
        require(!receiver.reentrySucceeded()&&address(receiver).balance==0.001 ether);
        require(pool.reserved(campaign)==0&&pool.funded(campaign)==0.049 ether);
        require(distributor.reward(reward).state==RewardDistributor420.RewardState.PAID);
    }
    function testSB19RejectedReviewAndDuplicateAccrualPreserveLiability() public {
        bytes32 id=keccak256("SB19 reviewed source");bytes32 fp=keccak256("SB19 fingerprint");
        vm.expectRevert();adapter.submit(id);
        _photo(id,fp,USER);vm.expectRevert();vm.prank(USER2);adapter.submit(id);
        require(!gate.spentFingerprint(fp)&&pool.reserved(campaign)==0);
        (bytes32 con,bytes32 reward)=_submit(id);
        vm.expectRevert();distributor.accrue(campaign,con);
        vm.expectRevert();vm.prank(USER2);distributor.claim(reward,USER2);
        require(pool.reserved(campaign)==0.001 ether&&pool.available(campaign)==0.049 ether);
        vm.prank(USER);distributor.claim(reward,USER);
        vm.expectRevert();vm.prank(USER);distributor.claim(reward,USER);
        require(pool.reserved(campaign)==0&&pool.funded(campaign)==0.049 ether);
    }
    function testFuzzSB10CrossCampaignReplay(bytes32 source,bytes32 fingerprint) public {
        if(source==0||fingerprint==0||fingerprint==keccak256("historic"))return;
        _photo(source,fingerprint,USER);(bytes32 con,bytes32 reward)=_submit(source);
        require(distributor.reward(reward).state==RewardDistributor420.RewardState.RESERVED);
        vm.expectRevert();distributor.accrue(ssCampaign,con);
        vm.expectRevert();_photo(keccak256(abi.encode(source)),fingerprint,USER2);
        require(pool.funded(campaign)==0.05 ether&&pool.reserved(campaign)==0.001 ether&&pool.available(campaign)==0.049 ether);
    }
    function testFuzzSB10InvalidBeneficiaryClaim(uint160 raw) public {
        address wrong=address(raw);if(wrong==USER)return;
        bytes32 id=keccak256("claim target");_photo(id,keccak256("claim fp"),USER);(,bytes32 reward)=_submit(id);
        vm.expectRevert();vm.prank(wrong);distributor.claim(reward,wrong);
        require(distributor.reward(reward).state==RewardDistributor420.RewardState.RESERVED&&pool.reserved(campaign)==0.001 ether);
    }

    function testSB10GovernedReplacementHistoryAndOldClaims() public {
        bytes32 oldSource=keccak256("old source");bytes32 oldFP=keccak256("old fingerprint");
        _photo(oldSource,oldFP,USER);(bytes32 oldContribution,bytes32 oldReward)=_submit(oldSource);
        OriginalWorkAdmission420 prior=gate;RewardDistributor420 priorDist=distributor;
        prior.setPaused(true);
        // Old new-publication authority must be revoked before the replacement
        // gate can be sealed. No migration of the old outstanding payout.
        bytes32[4] memory apps=[OriginalWorkIds420.SS,OriginalWorkIds420.BG,OriginalWorkIds420.TOWN,OriginalWorkIds420.SB];
        for(uint256 i;i<apps.length;i++){address p=prior.publisherForApp(apps[i]);caps.revokeGrant(keccak256(abi.encode(p,RewardIds420.ACTION_PUBLISH_CONTRIBUTION,auth.scopeForApp(apps[i]))));}
        registry=new ContributionRegistry420(address(auth));campaigns=new RewardCampaignRegistry420();pool=new RewardPool420(address(auth));
        distributor=new RewardDistributor420(address(registry),address(campaigns),address(pool),address(auth));pool.bindDistributor(address(distributor));
        gate=new OriginalWorkAdmission420(address(this),address(registry),address(distributor),[uint256(0.001 ether),0.002 ether,0.005 ether,0.0025 ether],[uint256(0.005 ether),0.05 ether,4.2 ether,0.1 ether]);
        bytes32 subject=keccak256(abi.encode("verified subject",USER));
        bytes32 second=keccak256(abi.encode("root or component",oldSource,uint256(1)));
        bytes32 digest=keccak256(abi.encode(bytes32(0),"fingerprint",oldFP));
        digest=keccak256(abi.encode(digest,"fingerprint",second));
        digest=keccak256(abi.encode(digest,"source",OriginalWorkIds420.SB,oldSource));
        digest=keccak256(abi.encode(digest,"usage",oldReward,subject,USER,uint64(block.timestamp),uint256(0.001 ether)));
        bytes32 manifest=keccak256("complete old history and usage manifest");
        gate.configureShutterBud([uint256(0.001 ether),0.002 ether,0.0025 ether],address(prior),manifest,digest);
        adapter=new ShutterBudRewardsAdapter420(address(new ShutterBudContributionVerifier420(address(gate))));
        ss=new SmokeSignalsRewardsAdapter420(address(new SmokeSignalsContributionVerifier420(address(gate))));
        bg=new BongGogglesRewardsAdapter420(address(new BongGogglesContributionVerifier420(address(social),address(new MockBGRewardDiscovery420()))),address(registry));
        town=new TownRewardsAdapter420(address(registry),address(tv));
        address[4] memory pubs=[address(ss),address(bg),address(town),address(adapter)];
        for(uint256 i;i<apps.length;i++){grant(pubs[i],RewardIds420.ACTION_PUBLISH_CONTRIBUTION,auth.scopeForApp(apps[i]));gate.setPublisher(apps[i],pubs[i]);vm.prank(USER);gate.setConsent(apps[i],true);}
        bytes32[] memory fp=new bytes32[](2);fp[0]=oldFP;fp[1]=second;gate.importHistory(fp);
        vm.expectRevert();gate.sealHistory(manifest);
        bytes32[] memory roots=new bytes32[](1);roots[0]=oldSource;gate.importHistoricalSources(OriginalWorkIds420.SB,roots);
        gate.importHistoricalUsage(oldReward,subject,USER,uint64(block.timestamp),0.001 ether);
        vm.expectRevert();gate.importHistoricalUsage(oldReward,subject,USER,uint64(block.timestamp),0.001 ether);
        prior.setPaused(false);vm.expectRevert();gate.sealHistory(manifest);prior.setPaused(true);
        gate.sealHistory(manifest);registry.bindOriginalWork(address(gate));
        campaign=_campaign(OriginalWorkIds420.SB,OriginalWorkIds420.SB_PHOTO,0.001 ether,0.05 ether);
        vm.expectRevert();_photo(oldSource,keccak256("edited old root"),USER);
        vm.expectRevert();_photo(keccak256("old copied"),oldFP,USER);
        for(uint256 i;i<2;i++){bytes32 id=keccak256(abi.encode("new",i));_photo(id,keccak256(abi.encode("new fp",i)),USER);_submit(id);}
        bytes32 blocked=keccak256("imported daily cap");_photo(blocked,keccak256("blocked fp"),USER);vm.expectRevert();_submit(blocked);
        uint256 before=USER.balance;vm.prank(USER);priorDist.claim(oldReward,USER);require(USER.balance-before==0.001 ether&&priorDist.reward(oldReward).state==RewardDistributor420.RewardState.PAID);
        require(priorDist.contributionConsumed(priorDist.reward(oldReward).campaignId,oldContribution));
    }
}
