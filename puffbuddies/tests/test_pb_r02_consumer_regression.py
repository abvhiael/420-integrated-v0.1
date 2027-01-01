import unittest
from dataclasses import replace
from puffbuddies.integrations.ecosystem import (
    IntegrationDenied, RegistryServiceSnapshot, SERVICE_IDS, admit_versioned_registry_snapshot,
)
from puffbuddies.domain.eligibility_proofs import (
    EligibilityProofChallenge, VerifiedEligibilityProof, EligibilityProofDenied,
    PROOF_AUDIENCE, PROOF_PREDICATE, consume_approved_eligibility_proof,
)
from puffbuddies.domain.age_verification import VerificationDecision
from puffbuddies.domain.types import ProfileId, EligibilityState
from puffbuddies.domain.premium_entitlements import (
    PayStatus, PaymentSettlementSnapshot, PremiumDenied, PremiumOffer,
    PaymentAccountBinding, PremiumFeature, grant_entitlements,
)


class PB02ConsumerRegressionTests(unittest.TestCase):
    def test_approved_registry_release(self):
        snapshot = RegistryServiceSnapshot("420Pay", SERVICE_IDS["420Pay"], 7,
            True, False, 31337, 100, "approved:implementation")
        args = dict(expected_chain_id=31337, approved_revision=7, now_epoch=110)
        self.assertEqual(admit_versioned_registry_snapshot(snapshot, **args), snapshot)
        with self.assertRaises(IntegrationDenied):
            admit_versioned_registry_snapshot(replace(snapshot, version=8), **args)

    def test_private_verifier_release(self):
        challenge = EligibilityProofChallenge(ProfileId("p"), "policy", "0123456789abcdef",
            PROOF_AUDIENCE, PROOF_PREDICATE, 100)
        proof = VerifiedEligibilityProof(ProfileId("p"), "policy", challenge.nonce,
            PROOF_AUDIENCE, PROOF_PREDICATE, "420Identity", "release-2", "approved-scheme",
            VerificationDecision.ELIGIBLE, 101, 200)
        args = dict(now_epoch=102, approved_verifier_version="release-2",
                    approved_proof_scheme="approved-scheme")
        self.assertEqual(consume_approved_eligibility_proof(challenge, proof, **args).state,
                         EligibilityState.ELIGIBLE)
        with self.assertRaises(EligibilityProofDenied):
            consume_approved_eligibility_proof(challenge, replace(proof, proof_scheme="other"), **args)

    def test_pay_status_and_tip_refund_projection(self):
        self.assertEqual(PayStatus.from_contract_status(4), PayStatus.FINALIZED)
        self.assertEqual(PayStatus.from_contract_status(5), PayStatus.SETTLED)
        payment = PaymentSettlementSnapshot("pay", "invoice", "payer", "merchant",
            "asset", 100, 110, PayStatus.REFUNDED, "release", 100, tip_amount=10)
        self.assertEqual(payment.refunded_amount, 110)
        with self.assertRaises(PremiumDenied):
            replace(payment, refunded_amount=111)
        offer = PremiumOffer("offer", "invoice", "merchant", "asset", 100,
            frozenset({PremiumFeature.COSMETIC}), 300, "policy")
        class Reader:
            def payment(self, payment_ref):
                return payment
        with self.assertRaises(PremiumDenied):
            grant_entitlements(profile_id=ProfileId("p"),
                account_binding=PaymentAccountBinding(ProfileId("p"), "payer"),
                offer=offer, payment_ref="pay", reader=Reader(), now_epoch=110,
                current_policy_version="policy")


if __name__ == "__main__":
    unittest.main()
