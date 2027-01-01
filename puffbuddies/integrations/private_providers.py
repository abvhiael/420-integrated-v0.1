"""Confidential owner bindings for PB-R03.

These are explicit private adapter contracts, NOT claimed native URLs of
420Wallet, 420Identity or 420Notifications. An independently approved owner
must implement the operation and provision its own credential.
"""
from __future__ import annotations

from dataclasses import dataclass
from hashlib import sha256
import re
import secrets
import time

from .native_transport import NativeTransport, ProviderOrigin, ProviderUnavailable, integer, require_bool
from .composition import PrivateOwnerPorts
from puffbuddies.api.hardening import SessionContext
from puffbuddies.domain.age_verification import VerificationDecision
from puffbuddies.domain.eligibility_proofs import VerifiedEligibilityProof, validate_proof_challenge
from puffbuddies.domain.notifications_integration import (
    NotificationSeverity, NotificationsSelection, NotificationsSubscriptionSnapshot,
)

APPLICATION = "puffbuddies"
CONTRACT = "puffbuddies-confidential-owner-v1"


def exact(value, keys):
    if not isinstance(value, dict) or set(value) != set(keys):
        raise ProviderUnavailable("unexpected private owner response fields")
    return value


def bounded(value, limit=192):
    if not isinstance(value, str) or not re.fullmatch(r"[A-Za-z0-9._:-]{1,%d}" % limit, value):
        raise ProviderUnavailable("invalid opaque provider reference")
    return value


def enum_list(value, limit=64):
    if not isinstance(value,list) or len(value)>limit:
        raise ProviderUnavailable("invalid private owner list")
    out=tuple(bounded(x,96) for x in value)
    if len(set(out))!=len(out):
        raise ProviderUnavailable("duplicate private owner value")
    return out


@dataclass(frozen=True)
class PrivateEndpoint:
    origin: ProviderOrigin
    path: str
    service: str
    revision: int
    chain_id: int

    def __post_init__(self):
        if self.service not in ("420Wallet","420Identity","420Notifications"):
            raise ValueError("invalid private owner service")
        if not integer(self.revision,bits=32) or not integer(self.chain_id,bits=64):
            raise ValueError("approved owner release and network required")


class PrivateOwnerClient:
    def __init__(self, endpoint: PrivateEndpoint, credential: str, *, clock=time.time):
        self.endpoint, self.clock = endpoint, clock
        self.transport=NativeTransport(endpoint.origin,timeout=4,max_bytes=16384,
            private_path=endpoint.path,service_credential=credential)

    def exchange(self, operation, request):
        nonce=secrets.token_hex(24)
        now=int(self.clock())
        common={"schema":CONTRACT,"application":APPLICATION,
            "service":self.endpoint.service,"revision":self.endpoint.revision,
            "chain_id":self.endpoint.chain_id,"operation":operation,"nonce":nonce}
        result=self.transport.request("POST",self.endpoint.path,
            common | {"requested_at_epoch":now,"request":request})
        exact(result,(*common,"observed_at_epoch","result"))
        for k,v in common.items():
            if type(result[k]) is not type(v) or result[k]!=v:
                raise ProviderUnavailable("private owner exchange binding mismatch")
        observed=integer(result["observed_at_epoch"],bits=64)
        checked=int(self.clock())
        if not now<=observed<=checked or checked-observed>30:
            raise ProviderUnavailable("private owner result is stale")
        return result["result"]


class WalletClient:
    def __init__(self, client):
        if client.endpoint.service!="420Wallet":
            raise ValueError("Wallet owner required")
        self.client=client

    def authenticate(self, bearer_token, *, now_epoch):
        if not isinstance(bearer_token,str) or not re.fullmatch(r"[!-~]{1,4096}",bearer_token):
            return None
        row=self.client.exchange("session-introspection",{"token":bearer_token})
        exact(row,("active","token_sha256","session"))
        if row["token_sha256"]!=sha256(bearer_token.encode()).hexdigest():
            raise ProviderUnavailable("session response binding mismatch")
        if not require_bool(row["active"]):
            if row["session"] is not None:
                raise ProviderUnavailable("inactive session response contains authority")
            return None
        session=exact(row["session"],("session_ref","subject_ref","expires_at_epoch",
                                      "authority_generation","revoked"))
        subject=bounded(session["subject_ref"])
        ref=bounded(session["session_ref"])
        if (ref==bearer_token or subject==bearer_token or
                re.fullmatch(r"0x[0-9a-fA-F]{40}",subject)):
            raise ProviderUnavailable("private app-scoped session required")
        expires=integer(session["expires_at_epoch"],bits=64)
        if require_bool(session["revoked"]) or expires<=max(now_epoch,int(self.client.clock())):
            return None
        return SessionContext(ref,subject,expires,
            integer(session["authority_generation"],bits=64),False)

    def payment_account(self,session,profile):
        from puffbuddies.domain.premium_entitlements import PaymentAccountBinding
        from .native_transport import hex_value
        request={"session_ref":bounded(session.session_ref),
                 "subject_ref":bounded(session.subject_ref),
                 "authority_generation":integer(session.authority_generation,bits=64)}
        row=self.client.exchange("subscription-payment-account",request)
        exact(row,(*request,"payer_ref"))
        if any(type(row[k]) is not type(v) or row[k]!=v for k,v in request.items()):
            raise ProviderUnavailable("payment account session binding mismatch")
        if session.revoked or int(self.client.clock())>=session.expires_at_epoch:
            raise ProviderUnavailable("payment account session expired")
        return PaymentAccountBinding(profile,hex_value(row["payer_ref"],20,nonzero=True))


class IdentityClient:
    def __init__(self,client):
        if client.endpoint.service!="420Identity":
            raise ValueError("Identity owner required")
        self.client=client

    def verify_eligibility_proof(self,challenge):
        validate_proof_challenge(challenge)
        request={"profile_id":bounded(str(challenge.profile_id)),
            "policy_version":bounded(challenge.policy_version),
            "nonce":bounded(challenge.nonce),"audience":challenge.audience,
            "predicate":challenge.predicate,
            "requested_at_epoch":integer(challenge.requested_at_epoch,bits=64)}
        row=self.client.exchange("minimum-disclosure-eligibility",request)
        exact(row,("profile_id","policy_version","nonce","audience","predicate",
            "verifier_source","verifier_version","proof_scheme","decision",
            "verified_at_epoch","expires_at_epoch","revoked"))
        if any(row[k]!=request[k] for k in ("profile_id","policy_version","nonce","audience","predicate")):
            raise ProviderUnavailable("private eligibility challenge binding mismatch")
        try:
            decision=VerificationDecision(row["decision"])
        except (ValueError,TypeError):
            raise ProviderUnavailable("unknown eligibility conclusion") from None
        return VerifiedEligibilityProof(challenge.profile_id,challenge.policy_version,
            challenge.nonce,challenge.audience,challenge.predicate,
            bounded(row["verifier_source"]),bounded(row["verifier_version"]),
            bounded(row["proof_scheme"]),decision,integer(row["verified_at_epoch"],bits=64),
            None if row["expires_at_epoch"] is None else integer(row["expires_at_epoch"],bits=64),
            require_bool(row["revoked"]))


class NotificationsClient:
    def __init__(self,client):
        if client.endpoint.service!="420Notifications":
            raise ValueError("Notifications owner required")
        self.client=client

    def selected_subscription_for(self,recipient,subscription_id):
        request={"recipient_ref":bounded(str(recipient)),"subscription_id":bounded(subscription_id,160)}
        row=self.client.exchange("recipient-subscription",request)
        exact(row,("recipient_ref","subscription_id","owned","selection"))
        if any(row[k]!=v for k,v in request.items()):
            raise ProviderUnavailable("notification recipient binding mismatch")
        if not require_bool(row["owned"]):
            if row["selection"] is not None:
                raise ProviderUnavailable("unowned subscription data returned")
            return None
        sel=exact(row["selection"],("sources","topics","events","minimum_severity",
            "channels","active","muted","operational_consent","promotional_consent","destinations"))
        channels=enum_list(sel["channels"],3)
        if not isinstance(sel["destinations"],dict) or set(sel["destinations"])!=set(channels):
            raise ProviderUnavailable("invalid destination binding")
        try:
            severity=NotificationSeverity(integer(sel["minimum_severity"],bits=8))
        except ValueError:
            raise ProviderUnavailable("unknown notification severity") from None
        sub=NotificationsSubscriptionSnapshot(subscription_id,frozenset(enum_list(sel["sources"])),
            frozenset(enum_list(sel["topics"])),frozenset(enum_list(sel["events"])),severity,
            channels,require_bool(sel["active"]),require_bool(sel["muted"]),
            require_bool(sel["operational_consent"]),require_bool(sel["promotional_consent"]))
        return NotificationsSelection(sub,{k:bounded(v,256) for k,v in sel["destinations"].items()})


def configured_ports(bindings, credentials, *, chain_id, revisions, verifier_version=None,
                     proof_scheme=None, clock=time.time, allow_test_loopback=False):
    """Explicit server-only bindings; secrets supplied separately, never from JSON."""
    if not isinstance(bindings,dict) or set(bindings)-{"420Wallet","420Identity","420Notifications"}:
        raise ValueError("unsupported private owner binding")
    if set(bindings)!=set(credentials) or len(set(credentials.values()))!=len(credentials):
        raise ValueError("separate service credentials required")
    clients={}
    for name,row in bindings.items():
        if not isinstance(row,dict) or set(row)!={"origin","path"} or name not in revisions:
            raise ValueError("private endpoint requires approved Registry service revision")
        endpoint=PrivateEndpoint(ProviderOrigin(row["origin"],allow_test_loopback),
                                 row["path"],name,revisions[name],chain_id)
        clients[name]=PrivateOwnerClient(endpoint,credentials[name],clock=clock)
    return PrivateOwnerPorts(
        WalletClient(clients["420Wallet"]) if "420Wallet" in clients else None,
        IdentityClient(clients["420Identity"]) if "420Identity" in clients else None,
        NotificationsClient(clients["420Notifications"]) if "420Notifications" in clients else None,
        verifier_version,proof_scheme)
