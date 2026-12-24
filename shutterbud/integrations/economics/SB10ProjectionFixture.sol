// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "../../../contracts/src/shutterbud/ShutterBudRewardsAdapter420.sol";
import "../../../contracts/src/system/CapabilityRegistry420.sol";
import "../../../contracts/src/rewards/RewardIds420.sol";
contract SB10LocalLegacyPublisher {}
// Separate deployment factory keeps the disposable fixture below EIP-3860.
contract SB10GateFactory {
 function deploy(address governance,address registry,address distributor) external returns(OriginalWorkAdmission420){
  return new OriginalWorkAdmission420(governance,registry,distributor,[uint256(0.001 ether),0.002 ether,0.005 ether,0.0025 ether],[uint256(0.005 ether),0.05 ether,4.2 ether,0.1 ether]);
 }
}
/// Disposable Anvil-only fixture. No production deployment or authority.
contract SB10ProjectionFixture {
 CapabilityRegistry420 public caps;
 RewardAuthorization420 public auth;
 ContributionRegistry420 public registry;
 RewardCampaignRegistry420 public campaigns;
 RewardPool420 public pool;
 RewardDistributor420 public distributor;
 OriginalWorkAdmission420 public gate;
 ShutterBudRewardsAdapter420 public adapter;
 bytes32 public constant manifest=keccak256("SB10 isolated fixture history");
 bytes32 public campaign;
 bytes32 public reward;
 constructor(SB10GateFactory factory) payable {
  require(msg.value==0.05 ether);
  caps=new CapabilityRegistry420();caps.registerProtocolComponent(RewardIds420.COMPONENT_REWARDS,address(this));auth=new RewardAuthorization420(address(caps));
  registry=new ContributionRegistry420(address(auth));campaigns=new RewardCampaignRegistry420();pool=new RewardPool420(address(auth));
  distributor=new RewardDistributor420(address(registry),address(campaigns),address(pool),address(auth));
  grant(address(this),RewardIds420.ACTION_BIND_DISTRIBUTOR,auth.globalScope());pool.bindDistributor(address(distributor));
  grant(address(this),RewardIds420.ACTION_BIND_ORIGINAL_WORK,auth.globalScope());
  gate=factory.deploy(address(this),address(registry),address(distributor));
  gate.configureShutterBud([uint256(0.001 ether),0.002 ether,0.0025 ether],address(0),manifest,bytes32(0));
  adapter=new ShutterBudRewardsAdapter420(address(new ShutterBudContributionVerifier420(address(gate))));
  setup(OriginalWorkIds420.SB,address(adapter));setup(OriginalWorkIds420.SS,address(new SB10LocalLegacyPublisher()));setup(OriginalWorkIds420.BG,address(new SB10LocalLegacyPublisher()));setup(OriginalWorkIds420.TOWN,address(new SB10LocalLegacyPublisher()));
  grant(address(this),RewardIds420.ACTION_REVIEW_ORIGINAL_WORK,auth.scopeForApp(OriginalWorkIds420.SB));
  grant(msg.sender,RewardIds420.ACTION_REVIEW_ORIGINAL_WORK,auth.scopeForApp(OriginalWorkIds420.SB));
  gate.sealHistory(manifest);registry.bindOriginalWork(address(gate));
  campaign=campaigns.createOriginalCampaign(OriginalWorkIds420.SB,OriginalWorkIds420.SB_PHOTO,address(gate),0.001 ether,0.05 ether,0.05 ether,uint64(block.timestamp-3 days),uint64(block.timestamp+5 days));
  gate.approveCampaign(campaign,0.001 ether);pool.fund{value:0.05 ether}(campaign);campaigns.setActive(campaign,true);
 }
 function grant(address who,bytes32 action,bytes32 scope) internal {caps.createGrant(keccak256(abi.encode(who,action,scope)),who,RewardIds420.COMPONENT_REWARDS,action,scope,0,0,0,0,0);}
 function setup(bytes32 app,address publisher) internal {grant(publisher,RewardIds420.ACTION_PUBLISH_CONTRIBUTION,auth.scopeForApp(app));gate.setPublisher(app,publisher);}
 function submit(bytes32 source,bytes32 evidence,uint64 published,address beneficiary) external {
  OriginalWorkAdmission420.Review memory v=OriginalWorkAdmission420.Review(OriginalWorkIds420.SB,OriginalWorkIds420.SB_PHOTO,source,keccak256("fixture verified identity"),address(adapter),beneficiary,evidence,campaign,published,uint64(block.timestamp-8 days),uint64(block.timestamp+120));
  bytes32[] memory keys=new bytes32[](2);keys[0]=keccak256(abi.encode("fixture common fingerprint",source));keys[1]=keccak256(abi.encode("fixture root",source));if(keys[0]>keys[1]){(keys[0],keys[1])=(keys[1],keys[0]);}gate.recordReview(v,keys);
  (,reward)=adapter.submit(source);
 }
 
 receive() external payable {}
}
