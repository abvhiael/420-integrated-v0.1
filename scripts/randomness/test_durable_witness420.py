"""Acceptance tests for durable encrypted envelope custody."""
import os
import sqlite3
import tempfile
import unittest
from pathlib import Path
from durable_witness420 import DurableWitness
from envelope_store420 import EnvelopeStore

class CustodyWitnessTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)
        self.key = os.urandom(32)
        self.namespace = os.urandom(32)
        self.witness = DurableWitness(self.root / "witness.db")
        self.addCleanup(self.witness.close)
        self.path = self.root / "envelopes.db"

    def store(self):
        return EnvelopeStore(self.path, self.key, self.witness, self.namespace)

    def test_restart_and_monotonic_epoch(self):
        secret = os.urandom(64)
        store = self.store()
        try:
            self.assertIsNone(store.recover())
            store.persist(1, secret)
            self.assertEqual(store.recover(), (1, secret))
            with self.assertRaises(ValueError):
                store.persist(1, b"replacement")
        finally:
            store.close()
        store = self.store()
        try:
            self.assertEqual(store.recover(), (1, secret))
            store.persist(2, b"next")
            self.assertEqual(store.recover(), (2, b"next"))
        finally:
            store.close()
        self.assertNotIn(secret, self.path.read_bytes())

    def test_rollback_rejected(self):
        store = self.store()
        backup = sqlite3.connect(self.root / "old.db")
        try:
            store.persist(1, b"old")
            store.db.backup(backup)
            store.persist(2, b"new")
            backup.backup(store.db)
            with self.assertRaises(RuntimeError):
                store.recover()
            with self.assertRaises(RuntimeError):
                store.persist(3, b"forged recovery")
        finally:
            backup.close()
            store.close()

    def test_witness_conflict_and_restart(self):
        marker = (1, os.urandom(32))
        next_marker = (2, os.urandom(32))
        self.assertTrue(self.witness.compare_and_swap(self.namespace, None, marker))
        other = DurableWitness(self.root / "witness.db")
        try:
            self.assertEqual(other.read(self.namespace), marker)
            self.assertTrue(other.compare_and_swap(self.namespace, marker, next_marker))
            self.assertFalse(self.witness.compare_and_swap(self.namespace, marker, (3, os.urandom(32))))
            with self.assertRaises(ValueError):
                self.witness.compare_and_swap(self.namespace, next_marker, marker)
        finally:
            other.close()

    def test_tampered_ciphertext_rejected(self):
        store = self.store()
        try:
            store.persist(1, b"secret")
            store.db.execute("UPDATE state SET sealed=?", (os.urandom(40),))
            with self.assertRaises(RuntimeError):
                store.recover()
        finally:
            store.close()
