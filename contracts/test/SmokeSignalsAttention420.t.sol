// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "./AttentionGenesis420.t.sol";
import "../src/smoke-signals/SmokeSignalsAttentionVerifier420.sol";
contract SmokeSignalsAttention420Test is AttentionGenesis420Test {
    SmokeSignalsAttentionVerifier420 gate;
    bytes32 constant POLICY=keccak256("approved adult audience");
    bytes32 constant SUBJECT=keccak256("opaque common subject");
    uint64 constant NOW=2000000;
    function _gate() internal {
        vm.warp(NOW);
        gate=new SmokeSignalsAttentionVerifier420(address(this),address(proofs),0.01 ether,0.1 ether,420 ether);
        gate.setOperator(VERIFIER,true);
        vm.prank(USER);gate.setAppConsent(true);
        vm.prank(USER);consent.setGlobal(USER,true,POLICY);
    }
    function _new() internal returns(bytes32 id){
        vm.prank(SPONSOR);id=campaigns.createCampaign(keccak256("creative"),POLICY,address(gate),0.1 ether,0.01 ether,0.1 ether,NOW-1 days,NOW+7 days);
        gate.approve(id);vm.prank(SPONSOR);treasury.fundCampaign{value:0.1 ether}(id);vm.prank(SPONSOR);campaigns.activate(id);
        vm.prank(SPONSOR);proofs.setEligibility(id,USER,SUBJECT,true);
        vm.prank(USER);consent.setCampaign(USER,id,true,POLICY);
    }
    function _submit(bytes32 id,bytes32 engagement,bool reject) internal returns(bytes32){
        (,bytes32 key,)=consent.effectiveConsent(USER,id);
        (,uint64 ar,)=gate.appConsent(USER);
        AttentionConsentRegistry420.Consent memory g=consent.globalConsent(USER);
        if(reject)vm.expectRevert(SmokeSignalsAttentionVerifier420.Denied.selector);
        vm.prank(VERIFIER);return gate.commit(id,USER,SUBJECT,uint64(block.timestamp),engagement,keccak256(abi.encode(engagement)),key,ar,g.revision);
    }
    function testSS11CanonicalReserveClaimAndRefund() public {
        _gate();bytes32 id=_new();vm.warp(NOW+1);bytes32 proof=_submit(id,keccak256("one"),false);
        bytes32 reward=rewards.accrue(proof);require(treasury.campaignFunds(id).reserved==0.01 ether);
        vm.prank(SPONSOR);campaigns.pause(id);vm.prank(SPONSOR);campaigns.cancel(id);
        vm.expectRevert(AttentionTreasury.InvalidInput.selector);vm.prank(SPONSOR);treasury.claimUnused(id);
        vm.prank(USER);rewards.claim(reward,USER);
        vm.prank(SPONSOR);treasury.claimUnused(id);
        AttentionTreasury.CampaignFunds memory f=treasury.campaignFunds(id);require(f.paid==0.01 ether&&f.refunded==0.09 ether&&f.reserved==0);
    }
    function testSS11ReplayAcrossCampaignsAndFrequency() public {
        _gate();bytes32 a=_new();bytes32 b=_new();bytes32 c=_new();bytes32 d=_new();vm.warp(NOW+1);
        bytes32 e=keccak256("one");_submit(a,e,false);
        _submit(b,e,true);
        _submit(a,keccak256("second"),true);
        _submit(b,keccak256("two"),false);_submit(c,keccak256("three"),false);
        _submit(d,keccak256("four"),true);
        vm.warp(NOW+1 days+2);_submit(d,keccak256("four"),false);
    }
    function testSS11GlobalRevocationOverridesCampaignAndExclusion() public {
        _gate();bytes32 id=_new();vm.warp(NOW+1);
        vm.prank(USER);consent.setGlobal(USER,false,POLICY);
        _submit(id,keccak256("one"),true);
        vm.prank(USER);consent.setGlobal(USER,true,POLICY);gate.setExcluded(id,USER,true);
        _submit(id,keccak256("one"),true);
        gate.setExcluded(id,USER,false);vm.prank(USER);gate.setAppConsent(false);
        _submit(id,keccak256("one"),true);
    }
    function testSS17RelayAndBeneficiarySubstitution() public {
        _gate();bytes32 id=_new();vm.warp(NOW+1);
        (,bytes32 key,)=consent.effectiveConsent(USER,id);
        (,uint64 ar,)=gate.appConsent(USER);
        AttentionConsentRegistry420.Consent memory g=consent.globalConsent(USER);
        bytes32 engagement=keccak256("ss17 engagement");
        bytes32 evidence=keccak256("ss17 evidence");
        vm.expectRevert(SmokeSignalsAttentionVerifier420.Denied.selector);
        vm.prank(SPONSOR);gate.commit(id,USER,SUBJECT,uint64(block.timestamp),engagement,evidence,key,ar,g.revision);
        vm.expectRevert(SmokeSignalsAttentionVerifier420.Denied.selector);
        vm.prank(VERIFIER);gate.commit(id,USER,keccak256("substituted subject"),uint64(block.timestamp),engagement,evidence,key,ar,g.revision);
        vm.expectRevert(SmokeSignalsAttentionVerifier420.Denied.selector);
        vm.prank(VERIFIER);gate.commit(id,SPONSOR,SUBJECT,uint64(block.timestamp),engagement,evidence,key,ar,g.revision);
        require(!gate.usedEngagement(engagement));
        require(treasury.campaignFunds(id).reserved==0);
        bytes32 proof=_submit(id,engagement,false);
        require(proofs.proof(proof).account==USER);
        require(treasury.campaignFunds(id).reserved==0.01 ether);
        require(gate.usedEngagement(engagement));
    }
}
