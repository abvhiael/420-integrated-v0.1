// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "../../../contracts/src/system/CapabilityRegistry420.sol";
import "../../../contracts/src/attention/AttentionRewardRegistry420.sol";
import "../../../contracts/src/shutterbud/ShutterBudAttentionVerifier420.sol";
contract SB11ProjectionFixture {
 AttentionAuthorization420 public auth; AttentionConsentRegistry420 public consent;
 AttentionTreasury public treasury; CannaseurCampaignRegistry public campaigns;
 AttentionProofRegistry420 public proofs; AttentionRewardRegistry420 public rewards;
 ShutterBudAttentionVerifier420 public gate;
 address public immutable operator; bytes32 public immutable campaign; bytes32 public immutable policy;
 bytes32 public constant manifest=keccak256("fresh SB11 local fixture history");
 constructor(bytes32 metadata,bytes32 policy_,address operator_) payable {
  require(msg.value==0.001 ether&&operator_!=address(0));operator=operator_;policy=policy_;
  auth=new AttentionAuthorization420(address(new CapabilityRegistry420()));
  consent=new AttentionConsentRegistry420(address(auth));treasury=new AttentionTreasury(address(this));campaigns=new CannaseurCampaignRegistry(address(this));
  campaigns.bindAttentionTreasury(address(treasury));treasury.bindCampaignRegistry(address(campaigns));proofs=new AttentionProofRegistry420(address(campaigns),address(consent));rewards=new AttentionRewardRegistry420(address(campaigns),address(proofs),address(treasury),address(auth));treasury.bindRewardRegistry(address(rewards));
  gate=new ShutterBudAttentionVerifier420(address(this),address(proofs),0.0001 ether,0.001 ether,4.2 ether);
  gate.setOperator(operator_,true);proofs.setManagedVerifier(address(gate),true);proofs.setAdmissionOperator(operator_,true);
  proofs.beginSharedMigration();proofs.sealShared(manifest,bytes32(0));gate.setPaused(false);
  campaign=campaigns.createCampaign(metadata,policy_,address(gate),msg.value,0.0001 ether,0.001 ether,uint64(block.timestamp-1 days),uint64(block.timestamp+7 days));
  gate.approve(campaign);treasury.fundCampaign{value:msg.value}(campaign);campaigns.activate(campaign);
 }
 function cancel() external {require(msg.sender==operator);campaigns.pause(campaign);campaigns.cancel(campaign);}
 function refund() external {require(msg.sender==operator);treasury.claimUnused(campaign);}
 receive() external payable {}
}
