"""Durable, fail-closed committee message journal. Reference qualification only."""
import sqlite3
from transport420 import canonical, hash_bytes, transcript

class CommitteeJournal:
    def __init__(self, path, ctx, roster, local_id, checkpoint=None):
        if local_id not in roster:
            raise ValueError("membership")
        self.ctx, self.roster, self.local_id = ctx, roster, local_id
        self.checkpoint = checkpoint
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

    def _aborted(self):
        return self.db.execute("SELECT 1 FROM aborted WHERE ctx=?", (self.ctx,)).fetchone() is not None

    def _assert_active(self):
        if self._aborted():
            raise ValueError("aborted")

    def _checkpoint_locked(self):
        if self.checkpoint is None:
            return
        witness, namespace, epoch = self.checkpoint
        dealer_rows = [
            self._body(self.local_id, kind) for kind in ("commitment", "contributions")
        ]
        vote = self.db.execute("SELECT digest FROM votes WHERE ctx=?", (self.ctx,)).fetchone()
        phase = 3 if self._aborted() else 2 if vote else 1 if all(dealer_rows) else 0

        def digest(at_phase):
            dealer = [None if row is None else hash_bytes(row).hex() for row in dealer_rows]
            signed_transcript = vote[0].hex() if vote is not None and at_phase >= 2 else None
            return hash_bytes(canonical([
                "420-committee-checkpoint-v1", self.ctx.hex(), self.local_id,
                epoch, at_phase, dealer, signed_transcript,
            ]))

        old = witness.read(namespace)
        if old is not None:
            old_epoch, old_phase = divmod(old[0], 4)
            if old_epoch > epoch or (old_epoch == epoch and (
                not 1 <= old_phase <= phase or old[1] != digest(old_phase)
            )):
                raise RuntimeError("committee checkpoint unavailable or altered")
            if old_epoch == epoch and old_phase == phase:
                return
        if phase:
            new = (4 * epoch + phase, digest(phase))
            if not witness.compare_and_swap(namespace, old, new):
                raise RuntimeError("committee checkpoint conflict")
            if witness.read(namespace) != new:
                raise RuntimeError("concurrent committee checkpoint update")

    def perform_active(self, operation, *, allow_aborted=False):
        self.db.execute("BEGIN IMMEDIATE")
        try:
            self._checkpoint_locked()
            if not allow_aborted:
                self._assert_active()
            result = operation()
            if not allow_aborted:
                self._checkpoint_locked()
                self._assert_active()
            self.db.execute("COMMIT")
            return result
        except BaseException:
            if self.db.in_transaction:
                self.db.execute("ROLLBACK")
            raise

    def _body(self, sender, kind):
        row = self.db.execute(
            "SELECT body FROM messages WHERE ctx=? AND sender=? AND kind=?",
            (self.ctx, sender, kind),
        ).fetchone()
        return None if row is None else row[0]

    def _verify(self, sender, kind, body, signature):
        if (type(sender) is not int or sender not in self.roster
                or kind not in ("commitment", "contributions", "certificate")
                or len(body) > 16384):
            raise ValueError("message")
        self.roster[sender][0].verify(signature, self.message(sender, kind, body))

    def ingest(self, sender, kind, body, signature):
        self._verify(sender, kind, body, signature)
        self.db.execute("BEGIN IMMEDIATE")
        try:
            self._assert_active()
            prior = self._body(sender, kind)
            if prior is not None and prior != body:
                self.db.execute("INSERT OR IGNORE INTO aborted VALUES(?)", (self.ctx,))
                self.db.execute("COMMIT")
                self.perform_active(lambda: None, allow_aborted=True)
                raise ValueError("equivocation")
            self.db.execute("INSERT OR IGNORE INTO messages VALUES(?,?,?,?,?)",
                            (self.ctx, sender, kind, body, signature))
            self.db.execute("COMMIT")
        except BaseException:
            if self.db.in_transaction:
                self.db.execute("ROLLBACK")
            raise

    def publish_dealer(self, signer, generate):
        # Publish both signed messages in one durable transaction. A retry must
        # never generate a replacement polynomial after either row is visible.
        self.db.execute("BEGIN IMMEDIATE")
        try:
            self._checkpoint_locked()
            self._assert_active()
            stored = [
                self._body(self.local_id, kind) is not None
                for kind in ("commitment", "contributions")
            ]
            if any(stored) and not all(stored):
                raise ValueError("incomplete local dealer state")
            if not any(stored):
                for kind, body in zip(
                    ("commitment", "contributions"), generate(), strict=True
                ):
                    signature = signer.sign(self.message(self.local_id, kind, body))
                    self._verify(self.local_id, kind, body, signature)
                    self.db.execute("INSERT INTO messages VALUES(?,?,?,?,?)",
                                    (self.ctx, self.local_id, kind, body, signature))
            self.db.execute("COMMIT")
        except BaseException:
            if self.db.in_transaction:
                self.db.execute("ROLLBACK")
            raise

    def missing(self,kind):
        present={r[0] for r in self.db.execute("SELECT sender FROM messages WHERE ctx=? AND kind=?",(self.ctx,kind))}
        return sorted(set(self.roster)-present)

    def export(self):
        return self.perform_active(lambda: list(self.db.execute(
            "SELECT sender,kind,body,signature FROM messages WHERE ctx=? ORDER BY sender,kind",
            (self.ctx,),
        )))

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
        def sign_vote():
            return signer.sign(b"420-transcript-v1" + digest)

        sig = self.perform_active(sign_vote)
        self.roster[self.local_id][0].verify(sig,b"420-transcript-v1"+digest)
        return sig
