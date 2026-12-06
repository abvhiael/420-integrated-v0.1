"""Durable monotonic witness for isolated testnet deployments.

Deploy on a separate host/storage and backup domain from EnvelopeStore.
SQLite serializes writers locally. This is not a distributed consensus
system and cannot protect against rollback of the witness itself.
"""
import sqlite3

class DurableWitness:
    def __init__(self, path):
        self.db = sqlite3.connect(path, isolation_level=None, timeout=10)
        self.db.execute("PRAGMA journal_mode=WAL")
        self.db.execute("PRAGMA synchronous=FULL")
        self.db.execute("""CREATE TABLE IF NOT EXISTS markers (
            namespace BLOB PRIMARY KEY CHECK(length(namespace)=32),
            epoch INTEGER NOT NULL CHECK(epoch>0),
            digest BLOB NOT NULL CHECK(length(digest)=32))""")

    def close(self):
        self.db.close()

    @staticmethod
    def _namespace(namespace):
        if not isinstance(namespace, bytes) or len(namespace) != 32:
            raise ValueError("namespace")

    @staticmethod
    def _validate(marker):
        if (not isinstance(marker, tuple) or len(marker) != 2
                or type(marker[0]) is not int or not 0 < marker[0] < 2**63
                or not isinstance(marker[1], bytes) or len(marker[1]) != 32):
            raise ValueError("marker")

    def read(self, namespace):
        self._namespace(namespace)
        return self.db.execute(
            "SELECT epoch,digest FROM markers WHERE namespace=?", (namespace,)).fetchone()

    def compare_and_swap(self, namespace, old, new):
        self._namespace(namespace)
        self._validate(new)
        if old is not None:
            self._validate(old)
            if new[0] <= old[0]:
                raise ValueError("nonmonotonic witness")
        self.db.execute("BEGIN IMMEDIATE")
        try:
            if self.read(namespace) != old:
                self.db.execute("ROLLBACK")
                return False
            self.db.execute("INSERT INTO markers VALUES(?,?,?) ON CONFLICT(namespace) "
                            "DO UPDATE SET epoch=excluded.epoch,digest=excluded.digest",
                            (namespace, *new))
            self.db.execute("COMMIT")
            return True
        except BaseException:
            if self.db.in_transaction:
                self.db.execute("ROLLBACK")
            raise
