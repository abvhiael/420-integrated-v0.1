// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "./AttentionGenesis420.t.sol";
import "../src/shutterbud/ShutterBudAttentionVerifier420.sol";
import "../src/smoke-signals/SmokeSignalsAttentionVerifier420.sol";
interface ISB11Gate {
 function approve(bytes32) external;
 function setAppConsent(bool) external;
 function appConsent(address) external view returns(bool,uint64,uint64);
 function commit(bytes32,address,bytes32,uint64,bytes32,bytes32,bytes32,uint64,uint64) external returns(bytes32);
 function ready(bytes32,address) external view returns(bool);
}
contract ShutterBudAttention420Test is AttentionGenesis420Test {
 ShutterBudAttentionVerifier420 sb;
 SmokeSignalsAttentionVerifier420 ss;
 uint64 constant NOW=2000000;
 bytes32 constant POLICY=keccak256("approved adult jurisdiction");
 bytes32 constant SUBJECT=keccak256("stable independently verified subject");
 address constant USER2=address(0xA11CF);
 bytes32 constant OTHER=keccak256("other verified subject");
 function _gates() internal {
  vm.warp(NOW);
  sb=new ShutterBudAttentionVerifier420(address(this),address(proofs),0.01 ether,0.1 ether,420 ether);
  ss=new SmokeSignalsAttentionVerifier420(address(this),address(proofs),0.01 ether,0.1 ether,420 ether);
  sb.setOperator(VERIFIER,true);ss.setOperator(VERIFIER,true);
  proofs.setManagedVerifier(address(sb),true);proofs.setManagedVerifier(address(ss),true);
  proofs.setAdmissionOperator(address(this),true);
 }
 function _opt(address user) internal {
  vm.prank(user);sb.setAppConsent(true);vm.prank(user);ss.setAppConsent(true);
  vm.prank(user);consent.setGlobal(user,true,POLICY);
 }
 function _shared() internal {
  _gates();proofs.beginSharedMigration();proofs.sealShared(keccak256("complete fresh local history"),bytes32(0));sb.setPaused(false);_opt(USER);_opt(USER2);
 }
 function _draft(address gate,uint256 budget) internal returns(bytes32 id){
  vm.prank(SPONSOR);id=campaigns.createCampaign(keccak256("reviewed creative"),POLICY,gate,budget,0.01 ether,budget<0.1 ether?budget:0.1 ether,NOW-1 days,NOW+7 days);
 }
 function _admit(bytes32 id,address user,bytes32 subject) internal {
  proofs.setEligibility(id,user,subject,true);vm.prank(user);consent.setCampaign(user,id,true,POLICY);
 }
 function _campaign(address gate,uint256 budget) internal returns(bytes32 id){
  id=_draft(gate,budget);ISB11Gate(gate).approve(id);
  vm.prank(SPONSOR);treasury.fundCampaign{value:budget}(id);vm.prank(SPONSOR);campaigns.activate(id);
  _admit(id,USER,SUBJECT);
 }
 function _commit(address gate,bytes32 id,address user,bytes32 subject,bytes32 engagement,uint64 at,bytes4 expected) internal returns(bytes32){
  (,uint64 ar,)=ISB11Gate(gate).appConsent(user);
  AttentionConsentRegistry420.Consent memory g=consent.globalConsent(user);
  (,bytes32 ck,)=consent.effectiveConsent(user,id);
  if(expected!=bytes4(0))vm.expectRevert(expected);
  vm.prank(VERIFIER);return ISB11Gate(gate).commit(id,user,subject,at,engagement,keccak256(abi.encode("review",engagement)),ck,ar,g.revision);
 }
 function _submit(address gate,bytes32 id,address user,bytes32 subject,bytes32 engagement) internal returns(bytes32){
  return _commit(gate,id,user,subject,engagement,uint64(block.timestamp),bytes4(0));
 }
 function testSB11FullLifecycleAndExactRefund() public {
  _shared();bytes32 id=_draft(address(sb),0.1 ether);
  vm.expectRevert(CannaseurCampaignRegistry.InsufficientFunding.selector);vm.prank(SPONSOR);campaigns.activate(id);
  vm.prank(SPONSOR);treasury.fundCampaign{value:0.1 ether}(id);
  vm.expectRevert(CannaseurCampaignRegistry.InvalidState.selector);vm.prank(SPONSOR);campaigns.activate(id);
  sb.approve(id);vm.prank(SPONSOR);campaigns.activate(id);
  vm.expectRevert(AttentionProofRegistry420.SharedAdmissionDenied.selector);vm.prank(SPONSOR);proofs.setEligibility(id,USER,SUBJECT,true);
  _admit(id,USER,SUBJECT);vm.warp(NOW+1);
  bytes32 proof=_submit(address(sb),id,USER,SUBJECT,keccak256("view"));
  bytes32 reward=rewards.accrue(proof);require(proofs.proof(proof).attentionUnits==1&&treasury.campaignFunds(id).reserved==0.01 ether);
  vm.prank(SPONSOR);campaigns.pause(id);vm.prank(SPONSOR);campaigns.cancel(id);
  vm.expectRevert(AttentionTreasury.InvalidInput.selector);vm.prank(SPONSOR);treasury.claimUnused(id);
  vm.expectRevert(AttentionRewardRegistry420.InvalidState.selector);vm.prank(USER2);rewards.claim(reward,USER2);
  uint256 before=USER.balance;vm.prank(USER);rewards.claim(reward,USER);require(USER.balance-before==0.01 ether);
  vm.expectRevert(AttentionRewardRegistry420.InvalidState.selector);vm.prank(USER);rewards.claim(reward,USER);
  vm.prank(SPONSOR);treasury.claimUnused(id);
  AttentionTreasury.CampaignFunds memory f=treasury.campaignFunds(id);
  require(f.closed&&f.reserved==0&&f.paid==0.01 ether&&f.refunded==0.09 ether&&treasury.totalCampaignLiability()==0);
  vm.expectRevert(AttentionTreasury.InvalidInput.selector);vm.prank(SPONSOR);treasury.claimUnused(id);
 }
 function testSB11CrossPlacementReplayAndRollingCaps() public {
  _shared();bytes32 a=_campaign(address(ss),0.1 ether);bytes32 b=_campaign(address(sb),0.1 ether);
  bytes32 c=_campaign(address(ss),0.1 ether);bytes32 d=_campaign(address(sb),0.1 ether);
  vm.warp(NOW+1);
  bytes32 e=keccak256("one common observation");_submit(address(ss),a,USER,SUBJECT,e);
  _commit(address(sb),b,USER,SUBJECT,e,uint64(block.timestamp),AttentionProofRegistry420.Replay.selector);
  _submit(address(sb),b,USER,SUBJECT,keccak256("two"));
  _submit(address(ss),c,USER,SUBJECT,keccak256("three"));
  require(!sb.ready(d,USER));
  _commit(address(sb),d,USER,SUBJECT,keccak256("four"),uint64(block.timestamp),ShutterBudAttentionVerifier420.Denied.selector);
  // A different wallet for the same verified subject on another campaign
  // cannot reset the aggregate shared subject limit.
  bytes32 rotate=_draft(address(sb),0.1 ether);sb.approve(rotate);vm.prank(SPONSOR);treasury.fundCampaign{value:0.1 ether}(rotate);vm.prank(SPONSOR);campaigns.activate(rotate);
  _admit(rotate,USER2,SUBJECT);vm.warp(NOW+2);
  _commit(address(sb),rotate,USER2,SUBJECT,keccak256("wallet relink"),uint64(block.timestamp),ShutterBudAttentionVerifier420.Denied.selector);
  vm.warp(NOW+1 days+2);require(sb.ready(d,USER));_submit(address(sb),d,USER,SUBJECT,keccak256("four"));
 }
 function testSB11IndependentConsentAndExpiry() public {
  _shared();bytes32 id=_campaign(address(sb),0.1 ether);vm.warp(NOW+1);
  vm.prank(USER);sb.setAppConsent(false);
  _commit(address(sb),id,USER,SUBJECT,keccak256("app off"),uint64(block.timestamp),ShutterBudAttentionVerifier420.Denied.selector);
  vm.prank(USER);sb.setAppConsent(true);vm.warp(NOW+2);
  vm.prank(USER);consent.setGlobal(USER,false,POLICY);
  _commit(address(sb),id,USER,SUBJECT,keccak256("global off"),uint64(block.timestamp),ShutterBudAttentionVerifier420.Denied.selector);
  vm.prank(USER);consent.setGlobal(USER,true,POLICY);
  _commit(address(sb),id,USER,SUBJECT,keccak256("old observation"),NOW+1,ShutterBudAttentionVerifier420.Denied.selector);
  vm.warp(NOW+3);vm.prank(USER);consent.setCampaign(USER,id,false,POLICY);
  _commit(address(sb),id,USER,SUBJECT,keccak256("campaign off"),uint64(block.timestamp),ShutterBudAttentionVerifier420.Denied.selector);
  vm.prank(USER);consent.setCampaign(USER,id,true,POLICY);proofs.setEligibility(id,USER,SUBJECT,false);
  _commit(address(sb),id,USER,SUBJECT,keccak256("admission revoked"),uint64(block.timestamp),ShutterBudAttentionVerifier420.Denied.selector);
  proofs.setEligibility(id,USER,SUBJECT,true);vm.warp(NOW+4);
  sb.setExcluded(id,USER,true);_commit(address(sb),id,USER,SUBJECT,keccak256("related party"),uint64(block.timestamp),ShutterBudAttentionVerifier420.Denied.selector);
  sb.setExcluded(id,USER,false);vm.warp(NOW+7 days);
  _commit(address(sb),id,USER,SUBJECT,keccak256("expired"),uint64(block.timestamp),AttentionProofRegistry420.CampaignNotAcceptingProofs.selector);
  vm.prank(SPONSOR);campaigns.close(id);vm.prank(SPONSOR);treasury.claimUnused(id);
 }
 function testSB11ExhaustedReservationRollsBackSharedMarkers() public {
  _shared();bytes32 id=_campaign(address(sb),0.01 ether);_admit(id,USER2,OTHER);vm.warp(NOW+1);
  _submit(address(sb),id,USER,SUBJECT,keccak256("funded"));
  require(!sb.ready(id,USER2));
  bytes32 e=keccak256("insufficient");
  _commit(address(sb),id,USER2,OTHER,e,uint64(block.timestamp),AttentionTreasury.InsufficientCampaignFunds.selector);
  require(!proofs.nullifierUsed(e)&&!proofs.sharedEngagementUsed(e)&&!sb.usedEngagement(e)&&proofs.sharedAvailable(id,OTHER,USER2));
  require(treasury.campaignFunds(id).reserved==0.01 ether);
 }
 function testSB11HistorySealAndLegacyBypassDenied() public {
  _gates();proofs.beginSharedMigration();
  bytes32 historic=keccak256("historic global nullifier");
  bytes32 record=keccak256("historic reward");
  bytes32 oldCampaign=keccak256("old campaign");
  bytes32[] memory keys=new bytes32[](1);keys[0]=historic;proofs.importSpent(keys);
  bytes32 digest=keccak256(abi.encode(bytes32(0),"spent",historic));
  proofs.importUsage(record,oldCampaign,SUBJECT,USER,NOW);
  digest=keccak256(abi.encode(digest,"usage",record,oldCampaign,SUBJECT,USER,NOW));
  vm.expectRevert(AttentionProofRegistry420.SharedAdmissionDenied.selector);proofs.sealShared(keccak256("history"),bytes32(0));
  proofs.sealShared(keccak256("history"),digest);sb.setPaused(false);_opt(USER);
  bytes32 id=_campaign(address(sb),0.1 ether);vm.warp(NOW+1);
  _commit(address(sb),id,USER,SUBJECT,historic,uint64(block.timestamp),AttentionProofRegistry420.Replay.selector);
  // Sponsor-selected legacy EOA verifier cannot activate in shared mode.
  bytes32 legacy=_draft(VERIFIER,0.1 ether);vm.prank(SPONSOR);treasury.fundCampaign{value:0.1 ether}(legacy);
  vm.expectRevert(CannaseurCampaignRegistry.InvalidState.selector);vm.prank(SPONSOR);campaigns.activate(legacy);
  vm.expectRevert(AttentionProofRegistry420.SharedAdmissionDenied.selector);proofs.importSpent(keys);
  _submit(address(sb),id,USER,SUBJECT,keccak256("fresh"));
 }
 function testSB19OperatorSponsorAndFabricatedSubjectDenied() public {
  _shared();bytes32 id=_campaign(address(sb),0.1 ether);vm.warp(NOW+1);
  (,uint64 ar,)=sb.appConsent(USER);AttentionConsentRegistry420.Consent memory g=consent.globalConsent(USER);(,bytes32 ck,)=consent.effectiveConsent(USER,id);
  bytes32 engagement=keccak256("untrusted");bytes32 evidence=keccak256("review");
  vm.expectRevert(ShutterBudAttentionVerifier420.Denied.selector);vm.prank(USER);sb.commit(id,USER,SUBJECT,uint64(block.timestamp),engagement,evidence,ck,ar,g.revision);
  _commit(address(sb),id,USER,OTHER,engagement,uint64(block.timestamp),ShutterBudAttentionVerifier420.Denied.selector);
  _commit(address(sb),id,USER,SUBJECT,engagement,uint64(block.timestamp+1),ShutterBudAttentionVerifier420.Denied.selector);
  _opt(SPONSOR);_admit(id,SPONSOR,OTHER);vm.warp(NOW+2);
  require(!sb.allowed(id,SPONSOR));_commit(address(sb),id,SPONSOR,OTHER,engagement,uint64(block.timestamp),ShutterBudAttentionVerifier420.Denied.selector);
  require(!sb.usedEngagement(engagement)&&treasury.campaignFunds(id).reserved==0);
  _submit(address(sb),id,USER,SUBJECT,engagement);
 }
 function testFuzzSB19FutureObservationRejected(uint64 future) public {
  _shared();bytes32 id=_campaign(address(sb),0.1 ether);vm.warp(NOW+1);
  if(future<=block.timestamp)return;
  bytes32 e=keccak256(abi.encode(future));
  _commit(address(sb),id,USER,SUBJECT,e,future,ShutterBudAttentionVerifier420.Denied.selector);
  require(!sb.usedEngagement(e)&&treasury.campaignFunds(id).reserved==0);
 }
 function testFuzzSB11ReplayAndBeneficiary(bytes32 engagement) public {
  if(engagement==0)return;
  _shared();bytes32 a=_campaign(address(sb),0.1 ether);bytes32 b=_campaign(address(ss),0.1 ether);vm.warp(NOW+1);
  bytes32 p=_submit(address(sb),a,USER,SUBJECT,engagement);
  require(proofs.proof(p).account==USER);
  _commit(address(ss),b,USER,SUBJECT,engagement,uint64(block.timestamp),AttentionProofRegistry420.Replay.selector);
  require(treasury.campaignFunds(b).reserved==0);
 }
}
