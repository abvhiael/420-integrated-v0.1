"""Durable worker acceptance; transport and policy fault injection at explicit boundaries."""
import base64
import hashlib
import tempfile
import time
from pathlib import Path
from unittest.mock import patch

from fastapi import HTTPException
from communication_transport import encode
from messenger_journal import Journal
from messenger_delivery_worker import deliver_one, guarded_dispatch


def run():
    with tempfile.TemporaryDirectory() as tmp:
        path = Path(tmp) / "journal.sqlite"
        journal = Journal(path)
        now = int(time.time())
        guest, host = "guest-subject", "host-subject"
        with journal.tx() as db:
            db.execute("CREATE TABLE preference(subject TEXT PRIMARY KEY, notifications INTEGER, mail INTEGER)")
            db.executemany("INSERT INTO preference VALUES(?,1,1)", [(guest,), (host,)])
        for i, (actor, peer) in enumerate(((guest, host), (host, guest))):
            payload = dict(device="sender-device", recipient_device="receiver-device",
                           message_id=f"message-{i}", ciphertext=base64.b64encode(bytes(32)).decode(),
                           iv=base64.b64encode(bytes(12)).decode(), sender_revision=1, recipient_revision=1)
            journal.stage("booking-context", actor, peer, payload, 0)
            journal.finalize("booking-context", actor, payload["message_id"],
                             lambda row: dict(canonical_id="0x"+str(i+1)*64, checkpoint="0x"+"a"*64,
                                              digest=row["digest"], sequence=row["sequence"]))
        calls, delivered = [], {}
        def send(channel, operation, scope, payload, proof):
            key = (payload["event_id"], channel)
            calls.append(key)
            result = dict(event_id=key[0], recipient=scope["recipient"], status="delivered",
                          delivery_id=hashlib.sha256(encode(key)).hexdigest())
            if key not in delivered:
                delivered[key] = result
                raise HTTPException(503, "interrupted acknowledgment")
            return delivered[key]
        def drain(j, clock):
            while deliver_one(j, lambda _: "fixture-credential", now=clock, send=guarded_dispatch(j, send)):
                pass
        with patch("messenger_delivery_worker.current_pair", return_value=True), \
             patch("messenger_delivery_worker.canonical_unblocked", return_value=True):
            drain(journal, now+1)
            assert len(delivered) == 4
            with journal.tx() as db:
                assert db.execute("SELECT count(*) FROM notice WHERE state='pending' AND receipt IS NULL").fetchone()[0] == 4
                db.execute("UPDATE preference SET mail=0 WHERE subject=?", (guest,))
            restarted = Journal(path)
            drain(restarted, now+5)
            with restarted.tx() as db:
                assert db.execute("SELECT count(*) FROM notice WHERE state='delivered'").fetchone()[0] == 3
                assert db.execute("SELECT count(*) FROM notice WHERE recipient=? AND channel='mail' AND state='pending'", (guest,)).fetchone()[0] == 1
                db.execute("UPDATE preference SET mail=1 WHERE subject=?", (guest,))
            with patch("messenger_delivery_worker.current_pair", return_value=False):
                before = len(calls)
                drain(restarted, now+20)
                assert len(calls) == before
            drain(Journal(path), now+40)
            with restarted.tx() as db:
                rows = db.execute("SELECT * FROM notice").fetchall()
                assert len(rows) == 4
                for row in rows:
                    key = (row["event_id"], row["channel"])
                    assert row["state"] == "delivered"
                    assert row["receipt"] == hashlib.sha256(encode(delivered[key])).hexdigest()
            assert len(calls) == 8
        print("R15.3 worker PASS: durable bidirectional dispatch, interrupted acknowledgment, preference and eligibility retry, journal restart and receipt reconciliation")


if __name__ == "__main__":
    run()
