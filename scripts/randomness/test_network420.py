import json
import tempfile
import unittest
from pathlib import Path
from cryptography.hazmat.primitives.asymmetric import ed25519, x25519
from committee420 import CommitteeJournal
from network420 import encode, ingest, MAX_BODY
from transport420 import canonical, context

class NetworkTests(unittest.TestCase):
    def test_signed_sync_and_restart(self):
        keys = {i: ed25519.Ed25519PrivateKey.generate() for i in (1, 2)}
        roster = {i: (k.public_key(), x25519.X25519PrivateKey.generate().public_key())
                  for i, k in keys.items()}
        ctx = context(b"n" * 32, roster, 2)
        with tempfile.TemporaryDirectory() as d:
            a = CommitteeJournal(Path(d)/"a.db", ctx, roster, 1)
            b = CommitteeJournal(Path(d)/"b.db", ctx, roster, 2)
            try:
                body = canonical([[1, 2]])
                a.ingest(1, "commitment", body, keys[1].sign(a.message(1, "commitment", body)))
                ingest(b, encode(a))
                ingest(b, encode(a))
                self.assertEqual(b.missing("commitment"), [2])
                b.close()
                b = CommitteeJournal(Path(d)/"b.db", ctx, roster, 2)
                self.assertEqual(a.export(), b.export())
                body = canonical([[3, 4]])
                b.ingest(2, "commitment", body, keys[2].sign(b.message(2, "commitment", body)))
                ingest(a, encode(b))
                self.assertEqual(a.missing("commitment"), [])
                data = json.loads(encode(a))
                data["context"] = "00" * 32
                with self.assertRaises(ValueError):
                    ingest(b, canonical(data))
                with self.assertRaises(ValueError):
                    ingest(b, b"x" * (MAX_BODY + 1))
                data = json.loads(encode(a))
                data["messages"][0][3] = "00" * 64
                from cryptography.exceptions import InvalidSignature
                with self.assertRaises(InvalidSignature):
                    ingest(b, canonical(data))
            finally:
                a.close()
                b.close()
