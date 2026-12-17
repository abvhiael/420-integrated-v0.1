"""R15.6 bounded integration checks using actual application, Wallet and stores.

Disposable local authority only. No production network or provider approval.
"""
import os
import time
from pathlib import Path
from urllib.request import urlopen
from urllib.error import URLError
import psycopg
from messenger_journal import Journal
from messenger_backup import snapshot
from messenger_service import initialize

def assert_authoritative_delivery(journal, rid, subjects):
    """Exercise the production delivery authorization against the browser journal.

    No replacement current_pair or canonical_unblocked implementation is used.
    The parent browser harness supplies the same pinned local chain and directory
    bindings used by the independent Messenger process.
    """
    from messenger_delivery_worker import current_pair, canonical_unblocked, eligible_notice, guarded_dispatch
    from messenger_journal import Conflict
    os.environ["BNB_NOTICE_READONLY_DSN"] = os.environ["BNB_DATABASE_URL"]
    guest, host = subjects["guest"], subjects["host"]
    assert current_pair(rid, guest, host), 'booking is not currently eligible under signed property authority'
    assert not current_pair(rid, guest, subjects["other"])
    assert canonical_unblocked(guest, host)
    with journal.tx() as db:
        row = db.execute("""SELECT canonical_id FROM envelope
            WHERE context=? AND actor=? AND peer=? AND canonical_id IS NOT NULL
            AND deleted IS NULL ORDER BY created DESC LIMIT 1""", (rid, guest, host)).fetchone()
    assert row is not None
    event = row[0]
    assert eligible_notice(journal, event, host)
    assert not eligible_notice(journal, event, subjects["other"])
    from r15_processes import assert_directory_revocation
    with assert_directory_revocation(guest):
        try:
            allowed = eligible_notice(journal, event, host)
        except (ValueError, KeyError, psycopg.Error, Conflict):
            allowed = False
        assert not allowed
    assert eligible_notice(journal, event, host)
    # Temporarily withdraw consent through persistent journal state and prove
    # the production worker denies dispatch before reaching any gateway.
    def forbidden(*args):
        raise AssertionError("delivery attempted despite withdrawn consent")
    with journal.tx() as db:
        prior = tuple(db.execute("SELECT notifications,mail FROM preference WHERE subject=?", (host,)).fetchone())
        assert prior == (1,1)
        db.execute("UPDATE preference SET notifications=0,mail=0 WHERE subject=?", (host,))
    try:
        for channel in ("mail","notifications"):
            try:
                guarded_dispatch(journal, forbidden)(channel,"notify",{"recipient":host},{"event_id":event,"kind":"message_available"},"c"*32)
            except Conflict:
                pass
            else:
                raise AssertionError("withdrawn consent accepted")
    finally:
        with journal.tx() as db:
            db.execute("UPDATE preference SET notifications=?,mail=? WHERE subject=?", (*prior,host))
    print("R15.6 PASS: browser-generated journal, actual booking eligibility, canonical Wallet authority, revoked participant and consent-denied dispatch",flush=True)


def exercise(guest,host,conversation,click,path,origin,rid,tokens,stop,process,subjects):
    assert os.environ["R15_DISPOSABLE_DATABASE"]=="yes"
    assert os.environ.get("BNB_ENV")!="production"
    message="r15 infrastructure durable restart probe"
    conversation(guest).get_by_label("Encrypted message",exact=True).fill(message)
    click(guest,"Send encrypted message / retry")
    click(host,"Refresh encrypted inbox")
    assert message in conversation(host).inner_text()
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as db:
        assert db.execute("SELECT count(*) FROM bnb_booking_request WHERE id=%s",(rid,)).fetchone()==(1,)
    assert_authoritative_delivery(Journal(path), rid, subjects)
    # Snapshot the actual browser-generated Messenger journal, not synthetic rows.
    restored=Path(path).with_name("r15-infrastructure-restored.sqlite")
    snapshot(path,restored)
    initialize(Journal(restored))
    with Journal(restored).tx() as db:
        assert db.execute("SELECT count(*) FROM envelope WHERE context=? AND canonical_id IS NOT NULL",(rid,)).fetchone()[0]>=1
    listener=stop.listener
    listener.halt()
    process.halt()
    try:
        try:
            urlopen(origin+"/",timeout=2)
        except (URLError,OSError):
            pass
        else:
            raise AssertionError("stopped BnB listener still reachable")
        process.start(restored)
        listener.start()
        with urlopen(origin+"/",timeout=5) as response:
            assert response.status==200
        click(host,"Refresh encrypted inbox")
        assert message in conversation(host).inner_text()
        conversation(host).get_by_label("Encrypted message",exact=True).fill("r15 restored reply")
        click(host,"Send encrypted message / retry")
        click(guest,"Refresh encrypted inbox")
        assert "r15 restored reply" in conversation(guest).inner_text()
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as db:
            assert db.execute("SELECT count(*) FROM bnb_booking_request WHERE id=%s",(rid,)).fetchone()==(1,)
        from r15_processes import assert_directory_revocation
        with assert_directory_revocation(subjects["guest"]):
            click(host,"Refresh encrypted inbox",success=False)
        click(host,"Refresh encrypted inbox")
        assert_authoritative_delivery(Journal(restored), rid, subjects)
        print("R15.6 PASS: independent Messenger process outage/restart, TLS transport, authoritative directory revocation, restored Wallet-authorized messages and persistent booking")
    finally:
        if not listener.thread.is_alive():
            listener.start()
        stop()
