import unittest
from unittest.mock import patch
from content_gate import fingerprint, evidence_delta, verify_archive
import hashlib

class ContentGateTests(unittest.TestCase):
    def test_order_independent(self):
        self.assertEqual(fingerprint({"a": b"x", "b": b"y"}), fingerprint({"b": b"y", "a": b"x"}))
    def test_mutations_change_fingerprint(self):
        self.assertNotEqual(fingerprint({"a": b"x"}), fingerprint({"a": b"y"}))
        self.assertNotEqual(fingerprint({"a": b"x"}), fingerprint({"b": b"x"}))
    def test_archive_only(self):
        old = {"contracts/src/a.sol": b"100644 blob a"}
        name = "docs/audit/420RESOURCE-A8-original-evidence/a.zip"
        new = dict(old, **{name: b"100644 blob b"})
        self.assertEqual(evidence_delta(old, new), {name})
        self.assertEqual(fingerprint(old), fingerprint(new, {name}))
        self.assertIsNone(evidence_delta(new, old))
        self.assertIsNone(evidence_delta(old, dict(new, **{"contracts/src/a.sol": b"100644 blob c"})))
        self.assertIsNone(evidence_delta(old, dict(old, **{name: b"120000 blob b"})))
    def test_archive_verification(self):
        root = "docs/audit/420RESOURCE-A8-original-evidence/"
        content = b"original"
        manifest = (hashlib.sha256(content).hexdigest() + "  a.zip\n").encode()
        with patch("content_gate.git", side_effect=[manifest, content]):
            verify_archive("head", {root+"SHA256SUMS",root+"a.zip"})
        with patch("content_gate.git", side_effect=[manifest, b"tampered"]):
            with self.assertRaises(ValueError):
                verify_archive("head", {root+"SHA256SUMS",root+"a.zip"})

if __name__ == "__main__":
    unittest.main()
