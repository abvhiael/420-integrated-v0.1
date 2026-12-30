"""Fixed operation classes for authenticated relay admission.

The database ledger is shared by all production replicas. The canonical Media
and Notifications owners retain independent authorization and quotas.
"""
from datetime import datetime, timezone
from .policy import SecurityDenied

# actor, aggregate, seconds. High-volume byte transport is separate from
# admission and mutations so transfer progress cannot starve control requests.
POLICIES={
    "upload.admission":(12,600,60),
    "upload.transfer":(1200,24000,60),
    "broadcast.clip":(120,2400,60),
    "broadcast.control":(30,1200,60),
    "subscription.mutation":(30,1200,60),
    "moderation.mutation":(12,600,60),
    "owner.mutation":(60,2400,60),
    "owner.read":(240,9600,60),
}
def relay_operation(method,path):
    if method in ("GET","HEAD"):return "owner.read"
    if path.startswith("uploads/"):
        return "upload.transfer" if path.endswith("/chunk") else "upload.admission"
    if path.startswith(("broadcasts","livestreams")):
        return "broadcast.clip" if path.endswith("/clip") else "broadcast.control"
    if path.startswith(("creator-subscriptions","notifications/subscriptions")):return "subscription.mutation"
    if path.startswith("moderation/"):return "moderation.mutation"
    return "owner.mutation"

def admit_relay(store,wallet,method,path):
    operation=relay_operation(method,path)
    actor,aggregate,seconds=POLICIES[operation]
    if not store.consume_relay_budget(wallet,operation,datetime.now(timezone.utc),actor,aggregate,seconds):
        raise SecurityDenied("relay rate limited")
