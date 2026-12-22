"""Durable canonical Messenger ciphertext journal, not a local authority.

An independently verified finalized commitment must be supplied by the service's
chain adapter before an envelope becomes visible. No bearer or plaintext is
stored. SQLite transactions serialize sequence allocation and replay handling.
"""
import hashlib
import json
import sqlite3
import time
from contextlib import contextmanager
from pathlib import Path
import re


def canonical(value):
    return json.dumps(value, sort_keys=True, separators=(",", ":"), ensure_ascii=True, allow_nan=False).encode()


def digest(value):
    return hashlib.sha256(canonical(value)).hexdigest()


class Conflict(ValueError):
    pass


RETENTION_SECONDS = 90 * 86400


def cancel_private_notices(db, canonical_id):
    if canonical_id:
        db.execute("""UPDATE notice SET state='cancelled',lease_until=0,lease_token=NULL
            WHERE event_id=? AND state='pending'""", (canonical_id,))


def erase_envelope(db, canonical_id, now):
    changed = db.execute("""UPDATE envelope SET payload=NULL,deleted=?
        WHERE canonical_id=? AND deleted IS NULL""", (now, canonical_id)).rowcount
    cancel_private_notices(db, canonical_id)
    return changed


class Journal:
    def __init__(self, path):
        if not isinstance(path, (str, Path)) or str(path) == ":memory:":
            raise ValueError("durable path required")
        self.path = str(path)
        with self.tx() as db:
            db.executescript("""
            CREATE TABLE IF NOT EXISTS envelope(
                context TEXT NOT NULL, actor TEXT NOT NULL, peer TEXT NOT NULL,
                client_id TEXT NOT NULL, sequence INTEGER NOT NULL,
                digest TEXT NOT NULL, payload BLOB, canonical_id TEXT UNIQUE,
                checkpoint TEXT, created INTEGER NOT NULL, deleted INTEGER,
                PRIMARY KEY(context,actor,client_id),
                UNIQUE(context,actor,sequence));
            CREATE TABLE IF NOT EXISTS notice(
                event_id TEXT NOT NULL, channel TEXT NOT NULL, recipient TEXT NOT NULL,
                attempts INTEGER NOT NULL DEFAULT 0, next_attempt INTEGER NOT NULL,
                lease_until INTEGER NOT NULL DEFAULT 0, lease_token TEXT,
                state TEXT NOT NULL DEFAULT 'pending', receipt TEXT,
                PRIMARY KEY(event_id,channel));
            CREATE TABLE IF NOT EXISTS notice_scope(
                event_id TEXT PRIMARY KEY, context TEXT NOT NULL,
                guest TEXT NOT NULL, host TEXT NOT NULL);
            CREATE TABLE IF NOT EXISTS notice_kind(event_id TEXT PRIMARY KEY,kind TEXT NOT NULL);
            """)

    @contextmanager
    def tx(self):
        db = sqlite3.connect(self.path, timeout=10, isolation_level=None)
        db.row_factory = sqlite3.Row
        try:
            db.execute("PRAGMA busy_timeout=10000")
            db.execute("PRAGMA synchronous=FULL")
            db.execute("PRAGMA secure_delete=ON")
            db.execute("BEGIN IMMEDIATE")
            yield db
            db.commit()
        except BaseException:
            db.rollback()
            raise
        finally:
            db.close()

    def stage(self, context, actor, peer, envelope, finalized_sequence):
        # Called only after operation-scoped wallet and endpoint checks.
        if actor == peer or type(finalized_sequence) is not int or finalized_sequence < 0:
            raise Conflict("invalid scope")
        required = {"device","recipient_device","message_id","ciphertext","iv","sender_revision","recipient_revision"}
        if set(envelope) != required:
            raise Conflict("invalid envelope")
        import base64
        try:
            ciphertext=base64.b64decode(envelope["ciphertext"],validate=True)
            iv=base64.b64decode(envelope["iv"],validate=True)
            if not 17<=len(ciphertext)<=36864 or len(iv)!=12:
                raise ValueError()
            if not all(type(envelope[k]) is int and 0<envelope[k]<2**53 for k in ("sender_revision","recipient_revision")):
                raise ValueError()
            if not all(isinstance(envelope[k],str) and re.fullmatch(r"[A-Za-z0-9_.:-]{8,256}",envelope[k]) for k in ("device","recipient_device","message_id")):
                raise ValueError()
        except (ValueError,TypeError):
            raise Conflict("invalid ciphertext") from None
        body = canonical(envelope)
        fingerprint = digest({"context":context,"actor":actor,"peer":peer,"envelope":envelope})
        with self.tx() as db:
            row = db.execute("SELECT * FROM envelope WHERE context=? AND actor=? AND client_id=?",(context,actor,envelope["message_id"])).fetchone()
            if row:
                if row["deleted"] is not None or row["created"] <= int(time.time())-RETENTION_SECONDS:
                    raise Conflict("expired envelope")
                if row["digest"] != fingerprint:
                    raise Conflict("replay conflict")
                return self._receipt(row)
            if db.execute("SELECT 1 FROM envelope WHERE context=? AND actor=? AND canonical_id IS NULL AND deleted IS NULL AND created>?",(context,actor,int(time.time())-RETENTION_SECONDS)).fetchone():
                raise Conflict("reconcile pending commitment first")
            sequence = finalized_sequence + 1
            try:
                db.execute("INSERT INTO envelope(context,actor,peer,client_id,sequence,digest,payload,created) VALUES(?,?,?,?,?,?,?,?)",
                    (context,actor,peer,envelope["message_id"],sequence,fingerprint,body,int(time.time())))
            except sqlite3.IntegrityError:
                raise Conflict("sequence conflict") from None
            return {"status":"pending","sequence":sequence,"digest":fingerprint}

    @staticmethod
    def _receipt(row):
        return {"status":"accepted" if row["canonical_id"] else "pending","sequence":row["sequence"],
                "digest":row["digest"],"canonical_id":row["canonical_id"]}

    def rebase(self,context,actor,client_id,sequence,last):
        if last<sequence:
            raise Conflict("sequence not finalized")
        with self.tx() as db:
            changed=db.execute("""UPDATE envelope SET sequence=?
                WHERE context=? AND actor=? AND client_id=? AND sequence=?
                AND canonical_id IS NULL AND deleted IS NULL AND created>?""",
                (last+1,context,actor,client_id,sequence,int(time.time())-RETENTION_SECONDS))
            if changed.rowcount!=1:
                raise Conflict("pending envelope changed")

    def finalize(self, context, actor, client_id, verify, *, notify=True):
        """verify must read the approved canonical registry at finalized state.

        It receives the exact journal record and returns a canonical ID and
        checkpoint only after checking sender, peer, sequence and digest.
        Failed or unavailable verification leaves the record pending.
        """
        with self.tx() as db:
            row = db.execute("SELECT * FROM envelope WHERE context=? AND actor=? AND client_id=?",(context,actor,client_id)).fetchone()
            if not row:
                raise Conflict("unknown envelope")
            if row["deleted"] is not None or row["created"] <= int(time.time())-RETENTION_SECONDS:
                raise Conflict("expired envelope")
            if row["canonical_id"]:
                return self._receipt(row)
            commitment = verify(dict(row))
            if not isinstance(commitment,dict) or set(commitment)!={"canonical_id","checkpoint","digest","sequence"}:
                raise Conflict("unverified commitment")
            cid=commitment["canonical_id"]
            checkpoint=commitment["checkpoint"]
            if not isinstance(cid,str) or not re.fullmatch(r"0x[0-9a-f]{64}",cid) or not isinstance(checkpoint,str) or not re.fullmatch(r"0x[0-9a-f]{64}",checkpoint) or commitment["digest"]!=row["digest"] or commitment["sequence"]!=row["sequence"]:
                raise Conflict("commitment mismatch")
            db.execute("UPDATE envelope SET canonical_id=?,checkpoint=? WHERE context=? AND actor=? AND client_id=?",(cid,checkpoint,context,actor,client_id))
            if notify:
                for channel in ("notifications","mail"):
                    db.execute("INSERT INTO notice(event_id,channel,recipient,next_attempt) VALUES(?,?,?,?)",(cid,channel,row["peer"],int(time.time())))
            return {"status":"accepted","sequence":row["sequence"],"digest":row["digest"],"canonical_id":cid}

    def inbox(self, context, recipient, device, authorize, limit=100):
        """The adapter must independently verify the current device and peer scope."""
        if not 1<=limit<=100 or not authorize(context,recipient,device):
            raise Conflict("access denied")
        with self.tx() as db:
            rows=db.execute("SELECT * FROM envelope WHERE context=? AND peer=? AND canonical_id IS NOT NULL AND deleted IS NULL AND created>? ORDER BY created,sequence",(context,recipient,int(time.time())-RETENTION_SECONDS))
            out=[]
            for row in rows:
                envelope=json.loads(row["payload"])
                if envelope["recipient_device"]!=device:
                    continue
                if digest({"context":context,"actor":row["actor"],"peer":recipient,"envelope":envelope})!=row["digest"]:
                    raise Conflict("ciphertext integrity failure")
                out.append({**envelope,"sender_subject":row["actor"],"canonical_id":row["canonical_id"]})
                if len(out)==limit:
                    break
            return out

    def purge(self, cutoff, now=None):
        now=int(time.time()) if now is None else now
        if type(cutoff) is not int or cutoff>now-90*86400:
            raise Conflict("retention floor")
        with self.tx() as db:
            db.execute("""UPDATE notice SET state='cancelled',lease_until=0,lease_token=NULL
                WHERE state='pending' AND event_id IN
                (SELECT canonical_id FROM envelope WHERE created<=? OR deleted IS NOT NULL)""",(cutoff,))
            return db.execute("UPDATE envelope SET payload=NULL,deleted=? WHERE created<=? AND deleted IS NULL",(now,cutoff)).rowcount

    def claim_notice(self, now, lease=60):
        import secrets
        if not 1<=lease<=300:
            raise ValueError("lease")
        with self.tx() as db:
            db.execute("""UPDATE notice SET state='cancelled',lease_until=0,lease_token=NULL
                WHERE state='pending' AND event_id IN
                (SELECT canonical_id FROM envelope WHERE deleted IS NOT NULL OR created<=?)""",
                (now-RETENTION_SECONDS,))
            row=db.execute("SELECT * FROM notice WHERE state='pending' AND next_attempt<=? AND lease_until<=? ORDER BY next_attempt,event_id,channel LIMIT 1",(now,now)).fetchone()
            if not row:
                return None
            token=secrets.token_hex(32)
            db.execute("UPDATE notice SET lease_until=?,lease_token=?,attempts=attempts+1 WHERE event_id=? AND channel=?",(now+lease,token,row["event_id"],row["channel"]))
            kind=db.execute("SELECT kind FROM notice_kind WHERE event_id=?",(row["event_id"],)).fetchone()
            return {"kind":kind[0] if kind else "message_available","event_id":row["event_id"],"channel":row["channel"],"recipient":row["recipient"],"lease_token":token}

    def finish_notice(self, claim, now, verify_delivery):
        """Only authenticated provider acceptance can settle a notice.

        Provider adapters must use event_id/channel as their idempotency key and
        enforce recipient consent and verified routing at delivery time.
        """
        with self.tx() as db:
            row=db.execute("SELECT * FROM notice WHERE event_id=? AND channel=?",(claim["event_id"],claim["channel"])).fetchone()
            if not row or row["state"]!="pending" or row["lease_token"]!=claim["lease_token"] or row["lease_until"]<=now:
                raise Conflict("stale lease")
            outcome=verify_delivery(dict(row))
            if outcome is not None:
                if not isinstance(outcome,dict) or set(outcome)!={"status","receipt"} or outcome["status"] not in ("delivered","suppressed","permanent_failure") or not isinstance(outcome["receipt"],str) or not re.fullmatch(r"[0-9a-f]{64}",outcome["receipt"]):
                    raise Conflict("invalid provider receipt")
                db.execute("UPDATE notice SET state=?,receipt=?,lease_token=NULL,lease_until=0 WHERE event_id=? AND channel=?",(outcome["status"],outcome["receipt"],row["event_id"],row["channel"]))
            else:
                delay=min(3600,2**min(row["attempts"],12))
                db.execute("UPDATE notice SET next_attempt=?,lease_until=0,lease_token=NULL WHERE event_id=? AND channel=?",(now+delay,row["event_id"],row["channel"]))
