"""Real PostgreSQL directory qualification using canonical 420ID migrations."""
import os
from pathlib import Path
from uuid import uuid4
import psycopg
import pytest
from messenger_directory import resolve

ROOT = Path(__file__).resolve().parents[2] / "420id" / "migrations"

def test_authoritative_directory():
    with psycopg.connect(os.environ["BNB_DATABASE_URL"]) as db:
        # Transactional fixture: canonical schema, no persistent test records.
        for migration in sorted(ROOT.glob("[0-9][0-9][0-9]_*.sql")):
            if migration.name[:3] <= "006":
                db.execute(migration.read_text())
        a, b, sa, sb = [str(uuid4()) for _ in range(4)]
        wa, wb = "0x" + "1"*40, "0x" + "2"*40
        for account, subject, wallet in ((a, sa, wa), (b, sb, wb)):
            db.execute("INSERT INTO account420.accounts(id) VALUES(%s)", (account,))
            db.execute("INSERT INTO account420.app_subjects(account_id,app_id,subject_id) VALUES(%s,'420bnb',%s)", (account,subject))
            db.execute("INSERT INTO account420.wallet_links(id,account_id,chain_id,wallet_address,kind) VALUES(%s,%s,420,%s,'contract')", (str(uuid4()),account,wallet))
        assert resolve(db,(sa,sb),420)=={sa:wa,sb:wb}
        with pytest.raises(ValueError):
            resolve(db,(sa,sb),421)
        for status in ("suspended","closed"):
            db.execute("UPDATE account420.accounts SET status=%s WHERE id=%s",(status,a))
            with pytest.raises(ValueError):
                resolve(db,(sa,sb),420)
        db.execute("UPDATE account420.accounts SET status='active' WHERE id=%s",(a,))
        db.execute("UPDATE account420.app_subjects SET app_id='420mail' WHERE account_id=%s",(a,))
        with pytest.raises(ValueError):
            resolve(db,(sa,sb),420)
        db.execute("UPDATE account420.app_subjects SET app_id='420bnb' WHERE account_id=%s",(a,))
        db.execute("UPDATE account420.wallet_links SET kind='eoa' WHERE account_id=%s",(a,))
        with pytest.raises(ValueError):
            resolve(db,(sa,sb),420)
        db.execute("UPDATE account420.wallet_links SET kind='contract',unlinked_at=clock_timestamp() WHERE account_id=%s",(a,))
        with pytest.raises(ValueError):
            resolve(db,(sa,sb),420)
        db.rollback()
