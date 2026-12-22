"""RM03 PostgreSQL deployment, migration and recovery controls.

Only explicit dedicated database targets. Application connections use trusted
server-owned tenant context, not an untrusted SQL client or public SQL proxy.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import shutil
import tempfile
from uuid import uuid4
from datetime import datetime, timezone
import psycopg
from psycopg.conninfo import conninfo_to_dict
from psycopg import sql

ROOT = Path(__file__).resolve().parent
PINS = {
    "0001_initial.up.sql": "574cae85529696768dd16f4e3b34e7bf6119b8a8",
    "0002_identity.up.sql": "74b5aefd08b9ccd8a438a8ae9e8bc0a3b0794ed3",
    "0003_retailer.up.sql": "c33a28e1537b4d60eda701a129db963157c85a2b",
    "0004_courier.up.sql": "f47bf4d9e018b697d2046ccb5f50eb76488e44cd",
    "0005_presence.up.sql": "d8c3621ab774e50a09d194401c358acfd0139083",
    "0006_order_commands.up.sql": "84a052cab09097ee0fcf1bcf48f5731c2273f3b1",
    "0007_dispatch.up.sql": "f17d7a601a15d4a5ea50a62af48985d8b069646a",
    "0007_private_console_cases.sql": "d5c8938098e51dfffd9b60c28dbb3ec1fda115dc",
    "0008_tracking.up.sql": "fcb96c9fbcc884faa536d33dcb2caf28ebd9f693",
    "0008_mobile_replay.sql": "56d30817e6b72210210c9e4f8f229b71441e9304",
    "0009_return_cases.up.sql": "a424315b1b46080412d7d7474875349cac037796",
    "0010_outbox.up.sql": "469ffe4445d6d754f6729bf27b63d2687570eac7",
    "0011_operations.up.sql": "566d82a89808a13e02818a66d7781557df61611a"
}
PINS["0012_rm03_integrity.up.sql"] = "319cd1de5684fdb858c7be610bdf7578bf2ee6e7"
PINS["0013_rm04_authority.up.sql"] = "844c55eaa14202a6845bb02385cc16b4693dd16d"
PINS["0014_rm05_integrity.up.sql"] = "f667deff120c5928c5d2663d7d7977237dd4ad75"
PINS["0015_rm06_compliance.up.sql"] = "182d48ab0918603bb7825ddc583c840aa9f831ba"
PINS["0016_rm07_financial.up.sql"] = "3005c65859cd8b2e956083b49fa1f3017701d9e3"
PINS["0017_rm10_arbitration.up.sql"] = "bb5d934f56d6f9ef9a69d01551a97e9ebadf2e2a"
FILES = tuple(PINS) + ("0018_rm11_privacy.up.sql","0019_rm14_native_nonces.up.sql")
PINS["0019_rm14_native_nonces.up.sql"] = "389b8212bf76d5f08ba875620208ca5bd75ad76d"
TABLES = frozenset("""tenants actors service_regions delivery_orders private_delivery_data
custody_evidence policy_evidence retention_audit identity_sessions role_grants access_audit
retailer_authorizations retailer_prepaid_evidence courier_credentials courier_region_presence
order_commands dispatch_offers dispatch_assignments console_cases console_case_events
location_permissions location_samples mobile_replay_receipts return_cases return_events
event_outbox event_receipts operation_audit instance_heartbeats
identity_devices identity_session_bindings wallet_consent_refs wallet_consent_nonces
lifecycle_control lifecycle_history compliance_receipts compliance_publications financial_claims financial_vault_claims financial_observations case_authority_receipts arbitration_links arbitration_observations privacy_actions native_request_nonces""".split())
ROLES = ("doobr_owner", "doobr_migrator", "doobr_runtime", "doobr_readonly", "doobr_identity_writer", "doobr_privacy_writer")
ALLOWED_DSN = frozenset({"host","port","dbname","user","password","sslmode","sslrootcert",
                         "channel_binding","connect_timeout","application_name"})

def target(dsn, expected, *, recovery=False):
    p = conninfo_to_dict(dsn)
    if set(p)-ALLOWED_DSN or not all(p.get(k) for k in ("host","dbname","user","sslrootcert")):
        raise ValueError("explicit TLS database target required")
    if p.get("sslmode")!="verify-full" or p.get("channel_binding")!="require":
        raise ValueError("verify-full TLS and SCRAM channel binding required")
    if not re.fullmatch(r"[A-Za-z0-9.-]+", p["host"]) or "," in p["host"] or p["host"].startswith("-"):
        raise ValueError("single DNS host required")
    if p["dbname"] != expected or not re.fullmatch(r"doobr(?:_[a-z0-9_]+)?",expected):
        raise ValueError("unapproved DOOBr database")
    if recovery != expected.startswith("doobr_recovery_"):
        raise ValueError("source/recovery target mismatch")
    if not Path(p["sslrootcert"]).is_file():
        raise ValueError("trusted CA certificate unavailable")
    p.setdefault("connect_timeout","10")
    if not 1<=int(p["connect_timeout"])<=30:
        raise ValueError("bounded connect timeout required")
    return p

def connect_checked(dsn, expected, *, recovery=False):
    p = target(dsn,expected,recovery=recovery)
    db = psycopg.connect(**p)
    try:
        with db.cursor() as c:
            c.execute("SELECT current_database(), ssl FROM pg_stat_ssl WHERE pid=pg_backend_pid()")
            if c.fetchone() != (expected,True):
                raise ValueError("wrong database or unencrypted connection")
        db.commit()
        return db
    except Exception:
        db.close()
        raise

def migration_plan():
    plan=[]
    for name in FILES:
        raw=(ROOT/"migrations"/name).read_bytes()
        if name in PINS:
            git=hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw,usedforsecurity=False).hexdigest()
            if git!=PINS[name]:
                raise ValueError("historical migration changed: "+name)
        text=raw.decode()
        # Retain original bytes and checksum. Remove only exact outer transaction
        # markers of the pinned legacy files, not PL/pgSQL BEGIN/END blocks.
        text="\n".join(l for l in text.splitlines() if l not in ("BEGIN;","COMMIT;"))
        plan.append((name,hashlib.sha256(raw).hexdigest(),text))
    return plan

def lock(c):
    c.execute("SELECT pg_advisory_xact_lock(4202303)")

def validate_catalog(c):
    c.execute("""SELECT relname,relrowsecurity,relforcerowsecurity,pg_get_userbyid(relowner)
                 FROM pg_class JOIN pg_namespace ON relnamespace=pg_namespace.oid
                 WHERE nspname='doobr_private' AND relkind='r'""")
    rows={name:(rls,force,owner) for name,rls,force,owner in c.fetchall()}
    if set(rows)!=TABLES|{"schema_migrations"} or any(rows[t]!=(True,True,"doobr_owner") for t in TABLES):
        raise ValueError("unexpected schema ownership or tenant RLS")
    if rows["schema_migrations"][2]!="doobr_owner":
        raise ValueError("migration ledger ownership mismatch")
    c.execute("""SELECT tablename, count(*) FROM pg_policies WHERE schemaname='doobr_private'
                 AND qual LIKE '%doobr.tenant_id%' AND with_check LIKE '%doobr.tenant_id%'
                 GROUP BY tablename""")
    if dict(c.fetchall())!={t:1 for t in TABLES}:
        raise ValueError("tenant policy inventory mismatch")
    c.execute("SELECT extversion FROM pg_extension WHERE extname='postgis'")
    version=c.fetchone()
    if not version or not version[0].startswith("3."):
        raise ValueError("PostGIS 3 required")
    c.execute("SELECT ST_Covers(ST_GeomFromText('POLYGON((0 0,2 0,2 2,0 2,0 0))',4326),ST_SetSRID(ST_Point(1,1),4326))")
    if c.fetchone()!=(True,):
        raise ValueError("PostGIS geometry unavailable")

def verify_ledger(c, plan):
    c.execute("SELECT version,checksum FROM doobr_private.schema_migrations")
    if dict(c.fetchall()) != {name:digest for name,digest,_ in plan}:
        raise ValueError("migration ledger incomplete or divergent")

def validate_role(c, role):
    c.execute("""SELECT rolcanlogin,rolsuper,rolcreatedb,rolcreaterole,rolreplication,rolbypassrls
                 FROM pg_roles WHERE rolname=%s""",(role,))
    if c.fetchone()!=(False,False,False,False,False,False):
        raise ValueError("unsafe group role")
    c.execute("""SELECT pg_has_role(%s,'doobr_owner','MEMBER'),
                 pg_has_role(%s,'doobr_migrator','MEMBER')""",(role,role))
    if role in ("doobr_runtime","doobr_readonly","doobr_identity_writer","doobr_privacy_writer") and c.fetchone()!=(False,False):
        raise ValueError("runtime can assume migration authority")

def provision(db):
    with db.cursor() as c:
        c.execute((ROOT/"roles.sql").read_text())
        c.execute(sql.SQL("GRANT CREATE ON DATABASE {} TO doobr_owner").format(sql.Identifier(db.info.dbname)))
    db.commit()

def migrate(db):
    plan=migration_plan()
    with db.transaction():
        with db.cursor() as c:
            lock(c)
            # Admin provisions the extension and group roles; migrator assumes the
            # non-login owner so all tables, sequences and trigger functions share ownership.
            for role in ROLES:
                validate_role(c,role)
            c.execute("SET LOCAL ROLE doobr_owner")
            c.execute("SELECT to_regclass('doobr_private.schema_migrations')")
            has_ledger=c.fetchone()[0] is not None
            applied={}
            if has_ledger:
                c.execute("SELECT version,checksum FROM doobr_private.schema_migrations")
                applied=dict(c.fetchall())
            c.execute("""SELECT count(*) FROM pg_class JOIN pg_namespace ON relnamespace=pg_namespace.oid
                         WHERE nspname='doobr_private' AND relkind='r'""")
            count=c.fetchone()[0]
            if not applied and count:
                raise ValueError("untracked legacy schema; independent inventory/adoption required")
            expected={name:digest for name,digest,_ in plan}
            if applied != dict(list(expected.items())[:len(applied)]):
                raise ValueError("migration history is not a verified prefix")
            if not applied:
                c.execute("CREATE SCHEMA IF NOT EXISTS doobr_private AUTHORIZATION doobr_owner")
            for name,digest,body in plan:
                if name in applied:
                    continue
                c.execute(body,prepare=False)
                c.execute("INSERT INTO doobr_private.schema_migrations(version,checksum) VALUES(%s,%s)",(name,digest))
            c.execute((ROOT/"grants.sql").read_text())
            verify_ledger(c,plan)
            validate_catalog(c)

def runtime_connector(dsn, expected, *, readonly=False, identity_writer=False, privacy_writer=False):
    if sum((readonly,identity_writer,privacy_writer))>1:
        raise ValueError("conflicting database roles")
    role="doobr_privacy_writer" if privacy_writer else "doobr_identity_writer" if identity_writer else "doobr_readonly" if readonly else "doobr_runtime"
    target(dsn,expected)
    def connect():
        db=connect_checked(dsn,expected)
        try:
            with db.cursor() as c:
                c.execute("""SELECT rolsuper,rolcreatedb,rolcreaterole,rolreplication,rolbypassrls,
                             pg_has_role(session_user,'doobr_owner','MEMBER'),
                             pg_has_role(session_user,'doobr_migrator','MEMBER'),
                             pg_has_role(session_user,%s,'MEMBER'),
                             pg_has_role(session_user,'doobr_identity_writer','MEMBER'),
                             pg_has_role(session_user,'doobr_runtime','MEMBER'),
                             pg_has_role(session_user,'doobr_readonly','MEMBER'),
                             pg_has_role(session_user,'doobr_privacy_writer','MEMBER')
                             FROM pg_roles WHERE rolname=session_user""",(role,))
                if c.fetchone()!=(False,False,False,False,False,False,False,True,identity_writer,not readonly and not identity_writer and not privacy_writer,readonly,privacy_writer):
                    raise ValueError("unsafe runtime login")
                c.execute(sql.SQL("SET ROLE {}").format(sql.Identifier(role)))
                c.execute("SET statement_timeout = '15s'")
                c.execute("SET lock_timeout = '5s'")
                c.execute("SET idle_in_transaction_session_timeout = '20s'")
                validate_role(c,role)
                verify_ledger(c,migration_plan())
            db.commit()
            return db
        except Exception:
            db.close()
            raise
    return connect

def pg_env(dsn,expected,*,recovery=False):
    p=target(dsn,expected,recovery=recovery)
    env={k:v for k,v in os.environ.items() if not k.startswith("PG")}
    env.update({("PGDATABASE" if k=="dbname" else "PG"+k.upper()):v for k,v in p.items()})
    env["PGOPTIONS"]="-c statement_timeout=0"
    return env

def check_client_versions(db):
    """Reject newer-client restore SQL and incompatible major versions."""
    major=db.info.server_version//10000
    for tool in ("pg_dump","pg_restore"):
        output=subprocess.check_output([tool,"--version"],text=True).strip()
        match=re.search(r"PostgreSQL\) (\d+)(?:\.|\s|$)",output)
        if not match or int(match[1])!=major:
            raise ValueError("PostgreSQL backup/restore client must match server major")

def command(args, env=None):
    subprocess.run(args,env=env,check=True,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)

def pipe_commands(producer,consumer,*,producer_env=None,consumer_env=None):
    """No unencrypted spool file, and both process exit statuses are mandatory."""
    with subprocess.Popen(producer,env=producer_env,stdout=subprocess.PIPE,stderr=subprocess.DEVNULL) as src:
        try:
            with subprocess.Popen(consumer,env=consumer_env,stdin=src.stdout,
                                  stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL) as sink:
                src.stdout.close()
                downstream=sink.wait()
            upstream=src.wait()
            if upstream or downstream:
                raise ValueError("private backup pipeline failed")
        finally:
            if src.poll() is None:
                src.kill()
                src.wait()

def sha(path):
    with open(path,"rb") as f:
        return hashlib.file_digest(f,"sha256").hexdigest()

def backup(dsn, expected, recipient, destination):
    target(dsn,expected)
    dest=Path(destination)
    if not dest.is_dir() or dest.is_symlink() or dest.stat().st_mode&0o077 or not Path(recipient).is_file() or Path(recipient).is_symlink():
        raise ValueError("approved private destination and recipient required")
    with connect_checked(dsn,expected) as db, db.cursor() as c:
        check_client_versions(db)
        verify_ledger(c,migration_plan())
        validate_catalog(c)
    env=pg_env(dsn,expected)
    with tempfile.TemporaryDirectory() as tmp:
        encrypted=Path(tmp)/"backup.age"
        pipe_commands(["pg_dump","--format=custom","--schema=doobr_private","--no-owner","--no-acl"],
                      ["age","-R",str(recipient),"-o",str(encrypted)],producer_env=env)
        if not encrypted.is_file() or not encrypted.stat().st_size:
            raise ValueError("encrypted backup unavailable")
        name="doobr-"+datetime.now(timezone.utc).strftime("%Y%m%dT%H%M%SZ")+"-"+uuid4().hex
        checksum=sha(encrypted)
        # Exclusive files: no overwrite even if two backups start together.
        fd=os.open(dest/(name+".age"),os.O_WRONLY|os.O_CREAT|os.O_EXCL,0o600)
        with os.fdopen(fd,"wb") as f, encrypted.open("rb") as source:
            shutil.copyfileobj(source,f)
            f.flush()
            os.fsync(f.fileno())
        fd=os.open(dest/(name+".sha256"),os.O_WRONLY|os.O_CREAT|os.O_EXCL,0o600)
        with os.fdopen(fd,"wb") as f:
            f.write((checksum+"\n").encode())
            f.flush()
            os.fsync(f.fileno())
        return name

def restore(dsn,expected,backup_file,identity,checksum_file):
    target(dsn,expected,recovery=True)
    expected_hash=Path(checksum_file).read_text().strip()
    key=Path(identity)
    if not key.is_file() or key.is_symlink() or key.stat().st_mode&0o077:
        raise ValueError("private recovery identity required")
    if not re.fullmatch(r"[0-9a-f]{64}",expected_hash) or sha(backup_file)!=expected_hash:
        raise ValueError("backup checksum mismatch")
    env=pg_env(dsn,expected,recovery=True)
    with connect_checked(dsn,expected,recovery=True) as db, db.cursor() as c:
        check_client_versions(db)
        c.execute("SELECT pg_advisory_xact_lock(4202304)")
        c.execute("SELECT EXISTS(SELECT FROM pg_namespace WHERE nspname IN ('doobr_private','doobr_staging'))")
        if c.fetchone()!=(False,):
            raise ValueError("recovery schema is not empty")
        with tempfile.TemporaryDirectory() as tmp:
            # Stage ciphertext only. Authenticate the entire stream before opening
            # the restoring transaction; a wrong key or damaged final chunk cannot
            # leave partial restored data. Private temp directory prevents replacement.
            staged=Path(tmp)/"recovery.age"
            with open(staged,"xb") as out,open(backup_file,"rb") as src:
                shutil.copyfileobj(src,out)
            if sha(staged)!=expected_hash:
                raise ValueError("backup changed during staging")
            decrypt=["age","--decrypt","-i",str(identity),str(staged)]
            command(decrypt)
            pipe_commands(decrypt,["pg_restore","--exit-on-error","--single-transaction","--no-owner","--no-acl",
                     "--role=doobr_owner","--dbname",expected],consumer_env=env)
        c.execute("SET LOCAL ROLE doobr_owner")
        verify_ledger(c,migration_plan())
        validate_catalog(c)
        c.execute((ROOT/"grants.sql").read_text())

def main():
    parser=argparse.ArgumentParser()
    parser.add_argument("action",choices=("provision","migrate","backup","restore"))
    action=parser.parse_args().action
    try:
        if action=="restore":
            restore(os.environ["RESTORE_DATABASE_URL"],os.environ["DOOBR_RECOVERY_DATABASE_NAME"],
                    os.environ["BACKUP_FILE"],os.environ["BACKUP_IDENTITY_FILE"],os.environ["BACKUP_CHECKSUM_FILE"])
        else:
            dsn,db=os.environ["DATABASE_URL"],os.environ["DOOBR_DATABASE_NAME"]
            if action=="backup":
                print(backup(dsn,db,os.environ["BACKUP_ENCRYPTION_KEY_FILE"],os.environ["BACKUP_DESTINATION"]))
            else:
                with connect_checked(dsn,db) as conn:
                    (provision if action=="provision" else migrate)(conn)
        print("DOOBr "+action+" completed")
    except Exception as exc:
        # Never print connection strings or raw database errors into operator logs.
        raise SystemExit("DOOBr "+action+" failed ("+type(exc).__name__+")") from None
if __name__=="__main__":
    main()
