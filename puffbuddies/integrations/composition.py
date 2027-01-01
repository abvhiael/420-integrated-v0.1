"""PB-R03 composition root for bounded provider readers.

Owner-private ports are explicit dependencies, not invented HTTP routes. They must be
supplied by authorized service-owner integrations; missing ones are unavailable.
This composes reads only, not PB-R04's API gateway or later lifecycle/write workflows.
"""
from __future__ import annotations
from dataclasses import dataclass, field
from typing import Callable, Protocol
import re
import time

from .chain_reader import ChainReader
from .native_transport import ProviderUnavailable, hex_value
from .public_providers import PublicProviders
from .ecosystem import CONTRACTS
from puffbuddies.api.hardening import SessionContext, DependencyUnavailable
from puffbuddies.domain.age_verification import AgeVerificationRequest, AgeVerificationResponse
from puffbuddies.domain.eligibility_proofs import (
    EligibilityProofChallenge, VerifiedEligibilityProof, PROOF_AUDIENCE, PROOF_PREDICATE,
    consume_approved_eligibility_proof,
)
from puffbuddies.domain.notifications_integration import NotificationsSelection
from puffbuddies.domain.types import ProfileId


class WalletOwner(Protocol):
    def authenticate(self, bearer_token: str, *, now_epoch: int) -> SessionContext | None: ...


class IdentityOwner(Protocol):
    def verify_eligibility_proof(self, challenge: EligibilityProofChallenge) -> VerifiedEligibilityProof: ...


class NotificationsOwner(Protocol):
    def selected_subscription_for(self, recipient: ProfileId, subscription_id: str) -> NotificationsSelection | None: ...


@dataclass(frozen=True)
class PrivateOwnerPorts:
    wallet: WalletOwner | None = None
    identity: IdentityOwner | None = None
    notifications: NotificationsOwner | None = None
    verifier_version: str | None = None
    proof_scheme: str | None = None

    def __post_init__(self):
        if self.identity is not None and not all(
            isinstance(v,str) and bool(v.strip()) for v in (self.verifier_version,self.proof_scheme)):
            raise ValueError("approved private verifier release and proof scheme required")


@dataclass(frozen=True)
class ProviderComposition:
    chain: ChainReader
    public: PublicProviders
    private: PrivateOwnerPorts = field(default_factory=PrivateOwnerPorts)
    clock: Callable = time.time
    subscription_oracle: object | None = None

    def __post_init__(self):
        if self.public.chain is not self.chain:
            raise ValueError("all public readers must share configured chain authority")

    def authenticate(self, bearer_token, *, now_epoch):
        if self.private.wallet is None:
            raise DependencyUnavailable("approved Wallet/session provider unavailable")
        try:
            if (not isinstance(bearer_token,str) or
                    not re.fullmatch(r"[!-~]{1,4096}",bearer_token)):
                return None
            self.chain.service("420Wallet")
            result = self.private.wallet.authenticate(bearer_token, now_epoch=now_epoch)
            if result is None:
                return None
            if (not isinstance(result,SessionContext) or result.revoked is not False
                    or type(result.expires_at_epoch) is not int or now_epoch >= result.expires_at_epoch
                    or type(result.authority_generation) is not int
                    or result.authority_generation < 0
                    or result.session_ref == bearer_token
                    or re.fullmatch(r"0x[0-9a-fA-F]{40}",result.subject_ref)):
                return None
            return result
        except Exception:
            raise DependencyUnavailable("approved Wallet/session provider unavailable") from None

    def verify_eligibility_proof(self, challenge):
        if self.private.identity is None:
            raise ProviderUnavailable("approved private eligibility verifier unavailable")
        self.chain.service("420Identity")
        proof = self.private.identity.verify_eligibility_proof(challenge)
        if not isinstance(proof,VerifiedEligibilityProof):
            raise ProviderUnavailable("private proof result invalid")
        consume_approved_eligibility_proof(challenge,proof,now_epoch=int(self.clock()),
            approved_verifier_version=self.private.verifier_version,
            approved_proof_scheme=self.private.proof_scheme)
        return proof

    def verify_adult_eligibility(self, request: AgeVerificationRequest):
        proof = self.verify_eligibility_proof(EligibilityProofChallenge(
            request.profile_id,request.policy_version,request.request_nonce,
            PROOF_AUDIENCE,PROOF_PREDICATE,request.requested_at_epoch))
        return AgeVerificationResponse(proof.profile_id,proof.policy_version,proof.nonce,
            proof.verifier_source,proof.verifier_version,proof.decision,
            proof.verified_at_epoch,proof.expires_at_epoch,proof.revoked)

    def notifications_for(self, recipient: ProfileId):
        if not recipient or self.private.notifications is None:
            raise ProviderUnavailable("approved recipient-scoped Notifications owner unavailable")
        return RecipientNotifications(self,recipient)

    def subscription_price(self):
        if self.subscription_oracle is None:
            return None
        return self.subscription_oracle.read()

    def payment_account(self,session,profile):
        from puffbuddies.domain.premium_entitlements import PaymentAccountBinding
        if self.private.wallet is None:
            raise ProviderUnavailable("approved Wallet payment account owner unavailable")
        self.chain.service("420Wallet")
        binding=self.private.wallet.payment_account(session,profile)
        if not isinstance(binding,PaymentAccountBinding) or binding.profile_id!=profile:
            raise ProviderUnavailable("Wallet payment account scope mismatch")
        return binding

    def payment_reader_for(self, payment_ref):
        """Scope the canonical Pay read to an already authorized invoice/payment."""
        return ScopedPaymentReader(self.chain,hex_value(payment_ref,32,nonzero=True))

    def messenger_reader_for(self, accounts, conversation_refs=()):
        """Scope reads to the application-authorized pair and selected conversations."""
        values=frozenset(hex_value(x,20,nonzero=True) for x in accounts)
        refs=frozenset(hex_value(x,32,nonzero=True) for x in conversation_refs)
        if len(values)!=2 or len(refs)>16:
            raise ProviderUnavailable("bounded Messenger pair scope required")
        return ScopedMessengerReader(self.chain,values,refs)

    def configuration_status(self):
        """Report configured paths, not live availability or qualification."""
        services = self.chain.config.services
        components = self.chain.config.components
        out = {}
        for name in CONTRACTS:
            configured = name in services or name == "420Indexer"
            if name in ("420Indexer","420Explorer","420Search","420Verify","420AppStore","420Analytics"):
                configured = configured and name in self.public.transports
            elif name == "420Wallet":
                configured = configured and self.private.wallet is not None
            elif name == "420Identity":
                configured = configured and self.private.identity is not None
            elif name == "420Notifications":
                configured = configured and self.private.notifications is not None
            elif name == "420Pay":
                configured = configured and "payment" in components
            elif name == "420Messenger":
                configured = configured and {"messenger_endpoints","messenger_blocks",
                    "messenger_conversations"} <= set(components)
            out[name] = "configured_not_qualified" if configured else "unconfigured"
        return out


@dataclass(frozen=True)
class RecipientNotifications:
    composition: ProviderComposition
    recipient: ProfileId

    def selected_subscription(self, subscription_id):
        if not isinstance(subscription_id,str) or not re.fullmatch(r"[A-Za-z0-9._:-]{1,160}",subscription_id):
            raise ProviderUnavailable("invalid subscription reference")
        owner = self.composition.private.notifications
        if owner is None:
            raise ProviderUnavailable("Notifications owner unavailable")
        self.composition.chain.service("420Notifications")
        result = owner.selected_subscription_for(self.recipient,subscription_id)
        if result is None:
            return None
        if not isinstance(result,NotificationsSelection) or result.subscription.subscription_id != subscription_id:
            raise ProviderUnavailable("Notifications subscription binding mismatch")
        return result

@dataclass(frozen=True)
class ScopedPaymentReader:
    chain: ChainReader
    payment_ref: str

    def payment(self, payment_ref):
        if hex_value(payment_ref,32,nonzero=True)!=self.payment_ref:
            raise ProviderUnavailable("payment reference outside authorized scope")
        return self.chain.payment(self.payment_ref)


@dataclass(frozen=True)
class ScopedMessengerReader:
    chain: ChainReader
    accounts: frozenset[str]
    conversation_refs: frozenset[str]

    def _account(self, value):
        ref=hex_value(value,20,nonzero=True)
        if ref not in self.accounts:
            raise ProviderUnavailable("Messenger account outside authorized pair")
        return ref

    def endpoint_active(self,account_ref):
        return self.chain.endpoint_active(self._account(account_ref))

    def blocked(self,account_ref,peer_account_ref):
        a,b=self._account(account_ref),self._account(peer_account_ref)
        if a==b:
            raise ProviderUnavailable("distinct Messenger participants required")
        return self.chain.blocked(a,b)

    def conversation(self,conversation_ref):
        ref=hex_value(conversation_ref,32,nonzero=True)
        if ref not in self.conversation_refs:
            raise ProviderUnavailable("Messenger conversation outside authorized scope")
        row=self.chain.conversation(ref)
        if {row.a_account_ref,row.b_account_ref}!=self.accounts:
            raise ProviderUnavailable("Messenger participant binding mismatch")
        return row
