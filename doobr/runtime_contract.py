"""Versioned RM02 HTTP/outbox contract constants and private payload validation."""
from uuid import UUID
from .auth import Denied

ORDER_STATES = frozenset({
    "DRAFT", "ELIGIBILITY_PENDING", "ELIGIBLE", "RETAILER_READY", "OFFERED",
    "ASSIGNED", "PICKED_UP", "IN_TRANSIT", "HANDOFF_PENDING", "DELIVERED",
    "CLOSED", "DELIVERY_FAILED", "RETURN_REQUIRED", "RETURNED", "RECONCILED",
    "CANCELLED", "EXPIRED", "DISPUTED"})
CASE_FIELDS = {
    "propose": {"case_id", "event_id", "purpose", "proposal_ref", "evidence_ref"},
    "approve": {"case_id", "event_id", "expected_revision"},
    "execute": {"case_id", "event_id"},
    "reject": {"case_id", "event_id", "expected_revision"},
    "expire": {"case_id", "event_id", "expected_revision"},
}
EVENT_TYPES = frozenset("ORDER_" + x for x in (
    "APPROVE_ELIGIBILITY", "READY_PICKUP", "OFFER", "ASSIGN", "PICKUP",
    "START_TRANSIT", "START_HANDOFF", "DELIVER", "CLOSE", "FAIL_DELIVERY",
    "REQUIRE_RETURN", "RETURN", "RECONCILE", "DISPUTE", "CANCEL", "EXPIRE"))

def validate_event(event_type, payload):
    """Validate existing SQL-produced outbox records; no public event emission."""
    if event_type not in EVENT_TYPES or not isinstance(payload, dict) or set(payload) != {
            "order_id", "revision", "state", "command_id"}:
        raise Denied("unsupported outbox event")
    try:
        for name in ("order_id", "command_id"):
            if str(UUID(payload[name])) != payload[name]:
                raise ValueError("noncanonical UUID")
    except (ValueError, TypeError, AttributeError) as exc:
        raise Denied("invalid event identifier") from exc
    if type(payload["revision"]) is not int or payload["revision"] < 1 or payload["state"] not in ORDER_STATES:
        raise Denied("invalid event state")
    return {"schema_version": "doobr-outbox/v1", "event_type": event_type, "payload": dict(payload)}
