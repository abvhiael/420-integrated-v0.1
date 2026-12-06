import os
import tempfile
import unittest
from pathlib import Path
from durable_witness420 import DurableWitness
from recoverable_envelope420 import RecoverableEnvelopeStore

class InterruptedWitness:
    def __init__(self, witness, after):
        self.witness, self.after = witness, after
    def read(self, namespace):
        return self.witness.read(namespace)
    def compare_and_swap(self, namespace, old, new):
        if self.after:
            self.witness.compare_and_swap(namespace, old, new)
        raise OSError("injected interruption")

class RecoveryTests(unittest.TestCase):
    def test_interrupted_advancement(self):
        for after in (False, True):
            with self.subTest(after=after), tempfile.TemporaryDirectory() as d:
                root = Path(d)
                w = DurableWitness(root / "witness")
                key, ns = os.urandom(32), os.urandom(32)
                s = RecoverableEnvelopeStore(root / "local", key, w, ns)
                try:
                    s.persist(1, b"first")
                    s.witness = InterruptedWitness(w, after)
                    with self.assertRaises(OSError):
                        s.persist(2, b"second")
                finally:
                    s.close()
                s = RecoverableEnvelopeStore(root / "local", key, w, ns)
                try:
                    self.assertEqual(s.recover(), (2, b"second") if after else (1, b"first"))
                    s.persist(3, b"third")
                    self.assertEqual(s.recover(), (3, b"third"))
                    s.db.execute("DELETE FROM records WHERE epoch=3")
                    with self.assertRaises(RuntimeError):
                        s.recover()
                finally:
                    s.close()
                    w.close()
