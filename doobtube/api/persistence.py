"""Transaction-safe SQLite (isolated) and PostgreSQL (distributed) persistence."""
from __future__ import annotations

from contextlib import contextmanager
from dataclasses import dataclass
from pathlib import Path
import hashlib
import json
import sqlite3
import uuid
from datetime import datetime, timezone, timedelta
from .database import Database, DBError
from .schema import SCHEMA_VERSION, statements, JOB_CHECK
from typing import Any, Iterator



class PersistenceError(RuntimeError):
    pass


@dataclass(frozen=True)
class IdempotencyRecord:
    key: str
    actor: str
    operation: str
    request_hash: str
    response_json: str


class Store:
    def __init__(self, path: str, *, dsn=None, migrate=None, pool_size=8):
        self.path=path
        self.db=Database(path,dsn=dsn,pool_size=pool_size)
        try:
            if migrate is None:migrate=not self.db.postgres
            if migrate:self.migrate()
            self.require_schema()
        except BaseException:self.close();raise

    def close(self):self.db.close()
    def tx(self,**kwargs):return self.db.tx(**kwargs)

    def require_schema(self):
        row=self.db.execute("SELECT v FROM meta WHERE k='schema_version'").fetchone()
        if not row or int(row["v"])!=SCHEMA_VERSION:raise PersistenceError("incompatible database schema")
        return SCHEMA_VERSION

    def verify_runtime_role(self):
        if not self.db.postgres:return
        row=self.db.execute("SELECT current_user AS role, rolsuper, rolcreatedb, rolcreaterole, rolbypassrls, has_schema_privilege(current_user,'doobtube','CREATE') AS ddl, has_table_privilege(current_user,'doobtube.meta','UPDATE') AS metadata_write FROM pg_roles WHERE rolname=current_user").fetchone()
        if not row or any(row[k] for k in ('rolsuper','rolcreatedb','rolcreaterole','rolbypassrls','ddl','metadata_write')) or row['role']!='doobtube_runtime':raise PersistenceError('dedicated least-privilege runtime role required')

    def lock_scope(self,scope):
        if self.db.postgres:
            self.db.execute("SELECT pg_advisory_xact_lock(hashtextextended(?,0))",(scope,))

    def migrate(self):
        with self.tx() as db:
            if db.postgres:
                self.lock_scope("doobtube:migrations")
                db.execute("CREATE SCHEMA IF NOT EXISTS doobtube")
            db.execute("CREATE TABLE IF NOT EXISTS meta (k TEXT PRIMARY KEY, v TEXT NOT NULL)")
            row=db.execute("SELECT v FROM meta WHERE k='schema_version'").fetchone()
            version=int(row["v"]) if row else 0
            if not 0<=version<=SCHEMA_VERSION:raise PersistenceError("database schema is newer than runtime")
            for v in range(version+1,SCHEMA_VERSION+1):
                for sql in statements(v,db.postgres):db.execute(sql)
                if v==3:
                    for row in db.execute('SELECT job_id,next_attempt_at,created_at,updated_at FROM jobs'):
                        times=[datetime.fromisoformat(row[k]).astimezone(timezone.utc).isoformat(timespec='microseconds').replace('+00:00','Z') for k in ('next_attempt_at','created_at','updated_at')]
                        db.execute('UPDATE jobs SET next_attempt_at=?,created_at=?,updated_at=? WHERE job_id=?',(*times,row['job_id']))
                    # Existing exhausted failures become durable dead-letter entries.
                    db.execute("INSERT INTO dead_letters(job_id,reason,failed_at) SELECT job_id,last_error,updated_at FROM jobs WHERE state='FAILED'")
                    if db.postgres:db.execute("ALTER TABLE jobs ADD CONSTRAINT jobs_valid CHECK ("+JOB_CHECK+")")
                    else:
                        check=JOB_CHECK
                        for col in ("state","attempts","max_attempts","lease_owner","lease_token","lease_until"):
                            import re
                            check=re.sub(r"\b"+col+r"\b","NEW."+col,check)
                        for op in ("INSERT","UPDATE"):
                            db.execute("CREATE TRIGGER jobs_valid_"+op.lower()+" BEFORE "+op+" ON jobs WHEN NOT ("+check+") BEGIN SELECT RAISE(ABORT,'invalid job state'); END")
                if v==4:
                    # v3 has no complete event journal. Preserve block anchors,
                    # withdraw unprovable feed entries, require owner rebuild.
                    if db.execute("SELECT 1 FROM projection_blocks LIMIT 1").fetchone():
                        db.execute("DELETE FROM feed_items")
                        db.execute("INSERT INTO projection_state VALUES('main',?,1)",(uuid.uuid4().hex,))
                db.execute("INSERT INTO meta(k,v) VALUES('schema_version',?) ON CONFLICT(k) DO UPDATE SET v=excluded.v",(str(v),))

    def lease_now(self,now):
        if self.db.postgres:
            return int(self.db.execute("SELECT floor(EXTRACT(EPOCH FROM clock_timestamp())*1000000)::bigint AS n").fetchone()["n"])
        return int(now.timestamp()*1000000)

    def claim_job(self,worker,now,lease_seconds=30,*,kinds=None):
        if not worker or len(worker)>128 or not 1<=lease_seconds<=300:raise ValueError("invalid lease")
        if kinds is not None:
            kinds=tuple(sorted(set(kinds)))
            if not kinds:return None
            if len(kinds)>32 or any(not isinstance(k,str) or not k or len(k)>128 for k in kinds):raise ValueError('invalid worker registration')
        with self.tx():
            epoch=self.lease_now(now)
            stamp=datetime.fromtimestamp(epoch/1000000,timezone.utc).isoformat(timespec="microseconds").replace("+00:00","Z")
            # Expired final attempts cannot silently replay an ambiguous external effect.
            expired=self.db.execute("SELECT job_id FROM jobs WHERE state='RUNNING' AND lease_until<=? AND attempts>=max_attempts"+(" FOR UPDATE SKIP LOCKED" if self.db.postgres else ""),(epoch,)).fetchall()
            for row in expired:self._terminal(row["job_id"],stamp,"LEASE_EXHAUSTED")
            kind_filter=' AND kind IN ('+','.join('?' for _ in kinds)+')' if kinds is not None else ''
            row=self.db.execute("SELECT * FROM jobs WHERE attempts<max_attempts AND ((state IN ('PENDING','RETRY') AND next_attempt_at<=?) OR (state='RUNNING' AND lease_until<=?))"+kind_filter+" ORDER BY next_attempt_at,job_id LIMIT 1"+(" FOR UPDATE SKIP LOCKED" if self.db.postgres else ""),(stamp,epoch,*(kinds or ()))).fetchone()
            if not row:return None
            token=uuid.uuid4().hex
            self.db.execute("UPDATE jobs SET state='RUNNING',attempts=attempts+1,lease_owner=?,lease_token=?,lease_until=?,updated_at=? WHERE job_id=?",(worker,token,epoch+lease_seconds*1000000,stamp,row["job_id"]))
            return self.db.execute("SELECT * FROM jobs WHERE job_id=?",(row["job_id"],)).fetchone()

    def fence(self,job,now):
        row=self.db.execute("SELECT * FROM jobs WHERE job_id=?"+(" FOR UPDATE" if self.db.postgres else ""),(job["job_id"],)).fetchone()
        if not row or row["state"]!="RUNNING" or row["lease_token"]!=job["lease_token"] or row["lease_owner"]!=job["lease_owner"] or row["lease_until"]<=self.lease_now(now):
            raise PersistenceError("job lease lost")
        return row

    def renew(self,job,now,seconds=30):
        if not 1<=seconds<=300:raise ValueError("invalid lease")
        with self.tx():
            self.fence(job,now)
            self.db.execute("UPDATE jobs SET lease_until=? WHERE job_id=?",(self.lease_now(now)+seconds*1000000,job["job_id"]))

    def _terminal(self,job_id,stamp,reason):
        effect=self.db.execute("SELECT state FROM job_effects WHERE job_id=?",(job_id,)).fetchone()
        state="RECONCILE" if effect and effect["state"]=="PREPARED" else "FAILED"
        self.db.execute("UPDATE jobs SET state=?,lease_owner=NULL,lease_token=NULL,lease_until=NULL,last_error=?,updated_at=? WHERE job_id=?",(state,reason,stamp,job_id))
        self.db.execute("INSERT INTO dead_letters(job_id,reason,failed_at) VALUES(?,?,?) ON CONFLICT(job_id) DO NOTHING",(job_id,reason,stamp))

    def finish_job(self,job,now,*,success,error="HANDLER_FAILED",base=2):
        with self.tx():
            row=self.fence(job,now)
            if success:
                intent=self.db.execute('SELECT state FROM job_effects WHERE job_id=?',(job['job_id'],)).fetchone()
                if intent and intent['state']!='CONFIRMED':raise PersistenceError('unreconciled external effect')
            epoch=self.lease_now(now);stamp=datetime.fromtimestamp(epoch/1000000,timezone.utc).isoformat(timespec="microseconds").replace("+00:00","Z")
            if not success and row["attempts"]>=row["max_attempts"]:
                self._terminal(job["job_id"],stamp,error);return
            state="DONE" if success else "RETRY"
            due=datetime.fromtimestamp(epoch/1000000+(0 if success else min(base*2**(row["attempts"]-1),300)),timezone.utc).isoformat(timespec="microseconds").replace("+00:00","Z")
            self.db.execute("UPDATE jobs SET state=?,next_attempt_at=?,last_error=?,updated_at=?,lease_owner=NULL,lease_token=NULL,lease_until=NULL WHERE job_id=?",(state,due,"" if success else error,stamp,job["job_id"]))

    def prepare_effect(self,job,now,payload):
        with self.tx():
            current=self.fence(job,now)
            if self.request_hash(json.loads(current['payload_json']))!=self.request_hash(payload):raise PersistenceError('job payload substitution')
            key="doobtube-job:"+job["job_id"]
            digest=self.request_hash(payload)
            self.db.execute("INSERT INTO job_effects(job_id,effect_key,request_hash,state) VALUES(?,?,?,'PREPARED') ON CONFLICT(job_id) DO NOTHING",(job["job_id"],key,digest))
            row=self.db.execute("SELECT * FROM job_effects WHERE job_id=?",(job["job_id"],)).fetchone()
            if row["request_hash"]!=digest:raise PersistenceError("external effect identity conflict")
            return row

    def confirm_effect(self,job,now,receipt):
        with self.tx():
            self.fence(job,now)
            effect=self.db.execute('SELECT * FROM job_effects WHERE job_id=?',(job['job_id'],)).fetchone()
            if not effect or effect['state']!='PREPARED' or not isinstance(receipt,dict) or receipt.get('effect_key')!=effect['effect_key'] or receipt.get('confirmed') is not True:raise PersistenceError('unverified external receipt')
            encoded=json.dumps(receipt,sort_keys=True,allow_nan=False)
            if len(encoded)>131072:raise ValueError("receipt too large")
            self.db.execute("UPDATE job_effects SET state='CONFIRMED',receipt_json=? WHERE job_id=? AND state='PREPARED'",(encoded,job["job_id"]))
            self.finish_job(job,now,success=True)

    def reconcile_terminal(self,job_id,effect_key,receipt,now):
        """Operator-only caller must independently verify the owner's receipt."""
        with self.tx():
            row=self.db.execute("SELECT * FROM jobs WHERE job_id=?"+(" FOR UPDATE" if self.db.postgres else ""),(job_id,)).fetchone()
            effect=self.db.execute("SELECT * FROM job_effects WHERE job_id=?",(job_id,)).fetchone()
            if not row or row["state"]!="RECONCILE" or not effect or effect["effect_key"]!=effect_key or effect["state"]!="PREPARED":raise PersistenceError("not a reconcilable effect")
            if not isinstance(receipt,dict) or receipt.get('effect_key')!=effect_key or receipt.get('confirmed') is not True:raise PersistenceError('unverified receipt')
            encoded=json.dumps(receipt,sort_keys=True,allow_nan=False)
            if len(encoded)>131072:raise ValueError("receipt too large")
            self.db.execute("UPDATE job_effects SET state='CONFIRMED',receipt_json=? WHERE job_id=?",(encoded,job_id))
            self.db.execute("UPDATE jobs SET state='DONE',last_error='',updated_at=? WHERE job_id=?",(now.isoformat(),job_id))
            # Dead letter is retained as historical incident evidence.

    def consume_nonce(self,nonce,expires,now):
        # No bearer or assertion body is persisted. A single shared ledger
        # denies replay across processes and restarts within the valid window.
        with self.tx():
            self.lock_scope("doobtube:edge-nonces")
            if self.db.postgres:
                db_now=self.lease_now(datetime.now(timezone.utc))//1000000
                if abs(db_now-now)>5 or expires<=db_now: return "EXPIRED"
                now=min(now,db_now)
            self.db.execute("DELETE FROM edge_nonces WHERE expires_at<=?",(now,))
            if self.db.execute("SELECT 1 FROM edge_nonces WHERE nonce_hash=?",(nonce,)).fetchone():return "REPLAY"
            if self.db.execute("SELECT count(*) AS n FROM edge_nonces").fetchone()["n"]>=8192:return "CAPACITY"
            self.db.execute("INSERT INTO edge_nonces(nonce_hash,expires_at) VALUES(?,?)",(nonce,expires))
            return "OK"

    def consume_relay_budget(self, actor, operation, now, actor_limit, global_limit, window=60):
        # All instances serialize admission in the same database. Store only
        # digests, fixed-window counts, and expiries; never bearer credentials.
        if not isinstance(actor,str) or not actor or len(actor)>160 or not isinstance(operation,str) or not operation or len(operation)>64:
            raise ValueError("bounded relay scope required")
        if any(type(x) is not int for x in (actor_limit,global_limit,window)) or not 1<=actor_limit<=global_limit<=100000 or not 1<=window<=3600:
            raise ValueError("bounded relay policy required")
        with self.tx():
            self.lock_scope("doobtube:relay-abuse")
            epoch=self.lease_now(now)//1000000
            expires=(epoch//window+1)*window
            self.db.execute("DELETE FROM relay_abuse_windows WHERE expires_at<=?",(epoch,))
            actor_hash=hashlib.sha256(("doobtube:relay:v1:"+actor.lower()).encode()).hexdigest()
            buckets=(("global",global_limit),(actor_hash,actor_limit))
            rows=[]
            for bucket,limit in buckets:
                row=self.db.execute("SELECT used,expires_at FROM relay_abuse_windows WHERE scope=? AND bucket=?",(operation,bucket)).fetchone()
                if row and (row["expires_at"]!=expires or row["used"]>=limit):return False
                rows.append((bucket,row))
            missing=sum(row is None for _,row in rows)
            if self.db.execute("SELECT count(*) AS n FROM relay_abuse_windows").fetchone()["n"]+missing>8192:return False
            for bucket,row in rows:
                if row:self.db.execute("UPDATE relay_abuse_windows SET used=used+1 WHERE scope=? AND bucket=?",(operation,bucket))
                else:self.db.execute("INSERT INTO relay_abuse_windows(scope,bucket,expires_at,used) VALUES(?,?,?,1)",(operation,bucket,expires))
            return True

    @staticmethod
    def request_hash(payload: Any) -> str:
        encoded = json.dumps(payload, sort_keys=True, separators=(",", ":")).encode()
        return hashlib.sha256(encoded).hexdigest()

    def get_idempotency(self, key: str, actor: str, operation: str) -> IdempotencyRecord | None:
        row = self.db.execute(
            "SELECT * FROM idempotency WHERE k=? AND actor=? AND operation=?",
            (key, actor, operation),
        ).fetchone()
        if not row:
            return None
        return IdempotencyRecord(row["k"], row["actor"], row["operation"], row["request_hash"], row["response_json"])

    def put_idempotency(
        self, key: str, actor: str, operation: str, request_hash: str, response: Any, created_at: str
    ) -> None:
        self.db.execute(
            "INSERT INTO idempotency(k,actor,operation,request_hash,response_json,created_at) VALUES(?,?,?,?,?,?)",
            (key, actor, operation, request_hash, json.dumps(response, sort_keys=True), created_at),
        )

    def put_preferences(self, actor: str, payload: dict[str, Any], updated_at: str) -> None:
        self.db.execute(
            "INSERT INTO preferences(actor,payload_json,updated_at) VALUES(?,?,?) "
            "ON CONFLICT(actor) DO UPDATE SET payload_json=excluded.payload_json,updated_at=excluded.updated_at",
            (actor, json.dumps(payload, sort_keys=True), updated_at),
        )

    def get_preferences(self, actor: str) -> dict[str, Any] | None:
        row = self.db.execute("SELECT payload_json FROM preferences WHERE actor=?", (actor,)).fetchone()
        return json.loads(row["payload_json"]) if row else None

    def enqueue_job(self, job: dict[str, Any]) -> None:
        job=dict(job)
        for k in ('next_attempt_at','created_at','updated_at'):
            job[k]=datetime.fromisoformat(job[k]).astimezone(timezone.utc).isoformat(timespec='microseconds').replace('+00:00','Z')
        self.db.execute(
            "INSERT INTO jobs(job_id,kind,payload_json,state,attempts,max_attempts,next_attempt_at,last_error,created_at,updated_at) "
            "VALUES(?,?,?,?,?,?,?,?,?,?)",
            (
                job["job_id"], job["kind"], json.dumps(job["payload"], sort_keys=True), job["state"],
                job["attempts"], job["max_attempts"], job["next_attempt_at"], job["last_error"],
                job["created_at"], job["updated_at"],
            ),
        )

    def due_jobs(self, now: str, limit: int = 20) -> list[sqlite3.Row]:
        # Read-only inventory; not a claim or an execution authorization.
        return list(self.db.execute(
            "SELECT * FROM jobs WHERE state IN ('PENDING','RETRY') AND next_attempt_at<=? "
            "ORDER BY next_attempt_at,job_id LIMIT ?",
            (datetime.fromisoformat(now).astimezone(timezone.utc).isoformat(timespec="microseconds").replace("+00:00","Z"), limit),
        ))

    def block_at(self, height: int):
        return self.db.execute("SELECT * FROM projection_blocks WHERE height=?", (height,)).fetchone()

    def tip(self):
        return self.db.execute("SELECT * FROM projection_blocks ORDER BY height DESC LIMIT 1").fetchone()

    def rollback_after(self, height: int) -> None:
        self.db.execute("DELETE FROM projection_blocks WHERE height>?", (height,))

    def finalized_height(self) -> int:
        row = self.db.execute("SELECT COALESCE(MAX(height),-1) AS h FROM projection_blocks WHERE finalized=1").fetchone()
        return int(row["h"])

    def mark_finalized_through(self, height: int) -> None:
        self.db.execute("UPDATE projection_blocks SET finalized=1 WHERE height<=?", (height,))

    def feed_page(self, offset: int, limit: int) -> list[sqlite3.Row]:
        return list(self.db.execute(
            "SELECT media_asset_id,title,creator_ref,block_height,block_hash,updated_at "
            "FROM feed_items ORDER BY block_height DESC,media_asset_id LIMIT ? OFFSET ?",
            (limit, offset),
        ))

    def clear_projection(self) -> None:
        self.db.execute("DELETE FROM projection_blocks")


    def put_media_session(self, record) -> None:
        from dataclasses import asdict
        from datetime import datetime
        spec = asdict(record.spec)
        self.db.execute(
            "INSERT INTO media_sessions(session_id,spec_json,state,desired_live,reconnect_attempts,last_error,updated_at) "
            "VALUES(?,?,?,?,?,?,?) ON CONFLICT(session_id) DO UPDATE SET "
            "spec_json=excluded.spec_json,state=excluded.state,desired_live=excluded.desired_live,"
            "reconnect_attempts=excluded.reconnect_attempts,last_error=excluded.last_error,updated_at=excluded.updated_at",
            (
                record.spec.session_id, json.dumps(spec, sort_keys=True), record.state,
                1 if record.desired_live else 0, record.reconnect_attempts,
                record.last_error, record.updated_at.astimezone().isoformat(),
            ),
        )
 
    def _media_record(self, row):
        if row is None:
            return None
        from datetime import datetime
        from doobtube.media.types import LivestreamRecord, LivestreamSpec
        spec = LivestreamSpec(**json.loads(row["spec_json"]))
        return LivestreamRecord(
            spec=spec,
            state=row["state"],
            desired_live=bool(row["desired_live"]),
            reconnect_attempts=int(row["reconnect_attempts"]),
            last_error=row["last_error"],
            updated_at=datetime.fromisoformat(row["updated_at"]),
        )

    def get_media_session(self, session_id: str):
        row = self.db.execute("SELECT * FROM media_sessions WHERE session_id=?", (session_id,)).fetchone()
        return self._media_record(row)

    def list_media_sessions(self):
        rows = self.db.execute("SELECT * FROM media_sessions ORDER BY session_id").fetchall()
        return [self._media_record(row) for row in rows]
