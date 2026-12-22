"""R02.2 identity boundary: no locally trusted issuer or wallet-based age inference."""
from dataclasses import dataclass
from datetime import datetime, timezone
from typing import Protocol

class Denied(PermissionError): pass

@dataclass(frozen=True)
class VerifiedPrincipal:
    issuer: str
    subject: str
    audience: str
    token_id: str
    expires_at: datetime
    tenant_id: str | None = None
    actor_id: str | None = None
    device_id: str | None = None
    device_key_digest: bytes | None = None

@dataclass(frozen=True)
class Session:
    tenant_id: str
    actor_id: str
    subject: str
    issuer: str
    token_id: str
    expires_at: datetime
    revoked: bool
    wallet_consent_until: datetime | None
    wallet_consent_issuer: str | None = None
    wallet_consent_id: str | None = None

@dataclass(frozen=True)
class Grant:
    role: str
    resource: str
    expires_at: datetime
    revoked: bool

class TrustedIdentity(Protocol):
    def verify(self, signed_token: str, now: datetime) -> VerifiedPrincipal: ...
    def is_revoked(self, issuer: str, token_id: str) -> bool: ...

class AuthorizedSessionStore(Protocol):
    def resolve(self, subject: str, token_id: str, tenant_id: str) -> Session | None: ...
    def grants(self, tenant_id: str, actor_id: str) -> list[Grant]: ...

@dataclass(frozen=True)
class Permission:
    role: str
    action: str
    resource: str
    wallet_required: bool = False

ALLOWED_ACTIONS = {
    "CONSUMER": frozenset({"READ_OWN_ORDER", "CANCEL_OWN_ORDER", "TRANSITION_ORDER"}),
    "COURIER": frozenset({"READ_ASSIGNED", "ACCEPT_OFFER", "PICKUP", "HANDOFF", "RETURN", "UPDATE_PRESENCE", "TRANSITION_ORDER", "MANAGE_LOCATION", "WRITE_LOCATION", "READ_NAVIGATION"}),
    "RETAILER": frozenset({"READ_STORE_ORDER", "READY_PICKUP", "ACCEPT_RETURN", "TRANSITION_ORDER"}),
    "OPERATOR": frozenset({"READ_INCIDENT", "ESCALATE_INCIDENT", "TRANSITION_ORDER", "READ_OPERATIONS", "PROPOSE_CASE", "RECOVER_OUTBOX", "MANAGE_PRIVATE_DATA"}),
    "SAFETY": frozenset({"READ_INCIDENT", "REVIEW_SAFETY", "APPROVE_CASE"}),
    "COMPLIANCE": frozenset({"READ_INCIDENT", "REVIEW_COMPLIANCE", "APPROVE_CASE"}),
}

def authenticate_session(*, issuer: TrustedIdentity, store: AuthorizedSessionStore,
                         signed_token: str, tenant_id: str, now: datetime | None = None):
    """Resolve canonical Identity, revocation, tenant, actor and device before role selection."""
    if now is None: now = datetime.now(timezone.utc)
    if now.tzinfo is None or not tenant_id or not signed_token:
        raise Denied("invalid authentication context")
    try:
        principal=issuer.verify(signed_token,now)
        if not principal.issuer or principal.audience!="doobr-api" or principal.expires_at<=now:
            raise Denied("invalid identity audience or expiry")
        if issuer.is_revoked(principal.issuer,principal.token_id) is not False:
            raise Denied("identity revoked")
        session=store.resolve(principal.subject,principal.token_id,tenant_id)
        if session is None or session.tenant_id!=tenant_id or session.subject!=principal.subject or session.issuer!=principal.issuer or session.token_id!=principal.token_id or session.revoked or session.expires_at<=now:
            raise Denied("session missing revoked or expired")
        # A canonical device-scoped principal cannot fall back to a legacy store.
        if principal.tenant_id is not None and principal.tenant_id!=tenant_id:
            raise Denied("canonical tenant mismatch")
        if principal.actor_id is not None and principal.actor_id!=session.actor_id:
            raise Denied("canonical actor mismatch")
        if principal.device_id is not None or principal.device_key_digest is not None:
            if (not principal.device_id or not isinstance(principal.device_key_digest,bytes)
                or len(principal.device_key_digest)!=32
                or store.device_matches(tenant_id,principal.token_id,principal.device_id,
                                        principal.device_key_digest) is not True):
                raise Denied("canonical device binding absent")
        return session, min(principal.expires_at,session.expires_at)
    except Denied:
        raise
    except Exception as exc:
        raise Denied("identity or authorization unavailable") from exc

def authorize(*, issuer: TrustedIdentity, store: AuthorizedSessionStore,
              signed_token: str, tenant_id: str, permission: Permission,
              now: datetime | None = None) -> Session:
    if now is None: now = datetime.now(timezone.utc)
    try:
        session,_=authenticate_session(issuer=issuer,store=store,signed_token=signed_token,tenant_id=tenant_id,now=now)
        if permission.wallet_required and (session.wallet_consent_until is None or session.wallet_consent_until<=now):
            raise Denied("wallet consent absent or expired")
        if not permission.resource or permission.action not in ALLOWED_ACTIONS.get(permission.role, ()):
            raise Denied("unspecified resource/action")
        grants=store.grants(tenant_id,session.actor_id)
        if not any(g.role==permission.role and g.resource==permission.resource and not g.revoked and g.expires_at>now for g in grants):
            raise Denied("role grant absent, expired, or revoked")
        return session
    except Denied:
        raise
    except Exception as exc:
        raise Denied("identity or authorization unavailable") from exc

def set_tenant_context(cursor, *, session: Session) -> None:
    """Only call on a trusted server-owned transaction AFTER authorize; DB users cannot select tenants."""
    if not session.tenant_id:
        raise Denied("missing authorized tenant")
    cursor.execute("SELECT set_config('doobr.tenant_id', %s, true)", (session.tenant_id,))
