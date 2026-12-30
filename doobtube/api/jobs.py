"""Lease-fenced execution. External owners must guarantee stable-key idempotency.

Local handlers are database-only and execute inside the same transaction as job
completion. External handlers reconcile against their authoritative owner before
sending; transport loss never means absence. A PREPARED journal survives crashes.
"""
from dataclasses import dataclass
import json
from .persistence import PersistenceError
from .types import utc_now

@dataclass(frozen=True)
class ExternalHandler:
    # lookup(key,payload) returns ("CONFIRMED", receipt), ("ABSENT", None)
    # only for authoritative absence, or ("UNKNOWN", None). dispatch must use
    # the exact stable key and return an independently verified owner receipt.
    lookup: object
    dispatch: object

@dataclass(frozen=True)
class PreparedLocalHandler:
    # Read-only bounded preparation outside the DB transaction. The returned
    # callable performs only local transactional publication after fencing.
    prepare: object

class Worker:
    def __init__(self,store,handlers,*,worker_id,now=utc_now,lease_seconds=30,retry_base=2,metrics=None):
        if not 1<=lease_seconds<=300 or not 1<=retry_base<=300:raise ValueError("invalid worker policy")
        self.store=store;self.handlers=dict(handlers);self.worker_id=worker_id;self.now=now
        self.lease_seconds=lease_seconds;self.retry_base=retry_base;self.metrics=metrics
    def count(self,name):
        if self.metrics:self.metrics.inc(name)
    def run(self,limit=20):
        if type(limit) is not int or not 1<=limit<=100:raise ValueError("bounded job batch required")
        processed=0
        for _ in range(limit):
            job=self.store.claim_job(self.worker_id,self.now(),self.lease_seconds,kinds=self.handlers)
            if job is None:break
            processed+=1
            handler=self.handlers.get(job["kind"])
            try:
                payload=json.loads(job["payload_json"])
                if isinstance(handler,ExternalHandler):
                    intent=self.store.prepare_effect(job,self.now(),payload)
                    key=intent["effect_key"]
                    self.store.renew(job,self.now(),self.lease_seconds)
                    status,receipt=handler.lookup(key,payload)
                    if status=="ABSENT" and receipt is None:
                        # Only authoritative absence plus owner-level durable
                        # idempotency makes dispatch safe. Never retry with a new key.
                        self.store.renew(job,self.now(),self.lease_seconds)
                        receipt=handler.dispatch(key,payload)
                    elif status!="CONFIRMED":raise PersistenceError("owner outcome unresolved")
                    if not isinstance(receipt,dict) or receipt.get("effect_key")!=key or receipt.get("confirmed") is not True:
                        raise PersistenceError("owner receipt unverified")
                    self.store.confirm_effect(job,self.now(),receipt)
                else:
                    if handler is None:raise PersistenceError("handler unavailable")
                    publish=handler.prepare(payload) if isinstance(handler,PreparedLocalHandler) else lambda:handler(payload)
                    with self.store.tx():
                        self.store.fence(job,self.now())
                        if self.store.db.execute('SELECT 1 FROM job_effects WHERE job_id=?',(job['job_id'],)).fetchone():raise PersistenceError('external effect requires owner reconciliation')
                        publish()
                        self.store.finish_job(job,self.now(),success=True)
                self.count("jobs_completed_total")
            except Exception:
                # Never persist arbitrary exception text, remote responses, URLs or credentials.
                try:self.store.finish_job(job,self.now(),success=False,error="HANDLER_FAILED",base=self.retry_base)
                except PersistenceError:self.count("jobs_lease_lost_total")
                self.count("jobs_failed_total")
        return processed
