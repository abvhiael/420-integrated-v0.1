// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "./BongGogglesContributionVerifier420.sol";
import "../rewards/OriginalWorkAdmission420.sol";

interface IContributionRegistryForBongGoggles420 {
    function publish(
        bytes32 appId,
        bytes32 contributionType,
        address beneficiary,
        bytes32 contentHash,
        bytes32 nonce
    ) external returns (bytes32 contributionId);
}

interface IOriginalBGRegistry420 {
    function publishOriginal(bytes32 appId,bytes32 contributionType,address beneficiary,bytes32 evidence,bytes32 source) external returns(bytes32);
}

contract BongGogglesRewardsAdapter420 {
    BongGogglesContributionVerifier420 public immutable verifier;
    IContributionRegistryForBongGoggles420 public immutable contributions;

    mapping(bytes32 => bool) public sourceSubmitted;

    error ZeroAddress();
    error Replay();

    event RewardContributionSubmitted(
        bytes32 indexed contributionId,
        bytes32 indexed sourceKey,
        bytes32 indexed contributionType,
        address beneficiary,
        bytes32 evidenceHash,
        address relay
    );

    constructor(address verifier_, address contributions_) {
        if (verifier_ == address(0) || contributions_ == address(0)) revert ZeroAddress();
        verifier = BongGogglesContributionVerifier420(verifier_);
        contributions = IContributionRegistryForBongGoggles420(contributions_);
    }

    function submitSocialObject(bytes32 objectId) external returns (bytes32 contributionId) {
        return _submit(verifier.verifySocialObject(objectId));
    }

    // New guarded path, using the existing canonical social-object verifier.
    // Legacy method is unchanged before shared admission activation; after
    // activation the shared registry rejects unguarded original publications.
    function submitOriginalSocialObject(bytes32 objectId) external returns(bytes32 contributionId) {
        BongGogglesContributionVerifier420.VerifiedContribution memory v=verifier.verifySocialObject(objectId);
        OriginalWorkAdmission420 a=OriginalWorkAdmission420(address(ContributionRegistry420(address(contributions)).originalWork()));
        OriginalWorkAdmission420.Review memory approval=a.review(verifier.APP_ID_BONG_GOGGLES(),v.sourceKey);
        if(!a.authorization().canReviewOriginalWork(msg.sender,approval.app))revert Replay();
        if(sourceSubmitted[v.sourceKey])revert Replay();
        sourceSubmitted[v.sourceKey]=true;
        contributionId=IOriginalBGRegistry420(address(contributions)).publishOriginal(
            verifier.APP_ID_BONG_GOGGLES(),v.contributionType,v.beneficiary,v.evidenceHash,v.sourceKey);
        RewardDistributor420(a.distributor()).accrue(approval.campaign,contributionId);
        emit RewardContributionSubmitted(contributionId,v.sourceKey,v.contributionType,v.beneficiary,v.evidenceHash,msg.sender);
    }

    function submitDiscovery(bytes32 subjectId) external returns (bytes32 contributionId) {
        return _submit(verifier.verifyDiscovery(subjectId));
    }

    function submitReview(bytes32 reviewId) external returns (bytes32 contributionId) {
        return _submit(verifier.verifyReview(reviewId));
    }

    function submitCorrection(bytes32 correctionId) external returns (bytes32 contributionId) {
        return _submit(verifier.verifyCorrection(correctionId));
    }

    function submitVerification(bytes32 verificationId) external returns (bytes32 contributionId) {
        return _submit(verifier.verifyVerification(verificationId));
    }

    function _submit(BongGogglesContributionVerifier420.VerifiedContribution memory verified)
        internal
        returns (bytes32 contributionId)
    {
        if (sourceSubmitted[verified.sourceKey]) revert Replay();
        sourceSubmitted[verified.sourceKey] = true;

        bytes32 nonce = keccak256(abi.encode(
            "420/BONG_GOGGLES/REWARDS_ADAPTER/NONCE/V1",
            block.chainid,
            verified.sourceKey
        ));

        contributionId = contributions.publish(
            verifier.APP_ID_BONG_GOGGLES(),
            verified.contributionType,
            verified.beneficiary,
            verified.evidenceHash,
            nonce
        );

        emit RewardContributionSubmitted(
            contributionId,
            verified.sourceKey,
            verified.contributionType,
            verified.beneficiary,
            verified.evidenceHash,
            msg.sender
        );
    }
}
