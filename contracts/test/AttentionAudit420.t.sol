// SPDX-License-Identifier: GPL-3.0
pragma solidity ^0.8.24;

import "./AttentionGenesis420.t.sol";
import "../src/attention/AttentionRouter420.sol";

contract AttentionAudit420Test is AttentionGenesis420Test {
    address constant DELEGATE = address(0xD1);

    function _activeCampaign(
        uint64 startsAt,
        uint64 endsAt,
        uint256 cap
    ) internal returns (bytes32 id) {
        vm.prank(SPONSOR);
        id = campaigns.createCampaign(
            keccak256("audit-meta"), keccak256("audit-audience"), VERIFIER, 10 ether, 1 ether, cap, startsAt, endsAt
        );
        vm.prank(SPONSOR);
        treasury.fundCampaign{ value: 10 ether }(id);
        vm.prank(SPONSOR);
        campaigns.activate(id);
        _admit(id);
    }

    function _optIn(
        address account
    ) internal {
        vm.prank(account);
        consent.setGlobal(account, true, keccak256("audit-policy"));
    }

    function testCampaignSpecificConsentOverridesGlobal() public {
        bytes32 id = _activeCampaign(1, type(uint64).max, 5 ether);
        _optIn(USER);
        require(consent.isOptedIn(USER, id), "global opt-in");
        vm.prank(USER);
        consent.setCampaign(USER, id, false, keccak256("campaign-policy"));
        require(!consent.isOptedIn(USER, id), "campaign revoke");
    }

    function testDelegatedConsentIsNarrowAndWorks() public {
        bytes32 scope = auth.scopeForAccount(USER);
        caps.set(DELEGATE, AttentionIds420.COMPONENT_ATTENTION, AttentionIds420.ACTION_MANAGE_CONSENT, scope, 0, true);
        vm.prank(DELEGATE);
        consent.setGlobal(USER, true, keccak256("delegated-policy"));
        require(consent.isOptedIn(USER, bytes32(uint256(1))), "delegated consent");
        require(!auth.isAuthorized(DELEGATE, USER, AttentionIds420.ACTION_CLAIM_REWARD), "no ambient claim");
    }

    function testProofRejectsObservationOutsideCampaignWindow() public {
        bytes32 id = _activeCampaign(100, 200, 5 ether);
        _optIn(USER);
        vm.expectRevert(AttentionProofRegistry420.CampaignNotAcceptingProofs.selector);
        vm.prank(VERIFIER);
        vm.warp(2);
        proofs.commitProof(
            id,
            USER,
            99,
            1,
            keccak256("evidence"),
            keccak256("audit-window"),
            keccak256("evidence"),
            _globalKey(id, keccak256("audit-policy"))
        );
    }

    function testRewardCapIsCumulativeAcrossProofs() public {
        bytes32 id = _activeCampaign(1, type(uint64).max, 3 ether);
        _optIn(USER);

        vm.prank(VERIFIER);
        vm.warp(2);
        bytes32 p1 = proofs.commitProof(
            id,
            USER,
            2,
            2,
            keccak256("e1"),
            keccak256("n-cap-1"),
            keccak256("e1"),
            _globalKey(id, keccak256("audit-policy"))
        );
        rewards.accrue(p1);

        bytes32 secondNullifier = keccak256("n-cap-2");
        vm.expectRevert(AttentionRewardRegistry420.CapExceeded.selector);
        vm.prank(VERIFIER);
        vm.warp(2);
        proofs.commitProof(
            id, USER, 2, 2, keccak256("e2"), secondNullifier, keccak256("e2"), _globalKey(id, keccak256("audit-policy"))
        );
        require(!proofs.nullifierUsed(secondNullifier), "rejected proof used nullifier");
        require(treasury.campaignFunds(id).reserved == 2 ether, "cap changed reservations");
    }

    function testReservedRewardBlocksSponsorRefund() public {
        bytes32 id = _activeCampaign(1, type(uint64).max, 5 ether);
        _optIn(USER);
        vm.prank(VERIFIER);
        vm.warp(2);
        bytes32 proofId = proofs.commitProof(
            id,
            USER,
            2,
            1,
            keccak256("evidence"),
            keccak256("n-reserved"),
            keccak256("evidence"),
            _globalKey(id, keccak256("audit-policy"))
        );
        rewards.accrue(proofId);

        campaigns.close(id);
        vm.expectRevert(AttentionTreasury.InvalidInput.selector);
        vm.prank(SPONSOR);
        treasury.claimUnused(id);
    }

    function testDelegatedClaimPaysOnlyCanonicalAccount() public {
        bytes32 id = _activeCampaign(1, type(uint64).max, 5 ether);
        _optIn(USER);
        vm.prank(VERIFIER);
        vm.warp(2);
        bytes32 proofId = proofs.commitProof(
            id,
            USER,
            2,
            1,
            keccak256("evidence"),
            keccak256("n-delegated-claim"),
            keccak256("evidence"),
            _globalKey(id, keccak256("audit-policy"))
        );
        bytes32 rewardId = rewards.accrue(proofId);

        caps.set(
            DELEGATE,
            AttentionIds420.COMPONENT_ATTENTION,
            AttentionIds420.ACTION_CLAIM_REWARD,
            auth.scopeForAccount(USER),
            0,
            true
        );

        uint256 beforeBalance = USER.balance;
        vm.prank(DELEGATE);
        rewards.claim(rewardId, USER);
        require(USER.balance == beforeBalance + 1 ether, "canonical recipient");
    }

    function testCancelledCampaignRefundsOnlyUnusedSponsorFunds() public {
        vm.prank(SPONSOR);
        bytes32 id = campaigns.createCampaign(
            keccak256("cancel-meta"),
            keccak256("cancel-audience"),
            VERIFIER,
            10 ether,
            1 ether,
            3 ether,
            1,
            type(uint64).max
        );
        vm.prank(SPONSOR);
        treasury.fundCampaign{ value: 10 ether }(id);
        vm.prank(SPONSOR);
        campaigns.cancel(id);
        uint256 beforeBalance = SPONSOR.balance;
        vm.prank(SPONSOR);
        treasury.claimUnused(id);
        require(SPONSOR.balance == beforeBalance + 10 ether, "refund amount");
    }

    function _commit(
        bytes32 id
    ) internal returns (bytes32) {
        vm.prank(VERIFIER);
        vm.warp(2);
        return proofs.commitProof(
            id,
            USER,
            2,
            2,
            keccak256("settlement-evidence"),
            keccak256("settlement-nullifier"),
            keccak256("settlement-evidence"),
            _globalKey(id, keccak256("audit-policy"))
        );
    }

    function _checkClaimAndRefund(
        bytes32 id,
        bytes32 rewardId
    ) internal {
        vm.expectRevert(AttentionTreasury.InvalidInput.selector);
        vm.prank(SPONSOR);
        treasury.claimUnused(id);

        uint256 participantBefore = USER.balance;
        vm.prank(USER);
        rewards.claim(rewardId, USER);
        require(USER.balance == participantBefore + 2 ether, "reserved reward lost");

        uint256 sponsorBefore = SPONSOR.balance;
        vm.prank(SPONSOR);
        treasury.claimUnused(id);
        require(SPONSOR.balance == sponsorBefore + 8 ether, "sponsor received wrong refund");
        AttentionTreasury.CampaignFunds memory funds = treasury.campaignFunds(id);
        require(funds.funded == funds.paid + funds.refunded && funds.reserved == 0, "campaign does not reconcile");
        require(treasury.totalCampaignLiability() == 0 && address(treasury).balance == 0, "treasury does not reconcile");
    }

    function testCommitWinsCloseRaceAndAccrueAfterCloseReturnsReservation() public {
        bytes32 id = _activeCampaign(1, type(uint64).max, 5 ether);
        _optIn(USER);
        bytes32 proofId = _commit(id);
        require(treasury.campaignFunds(id).reserved == 2 ether, "proof accepted without funding");

        campaigns.close(id);
        bytes32 rewardId = rewards.accrue(proofId);
        require(rewards.accrue(proofId) == rewardId, "retry changed reward ID");
        require(treasury.campaignFunds(id).reserved == 2 ether, "retry reserved again");
        _checkClaimAndRefund(id, rewardId);
        require(rewards.accrue(proofId) == rewardId, "paid reward changed on retry");
        require(rewards.reward(rewardId).state == AttentionRewardRegistry420.RewardState.PAID, "paid reward reopened");
    }

    function testCloseWinsRaceAndNoUnfundedProofCanAccrue() public {
        bytes32 id = _activeCampaign(1, type(uint64).max, 5 ether);
        _optIn(USER);
        campaigns.close(id);
        bytes32 nullifier = keccak256("settlement-nullifier");
        vm.expectRevert(AttentionProofRegistry420.CampaignNotAcceptingProofs.selector);
        _commit(id);
        require(!proofs.nullifierUsed(nullifier), "close consumed nullifier");
        bytes32 proofId = keccak256(
            abi.encode(
                "420/ATTENTION/PROOF/V1",
                block.chainid,
                id,
                USER,
                uint64(2),
                uint64(2),
                keccak256("settlement-evidence"),
                nullifier
            )
        );
        vm.expectRevert(AttentionRewardRegistry420.InvalidInput.selector);
        rewards.accrue(proofId);
        vm.prank(SPONSOR);
        treasury.claimUnused(id);
        require(treasury.campaignFunds(id).refunded == 10 ether, "close stranded unused funds");
        require(treasury.totalCampaignLiability() == 0, "close left a liability");
    }

    function testPauseThenCancelPreservesReservationAndStopsProofs() public {
        bytes32 id = _activeCampaign(1, type(uint64).max, 5 ether);
        _optIn(USER);
        bytes32 rewardId = rewards.accrue(_commit(id));
        vm.prank(SPONSOR);
        campaigns.pause(id);
        vm.expectRevert(AttentionProofRegistry420.CampaignNotAcceptingProofs.selector);
        _commit(id);
        vm.prank(SPONSOR);
        campaigns.cancel(id);
        vm.expectRevert(AttentionProofRegistry420.CampaignNotAcceptingProofs.selector);
        _commit(id);
        _checkClaimAndRefund(id, rewardId);
    }

    function testInsufficientFundsRollBackProofAndNullifier() public {
        bytes32 id = _activeCampaign(1, type(uint64).max, 20 ether);
        _optIn(USER);
        bytes32 nullifier = keccak256("insufficient-funding");
        vm.expectRevert(AttentionTreasury.InsufficientCampaignFunds.selector);
        vm.prank(VERIFIER);
        vm.warp(2);
        proofs.commitProof(
            id,
            USER,
            2,
            11,
            keccak256("unfunded"),
            nullifier,
            keccak256("unfunded"),
            _globalKey(id, keccak256("audit-policy"))
        );
        require(!proofs.nullifierUsed(nullifier), "unfunded proof consumed nullifier");
        require(rewards.earnedByCampaign(id, USER) == 0, "unfunded proof changed earnings");
        require(treasury.campaignFunds(id).reserved == 0, "unfunded proof reserved funds");
    }

    function testProofCannotSettleAgainstMismatchedRewardRegistry() public {
        bytes32 id = _activeCampaign(1, type(uint64).max, 5 ether);
        _optIn(USER);
        AttentionProofRegistry420 otherProofs = new AttentionProofRegistry420(address(campaigns), address(consent));
        vm.prank(SPONSOR);
        otherProofs.setEligibility(id, USER, keccak256("fixture-campaign-subject"), true);
        bytes32 nullifier = keccak256("mismatched-binding");
        vm.expectRevert(AttentionProofRegistry420.RewardRegistryNotBound.selector);
        vm.prank(VERIFIER);
        vm.warp(2);
        otherProofs.commitProof(
            id,
            USER,
            2,
            1,
            keccak256("evidence"),
            nullifier,
            keccak256("evidence"),
            _globalKey(id, keccak256("audit-policy"))
        );
        require(!otherProofs.nullifierUsed(nullifier), "mismatched binding consumed nullifier");
        require(treasury.campaignFunds(id).reserved == 0, "mismatched binding reserved funds");
    }

    function _submitObservation(
        bytes32 id,
        uint64 observedAt,
        bytes32 evidence,
        bytes32 nullifier,
        bytes32 engagement,
        bytes32 key
    ) internal returns (bytes32) {
        vm.prank(VERIFIER);
        return proofs.commitProof(id, USER, observedAt, 1, evidence, nullifier, engagement, key);
    }

    function testEligibilityCannotBeSelfIssuedOrReusedAcrossWallets() public {
        bytes32 id = _activeCampaign(1, type(uint64).max, 5 ether);
        address other = address(0xCAFE);
        bytes32 subject = keccak256("fixture-campaign-subject");
        vm.expectRevert(AttentionProofRegistry420.UnauthorizedSponsor.selector);
        vm.prank(VERIFIER);
        proofs.setEligibility(id, other, keccak256("fresh-subject"), true);
        vm.expectRevert(AttentionProofRegistry420.Ineligible.selector);
        vm.prank(SPONSOR);
        proofs.setEligibility(id, other, subject, true);
        vm.prank(SPONSOR);
        proofs.setEligibility(id, USER, subject, false);
        vm.expectRevert(AttentionProofRegistry420.Ineligible.selector);
        vm.prank(SPONSOR);
        proofs.setEligibility(id, other, subject, true);
        _optIn(USER);
        vm.warp(2);
        vm.expectRevert(AttentionProofRegistry420.Ineligible.selector);
        _submitObservation(
            id,
            2,
            bytes32(uint256(1)),
            bytes32(uint256(2)),
            bytes32(uint256(3)),
            _globalKey(id, keccak256("audit-policy"))
        );
    }

    function testDuplicateEngagementAndEvidenceRejectFreshNullifiers() public {
        bytes32 id = _activeCampaign(1, type(uint64).max, 5 ether);
        _optIn(USER);
        bytes32 key = _globalKey(id, keccak256("audit-policy"));
        bytes32 evidence = keccak256("stable-evidence");
        bytes32 engagement = keccak256("stable-engagement");
        vm.warp(2);
        bytes32 proofId = _submitObservation(id, 2, evidence, bytes32(uint256(1)), engagement, key);
        assert(proofs.engagementProof(id, engagement) == proofId);
        vm.expectRevert(AttentionProofRegistry420.Replay.selector);
        _submitObservation(id, 2, keccak256("altered-evidence"), bytes32(uint256(2)), engagement, key);
        vm.expectRevert(AttentionProofRegistry420.Replay.selector);
        _submitObservation(id, 2, evidence, bytes32(uint256(3)), keccak256("altered-engagement"), key);
        assert(treasury.campaignFunds(id).reserved == 1 ether);
    }

    function testObservationMustFollowEffectiveConsentAndAdmission() public {
        vm.warp(20);
        bytes32 id = _activeCampaign(1, type(uint64).max, 5 ether);
        _optIn(USER);
        bytes32 globalKey = _globalKey(id, keccak256("audit-policy"));
        bytes32 evidence = bytes32(uint256(1));
        bytes32 nullifier = bytes32(uint256(2));
        bytes32 engagement = bytes32(uint256(3));
        vm.expectRevert(AttentionProofRegistry420.InvalidObservationTime.selector);
        _submitObservation(id, 19, evidence, nullifier, engagement, globalKey);
        vm.expectRevert(AttentionProofRegistry420.InvalidObservationTime.selector);
        _submitObservation(id, 20, evidence, nullifier, engagement, globalKey);
        vm.expectRevert(AttentionProofRegistry420.InvalidObservationTime.selector);
        _submitObservation(id, 21, evidence, nullifier, engagement, globalKey);
        vm.warp(21);
        vm.prank(USER);
        consent.setCampaign(USER, id, false, keccak256("specific"));
        vm.expectRevert(AttentionProofRegistry420.ConsentRequired.selector);
        _submitObservation(id, 21, evidence, nullifier, engagement, globalKey);
        vm.warp(22);
        vm.prank(USER);
        consent.setCampaign(USER, id, true, keccak256("specific"));
        (, bytes32 newKey,) = consent.effectiveConsent(USER, id);
        vm.warp(23);
        vm.expectRevert(AttentionProofRegistry420.ConsentRevisionMismatch.selector);
        _submitObservation(id, 23, evidence, nullifier, engagement, globalKey);
        vm.expectRevert(AttentionProofRegistry420.InvalidObservationTime.selector);
        _submitObservation(id, 21, evidence, nullifier, engagement, newKey);
        _submitObservation(id, 23, evidence, nullifier, engagement, newKey);
    }

    function testVerifierOutageAllowsBoundedRetryAndExpiresOldObservations() public {
        bytes32 id = _activeCampaign(1, type(uint64).max, 5 ether);
        _optIn(USER);
        bytes32 key = _globalKey(id, keccak256("audit-policy"));
        bytes32 engagement = bytes32(uint256(3));
        uint256 maxAge = proofs.MAX_OBSERVATION_AGE();
        vm.warp(2 + maxAge);
        assert(proofs.engagementProof(id, engagement) == bytes32(0));
        bytes32 proofId = _submitObservation(id, 2, bytes32(uint256(1)), bytes32(uint256(2)), engagement, key);
        assert(proofs.engagementProof(id, engagement) == proofId);
        vm.warp(3 + maxAge);
        vm.expectRevert(AttentionProofRegistry420.InvalidObservationTime.selector);
        _submitObservation(id, 2, bytes32(uint256(4)), bytes32(uint256(5)), bytes32(uint256(6)), key);
        assert(!proofs.nullifierUsed(bytes32(uint256(5))));
        assert(treasury.campaignFunds(id).reserved == 1 ether);
    }

    function testRouterUsesTheProofRegistryEligibilityRule() public {
        bytes32 id = _activeCampaign(1, type(uint64).max, 5 ether);
        _optIn(USER);
        AttentionRouter420 router = new AttentionRouter420(address(campaigns), address(treasury), address(consent));
        assert(!router.eligibleForProof(id, USER, 1));
        vm.warp(2);
        assert(router.eligibleForProof(id, USER, 2));
        assert(!router.eligibleForProof(id, USER, 3));
        vm.prank(SPONSOR);
        proofs.setEligibility(id, USER, keccak256("fixture-campaign-subject"), false);
        assert(!router.eligibleForProof(id, USER, 2));
    }
}
