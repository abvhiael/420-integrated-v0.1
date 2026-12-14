"""Deliver finalized Messenger journal notices via approved signed service gateways.

No end-user bearer, message body, booking reference or address is persisted in
this worker. Service-specific credentials must be provisioned independently.
The receiving service is responsible for ownership, consent and verified routing.
"""
import hashlib
import re
import time
from fastapi import HTTPException
from communication_transport import exchange, encode
from messenger_journal import Conflict


def deliver_one(journal, credential, *, now=None, send=exchange):
    clock = time.time if now is None else lambda: now
    claim = journal.claim_notice(int(clock()))
    if claim is None:
        return False
    outcome = None
    try:
        channel = claim["channel"]
        if channel not in ("notifications", "mail"):
            raise Conflict("unknown channel")
        proof = credential(channel)
        event = claim["event_id"]
        result = send(channel, "notify", {"recipient": claim["recipient"]},
                      {"event_id": event, "kind": "message_available"}, proof)
        # A queued receipt is not delivery. The same idempotency key is used
        # on each poll/retry; only an exact signed terminal outcome settles it.
        if (type(result) is dict and set(result) == {"event_id", "recipient", "status", "delivery_id"}
                and result["event_id"] == event and result["recipient"] == claim["recipient"]
                and result["status"] in ("delivered", "suppressed", "permanent_failure")
                and isinstance(result["delivery_id"], str)
                and re.fullmatch(r"[A-Za-z0-9_.:-]{8,256}", result["delivery_id"])):
            outcome = {"status": result["status"], "receipt": hashlib.sha256(encode(result)).hexdigest()}
    except (HTTPException, Conflict, OSError, ValueError):
        pass
    journal.finish_notice(claim, int(clock()), lambda row: outcome)
    return True
