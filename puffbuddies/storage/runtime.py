"""Single-instance private SQLite runtime repository for PB-R04.

PostgreSQL deployment/migration and backup qualification belong to PB-R05.
The adapter implements canonical records, transactional CAS, opaque subject
binding, revocation generations and server-owned transport guard state.
"""
from contextlib import contextmanager
from pathlib import Path
import json
import os
import re
import secrets
import sqlite3
import stat
import threading
from hashlib import sha256
from puffbuddies.domain.repositories import StoredRecord, VersionConflict, InvalidRecord, UnknownCanonicalTable
from puffbuddies.persistence.schema import TABLES, DERIVED_ONLY
from puffbuddies.persistence.revocation import RevocationMarker

class RuntimeStore:
    def __init__(self, directory):
        p=Path(directory)
        if not p.is_absolute() or p.is_symlink() or not p.is_dir() or stat.S_IMODE(p.stat().st_mode)!=0o700:
            raise ValueError("absolute private 0700 state directory required")
        path=p/"backend.sqlite3"
        fd=os.open(path,os.O_CREAT|os.O_RDWR|os.O_NOFOLLOW,0o600)
        try:
            s=os.fstat(fd)
            if not stat.S_ISREG(s.st_mode) or stat.S_IMODE(s.st_mode)!=0o600:
                raise ValueError("private regular state database required")
        finally:
            os.close(fd)
        self.lock=threading.RLock()
        self.db=sqlite3.connect(path,timeout=5,isolation_level=None,check_same_thread=False)
        self.db.execute("PRAGMA busy_timeout=5000")
        self.db.execute("PRAGMA journal_mode=DELETE")
        self.db.execute("PRAGMA synchronous=FULL")
        self.db.execute("PRAGMA foreign_keys=ON")
        v=self.db.execute("PRAGMA user_version").fetchone()[0]
        if v not in (0,1):
            self.close()
            raise ValueError("unsupported backend storage version")
        self.db.executescript("""
        CREATE TABLE IF NOT EXISTS records(tab TEXT NOT NULL, key TEXT NOT NULL,
          version INTEGER NOT NULL CHECK(version>0), value TEXT NOT NULL, PRIMARY KEY(tab,key));
        CREATE TABLE IF NOT EXISTS subjects(subject TEXT PRIMARY KEY, profile TEXT UNIQUE NOT NULL,
          generation INTEGER NOT NULL CHECK(generation>0), upstream_generation INTEGER NOT NULL,
          reason TEXT NOT NULL, deleted INTEGER NOT NULL DEFAULT 0);
        CREATE TABLE IF NOT EXISTS replay(session TEXT NOT NULL,key TEXT NOT NULL,
          fingerprint TEXT NOT NULL, expires INTEGER NOT NULL, PRIMARY KEY(session,key));
        CREATE TABLE IF NOT EXISTS rate(session TEXT NOT NULL,route TEXT NOT NULL,
          bucket INTEGER NOT NULL,count INTEGER NOT NULL,PRIMARY KEY(session,route,bucket));
CREATE TABLE IF NOT EXISTS pb_reviews(
  id text PRIMARY KEY, case_id text NOT NULL, actor text NOT NULL,
  operation text NOT NULL, stamp bigint NOT NULL, reason text NOT NULL,
  CHECK(length(reason)<=600)
);
CREATE INDEX IF NOT EXISTS pb_case_history ON pb_reviews(case_id, stamp);
CREATE INDEX IF NOT EXISTS pb_report_rate ON pb_reviews(actor, operation, stamp);
        CREATE TABLE IF NOT EXISTS audit(request TEXT PRIMARY KEY, route TEXT NOT NULL,status INTEGER NOT NULL, stamp INTEGER NOT NULL);
        CREATE TABLE IF NOT EXISTS private_media(ref TEXT PRIMARY KEY, profile TEXT NOT NULL, mime TEXT NOT NULL, data BLOB NOT NULL);
        CREATE TABLE IF NOT EXISTS private_evidence(ref TEXT PRIMARY KEY, profile TEXT NOT NULL, data TEXT NOT NULL);
        CREATE TABLE IF NOT EXISTS settings(key TEXT PRIMARY KEY, value TEXT NOT NULL);
        """)
        self.db.execute("PRAGMA user_version=1")

    @contextmanager
    def transaction(self):
        with self.lock:
            self.db.execute("BEGIN IMMEDIATE")
            try:
                yield self
                self.db.execute("COMMIT")
            except BaseException:
                self.db.execute("ROLLBACK")
                raise

    def close(self):
        with self.lock:
            self.db.close()

    @staticmethod
    def spec(table):
        if table not in TABLES or table in DERIVED_ONLY:
            raise UnknownCanonicalTable(table)
        return TABLES[table]

    def get(self,table,key):
        self.spec(table)
        row=self.db.execute("SELECT version,value FROM records WHERE tab=? AND key=?",(table,key)).fetchone()
        return None if row is None else StoredRecord(table,key,row[0],json.loads(row[1]))

    def put(self,table,key,values,*,expected_version):
        spec=self.spec(table)
        if not values or set(values)-spec.fields or set(values)&spec.forbidden_fields:
            raise InvalidRecord("noncanonical record")
        existing=self.get(table,key)
        if (None if existing is None else existing.version)!=expected_version:
            raise VersionConflict("stale record")
        version=1 if existing is None else existing.version+1
        raw=json.dumps(dict(values),allow_nan=False,separators=(",",":"),sort_keys=True)
        if len(raw)>65536:
            raise InvalidRecord("oversized canonical record")
        self.db.execute("INSERT INTO records VALUES(?,?,?,?) ON CONFLICT(tab,key) DO UPDATE SET version=excluded.version,value=excluded.value",(table,key,version,raw))
        return StoredRecord(table,key,version,json.loads(raw))

    def delete(self,table,key,*,expected_version):
        self.spec(table)
        if self.db.execute("DELETE FROM records WHERE tab=? AND key=? AND version=?",(table,key,expected_version)).rowcount!=1:
            raise VersionConflict("stale deletion")

    def rows(self,table,*,limit=1000,after=""):
        self.spec(table)
        return tuple(StoredRecord(table,k,v,json.loads(raw)) for k,v,raw in self.db.execute(
            "SELECT key,version,value FROM records WHERE tab=? AND key>? ORDER BY key LIMIT ?",(table,after,limit)))

    def notice_rows(self,recipient=None,*,pending=False,status=None,limit=100):
        if type(limit) is not int or not 1<=limit<=10000:raise ValueError("notice batch")
        if recipient is not None and not re.fullmatch(r"pb-[0-9a-f]{48}",recipient):raise ValueError("notice recipient")
        clauses=["tab=?"];args=["notification_event"]
        if recipient is not None:
            clauses.append("value LIKE ?");args.append('%"left_profile_id":"'+recipient+'"%')
        if pending:status="pending"
        if status is not None:
            if status not in ("pending","delivered","suppressed","retired"):raise ValueError("notice status")
            clauses.append("value LIKE ?");args.append('%"status":"'+status+'"%')
        args.append(limit)
        return tuple(StoredRecord("notification_event",k,v,json.loads(raw)) for k,v,raw in self.db.execute(
            "SELECT key,version,value FROM records WHERE "+" AND ".join(clauses)+" ORDER BY key LIMIT ?",tuple(args)))
    def notice_case(self,case,row):
        if not getattr(self,"notification_enabled",False):return
        import time
        from puffbuddies.domain.notice_delivery import stage
        status=row.values["status"]
        recipients=[row.values["actor_profile_id"]]
        if status in ("RESTRICTED_PENDING_REVIEW","ACTIONED","APPEALED","CLOSED"):recipients.append(row.values["subject_profile_id"])
        for p in set(recipients):
            stage(self,p,"safety_update",row.key+":"+str(row.version),int(time.time()))

    def participant_pairs(self,profile,*,limit=50):
        if not isinstance(profile,str) or not re.fullmatch(r"pb-[0-9a-f]{48}",profile) or type(limit) is not int or not 1<=limit<=100:
            raise ValueError("bounded private participant query required")
        # Match only canonical pair keys for the authenticated participant. No
        # global relationship enumeration or directional intent disclosure.
        return tuple(StoredRecord("relationship",k,v,json.loads(raw)) for k,v,raw in self.db.execute(
            "SELECT key,version,value FROM records WHERE tab=? AND (key LIKE ? OR key LIKE ?) AND value LIKE ? ORDER BY key LIMIT ?",
            ("relationship","pair:"+profile+"|%","pair:%|"+profile,'%"state":"MATCHED"%',limit)))

    def subject(self,session,*,allow_deleted=False):
        ref=sha256(("puffbuddies/session-subject/v1:"+session.subject_ref).encode()).hexdigest()
        row=self.db.execute("SELECT profile,generation,upstream_generation,deleted FROM subjects WHERE subject=?",(ref,)).fetchone()
        if row is None:
            if self.db.execute("SELECT count(*) FROM subjects").fetchone()[0]>=10000:
                raise RuntimeError("local repository capacity")
            profile="pb-"+secrets.token_hex(24)
            self.db.execute("INSERT INTO subjects VALUES(?,?,?,?,?,0)",(ref,profile,max(1,session.authority_generation),session.authority_generation,"SESSION_BOUND"))
            return profile
        profile,gen,upstream,deleted=row
        if deleted and allow_deleted and session.authority_generation>=upstream:
            return profile
        if deleted or session.authority_generation<upstream:
            raise PermissionError("revoked subject")
        if session.authority_generation>upstream:
            self.db.execute("UPDATE subjects SET generation=?,upstream_generation=?,reason=? WHERE subject=?",(max(gen+1,session.authority_generation),session.authority_generation,"SESSION_CHANGED",ref))
        return profile

    def marker(self,profile):
        row=self.db.execute("SELECT generation,reason,deleted FROM subjects WHERE profile=?",(profile,)).fetchone()
        if row is None:
            raise PermissionError("unknown profile")
        return RevocationMarker(profile,row[0],row[1],bool(row[2]))

    def advance(self,marker):
        if self.db.execute("UPDATE subjects SET generation=?,reason=?,deleted=? WHERE profile=? AND generation=? AND deleted=0",
          (marker.generation,marker.reason,int(marker.deletion_complete),marker.subject_id,marker.generation-1)).rowcount!=1:
            raise VersionConflict("stale authority marker")

    def exists(self,profile):
        return self.db.execute("SELECT 1 FROM subjects WHERE profile=? AND deleted=0",(profile,)).fetchone() is not None

    def put_current(self,table,key,value):
        row=self.get(table,key)
        return self.put(table,key,value,expected_version=row.version if row else None)

    def setting(self,key,value=None):
        row=self.db.execute("SELECT value FROM settings WHERE key=?",(key,)).fetchone()
        if value is None:
            return None if row is None else row[0]
        self.db.execute("INSERT INTO settings VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value",(key,value))

    def allow(self,*,session_ref,route_id,now_epoch):
        session=sha256(session_ref.encode()).hexdigest()
        with self.transaction():
            self.db.execute("DELETE FROM rate WHERE bucket<?",(now_epoch//60-1,))
            b=now_epoch//60
            self.db.execute("INSERT INTO rate VALUES(?,?,?,1) ON CONFLICT(session,route,bucket) DO UPDATE SET count=rate.count+1",(session,route_id,b))
            n=self.db.execute("SELECT count FROM rate WHERE session=? AND route=? AND bucket=?",(session,route_id,b)).fetchone()[0]
            return n<=30

    def reserve(self,*,session_ref,key,fingerprint,now_epoch):
        session=sha256(session_ref.encode()).hexdigest()
        key=sha256(key.encode()).hexdigest()
        with self.transaction():
            self.db.execute("DELETE FROM replay WHERE expires<=?",(now_epoch,))
            return self.db.execute("INSERT OR IGNORE INTO replay VALUES(?,?,?,?)",(session,key,fingerprint,now_epoch+86400)).rowcount==1

    def record(self,*,request_id,route_id,status):
        import time
        with self.transaction():
            self.db.execute("INSERT INTO audit VALUES(?,?,?,?)",(request_id,route_id,status,int(time.time())))

    def cleanup(self,now):
        with self.transaction():
            self.db.execute("DELETE FROM replay WHERE expires<=?",(now,))
            self.db.execute("DELETE FROM rate WHERE bucket<?",(now//60-1,))
            self.db.execute("DELETE FROM audit WHERE stamp<?",(now-7*86400,))
            # Remove closed evidence and its private decision journal together.
            for (key,) in self.db.execute(
                "SELECT DISTINCT case_id FROM pb_reviews WHERE operation IN ('DISMISS','UPHOLD','REVERSE') AND stamp<? LIMIT 100",
                (now-90*86400,)).fetchall():
                case=self.get("safety",key)
                if case and case.values["status"]=="CLOSED":
                    self.db.execute("DELETE FROM private_evidence WHERE ref=?",(case.values["evidence_ref"],))
                    self.delete("safety",key,expected_version=case.version)
                    self.db.execute("DELETE FROM pb_reviews WHERE case_id=?",(key,))
            for row in self.notice_rows(limit=10000):
                if row.values["expires"]<=now:self.delete("notification_event",row.key,expected_version=row.version)
            # Expiry is evaluated again on every protected operation. The worker
            # proactively advances generations for persisted expired conclusions.
            for row in self.rows("eligibility_projection",limit=10000):
                v=row.values
                if v["decision"]=="ELIGIBLE" and v["expires_at"] is not None and v["expires_at"]<=now:
                    from puffbuddies.domain.eligibility_persistence import decode_eligibility_record,persist_eligibility
                    from puffbuddies.domain.eligibility_state import expire_if_due
                    from dataclasses import replace
                    from puffbuddies.domain.types import ProfileId
                    from puffbuddies.persistence.revocation import next_revocation
                    rec=decode_eligibility_record(row,profile_id=ProfileId(row.key))
                    expired=expire_if_due(rec,now_epoch=now)
                    persist_eligibility(self,replace(expired,sequence=rec.sequence+1),expected_version=row.version)
                    marker=self.marker(row.key)
                    if not marker.deletion_complete:
                        self.advance(next_revocation(row.key,marker.generation,"ELIGIBILITY_EXPIRED"))

    def healthy(self):
        with self.lock:
            return self.db.execute("SELECT 1").fetchone()==(1,)
