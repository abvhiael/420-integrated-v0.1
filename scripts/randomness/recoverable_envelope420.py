"""Recoverable, encrypted custody persistence protocol.

The witness is authoritative. A locally committed pending ciphertext is
retained before advancing the witness, enabling safe recovery after an
interruption between the two durable writes. Never roll back the witness.
"""
import hashlib
import os
import sqlite3
from cryptography.hazmat.primitives.ciphers.aead import AESGCM

_UNSPECIFIED = object()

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
        self.db.execute("""CREATE TABLE IF NOT EXISTS proofs (
            epoch INTEGER NOT NULL, request BLOB NOT NULL, sealed BLOB NOT NULL,
            PRIMARY KEY(epoch, request))""")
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

    def get_or_seal_proof(self, epoch, request_id, scope, produce):
        aad = b"420-custody-proof-v1\x00" + self._aad(epoch) + request_id + scope
        args = (epoch, request_id)
        query = "SELECT sealed FROM proofs WHERE epoch=? AND request=?"
        row = self.db.execute(query, args).fetchone()
        if row is None:
            proof = produce()
            if not isinstance(proof, bytes) or len(proof) != 160:
                raise ValueError("invalid native share proof")
            nonce = os.urandom(12)
            sealed = nonce + self.aead.encrypt(nonce, proof, aad)
            self.db.execute("INSERT OR IGNORE INTO proofs VALUES(?,?,?)", (*args, sealed))
            row = self.db.execute(query, args).fetchone()
        sealed = row[0]
        return self.aead.decrypt(sealed[:12], sealed[12:], aad)

    def persist(self, epoch, envelopes, *, expected=_UNSPECIFIED):
        if type(epoch) is not int or not 0 < epoch < 2**63 or not isinstance(envelopes, bytes) or not 0 < len(envelopes) <= 1048576:
            raise ValueError("envelope record")
        old = self.witness.read(self.namespace)
        current = self._read(old)
        if expected is not _UNSPECIFIED and current != expected:
            raise RuntimeError("witness state advanced; retry with current state")
        if old is not None and epoch <= old[0]:
            raise ValueError("nonmonotonic epoch")
        nonce = os.urandom(12)
        sealed = nonce + self.aead.encrypt(nonce, envelopes, self._aad(epoch))
        # Adopt a durable pending record only if this retry supplies exactly
        # the same authenticated payload. Never replace a staged ciphertext.
        self.db.execute("INSERT OR IGNORE INTO records VALUES(?,?)", (epoch, sealed))
        staged = self.db.execute("SELECT sealed FROM records WHERE epoch=?", (epoch,)).fetchone()[0]
        if staged != sealed and self.aead.decrypt(staged[:12], staged[12:], self._aad(epoch)) != envelopes:
            raise RuntimeError("different record already staged for this epoch")
        sealed = staged
        new = (epoch, hashlib.sha256(sealed).digest())
        if not self.witness.compare_and_swap(self.namespace, old, new):
            raise RuntimeError("witness conflict; recover authoritative state")
        if self.witness.read(self.namespace) != new:
            raise RuntimeError("concurrent witness update")
        return new
