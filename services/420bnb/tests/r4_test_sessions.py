"""Test-only session boundary adapters for legacy authorization regressions."""
import os
from datetime import datetime,timedelta,timezone
from uuid import uuid4
import psycopg
from contextlib import contextmanager

def authenticated_fixture(monkeypatch,api,subject,*,database):
    proof={"subject":subject,"issuer":"https://r4-fixture.invalid",
           "issuer_session_id":uuid4().hex,
           "expires_at":datetime.now(timezone.utc)+timedelta(minutes=5)}
    monkeypatch.setattr(api,"session_proof",lambda _:proof)
    if not database:
        # These unit tests use fake SQL connections; retain their downstream checks.
        monkeypatch.setattr(api,"fence_session",lambda c,p:p["subject"])
        return
    # Provision a synthetic issuer session for each transaction and remove it
    # afterwards. The real production session fence is never replaced.
    @contextmanager
    def fixture_db():
        with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as setup:
            created=setup.execute("INSERT INTO bnb_account(subject) VALUES (%s) ON CONFLICT DO NOTHING RETURNING subject",(subject,)).fetchone()
            setup.execute("""INSERT INTO bnb_identity_session(id,subject,issuer,issuer_session_id,expires_at,recovery_epoch)
                SELECT %s,subject,%s,%s,%s,recovery_epoch FROM bnb_account WHERE subject=%s""",
                (uuid4(),proof["issuer"],proof["issuer_session_id"],proof["expires_at"],subject))
        try:
            with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as c:
                yield c
        finally:
            with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as cleanup:
                cleanup.execute("DELETE FROM bnb_identity_session WHERE issuer=%s AND issuer_session_id=%s",(proof["issuer"],proof["issuer_session_id"]))
                if created:
                    cleanup.execute("DELETE FROM bnb_account WHERE subject=%s",(subject,))
    monkeypatch.setattr(api,"db",fixture_db)
