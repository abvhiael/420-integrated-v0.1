"""Offline coordinated private communication recovery sets.

Operators must quiesce all four writers and provider submissions before
capture and keep them stopped through isolated restoration/reconciliation.
Use an encrypted, access-controlled volume. Never publish backup contents.
The Notifications state path belongs to the approved provider, not BnB.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import time
from messenger_backup import snapshot

NAMES = ("bnb.dump", "messenger.db", "notifications", "mail")


def digest(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def inventory(root):
    result = {}
    for path in sorted(root.rglob("*")):
        if path.is_symlink() or not (path.is_dir() or path.is_file()):
            raise ValueError("unsupported recovery entry")
        if path.is_file() and path != root / "manifest.json":
            result[path.relative_to(root).as_posix()] = digest(path)
    return result


def copy_state(source, destination):
    source = Path(source)
    if source.is_symlink():
        raise ValueError("symlink state")
    if source.is_dir():
        inventory(source)
        shutil.copytree(source, destination)
    elif source.is_file():
        shutil.copyfile(source, destination)
    else:
        raise ValueError("missing state")
    for p in [destination, *destination.rglob("*")] if destination.is_dir() else [destination]:
        p.chmod(0o700 if p.is_dir() else 0o600)


def postgres_env(dsn):
    """Use parsed libpq connection parameters; never expose a DSN in argv."""
    from psycopg.conninfo import conninfo_to_dict
    params = conninfo_to_dict(dsn)
    allowed = {"host":"PGHOST","hostaddr":"PGHOSTADDR","port":"PGPORT",
               "dbname":"PGDATABASE","user":"PGUSER","password":"PGPASSWORD",
               "sslmode":"PGSSLMODE","sslrootcert":"PGSSLROOTCERT",
               "sslcert":"PGSSLCERT","sslkey":"PGSSLKEY",
               "channel_binding":"PGCHANNELBINDING","connect_timeout":"PGCONNECT_TIMEOUT",
               "passfile":"PGPASSFILE","sslcrl":"PGSSLCRL"}
    if set(params) - set(allowed) or not params.get("dbname") or not params.get("host"):
        raise ValueError("unsupported recovery connection")
    if params.get("sslmode",os.environ.get("PGSSLMODE")) != "verify-full":
        raise ValueError("verified TLS required")
    env = {k:v for k,v in os.environ.items() if not k.startswith("PG") or k in allowed.values()}
    env.update({allowed[k]:v for k,v in params.items()})
    env["PGSSLMODE"]="verify-full"
    return env


def capture(root, dsn, journal, notifications, mail):
    root = Path(root)
    root.mkdir(mode=0o700)
    try:
        # PGDATABASE is passed through the environment, not process arguments.
        subprocess.run(["pg_dump", "--format=custom", "--no-owner", "--no-acl",
                        "--file="+str(root/"bnb.dump")], check=True,
                       env=postgres_env(dsn), stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        (root/"bnb.dump").chmod(0o600)
        snapshot(journal, root/"messenger.db")
        copy_state(notifications, root/"notifications")
        copy_state(mail, root/"mail")
        manifest = dict(schema="bnb-communication-recovery/v1",
                        captured=int(time.time()), files=inventory(root))
        with (root/"manifest.json").open("x") as stream:
            json.dump(manifest, stream, sort_keys=True)
        (root/"manifest.json").chmod(0o600)
        return digest(root/"manifest.json")
    except BaseException:
        shutil.rmtree(root)
        raise


def verify(root, expected):
    root = Path(root)
    manifest_path = root/"manifest.json"
    if manifest_path.is_symlink() or digest(manifest_path) != expected:
        raise ValueError("recovery manifest mismatch")
    manifest = json.loads(manifest_path.read_text())
    if manifest.get("schema") != "bnb-communication-recovery/v1" or manifest.get("files") != inventory(root):
        raise ValueError("recovery inventory mismatch")
    if {p.name for p in root.iterdir()} != set(NAMES) | {"manifest.json"}:
        raise ValueError("incomplete recovery set")
    return manifest


def restore(root, expected, target, dsn):
    """Restore to NEW isolated state paths and a separately provisioned empty DB."""
    import psycopg
    root, target = Path(root), Path(target)
    verify(root, expected)
    with psycopg.connect(dsn) as db:
        if db.execute("SELECT count(*) FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname NOT IN ('pg_catalog','information_schema') AND n.nspname NOT LIKE 'pg_toast%' AND c.relkind IN ('r','p','v','m','S','f')").fetchone()[0]:
            raise ValueError("restore database is not empty")
    target.mkdir(mode=0o700)
    try:
        for name in NAMES[1:]:
            copy_state(root/name,target/name)
        import sqlite3
        with sqlite3.connect(target/"messenger.db") as db:
            if db.execute("PRAGMA integrity_check").fetchall()!=[("ok",)]:
                raise ValueError("invalid restored journal")
        # Explicit database name selects direct restore mode; TLS and secrets remain in env.
        subprocess.run(["pg_restore","--exit-on-error","--single-transaction",
                        "--no-owner","--no-acl","--dbname="+postgres_env(dsn)["PGDATABASE"],str(root/"bnb.dump")],
                       env=postgres_env(dsn), check=True, stdout=subprocess.DEVNULL, stderr=subprocess.PIPE)
        return target
    except subprocess.CalledProcessError as exc:
        shutil.rmtree(target)
        # Never print SQL, identifiers, connection strings or raw stderr.
        detail = (exc.stderr or b"").lower()
        category = next((label for needle,label in ((b"permission denied","permission"),(b"already exists","object-conflict"),(b"connection","connection"),(b"certificate","tls"),(b"unsupported version","archive-version"),(b"does not exist","missing-dependency")) if needle in detail),"unclassified")
        raise RuntimeError(f"POSTGRES_RESTORE_FAILED:{category}:exit={exc.returncode}") from None
    except BaseException:
        shutil.rmtree(target)
        raise



def reconcile_journal(restored, authoritative, expected, now=None):
    """Apply irreversible state from an independently pinned, newer journal.

    Both stores must remain offline. The authoritative copy must be retained
    outside the rollback set. This does not replace current chain and Identity
    authorization or provider receipt reconciliation before activation.
    """
    import sqlite3
    from messenger_journal import Journal, Conflict, RETENTION_SECONDS, cancel_private_notices
    restored, authoritative = Path(restored), Path(authoritative)
    if restored.resolve() == authoritative.resolve() or authoritative.is_symlink():
        raise ValueError("independent recovery authority required")
    if digest(authoritative) != expected:
        raise ValueError("authoritative journal digest mismatch")
    now = int(time.time()) if now is None else now
    with sqlite3.connect(authoritative.resolve().as_uri()+"?mode=ro&immutable=1", uri=True) as src:
        src.row_factory = sqlite3.Row
        if src.execute("PRAGMA integrity_check").fetchall()[0][0] != "ok":
            raise ValueError("invalid authoritative journal")
        with Journal(restored).tx() as db:
            # A missing or divergent row is not evidence of permission to
            # resurrect it. Fail the entire reconciliation transaction.
            for row in db.execute("SELECT * FROM envelope").fetchall():
                key = (row["context"], row["actor"], row["client_id"])
                current = src.execute("SELECT * FROM envelope WHERE context=? AND actor=? AND client_id=?", key).fetchone()
                if current is None or any(current[k] != row[k] for k in ("peer","digest","created")):
                    raise Conflict("unreconciled recovery envelope")
                if row["canonical_id"] is not None and current["canonical_id"] != row["canonical_id"]:
                    raise Conflict("divergent canonical commitment")
                if current["deleted"] is not None or row["created"] <= now-RETENTION_SECONDS:
                    deleted = current["deleted"] if current["deleted"] is not None else now
                    db.execute("UPDATE envelope SET payload=NULL,deleted=COALESCE(deleted,?) WHERE context=? AND actor=? AND client_id=?", (deleted,*key))
                    cancel_private_notices(db,row["canonical_id"])
            for row in db.execute("SELECT * FROM notice WHERE state='pending'").fetchall():
                current = src.execute("SELECT * FROM notice WHERE event_id=? AND channel=?", (row["event_id"],row["channel"])).fetchone()
                if current is None or current["recipient"] != row["recipient"]:
                    raise Conflict("unreconciled recovery notice")
                if current["state"] != "pending":
                    db.execute("UPDATE notice SET state=?,receipt=?,lease_until=0,lease_token=NULL WHERE event_id=? AND channel=? AND state='pending'", (current["state"],current["receipt"],row["event_id"],row["channel"]))
                else:
                    db.execute("UPDATE notice SET lease_until=0,lease_token=NULL WHERE event_id=? AND channel=?", (row["event_id"],row["channel"]))
            # Preserve withdrawn consent; restoration cannot re-enable it.
            tables = {row[0] for row in src.execute("SELECT name FROM sqlite_master WHERE type='table'")}
            if "preference" in tables:
                for row in src.execute("SELECT subject,notifications,mail FROM preference"):
                    db.execute("INSERT INTO preference VALUES(?,?,?) ON CONFLICT(subject) DO UPDATE SET notifications=min(preference.notifications,excluded.notifications),mail=min(preference.mail,excluded.mail)", tuple(row))
    return restored


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("operation",choices=["capture","restore","reconcile"])
    parser.add_argument("archive")
    parser.add_argument("--quiesced",action="store_true",required=True)
    parser.add_argument("--expected")
    parser.add_argument("--target")
    parser.add_argument("--authoritative")
    parser.add_argument("--authoritative-sha256")
    args=parser.parse_args()
    try:
        if args.operation=="capture":
            print(capture(args.archive,os.environ["BNB_DATABASE_URL"],os.environ["MESSENGER_DB"],
                          os.environ["BNB_NOTIFICATIONS_STATE"],os.environ["BNB_MAIL_STATE"]))
        elif args.operation=="reconcile":
            reconcile_journal(args.target,args.authoritative,args.authoritative_sha256)
            print("JOURNAL_RECONCILED_CURRENT_AUTHORITY_AND_PROVIDER_CHECKS_REQUIRED")
        else:
            restore(args.archive,args.expected,args.target,os.environ["BNB_RESTORE_DATABASE_URL"])
            print("RESTORED_ISOLATED_RECONCILIATION_REQUIRED")
    except Exception:
        raise SystemExit("COMMUNICATION_RECOVERY_FAILED") from None


if __name__=="__main__":
    main()
