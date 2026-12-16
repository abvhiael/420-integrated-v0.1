"""Run the Go service readers against disposable TLS 420ID views."""
import os
import subprocess
from pathlib import Path
from uuid import uuid4

import psycopg

root=Path(__file__).resolve().parents[3]


def run():
    if os.environ.get("R15_DISPOSABLE_DATABASE")!="yes":
        raise RuntimeError("requires an isolated empty Identity database")
    dsn=os.environ["R15_TEST_DIRECTORY_DSN"]
    env=dict(os.environ)
    with psycopg.connect(dsn,autocommit=True) as db:
        if db.execute("SELECT to_regnamespace('account420')").fetchone()[0] is not None:
            raise RuntimeError("Identity schema already exists")
        db.execute((root/"services/420id/migrations/001_accounts.sql").read_text())
        db.execute((root/"services/420bnb/identity_directory.sql").read_text())
        for role in ("GUEST","HOST","REVOKED"):
            account,subject,mail=map(str,(uuid4(),uuid4(),uuid4()))
            env["R15_"+role]=subject
            db.execute("INSERT INTO account420.accounts(id) VALUES(%s)",(account,))
            for app,who in (("420bnb",subject),("420mail",mail)):
                db.execute("INSERT INTO account420.app_subjects(account_id,app_id,subject_id) VALUES(%s,%s,%s)",(account,app,who))
            for channel,dest in (("420Mail",mail),("420Notifications","push-"+subject)):
                env["R15_"+role+"_"+channel]=dest
                db.execute("""INSERT INTO bnb_directory.subscription VALUES(%s,%s,1,%s,true,
                   now()-interval '1 minute',now()+interval '1 hour',NULL)""",(subject,channel,dest))
            if role=="REVOKED":
                db.execute("UPDATE account420.accounts SET status='closed' WHERE id=%s",(account,))
    subprocess.run(["go","test","-count=1","-v","./internal/bnbnotice","-run","TestVerifiedRecipientViews"],
                   env=env,cwd=root,check=True)
    if os.environ.get("R15_CANONICAL_DELIVERY") == "yes":
        subprocess.run(["go","test","-count=1","-v","./mail","-run","^TestR15CanonicalJournalDelivery$"],
                       env=env,cwd=root,check=True)



if __name__=="__main__":
    run()
