// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "../src/smoke-signals/SmokeSignalsRewardsAdapter420.sol";
import "../src/system/CapabilityRegistry420.sol";
import "../src/rewards/RewardIds420.sol";
import "../src/bonggoggles/BongGogglesRewardsAdapter420.sol";
import "../src/town/TownRewardsAdapter420.sol";
import "./BongGogglesRewardsIntegration420.t.sol";
import "./RewardsCrossDappHardening420.t.sol";
interface VmSS10 {function warp(uint256) external;function deal(address,uint256) external;function prank(address) external;function expectRevert() external;}
contract SmokeSignalsCreatorRewards420Test {
    VmSS10 constant vm=VmSS10(address(uint160(uint256(keccak256("hevm cheat code")))));
    CapabilityRegistry420 caps;RewardAuthorization420 auth;ContributionRegistry420 registry;RewardCampaignRegistry420 campaigns;
    RewardPool420 pool;RewardDistributor420 distributor;OriginalWorkAdmission420 gate;SmokeSignalsRewardsAdapter420 adapter;
    BongGogglesRewardsAdapter420 bg;MockBGRewardSocialObjects420 social;TownRewardsAdapter420 town;BoundTownVerifier420 tv;
    address constant USER=address(0x1234);address constant USER2=address(0x1235);address constant SPONSOR=address(0x1236);
    address constant REVIEWER=address(0x1237);uint64 constant NOW=2000000;
    bytes32 campaign;bytes32 bgCampaign;bytes32 townCampaign;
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
        adapter=new SmokeSignalsRewardsAdapter420(address(new SmokeSignalsContributionVerifier420(address(gate))));
        social=new MockBGRewardSocialObjects420();bg=new BongGogglesRewardsAdapter420(address(new BongGogglesContributionVerifier420(address(social),address(new MockBGRewardDiscovery420()))),address(registry));
        tv=new BoundTownVerifier420();town=new TownRewardsAdapter420(address(registry),address(tv));
        _setupApp(OriginalWorkIds420.SS,address(adapter));_setupApp(OriginalWorkIds420.BG,address(bg));_setupApp(OriginalWorkIds420.TOWN,address(town));
        bytes32[] memory history=new bytes32[](1);history[0]=keccak256("historic");gate.importHistory(history);
        history[0]=keccak256("historical-source");gate.importHistoricalSources(OriginalWorkIds420.SS,history);
        gate.sealHistory(keccak256("independently reconciled local fixture history"));registry.bindOriginalWork(address(gate));
        campaign=_campaign(OriginalWorkIds420.SS,OriginalWorkIds420.POST,0.001 ether,0.05 ether);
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
        bytes32[] memory keys=new bytes32[](1);keys[0]=fp;vm.prank(REVIEWER);gate.recordReview(v,keys);
    }
    function _ss(bytes32 id,bytes32 fp,bytes32 camp,address user) internal {
        _review(OriginalWorkIds420.SS,OriginalWorkIds420.POST,address(adapter),id,keccak256(abi.encode(id)),camp,user,fp);
    }
    function _submit(bytes32 id) internal returns(bytes32 contribution,bytes32 reward){vm.prank(REVIEWER);return adapter.submit(id);}
    function testCanonicalLifecycleAndClaimAfterPause() public {
        bytes32 id=keccak256("post");_ss(id,keccak256("work"),campaign,USER);(bytes32 contribution,bytes32 reward)=_submit(id);
        require(registry.contribution(contribution).beneficiary==USER);
        require(pool.reserved(campaign)==0.001 ether&&distributor.accruedByCampaign(campaign)==0.001 ether);
        vm.expectRevert();distributor.claim(reward,USER2);
        vm.expectRevert();distributor.claim(reward,USER);
        vm.prank(SPONSOR);campaigns.setActive(campaign,false);gate.setPaused(true);
        vm.prank(USER);gate.setConsent(OriginalWorkIds420.SS,false);
        uint256 beforeBalance=USER.balance;vm.prank(USER);distributor.claim(reward,USER);
        require(USER.balance-beforeBalance==0.001 ether&&pool.reserved(campaign)==0&&pool.funded(campaign)==0.049 ether);
        vm.expectRevert();vm.prank(USER);distributor.claim(reward,USER);
    }
    function testSponsorFullFundingAndActivation() public {
        bytes32 id=_create(OriginalWorkIds420.SS,OriginalWorkIds420.POST,0.001 ether);
        vm.expectRevert();vm.prank(SPONSOR);campaigns.setActive(id,true);
        vm.expectRevert();vm.prank(USER);pool.fund{value:0.001 ether}(id);
        vm.expectRevert();vm.prank(SPONSOR);pool.fund{value:0.0005 ether}(id);
        vm.prank(SPONSOR);pool.fund{value:0.001 ether}(id);
        vm.expectRevert();vm.prank(USER);campaigns.setActive(id,true);
        vm.prank(SPONSOR);campaigns.setActive(id,true);
        vm.expectRevert();vm.prank(SPONSOR);pool.fund{value:0.001 ether}(id);
        bytes32 one=keccak256("one");_ss(one,keccak256("fp1"),id,USER);_submit(one);
        bytes32 two=keccak256("two");_ss(two,keccak256("fp2"),id,USER2);
        vm.expectRevert();_submit(two);require(!gate.spentFingerprint(keccak256("fp2")));
    }
    function testBypassDuplicateCrossCampaignAndExpired() public {
        bytes32 id=keccak256("root");bytes32 fp=keccak256("same work");_ss(id,fp,campaign,USER);
        vm.expectRevert();adapter.submit(id);
        (bytes32 contribution,)=_submit(id);
        vm.expectRevert();_submit(id);
        vm.expectRevert();_ss(keccak256("copy"),fp,campaign,USER2);
        vm.expectRevert();_ss(keccak256("old"),keccak256("historic"),campaign,USER);
        bytes32 other=_campaign(OriginalWorkIds420.SS,OriginalWorkIds420.POST,0.001 ether,0.05 ether);
        vm.expectRevert();distributor.accrue(other,contribution);
        vm.expectRevert();vm.prank(address(adapter));registry.publish(OriginalWorkIds420.SS,OriginalWorkIds420.POST,USER,fp,id);
        bytes32 late=keccak256("late");vm.warp(NOW+5 days-1);_ss(late,keccak256("late fp"),campaign,USER);vm.warp(NOW+5 days);
        vm.expectRevert();_submit(late);
    }
    function testHistoricalSourceRemainsSpentAfterEdit() public {
        bytes32 source=keccak256("historical-source");
        require(gate.spentSource(gate.key(OriginalWorkIds420.SS,source)));
        vm.expectRevert();_ss(source,keccak256("edited historic content"),campaign,USER);
        bytes32[] memory keys=new bytes32[](1);keys[0]=source;
        vm.expectRevert();gate.importHistoricalSources(OriginalWorkIds420.SS,keys);
    }
    function testFundingRequiresApprovalAndUnexpiredUnpausedCampaign() public {
        vm.prank(SPONSOR);bytes32 id=campaigns.createOriginalCampaign(OriginalWorkIds420.SS,OriginalWorkIds420.POST,address(gate),0.001 ether,0.001 ether,0.001 ether,NOW-2 days,NOW+5 days);
        require(!gate.canFund(id,SPONSOR,0.001 ether));
        vm.expectRevert();vm.prank(SPONSOR);pool.fund{value:0.001 ether}(id);
        gate.approveCampaign(id,0.001 ether);
        require(gate.canFund(id,SPONSOR,0.001 ether));
        gate.setPaused(true);vm.expectRevert();vm.prank(SPONSOR);pool.fund{value:0.001 ether}(id);
        gate.setPaused(false);vm.warp(NOW+5 days);
        require(!gate.canFund(id,SPONSOR,0.001 ether));
        vm.expectRevert();vm.prank(SPONSOR);pool.fund{value:0.001 ether}(id);
        require(pool.funded(id)==0);
    }
    function testConsentRevocationAndCooldown() public {
        bytes32 id=keccak256("revoked");_ss(id,keccak256("revoked fp"),campaign,USER);
        vm.prank(USER);gate.setConsent(OriginalWorkIds420.SS,false);vm.prank(USER);gate.setConsent(OriginalWorkIds420.SS,true);
        vm.expectRevert();_submit(id);require(!gate.spentFingerprint(keccak256("revoked fp")));
        for(uint256 i;i<3;i++){bytes32 k=keccak256(abi.encode(i));_ss(k,keccak256(abi.encode("fp",i)),campaign,USER);_submit(k);}
        bytes32 fourth=keccak256("fourth");_ss(fourth,keccak256("fourth fp"),campaign,USER);
        vm.expectRevert();_submit(fourth);require(!gate.spentFingerprint(keccak256("fourth fp")));
    }
    function testCrossAppActualAdapters() public {
        bytes32 fp=keccak256("globally same");bytes32 id=keccak256("ss");_ss(id,fp,campaign,USER);_submit(id);
        bytes32 bgid=keccak256("bg");IBongGogglesSocialObjectsForRewards420.SocialObject memory obj;
        obj.objectId=bgid;obj.objectType=BongGogglesTypes420.SocialObjectType.STATUS;obj.author=USER2;obj.status=BongGogglesTypes420.SocialObjectStatus.ACTIVE;obj.exists=true;obj.version=1;obj.contentHash=keccak256("content");social.setObject(bgid,obj);
        BongGogglesContributionVerifier420.VerifiedContribution memory v=bg.verifier().verifySocialObject(bgid);
        vm.expectRevert();_review(OriginalWorkIds420.BG,v.contributionType,address(bg),v.sourceKey,v.evidenceHash,bgCampaign,USER2,fp);
        vm.expectRevert();bg.submitSocialObject(bgid);
        _review(OriginalWorkIds420.BG,v.contributionType,address(bg),v.sourceKey,v.evidenceHash,bgCampaign,USER2,keccak256("different bg"));
        vm.prank(REVIEWER);bytes32 bgContribution=bg.submitOriginalSocialObject(bgid);require(distributor.contributionConsumed(bgCampaign,bgContribution));
        bytes32 source=keccak256("town");bytes32 evidence=keccak256("town evidence");
        tv.set(OriginalWorkIds420.TOWN_POST,source,USER2,evidence);
        bytes32 nonce=keccak256(abi.encode("420/TOWN/REWARD_SOURCE/V1",OriginalWorkIds420.TOWN_POST,source));
        bytes32 hash=keccak256(abi.encode("420/TOWN/REWARD_EVIDENCE/V1",block.chainid,OriginalWorkIds420.TOWN_POST,source,USER2,evidence));
        vm.expectRevert();_review(OriginalWorkIds420.TOWN,OriginalWorkIds420.TOWN_POST,address(town),nonce,hash,townCampaign,USER2,fp);
        _review(OriginalWorkIds420.TOWN,OriginalWorkIds420.TOWN_POST,address(town),nonce,hash,townCampaign,USER2,keccak256("unique town"));
        vm.prank(REVIEWER);bytes32 townContribution=town.publishContribution(OriginalWorkIds420.TOWN_POST,source,USER2,evidence);
        require(distributor.contributionConsumed(townCampaign,townContribution));
    }
}
