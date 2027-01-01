"""PB-R05 PostgreSQL runtime, versioned schema and independent restore fence.

One application authority serializes canonical transactions across connections.
No request can select a database, schema, SQL string, or recovery checkpoint.
"""
from contextlib import contextmanager
from hashlib import sha256
import fcntl
import ipaddress
import json
import os
from pathlib import Path
import re
import secrets
import stat
import threading
import time

import psycopg
from psycopg.conninfo import conninfo_to_dict
from puffbuddies.storage.runtime import RuntimeStore
from puffbuddies.domain.repositories import StoredRecord, InvalidRecord, VersionConflict
from puffbuddies.domain.types import LifecycleState, ProfileId
from puffbuddies.domain.state_machines import Authority, lifecycle_transition
from puffbuddies.domain.profiles import load_profile, persist_profile
from puffbuddies.persistence.revocation import next_revocation, purge_subject, deletion_plan
from dataclasses import replace

LOCK_ID=420050420
MIGRATION_DIR=Path(__file__).resolve().parent.parent/"persistence"/"postgres"
MIGRATIONS=("001_initial.sql","002_indexes.sql","003_notifications.sql","004_reviews.sql","005_subscriptions.sql")
HEX=re.compile(r"^[0-9a-f]{64}$")

class RecoveryDenied(RuntimeError):
    pass

def connect(dsn,*,allow_local=False):
    if not isinstance(dsn,str) or not dsn or len(dsn)>4096:
        raise ValueError("database configuration required")
    options=conninfo_to_dict(dsn)
    if set(options)-{"host","port","dbname","user","password","sslmode","sslrootcert","channel_binding","connect_timeout"}:
        raise ValueError("unsupported database options")
    host=options.get("host","")
    if not host or not options.get("dbname") or not options.get("user") or "," in host or "/" in host:
        raise ValueError("explicit private database binding required")
    mode=options.get("sslmode")
    if mode!="verify-full":
        if not allow_local or mode!="disable" or not ipaddress.ip_address(host).is_loopback:
            raise ValueError("verified database TLS required")
    return psycopg.connect(dsn,connect_timeout=5,autocommit=True,prepare_threshold=None,
                          application_name="puffbuddies-backend")

class Fence:
    """Independent durable, operator-protected recovery watermark.

    Store outside the database and its backup/restore lifecycle. An uncertain
    commit or older snapshot is denied, never silently re-authorized.
    """
    def __init__(self,directory):
        p=Path(directory)
        if not p.is_absolute() or p.is_symlink() or not p.is_dir() or stat.S_IMODE(p.stat().st_mode)!=0o700:
            raise ValueError("private independent 0700 fence directory required")
        self.dir=p
        self.path=p/"postgres-recovery-head.json"
        self.lock=p/"postgres-recovery.lock"

    @contextmanager
    def exclusive(self):
        fd=os.open(self.lock,os.O_CREAT|os.O_RDWR|os.O_NOFOLLOW,0o600)
        try:
            s=os.fstat(fd)
            if not stat.S_ISREG(s.st_mode) or stat.S_IMODE(s.st_mode)!=0o600:
                raise RecoveryDenied("invalid recovery lock")
            until=time.monotonic()+8
            while True:
                try:
                    fcntl.flock(fd,fcntl.LOCK_EX|fcntl.LOCK_NB)
                    break
                except BlockingIOError:
                    if time.monotonic()>=until:raise RecoveryDenied("recovery lock unavailable")
                    time.sleep(.025)
            yield
        finally:
            os.close(fd)

    def read(self,*,missing_ok=False):
        try:
            fd=os.open(self.path,os.O_RDONLY|os.O_NOFOLLOW)
        except FileNotFoundError:
            if missing_ok:return None
            raise RecoveryDenied("independent recovery watermark missing") from None
        with os.fdopen(fd,"rb") as f:
            s=os.fstat(f.fileno())
            if not stat.S_ISREG(s.st_mode) or stat.S_IMODE(s.st_mode)!=0o600:
                raise RecoveryDenied("invalid recovery watermark")
            raw=f.read(4097)
        try:
            v=json.loads(raw)
            if len(raw)>4096 or set(v)!={"identity","revision","token"} or not HEX.fullmatch(v["identity"]) or not HEX.fullmatch(v["token"]) or type(v["revision"]) is not int or v["revision"]<0:
                raise ValueError()
            return (v["identity"],v["revision"],v["token"])
        except (ValueError,TypeError,KeyError):
            raise RecoveryDenied("invalid recovery watermark") from None

    def write(self,head):
        name=self.dir/(".head-"+secrets.token_hex(16))
        fd=os.open(name,os.O_CREAT|os.O_EXCL|os.O_WRONLY|os.O_NOFOLLOW,0o600)
        try:
            with os.fdopen(fd,"wb") as f:
                f.write(json.dumps(dict(zip(("identity","revision","token"),head)),sort_keys=True).encode())
                f.flush()
                os.fsync(f.fileno())
            os.replace(name,self.path)
            d=os.open(self.dir,os.O_DIRECTORY)
            try:os.fsync(d)
            finally:os.close(d)
        finally:
            if name.exists():name.unlink()

class TransactionConnection:
    """Private compatibility bridge for the existing bounded repository SQL.

    All SQL text is fixed application source; only bound values come from users.
    No SQLite-specific commands are allowed through this bridge.
    """
    def __init__(self,store):
        self.store=store
    def execute(self,statement,params=()):
        if not self.store.active:
            raise RuntimeError("canonical database operation requires transaction")
        command=statement.lstrip().split(None,1)[0].upper()
        if command not in {"SELECT","INSERT","UPDATE","DELETE"}:
            raise RuntimeError("unsupported canonical operation")
        result=self.store.conn.execute(statement.replace("?","%s"),params)
        if command!="SELECT" and result.rowcount!=0:self.store.dirty=True
        return result

class PostgresStore(RuntimeStore):
    def __init__(self,dsn,directory,*,allow_local=False,initialize=False,migrate=False):
        self.dsn=dsn
        self.allow_local=allow_local
        self.lock=threading.RLock()
        self.fence=Fence(directory)
        self.conn=None
        self.active=False
        self.dirty=False
        self.db=TransactionConnection(self)
        try:
            with self.lock,self.fence.exclusive():
                self._ensure_connection()
                with self.conn.transaction():
                    self._setup()
                    exists=self.conn.execute("SELECT to_regnamespace('puffbuddies') IS NOT NULL").fetchone()[0]
                    old=self.fence.read(missing_ok=True)
                    if not exists:
                        if not initialize or old is not None:
                            raise RecoveryDenied("explicit initialization of empty database required")
                        self._migrate(0)
                        head=(secrets.token_hex(32),0,secrets.token_hex(32))
                        self.conn.execute("INSERT INTO recovery_head VALUES(1,%s,%s,%s)",head)
                        self.fence.write(head)
                    else:
                        if initialize:raise RecoveryDenied("database already initialized")
                        head=self._head()
                        if old!=head:raise RecoveryDenied("database recovery head mismatch")
                        current=self._schema_version()
                        if current!=len(MIGRATIONS):
                            if not migrate:raise RecoveryDenied("explicit schema migration required")
                            self._migrate(current)
                            self._publish_head(head)
        except BaseException:
            self.close()
            raise

    def _ensure_connection(self):
        if self.conn is None or self.conn.closed:
            self.conn=connect(self.dsn,allow_local=self.allow_local)
        # A failed socket is not retried mid-transaction. The next independent
        # transaction reconnects and verifies the external recovery head.

    def _setup(self):
        self.conn.execute("SET LOCAL search_path TO puffbuddies, pg_catalog")
        self.conn.execute("SET LOCAL lock_timeout TO '5s'")
        self.conn.execute("SET LOCAL statement_timeout TO '15s'")
        self.conn.execute("SELECT pg_advisory_xact_lock(%s)",(LOCK_ID,))

    @staticmethod
    def _migration(index):
        raw=(MIGRATION_DIR/MIGRATIONS[index-1]).read_bytes()
        return raw.decode(),sha256(raw).hexdigest()

    def _schema_version(self):
        rows=self.conn.execute("SELECT version,digest FROM schema_migrations ORDER BY version").fetchall()
        if not rows or len(rows)>len(MIGRATIONS):
            raise RecoveryDenied("unsupported schema history")
        for i,(version,digest) in enumerate(rows,1):
            if version!=i or digest!=self._migration(i)[1]:
                raise RecoveryDenied("schema migration checksum mismatch")
        return len(rows)

    def _migrate(self,current):
        for i in range(current+1,len(MIGRATIONS)+1):
            sql,digest=self._migration(i)
            # Static, repository-owned migrations only; no runtime SQL input.
            self.conn.execute(sql,prepare=False)
            self.conn.execute("INSERT INTO schema_migrations VALUES(%s,%s)",(i,digest))

    def _head(self):
        row=self.conn.execute("SELECT identity,revision,token FROM recovery_head WHERE singleton=1").fetchone()
        if row is None:raise RecoveryDenied("database recovery identity missing")
        return tuple(row)

    def _publish_head(self,head):
        new=(head[0],head[1]+1,secrets.token_hex(32))
        if self.conn.execute("UPDATE recovery_head SET revision=%s,token=%s WHERE singleton=1 AND identity=%s AND revision=%s AND token=%s",
                             (new[1],new[2],*head)).rowcount!=1:
            raise RecoveryDenied("concurrent recovery head")
        # Advance independent watermark before commit. On uncertain commit,
        # preserve the higher fence and deny stale recovery; never rewind it.
        self.fence.write(new)

    @contextmanager
    def transaction(self):
        with self.lock,self.fence.exclusive():
            if self.active:raise RuntimeError("nested canonical transaction")
            try:
                self._ensure_connection()
                with self.conn.transaction():
                    self._setup()
                    head=self._head()
                    if self.fence.read()!=head:raise RecoveryDenied("stale or divergent recovery head")
                    if self._schema_version()!=len(MIGRATIONS):raise RecoveryDenied("schema version changed")
                    self.active=True
                    self.dirty=False
                    try:
                        yield self
                        if self.dirty:self._publish_head(head)
                    finally:self.active=False
            except psycopg.OperationalError:
                if self.conn is not None:self.conn.close()
                self.conn=None
                raise

    def close(self):
        with self.lock:
            if self.conn is not None:
                self.conn.close()
                self.conn=None

    def healthy(self):
        with self.transaction():
            return self.db.execute("SELECT 1").fetchone()==(1,)

    def put(self,table,key,values,*,expected_version):
        spec=self.spec(table)
        if not values or set(values)!=spec.fields or set(values)&spec.forbidden_fields:
            raise InvalidRecord("exact canonical schema required")
        if not isinstance(key,str) or not 1<=len(key)<=512:
            raise InvalidRecord("bounded canonical key required")
        retained=self.get(table,key) if table=="safety" and expected_version is not None else None
        for field in ("profile_id","left_profile_id","right_profile_id","subject_profile_id","actor_profile_id"):
            if field in values and not self.exists(str(values[field])):
                # Purpose-limited existing safety cases can still be reviewed
                # after ordinary deletion, but their participants cannot change.
                if retained is None or retained.values.get(field)!=values[field]:
                    raise InvalidRecord("unknown or deleted canonical subject")
        if retained is not None and any(retained.values.get(k)!=values[k] for k in
               ("case_id","subject_profile_id","actor_profile_id","evidence_ref","evidence_digest","retention_reason")):
            raise InvalidRecord("protected safety evidence binding changed")
        if "profile_id" in values and table not in {"visibility","verification","entitlement"} and key!=values["profile_id"]:
            raise InvalidRecord("subject key mismatch")
        if table=="relationship" and key!=values["relationship_id"]:
            raise InvalidRecord("relationship key mismatch")
        if table=="safety" and key!=values["case_id"]:
            raise InvalidRecord("case key mismatch")
        raw=json.dumps(dict(values),allow_nan=False,separators=(",",":"),sort_keys=True)
        if len(raw)>65536:raise InvalidRecord("oversized canonical record")
        if expected_version is None:
            row=self.db.execute("INSERT INTO records VALUES(?,?,1,?) ON CONFLICT(tab,key) DO NOTHING RETURNING version",
                                (table,key,raw)).fetchone()
        else:
            row=self.db.execute("UPDATE records SET version=version+1,value=? WHERE tab=? AND key=? AND version=? RETURNING version",
                                (raw,table,key,expected_version)).fetchone()
        if row is None:raise VersionConflict("stale canonical record")
        return StoredRecord(table,key,row[0],json.loads(raw))

    def subject(self,session,*,allow_deleted=False):
        if allow_deleted:
            ref=sha256(("puffbuddies/session-subject/v1:"+session.subject_ref).encode()).hexdigest()
            row=self.db.execute("SELECT profile,upstream_generation,deleted FROM subjects WHERE subject=?",(ref,)).fetchone()
            if row and row[2]:
                if session.authority_generation<row[1]:raise PermissionError("stale subject session")
                return row[0]
        return super().subject(session)

    def reserve(self,*,session_ref,key,fingerprint,now_epoch):
        session=sha256(session_ref.encode()).hexdigest()
        key=sha256(key.encode()).hexdigest()
        with self.transaction():
            self.db.execute("DELETE FROM replay WHERE expires<=?",(now_epoch,))
            return self.db.execute("INSERT INTO replay VALUES(?,?,?,?) ON CONFLICT(session,key) DO NOTHING",
                                   (session,key,fingerprint,now_epoch+86400)).rowcount==1

    def cleanup(self,now):
        super().cleanup(now)
        self.process_deletions()

    def process_deletions(self,limit=20):
        if type(limit)is not int or not 1<=limit<=100:raise ValueError("bounded deletion batch")
        with self.transaction():
            # Capture pending states once, so an interrupted worker can resume
            # an in-progress deletion on the next independent transaction.
            rows=self.db.execute("SELECT key,value FROM records WHERE tab='lifecycle' AND value::jsonb->>'state' IN ('DELETE_REQUESTED','DELETION_IN_PROGRESS') ORDER BY key LIMIT ?",(limit,)).fetchall()
            for p,raw in rows:
                value=json.loads(raw)
                state=LifecycleState(value["state"])
                marker=self.marker(p)
                if marker.deletion_complete:raise RecoveryDenied("inconsistent deletion state")
                if state==LifecycleState.DELETE_REQUESTED:
                    state=lifecycle_transition(state,LifecycleState.DELETION_IN_PROGRESS,Authority.DELETION_PROCESSOR)
                    profile,pv=load_profile(self,ProfileId(p))
                    if profile is not None:
                        persist_profile(self,replace(profile,lifecycle=state),expected_version=pv)
                    self.put_current("lifecycle",p,{"profile_id":p,"state":state.value,"version":value["version"]+1})
                    self.advance(next_revocation(p,marker.generation,"DELETION_IN_PROGRESS"))
                    continue
                lifecycle_transition(state,LifecycleState.DELETION_COMPLETE,Authority.DELETION_PROCESSOR)
                peers=set()
                ordinary=[]
                for table in deletion_plan():
                    # SQL predicates target canonical subject fields, never
                    # substrings of opaque keys or free-form profile text.
                    for key,version,raw in self.db.execute(
                        "SELECT key,version,value FROM records WHERE tab=? AND (value::jsonb->>'profile_id'=? OR value::jsonb->>'left_profile_id'=? OR value::jsonb->>'right_profile_id'=?)",
                        (table,p,p,p)):
                        v=json.loads(raw)
                        ordinary.append(StoredRecord(table,key,version,v))
                        if table=="relationship":
                            peers.update(x for x in (v["left_profile_id"],v["right_profile_id"]) if x!=p)
                purge_subject(self,ordinary)
                self.db.execute("DELETE FROM private_media WHERE profile=?",(p,))
                # Only safety-owned evidence with explicit purpose-limited
                # retention is kept. Orphan evidence is removed.
                self.db.execute("DELETE FROM private_evidence WHERE profile=? AND NOT EXISTS (SELECT 1 FROM records WHERE tab='safety' AND value::jsonb->>'evidence_ref'=private_evidence.ref AND length(value::jsonb->>'retention_reason')>0)",(p,))
                for peer in sorted(peers):
                    if self.exists(peer):
                        pm=self.marker(peer)
                        self.advance(next_revocation(peer,pm.generation,"PEER_DELETED"))
                self.advance(next_revocation(p,marker.generation,"DELETION_COMPLETE",deletion_complete=True))

def main():
    import sys
    try:
        if len(sys.argv)!=2 or sys.argv[1] not in ("init","migrate"):
            raise ValueError("explicit init or migrate required")
        store=PostgresStore(os.environ["PB_DATABASE_URL"],os.environ["PB_DATABASE_FENCE_DIR"],
                           initialize=sys.argv[1]=="init",migrate=sys.argv[1]=="migrate")
        store.close()
        return 0
    except Exception:
        print("PuffBuddies database initialization/migration denied",file=sys.stderr)
        return 2

if __name__=="__main__":
    raise SystemExit(main())
