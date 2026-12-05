"""Durable, fail-closed committee message journal. Reference qualification only."""
import sqlite3
from transport420 import canonical, hash_bytes, transcript, certify

class CommitteeJournal:
    def __init__(self, path, ctx, roster, local_id):
        if local_id not in roster:
            raise ValueError("membership")
        self.ctx, self.roster, self.local_id = ctx, roster, local_id
        self.db = sqlite3.connect(path, isolation_level=None)
        self.db.execute("PRAGMA journal_mode=WAL")
        self.db.execute("PRAGMA synchronous=FULL")
        self.db.executescript("""
          CREATE TABLE IF NOT EXISTS messages(ctx BLOB, sender INTEGER, kind TEXT,
            body BLOB NOT NULL, signature BLOB NOT NULL, PRIMARY KEY(ctx,sender,kind));
          CREATE TABLE IF NOT EXISTS votes(ctx BLOB PRIMARY KEY, digest BLOB NOT NULL);
          CREATE TABLE IF NOT EXISTS aborted(ctx BLOB PRIMARY KEY);
        """)

    def close(self):
        self.db.close()

    def message(self, sender, kind, body):
        return canonical(["420-committee-v1",self.ctx.hex(),sender,kind,body.hex()])

    def ingest(self, sender, kind, body, signature):
        if sender not in self.roster or kind not in ("commitment","certificate") or len(body)>16384:
            raise ValueError("message")
        self.roster[sender][0].verify(signature,self.message(sender,kind,body))
        self.db.execute("BEGIN IMMEDIATE")
        try:
            if self.db.execute("SELECT 1 FROM aborted WHERE ctx=?",(self.ctx,)).fetchone():
                raise ValueError("aborted")
            prior=self.db.execute("SELECT body FROM messages WHERE ctx=? AND sender=? AND kind=?",
                                  (self.ctx,sender,kind)).fetchone()
            if prior and prior[0]!=body:
                self.db.execute("INSERT OR IGNORE INTO aborted VALUES(?)",(self.ctx,))
                self.db.execute("COMMIT")
                raise ValueError("equivocation")
            self.db.execute("INSERT OR IGNORE INTO messages VALUES(?,?,?,?,?)",
                            (self.ctx,sender,kind,body,signature))
            self.db.execute("COMMIT")
        except BaseException:
            if self.db.in_transaction:
                self.db.execute("ROLLBACK")
            raise

    def missing(self,kind):
        present={r[0] for r in self.db.execute("SELECT sender FROM messages WHERE ctx=? AND kind=?",(self.ctx,kind))}
        return sorted(set(self.roster)-present)

    def export(self):
        return list(self.db.execute("SELECT sender,kind,body,signature FROM messages WHERE ctx=? ORDER BY sender,kind",(self.ctx,)))

    def vote(self, commitments, signer, validate_local):
        """validate_local must verify the local confidential shares before voting."""
        if self.missing("commitment"):
            raise ValueError("incomplete")
        for sender,kind,body,_ in self.export():
            if kind=="commitment" and body!=canonical(commitments[sender]):
                raise ValueError("transcript mismatch")
        if not validate_local():
            raise ValueError("local shares not validated")
        digest=transcript(self.ctx,commitments,self.roster)
        self.db.execute("BEGIN IMMEDIATE")
        try:
            if self.db.execute("SELECT 1 FROM aborted WHERE ctx=?",(self.ctx,)).fetchone():
                raise ValueError("aborted")
            prior=self.db.execute("SELECT digest FROM votes WHERE ctx=?",(self.ctx,)).fetchone()
            if prior and prior[0]!=digest:
                raise ValueError("double vote")
            self.db.execute("INSERT OR IGNORE INTO votes VALUES(?,?)",(self.ctx,digest))
            self.db.execute("COMMIT")
        except BaseException:
            self.db.execute("ROLLBACK")
            raise
        sig=signer.sign(b"420-transcript-v1"+digest)
        self.roster[self.local_id][0].verify(sig,b"420-transcript-v1"+digest)
        return sig
