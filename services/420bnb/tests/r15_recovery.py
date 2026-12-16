"""Disposable PostgreSQL and four-store recovery integrity/adversarial gate."""
import os
import tempfile
import time
from pathlib import Path
import psycopg
from communication_recovery import capture, restore, verify
from messenger_journal import Journal, Conflict, erase_envelope
from test_bnb_r15_messenger_journal import envelope, commitment


def rejects(fn):
    try:
        fn()
    except (ValueError, Conflict):
        return
    raise AssertionError("unexpected acceptance")


def run():
    assert os.environ["R15_DISPOSABLE_DATABASE"] == "yes"
    source=os.environ["BNB_DATABASE_URL"]
    target=os.environ["BNB_RESTORE_DATABASE_URL"]
    assert source != target
    with tempfile.TemporaryDirectory() as temp:
        root=Path(temp)
        j=Journal(root/"journal")
        e=envelope()
        j.stage("booking","guest","host",e,0)
        event=j.finalize("booking","guest",e["message_id"],commitment)["canonical_id"]
        claim=j.claim_notice(int(time.time()))
        with j.tx() as db:
            erase_envelope(db,event,int(time.time()))
        rejects(lambda:j.finish_notice(claim,int(time.time()),lambda row:None))
        n=root/"provider";n.mkdir();(n/"receipt").write_text("opaque-provider-receipt")
        m=root/"mail";m.mkdir();(m/"mailbox").write_text("opaque-mailbox-state")
        with psycopg.connect(source) as db:
            db.execute("CREATE TABLE r15_recovery_probe(id integer PRIMARY KEY)")
            db.execute("INSERT INTO r15_recovery_probe VALUES(420)")
        archive=root/"archive"
        pin=capture(archive,source,j.path,n,m)
        verify(archive,pin)
        rejects(lambda:verify(archive,"0"*64))
        receipt=archive/"notifications"/"receipt"
        original=receipt.read_bytes()
        receipt.write_bytes(b"tampered")
        rejects(lambda:verify(archive,pin))
        receipt.write_bytes(original)
        restored=restore(archive,pin,root/"restored",target)
        with psycopg.connect(target) as db:
            assert db.execute("SELECT id FROM r15_recovery_probe").fetchone()==(420,)
        assert (restored/"notifications"/"receipt").read_bytes()==original
        assert (restored/"mail"/"mailbox").read_text()=="opaque-mailbox-state"
        recovered=Journal(restored/"messenger.db")
        assert not recovered.inbox("booking","host",e["recipient_device"],lambda *args:True)
        assert recovered.claim_notice(int(time.time())+3600) is None
        rejects(lambda:recovered.stage("booking","guest","host",e,0))
        rejects(lambda:restore(archive,pin,root/"overwrite",target))
        print("R15.4 PASS: isolated PostgreSQL restoration, four-store snapshot integrity, tamper rejection, deletion and stale lease preservation")


if __name__=="__main__":
    run()
