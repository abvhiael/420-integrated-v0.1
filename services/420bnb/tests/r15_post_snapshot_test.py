"""Focused R15.8 post-snapshot recovery acceptance."""
import time
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

import pytest

from communication_recovery import reconcile_journal
from messenger_backup import snapshot
from messenger_journal import Journal, Conflict, RETENTION_SECONDS, erase_envelope
from test_bnb_r15_messenger_journal import envelope, commitment


def setup(tmp_path):
    live = Journal(tmp_path / "live.db")
    item = envelope()
    live.stage("booking", "guest", "host", item, 0)
    cid = live.finalize("booking", "guest", item["message_id"], commitment)["canonical_id"]
    with live.tx() as db:
        db.execute("CREATE TABLE preference(subject TEXT PRIMARY KEY, notifications INTEGER, mail INTEGER)")
        db.execute("INSERT INTO preference VALUES('host',1,1)")
    restored = tmp_path / "restored.db"
    snapshot(live.path, restored)
    return live, restored, item, cid


def test_post_snapshot_deletion_and_consent(tmp_path):
    live, restored, item, cid = setup(tmp_path)
    now = int(time.time())
    claim = Journal(restored).claim_notice(now)
    with live.tx() as db:
        assert erase_envelope(db, cid, now) == 1
        db.execute("UPDATE preference SET notifications=0,mail=0 WHERE subject='host'")
    authority = tmp_path / "authority.db"
    pin = snapshot(live.path, authority)
    reconcile_journal(restored, authority, pin, now)
    recovered = Journal(restored)
    assert recovered.inbox("booking", "host", item["recipient_device"], lambda *a: True) == []
    assert recovered.claim_notice(now + 100) is None
    with pytest.raises(Conflict):
        recovered.finish_notice(claim, now, lambda _: pytest.fail("stale delivery"))
    with pytest.raises(Conflict):
        recovered.stage("booking", "guest", "host", item, 0)
    with recovered.tx() as db:
        assert tuple(db.execute("SELECT payload,deleted FROM envelope").fetchone()) == (None, now)
        assert tuple(db.execute("SELECT notifications,mail FROM preference").fetchone()) == (0, 0)
        assert {row[0] for row in db.execute("SELECT state FROM notice")} == {"cancelled"}
    reconcile_journal(restored, authority, pin, now)


def test_post_snapshot_terminal_delivery_and_expiry(tmp_path):
    live, restored, item, cid = setup(tmp_path)
    now = int(time.time())
    claim = live.claim_notice(now)
    live.finish_notice(claim, now, lambda _: {"status": "delivered", "receipt": "d" * 64})
    authority = tmp_path / "authority.db"
    pin = snapshot(live.path, authority)
    reconcile_journal(restored, authority, pin, now)
    with Journal(restored).tx() as db:
        assert tuple(db.execute("SELECT state,receipt FROM notice WHERE channel=?", (claim["channel"],)).fetchone()) == ("delivered", "d" * 64)
    reconcile_journal(restored, authority, pin, now + RETENTION_SECONDS + 1)
    with Journal(restored).tx() as db:
        assert db.execute("SELECT payload FROM envelope").fetchone()[0] is None
    assert Journal(restored).claim_notice(now + RETENTION_SECONDS + 1) is None


def test_untrusted_or_incomplete_authority_rejected(tmp_path):
    live, restored, item, cid = setup(tmp_path)
    authority = tmp_path / "authority.db"
    with live.tx() as db:
        db.execute("DELETE FROM envelope")
    pin = snapshot(live.path, authority)
    with pytest.raises(ValueError):
        reconcile_journal(restored, authority, "0" * 64)
    with pytest.raises(Conflict):
        reconcile_journal(restored, authority, pin)
    assert len(Journal(restored).inbox("booking", "host", item["recipient_device"], lambda *a: True)) == 1
