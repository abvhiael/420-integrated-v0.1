"""Recoverable, encrypted custody persistence protocol.

The witness is authoritative. A locally committed pending ciphertext is
retained before advancing the witness, enabling safe recovery after an
interruption between the two durable writes. Never roll back the witness.
"""
import hashlib
import os
import sqlite3
from cryptography.hazmat.primitives.ciphers.aead import AESGCM

class RecoverableEnvelopeStore:
    def __init__(self, path, key, witness, namespace):
        if not isinstance(key, bytes) or len(key) != 32 or not isinstance(namespace, bytes) or len(namespace) != 32:
            raise ValueError("storage identity")
        self.aead = AESGCM(key)
        self.witness, self.namespace = witness, namespace
        self.db = sqlite3.connect(path, isolation_level=None, timeout=10)
        self.db.execute("PRAGMA journal_mode=WAL")
        self.db.execute("PRAGMA synchronous=FULL")
        self.db.execute("CREATE TABLE IF NOT EXISTS records (epoch INTEGER PRIMARY KEY, sealed BLOB NOT NULL)")
        self.db.execute("CREATE TABLE IF NOT EXISTS identity (id INTEGER PRIMARY KEY CHECK(id=1), namespace BLOB NOT NULL)")
        self.db.execute("INSERT OR IGNORE INTO identity VALUES(1,?)", (namespace,))
        if self.db.execute("SELECT namespace FROM identity WHERE id=1").fetchone()[0] != namespace:
            self.db.close()
            raise ValueError("namespace mismatch")

    def close(self):
        self.db.close()

    def _aad(self, epoch):
        return b"420-recoverable-envelope-v1\x00" + self.namespace + epoch.to_bytes(8, "big")

    def _read(self, marker):
        if marker is None:
            return None
        epoch, digest = marker
        row = self.db.execute("SELECT sealed FROM records WHERE epoch=?", (epoch,)).fetchone()
        if row is None or hashlib.sha256(row[0]).digest() != digest:
            raise RuntimeError("witness ciphertext unavailable or altered")
        sealed = row[0]
        return epoch, self.aead.decrypt(sealed[:12], sealed[12:], self._aad(epoch))

    def recover(self):
        marker = self.witness.read(self.namespace)
        result = self._read(marker)
        if self.witness.read(self.namespace) != marker:
            raise RuntimeError("concurrent witness update")
        return result

    def persist(self, epoch, envelopes):
        if type(epoch) is not int or not 0 < epoch < 2**63 or not isinstance(envelopes, bytes) or not 0 < len(envelopes) <= 1048576:
            raise ValueError("envelope record")
        old = self.witness.read(self.namespace)
        self._read(old)
        if old is not None and epoch <= old[0]:
            raise ValueError("nonmonotonic epoch")
        nonce = os.urandom(12)
        sealed = nonce + self.aead.encrypt(nonce, envelopes, self._aad(epoch))
        # Never replace an existing epoch: an ambiguous prior CAS may have
        # committed. A retry must recover that epoch or use a fresh epoch.
        self.db.execute("INSERT INTO records VALUES(?,?)", (epoch, sealed))
        new = (epoch, hashlib.sha256(sealed).digest())
        if not self.witness.compare_and_swap(self.namespace, old, new):
            raise RuntimeError("witness conflict; recover authoritative state")
        if self.witness.read(self.namespace) != new:
            raise RuntimeError("concurrent witness update")
        return new
