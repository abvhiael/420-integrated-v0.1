"""Encrypted candidate share-envelope persistence, never plaintext scalar storage.

The independent witness must implement linearizable compare-and-swap and
must reside outside the backup/restore domain of the local database.
A failed or ambiguous witness update deliberately makes recovery fail closed.
"""
import hashlib
import os
import sqlite3
from cryptography.hazmat.primitives.ciphers.aead import AESGCM

class EnvelopeStore:
    def __init__(self, path, key, witness, namespace):
        if len(key) != 32 or not isinstance(namespace, bytes) or len(namespace) != 32:
            raise ValueError("storage identity")
        self.aead = AESGCM(key)
        self.witness, self.namespace = witness, namespace
        self.db = sqlite3.connect(path, isolation_level=None)
        self.db.execute("PRAGMA journal_mode=WAL")
        self.db.execute("PRAGMA synchronous=FULL")
        self.db.execute("CREATE TABLE IF NOT EXISTS state (id INTEGER PRIMARY KEY CHECK(id=1), epoch INTEGER NOT NULL, sealed BLOB NOT NULL)")

    def close(self):
        self.db.close()

    def _binding(self, epoch):
        return b"420-envelope-store-v1" + self.namespace + epoch.to_bytes(8, "big")

    def _row(self):
        row = self.db.execute("SELECT epoch,sealed FROM state WHERE id=1").fetchone()
        return row

    def _marker(self, row):
        return None if row is None else (row[0], hashlib.sha256(row[1]).digest())

    def recover(self):
        row = self._row()
        if self._marker(row) != self.witness.read(self.namespace):
            raise RuntimeError("rollback or inconsistent witness")
        if row is None:
            return None
        epoch, sealed = row
        return epoch, self.aead.decrypt(sealed[:12], sealed[12:], self._binding(epoch))

    def persist(self, epoch, envelopes):
        if type(epoch) is not int or not 0 < epoch < 2**63 or not isinstance(envelopes, bytes) or not 0 < len(envelopes) <= 1048576:
            raise ValueError("envelope record")
        self.db.execute("BEGIN IMMEDIATE")
        try:
            previous = self._row()
            old = self._marker(previous)
            if old != self.witness.read(self.namespace):
                raise RuntimeError("rollback or inconsistent witness")
            if previous is not None and epoch <= previous[0]:
                raise ValueError("nonmonotonic epoch")
            nonce = os.urandom(12)
            sealed = nonce + self.aead.encrypt(nonce, envelopes, self._binding(epoch))
            new = self._marker((epoch, sealed))
            if not self.witness.compare_and_swap(self.namespace, old, new):
                raise RuntimeError("witness conflict")
            self.db.execute("INSERT OR REPLACE INTO state VALUES(1,?,?)", (epoch, sealed))
            self.db.execute("COMMIT")
        except BaseException:
            if self.db.in_transaction:
                self.db.execute("ROLLBACK")
            raise
