"""RM09: tenant-bound private canonical Notifications delivery and verified receipts."""
import hashlib
import re
import secrets
from datetime import datetime, timezone
from pathlib import Path
from uuid import uuid4
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PublicKey
from .auth import Denied
from .canonical_identity_clients import HTTPSJSON
from .signed_authority import canonical, parse, b64, load_small, require, uid
from .runtime_contract import validate_event
from .outbox import claim, settle

def clock():
    return datetime.now(timezone.utc)

class NotificationAdapter:
    def __init__(self, *, tenant, transport, key_file, key_sha256, now=clock):
        self.tenant=uid(tenant)
        self.transport,self.key_file,self.key_sha256,self.now=transport,key_file,key_sha256,now
        require(re.fullmatch(r"[0-9a-f]{64}",key_sha256) is not None)
        self.key()
    def key(self):
        raw=load_small(self.key_file,32)
        require(len(raw)==32 and hashlib.sha256(raw).hexdigest()==self.key_sha256,
                "Notifications receipt key unavailable")
        return Ed25519PublicKey.from_public_bytes(raw)
    def send(self,item,*,reconcile_only=False):
        event=validate_event(item["event_type"],item["payload"])
        event=dict(event,tenant_id=self.tenant,event_id=uid(item["event_id"]))
        nonce=secrets.token_hex(32)
        binding=hashlib.sha256(canonical(event)).hexdigest()
        result=self.transport.request({"schema":"doobr-notifications-request/v1","nonce":nonce,"event":event,"reconcile_only":reconcile_only})
        require(set(result)=={"payload","signature"})
        raw,sig=b64(result["payload"]),b64(result["signature"])
        self.key().verify(sig,raw)
        proof=parse(raw)
        require(set(proof)=={"schema","nonce","event_digest","reconcile_only","status","receipt_ref","issued_at","expires_at"})
        require(proof["schema"]=="doobr-notifications-receipt/v1" and proof["nonce"]==nonce
                and proof["event_digest"]==binding and proof["reconcile_only"] is reconcile_only)
        now=self.now().timestamp()
        i,e=proof["issued_at"],proof["expires_at"]
        require(type(i) is int and type(e) is int and i<=now<e and e-i<=60 and now-i<=60)
        require(proof["status"] in {"DELIVERED","PENDING","SUPPRESSED","PERMANENT_FAILURE"})
        require(isinstance(proof["receipt_ref"],str) and re.fullmatch(r"[A-Za-z0-9_-]{1,128}",proof["receipt_ref"]) is not None)
        return proof["status"],"rm09:"+proof["receipt_ref"]+":"+hashlib.sha256(raw+sig).hexdigest()

def configured_notifications(path,tenant):
    p=Path(path)
    require(p.is_file() and p.stat().st_mode&0o077==0)
    config=parse(load_small(p,16384))
    require(set(config)=={"schema","tenant_id","endpoint","credential_file","key_file","key_sha256"}
            and config["schema"]=="doobr-notifications-configuration/v1" and config["tenant_id"]==tenant)
    cred=Path(config["credential_file"])
    require(cred.is_file() and cred.stat().st_mode&0o077==0)
    secret=load_small(cred,4096).decode("ascii").strip()
    require(re.fullmatch(r"[!-~]{32,4096}",secret) is not None)
    return NotificationAdapter(tenant=tenant,transport=HTTPSJSON(config["endpoint"],authorization="Bearer "+secret,timeout=10,limit=16384),
                               key_file=config["key_file"],key_sha256=config["key_sha256"])

def current_event(connect,tenant,item,at):
    """Compare immutable command, event and live order; never forward stale state."""
    payload=validate_event(item["event_type"],item["payload"])["payload"]
    with connect() as db,db.cursor() as c:
        c.execute("SELECT set_config('doobr.tenant_id',%s,true)",(tenant,))
        c.execute("""SELECT e.order_id,e.command_id,e.order_revision,e.event_type,e.created_at,
                    k.order_id,k.applied_revision,k.target_state,k.action,o.revision,o.state,
                    a.state,l.suspended,l.compliance_mode
            FROM doobr_private.event_outbox e
            JOIN doobr_private.order_commands k USING(tenant_id,command_id)
            JOIN doobr_private.delivery_orders o ON o.tenant_id=e.tenant_id AND o.order_id=e.order_id
            JOIN doobr_private.actors a ON a.tenant_id=o.tenant_id AND a.actor_id=o.consumer_id
            JOIN doobr_private.lifecycle_control l ON l.tenant_id=e.tenant_id
            WHERE e.tenant_id=%s AND e.event_id=%s""",(tenant,item["event_id"]))
        row=c.fetchone()
    require(row and str(row[0])==payload["order_id"] and str(row[1])==payload["command_id"]
            and row[2]==payload["revision"] and row[3]==item["event_type"]
            and row[0]==row[5] and row[2]==row[6] and payload["state"]==row[7]
            and row[3]=="ORDER_"+row[8],"immutable event mismatch")
    require(row[4]<=at,"future event")
    # Synthetic tenants cannot publish from operational connectors.
    require(row[13]=="VERIFIED" or (row[13]=="SYNTHETIC" and not getattr(connect,"operational_connector",False)),
            "notification tenant not authorized")
    return row[9]==row[2] and row[10]==row[7] and row[11]=="ACTIVE" and row[12] is False

def dispatch_canonical_once(*,connect,tenant,adapter,now=clock):
    require(type(adapter) is NotificationAdapter and adapter.tenant==tenant)
    worker=str(uuid4()) # unique fencing identity for each attempt, including recovery
    item=claim(connect=connect,tenant_id=tenant,worker_id=worker,at=now())
    if item is None:return None
    args=dict(connect=connect,tenant_id=tenant,worker_id=worker,event_id=item["event_id"],attempt=item["attempt"])
    try:
        current=current_event(connect,tenant,item,now())
        # On an obsolete or revoked event, only reconcile a previously accepted
        # effect; never create a new external notification.
        outcome,receipt=adapter.send(item,reconcile_only=not current)
    except Exception:
        outcome,receipt="PENDING",None
    # Settlement uses fresh trusted time after network I/O; lost leases are never
    # renewed by a stale callback. A crash after provider delivery reuses event ID.
    if outcome=="DELIVERED":
        return settle(**args,receipt_ref=receipt,at=now())
    if outcome in {"SUPPRESSED","PERMANENT_FAILURE"}:
        return settle(**args,error_code=outcome,terminal=True,at=now())
    return settle(**args,error_code="NOTIFICATION_RETRY",at=now())
