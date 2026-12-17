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
        print("R15.6 PASS: independent Messenger process outage/restart, TLS transport, authoritative directory revocation, restored Wallet-authorized messages and persistent booking")
    finally:
        if not listener.thread.is_alive():
            listener.start()
        stop()
