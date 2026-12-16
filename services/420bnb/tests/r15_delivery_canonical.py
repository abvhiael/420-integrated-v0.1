"""Exercise real signed service handlers over TLS from a persistent Messenger journal."""
import base64
import hashlib
import os
import ssl
import tempfile
import time
from pathlib import Path
from unittest.mock import patch
from urllib.request import Request, build_opener, HTTPSHandler, ProxyHandler, urlopen

from communication_transport import NoRedirect, exchange, encode
from fastapi import HTTPException
from messenger_delivery_worker import deliver_one, guarded_dispatch
from messenger_journal import Journal


class LocalTLS:
    def __init__(self):
        cert = ssl.DER_cert_to_PEM_cert(base64.b64decode(os.environ["R15_TLS_CERT"]))
        ctx = ssl.create_default_context(cadata=cert)
        self.client = build_opener(ProxyHandler({}), NoRedirect(), HTTPSHandler(context=ctx))
        self.routes = {"https://420mail.test": os.environ["R15_MAIL_URL"],
                       "https://420notifications.test": os.environ["R15_NOTIFICATIONS_URL"]}

    def open(self, req, timeout):
        origin = req.full_url.removesuffix("/v1/bnb/communication")
        assert origin in self.routes
        return self.client.open(Request(self.routes[origin]+"/v1/bnb/communication",
                                        data=req.data, headers=dict(req.header_items()),
                                        method=req.get_method()), timeout=timeout)


def run():
    tls = LocalTLS()
    guest, host = os.environ["R15_GUEST"], os.environ["R15_HOST"]
    with tempfile.TemporaryDirectory() as temp:
        path = Path(temp)/"journal.sqlite"
        j = Journal(path)
        now = int(time.time())
        with j.tx() as db:
            db.execute("CREATE TABLE preference(subject TEXT PRIMARY KEY, notifications INTEGER, mail INTEGER)")
            db.executemany("INSERT INTO preference VALUES(?,1,1)", [(guest,), (host,)])
        for i, (actor, peer) in enumerate(((guest, host), (host, guest))):
            envelope = dict(device="sender-device", recipient_device="receiver-device",
                            message_id=f"message-{i}", ciphertext=base64.b64encode(bytes(32)).decode(),
                            iv=base64.b64encode(bytes(12)).decode(), sender_revision=1, recipient_revision=1)
            j.stage("fixture-booking", actor, peer, envelope, 0)
            j.finalize("fixture-booking", actor, envelope["message_id"],
                       lambda row: dict(canonical_id="0x"+str(i+1)*64, checkpoint="0x"+"a"*64,
                                        digest=row["digest"], sequence=row["sequence"]))
        receipts = {}
        def send(channel, operation, scope, payload, proof):
            result = exchange(channel, operation, scope, payload, proof, opener=tls)
            assert result["status"] == "delivered"
            key = (payload["event_id"], channel)
            if key not in receipts:
                receipts[key] = result
                raise HTTPException(503, "simulate lost authenticated acknowledgment")
            assert receipts[key] == result
            return result
        def drain(journal, clock):
            while deliver_one(journal, lambda _: "c"*32, now=clock,
                              send=guarded_dispatch(journal, send)):
                pass
        # Booking authority is a fixture here; the recipient directory,
        # service requests, signatures, mailbox and provider are real handlers.
        with patch("messenger_delivery_worker.current_pair", return_value=True), \
             patch("messenger_delivery_worker.canonical_unblocked", return_value=True):
            drain(j, now+1)
            assert len(receipts) == 4
            with j.tx() as db:
                assert db.execute("SELECT count(*) FROM notice WHERE state='pending' AND receipt IS NULL").fetchone()[0] == 4
                db.execute("UPDATE preference SET notifications=0,mail=0 WHERE subject=?", (guest,))
            from messenger_backup import snapshot
            restored = Path(temp)/"restored.sqlite"
            snapshot(path,restored)
            if "R15_RESTORE_CONTROL" in os.environ:
                request = Request(os.environ["R15_RESTORE_CONTROL"], method="POST", headers={"Authorization":"Bearer "+os.environ["R15_RESTORE_TOKEN"]})
                with urlopen(request,timeout=5) as response:
                    assert response.status == 204
            path = restored
            j = Journal(path)
            drain(j, now+5)
            with j.tx() as db:
                assert db.execute("SELECT count(*) FROM notice WHERE state='delivered'").fetchone()[0] == 2
                db.execute("UPDATE preference SET notifications=1,mail=1 WHERE subject=?", (guest,))
            drain(Journal(path), now+20)
            with j.tx() as db:
                rows = db.execute("SELECT * FROM notice").fetchall()
                assert len(rows) == 4
                for row in rows:
                    assert row["state"] == "delivered"
                    assert row["receipt"] == hashlib.sha256(encode(receipts[(row["event_id"],row["channel"])] )).hexdigest()
        print("R15.4 restored canonical PASS: actual TLS handlers, signed receipts, bidirectional durable journal, interrupted acknowledgments, preference retry and restart")


if __name__ == "__main__":
    run()
