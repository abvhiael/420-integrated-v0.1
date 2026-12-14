import time
import pytest
from fastapi import HTTPException
from messenger_journal import Journal
from messenger_delivery_worker import deliver_one
from test_bnb_r15_messenger_journal import envelope, commitment


def test_worker_retries_and_settles_exact_terminal_delivery(tmp_path):
    j = Journal(tmp_path / "journal.db")
    e = envelope()
    j.stage("booking", "guest", "host", e, 0)
    j.finalize("booking", "guest", e["message_id"], commitment)
    now = int(time.time())
    seen = []
    def send(channel, operation, scope, payload, proof):
        assert operation == "notify"
        assert scope == {"recipient": "host"}
        assert set(payload) == {"event_id", "kind"}
        assert proof == "service-credential-" + channel
        seen.append((channel, payload["event_id"]))
        return {"event_id": payload["event_id"], "recipient": "host",
                "status": "queued" if len(seen) == 1 else "delivered",
                "delivery_id": "delivery-0001"}
    credential = lambda channel: "service-credential-" + channel
    assert deliver_one(j, credential, now=now, send=send)
    assert deliver_one(j, credential, now=now, send=send)
    assert not deliver_one(j, credential, now=now, send=send)
    j = Journal(tmp_path / "journal.db")
    assert deliver_one(j, credential, now=now+10, send=send)
    assert seen[0] == seen[2]
    assert not deliver_one(j, credential, now=now+100, send=send)


def test_worker_rejects_mismatched_recipient_and_retries_outage(tmp_path):
    j = Journal(tmp_path / "journal.db")
    e = envelope()
    j.stage("booking", "guest", "host", e, 0)
    j.finalize("booking", "guest", e["message_id"], commitment)
    now = int(time.time())
    def wrong(channel, operation, scope, payload, proof):
        return {"event_id": payload["event_id"], "recipient": "stranger",
                "status": "delivered", "delivery_id": "delivery-0001"}
    def outage(*args):
        raise HTTPException(503)
    assert deliver_one(j, lambda _: "credential", now=now, send=wrong)
    assert deliver_one(j, lambda _: "credential", now=now, send=outage)
    with j.tx() as db:
        assert db.execute("SELECT count(*) FROM notice WHERE state='pending'").fetchone()[0] == 2
