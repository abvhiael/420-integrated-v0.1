// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;
import "./SmokeSignalsContributionVerifier420.sol";
contract SmokeSignalsRewardsAdapter420 {
    SmokeSignalsContributionVerifier420 public immutable verifier;
    ContributionRegistry420 public immutable contributions;
    RewardDistributor420 public immutable distributor;
    event OriginalRewardSubmitted(bytes32 indexed source,bytes32 indexed contribution,bytes32 indexed reward);
    error InvalidBinding();
    constructor(address verifier_){
        verifier=SmokeSignalsContributionVerifier420(verifier_);
        OriginalWorkAdmission420 a=verifier.admission();
        contributions=ContributionRegistry420(a.registry());distributor=RewardDistributor420(a.distributor());
    }
    function submit(bytes32 source) external returns(bytes32 contribution,bytes32 reward){
        if(address(contributions.originalWork())!=address(verifier.admission()))revert InvalidBinding();
        OriginalWorkAdmission420.Review memory v=verifier.verify(source,address(this));
        if(!verifier.admission().authorization().canReviewOriginalWork(msg.sender,v.app))revert InvalidBinding();
        contribution=contributions.publishOriginal(v.app,v.kind,v.beneficiary,v.evidence,v.source);
        reward=distributor.accrue(v.campaign,contribution);
        emit OriginalRewardSubmitted(source,contribution,reward);
    }
}
