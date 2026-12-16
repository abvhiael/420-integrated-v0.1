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


def test_recheck_scope_after_restart_delete_and_replacement(tmp_path,monkeypatch):
    import messenger_delivery_worker as worker
    path=tmp_path/"journal.db"
    journal=Journal(path)
    item=envelope()
    journal.stage("booking","guest","host",item,0)
    event=journal.finalize("booking","guest",item["message_id"],commitment)["canonical_id"]
    pair=["guest","host"]
    monkeypatch.setattr(worker,"current_pair",lambda context,a,b,ordered=False:
                        context=="booking" and [a,b]==pair)
    blocked=[False]
    monkeypatch.setattr(worker,"canonical_unblocked",lambda a,b: not blocked[0])
    assert worker.eligible_notice(Journal(path),event,"host")
    blocked[0]=True
    assert not worker.eligible_notice(Journal(path),event,"host")
    blocked[0]=False
    assert not worker.eligible_notice(journal,event,"guest")
    pair[1]="replacement"
    assert not worker.eligible_notice(journal,event,"host")
    pair[1]="host"
    with journal.tx() as db:
        db.execute("UPDATE envelope SET deleted=1,payload=NULL")
        db.execute("INSERT INTO notice_scope VALUES('booking-event','booking','guest','host')")
        db.execute("INSERT INTO notice_kind VALUES('booking-event','booking_updated')")
    assert not worker.eligible_notice(journal,event,"host")
    assert worker.eligible_notice(journal,"booking-event","guest")
    assert not worker.eligible_notice(journal,"booking-event","unknown")
    pair.reverse()
    assert not worker.eligible_notice(journal,"booking-event","guest")
