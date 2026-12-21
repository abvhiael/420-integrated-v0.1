"""RM05 shared state-integrity checks. No commercial route is enabled."""
from .auth import Denied, authorize

SPECIALIZED=frozenset({"OFFER","ASSIGN","PICKUP","DELIVER","FAIL_DELIVERY","REQUIRE_RETURN","RETURN","RECONCILE"})
TRACKING=frozenset({"ASSIGNED","PICKED_UP","IN_TRANSIT","HANDOFF_PENDING","DELIVERY_FAILED","RETURN_REQUIRED"})
TERMINAL=frozenset({"CLOSED","CANCELLED","EXPIRED","RECONCILED","DISPUTED"})

def require_current(*,issuer,store,token,tenant,permission,actor,at):
    # Revalidate after the independent evidence check. No cached successful
    # session or grants are sufficient for a later state-changing operation.
    session=authorize(issuer=issuer,store=store,signed_token=token,tenant_id=tenant,
                      permission=permission,now=at)
    if session.actor_id!=actor:
        raise Denied("lifecycle actor changed during verification")
    return session

def require_assignment(c,tenant,order,actor):
    c.execute("""SELECT 1 FROM doobr_private.dispatch_assignments
                 WHERE tenant_id=%s AND order_id=%s AND courier_id=%s AND state='ACTIVE'""",
              (tenant,order,actor))
    if not c.fetchone():
        raise Denied("current assignment required")
